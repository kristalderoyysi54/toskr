package main

import (
	"errors"
	"math"
	"os"
	"slices"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"github.com/egoist/mygo"
	"github.com/egoist/mygo/ui"

	"github.com/toskr/native/internal/macos"
)

// miniDesk：一张假桌面，屏上有 7 Cursor（前台）和它下面的 8 Editor。取画面、窗口框、鼠标、屏幕都是假的。
type miniDesk struct {
	*app
	t       *testing.T
	h       *fakeFuseHost
	now     *time.Time
	front   *frontSys
	at      mygo.Point
	frame   *fakePinFrame
	streams []*fakeStream
	refuse  error  // 开不了流
	silent  bool   // 开了流但没有画面
	opening func() // 正在开流时发生的事
	watched bool
	screens map[string]mygo.Rectangle
	full    []uint32
	fullErr error
}

type fakeStream struct {
	id      uint32
	w, h    int
	closed  atomic.Bool
	stopped func(error)
}

func (s *fakeStream) Resize(w, h, _ int) error { s.w, s.h = w, h; return nil }
func (s *fakeStream) Close()                   { s.closed.Store(true) }

func miniTestApp(t *testing.T) *miniDesk {
	t.Helper()
	a, _, h, now := fuseTestApp(t)
	d := &miniDesk{app: a, t: t, h: h, now: now, at: mygo.Point{X: 700, Y: 300}, front: &frontSys{},
		screens: map[string]mygo.Rectangle{"自带": fuseTestWork}}
	fuseAddWin(a, h, 8, 43, "Editor", fuseWinB)
	a.sys = d.front
	d.focus(7)
	fuseCanCapture = func() bool { return true }
	fuseCursor = func() mygo.Point { return d.at }
	o1, o2, o3, o4, o5, o6, o7, o8, o9 := miniOpenWin, miniStart, miniPicture, miniEnterFull, miniWatchers, miniScale, miniScreens, miniFirst, pinCursor
	miniOpenWin = func(_ *app, m *miniWin) { d.frame = &fakePinFrame{r: m.box}; m.frame = d.frame }
	miniStart = func(id uint32, w, h int, frame func(uintptr), stopped func(error)) (miniStream, error) {
		if d.opening != nil {
			d.opening()
		}
		if d.refuse != nil {
			return nil, d.refuse
		}
		s := &fakeStream{id: id, w: w, h: h, stopped: stopped}
		d.streams = append(d.streams, s)
		if !d.silent {
			frame(1)
		}
		return s, nil
	}
	pic := ui.NewBitmap(miniFakePicture())
	miniPicture = func() (ui.ImageSource, func(uintptr)) { return pic, func(uintptr) {} }
	miniEnterFull = func(id uint32) error { d.full = append(d.full, id); return d.fullErr }
	miniWatchers = func() bool { return d.watched }
	miniScale = func(mygo.Point) float64 { return 2 }
	miniScreens = func() map[string]mygo.Rectangle { return d.screens }
	miniFirst = 5 * time.Millisecond
	pinCursor = func() mygo.Point { return d.at }
	t.Cleanup(func() {
		miniOpenWin, miniStart, miniPicture, miniEnterFull, miniWatchers, miniScale, miniScreens, miniFirst, pinCursor = o1, o2, o3, o4, o5, o6, o7, o8, o9
		miniSaved.path = ""
		miniAt.Store(nil)
		miniLooking.Lock()
		miniLooking.n = 0
		miniLooking.Unlock()
	})
	return d
}

// focus：窗口 id 到最前面，它的应用成为前台。
func (d *miniDesk) focus(id uint32) {
	_ = d.h.Raise(id)
	w := d.h.wins[id].win
	d.front.front = macos.FrontApp{PID: w.PID, BundleID: w.Bundle, Name: w.App}
}

func (d *miniDesk) win(id uint32) macos.Rect { return d.h.wins[id].win.Frame }

// live：正开着的流；没有返回 nil，多于一条算错。
func (d *miniDesk) live() (s *fakeStream) {
	d.t.Helper()
	for _, x := range d.streams {
		if !x.closed.Load() {
			if s != nil {
				d.t.Fatal("同时开着两条流")
			}
			s = x
		}
	}
	return s
}

func (d *miniDesk) open(id uint32) *miniWin {
	d.t.Helper()
	d.miniOpenID(id)
	if d.mini == nil || d.mini.dock.ID != id || d.mini.busy {
		d.t.Fatalf("小窗没打开：%q", d.hudText)
	}
	return d.mini
}

// ticks：监督循环走 n 拍。
func (d *miniDesk) ticks(n int) {
	for range n {
		d.miniTick()
	}
}

// miniGlimpse：窗口服务器报的位置和应用说的不一样（切桌面、最小化的动画，锁屏）。at 为零值时照实报。
type miniGlimpse struct {
	fuseHost
	at macos.Rect
}

func (h *miniGlimpse) Bounds(id uint32) (macos.Rect, bool) {
	if h.at.W > 0 {
		return h.at, true
	}
	return h.fuseHost.Bounds(id)
}

// restart：像重启了应用一样重新读偏好文件。
func (d *miniDesk) restart() { d.miniClose("测试：重启"); miniSaved.path = "" }

// drag：在小窗上按下、移动、松手，指针一共走 (dx, dy)。
func (d *miniDesk) drag(edge string, dx, dy int) {
	in := d.miniDrag(d.mini, edge)
	in(ui.InputEvent{Kind: ui.InputPointerDown, Clicks: 1})
	d.at.X, d.at.Y = d.at.X+dx/2, d.at.Y+dy/2
	in(ui.InputEvent{Kind: ui.InputPointerMove})
	d.at.X, d.at.Y = d.at.X+dx-dx/2, d.at.Y+dy-dy/2
	in(ui.InputEvent{Kind: ui.InputPointerUp})
}

var miniTestPark = macos.Rect{X: 1727, Y: 981, W: 900, H: 600} // 7 停在屏幕右下角外

// 收成小窗：真窗口停到屏幕角外，小窗停在右下角，键盘交给下一扇，原位记进恢复清单；再按一次原样放回并置前。
func TestMiniShrinkAndRestore(t *testing.T) {
	d := miniTestApp(t)
	d.miniToggle()
	m := d.mini
	if m == nil || m.busy || m.dock.ID != 7 {
		t.Fatalf("最前面的窗口应收成小窗：%q", d.hudText)
	}
	if want := (mygo.Rectangle{X: 1512 - 407 - 16, Y: 945 - 271 - 16, Width: 407, Height: 271}); d.frame.r != want || m.box != want {
		t.Errorf("小窗在 %+v，应在右下角 %+v", d.frame.r, want)
	}
	if d.win(7) != miniTestPark || m.park != miniTestPark || !miniParked(miniTestPark) {
		t.Errorf("真窗口在 %+v，应停在屏幕角外", d.win(7))
	}
	if d.h.order[0] != 8 {
		t.Errorf("键盘应交给下一扇：%v", d.h.order)
	}
	if got := fuseListed(t); !slices.Equal(got, []uint32{7}) {
		t.Errorf("恢复清单 = %v", got)
	}
	if s := d.live(); s == nil || s.id != 7 || s.w != 814 || s.h != 542 {
		t.Errorf("画面应按小窗的大小取（2 倍屏）：%+v", s)
	}
	if d.miniAction() != "小窗回主窗口" {
		t.Errorf("菜单上写 %q", d.miniAction())
	}
	d.miniToggle()
	if d.mini != nil || d.win(7) != fuseTestOrigin || d.h.order[0] != 7 || d.live() != nil || !d.frame.hidden {
		t.Errorf("没有原样回来：窗口 %+v 顺序 %v 流 %v", d.win(7), d.h.order, d.live())
	}
	if got := fuseListed(t); len(got) != 0 || miniAt.Load() != nil {
		t.Errorf("放回后清单应清空：%v", got)
	}
	if d.miniAction() != "把前面的窗口收成小窗" {
		t.Errorf("菜单上写 %q", d.miniAction())
	}
}

