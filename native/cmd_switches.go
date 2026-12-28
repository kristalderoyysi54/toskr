package main

import "github.com/toskr/native/internal/store"

// 常用的设置开关在 ⌘K 里直接拨：回车切换、面板不关，⌘⏎ 去设置里那一行。
// 名字和设置窗里那一行一字不差：搜的是同一个名字，跳过去也靠它认行（openSettingsRow）。
// 每项单独写回，不走 saveSettings：那会把设置窗里改到一半的值一起存进去。

type cmdSwitch struct {
	title, en, tab, alias string // en 只在设置行用 trAs 写名字时填
	on                    func(store.Settings) bool
	set                   func(*store.Settings, bool)
	hide                  func(store.Settings) bool // 设置里此刻没有这一行；可空
	after                 func(*app, bool)          // 写回之后还要做的；可空
}

func (sw cmdSwitch) label() string {
	if sw.en != "" {
		return trAs(sw.title, sw.en)
	}
	return tr(sw.title)
}

func opaqueTheme(s store.Settings) bool { return themeFor(s.ColorScheme).Opaque() }

var cmdSwitches = []cmdSwitch{
	{title: "音效", tab: "通用", alias: "声音 提示音 sound", on: func(s store.Settings) bool { return !s.SoundOff }, set: func(s *store.Settings, v bool) { s.SoundOff = !v }},
	{title: "失焦自动隐藏", tab: "通用", alias: "自动收起 点别处收起 hide blur", on: func(s store.Settings) bool { return !s.KeepOnBlur }, set: func(s *store.Settings, v bool) { s.KeepOnBlur = !v }},
	{title: "面板置顶", tab: "通用", alias: "最前 front top", on: func(s store.Settings) bool { return !s.PanelNotOnTop }, set: func(s *store.Settings, v bool) { s.PanelNotOnTop = !v },
		after: func(a *app, v bool) {
			if a.panel != nil && a.fuse == nil { // 同设置窗那一行：融合时侧脊必须在最上层，退出后按这个设置恢复
				a.panel.SetAlwaysOnTop(v)
			}
		}},
	{title: "菜单栏显示下一个到期", tab: "通用", alias: "托盘 状态栏 tray", on: func(s store.Settings) bool { return s.TrayNextDue }, set: func(s *store.Settings, v bool) { s.TrayNextDue = v }},
	{title: "减弱动态效果", tab: "通用", alias: "动画 动效 animation motion", on: func(s store.Settings) bool { return s.ReduceMotion }, set: func(s *store.Settings, v bool) { s.ReduceMotion = v }},
	{title: "卡片彩色通栏", tab: "通用", alias: "卡片颜色 color", hide: opaqueTheme, on: func(s store.Settings) bool { return !s.CardTintOff }, set: func(s *store.Settings, v bool) { s.CardTintOff = !v }},
	{title: "详情窗能力提示", tab: "通用", alias: "这条内容还能 tips", on: func(s store.Settings) bool { return !s.DetailTipsOff }, set: func(s *store.Settings, v bool) { s.DetailTipsOff = !v }},
	{title: "任务到期与账单提醒", tab: "到期提醒", alias: "到期提醒 任务提醒 通知 reminder due", on: func(s store.Settings) bool { return s.DueReminders }, set: func(s *store.Settings, v bool) { s.DueReminders = v }},
	{title: "连续复制两次自动置顶", tab: "剪贴板", alias: "双击复制 copy", hide: func(s store.Settings) bool { return !s.ClipboardWatch },
		on: func(s store.Settings) bool { return !s.ClipDoubleCopyOff }, set: func(s *store.Settings, v bool) { s.ClipDoubleCopyOff = !v }},
	{title: "截图时隐藏 Toskr", tab: "截图", alias: "截屏 screenshot", hide: func(s store.Settings) bool { return s.ScreenshotOff },
		on: func(s store.Settings) bool { return s.ShotHideSelf }, set: func(s *store.Settings, v bool) { s.ShotHideSelf = v }},
	{title: "启动时恢复上次融合", tab: "融合", alias: "自动融合 fusion restore launch", on: func(s store.Settings) bool { return s.FuseRestoreOnLaunch }, set: func(s *store.Settings, v bool) { s.FuseRestoreOnLaunch = v }},
	{title: "悬停显示最后的回答", en: "Show last reply on hover", tab: "融合", alias: "最后说的话 last words", on: func(s store.Settings) bool { return s.FuseLastWords }, set: func(s *store.Settings, v bool) { s.FuseLastWords = v }},
	{title: "AI 在跑时电脑不睡眠", en: "Stay awake while AI works", tab: "融合", alias: "防睡眠 不休眠 awake sleep caffeinate", on: func(s store.Settings) bool { return !s.FuseAwakeOff }, set: func(s *store.Settings, v bool) { s.FuseAwakeOff = !v }},
}

func (a *app) cmdFlip(sw cmdSwitch) {
	on := !sw.on(a.store.Settings())
	a.patchSettings(func(s *store.Settings) { sw.set(s, on) })
	if sw.after != nil {
		sw.after(a, on)
	}
	a.invalidateAll()
}

// switchItems：搜到时才列（默认列表里不出）。
func (a *app) switchItems() (out []cmdItem) {
	st := a.store.Settings()
	for _, sw := range cmdSwitches {
		if sw.hide != nil && sw.hide(st) {
			continue
		}
		on := sw.on(st)
		out = append(out, cmdItem{id: "switch:" + sw.title, group: "设置", label: sw.label(), alias: sw.alias, sub: tr(sw.tab), on: &on, stay: true,
			enter: trAs("切换", "Toggle"), run: func() { a.cmdFlip(sw) },
			altSay: trAs("去设置里看", "Show in Settings"), alt: func() { a.openSettingsRow(sw.tab, sw.label(), false) }})
	}
	return out
}
