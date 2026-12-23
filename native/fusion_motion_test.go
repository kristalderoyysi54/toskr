package main

import (
	"testing"
	"time"

	"github.com/egoist/mygo"
	"github.com/egoist/mygo/ui"
)

func TestFuseDrawerMotion(t *testing.T) {
	closed := mygo.Rectangle{X: 334, Width: fuseSpineW, Height: 560}
	open := mygo.Rectangle{Width: 334 + fuseSpineW, Height: 560}
	start := fusePanelSlide{active: true, frame: closed, opacity: 1}
	if start.duration(true) != 220*time.Millisecond || start.duration(false) != 200*time.Millisecond {
		t.Fatal("桌面端抽屉的展开或收起时长改变")
	}
	for _, p := range []float64{0, .15, .30, .5, .74, .95, 1} {
		got := start.sample(open, true, p)
		if p >= .30 && got.opacity != 0 || p <= .35 && got.content != 0 {
			t.Fatalf("开合文字不应重叠，进度 %g，%+v", p, got)
		}
		if back := got.sample(closed, false, 0); back != got {
			t.Fatalf("中途反向起点跳动，原来 %+v，反向 %+v", got, back)
		}
		if end := got.sample(closed, false, 1); end != start {
			t.Fatalf("反向末帧没有回到原状，%+v", end)
		}
	}
	start.keyboard = true
	if start.duration(true) >= 220*time.Millisecond || start.duration(false) >= 200*time.Millisecond {
		t.Fatal("键盘开合应缩短时长")
	}
	start.reduced = true
	if start.duration(true) != 150*time.Millisecond || start.duration(false) != 150*time.Millisecond {
		t.Fatal("减弱动态效果应优先于键盘时长")
	}
	for _, p := range []float64{0, .25, .5, .75} {
		if got := start.sample(open, true, p); got.frame != open || got.sample(closed, false, p).frame != open {
			t.Fatal("减弱动态效果不应生成中间尺寸")
		}
	}
}

func TestFuseDrawerFocusAndInterrupt(t *testing.T) {
	a, _, _, _ := fuseTestApp(t)
	a.fuseEnterTarget()
	f := a.fuse
	tt := ui.NewTester(a.panelView, 380, 560)
	tt.UseScreenReader()
	tt.Frame()
	if err := tt.Click("打开 Toskr"); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	if !f.open || !tt.Focused("Toskr") {
		t.Fatal("打开后焦点应位于面板标题")
	}
	tt.Key(0, ui.KeyEscape)
	tt.Frame()
	if f.open || !tt.Focused("打开 Toskr") {
		t.Fatal("Esc 收回后应将面板内焦点归还给原入口")
	}
	mustClick(t, tt, "打开笔记")
	if !f.cardOn() || f.open || !tt.Focused("笔记") {
		t.Fatal("卡片打开后焦点应位于卡片标题")
	}
	tt.Key(0, ui.KeyEscape)
	tt.Frame()
	if f.cardOn() || !tt.Focused("打开笔记") {
		t.Fatal("Esc 收起卡片后焦点应回到那一格")
	}
	f.slide = fusePanelSlide{active: true, frame: mygo.Rectangle{X: 292, Width: 88, Height: 560}, opacity: .7}
	tt.Frame()
	if err := tt.Click("打开任务"); err != nil || !f.cardOn() || f.slide.active || a.page != pageTasks {
		t.Fatalf("收回中点击入口应当立即打开卡片，%v", err)
	}
	a.fuseCardClose("测试")
	tt.Frame()
	if err := tt.Click("当前窗口的融合工具"); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	if !f.open || f.cur.App == "" || !tt.Focused(f.cur.App) {
		t.Fatal("工具页打开后应聚焦工具标题（当前窗口名）")
	}
	tt.Key(0, ui.KeyEscape)
	tt.Frame()
	if f.open || !tt.Focused("当前窗口的融合工具") {
		t.Fatal("工具页关闭后应回到对应的侧脊入口")
	}
}

func TestFuseDrawerOpaque(t *testing.T) {
	for _, dark := range []bool{false, true} {
		a, _, _, _ := fuseTestApp(t, "短", "一条需要换行的非常长的笔记，展开收回期间不应因为外层宽度改变而逐帧换行。")
		a.fuseEnterTarget()
		tt := ui.NewTester(a.panelView, 380, 560)
		tt.SetDark(dark)
		tt.SetVibrancy(true)
		tt.SetPreferences(ui.Preferences{ReduceMotion: true})
		tt.Frame()
		if !a.fuse.slide.reduced {
			t.Fatal("侧脊未记录系统减弱动态效果")
		}
		tt.SetPreferences(ui.Preferences{})
		a.fuseSetOpen(true)
		f := a.fuse
		f.slide = fusePanelSlide{active: true, frame: mygo.Rectangle{X: 120, Width: 260, Height: 560}}
		tt.Frame()
		img := tt.Image()
		if img.RGBAAt(105, 280).A != 0 || img.RGBAAt(135, 280).A != 255 || a.fusePanelHit() != f.slide.frame {
			t.Fatalf("绘制范围应与交互区域一致，面板内应完全不透明，深色 %v", dark)
		}
		a.fuseResetSlide(f)
		tt.Frame()
		if tt.Image().RGBAAt(4, 280).A != 255 {
			t.Fatalf("面板展开后不应透出底层文字，深色 %v", dark)
		}
	}
}

func TestFuseDrawerAnimationFrames(t *testing.T) {
	a, _, _, _ := fuseTestApp(t, "笔记")
	a.fuseEnterTarget()
	a.fuseSetOpen(true)
	f := a.fuse
	tt := ui.NewTester(a.panelView, 380, 560)
	full := mygo.Rectangle{Width: 380, Height: 560}
	spine := mygo.Rectangle{X: 380 - fuseSpineW, Width: fuseSpineW, Height: 560}
	f.slide = fusePanelSlide{active: true, frame: spine, opacity: 1}
	f.slide.motion = &fusePanelMotion{from: f.slide, to: full, start: tt.Now(), duration: f.slide.duration(true)}
	tt.Frame()
	if f.slide.frame != spine || tt.Image().RGBAAt(100, 280).A != 0 {
		t.Fatal("首帧不应提前显示整块底板")
	}
	tt.Advance(70 * time.Millisecond)
	if f.slide.frame.Width <= spine.Width || f.slide.frame.Width >= full.Width || f.slide.content > 0 || f.slide.opacity > 0 {
		t.Fatalf("中途应只有移动的不透明底板，%+v", f.slide)
	}
	tt.Advance(200 * time.Millisecond)
	tt.Frame()
	if f.slide.frame != full || f.slide.content != 1 || f.slide.opacity != 0 {
		t.Fatalf("末帧应与面板重合，%+v", f.slide)
	}
	f.open = false
	f.slide.motion = nil
	f.slide.motion = &fusePanelMotion{from: f.slide, to: spine, start: tt.Now(), duration: f.slide.duration(false)}
	tt.Frame()
	tt.Advance(240 * time.Millisecond)
	tt.Frame()
	if f.slide.frame != spine || f.slide.content != 0 || f.slide.opacity != 1 {
		t.Fatalf("收回末帧应与侧脊重合，%+v", f.slide)
	}
}
