package main

import (
	"context"
	"os"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/toskr/native/internal/macos"
	"github.com/toskr/native/internal/store"
)

func keepGone(h *fakeFuseHost, ids ...uint32) {
	for _, id := range ids {
		delete(h.wins, id)
		h.order = slices.DeleteFunc(h.order, func(x uint32) bool { return x == id })
	}
}

// 撤销退出：同一个应用的两扇、停着的笔记、焦点模式、组合名和待发都原样回来；期间关掉的那扇说一声。
func TestFuseExitUndoWhole(t *testing.T) {
	a, h := splitTestApp(t) // 7 Cursor、8 Claude
	fuseAddWin(a, h, 9, 43, "Claude", fuseWinC)
	a.fuseEnterTarget()
	notes := sceneNotes(t, h)
	note := sceneDock(t, a, "停着的")
	f := a.fuse
	by := func(id uint32) *fuseSlot {
		return a.fuse.slots[slices.IndexFunc(a.fuse.slots, func(s *fuseSlot) bool { return s.ID == id })]
	}
	a.fuseStartSplit(f, by(9), by(8))
	f.named = "写代码"
	n, _, err := a.store.Add(store.Note{Kind: "text", Text: "待发的一条"})
	if err != nil {
		t.Fatal(err)
	}
	a.fuseQueueFor(by(8), []store.Note{n})
	panes := func() (out []uint32) {
		for _, s := range a.fuse.split.slots {
			if s.own != nil { // 笔记重新开窗，窗口号会变
				out = append(out, 0)
				continue
			}
			out = append(out, s.ID)
		}
		return out
	}
	want, cur := panes(), a.fuse.cur.own != nil

	a.fuseExitByUser("测试")
	if a.fuse != nil || a.hudText != "已退出融合 · 1 条待发没发出" {
		t.Fatal("应说明还有待发", a.hudText)
	}
	a.hudUndo()
	f = a.fuse
	if f == nil || !slices.Equal(panes(), want) || (f.cur.own != nil) != cur || f.named != "写代码" || a.shelf.busy {
		t.Fatalf("应原样摆回 %v %v 当前是笔记 %v / %v 名字 %q 忙 %v", panes(), want, f.cur.own != nil, cur, f.named, a.shelf.busy)
	}
	if a.fuseNoteSlot("停着的") == nil || notes["停着的"] == nil || note == nil {
		t.Fatal("笔记应停回来")
	}
	if q := f.tools.outboxFor(by(8)); q == nil || len(q.refs) != 1 {
		t.Fatal("待发应跟着原来那扇回来")
	}

	a.fuseExitByUser("测试")
	keepGone(h, 9)
	a.hudUndo()
	if a.fuse == nil || a.fuse.has(9) || a.hudText != "已恢复，1 扇窗已关闭" {
		t.Fatal("少了一扇要说", a.hudText)
	}
}

// 分掉最后一扇再撤销：待发也接回来（分出时原件会被改成没有目标）。
func TestFuseLastDetachUndoOutbox(t *testing.T) {
	a, _, _, _ := fuseTestApp(t, "待发的一条")
	a.fuseEnterTarget()
	a.fuseQueueFor(a.fuse.cur, a.notes)
	a.fuseDetachByUser(a.fuse.cur)
	a.hudUndo()
	if a.fuse == nil || a.fuse.tools.outboxFor(a.fuse.cur) == nil {
		t.Fatal("待发应跟着窗口回来")
	}
}

