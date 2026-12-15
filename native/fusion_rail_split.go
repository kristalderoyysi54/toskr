package main

import (
	"slices"

	"github.com/egoist/mygo/ui"
)

const fuseRailHintMin = 120 // 每侧至少留出一行放置提示

// 用拿起时的组合核对落点。拖动期间如果用户切了窗口，不替换刚出现的新组合。
type fuseRailDrag struct {
	source, current *fuseSlot
	pair            *fuseSplit
	esc             uint32
	remove          fuseDropGuide
	cards           map[*fuseSlot]fuseOverviewCard
}

func (a *app) fuseRailBegin(f *fusion, source *fuseSlot) *fuseRailDrag {
	if v := f.overview; v != nil && v.zoom != nil {
		v.reverse()
	}
	return &fuseRailDrag{source: source, current: f.cur, pair: f.split, esc: a.dropEsc.Load()}
}

func (d *fuseRailDrag) valid(a *app, f *fusion) bool {
	if a.fuse != f || f.cur == nil || d.esc != a.dropEsc.Load() || f.cur != d.current || f.split != d.pair ||
		f.shot || f.parked || f.moving() || f.resize != nil || a.fuseDropBusy() ||
		f.overview != nil && (f.overview.selecting || f.overview.zoom != nil) {
		return false
	}
	return !d.source.away && !f.cur.away && slices.Contains(f.slots, d.source)
}

// 首次由鼠标选边。之后固定替换较早加入的一侧，留下的窗口不挪边。
func (d *fuseRailDrag) placement(a *app, f *fusion, stage ui.Rect, pt ui.Point) *fuseSplit {
	if stage.W < 2*fuseRailHintMin || !stage.Contains(pt.X, pt.Y) || !d.valid(a, f) ||
		d.source == f.cur || f.split.other(d.source) != nil {
		return nil
	}
	right := pt.X >= stage.X+stage.W/2
	keep, ratio := f.cur, .5
	if old := d.pair; old != nil {
		right, ratio = old.oldestRight, old.ratio
		keep = old.slots[1]
		if right {
			keep = old.slots[0]
		}
	}
	p := &fuseSplit{slots: [2]*fuseSlot{d.source, keep}, ratio: ratio, oldestRight: !right}
	if right {
		p.slots[0], p.slots[1] = keep, d.source
	}
	return p
}

func (a *app) fuseRailStage(c *ui.Context, f *fusion) ui.Rect {
	w, h := c.Size()
	r := fuseStage(int(w), int(h))
	if f.open || f.slide.active {
		r.Width = min(r.Width, a.fusePanelHit().X-f.frame.X-r.X)
	}
	return ui.Rect{X: float32(r.X), Y: float32(r.Y), W: float32(r.Width), H: float32(r.Height)}
}

// DragMissed 只在排序列表外松手时送达。使用抬手的窗口坐标，避免快速横拖读到上一帧。
func (a *app) fuseRailRelease(c *ui.Context, f *fusion, s *fuseSlot, pt ui.Point) func() {
	d := f.railDrag
	if d == nil {
		d = a.fuseRailBegin(f, s)
	}
	if s != d.source {
		return nil
	}
	// 只有按住期间真正拖起过图标才允许分离。仅松手坐标跳到窗外不算。
	if f.railDrag != nil && d.removeAt(c, a, f, pt) {
		return func() {
			if d.valid(a, f) {
				a.fuseDetachByUser(s)
				if a.fuse == f && f.overview == nil {
					a.fuseYieldMoveKey(f)
				}
			}
		}
	}
	return a.fuseSplitRelease(c, f, d, pt, nil)
}

func (a *app) fuseSplitRelease(c *ui.Context, f *fusion, d *fuseRailDrag, pt ui.Point, previews []fuseOverviewPreview) func() {
	p := d.placement(a, f, a.fuseRailStage(c, f), pt)
	if p == nil {
		return nil
	}
	v := f.overview
	var zoom *fuseOverviewZoom
	if previews != nil && !v.reduced {
		// 在本帧读取两张预览的位置，落位后再按窗口实际接受的尺寸绘制。
		zoom = &fuseOverviewZoom{slot: d.source, peer: p.other(d.source), gridFrom: v.grid}
		for _, item := range previews {
			switch item.slot {
			case zoom.slot:
				zoom.from = item.box.Bounds()
			case zoom.peer:
				zoom.peerFrom = item.box.Bounds()
			}
		}
	}
	return func() {
		if f.overview != v || !d.valid(a, f) {
			return
		}
		if zoom != nil {
			v.zoom = zoom
		}
		a.fusePlaceSplit(f, p, d.source)
		if f.split != p {
			if zoom != nil {
				v.zoom = nil
			}
			return
		}
		a.fuseSnapshot()
		if zoom == nil {
			f.yieldFrameKey()
		}
	}
}

