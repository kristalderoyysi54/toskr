package main

import (
	"image"
	"image/color"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
)

// photoTestApp：两扇窗的融合，截图过渡打开；取图换成一张纯色图，记下取了几次、是不是都在后台取的。
func photoTestApp(t *testing.T) (*app, *fakeFuseHost, *int) {
	t.Helper()
	a, h := splitTestApp(t)
	oldLive, oldGrab, oldCan, oldAsync, oldSleep, oldReduce := fusePhotoLive, fusePhotoGrab, fuseCanCapture, fuseAsync, fuseSleep, reduceMotionPref
	t.Cleanup(func() {
		fusePhotoLive, fusePhotoGrab, fuseCanCapture, fuseAsync, fuseSleep, reduceMotionPref = oldLive, oldGrab, oldCan, oldAsync, oldSleep, oldReduce
	})
	async, grabs := false, 0
	fusePhotoLive = func(*fusion) bool { return true }
	fuseCanCapture = func() bool { return true }
	fuseSleep = func(time.Duration) {}
	reduceMotionPref = false
	fuseAsync = func(fn func()) {
		async = true
		defer func() { async = false }()
		fn()
	}
	fusePhotoGrab = func(id uint32, pid int32, w, h float64) *image.NRGBA {
		if !async {
			t.Error("取图跑在界面线程上")
		}
		grabs++
		img := image.NewNRGBA(image.Rect(0, 0, 16, 10))
		for i := 0; i < 16*10; i++ {
			img.Set(i%16, i/16, color.NRGBA{R: 220, A: 255})
		}
		return img
	}
	return a, h, &grabs
}

// 换窗口：取新窗口的图，渐显盖住洞（不先盖同色底板），新窗口到了图跟着撤
func TestFusePhotoSwitch(t *testing.T) {
	a, _, grabs := photoTestApp(t)
	f := a.fuse
	next := f.slots[0]
	if next == f.cur {
		next = f.slots[1]
	}
	tt := ui.NewTester(a.fuseFrameView, 900, 560)
	settled(tt, false)
	hole := fuseStage(900, 560)
	cx, cy := hole.X+hole.Width/2, hole.Y+hole.Height/2
	red := func() uint8 { return tt.Image().RGBAAt(cx, cy).R }
	before := red()
	a.fuseSwitch(next)
	if *grabs != 1 || f.photo == nil || len(f.photo.pics) != 1 || f.photo.pics[0].slot != next || !f.cover {
		t.Fatalf("换窗口应取一张新窗口的图盖上：取图 %d 次 %+v", *grabs, f.photo)
	}
	tt.Frame()
	tt.Advance(40 * time.Millisecond)
	tt.Frame()
	mid := red()
	tt.Advance(400 * time.Millisecond)
	tt.Frame()
	if full := red(); !(before < mid && mid < full && full >= 200) {
		t.Fatal("图应从透明渐显盖满洞", before, mid, full)
	}
	fuseTicks(a, 2) // 新窗口到了最上面
	if f.want != nil || f.cover || f.photo != nil {
		t.Fatal("新窗口到了，盖板和图都该撤", f.want, f.cover, f.photo)
	}
	settled(tt, false)
	if red() != before {
		t.Fatal("撤掉后洞里应露出窗口", red(), before)
	}
}