// 换组合：一扇都没摆上就回到原来的窗口；换成了给「退回」，过了 30 秒不再动窗口；选窗时取消也回到原来的窗口。
func TestFuseSwitchBack(t *testing.T) {
	a, _, h, now := fuseTestApp(t)
	a.patchSettings(func(s *store.Settings) { s.FuseTourSeen = true })
	launch := fuseLaunchApp
	t.Cleanup(func() { fuseLaunchApp = launch })
	fuseLaunchApp = func(context.Context, string) error { return os.ErrNotExist }
	fuseAddWin(a, h, 8, 43, "Ghostty", fuseWinB)
	ghostty, none := testNamedSet("终端", "Ghostty"), testNamedSet("空的", "Gone")
	a.target = macos.FrontApp{PID: 42, BundleID: "com.example.cursor", Name: "Cursor"}
	a.fuseEnterTarget()
	stage := h.wins[7].win.Frame

	a.fuseGoSet(none, "终端")
	if a.fuse == nil || !slices.Equal(fuseIDs(a.fuse), []uint32{7}) || h.wins[7].win.Frame != stage || a.hudText != "「空的」没有开着的窗口，已回到原来的窗口" {
		t.Fatal("快捷键换不过去应回来", a.hudText)
	}

	a.fuseOpenNamed(ghostty)
	if !slices.Equal(fuseIDs(a.fuse), []uint32{8}) || a.hudText != "已切到「终端」" || a.hudAct == nil {
		t.Fatal("换成了应给「退回」", a.hudText)
	}
	back := a.hudAct
	back()
	if a.fuse == nil || !slices.Equal(fuseIDs(a.fuse), []uint32{7}) || h.wins[8].win.Frame != fuseWinB {
		t.Fatal("退回应回到 Cursor", a.hudText)
	}
	a.fuseOpenNamed(ghostty)
	back = a.hudAct
	*now = now.Add(fuseUndoFor + time.Second)
	if back(); !slices.Equal(fuseIDs(a.fuse), []uint32{8}) {
		t.Fatal("过期的退回不动窗口")
	}

	a.fuseOpenNamed(none)
	if !slices.Equal(fuseIDs(a.fuse), []uint32{8}) || !strings.Contains(a.hudText, "已回到原来的窗口") {
		t.Fatal("从菜单换不过去也应回来", a.hudText)
	}
	fuseAddWin(a, h, 7, 42, "Cursor", fuseTestOrigin)
	h.wins[17] = &fakeWin{win: macos.Win{ID: 17, PID: 42, App: "Cursor", Bundle: bossCursor, Title: "另一扇", Frame: fuseWinC}}
	h.order = append(h.order, 17)
	a.fuseOpenNamed(testNamedSet("写代码", "Cursor")) // 两扇分不清：停在选窗
	if a.fuse != nil || a.batch == nil {
		t.Fatal("应停在选窗", a.hudText)
	}
	a.fuseBatchCancel()
	if a.batch != nil || a.fuse == nil || !slices.Equal(fuseIDs(a.fuse), []uint32{8}) {
		t.Fatal("取消选窗应回到原来的窗口")
	}
}

// 恢复现场：没开着的应用先打开，按标题认回；等的时候卡片上写着在开谁。一扇都摆不回时回到原来的窗口。
func TestSceneLaunches(t *testing.T) {
	a, h := sceneTestApp(t)
	a.fuse.slots[0].Title, a.fuse.slots[1].Title = "main.go", "聊天"
	h.wins[8].win.Title = "聊天"
	a.sceneSeal()
	card := a.sceneCards()[0]
	keepGone(h, 8)
	launch := fuseLaunchApp
	t.Cleanup(func() { fuseLaunchApp = launch })
	opened, line := "", ""
	fuseLaunchApp = func(_ context.Context, b string) error {
		opened, line = opened+b, a.shelf.opening
		h.wins[18] = &fakeWin{win: macos.Win{ID: 18, PID: 143, App: "Claude", Bundle: b, Title: "聊天", Frame: fuseWinB}}
		h.order = append(h.order, 18)
		return nil
	}
	a.sceneOpen(card.ID)
	if opened != bossClaude || line != card.ID || a.shelf.opening != "" {
		t.Fatal("应先打开没开着的那个", opened, line)
	}
	if a.fuse == nil || !slices.Equal(fuseIDs(a.fuse), []uint32{7, 18}) || len(a.sceneCards()) != 0 || !strings.HasPrefix(a.hudText, "已恢复「") {
		t.Fatal("重新打开的窗口应接回来", a.hudText)
	}

	// 融合开着时换到另一个现场，那边的窗口在却摆不回来：回到现在这份，卡片留着
	a, h = sceneTestApp(t)
	a.sceneSeal()
	id := a.sceneCards()[0].ID
	fuseAddWin(a, h, 9, 44, "Chat", fuseWinC)
	a.fuseEnterTarget()
	h.hideStuck = map[int32]int{42: 99, 43: 99}
	a.sceneOpen(id)
	if a.fuse == nil || !slices.Equal(fuseIDs(a.fuse), []uint32{9}) || len(a.sceneCards()) != 1 || a.sceneCards()[0].ID != id || a.hudText != "现场没能恢复，已回到原来的窗口" {
		t.Fatal("没成应回到原来的窗口", fuseIDs(a.fuse), len(a.sceneCards()), a.hudText)
	}
	h.hideStuck = nil
	h.setHidden(42, false)
	h.setHidden(43, false)
	a.sceneOpen(id)
	if !slices.Equal(fuseIDs(a.fuse), []uint32{7, 8}) || a.hudAct == nil {
		t.Fatal("换成了应给「退回」", a.hudText)
	}
	a.hudAct()
	if !slices.Equal(fuseIDs(a.fuse), []uint32{9}) || len(a.sceneCards()) != 1 {
		t.Fatal("退回应换回来", a.hudText)
	}
}

