package main

import (
	"fmt"
	"slices"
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
	refused       bool // 到过中央落点却不认（已记日志，一次按住只记一次）
	// 台前调度左侧条里的缩略图：拖动时窗口服务器里没有窗口跟着光标走（缩略图留在原处），只能从按下的位置认。
	shelf macos.StackWin // 按下时光标下的缩略图；ID 0 = 不是按在缩略图上
	thumb bool           // 认出来的是拖着缩略图（d.id 是它的窗口）
}

type fuseDropSide uint8

const (
	fuseDropNone fuseDropSide = iota
	fuseDropPanel
	fuseDropRail
	fuseDropCenter
)

var fuseSideNames = [...]string{"无", "面板", "左轨", "中央"}

// over：有窗口被拖到了落点上（提示该出来了）。
func (d *fuseDrag) over() bool { return d.id != 0 && d.hot > 0 }

const (
	fuseDragMin   = 6  // 窗口挪了这么远（pt）才算被拖着
	fuseThumbMin  = 12 // 按在缩略图上、光标挪了这么远才算拖着它（台前调度自己也要挪一段才拖起）
	fuseDropTicks = 2  // 两侧停满两拍（约 0.2 秒）再松手才算
	fuseDropPad   = 6  // 落点比面板外扩一圈
)

func (f *fusion) acceptsDrop() bool {
	return !f.shot && (!f.moving() || (f.shelved() || f.onShelf.Load()) && !f.tow.on) && f.resize == nil && f.park&fuseParkSpace == 0 && len(f.slots) < fuseMaxSlots
}

