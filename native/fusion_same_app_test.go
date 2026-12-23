package main

import (
	"image"
	"image/color"
	"image/draw"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/egoist/mygo"
	"github.com/egoist/mygo/ui"

	"github.com/toskr/native/internal/macos"
)

// sameAppTest：融合里有 Cursor 的两扇（7 main.go、8 第二个项目）和 Claude（9，当前）。
func sameAppTest(t *testing.T) (*app, *fakeFuseHost, *time.Time, *ui.Tester) {
	t.Helper()
	a, _, h, now := fuseTestApp(t)
	a.appIcons["com.example.cursor"], a.appIcons["com.example.claude"] = brandIcon("cursor"), brandIcon("claude")
	a.fuseEnterTarget()
	fuseAddWin(a, h, 8, 42, "Cursor", fuseWinB)
	h.wins[8].win.Title = "第二个项目"
	a.fuseEnterTarget()
	fuseAddWin(a, h, 9, 43, "Claude", fuseWinC)
	a.fuseEnterTarget()
	fuseTicks(a, fuseSettleTicks)
	tt := ui.NewTester(a.fuseFrameView, 900, 560)
	settled(tt, false)
	return a, h, now, tt
}

// sameAppHover：指针停在左栏 label 那一格上，等悬停列表出来。
func sameAppHover(t *testing.T, a *app, tt *ui.Tester, now *time.Time, label string) {
	t.Helper()
	f := a.fuse
	r, ok := tt.Find(label)
	if !ok {
		t.Fatalf("没找到 %s：%v", label, tt.Texts())
	}
	x, y := r.X+r.W/2, r.Y+r.H/2
	fuseCursor = func() mygo.Point { return mygo.Point{X: f.frame.X + int(x), Y: f.frame.Y + int(y)} }
	tt.Move(x, y)
	tt.Frame()
	*now = now.Add(400 * time.Millisecond)
	a.fuseTick()
	settled(tt, false)
}

// 同一应用的几扇独立窗口在左栏合成一格（用户 2026-12-23）：点它回到最近用过的那扇，⌘N 在几扇间轮换，
// 换当前窗口时格子不重新进场；给其中一扇换了分类就单独成格。
func TestFuseSameAppCell(t *testing.T) {
	a, _, _, tt := sameAppTest(t)
	f := a.fuse
	items := f.railItems()
	if len(items) != 2 || !items[0].stacked() || len(items[0].slots) != 2 || items[1].stacked() {
		t.Fatalf("应是 [Cursor×2, Claude]：%d 格", len(items))
	}
	key := items[0].key()
	a.fuseSwitch(f.slots[0])
	a.fuseSwitch(f.slots[2])
	fuseTicks(a, fuseSettleTicks)
	settled(tt, false)
	mustClick(t, tt, "Cursor · 2 个窗口 · 空闲")
	tt.Frame()
	if f.cur.ID != 7 {
		t.Fatalf("点一下应回到最近用过的那扇：%d", f.cur.ID)
	}
	for i, want := range []uint32{8, 7, 8} {
		a.fuseNumber(0)
		if f.cur.ID != want || f.railItems()[0].key() != key {
			t.Fatalf("第 %d 次 ⌘1 应换到 %d：当前 %d 标识 %s", i+1, want, f.cur.ID, f.railItems()[0].key())
		}
	}
	a.fuseNumber(1)
	if f.cur.ID != 9 {
		t.Fatalf("⌘2 是第二格：%d", f.cur.ID)
	}
	f.slots[0].away = true
	if lead := f.railItems()[0].lead(f.cur); lead.ID != 8 {
		t.Fatalf("在屏上的优先：%d", lead.ID)
	}
	f.slots[0].away = false

	f.slots = []*fuseSlot{f.slots[0], f.slots[2], f.slots[1]} // 两扇 Cursor 中间隔着 Claude
	var got []uint32
	for range 3 {
		a.fuseNextApp()
		got = append(got, f.cur.ID)
	}
	if !slices.Equal(got, []uint32{7, 8, 9}) {
		t.Fatalf("下一个应用按左栏的格走，不来回跳：%v", got)
	}
	f.slots = []*fuseSlot{f.slots[0], f.slots[2], f.slots[1]}
	f.slots[1].group = "浏览"
	if got := f.railItems(); len(got) != 3 || got[0].stacked() {
		t.Fatalf("分类不同的各占一格：%d 格", len(got))
	}
}

