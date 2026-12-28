package main

import (
	"fmt"

	"github.com/egoist/mygo/ui"

	"github.com/toskr/native/internal/store"
)

// 截图存好了的气泡：左边是刚截的图，点它看大图；标题下面一颗「撤销」，截错了一步退回。

// showShotHUD：n 是刚存进来的截图。撤销 = 删掉这张卡，再由 back 放回剪贴板原来的内容。
// dup：同一张图之前就存过，只是挪到了最上面，不给撤销。
func (a *app) showShotHUD(n store.Note, dup bool, back func()) {
	msg := trAs("已复制，存入「剪贴」", "Copied, saved to Clip")
	if n.Section != store.SectionClipboard {
		msg = fmt.Sprintf(trAs("已复制，存入「%s」", "Copied, saved to “%s”"), a.sectionName(n.Section))
	}
	if dup {
		a.showHUD("ok", msg)
	} else {
		a.showHUDStep("ok", msg, func() {
			a.store.Delete(n.ID)
			a.reload()
			back()
		})
		a.undoKeeps(n.Text, a.sinceAdded(n))
	}
	if a.store.Settings().Stealth { // 没有弹出来
		return
	}
	a.hudPic, a.hudTarget = n.ImageFile, n.ID
	if a.hud != nil {
		a.hud.SetSize(hudW, a.hudTall())
	}
}

func (a *app) hudShotRow(c *ui.Context, ink ui.Color, b hudBubble, title string, hover, ghost bool) {
	big := trAs("看大图", "View full size")
	pic := tipOf(c, ui.Box(c).Size(58, 36).Radius(rr(6)).Clip().Shrink(0).Center().Background(ink.Alpha(0.08)).Border(1, ink.Alpha(0.18)), big).Role(ui.RoleButton).Label(big)
	pic.Children(func() {
		if img := a.rowThumb(b.pic); img != nil {
			ui.Image(c, img).Fill().Fit(ui.Contain)
		}
	})
	if !ghost && a.hudPress(c, pic, "pic") {
		if n, ok := a.store.Note(a.hudTarget); ok {
			a.closeHUD()
			a.openDetail(n)
		}
		return
	}
	ui.Column(c).Grow(1).Basis(0).Gap(3).AlignItems(ui.Start).Children(func() {
		line := tipOf(c, text(c, title, 12, 15, 500, ink).Wrap().MaxLines(2).FillWidth(), tr("点击查看")).Role(ui.RoleButton)
		if !ghost && a.hudPress(c, line, "body") {
			a.hudOpen()
		}
		if b.undo && hudRowBtn(c, ink, "hr-undo", tr("撤销"), "undo-2") && !ghost && a.hudUndo != nil {
			a.hudUndoNow()
		}
	})
	if x := hudClose(c, ink, hover); !ghost && x.Clicked() {
		a.closeHUD()
	}
}
