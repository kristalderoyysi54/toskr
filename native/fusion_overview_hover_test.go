package main

import (
	"bytes"
	"image"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
)

func TestFuseOverviewHoverKeepsGrid(t *testing.T) {
	a, _, h, now := fuseTestApp(t)
	a.fuseEnterTarget()
	f := a.fuse
	first := f.cur
	fuseAddWin(a, h, 8, 43, "Claude", fuseWinB)
	a.fuseEnterTarget()
	fuseTicks(a, fuseSettleTicks)

	normal := fuseOverviewImage
	t.Cleanup(func() { fuseOverviewImage = normal })
	fuseCanCapture = func() bool { return true }
	fuseOverviewImage = func(uint32, int32) (*image.NRGBA, string) {
		return image.NewNRGBA(image.Rect(0, 0, 400, 250)), ""
	}
	a.fuseToggleOverview(f)
	v := f.overview
	tt := ui.NewTester(a.fuseFrameView, 820, 320)
	settled(tt, false)
	r, ok := tt.Find("Cursor · 空闲 · ⌘1")
	if !ok {
		t.Fatal(tt.Texts())
	}
	x, y := r.X+r.W/2, r.Y+r.H/2
	tt.Move(x, y)
	tt.Advance(200 * time.Millisecond)
	// 固定画面，允许经过时的描边，停留后应保持原样，不遮挡其他窗口。
	before := bytes.Clone(tt.Image().Pix)
	tt.Advance(time.Second)
	if !bytes.Equal(before, tt.Image().Pix) {
		t.Fatal("悬停后总览出现额外画面")
	}
	*now = now.Add(time.Second)
	a.fuseOverviewTick(f)
	tt.Frame()
	if w, _ := v.cards[first].thumb.Size(); w != 400 {
		t.Fatal("悬停改变了缩略图采样尺寸", w)
	}
	tt.Scroll(x, y, 0, 60)
	tt.Frame()
	after, ok := tt.Find("Cursor · 空闲 · ⌘1")
	if !ok || after.Y >= r.Y {
		t.Fatal("悬停时应可滚动总览", r, after)
	}
	tt.ClickAt(after.X+after.W/2, after.Y+after.H/2)
	if f.cur != first || !f.overview.expanding(first) {
		t.Fatal("滚动后应立即切换并从原卡片展开")
	}
	// Find 会裁掉滚出视口的顶部，用卡片底边的位移验证起点。
	shift := r.Y + r.H - (after.Y + after.H)
	if from := f.overview.zoom.from; from.Y < r.Y-shift || from.Y > r.Y-shift+10 {
		t.Fatal("展开起点未包含滚动偏移", from, r, after)
	}
	fuseTicks(a, 2)
	tt.Advance(fuseZoomDone)
	if f.overview != nil || f.cur != first {
		t.Fatal("放大后未交还窗口")
	}
}
