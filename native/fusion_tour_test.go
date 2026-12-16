package main

import (
	"image"
	"os"
	"path/filepath"
	"testing"

	"github.com/egoist/mygo"
	"github.com/egoist/mygo/ui"

	"github.com/toskr/native/internal/store"
)

// fuseTourApp：开着介绍的融合测试环境，进好融合、等外框淡进来。
func fuseTourApp(t *testing.T) (*app, *fakeFuseHost) {
	t.Helper()
	a, _, h, _ := fuseTestApp(t)
	fuseTourOff = false
	t.Cleanup(func() { fuseTourOff = true })
	a.fuseEnterTarget()
	fuseTicks(a, fuseSettleTicks)
	return a, h
}

// tourView：外框底下垫一块白底，当作舞台里的应用（无头测试里舞台是空的，存成图是一片黑，看不出压暗）。
func tourView(a *app) func(*ui.Context) {
	return func(c *ui.Context) {
		w, h := c.Size()
		s := fuseStage(int(w), int(h))
		ui.Box(c).Absolute().Left(float32(s.X)).Top(float32(s.Y)).Size(float32(s.Width), float32(s.Height)).Radius(fuseHoleRadius).Background(ui.RGB(250, 250, 250)).PassThrough()
		a.fuseFrameView(c)
	}
}

func tourShot(t *testing.T, tt *ui.Tester, name string) {
	t.Helper()
	dir := os.Getenv("TOSKR_SHOT_DIR")
	for _, dark := range []bool{false, true} {
		settled(tt, dark)
		if dir != "" {
			save(t, filepath.Join(dir, name+"-"+map[bool]string{false: "light", true: "dark"}[dark]+".png"), tt.Image())
		}
	}
	settled(tt, false)
}

func rectIn(inner, outer ui.Rect) bool {
	return inner.W > 0 && inner.X >= outer.X && inner.Y >= outer.Y && inner.X+inner.W <= outer.X+outer.W && inner.Y+inner.H <= outer.Y+outer.H
}

// tourHoles：这一帧这一步圈的地方（和 fuseTourView 同一份算法，按真按钮的位置）。
func tourHoles(t *testing.T, tt *ui.Tester, f *fusion, w, h float32) []ui.Rect {
	t.Helper()
	exit, ok := tt.Find(tr("退出融合，全部放回原位"))
	if !ok {
		t.Fatalf("找不到左下角的退出按钮：%v", tt.Texts())
	}
	holes, _ := f.fuseTourHoles(f.tour.step, w, h, exit)
	return holes
}

// 第一次进融合出四步介绍：每步圈的地方盖住它说的那个真东西；看完才记为已看，之后不再自己出。
func TestFuseTour(t *testing.T) {
	a, _ := fuseTourApp(t)
	f := a.fuse
	if f.tour == nil {
		t.Fatal("第一次进融合应出介绍")
	}
	if a.store.Settings().FuseTourSeen {
		t.Fatal("还没看完，不该记为已看")
	}
	const w, h = 900, 560
	tt := ui.NewTester(tourView(a), w, h)
	settled(tt, false)
	cell := f.slots[0].App + " · " + tr(fuseStateNames[f.stateOf(f.slots[0])])
	titles := []string{"左栏切换窗口", "拖动：并排或移除", "右栏：Toskr 与监听", "退出：窗口回原位"}
	tiles := [][]string{{"点图标", "直达", "总览"}, {"加窗口", "放上并排", "拖出移除"}, {"Toskr", "融合", "收件"}, {"退出", "回原位", "可撤销"}}
	var cardAt mygo.Rectangle
	for i, title := range titles {
		tourShot(t, tt, "fuse-tour-"+itoa(i+1))
		if _, ok := tt.Find(title); !ok || !tt.HasText(itoa(i+1)+" / 4") {
			t.Fatalf("第 %d 步应是「%s」：%v", i+1, title, tt.Texts())
		}
		for _, l := range tiles[i] {
			if !tt.HasText(l) {
				t.Fatalf("第 %d 步缺图示格「%s」：%v", i+1, l, tt.Texts())
			}
		}
		if f.tour.rect.Width == 0 || !slicesHasRect(f.inputRegions(), f.tour.rect) {
			t.Fatalf("第 %d 步的卡片应登记成可点区域：%+v", i+1, f.tour.rect)
		}
		holes := tourHoles(t, tt, f, w, h)
		var target ui.Rect
		switch i {
		case tourRail:
			target, _ = tt.Find(cell)
			if over, _ := tt.Find(trAs("窗口总览", "Window overview")); !rectIn(over, holes[0]) {
				t.Fatalf("第 1 步讲到总览，应圈住左栏顶上的总览按钮：%+v 不在 %+v 里", over, holes[0])
			}
		case tourDrag:
			target, _ = tt.Find(cell)
		case tourSpine:
			if a.fuseTourTiles(f, tourSpine)[0].icon != "toskr" {
				t.Fatal("第 3 步 Toskr 图示格应使用小狐狸图标")
			}
			if tile, ok := tt.Find("Toskr"); !ok || !hasWarmPixel(tt.Image(), tile) {
				t.Fatalf("第 3 步 Toskr 图示格未绘出彩色小狐狸图标：%+v", tile)
			}
			s := fuseSpineSlot(w, h)
			target = ui.Rect{X: float32(s.X), Y: float32(s.Y), W: float32(s.Width), H: float32(s.Height)}
		default:
			target, _ = tt.Find(tr("退出融合，全部放回原位"))
		}
		if !rectIn(target, holes[0]) {
			t.Fatalf("第 %d 步圈的 %+v 没盖住它说的 %+v", i+1, holes[0], target)
		}
		_, hasSkip := tt.Find("跳过")
		if last := i == 3; hasSkip == last {
			t.Fatalf("第 %d 步「跳过」= %v", i+1, hasSkip)
		}
		label := "下一步"
		if i == 3 {
			label = "开始用"
		}
		cardAt = f.tour.rect
		mustClick(t, tt, label)
		settled(tt, false)
	}
	if f.tour != nil || tt.HasText("退出：窗口回原位") || !a.store.Settings().FuseTourSeen {
		t.Fatal("看完应收起并记为已看")
	}
	if slicesHasRect(f.inputRegions(), cardAt) {
		t.Fatal("收起后不该再占可点区域")
	}
	a.fuseExit("测试")
	a.fuseEnterTarget()
	fuseTicks(a, fuseSettleTicks)
	if a.fuse.tour != nil {
		t.Fatal("看过之后不再自己出")
	}
}

