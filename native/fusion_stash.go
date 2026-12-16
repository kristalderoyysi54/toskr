package main

import (
	"fmt"
	"slices"

	"github.com/egoist/mygo"
	"github.com/egoist/mygo/ui"

	"github.com/toskr/native/internal/diag"
	"github.com/toskr/native/internal/macos"
	"github.com/toskr/native/internal/store"
)

// 笔记窗的把手与暂存（用户 2026-12-16，参照 Dia 分屏窗格左上角的把手）：
//   - 停在融合里的笔记窗左上角一枚 ⠿ 把手。按住拖：窗口不动，舞台上走并排的替身（同按标题栏拖，fusion_split_swap.go），
//     对着别的位置松手换过去，拖出外框移出并排；拖到右侧侧脊上松手 = 暂存
//   - 暂存：笔记窗从舞台拿下来、窗口藏起，其余各扇等分补上；侧脊上多一格（标题 + 图标），点它放回舞台、和当前窗口并排，
//     悬停出 ✕ 关掉。只有笔记能暂存，应用的窗口没有把手
//   - 最多暂存 fuseStashMax 条，再多关掉最早那条（内容随关窗保存）；退出融合时暂存的随之关掉
//   - 侧脊上的笔记格右键「钉在侧脊」（用户 2026-12-16）：钉住的常驻在最上面，窗口关了、退出再进融合都还在，点它在融合里打开

const fuseStashMax = 5

// fuseGripStart：按下了笔记窗 pane 的把手。在并排里：走并排的替身（同按标题栏拖）；单独一扇：只这一扇的拖动状态（f.lift），
// 替身同样缩小跟着光标走，舞台上露出接着顶上来的那扇（用户 2026-12-16：单独一扇时拖不动）。
func (a *app) fuseGripStart(pane *detailPane) {
	f := a.fuse
	s := a.fuseOwnSlot(pane)
	if f == nil || s == nil || f.grip != nil || !slices.Contains(f.slots, s) || f.placing || f.resize != nil || f.shot || a.fuseDropBusy() {
		return
	}
	f.grip = s
	pt := fuseCursor()
	if p := f.split; p.has(s) {
		if !p.live {
			i := p.index(s)
			fr := p.frames[i]
			p.dragged = s
			p.grab = ui.Point{X: float32(float64(pt.X) - fr.X), Y: float32(float64(pt.Y) - fr.Y)}
			a.fuseSplitDragTrack(p, i)
		}
	} else {
		fr := f.stage
		f.lift = &fuseSplit{slots: []*fuseSlot{s}, frames: []macos.Rect{fr}, shares: []float64{1}, dragged: s,
			grab: ui.Point{X: float32(float64(pt.X) - fr.X), Y: float32(float64(pt.Y) - fr.Y)}}
		a.fuseSplitDragTrack(f.lift, 0)
	}
	a.fuseGripOver()
	diag.Push("融合: 按住笔记窗 %d 的把手（单独一扇=%v）", s.ID, f.lift != nil)
}

