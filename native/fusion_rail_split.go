package main

import (
	"slices"
	"time"

	"github.com/egoist/mygo/ui"

	"github.com/toskr/native/internal/diag"
	"github.com/toskr/native/internal/macos"
)

const fuseRailHintMin = 120 // 每侧至少留出一行放置提示

// 用拿起时的组合核对落点。拖动期间如果用户切了窗口，不替换刚出现的新组合。
type fuseRailDrag struct {
	source, current *fuseSlot
	all             []*fuseSlot // 拖的是左栏的一格时，这一格里的全部窗口
	pair            *fuseSplit
	list, out       bool       // 从悬停列表里拖出来的（fusion_preview.go）；已经拖出过列表：列表收起，开始看落点
	join            bool       // source 还不在融合里：松手时先加进来
	thumb           *ui.Bitmap // 列表里那一行的小图，跟着指针走
	esc             uint32
	remove          fuseDropGuide
	cards           map[*fuseSlot]fuseOverviewCard
	shown           string // 上一帧的落点提示，变了记一行诊断（实机看提示有没有算出来）
	at              int    // 落点在第几扇：0 还没定，k 是第 k-1 扇。越过两扇的分界 fuseSideBand 才换，指针停在分界附近不来回翻
	// 总览里拖卡片：拿起时卡片预览框、指针在框里的位置；上一帧跟手的缩略图、留下那扇在提示里的缩略图（松手从这两处放大）
	from, float, peer ui.Rect
	grab              ui.Point
}

// fuseSideBand：换位要越过两扇的分界这么多，免得在分界附近一帧左一帧右（实机日志 52ms 里左右各一次）
const fuseSideBand = 24

// fuseColumnAt：x 落在第几列。edges 是相邻两列的分界（从左到右），prev 是上次的列（-1 = 还没定）：
// 越过分界 fuseSideBand 才换列。
func fuseColumnAt(prev int, x float64, edges []float64) int {
	j := 0
	for _, e := range edges {
		if x >= e {
			j++
		}
	}
	if prev < 0 || prev > len(edges) {
		return j
	}
	for j > prev && x < edges[j-1]+fuseSideBand {
		j--
	}
	for j < prev && x >= edges[j]-fuseSideBand {
		j++
	}
	return j
}

// fuseColumnEdges：各列之间缝的中点。
func fuseColumnEdges(cols []ui.Rect) []float64 {
	var edges []float64
	for i := 1; i < len(cols); i++ {
		edges = append(edges, float64(cols[i-1].X+cols[i-1].W+cols[i].X)/2)
	}
	return edges
}

// column：指针对着第几列（cols 是落点各列），记下来供下一帧做迟滞。
func (d *fuseRailDrag) column(x float32, cols []ui.Rect) int {
	j := fuseColumnAt(d.at-1, float64(x), fuseColumnEdges(cols))
	d.at = j + 1
	return j
}

// fuseClampStage：总览里拖卡片时，指针在外框里、舞台外（侧脊、上下留白）按最近的一侧算，提示不因经过边缘一闪而没；
// 左栏仍是取消区（松在左栏不并排），出了外框窗口才算拖出去
func fuseClampStage(c *ui.Context, stage ui.Rect, pt ui.Point) ui.Point {
	if fuseDragOutside(c, pt) || pt.X < stage.X {
		return pt
	}
	return ui.Point{X: min(max(pt.X, stage.X), stage.X+stage.W-1), Y: min(max(pt.Y, stage.Y), stage.Y+stage.H-1)}
}

// outside：指针在外框窗口之外（总览里拖并排的一扇到这里松手 = 结束并排）
func fuseDragOutside(c *ui.Context, pt ui.Point) bool {
	w, h := c.Size()
	return pt.X < 0 || pt.Y < 0 || pt.X >= w || pt.Y >= h
}

