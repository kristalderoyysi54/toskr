package main

import (
	"slices"
	"testing"

	"github.com/toskr/native/internal/macos"
)

// 侧脊跟着外框排前后（用户 2026-12-16：前台是别的软件时侧脊盖到了它的窗口上面）：别的应用的窗口压到外框边上、
// 外框退回普通层时，侧脊也退回普通层；点回停靠的应用、外框回到高一层，侧脊回到置顶。展开成面板时置顶。
// 退回普通层的侧脊自己也压在外框边上，不能把它算成压边窗口，否则外框再也回不到高一层。
func TestFuseSpineFollowsFrame(t *testing.T) {
	a, _, h, _ := fuseTestApp(t)
	oNum, oLevel := fuseSpineNum, fuseSpineLevel
	t.Cleanup(func() { fuseSpineNum, fuseSpineLevel = oNum, oLevel })
	var lows []bool
	fuseSpineNum = func(*app) uint32 { return 10 }
	fuseSpineLevel = func(_ *app, _ *fusion, low bool) { lows = append(lows, low) }
	a.fuseEnterTarget()
	f := a.fuse
	fuseTicks(a, 3)
	if slices.Contains(lows, true) {
		t.Fatal("平时外框高一层，侧脊置顶", lows)
	}
	lows = nil
	// 退回普通层的侧脊（普通层、压在外框右边）
	h.wins[10] = &fakeWin{win: macos.Win{ID: 10, PID: 1, Frame: macos.Rect{X: f.stage.X + f.stage.W - 10, Y: f.stage.Y, W: 60, H: 300}}}
	// 另一个应用到了前面，窗口压在外框的边上
	h.wins[9] = &fakeWin{win: macos.Win{ID: 9, PID: 99, Frame: macos.Rect{X: f.stage.X - 30, Y: f.stage.Y + 100, W: 500, H: 400}}}
	h.order = []uint32{9, 10, 7}
	a.fuseTick()
	if f.z != fuseZAbove || !slices.Equal(lows, []bool{true}) {
		t.Fatal("外框退回普通层时侧脊也该退", f.z, lows)
	}
	a.fuseSetOpen(true)
	if !slices.Equal(lows, []bool{true, false}) {
		t.Fatal("展开成面板时置顶", lows)
	}
	a.fuseSetOpen(false)
	if !slices.Equal(lows, []bool{true, false, true}) {
		t.Fatal("收回后跟着外框留在普通层", lows)
	}
	// 用户点回停靠的应用：那扇窗口到了后面；侧脊还在普通层、压着外框的边，但不算
	h.order = []uint32{10, 7, 9}
	a.fuseTick()
	if f.z != fuseZLift || !slices.Equal(lows, []bool{true, false, true, false}) {
		t.Fatal("外框回到高一层，侧脊回到置顶", f.z, lows)
	}
}
