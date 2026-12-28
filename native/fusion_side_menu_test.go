package main

import (
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/egoist/mygo"
	"github.com/egoist/mygo/ui"

	"github.com/toskr/native/internal/store"
)

var sideMenu = []string{"刷新颜色", "-", "窗口总览", "焦点模式", "最大化外框", "-", "加入窗口…", "封存当前现场", "-", "融合设置…", "退出融合"}

// 两侧栏的空白处：右键出同一份菜单，「刷新颜色」当场重取当前窗口、其余的换到时再取；右键不算拖动、不算双击最大化。
func TestFuseSideMenuBlank(t *testing.T) {
	a, h := splitTestApp(t)
	f := a.fuse
	h.tintOK = true
	rail := ui.NewTester(a.fuseFrameView, f.frame.Width, f.frame.Height)
	settled(rail, false)
	spine, _ := spineTester(a)
	for _, x := range []struct {
		name string
		tt   *ui.Tester
		x, y float32
		tint ui.Color
	}{
		{"左栏", rail, fuseRailW / 2, float32(f.frame.Height) - 130, ui.RGB(30, 90, 160)},
		{"侧脊", spine, fuseSpineW / 2, float32(f.frame.Height) - 30, ui.RGB(200, 60, 40)},
	} {
		h.tint = x.tint
		n, frame, other := h.tints, f.frame, f.slots[slices.IndexFunc(f.slots, func(s *fuseSlot) bool { return s != f.cur })]
		other.stale, a.hudKind, a.hudText = false, "", ""
		x.tt.RightClickAt(x.x, x.y)
		x.tt.RightClickAt(x.x, x.y)
		if got := x.tt.Menu(); !slices.Equal(got, sideMenu) {
			t.Fatalf("%s %q", x.name, got)
		}
		if f.resize != nil || f.frame != frame {
			t.Fatal(x.name, "右键不该拖动或缩放外框")
		}
		if err := x.tt.ChooseMenuItem("刷新颜色"); err != nil {
			t.Fatal(err)
		}
		settled(x.tt, false)
		if h.tints != n+1 || f.cur.tint != h.tint || !other.stale {
			t.Fatalf("%s：取了 %d 次 颜色 %v 另一扇过期=%v", x.name, h.tints-n, f.cur.tint, other.stale)
		}
		if a.hudKind != "ok" || a.hudText != "颜色已刷新" {
			t.Fatal(x.name, a.hudKind, a.hudText)
		}
	}

	choose := func(item string) {
		t.Helper()
		settled(rail, false)
		rail.RightClickAt(fuseRailW/2, float32(f.frame.Height)-130)
		if err := rail.ChooseMenuItem(item); err != nil {
			t.Fatal(err, rail.Menu())
		}
		settled(rail, false)
	}
	fuseAddWin(a, h, 9, 42, "Cursor", fuseWinC)
	choose("加入窗口…")
	if a.batch == nil || a.batch.parent != f || !f.open {
		t.Fatal("应展开选窗页", a.batch, a.hudText)
	}
	a.fuseBatchCancel()
	a.fuseSetOpen(false)
	choose("窗口总览")
	if f.overview == nil {
		t.Fatal("应打开总览")
	}
	choose("收起总览")
	if f.overview != nil {
		t.Fatal("应收起总览")
	}
	choose("焦点模式")
	if f.focus == nil {
		t.Fatal("应进焦点模式", a.hudText)
	}
	choose("退出焦点模式")
	if f.focus != nil {
		t.Fatal("应退出焦点模式")
	}
	choose("退出融合")
	if a.fuse != nil {
		t.Fatal("应退出融合")
	}
}