// fuseGripTick：按着把手的一拍（约 0.1 秒）；松手时按最后一拍的落点处理。
func (a *app) fuseGripTick() {
	f := a.fuse
	s := f.grip
	p := f.split
	in := p.has(s) && p.dragged == s
	if f.lift != nil {
		p, in = f.lift, true
	}
	if !slices.Contains(f.slots, s) { // 拖着的时候它没了（关掉、融合在收拾）
		a.fuseGripEnd(p, in)
		return
	}
	if fuseMouseDown() {
		if in {
			a.fuseSplitDragTrack(p, p.index(s))
		}
		a.fuseGripOver()
		return
	}
	stash, solo := f.stashHot, f.lift != nil
	pop := in && p.out && s.own != nil && len(f.slots) > 1
	var shot *ui.Bitmap
	var from ui.Rect
	var grab ui.Point
	if in { // 松手前替身在哪、用的哪张图：收回 / 落回从那里接着飞
		shot, grab = p.shots[s], p.grab
		from = f.stageView(p.frames[p.index(s)])
		if p.stood {
			from = p.float
		}
	}
	a.fuseGripEnd(p, false)
	switch {
	case stash:
		if in {
			a.fuseSplitDragReset(p)
		}
		a.fuseStashNow(s, shot, from)
	case pop:
		a.fuseSplitDragReset(p)
		a.fuseOwnPopOut(s, grab)
	case !in:
	case solo: // 单独一扇原位松手：替身落回舞台再淡掉（下面的真窗口没动过）
		stood := p.stood
		a.fuseSplitDragReset(p)
		if stood && fuseFlies(f) {
			f.fly = &fuseFly{slot: s, bmp: shot, from: from, stage: f.stageView(f.stage), back: true}
		}
	case p.out:
		a.fuseSplitDragReset(p)
		a.fuseSplitDraggedOut(s)
	case p.to != p.index(s) || p.stood: // 画过替身：原位松手也由替身过渡回去
		a.fuseSplitSwap(p, s, p.frames[p.index(s)])
	default:
		a.fuseSplitDragReset(p)
	}
}

// fuseGripEnd：这次按把手结束，清掉状态（reset：顺带清掉并排的拖动状态）。
func (a *app) fuseGripEnd(p *fuseSplit, reset bool) {
	f := a.fuse
	f.grip, f.stashHot, f.lift = nil, false, nil
	if reset {
		a.fuseSplitDragReset(p)
	}
	a.fuseRepaint()
}

// fuseGripOver：光标在不在右侧侧脊上（暂存的落点）。融合里只剩这一扇时不能暂存（暂存了融合就空了）。
func (a *app) fuseGripOver() {
	f := a.fuse
	pt := fuseCursor()
	spine := fusePanelRect(f.frame, fuseSpineW, false)
	hot := len(f.slots) > 1 && !fuseOutside(pt, spine)
	if hot != f.stashHot {
		f.stashHot = hot
		a.fuseRepaint()
	}
}

// fuseOwnPopOut：笔记的把手拖出外框松手（用户 2026-12-16）——离开融合、回成独立窗口，摆在松手的地方（大小同停进来之前），
// 夹在光标所在屏的可用区域里。走用户分离（fuseDetachByUser）：气泡里能撤销，撤销 = 重新停进来。
func (a *app) fuseOwnPopOut(s *fuseSlot, grab ui.Point) {
	r := fusePopRect(s.Origin, grab, fuseCursor())
	s.Origin = macos.Rect{X: float64(r.X), Y: float64(r.Y), W: float64(r.Width), H: float64(r.Height)}
	diag.Push("融合: 笔记窗 %d 的把手拖出外框松手，回成独立窗口（%d,%d）", s.ID, r.X, r.Y)
	a.fuseDetachByUser(s)
}

// fusePopRect：笔记拖出外框在 pt 松手时独立窗口落在哪——大小同停进来之前（o），按住的点仍在光标下（横向最多到一半、
// 纵向最多 40pt：替身缩小过，按住的点换算回原大小会偏），夹在光标所在屏的可用区域里。
func fusePopRect(o macos.Rect, grab ui.Point, pt mygo.Point) mygo.Rectangle {
	work := fuseWorkArea(pt)
	gx, gy := min(float64(grab.X), o.W/2), min(float64(grab.Y), 40)
	x := max(min(float64(pt.X)-gx, float64(work.X+work.Width)-o.W), float64(work.X))
	y := max(min(float64(pt.Y)-gy, float64(work.Y+work.Height)-o.H), float64(work.Y))
	return mygo.Rectangle{X: int(x), Y: int(y), Width: int(o.W), Height: int(o.H)}
}

