package main

import (
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/egoist/mygo"
	"github.com/egoist/mygo/transfer"
	"github.com/egoist/mygo/ui"

	"github.com/toskr/native/internal/diag"
	"github.com/toskr/native/internal/macos"
)

// guideApp：一条开着的授权指引。on 是「授权了没有」，时钟自己拨。
func guideApp(t *testing.T, pane string) (a *app, on *bool, now *time.Time) {
	t.Helper()
	a, _ = testApp(t)
	on, now = new(bool), new(time.Time)
	*now = time.Date(2026, 12, 25, 20, 0, 0, 0, time.Local)
	oGranted, oNow, oCursor, oArea, oBundle := guideGranted[pane], fuseNow, fuseCursor, guideArea, appBundle
	t.Cleanup(func() {
		guideGranted[pane], fuseNow, fuseCursor, guideArea, appBundle = oGranted, oNow, oCursor, oArea, oBundle
	})
	guideGranted[pane] = func() bool { return *on }
	fuseNow = func() time.Time { return *now }
	fuseCursor = func() mygo.Point { return mygo.Point{X: 1200, Y: 200} }
	guideArea = func(x, y int) mygo.Rectangle { return mygo.Rectangle{Y: 25, Width: 1440, Height: 800} }
	appBundle = func() string { return "/Applications/Toskr Native.app" }
	a.guideStart(pane)
	return a, on, now
}

var sysSettingsWin = macos.Rect{X: 300, Y: 100, W: 720, H: 560}

// 什么时候露着、什么时候藏、什么时候自己收。
func TestGuideSteps(t *testing.T) {
	front := guideSeen{running: true, front: true, win: sysSettingsWin}
	back := guideSeen{running: true}
	granted := func(s guideSeen) guideSeen { s.granted = true; return s }
	type beat struct {
		after time.Duration
		seen  guideSeen
		show  bool
		on    bool
	}
	for name, beats := range map[string][]beat{
		"系统设置开出来才露":  {{time.Second, back, false, true}, {time.Second, front, true, true}},
		"一直没开出来":     {{19 * time.Second, guideSeen{}, false, true}, {2 * time.Second, guideSeen{}, false, false}},
		"切走就藏，切回再露":  {{time.Second, front, true, true}, {time.Second, back, false, true}, {time.Minute, front, true, true}},
		"系统设置关了":     {{time.Second, front, true, true}, {time.Second, guideSeen{}, false, false}},
		"五分钟没回来":     {{time.Second, front, true, true}, {4 * time.Minute, back, false, true}, {2 * time.Minute, back, false, false}},
		"授权后停一会儿再收":  {{time.Second, front, true, true}, {time.Second, granted(front), true, true}, {time.Second, front, true, true}, {time.Second, front, false, false}},
		"切走后才授权直接收":  {{time.Second, front, true, true}, {time.Second, granted(back), false, false}},
		"最小化、不在这个桌面": {{time.Second, front, true, true}, {time.Second, guideSeen{running: true, front: true}, false, true}},
	} {
		t.Run(name, func(t *testing.T) {
			a, _, now := guideApp(t, "Privacy_Accessibility")
			for i, b := range beats {
				*now = now.Add(b.after)
				a.guideApply(*now, b.seen)
				if a.guide.on != b.on || a.guide.shown != b.show {
					t.Fatalf("第 %d 拍 开着=%v 露着=%v，期望 %v %v", i+1, a.guide.on, a.guide.shown, b.on, b.show)
				}
			}
		})
	}
}

// 已经授权的、日历和提醒事项都不出现；再点一次授权从头来过。
func TestGuideOnlyWhenNeeded(t *testing.T) {
	a, on, now := guideApp(t, "Privacy_Accessibility")
	if !a.guide.on {
		t.Fatal("没授权应出现")
	}
	a.guideApply(*now, guideSeen{running: true, front: true, win: sysSettingsWin})
	gen := a.guide.gen
	a.guideStart("Privacy_Accessibility")
	if g := a.guide; !g.on || g.found || g.gen == gen {
		t.Fatalf("再点一次应从头来过 %+v", g)
	}
	a.guideClose("点关闭")
	*on = true
	a.guideStart("Privacy_Accessibility")
	a.guideStart("Privacy_Calendars")
	if a.guide.on {
		t.Fatal("已授权的、拖不进列表的不该出现")
	}
}

// 挂在窗口正下方居中；下面放不下就压在窗口下沿上；不出屏。
func TestGuidePlace(t *testing.T) {
	wa := mygo.Rectangle{X: -1440, Y: 25, Width: 1440, Height: 800}
	for _, tc := range []struct {
		why  string
		win  macos.Rect
		x, y int
	}{
		{"下面放得下", macos.Rect{X: -1100, Y: 100, W: 720, H: 560}, -1100 + 360 - guideW/2, 666},
		{"贴着底", macos.Rect{X: -1100, Y: 200, W: 720, H: 620}, -1100 + 360 - guideW/2, 825 - guideH - 4},
		{"一半在左边屏外", macos.Rect{X: -1800, Y: 100, W: 720, H: 560}, -1436, 666},
		{"一半在右边屏外", macos.Rect{X: -300, Y: 100, W: 720, H: 560}, -guideW - 4, 666},
	} {
		if r := guideRect(tc.win, wa); r.X != tc.x || r.Y != tc.y || r.Width != guideW || r.Height != guideH {
			t.Errorf("%s：%+v，期望 (%d, %d)", tc.why, r, tc.x, tc.y)
		}
	}
}

