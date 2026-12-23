package main

import (
	"fmt"
	"slices"

	"github.com/egoist/mygo/ui"

	"github.com/toskr/native/internal/store"
)

// 设置 › 快捷键 的行，和分组标题右边的「恢复默认」。

// hotkeyRow：录制行。按了没反应时，说明换成原因。
func (a *app) hotkeyRow(c *ui.Context, k tokens, i int, r setRow) setRow {
	slot := hotkeySlots[i]
	r.control = func() { a.hotkeyField(c, k, slot) }
	r.keys = []string{slot.show(slot.get(a.store.Settings()))}
	if why := a.keyTrouble(slot); why != "" {
		r.hint, r.alert = why, true
	}
	return r
}

// panelKeysRow：面板内快捷键清单，平时收着。搜组合键时只列搜到的几个。
func (a *app) panelKeysRow(c *ui.Context, k tokens, s settingsTokens) setRow {
	list := a.settingsShortcuts()
	r := setRow{title: tr("面板内快捷键"), hint: trn("%d 项 · 面板里长按 ⌥ 也能速查", len(list))}
	for _, p := range list {
		r.keys = append(r.keys, p.key)
	}
	want, combo := parseCombo(a.setQuery)
	if !combo {
		r.control = func() {
			label := "展开"
			if a.setShortcutsOpen {
				label = "收起"
			}
			if button(c, s, label) {
				a.setShortcutsOpen = !a.setShortcutsOpen
			}
		}
	}
	r.below = func() {
		if !combo && !a.setShortcutsOpen {
			return
		}
		ui.Column(c).Gap(6).Margin(6, 0, 0, 0).Children(func() {
			for _, p := range list {
				if combo && !want.in(p.key) {
					continue
				}
				ui.Row(c).Gap(8).AlignItems(ui.Center).Children(func() {
					text(c, tr(p.full), 12, 17, 400, k.fg).SingleLine().Grow(1).Basis(0)
					keycaps(c, k, p.key, capBig)
				})
			}
		})
	}
	return r
}

// def：这个快捷键的默认值，空 = 默认不设。
func (s hotkeySlot) def() string {
	if s.id == "mini" { // 存在小窗自己的文件里，不随 Settings
		return ""
	}
	return s.get(store.DefaultSettings())
}

// keysReset：分组标题右边的「恢复默认」。都是默认时没有；功能关着、行不显示的不算。
func (a *app) keysReset(c *ui.Context, k tokens, key string, slots ...int) func() {
	st := a.store.Settings()
	want := map[string]string{}
	for _, i := range slots {
		s := hotkeySlots[i]
		cur, def := s.get(st), s.def()
		if s.off(st) || s.id == "boss" && st.BossOff || cur == def {
			continue
		}
		if cur == "" && slices.ContainsFunc(hotkeySlots, func(o hotkeySlot) bool {
			return !slices.ContainsFunc(slots, func(i int) bool { return hotkeySlots[i].id == o.id }) && slices.Contains(o.keys(o.get(st)), def)
		}) {
			continue // 默认的组合键给了另一组的动作，它空着就是默认的样子
		}
		want[s.id] = def
	}
	if len(want) == 0 {
		return nil
	}
	return func() {
		if linkButton(c, k, "keys-reset-"+key, tr("恢复默认")) {
			a.resetHotkeys(want)
		}
	}
}

func (a *app) resetHotkeys(want map[string]string) {
	a.recordingKey = ""
	old, n, why := a.setHotkeys(want)
	undo := func() {
		if _, _, why := a.setHotkeys(old); why != nil {
			a.onMain(func() { a.showHUD("warn", errText(why)) }) // 排在「已撤销」后面说
		}
		a.invalidateAll()
	}
	switch {
	case n == 0:
		a.showHUD("warn", errText(why))
	case why != nil:
		a.showHUDUndo("warn", errText(why), undo)
	default:
		a.showHUDUndo("ok", trn("已恢复 %d 个默认快捷键", n), undo)
	}
	if a.panel != nil {
		a.checkSysKeys()
	}
}

// setHotkeys 一次换几个（hotkeySlot.id → 组合键）：先都让出来再设，几个之间互换也不会说「已被使用」。
// 设不上的放回原来的。返回原来的值、换成了几个、第一个没换成的原因。
func (a *app) setHotkeys(want map[string]string) (old map[string]string, n int, why error) {
	st := a.store.Settings()
	old = map[string]string{}
	for _, s := range hotkeySlots {
		if _, ok := want[s.id]; ok {
			old[s.id] = s.get(st)
			if s.id != "boss" { // 它不能空着，清除就是恢复默认
				_ = a.setHotkey(s, "")
			}
		}
	}
	for _, s := range hotkeySlots {
		acc, ok := want[s.id]
		if !ok {
			continue
		}
		err := a.setHotkey(s, acc)
		if err == nil {
			n++
			continue
		}
		if why == nil {
			why = fmt.Errorf(trAs("「%s」没有换成 %s：%s", "Couldn't set “%s” to %s: %s"), tr(s.label), s.show(acc), errText(err))
		}
		_ = a.setHotkey(s, old[s.id])
	}
	return old, n, why
}
