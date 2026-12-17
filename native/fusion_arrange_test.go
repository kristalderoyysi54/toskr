package main

import (
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/egoist/mygo/ui"
)

// 横排放不放得下按每扇的下限算：笔记窗 fuseOwnMinW（300），应用 fuseSplitPaneMin（360）。
// 1728pt 宽的 MacBook 外框拉到整屏宽时舞台 1624：5 篇笔记放得下，5 个应用放不下（用户 2026-12-16）。
func TestFuseSplitFitsNotes(t *testing.T) {
	mk := func(apps, notes int) []*fuseSlot {
		var out []*fuseSlot
		for range apps {
			out = append(out, &fuseSlot{})
		}
		for range notes {
			out = append(out, &fuseSlot{own: &fuseOwn{}})
		}
		return out
	}
	for _, tc := range []struct {
		apps, notes int
		w           float64
		want        bool
	}{
		{0, 5, 1624, true},
		{5, 0, 1624, false},
		{4, 0, 1624, true},
		{1, 4, 1624, true},
		{2, 3, 1624, false},
		{0, 6, 9999, false}, // 超过 fuseSplitMax
		{2, 0, 726, true},
		{2, 0, 725, false},
	} {
		if got := fuseSplitFits(tc.w, mk(tc.apps, tc.notes)); got != tc.want {
			t.Errorf("%d 个应用 + %d 篇笔记、舞台 %.0f：%v，应为 %v", tc.apps, tc.notes, tc.w, got, tc.want)
		}
	}
}

// 总览「横排」：按点的先后选 2–5 扇（再点取消、序号往前补），点「横排 N 扇」才摆；
// 外框拉到整屏宽也放不下的那扇不收，气泡说这块屏最多几扇。
func TestFuseOverviewArrange(t *testing.T) {
	a, h := splitTestApp(t)
	fuseAddWin(a, h, 9, 44, "Alma", fuseWinC)
	a.fuseEnterTarget()
	fuseAddWin(a, h, 10, 45, "Ghostty", fuseWinC)
	a.fuseEnterTarget()
	fuseTicks(a, fuseSettleTicks)
	f := a.fuse
	if len(f.slots) != 4 {
		t.Fatal("测试前提：融合里 4 扇", fuseIDs(f))
	}
	// 测试的可用区域 1512 宽：舞台最宽 1408，放得下 3 个应用（1092），放不下 4 个（1458）
	if room := f.splitRoom(); room < 1092 || room >= 1458 {
		t.Fatal("测试前提：最宽舞台只放得下 3 个应用", room)
	}
	byID := func(id uint32) *fuseSlot {
		i := slices.IndexFunc(f.slots, func(s *fuseSlot) bool { return s.ID == id })
		return f.slots[i]
	}
	label := func(id uint32) string {
		s := byID(id)
		return s.App + " · 空闲 · ⌘" + itoa(slices.Index(f.slots, s)+1)
	}
	tt := ui.NewTester(a.fuseFrameView, 1080, 675)
	settled(tt, false)
	click := func(l string) {
		t.Helper()
		if err := tt.Click(l); err != nil {
			t.Fatal(err, l, tt.Texts())
		}
		settled(tt, false)
	}
	click("窗口总览")
	click("横排")
	if !tt.HasText("选横排窗口") || !tt.HasText("0/5") {
		t.Fatal("进入选横排应换标题、显示 0/5", tt.Texts())
	}
	click(label(8))
	click(label(7))
	click(label(9))
	if got := fuseSlotIDs(f.overview.picks); !slices.Equal(got, []uint32{8, 7, 9}) || !tt.HasText("3/5") {
		t.Fatal("按点的先后记下", got, tt.Texts())
	}
	click(label(7)) // 再点一次：取消，后面的往前补
	if got := fuseSlotIDs(f.overview.picks); !slices.Equal(got, []uint32{8, 9}) {
		t.Fatal("再点应取消", got)
	}
	click(label(7))
	click(label(10)) // 第 4 个应用：外框拉满也放不下
	if got := fuseSlotIDs(f.overview.picks); !slices.Equal(got, []uint32{8, 9, 7}) || a.hudKind != "warn" || !strings.Contains(a.hudText, "最多横排 3 个") {
		t.Fatal("放不下的那扇不收，气泡说最多几扇", got, a.hudKind, a.hudText)
	}
	if f.split != nil {
		t.Fatal("点「横排 N 扇」之前不摆")
	}
	click("横排 3 个")
	fuseTicks(a, 10)
	p := f.split
	if f.overview != nil || p == nil || !slices.Equal(fuseSlotIDs(p.slots), []uint32{8, 9, 7}) || f.cur.ID != 8 {
		t.Fatal("应按点的先后从左到右横排，最左那扇当前", p, f.cur.ID)
	}
	for i := 1; i < len(p.frames); i++ {
		if p.frames[i].X <= p.frames[i-1].X+p.frames[i-1].W {
			t.Fatal("各扇应从左到右排开、不重叠", p.frames)
		}
	}
	if got := h.wins[9].win.Frame; got != p.frames[1] {
		t.Fatal("第二扇应摆在中间那一栏", got, p.frames)
	}
	click("窗口总览")
	if !tt.HasText("结束横排") || !tt.HasText("横排 2/3") {
		t.Fatal("横排着时按钮是「结束横排」、卡片标出第几扇", tt.Texts())
	}
}

