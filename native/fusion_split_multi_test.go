package main

import (
	"image"
	"image/color"
	"image/draw"
	"math"
	"slices"
	"testing"
	"time"

	"github.com/egoist/mygo"
	"github.com/egoist/mygo/ui"
)

// 并排最多 5 扇（用户 2026-12-16）：舞台放得下就把拖进来的插在指针对着的位置、各扇等分；
// 拖分隔线只动相邻两扇；其中一扇走了其余重新等分；存盘再读回各扇位置不变。
func TestFuseSplitInsertThird(t *testing.T) {
	a, h := splitTestApp(t)
	f := a.fuse
	fuseAddWin(a, h, 9, 44, "Alma", fuseWinC)
	a.fuseEnterTarget()
	fuseTicks(a, fuseSettleTicks)
	c, l := f.slots[0], f.slots[1] // Cursor、Claude
	alma := f.slots[2]
	a.fusePlaceSplit(f, fuseSplitAt(c, l, .5, false), c, nil)
	fuseTicks(a, fuseSettleTicks)
	tt := ui.NewTester(a.fuseFrameView, f.frame.Width, f.frame.Height)
	settled(tt, false)
	mid := float32(fuseRailW) + float32(f.stage.W)/2
	dragRailTo(t, tt, "Alma · 空闲", mid, 300)
	settleHint(tt)
	if !tt.HasText("松开放在这里") || !tt.HasText("1 / 3") || !tt.HasText("3 / 3") {
		t.Fatal("拖到两扇中间应提示插进去、三扇等分", tt.Texts())
	}
	tourShot(t, tt, "fuse-split-three-hint")
	tt.Release(mid, 300)
	tt.Frame()
	fuseTicks(a, 8)
	p := f.split
	if p == nil || !slices.Equal(p.slots, []*fuseSlot{c, alma, l}) || f.cur != alma {
		t.Fatal("应插在中间、拖进来的成为当前窗口", p, f.cur)
	}
	usable := f.stage.W - 2*fuseSplitGap
	for i, fr := range p.frames {
		if math.Abs(fr.W-usable/3) > 2 || i > 0 && fr.X != p.frames[i-1].X+p.frames[i-1].W+fuseSplitGap {
			t.Fatal("三扇应等宽、首尾相接留缝", p.frames)
		}
	}
	if len(f.dividerRects()) != 2 || len(f.inputRegions()) < 2 {
		t.Fatal("三扇之间应有两条分隔线", f.dividerRects())
	}
	settled(tt, false)
	tourShot(t, tt, "fuse-split-three")

	// 存盘：三扇的位置、比例、加入先后
	a.fuseSnapshot()
	a.lastSet = nil
	set := a.fuseLastSet()
	panes, shares, joined := set.Split.panes()
	if len(panes) != 3 || !set.Split.valid(len(set.Members)) || joined[2] != panes[1] || math.Abs(shares[1]-1.0/3) > .01 {
		t.Fatal("三扇并排应完整存盘", set.Split)
	}

	// 拖第二条分隔线：只动 Alma 与 Claude，Cursor 不变
	before := slices.Clone(p.frames)
	f.resize = &fuseResize{edge: fuseDivider, start: f.frame, want: f.frame, div: 1, startLeft: before[1].W, startRatio: p.shares[1], wantRatio: p.shares[1]}
	a.fuseResizeTo(mygo.Point{X: 90}, true, false)
	if p.frames[0] != before[0] || p.frames[1].W != before[1].W+90 || p.frames[2].W != before[2].W-90 || math.Abs(p.shares[0]-1.0/3) > .01 {
		t.Fatal("拖第二条分隔线只应改右边两扇", before, p.frames, p.shares)
	}

	// Alma 去了别的桌面：其余两扇重新等分
	h.wins[alma.ID].otherSpace = true
	fuseTicks(a, 10)
	if f.split == nil || !slices.Equal(f.split.slots, []*fuseSlot{c, l}) || f.split.shares[0] != .5 {
		t.Fatal("走了一扇后其余应等分", f.split)
	}
}

