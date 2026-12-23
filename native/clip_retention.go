package main

import (
	"fmt"
	"maps"
	"slices"
	"time"

	"github.com/egoist/mygo/ui"

	"github.com/toskr/native/internal/store"
)

// 剪贴页「按来源」分组头右键（同 Tauri ClipSourceHeader）：全选这 n 条、删除这 n 条（可撤销）、保留时长（默认 / 1 天 / 1 周 / 1 个月 / 1 年，
// 会立即清掉超期记录时先确认）、不再收集来自该应用。

var clipAppRetentionSteps = []int{1, 7, 30, 365}

// retentionSteps 同 Tauri RETENTION_STEPS：1–6 天、1–3 周、1–11 个月、1 年、2 年、无限（0）。
var retentionSteps = func() []int {
	var s []int
	for d := 1; d <= 6; d++ {
		s = append(s, d)
	}
	for w := 1; w <= 3; w++ {
		s = append(s, w*7)
	}
	for m := 1; m <= 11; m++ {
		s = append(s, m*30)
	}
	return append(s, 365, 730, 0)
}()

// retentionIndex：天数对应的档位；不在档位上的（旧数据如 10 天）取不短于它的最近一档。
func retentionIndex(days int) int {
	if days <= 0 {
		return len(retentionSteps) - 1
	}
	for i, d := range retentionSteps {
		if d >= days {
			return i
		}
	}
	return len(retentionSteps) - 2
}

func retentionLabel(days int) string {
	if days <= 0 {
		return tr("无限")
	}
	return formatRetention(days)
}

// formatRetention 同 Tauri formatRetention。
func formatRetention(days int) string {
	switch {
	case days%365 == 0:
		return trn("%d 年", days/365)
	case days%30 == 0:
		return trn("%d 个月", days/30)
	case days%7 == 0:
		return fmt.Sprintf(tr("%d 周"), days/7)
	}
	return fmt.Sprintf(tr("%d 天"), days)
}

var retentionAsk = func(title, msg string) bool { // 测试替换；Dialog.Message 阻塞，调用方在后台 goroutine
	return confirmAsk(confirmSpec{icon: "clock", danger: true, title: title, body: msg, ok: tr("调整并清理")})
}

func (a *app) clipSourceMenu(row ui.Element, label string, band []store.Note) {
	n := len(band)
	ids := make([]string, n)
	for i, x := range band {
		ids[i] = x.ID
	}
	key := store.ClipSourceKey(band[0])
	bundle := band[0].BundleID
	row.ContextMenu(func(m *ui.Menu) {
		if m.Item(trn("全选这 %d 条", n)).Chosen() {
			a.chosen.Clear()
			for _, id := range ids {
				a.chosen.Add(id)
			}
			a.showHUD("info", trn("已选中「%s」的 %d 条", label, n))
		}
		if m.Item(trn("删除这 %d 条", n)).Chosen() {
			a.deleteNotesUndo(ids, trn("已删除「%s」的 %d 条", label, n))
		}
		if key == "" {
			return
		}
		m.Separator()
		st := a.store.Settings()
		m.Submenu(tr("保留时长"), func(sm *ui.Menu) { a.retentionMenu(sm, key, label, band) })
		if bundle != "" {
			excluded := slices.Contains(st.ClipExcludedApps, bundle)
			title := fmt.Sprintf(tr("不再收集来自「%s」"), label)
			if excluded {
				title = fmt.Sprintf(tr("已不收集「%s」"), label)
			}
			if m.Item(title).Disabled(excluded).Chosen() {
				a.excludeClipApp(bundle, label) // 只停剪贴收集，不影响双击划词（同 Tauri）；可撤销
			}
		}
	})
}

