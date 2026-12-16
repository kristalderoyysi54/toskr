package main

import (
	"math"
	"slices"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
)

// 并排成页（用户 2026-12-16）：左栏上一格叠放图标；切到并排外的窗口时收成一页（不结束），点那一格按原比例恢复、
// 收起时在用的那扇在前；⌘N 按格算；其中一扇被拉进别的并排或离开融合，页里不到两扇就散了；右键可拆开。
func TestFuseSplitPage(t *testing.T) {
	a, h := splitTestApp(t)
	f := a.fuse
	fuseAddWin(a, h, 9, 44, "Alma", fuseWinC)
	a.fuseEnterTarget()
	fuseTicks(a, fuseSettleTicks)
	c, l, alma := f.slots[0], f.slots[1], f.slots[2]
	a.fusePlaceSplit(f, fuseSplitAt(c, l, .62, false), l, nil)
	fuseTicks(a, fuseSettleTicks)
	tt := ui.NewTester(a.fuseFrameView, f.frame.Width, f.frame.Height)
	settled(tt, false)
	if _, ok := tt.Find("并排 · Cursor、Claude"); !ok {
		t.Fatal("并排在左栏上应合成一格", tt.Texts())
	}
	if _, ok := tt.Find("Cursor · 空闲"); ok {
		t.Fatal("并排里的单扇不该再各占一格")
	}
	if items := f.railItems(); len(items) != 2 || items[0].page != f.split || items[1].slots[0] != alma {
		t.Fatal("左栏应是 [并排, Alma]", items)
	}
	tourShot(t, tt, "fuse-page-rail")

	// 切到 Alma：并排收成一页，左栏那一格还在
	a.fuseSwitch(alma)
	fuseTicks(a, fuseSettleTicks)
	if f.split != nil || len(f.pages) != 1 || !slices.Equal(f.pages[0].slots, []*fuseSlot{c, l}) || f.pages[0].last != l || f.cur != alma {
		t.Fatal("切走时并排应收成一页", f.split, f.pages)
	}
	settled(tt, false)
	if _, ok := tt.Find("并排 · Cursor、Claude"); !ok {
		t.Fatal("收起的页仍应在左栏", tt.Texts())
	}
	tourShot(t, tt, "fuse-page-parked")

	// 点那一格：按原比例恢复，Claude 在前
	if err := tt.Click("并排 · Cursor、Claude"); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	fuseTicks(a, fuseSettleTicks)
	if f.split == nil || !slices.Equal(f.split.slots, []*fuseSlot{c, l}) || f.cur != l || math.Abs(f.split.ratio()-.62) > .01 || len(f.pages) != 0 {
		t.Fatal("点收起的页应按原比例恢复、收起时在用的那扇在前", f.split, f.cur)
	}

	// ⌘N 按格：⌘2 是 Alma（并排收页），⌘1 恢复；当前并排那格再按 ⌘1 换到另一扇
	a.fuseNumber(1)
	fuseTicks(a, fuseSettleTicks)
	if f.cur != alma || len(f.pages) != 1 {
		t.Fatal("⌘2 应换到 Alma、并排收页", f.cur)
	}
	a.fuseNumber(0)
	fuseTicks(a, fuseSettleTicks)
	if f.split == nil || f.cur != l {
		t.Fatal("⌘1 应恢复那一页", f.split, f.cur)
	}
	a.fuseNumber(0)
	fuseTicks(a, fuseSettleTicks)
	if f.split == nil || f.cur != c {
		t.Fatal("当前并排那格再按一次应换到另一扇", f.cur)
	}

	// Cursor 被拉进和 Alma 的新并排：原来那页只剩 Claude，散掉；新并排成为当前那一格
	a.fusePlaceSplit(f, fuseSplitOf(alma, c), alma, nil)
	fuseTicks(a, fuseSettleTicks)
	if len(f.pages) != 0 || !slices.Equal(f.split.slots, []*fuseSlot{alma, c}) {
		t.Fatal("页里被拉走一扇、不到两扇时应散掉", f.pages, f.split)
	}

	// 换成另一页（不相交）：原来的并排收起
	a.fusePlaceSplit(f, fuseSplitOf(l, c), l, nil)
	fuseTicks(a, fuseSettleTicks)
	if len(f.pages) != 0 {
		t.Fatal("新并排和原来的有重叠：原来的不收页", f.pages)
	}
	a.fuseSwitch(alma)
	fuseTicks(a, fuseSettleTicks)
	if len(f.pages) != 1 {
		t.Fatal("切走应收页", f.pages)
	}

	// 收起的页右键「拆开并排」
	settled(tt, false)
	if err := tt.RightClick("并排 · Claude、Cursor"); err != nil {
		t.Fatal(err, tt.Texts())
	}
	if err := tt.ChooseMenuItem("拆开并排"); err != nil {
		t.Fatal(err, tt.Menu())
	}
	tt.Frame()
	tt.Advance(time.Second)
	tt.Frame()
	if len(f.pages) != 0 {
		t.Fatal("拆开后不该再有这一页", f.pages)
	}
	if _, ok := tt.Find("Claude · 空闲"); !ok {
		t.Fatal("拆开后各扇回到各自一格", tt.Texts())
	}
}

