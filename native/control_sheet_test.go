package main

import (
	"image"
	"image/draw"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
)

// 控件状态总图：常用控件的平常 / 悬停 / 按下 / 不可用摆在一张图上，浅、深、Platinum 各一张。改了公共样式先看它：
//
//	TOSKR_SHOT_DIR=/tmp/shots ../script/test-native.sh -run TestControlSheet
//
// 每格是一扇单独的小窗（一扇窗只有一个指针，一次只能停在一个控件上），画好再拼起来。
// 「不可用」只画应用里真有的：控件自己收 disabled 的直接传，由调用处变淡的照那一处写；没有的写「没有」。
// 新加公共控件时在 controlRows 里补一行。

const (
	sheetName = 190 // 左边控件名那一列的宽
	sheetCell = 250 // 每种状态一列的宽
	sheetHead = 40
)

const (
	stRest = iota
	stHover
	stPress
	stOff
	stCount
)

type controlRow struct {
	name, fn string  // 控件名、函数名
	h        float32 // 行高，0 = 44
	x        float32 // 指针停在格子里的横坐标，0 = 24
	draw     func(c *ui.Context, k tokens, s settingsTokens, off bool)
	off      bool                                              // 应用里有「不可用」的样子
	shot     func(t *testing.T, dark bool, st int) image.Image // 不能单独画的（菜单项、气泡）自己出图
}

