package main

import (
	"cmp"
	"fmt"
	"slices"
	"sync/atomic"
	"time"

	"github.com/egoist/mygo"
	"github.com/egoist/mygo/ui"
	"github.com/toskr/native/internal/diag"
	"github.com/toskr/native/internal/macos"
)

// 台前调度一次只把一组应用放在台上。融合里收在左侧的成员和当前窗口不在同一组：切过去会把当前组收走，也没法并排。
// 台前调度没有编组接口，用户的做法是把缩略图拖到台上；这里替用户拖一次（用户 2026-12-15 选的方案，会动鼠标）。

var (
	fuseDragPointer = func(from, to, back mygo.Point) {
		macos.DragPointer(float64(from.X), float64(from.Y), float64(to.X), float64(to.Y), float64(back.X), float64(back.Y))
	}
	fuseInputIdle    = func() bool { return macos.InputIdleSeconds() >= 1 && !macos.MouseButtonsDown() }
	fuseGrouping     atomic.Bool // 正在替用户拖缩略图：拖入识别别把这次按下当成用户拖窗口
	fuseStageGroupOn = true      // 测试里关掉进入融合时的自动编组
)

const (
	fuseGroupWait   = 15                     // 外框出现后这么多拍（约 1.5 秒）再看要不要编组：台前调度收窗口要一会儿
	fuseGroupSettle = 900 * time.Millisecond // 松手后等台前调度把窗口放上台
	fuseGroupIdle   = 3 * time.Second        // 最多等用户停手这么久
	fuseGroupLook   = 30                     // 当前窗口还没上台、或还没看到不在组里的成员时，最多再看这么多拍（约 3 秒）
	fuseGroupSteady = 8                      // 不在当前组的名单连着这么多拍（约 0.8 秒）不变才动手
	fuseGroupPasses = 2                      // 进入后最多替用户编几轮
)

// ungrouped：s 收在台前调度左侧、和当前窗口不在同一组。整个融合都在左侧时分不出来，不算。
func (f *fusion) ungrouped(s *fuseSlot) bool {
	return s != f.cur && !f.cur.away && s.away && s.absence == macos.StageShelf
}

// fuseUngrouped：所有不在当前组的成员。
func (f *fusion) fuseUngrouped() []*fuseSlot {
	var out []*fuseSlot
	for _, s := range f.slots {
		if f.ungrouped(s) {
			out = append(out, s)
		}
	}
	return out
}

// fuseGroupTick：进入融合约 1.5 秒后看一次，有成员不在当前组就替用户拖进来。每个融合只做一次。
func (a *app) fuseGroupTick(f *fusion) {
	if f.groupDone || !fuseStageGroupOn {
		return
	}
	if f.groupWait < fuseGroupWait {
		f.groupWait++
		return
	}
	if f.split != nil || f.overview != nil || a.fdrag.id != 0 || fuseMouseDown() {
		f.groupWait, f.groupSteady = fuseGroupWait, 0 // 用户在操作：等操作完，这段不算进下面的等待
		return
	}
	// 当前窗口刚换过、台前调度还没把它放上台：这时分不出谁不在当前组。
	// 原来这一拍就把机会用掉了：从总览点一个收在左侧的窗口进入时一次也没编（12-15 日志）。
	// 先于 moving() 看：当前窗口收在左侧时外框也算在挪（adrift），放在后面就永远等不完
	if f.cur.away || f.want != nil {
		f.groupSteady = 0
		if f.fuseGroupLooked() {
			diag.Push("融合: 当前窗口 %d 一直不在台上，这次进入不自动编组", f.cur.ID)
		}
		return
	}
	if f.moving() {
		f.groupWait, f.groupSteady = fuseGroupWait, 0
		return
	}
	list := f.fuseUngrouped()
	if len(list) == 0 { // 台前调度换组时，旧的那组要过一会儿才收到左侧：没看到不在组里的就再看一会儿
		if f.fuseGroupLooked() && f.stageMgr {
			diag.Push("融合: 进入后看了台前调度编组：成员都在当前组")
		}
		return
	}
	// 换组时台前调度把旧的那几个一个个收到左侧，名单还在变：等它连着约 0.8 秒不变再动手。
	// 原来看到就拖，Antigravity 晚 25ms 才收进左侧，就漏了它（12-16 日志）
	ids := make([]uint32, len(list))
	for i, s := range list {
		ids[i] = s.ID
	}
	if !slices.Equal(ids, f.groupSeen) {
		f.groupSeen, f.groupSteady = ids, 0
	}
	if f.groupSteady++; f.groupSteady < fuseGroupSteady {
		return
	}
	f.groupDone = true
	if off := f.fuseOffStrip(); len(off) > 0 {
		diag.Push("融合: 成员 %v 不在台前调度左侧条上（条上放不下的组不显示），先编看得到的，编完再看一轮", off)
	}
	switch {
	case a.store.Settings().FuseStageGroupOff:
		diag.Push("融合: 进入后 %d 个成员不在台前调度当前组，自动编组已关", len(list))
	default:
		// 左侧条放得下的组有限，挤出去的成员不在屏上、拖不到（12-16 日志：sand 被挤出，编完 4 个后它才回到条上）。
		// 这一轮顺利编完就再看一轮，把空出位置后回到条上的也编进来
		a.fuseStageGroup(f, "进入融合", list, func(ok []uint32, clean bool) {
			if f.groupPass++; clean && len(ok) > 0 && f.groupPass < fuseGroupPasses && a.fuse == f {
				f.groupDone, f.groupWait, f.groupSeen, f.groupSteady = false, fuseGroupWait, nil, 0
			}
		})
	}
}

