package main

import (
	"image"
	"os"
	"path/filepath"
	"slices"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/toskr/native/internal/macos"
)

func TestFuseOverviewSwitch(t *testing.T) {
	a, _, h, _ := fuseTestApp(t)
	a.sys = &frontSys{front: macos.FrontApp{PID: 43}}
	a.fuseEnterTarget()
	f := a.fuse
	fuseAddWin(a, h, 8, 43, "Claude", fuseWinB)
	a.fuseEnterTarget()
	fuseTicks(a, fuseSettleTicks)
	f.agents.apply("claude ask 500 question")
	a.fuseOwned(map[int32]int32{500: 43}, nil)
	tt := ui.NewTester(a.fuseFrameView, 1080, 675)
	settled(tt, false)
	click := func(label string) {
		t.Helper()
		if err := tt.Click(label); err != nil {
			t.Fatalf("%s: %v %v", label, err, tt.Texts())
		}
		settled(tt, false)
	}
	click("窗口总览")
	if f.overview == nil || a.fuseCanPreview(f) {
		t.Fatal("总览未打开或仍允许悬停预览")
	}
	for _, want := range []string{"开启预览", "Cursor · 空闲 · ⌘1", "Claude · 需要你处理 · ⌘2", "添加窗口"} {
		if _, ok := tt.Find(want); !ok {
			t.Fatalf("缺少 %s %v", want, tt.Texts())
		}
	}
	f.agents.apply("claude done 500 question")
	a.fuseSeen()
	tt.Frame()
	if _, ok := tt.Find("Claude · 已完成 · ⌘2"); !ok {
		t.Fatal("总览不应消除完成状态", tt.Texts())
	}
	tt.Key(0, ui.KeyEscape)
	tt.Frame()
	if f.overview != nil || f.cur.ID != 8 {
		t.Fatal("Esc 应保留当前应用")
	}
	click("窗口总览")
	click("Cursor · 空闲 · ⌘1")
	if f.overview != nil || f.cur.ID != 7 || h.order[0] != 7 {
		t.Fatal("点击没有切换到窗口")
	}
	fuseTicks(a, fuseSettleTicks)
	click("窗口总览")
	tt.Key(ui.Cmd, ui.Key2)
	tt.Frame()
	if f.overview != nil || f.cur.ID != 8 {
		t.Fatal("⌘2 应切换并关闭总览")
	}
	fuseTicks(a, fuseSettleTicks)
	click("窗口总览")
	click("添加窗口")
	if f.overview != nil || a.batch == nil || !f.open {
		t.Fatal("应打开原有批量选择器")
	}
}

func TestFuseOverviewRefresh(t *testing.T) {
	a, _, _, now := fuseTestApp(t)
	a.fuseEnterTarget()
	f := a.fuse
	prev := fuseOverviewImage
	t.Cleanup(func() { fuseOverviewImage = prev })
	allowed := true
	fuseCanCapture = func() bool { return allowed }
	calls := 0
	fuseOverviewImage = func(id uint32, pid int32) (*image.NRGBA, string) {
		if id != 7 || pid != 42 {
			t.Fatal("采集了其他窗口")
		}
		calls++
		return image.NewNRGBA(image.Rect(0, 0, 32+calls, 32)), itoa(calls)
	}
	a.fuseToggleOverview(f)
	v := f.overview
	first := v.cards[f.cur].thumb
	a.fuseOverviewTick(f)
	if calls != 1 || first == nil {
		t.Fatal("首次立即刷新，重复调用应限频")
	}
	*now = now.Add(time.Second)
	a.fuseOverviewTick(f)
	card := v.cards[f.cur]
	if w, _ := first.Size(); calls != 2 || card.thumb != first || card.title != "2" || w != 34 {
		t.Fatal("刷新应复用位图并同步标题")
	}
	allowed = false
	*now = now.Add(time.Second)
	a.fuseOverviewTick(f)
	if v.capture || len(v.cards) != 0 || calls != 2 {
		t.Fatal("撤权后还保留图像")
	}
	allowed = true
	var jobs []func()
	fuseAsync = func(fn func()) { jobs = append(jobs, fn) }
	for range 2 {
		*now = now.Add(time.Second)
		a.fuseOverviewTick(f)
	}
	if len(jobs) != 1 {
		t.Fatal("慢采集不应积压")
	}
	f.closeOverview()
	jobs[0]()
	if calls != 2 || len(v.cards) != 0 {
		t.Fatal("关闭后继续采集")
	}
}

func TestFuseOverviewDismiss(t *testing.T) {
	a, _, h, _ := fuseTestApp(t)
	a.fuseEnterTarget()
	f := a.fuse
	a.fuseToggleOverview(f)
	h.wins[f.cur.ID].win.PID++
	a.fuseOverviewPick(f, f.cur)
	if f.overview == nil {
		t.Fatal("不能切入被其他进程复用的窗口")
	}
	a.fuseSetPark(fuseParkSpace)
	if f.overview != nil {
		t.Fatal("换桌面必须停止采集")
	}
	a.fuseSetPark(0)
	a.fuseToggleOverview(f)
	a.fuseSetOpen(true)
	if f.overview != nil {
		t.Fatal("面板展开后必须恢复舞台")
	}
}

