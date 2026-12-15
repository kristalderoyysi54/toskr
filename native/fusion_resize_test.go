package main

import (
	"testing"
	"time"

	"github.com/egoist/mygo"
	"github.com/egoist/mygo/ui"
)

// 从实际外框视图分发按下和松开，不直接调用缩放函数。
func TestFuseOuterDrag(t *testing.T) {
	a, _, h, _ := fuseTestApp(t)
	a.fuseEnterTarget()
	fuseAddWin(a, h, 8, 43, "Ghostty", fuseWinB)
	a.fuseEnterTarget()
	fuseTicks(a, fuseStillTicks+2)
	f := a.fuse
	start := f.frame
	tt := ui.NewTester(a.fuseFrameView, start.Width, start.Height)
	pt := mygo.Point{X: start.X + 2, Y: start.Y + 180}
	fuseCursor = func() mygo.Point { return pt }
	tt.Frame()
	tt.Press(2, 180)
	tt.Frame()
	pt.X += 70
	tt.Move(72, 180)
	tt.Frame()
	if f.frame == start {
		t.Error("拖最左边时外框没有跟随")
	}
	pt.X += 10
	tt.Release(82, 180)
	tt.Frame()
	fuseTicks(a, fuseStillTicks+2)
	want := start
	want.X += 80
	want.Width -= 80
	if f.frame != want || f.adrift {
		t.Fatalf("右边应固定，左边缩进 80，得到 %+v，期望 %+v", f.frame, want)
	}
	for _, s := range f.slots {
		if got, _ := h.Frame(s.ID); got != f.stage || got != fuseRectOf(fuseOnScreen(want, fuseStage(want.Width, want.Height))) {
			t.Fatalf("窗口 %d 未同步，实际 %+v，舞台 %+v", s.ID, got, f.stage)
		}
	}
}

func TestFuseOuterRightNoHover(t *testing.T) {
	a, _, _, _ := fuseTestApp(t)
	a.fuseEnterTarget()
	f := a.fuse
	pb := a.fusePanelBounds()
	pt := mygo.Point{X: pb.X + pb.Width + 1, Y: pb.Y + 20}
	fuseCursor = func() mygo.Point { return pt }
	fuseTicks(a, fuseHoverTicks+2)
	if f.open {
		t.Fatal("右侧外边框误展开面板")
	}
	pt.X -= 16
	fuseTicks(a, fuseHoverTicks)
	if !f.open {
		t.Fatal("移回完整按钮后应照常展开")
	}
}

func TestFuseOuterEightHandles(t *testing.T) {
	for _, tc := range []struct {
		edge         string
		x, y, dx, dy int
		cursor       ui.Cursor
	}{
		{"w", 2, 32, 50, 0, ui.CursorResizeEW},
		{"e", -7, 32, -50, 0, ui.CursorResizeEW},
		{"n", 200, 4, 0, 30, ui.CursorResizeNS},
		{"s", 200, -5, 0, -30, ui.CursorResizeNS},
		{"nw", 8, 8, 50, 30, ui.CursorResizeNWSE},
		{"ne", -8, 8, -50, 30, ui.CursorResizeNESW},
		{"sw", 8, -8, 50, -30, ui.CursorResizeNESW},
		{"se", -8, -8, -50, -30, ui.CursorResizeNWSE},
	} {
		t.Run(tc.edge, func(t *testing.T) {
			a, _, h, _ := fuseTestApp(t)
			a.fuseEnterTarget()
			f := a.fuse
			b := f.frame
			x, y := tc.x, tc.y
			if x < 0 {
				x += b.Width
			}
			if y < 0 {
				y += b.Height
			}
			hit := false
			for _, r := range fuseAround(b, b, fuseStage(b.Width, b.Height)) {
				if x >= r.X && y >= r.Y && x < r.X+r.Width && y < r.Y+r.Height {
					hit = true
				}
			}
			if !hit {
				t.Fatal("把手落进鼠标穿透区域")
			}
			pt := mygo.Point{X: b.X + x, Y: b.Y + y}
			fuseCursor = func() mygo.Point { return pt }
			fuseMouseDown = func() bool { return true }
			tt := ui.NewTester(a.fuseFrameView, b.Width, b.Height)
			tt.Frame()
			tt.Move(float32(x), float32(y))
			tt.Frame()
			if tt.Cursor() != tc.cursor {
				t.Fatalf("光标 %d，期望 %d", tt.Cursor(), tc.cursor)
			}
			tt.Press(float32(x), float32(y))
			tt.Frame()
			pt.X += tc.dx
			pt.Y += tc.dy
			tt.Move(float32(x+tc.dx), float32(y+tc.dy))
			tt.Frame()
			a.fuseDragTick()
			fuseTicks(a, 3)
			if f.adrift || f.open || a.fdrag.down || f.mark.Load() != nil {
				t.Fatal("拖动被反向跟随、拖入或悬停接管")
			}
			tt.Release(float32(x+tc.dx), float32(y+tc.dy))
			tt.Frame()
			fuseMouseDown = func() bool { return false }
			fuseTicks(a, 6)
			want := b
			want.X += max(0, tc.dx)
			want.Y += max(0, tc.dy)
			want.Width -= absInt(tc.dx)
			want.Height -= absInt(tc.dy)
			got, _ := h.Frame(f.cur.ID)
			if f.resize != nil || f.frame != want || got != f.stage || f.mark.Load() == nil {
				t.Fatalf("得到 %+v，期望 %+v，窗口 %+v", f.frame, want, got)
			}
		})
	}
}