// fusePopGuide：拖着笔记出了外框时，在松手会落的地方画虚线轮廓（用户 2026-12-16 选 2）：外框画不到外框外，
// 替身一出外框就被裁掉，只剩描边和气泡，看不出窗口会落在哪。轮廓跟着光标走，回到外框里就撤。
func (a *app) fusePopGuide(p *fuseSplit, out bool, pt mygo.Point) {
	f := a.fuse
	s := p.dragged
	if !out || s == nil || s.own == nil || len(f.slots) < 2 {
		p.pop = mygo.Rectangle{}
		p.guide.close()
		return
	}
	p.pop = fusePopRect(s.Origin, p.grab, pt)
	if a.panel != nil {
		p.guide.show("Toskr Fusion Pop", p.pop, func(c *ui.Context) { fusePopView(c, s) })
	}
}

// fusePopView：落点轮廓——淡主色底、虚线主色边，正中一张小卡：笔记标题 +「松开在这里打开」。
func fusePopView(c *ui.Context, s *fuseSlot) {
	registerFonts()
	k := tok(c)
	c.Root().Background(ui.Transparent)
	accent := stok(c).primary
	ground := fuseMixColor(k.window, accent, .1)
	ground.A = 120
	ui.Box(c).Fill().Radius(rr(12)).Background(ground).Center().Draw(func(p *ui.Painter, r ui.Rect) {
		p.StrokeDashed(r, accent.Alpha(.85), rr(12), 1.5)
	}).Children(func() {
		w, _ := c.Size()
		ui.Column(c).MaxWidth(max(120, w-48)).Padding(10, 16).Radius(rr(10)).Background(k.window.Alpha(.94)).Gap(3).AlignItems(ui.Center).Children(func() {
			ui.Row(c).Gap(6).AlignItems(ui.Center).Children(func() {
				licon(c, "file-text", 14, accent)
				text(c, s.Title, 13, 18, 500, k.fg).SingleLine()
			})
			text(c, trAs("松开在这里打开", "Release to open here"), 11, 15, 400, k.muted).SingleLine()
		})
	})
}

// fuseOwnPopMenu：侧脊上笔记格右键「移出融合，变回独立窗口」（用户 2026-12-16 选 1）——外框铺满整屏时拖不出外框，这是出口。
// 在舞台上的走用户分离（摆回停进来之前的位置，气泡里能撤销）；暂存着的直接摆回那里、露出来。
func (a *app) fuseOwnPopMenu(s *fuseSlot) {
	f := a.fuse
	switch {
	case f == nil || s.own == nil:
	case slices.Contains(f.stash, s):
		f.stash = slices.DeleteFunc(f.stash, func(x *fuseSlot) bool { return x == s })
		o := s.Origin
		s.own.win.Undock(mygo.Rectangle{X: int(o.X), Y: int(o.Y), Width: int(o.W), Height: int(o.H)})
		diag.Push("融合: 暂存的笔记窗 %d 右键移出融合，回成独立窗口", s.ID)
		a.showHUD("ok", fmt.Sprintf(trAs("已移出融合：%s", "Moved out of fusion: %s"), s.Title))
		a.fuseRepaint()
	case slices.Contains(f.slots, s) && len(f.slots) > 1:
		diag.Push("融合: 笔记窗 %d 右键移出融合，回成独立窗口", s.ID)
		a.fuseDetachByUser(s)
	}
}

// fuseStash：把笔记那扇收回侧脊（窗口藏起，侧脊上多一格）。要飞的话先在后台取这一栏的图（自己的窗口不要录屏授权），
// 取到（或没取到）再藏窗、飞；期间融合换了、这扇已经不在舞台上就不收，正在摆窗口时说一声。
func (a *app) fuseStash(s *fuseSlot) {
	f := a.fuse
	if s.own == nil || len(f.slots) < 2 || !slices.Contains(f.slots, s) {
		return
	}
	if !fuseFlies(f) {
		a.fuseStashNow(s, nil, ui.Rect{})
		return
	}
	fr := f.stage
	if p := f.split; p.has(s) {
		fr = p.frames[p.index(s)]
	}
	id, pid := s.ID, s.PID
	fuseAsync(func() {
		img := fusePhotoTake(id, pid, fr.W, fr.H)
		a.onMain(func() {
			if a.fuse != f || s.own == nil || len(f.slots) < 2 || !slices.Contains(f.slots, s) {
				return
			}
			if f.placing || f.grip != nil || f.resize != nil {
				a.showHUD("info", trAs("融合正在调整窗口，稍后再收", "Fusion is busy, try again shortly"))
				return
			}
			var bmp *ui.Bitmap
			if img != nil {
				bmp = ui.NewBitmap(img)
				s.own.thumb = ui.NewBitmap(fuseHalf(img))
			}
			a.fuseStashNow(s, bmp, f.stageView(fr))
		})
	})
}

