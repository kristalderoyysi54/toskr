package main

import (
	"slices"
	"strings"
	"testing"

	"github.com/egoist/mygo"
	"github.com/egoist/mygo/ui"
	"github.com/toskr/native/internal/macos"
)

func splitTestApp(t *testing.T) (*app, *fakeFuseHost) {
	t.Helper()
	a, _, h, _ := fuseTestApp(t)
	a.fuseEnterTarget()
	fuseAddWin(a, h, 8, 43, "Claude", fuseWinB)
	a.fuseEnterTarget()
	fuseTicks(a, fuseSettleTicks)
	return a, h
}

func TestFuseSplitOverview(t *testing.T) {
	a, h := splitTestApp(t)
	f := a.fuse
	l, r := f.slots[0], f.slots[1]
	tt := ui.NewTester(a.fuseFrameView, 1080, 675)
	settled(tt, false)
	click := func(label string) {
		t.Helper()
		if err := tt.Click(label); err != nil {
			t.Fatal(err, label, tt.Texts())
		}
		settled(tt, false)
	}
	click("窗口总览")
	click("横排")
	click("Cursor · 空闲 · ⌘1")
	if !slices.Equal(f.overview.picks, []*fuseSlot{l}) || f.split != nil || h.wins[l.ID].win.Frame != f.stage {
		t.Fatal("点选不应挪动窗口")
	}
	tt.Key(0, ui.KeyEscape)
	settled(tt, false)
	if f.overview == nil || f.overview.selecting || f.overview.picks != nil {
		t.Fatal("Esc 应先取消选窗")
	}
	click("横排")
	click("Cursor · 空闲 · ⌘1")
	click("Cursor · 空闲 · ⌘1")
	if len(f.overview.picks) != 0 {
		t.Fatal("再点一次应取消已选的窗口")
	}
	click("Cursor · 空闲 · ⌘1")
	click("Claude · 空闲 · ⌘2")
	fuseTicks(a, 4)
	if f.split != nil || len(f.overview.picks) != 2 {
		t.Fatal("选够两扇也要点「横排 2 个」才摆")
	}
	click("横排 2 个")
	fuseTicks(a, 10)
	if f.overview != nil || f.split == nil || f.cur != l || f.matAnchor() != r.ID || f.mark.Load() != nil || len(*f.others.Load()) != 0 {
		t.Fatal("左右窗口应同时位于底板之上")
	}
	first := f.split.frames
	if first[0].X != f.stage.X || first[0].X+first[0].W+6 != first[1].X || first[1].X+first[1].W != f.stage.X+f.stage.W {
		t.Fatal("双窗未铺满", first)
	}
	_ = h.Raise(r.ID)
	fuseTicks(a, 8)
	if f.cur != r || f.matAnchor() != l.ID || h.wins[r.ID].win.Frame != first[1] {
		t.Fatal("点右窗应切换当前应用并保留并排")
	}
	a.fuseNumber(0)
	fuseTicks(a, 8)
	if f.cur != l || f.split == nil || f.cover || h.wins[l.ID].win.Frame != first[0] {
		t.Fatal("数字键切换不能破坏并排")
	}
	click("窗口总览")
	click("结束横排")
	fuseTicks(a, 8)
	if f.overview != nil || f.split != nil || f.cur != l || h.wins[l.ID].win.Frame != f.stage || h.wins[r.ID].win.Frame != f.stage {
		t.Fatal("结束并排未恢复当前应用")
	}
	a.fuseStartSplit(f, l, r)
	a.fuseExit("测试")
	if h.wins[l.ID].win.Frame != fuseTestOrigin || h.wins[r.ID].win.Frame != fuseWinB {
		t.Fatal("退出融合必须恢复加入前的尺寸")
	}
}