// fuseOffStrip：台前调度开着时既不在当前组、也不在左侧条上的成员（其他桌面、隐藏、全屏之外的「不在屏上」）。只用于诊断。
func (f *fusion) fuseOffStrip() []uint32 {
	var out []uint32
	for _, s := range f.slots {
		if s != f.cur && s.away && s.absence != macos.StageShelf && s.absence != macos.FullScreen {
			out = append(out, s.ID)
		}
	}
	return out
}

// fuseGroupLooked：再看一拍；看够了就不再看（这次进入不编组），返回 true。
func (f *fusion) fuseGroupLooked() bool {
	if f.groupWait++; f.groupWait < fuseGroupWait+fuseGroupLook {
		return false
	}
	f.groupDone = true
	return true
}

// fuseGroupStep：替用户编组进行到哪一步，画在舞台中间的提示框里。at == 0：还在等用户停手。
type fuseGroupStep struct {
	at, of      int
	app, bundle string
}

// 替用户拖缩略图时舞台中间的提示框（用户 2026-12-15：「先别动鼠标」要在中间一个明显的框里，不是角落的气泡）。
// 用拖入提示那种不接鼠标、不激活的浮层；只说过程，编进来与否仍走气泡。界面线程用。
var fuseGroupUI struct {
	guide fuseDropGuide
	step  fuseGroupStep
	shown bool // 无头测试没有窗口，看这个
}

func (a *app) fuseGroupGuide(f *fusion, step fuseGroupStep) {
	fuseGroupUI.step, fuseGroupUI.shown = step, true
	if a.panel == nil || a.fuse != f {
		return
	}
	box := fuseGroupBox(fuseDropStage(f, a.fusePanelHit()))
	if box.Width == 0 {
		return
	}
	fuseGroupUI.guide.show("Toskr Fusion Grouping", box, a.fuseGroupView)
	fuseGroupUI.guide.win.Invalidate()
}

func (a *app) fuseGroupGuideClose() {
	fuseGroupUI.guide.close()
	fuseGroupUI.step, fuseGroupUI.shown = fuseGroupStep{}, false
}

const fuseGroupMargin = 14 // 浮层比框大一圈，留给阴影

// fuseGroupBox：舞台正中偏上。正中是缩略图落下的地方，框的下沿留在它上面，不挡住落下去的那一下。
func fuseGroupBox(stage mygo.Rectangle) mygo.Rectangle {
	if stage.Width < 240 || stage.Height < 200 {
		return mygo.Rectangle{}
	}
	w, h := min(340, stage.Width-32)+2*fuseGroupMargin, 132+2*fuseGroupMargin
	return mygo.Rectangle{X: stage.X + (stage.Width-w)/2, Y: stage.Y + max(2, stage.Height/2-h-14), Width: w, Height: h}
}

func (a *app) fuseGroupView(c *ui.Context) {
	registerFonts()
	k := tok(c)
	c.Root().Background(ui.Transparent)
	st := fuseGroupUI.step
	accent := fuseDropColor(k, false, false)
	bg := k.card
	bg.A = 255
	sub := trAs("先别动鼠标，光标会自己移动", "Hold the pointer still. It moves by itself")
	if st.at == 0 {
		sub = trAs("先别动鼠标，停手后开始", "Hold the pointer still to start")
	}
	ui.Box(c).Fill().Padding(fuseGroupMargin).Children(func() { a.fuseGroupCard(c, k, st, accent, bg, sub) })
}

