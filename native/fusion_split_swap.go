package main

import (
	"github.com/egoist/mygo/ui"

	"github.com/toskr/native/internal/diag"
	"github.com/toskr/native/internal/macos"
)

// 并排时拖着其中一扇的标题栏（用户 2026-12-16）：
//   - 舞台上画左右两块落点：拖着的那扇去哪侧（主色）、另一扇在哪侧（虚线）。光标越过两扇的分隔线 fuseSideBand，两块滑到对侧，松手两扇互换，各自宽度不变
//   - 光标出了外框：留下的那扇铺满提示「松开结束并排」，松手结束并排（fuseSplitReturn）
//
// 外框比应用窗口高一层、舞台是洞，提示画在洞上盖着窗口：只描边加浅底，标签在每块中央。
// 状态由定时检查（约 0.1 秒一拍）按光标更新，松手按最后一次按着时的状态算，和看到的提示一致。

// swapped：两扇互换左右，各自宽度不变（同总览里拖并排的一扇换边，fuseRailDrag.placement）。
func (p *fuseSplit) swapped() *fuseSplit {
	return &fuseSplit{slots: [2]*fuseSlot{p.slots[1], p.slots[0]}, ratio: 1 - p.ratio, oldestRight: !p.oldestRight}
}

// fuseSplitDragTrack：按着拖并排里第 i 扇的一拍，按光标更新「出外框 / 到对侧」。
func (a *app) fuseSplitDragTrack(p *fuseSplit, i int) {
	f := a.fuse
	pt := fuseCursor()
	out := fuseOutside(pt, f.frame)
	// 按两扇之间的分隔线判（不按舞台中线）：比例不对半时宽的那扇越过中线，按中线判会一挪就换边
	x, mid := float64(pt.X), (p.frames[0].X+p.frames[0].W+p.frames[1].X)/2
	swap := p.swap
	switch {
	case out:
		swap = false
	case !swap && (i == 0 && x >= mid+fuseSideBand || i == 1 && x < mid-fuseSideBand):
		swap = true
	case swap && (i == 0 && x < mid-fuseSideBand || i == 1 && x >= mid+fuseSideBand):
		swap = false
	}
	if !p.live || swap != p.swap {
		if swap != p.swap {
			diag.Push("融合: 拖着并排里的窗口 %d，光标到了%s（%d,%d）", p.slots[i].ID, map[bool]string{true: "对侧，松手互换", false: "原侧"}[swap], pt.X, pt.Y)
		}
		p.live, p.swap = true, swap
		a.fuseRepaint()
		if swap {
			a.fuseSplitShots(f, p)
		}
	}
	a.fuseSplitOut(p, out)
}

// fuseSplitShots：第一次拖到对侧时在后台取两扇的图，松手换边时用它们滑过去（每次拖动只取一次，不定时取）。
func (a *app) fuseSplitShots(f *fusion, p *fuseSplit) {
	if p.shots != nil {
		return
	}
	shots := new([2]*ui.Bitmap)
	p.shots = shots
	if !fusePhotoLive(f) || reduceMotionPref || !fuseCanCapture() {
		return
	}
	for i, s := range p.slots {
		id, pid, fr := s.ID, s.PID, p.frames[i]
		fuseAsync(func() {
			img := fusePhotoTake(id, pid, fr.W, fr.H)
			if img == nil {
				return
			}
			a.onMain(func() {
				if f.split == p && p.shots == shots && s.ID == id {
					shots[i] = ui.NewBitmap(img)
				}
			})
		})
	}
}

// fuseSplitDragReset：这次拖动结束，清掉拖动状态与提示。
func (a *app) fuseSplitDragReset(p *fuseSplit) {
	if p.live || p.swap {
		a.fuseRepaint()
	}
	p.dragged, p.live, p.swap, p.shots = nil, false, false, nil
	a.fuseSplitOut(p, false)
}

