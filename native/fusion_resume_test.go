package main

import (
	"slices"
	"testing"
	"time"

	"github.com/toskr/native/internal/macos"
)

func TestFuseVideoReturns(t *testing.T) {
	a, _, h, now := fuseTestApp(t)
	a.fuseEnterTarget()
	f := a.fuse
	fuseAddWin(a, h, 8, 43, "Video", fuseWinB)
	a.fuseEnterTarget()
	fuseTicks(a, fuseSettleTicks)
	frame, stage := f.frame, f.stage
	*now = now.Add(5 * time.Second)
	h.wins[8].win.Frame = fuseRectOf(fuseTestScreen)
	fuseTicks(a, 20)
	if f.frame != frame || h.wins[7].win.Frame != stage || h.wins[8].win.Frame != fuseRectOf(fuseTestScreen) {
		t.Fatal("全屏期间不应改动原布局或播放器尺寸")
	}
	h.wins[8].otherSpace = true
	fuseTicks(a, 30)
	if !f.has(8) || h.wins[8].win.Frame != fuseRectOf(fuseTestScreen) {
		t.Fatal("全屏窗口不在当前桌面时不应分离或跟随其他窗口")
	}
	h.wins[8].otherSpace = false
	h.wins[8].win.Frame = fuseWinB
	fuseTicks(a, 12)
	if f.frame != frame || h.wins[8].win.Frame != stage || f.cur.ID != 8 || !slices.Equal(fuseIDs(f), []uint32{7, 8}) {
		t.Fatalf("视频退出全屏没有恢复原布局及顺序：%v %+v", fuseIDs(f), f.frame)
	}
}

func TestFuseRestartKeepsOrder(t *testing.T) {
	a, _, h, now := fuseTestApp(t)
	a.fuseEnterTarget()
	f := a.fuse
	fuseAddWin(a, h, 8, 43, "Video", fuseWinB)
	a.fuseEnterTarget()
	delete(h.wins, 7)
	fuseTicks(a, fuseLostTicks+1)
	h.add(macos.Win{ID: 17, PID: 142, Bundle: "com.example.cursor", App: "Cursor", Frame: fuseTestOrigin})
	for range 4 {
		*now = now.Add(time.Second)
		a.fuseTick()
	}
	if !slices.Equal(fuseIDs(f), []uint32{17, 8}) || h.wins[17].win.Frame != f.stage || !slices.Equal(fuseListed(t), []uint32{8, 17}) {
		t.Fatalf("重启后需按原顺序更新窗口号和清单：%v", fuseIDs(f))
	}
}

// 桌面先回来，播放器稍后才回来。等待期间可能超过旧的 5 拍分离阈值。
func TestFuseVideoDelayedAfterSpace(t *testing.T) {
	a, _, h, now := fuseTestApp(t)
	a.fuseEnterTarget()
	f := a.fuse
	frame := f.frame
	h.add(macos.Win{ID: 900, PID: 1})
	f.frameID = 900
	fuseTicks(a, fuseSettleTicks)
	*now = now.Add(5 * time.Second)
	h.wins[7].win.Frame = fuseRectOf(fuseTestWork)
	fuseTicks(a, 6)
	h.wins[7].otherSpace, h.wins[900].otherSpace = true, true
	fuseTicks(a, 10)
	h.wins[900].otherSpace = false
	fuseTicks(a, 40)
	if a.fuse != f || !f.parked || f.frame != frame || !slices.Equal(fuseListed(t), []uint32{7}) {
		t.Fatal("全屏切换不应重排或删除唯一成员")
	}
	h.wins[7].otherSpace = false
	h.wins[7].win.Frame = fuseWinC
	fuseTicks(a, 15)
	if a.fuse != f || f.parked || f.adrift || f.frame != frame || h.wins[7].win.Frame != f.stage {
		t.Fatal("原窗口回来后应恢复全屏前的外框和位置")
	}
}

