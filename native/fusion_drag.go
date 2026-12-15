package main

import (
	"time"

	"github.com/egoist/mygo"
	"github.com/egoist/mygo/ui"

	"github.com/toskr/native/internal/diag"
	"github.com/toskr/native/internal/macos"
)

// 拖进来：没开融合时拖到 Toskr 面板上，开着时还可以拖到左轨、中央或右侧。
//
// 别的应用的窗口被拖动，我们收不到任何事件。所以只在按着鼠标键、且有落点的时候，每拍（0.1 秒）看一眼窗口服务器：
// 按下那一刻记下别的应用的窗口各在哪，之后位置变了、大小没变的那个就是被拖着的；两侧要等两拍，中央要等停稳。
// 没按鼠标键、或面板不在屏上时什么都不查。

// fuseDrag 是一次按住鼠标期间的状态（a.fdrag）。
type fuseDrag struct {
	down          bool                  // 上一拍按着鼠标键
	snap          map[uint32]macos.Rect // 按下时别的应用的普通窗口各在哪；nil = 这次按下不管（当时没有落点）
	id            uint32                // 认出来的被拖着的窗口；0 = 还没认出
	origin        macos.Rect            // 它按下时的位置：摆进融合后记作它的原位
	group         *fusion               // 手势开始时的融合，切换布局后不沿用这次拖动
	side          fuseDropSide          // 只在同一侧累计停留时间
	hot           int                   // 光标连续几拍停在落点上
	start, anchor mygo.Point            // 开始拖动、进入中央后开始停留时的光标
	since         time.Time
	esc           uint32
	pid           int32
	app, bundle   string
	near, ready   bool
}

type fuseDropSide uint8

const (
	fuseDropNone fuseDropSide = iota
	fuseDropPanel
	fuseDropRail
	fuseDropCenter
)

// over：有窗口被拖到了落点上（提示该出来了）。
func (d *fuseDrag) over() bool { return d.id != 0 && d.hot > 0 }

const (
	fuseDragMin   = 6 // 窗口挪了这么远（pt）才算被拖着
	fuseDropTicks = 2 // 两侧停满两拍（约 0.2 秒）再松手才算
	fuseDropPad   = 6 // 落点比面板外扩一圈
)

func (f *fusion) acceptsDrop() bool {
	return !f.shot && !f.moving() && f.resize == nil && f.park&fuseParkSpace == 0 && len(f.slots) < fuseMaxSlots
}

// 发送、确认和批量选窗期间不能用拖入改变当前目标。
func (a *app) fuseDropBusy() bool {
	return a.fuseGiving || a.deliverBusy || a.batch != nil || len(a.pending) > 0 || len(a.enterAsk) > 0
}

// fuseDropZone：面板所在的位置。融合时收起的侧脊会让开，落点留在外框里；
// 没开融合时面板得在屏上（藏着、贴边滑走了就没有落点）。测试替换。
var fuseDropZone = func(a *app) (mygo.Rectangle, bool) {
	if f := a.fuse; f != nil {
		return a.fusePanelHit(), f.acceptsDrop()
	}
	if a.panel == nil || !a.panel.IsVisible() || a.panelHiding || a.edgeHidden {
		return mygo.Rectangle{}, false
	}
	return a.panel.Bounds(), true
}

func fuseDropHit(z mygo.Rectangle, p mygo.Point) bool {
	return p.X >= z.X-fuseDropPad && p.X < z.X+z.Width+fuseDropPad && p.Y >= z.Y-fuseDropPad && p.Y < z.Y+z.Height+fuseDropPad
}

func (a *app) fuseDropAt(panel mygo.Rectangle, p mygo.Point) fuseDropSide {
	f := a.fuse
	if fuseDropHit(panel, p) && (f == nil || f.open || fuseSpineShown(panel, fuseDisplays())) {
		return fuseDropPanel
	}
	if f != nil {
		rail := f.frame
		rail.Width = fuseRailW
		if fuseDropHit(rail, p) && fuseSpineShown(rail, fuseDisplays()) {
			return fuseDropRail
		}
		if z := fuseCenterBox(f, panel); z.Width > 0 && fuseInside(mygo.Rectangle{X: p.X, Y: p.Y, Width: 1, Height: 1}, z) {
			return fuseDropCenter
		}
	}
	return fuseDropNone
}

func (a *app) fuseDragHost() fuseHost {
	if a.fuse != nil {
		return a.fuse.host
	}
	return fuseSys
}

