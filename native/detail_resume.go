package main

import (
	"fmt"
	"hash/fnv"
	"math"
	"time"

	"github.com/egoist/mygo/ui"

	"github.com/toskr/native/internal/diag"
	"github.com/toskr/native/internal/store"
)

// 长卡读到一半关掉或换走，再打开时回到那里，右下角给「从头看」。只记在内存里，退出应用就忘。

const readEdge = 40 // 离开头或结尾不到这么远：当作没开始读、已经读完，下次从头看

// readMark：正文滚到哪。
type readMark struct {
	y, max float32 // 滚动位置，和总共能滚多少
	view   float32 // 当时视口多高
	body   uint64  // 当时正文的指纹：改过就不再用
}

func (d *detailState) readPos() readMark {
	return readMark{y: d.scroll.Y, max: d.scroll.MaxY, view: d.bodyView.H}
}

func bodySum(n store.Note) uint64 {
	h := fnv.New64a()
	fmt.Fprint(h, n.Text, n.Blocks)
	return h.Sum64()
}

// markRead：关窗、换卡时记下读到哪（leaveDetail）。只记超过两屏的卡。
func (a *app) markRead() {
	d := a.detail
	m := d.readPos()
	if !d.leavingAt.IsZero() {
		m = d.left
	}
	n, ok := a.store.Note(d.id)
	if !ok || d.virt != nil || m.max <= 0 { // 还没排过版就换走的，留着原来记的
		return
	}
	if m.max < m.view || m.y < readEdge || m.max-m.y < readEdge {
		delete(a.readAt, n.ID)
		return
	}
	if a.readAt == nil {
		a.readAt = map[string]readMark{}
	}
	m.body = bodySum(n)
	a.readAt[n.ID] = m
}

// resumeRead：每帧开头调用。打开后的第一帧跳到上次读到的地方；从搜索打开的跳到命中处，直接进编辑的从头开始。
func (a *app) resumeRead(n store.Note) {
	d := a.detail
	s, b, at := &d.scroll, &d.back, &d.backAt
	if !d.opened {
		d.opened = true
		m, ok := a.readAt[n.ID]
		if !ok || d.virt != nil || d.findOn || !a.detailFindable(n) || m.body != bodySum(n) {
			return
		}
		diag.Push("详情: 回到上次读到的 %.0f%%", m.y/m.max*100)
		*b, *at = m, m
		s.Y, d.keyTo = m.y, m.y
		return
	}
	if b.max == 0 || s.MaxY == 0 {
		return
	}
	off := abs32(s.Y - min(at.y, s.MaxY))
	switch {
	case !a.detailFindable(n), s.Y < readEdge, off > max(d.bodyView.H/2, readEdge): // 滚开半屏：接着读了，不用再提示
		*b = readMark{}
	case off <= 1 && s.MaxY != at.max: // 还没滚过、正文总长变了（窗口正在长开，或者这次的宽窄、字号不同）：按读到几成对齐
		at.y, at.max = float32(math.Round(float64(b.y/b.max*s.MaxY))), s.MaxY
		s.Y, d.keyTo = at.y, at.y
	}
}

// detailBackTop：右下角的「从头看」。滚开半屏就收起。
func (a *app) detailBackTop(c *ui.Context, k tokens, n store.Note) {
	d := a.detail
	if d.back.max == 0 {
		return
	}
	bottom := float32(56) // 操作坞的按钮上面
	if a.detailStripShown(n) {
		bottom += 68
	}
	label := tr("从头看")
	b := tipOf(c, ui.Row(c).Absolute().Right(16).Bottom(bottom).Height(24).Padding(0, 10, 0, 8).Gap(4).Radius(12).AlignItems(ui.Center).Key("detail-back-top"), tr("已回到上次读到的地方")).
		Role(ui.RoleButton).Label(label).
		Transition(ui.ElementTransition{Duration: 160 * time.Millisecond, Ease: easeStandard, Enter: &ui.Motion{Y: 4}, Exit: &ui.Motion{}})
	surfaceAt(b, k, shadeLift)
	if b.Hovered() && !k.th.Opaque() {
		b.Border(1, k.fg.Alpha(0.25))
	}
	b.AnimatePose(ui.Pose{Scale: pressScale(b.Pressed(), 0.97)}, tweenControl)
	b.Children(func() {
		licon(c, "arrow-up", 12, k.fg)
		text(c, label, 11, 16, 500, k.fg).SingleLine()
	})
	if b.Clicked() {
		d.back, d.keyTo = readMark{}, 0
		d.scroll.ScrollTo(0, 0, springSnappy)
	}
}