func TestFuseOverviewGrid(t *testing.T) {
	for _, tc := range []struct {
		w, h float32
		n    int
	}{{240, 220, 1}, {616, 466, 4}, {966, 746, 9}, {1558, 1013, 9}} {
		columns, w, h, gap := fuseOverviewGrid(tc.w, tc.h, tc.n)
		rows := (tc.n + columns - 1) / columns
		if (w+gap)*float32(columns)+gap > tc.w+0.1 || (h+43+gap)*float32(rows)+gap+52 > tc.h+0.1 {
			t.Errorf("内容超出可见区域 %+v: %d 列 %.1f × %.1f", tc, columns, w, h)
		}
	}
}

// 总览卡上平时不标 ⌘1…⌘9；按住 ⌘ 停一会儿（和左栏同一个状态源），预览左上角浮出左栏序号，松开收起。读屏照旧带 ⌘N。
// 没有屏幕录制权限时左上是「开启预览」，点了去请求授权（用户 2026-12-16）。
func TestFuseOverviewNumbers(t *testing.T) {
	a, _, h, now := fuseTestApp(t)
	a.fuseEnterTarget()
	fuseAddWin(a, h, 8, 43, "Claude", fuseWinB)
	a.fuseEnterTarget()
	f := a.fuse
	fuseTicks(a, fuseSettleTicks)
	asked := 0
	fuseAllowCapture = func() { asked++ }
	old := heldMods
	flags := uint64(0)
	heldMods = func() uint64 { return flags }
	t.Cleanup(func() { heldMods = old })
	tt := ui.NewTester(a.fuseFrameView, 1080, 675)
	settled(tt, false)
	railOnly := func() int { // 只开左栏时按住 ⌘ 出几个「1」
		n := 0
		for _, s := range tt.Texts() {
			if s == "1" {
				n++
			}
		}
		return n
	}
	hold := func(on bool) {
		flags = 0
		if on {
			flags = macos.FlagCommand
		}
		a.fuseTick()
		*now = now.Add(300 * time.Millisecond)
		a.fuseTick()
		tt.Frame()
		tt.Advance(time.Second)
		tt.Frame()
	}
	hold(true)
	base := railOnly()
	hold(false)
	mustClick(t, tt, "窗口总览")
	settled(tt, false)
	if f.overview == nil || tt.HasText("实时预览") || tt.HasText("⌘0") {
		t.Fatalf("总览顶栏不写状态字、不放 ⌘0：%v", tt.Texts())
	}
	if railOnly() != 0 || slices.Contains(tt.Texts(), "⌘1") {
		t.Fatalf("平时卡上不标序号：%v", tt.Texts())
	}
	if _, ok := tt.Find("Cursor · 空闲 · ⌘1"); !ok {
		t.Fatalf("读屏仍带 ⌘1：%v", tt.Texts())
	}
	hold(true)
	if got := railOnly(); got != base+1 || !slices.Contains(tt.Texts(), "2") {
		t.Fatalf("按住 ⌘ 时每张卡浮出序号：「1」%d 个（左栏 %d）%v", got, base, tt.Texts())
	}
	if dir := os.Getenv("TOSKR_SHOT_DIR"); dir != "" {
		for _, dark := range []bool{false, true} {
			tt.SetDark(dark)
			tt.Frame()
			tt.Advance(time.Second)
			tt.Frame()
			save(t, filepath.Join(dir, "fuse-overview-numbers-"+map[bool]string{false: "light", true: "dark"}[dark]+".png"), tt.Image())
		}
		tt.SetDark(false)
	}
	hold(false)
	if railOnly() != 0 {
		t.Fatal("松开 ⌘ 序号收起")
	}
	if dir := os.Getenv("TOSKR_SHOT_DIR"); dir != "" {
		for _, dark := range []bool{false, true} {
			settled(tt, dark)
			save(t, filepath.Join(dir, "fuse-overview-"+map[bool]string{false: "light", true: "dark"}[dark]+".png"), tt.Image())
		}
		settled(tt, false)
	}
	mustClick(t, tt, "开启预览")
	if asked != 1 || f.overview == nil {
		t.Fatalf("点「开启预览」应请求屏幕录制授权、总览不关：asked=%d", asked)
	}
}

