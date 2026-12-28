package main

import (
	"slices"
	"testing"
	"time"

	"github.com/toskr/native/internal/macos"
)

// 三扇窗开着融合时退出 Toskr，重启时 Claude（8）没有响应。
func slowTestApp(t *testing.T) (a *app, h *fakeFuseHost, now *time.Time) {
	t.Helper()
	a, _, h, now = fuseTestApp(t)
	a.fuseEnterTarget()
	fuseAddWin(a, h, 8, 43, "Claude", fuseWinB)
	a.fuseEnterTarget()
	fuseAddWin(a, h, 9, 44, "Editor", fuseWinC)
	a.fuseEnterTarget()
	fuseTicks(a, fuseSettleTicks)
	a.fuse.slots[1].group = "资料"
	a.fuseQuit()
	a.quitting = false
	h.wins[8].busy = 1 << 20
	a.fuseRecoverAtStart()
	return a, h, now
}

func slowTicks(a *app, now *time.Time, n int) {
	for range n {
		*now = now.Add(fuseSlowEvery)
		a.fuseTick()
	}
}

// 用户 2026-12-24：重启后应用一时没响应，那扇窗口就从融合里丢了。应等它有响应再补回原来那一格，不换当前窗口、不置前，退出照样回原位。
func TestFuseSlowComesBack(t *testing.T) {
	a, h, now := slowTestApp(t)
	f := a.fuse
	if f == nil || !slices.Equal(fuseIDs(f), []uint32{7, 9}) || a.hudText != "已接着原来的融合" || a.hudSub != "1 扇窗还没响应，响应后自动放回" {
		t.Fatal("没响应的应说明在等，不算没找到", a.hudText, a.hudSub)
	}
	fuseTicks(a, fuseSettleTicks)
	slowTicks(a, now, 3)
	if len(f.slots) != 2 || a.hudKind == "warn" {
		t.Fatal("还没响应，接着等，不反复提示", a.hudText)
	}
	cur, raised := f.cur, len(h.calls)
	h.wins[8].busy = 0
	h.wins[8].win.Frame = f.stage // 没答复的那次改位置迟到才照办
	slowTicks(a, now, 1)
	if !slices.Equal(fuseIDs(f), []uint32{7, 8, 9}) || f.slots[1].group != "资料" || f.slowN() != 0 || len(f.missing) != 0 {
		t.Fatal("应补回原来那一格和分类", fuseIDs(f), f.missing)
	}
	if f.cur != cur || slices.Contains(h.calls[raised:], "raise") || h.wins[8].win.Frame != f.stage {
		t.Fatal("不换当前窗口、不置前，摆到舞台上", f.cur.ID, h.calls[raised:], h.wins[8].win.Frame)
	}
	if len(a.fuseOwed) != 0 || len(loadFuseRestore(fuseRestorePath())) != 3 {
		t.Fatal("归位清单里应各有一份", a.fuseOwed)
	}
	a.fuseExit("测试")
	if h.wins[8].win.Frame != fuseWinB {
		t.Fatal("退出应回到最初的原位，不是舞台", h.wins[8].win.Frame)
	}
}

// 横排里那扇一开始没响应、很快就好了：等它答复再摆，横排原样回来。
func TestFuseSlowBrief(t *testing.T) {
	a, h := splitTestApp(t)
	a.fusePlaceSplit(a.fuse, fuseSplitOf(a.fuse.slots[0], a.fuse.slots[1]), a.fuse.slots[0], nil)
	fuseTicks(a, fuseSettleTicks)
	a.fuseQuit()
	a.quitting = false
	h.wins[8].busy = fuseAnswerTries - 1
	a.fuseRecoverAtStart()
	if f := a.fuse; f == nil || len(f.slots) != 2 || f.split == nil || a.hudText != "已接着原来的融合" || a.hudSub != "" {
		t.Fatal("应等它答复，横排照旧", a.hudText, a.hudSub)
	}
}

// 不该补的：从组合移出了、窗口关了、收起来了、正按着鼠标；一直不响应的过一会儿说一声，仍能从菜单放回。
func TestFuseSlowGivesUp(t *testing.T) {
	a, h, now := slowTestApp(t)
	f := a.fuse
	fuseTicks(a, fuseSettleTicks)
	h.wins[8].busy, h.wins[8].hidden = 0, true
	slowTicks(a, now, 3)
	h.wins[8].hidden = false
	fuseMouseDown = func() bool { return true }
	slowTicks(a, now, 3)
	if fuseMouseDown = func() bool { return false }; len(f.slots) != 2 || f.slowN() != 1 {
		t.Fatal("收起来了、按着鼠标时先不补", fuseIDs(f))
	}
	h.wins[8].busy = 1 << 20
	slowTicks(a, now, fuseSlowTries+2)
	if len(f.slots) != 2 || f.slowN() != 0 || len(f.missing) != 1 || a.hudText != "Claude 一直没有响应，没能放回融合" {
		t.Fatal("一直不响应应说一声、留在组合里", a.hudText, f.missing)
	}
	h.wins[8].busy = 0
	slowTicks(a, now, 3)
	if len(f.slots) != 2 {
		t.Fatal("说过放不回之后不再自己进来")
	}
	a.fuseTakeBack("com.example.claude", "")
	if !slices.Equal(fuseIDs(f), []uint32{7, 8, 9}) {
		t.Fatal("从菜单放回应回到原来那一格", fuseIDs(f))
	}

	a, h, now = slowTestApp(t)
	a.fuseDropMissing(a.fuse.missing[0])
	h.wins[8].busy = 0
	fuseTicks(a, fuseSettleTicks)
	slowTicks(a, now, 3)
	if len(a.fuse.slots) != 2 {
		t.Fatal("从组合移出后不该再补")
	}

	a, h, now = slowTestApp(t)
	keepGone(h, 8)
	fuseTicks(a, fuseSettleTicks)
	slowTicks(a, now, 2)
	if len(a.fuse.slots) != 2 || a.fuse.slowN() != 0 || len(a.fuse.missing) != 1 {
		t.Fatal("等的时候关掉了，和别的暂时不在的一样")
	}
}

// 同一个应用的另一扇先加进来：不占用正在等的那条，两扇都在。
func TestFuseSlowSameApp(t *testing.T) {
	a, h, now := slowTestApp(t)
	f := a.fuse
	fuseTicks(a, fuseSettleTicks)
	h.add(macos.Win{ID: 10, PID: 43, App: "Claude", Bundle: "com.example.claude", Title: "另一扇", Frame: fuseWinB})
	a.fuseAdmitChoice(h, h.wins[10].win)
	if !slices.Equal(fuseIDs(f), []uint32{7, 9, 10}) || f.slowN() != 1 {
		t.Fatal("另一扇不该顶掉在等的", fuseIDs(f))
	}
	h.wins[8].busy = 0
	slowTicks(a, now, 4)
	if !slices.Equal(fuseIDs(f), []uint32{7, 8, 10, 9}) { // 同一分类的排在一起
		t.Fatal("等到了应回原来那一格", fuseIDs(f))
	}
}