func (a *app) fuseGroupCard(c *ui.Context, k tokens, st fuseGroupStep, accent, bg ui.Color, sub string) {
	ui.Column(c).Fill().Padding(16, 18).Gap(12).Radius(rr(16)).Background(bg).Border(1, k.floatBorder).
		Shadow(0, 8, 22, -5, k.floatShadowB).Shadow(0, 2, 6, 0, k.floatShadowA).Children(func() {
		ui.Row(c).FillWidth().Gap(12).AlignItems(ui.Center).Children(func() {
			ui.Box(c).Size(38, 38).Center().Radius(rr(11)).Background(accent.Alpha(.1)).Children(func() {
				licon(c, "layers", 20, accent)
			})
			ui.Column(c).Grow(1).Basis(0).Gap(2).Children(func() {
				text(c, trAs("正在编进台前调度当前组", "Adding to the Stage Manager set"), 15, 20, 600, k.fg).SingleLine()
				text(c, sub, 12, 16, 400, k.muted).SingleLine()
			})
		})
		ui.Column(c).FillWidth().Gap(7).Children(func() {
			ui.Row(c).FillWidth().Gap(6).AlignItems(ui.Center).Children(func() {
				if img := a.appIcon(st.bundle); img != nil && st.at > 0 {
					ui.Image(c, img).Size(16, 16)
				}
				name := st.app
				if st.at == 0 {
					name = trn("%d 个窗口", st.of)
				}
				text(c, name, 12, 16, 500, k.fg).SingleLine().Grow(1).Basis(0)
				if st.at > 0 {
					text(c, fmt.Sprintf("%d / %d", st.at, st.of), 12, 16, 500, k.muted).SingleLine()
				}
			})
			ui.Row(c).FillWidth().Gap(4).Children(func() { // 每个窗口一格：编完的实色，正在拖的半色
				for i := range st.of {
					seg := k.muted.Alpha(.22)
					switch {
					case i < st.at-1:
						seg = accent
					case i == st.at-1:
						seg = accent.Alpha(.5)
					}
					ui.Box(c).Grow(1).Basis(0).Height(4).Radius(2).Background(seg)
				}
			})
		})
	})
}

// fuseStageGroup：把 list 里收在左侧的成员一个个拖到舞台中央。在后台拖，完了回到界面线程调 done（编进来的窗口号；clean：没有中途停下）。
// 台前调度没收下一个、或把当前组整个换走了就停：别接着动用户的鼠标。
func (a *app) fuseStageGroup(f *fusion, why string, list []*fuseSlot, done func(ok []uint32, clean bool)) {
	if fuseGrouping.Load() || len(list) == 0 {
		return
	}
	ids, apps, bundles := make([]uint32, len(list)), map[uint32]string{}, map[uint32]string{}
	for i, s := range list {
		ids[i], apps[s.ID], bundles[s.ID] = s.ID, cmp.Or(s.App, s.Bundle), s.Bundle
	}
	h, cur, self := f.host, f.cur, int32(a.sys.SelfPID())
	to := mygo.Point{X: int(f.stage.X + f.stage.W/2), Y: int(f.stage.Y + f.stage.H/2)}
	diag.Push("融合: 替用户把 %d 个窗口的缩略图拖到台上（%s）%v", len(ids), why, ids)
	a.fuseGroupGuide(f, fuseGroupStep{of: len(ids)})
	fuseGrouping.Store(true)
	fuseAsync(func() {
		defer fuseGrouping.Store(false)
		var ok []uint32
		failed, busy, covered, swapped := false, false, false, false
		left := slices.Clone(ids)
		for len(left) > 0 {
			if !fuseWaitIdle() {
				diag.Push("融合: 编组停下：%v 内鼠标键盘一直在动", fuseGroupIdle)
				busy = true
				break
			}
			id, from, gone, over := fuseGroupPick(fuseShelfSettled(h), left, self)
			for _, g := range gone {
				diag.Push("融合: 窗口 %d 已不在台前调度左侧，不用拖", g)
			}
			left = slices.DeleteFunc(left, func(x uint32) bool { return slices.Contains(gone, x) })
			if id == 0 {
				if len(left) > 0 {
					diag.Push("融合: %v 的缩略图被窗口 %d 盖住，不拖", left, over)
					covered = true
				}
				break
			}
			step := fuseGroupStep{at: len(ids) - len(left) + 1, of: len(ids), app: apps[id], bundle: bundles[id]}
			a.onMain(func() { a.fuseGroupGuide(f, step) })
			fuseDragPointer(from, to, fuseCursor())
			fuseSleep(fuseGroupSettle)
			stack := h.Stack()
			if _, still := fuseShelfOf(stack, id); still {
				diag.Push("融合: 拖窗口 %d 的缩略图到台上，台前调度没收下，不再替用户拖", id)
				failed = true
				break
			}
			if _, off := fuseShelfOf(stack, cur.ID); off {
				// 拖着的是整组（按到了那一摞的应用图标）：台前调度换成了那一组，当前窗口被收走（12-15 日志）
				diag.Push("融合: 拖窗口 %d 后当前窗口 %d 被收到左侧：台前调度换了整组，换回来、不再拖", id, cur.ID)
				swapped = true
				break
			}
			diag.Push("融合: 窗口 %d 编进了台前调度当前组", id)
			ok = append(ok, id)
			left = slices.DeleteFunc(left, func(x uint32) bool { return x == id })
		}
		a.onMain(func() {
			a.fuseGroupGuideClose()
			if a.fuse == f && (swapped || len(ok) > 0 && !cur.away) {
				a.fuseSwitch(cur) // 台前调度会把拖上台的应用置前、或换走当前组：换回原来的当前窗口
			}
			switch {
			case swapped:
				a.showHUD("info", trAs("台前调度换走了当前组，已换回。请手动把缩略图拖到中央", "Stage Manager swapped the set. Switched back. Drag the thumbnail to the center"))
			case busy:
				a.showHUD("info", trAs("鼠标一直在动，先不编组", "Pointer kept moving. Skipped grouping"))
			case covered && len(ok) == 0:
				a.showHUD("info", trAs("左侧缩略图被挡住，请把它拖到中央", "The thumbnail is covered. Drag it to the center"))
			case failed:
				a.showHUD("info", trAs("台前调度没收下，请把左侧缩略图拖到中央", "Stage Manager declined. Drag the thumbnail to the center"))
			case len(ok) > 0:
				a.showHUD("ok", trn("已把 %d 个窗口编进当前组", len(ok)))
			}
			if done != nil {
				done(ok, !swapped && !busy && !covered && !failed)
			}
		})
	})
}

