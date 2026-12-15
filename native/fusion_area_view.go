package main

import (
	"github.com/egoist/mygo/ui"
	"github.com/toskr/native/internal/store"
)

// 只为区域提醒统一分组和间距。短面板给实时预览和动作选择留出空间。
func fuseEditorCard(c *ui.Context, k tokens, r *store.FusionRule, key string, body func()) {
	if r.Kind != fuseArea {
		todayCard(c, k, key, body)
		return
	}
	pad, gap := float32(10), float32(8)
	if _, h := c.Size(); h < 560 {
		pad, gap = 7, 5
	}
	ui.Column(c).FillWidth().Padding(pad, 10).Gap(gap).Radius(rr(12)).Background(k.card).Border(1, k.inputBorder.Alpha(.6)).Key(key).Children(body)
}

func fuseAreaHeading(c *ui.Context, k tokens, icon, title string) {
	col := fuseBlue(k)
	ui.Box(c).Size(22, 22).Shrink(0).Center().Radius(rr(6)).Background(col.Alpha(.1)).Children(func() {
		licon(c, icon, 15, col)
	})
	text(c, title, 13, 18, 600, k.fg).SingleLine().Grow(1).Basis(0)
}

func fuseAreaLink(c *ui.Context, k tokens, key, icon, label string) bool {
	b := ui.Row(c).Height(24).Padding(0, 5).Gap(4).AlignItems(ui.Center).Radius(rr(6)).Key(key).Role(ui.RoleButton).Label(label)
	col := fuseBlue(k)
	if b.Hovered() {
		b.Background(col.Alpha(.09))
	}
	b.Children(func() {
		licon(c, icon, 13, col)
		text(c, label, 11, 16, 550, col).SingleLine()
	})
	return b.Clicked()
}