// retentionMenu：某个来源的保留时长选项（来源段头右键、设置里的例外胶囊共用）。
func (a *app) retentionMenu(m *ui.Menu, key, label string, band []store.Note) {
	st := a.store.Settings()
	cur, has := st.ClipAppRetention[key]
	def := tr("永久")
	if st.ClipRetainDays > 0 {
		def = formatRetention(st.ClipRetainDays)
	}
	if m.Item(fmt.Sprintf(tr("默认（%s）"), def)).Radio(!has).Chosen() {
		a.setClipRetention(key, label, 0, band)
	}
	for _, d := range clipAppRetentionSteps {
		if m.Item(formatRetention(d)).Radio(has && cur == d).Chosen() {
			a.setClipRetention(key, label, d, band)
		}
	}
}

// retentionChips：设置里列出单独设过保留时长的来源——点胶囊改时长，✕ 恢复默认。
func (a *app) retentionChips(c *ui.Context, k tokens) {
	m := a.store.Settings().ClipAppRetention
	ui.Row(c).Wrap().Gap(6).Margin(6, 0, 0, 0).Children(func() {
		for _, key := range slices.Sorted(maps.Keys(m)) {
			label := a.appName(key) // 没有标识的来源按应用名存，查不到时原样返回
			band := func() []store.Note {
				return slices.DeleteFunc(a.store.Section(store.SectionClipboard), func(n store.Note) bool { return store.ClipSourceKey(n) != key })
			}
			ui.Row(c).Height(26).Padding(0, 3, 0, 8).Gap(2).Radius(rr(8)).Border(1, k.inputBorder).AlignItems(ui.Center).Key("ret-" + key).Children(func() {
				name := fmt.Sprintf("%s · %s", label, formatRetention(m[key]))
				b := tipOf(c, ui.Row(c).AlignItems(ui.Center).Role(ui.RoleButton).Label(name).Key("set"), trAs("改保留时长", "Change duration"))
				col := hoverLink(b, k)
				b.Children(func() { text(c, name, 12, 17, 400, col).SingleLine() })
				b.Menu(func(mn *ui.Menu) { a.retentionMenu(mn, key, label, band()) })
				if ghostIconButton(c, k, "reset", "x", fmt.Sprintf(trAs("「%s」恢复默认时长", "Reset “%s” to default"), label), 20, 11, false, true).Clicked() {
					a.setClipRetention(key, label, 0, band())
				}
			})
		}
	})
}

// setClipRetention：days = 0 表示跟随全局。会立即清掉记录时先确认（同 Tauri ask 对话框）。
func (a *app) setClipRetention(key, label string, days int, band []store.Note) {
	st := a.store.Settings()
	if cur, ok := st.ClipAppRetention[key]; (days == 0 && !ok) || (ok && cur == days) {
		return
	}
	effective := days
	if days == 0 {
		effective = st.ClipRetainDays
	}
	doomed := 0
	if effective > 0 {
		cut := a.now().Add(-time.Duration(effective) * 24 * time.Hour)
		for _, n := range band {
			if !n.Kept && n.CreatedAt.Before(cut) {
				doomed++
			}
		}
	}
	apply := func() {
		a.patchSettings(func(x *store.Settings) {
			m := maps.Clone(x.ClipAppRetention)
			if m == nil {
				m = map[string]int{}
			}
			if days == 0 {
				delete(m, key)
			} else {
				m[key] = days
			}
			x.ClipAppRetention = m
		})
		cur := a.store.Settings()
		pruned := a.store.PruneClipboard(cur.ClipRetainDays, cur.ClipAppRetention, func() int64 { return a.now().Unix() })
		a.reload()
		if pruned > 0 {
			a.showHUD("ok", trn("已调整「%s」保留时长，清理 %d 条", label, pruned))
		} else {
			a.showHUD("ok", fmt.Sprintf(tr("已调整「%s」保留时长"), label))
		}
	}
	if doomed == 0 {
		apply()
		return
	}
	dur := tr("默认")
	if days > 0 {
		dur = formatRetention(days)
	}
	title := fmt.Sprintf(tr("确定把「%s」的保留时长调整为「%s」吗？"), label, dur)
	msg := trn("「%s」有 %d 条记录超过新的保留时长，会被立即清理。\n置顶的记录不会被删除。", label, doomed)
	pfGo(func() {
		if retentionAsk(title, msg) {
			a.onMain(apply)
		}
	})
}
