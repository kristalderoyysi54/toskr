package main

import (
	"math"
	"slices"
	"testing"

	"github.com/egoist/mygo"
	"github.com/egoist/mygo/ui"
)

func TestFuseDividerDrag(t *testing.T) {
	a, h := splitTestApp(t)
	f := a.fuse
	l, r := f.slots[0], f.slots[1]
	a.fuseStartSplit(f, l, r)
	b, d := f.frame, f.dividerRect()
	before := f.split.frames
	if !slices.Contains(f.inputRegions(), d) || float64(d.X+b.X) != before[0].X+before[0].W || float64(d.X+b.X+d.Width) != before[1].X {
		t.Fatal("中缝必须与两侧边缘吻合", d, before)
	}
	a.fuseToggleOverview(f)
	if f.inputRegions() != nil {
		t.Fatal("总览应覆盖并排分隔线")
	}
	f.closeOverview()
	tt := ui.NewTester(a.fuseFrameView, b.Width, b.Height)
	settled(tt, false)
	x, y := float32(d.X+d.Width/2), float32(170)
	pt := mygo.Point{X: b.X + int(x), Y: b.Y + int(y)}
	fuseCursor = func() mygo.Point { return pt }
	tt.Move(x, y)
	tt.Frame()
	if tt.Cursor() != ui.CursorResizeEW {
		t.Fatal("分隔线未显示左右调整光标", tt.Cursor())
	}
	tt.Press(x, y)
	tt.Frame()
	pt.X += 140
	tt.Move(x+140, y)
	tt.Frame()
	if f.resize == nil || f.frame != b || h.wins[l.ID].win.Frame.W != before[0].W+140 || h.wins[r.ID].win.Frame.W != before[1].W-140 || !tt.HasText("60%  ·  40%") {
		t.Fatal("中缝拖动应同时调整两边并显示比例", f.split.frames, tt.Texts())
	}
	if slices.Contains(f.inputRegions(), d) || !slices.Contains(f.inputRegions(), f.dividerRect()) {
		t.Fatal("鼠标区域没有跟随分隔线")
	}
	tt.CancelPress()
	tt.Frame()
	if f.resize != nil || !slices.Equal(f.split.frames, before) || f.split.ratio() != .5 {
		t.Fatal("取消应恢复开始时的比例", f.split)
	}
	pt.X -= 140
	tt.Press(x, y)
	tt.Frame()
	pt.X -= 200
	tt.Release(x-200, y)
	tt.Frame()
	fuseTicks(a, 6)
	want := (before[0].W - 200) / (f.stage.W - fuseSplitGap)
	if f.resize != nil || f.split.ratio() != want || f.cur != l || f.frame != b {
		t.Fatal("松手后保留实际比例与活动侧", f.split)
	}
	a.fuseNumber(0) // 并排在左栏上是一格：再按它的编号换到另一扇
	fuseTicks(a, 6)
	fr := b
	fr.Width -= 210
	f.resize = &fuseResize{edge: "e", start: b, want: fr, up: true}
	a.fuseResizeApply(f, f.resize)
	if f.cur != r || f.split.ratio() != want || f.split.frames[0].W != math.Round(want*(f.stage.W-fuseSplitGap)) {
		t.Fatal("换侧和外框缩放不能重置比例", f.split)
	}
	end := f.dividerRect()
	a.fuseEndSplit()
	if slices.Contains(f.inputRegions(), end) {
		t.Fatal("结束并排后舞台仍拦截点击")
	}
}

func TestFuseDividerLimitsAndCoalescing(t *testing.T) {
	a, h := splitTestApp(t)
	f := a.fuse
	l, r := f.slots[0], f.slots[1]
	a.fuseStartSplit(f, l, r)
	before := f.frame
	d := f.dividerRect()
	pt := mygo.Point{X: before.X + d.X + 2, Y: before.Y + 100}
	fuseCursor = func() mygo.Point { return pt }
	h.wins[l.ID].minW = 480
	h.wins[r.ID].minW = 540
	tt := ui.NewTester(a.fuseFrameView, before.Width, before.Height)
	tt.Frame()
	x := float32(d.X + 2)
	tt.Press(x, 100)
	tt.Frame()
	pt.X -= 500
	tt.Move(x-500, 100)
	tt.Frame()
	if f.split.frames[0].W != 480 {
		t.Fatal("左侧最小宽度", f.split.frames)
	}
	var jobs []func()
	prev := fuseAsync
	defer func() { fuseAsync = prev }()
	fuseAsync = func(fn func()) { jobs = append(jobs, fn) }
	for i := 1; i <= 15; i++ {
		pt.X += 60
		tt.Move(x-500+60*float32(i), 100)
		tt.Frame()
	}
	tt.Release(x+400, 100)
	tt.Frame()
	if len(jobs) != 1 {
		t.Fatalf("拖动积压 %d 次", len(jobs))
	}
	jobs[0]()
	if len(jobs) != 2 {
		t.Fatal("最后位置未补发")
	}
	jobs[1]()
	if f.resize != nil || f.frame != before || f.split.frames[1].W != 540 || f.split.ratio() != (f.stage.W-fuseSplitGap-540)/(f.stage.W-fuseSplitGap) {
		t.Fatal("应停在右侧实际最小宽度", f.split)
	}
}
