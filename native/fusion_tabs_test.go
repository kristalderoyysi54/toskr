package main

import (
	"slices"
	"testing"
	"time"

	"github.com/egoist/mygo"
	"github.com/egoist/mygo/ui"

	"github.com/toskr/native/internal/macos"
)

// 切标签页：这一格改跟新的一页，中途不换当前窗口、不标离开；恢复清单跟着换号，退出后放回最初的位置。
func TestFuseTabFollow(t *testing.T) {
	a, _, h, _ := fuseTestApp(t)
	fuseAddWin(a, h, 8, 43, "Claude", fuseWinB)
	a.fuseEnterTarget()
	a.target = macos.FrontApp{PID: 42, BundleID: "com.example.cursor", Name: "Cursor"}
	a.fuseEnterTarget()
	f, s := a.fuse, a.fuse.cur
	fuseTicks(a, fuseSettleTicks)
	tt := ui.NewTester(a.fuseFrameView, 620, 480)
	settled(tt, false)
	before := s.railID()

	h.showTab(7, 9)
	for i := range 30 {
		fuseTicks(a, 1)
		if f.cur != s || s.away || len(f.slots) != 2 || s.absence != macos.UnknownAbsence {
			t.Fatalf("第 %d 拍：切标签页不该换当前窗口或标成离开：cur=%d away=%v 窗口=%v", i+1, f.cur.ID, s.away, fuseIDs(f))
		}
	}
	if s.ID != 9 || s.Title != "标签页 9" || f.curID.Load() != 9 || s.railID() != before {
		t.Fatalf("这一格应改跟新的一页，左栏图标不重新进场：%d %q cur=%d", s.ID, s.Title, f.curID.Load())
	}
	if len(a.fuseNew.cand) != 0 {
		t.Fatal("切标签页不是开了新窗口")
	}
	if got := fuseListed(t); !slices.Contains(got, 9) || slices.Contains(got, 7) {
		t.Fatalf("恢复清单跟着换号：%v", got)
	}

	fuseAddWin(a, h, 7, 42, "Cursor", fuseWinB) // 原来那页拖出来成了单独的窗口，又加进来：两格的标识不能重
	a.target.BundleID = "com.example.cursor"
	a.fuseEnterTarget()
	if len(f.slots) != 3 || s.railID() == f.cur.railID() {
		t.Fatalf("左栏标识重了：%v", fuseIDs(f))
	}
	tt.Frame()

	a.fuseExit("测试")
	if got := h.wins[9].win.Frame; got != fuseTestOrigin {
		t.Fatalf("退出后放回进融合前的位置：%+v", got)
	}
}

// 同一扇窗口的两页各占了一格（当时没认出来）：认出来以后并成一格，留下露着的那页，角标消失。
func TestFuseTabMerge(t *testing.T) {
	a, _, h, _ := fuseTestApp(t)
	a.fuseEnterTarget()
	f := a.fuse
	fuseTicks(a, fuseSettleTicks)
	h.tabBlind = true
	h.showTab(7, 9)
	fuseTicks(a, fuseLostTicks+1)
	a.fuseEnterTarget()
	fuseTicks(a, fuseSettleTicks)
	if got := fuseIDs(f); len(got) != 2 || f.cur.ID != 9 || f.slots[0].absence != macos.OtherSpace {
		t.Fatalf("复现前提：两格，旧的那格标着其他桌面：%v", got)
	}

	h.tabBlind = false
	fuseTicks(a, 20)
	if got := fuseIDs(f); len(got) != 1 || got[0] != 9 || f.cur.ID != 9 || len(f.railItems()) != 1 {
		t.Fatalf("应并成一格：%v 当前 %d", got, f.cur.ID)
	}
	if len(f.missing) != 0 || len(fuseSetBundles(a.fuseLastSet())) != 1 {
		t.Fatalf("组合里也只记一个：%v", fuseSetBundles(a.fuseLastSet()))
	}
}

// 并排着切标签页：并排不散，这一扇改跟新的一页。
func TestFuseTabKeepsSplit(t *testing.T) {
	a, _, h, _ := fuseTestApp(t)
	fuseAddWin(a, h, 8, 43, "Claude", fuseWinB)
	a.fuseEnterTarget()
	a.target = macos.FrontApp{PID: 42, BundleID: "com.example.cursor", Name: "Cursor"}
	a.fuseEnterTarget()
	fuseTicks(a, fuseSettleTicks)
	f := a.fuse
	a.fuseStartSplit(f, f.slots...)
	fuseTicks(a, fuseSettleTicks)
	p := f.split
	if p == nil {
		t.Fatal("并排没摆成")
	}
	h.showTab(7, 9)
	fuseTicks(a, fuseLostTicks+25)
	if f.split != p || len(p.slots) != 2 || !p.hasID(9) || len(f.railItems()) != 1 {
		t.Fatalf("切标签页后并排应还在：%v", fuseIDs(f))
	}
}

