package main

import "github.com/egoist/mygo/ui"

// hudOfferAction：给刚弹出的气泡加一颗操作钮（第二行，与「改发到 …」同款）。点了执行 fn 并收起气泡。
// 先 showHUD 再调；隐身模式下气泡没弹出来就不挂。
func (a *app) hudOfferAction(label, icon string, fn func()) {
	if a.hudKind != "warn" && a.hudKind != "due" && a.store.Settings().Stealth {
		return
	}
	a.hudAct, a.hudActLabel, a.hudActIcon = fn, label, icon
	if a.hud != nil {
		a.hud.SetSize(hudW, hudH+28)
	}
}

// hudActAction：气泡第二行的操作钮（左缘对齐标题），最多两颗。
func (a *app) hudActAction(c *ui.Context, ink ui.Color, label, label2 string, ghost bool) {
	ui.Row(c).Margin(4, 4, 2, 28).Gap(4).Children(func() {
		btn := func(key, label, icon string) bool {
			b := ui.Row(c).Height(20).Padding(0, 7).Gap(4).Radius(rr(6)).AlignItems(ui.Center).Shrink(0).Key(key).Role(ui.RoleButton).Label(label)
			bg, bd := ink.Alpha(0.1), ink.Alpha(0.1)
			if b.Hovered() {
				bg, bd = ink.Alpha(0.16), ink.Alpha(0.3)
			}
			b.Background(bg).Border(1, bd)
			b.Children(func() {
				if icon != "" {
					licon(c, icon, 10, ink.Alpha(0.75))
				}
				text(c, label, 10, 14, 500, ink.Alpha(0.85)).SingleLine()
			})
			return !ghost && b.Clicked()
		}
		if btn("hr-act", label, a.hudActIcon) {
			a.hudActNow()
		}
		if label2 != "" && btn("hr-act2", label2, "") {
			a.hudAct = a.hudAct2
			a.hudActNow()
		}
	})
}

// hudActNow：执行操作钮并收起气泡。
func (a *app) hudActNow() {
	fn := a.hudAct
	if fn == nil {
		return
	}
	a.hudAct, a.hudActLabel, a.hudActIcon = nil, "", ""
	a.hudAct2, a.hudAct2Label = nil, ""
	a.closeHUD()
	fn()
}