// 选够 2 扇之前「横排」主按钮点不动；⌘⏎ 同主按钮。
func TestFuseOverviewArrangeNeedsTwo(t *testing.T) {
	a, h := splitTestApp(t)
	f := a.fuse
	tt := ui.NewTester(a.fuseFrameView, 1080, 675)
	settled(tt, false)
	_ = tt.Click("窗口总览")
	settled(tt, false)
	_ = tt.Click("横排")
	settled(tt, false)
	_ = tt.Click("Cursor · 空闲 · ⌘1")
	settled(tt, false)
	_ = tt.Click("横排 2 个")
	settled(tt, false)
	fuseTicks(a, 6)
	if f.split != nil || len(f.overview.picks) != 1 {
		t.Fatal("只选了 1 扇不应摆")
	}
	_ = tt.Click("Claude · 空闲 · ⌘2")
	settled(tt, false)
	tt.Key(ui.Cmd, ui.KeyEnter)
	settled(tt, false)
	fuseTicks(a, 10)
	if f.split == nil || !slices.Equal(fuseSlotIDs(f.split.slots), []uint32{7, 8}) || h.wins[7].win.Frame != f.split.frames[0] {
		t.Fatal("⌘⏎ 应同主按钮横排", f.split)
	}
}

func fuseSlotIDs(slots []*fuseSlot) []uint32 {
	out := make([]uint32, len(slots))
	for i, s := range slots {
		out[i] = s.ID
	}
	return out
}

// 截图目检：总览选横排（已选 3 扇、第 4 扇未选），浅色 + 深色（TOSKR_SHOT_DIR）。
func TestFuseOverviewArrangeShots(t *testing.T) {
	dir := os.Getenv("TOSKR_SHOT_DIR")
	if dir == "" {
		t.Skip("set TOSKR_SHOT_DIR")
	}
	for _, dark := range []bool{false, true} {
		a, h := splitTestApp(t)
		fuseAddWin(a, h, 9, 44, "Alma", fuseWinC)
		a.fuseEnterTarget()
		fuseAddWin(a, h, 10, 45, "Ghostty", fuseWinC)
		a.fuseEnterTarget()
		fuseTicks(a, fuseSettleTicks)
		f := a.fuse
		tt := ui.NewTester(a.fuseFrameView, 1080, 675)
		settled(tt, dark)
		_ = tt.Click("窗口总览")
		settled(tt, dark)
		_ = tt.Click("横排")
		settled(tt, dark)
		for _, id := range []uint32{8, 7, 9} {
			i := slices.IndexFunc(f.slots, func(s *fuseSlot) bool { return s.ID == id })
			_ = tt.Click(f.slots[i].App + " · 空闲 · ⌘" + itoa(i+1))
			settled(tt, dark)
		}
		save(t, filepath.Join(dir, "fuse-arrange-"+map[bool]string{false: "light", true: "dark"}[dark]+".png"), tt.Image())
	}
}