// 总览已在刷新预览。普通左栏只在首次进入有效落点时取两张图，换边仍按窗口复用。
func (a *app) fuseSplitCards(f *fusion, d *fuseRailDrag, p *fuseSplit) map[*fuseSlot]fuseOverviewCard {
	if v := f.overview; v != nil {
		return v.cards
	}
	if d.cards != nil {
		return d.cards
	}
	d.cards = make(map[*fuseSlot]fuseOverviewCard, 2)
	if !fuseCanCapture() {
		return nil
	}
	for _, s := range p.slots {
		id, pid := s.ID, s.PID
		fuseAsync(func() {
			img, _ := fuseOverviewImage(id, pid)
			if img == nil {
				return
			}
			a.onMain(func() {
				if f.railDrag != d || !d.valid(a, f) || s.ID != id || s.PID != pid || s.away || !fuseCanCapture() {
					return
				}
				d.cards[s] = fuseOverviewCard{thumb: ui.NewBitmap(img)}
				if f.win != nil {
					f.win.Invalidate()
				}
			})
		})
	}
	return d.cards
}

func (a *app) fuseSplitDragHint(c *ui.Context, k tokens, f *fusion, d *fuseRailDrag) {
	x, y, _ := c.Root().PointerPosition()
	pt := ui.Point{X: x, Y: y}
	// 只有左栏图标支持拖出外框分离。
	if d == f.railDrag {
		if d.removeAt(c, a, f, pt) {
			d.showRemove(a, f, pt)
			return
		}
		d.remove.close()
	}
	stage := a.fuseRailStage(c, f)
	p := d.placement(a, f, stage, pt)
	if p == nil {
		return
	}
	cards := a.fuseSplitCards(f, d, p)
	if cards[p.slots[0]].thumb != nil || cards[p.slots[1]].thumb != nil {
		// 缩略图下铺实色，避免与原窗口文字和总览中的卡片重叠。
		ui.Box(c).Absolute().Left(stage.X).Top(stage.Y).Size(stage.W, stage.H).Radius(fuseHoleRadius).
			Background(ui.RGB(k.window.R, k.window.G, k.window.B)).IgnoreInput(true)
	}
	name := func(s *fuseSlot) string {
		if f.multiWindow(s) {
			return s.App + " · " + clipRunes(s.Title, 20)
		}
		return s.App
	}
	mid := stage.W / 2
	if d.pair != nil {
		divider := float32(f.dividerRect().X+fuseSplitGap/2) - stage.X
		// 侧栏可能遮住右窗，替换提示始终放在看得见的区域。
		mid = max(fuseRailHintMin, min(divider, stage.W-fuseRailHintMin))
	}
	for i, s := range p.slots {
		left, width := stage.X, mid
		side := trAs("左侧", "Left")
		if i == 1 {
			left += mid
			width = stage.W - mid
			side = trAs("右侧", "Right")
		}
		active := s == d.source
		line, fill := k.fg.Alpha(.32), k.window.Alpha(.46)
		if active {
			line = fuseDropColor(k, true, false)
			fill = line.Alpha(.18)
			switch {
			case d.pair != nil:
				side = trAs("松开替换 ", "Replace ") + name(d.pair.slots[i])
			case i == 0:
				side = trAs("松开放在左侧", "Drop on left")
			default:
				side = trAs("松开放在右侧", "Drop on right")
			}
		}
		box := ui.Column(c).Absolute().Left(left+5).Top(stage.Y+7).Size(width-10, stage.H-14).Center().Gap(14).Radius(rr(16)).PassThrough().Key("split-target-" + itoa(i))
		box.Border(2, box.AnimateColor("line", line, tweenControl)).Background(box.AnimateColor("fill", fill, tweenControl))
		if !active {
			box.BorderStyle(ui.BorderDashed)
		}
		box.Children(func() {
			ink := k.muted
			if active {
				ink = line
			}
			if thumb := cards[s].thumb; thumb != nil {
				w, h := thumb.Size()
				scale := min((width-42)/float32(w), (stage.H-126)/float32(h))
				ui.Box(c).Size(float32(w)*scale, float32(h)*scale).Radius(rr(10)).Clip().
					Background(k.card).Shadow(0, 6, 20, -5, k.floatShadowB).Border(1, k.floatBorder).Children(func() {
					ui.Image(c, thumb).Fill().Fit(ui.Contain)
				})
			}
			pad := float32(12)
			if width < 166 {
				pad = 6
			}
			ui.Row(c).Width(min(204, width-24)).Height(66).Padding(0, pad).Gap(10).AlignItems(ui.Center).Background(k.card).Radius(rr(14)).Border(1, k.floatBorder).Shadow(0, 5, 18, -4, k.floatShadowB).Children(func() {
				if width >= 166 {
					if img := a.appIcon(s.Bundle); img != nil {
						ui.Image(c, img).Size(32, 32).Shrink(0)
					} else {
						licon(c, "app-window", 26, ink)
					}
				}
				ui.Column(c).Grow(1).Basis(0).Gap(3).Children(func() {
					text(c, name(s), 14, 19, 600, k.fg).FillWidth().SingleLine()
					text(c, side, 12, 17, 550, ink).FillWidth().SingleLine()
				})
			})
		})
	}
	if d != f.railDrag {
		// 卡片的缩略图保留在原处，只让应用图标跟随指针。
		slot := ui.Box(c).Absolute().Left(x-fuseRailCell/2).Top(y-fuseRailCell/2).Size(fuseRailCell, fuseRailCell).
			IgnoreInput(true).AccessHidden(true).Opacity(.75)
		slot.Children(func() {
			icon := a.fuseRailApp(c, k.window, f, d.source, slices.Index(f.slots, d.source))
			fuseRailIconMotion(c, slot, icon, false, true, false, 0, 0)
		})
	}
}