// 悬停列出每一扇：最小化的也在；标出哪一扇要处理；点一扇切过去；融合外的窗口点了是加进来，不顶掉谁。
func TestFuseSameAppList(t *testing.T) {
	a, h, now, tt := sameAppTest(t)
	f := a.fuse
	h.wins[7].hidden = true // 最小化
	fuseTicks(a, fuseLostTicks+2)
	h.add(macos.Win{ID: 20, PID: 42, App: "Cursor", Bundle: "com.example.cursor", Title: "融合外的项目", Frame: fuseWinB})
	_ = h.Raise(9)
	fuseTicks(a, 2)
	f.slots[1].claudeTasks = 2 // 有后台任务时也照样列窗口
	settled(tt, false)
	cell := "Cursor · 2 个窗口 · 运行中 · 2 个后台命令"
	sameAppHover(t, a, tt, now, cell)
	p := f.preview
	if p == nil || len(p.rows) != 3 || p.rows[0].ID != 8 || p.rows[1].ID != 7 || p.rows[2].ID != 20 {
		t.Fatalf("应列出三扇，融合里的在前：%+v", p)
	}
	for _, want := range []string{"第二个项目 · 已融合 · 运行中 · 2 个后台命令", "融合外的项目 · 加入融合"} {
		if _, ok := tt.Find(want); !ok {
			t.Fatalf("没有「%s」：%v", want, tt.Texts())
		}
	}
	if !slices.ContainsFunc(tt.Texts(), func(s string) bool { return strings.HasPrefix(s, "main.go · ") && strings.Contains(s, "已融合") }) {
		t.Fatalf("最小化的那扇也要在：%v", tt.Texts())
	}
	tourShot(t, tt, "same-app-list")
	mustClick(t, tt, "第二个项目 · 已融合 · 运行中 · 2 个后台命令")
	tt.Frame()
	if f.cur.ID != 8 {
		t.Fatalf("点一扇应切过去：%d", f.cur.ID)
	}
	fuseTicks(a, fuseSettleTicks)
	settled(tt, false)
	sameAppHover(t, a, tt, now, cell)
	mustClick(t, tt, "融合外的项目 · 加入融合")
	tt.Frame()
	if len(f.slots) != 4 || !f.has(20) || !f.has(7) || !f.has(8) {
		t.Fatalf("应加进来、原来的都在：%v", fuseIDs(f))
	}
}

// 私密应用：格子和列表都不露标题。
func TestFuseSameAppPrivate(t *testing.T) {
	a, _, now, tt := sameAppTest(t)
	st := a.store.Settings()
	st.PrivateApps = []string{"com.example.cursor"}
	a.store.SetSettings(st)
	a.fuseTick()
	settled(tt, false)
	sameAppHover(t, a, tt, now, "私密窗口 · 2 个窗口 · 空闲")
	if p := a.fuse.preview; p == nil || len(p.rows) != 2 || !tt.HasText("私密窗口 1 · 已融合") {
		t.Fatalf("私密应用也要能选窗口：%v", tt.Texts())
	}
	if tt.HasText("main.go") || tt.HasText("第二个项目") {
		t.Fatalf("不能露出标题：%v", tt.Texts())
	}
	for _, r := range a.fuse.preview.rows {
		if !r.cover {
			t.Fatalf("遮着的窗口不该取图：%d", r.ID)
		}
	}
	tourShot(t, tt, "same-app-private")
	tt.Move(300, 90) // 移到列表上：不是停在图标上看名字，标题也遮着
	settled(tt, false)
	if _, ok := tt.Find("Cursor"); ok || a.fuse.preview == nil {
		t.Fatalf("列表标题不该露出应用名：%v", tt.Texts())
	}
}