func TestFuseRestartSingle(t *testing.T) {
	a, _, h, now := fuseTestApp(t)
	a.fuseEnterTarget()
	frame := a.fuse.frame
	frame.X += 5
	frame.Width -= 50
	a.fuseMoveTo(frame)
	delete(h.wins, 7)
	fuseTicks(a, fuseLostTicks)
	if a.fuse != nil || len(a.fusePending) != 1 {
		t.Fatal("唯一应用退出时应移走空框并允许重启恢复")
	}
	fuseAddWin(a, h, 17, 142, "Cursor", fuseWinC)
	a.fuseTick()
	if a.fuse != nil {
		t.Fatal("启动时只看见一次不能自动接回")
	}
	*now = now.Add(time.Second)
	a.fuseTick()
	if a.fuse == nil || a.fuse.frame != frame || a.fuse.cur.ID != 17 || len(a.fusePending) != 0 {
		t.Fatal("唯一应用重启应按退出前的布局恢复")
	}
	a.fuseDetachCur()
	if h.wins[17].win.Frame != fuseTestOrigin {
		t.Fatal("取消关联后新窗口应放回最初位置")
	}
}

func TestFuseRestartGuards(t *testing.T) {
	for _, mode := range []string{"同进程", "多窗口", "超时", "退出", "取消关联", "另开一组", "原进程仅关闭一个窗口", "同应用多个旧窗口", "后台结果迟到"} {
		t.Run(mode, func(t *testing.T) {
			a, _, h, now := fuseTestApp(t)
			a.fuseEnterTarget()
			if mode == "取消关联" {
				a.fuseDetachCur()
			}
			if mode == "同应用多个旧窗口" {
				fuseAddWin(a, h, 8, 42, "Cursor", fuseWinB)
				a.fuseEnterTarget()
				delete(h.wins, 8)
			}
			delete(h.wins, 7)
			fuseTicks(a, fuseLostTicks)
			pid := int32(142)
			switch mode {
			case "同进程":
				pid = 42
			case "多窗口":
				fuseAddWin(a, h, 18, pid, "Cursor", fuseWinB)
			case "超时":
				*now = now.Add(fuseRestartWait)
			case "退出":
				a.fuseExit("测试")
			case "另开一组":
				fuseAddWin(a, h, 9, 44, "Other", fuseWinB)
				a.fuseEnterTarget()
			case "原进程仅关闭一个窗口":
				fuseAddWin(a, h, 10, 42, "Cursor", fuseWinB)
				*now = now.Add(4 * time.Second)
				a.fuseTick()
				delete(h.wins, 10)
			}
			fuseAddWin(a, h, 17, pid, "Cursor", fuseWinC)
			a.fuseTick()
			if mode == "多窗口" {
				delete(h.wins, 18) // 候选一度有歧义，不因另一个窗口稍后隐藏而自动接回
			}
			if mode == "后台结果迟到" {
				var later func()
				fuseAsync = func(fn func()) { later = fn }
				*now = now.Add(time.Second)
				a.fuseTick()
				a.fuseExit("测试")
				if later == nil {
					t.Fatal("未启动后台检查")
				}
				later()
			}
			for range 4 {
				*now = now.Add(time.Second)
				a.fuseTick()
			}
			if (a.fuse != nil && a.fuse.has(17)) || h.wins[17].win.Frame != fuseWinC {
				t.Fatal("不得自动移动这个窗口")
			}
			if mode == "多窗口" {
				a.fuseEnterTarget()
				if a.fuse == nil || a.fuse.cur.ID != 17 || len(a.fusePending) != 0 {
					t.Fatal("应允许手动选择")
				}
			}
		})
	}
}

func TestFuseRestartDuringFullscreen(t *testing.T) {
	a, _, h, now := fuseTestApp(t)
	a.fuseEnterTarget()
	delete(h.wins, 7)
	fuseTicks(a, fuseLostTicks)
	before := h.tints
	fuseAddWin(a, h, 17, 142, "Cursor", fuseRectOf(fuseTestScreen))
	for range 5 {
		*now = now.Add(time.Second)
		a.fuseTick()
	}
	if a.fuse != nil || h.tints != before || h.wins[17].win.Frame != fuseRectOf(fuseTestScreen) {
		t.Fatal("重启后仍在全屏时应等待，不应反复取色或移动窗口")
	}
	h.wins[17].win.Frame = fuseWinB
	*now = now.Add(time.Second)
	a.fuseTick()
	if a.fuse == nil || a.fuse.cur.ID != 17 {
		t.Fatal("退出全屏后未接回窗口")
	}
}

