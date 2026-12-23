package main

import (
	"math"
	"slices"
	"time"

	"github.com/egoist/mygo"
	"github.com/egoist/mygo/ui"

	"github.com/toskr/native/internal/diag"
	"github.com/toskr/native/internal/macos"
)

// 并排时拖着其中一扇的标题栏（用户 2026-12-16）：
//   - 舞台上画各扇的落点：拖着的那扇去哪（主色）、其余各扇在哪（虚线）。光标对着哪一列（越过分界 fuseSideBand 才换），
//     拖着的那扇就换到那里，其余按原顺序让开，各自宽度不变；松手照这样摆
//   - 光标出了外框：两扇时留下的那扇铺满、提示「松开结束并排」；三扇以上时其余各扇等分、提示「松开移出并排」（fuseSplitReturn）
//
// 外框比应用窗口高一层、舞台是洞，提示画在洞上盖着窗口：只描边加浅底，标签在每块中央。
// 状态由定时检查（约 0.1 秒一拍）按光标更新，松手按最后一次按着时的状态算，和看到的提示一致。

// dragging：正在拖的那一组——拖着单独一扇笔记的把手时是 f.lift，否则是并排。
func (f *fusion) dragging() *fuseSplit {
	if f.lift != nil {
		return f.lift
	}
	return f.split
}

// leavePlan：拖着的那扇离开舞台（收回侧脊、回成独立窗口、移出并排）后舞台上剩下的：并排里的其余各扇；
// 单独一扇时是接着顶上来的那扇（同 fuseDetach 的挑法），没有时为空。
func (f *fusion) leavePlan(p *fuseSplit, s *fuseSlot) *fuseSplit {
	switch n := len(p.slots); {
	case n > 2:
		return p.without(s)
	case n == 2:
		return &fuseSplit{slots: []*fuseSlot{p.slots[1-p.index(s)]}, shares: []float64{1}}
	}
	i := slices.Index(f.slots, s)
	rest := slices.DeleteFunc(slices.Clone(f.slots), func(x *fuseSlot) bool { return x == s })
	if i < 0 || len(rest) == 0 {
		return &fuseSplit{}
	}
	return &fuseSplit{slots: []*fuseSlot{rest[min(i, len(rest)-1)]}, shares: []float64{1}}
}

// fusePopLabel：笔记的把手拖出外框松手 = 回成独立窗口（fuseOwnPopOut）。
func fusePopLabel() string { return trAs("松开变回独立窗口", "Release to pop out") }

// fuseSplitDragTrack：按着拖并排里第 i 扇的一拍，按光标更新「出外框 / 对着第几扇」。
func (a *app) fuseSplitDragTrack(p *fuseSplit, i int) {
	f := a.fuse
	pt := fuseCursor()
	out := fuseOutside(pt, f.frame)
	if p == f.lift && len(f.slots) < 2 { // 融合里只剩这一条笔记：拖出去融合就空了，不算出外框
		out = false
	}
	prev := p.to
	if !p.live {
		prev = i
	}
	to := prev
	if !out {
		// 按各扇之间的缝判（不按舞台等分）：比例不均时宽的那扇一挪就过了等分线
		var edges []float64
		for k := 1; k < len(p.frames); k++ {
			edges = append(edges, (p.frames[k-1].X+p.frames[k-1].W+p.frames[k].X)/2)
		}
		to = fuseColumnAt(prev, float64(pt.X), edges)
	}
	if !p.live || to != p.to {
		if p.live && to != p.to {
			diag.Push("融合: 拖着横排里的窗口 %d，光标对着第 %d 扇（共 %d 扇，%d,%d）", p.slots[i].ID, to+1, len(p.slots), pt.X, pt.Y)
		}
		if !p.live { // 拖动开始：取各扇的图做替身（每次拖动只取一次）
			a.fuseSplitShots(f, p)
		}
		p.live, p.to = true, to
		a.fuseRepaint()
	}
	a.fuseSplitOut(p, out)
	a.fusePopGuide(p, out, pt)
}

