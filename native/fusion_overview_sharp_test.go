package main

import (
	"image"
	"image/color"
	"image/draw"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
)

// 总览取图按卡片里画面的实际大小要像素（用户 2026-12-15：总览画面模糊——原来不论卡片多大都缩到最长边 560px，
// 2x 屏上 362pt 宽的画面要 724px，只给了 560px 放大着看）。这里锁住请求的尺寸就是排版后的画面大小。
func TestFuseOverviewAsksDisplaySize(t *testing.T) {
	a, _, _, _ := fuseTestApp(t)
	a.fuseEnterTarget()
	f := a.fuse
	oldImage, oldShot := fuseOverviewImage, fuseOverviewShot
	t.Cleanup(func() { fuseOverviewImage, fuseOverviewShot = oldImage, oldShot })
	fuseOverviewImage = nil // 走真实取图的入口，只把最后一步换掉
	fuseCanCapture = func() bool { return true }
	var askW, askH float64
	fuseOverviewShot = func(id uint32, pid int32, w, h float64) (*image.NRGBA, string) {
		askW, askH = w, h
		return image.NewNRGBA(image.Rect(0, 0, int(w*2), int(h*2))), ""
	}
	tt := ui.NewTester(a.fuseFrameView, f.frame.Width, f.frame.Height)
	settled(tt, true)
	if err := tt.Click("窗口总览"); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	tt.Advance(fuseOverviewZoomTime)
	v := f.overview
	if v == nil || v.zoom != nil || v.enter.from.W <= 0 {
		t.Fatal("总览应已展开并排好卡片")
	}
	// 画面绘制在卡片预览框内缩 1pt 处（fuseOverviewImageView 的 inner）
	inner := v.enter.from
	inner.W, inner.H = inner.W-2, inner.H-2
	if askW < float64(inner.W)-.5 || askW > float64(inner.W)+.5 || askH < float64(inner.H)-.5 || askH > float64(inner.H)+.5 {
		t.Fatalf("取图要 %.1f×%.1f pt，卡片里画面是 %.1f×%.1f pt", askW, askH, inner.W, inner.H)
	}
}

// 缩放动画两端画面铺满窗口原位：画的是原生分辨率那张（蓝），中途换一半大的（绿），落到卡片上用卡片的图（红）；
// 打开动画走完放掉大图，点开窗口时再取一次。
func TestFuseOverviewZoomDrawsNativeShot(t *testing.T) {
	a, _, _, now := fuseTestApp(t)
	a.fuseEnterTarget()
	f := a.fuse
	oldImage, oldZoom := fuseOverviewImage, fuseOverviewZoomShot
	t.Cleanup(func() { fuseOverviewImage, fuseOverviewZoomShot = oldImage, oldZoom })
	fuseCanCapture = func() bool { return true }
	solid := func(im draw.Image, c color.Color) {
		draw.Draw(im, im.Bounds(), image.NewUniform(c), image.Point{}, draw.Src)
	}
	fuseOverviewImage = func(uint32, int32) (*image.NRGBA, string) {
		im := image.NewNRGBA(image.Rect(0, 0, 900, 630)) // 卡片画面 462pt × 2 上下
		solid(im, color.NRGBA{R: 220, B: 40, A: 255})
		return im, ""
	}
	shots := 0
	fuseOverviewZoomShot = func(id uint32, pid int32) ([]*image.RGBA, float64) {
		shots++
		w, h := int(f.stage.W)*2, int(f.stage.H)*2
		big, half := image.NewRGBA(image.Rect(0, 0, w, h)), image.NewRGBA(image.Rect(0, 0, w/2, h/2))
		solid(big, color.RGBA{B: 230, A: 255})
		solid(half, color.RGBA{G: 200, A: 255})
		return []*image.RGBA{big, half}, 2
	}
	tt := ui.NewTester(a.fuseFrameView, f.frame.Width, f.frame.Height)
	settled(tt, true)
	stage := fuseStage(f.frame.Width, f.frame.Height)
	cx, cy := stage.X+stage.Width/2, stage.Y+stage.Height/2
	blue := func() bool { c := pxAt(tt, f.frame.Width, cx, cy); return c.B > 200 && c.R < 40 && c.G < 40 }
	click := func(label string) {
		t.Helper()
		if err := tt.Click(label); err != nil {
			t.Fatal(err)
		}
		tt.Frame()
	}

	click("窗口总览")
	v, s := f.overview, f.cur
	if shots != 1 || len(v.shots[s].levels) != 2 || !blue() {
		t.Fatalf("打开总览的第一帧应画原生分辨率的图：取 %d 次，舞台中心 %v", shots, pxAt(tt, f.frame.Width, cx, cy))
	}
	tile, levels, sw := v.cards[s].thumb, v.shots[s].levels, float32(f.stage.W)
	if v.zoomBitmap(s, tile, sw) != levels[0] || v.zoomBitmap(s, tile, sw*.4) != levels[1] || v.zoomBitmap(s, tile, 150) != tile {
		t.Fatal("应按显示的像素挑最小的一张够用的")
	}
	tt.Advance(fuseOverviewZoomTime + 50*time.Millisecond)
	if b := v.enter.from; v.zoom != nil || b.W <= 0 {
		t.Fatal("打开动画应已走完")
	} else if c := pxAt(tt, f.frame.Width, int(b.X+b.W/2), int(b.Y+b.H/2)); c.R < 200 || c.B > 60 {
		t.Fatalf("落到卡片上应画卡片的图，得到 %v", c)
	}
	*now = now.Add(time.Second)
	a.fuseOverviewTick(f)
	if v.shots != nil || shots != 1 {
		t.Fatal("打开动画走完应放掉大图，刷新卡片不再取大图")
	}

	click("Cursor · 空闲 · ⌘1")
	if v.zoom == nil || shots != 2 || len(v.shots[s].levels) != 2 {
		t.Fatalf("点开窗口应给它取放大用图，取了 %d 次", shots)
	}
	tt.Advance(fuseOverviewZoomTime - 20*time.Millisecond)
	if !blue() {
		t.Fatalf("放大到接近铺满时应画原生分辨率的图，舞台中心 %v", pxAt(tt, f.frame.Width, cx, cy))
	}
}