// 同一应用的两扇独立窗口：一扇最小化了、另一扇就在原处，仍各占一格。
func TestFuseTabNotSeparateWindows(t *testing.T) {
	a, _, h, _ := fuseTestApp(t)
	a.fuseEnterTarget()
	fuseAddWin(a, h, 8, 42, "Cursor", fuseWinB)
	a.fuseEnterTarget()
	f, s := a.fuse, a.fuse.cur
	fuseTicks(a, fuseSettleTicks)
	h.wins[8].hidden = true
	fuseTicks(a, fuseLostTicks+25)
	if got := fuseIDs(f); len(got) != 2 || s.ID != 8 || s.absence != macos.HiddenWindow || f.cur.ID != 7 {
		t.Fatalf("独立窗口不合并：%v 离开原因 %v", got, s.absence)
	}
}

// 悬停左栏图标列这个应用的窗口：没选中的标签页不算另一扇窗口，只剩一扇就不出列表。
func TestFusePreviewSkipsTabs(t *testing.T) {
	a, h, now, w := previewFixture(t)
	h.wins[w.ID].tab = 7
	f := a.fuse
	f.preview = &fusePreview{slot: f.cur, y: 100, since: *now}
	fuseCursor = func() mygo.Point { return mygo.Point{X: f.frame.X + fuseRailW/2, Y: f.frame.Y + 100} }
	*now = now.Add(400 * time.Millisecond)
	a.fuseTick()
	if f.preview == nil || !f.preview.ready || f.preview.rect.Width != 0 {
		t.Fatalf("只有一扇窗口，不该列出来：%+v", f.preview)
	}
}

// 应用答复得慢：等答复的几拍里当前窗口、横排都不动；答复到了才换号。答复说不是标签页的照常标离开。
func TestFuseTabWaitsForAnswer(t *testing.T) {
	a, _, h, _ := fuseTestApp(t)
	fuseAddWin(a, h, 8, 43, "Claude", fuseWinB)
	a.fuseEnterTarget()
	a.target = macos.FrontApp{PID: 42, BundleID: "com.example.cursor", Name: "Cursor"}
	a.fuseEnterTarget()
	f := a.fuse
	fuseTicks(a, fuseSettleTicks)
	a.fuseStartSplit(f, f.slots...)
	fuseTicks(a, fuseSettleTicks)
	p, cur := f.split, f.cur
	s := f.slots[slices.IndexFunc(f.slots, func(s *fuseSlot) bool { return s.ID == 7 })]

	var jobs []func()
	fuseAsync = func(job func()) { jobs = append(jobs, job) }
	run := func() {
		for len(jobs) > 0 {
			job := jobs[0]
			jobs = jobs[1:]
			job()
		}
	}
	h.showTab(7, 9)
	fuseTicks(a, 3)
	if len(jobs) != 1 || s.ID != 7 || s.away || f.cur != cur || f.split != p {
		t.Fatalf("等答复时不该动：任务 %d 窗口 %d away=%v 横排还在=%v", len(jobs), s.ID, s.away, f.split == p)
	}
	f.placing = true // 答复到时后台正在摆横排：先不换号，也不当它离开，摆好再换
	run()
	fuseTicks(a, 1)
	if s.ID != 7 || s.away {
		t.Fatalf("摆横排途中不换号：窗口 %d away=%v", s.ID, s.away)
	}
	f.placing = false
	run()
	fuseTicks(a, 2)
	run()
	if s.ID != 9 || s.away || f.split != p {
		t.Fatalf("摆好后应改跟新的一页：窗口 %d away=%v 横排还在=%v", s.ID, s.away, f.split == p)
	}

	h.tabBlind = true
	h.showTab(9, 10)
	fuseTicks(a, 1)
	run()
	for range 2*fuseLostTicks + 2 { // 先等几拍看它是不是正在关掉，再等几拍才核对原因
		fuseTicks(a, 1)
		run()
	}
	if s.ID != 9 || !s.away || s.absence != macos.OtherSpace {
		t.Fatalf("认不出时照常标离开：窗口 %d away=%v 原因 %v", s.ID, s.away, s.absence)
	}
	h.tabBlind = false
	for range 20 {
		fuseTicks(a, 1)
		run()
	}
	if s.ID != 10 || s.away {
		t.Fatalf("后面再核对时认出来了：窗口 %d away=%v", s.ID, s.away)
	}
}

// 切到的那一页还记在「待归位」里（上次退出时它没露着，没放回）：由融合里这一格认领，不能把舞台上的窗口拽回旧位置。
func TestFuseTabClaimsOwed(t *testing.T) {
	a, _, h, now := fuseTestApp(t)
	a.fuseEnterTarget()
	f, s := a.fuse, a.fuse.cur
	fuseTicks(a, fuseSettleTicks)
	h.showTab(7, 9)
	h.showTab(9, 7) // 标签页 9 开过，现在没选中
	a.fuseOwed = []fuseDock{{ID: 9, PID: 42, App: "Cursor", Bundle: "com.example.cursor", waitDesktop: true, Origin: macos.Rect{X: 300, Y: 200, W: 700, H: 500}}}
	a.fuseDeskCheck = time.Time{} // 切过去的那一拍正好轮到检查待归位
	h.showTab(7, 9)
	for i := range 40 {
		*now = now.Add(100 * time.Millisecond)
		fuseTicks(a, 1)
		if h.wins[9].win.Frame != f.stage || s.away {
			t.Fatalf("第 %d 拍被拽离舞台：%+v away=%v", i+1, h.wins[9].win.Frame, s.away)
		}
	}
	if s.ID != 9 || h.wins[9].win.Frame != f.stage || len(a.fuseOwed) != 0 || s.Origin != fuseTestOrigin {
		t.Fatalf("应留在舞台上：窗口 %d 位置 %+v 待归位 %d 原位 %+v", s.ID, h.wins[9].win.Frame, len(a.fuseOwed), s.Origin)
	}
}