// 拖出外框：整格移除，一次撤销全部放回。拖到舞台：当前就是这个应用时，另一扇去横排。
func TestFuseSameAppDrag(t *testing.T) {
	a, h, _, tt := sameAppTest(t)
	f := a.fuse
	a.fuseSwitch(f.slots[1])
	fuseTicks(a, fuseSettleTicks)
	settled(tt, false)
	const cell = "Cursor · 2 个窗口 · 空闲"
	for _, dark := range []bool{false, true} {
		for _, en := range []bool{false, true} {
			langEN.Store(en)
			box := fuseRailRemoveBox(f, ui.Point{X: -12, Y: 43}, 2)
			pill := ui.NewTester(func(c *ui.Context) { a.fuseRailRemoveView(c, f.slots[0], 2) }, box.Width, box.Height)
			settled(pill, dark)
			if r, ok := pill.Find(map[bool]string{false: "移除 2 扇", true: "Remove 2"}[en]); !ok || r.X < 8 || r.X+r.W > float32(box.Width)-8 {
				t.Fatalf("提示应写扇数、放得下：%v %v", r, pill.Texts())
			}
			if dir := os.Getenv("TOSKR_SHOT_DIR"); dir != "" {
				save(t, filepath.Join(dir, "same-app-remove-"+map[bool]string{false: "zh", true: "en"}[en]+map[bool]string{false: "-light", true: "-dark"}[dark]+".png"), pill.Image())
			}
			langEN.Store(false)
		}
	}
	dragRailTo(t, tt, cell, -16, 88)
	tt.Release(-16, 88)
	tt.Frame()
	if !slices.Equal(fuseIDs(f), []uint32{9}) || h.wins[7].win.Frame != fuseTestOrigin || h.wins[8].win.Frame != fuseWinB || !strings.Contains(a.hudText, "Cursor 的 2 个窗口") {
		t.Fatalf("应整格移除、各回原位：%v %q", fuseIDs(f), a.hudText)
	}
	a.hudUndo()
	if !slices.Equal(fuseIDs(f), []uint32{7, 8, 9}) || f.cur.ID != 8 || h.wins[7].win.Frame != f.stage || h.wins[8].win.Frame != f.stage {
		t.Fatalf("一次撤销应全部放回、顺序和当前窗口不变：%v 当前 %d", fuseIDs(f), f.cur.ID)
	}
	fuseTicks(a, fuseSettleTicks)
	settled(tt, false)
	dragRailTo(t, tt, cell, 700, 200)
	tourShot(t, tt, "same-app-drag")
	tt.Release(700, 200)
	tt.Frame()
	fuseTicks(a, fuseSettleTicks)
	if f.split == nil || !slices.Equal(fuseSplitIDs(f.split), []uint32{8, 7}) {
		t.Fatalf("应是当前这扇和另一扇横排：%v", f.split)
	}
}

// 融合里只有这个应用的几扇：整格移除就退出融合，撤销恢复整份。
func TestFuseSameAppRemoveAll(t *testing.T) {
	a, _, _, tt := sameAppTest(t)
	f := a.fuse
	a.fuseDetachByUser(f.slots[2])
	settled(tt, false)
	if err := tt.RightClick("Cursor · 2 个窗口 · 空闲"); err != nil {
		t.Fatal(err)
	}
	if got := tt.Menu(); !slices.Equal(got[:3], []string{"main.go", "第二个项目", "-"}) {
		t.Fatalf("菜单最上面应列出各扇：%v", got)
	}
	if err := tt.ChooseMenuItem("移除", "全部移除"); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	if a.fuse != nil || a.hudUndo == nil {
		t.Fatal("都移走了应退出融合，并能撤销")
	}
}

func TestFuseSameAppShots(t *testing.T) {
	a, _, _, tt := sameAppTest(t)
	f := a.fuse
	tourShot(t, tt, "same-app-rail")
	a.fuseSwitch(f.slots[0])
	fuseTicks(a, fuseSettleTicks)
	f.slots[1].claudeTasks = 1
	tourShot(t, tt, "same-app-current")
	f.showNumbers = true
	settled(tt, false)
	if !tt.HasText("1") || tt.HasText("3") {
		t.Fatalf("按住 ⌘ 时显示编号，不显示扇数：%v", tt.Texts())
	}
	tourShot(t, tt, "same-app-numbers")
}