// 有屏幕录制权限：顶栏左边空着（不写「实时预览」）；按住 ⌘ 时序号压在缩略图上面；
// 滚到标题栏底下、滚出面板底边的卡不出序号（不能被挪回窗口里叠在最后一排上）。
func TestFuseOverviewNumbersCapture(t *testing.T) {
	a, _, h, now := fuseTestApp(t)
	a.fuseEnterTarget()
	for i, name := range []string{"Codex", "Chrome", "Claude", "Alma", "Antigravity", "iTerm2", "微信", "哔哩哔哩"} {
		fuseAddWin(a, h, uint32(i+8), int32(43+i), name, fuseWinB)
		a.fuseEnterTarget()
	}
	f := a.fuse
	a.fuseSwitch(f.slots[0]) // 当前是第一扇：总览从顶上开始
	fuseTicks(a, fuseSettleTicks)
	fuseCanCapture = func() bool { return true }
	prev := fuseOverviewImage
	t.Cleanup(func() { fuseOverviewImage = prev })
	fuseOverviewImage = func(id uint32, _ int32) (*image.NRGBA, string) {
		img := image.NewNRGBA(image.Rect(0, 0, 32, 20))
		for i := range img.Pix {
			img.Pix[i] = 0xff // 白图：黑底序号压在上面才看得见
		}
		return img, ""
	}
	old := heldMods
	flags := uint64(0)
	heldMods = func() uint64 { return flags }
	t.Cleanup(func() { heldMods = old })
	tt := ui.NewTester(a.fuseFrameView, 620, 600)
	settled(tt, false)
	mustClick(t, tt, "窗口总览")
	for range 10 {
		a.fuseTick()
		settled(tt, false)
	}
	if f.overview == nil || !f.overview.capture || tt.HasText("开启预览") || tt.HasText("实时预览") {
		t.Fatalf("有权限时顶栏左边空着：%v", tt.Texts())
	}
	count := func(num string) int { // 左栏一个，露在总览里的卡再一个
		n := 0
		for _, s := range tt.Texts() {
			if s == num {
				n++
			}
		}
		return n
	}
	flags = macos.FlagCommand
	a.fuseTick()
	*now = now.Add(300 * time.Millisecond)
	a.fuseTick()
	settled(tt, false)
	if count("1") != 2 || count("4") != 2 || count("5") != 1 || count("9") != 1 {
		t.Fatalf("按住 ⌘：露出来的前四张卡带序号，滚出底边的不带：%v", tt.Texts())
	}
	r, _ := tt.Find("Cursor · 空闲 · ⌘1")
	if px := pxAt(tt, 620, int(r.X)+16, int(r.Y)+16); px.R > 80 { // 卡片预览左上角往里 10pt 处是黑底序号，不是白图
		t.Fatalf("序号应压在缩略图上面：%v", px)
	}
	if dir := os.Getenv("TOSKR_SHOT_DIR"); dir != "" {
		for _, dark := range []bool{false, true} {
			settled(tt, dark)
			save(t, filepath.Join(dir, "fuse-overview-capture-numbers-"+map[bool]string{false: "light", true: "dark"}[dark]+".png"), tt.Image())
		}
		settled(tt, false)
	}
	tt.Scroll(300, 400, 0, 400) // 往下滚：上面那排滚到标题栏底下
	settled(tt, false)
	if count("1") != 1 || count("4") != 2 || count("6") != 2 {
		t.Fatalf("滚到标题栏底下的卡不出序号，滚上来的出：%v", tt.Texts())
	}
	if dir := os.Getenv("TOSKR_SHOT_DIR"); dir != "" {
		save(t, filepath.Join(dir, "fuse-overview-capture-scrolled-light.png"), tt.Image())
	}
}

func TestFuseOverviewPageNumbers(t *testing.T) {
	a, h := splitTestApp(t)
	fuseAddWin(a, h, 9, 44, "Alma", fuseWinC)
	a.fuseEnterTarget()
	fuseTicks(a, fuseSettleTicks)
	f := a.fuse
	a.fuseStartSplit(f, f.slots[0], f.slots[1])
	fuseTicks(a, fuseSettleTicks)
	tt := ui.NewTester(a.fuseFrameView, 1080, 675)
	a.fuseToggleOverview(f)
	f.showNumbers = true
	settled(tt, false)
	for _, label := range []string{"Cursor · 空闲 · ⌘1", "Claude · 空闲 · ⌘1", "Alma · 空闲 · ⌘2", "再按轮换"} {
		if !tt.HasText(label) {
			t.Fatal("总览应按左栏格编号", label, tt.Texts())
		}
	}
	tourShot(t, tt, "fuse-overview-page-keys")
	tt.Key(ui.Cmd, ui.Key2)
	settled(tt, false)
	fuseTicks(a, 8)
	if f.cur.ID != 9 {
		t.Fatal("⌘2 应切到 Alma", f.cur.ID)
	}
	tt.Key(ui.Cmd, ui.Key1)
	settled(tt, false)
	fuseTicks(a, 8)
	if f.split == nil || f.cur.ID != 7 {
		t.Fatal("⌘1 应恢复横排", f.cur.ID)
	}
	tt.Key(ui.Cmd, ui.Key1)
	settled(tt, false)
	fuseTicks(a, 8)
	if f.cur.ID != 8 {
		t.Fatal("再按 ⌘1 在横排内轮换", f.cur.ID)
	}
}
