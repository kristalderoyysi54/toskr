package main

import (
	"fmt"
	"slices"

	"github.com/egoist/mygo/ui"

	"github.com/toskr/native/internal/shot"
)

// 再截一次同一块：遮罩上用虚线标出上次出图的范围，按 R 直接选中，改前改后两张图一样大。
// 只记在内存里；那块屏换了位置、大小或分辨率就不算数。

type shotLast struct {
	display  shot.Rect // 哪块屏（全局 pt）
	pxW, pxH int
	sel      shot.Rect // 屏内 pt
	solo     bool      // 上次是单击窗口选的：再截时也只截那扇窗口自己
}

func (d *shotDisplay) bounds() shot.Rect { return shot.Rect{X: d.X, Y: d.Y, W: d.W, H: d.H} }

// keepShotArea：用这个选区出了图（存入、发送、钉图、另存为、转标注窗、长截屏）。取消的不记。
func (a *app) keepShotArea(d *shotDisplay) {
	if d.ed.sel != nil {
		a.shotLast = &shotLast{d.bounds(), d.pxW, d.pxH, *d.ed.sel, d.ed.soloAt(*d.ed.sel) != nil}
	}
}

// lastShotArea：上次的范围在这块屏上就返回它。
func (a *app) lastShotArea(d *shotDisplay) (shot.Rect, bool) {
	l := a.shotLast
	if l == nil || l.display != d.bounds() || l.pxW != d.pxW || l.pxH != d.pxH {
		return shot.Rect{}, false
	}
	return l.sel, true
}

// shotAgain：R——选中上次的范围。键盘可能在另一块屏的遮罩上，所以各屏都找一遍。
func (a *app) shotAgain() {
	if a.shotHasSelection() {
		return
	}
	for _, d := range a.shot.displays {
		if r, ok := a.lastShotArea(d); ok {
			d.ed.sel = &r
			if a.shotLast.solo { // 重开过的窗口编号会变，按位置认
				a.pickSolo(d, slices.IndexFunc(d.windows, func(w shot.Rect) bool {
					w, ok := shot.ClipToScreen(w, d.W, d.H)
					return ok && w == r
				}))
			}
			if d.win != nil {
				d.win.Focus()
				d.win.Invalidate()
			}
			return
		}
	}
}

// shotAgainHint：上次范围的虚线框和「上次 1280 × 720 · 按 R」。开始框选、已经有选区时不画；
// 刚清空了标注时也不画，那里写着怎么找回标注。active 是悬停窗口，它的尺寸标签在左上角，说明避开它。
func (a *app) shotAgainHint(c *ui.Context, d *shotDisplay, active *shot.Rect) {
	e := &d.ed
	r, ok := a.lastShotArea(d)
	if !ok || e.drag != nil || e.cleared != nil || a.shotHasSelection() {
		return
	}
	ui.Box(c).Absolute().Left(f32(r.X)).Top(f32(r.Y)).Size(f32(r.W), f32(r.H)).PassThrough().Draw(func(p *ui.Painter, b ui.Rect) {
		p.Stroke(b, gray(0, 0.5), 0, 1.5) // 白线的空档里是深色：白底、黑底上都看得见
		p.StrokeDashed(b, colWhite, 0, 1.5)
	})
	x, top := max(min(r.X, d.W-190), 0), r.Y-shotNoticeH-4
	for _, y := range []float64{top, r.Y + 6, r.Y + 30} {
		if top = y; y >= 0 && (active == nil || x > active.X+100 || active.X > x+190 || y > shotSizeTop(*active)+20 || shotSizeTop(*active) > y+shotNoticeH) {
			break
		}
	}
	px := shot.ToPixelRect(r, d.sx, d.sy, float64(d.pxW), float64(d.pxH))
	ui.Row(c).Absolute().Left(f32(x)).Top(f32(top)).Height(shotNoticeH).Padding(0, 8).Gap(5).AlignItems(ui.Center).Radius(rr(8)).Background(gray(0, 0.75)).
		IgnoreInput(true).Children(func() { // 不用 PassThrough：它只让这一行自己穿透，里面的字照样接走按下
		text(c, fmt.Sprintf(trAs("上次 %d × %d · 按", "Last %d × %d · press"), int(px.W), int(px.H)), 11, 16, 400, colWhite).FontFeatures("tnum").SingleLine()
		shotKeycap(c, "R")
	})
}

// shotSizeTop：选区 / 悬停窗口的尺寸标签写在上沿外面，放不下就写在里面。
func shotSizeTop(r shot.Rect) float64 {
	if r.Y >= 26 {
		return r.Y - 24
	}
	return r.Y + 4
}

// shotKeycap：遮罩黑底提示里的小键帽。
func shotKeycap(c *ui.Context, key string) {
	text(c, key, 9, 12, 500, gray(1, 0.8)).SingleLine().Padding(0, 3).Radius(3).Background(gray(1, 0.14)).Border(1, gray(1, 0.18))
}