func TestFuseOuterConstraints(t *testing.T) {
	a, _, h, _ := fuseTestApp(t)
	a.fuseEnterTarget()
	f := a.fuse
	start := f.frame
	h.wins[f.cur.ID].minW = f.stage.W - 74
	p := mygo.Point{X: start.X + 2, Y: start.Y + 100}
	fuseCursor = func() mygo.Point { return p }
	tt := ui.NewTester(a.fuseFrameView, start.Width, start.Height)
	tt.Frame()
	tt.Press(2, 100)
	tt.Frame()
	p.X += 380
	tt.Move(382, 100)
	tt.Frame()
	if f.frame.X != start.X+74 || f.frame.Width != start.Width-74 {
		t.Fatalf("应用达到最小宽度，右边应固定 %+v", f.frame)
	}
	tt.CancelPress()
	tt.Frame()
	if f.frame != start || f.resize != nil {
		t.Fatalf("取消拖动未还原 %+v", f.frame)
	}
	p.X, p.Y = start.X+2, start.Y+300 // 换个位置按，免得和上一次按下连成双击（双击边缘是最大化）
	tt.Press(2, 300)
	tt.Frame()
	p.X -= 500
	tt.Release(-498, 300)
	tt.Frame()
	if f.frame.X != fuseTestWork.X || f.frame.Width != start.Width+start.X {
		t.Fatalf("向左放大到屏幕边缘 %+v", f.frame)
	}
}

func TestFuseOuterSlowApp(t *testing.T) {
	a, _, _, _ := fuseTestApp(t)
	a.fuseEnterTarget()
	f := a.fuse
	b := f.frame
	var calls []func()
	fuseAsync = func(fn func()) { calls = append(calls, fn) }
	pt := mygo.Point{X: b.X + 2, Y: b.Y + 32}
	fuseCursor = func() mygo.Point { return pt }
	tt := ui.NewTester(a.fuseFrameView, b.Width, b.Height)
	tt.Frame()
	tt.Press(2, 32)
	tt.Frame()
	for i := 1; i <= 15; i++ {
		pt.X++
		tt.Move(float32(2+i), 32)
		tt.Frame()
	}
	pt.X += 10
	tt.Release(27, 32)
	tt.Frame()
	if len(calls) != 1 {
		t.Fatalf("应用未回复时积压了 %d 次调用", len(calls))
	}
	calls[0]()
	if len(calls) != 2 {
		t.Fatal("松手时的最终位置未送达")
	}
	calls[1]()
	if f.resize != nil || f.frame.X != b.X+25 || f.frame.Width != b.Width-25 {
		t.Fatalf("最后一次宽度未生效 %+v", f.frame)
	}
}

