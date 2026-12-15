package main

import (
	"slices"
	"testing"

	"github.com/toskr/native/internal/macos"
)

func TestFuseFrameLostAfterShot(t *testing.T) {
	a, _, h, _ := fuseTestApp(t)
	a.fuseEnterTarget()
	fuseAddWin(a, h, 8, 43, "Ghostty", fuseWinB)
	a.fuseEnterTarget()
	f := a.fuse
	f.frameID, f.matID = 900, 901
	h.add(macos.Win{ID: 900, PID: 1})
	h.add(macos.Win{ID: 901, PID: 1})
	fuseTicks(a, fuseSettleTicks)
	a.fuseShotHide()
	a.fuseShotShow()
	fuseTicks(a, 10)

	// 截图结束一秒后两扇 Toskr 窗口才消失，真实应用都还在。
	delete(h.wins, 900)
	delete(h.wins, 901)
	h.wins[7].win.Frame.X += 90
	fuseTicks(a, fuseLostTicks-1)
	if !f.parked || f.frameID != 900 || h.wins[7].win.Frame == f.stage {
		t.Fatal("切换桌面的过渡期应等候")
	}
	fuseTicks(a, fuseSettleTicks)
	if a.fuse != f || f.parked || f.curID.Load() != 8 || f.frameID == 900 || f.matID == 901 ||
		h.wins[7].win.Frame != f.stage || !slices.Equal(fuseListed(t), []uint32{7, 8}) {
		t.Fatalf("外框丢失后没有接回原组合，park=%d 当前=%d 外框=%d 底板=%d", f.park, f.curID.Load(), f.frameID, f.matID)
	}
	a.fuseExit("测试")
	if h.wins[7].win.Frame != fuseTestOrigin || h.wins[8].win.Frame != fuseWinB {
		t.Fatal("补回外框不能覆盖原位清单")
	}
}

func TestFuseFrameLossWaitsForMember(t *testing.T) {
	a, _, h, _ := fuseTestApp(t)
	a.fuseEnterTarget()
	f, w := a.fuse, h.wins[7]
	f.frameID = 900
	wait := func(reason string) {
		t.Helper()
		fuseTicks(a, 12)
		if a.fuse != f || f.frameID != 900 || !f.parked || f.curID.Load() != 0 {
			t.Fatalf("%s时不应重建外框", reason)
		}
	}
	w.otherSpace = true
	wait("真实成员在其他桌面")
	w.otherSpace = false
	w.win.PID = 99
	wait("窗口号已被复用")
	w.win.PID = 42
	w.win.Frame = fuseRectOf(fuseTestScreen)
	wait("成员全屏")
	w.win.Frame = f.stage
	fuseMouseDown = func() bool { return true }
	wait("拖动中")
	fuseMouseDown = func() bool { return false }
	a.shot = &shotSession{}
	wait("截图中")
	a.shot = nil
	h.add(macos.Win{ID: 900, PID: 1})
	h.wins[900].otherSpace = true
	wait("原外框仍在其他桌面")
	h.wins[900].otherSpace = false
	a.fuseTick()
	if f.parked || f.frameID != 900 {
		t.Fatal("原桌面回来应继续使用原外框")
	}
}

func TestFuseFrameRecoveryKeepsSplit(t *testing.T) {
	a, h := splitTestApp(t)
	f := a.fuse
	a.fuseStartSplit(f, f.slots[0], f.slots[1])
	fuseTicks(a, fuseSettleTicks)
	pair, before := f.split, f.split.frames
	f.frameID = 900
	h.add(macos.Win{ID: 900, PID: 99}) // 旧外框号已分配给另一进程
	fuseTicks(a, fuseSettleTicks)
	if f.frameID == 900 || f.parked || f.split != pair || h.wins[7].win.Frame != before[0] || h.wins[8].win.Frame != before[1] {
		t.Fatal("外框号被复用后应补建外框并保留并排布局")
	}
}