// 左栏右键「横排…」：打开总览直接进入选横排，右键的那扇已选作第 1 扇；已经横排着时菜单里没有这一项。
func TestFuseRailArrange(t *testing.T) {
	a, _ := splitTestApp(t)
	f := a.fuse
	r := f.slots[1]
	tt := ui.NewTester(a.fuseFrameView, 1080, 675)
	settled(tt, false)
	if err := tt.RightClick("Claude · 空闲"); err != nil {
		t.Fatal(err, tt.Texts())
	}
	if err := tt.ChooseMenuItem("横排…"); err != nil {
		t.Fatal(err)
	}
	settled(tt, false)
	if f.overview == nil || !f.overview.selecting || !slices.Equal(f.overview.picks, []*fuseSlot{r}) || !tt.HasText("1/5") {
		t.Fatal("应打开总览、进入选横排、右键的那扇是第 1 扇", f.overview, tt.Texts())
	}
	_ = tt.Click("Cursor · 空闲 · ⌘1")
	settled(tt, false)
	_ = tt.Click("横排 2 个")
	settled(tt, false)
	fuseTicks(a, 10)
	if f.split == nil || !slices.Equal(fuseSlotIDs(f.split.slots), []uint32{r.ID, f.slots[0].ID}) {
		t.Fatal("右键的那扇应排在最左", f.split)
	}
	if err := tt.RightClick("横排 · Claude、Cursor"); err != nil {
		t.Fatal(err, tt.Texts())
	}
	if menu := tt.Menu(); slices.Contains(menu, "横排…") || !slices.Contains(menu, "拆开横排") {
		t.Fatal("横排着时只给「拆开横排」", menu)
	}
}

func TestFuseOverviewArrangeAdjust(t *testing.T) {
	a, h := splitTestApp(t)
	fuseAddWin(a, h, 9, 44, "Alma", fuseWinC)
	a.fuseEnterTarget()
	fuseTicks(a, fuseSettleTicks)
	f := a.fuse
	tt := ui.NewTester(a.fuseFrameView, 1080, 675)
	settled(tt, false)
	click := func(label string) {
		t.Helper()
		if err := tt.Click(label); err != nil {
			t.Fatal(err, tt.Texts())
		}
		settled(tt, false)
	}
	click("窗口总览")
	click("横排")
	click("Cursor · 空闲 · ⌘1")
	if tt.HasText("横排预览") {
		t.Fatal("只选一扇不出预览")
	}
	click("Claude · 空闲 · ⌘2")
	click("Alma · 空闲 · ⌘3")
	v := f.overview
	drag := func(label string, dx float32) {
		t.Helper()
		r, ok := tt.Find(label)
		if !ok {
			t.Fatal(label, tt.Texts())
		}
		x, y := r.X+r.W/2, r.Y+r.H/2
		tt.Press(x, y)
		tt.Move(x+dx/2, y)
		tt.Frame()
		tt.Move(x+dx, y)
		tt.Frame()
		tt.Release(x+dx, y)
		settled(tt, false)
	}
	drag("移动 Alma", -310)
	want := []uint32{7, 9, 8}
	if !slices.Equal(fuseSlotIDs(v.picks), want) {
		t.Fatal("拖动应只改横排预览的顺序", fuseSlotIDs(v.picks), tt.Texts())
	}
	drag("调宽 Cursor", 200)
	if got := v.plan.shares[1] * v.planWidth; got < 359.99 || got > 360.01 {
		t.Fatal("达到相邻应用下限应停住", got, tt.Texts())
	}
	click("等分")
	if !slices.Equal(v.plan.shares, fuseEqualShares(3)) {
		t.Fatal("未恢复等分", v.plan.shares)
	}
	drag("调宽 Cursor", 50)
	if v.plan.shares[0] <= v.plan.shares[2] || h.wins[7].win.Frame != f.stage || f.split != nil {
		t.Fatal("预览只调相邻两扇，不能提前移窗", v.plan.shares, h.wins[7].win.Frame)
	}
	before := slices.Clone(v.plan.shares)
	tourShot(t, tt, "fuse-arrange-adjust")
	h.wins[9].minW = 1600
	click("横排 3 个")
	fuseTicks(a, 8)
	if f.overview != v || !v.selecting || !slices.Equal(fuseSlotIDs(v.picks), want) || !slices.Equal(v.plan.shares, before) || f.split != nil {
		t.Fatal("失败后应保留预览、顺序和宽度", f.split, v.plan)
	}
	h.wins[9].minW = 0
	click("横排 3 个")
	fuseTicks(a, 8)
	if f.overview != nil || f.split == nil || !slices.Equal(fuseSlotIDs(f.split.slots), want) || !slices.Equal(f.split.shares, before) || f.split.frames[0].W <= f.split.frames[2].W {
		t.Fatal("重试应按预览落位", f.split)
	}
}

func TestFuseOverviewArrangeMixedMinimum(t *testing.T) {
	v := &fuseOverview{selecting: true, picks: []*fuseSlot{{}, {own: &fuseOwn{}}, {}}}
	v.arrangePreview(1032)
	if v.planWidth != 1020 || v.plan.shares[1]*v.planWidth != 300 || v.plan.shares[0]*v.planWidth != 360 {
		t.Fatal("应用和笔记应按各自的最小宽度分配", v.planWidth, v.plan.shares)
	}
}