// 全屏、四个半屏：真窗口摆到位并置前，小窗收起。应用没有全屏的铺满屏幕。
func TestMiniPlacements(t *testing.T) {
	for to, want := range map[miniTo]macos.Rect{
		miniFull:   fuseTestOrigin,
		miniLeft:   {X: 0, Y: 25, W: 756, H: 920},
		miniRight:  {X: 756, Y: 25, W: 756, H: 920},
		miniTop:    {X: 0, Y: 25, W: 1512, H: 460},
		miniBottom: {X: 0, Y: 485, W: 1512, H: 460},
	} {
		t.Run(miniName(to), func(t *testing.T) {
			d := miniTestApp(t)
			d.open(7)
			d.miniGo(to)
			if d.mini != nil || d.win(7) != want || d.h.order[0] != 7 || d.live() != nil || len(fuseListed(t)) != 0 {
				t.Errorf("窗口 %+v，应是 %+v；顺序 %v", d.win(7), want, d.h.order)
			}
			if full := to == miniFull; full != slices.Equal(d.full, []uint32{7}) {
				t.Errorf("进全屏的窗口：%v", d.full)
			}
		})
	}
	d := miniTestApp(t)
	d.fullErr = macos.ErrNoFullScreen
	d.open(7)
	d.miniGo(miniFull)
	if d.win(7) != fuseRectOf(fuseTestWork) || strings.Contains(d.hudText, "没有响应") {
		t.Errorf("没有全屏的应用应铺满屏幕：%+v %q", d.win(7), d.hudText)
	}
}

// 弹出：真窗口缩到小窗那么大、摆在小窗的位置。没动过又收回来，原位还是当初的；动过就按新的位置算。
func TestMiniPopOut(t *testing.T) {
	d := miniTestApp(t)
	box := fuseRectOf(d.open(7).box)
	d.miniGo(miniPop)
	if d.mini != nil || d.win(7) != box || d.h.order[0] != 7 || d.live() != nil {
		t.Fatalf("真窗口在 %+v，应在小窗的位置 %+v", d.win(7), box)
	}
	d.open(7)
	d.miniGo(miniMain)
	if d.win(7) != fuseTestOrigin {
		t.Errorf("弹出后没动过，应回到最初的位置：%+v", d.win(7))
	}
	d.open(7)
	d.miniGo(miniPop)
	moved := macos.Rect{X: 300, Y: 200, W: 700, H: 500}
	d.h.wins[7].win.Frame = moved
	d.open(7)
	d.miniGo(miniMain)
	if d.win(7) != moved {
		t.Errorf("弹出后用户自己摆过，应回到那里：%+v", d.win(7))
	}
}

// 应用有最小宽度：弹出、铺半屏时往里收，不伸出屏幕。
func TestMiniAppKeepsMinWidth(t *testing.T) {
	d := miniTestApp(t)
	d.h.wins[7].minW = 800
	d.open(7)
	d.miniGo(miniPop)
	if r := d.win(7); r.W != 800 || r.X+r.W > 1512 || r.Y+r.H > 945 {
		t.Errorf("弹出的窗口伸出了屏幕：%+v", r)
	}
	d.open(7)
	d.miniGo(miniRight)
	if r := d.win(7); r.W != 800 || r.X+r.W != 1512 {
		t.Errorf("右半屏应按右边对齐：%+v", r)
	}
}

// ✕：放回原位、不抢前台；气泡上的「撤销」收回小窗。
func TestMiniDismissAndUndo(t *testing.T) {
	d := miniTestApp(t)
	m := d.open(7)
	d.h.calls = nil
	d.miniDismiss(m)
	if d.mini != nil || d.win(7) != fuseTestOrigin || slices.Contains(d.h.calls, "raise") || !strings.Contains(d.hudText, "回到原位") || d.hudUndo == nil {
		t.Fatalf("窗口 %+v 请求 %v 气泡 %q", d.win(7), d.h.calls, d.hudText)
	}
	d.hudUndo()
	if d.mini == nil || d.mini.dock.ID != 7 || d.win(7) != miniTestPark {
		t.Error("撤销应收回小窗")
	}
}

// 换一个窗口：前一扇放回原位，后一扇收进来，只有一条流。
func TestMiniSwitchWindow(t *testing.T) {
	d := miniTestApp(t)
	d.open(7)
	d.open(8)
	if d.win(7) != fuseTestOrigin || d.live().id != 8 || !slices.Equal(fuseListed(t), []uint32{8}) {
		t.Errorf("前一扇在 %+v，清单 %v", d.win(7), fuseListed(t))
	}
}

// 打不开的几种：没授权、没有窗口、取不到画面、没有第一帧、应用没答复。窗口都没动过。
func TestMiniDoesNotOpen(t *testing.T) {
	for name, c := range map[string]struct {
		set  func(d *miniDesk)
		says string
	}{
		"没有辅助功能授权": {func(d *miniDesk) { d.h.untrusted = true }, "辅助功能"},
		"没有录屏授权":   {func(d *miniDesk) { fuseCanCapture = func() bool { return false } }, "屏幕录制"},
		"没有窗口":     {func(d *miniDesk) { delete(d.h.wins, 7) }, "没有可以收成小窗的窗口"},
		"开不了流":     {func(d *miniDesk) { d.refuse = errors.New("不行") }, "取不到"},
		"没有画面":     {func(d *miniDesk) { d.silent = true }, "取不到"},
		"应用没答复":    {func(d *miniDesk) { d.h.wins[7].busy = 9 }, "没有响应"},
	} {
		t.Run(name, func(t *testing.T) {
			d := miniTestApp(t)
			c.set(d)
			d.h.calls = nil
			d.miniToggle()
			if d.mini != nil || slices.Contains(d.h.calls, "set") || !strings.Contains(d.hudText, c.says) || d.live() != nil {
				t.Errorf("小窗 %v 请求 %v 气泡 %q 流 %v", d.mini, d.h.calls, d.hudText, d.live())
			}
			if miniLooking.n != 0 {
				t.Error("流没开成，却当成自己在看屏幕")
			}
		})
	}
}

// 全屏的窗口先退出全屏再收。
func TestMiniFromFullScreen(t *testing.T) {
	d := miniTestApp(t)
	d.h.wins[7].fullScreen = true
	d.h.wins[7].win.Frame = fuseRectOf(fuseTestScreen)
	d.open(7)
	if d.h.wins[7].fullScreen || d.mini.dock.Origin != fuseWinB {
		t.Errorf("原位应是退出全屏后的位置：%+v", d.mini.dock.Origin)
	}
}

// 应用不肯停到角外：放在原处，小窗照样播，切换照旧。
func TestMiniAppWontPark(t *testing.T) {
	d := miniTestApp(t)
	d.h.beforeSet = func() { d.h.beforeSet = nil; d.h.wins[7].busy = 1 }
	m := d.open(7)
	if d.win(7) != fuseTestOrigin || m.park.W != 0 || miniAt.Load() != nil {
		t.Fatalf("真窗口在 %+v", d.win(7))
	}
	d.miniTick()
	if d.mini != m {
		t.Fatal("留在原处不等于用户把它挪回来了")
	}
	d.miniGo(miniLeft)
	if d.mini != nil || d.win(7).W != 756 {
		t.Errorf("左半屏：%+v", d.win(7))
	}
}

