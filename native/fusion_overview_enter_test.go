package main

import (
	"image"
	"image/color"
	"image/draw"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
)

// 用单色标记当前窗口，直接量渲染结果，避免只测计时器就误以为内容在移动。
func overviewMarked(t *testing.T, f *fusion) {
	t.Helper()
	old := fuseOverviewImage
	t.Cleanup(func() { fuseOverviewImage = old })
	id := f.cur.ID
	fuseCanCapture = func() bool { return true }
	fuseOverviewImage = func(w uint32, _ int32) (*image.NRGBA, string) {
		if w != id {
			return nil, ""
		}
		im := image.NewNRGBA(image.Rect(0, 0, 480, 300))
		draw.Draw(im, im.Bounds(), image.NewUniform(color.NRGBA{R: 224, B: 70, A: 255}), image.Point{}, draw.Src)
		return im, ""
	}
}

func overviewRed(tt *ui.Tester) image.Rectangle {
	im := tt.Image()
	var bounds image.Rectangle
	for y := 10; y < im.Bounds().Dy(); y += 4 {
		for x := 50; x < im.Bounds().Dx()-55; x += 4 {
			if c := im.RGBAAt(x, y); c.R > 200 && c.G < 30 && c.B < 90 && c.A > 235 {
				bounds = bounds.Union(image.Rect(x, y, x+1, y+1))
			}
		}
	}
	return bounds
}

func TestFuseOverviewRailRoundTrip(t *testing.T) {
	a, h := splitTestApp(t)
	f := a.fuse
	slot, stage := f.cur, f.stage
	overviewMarked(t, f)
	tt := ui.NewTester(a.fuseFrameView, 1080, 675)
	settled(tt, true)
	click := func() {
		t.Helper()
		if err := tt.Click("窗口总览"); err != nil {
			t.Fatal(err)
		}
		tt.Frame()
	}
	click()
	start := overviewRed(tt)
	tt.Advance(92 * time.Millisecond)
	mid := overviewRed(tt)
	tt.Advance(fuseOverviewZoomTime)
	card := overviewRed(tt)
	row, ok := tt.Find("Claude · 空闲 · ⌘2")
	if !ok || start.Dx() < 930 || start.Dx() <= mid.Dx() || mid.Dx() <= card.Dx() || card.Dx() < 160 ||
		float32(card.Min.X) < row.X || float32(card.Max.X) > row.X+row.W+2 || f.inputRegions() != nil {
		t.Fatalf("当前窗口应缩入第二张卡片 %v → %v → %v，卡片 %v", start, mid, card, row)
	}
	click()
	if f.overview == nil || !f.overview.expanding(slot) {
		t.Fatal("再次点左侧入口应放大还原")
	}
	tt.Advance(95 * time.Millisecond)
	if now := overviewRed(tt); now.Dx() <= card.Dx() || now.Dx() >= start.Dx() || f.inputRegions() != nil {
		t.Fatal("还原没有从卡片展开", now)
	}
	fuseTicks(a, 2)
	tt.Advance(fuseOverviewZoomTime)
	tt.Advance(fuseOverviewSettle + 40*time.Millisecond)
	if f.overview != nil || f.inputRegions() == nil || f.cur != slot || f.stage != stage || h.wins[slot.ID].win.Frame != stage {
		t.Fatal("没有交还原窗口")
	}
}

func TestFuseOverviewReverseSplit(t *testing.T) {
	a, _ := splitTestApp(t)
	f := a.fuse
	a.fusePlaceSplit(f, &fuseSplit{slots: [2]*fuseSlot{f.slots[0], f.slots[1]}, ratio: .62}, f.slots[1], nil)
	fuseTicks(a, 5)
	pair := *f.split
	overviewMarked(t, f)
	tt := ui.NewTester(a.fuseFrameView, f.frame.Width, f.frame.Height)
	settled(tt, false)
	a.fuseToggleOverview(f)
	tt.Frame()
	first := overviewRed(tt)
	if first.Min.X < f.frame.Width/2 || first.Dx() < 480 {
		t.Fatal("当前右窗应从实际分屏位置缩入", first)
	}
	tt.Advance(90 * time.Millisecond)
	mid := overviewRed(tt)
	if err := tt.Click("窗口总览"); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	reverse := overviewRed(tt)
	if f.overview == nil || reverse.Empty() || reverse.Dx() < mid.Dx()-12 || reverse.Dx() > mid.Dx()+12 {
		t.Fatalf("缩入中途再次点击应原地反向 %v → %v", mid, reverse)
	}
	fuseTicks(a, 3)
	tt.Advance(time.Second)
	if f.overview != nil || *f.split != pair || f.cur != pair.slots[1] {
		t.Fatal("返回改变了双窗")
	}
}

func TestFuseOverviewFirstCapture(t *testing.T) {
	a, _ := splitTestApp(t)
	f := a.fuse
	overviewMarked(t, f)
	grab := fuseOverviewImage
	n := 0
	fuseOverviewImage = func(id uint32, pid int32) (*image.NRGBA, string) {
		n++
		if n == 1 && id != f.cur.ID {
			t.Fatal("应优先采集当前窗口")
		}
		if n == 2 && f.overview.cards[f.cur].thumb == nil {
			t.Fatal("当前画面不应等待其余成员采集")
		}
		return grab(id, pid)
	}
	a.fuseToggleOverview(f)
	if n != 2 || f.overview.busy {
		t.Fatal("首轮采集未结束")
	}
}

func TestFuseOverviewCurrentOffscreen(t *testing.T) {
	a, h := splitTestApp(t)
	for i, name := range []string{"Alma", "Terminal", "Finder", "Safari"} {
		fuseAddWin(a, h, uint32(i+9), int32(i+44), name, fuseWinB)
		a.fuseEnterTarget()
	}
	f := a.fuse
	a.fuseSwitch(f.slots[len(f.slots)-1])
	fuseTicks(a, 6)
	overviewMarked(t, f)
	tt := ui.NewTester(a.fuseFrameView, 580, 340)
	settled(tt, false)
	a.fuseToggleOverview(f)
	tt.Frame()
	tt.Advance(60 * time.Millisecond)
	tt.Advance(80 * time.Millisecond)
	tt.Advance(220 * time.Millisecond)
	r := overviewRed(tt)
	if r.Dx() < 130 || r.Min.Y < 56 || r.Max.Y > 340 {
		t.Fatal("末行当前卡片没有滚入可见区域", r, f.overview.enter.from)
	}
}

func TestFuseOverviewSlowCapture(t *testing.T) {
	a, _ := splitTestApp(t)
	f := a.fuse
	overviewMarked(t, f)
	tt := ui.NewTester(a.fuseFrameView, 1080, 675)
	settled(tt, true)
	var jobs []func()
	fuseAsync = func(fn func()) { jobs = append(jobs, fn) }
	a.fuseToggleOverview(f)
	tt.Frame()
	tt.Advance(55 * time.Millisecond)
	if f.inputRegions() != nil || pxAt(tt, 1080, 600, 64).A != 0 {
		t.Fatal("等首图时应保留原窗，并挡住鼠标穿透")
	}
	tt.Advance(120 * time.Millisecond)
	tt.Advance(fuseOverviewZoomTime)
	if f.overview.enter.slot != nil || pxAt(tt, 1080, 600, 64).A != 255 {
		t.Fatal("慢采集不能阻塞列表或透底")
	}
	v := f.overview
	f.closeOverview()
	for _, job := range jobs {
		job()
	}
	if len(v.cards) != 0 || f.overview != nil {
		t.Fatal("关闭后迟到的缩略图不能重建总览")
	}
}