// fuseStashNow：收回侧脊这一下（bmp / from：飞的图和起点，from 为空时不飞）。
func (a *app) fuseStashNow(s *fuseSlot, bmp *ui.Bitmap, from ui.Rect) {
	f := a.fuse
	if s.own == nil || len(f.slots) < 2 || !slices.Contains(f.slots, s) {
		return
	}
	if fuseFlies(f) && from.W > 0 && from.H > 0 {
		f.fly = &fuseFly{slot: s, bmp: bmp, stage: from}
	}
	s.own.win.Hide()
	a.fuseDetach(s, "暂存", false)
	if a.fuse != f {
		return
	}
	f.stash = append(f.stash, s)
	if len(f.stash) > fuseStashMax {
		old := f.stash[0]
		f.stash = f.stash[1:]
		old.own.win.Close()
		a.showHUD("info", tr("暂存最多 5 条，已关掉最早的一条"))
	}
	diag.Push("融合: 暂存笔记窗 %d，暂存共 %d 条（飞=%v 有图=%v）", s.ID, len(f.stash), f.fly != nil && f.fly.slot == s, bmp != nil)
	a.fuseRepaint()
}

// fuseUnstash：把暂存的笔记放回舞台，和当前窗口并排；收回时留的小图从侧脊那一格长到它那一栏。融合正忙时留在暂存里。
func (a *app) fuseUnstash(s *fuseSlot) {
	f := a.fuse
	i := slices.Index(f.stash, s)
	if i < 0 {
		return
	}
	f.stash = slices.Delete(f.stash, i, i+1)
	if fuseFlies(f) && a.fuseOwnReady() {
		np, _ := f.ownPlan(s)
		col := f.ownColumn(np, s)
		to := f.stageView(macos.Rect{X: float64(col.X), Y: float64(col.Y), W: float64(col.Width), H: float64(col.Height)})
		f.fly = &fuseFly{slot: s, bmp: s.own.thumb, stage: to, in: true, tabY: s.own.tabY, until: fuseNow().Add(fuseFlyMax)}
	}
	landed := func(ok bool) {
		if fl := f.fly; fl != nil && fl.slot == s && fl.in {
			if ok {
				fl.placed = true
			} else {
				f.fly = nil
			}
			a.fuseRepaint()
		}
	}
	w := s.own.win
	if !a.fuseDockOwn(w, s.ID, s.Title, s.own.pane, s.Origin, func(ok bool, why string) {
		landed(ok)
		if ok {
			w.Focus()
		} else if a.fuse == f { // 没摆成：回到暂存
			f.stash = slices.Insert(f.stash, min(i, len(f.stash)), s)
			w.Hide()
			a.fuseRepaint()
			a.fuseOwnMiss(why, ownMissHeld())
		}
	}) {
		landed(false)
		f.stash = slices.Insert(f.stash, i, s)
		a.fuseOwnMiss(a.fuseOwnBlock(), ownMissHeld())
		return
	}
	diag.Push("融合: 暂存的笔记窗 %d 放回舞台（飞=%v）", s.ID, f.fly != nil && f.fly.slot == s)
	a.fuseRepaint()
}