func TestFuseSplitResize(t *testing.T) {
	a, h := splitTestApp(t)
	f := a.fuse
	l, r := f.slots[0], f.slots[1]
	h.wins[r.ID].minW = 760
	a.fuseStartSplit(f, l, r)
	fuseTicks(a, 8)
	if f.split == nil || f.split.frames[1].W != 760 || f.split.frames[0].W != f.stage.W-766 {
		t.Fatal("右窗最小宽度应该由左窗让出")
	}
	resize := func(delta int) {
		want := f.frame
		want.X += delta
		want.Width -= delta
		f.resize = &fuseResize{edge: "w", start: f.frame, want: want, up: true}
		a.fuseResizeApply(f, f.resize)
		fuseTicks(a, 6)
	}
	old := f.frame
	resize(100)
	if f.resize != nil || f.frame.Width != old.Width-100 || f.frame.X != old.X+100 || f.mark.Load() != nil {
		t.Fatal("拖动左边应固定右侧", f.frame)
	}
	before, frames := f.frame, f.split.frames
	h.wins[l.ID].minW = 490
	resize(150)
	if f.frame != before || !slices.Equal(f.split.frames, frames) || h.wins[l.ID].win.Frame != frames[0] || h.wins[r.ID].win.Frame != frames[1] {
		t.Fatal("放不下时必须回滚", f.frame, f.split.frames)
	}
	stack := h.Stack()
	idx := map[uint32]int{}
	for i, w := range stack {
		idx[w.ID] = i
		stack[i].Frame.W /= 4
		stack[i].Frame.H /= 4
	}
	beforeCalls := len(h.calls)
	for range 8 {
		a.fuseSplitTick(stack, idx)
	}
	if len(h.calls) != beforeCalls || f.split == nil {
		t.Fatal("桌面过渡中的缩略图尺寸不应触发重新摆放")
	}
	h.wins[l.ID].win.Frame.X += 30
	fuseTicks(a, fuseStillTicks+2)
	if h.wins[l.ID].win.Frame != frames[0] || f.frame != before {
		t.Fatal("内部拖动不能让外框缩成半窗")
	}
	h.wins[l.ID].otherSpace = true
	fuseTicks(a, 4)
	if f.split != nil || f.cur != r || h.wins[r.ID].win.Frame != f.stage || h.wins[l.ID].win.Frame != frames[0] {
		t.Fatal("离开桌面时只复位剩下的窗口")
	}
}

func TestFuseSplitFailure(t *testing.T) {
	for _, reason := range []string{"窗口太宽", "窗口繁忙", "全屏", "换了进程", "其他桌面"} {
		t.Run(reason, func(t *testing.T) {
			a, h := splitTestApp(t)
			f := a.fuse
			l, r := f.slots[0], f.slots[1]
			w := h.wins[r.ID]
			switch reason {
			case "窗口太宽":
				h.wins[l.ID].minW, w.minW = 800, 780
			case "窗口繁忙":
				w.busy = 2 // 没答复一次会等一下再请，再请也没答复才算失败
			case "全屏":
				w.win.Frame = fuseRectOf(fuseTestScreen)
			case "换了进程":
				w.win.PID++
			case "其他桌面":
				w.otherSpace = true
			}
			before := w.win.Frame
			a.fuseToggleOverview(f)
			a.fuseStartSplit(f, l, r)
			if f.overview == nil || f.split != nil || f.cur != r || h.wins[l.ID].win.Frame != f.stage || w.win.Frame != before {
				t.Fatal("并排失败应保留原布局", h.wins[l.ID].win.Frame, w.win.Frame)
			}
		})
	}
}

func TestFuseSplitOtherWindow(t *testing.T) {
	a, h := splitTestApp(t)
	f := a.fuse
	l, r := f.slots[0], f.slots[1]
	a.fuseStartSplit(f, l, r)
	fuseAddWin(a, h, 9, 44, "Alma", macos.Rect{X: 50, Y: 100, W: 680, H: 600})
	a.fuseEnterTarget()
	fuseTicks(a, 8)
	third := f.cur
	if f.split != nil || third.ID != 9 || h.wins[r.ID].win.Frame != f.stage {
		t.Fatal("加入第三个窗口应结束并排")
	}
	a.fuseStartSplit(f, l, r)
	fuseTicks(a, 8)
	beforeCalls := len(h.calls)
	a.fuseSwitch(third)
	for _, c := range h.calls[beforeCalls:] {
		if c == "set" {
			t.Fatal("切到第三个窗口不应同步调整其他窗口")
		}
	}
	fuseTicks(a, 8)
	if f.split != nil || f.cur != third || h.wins[l.ID].win.Frame != f.stage {
		t.Fatal("切到第三个成员应结束并排")
	}
	a.fuseStartSplit(f, r, l)
	a.fuseDetach(r, "用户分离", true)
	fuseTicks(a, 8)
	if f.split != nil || f.cur != l || h.wins[l.ID].win.Frame != f.stage || h.wins[r.ID].win.Frame != r.Origin {
		t.Fatal("分离一侧后应恢复另一侧")
	}
}

