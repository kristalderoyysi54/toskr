package main

import (
	"github.com/egoist/mygo/ui"
	"math"
	"slices"
	"testing"
	"time"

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

// 实机 2026-12-16：台前调度开着时系统把外框窗口往右推了 16 点，舞台和侧脊还按原来的位置摆——舞台左边露出一条缝，
// 侧脊右边多出一截外框。外框窗口被挪了（大小没变）就整体跟过去：舞台、并排的几扇一起挪，不往回推外框。
func TestFuseFrameNudged(t *testing.T) {
	a, h := splitTestApp(t)
	f := a.fuse
	l, r := f.slots[0], f.slots[1]
	a.fusePlaceSplit(f, fuseSplitOf(l, r), l, nil)
	fuseTicks(a, fuseSettleTicks)
	if f.split == nil {
		t.Fatal("没摆成并排")
	}
	f.frameID = 900
	h.add(macos.Win{ID: 900, PID: int32(a.sys.SelfPID()), Frame: fuseRectOf(f.frame)})
	fuseTicks(a, fuseSettleTicks)
	before, stage := f.frame, f.stage
	if f.frame != before {
		t.Fatal("外框没被挪时不应动")
	}

	h.wins[900].win.Frame.W += 40 // 大小变了：自己改外框大小的途中，不算被挪
	fuseTicks(a, fuseSettleTicks)
	if f.frame != before {
		t.Fatalf("外框大小对不上时不应跟：%v → %v", before, f.frame)
	}
	h.wins[900].win.Frame.W -= 40

	h.wins[900].win.Frame.X += 16
	fuseTicks(a, 1)
	if f.frame != before {
		t.Fatal("只差一拍时先等等（可能是自己刚挪外框、窗口服务器还没跟上）")
	}
	fuseTicks(a, fuseSettleTicks)
	if f.frame.X != before.X+16 || f.frame.Y != before.Y || f.frame.Width != before.Width || f.stage.X != stage.X+16 {
		t.Fatalf("外框被系统挪了应整体跟过去：外框 %v → %v 舞台 %v → %v", before, f.frame, stage, f.stage)
	}
	lf, rf := h.wins[l.ID].win.Frame, h.wins[r.ID].win.Frame
	if f.split == nil || math.Abs(lf.X-f.stage.X) > 1 || math.Abs(rf.X+rf.W-(f.stage.X+f.stage.W)) > 1 {
		t.Fatalf("并排的几扇应跟着舞台挪：舞台 %v 左 %v 右 %v 并排=%v", f.stage, lf, rf, f.split)
	}
	if h.wins[900].win.Frame.X != float64(before.X+16) {
		t.Fatal("不应把外框往回推")
	}
}

// 只有一扇（没并排）时外框被系统挪了：当前窗口平移到新舞台。应用晚一两拍才挪到也不算「应用自己挪的」——
// 外框不淡出、不按窗口旧位置合拢回去（那样系统会再推，来回抢）。
func TestFuseFrameNudgedSolo(t *testing.T) {
	a, _, h, _ := fuseTestApp(t)
	a.fuseEnterTarget()
	f := a.fuse
	fuseTicks(a, fuseSettleTicks)
	f.frameID = 900
	h.add(macos.Win{ID: 900, PID: int32(a.sys.SelfPID()), Frame: fuseRectOf(f.frame)})
	fuseTicks(a, fuseSettleTicks)
	before, stage, w := f.frame, f.stage, h.wins[7]
	if w.win.Frame != stage {
		t.Fatalf("当前窗口应在舞台上：%v %v", w.win.Frame, stage)
	}
	h.wins[900].win.Frame.X += 16
	fuseTicks(a, 2)
	if f.frame.X != before.X+16 || f.stage.X != stage.X+16 {
		t.Fatalf("外框被挪了应跟过去：%v → %v", before, f.frame)
	}
	w.win.Frame = stage // 应用还没照办：窗口仍在旧舞台
	fuseTicks(a, 2)
	w.win.Frame = f.stage // 晚两拍才挪到
	fuseTicks(a, fuseSettleTicks)
	if f.adrift || f.frame.X != before.X+16 || f.stage.X != stage.X+16 || w.win.Frame != f.stage {
		t.Fatalf("窗口晚到不应让外框淡出或合拢回去：淡出=%v 外框 %v 舞台 %v 窗口 %v", f.adrift, f.frame, f.stage, w.win.Frame)
	}
	if h.wins[900].win.Frame.X != float64(before.X+16) {
		t.Fatal("不应把外框往回推")
	}
}

// 用户 2026-12-16：拖笔记去暂存时舞台里剩下那扇的替身铺满舞台，截图按宽铺满被放大一倍。改为按高度对齐、不放大，
// 多出来的右边补色；变窄时照旧从左上角裁。
func TestFuseShotRects(t *testing.T) {
	half := ui.Rect{X: 44, Y: 7, W: 698, H: 952}
	full := ui.Rect{X: 44, Y: 7, W: 1402, H: 952}
	img, pad := fuseShotRects(1396, 1904, full) // 半宽那扇的 @2x 截图铺到整个舞台
	if img.W != 698 || img.H != 952 || img.X != 44 || pad.X != 44+698-1 || pad.W != 1402-698+1 {
		t.Fatalf("变宽不应放大：图 %v 补色 %v", img, pad)
	}
	img, pad = fuseShotRects(2804, 1904, half) // 整宽的截图放进半宽：从左上角裁，不补色
	if img.W != 1402 || img.H != 952 || pad.W != 0 {
		t.Fatalf("变窄应裁右边：图 %v 补色 %v", img, pad)
	}
}

// 用户 2026-12-16 选项 1：外框被台前调度推开时记下左侧条外的起点；下次进融合、这块屏上还有左侧条，直接摆到条外
// （右缘不动、宽度收窄），不再先摆好、被推开、再整体跟过去。没有左侧条时照旧居中。
func TestFuseShelfInset(t *testing.T) {
	a, _, h, _ := fuseTestApp(t)
	h.add(macos.Win{ID: 30, PID: 77, Frame: macos.Rect{X: 300, Y: 200, W: 800, H: 600}})
	h.wins[30].shelf = &macos.Rect{X: 8, Y: 300, W: 120, H: 90} // 别的应用收在左侧条里
	a.fuseEnterTarget()
	f := a.fuse
	fuseTicks(a, fuseSettleTicks)
	before := f.frame
	f.frameID = 900
	h.add(macos.Win{ID: 900, PID: int32(a.sys.SelfPID()), Frame: fuseRectOf(f.frame)})
	fuseTicks(a, fuseSettleTicks)
	h.wins[900].win.Frame.X += 16
	fuseTicks(a, 2)
	want := before.X + 16 - fuseTestWork.X
	if got := a.store.Settings().FuseShelfInset; got != want {
		t.Fatalf("被推开后应记下左侧条外的起点 %d，记的是 %d", want, got)
	}
	a.fuseExit("测试")
	fuseTicks(a, fuseSettleTicks)
	a.fuseEnterTarget()
	fuseTicks(a, fuseSettleTicks)
	f = a.fuse
	if f.frame.X != fuseTestWork.X+want || f.frame.X+f.frame.Width != before.X+before.Width {
		t.Fatalf("再进融合应直接摆在左侧条外、右缘不动：%v（上次 %v）", f.frame, before)
	}
	if h.wins[7].win.Frame != f.stage {
		t.Fatal("窗口应摆在让开之后的舞台上", h.wins[7].win.Frame, f.stage)
	}
	// 已经让到记下的位置还被推：不往大里记（否则每次进融合都更窄）
	f.frameID = 900
	h.wins[900].win.Frame = fuseRectOf(f.frame)
	fuseTicks(a, fuseSettleTicks)
	h.wins[900].win.Frame.X += 10
	fuseTicks(a, 2)
	if got := a.store.Settings().FuseShelfInset; got != want {
		t.Fatalf("从记下的位置再被推不该改记的值：%d → %d", want, got)
	}
	a.fuseExit("测试")
	fuseTicks(a, fuseSettleTicks)
	h.wins[30].shelf = nil // 左侧条没了（台前调度关了 / 这块屏上没有收着的）
	a.fuseEnterTarget()
	fuseTicks(a, fuseSettleTicks)
	if a.fuse.frame != before {
		t.Fatalf("没有左侧条时照旧居中：%v，应为 %v", a.fuse.frame, before)
	}
}

// 用户 2026-12-24：切桌面时融合被带到屏幕外。动画途中窗口服务器报的位置一路在变，外框和台上的窗口一起偏开同样多；
// 用手指滑到一半还会停住。这期间什么都不跟、不淡出，切回来停稳后一切照旧。
func TestFuseDesktopSlide(t *testing.T) {
	for _, split := range []bool{false, true} {
		a, _, h, now := fuseTestApp(t)
		a.fuseEnterTarget()
		fuseAddWin(a, h, 8, 43, "Claude", fuseWinB)
		a.fuseEnterTarget()
		f := a.fuse
		fuseTicks(a, fuseSettleTicks)
		if split {
			a.fusePlaceSplit(f, fuseSplitOf(f.slots[0], f.slots[1]), f.slots[0], nil)
			fuseTicks(a, fuseSettleTicks)
		}
		f.frameID = 900
		h.add(macos.Win{ID: 900, PID: int32(a.sys.SelfPID()), Frame: fuseRectOf(f.frame)})
		fuseTicks(a, fuseSettleTicks)
		home := map[uint32]macos.Rect{7: h.wins[7].win.Frame, 8: h.wins[8].win.Frame, 900: h.wins[900].win.Frame}
		frame, stage, cur, calls := f.frame, f.stage, f.cur, len(h.calls)
		slide := func(dx float64, ticks int) {
			for range ticks {
				for id, r := range home {
					r.X += dx
					h.wins[id].win.Frame = r
				}
				*now = now.Add(100 * time.Millisecond)
				a.fuseTick()
			}
		}
		away := func(on bool) {
			for id := range home {
				h.wins[id].otherSpace = on
			}
		}
		same := func(when string) {
			t.Helper()
			if a.fuse != f || f.frame != frame || f.stage != stage || f.cur != cur || f.adrift || len(h.calls) != calls || (f.split != nil) != split {
				t.Fatalf("横排=%v %s：融合不该动。外框 %v → %v 淡出=%v 当前=%d 挪窗口 %v 横排=%v", split, when, frame, f.frame, f.adrift, f.cur.ID, h.calls[calls:], f.split != nil)
			}
		}
		slide(-670, 1)
		slide(-1572, 2) // 日志里就是这一步跟了过去
		same("切走途中")
		away(true)
		slide(-1748, fuseLostTicks+3)
		away(false)
		slide(-900, 12) // 切回来时手指滑到一半停住
		same("切回途中停住")
		slide(-120, 1)
		slide(0, fuseSettleTicks+5)
		if f.frame != frame || f.stage != stage || f.cur != cur || f.adrift || f.parked || f.cur.away {
			t.Fatalf("横排=%v 切回来应照旧：外框 %v → %v 淡出=%v 侧脊藏着=%v", split, frame, f.frame, f.adrift, f.parked)
		}
		for id, r := range home {
			if !split && h.wins[id].win.Frame != r {
				t.Errorf("窗口 %d 不该动：%v → %v", id, r, h.wins[id].win.Frame)
			}
		}

		slide(-300, fuseSlideMax+3) // 一直停在新地方：不是切桌面，照旧整体跟过去
		if f.frame.X != frame.X-300 || f.stage.X != stage.X-300 {
			t.Errorf("横排=%v 停住很久应跟过去：外框 %v → %v", split, frame, f.frame)
		}
	}
}

// 外框还在被挪的途中不跟，停住了再跟一次。
func TestFuseFrameNudgedMoving(t *testing.T) {
	a, _, h, _ := fuseTestApp(t)
	a.fuseEnterTarget()
	f := a.fuse
	f.frameID = 900
	h.add(macos.Win{ID: 900, PID: int32(a.sys.SelfPID()), Frame: fuseRectOf(f.frame)})
	fuseTicks(a, fuseSettleTicks)
	before := f.frame
	for range 5 {
		h.wins[900].win.Frame.X += 4
		fuseTicks(a, 1)
	}
	if f.frame != before {
		t.Fatalf("还在动时不该跟：%v → %v", before, f.frame)
	}
	fuseTicks(a, 1)
	if f.frame.X != before.X+20 {
		t.Fatalf("停住后应跟到最后的位置：%v → %v", before, f.frame)
	}
}
