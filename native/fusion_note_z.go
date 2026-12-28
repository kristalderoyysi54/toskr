package main

import (
	"slices"

	"github.com/egoist/mygo"
	"github.com/egoist/mygo/ui"

	"github.com/toskr/native/internal/diag"
	"github.com/toskr/native/internal/macos"
)

// 横排里的笔记比应用的窗口高一层（用户 2026-12-27：点旁边的应用后，它的影子不再落在笔记左缘）。
//
// 系统在用户每点一下应用时把它的窗口提到同层最前，影子就压到旁边的笔记上；等看到了再把笔记排回上面，每点一下都会闪一次。
// 所以笔记平时就在高一层、外框的正下方：外框画的替身、盖板、总览照旧盖得住它，应用怎么点都越不过它。
//
// 高一层之后，窗口列表里它总在应用上面，看不出用户在用哪一扇，融合却靠「最上面的是谁」认当前窗口。所以 fuseOwnHost.Stack
// 报的是它没有高一层时该在的地方：键盘在它上面（top）就是最前，否则在最上面那个应用之下；层级报 0。要拿真窗口当锚点排前后的
// （底板）另外跳过它（isHigh）。

// fuseHigh：哪些笔记正高一层。只在 fuseOwnHost.mu 下读写。
type fuseHigh struct {
	ids   map[uint32]bool
	peers []uint32 // 横排里的应用
	rim   uint32   // 外框
	top   uint32   // 键盘在它上面、或刚被叫到最前的笔记；0 = 没有
	askew bool     // 上次看到的真实前后不对：被点到了外框上面，或层级被改回去了
}

func (h *fuseOwnHost) Stack() []macos.StackWin {
	raw := h.fuseHost.Stack()
	h.mu.Lock()
	defer h.mu.Unlock()
	if len(h.high.ids) == 0 {
		return raw
	}
	rim := h.high.rim == 0
	h.high.askew = false
	for _, w := range raw {
		rim = rim || w.ID == h.high.rim
		if h.high.ids[w.ID] && (w.Layer != 1 || !rim) {
			h.high.askew = true
		}
	}
	return h.high.settle(raw)
}

// settle：把高一层的笔记放到它没有高一层时该在的地方。对放好的再做一次结果不变。
func (z *fuseHigh) settle(stack []macos.StackWin) []macos.StackWin {
	out := make([]macos.StackWin, 0, len(stack))
	var notes []macos.StackWin
	for _, w := range stack {
		if z.ids[w.ID] {
			w.Layer = 0
			notes = append(notes, w)
		} else {
			out = append(out, w)
		}
	}
	for _, w := range slices.Backward(notes) {
		at := slices.IndexFunc(out, func(o macos.StackWin) bool { return o.Layer <= 0 })
		if w.ID != z.top {
			if i := slices.IndexFunc(out, func(o macos.StackWin) bool { return slices.Contains(z.peers, o.ID) }); i >= 0 {
				at = i + 1
			}
		}
		if at < 0 {
			at = len(out)
		}
		out = slices.Insert(out, at, w)
	}
	return out
}

func (h *fuseOwnHost) isHigh(id uint32) bool {
	h.mu.Lock()
	defer h.mu.Unlock()
	return h.high.ids[id]
}

// setTop：键盘到了笔记 id 上，或它刚被叫到最前。0 = 应用在最前。
func (h *fuseOwnHost) setTop(id uint32) {
	h.mu.Lock()
	h.high.top = id
	h.mu.Unlock()
}

func (f *fusion) highID(id uint32) bool {
	h, ok := f.host.(*fuseOwnHost)
	return ok && h.isHigh(id)
}

// noteHigh：笔记 s 正高一层。
func (f *fusion) noteHigh(s *fuseSlot) bool {
	return s != nil && s.own != nil && f.highID(s.ID)
}