// fuseShowOwn：用户又打开了停在融合里 / 暂存着的那条笔记：暂存的放回舞台，停着的换过去。
func (a *app) fuseShowOwn(s *fuseSlot) {
	if f := a.fuse; f != nil && slices.Contains(f.stash, s) {
		a.fuseUnstash(s)
		return
	}
	a.fuseSwitch(s)
}

// fuseOwnGone：笔记窗自己关了（⌘W、暂存格上的 ✕、融合收拾时关掉）。
func (a *app) fuseOwnGone(s *fuseSlot) {
	f := a.fuse
	if i := slices.Index(f.stash, s); i >= 0 {
		f.stash = slices.Delete(f.stash, i, i+1)
		a.fuseRepaint()
		return
	}
	a.fuseDetach(s, "笔记窗已关闭", false)
}

// fuseSpineTab：侧脊上的一格笔记。s 为 nil：钉住了、窗口没开着。
type fuseSpineTab struct {
	id, title string
	s         *fuseSlot
	pinned    bool
}

// fuseSpineTabMax：钉住最多几条（再多侧脊放不下停着的和暂存的）。
const fuseSpineTabMax = 6

// fuseSpineTabs：侧脊上的笔记格依次是——钉住的（按钉的先后，窗口开没开都在）、停在融合里的、暂存着的。
func (a *app) fuseSpineTabs(f *fusion) (pinned, docked, held []fuseSpineTab) {
	idOf := func(s *fuseSlot) string {
		if s.own.pane == nil || s.own.pane.st == nil {
			return ""
		}
		return s.own.pane.st.id
	}
	var own []*fuseSlot
	for _, s := range f.slots {
		if s.own != nil {
			own = append(own, s)
		}
	}
	own = append(own, f.stash...)
	pins := a.store.Settings().FusePinnedNotes
	for _, id := range pins {
		t := fuseSpineTab{id: id, pinned: true}
		if i := slices.IndexFunc(own, func(s *fuseSlot) bool { return idOf(s) == id }); i >= 0 {
			t.s, t.title = own[i], own[i].Title
		} else if n, ok := a.store.Note(id); ok {
			t.title = n.Title
			if t.title == "" {
				t.title = preview(n.Text, 24)
			}
		} else {
			continue // 笔记删掉了
		}
		pinned = append(pinned, t)
	}
	for _, s := range own {
		if id := idOf(s); id == "" || !slices.Contains(pins, id) {
			t := fuseSpineTab{id: id, title: s.Title, s: s}
			if slices.Contains(f.stash, s) {
				held = append(held, t)
			} else {
				docked = append(docked, t)
			}
		}
	}
	return
}

// fuseTogglePin：右键侧脊上的笔记格「钉在侧脊 / 取消钉住」。
// 笔记已删掉（剪贴按保留天数清理也算）的钉住顺手拿掉，不占名额。
func (a *app) fuseTogglePin(id string) {
	live := slices.DeleteFunc(slices.Clone(a.store.Settings().FusePinnedNotes), func(x string) bool {
		_, ok := a.store.Note(x)
		return !ok
	})
	if i := slices.Index(live, id); i >= 0 {
		live = slices.Delete(live, i, i+1)
	} else if len(live) >= fuseSpineTabMax {
		a.showHUD("info", fmt.Sprintf(trAs("最多钉住 %d 条笔记", "Up to %d pinned notes"), fuseSpineTabMax))
		return
	} else {
		live = append(live, id)
	}
	a.patchSettings(func(s *store.Settings) { s.FusePinnedNotes = live })
	a.fuseRepaint()
}

