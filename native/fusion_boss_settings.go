package main

import (
	"github.com/egoist/mygo/ui"

	"github.com/toskr/native/internal/store"
)

// 设置 › 窗口与外观 › 融合 里的「秒切工作台」一节：总开关、快捷键（在「快捷键」页录制）、工作组合、要隐藏的应用。

func init() { en["秒切工作台"] = "Quick switch" } // 快捷键的名字经 tr 显示

func (a *app) bossSection(c *ui.Context, k tokens, s settingsTokens, st store.Settings, changed *bool) setSection {
	return setSection{title: tr("秒切工作台"), rows: []setRow{
		{title: trAs("一键切到工作组合", "Switch to the work set in one press"), icon: "app-window",
			hint: trAs("同时静音、隐藏应用，再按一次切回", "Also mutes sound and hides apps. Press again to go back."),
			control: func() {
				on := !st.BossOff
				if toggle(c, s, &on) {
					a.setBossEnabled(on)
				}
			}},
		{title: trAs("快捷键", "Shortcut"), icon: "keyboard", hidden: st.BossOff, control: func() {
			label := trAs("去设置", "Set up")
			if key := bossKeyOf(st); key != "" {
				label = keyLabel(key)
			}
			if disclosure(c, k, "jump-boss-key", label, false) {
				a.setJump = "快捷键"
			}
		}},
		{title: trAs("工作组合", "Work set"), icon: "layers-2", hidden: st.BossOff,
			hint:    trAs("占满屏幕打开，没在运行的应用跳过", "Full screen. Skips apps not running."),
			control: func() { a.roleSetPicker(c, k, s, fuseRoleWork, "boss-set", trAs("工作组合", "Work set")) }},
		{title: trAs("要隐藏的应用", "Apps to hide"), icon: "eye-off", hidden: st.BossOff,
			hint: trAs("工作组合里的应用不会隐藏", "Apps in the work set stay visible"),
			below: func() {
				*changed = a.appListEditor(c, k, s, "private-apps", &a.setPrivate, tr("加入当前应用")) || *changed
			}},
	}}
}

// roleSetPicker：选哪份命名组合担任用途 role；id 是菜单项的前缀，title 是这一行的名字。
func (a *app) roleSetPicker(c *ui.Context, k tokens, s settingsTokens, role, id, title string) {
	sets := a.fuseNamedSets()
	if len(sets) == 0 {
		text(c, trAs("先在融合选项里「存为组合…」", "First choose “Save as set…” in Fusion options"), 11, 16, 400, k.muted)
		return
	}
	cur, label := a.fuseRoleSet(role), trAs("未指定", "None")
	if cur != nil {
		label = cur.Name
	}
	selectBox(c, k, s, "layers-2", label, 180, func(m *ui.Menu) {
		for i, ns := range sets {
			if m.Item(ns.Name).ID(id + "-" + itoa(i)).Subtitle(fuseSetSummary(&ns.Set)).Radio(ns == cur).Chosen() {
				a.fuseAssignRole(role, ns.Name)
			}
		}
		m.Separator()
		if m.Item(trAs("不指定", "None")).ID(id + "-none").Radio(cur == nil).Chosen() {
			a.fuseAssignRole(role, "")
		}
	}).Role(ui.RoleButton).Label(title + ": " + label)
}