// fuseGroupGrab：按在缩略图的哪一点。台前调度在每一摞的左下角压着一排应用图标（它自己的窗口，不在窗口列表里），
// 按到图标拖的是整组，松手会换成那一组；按在上部三成处避开它（12-15 探针：图标从缩略图六成多往下）。
func fuseGroupGrab(r macos.Rect) mygo.Point {
	return mygo.Point{X: int(r.X + r.W/2), Y: int(r.Y + r.H*0.3)}
}

// fuseGroupPick：ids 里收在左侧、按下点没被挡住的最靠前的那个。几个成员同在一组时缩略图叠成一摞，先拖最前面那张。
// gone：已经不在左侧的；一个都拖不了时 over 是挡着的窗口（另一摞里的缩略图时就是它的号）。
func fuseGroupPick(stack []macos.StackWin, ids []uint32, self int32) (id uint32, from mygo.Point, gone []uint32, over uint32) {
	for _, x := range ids {
		if _, on := fuseShelfOf(stack, x); !on {
			gone = append(gone, x)
		}
	}
	for _, w := range stack { // 自顶向下
		if !w.Shelved || !slices.Contains(ids, w.ID) {
			continue
		}
		p := fuseGroupGrab(w.Frame)
		hit, by := fuseShelfAt(stack, p, self)
		if hit.ID == w.ID {
			return w.ID, p, gone, 0
		}
		if over == 0 {
			over = cmp.Or(by, hit.ID)
		}
	}
	return 0, mygo.Point{}, gone, over
}

// fuseShelfSettled：等左侧条停稳（缩略图位置连着两次一样）再取窗口列表：刚拖走一张时那一摞在重新排，按下去会按错。
func fuseShelfSettled(h fuseHost) []macos.StackWin {
	prev := h.Stack()
	for range 4 {
		fuseSleep(250 * time.Millisecond)
		next := h.Stack()
		if slices.EqualFunc(fuseShelfFrames(prev), fuseShelfFrames(next), func(a, b macos.StackWin) bool { return a.ID == b.ID && a.Frame == b.Frame }) {
			return next
		}
		prev = next
	}
	return prev
}

func fuseShelfFrames(stack []macos.StackWin) []macos.StackWin {
	return slices.DeleteFunc(slices.Clone(stack), func(w macos.StackWin) bool { return !w.Shelved })
}

// fuseShelfOf：窗口 id 收在台前调度左侧时它的缩略图位置。
func fuseShelfOf(stack []macos.StackWin, id uint32) (macos.Rect, bool) {
	for _, w := range stack {
		if w.ID == id {
			return w.Frame, w.Shelved
		}
	}
	return macos.Rect{}, false
}

// fuseWaitIdle：等用户松开鼠标、停手一秒，最多等 fuseGroupIdle。
func fuseWaitIdle() bool {
	for waited := time.Duration(0); ; waited += 200 * time.Millisecond {
		if fuseInputIdle() {
			return true
		}
		if waited >= fuseGroupIdle {
			return false
		}
		fuseSleep(200 * time.Millisecond)
	}
}
