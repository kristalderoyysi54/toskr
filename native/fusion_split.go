package main

import (
	"errors"
	"math"
	"slices"

	"github.com/toskr/native/internal/diag"
	"github.com/toskr/native/internal/macos"
)

const fuseSplitGap = 6

// ratio 是左侧占可用宽度的比例，frames 记录应用实际接受的位置。Origin 仍是加入前的位置。
type fuseSplit struct {
	slots       [2]*fuseSlot
	frames      [2]macos.Rect
	ratio       float64
	oldestRight bool // 先加入并排的一侧，不随切换焦点或左栏排序变化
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
		a.fusePlaceSplit(f, &fuseSplit{slots: [2]*fuseSlot{l, r}, ratio: .5}, l)
	}
}

func (a *app) fusePlaceSplit(f *fusion, p *fuseSplit, active *fuseSlot) {
	l, r := p.slots[0], p.slots[1]
	if a.fuse != f || f.resize != nil || f.moving() || f.shot || a.fuseDropBusy() || l == r {
		return
	}
	previous := f.split
	behind := p.other(active)
	for i, s := range p.slots {
		frame, ok := f.host.Bounds(s.ID)
		if !ok || !slices.Contains(f.slots, s) || s.away || !f.splitLive(s) || fuseFullDisplay(frame) {
			a.showHUD("warn", trAs("请选择当前桌面上的窗口", "Choose windows on this desktop"))
			return
		}
		p.frames[i] = frame
	}
	if f.aligning {
		a.showHUD("info", trAs("正在调整窗口，请稍后重试", "Adjusting windows. Try again shortly."))
		return
	}
	f.pickID.Store(0)
	f.mark.Store(nil)
	frames, err := p.layout(f, f.stage)
	if err == nil {
		// 保留的窗口本来就在前台时，重复激活会与新窗口争抢焦点。
		if behind != f.cur || f.want != nil || f.overview != nil {
			err = f.host.Raise(behind.ID)
		}
		if err == nil {
			err = f.host.Raise(active.ID)
		}
		if err != nil {
			p.restore(f, p.frames)
			if other := previous.other(f.cur); other != nil && f.splitLive(other) {
				_ = f.host.Raise(other.ID)
			}
			if f.splitLive(f.cur) {
				_ = f.host.Raise(f.cur.ID)
			}
		}
	}
	if err != nil {
		diag.Push("融合: 双窗并排失败 %d / %d: %v", l.ID, r.ID, err)
		if err == errSplitSize {
			a.showHUD("warn", trAs("两个窗口放不下，请拉宽融合外框", "Widen the frame to fit both windows"))
		} else {
			a.showHUD("warn", trAs("窗口暂时无法并排", "Could not arrange these windows"))
		}
		return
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
}

func (a *app) fuseEndSplit() {
	f := a.fuse
	p := f.split
	f.split = nil
	f.previewRegion()
	f.pickID.Store(0)
	f.mark.Store(nil)
	for _, s := range p.slots {
		if s.away || !slices.Contains(f.slots, s) || !f.splitLive(s) {
			continue
		}
		if _, err := f.host.SetFrame(s.ID, f.stage); err != nil {
			diag.Push("融合: 结束并排窗口 %d 未能铺满: %v", s.ID, err)
		}
		s.returning = true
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
		if fuseMouseDown() || f.seenID != s.ID || !fuseNear(f.seen, r) {
			f.seenID, f.seen, f.still = s.ID, r, 0
			return false
		}
		f.still++
		if f.still == fuseStillTicks {
			// 系统切换桌面时，窗口列表可能暂时显示缩略图的尺寸。只处理应用也确认的位移。
			if current, err := f.host.Frame(s.ID); err == nil && fuseNear(current, r) {
				frames, err := p.layout(f, f.stage)
				if err != nil {
					a.fuseEndSplit()
				} else {
					p.frames = frames
					f.previewRegion()
				}
			}
		}
		return false
	}
	f.still = 0
	return true
}