// 侧脊每一格先给自己的动作，最后一项都是「刷新颜色」。
func TestFuseSideMenuCells(t *testing.T) {
	a, tt := cardTestApp(t)
	f := a.fuse
	sec := a.store.Sections()[slices.IndexFunc(a.store.Sections(), func(s store.Section) bool { return s.Name == "超时排查" })].ID
	a.fuseSetFolder(f.cur.Bundle, sec)
	settled(tt, false)
	open := func(cell string) []string {
		t.Helper()
		settled(tt, false)
		if err := tt.RightClick(cell); err != nil {
			t.Fatal(err, tt.Texts())
		}
		return tt.Menu()
	}
	full, tail := "在完整面板里打开", []string{"-", "刷新颜色"}
	for _, x := range []struct {
		cell string
		want []string
	}{
		{"打开 Toskr", nil},
		{"当前窗口的融合工具", []string{"新建规则…"}},
		{"打开封存的现场", []string{"封存当前现场", "管理现场…"}},
		{"打开剪贴板", []string{full, "暂停记录剪贴板"}},
		{"打开笔记", []string{"新建笔记", full}},
		{"打开任务", []string{full}},
		{"打开收件箱", []string{full}},
		{"打开笔记文件夹 · 超时排查", []string{full}},
	} {
		want := sideMenu
		if x.want != nil {
			want = append(slices.Clone(x.want), tail...)
		}
		if got := open(x.cell); !slices.Equal(got, want) {
			t.Fatalf("%s：%q", x.cell, got)
		}
		tt.CloseMenu()
	}
	pick := func(cell string, path ...string) {
		t.Helper()
		open(cell)
		if err := tt.ChooseMenuItem(path...); err != nil {
			t.Fatal(err, tt.Menu())
		}
		settled(tt, false)
	}
	pick("打开剪贴板", "暂停记录剪贴板", "暂停 30 分钟")
	if got := a.store.Settings().ClipPauseUntil; !got.Equal(a.now().Add(30 * time.Minute)) {
		t.Fatal("应暂停 30 分钟", got)
	}
	if got := open("打开剪贴板"); !slices.Contains(got, "恢复记录剪贴板") || slices.Contains(got, "暂停记录剪贴板") {
		t.Fatal(got)
	}
	tt.CloseMenu()
	pick("打开剪贴板", "恢复记录剪贴板")
	if a.now().Before(a.store.Settings().ClipPauseUntil) {
		t.Fatal("应恢复")
	}
	for _, x := range []struct {
		cell   string
		page   int
		filter string
	}{{"打开剪贴板", pageClip, ""}, {"打开任务", pageTasks, ""}, {"打开笔记文件夹 · 超时排查", pageNotes, sec}} {
		pick(x.cell, full)
		if !f.open || f.cardOn() || a.page != x.page || a.noteFilter != x.filter {
			t.Fatalf("%s：展开=%v 卡片=%v 页=%d 筛选=%q", x.cell, f.open, f.cardOn(), a.page, a.noteFilter)
		}
		a.fuseSetOpen(false)
	}
	pick("当前窗口的融合工具", "新建规则…")
	if !f.open || !f.tools.visible || !f.tools.creating {
		t.Fatal("应打开新建规则")
	}
}

// 左栏图标自己的菜单最后也有「刷新颜色」：点的是别的窗口那格时，那扇的颜色作废，换到它时再取。
func TestFuseSideMenuIcons(t *testing.T) {
	a, h := splitTestApp(t)
	f := a.fuse
	h.tintOK = true
	fuseAddWin(a, h, 9, 42, "Cursor", fuseWinC)
	a.fuseEnterTarget()
	fuseTicks(a, fuseSettleTicks)
	tt := ui.NewTester(a.fuseFrameView, f.frame.Width, f.frame.Height)
	settled(tt, false)
	for _, s := range f.slots {
		s.stale = false
	}
	for _, label := range []string{"Cursor · 2 个窗口 · 空闲", "Claude · 空闲"} { // 叠着几扇的、单扇的
		settled(tt, false)
		n := h.tints
		if err := tt.RightClick(label); err != nil {
			t.Fatal(err, tt.Texts())
		}
		if m := tt.Menu(); !slices.Equal(m[len(m)-2:], []string{"-", "刷新颜色"}) {
			t.Fatal(label, m)
		}
		if err := tt.ChooseMenuItem("刷新颜色"); err != nil {
			t.Fatal(err)
		}
		tt.Frame()
		if h.tints != n+1 {
			t.Fatal(label, "应重取当前窗口的颜色", h.tints-n)
		}
	}
	for _, s := range f.slots {
		if s.stale == (s == f.cur) {
			t.Fatalf("%s 窗口 %d 过期=%v", s.Bundle, s.ID, s.stale)
		}
	}
}

