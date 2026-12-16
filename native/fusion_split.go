package main

import (
	"errors"
	"math"
	"slices"

	"github.com/egoist/mygo"
	"github.com/egoist/mygo/ui"
	"github.com/toskr/native/internal/diag"
	"github.com/toskr/native/internal/macos"
)

const fuseSplitGap = 6

// ratio 是左侧占可用宽度的比例，frames 记录应用实际接受的位置。Origin 仍是加入前的位置。
type fuseSplit struct {
	slots       [2]*fuseSlot
	frames      [2]macos.Rect
	ratio       float64
	oldestRight bool           // 先加入并排的一侧，不随切换焦点或左栏排序变化
	dragged     *fuseSlot      // 用户按着拖走的那一侧（按下时光标在它上面、大小没变）：只有它按「拖出外框 / 换边」处理
	out         bool           // 拖着时光标此刻在外框外：外框描边提示「松开结束并排」（松手按最后一次按着时的状态算）
	swap        bool           // 拖着时光标在对侧：松开两扇互换左右（fusion_split_swap.go）
	live        bool           // 正按着拖：舞台上画左右落点，松手就收起
	shots       *[2]*ui.Bitmap // 这次拖动第一次到对侧时取的两扇截图（按 slots 的顺序），换边过渡用；nil = 还没取（每次拖动只取一次）
}

func (p *fuseSplit) other(s *fuseSlot) *fuseSlot {
	if p != nil {
		for i, slot := range p.slots {
			if slot == s {
				return p.slots[1-i]
			}
		}
	}
	return nil
}

func (f *fusion) matAnchor() uint32 {
	if other := f.split.other(f.cur); other != nil {
		return other.ID
	}
	return f.cur.ID
}

func (f *fusion) splitLive(s *fuseSlot) bool {
	pid, ok := f.host.Owner(s.ID)
	return ok && pid == s.PID && f.host.OnScreen(s.ID) && !f.done.Load()
}

var errSplitSize = errors.New("窗口最小尺寸超出舞台")

// 按上次分配的宽度摆放。遇到应用最小宽度时把余量让给它。外框拖动也走这里，
// 在后台只使用本次布局的副本。任一步失败都退回上次接受的尺寸。
func (p fuseSplit) layout(f *fusion, stage macos.Rect) ([2]macos.Rect, error) {
	const gap = fuseSplitGap
	before := p.frames
	end := stage.X + stage.W
	put := func(i int, x, w float64) error {
		if w <= 0 {
			return errSplitSize
		}
		s := p.slots[i]
		if !f.splitLive(s) {
			return macos.ErrNoWindow
		}
		r := stage
		r.X, r.W = x, w
		got, err := f.host.SetFrame(s.ID, r)
		if err != nil {
			return err
		}
		if math.Abs(got.Y-r.Y) > 1 || got.H > r.H+1 || got.H < r.H-25 || got.W < w-16 {
			return errSplitSize
		}
		p.frames[i] = got
		return nil
	}
	usable := stage.W - gap
	// 与可选窗口下限一致，极窄的舞台保留等分机会。应用自己的下限由读回值决定。
	minWidth := min(120, usable/2)
	left := math.Round(max(minWidth, min(usable-minWidth, usable*p.ratio)))
	err := put(0, stage.X, left)
	if err == nil {
		x := stage.X + p.frames[0].W + gap
		err = put(1, x, end-x)
		if err == nil && x+p.frames[1].W > end+1 {
			x = end - p.frames[1].W
			if err = put(0, stage.X, x-stage.X-gap); err == nil {
				err = put(1, x, end-x)
			}
		}
	}
	l, r := p.frames[0], p.frames[1]
	if err == nil && (math.Abs(l.X-stage.X) > 1 || r.X+r.W > end+1 || l.X+l.W+gap > r.X+1 || r.X-l.X-l.W > gap+16) {
		err = errSplitSize
	}
	if err != nil {
		p.restore(f, before)
		return before, err
	}
	return p.frames, nil
}

func (p *fuseSplit) restore(f *fusion, frames [2]macos.Rect) {
	for i, s := range p.slots {
		if f.splitLive(s) {
			if r, ok := f.host.Bounds(s.ID); ok && !fuseNear(r, frames[i]) {
				if _, err := f.host.SetFrame(s.ID, frames[i]); err != nil {
					diag.Push("融合: 并排窗口 %d 未能复位: %v", s.ID, err)
				}
			}
		}
	}
}