// 退出再打开：两分钟内接着原来的融合，锁着屏就等解锁；隔久了、工作台摆着时不接。
func TestFuseResume(t *testing.T) {
	a, h := splitTestApp(t)
	now := fuseNow()
	old := fuseNow
	t.Cleanup(func() { fuseNow = old })
	fuseNow = func() time.Time { return now }
	want, frame := fuseIDs(a.fuse), a.fuse.frame
	quit := func() {
		t.Helper()
		if a.fuseQuit(); a.fuse != nil || h.wins[8].win.Frame != fuseWinB {
			t.Fatal("退出时窗口照样放回")
		}
		a.quitting = false
	}
	quit()
	if raw, err := os.ReadFile(fuseResumePath()); err != nil || strings.Contains(string(raw), "Cursor") {
		t.Fatal("应加密存下", err)
	}
	h.locked = true
	a.fuseRecoverAtStart()
	if a.fuse != nil || !a.fuseGiving {
		t.Fatal("锁着屏先不摆")
	}
	h.locked = false
	now = now.Add(2 * time.Second)
	a.fuseTick()
	if a.fuse == nil || !slices.Equal(fuseIDs(a.fuse), want) || a.fuse.frame != frame || a.hudText != "已接着原来的融合" || fileThere(fuseResumePath()) {
		t.Fatal("解锁后应接着", a.hudText)
	}
	if a.hudAct == nil {
		t.Fatal("气泡应能退出融合")
	}

	quit()
	keepGone(h, 8)
	a.fuseRecoverAtStart()
	if a.fuse == nil || a.hudText != "已接着原来的融合，1 扇窗没找到" {
		t.Fatal("少了的要说", a.hudText)
	}

	a.fuseQuit()
	a.quitting = false
	now = now.Add(fuseResumeFor + time.Second)
	if a.fuseRecoverAtStart(); a.fuse != nil || fileThere(fuseResumePath()) {
		t.Fatal("隔久了不接，文件也不留")
	}
	a.fuseEnterTarget()
	a.boss = &fuseBoss{}
	if a.fuseResumeSave(); fileThere(fuseResumePath()) {
		t.Fatal("工作台摆着的不存")
	}
	a.boss = nil
}

// 断屏时退出：气泡第二行说明在等；接上后停稳了才放，放回说一声；等的时候用户自己挪过的不再动。
func TestFuseWaitDesktopNote(t *testing.T) {
	a, _, h, now := fuseTestApp(t)
	a.fuseEnterTarget()
	fuseAddWin(a, h, 8, 43, "Editor", fuseWinB)
	a.fuseEnterTarget()
	h.screenLost = true
	a.fuseExitByUser("测试")
	if a.hudText != "已退出融合" || a.hudSub != "2 扇窗等屏幕接上再放回" {
		t.Fatal("应说明在等什么", a.hudText, a.hudSub)
	}
	moved := macos.Rect{X: 200, Y: 210, W: 900, H: 600}
	h.wins[8].win.Frame = moved
	h.screenLost = false
	n := len(h.calls)
	*now = now.Add(3 * time.Second)
	a.fuseTick()
	if len(h.calls) != n {
		t.Fatal("头一眼看到时还可能在动画里，先不放")
	}
	*now = now.Add(time.Second)
	a.fuseTick()
	if h.wins[7].win.Frame != fuseTestOrigin || h.wins[8].win.Frame != moved || len(a.fuseOwed) != 0 || a.hudText != "Cursor 已放回原位" {
		t.Fatal("放回没动过的，挪过的留在原处", h.wins[7].win.Frame, h.wins[8].win.Frame, a.hudText)
	}
}