func controlRows(a *app) []controlRow {
	faded := func(e ui.Element, off bool, v float32) {
		if off {
			e.Opacity(v)
		}
	}
	one, two, sw, on := 0, 0, true, false
	field, form := "", ""
	return []controlRow{
		{name: "主按钮 · 蓝底", fn: "primaryButton", draw: func(c *ui.Context, k tokens, s settingsTokens, _ bool) {
			primaryButton(c, k, "b", "开始专注")
		}},
		{name: "主按钮 · 占满一行", fn: "pfPrimary", draw: func(c *ui.Context, k tokens, s settingsTokens, _ bool) {
			pfPrimary(c, k, "b", "替换并发送")
		}},
		{name: "主按钮 · 操作坞", fn: "dockPrimary", off: true, draw: func(c *ui.Context, k tokens, s settingsTokens, off bool) {
			faded(dockPrimary(c, k, "", "保存 ⌘⏎"), off, 0.5) // detailDock：正文为空时
		}},
		{name: "主按钮 · 确认框", fn: "confirmButton", draw: func(c *ui.Context, k tokens, s settingsTokens, _ bool) {
			confirmButton(c, k, "b", "删除", "⌘⏎", true, k.danger)
		}},
		{name: "次按钮 · 确认框", fn: "confirmButton", draw: func(c *ui.Context, k tokens, s settingsTokens, _ bool) {
			confirmButton(c, k, "b", "取消", "esc", false, k.danger)
		}},
		{name: "次按钮 · 设置", fn: "button", draw: func(c *ui.Context, k tokens, s settingsTokens, _ bool) {
			button(c, s, "选择文件夹…")
		}},
		{name: "次按钮 · 预检", fn: "pfButton", draw: func(c *ui.Context, k tokens, s settingsTokens, _ bool) {
			pfButton(c, k, "b", "全部替换", "", false, false)
		}},
		{name: "次按钮 · 带图标", fn: "actionButton", off: true, draw: func(c *ui.Context, k tokens, s settingsTokens, off bool) {
			actionButton(c, k, s, "copy", "复制", true, off)
		}},
		{name: "次按钮 · 操作坞", fn: "dockButton", draw: func(c *ui.Context, k tokens, s settingsTokens, _ bool) {
			dockButton(c, k, "", "处理", false)
		}},
		{name: "次按钮 · 小号", fn: "reviewBtn", h: 36, draw: func(c *ui.Context, k tokens, s settingsTokens, _ bool) {
			reviewBtn(c, k, "b", "采纳")
		}},
		{name: "文字链接", fn: "reviewLink", h: 36, draw: func(c *ui.Context, k tokens, s settingsTokens, _ bool) {
			reviewLink(c, k, "b", "全部保留")
		}},
		{name: "图标钮 · 面板", fn: "iconButton", draw: func(c *ui.Context, k tokens, s settingsTokens, _ bool) {
			a.iconButton(c, k, "search", 28, 16, "")
		}},
		{name: "图标钮 · 行内", fn: "ghostIconButton", h: 36, draw: func(c *ui.Context, k tokens, s settingsTokens, _ bool) {
			ghostIconButton(c, k, "b", "pencil", "编辑", 22, 13, false, true)
		}},
		{name: "图标钮 · 删除", fn: "ghostIconButton", h: 36, draw: func(c *ui.Context, k tokens, s settingsTokens, _ bool) {
			ghostIconButton(c, k, "b", "trash-2", "删除", 22, 13, true, true)
		}},
		{name: "图标钮 · 已打开", fn: "toggleIconButton", h: 36, draw: func(c *ui.Context, k tokens, s settingsTokens, _ bool) {
			a.toggleIconButton(c, k, "pin", "", true)
		}},
		{name: "开关 · 开", fn: "toggle", off: true, draw: func(c *ui.Context, k tokens, s settingsTokens, off bool) {
			box := ui.Box(c)
			faded(box, off, 0.5) // firewallCategories：总开关关着时，整格一起变淡
			box.Children(func() { toggle(c, s, &sw) })
		}},
		{name: "开关 · 关", fn: "toggle", off: true, draw: func(c *ui.Context, k tokens, s settingsTokens, off bool) {
			box := ui.Box(c)
			faded(box, off, 0.5)
			box.Children(func() { toggle(c, s, &on) })
		}},
		{name: "分段", fn: "segmented", x: 72, draw: func(c *ui.Context, k tokens, s settingsTokens, _ bool) {
			segmented(c, k, &one, "编号", "空一行")
		}},
		{name: "分段 · 小号", fn: "miniSegmented", x: 58, h: 36, draw: func(c *ui.Context, k tokens, s settingsTokens, _ bool) {
			miniSegmented(c, k, []string{"m", "y"}[two], [][2]string{{"m", "按月"}, {"y", "按年"}})
		}},
		{name: "下拉", fn: "ruleSelect", off: true, h: 48, draw: func(c *ui.Context, k tokens, s settingsTokens, off bool) {
			ruleSelect(c, k, s, "b", []opt{{"a", "粘贴后按回车"}}, "a", off, func(string) {})
		}},
		{name: "输入框 · 设置", fn: "textField", h: 48, draw: func(c *ui.Context, k tokens, s settingsTokens, _ bool) {
			textField(c, k, s, &field, 196, "分组名", false)
		}},
		{name: "输入框 · 表单", fn: "formInput", draw: func(c *ui.Context, k tokens, s settingsTokens, _ bool) {
			formInput(c, k, &form, "服务名")
		}},
		{name: "菜单项", fn: "panelMenu", shot: a.sheetMenuItem},
		{name: "标签 · 可选项", fn: "optionChip", h: 36, draw: func(c *ui.Context, k tokens, s settingsTokens, _ bool) {
			optionChip(c, k, "b", "明天", false)
		}},
		{name: "标签 · 已选", fn: "optionChip", h: 36, draw: func(c *ui.Context, k tokens, s settingsTokens, _ bool) {
			optionChip(c, k, "b", "明天", true)
		}},
		{name: "标签 · 筛选", fn: "toggleChip", h: 36, draw: func(c *ui.Context, k tokens, s settingsTokens, _ bool) {
			toggleChip(c, k, "今天", false)
		}},
		{name: "标签 · 胶囊", fn: "pillChip", h: 36, draw: func(c *ui.Context, k tokens, s settingsTokens, _ bool) {
			pillChip(c, k, "b", "", "逐条整理", "", false)
		}},
		{name: "气泡", fn: "hudBubbleView", h: 96, shot: a.sheetBubble},
	}
}

// sheetWin 开一扇 2 倍清晰度的小窗：细线和淡影在 1 倍图上看不准。
func sheetWin(view func(*ui.Context), w, h int, dark bool) *ui.Tester {
	tt := ui.NewTester(view, w, h)
	tt.SetScale(2)
	settled(tt, dark)
	return tt
}

// sheetAct 把指针停上去或按住，等颜色过渡完；悬停提示要半秒才出来，不等到那时。
func sheetAct(tt *ui.Tester, st int, x, y float32) image.Image {
	switch st {
	case stHover:
		tt.Move(x, y)
	case stPress:
		tt.Press(x, y)
	}
	tt.Frame()
	tt.Advance(300 * time.Millisecond)
	tt.Frame()
	return tt.Image()
}

func (a *app) sheetMenuItem(t *testing.T, dark bool, st int) image.Image {
	a.menuOpen, a.menuOpenAt, a.menuCur, a.menuHover = true, time.Time{}, 0, hoverHold{}
	defer func() { a.menuOpen = false }()
	tt := sheetWin(a.panelView, 360, 720, dark)
	r, ok := tt.Find("紧凑列表")
	if !ok {
		t.Fatalf("菜单里没有「紧凑列表」：%v", tt.Texts())
	}
	return crop(sheetAct(tt, st, r.X+8, r.Y+r.H/2), 360, r.X-2, r.Y-1, r.W+4, r.H+2) // 只裁这一行，不带上下两条
}