// 应用自动更新：先关窗，旧进程过几秒才退出（Antigravity 实测约 8 秒），安装好再起新进程。
// 不能因为关窗 3 秒后旧进程还在就当普通关窗放弃；旧进程一直不退出（常驻后台）则 30 秒后放弃。
func TestFuseRestartAfterUpdate(t *testing.T) {
	for _, quits := range []bool{true, false} {
		a, _, h, now := fuseTestApp(t)
		a.fuseEnterTarget()
		fuseAddWin(a, h, 8, 43, "Video", fuseWinB)
		a.fuseEnterTarget()
		h.quitting = map[int32]string{42: "com.example.cursor"}
		delete(h.wins, 7)
		fuseTicks(a, fuseLostTicks)
		if len(a.fusePending) != 1 {
			t.Fatal("关窗后应等重启")
		}
		for range 8 {
			*now = now.Add(time.Second)
			a.fuseTick()
		}
		if len(a.fusePending) != 1 {
			t.Fatal("旧进程没有窗口、还没退出时不应放弃等待")
		}
		if !quits {
			*now = now.Add(fuseQuitWait)
			a.fuseTick()
			if len(a.fusePending) != 0 {
				t.Fatal("旧进程一直不退出应按普通关窗放弃")
			}
			continue
		}
		delete(h.quitting, 42)
		fuseAddWin(a, h, 17, 142, "Cursor", fuseWinC)
		for range 4 {
			*now = now.Add(time.Second)
			a.fuseTick()
		}
		if f := a.fuse; f == nil || !f.has(17) || len(a.fusePending) != 0 {
			t.Fatal("更新后重启的窗口应被接回")
		}
	}
}

// 融合开着时，关掉的成员留在组合里等着：隔多久重新打开都接回原来的位置（用户 2026-12-19：Claude 夜里退出、
// 第二天打开，左栏没有它）。从组合移出后不再等。
func TestFuseRestartAfterLongWait(t *testing.T) {
	for _, dropped := range []bool{false, true} {
		a, _, h, now := fuseTestApp(t)
		a.fuseEnterTarget()
		fuseAddWin(a, h, 8, 43, "Video", fuseWinB)
		a.fuseEnterTarget()
		delete(h.wins, 7)
		fuseTicks(a, fuseLostTicks)
		*now = now.Add(12 * time.Hour)
		a.fuseTick()
		if dropped {
			a.fuseDropMissing(a.fuse.missing[0])
		}
		fuseAddWin(a, h, 17, 142, "Cursor", fuseWinC)
		for range 10 {
			*now = now.Add(time.Second)
			a.fuseTick()
		}
		f := a.fuse
		if dropped {
			if f.has(17) || h.wins[17].win.Frame != fuseWinC {
				t.Fatal("从组合移出后不得自动接回")
			}
			continue
		}
		if !slices.Equal(fuseIDs(f), []uint32{17, 8}) || len(f.missing) != 0 || len(a.fusePending) != 0 {
			t.Fatalf("隔夜重新打开应接回原位置：%v 暂时不在=%d 等待=%d", fuseIDs(f), len(f.missing), len(a.fusePending))
		}
	}
}

// 外框不在当前桌面（锁屏、切走）时应用更新重启：回来才发现旧窗口没了，新进程早就在运行。
// 按最后一次看到旧窗口的时间判断新旧，不按发现的时间；旧窗口还在时就开着的另一份实例仍然不接。
func TestFuseRestartWhileParked(t *testing.T) {
	for _, other := range []bool{false, true} {
		a, _, h, now := fuseTestApp(t)
		a.fuseEnterTarget()
		fuseAddWin(a, h, 8, 43, "Video", fuseWinB)
		a.fuseEnterTarget()
		h.add(macos.Win{ID: 900, PID: 1})
		a.fuse.frameID = 900
		h.started = map[int32]time.Time{142: *now}
		*now = now.Add(time.Hour)
		fuseTicks(a, fuseSettleTicks)
		h.wins[7].otherSpace, h.wins[8].otherSpace, h.wins[900].otherSpace = true, true, true
		fuseTicks(a, 10)
		*now = now.Add(4 * time.Hour)
		if !other {
			h.started[142] = *now
		}
		delete(h.wins, 7)
		fuseAddWin(a, h, 17, 142, "Cursor", fuseWinC)
		*now = now.Add(7 * time.Hour)
		h.wins[8].otherSpace, h.wins[900].otherSpace = false, false
		for range 20 {
			*now = now.Add(time.Second)
			a.fuseTick()
		}
		if a.fuse.has(17) == other {
			t.Fatalf("另一份早就开着的实例=%v，接回=%v", other, !other)
		}
	}
}
