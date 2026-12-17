package main

import (
	"github.com/egoist/mygo/ui"
)

// 规则编辑页是一页平铺：每段只是一列，段与段之间的细线由外层的 fuseSections 画，不再一段一张卡
// （区域提醒 2026-12-16；提问补全、记住约定、续接、终端规则 2026-12-17 跟上）。短面板给实时预览和动作选择留出空间。
func fuseEditorCard(c *ui.Context, k tokens, key string, body func()) {
	gap := float32(8)
	if _, h := c.Size(); h < 560 {
		gap = 5
	}
	ui.Column(c).FillWidth().Padding(0, 2).Gap(gap).Key(key).Children(body)
}

// fuseSections：放平铺段落的外层列，段与段之间画一条细线（首段之上、末段之下不画）。
func fuseSections(c *ui.Context, k tokens, col ui.Element) ui.Element {
	gap := float32(17)
	if _, h := c.Size(); h < 560 {
		gap = 11
	}
	return col.Gap(gap).Dividers(1, k.inputBorder.Alpha(.6))
}

// 段标题只用字重区分，不加图标底块。
func fuseAreaHeading(c *ui.Context, k tokens, title string) {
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