// fuseNoteKey：键盘到了详情窗 p 上。
func (a *app) fuseNoteKey(p *detailPane) {
	if s := a.fuseOwnSlot(p); s != nil {
		if h, ok := a.fuse.host.(*fuseOwnHost); ok {
			h.setTop(s.ID)
		}
	}
}

// fuseNoteBlur：前台换成了别的应用、键盘也不在那条笔记上了：最前的不再是它，窗口列表照这个重排。
// 前台仍是 Toskr（点了侧脊、面板）时不变：没有别的应用被叫到前面。
func (a *app) fuseNoteBlur(stack []macos.StackWin) []macos.StackWin {
	h, ok := a.fuse.host.(*fuseOwnHost)
	if !ok {
		return stack
	}
	h.mu.Lock()
	id := h.high.top
	h.mu.Unlock()
	if id == 0 {
		return stack
	}
	if front, ok := a.sys.Frontmost(); !ok || front.PID == a.sys.SelfPID() {
		return stack
	}
	if w, ok := h.own(id); ok && w.Focused() {
		return stack
	}
	h.mu.Lock()
	defer h.mu.Unlock()
	h.high.top = 0
	return h.high.settle(stack)
}

// fuseNoteLow：笔记 s 为什么不能高一层；"" = 可以。stack 是屏上窗口自顶向下（笔记在 settle 之后的位置）。
func (a *app) fuseNoteLow(s *fuseSlot, stack []macos.StackWin, peers []uint32) string {
	f := a.fuse
	switch {
	case !f.split.has(s):
		return "不在横排里"
	case s.away:
		return "不在屏上"
	case len(peers) == 0:
		return "旁边没有应用"
	case f.stageMgr:
		return "台前调度开着"
	case f.adrift:
		return "窗口在动"
	case a.shade.all:
		return "已全部蒙上"
	}
	spine := fuseSpineNum(a)
	for _, w := range stack { // 别的窗口（对话框、别的应用）压在它上面：不能反过来盖住人家
		if w.ID == s.ID {
			break
		}
		if w.Layer == 0 && w.ID != f.frameID && w.ID != f.matID && w.ID != spine && !f.has(w.ID) && !a.shade.owns(w.ID) &&
			fuseMeets(w.Frame, f.spotOf(s)) {
			return "有别的窗口压在上面"
		}
	}
	return ""
}

// fuseNoteZ：每拍看一眼台上的笔记该不该高一层，变了、或真实前后被打乱了就重排。rim：外框自己在高一层，笔记才有地方排。
func (a *app) fuseNoteZ(stack []macos.StackWin, rim bool) {
	f := a.fuse
	h, ok := f.host.(*fuseOwnHost)
	if !ok {
		return
	}
	var peers []uint32 // 横排里的应用，自顶向下
	for _, w := range stack {
		if f.split.hasID(w.ID) {
			if _, own := h.own(w.ID); !own {
				peers = append(peers, w.ID)
			}
		}
	}
	h.mu.Lock()
	h.high.peers, h.high.rim = peers, f.frameID
	askew := h.high.askew
	h.mu.Unlock()
	turned := false
	for _, s := range f.slots {
		if s.own == nil {
			continue
		}
		why := "外框不在高一层"
		if rim {
			why = a.fuseNoteLow(s, stack, peers)
		}
		was := h.isHigh(s.ID)
		switch {
		case why == "" && !was:
			// 现在就在应用上面的，高一层之后也算在最前
			at := func(id uint32) int { return slices.IndexFunc(stack, func(w macos.StackWin) bool { return w.ID == id }) }
			i := at(s.ID)
			if i < 0 {
				continue // 刚露出来，窗口列表里还没有它：下一拍再说
			}
			h.mu.Lock()
			if h.high.ids == nil {
				h.high.ids = map[uint32]bool{}
			}
			h.high.ids[s.ID] = true
			if i < at(peers[0]) {
				h.high.top = s.ID
			} else if h.high.top == s.ID {
				h.high.top = 0
			}
			h.mu.Unlock()
			s.own.win.Lift(f.frameID)
			diag.Push("融合: 笔记窗 %d 高一层，不接旁边应用的影子", s.ID)
			turned = true
		case why == "" && askew:
			s.own.win.Lift(f.frameID)
		case why != "" && was:
			a.fuseNoteDrop(h, s, peers, why)
			turned = true
		}
	}
	if turned {
		a.fuseRepaint() // 夹在中间的缝由外框画（fuseSeamView）
	}
}

