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
		a.hud.SetSize(hudW, a.hudTall())
	}
}

// hudTall：带第二行按钮的气泡窗口高度；失败气泡的标题最多三行，再高一点。
func (a *app) hudTall() int {
	if a.hudKind == "warn" {
		return hudH + 36
	}
	return hudH + 28
}

// hudOfferInline：同上，但操作钮放在标题行右侧「撤销」的位置，气泡还是两行高；sub 是标题下的小字。给没有撤销的提示用。
func (a *app) hudOfferInline(label, sub string, fn func()) {
	if a.store.Settings().Stealth {
		return
	}
	a.hudAct, a.hudActLabel, a.hudActInline, a.hudSub = fn, label, true, sub
}

// hudActAction：气泡第二行的操作钮（左缘对齐标题），最多两颗；失败气泡后面再跟一颗「复制原因」。
func (a *app) hudActAction(c *ui.Context, ink ui.Color, bub hudBubble, ghost bool) {
	ui.Row(c).Margin(4, 4, 2, 28).Gap(4).Children(func() {
		btn := func(key, label, icon string) bool { return hudRowBtn(c, ink, key, label, icon) && !ghost }
		if bub.act != "" && !bub.inline && btn("hr-act", bub.act, a.hudActIcon) {
			a.hudActNow()
		}
		if bub.act2 != "" && btn("hr-act2", bub.act2, "") {
			a.hudAct = a.hudAct2
			a.hudActNow()
		}
		if key := "why:" + itoa(a.hudGen); bub.why && btn("hr-why", copyLabel(c, key, trAs("复制原因", "Copy error")), copyIcon(c, key, "copy")) {
			copyBy(c, key, func() { // 气泡不收：按钮自己变勾
				a.copyPrivate(a.hudWhy)
				a.saidCopied(tr("已复制"))
			})
		}
	})
}

// hudRowBtn：气泡标题下面那一行的按钮。
func hudRowBtn(c *ui.Context, ink ui.Color, key, label, icon string) bool {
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
	return b.Clicked()
}

// hudActNow：执行操作钮并收起气泡。
func (a *app) hudActNow() {
	fn := a.hudAct
	if fn == nil {
		return
	}
	a.hudAct, a.hudActLabel, a.hudActIcon, a.hudActInline = nil, "", "", false
	a.hudAct2, a.hudAct2Label = nil, ""
	a.closeHUD()
	fn()
}
