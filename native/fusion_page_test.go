package main

import (
	"math"
	"slices"
	"testing"
	"time"

	"github.com/egoist/mygo"
	"github.com/egoist/mygo/ui"

	"github.com/toskr/native/internal/macos"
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
	if _, ok := tt.Find("横排 · Cursor、Claude"); !ok {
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
	if _, ok := tt.Find("横排 · Cursor、Claude"); !ok {
		t.Fatal("收起的页仍应在左栏", tt.Texts())
	}
	tourShot(t, tt, "fuse-page-parked")

	// 点那一格：按原比例恢复，Claude 在前
	if err := tt.Click("横排 · Cursor、Claude"); err != nil {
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
	if err := tt.RightClick("横排 · Claude、Cursor"); err != nil {
		t.Fatal(err, tt.Texts())
	}
	if err := tt.ChooseMenuItem("拆开横排"); err != nil {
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
	if _, ok := tt.Find("横排 · Cursor、周会纪要"); !ok {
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
	if err := tt.Click("横排 · Cursor、周会纪要"); err != nil {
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

// 横排那一格的右键菜单逐扇给「收成小窗」（用户 2026-12-23：横排时没法收成小窗）：当前并排和收起的页都一样，
// 收走一扇后只剩一扇，横排散掉，剩下的留在融合里。
func TestFusePageMini(t *testing.T) {
	for _, parked := range []bool{false, true} {
		d := miniTestApp(t)
		d.target = macos.FrontApp{PID: 42, BundleID: "com.example.cursor", Name: "Cursor"}
		d.fuseEnterTarget()
		d.target = macos.FrontApp{PID: 43, BundleID: "com.example.editor", Name: "Editor"}
		d.fuseEnterTarget()
		fuseAddWin(d.app, d.h, 9, 44, "Alma", fuseWinC)
		d.fuseEnterTarget()
		fuseTicks(d.app, fuseSettleTicks)
		f := d.fuse
		c, e, alma := f.slots[0], f.slots[1], f.slots[2]
		d.fusePlaceSplit(f, fuseSplitOf(c, e), e, nil)
		fuseTicks(d.app, fuseSettleTicks)
		if parked {
			d.fuseSwitch(alma)
			fuseTicks(d.app, fuseSettleTicks)
		}
		if parked != (f.split == nil) {
			t.Fatal("场景没摆对", parked, f.split)
		}
		tt := ui.NewTester(d.fuseFrameView, f.frame.Width, f.frame.Height)
		settled(tt, false)
		if err := tt.RightClick("横排 · Cursor、Editor"); err != nil {
			t.Fatal(err, tt.Texts())
		}
		want := []string{"拆开横排", "窗口分类", "-", "设为私密窗口 Cursor", "设为私密窗口 Editor", "-", "收成小窗 Cursor", "收成小窗 Editor", "-", "移除 Cursor", "移除 Editor", "-", "刷新颜色"}
		if got := tt.Menu(); !slices.Equal(got, want) {
			t.Fatalf("菜单 %q", got)
		}
		if err := tt.ChooseMenuItem("收成小窗 Editor"); err != nil {
			t.Fatal(err)
		}
		tt.Frame()
		waitFor(t, func() bool { return d.mini != nil && !d.mini.busy })
		fuseTicks(d.app, fuseSettleTicks)
		if d.mini.dock.ID != 8 || !slices.Equal(fuseIDs(f), []uint32{7, 9}) || f.split != nil || len(f.pages) != 0 {
			t.Fatalf("收起=%v：小窗 %d 融合里 %v 并排 %v 页 %v", parked, d.mini.dock.ID, fuseIDs(f), f.split, f.pages)
		}
	}
}

// 横排那一格的菜单：换分类整页一起换，私密按应用记；笔记没有「收成小窗」；同名的两扇带上窗口标题。
func TestFusePageMenu(t *testing.T) {
	a, h := splitTestApp(t)
	f := a.fuse
	c, l := f.slots[0], f.slots[1]
	a.fusePlaceSplit(f, fuseSplitOf(c, l), l, nil)
	fuseTicks(a, fuseSettleTicks)
	tt := ui.NewTester(a.fuseFrameView, f.frame.Width, f.frame.Height)
	choose := func(label string, path ...string) {
		t.Helper()
		settled(tt, false)
		if err := tt.RightClick(label); err != nil {
			t.Fatal(err, tt.Texts())
		}
		if err := tt.ChooseMenuItem(path...); err != nil {
			t.Fatal(err, tt.Menu())
		}
		tt.Frame()
	}
	choose("横排 · Cursor、Claude", "窗口分类", "通讯")
	if c.fuseGroup() != "通讯" || l.fuseGroup() != "通讯" || f.split == nil {
		t.Fatal("整页应一起换分类", c.group, l.group)
	}
	choose("横排 · Cursor、Claude", "设为私密窗口 Cursor")
	waitFor(t, func() bool { return a.shadePrivate(c.Bundle) })
	if a.shadePrivate(l.Bundle) {
		t.Fatal("只该标 Cursor")
	}
	a.shadeMark(c.Bundle, false)

	fuseAddWin(a, h, 9, 42, "Cursor", fuseWinC)
	h.wins[9].win.Title = "第二个项目"
	a.fuseEnterTarget()
	fuseTicks(a, fuseSettleTicks)
	second := f.slotOf(9)
	if got := a.pageName([]*fuseSlot{c, second, l}, 1); got != "Cursor · 第二个项目" {
		t.Fatalf("同名的应带标题：%q", got)
	}
	if got := a.pageName([]*fuseSlot{c, second, l}, 2); got != "Claude" {
		t.Fatalf("不同名的只写应用名：%q", got)
	}

	a.fuseSwitch(l)
	fuseTicks(a, fuseSettleTicks)
	w := ownTestWin(a, h, 60)
	if !a.fuseDockOwn(w, 60, "周会纪要", &detailPane{st: &detailState{}}, ownTestOrigin, nil) {
		t.Fatal("笔记应能停进来")
	}
	fuseTicks(a, fuseSettleTicks)
	settled(tt, false)
	if err := tt.RightClick("横排 · Cursor、Claude、周会纪要"); err != nil {
		t.Fatal(err, tt.Texts())
	}
	if m := tt.Menu(); slices.Contains(m, "收成小窗 周会纪要") || !slices.Contains(m, "移除 周会纪要") {
		t.Fatalf("笔记不能收成小窗：%q", m)
	}
}

// pageListDesk：Cursor（7）和 Editor（8）按 62:38 横排、Editor 在用，Alma（9）单独一格。hover 停到横排那一格上等列表出来。
func pageListDesk(t *testing.T) (d *miniDesk, f *fusion, tt *ui.Tester, hover func(label string)) {
	t.Helper()
	d, f = miniFusedDesk(t, 2, []float64{.62, .38}, 1)
	d.appIcons["com.example.cursor"], d.appIcons["com.example.editor"] = brandIcon("cursor"), brandIcon("claude")
	d.h.wins[8].win.Title = "周报.md"
	f.slots[1].Title = "周报.md"
	fuseCanCapture = func() bool { return false } // 窗口号是假的，别去取真窗口的缩略图
	tt = ui.NewTester(d.fuseFrameView, f.frame.Width, f.frame.Height)
	settled(tt, false)
	return d, f, tt, func(label string) { t.Helper(); settled(tt, false); sameAppHover(t, d.app, tt, d.now, label) }
}

// listRow：指针移到列表里 row 那一行上。
func listRow(t *testing.T, f *fusion, tt *ui.Tester, row string) {
	t.Helper()
	r, ok := tt.Find(row)
	if !ok {
		t.Fatalf("没有「%s」：%v", row, tt.Texts())
	}
	x, y := r.X+r.W/2, r.Y+r.H/2
	fuseCursor = func() mygo.Point { return mygo.Point{X: f.frame.X + int(x), Y: f.frame.Y + int(y)} }
	tt.Move(x, y)
	settled(tt, false)
}

// 横排那一格悬停也列出各扇（用户 2026-12-23）：按左右顺序，不带出同一应用的别的窗口；点一行换到那扇，横排不散；
// 收起的页点一行恢复整页、那扇在用；停在行上能只把这一扇收成小窗或移除。
func TestFusePageList(t *testing.T) {
	d, f, tt, hover := pageListDesk(t)
	d.h.add(macos.Win{ID: 20, PID: 42, App: "Cursor", Bundle: "com.example.cursor", Title: "融合外的项目", Frame: fuseWinB})
	_ = d.h.Raise(8)
	const page, left, right = "横排 · Cursor、Editor", "main.go · Cursor", "周报.md · Editor · 当前窗口"
	hover(page)
	p := f.preview
	if p == nil || len(p.rows) != 2 || p.rows[0].ID != 7 || p.rows[1].ID != 8 {
		t.Fatalf("应按左右顺序列两扇：%+v", p)
	}
	for _, want := range []string{"横排", "2 个窗口", "62% · 38%", left, right} {
		if !tt.HasText(want) {
			if _, ok := tt.Find(want); !ok {
				t.Errorf("没有「%s」：%v", want, tt.Texts())
			}
		}
	}
	if tt.HasText("可拖到舞台横排") {
		t.Error("已经横排着，不用提示拖过去横排")
	}
	listRow(t, f, tt, left)
	tourShot(t, tt, "page-list")
	mustClick(t, tt, left)
	fuseTicks(d.app, fuseSettleTicks)
	if f.cur.ID != 7 || f.split.count() != 2 || f.preview != nil {
		t.Fatalf("点左边那行应换到它、横排还在：当前 %d %v", f.cur.ID, f.split)
	}

	d.fuseSwitch(f.slotOf(9))
	fuseTicks(d.app, fuseSettleTicks)
	d.focus(9)
	hover(page)
	mustClick(t, tt, "周报.md · Editor")
	fuseTicks(d.app, fuseSettleTicks)
	if f.cur.ID != 8 || f.split.count() != 2 || len(f.pages) != 0 || math.Abs(f.split.ratio()-.62) > .01 {
		t.Fatalf("收起的页点一行应恢复整页：当前 %d %v %v", f.cur.ID, f.split, f.pages)
	}
	d.focus(8)

	hover(page)
	listRow(t, f, tt, left)
	mustClick(t, tt, "从融合移除")
	fuseTicks(d.app, fuseSettleTicks)
	if !slices.Equal(fuseIDs(f), []uint32{8, 9}) || f.split != nil || f.cur.ID != 8 || f.preview != nil || d.hudUndo == nil {
		t.Fatalf("应只移除 Cursor、能撤销：%v %v 当前 %d", fuseIDs(f), f.split, f.cur.ID)
	}
}

// 从列表里把横排的一扇收成小窗，再点「回融合」：横排照原样回来。
func TestFusePageListMini(t *testing.T) {
	d, f, tt, hover := pageListDesk(t)
	hover("横排 · Cursor、Editor")
	listRow(t, f, tt, "main.go · Cursor")
	fuseCanCapture = func() bool { return true }
	mustClick(t, tt, "收成小窗")
	waitFor(t, func() bool { return d.mini != nil && !d.mini.busy })
	fuseTicks(d.app, fuseSettleTicks)
	if d.mini.dock.ID != 7 || f.has(7) || f.split != nil || f.cur.ID != 8 {
		t.Fatalf("应只收走 Cursor：%v %v", fuseIDs(f), f.split)
	}
	mt := miniViewOf(d)
	miniHover(d, mt)
	if !mt.HasText("回融合") || mt.HasText("主窗口") {
		t.Fatalf("按钮应是「回融合」：%v", mt.Texts())
	}
	shotLD(t, d.app, mt, "mini-fusion")
	mt.RightClickAt(100, 100)
	mt.Frame()
	if got := mt.Menu(); len(got) < 2 || got[0] != "回到融合" || got[1] != "放到融合外" {
		t.Fatalf("菜单 = %v", got)
	}
	if err := miniPress(mt, "回到融合"); err != nil {
		t.Fatal(err)
	}
	fuseTicks(d.app, fuseSettleTicks)
	if d.mini != nil || f.split == nil || !slices.Equal(fuseSplitIDs(f.split), []uint32{7, 8}) || math.Abs(f.split.ratio()-.62) > .01 || f.cur.ID != 7 {
		t.Fatalf("横排应照原样回来：%v 当前 %d", f.split, f.cur.ID)
	}
}

// 单独看着其中一扇时表头写「返回横排」；私密的不露标题；笔记没有「收成小窗」，能移除。
func TestFusePageListKinds(t *testing.T) {
	d, f, tt, hover := pageListDesk(t)
	d.fuseSolo(f, f.split, f.slotOf(8))
	fuseTicks(d.app, fuseSettleTicks)
	hover("返回横排 · 62% · 38% · Cursor、Editor")
	if !tt.HasText("返回横排") || !tt.HasText("62% · 38%") {
		t.Errorf("表头应写「返回横排」：%v", tt.Texts())
	}
	tourShot(t, tt, "page-list-solo")
	mustClick(t, tt, "main.go · Cursor")
	fuseTicks(d.app, fuseSettleTicks)
	if f.split.count() != 2 || f.cur.ID != 7 {
		t.Fatalf("应回到横排、Cursor 在用：%v 当前 %d", f.split, f.cur.ID)
	}
	d.focus(7)

	w := ownTestWin(d.app, d.h, 60)
	if !d.fuseDockOwn(w, 60, "周会纪要", &detailPane{st: &detailState{}}, ownTestOrigin, nil) {
		t.Fatal("笔记应能停进来")
	}
	fuseTicks(d.app, fuseSettleTicks)
	st := d.store.Settings()
	st.PrivateApps = []string{"com.example.editor"}
	d.store.SetSettings(st)
	d.fuseTick()
	hover("横排 · Cursor、周会纪要、私密窗口")
	if _, ok := tt.Find("私密窗口 3 · 已融合"); !ok || tt.HasText("周报.md") {
		t.Errorf("私密的不能露标题：%v", tt.Texts())
	}
	listRow(t, f, tt, "周会纪要 · 笔记 · 当前窗口")
	tourShot(t, tt, "page-list-note")
	_, set := tt.Find("设为私密窗口")
	if _, mini := tt.Find("收成小窗"); mini || set {
		t.Error("笔记不能收成小窗、不能设为私密")
	}
	if _, ok := tt.Find("从融合移除"); !ok {
		t.Error("笔记也能移除")
	}

	// 列表里直接取消、再设回来：列表不关，那一行跟着换
	listRow(t, f, tt, "私密窗口 3 · 已融合")
	tourShot(t, tt, "page-list-private")
	mustClick(t, tt, "取消私密窗口")
	settled(tt, false)
	if len(d.store.Settings().PrivateApps) != 0 || f.preview == nil || !tt.HasText("周报.md") {
		t.Fatalf("应取消私密、列表还开着：%v %v", d.store.Settings().PrivateApps, tt.Texts())
	}
	tourShot(t, tt, "page-list-veil")
	mustClick(t, tt, "设为私密窗口")
	settled(tt, false)
	if !slices.Equal(d.store.Settings().PrivateApps, []string{"com.example.editor"}) || tt.HasText("周报.md") || f.cur.ID == 8 {
		t.Fatalf("应设回私密、马上不露标题：%v %v", d.store.Settings().PrivateApps, tt.Texts())
	}
}