// 这些情况照旧盖同色底板、不取图：没有录屏授权、减弱动态、窗口在别处、总览开着、刚取过（连切）
func TestFusePhotoGates(t *testing.T) {
	cases := map[string]func(a *app){
		"无授权":  func(*app) { fuseCanCapture = func() bool { return false } },
		"减弱动态": func(*app) { reduceMotionPref = true },
		"离开":   func(a *app) { a.fuse.slots[0].away, a.fuse.slots[1].away = true, true },
		"总览":   func(a *app) { a.fuseToggleOverview(a.fuse) },
		"连切":   func(a *app) { a.fuse.photoAt = fuseNow() },
	}
	for name, set := range cases {
		a, _, grabs := photoTestApp(t)
		f := a.fuse
		set(a)
		next := f.slots[0]
		if next == f.cur {
			next = f.slots[1]
		}
		a.fuseSwitch(next)
		if *grabs != 0 || f.photo != nil {
			t.Fatalf("%s：不该取图，取了 %d 次", name, *grabs)
		}
	}
	// 取不到图：改盖同色底板
	a, _, _ := photoTestApp(t)
	f := a.fuse
	fusePhotoGrab = func(uint32, int32, float64, float64) *image.NRGBA { return nil }
	next := f.slots[0]
	if next == f.cur {
		next = f.slots[1]
	}
	a.fuseSwitch(next)
	if f.photo != nil || !f.cover {
		t.Fatal("取不到图应改盖底板", f.photo, f.cover)
	}
}

// 拖左栏图标开始并排：松手后拿落点块里的图挪到并排位置，两扇摆好、图挪到位后撤
func TestFusePhotoSplitRail(t *testing.T) {
	a, _, grabs := photoTestApp(t)
	f := a.fuse
	tt := ui.NewTester(a.fuseFrameView, 900, 560)
	settled(tt, false)
	dragRailTo(t, tt, "Cursor · 空闲", 200, 180)
	settled(tt, false)
	taken := *grabs
	tt.Release(200, 180)
	tt.Frame()
	if f.split == nil || f.photo == nil || f.photo.split != f.split || len(f.photo.pics) != 2 || !f.photo.placed {
		t.Fatalf("松手后应盖着两张图过渡到并排位置：%+v", f.photo)
	}
	if *grabs != taken {
		t.Fatal("松手时不该再取图：拖动时取过了", taken, *grabs)
	}
	l := f.photo.pics[0].to
	if l.X != float32(fuseStage(900, 560).X) || l.W <= 0 || f.photo.pics[1].to.X <= l.X+l.W {
		t.Fatal("图要去的位置应按两扇实际的位置", f.photo.pics[0].to, f.photo.pics[1].to)
	}
	settled(tt, false)
	if f.photo != nil {
		t.Fatal("摆好、图挪到位后应撤掉")
	}
	// 减弱动态：不做过渡
	b, _, _ := photoTestApp(t)
	reduceMotionPref = true
	tb := ui.NewTester(b.fuseFrameView, 900, 560)
	settled(tb, false)
	dragRailTo(t, tb, "Cursor · 空闲", 200, 180)
	tb.Release(200, 180)
	tb.Frame()
	if b.fuse.split == nil || b.fuse.photo != nil {
		t.Fatal("减弱动态时直接并排，不盖图")
	}
}

// 左栏拖到舞台上取落点块的图：正式运行时 fuseOverviewImage 是 nil，不能直接调（以前会让应用崩掉）
func TestFuseSplitCardsGrabInRelease(t *testing.T) {
	a, _ := splitTestApp(t)
	f := a.fuse
	oldImg, oldCan, oldShot := fuseOverviewImage, fuseCanCapture, fuseOverviewShot
	t.Cleanup(func() { fuseOverviewImage, fuseCanCapture, fuseOverviewShot = oldImg, oldCan, oldShot })
	fuseOverviewImage = nil
	fuseCanCapture = func() bool { return true }
	shots := 0
	fuseOverviewShot = func(uint32, int32, float64, float64) (*image.NRGBA, string) {
		shots++
		return image.NewNRGBA(image.Rect(0, 0, 4, 4)), ""
	}
	d := &fuseRailDrag{source: f.slots[1]}
	a.fuseSplitCards(f, d, &fuseSplit{slots: [2]*fuseSlot{f.slots[0], f.slots[1]}, ratio: .5})
	if shots != 2 {
		t.Fatal("应按总览的取图方式取两张", shots)
	}
}
