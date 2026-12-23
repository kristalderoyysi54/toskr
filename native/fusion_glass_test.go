package main

import (
	"testing"
	"time"

	"github.com/egoist/mygo"
	"github.com/egoist/mygo/ui"

	"github.com/toskr/native/internal/store"
)

// 底按设置走：毛玻璃 / 清透用系统玻璃，毛玻璃的浓度与主面板平时一样，清透加浓；设为「无」、不透明主题用实底。
func TestFuseGlassFollowsSettings(t *testing.T) {
	a, _, _, _ := fuseTestApp(t, "笔记")
	a.fuseEnterTarget()
	scheme := curScheme
	t.Cleanup(func() { curScheme = scheme })
	var g fuseGlass
	ground := func(set func(*store.Settings)) fuseGlass {
		a.patchSettings(set)
		tt := ui.NewTester(func(c *ui.Context) { g = a.fuseGlass(tok(c), "面板底", &a.fuse.glassLogged) }, 100, 100)
		tt.Frame()
		return g
	}
	if g := ground(func(s *store.Settings) { s.Glass = "glass" }); !g.on || g.style != 0 || g.tint != lightTokens.window {
		t.Fatalf("毛玻璃：%+v", g)
	}
	if g := ground(func(s *store.Settings) { s.PanelOpacity = 0.31 }); absInt(int(g.tint.A)-79) > 1 {
		t.Fatalf("毛玻璃、底色浓度减半：%+v", g)
	}
	for _, x := range []struct{ set, want float64 }{{0, 0.86}, {0.31, 0.745}, {1, 1}} { // 清透加浓，仍随设置变
		if g := ground(func(s *store.Settings) { s.Glass, s.PanelOpacity = "clear", x.set }); !g.on || g.style != 1 || absInt(int(g.tint.A)-int(x.want*255)) > 1 {
			t.Fatalf("清透、底色浓度 %v 应加浓到 %v：%+v", x.set, x.want, g)
		}
	}
	if spec, ok := g.NativeGlass(); !ok || spec.Style != 1 {
		t.Fatalf("应向系统要清透玻璃：%+v %v", spec, ok)
	}
	if g := ground(func(s *store.Settings) { s.Glass = "none" }); g.on || g.opaque.A != 255 {
		t.Fatalf("设为「无」应是实底：%+v", g)
	}
	curScheme = "platinum"
	if g := ground(func(s *store.Settings) { s.Glass = "glass" }); g.on {
		t.Fatalf("不透明主题应是实底：%+v", g)
	}
}

// 底板垫在面板内容下面：滑到一半和停稳后，字都画在底板上，不被盖住。
func TestFuseGroundUnderContent(t *testing.T) {
	a, _, _, _ := fuseTestApp(t, "一条笔记")
	a.fuseEnterTarget()
	a.fuseSetOpen(true)
	inkSeen := func(tt *ui.Tester) (n int) {
		img := tt.Image()
		for y := 0; y < 200; y++ {
			for x := 60; x < 280; x++ {
				if p := img.RGBAAt(x, y); p.A == 255 && p.R < 150 {
					n++
				}
			}
		}
		return n
	}
	tt := ui.NewTester(a.panelView, 380, 560)
	a.fuse.slide = fusePanelSlide{active: true, content: 1, frame: mygo.Rectangle{X: 40, Width: 340, Height: 560}}
	tt.Frame()
	if n := inkSeen(tt); n < 40 {
		t.Fatalf("滑动途中内容被底板盖住，深色像素 %d", n)
	}
	a.fuseResetSlide(a.fuse)
	settled(tt, false)
	if n := inkSeen(tt); n < 40 {
		t.Fatalf("停稳后内容被底板盖住，深色像素 %d", n)
	}
}

// 提示气泡在哪里都是不透明的纸色，不跟「毛玻璃背景」走：没开融合时、融合里（侧脊旁、角落）都一样。
func TestHUDPaperEverywhere(t *testing.T) {
	a, _, _, _ := fuseTestApp(t)
	tt := ui.NewTester(a.hudView, hudW, hudH)
	tt.SetDark(true)
	check := func(where string) {
		t.Helper()
		for _, glass := range []string{"glass", "clear", "none"} {
			a.patchSettings(func(s *store.Settings) { s.Glass = glass })
			a.hudKind, a.hudText, a.hudUndo, a.hudAt = "info", "已捕获", func() {}, time.Time{}
			settled(tt, true)
			if p := pxAt(tt, hudW, 120, 12); p.R < 180 || p.A != 255 { // 气泡上沿的留白
				t.Fatalf("%s、毛玻璃背景 %s：应是不透明的纸色，得到 %+v", where, glass, p)
			}
		}
	}
	check("没开融合")
	a.fuseEnterTarget()
	for _, side := range []bool{true, false} {
		a.hudDock, a.hudSide = a.fusePanelBounds(), side
		check("融合里")
	}
}
