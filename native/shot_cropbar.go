package main

import (
	"github.com/egoist/mygo/ui"

	"github.com/toskr/native/internal/shot"
)

// 标注图片窗的裁剪辅助（用户 2026-12-03 选做）：比例锁定、方向键微调、向图片边缘与中线吸附。

// cropSnapPx：吸附距离（屏幕 px，按显示倍率换算成图片 pt）。
const cropSnapPx = 6

var cropRatios = []struct {
	label string
	ratio float64 // 宽 / 高，0 = 自由
}{{"自由", 0}, {"1:1", 1}, {"4:3", 4.0 / 3}, {"3:4", 3.0 / 4}, {"16:9", 16.0 / 9}, {"9:16", 9.0 / 16}}

// setCropRatio：选比例后把框收成该比例里最大的一块（以当前框为界、居中）；没裁过时以整张图为界。
func (le *longEditor) setCropRatio(ratio float64) {
	le.cropRatio = ratio
	if ratio <= 0 {
		return
	}
	next := shot.FitRatio(le.cropRect(), ratio)
	le.crop = &next
}

// cropDragTo：拖动裁剪框——框内平移、手柄缩放（锁定比例时等比），平移与自由缩放带吸附。
func (le *longEditor) cropDragTo(x, y float64) {
	g, d := le.cropDrag, le.d
	tol := cropSnapPx / le.z
	var next shot.Rect
	switch {
	case g.handle == "": // 框内按下：整体平移，尺寸不变、贴边停住
		next, le.cropGuides = shot.CropSnapMove(shot.MoveRect(g.orig, x-g.x, y-g.y, d.W, d.H), d.W, d.H, tol)
	case le.cropRatio > 0:
		next, le.cropGuides = shot.ResizeRatio(g.orig, g.handle, x-g.x, y-g.y, le.cropRatio, d.W, d.H, shot.LongMinCrop), shot.SnapGuides{}
	default:
		r := shot.ResizeRect(g.orig, g.handle, x-g.x, y-g.y, d.W, d.H)
		if r.W < shot.LongMinCrop || r.H < shot.LongMinCrop {
			return
		}
		next, le.cropGuides = shot.CropSnapResize(r, g.handle, d.W, d.H, tol, shot.LongMinCrop)
	}
	le.crop = &next
}

// longCropKeys：裁剪时方向键把框挪 1pt，按住 ⇧ 挪 10pt。没裁过（整张）时不接管。
func (le *longEditor) longCropKeys(c *ui.Context) bool {
	if !le.cropping || le.crop == nil {
		return false
	}
	for _, k := range []struct {
		key    ui.Key
		dx, dy float64
	}{{ui.KeyLeft, -1, 0}, {ui.KeyRight, 1, 0}, {ui.KeyUp, 0, -1}, {ui.KeyDown, 0, 1}} {
		step := 0.0
		if c.Shortcut(0, k.key) {
			step = 1
		} else if c.Shortcut(ui.Shift, k.key) {
			step = 10
		}
		if step > 0 {
			next := shot.MoveRect(*le.crop, k.dx*step, k.dy*step, le.d.W, le.d.H)
			le.crop = &next
			return true
		}
	}
	return false
}

// longCropRow：裁剪时顶栏下的一行——比例分段 + 操作提示。
func (a *app) longCropRow(c *ui.Context, le *longEditor, pal shotPalette) {
	ui.Row(c).Gap(10).Height(28).Padding(0, 4).AlignItems(ui.Center).Children(func() {
		ui.Row(c).Padding(2).Gap(2).Radius(rr(8)).Background(pal.accent).Shrink(0).Children(func() {
			for _, r := range cropRatios {
				on := r.ratio == le.cropRatio
				label := tr(r.label)
				b := ui.Box(c).Height(20).Padding(0, 8).Radius(rr(6)).Center().Key("ratio-" + r.label).Role(ui.RoleButton).Label(tr("裁剪比例 ") + label)
				col, weight := pal.muted, 500
				switch {
				case on:
					b.Background(pal.surface).Shadow(0, 1, 2, 0, pal.k.floatShadowA)
					col, weight = pal.fg, 600
				case b.Hovered():
					b.Background(pal.hover)
					col = pal.fg
				}
				b.Children(func() { text(c, label, 11, 14, weight, col).FontFeatures("tnum").SingleLine() })
				if b.Clicked() {
					le.setCropRatio(r.ratio)
				}
			}
		})
		text(c, tr("拖动框内移动 · 方向键微调，⇧ 每次 10"), 11, 16, 400, pal.muted).SingleLine().Shrink(1)
	})
}

// paintCropGuides：拖动中吸住时画参考线（贯穿整张图）。
func (le *longEditor) paintCropGuides(p *ui.Painter, r ui.Rect, col ui.Color) {
	if le.cropDrag == nil {
		return
	}
	for _, x := range le.cropGuides.X {
		p.Fill(ui.Rect{X: f32(x*le.z) - 0.5, W: 1, H: r.H}, col, 0)
	}
	for _, y := range le.cropGuides.Y {
		p.Fill(ui.Rect{Y: f32(y*le.z) - 0.5, W: r.W, H: 1}, col, 0)
	}
}
