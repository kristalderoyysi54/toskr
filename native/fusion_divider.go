package main

import (
	"math"

	"github.com/egoist/mygo"
	"github.com/egoist/mygo/ui"
)

const fuseDivider = "divider"

// 用实际间隙的中点，终端按字符对齐后手柄和鼠标命中区仍在同一位置。
func (f *fusion) dividerRect() mygo.Rectangle {
	l, r := f.split.frames[0], f.split.frames[1]
	center := int(math.Round((l.X+l.W+r.X)/2)) - f.frame.X
	stage := fuseStage(f.frame.Width, f.frame.Height)
	return mygo.Rectangle{X: center - fuseSplitGap/2, Y: stage.Y, Width: fuseSplitGap, Height: stage.Height}
}

func (a *app) fuseDividerView(c *ui.Context, f *fusion) {
	r := f.dividerRect()
	active := f.resize != nil && f.resize.edge == fuseDivider
	b := ui.Box(c).Absolute().Left(float32(r.X)).Top(float32(r.Y)).Size(float32(r.Width), float32(r.Height)).
		Key("fusion-divider").Label(trAs("调整左右窗口宽度", "Resize split windows")).Cursor(ui.CursorResizeEW).Center()
	ink := fuseInkOn(a.fuseTintOf(tok(c))).fg
	line, grip := ink.Alpha(.14), ink.Alpha(.52)
	if active || f.resize == nil && b.Hovered() {
		accent := stok(c).primary
		line, grip = accent.Alpha(.48), accent
		if active {
			line = accent.Alpha(.8)
		}
	}
	b.Children(func() { // 悬停、拖动时颜色渐变过去
		fadeColor(ui.Box(c).Absolute().Top(0).Bottom(0).Left(2.5).Width(1).PassThrough(), "line", line, tweenControl)
		fadeColor(ui.Box(c).Size(3, 36).Radius(1.5).PassThrough(), "grip", grip, tweenControl)
	})
	a.fuseResizeInput(b, f, fuseDivider)
	if active {
		pct := int(math.Round(100 * f.split.frames[0].W / (f.stage.W - fuseSplitGap)))
		ui.Box(c).Absolute().Bottom(fusePad+14).Left(float32(r.X+r.Width/2-52)).Size(104, 26).Radius(13).
			Background(ui.RGBA(28, 29, 33, 220)).Center().PassThrough().Key("fusion-ratio").Transition(fusePillTr(c)).Children(func() {
			text(c, itoa(pct)+"%  ·  "+itoa(100-pct)+"%", 12, 16, 600, ui.RGB(255, 255, 255)).FontFeatures("tnum")
		})
	}
}