// fuseSplitShots：拖动开始时在后台取各扇的图，拖动中做替身、松手换位时用它们滑过去（每次拖动只取一次，不定时取）。
func (a *app) fuseSplitShots(f *fusion, p *fuseSplit) {
	if p.shots != nil {
		return
	}
	shots := map[*fuseSlot]*ui.Bitmap{}
	p.shots = shots
	if !fusePhotoLive(f) || reduceMotionPref {
		return
	}
	can := fuseCanCapture()
	for i, s := range p.slots {
		if !can && s.own == nil { // 自己的窗口（笔记）取图不要录屏授权
			continue
		}
		id, pid, fr := s.ID, s.PID, p.frames[i]
		fuseAsync(func() {
			img := fusePhotoTake(id, pid, fr.W, fr.H)
			if img == nil {
				return
			}
			a.onMain(func() {
				if (f.split == p || f.lift == p) && p.shots != nil && s.ID == id {
					a.shadeFrost(s, img)
					p.shots[s] = ui.NewBitmap(img)
					if s.own != nil && s == p.dragged { // 拖去侧脊收回时留着，放回时从侧脊飞出来（fusion_fly.go）
						s.own.thumb = ui.NewBitmap(fuseHalf(img))
					}
					a.fuseRepaint()
				}
			})
		})
	}
}

// fuseSplitDragReset：这次拖动结束，清掉拖动状态与提示。
func (a *app) fuseSplitDragReset(p *fuseSplit) {
	if p.live {
		a.fuseRepaint()
	}
	p.dragged, p.live, p.to, p.shots = nil, false, 0, nil
	p.sway, p.swayAt, p.float, p.stood, p.stashT = 0, time.Time{}, ui.Rect{}, false, 0
	a.fuseSplitOut(p, false)
	p.pop = mygo.Rectangle{}
	p.guide.close()
}

// fuseSplitSwap：拖着的那扇对着别的位置松手——换过去，其余让开。截图从松手处（拖着的那扇）和原位（其余各扇）滑到新位置，
// 摆好再淡掉；没取到图时滑的是同色块。摆不成（应用最小宽度、正在调整）就留在原并排，停稳后归位（fuseSplitReturn）。
func (a *app) fuseSplitSwap(p *fuseSplit, s *fuseSlot, r macos.Rect) {
	f := a.fuse
	np := p.moved(p.index(s), p.to)
	stood, float := p.stood, p.float
	shots := map[*fuseSlot]fuseOverviewCard{}
	for slot, bmp := range p.shots {
		if bmp != nil {
			shots[slot] = fuseOverviewCard{thumb: bmp}
		}
	}
	old := map[*fuseSlot]macos.Rect{}
	for k, slot := range p.slots {
		old[slot] = p.frames[k]
	}
	a.fuseSplitDragReset(p)
	from := make([]ui.Rect, len(np.slots))
	hole := fuseStage(f.frame.Width, f.frame.Height)
	cols := fuseSplitPlan(ui.Rect{X: float32(hole.X), Y: float32(hole.Y), W: float32(hole.Width), H: float32(hole.Height)}, np.shares)
	for k, slot := range np.slots {
		switch {
		case stood && slot == s: // 替身在哪就从哪过去
			from[k] = float
		case stood: // 其余各扇的替身已经让到位了
			from[k] = cols[k]
		case slot == s:
			from[k] = f.stageView(r)
		default: // 其余各扇从原位走
			from[k] = f.stageView(old[slot])
		}
	}
	photo := a.fusePhotoSplit(f, np, from, shots)
	if photo != nil {
		photo.solid = stood
		f.photo = photo
		a.fuseRepaint()
	}
	diag.Push("融合: 横排里的窗口 %d 拖到第 %d 扇松手，换位（截图过渡=%v 取到 %d 张）", s.ID, np.index(s)+1, photo != nil, len(shots))
	a.fusePlaceSplit(f, np, s, func(ok bool) {
		if photo != nil {
			a.fusePhotoPlaced(f, photo)
		}
		if ok && f.split == np {
			a.fuseSnapshot()
		}
	})
}

// stageView：屏幕坐标 → 外框视图坐标（舞台洞的左上角对着 f.stage 的左上角）。
func (f *fusion) stageView(fr macos.Rect) ui.Rect {
	hole := fuseStage(f.frame.Width, f.frame.Height)
	return ui.Rect{X: float32(hole.X) + float32(fr.X-f.stage.X), Y: float32(hole.Y) + float32(fr.Y-f.stage.Y), W: float32(fr.W), H: float32(fr.H)}
}