// ⌘W 关掉当前标签页：窗口还在，这一格改跟露出来的那页，不算「窗口已关闭」。最后一页关掉才离开。
func TestFuseTabClosed(t *testing.T) {
	a, _, h, _ := fuseTestApp(t)
	fuseAddWin(a, h, 8, 43, "Claude", fuseWinB)
	a.fuseEnterTarget()
	a.target = macos.FrontApp{PID: 42, BundleID: "com.example.cursor", Name: "Cursor"}
	a.fuseEnterTarget()
	fuseTicks(a, fuseSettleTicks)
	f, s := a.fuse, a.fuse.cur
	h.closeTab(7, 9)
	for i := range 30 {
		fuseTicks(a, 1)
		if f.cur != s || s.away || len(f.slots) != 2 || len(f.missing) != 0 {
			t.Fatalf("第 %d 拍：关标签页不该离开融合：%v 当前 %d away=%v", i+1, fuseIDs(f), f.cur.ID, s.away)
		}
	}
	if s.ID != 9 || s.Title != "标签页 9" || s.Origin != fuseTestOrigin || !slices.Contains(fuseListed(t), 9) {
		t.Fatalf("应改跟露出来的那页，原位不变：%d %q %+v", s.ID, s.Title, s.Origin)
	}

	// 应用收尾慢：这一页先不在屏上，过几拍才销毁
	h.tabBlind = true
	h.showTab(9, 10)
	fuseTicks(a, 2)
	delete(h.wins, 9)
	fuseTicks(a, 2)
	if s.ID != 10 || s.away || f.cur != s {
		t.Fatalf("销毁得晚也应接上：%d away=%v 当前 %d", s.ID, s.away, f.cur.ID)
	}

	delete(h.wins, 10)
	fuseTicks(a, fuseLostTicks+2)
	if f.has(10) || len(f.slots) != 1 || len(f.missing) != 1 {
		t.Fatalf("整扇窗口关了照旧离开：%v", fuseIDs(f))
	}
}

// 关掉一扇独立窗口：同一位置上原来就露着的另一扇，或已在融合里的另一扇，都不能被它认领。
func TestFuseTabClosedNotSibling(t *testing.T) {
	for _, member := range []bool{false, true} {
		a, _, h, _ := fuseTestApp(t)
		a.fuseEnterTarget()
		f := a.fuse
		fuseTicks(a, fuseSettleTicks)
		h.add(macos.Win{ID: 8, PID: 42, App: "Cursor", Bundle: "com.example.cursor", Title: "另一扇", Frame: f.stage})
		if member {
			a.fuseEnterTarget()
		}
		_ = h.Raise(7)
		fuseTicks(a, fuseSettleTicks)
		delete(h.wins, 7)
		fuseTicks(a, fuseLostTicks+3)
		if a.fuse != nil && a.fuse.has(8) != member || a.fuse == nil && member || a.fuse != nil && len(a.fuse.slots) != 1 {
			t.Fatalf("在融合里=%v：独立窗口关了不该换成另一扇：%v", member, a.fuse != nil)
		}
	}
}

// 横排里关掉一页不散；读到的窗口列表恰好卡在旧页已没、新页未出的那一刻，下一拍也接得上。
func TestFuseTabClosedTiming(t *testing.T) {
	a, h := splitTestApp(t)
	f := a.fuse
	c, l := f.slots[0], f.slots[1]
	a.fusePlaceSplit(f, fuseSplitAt(c, l, .5, false), c, nil)
	fuseTicks(a, fuseSettleTicks)
	p, old := f.split, c.ID
	h.closeTab(old, 90)
	fuseTicks(a, fuseLostTicks+3)
	if c.ID != 90 || c.away || f.split != p || len(f.slots) != 2 {
		t.Fatalf("横排里关一页不该散：窗口 %d away=%v 横排还在=%v", c.ID, c.away, f.split == p)
	}

	w := h.wins[90].win
	h.closeTab(90, 91)
	delete(h.wins, 91)
	fuseTicks(a, 1)
	w.ID = 91
	h.add(w)
	fuseTicks(a, fuseLostTicks+3)
	if c.ID != 91 || c.away || len(f.slots) != 2 {
		t.Fatalf("隔一拍才露出新页也应接上：窗口 %d away=%v 共 %d 扇", c.ID, c.away, len(f.slots))
	}
}