func (a *app) sheetBubble(t *testing.T, dark bool, st int) image.Image {
	a.hudKind, a.hudText, a.hudUndo = "info", "已删除 2 条", func() {}
	defer func() { a.hudText, a.hudUndo = "", nil }()
	tt := sheetWin(a.hudView, hudW, hudH+28, dark)
	r, ok := tt.Find("撤销")
	if !ok {
		t.Fatalf("气泡里没有「撤销」：%v", tt.Texts())
	}
	return crop(sheetAct(tt, st, r.X+r.W/2, r.Y+r.H/2), hudW, 6, 0, sheetCell, 94)
}

// crop 按 pt 从宽 w pt 的画面里裁一块。
func crop(img image.Image, w int, x, y, cw, ch float32) image.Image {
	s := float32(img.Bounds().Dx()) / float32(w)
	return img.(*image.RGBA).SubImage(image.Rect(int(x*s), int(y*s), int((x+cw)*s), int((y+ch)*s)))
}

func TestControlSheet(t *testing.T) {
	if shotPath("") == "" {
		t.Skip("set TOSKR_SHOT_DIR")
	}
	old := curScheme
	t.Cleanup(func() { curScheme = old })
	for _, v := range []struct {
		name, scheme string
		dark         bool
	}{{"light", old, false}, {"dark", old, true}, {"platinum", "platinum", false}} {
		curScheme = v.scheme
		a, _ := testApp(t, "一条笔记")
		rows := controlRows(a)
		total := float32(sheetHead + 12)
		for i := range rows {
			if rows[i].h == 0 {
				rows[i].h = 44
			}
			if rows[i].x == 0 {
				rows[i].x = 24
			}
			total += rows[i].h
		}
		out := sheetWin(func(c *ui.Context) { sheetFrame(c, rows) }, sheetName+sheetCell*stCount, int(total), v.dark).Image()
		scale := out.Bounds().Dx() / (sheetName + sheetCell*stCount)
		y := float32(sheetHead)
		for _, r := range rows {
			for st := range stCount {
				if st == stOff && !r.off {
					continue
				}
				var img image.Image
				if r.shot != nil {
					img = r.shot(t, v.dark, st)
				} else {
					cell := sheetWin(func(c *ui.Context) {
						k := tok(c)
						ui.Row(c).Fill().Padding(0, 12).AlignItems(ui.Center).Children(func() { r.draw(c, k, stok(c), st == stOff) })
					}, sheetCell, int(r.h)-1, v.dark) // 留 1pt 给分隔线
					img = sheetAct(cell, st, r.x, r.h/2)
				}
				at := image.Pt((sheetName+sheetCell*st)*scale, int(y)*scale+(int(r.h)*scale-img.Bounds().Dy()+scale)/2) // 上面 1pt 是分隔线
				if r.shot != nil {
					at.X += 6 * scale
				}
				draw.Draw(out, img.Bounds().Sub(img.Bounds().Min).Add(at), img, img.Bounds().Min, draw.Over)
			}
			y += r.h
		}
		save(t, shotPath("control-sheet-"+v.name+".png"), out)
	}
}

// sheetFrame 画表头、控件名、分隔线和「没有」，控件本身另外画了贴上来。
func sheetFrame(c *ui.Context, rows []controlRow) {
	k := tok(c)
	ui.Column(c).Fill().Children(func() {
		ui.Row(c).Height(sheetHead).AlignItems(ui.Center).Children(func() {
			ui.Box(c).Width(sheetName)
			for _, s := range []string{"平常", "悬停", "按下", "不可用"} {
				ui.Box(c).Width(sheetCell).Padding(0, 12).Children(func() { text(c, s, 11, 16, 500, k.muted) })
			}
		})
		for _, r := range rows {
			ui.Row(c).Height(r.h).BorderWidth(1, 0, 0, 0).BorderColor(k.inputBorder).AlignItems(ui.Center).Children(func() {
				ui.Column(c).Width(sheetName).Padding(0, 0, 0, 16).Children(func() {
					text(c, r.name, 12, 16, 500, k.fg).SingleLine()
					text(c, r.fn, 9, 12, 400, k.muted).Font(fontMono).SingleLine()
				})
				ui.Box(c).Width(sheetCell * stOff)
				if !r.off {
					ui.Box(c).Width(sheetCell).Padding(0, 12).Children(func() { text(c, "没有", 11, 16, 400, k.muted.Alpha(0.6)) })
				}
			})
		}
	})
}