// detailPin：详情窗标题栏图钉的状态、提示和点按（full：提示带「新开的卡另开一扇窗」）。停在融合里时就是侧脊的「钉在侧脊」
// （用户 2026-12-16：两处的钉住要一致）；独立窗口时照旧是「固定窗口」（发送后保持打开）。停着的笔记发送后本来就不关窗。
func (a *app) detailPin(id string, full bool) (on bool, tip string, toggle func()) {
	if a.detailDocked() {
		on = slices.Contains(a.store.Settings().FusePinnedNotes, id)
		tip = trAs("钉在侧脊（关掉窗口也常驻）", "Pin to sidebar (stays after closing)")
		if on {
			tip = trAs("取消钉在侧脊", "Unpin from sidebar")
		}
		return on, tip, func() { a.fuseTogglePin(id) }
	}
	on = a.detail.pinned
	tip = tr("固定窗口：发送后保持打开")
	if full {
		tip = tr("固定窗口：发送后保持打开，新开的卡另开一扇窗")
	}
	if on {
		tip = tr("取消固定（发送后恢复自动关窗）")
	}
	return on, tip, func() { a.detail.pinned = !a.detail.pinned } // 同 Tauri：固定只表示发送后不关窗、新卡另开一扇窗，不置顶
}

// fuseStashTabs：侧脊上的笔记格（在常驻按钮下面，y 是从哪儿开始，返回画完之后的 y）。Toskr 自己的内容都列在这里、不占左栏
// （用户 2026-12-16）：钉住的在最上面（左上角小图钉，窗口没开着时淡一些，点它在融合里打开）；再是停在融合里的（在舞台上的
// 标成主色，再点一次收回侧脊）、暂存着的（淡一些）。右键钉住 / 取消钉住。拖着把手时多一格虚线落点。
func (a *app) fuseStashTabs(c *ui.Context, y, height int, groundAt func(float32) ui.Color, hover *fuseSpineTip) int {
	f := a.fuse
	pinned, docked, held := a.fuseSpineTabs(f)
	if len(pinned)+len(docked)+len(held) == 0 && f.grip == nil {
		return y
	}
	z := c.Zoom()
	w := fuseSpineW / z
	tabH := 40
	y += 6
	mid := float32(y+2) / z
	ui.Box(c).Absolute().Top(mid).Left(w/4).Size(w/2, 1/z).Background(fuseInkOn(groundAt(mid)).sel).Key("spine-div-stash").Transition(fuseMoveTr(c))
	y += 8
	room := (height - fuseSpinePad - y) / tabH
	if f.grip != nil {
		room-- // 给落点留一格
	}
	room = max(room, 0)
	// 放不下时钉住的优先，再是停着的，剩下的位置给最近暂存的
	pinned = pinned[:min(len(pinned), room)]
	docked = docked[:min(len(docked), room-len(pinned))]
	tabs := slices.Concat(pinned, docked, held[max(0, len(held)-(room-len(pinned)-len(docked))):])
	for _, t := range tabs {
		s := t.s
		top, ch := float32(y)/z, float32(tabH-4)/z
		if s != nil && s.own != nil { // 收回 / 放回的飞行对准这一格（fusion_fly.go）
			s.own.tabY = float32(y) + float32(tabH-4)/2
		}
		ground := groundAt(top + ch/2)
		ink := fuseInkOn(ground)
		isHeld := s != nil && slices.Contains(f.stash, s)
		on := s != nil && !isHeld && (s == f.cur || f.split.has(s))
		fg, bg := ink.fg.Alpha(.8), ui.Transparent
		tip := t.title + trAs(" · 点按切换过去", " · Click to switch")
		switch {
		case s == nil:
			fg, tip = ink.fg.Alpha(.45), t.title+trAs(" · 已钉住，点按在融合里打开", " · Pinned, click to open in Fusion")
		case isHeld:
			fg, tip = ink.fg.Alpha(.55), t.title+trAs(" · 暂存着，点按放回舞台", " · Held, click to put back")
		case on: // 在舞台上：同侧脊「当前窗口」格的成对前景 / 底色
			if fuseLuma(ground) < .18 {
				fg, bg = ui.RGB(148, 201, 255), ui.RGB(25, 55, 92)
			} else {
				fg, bg = ui.RGB(20, 87, 202), ui.RGB(224, 237, 255)
			}
			tip = t.title + trAs(" · 在舞台上", " · On stage")
			if len(f.slots) > 1 { // 再点一次收回侧脊（用户 2026-12-16）；融合里只剩它时收不了
				tip = t.title + trAs(" · 在舞台上，点按收回侧脊", " · On stage, click to hold")
			}
		}
		key := "pin-" + t.id
		if !t.pinned {
			key = "stash-" + itoa(int(s.ID))
		}
		b := ui.Column(c).Absolute().Top(top).Left(3).Size(w-6, ch).Center().Gap(2).Radius(rr(8)).Key(key).
			Transition(fuseMoveTr(c)).Role(ui.RoleButton).Label(tip).Focusable()
		if !f.open && !f.hidesSpine() && !f.shot && !f.slide.active {
			// 侧脊只有 46 点宽：提示同上面各格，交给外框画在侧脊左边（fusion_view.go）
			tipY := float32(y) + float32(tabH-4)/2
			ui.TooltipBase(c, b, func(t ui.Element) {
				t.AccessHidden(true)
				*hover = fuseSpineTip{tip, tipY}
			})
		}
		hot := b.Hovered()
		if hot {
			if on {
				bg = fuseMixColor(bg, fg, .10)
			} else {
				bg = ink.track
			}
		}
		fadeColor(b, "bg", bg, tweenControl)
		fg = b.AnimateColor("fg", fg, tweenControl)
		if !reduceMotion(c) {
			b.AnimatePose(ui.Pose{Scale: pressScale(b.Pressed(), .93)}, tweenControl)
		}
		closed := false
		b.Children(func() {
			ui.Column(c).Center().Gap(2).Key("face").Transition(fusePopTr(c)).Children(func() {
				licon(c, "file-text", 14, fg)
				text(c, t.title, 9, 12, 500, fg).MaxWidth(w - 10).SingleLine()
			})
			if t.pinned {
				ui.Box(c).Absolute().Top(2).Left(3).Key("pin").PassThrough().Transition(fusePopTr(c)).
					Children(func() { liconFilled(c, "pin", 8, fg.Alpha(.7)) })
			}
			if hot && s != nil {
				x := ui.Box(c).Absolute().Top(-3).Right(-3).Size(14, 14).Radius(7).Background(ground).Border(1, ink.sel).Center().
					Key("x").Transition(fusePopTr(c)).Role(ui.RoleButton).Label(trAs("关闭这条笔记", "Close this note"))
				x.Children(func() { licon(c, "x", 9, ink.fg) })
				closed = x.Clicked()
			}
		})
		id := t.id
		if id != "" {
			b.ContextMenu(func(m *ui.Menu) {
				label := trAs("钉在侧脊", "Pin to sidebar")
				if t.pinned {
					label = trAs("取消钉住", "Unpin")
				}
				if m.Item(label).Chosen() {
					a.onMain(func() { a.fuseTogglePin(id) })
				}
				if s != nil {
					if slices.Contains(f.stash, s) || slices.Contains(f.slots, s) && len(f.slots) > 1 {
						if m.Item(trAs("移出融合，变回独立窗口", "Move out as a window")).Chosen() {
							a.onMain(func() { a.fuseOwnPopMenu(s) })
						}
					}
					m.Separator()
					if m.Item(trAs("关闭这条笔记", "Close this note")).Chosen() {
						win := s.own.win
						a.onMain(win.Close)
					}
				}
			})
		}
		switch {
		case closed:
			win := s.own.win
			a.onMain(win.Close)
		case b.Clicked():
			a.onMain(func() {
				switch {
				case a.fuse != f:
				case s == nil:
					if n, ok := a.store.Note(id); ok {
						a.openInFusion(n)
					}
				case slices.Contains(f.stash, s):
					a.fuseUnstash(s)
				case (s == f.cur || f.split.has(s)) && len(f.slots) > 1: // 在舞台上：再点一次收回侧脊（同「收纳到右侧」）
					if f.grip != nil || f.placing || f.resize != nil || f.shot {
						a.showHUD("info", trAs("融合正在调整窗口，稍后再收", "Fusion is busy, try again shortly"))
					} else {
						a.fuseStash(s)
					}
				case slices.Contains(f.slots, s):
					a.fuseSwitch(s)
					s.own.win.Focus()
				}
			})
		}
		y += tabH
	}
	if f.grip != nil { // 拖着把手：落点一格，光标到了侧脊上变实
		top, ch := float32(y)/z, float32(tabH-4)/z
		ground := groundAt(top + ch/2)
		ink := fuseInkOn(ground)
		accent := ui.RGB(20, 87, 202)
		if fuseLuma(ground) < .18 {
			accent = ui.RGB(148, 201, 255)
		}
		fg, label := ink.fg.Alpha(.55), trAs("暂存", "Hold")
		slot := ui.Column(c).Absolute().Top(top).Left(3).Size(w-6, ch).Center().Gap(2).Radius(rr(8)).Border(1/z, ink.tick).
			BorderStyle(ui.BorderDashed).IgnoreInput(true).Key("stash-drop").Transition(fusePopTr(c))
		if f.stashHot {
			fg, label = accent, trAs("松开", "Drop")
			slot.Border(1.5/z, accent).Background(accent.Alpha(.14))
			if !reduceMotion(c) {
				slot.AnimatePose(ui.Pose{Scale: 1.06}, tweenControl)
			}
		}
		slot.Children(func() {
			licon(c, "archive", 14, fg)
			text(c, label, 9, 12, 600, fg).SingleLine()
		})
		y += tabH
	}
	return y
}