// 几扇里有等你确认的：点这一格、从别处按它的 ⌘ 数字都直接到那扇，不去最近用过的那扇；已经在用时 ⌘ 数字照旧逐扇轮换。
func TestFuseSameAppAsk(t *testing.T) {
	a, _, _, tt := sameAppTest(t)
	f := a.fuse
	ask := func(id uint32) {
		f.agents.owner = map[int32]int32{421: 42}
		f.agents.sess = map[string]*fuseSess{"claude:x": {pid: 421, state: fuseAsk, bound: true, window: id}}
		settled(tt, false)
	}
	const cell = "Cursor · 2 个窗口 · 等你确认"
	ask(7) // 最近用过的是 8
	mustClick(t, tt, cell)
	tt.Frame()
	if f.cur.ID != 7 {
		t.Fatalf("应到等确认的那扇：%d", f.cur.ID)
	}
	a.fuseSwitch(f.slots[2])
	a.fuseNumber(0)
	if f.cur.ID != 7 {
		t.Fatalf("⌘1 也到等确认的那扇：%d", f.cur.ID)
	}
	a.fuseNumber(0)
	if f.cur.ID != 8 {
		t.Fatalf("已经在用时 ⌘1 换到下一扇：%d", f.cur.ID)
	}
	fuseTicks(a, fuseSettleTicks)
	settled(tt, false)
	mustClick(t, tt, cell) // 正在用 8，等确认的是 7：点一下过去
	tt.Frame()
	if f.cur.ID != 7 {
		t.Fatalf("在用同一应用的另一扇时，点一下也应过去：%d", f.cur.ID)
	}
	fuseTicks(a, fuseSettleTicks)
	settled(tt, false)
	mustClick(t, tt, cell)
	tt.Frame()
	if f.cur.ID != 7 {
		t.Fatalf("正看着等确认的那扇时不换：%d", f.cur.ID)
	}

	// 没有等确认的：去做完了还没看的那扇；两种都有时先去等确认的
	a.fuseSwitch(f.slotOf(8))
	a.fuseSwitch(f.slotOf(9))
	f.agents.sess = map[string]*fuseSess{"claude:x": {pid: 421, state: fuseDone, bound: true, window: 7}}
	if to := f.railPick(f.railItems()[0]); to.ID != 7 {
		t.Fatalf("应去做完了还没看的那扇：%d", to.ID)
	}
	f.agents.sess["claude:y"] = &fuseSess{pid: 421, state: fuseAsk, bound: true, window: 8}
	if to := f.railPick(f.railItems()[0]); to.ID != 8 {
		t.Fatalf("等确认的在前：%d", to.ID)
	}
	f.agents.sess = map[string]*fuseSess{"claude:x": {pid: 421, state: fuseRun, bound: true, window: 7}}
	if to := f.railPick(f.railItems()[0]); to.ID != 8 {
		t.Fatalf("还在跑的不算，回到最近用过的：%d", to.ID)
	}
}

// 从悬停列表里把一扇拖到舞台：指定的那扇去横排。没拖出列表、拖到左栏、按 Esc 都不动；拖动不算点击；
// 当前窗口和不在屏上的不能拖。
func TestFuseListDrag(t *testing.T) {
	a, h, now, tt := sameAppTest(t)
	f := a.fuse
	fuseAddWin(a, h, 10, 42, "Cursor", fuseWinB)
	h.wins[10].win.Title = "第三个项目"
	a.fuseEnterTarget()
	a.fuseSwitch(f.slotOf(9))
	fuseTicks(a, fuseSettleTicks)
	settled(tt, false)
	const cell, row = "Cursor · 3 个窗口 · 空闲", "main.go · 已融合"
	hover := func() {
		t.Helper()
		sameAppHover(t, a, tt, now, cell)
		if f.preview == nil || len(f.preview.rows) != 3 {
			t.Fatalf("应列出三扇：%v", tt.Texts())
		}
		f.preview.capture = true
		img := image.NewRGBA(image.Rect(0, 0, 92, 54))
		draw.Draw(img, img.Bounds(), image.NewUniform(color.RGBA{60, 120, 220, 255}), image.Point{}, draw.Src)
		for i := range f.preview.rows {
			f.preview.rows[i].thumb = ui.NewBitmap(img)
		}
		settled(tt, false)
	}
	still := func(when string) {
		t.Helper()
		tt.Frame()
		if f.split != nil || f.railDrag != nil || f.cur.ID != 9 || !slices.Equal(fuseIDs(f), []uint32{7, 8, 10, 9}) {
			t.Fatalf("%s：不该动 横排=%v 拖动=%v 当前=%d %v", when, f.split, f.railDrag, f.cur.ID, fuseIDs(f))
		}
	}

	hover()
	tourShot(t, tt, "list-drag-ready")
	dragRailTo(t, tt, row, 200, 120)
	if f.railDrag == nil || f.railDrag.out || tt.HasText("松开放在") {
		t.Fatalf("还在列表上时不出落点：%v", tt.Texts())
	}
	tourShot(t, tt, "list-drag-lift")
	tt.Release(200, 120)
	still("没拖出列表")
	if f.preview == nil {
		t.Fatal("没拖出列表就松手，列表应还在")
	}

	dragRailTo(t, tt, row, 700, 300)
	fuseTicks(a, 3) // 指针早就不在列表上了，拖动期间列表不能关，否则拖动会断
	tt.Frame()
	if f.preview == nil || !tt.HasText("松开放在右侧") {
		t.Fatalf("拖出列表后应出落点：%v", tt.Texts())
	}
	tourShot(t, tt, "list-drag-right")
	for i := range f.preview.rows { // 没有屏幕录制授权：拿起的是应用图标
		f.preview.rows[i].thumb = nil
	}
	tourShot(t, tt, "list-drag-icon")
	tt.Move(20, 300)
	tt.Frame()
	tt.Release(20, 300)
	still("拖到左栏")
	if f.preview != nil {
		t.Fatal("松手后列表应收起")
	}

	hover()
	dragRailTo(t, tt, row, 700, 300)
	tt.Key(0, ui.KeyEscape)
	tt.Frame()
	tt.Release(700, 300)
	still("按了 Esc")

	hover()
	dragRailTo(t, tt, row, 700, 300)
	tt.Move(130, 300) // 列表原来盖着的左半边也能放
	tt.Frame()
	if !tt.HasText("松开放在左侧") {
		t.Fatalf("列表让开后左侧也能放：%v", tt.Texts())
	}
	tt.Release(130, 300)
	tt.Frame()
	fuseTicks(a, fuseSettleTicks)
	if f.split == nil || !slices.Equal(fuseSplitIDs(f.split), []uint32{7, 9}) || f.preview != nil || f.railDrag != nil {
		t.Fatalf("应是选的那扇和当前窗口横排：%v", f.split)
	}
}

