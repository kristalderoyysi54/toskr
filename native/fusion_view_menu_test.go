package main

import (
	"os"
	"path/filepath"
	"slices"
	"testing"
	"time"

	"github.com/egoist/mygo"
	"github.com/egoist/mygo/ui"
)

// hoverViewMenu：指针停到左栏视图按钮上、停够，分段条展开。
func hoverViewMenu(t *testing.T, a *app, tt *ui.Tester) {
	t.Helper()
	f := a.fuse
	r, ok := tt.Find("窗口总览")
	if !ok {
		r, ok = tt.Find("开关焦点模式") // 选过「焦点」后按钮换了身份
	}
	if !ok {
		t.Fatal("左栏应有视图按钮", tt.Texts())
	}
	x, y := r.X+r.W/2, r.Y+r.H/2
	fuseCursor = func() mygo.Point { return mygo.Point{X: f.frame.X + int(x), Y: f.frame.Y + int(y)} }
	tt.Move(x, y)
	tt.Frame()
	m := f.viewMenu
	if m == nil {
		t.Fatal("悬停视图按钮应开始计时")
	}
	a.fuseViewMenuTick(f)
	if f.viewMenuShown() {
		t.Fatal("路过不展开：没停够不该弹")
	}
	m.since = m.since.Add(-time.Second)
	a.fuseViewMenuTick(f)
	tt.Frame() // 不经 settled：截图测试里保持调用方设好的浅 / 深色
	tt.Advance(time.Second)
	tt.Frame()
	if !f.viewMenuShown() || !tt.HasText("总览") || !tt.HasText("焦点") {
		t.Fatal("停够应展开「总览 | 焦点」", tt.Texts())
	}
}

func viewMenuInRegion(f *fusion, r mygo.Rectangle) bool {
	return r.Width > 0 && slices.Contains(f.inputRegions(), r)
}

// 左栏只剩一枚视图按钮：点了照旧开关总览；悬停展开的分段条接鼠标（矩形进外框的接鼠标区域），
// 点了任一段、移出（过了宽限）、开总览都收起，矩形从接鼠标区域里撤掉——漏撤会在用户窗口上留一块点不动的地方。
func TestFuseViewMenu(t *testing.T) {
	a, _ := focusTestApp(t)
	f := a.fuse
	tt := ui.NewTester(a.fuseFrameView, f.frame.Width, f.frame.Height)
	settled(tt, false)
	if tt.HasText("焦点") {
		t.Fatal("没悬停时不显示分段条")
	}
	if _, ok := tt.Find("焦点模式"); ok {
		t.Fatal("左栏不再单独放焦点按钮")
	}

	// 点「焦点」：开焦点模式，分段条收起、矩形撤掉
	hoverViewMenu(t, a, tt)
	rect := f.viewMenu.rect
	if !viewMenuInRegion(f, rect) || rect.X < fuseRailW {
		t.Fatalf("展开的分段条应在左栏右边、并接鼠标 %+v", rect)
	}
	if f.preview != nil {
		t.Fatal("分段条开着时不出左栏窗口预览")
	}
	if err := tt.Click("焦点模式"); err != nil {
		t.Fatal(err, tt.Texts())
	}
	settled(tt, false)
	fuseTicks(a, 3)
	if f.focus == nil || f.viewMenu != nil || viewMenuInRegion(f, rect) {
		t.Fatal("点「焦点」应开焦点模式并收起分段条")
	}

	// 选过「焦点」：按钮换成焦点，直接点就开关焦点模式，不再开总览
	if a.fuseViewPick != fuseViewFocus || tt.HasText("窗口总览") {
		t.Fatal("按钮应换成上次选的「焦点」")
	}
	for _, want := range []bool{false, true} {
		if err := tt.Click("开关焦点模式"); err != nil {
			t.Fatal(err, tt.Texts())
		}
		settled(tt, false)
		fuseTicks(a, 3)
		if (f.focus != nil) != want || f.overview != nil {
			t.Fatalf("直接点按钮应开关焦点模式（想要 %v），不开总览", want)
		}
	}

	// 开着焦点时，「焦点」那段是选中态，点了关掉
	hoverViewMenu(t, a, tt)
	if err := tt.Click("关闭焦点模式"); err != nil {
		t.Fatal(err, tt.Texts())
	}
	settled(tt, false)
	fuseTicks(a, 3)
	if f.focus != nil || f.viewMenu != nil {
		t.Fatal("再点「焦点」应关焦点模式")
	}

	// 点「总览」：开总览，分段条收起；总览关掉后接鼠标区域里没有它
	hoverViewMenu(t, a, tt)
	rect = f.viewMenu.rect
	if err := tt.Click("打开窗口总览"); err != nil {
		t.Fatal(err, tt.Texts())
	}
	settled(tt, false)
	if f.overview == nil || f.viewMenu != nil || a.fuseViewPick != fuseViewOverview {
		t.Fatal("点「总览」应开窗口总览、收起分段条，按钮换回总览")
	}
	f.closeOverview()
	settled(tt, false)
	fuseTicks(a, 2)
	if viewMenuInRegion(f, rect) {
		t.Fatal("关总览后不能把分段条的接鼠标区域带回来")
	}

	// 移出：宽限内不收（斜着划过去），过了宽限收起并撤矩形
	hoverViewMenu(t, a, tt)
	rect = f.viewMenu.rect
	stage := f.stage
	fuseCursor = func() mygo.Point { return mygo.Point{X: int(stage.X + stage.W/2), Y: int(stage.Y + stage.H/2)} }
	a.fuseViewMenuTick(f)
	if !f.viewMenuShown() {
		t.Fatal("刚移出还在宽限里，不该收")
	}
	f.viewMenu.leftAt = f.viewMenu.leftAt.Add(-time.Second)
	a.fuseViewMenuTick(f)
	if f.viewMenu != nil || viewMenuInRegion(f, rect) {
		t.Fatal("移出过了宽限应收起并撤掉接鼠标区域")
	}

	// 忙的时候（拖着窗口、开着总览）收起
	hoverViewMenu(t, a, tt)
	rect = f.viewMenu.rect
	a.fuseToggleOverview(f)
	a.fuseViewMenuTick(f)
	if f.viewMenu != nil {
		t.Fatal("总览开着时分段条应收起")
	}
	f.closeOverview()
	if viewMenuInRegion(f, rect) {
		t.Fatal("总览关掉后接鼠标区域里不该还有分段条")
	}

	// 上次选的是「总览」：直接点视图按钮开总览
	if err := tt.Click("窗口总览"); err != nil {
		t.Fatal(err)
	}
	settled(tt, false)
	if f.overview == nil {
		t.Fatal("点视图按钮应开窗口总览")
	}
}