// 按标题栏拖并排里的一扇（用户 2026-12-16 选 A）：舞台铺底盖住真窗口，拖着那扇的替身缩小、跟着光标、按速度摆；
// 其余各扇的替身滑开让位；松手从替身的位置过渡到摆好的位置。拖出外框：其余各扇铺满、松手移出并排。
func TestFuseSplitStandIn(t *testing.T) {
	skipInShort(t)
	a, h := splitTestApp(t)
	f := a.fuse
	fuseAddWin(a, h, 9, 44, "Alma", fuseWinC)
	a.fuseEnterTarget()
	fuseTicks(a, fuseSettleTicks)
	c, l, alma := f.slots[0], f.slots[1], f.slots[2]
	a.fusePlaceSplit(f, fuseSplitOf(c, l, alma), c, nil)
	fuseTicks(a, fuseSettleTicks)
	oLive, oCan, oGrab, oDown, oCur := fusePhotoLive, fuseCanCapture, fusePhotoGrab, fuseMouseDown, fuseCursor
	t.Cleanup(func() {
		fusePhotoLive, fuseCanCapture, fusePhotoGrab, fuseMouseDown, fuseCursor = oLive, oCan, oGrab, oDown, oCur
	})
	shade := map[uint32]uint8{7: 40, 8: 120, 9: 200}
	grabs := 0
	fusePhotoLive = func(*fusion) bool { return true }
	fuseCanCapture = func() bool { return true }
	fusePhotoGrab = func(id uint32, _ int32, w, h float64) *image.NRGBA {
		grabs++
		img := image.NewNRGBA(image.Rect(0, 0, int(w), int(h)))
		draw.Draw(img, img.Rect, image.NewUniform(color.NRGBA{R: shade[id], G: shade[id], B: shade[id], A: 255}), image.Point{}, draw.Src)
		return img
	}
	p := f.split
	start := p.frames[0]
	down, pt := true, mygo.Point{}
	fuseMouseDown = func() bool { return down }
	fuseCursor = func() mygo.Point { return pt }
	move := func(x float64) { // 光标在标题栏上离窗口左边 150：窗口跟着光标
		fr := start
		fr.X = x - 150
		h.wins[c.ID].win.Frame = fr
		pt = mygo.Point{X: int(x), Y: int(start.Y + 14)}
		fuseTicks(a, 1)
	}
	tt := ui.NewTester(a.fuseFrameView, f.frame.Width, f.frame.Height)
	settled(tt, false)
	move(start.X + 170)
	move(start.X + 180)
	tt.Frame()
	if !p.live || p.dragged != c || grabs != 3 || !p.stood || !tt.HasText("松开放回原位") {
		t.Fatal("拖动开始应取三扇的图并画替身", p.live, grabs, p.stood, tt.Texts())
	}
	// 往右甩：替身顺时针摆
	last := p.frames[2]
	for _, dx := range []float64{300, 600, 900, 1100} {
		move(start.X + 150 + dx)
		tt.Advance(16 * time.Millisecond)
		tt.Frame()
	}
	if p.to != 2 || p.sway <= 1 || !tt.HasText("松开放到第 3 位") {
		t.Fatal("拖到第三扇的位置：应提示放到第 3 扇、替身往右摆", p.to, p.sway, tt.Texts())
	}
	// 其余两扇的替身让到左边两列：第一列是 Claude 的图
	settleHint(tt)
	view := f.stageView(p.frames[0])
	if px := pxAt(tt, f.frame.Width, int(view.X+40), int(view.Y+view.H-60)); px.R != shade[l.ID] {
		t.Fatal("第一列应是让过来的 Claude", px)
	}
	if p.sway > .5 {
		t.Fatal("停下后替身应回正", p.sway)
	}
	tourShot(t, tt, "fuse-split-standin")
	_ = last
	down = false
	fuseTicks(a, 1)
	if f.photo == nil || !f.photo.solid || f.photo.split == nil || !slices.Equal(f.photo.split.slots, []*fuseSlot{l, alma, c}) {
		t.Fatal("松手应从替身的位置过渡到换位后的并排", f.photo)
	}
	if got := f.photo.pics[2].from; got.W >= view.W || got.W < view.W*fuseStandInScale-2 {
		t.Fatal("拖着那扇应从缩小的替身处放大", got, view)
	}
	fuseTicks(a, 8)
	if !slices.Equal(f.split.slots, []*fuseSlot{l, alma, c}) || f.split.live {
		t.Fatal("应换到第三扇、拖动状态收起", f.split.slots)
	}
	tt.Advance(time.Second)
	tt.Frame()
	if f.photo != nil {
		t.Fatal("摆好后截图过渡应撤掉")
	}

	// 再拖 Alma 出外框：其余两扇铺满，松手移出并排
	p = f.split
	start = p.frames[1]
	down = true
	moveAlma := func(x, y float64) {
		fr := start
		fr.X, fr.Y = x-150, y-14
		h.wins[alma.ID].win.Frame = fr
		pt = mygo.Point{X: int(x), Y: int(y)}
		fuseTicks(a, 1)
	}
	moveAlma(start.X+170, start.Y+14)
	moveAlma(start.X+180, start.Y+14)
	moveAlma(start.X+180, float64(f.frame.Y+f.frame.Height+40))
	tt.Frame()
	if !p.out || !tt.HasText("松开移出横排") {
		t.Fatal("光标出了外框应提示移出并排", p.out, tt.Texts())
	}
	tourShot(t, tt, "fuse-split-standin-out")
	down = false
	fuseTicks(a, fuseStillTicks+8)
	if f.split == nil || !slices.Equal(f.split.slots, []*fuseSlot{l, c}) || f.split.shares[0] != .5 || !slices.Contains(f.slots, alma) {
		t.Fatal("移出后其余两扇应等分，Alma 仍在融合里", f.split)
	}
}