// 收起的横排页里的那扇不能从列表里单独拖走：页还在，点它恢复整页。
func TestFuseListDragParkedPage(t *testing.T) {
	a, h, now, tt := sameAppTest(t)
	f := a.fuse
	fuseAddWin(a, h, 10, 44, "Notes", fuseWinB)
	a.fuseEnterTarget()
	fuseTicks(a, fuseSettleTicks)
	a.fusePlaceSplit(f, fuseSplitAt(f.slotOf(7), f.slotOf(9), .5, false), f.slotOf(7), nil)
	fuseTicks(a, fuseSettleTicks)
	a.fuseSwitch(f.slotOf(10))
	fuseTicks(a, fuseSettleTicks)
	settled(tt, false)
	if len(f.pages) != 1 {
		t.Fatal("准备：7 和 9 应收成一页")
	}
	sameAppHover(t, a, tt, now, "Cursor · 第二个项目 · 空闲")
	dragRailTo(t, tt, "main.go · 已融合", 700, 300)
	if f.railDrag != nil {
		t.Fatal("页里的窗口不能拖")
	}
	tt.Release(700, 300)
	tt.Frame()
	if len(f.pages) != 1 || f.split != nil || f.cur.ID != 10 {
		t.Fatalf("页应还在：%d 页 当前 %d", len(f.pages), f.cur.ID)
	}
}

// 从列表移除横排里的一扇（正横排着的、收起的那页里的）：横排结束，另一扇留下，移除的放回原位。
func TestFuseListRemoveFromPage(t *testing.T) {
	for _, parked := range []bool{false, true} {
		a, h, now, tt := sameAppTest(t)
		f := a.fuse
		fuseAddWin(a, h, 10, 44, "Notes", fuseWinB)
		a.fuseEnterTarget()
		fuseTicks(a, fuseSettleTicks)
		a.fusePlaceSplit(f, fuseSplitAt(f.slotOf(7), f.slotOf(9), .5, false), f.slotOf(9), nil)
		fuseTicks(a, fuseSettleTicks)
		cur := uint32(9)
		if parked {
			cur = 10
			a.fuseSwitch(f.slotOf(10))
			fuseTicks(a, fuseSettleTicks)
		}
		settled(tt, false)
		if parked != (len(f.pages) == 1) || parked == (f.split != nil) {
			t.Fatalf("准备：收起=%v 页=%d 横排=%v", parked, len(f.pages), f.split)
		}
		sameAppHover(t, a, tt, now, "Cursor · 第二个项目 · 空闲")
		r, ok := tt.Find("main.go · 已融合")
		if !ok {
			t.Fatalf("列表里没有 main.go：%v", tt.Texts())
		}
		tt.Move(r.X+r.W/2, r.Y+r.H/2)
		settled(tt, false)
		mustClick(t, tt, "从融合移除")
		tt.Frame()
		fuseTicks(a, fuseSettleTicks)
		if !slices.Equal(fuseIDs(f), []uint32{8, 9, 10}) || f.split != nil || len(f.pages) != 0 || f.cur.ID != cur || h.wins[7].win.Frame != fuseTestOrigin || h.wins[cur].win.Frame != f.stage {
			t.Fatalf("收起=%v：%v 横排=%v 页=%d 当前 %d", parked, fuseIDs(f), f.split, len(f.pages), f.cur.ID)
		}
	}
}

