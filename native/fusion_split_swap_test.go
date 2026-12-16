package main

import (
	"slices"
	"image"
	"testing"

	"github.com/egoist/mygo"
	"github.com/egoist/mygo/ui"
	"github.com/toskr/native/internal/macos"
)

// 并排时拖着一扇的标题栏越过两扇的分隔线：舞台上两块落点滑到对侧，松手两扇互换左右，各自宽度不变；
// 中线附近不来回翻，拖边改大小不算换边（用户 2026-12-16）。
func TestFuseSplitDragSwap(t *testing.T) {
	a, h := splitTestApp(t)
	f := a.fuse
	l, r := f.slots[0], f.slots[1]
	a.fusePlaceSplit(f, fuseSplitAt(l, r, .6, false), l, nil)
	fuseTicks(a, 8)
	if f.split == nil || f.split.frames[0].W <= f.split.frames[1].W {
		t.Fatal("准备：左宽右窄的并排", f.split)
	}
	old := f.split.frames
	down, pt := true, mygo.Point{}
	fuseMouseDown = func() bool { return down }
	fuseCursor = func() mygo.Point { return pt }
	mid := (old[0].X + old[0].W + old[1].X) / 2 // 两扇之间的分隔线
	// 拖左扇：窗口跟着光标（光标在标题栏上，离窗口左边 grabX）
	const grabX, grabY = 200, 12
	drag := func(x float64) {
		down = true
		to := old[0]
		to.X = x - grabX
		h.wins[l.ID].win.Frame = to
		pt = mygo.Point{X: int(x), Y: int(to.Y + grabY)}
		fuseTicks(a, 1)
	}
	tt := ui.NewTester(tourView(a), 1080, 675)
	drag(old[0].X + grabX + 30)
	settled(tt, false)
	if !f.split.live || f.split.swap() || !tt.HasText("松开放回左侧") || !tt.HasText("右侧") {
		t.Fatal("拖着还在左侧：提示放回左侧", tt.Texts())
	}
	drag(mid + fuseSideBand + 10)
	settled(tt, false)
	if !f.split.swap() || !tt.HasText("松开换到右侧") || !tt.HasText("换到左侧") {
		t.Fatal("过了分隔线：提示两扇互换", tt.Texts())
	}
	tourShot(t, tt, "fuse-split-swap")
	drag(mid - fuseSideBand + 10) // 回到分隔线附近：不翻回去
	if !f.split.swap() {
		t.Fatal("分隔线附近不应来回翻")
	}
	drag(mid - fuseSideBand - 10)
	if f.split.swap() {
		t.Fatal("越过分隔线回到原侧应取消互换")
	}
	drag(mid + fuseSideBand + 40)
	down = false
	fuseTicks(a, 8)
	p := f.split
	if p == nil || !slices.Equal(p.slots, []*fuseSlot{r, l}) || p.live || p.dragged != nil {
		t.Fatal("在对侧松手应两扇互换", p)
	}
	if h.wins[r.ID].win.Frame != p.frames[0] || h.wins[l.ID].win.Frame != p.frames[1] || f.cur != l {
		t.Fatal("窗口应摆到互换后的位置，拖的那扇是当前窗口")
	}
	if p.frames[0].X != f.stage.X || p.frames[1].X+p.frames[1].W != f.stage.X+f.stage.W ||
		absf(p.frames[1].W-old[0].W) > 1 || absf(p.frames[0].W-old[1].W) > 1 {
		t.Fatalf("各自宽度不变：原来 %v / %v，现在 %v / %v", old[0].W, old[1].W, p.frames[1].W, p.frames[0].W)
	}
	settled(tt, false)
	if tt.HasText("松开换到右侧") || tt.HasText("松开放回左侧") {
		t.Fatal("松手后落点提示应收起", tt.Texts())
	}

	// 拖边改大小（大小变了），光标到了对侧也不换边
	frames := p.frames
	wide := frames[1]
	wide.X -= 300
	wide.W += 300
	down, pt = true, mygo.Point{X: int(wide.X), Y: int(wide.Y + 200)}
	h.wins[l.ID].win.Frame = wide
	fuseTicks(a, 2)
	if p.live || p.swap() || p.dragged != nil {
		t.Fatal("改大小不是拖着走，不提示换边")
	}
	down = false
	fuseTicks(a, fuseStillTicks+4)
	if f.split != p || !slices.Equal(p.slots, []*fuseSlot{r, l}) || h.wins[l.ID].win.Frame != p.frames[1] {
		t.Fatal("改大小松手后按并排归位")
	}
}

