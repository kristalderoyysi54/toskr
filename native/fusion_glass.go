package main

import (
	"sync/atomic"

	"github.com/egoist/mygo/ui"

	"github.com/toskr/native/internal/diag"
)

// fuseGlass 是融合里浮在应用窗口上面的底：总览和展开的主面板。系统液态玻璃加一层半透明面板色，
// 样式和浓度取自设置里的「毛玻璃背景」「内容底色浓度」，和主面板平时一样，只有清透档加浓（fuseClearThrough）。系统玻璃模糊的是这扇窗后面的真实窗口。
// 以下情况用不透明的主题色：没有系统玻璃（macOS 26 以前、减少透明度）、玻璃设为「无」、不透明主题。
// 融合里的弹窗（单页卡片、悬停卡、分段条、介绍卡）和所有提示气泡不用玻璃：试过，玻璃看不明显（用户 2026-12-22），一律实底。
type fuseGlass struct {
	on           bool
	style        int
	tint, opaque ui.Color
	name         string
	logged       *atomic.Bool // 记一次系统玻璃是否生效
}

// fuseClearThrough：清透几乎不模糊，压在应用的文字上字会混在一起，透出来的只留这么多（用户 2026-12-22）。
// 默认浓度 0.62 → 0.86，仍随设置变；平时的主面板是整窗材质，不经过这里，不变。
const fuseClearThrough = 0.37

func (a *app) fuseGlass(k tokens, name string, logged *atomic.Bool) fuseGlass {
	g := fuseGlass{opaque: ui.RGB(k.window.R, k.window.G, k.window.B), name: name, logged: logged}
	st := a.store.Settings()
	if k.th.Opaque() || st.Glass == "none" {
		return g
	}
	g.on = true
	if st.Glass == "clear" {
		g.style = 1
	}
	alpha := st.PanelAlpha()
	if g.style == 1 {
		alpha = 1 - (1-alpha)*fuseClearThrough
	}
	g.tint = k.window.Alpha(float32(alpha / 0.62)) // Alpha 是相乘，k.window 自带 0.62
	return g
}

func (g fuseGlass) NativeGlass() (ui.NativeGlassSpec, bool) {
	return ui.NativeGlassSpec{Style: g.style}, g.on
}

func (g fuseGlass) PaintMaterial(p *ui.Painter, box ui.Rect, radii [4]float32) {
	native := p.NativeGlassSupported() && !p.Preferences().ReduceTransparency
	if g.on && g.logged.CompareAndSwap(false, true) {
		diag.Push("玻璃: %s 系统玻璃=%t（支持=%t 减少透明度=%t）", g.name, native, p.NativeGlassSupported(), p.Preferences().ReduceTransparency)
	}
	if g.on && native {
		p.Hole(box, radii) // 系统玻璃从这里透上来
		p.Fill(box, g.tint, radii[0])
		return
	}
	p.Fill(box, g.opaque, radii[0])
}

// 会滑动的底要拆成两层：系统玻璃当场就位，画的内容晚一帧才上屏（2026-12-22 真窗口实测），同一个元素滑起来
// 左缘会露出一条没上色的玻璃。fuseGlassPlace 只放系统玻璃（用上一帧的位置），fuseGlassFill 只画色层。
type (
	fuseGlassPlace struct{ fuseGlass }
	fuseGlassFill  struct{ fuseGlass }
)

func (fuseGlassPlace) PaintMaterial(*ui.Painter, ui.Rect, [4]float32) {}
func (fuseGlassFill) NativeGlass() (ui.NativeGlassSpec, bool)         { return ui.NativeGlassSpec{}, false }
