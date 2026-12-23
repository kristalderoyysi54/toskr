package main

import (
	"fmt"
	"path/filepath"
	"strings"
	"time"

	"github.com/egoist/mygo/ui"

	"github.com/toskr/native/internal/diag"
	"github.com/toskr/native/internal/store"
)

// 设置 → 数据与备份 →「恢复点」：每份写明时间、内容和比现在多少；点开看恢复后哪些会回来、哪些会消失，再确认。

type recoveryView struct {
	open string                         // 展开着的那一份
	info map[string]*store.RecoveryInfo // 空指针 = 解不开
	key  string                         // info 是按哪些恢复点、哪份数据算的
}

// loadRecovery：画到这一组时才在后台逐份解开；数据变了（条数不同）重算。
func (a *app) loadRecovery() {
	key := fmt.Sprintf("%s %d %d", strings.Join(a.recovery, "|"), len(a.store.Notes()), len(a.store.Tasks()))
	if a.rec.key == key {
		return
	}
	a.rec.key = key
	points := a.recovery
	recoveryAsync(func() {
		for i := len(points) - 1; i >= 0; i-- { // 新的在上面，先算它
			info, err := a.store.PeekRecoveryPoint(points[i])
			got := &info
			if err != nil {
				diag.Push("恢复点打不开 %s: %v", filepath.Base(points[i]), err)
				got = nil
			}
			a.onMain(func() {
				if a.rec.info == nil {
					a.rec.info = map[string]*store.RecoveryInfo{}
				}
				a.rec.info[points[i]] = got
				a.redrawSettings()
			})
		}
	})
}

var recoveryAsync = func(f func()) { go f() } // 测试改为同步

func (a *app) recoveryRows(c *ui.Context, k tokens, s settingsTokens) (rows []setRow) {
	for i := len(a.recovery) - 1; i >= 0; i-- {
		p := a.recovery[i]
		info, known := a.rec.info[p]
		r := setRow{title: recoveryLabel(p, a.clock()), hint: "…", foldBelow: true}
		switch {
		case known && info == nil:
			r.hint = trAs("打不开这一份", "Can't open this one")
		case known:
			r.hint = a.recoveryHint(info)
		}
		first := i == len(a.recovery)-1
		r.control = func() {
			if first {
				a.loadRecovery()
			}
			if info == nil {
				return
			}
			label := "查看"
			if a.rec.open == p {
				label = "收起"
			}
			if button(c, s, label) {
				if a.rec.open == p {
					a.rec.open = ""
				} else {
					a.rec.open = p
				}
			}
		}
		if a.rec.open == p && info != nil {
			r.below = func() { a.recoveryDetail(c, k, s, p, info) }
		}
		rows = append(rows, r)
	}
	if len(rows) == 0 {
		return []setRow{{title: tr("暂无恢复点")}}
	}
	return rows
}

// queueCount：现在有几条笔记（不含剪贴板记录）。
func (a *app) queueCount() (n int) {
	for _, x := range a.store.Notes() {
		if x.Section != store.SectionClipboard {
			n++
		}
	}
	return n
}

func (a *app) recoveryHint(info *store.RecoveryInfo) string {
	s := fmt.Sprintf(trAs("笔记 %d · 任务 %d", "Notes %d · Tasks %d"), info.Notes, info.Tasks)
	switch d := info.Notes + info.Tasks - a.queueCount() - len(a.store.Tasks()); {
	case d < 0:
		return s + fmt.Sprintf(trAs(" · 比现在少 %d 条", " · %d fewer than now"), -d)
	case d > 0:
		return s + fmt.Sprintf(trAs(" · 比现在多 %d 条", " · %d more than now"), d)
	case info.Back+info.Gone+info.Changed > 0:
		return s + trAs(" · 条数和现在一样，内容有不同", " · Same count as now, different content")
	}
	return s + trAs(" · 和现在一样", " · Same as now")
}

// recoveryItemText：列出来的一条。模糊的卡不写内容。
func (a *app) recoveryItemText(it store.RecoveryItem) (icon, s string) {
	n := it.Note
	switch {
	case n == nil:
		return "list-checks", clipRunes(firstLine(it.Task), 60)
	case n.Blur || a.sectionBlurred(n.Section):
		return "eye-off", trAs("已模糊的卡片", "Blurred card")
	case strings.TrimSpace(n.Title) != "":
		return "file-text", clipRunes(n.Title, 60)
	case strings.TrimSpace(n.Text) != "":
		return "file-text", clipRunes(firstLine(strings.TrimSpace(n.Text)), 60)
	}
	return "file-text", cardTitle(*n)
}