// fuseNoteDrop：笔记 s 回普通层，排到它该在的地方。
func (a *app) fuseNoteDrop(h *fuseOwnHost, s *fuseSlot, peers []uint32, why string) {
	h.mu.Lock()
	delete(h.high.ids, s.ID)
	top := h.high.top == s.ID
	h.mu.Unlock()
	under := a.fuse.cur.ID
	if len(peers) > 0 {
		under = peers[0]
	}
	s.own.win.Lower(under, top && a.fuse.split.has(s))
	diag.Push("融合: 笔记窗 %d 回普通层（%s）", s.ID, why)
}

// fuseNotesOff：换横排、结束横排时，不再在台上的笔记马上回普通层，不等下一拍：不然它盖着换上来的窗口。
func (a *app) fuseNotesOff() {
	f := a.fuse
	h, ok := f.host.(*fuseOwnHost)
	if !ok {
		return
	}
	for _, s := range f.slots {
		if s.own != nil && !f.split.has(s) && h.isHigh(s.ID) {
			a.fuseNoteDrop(h, s, nil, "不在横排里")
		}
	}
}

// fuseSeamView：笔记高一层时，它和旁边那扇之间的缝、两边靠缝的圆角由外框来画。缝里原来露出的是底板，旁边应用的影子落在底板上，
// 笔记自己干净了，缝里还会剩一道黑。颜色、圆角同外框（fuseBands）。
func (a *app) fuseSeamView(c *ui.Context, f *fusion, i int, r mygo.Rectangle) {
	p := f.split
	if !f.noteHigh(p.slots[i]) && !f.noteHigh(p.slots[i+1]) {
		return
	}
	k := tok(c)
	l, rt := fuseSlotTints(p.slots[i], k), fuseSlotTints(p.slots[i+1], k)
	const rad = fuseHoleRadius
	ui.Box(c).Absolute().Left(float32(r.X)-rad).Top(float32(r.Y)).Size(float32(r.Width)+2*rad, float32(r.Height)).PassThrough().
		Key("fusion-seam-" + itoa(i)).Draw(func(pt *ui.Painter, b ui.Rect) {
		x0, x1 := b.X+rad, b.X+b.W-rad
		mid := (x0 + x1) / 2
		ls, rs := fuseSideStops(l, fuseEdgeRight, b.H, 1), fuseSideStops(rt, fuseEdgeLeft, b.H, 1)
		pt.FillGradient(ui.Rect{X: x0, Y: b.Y, W: mid - x0, H: b.H}, ui.LinearGradient{Angle: 180, Stops: ls}, 0)
		pt.FillGradient(ui.Rect{X: mid, Y: b.Y, W: x1 - mid, H: b.H}, ui.LinearGradient{Angle: 180, Stops: rs}, 0)
		const q = 0.5523 // 与 fuseBands 同一条圆角曲线
		for _, v := range [4]struct {
			x, y, dx, dy float32
			c            ui.Color
		}{{x0, b.Y, -rad, rad, ls[0].Color}, {x0, b.Y + b.H, -rad, -rad, ls[len(ls)-1].Color},
			{x1, b.Y, rad, rad, rs[0].Color}, {x1, b.Y + b.H, rad, -rad, rs[len(rs)-1].Color}} {
			var corner ui.Path
			corner.MoveTo(v.x, v.y).LineTo(v.x+v.dx, v.y).CubeTo(v.x+v.dx*(1-q), v.y, v.x, v.y+v.dy*(1-q), v.x, v.y+v.dy).Close()
			pt.FillPath(&corner, v.c)
		}
	})
}