// 比例不对半时按两扇的分隔线判：宽的那扇在舞台中线右边抓起、挪一点松手不换边（不按舞台中线）；
// 松手后还没停稳又在别处按下（点 Dock）不接着算拖动。
func TestFuseSplitSwapUnevenNudge(t *testing.T) {
	a, h := splitTestApp(t)
	f := a.fuse
	l, r := f.slots[0], f.slots[1]
	a.fusePlaceSplit(f, fuseSplitAt(l, r, .7, false), l, nil)
	fuseTicks(a, 8)
	old := f.split.frames
	down, pt := true, mygo.Point{}
	fuseMouseDown = func() bool { return down }
	fuseCursor = func() mygo.Point { return pt }
	x := f.stage.X + f.stage.W*.6 // 舞台中线右边、仍在左扇上
	to := old[0]
	to.X += 30
	h.wins[l.ID].win.Frame = to
	pt = mygo.Point{X: int(x + 30), Y: int(to.Y + 12)}
	fuseTicks(a, 2)
	if !f.split.live || f.split.swap() {
		t.Fatal("还在自己这扇上：不提示换边")
	}
	down = false
	fuseTicks(a, 1)
	// 还没停稳就在外框外按下（点 Dock）：不是这扇的新拖动，不提示拖出去
	down, pt = true, mygo.Point{X: f.frame.X - 200, Y: f.frame.Y + 20}
	fuseTicks(a, 2)
	if f.split.out || f.split.dragged != nil || f.split.live {
		t.Fatal("松手后在别处按下不应接着算拖动")
	}
	down = false
	fuseTicks(a, fuseStillTicks+4)
	if f.split == nil || !slices.Equal(f.split.slots, []*fuseSlot{l, r}) || h.wins[l.ID].win.Frame != old[0] {
		t.Fatal("挪一点松手应放回原位，不换边、不结束并排")
	}
}

// 换边的截图过渡：拖着的那扇从松手处、另一扇从原位滑到互换后的位置；每次拖动只取一次图。
func TestFuseSplitSwapPhoto(t *testing.T) {
	a, h := splitTestApp(t)
	f := a.fuse
	l, r := f.slots[0], f.slots[1]
	a.fuseStartSplit(f, l, r)
	fuseTicks(a, 8)
	oLive, oCan, oGrab := fusePhotoLive, fuseCanCapture, fusePhotoGrab
	t.Cleanup(func() { fusePhotoLive, fuseCanCapture, fusePhotoGrab = oLive, oCan, oGrab })
	grabs := 0
	fusePhotoLive = func(*fusion) bool { return true }
	fuseCanCapture = func() bool { return true }
	fusePhotoGrab = func(id uint32, pid int32, w, h float64) *image.NRGBA {
		grabs++
		return image.NewNRGBA(image.Rect(0, 0, int(w), int(h)))
	}
	old := f.split.frames
	down, pt := true, mygo.Point{}
	fuseMouseDown = func() bool { return down }
	fuseCursor = func() mygo.Point { return pt }
	to, mid := old[0], f.stage.X+f.stage.W/2
	for _, x := range []float64{mid + 60, mid + 120} { // 光标过了中线，窗口跟着（光标离窗口左边 200）
		to.X = x - 200
		h.wins[l.ID].win.Frame = to
		pt = mygo.Point{X: int(x), Y: int(to.Y + 12)}
		fuseTicks(a, 1)
	}
	if !f.split.swap() || grabs != 2 {
		t.Fatalf("到对侧应取两扇的图且只取一次：swap=%v 取了 %d 次", f.split.swap(), grabs)
	}
	stage, hole := f.stage, fuseStage(f.frame.Width, f.frame.Height)
	down = false
	fuseTicks(a, 1)
	ph := f.photo
	if ph == nil || len(ph.pics) != 2 || ph.split != f.split || ph.pics[0].slot != r || ph.pics[1].slot != l {
		t.Fatal("松手互换应有截图过渡", ph)
	}
	if ph.pics[0].bmp == nil || ph.pics[1].bmp == nil {
		t.Fatal("过渡应用拖动时取的图")
	}
	view := func(fr macos.Rect) ui.Rect {
		return ui.Rect{X: float32(hole.X) + float32(fr.X-stage.X), Y: float32(hole.Y) + float32(fr.Y-stage.Y), W: float32(fr.W), H: float32(fr.H)}
	}
	if ph.pics[1].from != view(to) || ph.pics[0].from != view(old[1]) {
		t.Fatalf("拖着的那扇从松手处、另一扇从原位出发：%+v / %+v", ph.pics[1].from, ph.pics[0].from)
	}
	if !ph.placed || ph.pics[0].to.X >= ph.pics[1].to.X {
		t.Fatal("摆好后图挪到互换后的位置", ph.pics[0].to, ph.pics[1].to)
	}
}

func absf(x float64) float64 {
	if x < 0 {
		return -x
	}
	return x
}