func TestFuseTourSkip(t *testing.T) {
	a, _ := fuseTourApp(t)
	tt := ui.NewTester(a.fuseFrameView, 900, 560)
	settled(tt, false)
	mustClick(t, tt, "跳过")
	settled(tt, false)
	if a.fuse.tour != nil || tt.HasText("左栏切换窗口") || !a.store.Settings().FuseTourSeen {
		t.Fatal("跳过应收起并记为已看")
	}
}

// 键盘：→ / ⏎ 下一步，← 上一步，Esc 跳过；⌘0 照样开总览（介绍先藏起来）。
func TestFuseTourKeys(t *testing.T) {
	a, _ := fuseTourApp(t)
	f := a.fuse
	tt := ui.NewTester(a.fuseFrameView, 900, 560)
	settled(tt, false)
	step := func(want int) {
		t.Helper()
		tt.Frame()
		if f.tour == nil || f.tour.step != want {
			t.Fatalf("应在第 %d 步：%+v", want+1, f.tour)
		}
	}
	tt.Key(0, ui.KeyLeft)
	step(0) // 第一步没有上一步
	tt.Key(0, ui.KeyRight)
	step(1)
	tt.Key(0, ui.KeyEnter)
	step(2)
	tt.Key(0, ui.KeyLeft)
	step(1)
	tt.Key(ui.Cmd, ui.Key0)
	tt.Frame()
	if f.overview == nil || tt.HasText("拖动：并排或移除") {
		t.Fatal("⌘0 应照常打开总览，介绍先藏起来")
	}
	tt.Key(0, ui.KeyEscape)
	tt.Frame()
	if f.overview != nil || f.tour == nil || f.tour.step != 1 {
		t.Fatalf("Esc 先收起总览，介绍还在原来那一步：总览=%v 介绍=%+v", f.overview != nil, f.tour)
	}
	settled(tt, false)
	if !tt.HasText("拖动：并排或移除") {
		t.Fatalf("总览收起后介绍接着出：%v", tt.Texts())
	}
	tt.Key(0, ui.KeyEscape)
	tt.Frame()
	if f.tour != nil || !a.store.Settings().FuseTourSeen {
		t.Fatal("Esc 应跳过并记为已看")
	}
}

// 没看完就退出融合：不记为已看，下次进来从第一步再出。
func TestFuseTourExitMidway(t *testing.T) {
	a, _ := fuseTourApp(t)
	tt := ui.NewTester(a.fuseFrameView, 900, 560)
	settled(tt, false)
	mustClick(t, tt, "下一步")
	a.fuseExit("测试")
	if a.store.Settings().FuseTourSeen {
		t.Fatal("中途退出不该记为已看")
	}
	a.fuseEnterTarget()
	fuseTicks(a, fuseSettleTicks)
	if a.fuse.tour == nil || a.fuse.tour.step != 0 {
		t.Fatalf("下次进融合应从第一步再出：%+v", a.fuse.tour)
	}
}

// 刚进融合就在拖左栏图标 / 开着总览：先不出，松手 / 收起后再出。
func TestFuseTourWaits(t *testing.T) {
	a, _, _, _ := fuseTestApp(t)
	fuseTourOff = false
	t.Cleanup(func() { fuseTourOff = true })
	a.fuseEnterTarget()
	f := a.fuse
	f.railDrag = &fuseRailDrag{}
	fuseTicks(a, fuseSettleTicks)
	if f.tour != nil {
		t.Fatal("拖着图标时不该出介绍")
	}
	f.railDrag = nil
	fuseTicks(a, 1)
	if f.tour == nil {
		t.Fatal("松手后应出介绍")
	}
}