// 并排时拖着其中一个窗口、光标出了外框再松手：回到单窗，留在外框里的那个成为当前窗口；拖出去的仍是融合成员，放回舞台
// （用户 2026-12-15）。只看光标：窗口边露出外框、光标还在框里不算拖出去（用户 2026-12-16）。没出外框：照旧按并排归位。
func TestFuseSplitDragOut(t *testing.T) {
	a, h := splitTestApp(t)
	f := a.fuse
	l, r := f.slots[0], f.slots[1]
	a.fuseStartSplit(f, l, r)
	fuseTicks(a, 8)
	if f.split == nil {
		t.Fatal("准备：应进入并排")
	}
	down, pt := true, mygo.Point{}
	fuseMouseDown = func() bool { return down }
	fuseCursor = func() mygo.Point { return pt }
	grab := func(to macos.Rect) mygo.Point { return mygo.Point{X: int(to.X + to.W/2), Y: int(to.Y + 12)} } // 标题栏中间
	drag := func(to macos.Rect, at mygo.Point) {
		down, pt = true, at
		h.wins[r.ID].win.Frame = to
		fuseTicks(a, 2)
	}
	release := func() {
		down = false
		fuseTicks(a, fuseStillTicks+4)
	}
	inside := f.split.frames[1]
	inside.X -= 40
	drag(inside, grab(inside))
	release()
	if f.split == nil || h.wins[r.ID].win.Frame != f.split.frames[1] {
		t.Fatalf("没拖出外框应按并排归位：%+v", h.wins[r.ID].win.Frame)
	}
	edge := f.split.frames[1]
	edge.X = float64(f.frame.X+f.frame.Width) - edge.W/2 - 40 // 窗口右半边露出外框，光标（标题栏中间）还在框里
	drag(edge, grab(edge))
	if f.split.out || !f.split.live || f.split.dragged != r {
		t.Fatalf("窗口边露出去、光标在框里：不提示结束并排 out=%v live=%v", f.split.out, f.split.live)
	}
	release()
	if f.split == nil || h.wins[r.ID].win.Frame != f.split.frames[1] {
		t.Fatal("光标没出外框，松手应按并排归位")
	}
	out := f.split.frames[1]
	out.X = float64(f.frame.X+f.frame.Width) - out.W/2 + 20 // 标题栏中间出了外框
	// 不是用户拖的（没按过鼠标）：应用或系统挪出去的，照旧归位
	down, pt = false, grab(out)
	h.wins[r.ID].win.Frame = out
	fuseTicks(a, fuseStillTicks+4)
	if f.split == nil || h.wins[r.ID].win.Frame != f.split.frames[1] {
		t.Fatalf("没按鼠标挪出去的应按并排归位：split=%v %+v", f.split != nil, h.wins[r.ID].win.Frame)
	}
	// 按着鼠标但光标不在这扇上（点 Dock、台前调度）：不算拖它，光标在框外也不提示
	drag(out, mygo.Point{X: f.frame.X - 300, Y: f.frame.Y + 10})
	if f.split.out || f.split.dragged != nil {
		t.Fatal("光标不在窗口上时窗口被挪，不算用户拖的")
	}
	release()
	a.hudText = ""
	drag(out, grab(out)) // 拖着、光标出了外框：外框提示「松开结束并排」
	if !f.split.out {
		t.Fatal("拖着光标出外框时应提示")
	}
	if !strings.Contains(a.hudText, "松开结束横排") {
		t.Fatalf("应用气泡说松开结束横排：%q", a.hudText)
	}
	tt := ui.NewTester(tourView(a), 1080, 675)
	settled(tt, false)
	if !tt.HasText("松开结束横排") {
		t.Fatal("舞台上应提示留下的那扇铺满、松开结束横排", tt.Texts())
	}
	tourShot(t, tt, "fuse-split-out")
	a.hudText = ""
	release()
	if f.split != nil {
		t.Fatal("拖出外框应结束并排")
	}
	if f.cur != l || len(f.slots) != 2 {
		t.Fatalf("留在外框里的应成为当前窗口，两个都还在融合里：cur=%d 共 %d", f.cur.ID, len(f.slots))
	}
	if h.wins[r.ID].win.Frame != f.stage || !strings.Contains(a.hudText, "结束横排") {
		t.Fatalf("拖出去的放回舞台并提示：%+v 气泡 %q", h.wins[r.ID].win.Frame, a.hudText)
	}
}
