package main

import (
	"image"
	"image/color"
	"image/draw"
	"slices"
	"testing"
	"time"

	"github.com/egoist/mygo"
	"github.com/egoist/mygo/ui"
)

// fuseZoomDone：点开窗口的放大加收尾淡出走完所需的时间。
const fuseZoomDone = fuseOverviewZoomTime + fuseOverviewSettle + 40*time.Millisecond

func TestFuseOverviewOpaque(t *testing.T) {
	a, _, _, _ := fuseTestApp(t)
	a.fuseEnterTarget()
	f := a.fuse
	a.fuseToggleOverview(f)
	tt := ui.NewTester(a.fuseFrameView, 1080, 675)
	f.age = 0
	tt.Frame()
	if c := pxAt(tt, 1080, 600, 64); c.A != 255 {
		t.Fatal("外框淡入时不应露出应用", c)
	}
	f.age = fuseFreshTicks
	for _, dark := range []bool{false, true} {
		settled(tt, dark)
		for _, xy := range [][2]int{{60, 43}, {600, 64}, {800, 592}} {
			if c := pxAt(tt, 1080, xy[0], xy[1]); c.A != 255 {
				t.Errorf("总览透出后方应用 dark=%t point=%v alpha=%d", dark, xy, c.A)
			}
		}
	}
	f.closeOverview()
	settled(tt, true)
	if c := pxAt(tt, 1080, 600, 64); c.A != 0 {
		t.Fatal("收起后总览仍挡住应用", c)
	}
}

func TestFuseOverviewExpand(t *testing.T) {
	a, h := splitTestApp(t)
	f := a.fuse
	first := f.slots[0]
	old := fuseOverviewImage
	t.Cleanup(func() { fuseOverviewImage = old })
	fuseCanCapture = func() bool { return true }
	fuseOverviewImage = func(id uint32, _ int32) (*image.NRGBA, string) {
		im := image.NewNRGBA(image.Rect(0, 0, 480, 300))
		if id == first.ID {
			draw.Draw(im, im.Bounds(), image.NewUniform(color.NRGBA{R: 213, G: 44, B: 77, A: 255}), image.Point{}, draw.Src)
		}
		return im, ""
	}
	a.fuseToggleOverview(f)
	tt := ui.NewTester(a.fuseFrameView, 1080, 675)
	settled(tt, false)
	area := func() int {
		im := tt.Image()
		n := 0
		for y := 10; y < im.Bounds().Dy(); y += 6 {
			for x := 50; x < im.Bounds().Dx(); x += 6 {
				if c := im.RGBAAt(x, y); c.R > 190 && c.G < 60 && c.B < 100 && c.A > 245 {
					n++
				}
			}
		}
		return n
	}
	start := area()
	if err := tt.Click("Cursor · 空闲 · ⌘1"); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	if f.cur != first || h.order[0] != first.ID || f.overview == nil || f.inputRegions() != nil || f.cover {
		t.Fatal("点击须立即请求目标窗口，展开期间保留总览并阻止穿透")
	}
	fuseTicks(a, 2)
	tt.Advance(80 * time.Millisecond)
	mid := area()
	tt.Advance(90 * time.Millisecond)
	end := area()
	if start < 100 || mid <= start || end <= mid {
		t.Fatalf("预览没有连续放大 %d → %d → %d", start, mid, end)
	}
	tt.Advance(time.Second)
	if f.overview != nil || len(f.inputRegions()) == 0 || f.cur != first || area() != 0 {
		t.Fatal("展开结束应交还鼠标并移除预览")
	}
}

func TestFuseOverviewExpandInterrupt(t *testing.T) {
	a, h := splitTestApp(t)
	f := a.fuse
	tt := ui.NewTester(a.fuseFrameView, 1080, 675)
	open := func() {
		t.Helper()
		a.fuseToggleOverview(f)
		settled(tt, true)
		if err := tt.Click("Cursor · 空闲 · ⌘1"); err != nil {
			t.Fatal(err)
		}
		tt.Frame()
	}
	h.noRaise = true
	open()
	fuseTicks(a, 2)
	tt.Advance(360 * time.Millisecond)
	if !f.overview.expanding(f.slots[0]) || f.inputRegions() != nil || pxAt(tt, 1080, 400, 360).A != 255 {
		t.Fatal("慢窗口尚未置前时不可移除遮挡")
	}
	h.noRaise = false
	tt.Key(ui.Cmd, ui.Key2)
	tt.Frame()
	tt.Advance(time.Second)
	if f.overview != nil || f.cur != f.slots[1] || h.order[0] != f.cur.ID {
		t.Fatal("切换到另一个窗口后旧动画不得覆盖新操作")
	}
	fuseTicks(a, 2)
	tt.SetPreferences(ui.Preferences{ReduceMotion: true})
	open()
	if f.overview != nil || f.cur != f.slots[0] {
		t.Fatal("减弱动态时应直接切换")
	}
}

