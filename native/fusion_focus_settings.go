package main

import (
	"github.com/egoist/mygo/ui"

	"github.com/toskr/native/internal/store"
)

// 设置 › 窗口与外观 › 融合 里的「专注自动锁社交」一节：总开关、心流组合、社交应用名单。

func (a *app) focusLockSection(c *ui.Context, k tokens, s settingsTokens, st store.Settings, changed *bool) setSection {
	return setSection{title: trAs("专注自动锁社交", "Focus lock"), rows: []setRow{
		{title: trAs("专注时隐藏社交应用", "Hide social apps while focusing"), icon: "focus",
			hint: trAs("结束时放回，并提示漏了几条", "Brings them back after, with a count of what you missed."),
			control: func() {
				on := st.FocusHideSocial
				if toggle(c, s, &on) {
					a.patchSettings(func(s *store.Settings) { s.FocusHideSocial = on })
					if !on {
						a.focusLockQuit()
					}
				}
			}},
		{title: trAs("心流组合", "Flow set"), icon: "layers-2", hidden: !st.FocusHideSocial,
			hint:    trAs("开始专注时切到它，结束换回", "Opens when you focus. Your windows return after."),
			control: func() { a.roleSetPicker(c, k, s, fuseRoleFlow, "flow-set", trAs("心流组合", "Flow set"), "") }},
		{title: trAs("社交应用", "Social apps"), icon: "eye-off", hidden: !st.FocusHideSocial,
			hint: trAs("心流组合里的应用不会隐藏", "Apps in the flow set stay visible"),
			below: func() {
				*changed = a.appListEditor(c, k, s, "social-apps", &a.setSocial, tr("加入当前应用")) || *changed
			}},
	}}
}