func (a *app) fuseStartSplit(f *fusion, l, r *fuseSlot) {
	if f.split == nil {
		a.fusePlaceSplit(f, &fuseSplit{slots: [2]*fuseSlot{l, r}, ratio: .5}, l, func(bool) {})
	}
}

// then 为 nil：同步摆好再返回（恢复上次融合时后面的步骤要看结果）。
// 否则改大小、置前放到后台：每次要等应用答复（最多 0.3 秒），两扇窗加起来可能好几秒，界面线程上等会卡住总览（用户 2026-12-15）。
// 摆的期间 f.placing 挡住定时检查和新的并排；摆好回到界面线程，融合没变才采用，再调 then。
func (a *app) fusePlaceSplit(f *fusion, p *fuseSplit, active *fuseSlot, then func(ok bool)) {
	fail := func() {
		if then != nil {
			then(false)
		}
	}
	l, r := p.slots[0], p.slots[1]
	if a.fuse != f || f.resize != nil || f.moving() || f.shot || a.fuseDropBusy() || l == r {
		fail()
		return
	}
	previous := f.split
	behind := p.other(active)
	for i, s := range p.slots {
		frame, ok := f.host.Bounds(s.ID)
		if !ok || !slices.Contains(f.slots, s) || s.away || !f.splitLive(s) || fuseFullDisplay(frame) {
			a.showHUD("warn", trAs("请选择当前桌面上的窗口", "Choose windows on this desktop"))
			fail()
			return
		}
		p.frames[i] = frame
	}
	if f.aligning || f.placing {
		a.showHUD("info", trAs("正在调整窗口，请稍后重试", "Adjusting windows. Try again shortly."))
		fail()
		return
	}
	f.pickID.Store(0)
	f.mark.Store(nil)
	// 后台只用这里取好的值，不读融合的状态
	stage, cur := f.stage, f.cur
	raiseBehind := behind != f.cur || f.want != nil || f.overview != nil // 保留的窗口本来就在前台时，重复激活会与新窗口争抢焦点
	back := previous.other(f.cur)
	place := func() ([2]macos.Rect, error) {
		frames, err := p.layout(f, stage)
		if err == nil {
			if raiseBehind {
				err = f.host.Raise(behind.ID)
			}
			if err == nil {
				err = f.host.Raise(active.ID)
			}
			if err != nil {
				p.restore(f, p.frames)
				if back != nil && f.splitLive(back) {
					_ = f.host.Raise(back.ID)
				}
				if f.splitLive(cur) {
					_ = f.host.Raise(cur.ID)
				}
			}
		}
		return frames, err
	}
	commit := func(frames [2]macos.Rect, err error) bool {
		if err != nil {
			diag.Push("融合: 双窗并排失败 %d / %d: %v", l.ID, r.ID, err)
			if err == errSplitSize {
				a.showHUD("warn", trAs("两个窗口放不下，请拉宽融合外框", "Widen the frame to fit both windows"))
			} else {
				a.showHUD("warn", trAs("窗口暂时无法并排", "Could not arrange these windows"))
			}
			return false
		}
		p.frames = frames
		f.split = p
		if previous != nil {
			// 旧窗先退到底板后，再由 fuseSplitTick 铺满，不提前拆掉旧组合。
			f.strays = true
		}
		f.retrySplit = false
		a.fuseSetCur(active, "双窗并排")
		f.previewRegion()
		f.sync()
		f.want, f.wantAt, f.cover = active, fuseNow(), false
		f.still, f.loose = 0, false
		// 外接屏切换桌面后，底板可能仍属于旧桌面。只在缺席时让它回到当前桌面，再排到两窗之下。
		if f.mat != nil && !f.host.OnScreen(f.matID) {
			f.mat.Hide()
			f.mat.ShowInactive()
			fuseSetMat(f, behind.ID)
		}
		a.fuseRepaint()
		diag.Push("融合: 双窗并排 %d / %d", l.ID, r.ID)
		return true
	}
	if then == nil {
		commit(place())
		return
	}
	f.placing = true
	start := fuseNow()
	fuseAsync(func() {
		frames, err := place()
		a.onMain(func() {
			f.placing = false
			if a.fuse != f || f.done.Load() {
				then(false)
				return
			}
			diag.Push("融合: 并排摆放 %d / %d 用时 %dms", l.ID, r.ID, fuseNow().Sub(start).Milliseconds())
			if err == nil && (f.split != previous || f.resize != nil || l.away || r.away || !slices.Contains(f.slots, l) || !slices.Contains(f.slots, r)) {
				// 摆的期间融合变了（旧并排结束、成员离开、开始拖外框）：不采用，两扇窗交给 fuseAlign 送回舞台
				diag.Push("融合: 并排摆好时融合已变化，不采用 %d / %d", l.ID, r.ID)
				l.returning, r.returning, f.strays = true, true, true
				a.fuseRepaint()
				then(false)
				return
			}
			then(commit(frames, err))
		})
	})
}