// 切换时应用没答复：小窗留着接着播，说一声；再点一次就成。
func TestMiniSwitchWhenAppBusy(t *testing.T) {
	d := miniTestApp(t)
	m := d.open(7)
	d.h.wins[7].busy = 2
	d.miniGo(miniMain)
	if d.mini != m || m.busy || d.live() == nil || !strings.Contains(d.hudText, "没有响应") || d.frame.hidden {
		t.Fatalf("应留着小窗：%q", d.hudText)
	}
	d.miniGo(miniMain)
	if d.mini != nil || d.win(7) != fuseTestOrigin {
		t.Errorf("再点一次应回来：%+v", d.win(7))
	}
}

// 看着真窗口：关了就收起；隐藏时盖一句说明、回来就揭掉；改了大小小窗跟着变形状；被用户挪回屏幕里就不再动它。
func TestMiniWatchesWindow(t *testing.T) {
	d := miniTestApp(t)
	m := d.open(7)
	d.focus(8)
	d.h.wins[7].hidden = true
	d.ticks(2)
	if m.away != "窗口已隐藏" {
		t.Errorf("隐藏时应说明：%q", m.away)
	}
	d.h.wins[7].hidden = false
	d.ticks(2)
	if m.away != "" || d.mini != m {
		t.Errorf("回来后应揭掉：%q", m.away)
	}
	d.h.wins[7].otherSpace = true
	d.ticks(2)
	if m.away != "" {
		t.Errorf("只是在别的桌面，画面照常，不挡：%q", m.away)
	}
	d.h.wins[7].otherSpace = false

	tall := miniTestPark
	tall.W, tall.H = 500, 1000
	d.h.wins[7].win.Frame = tall
	d.ticks(2)
	if b := d.frame.r; d.mini != m || m.park != tall || math.Abs(float64(b.Width)/float64(b.Height)-.5) > .01 || d.live().h != 2*b.Height {
		t.Errorf("小窗应变成竖的：%+v 流 %+v", d.frame.r, d.live())
	}

	d.ticks(miniCalm + 2) // 好好停了一阵
	back := macos.Rect{X: 60, Y: 90, W: 500, H: 800}
	d.h.wins[7].win.Frame = back
	d.ticks(2)
	if d.mini != nil || d.win(7) != back || len(fuseListed(t)) != 0 {
		t.Errorf("用户把它挪回来了，应收起小窗、不动它：%+v", d.win(7))
	}

	d.open(8)
	delete(d.h.wins, 8)
	d.miniTick()
	if d.mini != nil || !strings.Contains(d.hudText, "Editor 的窗口已关闭") || d.live() != nil {
		t.Errorf("窗口关了应收起：%q", d.hudText)
	}
}

// 应用自己把窗口收起来，画面只剩一块黑（用户 2026-12-25，微信）：马上写明，约 2 秒后还没回来就收掉小窗，不留在屏上。
func TestMiniAppFoldsWindow(t *testing.T) {
	d := miniTestApp(t)
	m := d.open(7)
	d.focus(8)
	d.h.wins[7].folded = true
	d.ticks(1)
	if d.mini != m || m.away != "窗口已隐藏" {
		t.Fatalf("刚收起时应先写明：%q", m.away)
	}
	d.h.wins[7].folded = false // 一闪而过的不算
	d.ticks(30)
	if d.mini != m || m.away != "" {
		t.Fatalf("回来了应接着播：%q", m.away)
	}

	fuseAddWin(d.app, d.h, 10, 42, "Cursor", fuseWinC) // 换成了另一扇窗口，用户切了过去
	d.h.wins[7].folded = true
	d.focus(10)
	d.ticks(25)
	if d.mini != nil || d.live() != nil || !strings.Contains(d.hudText, "Cursor 收起了这扇窗口") {
		t.Fatalf("应收掉小窗：%q", d.hudText)
	}
	if !slices.Contains(fuseListed(t), 7) {
		t.Errorf("它还停在屏幕角外，原位要留着，等它回来再放：%v", fuseListed(t))
	}
}

// 从融合里收走的，窗口被应用收起后小窗也收掉，那一格回到融合，等窗口回来。
func TestMiniAppFoldsFusedWindow(t *testing.T) {
	d, f := miniFusedDesk(t, 0, nil, 0)
	d.open(7)
	d.focus(8)
	d.h.wins[7].folded = true
	d.ticks(25)
	if d.mini != nil || d.live() != nil || !slices.Equal(fuseIDs(f), []uint32{7, 8, 9}) || f.cur.ID == 7 {
		t.Fatalf("应收掉小窗、那一格回融合、不换当前窗口：%v 当前 %d", fuseIDs(f), f.cur.ID)
	}
	fuseTicks(d.app, fuseSettleTicks)
	d.h.wins[7].folded = false
	fuseTicks(d.app, 2*fuseSettleTicks)
	if d.win(7) != f.stage {
		t.Errorf("窗口回来后应在舞台上，不在角外：%+v", d.win(7))
	}
}

// 切桌面、最小化的动画途中，窗口服务器报的位置一路在变，也可能停在半路（按住触控板）；锁屏时所有窗口都报成缩小一圈。
// 应用说自己没动，就都不算挪走：小窗留着，也不去碰真窗口。
func TestMiniIgnoresAnimatedBounds(t *testing.T) {
	d := miniTestApp(t)
	m := d.open(7)
	see := &miniGlimpse{fuseHost: d.h}
	m.host = see
	d.h.calls = nil
	for i := range 12 {
		see.at = macos.Rect{X: 1727 - 150*float64(i), Y: 981, W: 900, H: 600}
		d.miniTick()
	}
	d.ticks(25) // 停在半路
	see.at = macos.Rect{X: 1640, Y: 940, W: 811, H: 541}
	d.h.locked = true
	d.front.front = macos.FrontApp{PID: 666, BundleID: "com.apple.loginwindow"}
	d.ticks(25)
	d.h.locked, see.at = false, macos.Rect{}
	d.focus(8)
	d.ticks(3)
	if d.mini != m || m.away != "" || slices.Contains(d.h.calls, "set") || d.win(7) != miniTestPark || !slices.Equal(fuseListed(t), []uint32{7}) {
		t.Errorf("小窗不该收：%v 真窗口 %+v 请求 %v 清单 %v", d.mini, d.win(7), d.h.calls, fuseListed(t))
	}
}

// miniLate：应用报完位置，答复还在路上时发生了 then。
type miniLate struct {
	fuseHost
	then func()
}

func (h miniLate) Frame(id uint32) (macos.Rect, error) {
	r, err := h.fuseHost.Frame(id)
	h.then()
	return r, err
}

// 应用没答复，或者答复回来时锁了屏、窗口已经自己停好了：什么都不动。
func TestMiniMovedWhileAsking(t *testing.T) {
	for name, then := range map[string]func(d *miniDesk){
		"没答复":  nil,
		"锁了屏":  func(d *miniDesk) { d.h.locked = true },
		"又停好了": func(d *miniDesk) { d.h.wins[7].win.Frame = miniTestPark },
	} {
		t.Run(name, func(t *testing.T) {
			d := miniTestApp(t)
			m := d.open(7)
			d.focus(8)
			d.h.calls = nil
			d.h.wins[7].win.Frame = macos.Rect{X: 60, Y: 90, W: 900, H: 600}
			asked := false
			m.host = miniLate{d.h, func() {
				if asked = true; then != nil {
					then(d)
				}
			}}
			if then == nil {
				d.h.wins[7].busy = 1
			}
			d.ticks(2)
			if !asked || d.mini != m || slices.Contains(d.h.calls, "set") || !slices.Equal(fuseListed(t), []uint32{7}) {
				t.Errorf("问过=%v；不该动：小窗 %v 请求 %v 清单 %v", asked, d.mini, d.h.calls, fuseListed(t))
			}
		})
	}
}