// note：落点提示变了记一行（拖动期间只在换边、进出舞台时写）。
func (d *fuseRailDrag) note(state string, pt ui.Point, stage ui.Rect) {
	if d.shown != state {
		d.shown = state
		diag.Push("融合: 拖窗口 %d 横排提示 %s（指针 %.0f,%.0f 舞台 %.0f,%.0f %.0f×%.0f）", d.source.ID, state, pt.X, pt.Y, stage.X, stage.Y, stage.W, stage.H)
	}
}

// all：这一格里的全部窗口，拖出外框时一起移除；拖到舞台横排的只有 source。
func (a *app) fuseRailBegin(f *fusion, source *fuseSlot, all ...*fuseSlot) *fuseRailDrag {
	if v := f.overview; v != nil && v.zoom != nil {
		v.reverse()
	}
	return &fuseRailDrag{source: source, all: all, current: f.cur, pair: f.split, esc: a.dropEsc.Load()}
}

func (d *fuseRailDrag) valid(a *app, f *fusion) bool {
	if a.fuse != f || f.cur == nil || d.esc != a.dropEsc.Load() || f.cur != d.current || f.split != d.pair ||
		f.shot || f.parked || f.moving() || f.resize != nil || a.fuseDropBusy() ||
		f.overview != nil && (f.overview.selecting || f.overview.zoom != nil) {
		return false
	}
	if d.join && !f.has(d.source.ID) {
		return !f.cur.away && len(f.slots) < fuseMaxSlots
	}
	return !d.source.away && !f.cur.away && slices.Contains(f.slots, d.source)
}

