package main

import (
	"math"
	"time"

	"github.com/egoist/mygo"
	"github.com/egoist/mygo/ui"

	"github.com/toskr/native/internal/diag"
	"github.com/toskr/native/internal/macos"
)

const (
	fusePan        = "move"
	fuseMoveHandle = "handle"
	fuseZoom       = "zoom"
)

// 留白单独命中，不能在父容器拦下应用图标的排序、分屏或按钮点击。
func (a *app) fuseSidebarPan(b ui.Element, f *fusion) {
	b.Key("fusion-sidebar-pan").Label(trAs("移动融合窗口", "Move fusion window")).Cursor(ui.CursorGrab)
	if f.resize != nil && f.resize.edge == fusePan {
		b.Cursor(ui.CursorGrabbing)
	}
	a.fuseResizeInput(b, f, fusePan)
}

// 最大化使用抓手所在屏幕的可用区域，保留菜单栏和程序坞。
func (f *fusion) zoomTarget(work mygo.Rectangle) mygo.Rectangle {
	if f.frame == f.zoomed && f.unzoom.Width > 0 {
		return f.unzoom
	}
	if f.frame == work { // 从上次融合直接恢复到了最大化尺寸
		if normal, ok := fuseFrameRect(work); ok {
			return normal
		}
	}
	return work
}

// 移动区与悬停时的抓手等长，不能随窗口变宽而占用两侧的缩放区。
func (a *app) fuseMoveHandles(c *ui.Context, f *fusion) {
	const span = 64
	w, h := c.Size()
	x, y := (w-span)/2, (h-span)/2
	tint := a.fuseTintsOf(tok(c))
	active := f.resize != nil && f.resize.edge == fusePan
	for edge, r := range [4]ui.Rect{
		fuseEdgeTop:    {X: x, W: span, H: fusePad - fuseGripY},
		fuseEdgeRight:  {X: w - fusePad, Y: y, W: fusePad, H: span},
		fuseEdgeBottom: {X: x, Y: h - fusePad + fuseGripY, W: span, H: fusePad - fuseGripY},
		fuseEdgeLeft:   {Y: y, W: 6, H: span},
	} {
		b := ui.Box(c).Absolute().Left(r.X).Top(r.Y).Size(r.W, r.H).Center().Key("fusion-move-" + itoa(edge)).
			Label(trAs("拖动移动融合窗口，双击最大化或还原", "Drag to move, double-click to maximize or restore")).Cursor(ui.CursorGrab)
		ink := fuseInkOn(fuseStopAt(tint.stops(edge), .5)).fg
		line, length := ink.Alpha(.28), float32(42)
		if active {
			b.Cursor(ui.CursorGrabbing)
			line, length = stok(c).primary, 72
		} else if b.Hovered() && f.resize == nil {
			line, length = ink.Alpha(.74), span
		}
		b.Children(func() {
			bar := ui.Box(c).Radius(2).PassThrough()
			scale := length / 42
			if !reduceMotion(c) {
				scale = bar.AnimateTo("stretch", scale, tw(150, easeMInOut))
			}
			if r.H > r.W {
				bar.Size(2, 42).Scale(1, scale)
			} else {
				bar.Size(42, 2).Scale(scale, 1)
			}
			fadeColor(bar, "ink", line, tweenControl)
		})
		a.fuseResizeInput(b, f, fuseMoveHandle)
	}
}

// fuseTowState：按着鼠标拖当前窗口（标题栏）时整个融合跟着走的这一回。steps/slow/jump 只为诊断日志。
type fuseTowState struct {
	on    bool
	from  mygo.Rectangle // 开始拖时外框在哪
	steps int            // 跟了几步
	slow  time.Duration  // 界面线程上最慢的一步
	jump  float64        // 最大的一步跳了多远（点）：外框最多落后窗口这么多
}

// moving：当前窗口在动（淡出着，或被拖着走）——别开预览、编号、框选、走查，别从外框拖边，别取样。
func (f *fusion) moving() bool { return f.adrift || f.tow.on }

func fuseSameSize(a, b macos.Rect) bool {
	return math.Abs(a.W-b.W) <= 1 && math.Abs(a.H-b.H) <= 1
}

// fuseTowAsync：fuseWatch（后台线程）看到当前窗口被拖着走了——排一步到界面线程；上一步还没走就只换目标，不堆积。
func (a *app) fuseTowAsync(f *fusion, id uint32, r macos.Rect) {
	f.towTo.Store(&r)
	if !f.towBusy.CompareAndSwap(false, true) {
		return
	}
	mygo.RunOnMain(func() {
		f.towBusy.Store(false)
		to := f.towTo.Load()
		if a.fuse != f || f.cur.ID != id || to == nil || f.adrift || f.resize != nil || f.split != nil || f.shot {
			return
		}
		a.fuseTowStep(*to)
	})
}

