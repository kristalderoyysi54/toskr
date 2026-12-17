package main

import (
	"image"
	"image/color"
	"slices"
	"testing"
	"time"

	"github.com/egoist/mygo"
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

// 换窗口不取图（用户 2026-12-16「换窗口快一倍」）：盖同色底板，新窗口一到最上面就撤，不等监督循环的下一拍
func TestFuseSwitchVeil(t *testing.T) {
	a, _, grabs := photoTestApp(t)
	f := a.fuse
	var slept []time.Duration
	fuseSleep = func(d time.Duration) { slept = append(slept, d) }
	next := f.slots[0]
	if next == f.cur {
		next = f.slots[1]
	}
	a.fuseSwitch(next)
	if *grabs != 0 || f.photo != nil {
		t.Fatalf("换窗口不该取图：取了 %d 次", *grabs)
	}
	if len(slept) == 0 || slept[0] != fuseVeilLead {
		t.Fatal("盖板应先淡入一小段再叫新窗口上来", slept)
	}
	if f.cover || f.want != next {
		t.Fatal("新窗口到了最上面、在舞台上：盖板当场撤，want 照旧留给监督循环清", f.cover, f.want)
	}
}

// 新窗口没上来：盖板一直盖到监督循环认定（不提前撤）；上一下的盖板还没撤时连切，不再等盖板淡入
func TestFuseSwitchVeilWaits(t *testing.T) {
	a, h, _ := photoTestApp(t)
	f := a.fuse
	var slept []time.Duration
	fuseSleep = func(d time.Duration) { slept = append(slept, d) }
	h.noRaise = true
	next := f.slots[0]
	if next == f.cur {
		next = f.slots[1]
	}
	a.fuseSwitch(next)
	if !f.cover {
		t.Fatal("新窗口没上来，盖板不该撤")
	}
	if n := len(slept); n != 1+fuseRaiseTries {
		t.Fatal("应先淡入，再隔一小段看一次新窗口到没到", slept)
	}
	slept = nil
	h.noRaise = false
	a.fuseSwitch(f.slots[slices.Index(f.slots, next)^1])
	if len(slept) != 0 {
		t.Fatal("盖板还盖着时连切：不该再等盖板淡入", slept)
	}
	if f.cover {
		t.Fatal("这次新窗口上来了：盖板应撤")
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
	a.fuseSplitCards(f, d, fuseSplitAt(f.slots[0], f.slots[1], .5, false))
	if shots != 2 {
		t.Fatal("应按总览的取图方式取两张", shots)
	}
}

// 结束并排：先盖上外框的颜色，几扇铺满后再撤（和并排开场对称）；应用迟迟不答复时过了 fuseVeilEndMax 也撤
func TestFuseEndSplitVeil(t *testing.T) {
	a, _, _ := photoTestApp(t)
	f := a.fuse
	l, r := f.slots[0], f.slots[1]
	a.fusePlaceSplit(f, fuseSplitOf(l, r), l, nil)
	if f.split == nil || f.cover {
		t.Fatal("应先并排上、不盖盖板", f.split, f.cover)
	}
	var jobs []func()
	fuseAsync = func(fn func()) { jobs = append(jobs, fn) }
	a.fuseEndSplit()
	if len(jobs) != 1 || !f.cover {
		t.Fatal("结束并排应先盖上盖板，铺满放到后台", len(jobs), f.cover)
	}
	fuseTicks(a, 2)
	if !f.cover {
		t.Fatal("几扇还没铺满：监督循环不该撤盖板")
	}
	jobs[0]()
	if f.cover {
		t.Fatal("铺满后盖板应撤")
	}
	// 应用不答复：过了上限照样撤
	a.fusePlaceSplit(f, fuseSplitOf(l, r), l, nil)
	jobs = nil
	a.fuseEndSplit()
	now := fuseNow().Add(fuseVeilEndMax + 50*time.Millisecond)
	fuseNow = func() time.Time { return now }
	fuseTicks(a, 1)
	if f.cover {
		t.Fatal("等太久盖板也该撤")
	}
}

// 焦点模式点侧栏的缩略图：那张图从卡片的位置长到舞台（不另取图），长到了才叫真窗口上来，它到了图跟着盖板撤
func TestFuseFocusGrow(t *testing.T) {
	a, _, grabs := photoTestApp(t)
	t.Cleanup(func() { fuseFocusGeoAt.Store(nil) })
	f := a.fuse
	var slept []time.Duration
	fuseSleep = func(d time.Duration) { slept = append(slept, d) }
	a.fuseFocusToggle("测试")
	fuseTicks(a, 3)
	s := f.focusList()[0]
	img := image.NewNRGBA(image.Rect(0, 0, 16, 10))
	for i := 0; i < 16*10; i++ {
		img.Set(i%16, i/16, color.NRGBA{R: 220, A: 255})
	}
	f.focus.thumbs[s] = ui.NewBitmap(img)
	tt := ui.NewTester(a.fuseFrameView, f.frame.Width, f.frame.Height)
	settled(tt, false)
	from := f.focus.cards[s]
	if from.W <= 0 || from.H <= 0 {
		t.Fatal("侧栏画卡片时应记下缩略图的位置", from)
	}
	taken := *grabs
	var jobs []func()
	fuseAsync = func(fn func()) { jobs = append(jobs, fn) }
	slept = nil
	a.fuseSwitch(s)
	ph := f.photo
	if ph == nil || ph.split != nil || len(ph.pics) != 1 || ph.pics[0].from != from || ph.pics[0].slot != s || !f.cover || *grabs != taken {
		t.Fatalf("应拿侧栏里那张图从卡片长到舞台、不另取图：%+v", ph)
	}
	hole := fuseStage(f.frame.Width, f.frame.Height)
	cx, cy := hole.X+hole.Width/2, hole.Y+hole.Height/2
	tt.Frame()
	if r := tt.Image().RGBAAt(cx, cy).R; r >= 200 {
		t.Fatal("第一帧图应在卡片上，还没盖到舞台中间", r)
	}
	tt.Advance(fuseFocusGrow.Duration + 50*time.Millisecond)
	tt.Frame()
	if r := tt.Image().RGBAAt(cx, cy).R; r < 200 {
		t.Fatal("长到位后图应盖满舞台", r)
	}
	fuseAsync = func(fn func()) { fn() }
	jobs[0]()
	if len(slept) == 0 || slept[0] != fuseFocusGrow.Duration {
		t.Fatal("应等图长到位再叫真窗口上来", slept)
	}
	if f.cover || f.photo != nil {
		t.Fatal("真窗口到了：盖板和图一起撤", f.cover, f.photo)
	}
}

// 最大化：洞里先盖上盖板、外框当场长到目标，长到了才请应用改大小，改完盖板撤；应用不肯改时外框退回原样
func TestFuseFrameLead(t *testing.T) {
	a, h, _ := photoTestApp(t)
	f := a.fuse
	start, win := f.frame, h.wins[f.cur.ID]
	before := win.win.Frame
	var jobs []func()
	fuseAsync = func(fn func()) { jobs = append(jobs, fn) }
	work := f.frameWork()
	a.fuseZoomBy(f, work, "测试")
	if !f.cover || f.resize == nil || !f.resize.busy || f.frame != start || len(jobs) != 1 {
		t.Fatal("点了先盖上盖板、占着改大小，外框在后台长", f.cover, f.frame)
	}
	jobs[0]() // 外框长的那一段
	if f.frame != work || win.win.Frame != before || len(jobs) != 2 {
		t.Fatalf("外框应先长到目标，窗口还没动：外框 %+v 窗口 %+v", f.frame, win.win.Frame)
	}
	if !f.cover {
		t.Fatal("窗口落进去之前盖板不撤")
	}
	jobs[1]() // 请应用改大小
	if f.resize != nil || f.cover || win.win.Frame == before {
		t.Fatalf("窗口落进去后改大小结束、盖板撤：resize=%v cover=%v 窗口 %+v", f.resize != nil, f.cover, win.win.Frame)
	}
	// 还原时应用不肯改：外框退回
	f.zoomed, f.unzoom = mygo.Rectangle{}, mygo.Rectangle{}
	start = f.frame
	jobs = nil
	a.fuseZoomBy(f, mygo.Rectangle{X: work.X + 40, Y: work.Y + 30, Width: work.Width - 200, Height: work.Height - 120}, "测试")
	jobs[0]()
	if f.frame == start {
		t.Fatal("外框应先长到目标")
	}
	h.untrusted = true
	jobs[1]()
	h.untrusted = false
	if f.frame != start || f.resize != nil || f.cover {
		t.Fatalf("应用不肯改：外框退回原样、盖板撤：%+v → %+v", start, f.frame)
	}
}