func (a *app) recoveryDetail(c *ui.Context, k tokens, s settingsTokens, path string, info *store.RecoveryInfo) {
	group := func(key, title string, n int, top []store.RecoveryItem, dot ui.Color) {
		if n == 0 {
			return
		}
		ui.Column(c).Grow(1).Basis(220).Gap(3).Key(key).Children(func() {
			ui.Row(c).Gap(6).AlignItems(ui.Center).Children(func() {
				ui.Box(c).Size(6, 6).Radius(3).Background(dot)
				text(c, fmt.Sprintf(title, n), 12, 17, 600, k.fg)
			})
			for _, it := range top {
				icon, label := a.recoveryItemText(it)
				ui.Row(c).Gap(7).AlignItems(ui.Center).Children(func() {
					licon(c, icon, 12, k.muted)
					text(c, label, 12, 18, 400, k.fg.Alpha(0.85)).SingleLine().Grow(1).Basis(0)
				})
			}
			if rest := n - len(top); rest > 0 {
				text(c, fmt.Sprintf(trAs("还有 %d 条", "%d more"), rest), 11, 16, 400, k.muted).Padding(0, 0, 0, 19)
			}
		})
	}
	ui.Column(c).Padding(12).Gap(12).Radius(rr(10)).Background(k.track).Children(func() {
		if info.Back+info.Gone > 0 {
			ui.Row(c).Wrap().Gap(16).AlignItems(ui.Start).Children(func() {
				group("rec-back", trAs("%d 条会回来", "%d will come back"), info.Back, info.BackTop, k.ok)
				group("rec-gone", trAs("%d 条会消失", "%d will disappear"), info.Gone, info.GoneTop, k.danger)
			})
		}
		note := ""
		switch {
		case info.Changed > 0:
			note = fmt.Sprintf(trAs("%d 条会退回当时的内容", "%d will revert to their earlier content"), info.Changed)
		case info.Back+info.Gone == 0:
			note = trAs("笔记和任务都和现在一样", "Notes and tasks are the same as now")
		}
		if note != "" {
			text(c, note, 12, 17, 400, k.muted).Wrap()
		}
		ui.Row(c).Children(func() {
			if imWayButton(c, k, s, "rec-restore", trAs("恢复到这一份", "Restore this one"), true, false) {
				a.askRestore(path, info)
			}
		})
	})
}

// askRestore：恢复会连设置一起换掉，先说清楚再做。
func (a *app) askRestore(path string, info *store.RecoveryInfo) {
	when := dayClock(recoveryTime(path), a.clock())
	arrow := func(now, then int) string { return fmt.Sprintf("%d → %d", now, then) }
	openSheet(confirmSpec{icon: "rotate-ccw", danger: true, title: fmt.Sprintf(trAs("恢复到%s？", "Restore to %s?"), when),
		facts: []confirmFact{
			{label: trAs("笔记", "Notes"), value: arrow(a.queueCount(), info.Notes)},
			{label: trAs("任务", "Tasks"), value: arrow(len(a.store.Tasks()), info.Tasks)},
			{label: trAs("设置", "Settings"), value: trAs("快捷键、共享密钥也退回当时", "Shortcuts and shared keys revert too")},
		},
		note: trAs("现在的数据会先存成一个恢复点，可以退回。", "Your current data is saved as a restore point first."),
		ok:   trAs("恢复到这一份", "Restore this one")}, func(ok bool) {
		if ok {
			a.restorePoint(path)
		}
	})
}

func (a *app) restorePoint(path string) {
	defer a.invalidateAll()
	if err := a.store.RestoreRecoveryPoint(path); err != nil {
		a.showHUD("warn", tr("恢复失败：")+errText(err))
		return
	}
	diag.Push("数据: 已恢复到 %s", filepath.Base(path))
	if _, _, missing := a.store.MediaStats(); missing > 0 {
		a.showHUD("warn", trn("已恢复，有 %d 张图片找不到了", missing))
	} else {
		a.showHUD("ok", tr("已恢复（恢复前的数据也存了一个恢复点）"))
	}
	a.recovery, a.rec = a.store.RecoveryPoints(), recoveryView{}
	a.reload()
}

// recoveryTime / recoveryLabel：文件名 pre-launch-<13 位毫秒>-<tag>.bak → 时间、「昨天 19:31 · 启动时」。
func recoveryTime(path string) time.Time {
	var ms int64
	_, _ = fmt.Sscanf(filepath.Base(path), "pre-launch-%d", &ms)
	return time.UnixMilli(ms)
}

func recoveryLabel(path string, now time.Time) string {
	base := strings.TrimSuffix(strings.TrimPrefix(filepath.Base(path), "pre-launch-"), ".bak")
	_, tag, _ := strings.Cut(base, "-")
	names := map[string]string{"launch": trAs("启动时", "at launch"), "pre-import": tr("导入前"), "pre-restore": tr("恢复前"),
		"pre-merge": trAs("并入前", "before merge"), "pre-tauri-import": trAs("从旧版导入前", "before importing from the old version")}
	label := dayClock(recoveryTime(path), now)
	if tag != "" {
		label += " · " + cmpOr(names[tag], tag)
	}
	return label
}

// dayClock：「今天 08:30」「昨天 19:31」「12 月 18 日 19:31」。
func dayClock(t, now time.Time) string {
	clock := clockText(t, "15:04")
	switch daysUntil(t, now) {
	case 0:
		return tr("今天 ") + clock
	case -1:
		return trAs("昨天 ", "Yesterday ") + clock
	}
	if langEN.Load() {
		return shortDay(t, now) + ", " + clock
	}
	return shortDay(t, now) + " " + clock
}