// 重新停过去又被挪走，连着几次就不争了：小窗留着，窗口留在它现在的地方，之后一键切换照旧。
func TestMiniGivesUpParking(t *testing.T) {
	d := miniTestApp(t)
	m := d.open(7)
	d.focus(8)
	d.h.locked = true
	d.miniTick()
	d.h.locked, d.h.calls = false, nil
	pulled := macos.Rect{X: 828, Y: 461, W: 900, H: 600}
	for range 60 {
		d.h.wins[7].win.Frame = pulled
		d.miniTick()
	}
	sets := 0
	for _, c := range d.h.calls {
		if c == "set" {
			sets++
		}
	}
	if sets != miniTries || d.mini != m || m.park != pulled || !slices.Equal(fuseListed(t), []uint32{7}) {
		t.Fatalf("改了 %d 次位置，小窗 %v，停在 %+v", sets, d.mini, m.park)
	}
	d.miniGo(miniMain)
	if d.mini != nil || d.win(7) != fuseTestOrigin {
		t.Errorf("回主窗口：%+v", d.win(7))
	}
}

// 系统自己挪的，不等于用户要它回来。应用从隐藏里显示回来时，系统会把停在角外的窗口拉进屏幕里：它在前台就回主窗口（用户叫它回来的），
// 不在就重新停过去；刚解锁也一样。程序坞变高时往上推一点，仍在屏幕外：照样重新停，绝不留在用户够不着的地方。
func TestMiniSystemMovesWindow(t *testing.T) {
	pulled := macos.Rect{X: 828, Y: 461, W: 900, H: 600}
	hidden := func(d *miniDesk) {
		d.h.wins[7].hidden = true
		d.ticks(2)
		d.h.wins[7].hidden = false
		d.h.wins[7].win.Frame = pulled
	}
	for name, c := range map[string]struct {
		do   func(d *miniDesk)
		home bool // 应回主窗口；否则小窗留着，真窗口重新停好
	}{
		"显示回来，在前台":     {func(d *miniDesk) { hidden(d); d.focus(7) }, true},
		"显示回来，别的应用在前台": {func(d *miniDesk) { d.focus(8); hidden(d) }, false},
		"刚解锁": {func(d *miniDesk) {
			d.focus(8)
			d.h.locked = true
			d.ticks(2)
			d.h.locked, d.h.wins[7].win.Frame = false, pulled
		}, false},
		"程序坞变高": {func(d *miniDesk) { d.h.wins[7].win.Frame.Y -= 70 }, false},
	} {
		t.Run(name, func(t *testing.T) {
			d := miniTestApp(t)
			m := d.open(7)
			c.do(d)
			d.ticks(3)
			if c.home && (d.mini != nil || d.win(7) != fuseTestOrigin || len(fuseListed(t)) != 0) {
				t.Errorf("应回主窗口：%v %+v", d.mini, d.win(7))
			}
			if !c.home && (d.mini != m || d.win(7) != miniTestPark || m.away != "" || !slices.Equal(fuseListed(t), []uint32{7})) {
				t.Errorf("应重新停好：%v %+v %q", d.mini, d.win(7), m.away)
			}
		})
	}
}

// 用户切到真窗口（⌘Tab、点程序坞）= 回主窗口。刚收起来时还在前台的不算；正往它那里发送时等发完；同应用的另一扇不算。
func TestMiniFollowsSwitchToWindow(t *testing.T) {
	d := miniTestApp(t)
	delete(d.h.wins, 8) // 没有下一扇可交：收完它的应用还是前台
	m := d.open(7)
	d.ticks(3)
	if d.mini != m {
		t.Fatal("刚收起来就弹回去了")
	}
	fuseAddWin(d.app, d.h, 8, 43, "Editor", fuseWinB)
	fuseAddWin(d.app, d.h, 9, 42, "Cursor", fuseWinC)
	d.focus(8)
	d.miniTick()
	d.focus(9)
	d.miniTick()
	if d.mini != m {
		t.Fatal("切到同应用的另一扇，不该收起")
	}
	d.deliverBusy = true
	d.focus(7)
	d.miniTick()
	if d.mini != m {
		t.Fatal("正往它那里发送，应等发完")
	}
	d.deliverBusy = false
	d.miniTick()
	if d.mini != nil || d.win(7) != fuseTestOrigin {
		t.Errorf("切到真窗口应回主窗口：%+v", d.win(7))
	}
}

// miniBadge：系统给正在取画面的窗口压上的小控件（macOS 27.3 实测：同一个进程、第 0 层、66×20，从开始取画面一直压到停）。
type miniBadge struct {
	fuseHost
	d *miniDesk
}

func (h miniBadge) Stack() []macos.StackWin {
	out, s := h.fuseHost.Stack(), h.d.live()
	i := slices.IndexFunc(out, func(w macos.StackWin) bool { return s != nil && w.ID == s.id })
	if i < 0 {
		return out
	}
	w := out[i]
	w.ID, w.Frame = 99, macos.Rect{X: w.Frame.X + 6, Y: w.Frame.Y + 6, W: 66, H: 20}
	return slices.Insert(out, i, w)
}

// 真窗口上面压着系统的小控件：收起来时键盘照样交给下一扇；隐藏后叫它回来，照样回主窗口。
func TestMiniUnderCaptureBadge(t *testing.T) {
	d := miniTestApp(t)
	fuseSys = miniBadge{d.h, d}
	m := d.open(7)
	if d.h.order[0] != 8 {
		t.Errorf("键盘应交给下一扇：%v", d.h.order)
	}
	d.focus(8)
	d.h.wins[7].hidden = true
	d.ticks(2)
	if m.away != "窗口已隐藏" {
		t.Fatalf("隐藏时应说明：%q", m.away)
	}
	d.h.wins[7].hidden = false
	d.focus(7)
	d.ticks(2)
	if d.mini != nil || d.win(7) != fuseTestOrigin {
		t.Errorf("叫它回来，应回主窗口：真窗口 %+v", d.win(7))
	}
}

// 系统停掉取画面：用户停的、撤了授权的就收起放回；锁屏、换显示器那种过一会儿重新取。
func TestMiniStreamStops(t *testing.T) {
	d := miniTestApp(t)
	m := d.open(7)
	d.live().stopped(errors.New("屏幕睡了"))
	if d.mini != m || d.live() != nil || m.retryAt.IsZero() {
		t.Fatal("应留着小窗，等着重新取")
	}
	d.miniTick()
	if d.live() != nil {
		t.Error("还没到时候")
	}
	*d.now = d.now.Add(1100 * time.Millisecond)
	d.h.locked = true
	d.miniTick()
	if d.live() != nil {
		t.Error("锁着屏不取")
	}
	d.h.locked, d.refuse = false, errors.New("屏幕还没醒")
	d.miniTick()
	if d.live() != nil || d.mini != m || m.retryAt.IsZero() {
		t.Fatal("没重新开成：留着小窗，过一会儿再试")
	}
	d.refuse = nil
	*d.now = d.now.Add(2100 * time.Millisecond)
	d.miniTick()
	if s := d.live(); s == nil || s.w != 814 {
		t.Fatalf("应重新取：%+v", s)
	}
	d.live().stopped(macos.ErrStreamRefused)
	if d.mini != nil || d.win(7) != fuseTestOrigin || !strings.Contains(d.hudText, "已停止取画面") {
		t.Errorf("用户在菜单栏停掉应收起：%+v %q", d.win(7), d.hudText)
	}
}