// 恢复清单写不下来：不加入，以前没放回去的原位也不能丢。
func TestFuseTakeInKeepsOwed(t *testing.T) {
	a, h, _, _ := sameAppTest(t)
	w := macos.Win{ID: 20, PID: 42, App: "Cursor", Bundle: "com.example.cursor", Title: "融合外的项目", Frame: fuseWinB}
	h.add(w)
	home := fuseDock{ID: 20, PID: 42, Origin: fuseWinC}
	a.fuseOwed = []fuseDock{home}
	old := fuseRestorePath
	t.Cleanup(func() { fuseRestorePath = old })
	fuseRestorePath = func() string { return t.TempDir() + "/没有/restore.json" }
	if a.fuseTakeIn(a.fuse, fusePreviewRow{Win: w}.slot()) || a.fuse.has(20) {
		t.Fatal("清单没写成时不该加入")
	}
	if len(a.fuseOwed) != 1 || a.fuseOwed[0].ID != 20 || a.fuseOwed[0].Origin != fuseWinC {
		t.Fatalf("欠着的原位丢了：%+v", a.fuseOwed)
	}
}

// 列表里不能拖的：当前窗口、不在屏上的、融合外又收在台前调度左侧的。
func TestFuseListDragOnlyOnStage(t *testing.T) {
	a, h, now, tt := sameAppTest(t)
	f := a.fuse
	a.fuseSwitch(f.slotOf(8))
	h.wins[7].hidden = true
	fuseTicks(a, fuseLostTicks+2)
	h.add(macos.Win{ID: 20, PID: 42, App: "Cursor", Bundle: "com.example.cursor", Title: "融合外的项目", Frame: fuseWinB})
	h.wins[20].shelf = &macos.Rect{X: 10, Y: 300, W: 120, H: 80}
	_ = h.Raise(8)
	fuseTicks(a, 2)
	settled(tt, false)
	sameAppHover(t, a, tt, now, "Cursor · 2 个窗口 · 空闲")
	for _, row := range []string{"第二个项目 · 当前窗口", "main.go · 已隐藏 · 已融合", "融合外的项目 · 加入融合"} {
		dragRailTo(t, tt, row, 700, 300)
		if f.railDrag != nil {
			t.Fatalf("「%s」不能拖", row)
		}
		tt.Release(700, 300)
		tt.Frame()
	}
	if f.split != nil || f.cur.ID != 8 || len(f.slots) != 3 {
		t.Fatalf("不该动：%v 当前 %d", fuseIDs(f), f.cur.ID)
	}
}