func (a *app) fuseEndSplit() {
	f := a.fuse
	p := f.split
	f.split = nil
	f.previewRegion()
	f.pickID.Store(0)
	f.mark.Store(nil)
	var ids []uint32
	for _, s := range p.slots {
		if s.away || !slices.Contains(f.slots, s) || !f.splitLive(s) {
			continue
		}
		ids = append(ids, s.ID)
		s.returning = true
	}
	// 两扇改回满宽要等应用答复（每次最多 0.3 秒、每扇约 6 次）：放到后台，界面线程照常收起总览、重画外框。
	// 原来在这里同步等，应用忙时界面卡住、总览停在屏上（用户 2026-12-15）。改完之前不接新的并排（fusePlaceSplit 看 aligning）
	if len(ids) > 0 {
		own := !f.aligning
		f.aligning = true
		h, stage, start := f.host, f.stage, fuseNow()
		fuseAsync(func() {
			for _, id := range ids {
				if f.done.Load() {
					break
				}
				if _, err := h.SetFrame(id, stage); err != nil {
					a.onMain(func() { diag.Push("融合: 结束并排窗口 %d 未能铺满: %v", id, err) })
				}
			}
			a.onMain(func() {
				if own {
					f.aligning = false
				}
				diag.Push("融合: 结束并排 %d 扇窗口铺满用时 %dms", len(ids), fuseNow().Sub(start).Milliseconds())
			})
		})
	}
	f.seenID, f.still, f.askedAt = 0, 0, fuseNow()
	f.loose, f.strays = true, true
	f.sync()
	a.fuseRepaint()
	diag.Push("融合: 结束双窗并排")
}

// 切换焦点不改变布局。内部窗口被移动后等用户松手，再按两侧各自的位置归位。
func (a *app) fuseSplitTick(stack []macos.StackWin, at map[uint32]int) bool {
	f := a.fuse
	p := f.split
	f.loose = false
	if f.strays && f.want == nil {
		a.fuseAlign()
	}
	for i, s := range p.slots {
		r := stack[at[s.ID]].Frame
		if fuseNear(r, p.frames[i]) {
			continue
		}
		down := fuseMouseDown()
		if down {
			// 每次按住认一次：光标在这扇上、大小没变才算用户拖着它走（点 Dock、台前调度时窗口被挪，拖边改大小都不算）。
			// 上一次松手后还没停稳又按下（比如点了 Dock）也要重新认
			if !p.live {
				p.dragged = nil
				a.fuseSplitOut(p, false)
				if fuseGrabbing(r) && fuseSameSize(r, p.frames[i]) {
					p.dragged = s
				}
			}
			if p.dragged == s {
				a.fuseSplitDragTrack(p, i)
			}
		} else if p.dragged == s && p.live { // 刚松手：收起落点；在对侧就两扇互换，否则停稳后按「拖出外框 / 归位」处理
			p.live = false
			a.fuseRepaint()
			if p.swap {
				a.fuseSplitSwap(p, s, r)
				return false
			}
		}
		if down || f.seenID != s.ID || !fuseNear(f.seen, r) {
			f.seenID, f.seen, f.still = s.ID, r, 0
			return false
		}
		f.still++
		if f.still == fuseStillTicks {
			a.fuseSplitReturn(p, s, r)
		}
		return false
	}
	f.still = 0
	a.fuseSplitDragReset(p)
	return true
}