// 融合里的窗口收成小窗：先分出来，原位是进融合前的；收着的窗口加进融合：小窗收起，原位照旧。
func TestMiniAndFusion(t *testing.T) {
	d := miniTestApp(t)
	d.target = macos.FrontApp{PID: 42, BundleID: "com.example.cursor", Name: "Cursor"}
	d.fuseEnterTarget()
	d.target = macos.FrontApp{PID: 43, BundleID: "com.example.editor", Name: "Editor"}
	d.fuseEnterTarget()
	if d.fuse == nil || len(d.fuse.slots) != 2 {
		t.Fatal("融合没开成")
	}
	d.open(7)
	if !slices.Equal(fuseIDs(d.fuse), []uint32{8}) || d.mini.dock.Origin != fuseTestOrigin || d.win(7).X < 1500 {
		t.Fatalf("融合里还有 %v，原位 %+v", fuseIDs(d.fuse), d.mini.dock.Origin)
	}
	if got := fuseListed(t); len(got) != 2 || !slices.Contains(got, 7) || !slices.Contains(got, 8) {
		t.Errorf("恢复清单 = %v", got)
	}
	d.target = macos.FrontApp{PID: 42, BundleID: "com.example.cursor", Name: "Cursor"}
	d.fuseEnterTarget()
	if d.mini != nil || len(d.fuse.slots) != 2 || d.fuse.cur.ID != 7 || d.fuse.cur.Origin != fuseTestOrigin || d.win(7) != d.fuse.stage || d.live() != nil {
		t.Fatalf("应加进融合：%v 原位 %+v", fuseIDs(d.fuse), d.fuse.cur.Origin)
	}
	d.open(7)
	d.fuseExit("测试")
	if d.mini == nil || d.win(8) != fuseWinB {
		t.Error("退出融合不影响小窗")
	}
	d.miniGo(miniMain)
	if d.win(7) != fuseTestOrigin {
		t.Errorf("回到进融合前的位置：%+v", d.win(7))
	}
}

// 融合里只有它一扇：收成小窗，融合关掉；「回融合」照原来的外框重新打开（用户 2026-12-23），分类和暂时不在的成员都还在。
// 应用没答复时小窗留着；点 ✕ 是收起，不替用户重新打开；中间另开了一份融合就不顶掉它，回原位。
func TestMiniLastFusedWindow(t *testing.T) {
	alone := func() (*miniDesk, *fusion) {
		t.Helper()
		d := miniTestApp(t)
		d.target = macos.FrontApp{PID: 42, BundleID: "com.example.cursor", Name: "Cursor"}
		d.fuseEnterTarget()
		f := d.fuse
		f.frame.X, f.frame.Width = f.frame.X+40, f.frame.Width-80 // 用户改过大小
		f.stage = fuseRectOf(fuseOnScreen(f.frame, fuseStage(f.frame.Width, f.frame.Height)))
		f.cur.group, f.named = "通讯", "写作"
		f.missing = []fuseMissingMember{{member: fuseMember{Bundle: "com.example.notes", App: "Notes"}, index: 1}}
		d.open(7)
		if d.fuse != nil || d.mini == nil || d.mini.dock.Origin != fuseTestOrigin || !slices.Equal(fuseListed(t), []uint32{7}) {
			t.Fatalf("融合 %v 清单 %v", d.fuse, fuseListed(t))
		}
		if d.miniHome(d.mini) != miniFuse || d.miniAction() != "小窗回到融合" {
			t.Fatalf("应回得去：%q", d.miniAction())
		}
		return d, f
	}
	d, old := alone()
	d.h.wins[7].busy = 2
	d.miniToggle()
	if d.mini == nil || d.mini.busy || d.fuse != nil {
		t.Fatal("应用没答复：小窗留着，能再试")
	}
	d.miniToggle()
	f := d.fuse
	if f == nil || f == old || d.mini != nil || f.frame != old.frame || !slices.Equal(fuseIDs(f), []uint32{7}) || d.win(7) != old.stage || f.stage != old.stage {
		t.Fatalf("应照原来的外框重新打开：%+v 窗口 %+v", f, d.win(7))
	}
	if f.cur.Origin != fuseTestOrigin || f.cur.group != "通讯" || f.named != "写作" || len(f.missing) != 1 || !slices.Equal(fuseListed(t), []uint32{7}) || d.live() != nil {
		t.Fatalf("原位 %+v 分类 %q 组合 %q 不在的 %v 清单 %v", f.cur.Origin, f.cur.group, f.named, f.missing, fuseListed(t))
	}
	if set, ok := d.fuseCurrentSet(); !ok || len(set.Members) != 2 {
		t.Errorf("存下的组合少了成员：%+v", set.Members)
	}
	fuseTicks(d.app, fuseSettleTicks)
	if d.fuse != f || d.win(7) != f.stage {
		t.Errorf("过几拍还应在舞台上：%+v", d.win(7))
	}
	d.fuseExit("测试")
	if d.win(7) != fuseTestOrigin {
		t.Errorf("退出融合应回最初的位置：%+v", d.win(7))
	}

	d, _ = alone()
	d.miniDismiss(d.mini)
	if d.fuse != nil || d.mini != nil || d.win(7) != fuseTestOrigin || !strings.Contains(d.hudText, "回到原位") {
		t.Errorf("✕ 应只收起：融合 %v 窗口 %+v %q", d.fuse, d.win(7), d.hudText)
	}

	another := func() {
		d.target = macos.FrontApp{PID: 43, BundleID: "com.example.editor", Name: "Editor"}
		d.fuseEnterTarget()
	}
	d, _ = alone()
	another()
	f = d.fuse
	if d.miniAction() != "小窗回主窗口" {
		t.Errorf("另开了一份融合：%q", d.miniAction())
	}
	d.miniGo(miniFuse)
	if d.fuse != f || !slices.Equal(fuseIDs(f), []uint32{8}) || d.win(7) != fuseTestOrigin {
		t.Errorf("不该动另一份融合：%v 窗口 %+v", fuseIDs(f), d.win(7))
	}

	d, _ = alone()
	another()
	d.fuseExit("测试")
	d.miniToggle()
	if d.fuse != nil || d.mini != nil || d.win(7) != fuseTestOrigin {
		t.Errorf("另开的那份退出后，不该照旧的再打开：%v 窗口 %+v", d.fuse, d.win(7))
	}
}

// 融合放满了，收着的窗口加不进去：放回原位，不留在角外。
func TestMiniYieldsToFullFusion(t *testing.T) {
	d := miniTestApp(t)
	for i := range fuseMaxSlots {
		fuseAddWin(d.app, d.h, uint32(20+i), int32(120+i), "App"+itoa(i), fuseWinC)
		d.fuseEnterTarget()
	}
	if len(d.fuse.slots) != fuseMaxSlots {
		t.Fatal("融合没放满")
	}
	d.open(7)
	d.fuseAdmit(d.h, d.h.wins[7].win, d.win(7), mygo.Point{}, nil, fuseTints{}, false)
	if d.mini != nil || d.win(7) != fuseTestOrigin || slices.Contains(fuseListed(t), 7) {
		t.Errorf("应放回原位：%+v 清单 %v", d.win(7), fuseListed(t))
	}
}

// 崩溃后下次启动、正常退出：真窗口都回原位。
func TestMiniGivesWindowBack(t *testing.T) {
	d := miniTestApp(t)
	d.open(7)
	d.mini = nil // 崩了
	d.fuseRecoverAtStart()
	if d.win(7) != fuseTestOrigin || len(fuseListed(t)) != 0 {
		t.Errorf("下次启动应放回：%+v", d.win(7))
	}
	d.open(7)
	d.fuseQuit()
	d.miniQuit()
	if d.win(7) != fuseTestOrigin || len(fuseListed(t)) != 0 {
		t.Errorf("退出时应放回：%+v 清单 %v", d.win(7), fuseListed(t))
	}
	d.open(7)
	d.h.locked = true
	d.miniQuit()
	if !slices.Equal(fuseListed(t), []uint32{7}) {
		t.Error("锁着屏退出：记录要留到下次启动")
	}
}

