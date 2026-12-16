package main

import (
	"testing"

	"github.com/egoist/mygo"
	"github.com/egoist/mygo/ui"
)

// 外框四边中间不再有移动抓手（用户 2026-12-15）：整条边都调大小；移动靠右栏 / 左栏留白（这里用左栏留白），松手保留落点、退出归位。
func TestFuseMoveEdges(t *testing.T) {
	for _, side := range []string{"上", "下", "左", "右"} {
		t.Run(side, func(t *testing.T) {
			a, _ := splitTestApp(t)
			r := a.fuse.frame
			x, y := r.Width/2, r.Height/2
			switch side {
			case "上":
				y = 3
			case "下":
				y = r.Height - 3
			case "左":
				x = 3
			case "右":
				x = r.Width - 3
			}
			fuseCursor = func() mygo.Point { return mygo.Point{X: r.X + x, Y: r.Y + y} }
			tt := ui.NewTester(a.fuseFrameView, r.Width, r.Height)
			settled(tt, false)
			tt.Move(float32(x), float32(y))
			tt.Frame()
			if c := tt.Cursor(); c == ui.CursorGrab || c == ui.CursorDefault {
				t.Error("边的中段应是调整大小光标", c)
			}
		})
	}
	t.Run("留白移动", func(t *testing.T) {
		a, h := splitTestApp(t)
		f := a.fuse
		start, stage, panel := f.frame, f.stage, a.fusePanelBounds()
		x, y := 22, start.Height/2
		pt := mygo.Point{X: start.X + x, Y: start.Y + y}
		fuseCursor = func() mygo.Point { return pt }
		down := true
		fuseMouseDown = func() bool { return down }
		tt := ui.NewTester(a.fuseFrameView, start.Width, start.Height)
		settled(tt, false)
		tt.Move(float32(x), float32(y))
		tt.Frame()
		if tt.Cursor() != ui.CursorGrab {
			t.Error("留白应显示抓手", tt.Cursor())
		}
		tt.Press(float32(x), float32(y))
		tt.Frame()
		if tt.Cursor() != ui.CursorGrabbing || tt.HasText(itoa(start.Width)+" × "+itoa(start.Height)) {
			t.Error("抓取时不应显示缩放反馈")
		}
		pt.X -= 134
		pt.Y += 63
		tt.Move(float32(x-134), float32(y+63))
		tt.Frame()
		a.fuseDragTick()
		fuseTicks(a, 3)
		want := start
		want.X -= 134
		want.Y += 63
		stage.X -= 134
		stage.Y += 63
		panel.X -= 134
		panel.Y += 63
		if f.frame != want || f.stage != stage || a.fusePanelBounds() != panel || f.adrift || f.open || a.fdrag.down || f.mark.Load() != nil {
			t.Fatalf("拖动中外框和侧脊应同步平移，得到 %+v，期望 %+v", f.frame, want)
		}
		for _, s := range f.slots {
			if h.wins[s.ID].win.Frame != stage {
				t.Fatal("成员窗口未跟随", s.App)
			}
		}
		down = false
		tt.Release(float32(x), float32(y))
		tt.Frame()
		fuseTicks(a, 7)
		if f.resize != nil || f.frame != want || f.open || a.fuseLastSet().Frame != want || f.mark.Load() == nil {
			t.Fatal("松手后未保留落点或恢复跟随")
		}
		a.fuseExit("测试")
		for _, s := range f.slots {
			if h.wins[s.ID].win.Frame != s.Origin {
				t.Fatal("退出时没有归位", s.App)
			}
		}
	})
}

