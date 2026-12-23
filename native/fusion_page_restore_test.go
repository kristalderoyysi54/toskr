package main

import (
	"os"
	"slices"
	"strings"
	"testing"

	"github.com/egoist/mygo/ui"
	"github.com/toskr/native/internal/macos"
)

func TestFuseSoloReturn(t *testing.T) {
	a, h := splitTestApp(t)
	f := a.fuse
	l, r := f.slots[0], f.slots[1]
	a.fusePlaceSplit(f, fuseSplitAt(l, r, .6, true), l, nil)
	fuseTicks(a, fuseSettleTicks)
	orig := f.split.clone()
	tt := ui.NewTester(tourView(a), f.frame.Width, f.frame.Height)
	settled(tt, false)
	if err := tt.RightClick("调整横排窗口宽度，双击等分"); err != nil {
		t.Fatal(err)
	}
	if err := tt.ChooseMenuItem("单独看 Claude"); err != nil {
		t.Fatal(err, tt.Menu())
	}
	tt.Frame()
	fuseTicks(a, fuseSettleTicks)
	if f.split != nil || f.cur != r || h.wins[r.ID].win.Frame != f.stage || f.parkedOf(r) == nil || h.order[0] != r.ID {
		t.Fatal("只放大所选窗，并保留横排入口", f.split, f.pages, f.cur)
	}
	if set, ok := a.fuseCurrentSet(); !ok || !set.Split.valid(2) || len(set.Pages) != 0 || set.Active != 1 {
		t.Fatal("临时单独看不应改变退出后恢复的横排", set)
	}
	const label = "返回横排 · 60% · 40% · Cursor、Claude"
	settled(tt, false)
	cell, ok := tt.Find(label)
	if !ok {
		t.Fatal("左栏应有返回横排的入口")
	}
	tt.Move(cell.X+cell.W/2, cell.Y+cell.H/2)
	settled(tt, false)
	tourShot(t, tt, "fuse-page-solo")
	mustClick(t, tt, label)
	fuseTicks(a, fuseSettleTicks)
	if f.split == nil || !fuseSameSplit(*f.split, *orig) || f.cur != r || h.order[0] != r.ID || len(f.pages) != 0 {
		t.Fatal("恢复原宽度和加入顺序，键盘留在放大的窗口", f.split)
	}
	a.fuseSolo(f, f.split, r)
	delete(h.wins, l.ID)
	fuseTicks(a, fuseSettleTicks)
	if f.cur != r || f.split != nil || len(f.pages) != 0 || h.wins[r.ID].win.Frame != f.stage {
		t.Fatal("另一扇关闭后保留可用窗口", f.cur, f.pages)
	}
}

func TestFusePagesSaveDuringSwitch(t *testing.T) {
	a, h := splitTestApp(t)
	f := a.fuse
	fuseAddWin(a, h, 9, 44, "Alma", fuseWinC)
	a.fuseEnterTarget()
	fuseTicks(a, fuseSettleTicks)
	c, l, b := f.slots[0], f.slots[1], f.slots[2]
	a.fusePlaceSplit(f, fuseSplitAt(c, l, .6, true), l, nil)
	a.fuseSwitch(b)
	fuseTicks(a, fuseSettleTicks)
	q := queueFuseAsync(t)
	a.fuseSwitch(l)
	a.fuseSnapshot()
	if !f.placing || len(a.lastSet.Pages) != 1 {
		t.Fatal("等待窗口答复时保存不应丢掉收起页")
	}
	q.all()
	if f.split == nil || f.cur != l || len(f.pages) != 0 {
		t.Fatal("恢复后只保留一份布局")
	}
}

func TestFusePagesNotePrivacy(t *testing.T) {
	a, h := splitTestApp(t)
	f := a.fuse
	fuseAddWin(a, h, 9, 44, "Alma", fuseWinC)
	a.fuseEnterTarget()
	fuseTicks(a, fuseSettleTicks)
	c, l, b := f.slots[0], f.slots[1], f.slots[2]
	a.fusePlaceSplit(f, fuseSplitAt(c, l, .6, true), l, nil)
	fuseTicks(a, fuseSettleTicks)
	w := ownTestWin(a, h, 60)
	if !a.fuseDockOwn(w, 60, "私密笔记", &detailPane{st: &detailState{}}, ownTestOrigin, nil) {
		t.Fatal("测试笔记未能停靠")
	}
	fuseTicks(a, fuseSettleTicks)
	a.fuseSwitch(b)
	fuseTicks(a, fuseSettleTicks)
	a.fuseExit("测试")
	raw, err := os.ReadFile(fuseSetPath())
	set := fuseReadSet(fuseSetPath())
	if err != nil || strings.Contains(string(raw), "私密笔记") || len(set.Members) != 3 || len(set.Pages) != 1 ||
		!slices.Equal(set.Pages[0].Panes, []int{0, 1}) || !slices.Equal(set.Pages[0].Shares, []float64{.5, .5}) {
		t.Fatal("收起页应去除笔记并换算剩余窗口的占比", string(raw), err)
	}
}