// fuseSplitSwapView：拖着并排里的一扇时舞台上的各扇落点（同左栏拖去并排的落点块，fuseSplitTargets）。
// 各块按窗口认身份，换位时从原位置滑过去；没有缩略图，不铺实色底，下面的真窗口照样看得见。
func (a *app) fuseSplitSwapView(c *ui.Context, k tokens, f *fusion) {
	p := f.dragging()
	if p == nil || !p.live || p.dragged == nil || f.overview != nil || f.photo != nil {
		return
	}
	if a.fuseSplitStandIn(c, k, f) {
		return
	}
	s := p.dragged
	i := p.index(s)
	stage := a.fuseRailStage(c, f)
	n := len(p.slots)
	if i < 0 || stage.W < float32(n)*fuseRailHintMin {
		return
	}
	var targets []fuseSplitTarget
	pop := s.own != nil && len(f.slots) > 1 // 笔记拖出外框：回成独立窗口
	end, remove := trAs("松开结束横排", "Release to end split"), trAs("松开移出横排", "Release to remove")
	if pop {
		end, remove = fusePopLabel(), fusePopLabel()
	}
	switch {
	case n == 1 && (f.stashHot || p.out): // 单独一扇：舞台上换成接着顶上来的那扇
		label := end
		if f.stashHot {
			label = trAs("松开暂存到右栏", "Release to hold in the right bar")
		}
		if next := f.leavePlan(p, s); len(next.slots) > 0 {
			targets = []fuseSplitTarget{{slot: next.slots[0], left: stage.X, width: stage.W, side: label, lead: true}}
		}
	case n == 1:
		targets = []fuseSplitTarget{{slot: s, left: stage.X, width: stage.W, side: trAs("松开放回原位", "Release to keep"), lead: true}}
	case f.stashHot && n == 2:
		targets = []fuseSplitTarget{{slot: p.slots[1-i], left: stage.X, width: stage.W, side: trAs("松开暂存到右栏", "Release to hold in the right bar"), lead: true}}
	case f.stashHot:
		rest := p.without(s)
		targets = fuseSplitPlanTargets(stage, rest, nil, func(j int, _ *fuseSlot) string {
			if j == 0 {
				return trAs("松开暂存到右栏", "Release to hold in the right bar")
			}
			return itoa(j+1) + " / " + itoa(len(rest.slots))
		})
	case p.out && n == 2:
		targets = []fuseSplitTarget{{slot: p.slots[1-i], left: stage.X, width: stage.W, side: end, lead: true}}
	case p.out:
		rest := p.without(s)
		targets = fuseSplitPlanTargets(stage, rest, nil, func(j int, _ *fuseSlot) string {
			if j == 0 {
				return remove
			}
			return itoa(j+1) + " / " + itoa(len(rest.slots))
		})
	default:
		plan := p.moved(i, p.to)
		moved := p.to != i
		targets = fuseSplitPlanTargets(stage, plan, s, func(j int, slot *fuseSlot) string {
			left := j == 0
			lead := slot == s
			switch {
			case n > 2 && lead && moved:
				return trAs("松开换到这里", "Release to move here")
			case n > 2 && lead:
				return trAs("松开放回原位", "Release to keep")
			case n > 2 && p.index(slot) != j:
				return trAs("让位", "Makes room")
			case n > 2:
				return itoa(j+1) + " / " + itoa(n)
			case lead && moved && left:
				return trAs("松开换到左侧", "Release to move left")
			case lead && moved:
				return trAs("松开换到右侧", "Release to move right")
			case lead && left:
				return trAs("松开放回左侧", "Release to keep left")
			case lead:
				return trAs("松开放回右侧", "Release to keep right")
			case moved && left:
				return trAs("换到左侧", "Moves left")
			case moved:
				return trAs("换到右侧", "Moves right")
			case left:
				return trAs("左侧", "Left")
			default:
				return trAs("右侧", "Right")
			}
		})
	}
	a.fuseSplitTargets(c, k, f, &fuseRailDrag{source: s}, stage, targets, nil, false)
}

// fuseStandInScale：拖着那扇的替身缩到这么大，露出下面让位的各扇（同总览拖卡片的 fuseDragFollowScale，窗口大，缩得少些）
const fuseStandInScale = .86