// 菜单开着时光标停在「Toskr」上不展开面板（展开会换掉挂菜单的格子，选的那项送不到）；关掉后把键盘还给停靠的应用。
func TestFuseSideMenuHold(t *testing.T) {
	a, _, now, tracking, ended := fuseMenuTestApp(t)
	k := fakeKeyback(t)
	a.fuseSetOpen(false)
	f := a.fuse
	tt, _ := spineTester(a)
	slot := a.fusePanelBounds()
	fuseCursor = func() mygo.Point { return mygo.Point{X: slot.X + slot.Width/2, Y: slot.Y + 20} }
	f.waitLeave = false
	*tracking = true
	if err := tt.RightClick("打开任务"); err != nil {
		t.Fatal(err)
	}
	k.keyed = true
	*now = now.Add(5 * time.Second)
	fuseTicks(a, fuseHoverTicks+2)
	if f.open || !f.railMenu || k.handed != 0 {
		t.Fatalf("菜单开着：展开=%v 待交还=%v 交还 %d 次", f.open, f.railMenu, k.handed)
	}
	*tracking, *ended = false, *now
	fuseCursor = func() mygo.Point { return mygo.Point{X: -5000, Y: -5000} }
	*now = now.Add(2 * fuseMenuGrace)
	fuseTicks(a, 2)
	if f.railMenu || k.handed != 1 || k.blinks != 0 {
		t.Fatalf("菜单关了：待交还=%v 交还 %d 次 藏 %d 次", f.railMenu, k.handed, k.blinks)
	}
	// 卡片开着时面板要用键盘，不还
	f.card.icon, k.keyed, f.railMenu = "list-todo", true, true
	if a.fuseRailMenuTick(f); f.railMenu || k.handed != 1 {
		t.Fatal("卡片开着不该交还", k.handed)
	}
}

// 下班那一格：写日报、改时间，中英文。
func TestFuseSideMenuOffwork(t *testing.T) {
	d := offworkApp(t)
	cell := func() string { day, _ := d.offworkToday(); return day.leftText() }
	if err := d.spine.RightClick(cell()); err != nil {
		t.Fatal(err, d.spine.Texts())
	}
	if got := d.spine.Menu(); !slices.Equal(got, []string{"写日报", "下班时间设置…", "-", "刷新颜色"}) {
		t.Fatal(got)
	}
	if err := d.spine.ChooseMenuItem("下班时间设置…"); err != nil {
		t.Fatal(err)
	}
	settled(d.spine, false)
	if d.setJump != "融合" || d.setLit == nil || d.setLit.title != "下班倒计时" {
		t.Fatal("应打开设置里的下班倒计时", d.setJump, d.setLit)
	}
	setLanguage("en", nil)
	t.Cleanup(func() { setLanguage("zh", nil) })
	settled(d.spine, false)
	if err := d.spine.RightClick(cell()); err != nil {
		t.Fatal(err, d.spine.Texts())
	}
	checkEnglish(t, "下班格", menuLabels(d.spine))
}

func TestFuseSideMenuEnglish(t *testing.T) {
	a, _ := cardTestApp(t)
	setLanguage("en", nil)
	t.Cleanup(func() { setLanguage("zh", nil) })
	tt, _ := spineTester(a)
	all := ""
	for _, cell := range []string{"Open Toskr", "Fusion tools for this window", "Open scenes", "Open clipboard", "Open notes", "Open tasks", "Open inbox"} {
		settled(tt, false)
		if err := tt.RightClick(cell); err != nil {
			t.Fatal(err, tt.Texts())
		}
		l := menuLabels(tt)
		checkEnglish(t, cell, l)
		if !slices.Contains(l, "Refresh colors") {
			t.Fatal(cell, l)
		}
		all += strings.Join(l, "|")
		tt.CloseMenu()
	}
	for _, s := range []string{"Maximize frame", "Fusion settings…", "Open in full panel", "New rule…", "Pause clipboard recording"} {
		if !strings.Contains(all, s) {
			t.Fatal(s, all)
		}
	}
}