// 指针停在一行上：右边出「收成小窗」「移除」，只动这一扇，不算点了这一行；融合外的行没有。
func TestFuseListActions(t *testing.T) {
	a, h, now, tt := sameAppTest(t)
	f := a.fuse
	h.add(macos.Win{ID: 20, PID: 42, App: "Cursor", Bundle: "com.example.cursor", Title: "融合外的项目", Frame: fuseWinB})
	_ = h.Raise(9)
	fuseTicks(a, 2)
	settled(tt, false)
	over := func(row string) {
		t.Helper()
		sameAppHover(t, a, tt, now, "Cursor · 2 个窗口 · 空闲")
		r, ok := tt.Find(row)
		if !ok {
			t.Fatalf("没有「%s」：%v", row, tt.Texts())
		}
		fuseCursor = func() mygo.Point {
			return mygo.Point{X: f.frame.X + int(r.X+r.W/2), Y: f.frame.Y + int(r.Y+r.H/2)}
		}
		tt.Move(r.X+r.W/2, r.Y+r.H/2)
		settled(tt, false)
	}
	const mini, out = "收成小窗", "从融合移除"
	over("融合外的项目 · 加入融合")
	if tt.HasText(mini) || tt.HasText(out) {
		t.Fatal("融合外的行不出按钮")
	}
	over("main.go · 已融合")
	tourShot(t, tt, "list-actions")
	mustClick(t, tt, out)
	tt.Frame()
	if !slices.Equal(fuseIDs(f), []uint32{8, 9}) || f.cur.ID != 9 || h.wins[7].win.Frame != fuseTestOrigin || a.hudUndo == nil {
		t.Fatalf("应只移除这一扇、放回原位、能撤销：%v 当前 %d", fuseIDs(f), f.cur.ID)
	}
	a.hudUndo()
	a.fuseSwitch(f.slotOf(9))
	fuseTicks(a, fuseSettleTicks)
	settled(tt, false)

	over("第二个项目 · 已融合")
	mustClick(t, tt, mini)
	tt.Frame()
	if !strings.Contains(a.hudText, "小窗需要屏幕录制授权") || f.preview != nil || f.cur.ID != 9 { // 测试里没有授权：走到了收小窗那一步
		t.Fatalf("应去收成小窗，列表收起、不切换：%q 当前 %d", a.hudText, f.cur.ID)
	}
}

// 融合外的窗口从列表拖到舞台：加进来并横排，一次撤销退回；放不下就不留在融合里、放回原位。
func TestFuseListDragOutside(t *testing.T) {
	const row = "融合外的项目 · 加入融合"
	start := func(maxH float64) (*app, *fakeFuseHost, *ui.Tester) {
		a, h, now, tt := sameAppTest(t)
		h.add(macos.Win{ID: 20, PID: 42, App: "Cursor", Bundle: "com.example.cursor", Title: "融合外的项目", Frame: fuseWinB})
		h.wins[20].maxH = maxH
		_ = h.Raise(9)
		fuseTicks(a, 2)
		settled(tt, false)
		sameAppHover(t, a, tt, now, "Cursor · 2 个窗口 · 空闲")
		dragRailTo(t, tt, row, 700, 300)
		fuseTicks(a, 3)
		tt.Frame()
		if !tt.HasText("松开放在右侧") || !tt.HasText("Cursor · 融合外的项目") || len(a.fuse.slots) != 3 || h.wins[20].win.Frame != fuseWinB {
			t.Fatalf("松手前只出落点，不动窗口：%v %v", fuseIDs(a.fuse), tt.Texts())
		}
		return a, h, tt
	}
	a, h, tt := start(0)
	f := a.fuse
	tt.Release(700, 300)
	tt.Frame()
	fuseTicks(a, fuseSettleTicks)
	s := f.slotOf(20)
	if s == nil || f.split == nil || !slices.Equal(fuseSplitIDs(f.split), []uint32{9, 20}) || s.Origin != fuseWinB || !slices.Contains(fuseListed(t), 20) {
		t.Fatalf("应加进来并横排、记下原位：%v 横排=%v", fuseIDs(f), f.split)
	}
	if a.hudUndo == nil || !strings.Contains(a.hudText, "已加入融合") {
		t.Fatalf("应提示并能撤销：%q", a.hudText)
	}
	a.hudUndo()
	fuseTicks(a, fuseSettleTicks)
	if f.has(20) || f.split != nil || f.cur.ID != 9 || h.wins[20].win.Frame != fuseWinB || h.wins[9].win.Frame != f.stage {
		t.Fatalf("撤销应退回原样：%v 当前 %d", fuseIDs(f), f.cur.ID)
	}

	a, h, tt = start(fuseWinB.H) // 高度调不到舞台那么高
	f = a.fuse
	tt.Release(700, 300)
	tt.Frame()
	fuseTicks(a, fuseSettleTicks)
	if f.has(20) || f.split != nil || f.cur.ID != 9 || slices.Contains(fuseListed(t), 20) {
		t.Fatalf("放不下时不留在融合里：%v 横排=%v 清单=%v", fuseIDs(f), f.split, fuseListed(t))
	}
	if r := h.wins[20].win.Frame; r != fuseWinB {
		t.Fatalf("应放回原位：%+v", r)
	}
	if h.wins[9].win.Frame != f.stage {
		t.Fatalf("当前窗口应还铺满舞台：%+v", h.wins[9].win.Frame)
	}
}