// fuseStashScale：拖着笔记的把手到了右侧侧脊（暂存）时替身缩到这么大
const fuseStashScale = .28

// fuseSplitStandIn：拖着并排里的一扇时，舞台上铺底盖住真窗口，画各扇的截图替身（用户 2026-12-16，参照 Dia 的分屏）：
//   - 拖着那扇的替身缩到 fuseStandInScale，按住的那一点跟着光标，按横向速度左右摆，停下弹簧回正
//   - 其余各扇按换位后的位置滑过去让位，拖着那扇要落的位置留一个主色虚线框；出了外框时其余各扇铺满、替身变淡
//
// 真窗口在铺底下面被系统拖着走（别的应用的窗口改不了大小）。替身每帧按光标画（不等 0.1 秒一拍的定时检查）。
// 拖着那扇还没取到图、没有录屏权限、减弱动态时返回 false，退回只画落点块（fuseSplitSwapView）。
func (a *app) fuseSplitStandIn(c *ui.Context, k tokens, f *fusion) bool {
	p := f.dragging()
	s := p.dragged
	i := p.index(s)
	bmp := a.slotShot(s, p.shots[s])
	if bmp == nil || i < 0 || reduceMotion(c) {
		return false
	}
	p.stood = true
	hole := fuseStage(f.frame.Width, f.frame.Height)
	stage := ui.Rect{X: float32(hole.X), Y: float32(hole.Y), W: float32(hole.Width), H: float32(hole.Height)}
	plan, label := p.moved(i, p.to), ""
	switch n := len(p.slots); {
	case f.stashHot: // 拖着笔记的把手到了右侧侧脊：其余铺满（单独一扇时露出接着顶上来的那扇），替身缩成一小块往侧脊去（fusion_stash.go）
		plan, label = f.leavePlan(p, s), trAs("松开暂存到右栏", "Release to hold in the right bar")
	case p.out && s.own != nil && len(f.slots) > 1: // 笔记的把手拖出外框：回成独立窗口
		plan, label = f.leavePlan(p, s), fusePopLabel()
	case n == 1:
		label = trAs("松开放回原位", "Release to keep")
	case p.out && n == 2:
		plan, label = &fuseSplit{slots: []*fuseSlot{p.slots[1-i]}, shares: []float64{1}}, trAs("松开结束横排", "Release to end split")
	case p.out:
		plan, label = p.without(s), trAs("松开移出横排", "Release to remove")
	case p.to == i:
		label = trAs("松开放回原位", "Release to keep")
	case n == 2 && p.to == 0:
		label = trAs("松开换到左侧", "Release to move left")
	case n == 2:
		label = trAs("松开换到右侧", "Release to move right")
	default:
		label = trAs("松开放到第 ", "Release to slot ") + itoa(p.to+1) + trAs(" 位", "")
	}
	cols := fuseSplitPlan(stage, plan.shares)
	solid := ui.RGB(k.window.R, k.window.G, k.window.B)
	plate := ui.Box(c).Absolute().Left(stage.X).Top(stage.Y).Size(stage.W, stage.H).Radius(fuseHoleRadius).Background(solid).
		IgnoreInput(true).AccessHidden(true).Key("standin-plate")
	plate.Transition(ui.ElementTransition{Duration: 120 * time.Millisecond, Colors: true, Enter: &ui.Motion{Opacity: 0}})
	accent := fuseDropColor(k, true, false)
	for j, slot := range plan.slots {
		col := cols[j]
		if slot == s { // 要落的位置：主色虚线框
			ui.Box(c).Absolute().Left(col.X+4).Top(col.Y+4).Size(col.W-8, col.H-8).Radius(rr(12)).Border(2, accent).BorderStyle(ui.BorderDashed).
				Background(accent.Alpha(.08)).IgnoreInput(true).AccessHidden(true).Key("standin-slot").Transition(fuseSlideMotion(c))
			continue
		}
		pic := a.slotShot(slot, p.shots[slot])
		card := ui.Box(c).Absolute().Left(col.X).Top(col.Y).Size(col.W, col.H).IgnoreInput(true).AccessHidden(true).
			Key("standin-" + itoa(int(slot.ID))).Transition(fuseSlideMotion(c))
		bg, fill := ui.RGB(k.card.R, k.card.G, k.card.B), fuseShotFill(slot, k)
		icon, _ := a.slotFace(slot)
		card.Draw(func(pt *ui.Painter, r ui.Rect) { // 同截图过渡的画法（fusePhotoView）：松手时接得上
			pt.Clip(r, 10, func() {
				if pic == nil {
					pt.Fill(r, bg, 10)
					return
				}
				fusePaintShot(pt, pic, r, fill)
			})
		})
		if pic == nil && icon != nil {
			card.Center().Children(func() { ui.Image(c, icon).Size(40, 40) })
		}
	}
	// 拖着那扇的替身：按住的那一点在光标下，缩小、按速度摆
	pt := fuseCursor()
	x, y := float32(pt.X-f.frame.X), float32(pt.Y-f.frame.Y)
	fr := p.frames[i]
	now := c.Now()
	// 到了侧脊上（暂存）：替身缩成一小块、略淡，离开侧脊再弹回来。按帧趋近，不跳
	want := float32(0)
	if f.stashHot {
		want = 1
	}
	if !p.swayAt.IsZero() {
		if dt := float32(now.Sub(p.swayAt).Seconds()); dt > 0 {
			p.stashT += (want - p.stashT) * float32(1-math.Exp(-float64(dt)*16))
		}
	}
	sc := float32(fuseStandInScale) - (fuseStandInScale-fuseStashScale)*p.stashT
	w, h := float32(fr.W)*sc, float32(fr.H)*sc
	r := ui.Rect{X: x - p.grab.X*sc, Y: y - p.grab.Y*sc, W: w, H: h}
	if p.stashT > 0 { // 侧脊是另一个窗口、盖在外框上面：小块贴在侧脊左缘外侧，不钻到它下面看不见
		edge, floor := float32(fuseSpineSlot(f.frame.Width, f.frame.Height).X)-8-w, float32(f.frame.Height)-8-h
		r.X += (min(r.X, edge) - r.X) * p.stashT
		r.Y += (min(r.Y, floor) - r.Y) * p.stashT
	}
	p.float = r
	if !p.swayAt.IsZero() {
		if dt := float32(now.Sub(p.swayAt).Seconds()); dt > 0 {
			// 往右拖下沿落在后面：顺时针摆，越快摆得越大（最多 6°）；按住不动时朝 0 回正
			want := float32(math.Max(-6, math.Min(6, float64((x-p.swayX)/dt)*.006)))
			p.sway += (want - p.sway) * float32(1-math.Exp(-float64(dt)*14))
		}
	}
	p.swayX, p.swayAt = x, now
	lift := ui.Box(c).Absolute().Left(r.X).Top(r.Y).Size(r.W, r.H).Radius(rr(12)).Clip().Background(k.card).
		Border(1, k.floatBorder).Shadow(0, 22, 48, -10, k.floatShadowB).IgnoreInput(true).AccessHidden(true).Key("standin-drag").
		TransformOrigin(min(max(p.grab.X/float32(fr.W), 0), 1), min(max(p.grab.Y/float32(fr.H), 0), 1)).Rotate(p.sway)
	lift.Transition(ui.ElementTransition{Duration: 180 * time.Millisecond, Shadows: true, Enter: &ui.Motion{Scale: 1 / sc, Opacity: .92}})
	if p.out {
		lift.Opacity(.6)
	} else if p.stashT > .01 {
		lift.Opacity(1 - .2*p.stashT)
	}
	lift.Children(func() { ui.Image(c, bmp).Fill().Fit(ui.Contain) })
	// 说明胶囊：舞台底部居中，内容换了交叉淡化
	pill := float32(max(132, 30+13*len([]rune(label))))
	ui.Box(c).Absolute().Left(stage.X+stage.W/2-pill/2).Top(stage.Y+stage.H-48).Size(pill, 30).Radius(15).
		Background(ui.RGBA(28, 29, 33, 224)).Center().IgnoreInput(true).Key("standin-pill-" + label).Transition(fuseSwapTr(c)).Children(func() {
		text(c, label, 12, 17, 600, ui.RGB(255, 255, 255)).SingleLine()
	})
	c.AnimationFrame()
	return true
}