// fuseDragTick：监督循环一拍（界面线程）。
func (a *app) fuseDragTick() {
	a.fuseFullTick()
	d := &a.fdrag
	if a.fuse != nil {
		defer a.fuseGuideTick()
	}
	if a.fuse != nil && a.fuse.resize != nil {
		*d = fuseDrag{}
		return
	}
	if !fuseMouseDown() {
		if d.down {
			a.fuseDragEnd()
		}
		return
	}
	zone, ok := fuseDropZone(a)
	if !d.down { // 刚按下：有落点才记
		*d = fuseDrag{down: true, group: a.fuse, esc: a.dropEsc.Load(), start: fuseCursor()}
		if ok && !a.fuseDropBusy() {
			d.snap = a.fuseDragSnap()
		}
		return
	}
	if d.snap == nil {
		return
	}
	if !ok || d.group != a.fuse || d.esc != a.dropEsc.Load() || a.fuseDropBusy() { // 面板中途没了或布局已变：这次不算
		was := d.id != 0
		*d = fuseDrag{down: true}
		if was {
			a.fuseDragPaint()
		}
		return
	}
	if d.id == 0 {
		if w, o, ok := fuseDragged(a.fuseDragHost().Stack(), d.snap); ok {
			d.id, d.origin, d.pid = w.ID, o, w.PID
			if a.fuse != nil {
				if front := a.lastFront; front.PID == w.PID {
					d.app, d.bundle = front.Name, front.BundleID
				} else {
					d.app = fuseAppNames()[w.PID]
				}
			}
			a.fuseDragPaint()
		}
		if d.id == 0 {
			return
		}
	}
	pos := fuseCursor()
	side := a.fuseDropAt(zone, pos)
	if f := a.fuse; f != nil {
		d.near = (side == fuseDropNone || side == fuseDropCenter) && fuseDropHit(f.frame, pos) && d.canDropCenter(pos)
		if side == fuseDropCenter && !d.near {
			side = fuseDropNone
		}
	}
	changed := side != d.side
	if changed {
		d.side, d.hot, d.ready = side, 0, false
	}
	if side == fuseDropCenter {
		d.holdCenter(pos)
	}
	if side != fuseDropNone {
		d.hot++
	}
	if changed || d.hot == fuseDropTicks {
		a.fuseDragPaint()
	}
}

// fuseDragSnap：别的应用的普通窗口现在各在哪（不含 Toskr 自己的、已经在融合里的）。
func (a *app) fuseDragSnap() map[uint32]macos.Rect {
	self := int32(a.sys.SelfPID())
	snap := map[uint32]macos.Rect{}
	for _, w := range a.fuseDragHost().Stack() {
		if w.Layer != 0 || w.PID == self || (a.fuse != nil && a.fuse.has(w.ID)) {
			continue
		}
		snap[w.ID] = w.Frame
	}
	return snap
}

// fuseDragEnd：松开了鼠标。被拖着的窗口停在落点上 → 摆进融合，原位记它按下时的位置。
func (a *app) fuseDragEnd() {
	d := a.fdrag
	a.fdrag = fuseDrag{}
	if d.id == 0 {
		return
	}
	a.fuseDragPaint()
	zone, ok := fuseDropZone(a)
	pos := fuseCursor()
	if !ok || d.group != a.fuse || d.esc != a.dropEsc.Load() || d.side == fuseDropNone || a.fuseDropAt(zone, pos) != d.side || a.fuseDropBusy() {
		return
	}
	if d.side == fuseDropCenter {
		if !d.ready || !d.canDropCenter(pos) {
			return
		}
	} else if d.hot < fuseDropTicks {
		return
	}
	// 松手这一拍可能刚切走桌面，fuseTick 还没来得及更新。
	if f := a.fuse; f != nil && f.frameID != 0 && !f.host.OnScreen(f.frameID) {
		return
	}
	h := a.fuseDragHost()
	if !h.Trusted() {
		diag.Push("融合: 拖进来的窗口没有摆进来：没有辅助功能授权")
		a.showHUD("warn", tr("融合需要辅助功能授权"))
		return
	}
	diag.Push("融合: 窗口 %d 拖入松手，左轨=%v 中央=%v", d.id, d.side == fuseDropRail, d.side == fuseDropCenter)
	id, pid, origin := d.id, d.pid, d.origin
	a.fuseFetch(h, func(ws []macos.Win) macos.Win {
		for _, w := range ws {
			if w.ID == id && w.PID == pid {
				return w
			}
		}
		return macos.Win{}
	}, &origin)
}

// fuseDragPaint：拖动状态变了，外框上的落点与面板上的提示一起重画。
func (a *app) fuseDragPaint() {
	if f := a.fuse; f != nil && f.win != nil {
		f.win.Invalidate()
	}
	if a.panel != nil {
		a.panel.Invalidate()
	}
}

// drawEdges 在两侧描出落点，停够两拍才加粗。左轨已有「＋」，右侧补一个。
func (d *fuseDrag) drawEdges(p *ui.Painter, r ui.Rect, left, right fuseInk, open bool) {
	outline := func(x, w float32, ink fuseInk, side fuseDropSide) {
		color, width := ink.tick, float32(1)
		if d.side == side {
			color = ink.muted
			if d.hot >= fuseDropTicks {
				width = 2
				color = ui.RGB(0, 112, 85)
				if ink.fg.R > 128 {
					color = ui.RGB(113, 230, 190)
				}
			}
		}
		p.Stroke(ui.Rect{X: x + 2, Y: fusePad, W: w - 4, H: r.H - 2*fusePad}, color, 12, width)
	}
	outline(0, fuseRailW, left, fuseDropRail)
	if !open {
		x := r.W - fusePad - fuseSpineW
		outline(x, fuseSpineW, right, fuseDropPanel)
		x += fuseSpineW / 2
		const y = fusePad + 27
		p.Fill(ui.Rect{X: x - 7, Y: y - 1, W: 14, H: 2}, right.muted, 1)
		p.Fill(ui.Rect{X: x - 1, Y: y - 7, W: 2, H: 14}, right.muted, 1)
	}
}
