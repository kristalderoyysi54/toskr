package main

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"time"

	"github.com/egoist/mygo/ui"

	"github.com/toskr/native/internal/diag"
	"github.com/toskr/native/internal/store"
)

// 命令行投递的收件这边（写的那边见 cli_add.go）。

const dropPerMin = 20 // 一分钟最多收这么多条，多的留着下一分钟再收

type dropState struct {
	taken []time.Time  // 最近一分钟收的（只有收件的协程用）
	notes []store.Note // 收好了、还没出气泡的（主线程）
}

// watchDrops：启动时先收一次，之后每秒看一眼。
func (a *app) watchDrops() {
	go func() {
		a.takeDrops(time.Now())
		for now := range time.Tick(time.Second) {
			a.takeDrops(now)
		}
	}()
}

// takeDrops 把投递文件夹里的收进收件箱：落盘之后才删文件，再回主线程出气泡。
func (a *app) takeDrops(now time.Time) {
	names, half := dropNames()
	for _, n := range half { // 写到一半被打断的，里面也是明文
		p := filepath.Join(dropDir(), n)
		if fi, err := os.Lstat(p); err == nil && now.Sub(fi.ModTime()) > time.Minute {
			_ = os.Remove(p)
		}
	}
	if len(names) == 0 || a.store.Held() != nil || a.store.Newer() || a.store.Conflict() { // 暂时只读：留着，能写了再收
		return
	}
	st := &a.drops
	st.taken = slices.DeleteFunc(st.taken, func(t time.Time) bool { return now.Sub(t) >= time.Minute })
	var paths []string
	var fresh, again []store.Note
	for _, name := range names {
		if len(st.taken) >= dropPerMin {
			break
		}
		p := filepath.Join(dropDir(), name)
		d, err := readDrop(p)
		if errors.Is(err, errNotDrop) && os.Remove(p) == nil {
			diag.Push("投递: 丢掉一个文件，%v", err)
		}
		if err != nil {
			continue
		}
		a.rowsPush()
		n, dup, err := a.store.Add(store.Note{Section: store.SectionInbox, Title: d.Title, Text: a.captureRestoreAliases(d.Text), SourceApp: d.source()})
		if err != nil {
			break
		}
		st.taken, paths = append(st.taken, now), append(paths, p)
		if dup {
			again = append(again, n)
		} else {
			fresh = append(fresh, n)
		}
	}
	if len(paths) == 0 || a.store.Flush() != nil { // 没存进磁盘：文件留着，下次再收（正文一样，不会变成两条）
		return
	}
	for _, p := range paths {
		_ = os.Remove(p)
	}
	diag.Push("投递: 收进 %d 条，已有相同的 %d 条", len(fresh), len(again))
	a.onMain(func() {
		a.drops.notes = append(a.drops.notes, fresh...)
		if len(fresh) == 0 && !a.hudBusy() {
			a.hudDuplicate(again[len(again)-1])
			return
		}
		a.raiseDrops()
	})
}

// hudBusy：正在截图，或者鼠标正停在别的气泡上（要点「撤销」）——自己冒出来的气泡这时不顶掉它。
func (a *app) hudBusy() bool {
	return a.shot != nil || a.hud != nil && a.hud.IsVisible() && a.hudHover
}

// raiseDrops 给收好的出一个气泡，可撤销。这会儿不合适就先攒着，气泡收起、截完图时再出（raiseDue）。
func (a *app) raiseDrops() bool {
	ns := a.drops.notes
	if len(ns) == 0 || a.hudBusy() {
		return false
	}
	a.drops.notes = nil
	var from []string
	for _, n := range ns {
		if _, name, ok := strings.Cut(n.SourceApp, " · "); ok && !slices.Contains(from, name) {
			from = append(from, name)
		}
	}
	last := ns[len(ns)-1]
	who := cmpOr(strings.Join(from, tr("、")), tr("命令行"))
	title, sub := tr("已收进")+" · "+who, shownTitle(a.withBlur(last))
	if len(ns) > 1 {
		title, sub = trn("已收进 %d 条", len(ns)), who
	}
	a.showHUDStep("ok", title, func() {
		for _, n := range ns {
			if gone, edited := a.sinceAdded(n)(); !gone && !edited {
				a.store.Delete(n.ID)
			}
		}
		a.reload()
	})
	if len(ns) == 1 {
		a.undoKeeps(a.addedText(last), a.sinceAdded(last))
	}
	a.flashID, a.flashAt = last.ID, time.Time{}
	if !a.store.Settings().Stealth {
		a.hudTarget, a.hudSub = last.ID, sub
	}
	return true
}

// dropPrompt：设置里复制给 AI 的那段话。
func dropPrompt(exe string) string {
	return fmt.Sprintf(tr("把最终结果放进我的 Toskr 收件箱，运行：\n%s --title '一句话标题' --from '你的名字' <<'TOSKR_END'\n这里放结果正文\nTOSKR_END\n已经写成文件的，改用 < 文件。只放最终结果，不放过程，也不要放密钥和密码。想先看会放什么，加 --dry-run。"), dropCommand(exe))
}

// dropSection：设置 →「AI 智能」页里的一组。
func (a *app) dropSection(c *ui.Context, s settingsTokens) setSection {
	return setSection{title: tr("终端里的 AI"), rows: []setRow{{
		title: tr("让 AI 把结果放进收件箱"),
		hint:  tr("把这段话发给它就会用"),
		tip:   tr("内容先写成一个只有你能读的文件，Toskr 收进收件箱后立刻删掉。收走之前是明文，别让它放密钥。只进收件箱，不会自动发送。"),
		control: func() {
			if button(c, s, "复制这段话") {
				a.copyPrivate(dropPrompt(selfExe()))
				a.showHUD("ok", tr("已复制，粘贴给 AI 就会用"))
			}
		},
	}}}
}