// 拖着融合里成员的缩略图时，台前调度在拖动途中就把它放回台上（外框淡出），落点照常接（onShelf）。
// shelved：当前窗口被台前调度收在左侧。点开别的应用时台前调度会把融合里的窗口都收走，外框淡出，
// 但用户正是要把这个应用的窗口拖进融合：中央落点照常接（用户 2026-12-15）。
func (f *fusion) shelved() bool { return f.cur.away && f.cur.absence == macos.StageShelf }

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
	a.fuseCatchTick()
	d := &a.fdrag
	if fuseGrouping.Load() { // 按下的是替用户拖缩略图的那一下
		return
	}
	defer func() {
		if f := a.fuse; f != nil {
			f.onShelf.Store(d.shelf.ID != 0)
		}
	}()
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
			stack := a.fuseDragHost().Stack()
			d.snap = a.fuseDragSnap(stack)
			if a.fuse != nil {
				var over uint32
				d.shelf, over = fuseShelfAt(stack, d.start, int32(a.sys.SelfPID()))
				if over != 0 {
					diag.Push("融合: 按下处有台前调度左侧的缩略图，但最上面是窗口 %d，不当成拖缩略图", over)
				}
			}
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
		w, o, ok := fuseDragged(a.fuseDragHost().Stack(), d.snap)
		if !ok && d.shelf.ID != 0 && fuseFar(fuseCursor(), d.start, fuseThumbMin) {
			w, o, ok, d.thumb = d.shelf, d.shelf.Frame, true, true
			diag.Push("融合: 拖着台前调度左侧的窗口 %d（融合里的=%v）", w.ID, d.group.has(w.ID))
		}
		if ok {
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
			if !d.refused {
				d.refused = true
				diag.Push("融合: 拖着窗口 %d 到了中央，不认：它没跟着光标或下面不是融合舞台（当前窗口不在=%v）", d.id, f.cur.away)
			}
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

// fuseDragSnap：别的应用的普通窗口现在各在哪（不含 Toskr 自己的、已经在融合里的、台前调度左侧的缩略图——
// 拖走一个缩略图时左侧条会重排，其余缩略图大小不变地挪位置，会被当成被拖着的窗口）。
func (a *app) fuseDragSnap(stack []macos.StackWin) map[uint32]macos.Rect {
	self := int32(a.sys.SelfPID())
	snap := map[uint32]macos.Rect{}
	for _, w := range stack {
		if w.Layer != 0 || w.PID == self || w.Shelved || (a.fuse != nil && a.fuse.has(w.ID)) {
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
	skip := func(why string) {
		if d.side != fuseDropNone || d.near {
			diag.Push("融合: 窗口 %d 拖到融合上松手，没有加入：%s", d.id, why)
		}
	}
	if d.esc != a.dropEsc.Load() { // 按了 Esc 取消
		return
	}
	if !ok || d.group != a.fuse || a.fuseDropBusy() {
		skip("融合正忙或已变")
		return
	}
	if now := a.fuseDropAt(zone, pos); d.side == fuseDropNone || now != d.side {
		// 写清是没进过落点（near：在舞台上但不在中央框里）还是松手前离开了，以及光标离中央框多远
		where := ""
		if f := a.fuse; f != nil {
			z := fuseCenterBox(f, zone)
			where = fmt.Sprintf(" 光标=%d,%d 中央框=%dx%d@%d,%d", pos.X, pos.Y, z.Width, z.Height, z.X, z.Y)
		}
		name := d.bundle
		if name == "" {
			name = d.app
		}
		skip(fmt.Sprintf("松手时不在落点上（%s 停过=%s 松手处=%s 在舞台上=%v 停留=%d 拍%s）",
			name, fuseSideNames[d.side], fuseSideNames[now], d.near, d.hot, where))
		return
	}
	if d.side == fuseDropCenter {
		if !d.ready || !d.canDropCenter(pos) {
			skip("中央没停稳")
			return
		}
	} else if d.hot < fuseDropTicks {
		skip("两侧没停够")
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
	diag.Push("融合: 窗口 %d 拖入松手，左轨=%v 中央=%v 缩略图=%v", d.id, d.side == fuseDropRail, d.side == fuseDropCenter, d.thumb)
	// 融合里的窗口从台前调度左侧拖回来：台前调度把它放进当前这一组，切到它
	if f := a.fuse; d.thumb && f != nil && f.has(d.id) {
		if i := slices.IndexFunc(f.slots, func(s *fuseSlot) bool { return s.ID == d.id }); i >= 0 {
			a.fuseSwitch(f.slots[i])
		}
		return
	}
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
// heat 是左栏、侧脊两处的强调程度（0 平常、.5 指着、1 停够两拍，fuseFrameView 里渐变着给）：颜色和粗细照它插值。
func (d *fuseDrag) drawEdges(p *ui.Painter, r ui.Rect, left, right fuseInk, open bool, heat [2]float32) {
	outline := func(x, w float32, ink fuseInk, t float32) {
		hot := ui.RGB(0, 112, 85)
		if ink.fg.R > 128 {
			hot = ui.RGB(113, 230, 190)
		}
		color := fuseMixColor(ink.tick, ink.muted, min(t*2, 1))
		if t > .5 {
			color = fuseMixColor(ink.muted, hot, (t-.5)*2)
		}
		width := 1 + max(0, t-.5)*2
		p.Stroke(ui.Rect{X: x + 2, Y: fusePad, W: w - 4, H: r.H - 2*fusePad}, color, 12, width)
	}
	outline(0, fuseRailW, left, heat[0])
	if !open {
		x := r.W - fusePad - fuseSpineW
		outline(x, fuseSpineW, right, heat[1])
		x += fuseSpineW / 2
		const y = fusePad + 27
		p.Fill(ui.Rect{X: x - 7, Y: y - 1, W: 14, H: 2}, right.muted, 1)
		p.Fill(ui.Rect{X: x - 1, Y: y - 7, W: 2, H: 14}, right.muted, 1)
	}
}

// fuseShelfAt：光标 p 下面最上层的窗口是台前调度左侧的缩略图就返回它（Toskr 自己的窗口跳过）。
// 最上面是别的窗口、缩略图压在它下面（左侧条被窗口盖着时）不算：按在窗口内容上拖选文字不能被当成拖缩略图；
// over 返回那扇窗口，供日志核对左侧条露出来时叠放顺序是不是这样。
func fuseShelfAt(stack []macos.StackWin, p mygo.Point, self int32) (hit macos.StackWin, over uint32) {
	x, y := float64(p.X), float64(p.Y)
	for _, w := range stack {
		r := w.Frame
		if w.Layer != 0 || w.PID == self || x < r.X || x >= r.X+r.W || y < r.Y || y >= r.Y+r.H {
			continue
		}
		if w.Shelved {
			if over == 0 {
				hit = w
			}
			return hit, over
		}
		if over == 0 {
			over = w.ID
		}
	}
	return macos.StackWin{}, 0
}

func fuseFar(p, q mygo.Point, d int) bool {
	return p.X-q.X >= d || q.X-p.X >= d || p.Y-q.Y >= d || q.Y-p.Y >= d
}