func TestFusePagesRoundTrip(t *testing.T) {
	a, tt, h, _ := fuseTestApp(t)
	a.fuseEnterTarget()
	for i, name := range []string{"Claude", "Alma", "Ghostty"} {
		fuseAddWin(a, h, uint32(i+8), int32(i+43), name, fuseWinB)
		a.fuseEnterTarget()
		fuseTicks(a, fuseSettleTicks)
	}
	f := a.fuse
	c, l, b, g := f.slots[0], f.slots[1], f.slots[2], f.slots[3]
	a.fusePlaceSplit(f, fuseSplitAt(b, l, .45, true), l, nil)
	fuseTicks(a, fuseSettleTicks)
	a.fusePlaceSplit(f, fuseSplitAt(g, c, .63, false), c, nil)
	fuseTicks(a, fuseSettleTicks)
	set, _ := a.fuseCurrentSet()
	if err := fuseWriteSet(fuseDefaultPath(), set); err != nil { // 旧版存下的默认组合
		t.Fatal(err)
	}
	a.fuseExit("测试")
	for _, path := range []string{fuseSetPath(), fuseDefaultPath()} {
		got := fuseReadSet(path)
		raw, err := os.ReadFile(path)
		if err != nil || len(got.Pages) != 1 || !set.sameLayout(got) || strings.Contains(string(raw), "main.go") || strings.Contains(string(raw), "的窗口") {
			t.Fatal("只记录应用和布局", string(raw), err)
		}
	}
	a.lastSet, a.namedSets = nil, nil
	tt.Frame()
	mustClick(t, tt, "融合选项")
	if m := tt.Menu(); m[0] != "打开「默认」" || slices.Contains(m, "Ghostty") {
		t.Fatal("第一项是默认那份，不逐个列窗口", m)
	}
	tt.CloseMenu()
	mustClick(t, tt, "融合")
	f = a.fuse
	fuseTicks(a, fuseSettleTicks)
	if f.split == nil || f.split.slots[0].ID != g.ID || f.cur.ID != c.ID || len(f.pages) != 1 || h.wins[b.ID].win.Frame != f.stage {
		t.Fatal("只摆当前页，收起的页等点开", f.split, f.pages)
	}
	rail := ui.NewTester(tourView(a), f.frame.Width, f.frame.Height)
	tourShot(t, rail, "fuse-pages-restored")
	mustClick(t, rail, "横排 · Alma、Claude")
	fuseTicks(a, fuseSettleTicks)
	if f.split == nil || f.cur.ID != l.ID || !f.split.oldestRight() || f.split.ratio() != .45 || len(f.pages) != 1 || f.pages[0].ratio() != .63 || f.pages[0].last.ID != c.ID {
		t.Fatal("两页的焦点、顺序、比例必须互相独立", f.split, f.pages)
	}
	a.fuseExit("测试")
	tt.Frame()
	mustClick(t, tt, "融合选项")
	if !slices.Contains(tt.Menu(), "恢复上次融合") {
		t.Fatal("默认与上次成员相同，布局不同也要保留上次入口", tt.Menu())
	}
}

func TestFusePagesMissingAndAmbiguous(t *testing.T) {
	a, tt, h, _ := fuseTestApp(t)
	h.add(macos.Win{ID: 8, PID: 42, Bundle: "com.example.cursor", App: "Cursor", Title: "second", Frame: fuseWinB})
	fuseAddWin(a, h, 9, 44, "Claude", fuseWinC)
	fuseAddWin(a, h, 10, 45, "Alma", fuseWinC)
	h.wins[10].otherSpace = true
	m := fuseMember{"com.example.cursor", "Cursor", ""}
	a.fuseSaveSet(fuseSet{
		Members: []fuseMember{m, m, {"com.example.claude", "Claude", ""}, {"com.example.alma", "Alma", ""}},
		Split:   fuseSavedSplit{Left: 2, Right: 3, Ratio: .6}, Active: 3,
		Pages: []fuseSavedSplit{{Left: 2, Right: 0, Ratio: .5}, {Left: 10, Right: 0, Ratio: .3}, {Left: 0, Right: 1, Ratio: .4, Last: 1}},
	})
	mustClick(t, tt, "融合")
	if a.fuse != nil || a.batch == nil {
		t.Fatal("收起页的同应用多窗也需补选")
	}
	mustClick(t, tt, "Cursor · second")
	mustClick(t, tt, "Cursor · main.go")
	mustClick(t, tt, "恢复 · 3 个窗口")
	f := a.fuse
	if f.cur.ID != 9 || f.split != nil || len(f.pages) != 1 || f.pages[0].last.ID != 7 || f.pages[0].slots[0].ID != 8 {
		t.Fatal("缺窗、越界和重叠的布局不影响其余页", f.cur, f.pages)
	}
}
