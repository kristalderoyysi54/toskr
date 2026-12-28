package main

import (
	"errors"
	"fmt"
	"slices"
	"time"

	"github.com/toskr/native/internal/diag"
	"github.com/toskr/native/internal/macos"
)

// 恢复融合时应用一时没答复（刚启动、机器忙），窗口摆不进来：先等它们答复，还不答复的记着，答复了再补回原来那一格。

const (
	fuseAnswerTries = 8               // 摆之前最多问这么多遍
	fuseAnswerMax   = 3 * time.Second // 卡住的应用每问一次要等 0.3 秒以上，另按时间截止
	fuseSlowEvery   = 1500 * time.Millisecond
	fuseSlowTries   = 40 // 摆完之后再等约 1 分钟
)

// fuseSlow：没能摆进来的那扇窗口。原位在那时就记下：没答复的那次改位置可能过一会儿才照办，之后看到的就是舞台的位置了。
type fuseSlow struct {
	dock  fuseDock
	busy  bool // 后台正在问
	tries int
	next  time.Time
}

// fuseAwaitAnswers：等 ws 的应用都答复，横排才能一次摆齐。后台调。
func fuseAwaitAnswers(h fuseHost, ws []macos.Win) {
	ws = slices.Clone(ws)
	start := time.Now()
	for range fuseAnswerTries {
		ws = slices.DeleteFunc(ws, func(w macos.Win) bool {
			if w.ID == 0 {
				return true
			}
			_, err := h.Frame(w.ID)
			return !errors.Is(err, macos.ErrWindowBusy)
		})
		if len(ws) == 0 || time.Since(start) > fuseAnswerMax {
			return
		}
		fuseSleep(fuseSceneWait)
	}
}

// waits：组合里第 i 个成员的应用还没答复，等着补回。
func (f *fusion) waits(i int) bool {
	return f != nil && slices.ContainsFunc(f.missing, func(m fuseMissingMember) bool { return m.index == i && m.slow != nil })
}

// slowN：还在等的有几扇（没开融合为 0）。
func (f *fusion) slowN() (n int) {
	if f == nil {
		return 0
	}
	for _, m := range f.missing {
		if m.slow != nil {
			n++
		}
	}
	return n
}

// fuseSlowNote：刚弹出的气泡第二行说明还有几扇在等。隐身模式下气泡没弹出来就不写（同 hudOfferAction）。
func (a *app) fuseSlowNote() {
	if a.hudKind != "warn" && a.store.Settings().Stealth {
		return
	}
	if n := a.fuse.slowN(); n > 0 {
		a.hudSub = trn("%d 扇窗还没响应，响应后自动放回", n)
	}
}

// fuseSlowTick：隔一会儿在后台问一次没答复的应用，答复了就补回。监督循环每拍调。
func (a *app) fuseSlowTick(f *fusion) {
	free := func() bool {
		return a.batch == nil && !a.deliverBusy && !a.shelf.busy && !f.placing && !f.aligning && f.resize == nil && f.overview == nil && a.fuseCanRejoin()
	}
	now := fuseNow()
	i := slices.IndexFunc(f.missing, func(m fuseMissingMember) bool {
		return m.slow != nil && !m.slow.busy && !now.Before(m.slow.next)
	})
	if i < 0 || !free() {
		return
	}
	w := f.missing[i].slow
	w.next = now.Add(fuseSlowEvery)
	if pid, ok := f.host.Owner(w.dock.ID); !ok || pid != w.dock.PID { // 等的时候关掉了：和别的暂时不在的一样
		f.missing[i].slow = nil
		return
	}
	if r, ok := f.host.Bounds(w.dock.ID); !ok || !f.host.OnScreen(w.dock.ID) || fuseFullDisplay(r) || a.mini != nil && a.mini.dock.ID == w.dock.ID {
		return // 收起来了、在别的桌面、全屏、收成了小窗：回来再补
	}
	w.busy = true
	fuseAsync(func() {
		_, err := f.host.Frame(w.dock.ID)
		a.onMain(func() {
			w.busy = false
			i := slices.IndexFunc(f.missing, func(m fuseMissingMember) bool { return m.slow == w })
			switch {
			case a.fuse != f || i < 0: // 退出了，或者从组合移出、已经另外加进来了
			case err == nil && free():
				a.fuseSlowJoin(f, i)
			case err != nil:
				if w.tries++; w.tries < fuseSlowTries {
					return
				}
				diag.Push("融合: %s 一直没有响应，不再等: %v", w.dock.Bundle, err)
				f.missing[i].slow = nil
				name := w.dock.App
				if a.shadePrivate(w.dock.Bundle) {
					name = shadeTitle()
				}
				a.showHUD("warn", fmt.Sprintf(trAs("%s 一直没有响应，没能放回融合", "%s isn't responding and could not return to Fusion"), name))
			}
		})
	})
}

// fuseSlowJoin：第 i 个暂缺的有响应了。只进名单、摆到舞台上，不换当前窗口、不置前、不动横排。
func (a *app) fuseSlowJoin(f *fusion, i int) {
	d, at := f.missing[i].slow.dock, f.missing[i].index
	for _, m := range f.missing { // 前面还有没回来的：少算它们占的格
		if m.index < f.missing[i].index {
			at--
		}
	}
	if err := a.fuseSaveRestore(d); err != nil { // 先记下原位再挪（同 fusePlace）
		diag.Push("融合: 恢复清单没写成，%s 先不补回: %v", d.Bundle, err)
		return
	}
	a.fuseOwed = slices.DeleteFunc(a.fuseOwed, func(o fuseDock) bool { return o.ID == d.ID && o.PID == d.PID })
	s := &fuseSlot{fuseDock: d}
	f.insert(s, max(min(at, len(f.slots)), 0))
	s.returning = true
	f.sync()
	if err := a.fuseSaveRestore(); err != nil {
		diag.Push("融合: 恢复清单没写成: %v", err)
	}
	a.fuseAlign()
	a.fuseSnapshot()
	a.fuseRepaint()
	diag.Push("融合: %s 有响应了，补回窗口 %d，共 %d 个", d.Bundle, d.ID, len(f.slots))
}