// 页里的一扇离开融合：不到两扇就散掉。
func TestFuseSplitPageDetach(t *testing.T) {
	a, h := splitTestApp(t)
	f := a.fuse
	fuseAddWin(a, h, 9, 44, "Alma", fuseWinC)
	a.fuseEnterTarget()
	fuseTicks(a, fuseSettleTicks)
	c, l, alma := f.slots[0], f.slots[1], f.slots[2]
	a.fusePlaceSplit(f, fuseSplitOf(c, l), l, nil)
	fuseTicks(a, fuseSettleTicks)
	a.fuseSwitch(alma)
	fuseTicks(a, fuseSettleTicks)
	if len(f.pages) != 1 {
		t.Fatal("应收成一页")
	}
	a.fuseDetachByUser(c)
	fuseTicks(a, fuseSettleTicks)
	if len(f.pages) != 0 {
		t.Fatal("页里只剩一扇时应散掉", f.pages)
	}
}

// 收起的页里的一扇被 ⌘Tab / 点 Dock 换到了最上面：恢复整页（当前窗口不能留在收起的页里）。
func TestFuseSplitPageRaised(t *testing.T) {
	a, h := splitTestApp(t)
	f := a.fuse
	fuseAddWin(a, h, 9, 44, "Alma", fuseWinC)
	a.fuseEnterTarget()
	fuseTicks(a, fuseSettleTicks)
	c, l, alma := f.slots[0], f.slots[1], f.slots[2]
	a.fusePlaceSplit(f, fuseSplitAt(c, l, .4, false), l, nil)
	fuseTicks(a, fuseSettleTicks)
	a.fuseSwitch(alma)
	fuseTicks(a, fuseSettleTicks)
	if len(f.pages) != 1 {
		t.Fatal("应收成一页")
	}
	_ = h.Raise(c.ID)
	fuseTicks(a, fuseSettleTicks)
	if f.split == nil || f.cur != c || !f.split.has(l) || math.Abs(f.split.ratio()-.4) > .01 || len(f.pages) != 0 {
		t.Fatal("页里的一扇到了最上面应恢复整页", f.split, f.cur.ID, f.pages)
	}
}

// 有笔记的一页：恢复时笔记在前就拿键盘；左栏那格是纸张图标叠在应用上面；三扇以上叠 3 个、右下角 +N。
func TestFuseSplitPageNote(t *testing.T) {
	a, h := splitTestApp(t)
	f := a.fuse
	fuseAddWin(a, h, 9, 44, "Alma", fuseWinC)
	a.fuseEnterTarget()
	fuseTicks(a, fuseSettleTicks)
	c, alma := f.slots[0], f.slots[2]
	a.fuseSwitch(c)
	fuseTicks(a, fuseSettleTicks)
	w := ownTestWin(a, h, 60)
	p := &detailPane{st: &detailState{}}
	if !a.fuseDockOwn(w, 60, "周会纪要", p, ownTestOrigin, nil) {
		t.Fatal("笔记应能停进来")
	}
	fuseTicks(a, fuseSettleTicks)
	note := a.fuseOwnSlot(p)
	if note == nil || f.split == nil || !f.split.has(c) || f.cur != note {
		t.Fatal("笔记应和 Cursor 并排", f.split)
	}
	tt := ui.NewTester(a.fuseFrameView, f.frame.Width, f.frame.Height)
	settled(tt, false)
	if _, ok := tt.Find("并排 · Cursor、周会纪要"); !ok {
		t.Fatal("有笔记的并排应合成一格、按笔记标题", tt.Texts())
	}
	tourShot(t, tt, "fuse-page-note")
	a.fuseSwitch(alma)
	fuseTicks(a, fuseSettleTicks)
	if len(f.pages) != 1 || f.pages[0].last != note {
		t.Fatal("切走应收成一页、记住笔记在用", f.pages)
	}
	before := w.focused
	settled(tt, false)
	if err := tt.Click("并排 · Cursor、周会纪要"); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	fuseTicks(a, fuseSettleTicks)
	if f.split == nil || f.cur != note || w.focused == before {
		t.Fatal("恢复有笔记的一页：笔记在前并拿键盘", f.split, w.focused)
	}
	// 四扇：叠 3 个 + 「+1」
	fuseAddWin(a, h, 10, 45, "Linear", fuseWinC)
	a.fuseEnterTarget()
	fuseTicks(a, fuseSettleTicks)
	lin := f.slots[slices.IndexFunc(f.slots, func(s *fuseSlot) bool { return s.ID == 10 })]
	a.fuseSwitch(note)
	fuseTicks(a, fuseSettleTicks)
	np := f.split.with(alma, len(f.split.slots)).with(lin, len(f.split.slots)+1)
	a.fusePlaceSplit(f, np, note, nil)
	fuseTicks(a, fuseSettleTicks)
	if f.split == nil || len(f.split.slots) != 4 {
		t.Fatal("应四扇并排", f.split)
	}
	settled(tt, false)
	if !tt.HasText("+1") {
		t.Fatal("四扇叠 3 个，右下角应有 +1", tt.Texts())
	}
	tourShot(t, tt, "fuse-page-four")
}