// 秒切工作台、截图时藏起来：几个原因都撤了才放出来；工作台期间不取画面（紫点也灭）。
func TestMiniHold(t *testing.T) {
	d := miniTestApp(t)
	d.open(7)
	if !d.miniHold(miniForShot) || d.miniHold(miniForBoss) {
		t.Error("只有头一次真的藏掉了一扇")
	}
	if !d.frame.hidden || d.live() != nil {
		t.Error("应藏起、停流")
	}
	d.miniUnhold(miniForShot)
	if !d.frame.hidden {
		t.Error("还在工作台上")
	}
	d.miniUnhold(miniForBoss)
	if d.frame.hidden || d.live() == nil {
		t.Error("应回来接着播")
	}
	d.miniHold(miniForBoss)
	fuseDisplays = func() []mygo.Rectangle { return []mygo.Rectangle{fuseTestScreen, {X: 1728, Width: 1920, Height: 1080}} }
	for range 10 {
		d.miniTick()
	}
	d.miniEdit(d.mini, func(p *miniPrefs) { p.Size = miniLarge })
	if d.live() != nil || !d.frame.hidden {
		t.Error("在工作台上时，屏幕变了、改了大小都不该开始取画面")
	}
	d.miniGo(miniMain)
	if d.mini != nil || d.win(7) != fuseTestOrigin {
		t.Error("藏着时也能回主窗口")
	}

	d.opening = func() { // 还在等第一帧就按了老板键；停流要等正在开的这条开完，得在另一条线程上
		old := fuseAsync
		fuseAsync = func(f func()) { go f() }
		d.miniHold(miniForBoss)
		fuseAsync = old
	}
	d.miniOpenID(7)
	waitFor(t, func() bool { return d.live() == nil })
	if d.mini != nil || d.win(7) != fuseTestOrigin {
		t.Error("切到工作台时还没打开的小窗应作罢")
	}
}

// 私密名单里的应用：小窗一出来就蒙着，鼠标停上去揭开，走开 3 秒盖回；有人在看屏幕时停上去也不揭。
// 它停在角外的真窗口不再单独盖蒙层。
func TestMiniPrivateApp(t *testing.T) {
	d := miniTestApp(t)
	st := d.store.Settings()
	st.PrivateApps = []string{"com.example.cursor"}
	_ = d.store.SetSettings(st)
	m := d.open(7)
	step := func(on bool, after time.Duration, want bool, why string) {
		t.Helper()
		d.at = mygo.Point{X: 5, Y: 30}
		if on {
			d.at = mygo.Point{X: m.box.X + 50, Y: m.box.Y + 50}
		}
		d.miniTick()
		*d.now = d.now.Add(after)
		if d.miniTick(); m.veil.on != want {
			t.Errorf("%s：蒙着=%v", why, m.veil.on)
		}
	}
	step(false, time.Second, true, "一出来就蒙着")
	step(true, 300*time.Millisecond, false, "停上去揭开")
	step(false, 2*time.Second, false, "刚走开还不盖")
	step(false, 3100*time.Millisecond, true, "走开 3 秒盖回")
	d.shade.shared = true
	step(true, time.Second, true, "有人在看屏幕")
	d.shade.pids = map[int32]string{42: "com.example.cursor"}
	if got := d.shadeSpots(d.h.Stack()); len(got) != 0 {
		t.Errorf("角外的真窗口不该再盖：%+v", got)
	}
}

// 小窗自己取画面不算「有程序在看屏幕」；开之前就有人在看的仍然算。
func TestMiniIsNotAWatcher(t *testing.T) {
	d := miniTestApp(t)
	d.open(7)
	d.watched = true // 系统的标志亮了，因为小窗自己在取
	if screenWatched() {
		t.Error("小窗自己不该算")
	}
	miniLooks(true) // 换一个窗口：新的一条已经开始，旧的还没停
	miniLooks(false)
	if screenWatched() {
		t.Error("新旧两条流叠着时，也不能把自己当成别人")
	}
	d.miniClose("测试")
	if !screenWatched() {
		t.Error("小窗收了还亮着：真有人在看")
	}
	d.open(7)
	if !screenWatched() {
		t.Error("开小窗之前就有人在看")
	}
}

// 拖到哪就停在哪，重启后还在那里；靠近角落时吸过去。
func TestMiniRemembersPosition(t *testing.T) {
	d := miniTestApp(t)
	size := d.open(7).box
	d.drag("move", -500, -300)
	want := mygo.Rectangle{X: size.X - 500, Y: size.Y - 300, Width: size.Width, Height: size.Height}
	if d.frame.r != want {
		t.Fatalf("松手在 %+v，小窗在 %+v", want, d.frame.r)
	}
	d.restart()
	if d.open(7); d.frame.r != want {
		t.Errorf("重启后在 %+v，应在 %+v", d.frame.r, want)
	}
	d.miniEdit(d.mini, func(p *miniPrefs) { p.Spot = miniTL })
	d.drag("move", 12, 9)
	if d.frame.r.X != 16 || d.frame.r.Y != 41 || miniPref().Spot != miniTL {
		t.Errorf("离左上角很近应吸过去：%+v", d.frame.r)
	}
	d.miniEdit(d.mini, func(p *miniPrefs) { p.Spot = "" })
	if d.frame.r != want {
		t.Errorf("「上次拖到的位置」：%+v", d.frame.r)
	}
	d.drag("move", 3000, 3000)
	if r := d.frame.r; r.X+r.Width != 1512-16 || r.Y+r.Height != 945-16 {
		t.Errorf("拖出屏幕应收回右下角：%+v", r)
	}
}

// 拖边缘改的大小，重启后还是那么大；换一扇形状不同的窗口，占的面积也一样大。只是挪地方不改记着的大小。
func TestMiniRemembersSize(t *testing.T) {
	d := miniTestApp(t)
	b := d.open(7).box
	d.drag("nw", -150, -100)
	got := d.frame.r
	if got.Width < b.Width+140 || got.X+got.Width != b.X+b.Width || got.Y+got.Height != b.Y+b.Height {
		t.Fatalf("从左上角拖大，右下角不动：%+v → %+v", b, got)
	}
	if s := d.live(); s.w != 2*got.Width || s.h != 2*got.Height {
		t.Errorf("画面应按新的大小取：%+v", s)
	}
	d.restart()
	if d.open(7); d.frame.r != got {
		t.Errorf("重启后 %+v，应是 %+v", d.frame.r, got)
	}
	d.open(8)
	area := func(r mygo.Rectangle) float64 { return float64(r.Width * r.Height) }
	if r := d.frame.r; math.Abs(area(r)/area(got)-1) > .02 {
		t.Errorf("换一扇窗口后 %+v，应差不多大", r)
	}

	size := 1400 // 比这扇竖窗口放得下的大
	d.miniEdit(d.mini, func(p *miniPrefs) { p.Spot = miniTL })
	saved := *miniPref()
	saved.Size = size
	saveMiniPref(saved)
	d.h.wins[8].win.Frame = macos.Rect{X: 10, Y: 40, W: 400, H: 900}
	d.restart()
	d.open(8)
	d.drag("move", 300, 0)
	d.miniEdit(d.mini, func(p *miniPrefs) { p.Spot = miniBR })
	if miniPref().Size != size {
		t.Errorf("只挪了地方，记着的大小却成了 %d", miniPref().Size)
	}
}