func TestFuseOverviewExpandSplit(t *testing.T) {
	a, _ := splitTestApp(t)
	f := a.fuse
	a.fuseStartSplit(f, f.slots[0], f.slots[1])
	before := f.split.frames
	a.fuseToggleOverview(f)
	tt := ui.NewTester(a.fuseFrameView, f.frame.Width, f.frame.Height)
	settled(tt, false)
	if err := tt.Click("Claude · 空闲 · ⌘1"); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	tt.Advance(fuseOverviewZoomTime)
	// 暂不推进窗口置前的确认，在放大末帧比较两侧的背景。
	left := pxAt(tt, f.frame.Width, f.frame.Width/4, 100)
	right := pxAt(tt, f.frame.Width, f.frame.Width*3/4, 100)
	if left.R != lightTokens.window.R || right.R != lightTokens.card.R || left == right {
		t.Fatal("右窗预览不应占满左侧", left, right)
	}
	fuseTicks(a, 2)
	tt.Advance(fuseOverviewSettle + 40*time.Millisecond)
	if f.overview != nil || f.split == nil || !slices.Equal(before, f.split.frames) || f.cur != f.slots[1] || f.cover {
		t.Fatal("并排内换焦点不应改变布局")
	}
}

// 从左栏选非当前窗口，起点要与滚动后的那张预览重合，即使同一应用开着两个窗口。
func TestFuseOverviewRailPick(t *testing.T) {
	a, _, h, _ := fuseTestApp(t)
	a.fuseEnterTarget()
	f := a.fuse
	first := f.cur
	overviewMarked(t, f)
	fuseAddWin(a, h, 8, 42, "Cursor", fuseWinB)
	a.fuseEnterTarget()
	fuseAddWin(a, h, 9, 43, "Claude", fuseWinC)
	a.fuseEnterTarget()
	first.used = f.uses + 1 // 同一应用的两扇里最近用过的是它
	fuseTicks(a, fuseSettleTicks)
	a.fuseToggleOverview(f)
	tt := ui.NewTester(a.fuseFrameView, 820, 320)
	settled(tt, false)
	row, ok := tt.Find("Cursor · 空闲 · ⌘1")
	if !ok {
		t.Fatal(tt.Texts())
	}
	tt.Scroll(row.X+30, row.Y+20, 0, 60)
	tt.Frame()
	after, ok := tt.Find("Cursor · 空闲 · ⌘1")
	if !ok || after.Y >= row.Y {
		t.Fatal("总览未滚动", row, after)
	}
	card := overviewRed(tt)
	if err := tt.Click("Cursor · 2 个窗口 · 空闲"); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	if !f.overview.expanding(first) || f.cur != first || h.order[0] != first.ID || f.cover || f.inputRegions() != nil {
		t.Fatal("点左栏应保留总览并放大对应预览，不能直接淡入")
	}
	from := f.overview.zoom.from
	y := after.Y + after.H - row.H // Find 返回的上边受滚动区域裁剪。
	if from.Y < y || from.Y > y+10 || from.X < row.X || from.X > row.X+10 || card.Empty() || overviewRed(tt) != card {
		t.Fatal("放大首帧应保持滚动后的预览位置", row, after, from, card, overviewRed(tt))
	}
	fuseTicks(a, 2)
	tt.Advance(100 * time.Millisecond)
	tt.Frame()
	if mid := overviewRed(tt); mid.Dx() <= card.Dx() || mid.Dy() <= card.Dy() {
		t.Fatal("预览没有放大", card, mid)
	}
	tt.Advance(fuseZoomDone)
	tt.Frame()
	if f.overview != nil || f.cur != first || f.inputRegions() == nil || !overviewRed(tt).Empty() {
		t.Fatal("动画结束应移除预览并交还输入")
	}
}