// fuseTowStep：按着鼠标拖当前窗口、大小没变——外框、底板、侧脊跟着它平移，不淡出（用户 2026-12-15：拖动时外框不能消失）。
// 每 12ms 一步，只挪位置；面板的大小限制、阴影这些拖完时 fuseApplyPanel 补一次。其余窗口由 fuseWatch 另挪。界面线程。
func (a *app) fuseTowStep(r macos.Rect) {
	f := a.fuse
	if !f.tow.on {
		f.tow = fuseTowState{on: true, from: f.frame}
		f.closePreview()
		a.fuseResetSlide(f)
		diag.Push("融合: 拖着当前窗口，外框跟着走")
	}
	// 停稳后一定再对一次位置（fuseFollow）：后台跟到一半、窗口在一拍之内又回到原处时，这一拍看着「没动」，不对的话外框会偏着
	f.loose = true
	dx, dy := int(math.Round(r.X-f.stage.X)), int(math.Round(r.Y-f.stage.Y))
	if dx == 0 && dy == 0 {
		return
	}
	t0 := time.Now()
	f.tow.jump = max(f.tow.jump, math.Hypot(float64(dx), float64(dy)))
	fr := f.frame
	fr.X, fr.Y = fr.X+dx, fr.Y+dy
	stage := fuseOnScreen(fr, fuseStage(fr.Width, fr.Height))
	f.frame, f.stage, f.strays = fr, fuseRectOf(stage), true
	if f.win != nil {
		f.win.SetBounds(fr)
	}
	if f.mat != nil && !f.matLag {
		f.mat.SetBounds(stage)
	}
	if a.panel != nil {
		p := a.fusePanelBounds()
		a.placed, a.edgeMachineUntil = p, time.Now().Add(250*time.Millisecond)
		a.panel.SetBounds(p)
		a.followHUD()
	}
	f.tow.steps++
	f.tow.slow = max(f.tow.slow, time.Since(t0))
}

// fuseTowEnd：拖完、停稳了——面板完整摆放一次，记下这一回跟得怎么样。
func (a *app) fuseTowEnd() {
	f := a.fuse
	t := f.tow
	f.tow = fuseTowState{}
	a.fuseApplyPanel()
	diag.Push("融合: 拖完，外框跟了 %d 步 最慢一步 %.1fms 最大一步 %.0f 点，%d,%d → %d,%d",
		t.steps, float64(t.slow.Microseconds())/1000, t.jump, t.from.X, t.from.Y, f.frame.X, f.frame.Y)
}

// 拖动或单击外框后外框拿着键盘：取消激活交还，外框、底板、侧栏都不藏（yieldFrameKey）。
// 侧栏拿着键盘时（拖的是侧栏的空白处）同样交还；侧栏随之失焦，yieldUntil 让它不被当成点走而收起。
// Toskr 在前台或 150ms 后键盘仍在侧栏时退回 fuseYieldAll，两种结果都记一行。
func (a *app) fuseYieldMoveKey(f *fusion) {
	if f.win != nil && f.win.IsFocused() {
		f.yieldFrameKey()
		return
	}
	if f.win == nil || !f.win.IsVisible() || a.panel == nil || !a.panel.IsFocused() {
		return
	}
	a.yieldUntil = time.Now().Add(600 * time.Millisecond)
	if !handBackKey() {
		diag.Push("融合: Toskr 在前台，侧栏交还键盘改为藏一下再显示")
		a.fuseYieldAll(f)
		return
	}
	time.AfterFunc(150*time.Millisecond, func() {
		mygo.RunOnMain(func() {
			if a.fuse != f || f.done.Load() || fuseMouseDown() {
				return
			}
			if !a.panel.IsFocused() {
				diag.Push("融合: 侧栏交还键盘，外框不藏")
				return
			}
			diag.Push("融合: 侧栏交还键盘 150ms 后键盘仍在侧栏，改为藏一下再显示")
			a.fuseYieldAll(f)
		})
	})
}

// 原做法，只在取消激活用不了或没生效时兜底（yieldFrameKey / fuseYieldMoveKey）：外框、侧栏、底板都是面板，
// 只让一个窗口交还焦点，macOS 会把键盘转给另一个，所以先让外框和底板暂时退出，再让侧栏交还，按原层级恢复（整圈会消失一帧）。
func (a *app) fuseYieldAll(f *fusion) {
	if f.win == nil || a.panel == nil || !f.win.IsVisible() || !f.win.IsFocused() && !a.panel.IsFocused() {
		return
	}
	mat := f.mat != nil && f.mat.IsVisible()
	if mat {
		f.mat.Hide()
	}
	f.win.Hide()
	a.fuseYieldKey()
	if mat {
		fuseSetMat(f, f.matAnchor())
	}
	f.win.ShowInactive()
	f.z = 0
}

// 按窗口实际接受的尺寸平移，避免重新分配左右宽度。移动只写 AXPosition，
// 窗口服务器可能晚一帧才更新，松手时才核对并按需重新定位。
func (f *fusion) moveStage(s *fuseSlot, pair *fuseSplit, from, to macos.Rect, final bool) error {
	move := func(slot *fuseSlot, dst macos.Rect) error {
		if final && !f.splitLive(slot) {
			return macos.ErrNoWindow
		}
		if from != to {
			f.host.Move(slot.ID, dst.X, dst.Y)
		}
		if !final {
			return nil
		}
		if got, err := f.host.Frame(slot.ID); err == nil && fuseNear(got, dst) {
			return nil
		}
		got, err := f.host.SetFrame(slot.ID, dst)
		if err != nil {
			return err
		}
		if !fuseNear(got, dst) {
			return macos.ErrWindowBusy
		}
		return nil
	}
	if pair == nil {
		if err := move(s, to); err != nil {
			return err
		}
	} else {
		before := pair.frames
		for i, slot := range pair.slots {
			pair.frames[i].X += to.X - from.X
			pair.frames[i].Y += to.Y - from.Y
			if err := move(slot, pair.frames[i]); err != nil {
				pair.restore(f, before)
				return err
			}
		}
	}
	if from == to {
		return nil
	}
	// 底板随外框移动时，不能把后台窗口露在原处。松手后由 fuseAlign 核对。
	for _, id := range *f.others.Load() {
		if f.done.Load() || f.curID.Load() != s.ID {
			break
		}
		f.host.Move(id, to.X, to.Y)
	}
	return nil
}