// 从点授权的地方飞过来：先小后大，落在窗口下面；窗口中途挪了，落点跟着挪。减弱动态时直接出现。
func TestGuideFlight(t *testing.T) {
	from, to := mygo.Point{X: 1200, Y: 200}, mygo.Rectangle{X: 484, Y: 666, Width: guideW, Height: guideH}
	at, scale, alpha := guideFlight(from, to, 0)
	if at.X+guideW/2 != 1200 || at.Y+guideH/2 != 200 || scale != 0.3 || alpha != 0.6 {
		t.Fatalf("起点 %+v 大小 %v 不透明度 %v", at, scale, alpha)
	}
	if at, scale, alpha = guideFlight(from, to, 1); at != to || scale != 1 || alpha != 1 {
		t.Fatalf("终点 %+v 大小 %v 不透明度 %v", at, scale, alpha)
	}

	a, _, now := guideApp(t, "Privacy_Accessibility")
	seen := guideSeen{running: true, front: true, win: sysSettingsWin}
	a.guideApply(*now, seen)
	if a.guide.scale != 0.3 || a.guide.pace(*now) > 16*time.Millisecond {
		t.Fatalf("刚露出来应在飞 %+v", a.guide)
	}
	*now = now.Add(guideFlyTime / 2)
	seen.win.X += 50
	a.guideApply(*now, seen)
	*now = now.Add(guideFlyTime)
	a.guideApply(*now, seen)
	if g := a.guide; g.scale != 1 || g.alpha != 1 || !g.flyAt.IsZero() || g.at.X != 534 {
		t.Fatalf("应落在挪过之后的窗口下面 %+v", g)
	}
	*now = now.Add(time.Second)
	if a.guideApply(*now, seen); a.guide.pace(*now) < 100*time.Millisecond {
		t.Fatal("停住以后不用看那么勤")
	}

	reduceMotionPref = true
	t.Cleanup(func() { reduceMotionPref = false })
	a.guideStart("Privacy_Accessibility")
	if a.guideApply(*now, seen); a.guide.scale != 1 || !a.guide.flyAt.IsZero() {
		t.Fatal("减弱动态时应直接出现在原位")
	}
}

// 画面：打开哪个开关、拖图标进去；授权后换成对勾；能点关；拖出去的是应用本身。
func TestGuideView(t *testing.T) {
	a, on, now := guideApp(t, "Privacy_ListenEvent")
	seen := guideSeen{running: true, front: true, win: sysSettingsWin}
	a.guideApply(*now, seen)
	*now = now.Add(time.Second)
	a.guideApply(*now, seen)
	tt := ui.NewTester(a.guideView, guideW+2*guidePad, guideH+2*guidePad)
	tt.SetScale(2)
	tt.Frame()
	if !tt.HasText("打开「Toskr Native」右边的开关") || !tt.HasText("列表里没有？把这个图标拖进去") {
		t.Fatal(tt.Texts())
	}
	shotLD(t, a, tt, "guide")
	appBundle = func() string { return "" }
	tt.Frame()
	if tt.HasText("列表里没有？把这个图标拖进去") {
		t.Fatal("不是从 .app 运行时没有能拖的东西")
	}
	appBundle = func() string { return "/Applications/Toskr Native.app" }

	setLanguage("en", nil)
	tt.Frame()
	if !tt.HasText("Turn on Toskr Native in the list") || !tt.HasText("Not listed? Drag this icon in") {
		t.Fatal(tt.Texts())
	}
	shotLD(t, a, tt, "guide-en")
	setLanguage("zh", nil)

	*on = true
	seen.granted = true
	a.guideApply(*now, seen)
	tt.Frame()
	if !tt.HasText("已经打开") || !tt.HasText("重启 Toskr 后生效") {
		t.Fatal(tt.Texts())
	}
	shotLD(t, a, tt, "guide-done")

	*on = false
	a.guideStart("Privacy_ListenEvent")
	seen.granted = false
	a.guideApply(*now, seen)
	*now = now.Add(time.Second)
	a.guideApply(*now, seen)
	tt.Frame()
	tt.Advance(time.Second)
	mustClick(t, tt, "关闭")
	if a.guide.on {
		t.Fatal("点关闭应收起")
	}
	if !slices.ContainsFunc(diag.Recent(20), func(e diag.Entry) bool { return strings.Contains(e.Msg, "授权指引: 收起（点关闭）") }) {
		t.Fatal(diag.Recent(20))
	}

	d := guideDrag("/Applications/Toskr Native.app")
	if f := d.Formats(); !slices.Contains(f, transfer.FileList) {
		t.Fatal(f)
	}
}