func TestFuseOverviewRailPickSplit(t *testing.T) {
	a, _ := splitTestApp(t)
	f := a.fuse
	a.fusePlaceSplit(f, fuseSplitAt(f.slots[0], f.slots[1], .62, false), f.slots[1], nil)
	fuseTicks(a, 5)
	pair := *f.split
	tt := ui.NewTester(a.fuseFrameView, f.frame.Width, f.frame.Height)
	for _, reduced := range []bool{false, true} {
		tt.SetPreferences(ui.Preferences{ReduceMotion: reduced})
		a.fuseToggleOverview(f)
		settled(tt, true)
		origin := f.overview.enter.from
		if err := tt.Click("横排 · Cursor、Claude"); err != nil { // 并排在左栏上是一格叠放图标（fusion_page.go）
			t.Fatal(err)
		}
		tt.Frame()
		if !reduced {
			if !f.overview.expanding(f.cur) || f.overview.zoom.from != origin || f.overview.zoom.keyboard {
				t.Fatal("点左栏当前窗口应从原卡片放大")
			}
			fuseTicks(a, 2)
			tt.Advance(fuseZoomDone)
		}
		if f.overview != nil || f.split == nil || !fuseSameSplit(*f.split, pair) || f.cur != pair.slots[1] {
			t.Fatal("并排布局或当前窗口改变", reduced)
		}
	}
}

// 点开窗口按 16ms 一帧走：放大只增不退；真窗口就位后总览逐帧淡出，不是一帧切掉。
func TestFuseOverviewZoomSmooth(t *testing.T) {
	a, _ := splitTestApp(t)
	f := a.fuse
	first := f.slots[0]
	old := fuseOverviewImage
	t.Cleanup(func() { fuseOverviewImage = old })
	fuseCanCapture = func() bool { return true }
	fuseOverviewImage = func(id uint32, _ int32) (*image.NRGBA, string) {
		im := image.NewNRGBA(image.Rect(0, 0, 480, 300))
		if id == first.ID {
			draw.Draw(im, im.Bounds(), image.NewUniform(color.NRGBA{R: 213, G: 44, B: 77, A: 255}), image.Point{}, draw.Src)
		}
		return im, ""
	}
	a.fuseToggleOverview(f)
	tt := ui.NewTester(a.fuseFrameView, 1080, 675)
	settled(tt, false)
	if err := tt.Click("Cursor · 空闲 · ⌘1"); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	fuseTicks(a, 2)
	const frame = 16 * time.Millisecond
	prev := overviewRed(tt).Dx()
	for d := time.Duration(0); d < fuseOverviewZoomTime; d += frame {
		tt.Advance(frame)
		if w := overviewRed(tt).Dx(); w < prev {
			t.Fatalf("放大第 %v 回退 %d → %d", d, prev, w)
		} else {
			prev = w
		}
	}
	var alphas []uint8
	for i := 0; i < 30 && f.overview != nil; i++ {
		tt.Advance(frame)
		alphas = append(alphas, pxAt(tt, 1080, 540, 340).A)
	}
	mid := 0
	for i, al := range alphas {
		if i > 0 && al > alphas[i-1] {
			t.Fatal("淡出中途变亮", alphas)
		}
		if al > 0 && al < 255 {
			mid++
		}
	}
	if f.overview != nil || mid < 4 {
		t.Fatal("真窗口就位后应逐帧淡出再交还", alphas)
	}
}

// 总览开着时按住卡片之外的空白处拖动：整个融合跟着走，总览不关，卡片照常点得到。
func TestFuseOverviewPanEmpty(t *testing.T) {
	a, _ := splitTestApp(t)
	f := a.fuse
	a.fuseToggleOverview(f)
	tt := ui.NewTester(a.fuseFrameView, f.frame.Width, f.frame.Height)
	settled(tt, false)
	start := f.frame
	row, ok := tt.Find("Cursor · 空闲 · ⌘1")
	if !ok {
		t.Fatal(tt.Texts())
	}
	// 卡片正下方的空白
	x, y := row.X+row.W/2, row.Y+row.H+float32(f.frame.Height)/12
	pt := mygo.Point{X: start.X + int(x), Y: start.Y + int(y)}
	fuseCursor = func() mygo.Point { return pt }
	tt.Press(x, y)
	tt.Frame()
	if f.resize == nil || f.resize.edge != fusePan {
		t.Fatal("空白处按下应开始拖动整个融合", y, row)
	}
	pt.X, pt.Y = pt.X+60, pt.Y+40
	tt.Move(x+60, y+40)
	tt.Frame()
	pt.X += 20
	tt.Release(x+80, y+40)
	tt.Frame()
	fuseTicks(a, 4)
	if f.resize != nil || f.frame.X != start.X+80 || f.frame.Y != start.Y+40 || f.overview == nil {
		t.Fatal("拖动后融合应整体移动且总览保持打开", start, f.frame, f.overview != nil)
	}
	settled(tt, false)
	if err := tt.Click("Cursor · 空闲 · ⌘1"); err != nil || !f.overview.expanding(f.slots[0]) {
		t.Fatal("拖动后卡片仍应可点开", err)
	}
}