// 拖到第二块屏上，重启后还在那块屏；那块屏拔掉时停在窗口所在的屏，插回来又过去。
func TestMiniRemembersScreen(t *testing.T) {
	d := miniTestApp(t)
	other := mygo.Rectangle{X: 1728, Y: 0, Width: 1920, Height: 1050}
	plug := func(on bool) {
		if d.screens = map[string]mygo.Rectangle{"自带": fuseTestWork}; on {
			d.screens["外接"] = other
		}
	}
	plug(true)
	fuseDisplays = func() []mygo.Rectangle {
		if len(d.screens) == 1 {
			return []mygo.Rectangle{fuseTestScreen}
		}
		return []mygo.Rectangle{fuseTestScreen, {X: 1728, Y: 0, Width: 1920, Height: 1080}}
	}
	fuseWorkArea = func(p mygo.Point) mygo.Rectangle {
		if p.X >= 1728 && len(d.screens) == 2 {
			return other
		}
		return fuseTestWork
	}
	d.open(7)
	if d.frame.r.X > 1512 || miniPref().Screen != "" {
		t.Fatal("没拖过时停在窗口所在的屏")
	}
	d.drag("move", 1300, -200)
	at := d.frame.r
	if at.X < 1728 || miniPref().Screen != "外接" {
		t.Fatalf("应在第二块屏上：%+v %q", at, miniPref().Screen)
	}
	d.restart()
	if d.open(7); d.frame.r != at {
		t.Errorf("重启后 %+v，应在 %+v", d.frame.r, at)
	}
	plug(false)
	d.h.wins[7].win.Frame = macos.Rect{X: 400, Y: 300, W: 900, H: 600} // 系统把停在那块屏角外的窗口挪了回来
	d.ticks(2)
	if d.mini == nil || d.win(7) != miniTestPark {
		t.Fatalf("屏幕拔掉时系统挪的，不等于用户要它回来：%+v", d.win(7))
	}
	if r := d.frame.r; r.X+r.Width > 1512 {
		t.Errorf("屏幕拔了还在外面：%+v", r)
	}
	plug(true)
	for range 10 {
		d.miniTick()
	}
	if d.frame.r != at {
		t.Errorf("插回来应回到 %+v：%+v", at, d.frame.r)
	}
	d.miniGo(miniLeft)
	if want := (macos.Rect{X: 1728, Y: 0, W: 960, H: 1050}); d.win(7) != want {
		t.Errorf("半屏应铺在小窗这块屏上：%+v", d.win(7))
	}
}

// 偏好文件：没有、写坏、数不对，都从右下角中号开始；快捷键和位置互不影响。
func TestMiniPrefsFile(t *testing.T) {
	d := miniTestApp(t)
	for _, raw := range []string{"", "{坏了", `{"spot":"哪里","size":-4}`, `{"size":0}`} {
		miniSaved.path = ""
		if raw != "" {
			if err := os.WriteFile(miniPrefPath(), []byte(raw), 0o600); err != nil {
				t.Fatal(err)
			}
		}
		if p := miniPref(); p.Spot != miniBR || p.Size != miniMedium || p.Own != nil {
			t.Errorf("%q 读成了 %+v", raw, *p)
		}
	}
	if err := d.setHotkey(hotkeySlots[hotkeyMini], "Ctrl+Alt+P"); err != nil {
		t.Fatal(err)
	}
	d.open(7)
	d.drag("move", -400, -300)
	miniSaved.path = ""
	if p := miniPref(); p.Key != "Ctrl+Alt+P" || p.Own == nil || p.Spot != "" {
		t.Errorf("读回来 %+v", *p)
	}
	if s := hotkeySlots[hotkeyMini]; s.id != "mini" || s.fused() || s.get(d.store.Settings()) != "Ctrl+Alt+P" {
		t.Errorf("快捷键那一项不对：%+v", s.id)
	}
	if err := d.setHotkey(hotkeySlots[2], "Ctrl+Alt+P"); err == nil || !strings.Contains(err.Error(), "收成小窗") {
		t.Errorf("别的动作不能再录同一个键：%v", err)
	}
}

// miniFusedDesk：融合里从左到右 7 Cursor、8 Editor、9 Alma；前 n 扇按 shares 横排，last 是当前。
func miniFusedDesk(t *testing.T, n int, shares []float64, last int) (*miniDesk, *fusion) {
	t.Helper()
	d := miniTestApp(t)
	d.target = macos.FrontApp{PID: 42, BundleID: "com.example.cursor", Name: "Cursor"}
	d.fuseEnterTarget()
	d.target = macos.FrontApp{PID: 43, BundleID: "com.example.editor", Name: "Editor"}
	d.fuseEnterTarget()
	fuseAddWin(d.app, d.h, 9, 44, "Alma", fuseWinC)
	d.fuseEnterTarget()
	f := d.fuse
	if !slices.Equal(fuseIDs(f), []uint32{7, 8, 9}) {
		t.Fatalf("融合里是 %v", fuseIDs(f))
	}
	f.slots[0].group = "通讯"
	f.fuseGroupSlots()
	if n > 1 {
		p := fuseSplitOf(slices.Clone(f.slots[:n])...)
		p.shares = shares
		d.fusePlaceSplit(f, p, f.slots[last], nil)
	} else {
		d.fuseSwitch(f.slots[last])
	}
	fuseTicks(d.app, fuseSettleTicks)
	if f.cur != f.slots[last] {
		t.Fatalf("当前应是第 %d 扇", last)
	}
	d.focus(f.cur.ID)
	return d, f
}

// 单独一扇从融合里收走：「主窗口」变成「回融合」，回到原来那一格、原来的分类，成为当前窗口；半屏、「放到融合外」仍离开融合。
func TestMiniBackToFusion(t *testing.T) {
	d, f := miniFusedDesk(t, 0, nil, 0)
	origin := f.slots[0].Origin
	d.open(7)
	if !d.miniSeated(d.mini) || d.miniAction() != "小窗回到融合" {
		t.Fatalf("应回得去：%q", d.miniAction())
	}
	fuseTicks(d.app, fuseSettleTicks)
	d.miniToggle()
	if d.mini != nil || !slices.Equal(fuseIDs(f), []uint32{7, 8, 9}) || f.cur.ID != 7 || f.cur.group != "通讯" || f.cur.Origin != origin || d.win(7) != f.stage || d.h.order[0] != 7 || d.live() != nil {
		t.Fatalf("应回到融合第一格：%v 当前 %d 分类 %q 原位 %+v 窗口 %+v", fuseIDs(f), f.cur.ID, f.cur.group, f.cur.Origin, d.win(7))
	}
	if got := fuseListed(t); len(got) != 3 || !slices.Contains(got, 7) {
		t.Errorf("恢复清单 = %v", got)
	}
	fuseTicks(d.app, fuseSettleTicks)
	if f.cur.ID != 7 || d.win(7) != f.stage {
		t.Errorf("过几拍还应在舞台上：%+v", d.win(7))
	}

	for _, to := range []miniTo{miniMain, miniLeft} {
		d.open(7)
		d.miniGo(to)
		if d.mini != nil || f.has(7) || d.fuse != f || to == miniMain && d.win(7) != origin || to == miniLeft && d.win(7).W != 756 {
			t.Errorf("%s 应离开融合：%v %+v", miniName(to), fuseIDs(f), d.win(7))
		}
		d.target = macos.FrontApp{PID: 42, BundleID: "com.example.cursor", Name: "Cursor"}
		d.fuseEnterTarget()
	}
}

// 用户切到真窗口（⌘Tab）也是回融合；应用没答复时小窗留着，再点一次就成。
func TestMiniBackToFusionBusy(t *testing.T) {
	d, f := miniFusedDesk(t, 0, nil, 0)
	m := d.open(7)
	d.h.wins[7].busy = 2
	d.miniGo(miniFuse)
	if d.mini != m || m.busy || f.has(7) || !strings.Contains(d.hudText, "没有响应") {
		t.Fatalf("应留着小窗：%q %v", d.hudText, fuseIDs(f))
	}
	d.focus(8)
	d.ticks(3)
	d.focus(7)
	d.ticks(3)
	if d.mini != nil || f.cur.ID != 7 || d.win(7) != f.stage {
		t.Errorf("切到真窗口应回融合：%v %+v", fuseIDs(f), d.win(7))
	}
}