func TestFuseMoveSplitCancel(t *testing.T) {
	a, h := splitTestApp(t)
	f := a.fuse
	left, right := f.slots[0], f.slots[1]
	a.fusePlaceSplit(f, &fuseSplit{slots: [2]*fuseSlot{left, right}, ratio: .63, oldestRight: true}, right, nil)
	fuseTicks(a, 6)
	// 应用实际宽度与比例计算值不一定相等。
	f.split.frames[0].W -= 5
	h.wins[left.ID].win.Frame = f.split.frames[0]
	a.fuseSetOpen(true)
	before, start, d, panel := *f.split, f.frame, f.dividerRect(), a.fusePanelBounds()
	pt := mygo.Point{X: start.X + 22, Y: start.Y + start.Height/2}
	fuseCursor = func() mygo.Point { return pt }
	tt := ui.NewTester(a.fuseFrameView, start.Width, start.Height)
	settled(tt, true)
	x, y := float32(22), float32(start.Height/2)
	tt.Press(x, y)
	tt.Frame()
	pt.X += 93
	pt.Y += 14
	tt.Move(x+93, y+14)
	tt.Frame()
	for i, slot := range before.slots {
		want := before.frames[i]
		want.X += 93
		want.Y += 14
		if h.wins[slot.ID].win.Frame != want || f.split.frames[i] != want {
			t.Fatal("应按实际尺寸挪动两侧窗口", i, f.split.frames[i], want)
		}
	}
	if !f.open || panel.Y+14 != a.fusePanelBounds().Y || f.split.ratio != before.ratio || f.dividerRect() != d || f.cur != right || !f.split.oldestRight {
		t.Fatal("平移改变了展开面板、分隔线、焦点或替换顺序")
	}
	tt.Key(0, ui.KeyEscape)
	tt.Frame()
	tt.Release(x+93, y+14)
	tt.Frame()
	if f.resize != nil || f.frame != start || *f.split != before || a.fusePanelBounds() != panel || h.wins[left.ID].win.Frame != before.frames[0] || h.wins[right.ID].win.Frame != before.frames[1] {
		t.Fatal("Esc 应恢复两侧窗口和面板")
	}
}

func TestFuseMoveCoalesce(t *testing.T) {
	a, _, h, _ := fuseTestApp(t)
	a.fuseEnterTarget()
	f := a.fuse
	start := f.frame
	y := start.Height / 2
	pt := mygo.Point{X: start.X + 22, Y: start.Y + y}
	fuseCursor = func() mygo.Point { return pt }
	tt := ui.NewTester(a.fuseFrameView, start.Width, start.Height)
	settled(tt, false)
	var jobs []func()
	fuseAsync = func(fn func()) { jobs = append(jobs, fn) }
	x := float32(22)
	tt.Press(x, float32(y))
	tt.Frame()
	for i := 1; i <= 20; i++ {
		pt.X += 4
		tt.Move(x+float32(4*i), float32(y))
		tt.Frame()
	}
	if len(jobs) != 1 {
		t.Fatal("慢应用不应积压移动", len(jobs))
	}
	jobs[0]()
	if len(jobs) != 2 {
		t.Fatal("应继续追到最后一次位置")
	}
	a.fuseTick() // 窗外松手，上一帧的辅助功能调用还没有返回
	jobs[1]()
	if len(jobs) != 3 {
		t.Fatal("没有补核落点")
	}
	h.wins[7].win.Frame = fuseTestOrigin // 应用没有实际接受最后一次移动
	jobs[2]()
	if f.resize != nil || f.frame.X != start.X+80 || h.wins[7].win.Frame != f.stage {
		t.Fatal("最后一次落点未生效或未核对", f.frame, h.wins[7].win.Frame)
	}
}

func TestFuseMoveRefused(t *testing.T) {
	a, h := splitTestApp(t)
	f := a.fuse
	a.fuseStartSplit(f, f.slots[0], f.slots[1])
	before, frame := *f.split, f.frame
	pt := mygo.Point{X: frame.X + 22, Y: frame.Y + frame.Height/2}
	fuseCursor = func() mygo.Point { return pt }
	tt := ui.NewTester(a.fuseFrameView, frame.Width, frame.Height)
	settled(tt, false)
	y := float32(frame.Height / 2)
	tt.Press(22, y)
	tt.Frame()
	pt.X += 130
	tt.Move(152, y)
	tt.Frame()
	h.wins[8].busy = 2
	tt.Release(152, y)
	tt.Frame()
	if f.resize != nil || f.frame != frame || *f.split != before || h.wins[7].win.Frame != before.frames[0] || h.wins[8].win.Frame != before.frames[1] {
		t.Fatal("一侧拒绝落位应退回拖动前的组合", f.frame, f.split)
	}
}
