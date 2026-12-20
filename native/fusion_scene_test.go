package main

import (
	"math"
	"slices"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"

	"github.com/toskr/native/internal/macos"
)

func sceneLive() bool { return true }

// sceneNotes：恢复现场时「打开笔记」换成假窗口，返回开过的窗口（笔记 ID → 窗口）。
func sceneNotes(t *testing.T, h *fakeFuseHost) map[string]*fakeOwnWin {
	t.Helper()
	old, next, wins := fuseSceneNote, uint32(70), map[string]*fakeOwnWin{}
	t.Cleanup(func() { fuseSceneNote = old })
	fuseSceneNote = func(a *app, id string, then func(bool)) {
		if a.fuse == nil {
			then(false)
			return
		}
		next++
		w := ownTestWin(a, h, next)
		wins[id] = w
		if !a.fuseDockOwn(w, next, id, &detailPane{st: &detailState{id: id}}, ownTestOrigin, func(ok bool, _ string) { then(ok) }) {
			then(false)
		}
	}
	return wins
}

func sceneDock(t *testing.T, a *app, id string) *fuseSlot {
	t.Helper()
	fuseSceneNote(a, id, func(ok bool) {
		if !ok {
			t.Fatal("笔记应停得进来", id)
		}
	})
	return a.fuseNoteSlot(id)
}

// 完整往返：应用 + 停靠笔记的横排与比例、收起的一页、暂存笔记、当前窗口、外框，退出后原样摆回。
func TestFuseSceneRoundTrip(t *testing.T) {
	a, h := splitTestApp(t) // 7 Cursor、8 Claude
	fuseAddWin(a, h, 9, 44, "Alma", fuseWinC)
	a.fuseEnterTarget()
	fuseTicks(a, fuseSettleTicks)
	notes := sceneNotes(t, h)
	f := a.fuse
	by := func(id uint32) *fuseSlot {
		return a.fuse.slots[slices.IndexFunc(a.fuse.slots, func(s *fuseSlot) bool { return s.ID == id })]
	}
	a.fuseStartSplit(f, by(8), by(9))
	a.fuseSwitch(by(7)) // 8 | 9 收成一页
	a.fuseStashNow(sceneDock(t, a, "暂存的"), nil, ui.Rect{})
	fuseTicks(a, fuseSettleTicks)
	note := sceneDock(t, a, "停着的")
	p := f.split.clone()
	p.shares = []float64{.65, .35}
	a.fusePlaceSplitAs(f, p, by(7), true, nil)
	if f.split == nil || len(f.pages) != 1 || len(f.stash) != 1 || f.cur != by(7) || !f.split.has(note) {
		t.Fatal("现场没搭好", f.split, f.pages, f.stash)
	}
	frames, frame := slices.Clone(f.split.frames), f.frame

	sc := a.fuseSceneTake()
	if len(sc.Set.Members) != 3 || len(sc.Wins) != 4 || sc.Wins[3].Note != "停着的" || !slices.Equal(sc.Stash, []string{"暂存的"}) || sc.Wins[sc.Cur].ID != 7 {
		t.Fatalf("现场没记全 %+v", sc)
	}
	a.fuseExit("测试")
	if notes["停着的"].closed != 1 || notes["暂存的"].closed != 1 {
		t.Fatal("退出时笔记窗应关掉")
	}
	h.order = []uint32{9, 8, 7}
	complete := false
	a.fuseSceneRestore(sc, sceneLive, func(ok bool) { complete = ok })
	g := a.fuse
	if !complete || g == nil || g == f || g.frame != frame {
		t.Fatal("应原样摆回外框", complete, g != nil)
	}
	if g.split == nil || len(g.split.slots) != 2 || g.split.slots[0].ID != 7 || g.split.slots[1] != a.fuseNoteSlot("停着的") || math.Abs(g.split.shares[0]-.65) > .01 {
		t.Fatalf("横排（含笔记）和比例应原样 %+v", g.split)
	}
	for i := range frames {
		if !fuseNear(g.split.frames[i], frames[i]) {
			t.Fatal("各扇位置应和之前一样", g.split.frames, frames)
		}
	}
	if len(g.stash) != 1 || g.stash[0].own.pane.st.id != "暂存的" || g.cur.ID != 7 {
		t.Fatal("暂存的笔记、当前窗口应回来", len(g.stash), g.cur.ID)
	}
	if len(g.pages) != 1 || !slices.Equal(fuseSplitIDs(g.pages[0]), []uint32{8, 9}) {
		t.Fatal("收起的一页应回来", g.pages)
	}
	fuseTicks(a, fuseSettleTicks)
	if a.fuse != g || g.split == nil || g.cur.ID != 7 || len(g.pages) != 1 {
		t.Fatal("摆回之后应稳定")
	}
}