// placement：松手后的并排（nil = 这里松手不并排）。
//   - 拖的是并排里的一扇：指针对着哪列它就换到哪，其余按原顺序让开，各自宽度不变（用户 2026-12-15）
//   - 还没并排：当前窗口和它各占一半，指针在哪侧它就去哪侧
//   - 已经并排：指针对着某扇中央就只替换这一扇；靠边时插入，放不下再按加入顺序替换
func (d *fuseRailDrag) placement(a *app, f *fusion, stage ui.Rect, pt ui.Point) *fuseSplit {
	if stage.W < 2*fuseRailHintMin || !stage.Contains(pt.X, pt.Y) || !d.valid(a, f) {
		return nil
	}
	old := f.split
	if i := old.index(d.source); i >= 0 {
		if stage.W < float32(len(old.slots))*fuseRailHintMin {
			return nil
		}
		return old.moved(i, d.column(pt.X, fuseSplitPlan(stage, old.shares)))
	}
	if d.source == f.cur {
		return nil
	}
	if old == nil {
		p := fuseSplitOf(f.cur, d.source)
		if d.column(pt.X, fuseSplitPlan(stage, p.shares)) == 0 {
			p.slots = []*fuseSlot{d.source, f.cur}
		}
		return p
	}
	// 按现有窗格判断，不能按插入后的等分位置算，否则宽窄不一时会落错缝。
	shares := old.shares
	// 应用最小宽度可能让实际分隔线偏离请求。命中和提示都按读回的位置，普通取整仍保留原比例。
	usable := f.stage.W - float64(len(old.slots)-1)*fuseSplitGap
	for i, r := range old.frames {
		if delta := r.W - usable*old.shares[i]; delta > 1 || delta < -1 {
			shares = make([]float64, len(old.frames))
			for j, fr := range old.frames {
				shares[j] = fr.W / usable
			}
			break
		}
	}
	at := 0
	for i, col := range fuseSplitPlan(stage, shares) {
		if pt.X < col.X+col.W/4 {
			break
		}
		if pt.X <= col.X+3*col.W/4 {
			p := old.replaced(old.slots[i], d.source)
			p.fixed = slices.Clone(old.frames)
			p.shares = slices.Clone(shares)
			return p
		}
		at++
	}
	if fuseSplitFits(float64(stage.W), append(slices.Clone(old.slots), d.source)) {
		return old.with(d.source, at)
	}
	return old.replaced(old.oldest(), d.source)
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
func (a *app) fuseRailRelease(c *ui.Context, f *fusion, it fuseRailItem, pt ui.Point) func() {
	d := f.railDrag
	if d == nil {
		d = a.fuseRailBegin(f, it.beside(f.cur), it.slots...)
	}
	s := d.source
	if !slices.Contains(it.slots, s) {
		return nil
	}
	// 只有按住期间真正拖起过图标才允许分离。仅松手坐标跳到窗外不算。
	if f.railDrag != nil && d.removeAt(c, a, f, pt) {
		return func() {
			if d.valid(a, f) {
				a.fuseDetachByUser(d.all...)
				if a.fuse == f && f.overview == nil {
					a.fuseYieldMoveKey(f)
				}
			}
		}
	}
	if drop := a.fuseSplitRelease(c, f, d, pt, nil); drop != nil {
		return drop
	}
	// 台前调度一次只把一组应用放在台上：收在左侧的成员和当前窗口不在同一组，置前它会把当前窗口收走，没法并排。
	// 把它的缩略图拖到中央一次，台前调度就把两者编进同一组（用户 2026-12-15：拖到中间没反应）。
	if s == f.cur || !a.fuseRailStage(c, f).Contains(pt.X, pt.Y) {
		return nil
	}
	switch {
	case f.shelved(): // 整个融合都被收在左侧（前台是融合外的应用）：舞台是空的，先把融合换回来
		return func() {
			diag.Push("融合: 拖窗口 %d 去横排，融合在台前调度左侧，先换回来", s.ID)
			a.fuseSwitch(f.cur)
			a.showHUD("info", trAs("请再拖一次", "Drag again"))
		}
	case s.away && s.absence == macos.StageShelf: // 不在当前组：替用户把缩略图拖上台编进来，再拖一次就能并排
		return func() {
			diag.Push("融合: 窗口 %d 在台前调度左侧，先编进当前组", s.ID)
			a.fuseStageGroup(f, "拖去横排", []*fuseSlot{s}, func(ok []uint32, _ bool) {
				if len(ok) == 1 {
					a.showHUD("ok", trAs("已加入当前组，请再拖一次", "Added to this set. Drag again"))
				}
			})
		}
	}
	return nil
}

func (a *app) fuseSplitRelease(c *ui.Context, f *fusion, d *fuseRailDrag, pt ui.Point, previews []fuseOverviewPreview) func() {
	v := f.overview
	stage := a.fuseRailStage(c, f)
	at := pt
	if previews != nil {
		at = fuseClampStage(c, stage, pt)
	}
	p := d.placement(a, f, stage, at)
	if p == nil {
		// 总览里把并排的一扇拖出外框松手：结束并排，留下的那扇从提示里的位置放大铺满舞台
		if partner := f.split.partner(d.source); previews != nil && f.split.has(d.source) && fuseDragOutside(c, pt) && d.valid(a, f) {
			var zoom *fuseOverviewZoom
			if !v.reduced && d.peer.W > 0 && partner != nil {
				zoom = &fuseOverviewZoom{slot: partner, from: d.peer, gridFrom: v.grid}
			}
			return func() {
				if f.overview != v || !d.valid(a, f) {
					return
				}
				v.zoom = zoom
				a.fuseSplitDraggedOut(d.source)
				if f.overview == v && zoom == nil {
					f.closeOverview()
				}
			}
		}
		return nil
	}
	if f.split != nil && slices.Equal(p.slots, f.split.slots) {
		return nil // 拖回原来的位置：不动
	}
	var zoom *fuseOverviewZoom
	if previews != nil && !v.reduced {
		// 在本帧读取两张预览的位置，落位后再按窗口实际接受的尺寸绘制。
		zoom = &fuseOverviewZoom{slot: d.source, peer: p.partner(d.source), gridFrom: v.grid}
		for _, item := range previews {
			switch item.slot {
			case zoom.slot:
				zoom.from = item.box.Bounds()
			case zoom.peer:
				zoom.peerFrom = item.box.Bounds()
			}
		}
		// 拖着的缩略图、提示里留下那扇的缩略图在哪，就从哪放大，不先跳回卡片
		if d.float.W > 0 {
			zoom.from = d.float
		}
		if d.peer.W > 0 {
			zoom.peerFrom = d.peer
		}
	}
	return func() {
		if f.overview != v || !d.valid(a, f) {
			return
		}
		was := f.cur
		if d.join && !a.fuseTakeIn(f, d.source) {
			return
		}
		if zoom != nil {
			v.zoom = zoom // 摆的期间停在起点（advance 看 placing），摆好后放大
		}
		var photo *fusePhoto
		if previews == nil { // 左栏拖进来：松手后接着拿落点块里的图过渡到并排位置（fusion_photo.go）
			if photo = a.fusePhotoSplit(f, p, fuseSplitHintBoxes(stage, p.shares), d.cards); photo != nil {
				f.photo = photo
				a.fuseRepaint()
			}
		}
		a.fusePlaceSplit(f, p, d.source, func(bool) {
			if photo != nil {
				a.fusePhotoPlaced(f, photo)
			}
			if f.split != p {
				if zoom != nil && v.zoom == zoom {
					v.zoom = nil
					a.fuseRepaint()
				}
				if d.join && a.fuse == f { // 没横排成（放不下……已经提示过）：不留在融合里，放回原位
					a.fuseDetach(d.source, "没能横排", true)
				}
				return
			}
			a.fuseSnapshot()
			if d.join {
				a.fuseDropUndo(f, d.source, was)
			}
			if zoom == nil {
				f.yieldFrameKey()
			}
		})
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
	grab := f.overviewGrab() // fuseOverviewImage 只在测试里有，正式运行时是 nil：直接调它会让应用崩掉
	for _, s := range p.slots {
		id, pid := s.ID, s.PID
		fuseAsync(func() {
			img, _ := grab(id, pid)
			if img == nil {
				return
			}
			a.onMain(func() {
				if f.railDrag != d || !d.valid(a, f) || s.ID != id || s.PID != pid || s.away || !fuseCanCapture() {
					return
				}
				a.shadeFrost(s, img)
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
	if d.list {
		// 列表画在浮层里，跟手的小图也要，不然被它盖住
		ui.Overlay(c, func() {
			a.fuseDragFollow(c, k, f, d, pt, map[*fuseSlot]fuseOverviewCard{d.source: {thumb: d.thumb}})
		})
		if !d.out {
			return
		}
	}
	// 只有左栏图标支持拖出外框分离。
	if d == f.railDrag && !d.list {
		if d.removeAt(c, a, f, pt) {
			d.showRemove(a, f, pt)
			return
		}
		d.remove.close()
	}
	stage := a.fuseRailStage(c, f)
	card := d != f.railDrag // 总览里拖卡片：缩略图跟着指针走
	cards := f.overviewCards()
	at := pt
	if card {
		at = fuseClampStage(c, stage, pt)
	}
	var targets []fuseSplitTarget
	if old := f.split; card && old.has(d.source) && fuseDragOutside(c, pt) && d.valid(a, f) {
		// 并排的一扇拖出外框：两扇时留下的那扇铺满舞台、松手结束并排；三扇以上时其余各扇等分，松手把它移出并排
		d.note("移出横排：在外框外", pt, stage)
		if partner := old.partner(d.source); partner != nil {
			targets = []fuseSplitTarget{{slot: partner, left: stage.X, width: stage.W, side: trAs("松开结束横排", "Release to end split"), lead: true}}
		} else {
			rest := old.without(d.source)
			targets = fuseSplitPlanTargets(stage, rest, nil, func(i int, _ *fuseSlot) string {
				if i == 0 {
					return trAs("松开移出横排", "Release to remove")
				}
				return itoa(i+1) + " / " + itoa(len(rest.slots))
			})
		}
	} else if p := d.placement(a, f, stage, at); p != nil {
		i := p.index(d.source)
		d.note(itoa(i+1)+"/"+itoa(len(p.slots)), pt, stage)
		if !card {
			cards = a.fuseSplitCards(f, d, p)
		}
		old := f.split
		same := old != nil && slices.Equal(p.slots, old.slots)
		var gone *fuseSlot // 被替换掉的那扇
		if old != nil && !old.has(d.source) && len(p.slots) == len(old.slots) {
			gone = old.slots[i]
		}
		targets = fuseSplitPlanTargets(stage, p, d.source, func(j int, s *fuseSlot) string {
			n := len(p.slots)
			switch {
			case s != d.source && n == 2 && j == 0:
				return trAs("左侧", "Left")
			case s != d.source && n == 2:
				return trAs("右侧", "Right")
			case s != d.source:
				return itoa(j+1) + " / " + itoa(n)
			case gone != nil:
				return trAs("松开替换 ", "Replace ") + a.fuseSplitName(f, gone)
			case same && n == 2 && j == 0:
				return trAs("松开放回左侧", "Release to keep left")
			case same && n == 2:
				return trAs("松开放回右侧", "Release to keep right")
			case same:
				return trAs("松开放回原位", "Release to keep")
			case n == 2 && j == 0:
				return trAs("松开放在左侧", "Drop on left")
			case n == 2:
				return trAs("松开放在右侧", "Drop on right")
			default:
				return trAs("松开放在这里", "Drop here")
			}
		})
	} else {
		why := "无：不在舞台上"
		switch {
		case !d.valid(a, f):
			why = "无：当前不能横排"
		case d.source == f.cur:
			why = "无：拖的是当前窗口"
		}
		d.note(why, pt, stage)
	}
	if len(targets) > 0 {
		a.fuseSplitTargets(c, k, f, d, stage, targets, cards, card)
	}
	if card {
		a.fuseDragFollow(c, k, f, d, pt, cards)
	}
}

// fuseSplitTarget：拖去并排时舞台上的一块落点。lead：拖着的那扇要去的地方（或结束并排后铺满的那扇）
type fuseSplitTarget struct {
	slot        *fuseSlot
	left, width float32
	side        string
	lead        bool
}

// fuseSplitPlanTargets：按 plan 各扇的位置画落点块（plan 是松手后的并排）。lead 是拖着的那扇，label 给每块的说明。
func fuseSplitPlanTargets(stage ui.Rect, plan *fuseSplit, lead *fuseSlot, label func(i int, s *fuseSlot) string) []fuseSplitTarget {
	cols := fuseSplitPlan(stage, plan.shares)
	out := make([]fuseSplitTarget, len(plan.slots))
	for i, s := range plan.slots {
		// 落点块之间不留缝：块自己四周内缩（fuseSplitTargets），相邻两块的边线不挤在一起
		left, right := cols[i].X, cols[i].X+cols[i].W
		if i > 0 {
			left -= fuseSplitGap / 2
		}
		if i < len(cols)-1 {
			right += fuseSplitGap / 2
		}
		out[i] = fuseSplitTarget{slot: s, left: left, width: right - left, side: label(i, s), lead: s == lead}
	}
	return out
}

func (a *app) fuseSplitName(f *fusion, s *fuseSlot) string {
	if a.shadeHides(s) {
		return shadeTitle()
	}
	if f.multiWindow(s) {
		return s.App + " · " + clipRunes(s.Title, 20)
	}
	return s.App
}

// overviewCards：总览开着时它已在刷新的预览
func (f *fusion) overviewCards() map[*fuseSlot]fuseOverviewCard {
	if v := f.overview; v != nil {
		return v.cards
	}
	return nil
}

// fuseSlideMotion：落点块按窗口认身份，换边、铺满时从原位置滑过去，不瞬间换位（用户 2026-12-15：融合里的切换都要有动效）
func fuseSlideMotion(c *ui.Context) ui.ElementTransition {
	if reduceMotion(c) {
		return ui.ElementTransition{Duration: -1}
	}
	return ui.ElementTransition{Animation: &springSnappy, Position: true, Size: true, Colors: true,
		Enter: &ui.Motion{Scale: .97}, Exit: &ui.Motion{}, ExitDuration: 140 * time.Millisecond}
}

// fuseSplitTargets：舞台上铺一层实色底，再按窗口画每块落点。拖着的那扇（总览里）只留虚线落位框，缩略图跟着指针。
func (a *app) fuseSplitTargets(c *ui.Context, k tokens, f *fusion, d *fuseRailDrag, stage ui.Rect, targets []fuseSplitTarget, cards map[*fuseSlot]fuseOverviewCard, card bool) {
	plate := ui.Box(c).Absolute().Left(stage.X).Top(stage.Y).Size(stage.W, stage.H).Radius(fuseHoleRadius).Key("split-plate").IgnoreInput(true)
	if slices.ContainsFunc(targets, func(t fuseSplitTarget) bool { return cards[t.slot].thumb != nil }) {
		// 缩略图下铺实色，避免与原窗口文字和总览中的卡片重叠。
		plate.Background(ui.RGB(k.window.R, k.window.G, k.window.B))
	}
	if !reduceMotion(c) {
		plate.Transition(ui.ElementTransition{Duration: 140 * time.Millisecond, Colors: true, Enter: &ui.Motion{}, Exit: &ui.Motion{}})
	}
	d.peer = ui.Rect{}
	// 拖着的那扇的落位块先画：换边时两块交错，留下那扇的缩略图压在上面，读起来是一扇窗在滑
	slices.SortStableFunc(targets, func(x, y fuseSplitTarget) int {
		if x.lead == y.lead {
			return 0
		}
		if x.lead {
			return -1
		}
		return 1
	})
	for _, t := range targets {
		s := t.slot
		line, fill := k.fg.Alpha(.32), k.window.Alpha(.46)
		if t.lead {
			line = fuseDropColor(k, true, false)
			fill = line.Alpha(.18)
		}
		box := ui.Column(c).Absolute().Left(t.left+5).Top(stage.Y+7).Size(t.width-10, stage.H-14).Center().Gap(14).Radius(rr(16)).
			PassThrough().Key("split-target-" + itoa(int(s.ID))).Transition(fuseSlideMotion(c))
		box.Border(2, line).Background(fill)
		if !t.lead {
			box.BorderStyle(ui.BorderDashed)
		}
		box.Children(func() {
			ink := k.muted
			if t.lead {
				ink = line
			}
			if thumb := a.slotShot(s, cards[s].thumb); thumb != nil {
				w, h := thumb.Size()
				ratio := float32(w) / float32(h)
				// 宽度跟着块走（块在滑动、变宽时缩略图不溢出），最大到块宽、舞台高允许的大小
				pic := ui.Box(c).FillWidth().Margin(0, 16).MaxWidth(min(t.width-42, (stage.H-126)*ratio)).AspectRatio(ratio).Radius(rr(10))
				if card && s == d.source {
					// 缩略图在指针下面：这里只留落位框
					pic.Border(1.5, line.Alpha(.55)).BorderStyle(ui.BorderDashed)
				} else {
					pic.Clip().Background(k.card).Shadow(0, 6, 20, -5, k.floatShadowB).Border(1, k.floatBorder).Children(func() {
						ui.Image(c, thumb).Fill().Fit(ui.Contain)
					})
					d.peer = pic.Bounds()
				}
			}
			width := t.width
			pad := float32(12)
			if width < 166 {
				pad = 6
			}
			ui.Row(c).Width(min(204, width-24)).Height(66).Padding(0, pad).Gap(10).AlignItems(ui.Center).Background(k.card).Radius(rr(14)).Border(1, k.floatBorder).Shadow(0, 5, 18, -4, k.floatShadowB).Children(func() {
				if width >= 166 {
					if img, glyph := a.slotFace(s); img != nil {
						ui.Image(c, img).Size(32, 32).Shrink(0)
					} else {
						licon(c, glyph, 26, ink)
					}
				}
				ui.Column(c).Grow(1).Basis(0).Gap(3).Children(func() {
					text(c, a.fuseSplitName(f, s), 14, 19, 600, k.fg).FillWidth().SingleLine()
					text(c, t.side, 12, 17, 550, ink).FillWidth().SingleLine()
				})
			})
		})
	}
}

// fuseDragFollowScale：拿起的缩略图缩到卡片的这么大跟着指针，露出下面的落点
const fuseDragFollowScale = .72

// fuseDragFollow：总览里拖卡片、悬停列表里拖一行，窗口缩略图跟着指针走（用户 2026-12-15：「窗口拖不出来」）。没有预览时是应用图标。
func (a *app) fuseDragFollow(c *ui.Context, k tokens, f *fusion, d *fuseRailDrag, pt ui.Point, cards map[*fuseSlot]fuseOverviewCard) {
	thumb := a.slotShot(d.source, cards[d.source].thumb)
	w, h := d.from.W, d.from.H
	if thumb == nil && !d.list || w <= 0 || h <= 0 {
		// 卡片的缩略图保留在原处，只让应用图标跟随指针。
		slot := ui.Box(c).Absolute().Left(pt.X-fuseRailCell/2).Top(pt.Y-fuseRailCell/2).Size(fuseRailCell, fuseRailCell).
			IgnoreInput(true).AccessHidden(true).Opacity(.75)
		slot.Children(func() {
			icon := a.fuseRailApp(c, k.window, f, fuseRailItem{slots: []*fuseSlot{d.source}, at: d.source}, slices.Index(f.slots, d.source))
			fuseRailIconMotion(c, slot, icon, false, true, false, 0, 0)
		})
		d.float = ui.Rect{}
		return
	}
	sc := float32(fuseDragFollowScale)
	if d.list { // 缩到和左栏图标差不多大
		sc = .6
	}
	r := ui.Rect{X: pt.X - d.grab.X*sc, Y: pt.Y - d.grab.Y*sc, W: w * sc, H: h * sc}
	d.float = r
	lift := ui.Box(c).Absolute().Left(r.X).Top(r.Y).Size(r.W, r.H).Radius(rr(10)).Clip().Background(k.card).
		Border(1, k.floatBorder).Shadow(0, 16, 36, -8, k.floatShadowB).IgnoreInput(true).AccessHidden(true).Key("split-follow")
	if !reduceMotion(c) {
		// 拿起时从卡片大小缩到跟手大小；位置每帧跟着指针，不做补间
		lift.Transition(ui.ElementTransition{Duration: 160 * time.Millisecond, Shadows: true, Enter: &ui.Motion{Scale: 1 / sc, Opacity: .9}})
	}
	if d.list { // 拖出列表后挪到指针右下方：落点块的说明就在指针下面，不盖住它
		var to float32
		if d.out {
			to = 1
		}
		if reduceMotion(c) {
			lift.Jump("aside", to)
		}
		t := lift.AnimateTo("aside", to, tweenControl)
		lift.Left(r.X + (pt.X+12-r.X)*t).Top(r.Y + (pt.Y+22-r.Y)*t)
	}
	lift.Center().Children(func() {
		if thumb == nil {
			a.fuseRailFace(c, d.source, 22, fuseInkOn(k.card))
			return
		}
		ui.Image(c, thumb).Fill().Fit(ui.Contain)
	})
}