// 放大用图取得慢：首卡先到，等满 100ms 后打开动画用卡片的图起步（不是应用图标），图到了再换上。
func TestFuseOverviewZoomShotLate(t *testing.T) {
	a, _, _, _ := fuseTestApp(t)
	a.fuseEnterTarget()
	f := a.fuse
	oldImage, oldZoom, oldAsync := fuseOverviewImage, fuseOverviewZoomShot, fuseAsync
	t.Cleanup(func() { fuseOverviewImage, fuseOverviewZoomShot, fuseAsync = oldImage, oldZoom, oldAsync })
	fuseCanCapture = func() bool { return true }
	solid := func(im draw.Image, c color.Color) {
		draw.Draw(im, im.Bounds(), image.NewUniform(c), image.Point{}, draw.Src)
	}
	fuseOverviewImage = func(uint32, int32) (*image.NRGBA, string) {
		im := image.NewNRGBA(image.Rect(0, 0, 900, 630))
		solid(im, color.NRGBA{R: 220, B: 40, A: 255})
		return im, ""
	}
	tt := ui.NewTester(a.fuseFrameView, f.frame.Width, f.frame.Height)
	settled(tt, true)
	stage := fuseStage(f.frame.Width, f.frame.Height)
	center := func() ui.Color { return pxAt(tt, f.frame.Width, stage.X+stage.Width/2, stage.Y+stage.Height/2) }
	var before ui.Color
	fuseOverviewZoomShot = func(uint32, int32) ([]*image.RGBA, float64) {
		tt.Frame()                         // 首卡到了、放大用图还在取：开始等
		tt.Advance(130 * time.Millisecond) // 取图期间界面照走：等满 100ms 后开始缩
		before = center()
		big := image.NewRGBA(image.Rect(0, 0, int(f.stage.W)*2, int(f.stage.H)*2))
		solid(big, color.RGBA{B: 230, A: 255})
		return []*image.RGBA{big}, 2
	}
	var jobs []func()
	fuseAsync = func(fn func()) { jobs = append(jobs, fn) } // 取图排着，由测试决定什么时候跑
	if err := tt.Click("窗口总览"); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	for len(jobs) > 0 { // 打开总览 → 排一轮取图 → 首卡 → 放大用图（桩里界面照走 130ms）
		job := jobs[0]
		jobs = jobs[1:]
		job()
	}
	v := f.overview
	if v == nil {
		t.Fatal("应已打开总览")
	}
	if before.R < 200 || before.B > 60 || v.enter.start.IsZero() {
		t.Fatalf("放大用图没到时应已用卡片的图开始缩，舞台中心 %v", before)
	}
	tt.Frame()
	if c := center(); c.B < 200 || c.R > 40 || v.shots[f.cur].pending {
		t.Fatalf("放大用图到了应换上，舞台中心 %v", c)
	}
}