// 焦点模式和侧栏在哪边也摆回来。
func TestFuseSceneFocus(t *testing.T) {
	a, _ := focusTestApp(t)
	a.fuseFocusSet(a.fuse, true, true, "测试")
	fuseTicks(a, fuseSettleTicks)
	sc := a.fuseSceneTake()
	a.fuseExit("测试")
	a.fuseSceneRestore(sc, sceneLive, func(bool) {})
	if f := a.fuse; f == nil || f.focus == nil || !f.focus.left || f.cur.ID != 8 {
		t.Fatal("焦点模式应回来、侧栏在左", a.fuse != nil)
	}
}

// 应用刚取消隐藏，窗口晚一点才回到屏上：等它，不当成暂缺。
func TestFuseSceneWaitsForWindows(t *testing.T) {
	a, h := splitTestApp(t)
	a.fuseStartSplit(a.fuse, a.fuse.slots...)
	sc := a.fuseSceneTake()
	a.fuseExit("测试")
	h.wins[8].hidden = true
	slept, atSet := 0, -1
	fuseSleep = func(time.Duration) {
		if slept++; slept == 3 {
			h.wins[8].hidden = false
		}
	}
	h.beforeSet = func() {
		if atSet < 0 {
			atSet = slept
		}
	}
	complete := false
	a.fuseSceneRestore(sc, sceneLive, func(ok bool) { complete = ok })
	if f := a.fuse; !complete || f == nil || f.split == nil || len(f.slots) != 2 || atSet < 3 {
		t.Fatal("窗口回到屏上之后才接入", complete, atSet)
	}
}

// 窗口一直没回来：超时后其余的照样摆，缺的记成暂缺，告诉调用方不全。
func TestFuseSceneMissingWindow(t *testing.T) {
	a, h := splitTestApp(t)
	fuseAddWin(a, h, 9, 44, "Alma", fuseWinC)
	a.fuseEnterTarget()
	f := a.fuse
	a.fuseStartSplit(f, f.slots...)
	sc := a.fuseSceneTake()
	a.fuseExit("测试")
	delete(h.wins, 8)
	complete := true
	a.fuseSceneRestore(sc, sceneLive, func(ok bool) { complete = ok })
	if g := a.fuse; complete || g == nil || len(g.slots) != 2 || g.split.count() != 2 || len(g.missing) != 1 || a.batch != nil {
		t.Fatal("其余两扇应照样横排，不弹选窗", complete, a.batch != nil)
	}
}

// 应用重启过（窗口号、进程号都换了）：按标题认回来，同一应用两个窗口不认错。
func TestFuseSceneAfterRestart(t *testing.T) {
	a, _, h, _ := fuseTestApp(t)
	h.add(macos.Win{ID: 20, PID: 42, App: "Cursor", Bundle: hideCursor, Title: "toskr — app.go", Frame: fuseWinB})
	sc := &fuseScene{Set: fuseSet{Members: []fuseMember{{hideCursor, "Cursor", ""}, {hideCursor, "Cursor", ""}}},
		Wins: []fuseSceneWin{{ID: 120, PID: 9, Bundle: hideCursor, Title: "toskr — app.go"}, {ID: 107, PID: 9, Bundle: hideCursor, Title: "main.go"}}, Cur: 1}
	a.fuseSceneRestore(sc, sceneLive, func(bool) {})
	if f := a.fuse; f == nil || !slices.Equal(fuseIDs(f), []uint32{20, 7}) || f.cur.ID != 7 {
		t.Fatal("应按标题认回")
	}
}

// 摆到一半被叫停（又按了一次）：不再往下摆，也不告诉调用方摆好了。
func TestFuseSceneStops(t *testing.T) {
	a, _ := splitTestApp(t)
	sc := a.fuseSceneTake()
	a.fuseExit("测试")
	a.fuseSceneRestore(sc, func() bool { return false }, func(bool) { t.Fatal("叫停后不该再回调") })
	if a.fuse != nil {
		t.Fatal("叫停后不该再开融合")
	}
}