// detailGrip：停在融合里的详情窗左上角——⠿ 把手（按住拖：换位置 / 拖到右侧暂存）和 ✕（关掉这一扇）。
// 系统按钮已经藏起，这里占它们的位置；常驻，不跟标题栏一起收起（拖它是这扇窗格的主要操作）。
func (a *app) detailGrip(c *ui.Context, k tokens, p *detailPane, closeAlways bool) {
	ui.Row(c).Absolute().Top(9).Left(10).Height(22).Gap(2).AlignItems(ui.Center).Key("detail-grip-row").Children(func() {
		g := tipOf(c, ui.Box(c).Size(18, 22).Center().Radius(6).Key("detail-grip").Role(ui.RoleButton).
			Label(tr("拖动换位置，拖到右侧侧脊暂存")).Cursor(ui.CursorGrab), tr("拖动换位置，拖到右侧侧脊暂存"))
		bg, fg := ui.Transparent, k.muted
		if g.Hovered() || g.Pressed() {
			bg, fg = k.track, k.fg
		}
		fadeColor(g, "bg", bg, tweenControl)
		g.Children(func() { licon(c, "grip-vertical", 14, fg) })
		down := g.Pressed()
		if down && !p.st.gripDown {
			a.onMain(func() { a.fuseGripStart(p) })
		}
		p.st.gripDown = down
		if closeAlways || a.detailChromeVisible() {
			if ghostIconButton(c, k, "detail-docked-close", "x", tr("关闭（⌘W）"), 22, 13, false, true).Transition(fusePopTr(c)).Clicked() {
				a.closeDetailWin()
			}
			// 收纳到右侧：同拖到侧脊暂存（融合里只剩这一扇时不能暂存，不显示）
			if f := a.fuse; f != nil && len(f.slots) > 1 {
				if ghostIconButton(c, k, "detail-docked-stash", "arrow-right-to-line", tr("收纳到右侧"), 22, 13, false, true).Transition(fusePopTr(c)).Clicked() {
					a.onMain(func() {
						if f := a.fuse; f != nil && f.grip == nil && !f.placing && f.resize == nil && !f.shot && len(f.slots) > 1 {
							if s := a.fuseOwnSlot(p); s != nil && slices.Contains(f.slots, s) {
								a.fuseStash(s)
							}
						}
					})
				}
			}
		}
	})
}
