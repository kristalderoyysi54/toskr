package main

import (
	"time"

	"github.com/egoist/mygo/ui"

	"github.com/toskr/native/internal/store"
)

// 设置 › 窗口与外观 › 融合 里的「下班」一节：倒计时的开关和上下班时间。

func (a *app) offworkSection(c *ui.Context, k tokens, s settingsTokens, st store.Settings) setSection {
	row := setRow{title: trAs("下班倒计时", "Workday countdown"), icon: "hourglass",
		hint: trAs("右栏多一格，到点弹出收工卡", "A ring in the sidebar, then a wrap-up card"),
		tip:  trAs("休息日不出现。法定节假日和调休按国务院办公厅公布的安排", "Hidden on days off. Mainland China holidays are included for that region"),
		control: func() {
			on := st.WorkOn
			if toggle(c, s, &on) {
				a.patchSettings(func(s *store.Settings) { s.WorkOn = on })
				a.worklogTick() // 关掉时今天记下的当场删
				a.invalidateAll()
			}
		}}
	if st.WorkOn {
		row.below = func() { a.offworkHours(c, k, st) }
	}
	bar := setRow{title: trAs("时间条", "Time bar"), icon: "clock", hidden: !st.WorkOn,
		hint: trAs("在日报里自己看，只记类别和时长", "For your eyes only, shown in the daily report"),
		tip:  trAs("每 30 秒看一次最前面是哪一类应用：代码和 AI、开会、聊天、视频、其他。不记应用名和窗口内容，加密存在本机，第二天清掉；关掉时立即删除", "Every 30 seconds Toskr notes which kind of app is in front: code and AI, meetings, chat, video or other. App names and window contents are never saved. Stored encrypted on this Mac, cleared the next day, and deleted as soon as you turn this off"),
		control: func() {
			on := !st.WorkLogOff
			if toggle(c, s, &on) {
				a.patchSettings(func(s *store.Settings) { s.WorkLogOff = !on })
				a.worklogTick()
				a.invalidateAll()
			}
		}}
	return setSection{title: trAs("下班", "Workday"), rows: []setRow{row, bar}}
}

// offworkHours：上班、下班两个时间。
func (a *app) offworkHours(c *ui.Context, k tokens, st store.Settings) {
	start, end := workHours(st, a.now())
	field := func(icon, label string, at time.Time, set func(*store.Settings, string)) {
		ui.Row(c).Grow(1).Basis(150).Height(40).Gap(8).Padding(0, 8, 0, 10).Radius(rr(8)).Background(k.track.Alpha(.6)).AlignItems(ui.Center).Children(func() {
			licon(c, icon, 14, k.fg.Alpha(.75))
			text(c, label, 12, 17, 500, k.fg).SingleLine().Grow(1).Basis(0)
			c.Key("work-" + icon)
			in := ui.TimeInput(c, &at).FontSize(12).Label(label)
			k.th.Well(in)
			if in.Changed() && !at.IsZero() {
				a.patchSettings(func(s *store.Settings) { set(s, at.Format("15:04")) })
				a.invalidateAll()
			}
		})
	}
	ui.Column(c).FillWidth().Gap(4).Margin(4, 0, 2, 0).Children(func() {
		ui.Row(c).Wrap().FillWidth().Gap(8).Children(func() {
			field("briefcase", trAs("上班", "Start"), start, func(s *store.Settings, v string) { s.WorkStart = v })
			field("home", trAs("下班", "End"), end, func(s *store.Settings, v string) { s.WorkEnd = v })
		})
		if !end.After(start) {
			text(c, trAs("下班要晚于上班，不然倒计时不出现", "End must be after start"), 11, 16, 400, k.danger).SingleLine()
		}
	})
}
