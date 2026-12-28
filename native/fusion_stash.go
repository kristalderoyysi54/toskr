package main

import (
	"cmp"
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
//   - 侧脊上的笔记格右键「钉住」（用户 2026-12-16）：钉住的常驻在最上面，窗口关了、退出再进融合都还在，点它在融合里打开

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

// fuseOwnPopMenu：右栏上笔记格右键「移出融合」（变回独立窗口；用户 2026-12-16 选 1）——外框铺满整屏时拖不出外框，这是出口。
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

// fuseStash：把笔记那扇收回侧脊（窗口藏起，侧脊上多一格）。点了立即飞，不等取图（用户 2026-12-16 选「笔记收回立即起飞」）：
// 飞的是上次放回舞台后取的图（fuseOwnShot），没有就飞卡片色块。正在摆窗口时说一声。
func (a *app) fuseStash(s *fuseSlot) {
	f := a.fuse
	if s.own == nil || len(f.slots) < 2 || !slices.Contains(f.slots, s) {
		return
	}
	if !fuseFlies(f) {
		a.fuseStashNow(s, nil, ui.Rect{})
		return
	}
	if f.placing || f.grip != nil || f.resize != nil {
		a.showHUD("info", trAs("请稍后再试", "Try again in a moment"))
		return
	}
	fr := f.stage
	if p := f.split; p.has(s) {
		fr = p.frames[p.index(s)]
	}
	a.fuseStashNow(s, s.own.thumb, f.stageView(fr))
}

// fuseOwnShot：笔记那扇放回舞台、摆好之后在后台取一张它那一栏的图（自己的窗口不要录屏授权），下次收回时直接拿它飞。
func (a *app) fuseOwnShot(f *fusion, s *fuseSlot) {
	if !fuseFlies(f) || s.own == nil {
		return
	}
	fr := f.stage
	if p := f.split; p.has(s) {
		fr = p.frames[p.index(s)]
	}
	id, pid := s.ID, s.PID
	fuseAsync(func() {
		img := fusePhotoTake(id, pid, fr.W, fr.H)
		if img == nil {
			return
		}
		half := fuseHalf(img)
		a.onMain(func() {
			if s.own != nil {
				s.own.thumb = ui.NewBitmap(half)
			}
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
		a.showHUD("info", tr("已关闭最早暂存的笔记")) // 最多暂存 fuseStashMax 条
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
			if ns := a.fuseOwnSlot(s.own.pane); ns != nil && a.fuse == f { // 停进来的是新的一格：带上小图，再取一张新的
				ns.own.thumb = s.own.thumb
				a.fuseOwnShot(f, ns)
			}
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

// fuseSpineTab：侧脊上的一格笔记。s 为 nil：钉住了 / 常用的、窗口没开着。
type fuseSpineTab struct {
	id, title    string
	s            *fuseSlot
	pinned, kept bool // kept：内容页「常用」区（★）的笔记，没钉住
}

// fuseSpineTabMax：钉住最多几条（再多侧脊放不下停着的和暂存的）；常用笔记在侧脊上也最多列这么多，空白处还要留给拖动外框。
const fuseSpineTabMax = 6

// fuseSpineTabs：侧脊上的笔记格依次是——钉住的（按钉的先后，窗口开没开都在）、常用的（同内容页「常用」区的手动顺序，
// 用户 2026-12-16）、停在融合里的、暂存着的。钉住又常用的只算钉住；常用笔记的窗口开着时那一格就代表这扇窗口。
func (a *app) fuseSpineTabs(f *fusion) (pinned, kept, docked, held []fuseSpineTab) {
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
			t.title = preview(shownTitle(a.withBlur(n)), 24)
		} else {
			continue // 笔记删掉了
		}
		pinned = append(pinned, t)
	}
	var keptIDs []string
	for _, n := range a.quickBase {
		if len(keptIDs) == fuseSpineTabMax {
			break
		}
		if slices.Contains(pins, n.ID) {
			continue
		}
		keptIDs = append(keptIDs, n.ID)
		t := fuseSpineTab{id: n.ID, kept: true, title: preview(shownTitle(n), 24)}
		if i := slices.IndexFunc(own, func(s *fuseSlot) bool { return idOf(s) == n.ID }); i >= 0 {
			t.s, t.title = own[i], own[i].Title
		}
		kept = append(kept, t)
	}
	for _, s := range own {
		if id := idOf(s); id == "" || !slices.Contains(pins, id) && !slices.Contains(keptIDs, id) {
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

// fuseTogglePin：右键侧脊上的笔记格「钉住 / 取消钉住」。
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

// fuseUnkeep：侧脊上常用笔记格右键「取消常用」（同内容页常用方块的右键），气泡可撤销、撤销后回到原来的位置。
func (a *app) fuseUnkeep(id string) {
	order := noteIDs(a.quickBase)
	_ = a.store.SetKept(id, false)
	a.reload()
	a.fuseRepaint()
	a.showHUDUndo("ok", tr("已取消常用"), func() {
		_ = a.store.SetKept(id, true)
		a.setQuickOrder(order)
		a.fuseRepaint()
	})
}

// detailPin：详情窗标题栏图钉的状态、提示和点按（full：提示带「新开的卡另开一扇窗」）。停在融合里时就是右栏的「钉住」
// （用户 2026-12-16：两处的钉住要一致）；独立窗口时照旧是「固定窗口」（发送后保持打开）。停着的笔记发送后本来就不关窗。
func (a *app) detailPin(id string, full bool) (on bool, tip string, toggle func()) {
	if a.detailDocked() {
		on = slices.Contains(a.store.Settings().FusePinnedNotes, id)
		tip = trAs("钉住", "Pin")
		if on {
			tip = trAs("取消钉住", "Unpin")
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

// fuseTabNote：笔记格对应的笔记。它的窗口开着、正在编辑时先把编辑内容存下（同关窗时），发出去的是眼前这一版；
// 正文删空了就不发（同保存时「笔记内容不能为空」），免得发出去的是存着的旧内容。
func (a *app) fuseTabNote(t fuseSpineTab) (store.Note, bool) {
	n, ok := a.store.Note(t.id)
	if !ok {
		return n, false
	}
	if s := t.s; s != nil && s.own != nil {
		if p := s.own.pane; p != nil && p.st != nil && p.st.id == t.id && p.st.edit {
			a.usePane(p)
			empty := a.detailDraftEmpty(n)
			if !empty {
				a.saveDetail()
			}
			a.parkKeyPane()
			if empty {
				diag.Push("发送: 侧脊笔记格 %s 正在编辑、正文为空，不发", t.id)
				a.showHUD("warn", tr("笔记内容不能为空"))
				return n, false
			}
		}
	}
	return a.store.Note(t.id)
}

// fuseTabSend：侧脊笔记格的快捷发送（悬停出的纸飞机 / 右键「发送到」，用户 2026-12-16）——整条发给当前发送目标，
// 同详情窗的发送钮：预检、回车确认、发送方案都照走；不切换、不收回、不关窗。
func (a *app) fuseTabSend(t fuseSpineTab) {
	n, ok := a.fuseTabNote(t)
	if !ok {
		return
	}
	if a.deliverBusy || len(a.pending) > 0 || len(a.enterAsk) > 0 {
		diag.Push("发送: 侧脊笔记格，已有发送或确认在进行，忽略这次")
		a.showHUD("info", tr("已有发送正在进行"))
		return
	}
	diag.Push("发送: 侧脊笔记格 %s → %s", n.ID, a.target.BundleID)
	a.send([]store.Note{n})
}

// fuseTabSendTip：发送钮的提示与右键第一项（带上目标名，发之前看得到会发给谁）。
func (a *app) fuseTabSendTip() string {
	if a.target.PID == 0 {
		return trAs("发送（还没有发送目标）", "Send (no target yet)")
	}
	return trAs("发送到 ", "Send to ") + cmp.Or(a.target.Name, a.target.BundleID)
}

// fuseTabBand：笔记格上的发送结果（同卡片底缘状态带的阶段与停留）：图标、读屏文字、格子里的短字、颜色。没有在显示的回执时 ok=false。
func fuseTabBand(b *deliveryBand, dark bool) (icon, label, short string, tone ui.Color, ok bool) {
	if b == nil {
		return "", "", "", ui.Transparent, false
	}
	switch b.phase {
	case "sending":
		icon, label, short = "send", tr("发送中…"), trAs("发送中", "Sending")
	case "sent":
		icon, label, short = "check", tr("已粘贴"), trAs("已发送", "Sent")
	case "unconfirmed":
		icon, label, short = "triangle-alert", tr("粘贴未确认"), trAs("未确认", "Unsure")
	default:
		icon, label, short = "triangle-alert", tr("发送未完成"), trAs("没发出", "Failed")
	}
	return icon, label, short, bandToneFor(b.phase, dark), true
}

// fuseStashTabs：侧脊上的笔记格（在常驻按钮下面，y 是从哪儿开始，返回画完之后的 y）。Toskr 自己的内容都列在这里、不占左栏
// （用户 2026-12-16）：钉住的在最上面（左上角小图钉，窗口没开着时淡一些，点它在融合里打开）；常用的（左上角小星标，同钉住的）；
// 再是停在融合里的（在舞台上的标成主色，再点一次收回侧脊）、暂存着的（淡一些）。右键钉住 / 取消钉住。拖着把手时多一格虚线落点。
// 悬停左下角出纸飞机，点它发给当前发送目标；发出去后整格换成回执（✓ / ⚠）、描一圈同色边，随卡片状态带一起收起。
func (a *app) fuseStashTabs(c *ui.Context, y, height int, groundAt func(float32) ui.Color, hover *fuseSpineTip) int {
	f := a.fuse
	pinned, kept, docked, held := a.fuseSpineTabs(f)
	if len(pinned)+len(kept)+len(docked)+len(held) == 0 && f.grip == nil {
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
	// 放不下时钉住的优先，再是停着的、最近暂存的，剩下的位置给常用的（常用的在内容页还有一份，暂存的只能从这里放回）
	pinned = pinned[:min(len(pinned), room)]
	docked = docked[:min(len(docked), room-len(pinned))]
	left := room - len(pinned) - len(docked)
	held = held[max(0, len(held)-left):]
	kept = kept[:min(len(kept), left-len(held))]
	tabs := slices.Concat(pinned, kept, docked, held)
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
		// 悬停提示只说是哪条、钉住 / 暂存着没有（用户 2026-12-16：点了会怎样不写）；读屏另说它正在外框里
		fg, bg := ink.fg.Alpha(.8), ui.Transparent
		tip := t.title
		label := tip
		switch {
		case s == nil && t.kept:
			fg, tip = ink.fg.Alpha(.45), t.title+trAs(" · 常用", " · Favorite")
			label = tip
		case s == nil:
			fg, tip = ink.fg.Alpha(.45), t.title+trAs(" · 已钉住", " · Pinned")
			label = tip
		case isHeld:
			fg, tip = ink.fg.Alpha(.55), t.title+trAs(" · 已暂存", " · On hold")
			label = tip
		case on: // 在外框里：同右栏「当前窗口」格的成对前景 / 底色；再点一次收回右栏（用户 2026-12-16）
			if fuseLuma(ground) < .18 {
				fg, bg = ui.RGB(148, 201, 255), ui.RGB(25, 55, 92)
			} else {
				fg, bg = ui.RGB(20, 87, 202), ui.RGB(224, 237, 255)
			}
			label = t.title + trAs(" · 在外框里", " · In the frame")
		}
		key := "pin-" + t.id
		switch {
		case t.kept:
			key = "kept-" + t.id
		case !t.pinned:
			key = "stash-" + itoa(int(s.ID))
		}
		id := t.id
		var band *deliveryBand
		if id != "" {
			band = a.bandFor(id)
		}
		bandIcon, bandLabel, bandShort, bandTone, banded := fuseTabBand(band, fuseLuma(ground) < .18)
		if banded {
			tip += " · " + bandLabel
			label += " · " + bandLabel
		}
		b := ui.Column(c).Absolute().Top(top).Left(3).Size(w-6, ch).Center().Gap(2).Radius(rr(8)).Key(key).
			Transition(fuseMoveTr(c)).Role(ui.RoleButton).Label(label).Focusable()
		tips := !f.open && !f.hidesSpine() && !f.shot && !f.slide.active
		tipY := float32(y) + float32(tabH-4)/2
		if tips {
			// 侧脊只有 46 点宽：提示同上面各格，交给外框画在侧脊左边（fusion_view.go）
			ui.TooltipBase(c, b, func(t ui.Element) {
				t.AccessHidden(true)
				*hover = fuseSpineTip{label: tip, y: tipY}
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
		if banded { // 发送回执：细边，颜色同卡片底缘状态带
			b.Border(1.5/z, bandTone)
		}
		// 收回的图还在往这一格飞：格子先不露，图到了再弹出来，不抢在飞行前面（用户 2026-12-16 选「笔记收回立即起飞」）
		landing := s != nil && f.fly != nil && f.fly.slot == s && !f.fly.in && !f.fly.back
		if !reduceMotion(c) {
			scale := pressScale(b.Pressed(), .93)
			if landing {
				scale = .6
			}
			b.AnimatePose(ui.Pose{Scale: scale}, tweenControl)
			b.Opacity(b.AnimateTo("land", map[bool]float32{true: 0, false: 1}[landing], tweenControl))
		}
		closed, sent := false, false
		b.Children(func() {
			if banded { // 回执：整格换成结果图标 + 结果，停到状态带收起再换回标题
				ui.Column(c).Center().Gap(2).Key("face-" + bandIcon).Transition(fuseSwapTr(c)).Children(func() {
					licon(c, bandIcon, 14, bandTone)
					text(c, bandShort, 9, 12, 600, bandTone).MaxWidth(w - 8).SingleLine()
				})
			} else { // 标题两行、每行 4 个字；下移 3 点给左上角的图钉、星标留位置
				ui.Box(c).Padding(6, 0, 0, 0).Center().Key("face").Transition(fuseSwapTr(c)).Children(func() {
					text(c, t.title, 9, 12, 500, fg).MaxWidth(w - 8).TextAlign(ui.Center).Wrap().MaxLines(2)
				})
			}
			switch {
			case banded: // 整格都是结果，不留角标
			case isHeld:
				ui.Box(c).Absolute().Top(1).Left(3).Key("held").PassThrough().Transition(fusePopTr(c)).
					Children(func() { licon(c, "arrow-right-to-line", 8, fg.Alpha(.7)) })
			case t.pinned:
				ui.Box(c).Absolute().Top(1).Left(3).Key("pin").PassThrough().Transition(fusePopTr(c)).
					Children(func() { liconFilled(c, "pin", 8, fg.Alpha(.7)) })
			case t.kept:
				ui.Box(c).Absolute().Top(1).Left(3).Key("kept").PassThrough().Transition(fusePopTr(c)).
					Children(func() { liconFilled(c, "star", 8, fg.Alpha(.7)) })
			}
			if hot && s != nil {
				x := ui.Box(c).Absolute().Top(-3).Right(-3).Size(14, 14).Radius(7).Background(ground).Border(1, ink.sel).Center().
					Key("x").Transition(fusePopTr(c)).Role(ui.RoleButton).Label(trAs("关闭这条笔记", "Close this note"))
				x.Children(func() { licon(c, "x", 9, ink.fg) })
				closed = x.Clicked()
			}
			if hot && id != "" && f.grip == nil { // 发送钮：在左下角，离右上角的 ✕ 远一些，免得要关却发了出去
				accent := ui.RGB(20, 87, 202)
				if fuseLuma(ground) < .18 {
					accent = ui.RGB(148, 201, 255)
				}
				sendTip := a.fuseTabSendTip()
				p := ui.Box(c).Absolute().Bottom(-3).Left(-3).Size(14, 14).Radius(7).Background(ground).Border(1, ink.sel).Center().
					Key("send").Transition(fusePopTr(c)).Role(ui.RoleButton).Label(sendTip)
				if tips {
					ui.TooltipBase(c, p, func(tt ui.Element) {
						tt.AccessHidden(true)
						*hover = fuseSpineTip{label: sendTip, y: tipY}
					})
				}
				p.Children(func() { licon(c, "send", 9, accent) })
				// 连点 / 双击只发一次（同常用方块）；发送中照样留着按钮、点了不动，第二下不会落到格子上去打开或收回
				sent = p.Clicked() && (band == nil || band.phase != "sending") && a.quickClickOnce(id, c.Now())
			}
		})
		if id != "" {
			b.ContextMenu(func(m *ui.Menu) {
				if m.Item(a.fuseTabSendTip()).Chosen() {
					a.onMain(func() {
						if a.fuse == f {
							a.fuseTabSend(t)
						}
					})
				}
				a.fuseSendMenu(m, func() []store.Note { // 发到 ▸ 融合里别的应用格（只有一个应用时不出）
					if n, ok := a.fuseTabNote(t); ok {
						return []store.Note{n}
					}
					return nil
				})
				m.Separator()
				pin := trAs("钉住", "Pin")
				if t.pinned {
					pin = trAs("取消钉住", "Unpin")
				}
				if m.Item(pin).Chosen() {
					a.onMain(func() { a.fuseTogglePin(id) })
				}
				if t.kept && m.Item(tr("取消常用")).Chosen() {
					a.onMain(func() { a.fuseUnkeep(id) })
				}
				if s != nil {
					if slices.Contains(f.stash, s) || slices.Contains(f.slots, s) && len(f.slots) > 1 {
						if m.Item(trAs("移出融合", "Move Out of Fusion")).Chosen() {
							a.onMain(func() { a.fuseOwnPopMenu(s) })
						}
					}
					m.Separator()
					if m.Item(trAs("关闭这条笔记", "Close this note")).Chosen() {
						win := s.own.win
						a.onMain(win.Close)
					}
				}
				m.Separator()
				a.fuseTintItem(m, f.slots...)
			})
		}
		switch {
		case closed:
			win := s.own.win
			a.onMain(win.Close)
		case sent: // 发送钮在格子里：先于格子本身的点按
			a.onMain(func() {
				if a.fuse == f {
					a.fuseTabSend(t)
				}
			})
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
				case (s == f.cur || f.split.has(s)) && len(f.slots) > 1: // 在舞台上：再点一次收回侧脊（同把手旁的「暂存」）
					if f.grip != nil || f.placing || f.resize != nil || f.shot {
						a.showHUD("info", trAs("请稍后再试", "Try again in a moment"))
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
			licon(c, "arrow-right-to-line", 14, fg)
			text(c, label, 9, 12, 600, fg).SingleLine()
		})
		y += tabH
	}
	return y
}

// detailGrip：停在融合里的详情窗标题栏最左边的 ⠿ 把手（按住拖：换位置 / 拖到右侧暂存）。系统按钮已经藏起；常驻，拖它是这扇窗格的主要操作。
func (a *app) detailGrip(c *ui.Context, k tokens, p *detailPane) {
	g := tipOf(c, ui.Box(c).Size(18, 22).Center().Radius(6).Shrink(0).Key("detail-grip").Role(ui.RoleButton).
		Label(tr("拖动换位置")).Cursor(ui.CursorGrab), tr("拖动换位置"))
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
}

// canStash：融合里只剩这一扇时不能暂存，不显示那枚按钮。
func (a *app) canStash() bool { return a.fuse != nil && len(a.fuse.slots) > 1 }

func (a *app) detailDockBtnsW() float32 {
	if a.canStash() {
		return 22 + 4 + 22
	}
	return 22
}

// detailDockBtns：停在融合里的详情窗标题栏最右边的暂存（同拖到右栏暂存）和 ✕（关掉这一扇）。
func (a *app) detailDockBtns(c *ui.Context, k tokens, p *detailPane) {
	a.detailStashBtn(c, k, p)
	if ghostIconButton(c, k, "detail-docked-close", "x", tr("关闭（⌘W）"), 22, 13, false, true).Clicked() {
		a.closeDetailWin()
	}
}

func (a *app) detailStashBtn(c *ui.Context, k tokens, p *detailPane) {
	if a.canStash() && ghostIconButton(c, k, "detail-docked-stash", "arrow-right-to-line", trAs("暂存", "Hold"), 22, 13, false, true).Clicked() {
		a.onMain(func() {
			if f := a.fuse; f != nil && f.grip == nil && !f.placing && f.resize == nil && !f.shot && len(f.slots) > 1 {
				if s := a.fuseOwnSlot(p); s != nil && slices.Contains(f.slots, s) {
					a.fuseStash(s)
				}
			}
		})
	}
}
