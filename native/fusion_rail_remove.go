package main

import (
	"fmt"
	"time"

	"github.com/egoist/mygo"
	"github.com/egoist/mygo/ui"
)

// 默认外框离屏幕边缘只有 20 点，留一点容差，沿着轨道排序时擦过边缘不会分离。
func (d *fuseRailDrag) removeAt(c *ui.Context, a *app, f *fusion, pt ui.Point) bool {
	const margin = 12
	w, h := c.Size()
	return (pt.X <= -margin || pt.X >= w+margin || pt.Y <= -margin || pt.Y >= h+margin) && d.valid(a, f)
}

// mygo 的拖动副本会被外框裁剪。窗外用不接鼠标的浮层接续图标，靠屏幕边缘时整组收进可用区。
func fuseRailRemoveBox(f *fusion, pt ui.Point, n int) mygo.Rectangle {
	p := mygo.Point{X: f.frame.X + int(pt.X), Y: f.frame.Y + int(pt.Y)}
	w := 58
	if n > 1 { // 够放「移除 16 扇」「Remove 16」
		w = 92
	} else if langEN.Load() {
		w = 82
	}
	box := mygo.Rectangle{X: p.X - w/2, Y: p.Y - 50, Width: w, Height: 70}
	return fuseClamp(box, fuseWorkArea(p))
}

func (d *fuseRailDrag) showRemove(a *app, f *fusion, pt ui.Point) {
	if f.win == nil {
		return
	}
	d.remove.show("Toskr Fusion Remove", fuseRailRemoveBox(f, pt, len(d.all)), func(c *ui.Context) {
		a.fuseRailRemoveView(c, d.source, len(d.all))
	})
}

func (a *app) fuseRailRemoveView(c *ui.Context, s *fuseSlot, n int) {
	registerFonts()
	k := tok(c)
	c.Root().Background(ui.Transparent)
	ui.Column(c).Fill().Padding(6, 0, 0, 0).AlignItems(ui.Center).Gap(4).Children(func() {
		ui.Box(c).Height(24).Padding(0, 10).Center().Radius(12).Background(k.card).Border(1, k.floatBorder).
			Shadow(0, 2, 6, -1, k.floatShadowB).Children(func() {
			label := trAs("移除", "Remove")
			if n > 1 {
				label = fmt.Sprintf(trAs("移除 %d 扇", "Remove %d"), n)
			}
			text(c, label, 12, 16, 600, k.fg).SingleLine()
		})
		if a.shadeHides(s) {
			ui.Box(c).Size(30, 30).Center().Radius(rr(8)).Background(k.card).Border(1, k.floatBorder).Children(func() { licon(c, "eye-off", 16, k.muted) })
		} else if img := a.appIcon(s.Bundle); img != nil {
			ui.Image(c, img).Size(32, 32)
		} else {
			// 图标异步载入，指针不动时浮窗也要能从首字换回图标。
			c.After(150 * time.Millisecond)
			ui.Box(c).Size(30, 30).Center().Radius(rr(8)).Background(k.card).Border(1, k.floatBorder).Children(func() {
				text(c, runesPrefix(s.App, 1), 15, 18, 600, k.fg)
			})
		}
	})
}