// TestFuseViewMenuShots：小卡浅 / 深色、英文、最大化后（还原 + 快捷键）、铺左半边（选中态）、最小外框、Platinum 目检（TOSKR_SHOT_DIR 未设时跳过）。
func TestFuseViewMenuShots(t *testing.T) {
	dir := os.Getenv("TOSKR_SHOT_DIR")
	if dir == "" {
		t.Skip("set TOSKR_SHOT_DIR")
	}
	old := curScheme
	t.Cleanup(func() { curScheme = old; setLanguage("zh", nil) })
	for _, v := range []struct {
		name, lang, scheme string
		dark               bool
		prep               func(*app, *fusion)
	}{
		{"light", "zh", "", false, nil},
		{"dark", "zh", "", true, nil},
		{"en", "en", "", false, nil},
		{"max-dark", "zh", "", true, func(a *app, f *fusion) { a.fuseZoomKey() }},
		{"left", "zh", "", false, func(a *app, f *fusion) { a.fuseTileFrame(fuseTileLeft) }},
		{"small-en", "en", "", true, func(a *app, f *fusion) {
			a.fuseReframe(f, &fuseResize{work: fuseTestWork, want: mygo.Rectangle{X: 100, Y: 100, Width: fuseFloorW, Height: fuseFloorH}}, "测试")
		}},
		{"platinum", "zh", "platinum", false, nil},
	} {
		curScheme = old
		a, _ := focusTestApp(t)
		if v.scheme != "" {
			a.setStyleTheme(v.scheme)
		}
		f := a.fuse
		if v.prep != nil {
			v.prep(a, f)
		}
		tt := ui.NewTester(a.fuseFrameView, f.frame.Width, f.frame.Height)
		settled(tt, v.dark)
		hoverViewMenu(t, a, tt)
		setLanguage(v.lang, nil)
		f.viewMenu.rect.Width = min(fuseViewMenuW(), f.frame.Width-fuseRailW-12)
		tt.Frame()
		tt.Advance(time.Second)
		tt.Frame()
		save(t, filepath.Join(dir, "viewmenu-"+v.name+".png"), tt.Image())
		setLanguage("zh", nil)
	}
}