func TestFuseOuterReleaseOnSpine(t *testing.T) {
	a, _, h, now := fuseTestApp(t)
	a.fuseEnterTarget()
	f := a.fuse
	b := f.frame
	h.wins[f.cur.ID].minW = f.stage.W - 50
	pt := mygo.Point{X: b.X + b.Width - 3, Y: b.Y + 30}
	fuseCursor = func() mygo.Point { return pt }
	tt := ui.NewTester(a.fuseFrameView, b.Width, b.Height)
	tt.Frame()
	tt.Press(float32(b.Width-3), 30)
	tt.Frame()
	pt.X -= 70
	tt.Release(float32(b.Width-73), 30)
	tt.Frame()
	fuseTicks(a, 5)
	if f.open || !fuseOverSpine(pt, a.fusePanelBounds()) {
		t.Fatal("拖到应用最小宽度，松手落在完整按钮时不得展开")
	}
	pt.X -= 80
	a.fuseTick()
	pt.X += 80
	fuseTicks(a, fuseHoverTicks)
	if !f.open {
		t.Fatal("离开后回到悬停区未展开")
	}
	pb := a.fusePanelBounds()
	pt.X, pt.Y = f.frame.X+f.frame.Width-2, b.Y+120 // 换个位置按，免得和上一次按下连成双击（双击边缘是最大化）
	tt.Press(float32(b.Width-2), 120)
	tt.Frame()
	pt.X += 35
	tt.Release(float32(b.Width+33), 120)
	tt.Frame()
	a.fuseTick()
	*now = now.Add(time.Second)
	a.fuseTick()
	if after := a.fusePanelBounds(); !f.open || after.Width != pb.Width || after.X != pb.X+35 {
		t.Fatalf("展开面板应保持宽度并跟随右边 %+v → %+v", pb, after)
	}
}

// 沿同一条边走：中段（原来的移动抓手，用户 2026-12-15 去掉）两侧直到四角都能缩放。
func TestFuseOuterCursorBoundaries(t *testing.T) {
	a, _, _, _ := fuseTestApp(t)
	a.fuseEnterTarget()
	f := a.fuse
	w, h := f.frame.Width, f.frame.Height
	tt := ui.NewTester(a.fuseFrameView, w, h)
	settled(tt, false)
	check := func(x, y int, want ui.Cursor) {
		t.Helper()
		tt.Move(float32(x), float32(y))
		tt.Frame()
		if got := tt.Cursor(); got != want {
			t.Errorf("(%d, %d) 光标 %d，期望 %d", x, y, got, want)
		}
	}
	for _, d := range []int{-90, -33, -31, 0, 31, 33, 90} {
		x, y := ui.CursorResizeEW, ui.CursorResizeNS
		check(w/2+d, 2, y)
		check(w/2+d, h-3, y)
		check(2, h/2+d, x)
		check(w-3, h/2+d, x)
	}
	// 两侧栏的上、下方均由外框接收，不能在最后两点变回普通箭头。
	for _, x := range []int{22, w - 24} {
		check(x, fusePad-1, ui.CursorResizeNS)
		check(x, h-fusePad, ui.CursorResizeNS)
	}
}

func TestFuseOuterNearGripDrag(t *testing.T) {
	a, _, _, _ := fuseTestApp(t)
	a.fuseEnterTarget()
	f := a.fuse
	b := f.frame
	x, y := float32(2), float32(b.Height/2-48)
	pt := mygo.Point{X: b.X + int(x), Y: b.Y + int(y)}
	fuseCursor = func() mygo.Point { return pt }
	tt := ui.NewTester(a.fuseFrameView, b.Width, b.Height)
	settled(tt, true)
	tt.Press(x, y)
	tt.Frame()
	if f.resize == nil || f.resize.edge != "w" {
		t.Fatal("抓手外按下应调整左边界")
	}
	pt.X += 26
	pt.Y += 48
	tt.Move(x, y+48)
	tt.Frame()
	if tt.Cursor() != ui.CursorResizeEW || f.frame.X != b.X+26 || f.frame.Width != b.Width-26 || f.frame.Y != b.Y {
		t.Fatalf("经过抓手时应保持左右缩放，实际 %v，光标 %d", f.frame, tt.Cursor())
	}
	tt.Key(0, ui.KeyEscape)
	tt.Release(x, y+48)
	tt.Frame()
	if f.resize != nil || f.frame != b {
		t.Fatal("取消后未恢复")
	}
}
