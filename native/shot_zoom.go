package main

import (
	"fmt"
	"math"

	"github.com/egoist/mygo/ui"
)

// 编辑窗的放大与平移：⌘+ / ⌘− 换档，⌘0 适合宽度，触控板捏合和 ⌘ 滚轮以指针处为中心，按住空格拖动。

const (
	longPad     = 16.0 // 图片四周的留白
	longZoomMin = 0.1
	longZoomMax = 4.0
)

var longZoomSteps = []float64{0.5, 1, 2, 4}

// pageLeft：倍率 z 时图片左缘在内容里的位置（窄于窗口时居中）。
func (le *longEditor) pageLeft(z float64) float64 { return max(longPad, (le.viewW-le.d.W*z)/2) }

// zoomTo：换到倍率 z，视口里 (vx, vy) 处的内容不动。
func (le *longEditor) zoomTo(z, vx, vy float64) {
	z = min(max(z, longZoomMin), longZoomMax)
	ix, iy := (vx+float64(le.scroll.X)-le.pageLeft(le.z))/le.z, (vy+float64(le.scroll.Y)-longPad)/le.z
	le.zoom, le.z = z, z
	le.scroll.X, le.scroll.Y = f32(max(0, le.pageLeft(z)+ix*z-vx)), f32(max(0, longPad+iy*z-vy))
}

func (le *longEditor) zoomCenter(z float64) { le.zoomTo(z, le.viewW/2, le.viewH/2) }

func (le *longEditor) zoomFit() { le.zoom, le.scroll.X = 0, 0 }

// zoomKeys：⌘+ / ⌘− 到下一档，⌘0 回到适合宽度。
func (le *longEditor) zoomKeys(c *ui.Context) bool {
	switch {
	case c.Shortcut(ui.Cmd, ui.KeyEqual) || c.Shortcut(ui.Cmd|ui.Shift, ui.KeyEqual):
		for _, z := range longZoomSteps {
			if z > le.z+0.005 {
				le.zoomCenter(z)
				break
			}
		}
	case c.Shortcut(ui.Cmd, ui.KeyMinus):
		for i := len(longZoomSteps) - 1; i >= 0; i-- {
			if z := longZoomSteps[i]; z < le.z-0.005 {
				le.zoomCenter(z)
				break
			}
		}
	case c.Shortcut(ui.Cmd, ui.Key0):
		le.zoomFit()
	default:
		return false
	}
	return true
}

// zoomInput：视口上的捏合与 ⌘ 滚轮；其余滚动照旧。
func (le *longEditor) zoomInput(ev ui.InputEvent) bool {
	f := float64(ev.Scale)
	switch {
	case ev.Kind == ui.InputZoom && f > 0:
	case ev.Kind == ui.InputScroll && ev.Mods&ui.Cmd != 0:
		f = math.Exp(-float64(ev.DY) * 0.005)
	default:
		return false
	}
	if !le.dragging() {
		le.zoomTo(le.z*f, float64(ev.X), float64(ev.Y))
	}
	return true
}

// panInput：按住空格时拖动是平移。返回 true = 这一下归平移。
func (le *longEditor) panInput(ev ui.InputEvent) bool {
	// 局部坐标按上一帧的滚动量算，减掉它就是视口里的位置
	x, y := ev.X-le.laidX, ev.Y-le.laidY
	switch ev.Kind {
	case ui.InputKeyDown, ui.InputKeyUp:
		if ev.Key != ui.KeySpace {
			return false
		}
		le.pan = ev.Kind == ui.InputKeyDown
		return true
	case ui.InputPointerDown:
		if !le.pan || ev.Button != 0 {
			return false
		}
		le.panFrom = &[4]float32{x, y, le.scroll.X, le.scroll.Y}
		return true
	case ui.InputPointerMove:
		if g := le.panFrom; g != nil {
			le.scroll.X, le.scroll.Y = max(0, g[2]-(x-g[0])), max(0, g[3]-(y-g[1]))
			return true
		}
	case ui.InputPointerUp:
		if le.panFrom != nil {
			le.panFrom = nil
			return true
		}
	}
	return false
}

// longZoomButton：顶栏的显示比例，点开选档。
func (a *app) longZoomButton(c *ui.Context, le *longEditor, pal shotPalette) {
	label := fmt.Sprintf("%d%%", max(1, int(math.Round(le.z*100))))
	b := ui.Row(c).Height(22).Padding(0, 4, 0, 6).Gap(2).Radius(rr(6)).AlignItems(ui.Center).Shrink(0).Key("long-zoom").Role(ui.RoleButton).Label(trAs("显示比例", "Zoom"))
	col := hoverLink(b, pal.k)
	b.Children(func() {
		text(c, label, 11, 16, 400, col).Font(fontMono).FontFeatures("tnum").SingleLine()
		licon(c, "chevron-down", 10, col)
	})
	a.shotTipTarget(c, le.d, b, trAs("显示比例 ⌘+ / ⌘−", "Zoom ⌘+ / ⌘−"))
	b.Menu(func(m *ui.Menu) {
		for _, z := range longZoomSteps {
			if m.Item(fmt.Sprintf("%d%%", int(z*100))).Radio(le.zoom == z).Chosen() {
				le.zoomCenter(z)
			}
		}
		m.Separator()
		if m.Item(trAs("适合宽度", "Fit width")).Radio(le.zoom == 0).Chosen() {
			le.zoomFit()
		}
	})
}