// 横排里收走一扇：回来时按原来的左右位置和比例拼回去，它在前。横排当时收着、中间换过当前窗口，都一样。
func TestMiniBackToSplit(t *testing.T) {
	for name, between := range map[string]func(d *miniDesk, f *fusion){
		"没动过":     func(*miniDesk, *fusion) {},
		"换到了别的窗口": func(d *miniDesk, f *fusion) { d.fuseSwitch(f.slotOf(9)) },
	} {
		for _, id := range []uint32{7, 8} {
			d, f := miniFusedDesk(t, 2, []float64{.62, .38}, 0)
			d.open(id)
			fuseTicks(d.app, fuseSettleTicks)
			if f.split != nil || len(f.pages) != 0 {
				t.Fatal("收走一扇横排应散掉")
			}
			between(d, f)
			fuseTicks(d.app, fuseSettleTicks)
			d.miniGo(miniFuse)
			fuseTicks(d.app, fuseSettleTicks)
			if f.split == nil || !slices.Equal(fuseSplitIDs(f.split), []uint32{7, 8}) || math.Abs(f.split.ratio()-.62) > .01 || f.cur.ID != id || d.mini != nil || len(f.pages) != 0 {
				t.Fatalf("%s，收走 %d：横排 %v 当前 %d 顺序 %v", name, id, f.split, f.cur.ID, fuseIDs(f))
			}
			if w := d.win(7).W / (d.win(7).W + d.win(8).W); math.Abs(w-.62) > .01 {
				t.Errorf("%s，收走 %d：左边占 %.2f", name, id, w)
			}
		}
	}
}

// 三扇横排收走中间一扇：剩下两扇接着横排，回来时三扇照原样。
func TestMiniBackToThree(t *testing.T) {
	d, f := miniFusedDesk(t, 3, []float64{.5, .3, .2}, 1)
	d.open(8)
	fuseTicks(d.app, fuseSettleTicks)
	if f.split.count() != 2 {
		t.Fatalf("剩下两扇应还横排着：%v", f.split)
	}
	d.miniGo(miniFuse)
	fuseTicks(d.app, fuseSettleTicks)
	if f.split.count() != 3 || !slices.Equal(fuseSplitIDs(f.split), []uint32{7, 8, 9}) || math.Abs(f.split.shares[0]-.5) > .01 || f.cur.ID != 8 {
		t.Fatalf("三扇应照原样：%v 当前 %d", f.split, f.cur.ID)
	}
}

// 同伴走了、去了别的横排：只回自己那一格，不动别人。
func TestMiniBackAlone(t *testing.T) {
	for name, between := range map[string]func(d *miniDesk, f *fusion){
		"同伴移出了融合": func(d *miniDesk, f *fusion) { d.fuseDetachByUser(f.slotOf(8)) },
		"同伴去了别的横排": func(d *miniDesk, f *fusion) {
			d.fusePlaceSplit(f, fuseSplitOf(f.slotOf(8), f.slotOf(9)), f.slotOf(9), nil)
		},
	} {
		d, f := miniFusedDesk(t, 2, []float64{.5, .5}, 0)
		d.open(7)
		fuseTicks(d.app, fuseSettleTicks)
		between(d, f)
		fuseTicks(d.app, fuseSettleTicks)
		d.miniGo(miniFuse)
		fuseTicks(d.app, fuseSettleTicks)
		if !f.has(7) || f.cur.ID != 7 || f.pageOf(f.cur) != nil || d.win(7) != f.stage {
			t.Errorf("%s：应单独回去：%v 横排 %v 窗口 %+v", name, fuseIDs(f), f.split, d.win(7))
		}
		if name == "同伴去了别的横排" && len(f.pages) != 1 {
			t.Errorf("同伴的横排应收成一页，不散：%v", f.pages)
		}
	}
}

// 点 ✕：窗口回融合，不抢前台、不换当前窗口，能撤销。横排正在眼前时当场拼回去，当前窗口不变；不在眼前时收成一页，点那一格再摆开。
func TestMiniDismissToFusion(t *testing.T) {
	d, f := miniFusedDesk(t, 0, nil, 0)
	d.open(7)
	fuseTicks(d.app, fuseSettleTicks)
	cur := f.cur
	d.miniDismiss(d.mini)
	fuseTicks(d.app, fuseSettleTicks)
	if !slices.Equal(fuseIDs(f), []uint32{7, 8, 9}) || f.cur != cur || d.h.order[0] == 7 || d.win(7) != f.stage || !strings.Contains(d.hudText, "回到融合") {
		t.Fatalf("应悄悄回到第一格：%v 当前 %d 窗口 %+v %q", fuseIDs(f), f.cur.ID, d.win(7), d.hudText)
	}
	d.hudUndo()
	if d.mini == nil || d.mini.dock.ID != 7 || f.has(7) {
		t.Error("撤销应再收成小窗")
	}

	for name, want := range map[string]uint32{"同伴正在用": 8, "换到了别的窗口": 9, "前台是别的应用": 8} {
		d, f = miniFusedDesk(t, 2, []float64{.62, .38}, 0)
		d.open(7)
		d.focus(want)
		away := name != "同伴正在用"
		switch name {
		case "换到了别的窗口":
			d.fuseSwitch(f.slotOf(9))
		case "前台是别的应用":
			d.front.front = macos.FrontApp{PID: 77, BundleID: "com.example.other", Name: "Other"}
		}
		fuseTicks(d.app, fuseSettleTicks)
		d.miniDismiss(d.mini)
		fuseTicks(d.app, fuseSettleTicks)
		p := f.split
		if away {
			if p != nil || len(f.pages) != 1 {
				t.Fatalf("%s：横排应收成一页：%v %v", name, p, f.pages)
			}
			p = f.pages[0]
		}
		if p == nil || !slices.Equal(fuseSplitIDs(p), []uint32{7, 8}) || math.Abs(p.ratio()-.62) > .01 || f.cur.ID != want {
			t.Fatalf("%s：横排 %v 当前 %d", name, p, f.cur.ID)
		}
	}
}

// 换一个窗口：前一扇先回融合；换的正好是横排的同伴，回来时还能拼上。
func TestMiniSwitchFromSplit(t *testing.T) {
	d, f := miniFusedDesk(t, 2, []float64{.62, .38}, 0)
	d.open(7)
	fuseTicks(d.app, fuseSettleTicks)
	d.open(8)
	fuseTicks(d.app, fuseSettleTicks)
	if !slices.Equal(fuseIDs(f), []uint32{7, 9}) || d.win(7) != f.stage {
		t.Fatalf("前一扇应回融合：%v %+v", fuseIDs(f), d.win(7))
	}
	d.miniGo(miniFuse)
	fuseTicks(d.app, fuseSettleTicks)
	if f.split == nil || !slices.Equal(fuseSplitIDs(f.split), []uint32{7, 8}) || math.Abs(f.split.ratio()-.62) > .01 || f.cur.ID != 8 {
		t.Fatalf("应拼回原来的横排：%v", f.split)
	}
}

// 融合放满了、退出过：回不去，照旧回进融合前的位置。
func TestMiniNoSeatLeft(t *testing.T) {
	d, f := miniFusedDesk(t, 0, nil, 0)
	origin := f.slots[0].Origin
	d.open(7)
	for i := len(f.slots); i < fuseMaxSlots; i++ {
		fuseAddWin(d.app, d.h, uint32(20+i), int32(120+i), "App"+itoa(i), fuseWinC)
		d.fuseEnterTarget()
	}
	if d.miniSeated(d.mini) || d.miniAction() != "小窗回主窗口" {
		t.Fatal("放满了就回不去")
	}
	d.miniGo(miniFuse)
	if d.mini != nil || d.win(7) != origin || f.has(7) {
		t.Errorf("应回原位：%+v", d.win(7))
	}
}