// fuseSplitSwap：拖着的那扇在对侧松手——两扇互换。截图从松手处（拖着的那扇）和原位（另一扇）滑到新位置，
// 摆好再淡掉；没取到图时滑的是同色块。摆不成（应用最小宽度、正在调整）就留在原并排，停稳后归位（fuseSplitReturn）。
func (a *app) fuseSplitSwap(p *fuseSplit, s *fuseSlot, r macos.Rect) {
	f := a.fuse
	np := p.swapped()
	shots := map[*fuseSlot]fuseOverviewCard{}
	if p.shots != nil {
		for i, bmp := range p.shots {
			if bmp != nil {
				shots[p.slots[i]] = fuseOverviewCard{thumb: bmp}
			}
		}
	}
	a.fuseSplitDragReset(p)
	hole := fuseStage(f.frame.Width, f.frame.Height)
	view := func(fr macos.Rect) ui.Rect { // 屏幕坐标 → 外框视图
		return ui.Rect{X: float32(hole.X) + float32(fr.X-f.stage.X), Y: float32(hole.Y) + float32(fr.Y-f.stage.Y), W: float32(fr.W), H: float32(fr.H)}
	}
	var from [2]ui.Rect
	for i, slot := range np.slots {
		from[i] = view(p.frames[1-i]) // 另一扇从原位走
		if slot == s {
			from[i] = view(r)
		}
	}
	photo := a.fusePhotoSplit(f, np, from, shots)
	if photo != nil {
		f.photo = photo
		a.fuseRepaint()
	}
	diag.Push("融合: 并排里的窗口 %d 拖到对侧松手，两扇互换（截图过渡=%v 取到 %d 张）", s.ID, photo != nil, len(shots))
	a.fusePlaceSplit(f, np, s, func(ok bool) {
		if photo != nil {
			a.fusePhotoPlaced(f, photo)
		}
		if ok && f.split == np {
			a.fuseSnapshot()
		}
	})
}

// fuseSplitSwapView：拖着并排里的一扇时舞台上的左右落点（同左栏拖去并排的落点块，fuseSplitTargets）。
// 两块按窗口认身份，换边时从原位置滑过去；没有缩略图，不铺实色底，下面的真窗口照样看得见。
func (a *app) fuseSplitSwapView(c *ui.Context, k tokens, f *fusion) {
	p := f.split
	if p == nil || !p.live || p.dragged == nil || f.overview != nil || f.photo != nil {
		return
	}
	s, partner := p.dragged, p.other(p.dragged)
	stage := a.fuseRailStage(c, f)
	if partner == nil || stage.W < 2*fuseRailHintMin {
		return
	}
	var targets []fuseSplitTarget
	if p.out {
		targets = []fuseSplitTarget{{slot: partner, left: stage.X, width: stage.W, side: trAs("松开结束并排", "Release to end split"), lead: true}}
	} else {
		plan := p
		if p.swap {
			plan = p.swapped()
		}
		mid := max(fuseRailHintMin, min(stage.W*float32(plan.ratio), stage.W-fuseRailHintMin))
		for i, slot := range plan.slots {
			t := fuseSplitTarget{slot: slot, left: stage.X, width: mid, lead: slot == s}
			if i == 1 {
				t.left, t.width = stage.X+mid, stage.W-mid
			}
			left := i == 0
			switch {
			case t.lead && p.swap && left:
				t.side = trAs("松开换到左侧", "Release to move left")
			case t.lead && p.swap:
				t.side = trAs("松开换到右侧", "Release to move right")
			case t.lead && left:
				t.side = trAs("松开放回左侧", "Release to keep left")
			case t.lead:
				t.side = trAs("松开放回右侧", "Release to keep right")
			case p.swap && left:
				t.side = trAs("换到左侧", "Moves left")
			case p.swap:
				t.side = trAs("换到右侧", "Moves right")
			case left:
				t.side = trAs("左侧", "Left")
			default:
				t.side = trAs("右侧", "Right")
			}
			targets = append(targets, t)
		}
	}
	a.fuseSplitTargets(c, k, f, &fuseRailDrag{source: s}, stage, targets, nil, false)
}