// fuseSplitReturn：并排里的一扇停在了别处。读位置、归位要等应用答复，放到后台（f.placing 期间定时检查不看位置）；
// 用户拖出外框的就结束并排，其余按两侧各自的位置归位。
func (a *app) fuseSplitReturn(p *fuseSplit, s *fuseSlot, r macos.Rect) {
	f := a.fuse
	out := p.dragged == s && p.out
	layout, stage := *p, f.stage
	f.placing = true
	fuseAsync(func() {
		// 系统切换桌面时，窗口列表可能暂时显示缩略图的尺寸。只处理应用也确认的位移。
		current, err := f.host.Frame(s.ID)
		moved := err == nil && fuseNear(current, r)
		var frames [2]macos.Rect
		var lerr error
		if moved && !out {
			frames, lerr = layout.layout(f, stage)
		}
		a.onMain(func() {
			f.placing = false
			if a.fuse != f || f.done.Load() || !moved {
				return
			}
			if f.split != p {
				if !out { // 归位期间并排已经结束：刚摆成半宽的两扇交给 fuseAlign 送回舞台
					p.slots[0].returning, p.slots[1].returning, f.strays = true, true, true
				}
				return
			}
			if out { // 应用或系统自己挪出去的（换显示器、应用恢复自己的位置）照旧归位
				a.fuseSplitDraggedOut(s)
				return
			}
			a.fuseSplitDragReset(p)
			if lerr != nil {
				a.fuseEndSplit()
			} else {
				p.frames = frames
				f.previewRegion()
			}
		})
	})
}

// fuseOutside：光标在外框外（用户 2026-12-16：拖着的光标出了外框才算拖出去；窗口边露出去一点不算，原来按窗口边越出 24pt 判）。
func fuseOutside(pt mygo.Point, frame mygo.Rectangle) bool {
	return pt.X < frame.X || pt.Y < frame.Y || pt.X >= frame.X+frame.Width || pt.Y >= frame.Y+frame.Height
}

// fuseSplitOut：改「越出外框」提示，变了才重画。
func (a *app) fuseSplitOut(p *fuseSplit, out bool) {
	if p.out != out {
		p.out = out
		a.fuseRepaint()
		if out { // 舞台上的窗口盖在外框上面，字写在外框里看不见：走气泡
			a.showHUD("info", trAs("松开结束并排", "Release to unsplit"))
		}
	}
}

// fuseSplitOutView：拖着并排里的窗口越出外框时，外框描一圈主色（说明走气泡，见 fuseSplitOut）。
func fuseSplitOutView(c *ui.Context, f *fusion) {
	w, h := c.Size()
	accent := stok(c).primary
	ui.Overlay(c, func() { // 浮层每帧都在：描边消失时能淡出（Exit 要父层还在才画）
		if f.split == nil || !f.split.out {
			return
		}
		ui.Box(c).Absolute().Left(0).Top(0).Size(w, h).PassThrough().Key("split-out").Transition(fuseOpacityTr(c)).Draw(func(p *ui.Painter, r ui.Rect) {
			p.Stroke(ui.Rect{X: r.X + 1, Y: r.Y + 1, W: r.W - 2, H: r.H - 2}, accent, fuseCorner, 3)
		})
	})
}

// fuseSplitDraggedOut：并排时把其中一个窗口拖到外框外松手 → 回到单窗，留在外框里的那个顶上来。
// 拖出去的窗口仍在融合里（拆开只走分离按钮或把左栏图标拖出外框），结束并排时和其余窗口一样放回舞台（用户 2026-12-15）。
func (a *app) fuseSplitDraggedOut(s *fuseSlot) {
	f := a.fuse
	partner := f.split.other(s)
	diag.Push("融合: 并排里的窗口 %d 拖出了外框", s.ID)
	a.fuseEndSplit()
	if partner != nil && slices.Contains(f.slots, partner) {
		a.fuseSetCur(partner, "并排里的另一个拖出了外框")
		f.want, f.wantAt = partner, fuseNow()
		h, id := f.host, partner.ID
		fuseAsync(func() { _ = h.Raise(id) })
	}
	a.showHUD("info", trAs("已结束并排", "Split ended"))
}