// 重看：融合 ▾ 菜单里点了就从第一步出；不在融合里时从设置点，下次进入时出。
func TestFuseTourReplay(t *testing.T) {
	a, _ := fuseTourApp(t)
	tt := ui.NewTester(a.fuseFrameView, 900, 560)
	settled(tt, false)
	mustClick(t, tt, "跳过")
	a.fuseTourReplay()
	if a.fuse.tour == nil || a.fuse.tour.step != 0 {
		t.Fatal("重看应从第一步出")
	}
	a.fuseExit("测试")
	a.patchSettings(func(st *store.Settings) { st.FuseTourSeen = false })
	a.fuseEnterTarget()
	fuseTicks(a, fuseSettleTicks)
	if a.fuse.tour == nil {
		t.Fatal("设置里点了重看，下次进融合应出")
	}
}

// 英文、最窄的外框（344pt）、英文 + 最窄：四步卡片都不出界（标签截不截断看截图）。两个以上窗口时第 2 步讲拖图标。
func TestFuseTourLayouts(t *testing.T) {
	a, h := fuseTourApp(t)
	f := a.fuse
	t.Cleanup(func() { setLanguage("zh", nil) })
	for _, c := range []struct {
		name string
		w, h int
		en   bool
	}{{"en", 900, 560, true}, {"floor", fuseFloorW, fuseFloorH + 60, false}, {"en-floor", fuseFloorW, fuseFloorH + 60, true}} {
		setLanguage(map[bool]string{false: "zh", true: "en"}[c.en], nil)
		tt := ui.NewTester(tourView(a), c.w, c.h)
		for step := range tourSteps {
			f.tour.step = step
			tourShot(t, tt, "fuse-tour-"+c.name+"-"+itoa(step+1))
			r := f.tour.rect
			if r.Width == 0 || r.X < 0 || r.Y < 0 || r.X+r.Width > c.w+1 || r.Y+r.Height > c.h+1 {
				t.Fatalf("%s 第 %d 步卡片出界：%+v（外框 %d×%d）", c.name, step+1, r, c.w, c.h)
			}
		}
	}
	setLanguage("zh", nil)
	fuseAddWin(a, h, 8, 43, "Ghostty", fuseWinB)
	a.fuseEnterTarget()
	f.tour.step = tourDrag
	tt := ui.NewTester(tourView(a), 900, 560)
	settled(tt, false)
	if !tt.HasText("拖图标") || tt.HasText("加窗口") {
		t.Fatalf("两个窗口时第 2 步应讲拖图标：%v", tt.Texts())
	}
}

// 右栏是另一个窗口：讲别的步骤时它自己压暗，讲右栏那一步不压暗；介绍收起后不压暗。
func TestFuseTourSpineScrim(t *testing.T) {
	a, _ := fuseTourApp(t)
	f := a.fuse
	const w, h = fuseSpineW, 546
	tt := ui.NewTester(func(c *ui.Context) { a.fuseSpineView(c, tok(c)) }, w, h)
	luma := func() float64 {
		settled(tt, false)
		p := pxAt(tt, w, 3, h-20) // 右栏下面空白处的底色
		return 0.2126*float64(p.R) + 0.7152*float64(p.G) + 0.0722*float64(p.B)
	}
	f.tour.step = tourRail
	dim := luma()
	tourShot(t, tt, "fuse-tour-spine-dim")
	f.tour.step = tourSpine
	lit := luma()
	tourShot(t, tt, "fuse-tour-spine-lit")
	if dim >= lit-30 {
		t.Fatalf("讲左栏时右栏应压暗：压暗 %.0f / 讲右栏 %.0f", dim, lit)
	}
	f.tour = nil
	if after := luma(); after < lit-1 {
		t.Fatalf("收起后右栏不该再压暗：%.0f / %.0f", after, lit)
	}
}

func slicesHasRect(rs []mygo.Rectangle, r mygo.Rectangle) bool {
	for _, x := range rs {
		if x == r {
			return true
		}
	}
	return false
}

func hasWarmPixel(img image.Image, r ui.Rect) bool {
	b := img.Bounds()
	x0, y0 := max(b.Min.X, int(r.X)), max(b.Min.Y, int(r.Y))
	x1, y1 := min(b.Max.X, int(r.X+r.W)), min(b.Max.Y, int(r.Y+r.H))
	for y := y0; y < y1; y++ {
		for x := x0; x < x1; x++ {
			cr, cg, cb, _ := img.At(x, y).RGBA()
			if cr > cg+0x1800 && cr > cb+0x4000 {
				return true
			}
		}
	}
	return false
}
