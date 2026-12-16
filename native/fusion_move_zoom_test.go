package main

import (
	"slices"
	"testing"
	"time"

	"github.com/egoist/mygo"
	"github.com/egoist/mygo/ui"
	"github.com/toskr/native/internal/store"
)

func TestFuseMoveSidebar(t *testing.T) {
	for _, side := range []string{"左", "右"} {
		t.Run(side, func(t *testing.T) {
			a, h := splitTestApp(t)
			a.patchSettings(func(s *store.Settings) { s.UIZoom = 125 })
			f := a.fuse
			start, panel, stage := f.frame, a.fusePanelBounds(), f.stage
			view, rect := a.fuseFrameView, start
			if side == "右" {
				view, rect = a.panelView, panel
			}
			x, y := float32(22), float32(rect.Height/2)
			p := mygo.Point{X: rect.X + int(x), Y: rect.Y + int(y)}
			fuseCursor = func() mygo.Point { return p }
			tt := ui.NewTester(view, rect.Width, rect.Height)
			settled(tt, false)
			tt.Move(x, y)
			tt.Frame()
			if tt.Cursor() != ui.CursorGrab {
				t.Error("留白没有抓手光标")
			}
			tt.Press(x, y)
			tt.Frame()
			if f.resize == nil || f.resize.edge != fusePan || tt.Cursor() != ui.CursorGrabbing {
				t.Fatal("留白未开始拖动")
			}
			p.X += 37
			p.Y += 19
			tt.Move(x+37, y+19)
			tt.Frame()
			if f.frame.X != start.X+37 || f.frame.Y != start.Y+19 || h.wins[f.cur.ID].win.Frame.Y != stage.Y+19 || a.fusePanelBounds().X != panel.X+37 || f.open {
				t.Fatal("留白拖动未同步", f.frame)
			}
			tt.Key(0, ui.KeyEscape)
			tt.Frame()
			tt.Release(x, y)
			tt.Frame()
			if f.resize != nil || f.frame != start || a.fusePanelBounds() != panel || h.wins[f.cur.ID].win.Frame != stage {
				t.Fatal("Esc 未归位")
			}
			tt.ClickAt(x, y)
			tt.ClickAt(x, y)
			if f.frame != fuseTestWork || f.open || f.resize != nil {
				t.Fatal("侧栏空白双击应最大化外框，且不展开面板", f.frame)
			}
			tt.Advance(time.Second) // 隔开两次双击，否则算三击、四击
			tt.ClickAt(x, y)
			tt.ClickAt(x, y)
			if f.frame != start || f.open {
				t.Fatal("侧栏空白再双击应还原", f.frame, start)
			}
		})
	}
}

func testFuseZoom(t *testing.T, a *app, edge string) {
	t.Helper()
	f := a.fuse
	r := f.frame
	x, y := r.Width/2, r.Height/2
	switch edge {
	case "左":
		x = 3
	case "右":
		x = r.Width - 3
	case "上":
		y = 3
	case "下":
		y = r.Height - 3
	}
	fuseCursor = func() mygo.Point { return mygo.Point{X: r.X + x, Y: r.Y + y} }
	tt := ui.NewTester(a.fuseFrameView, r.Width, r.Height)
	settled(tt, true)
	tt.ClickAt(float32(x), float32(y))
	tt.Frame()
	if f.frame != r || f.resize != nil {
		t.Fatal("单击改变了布局")
	}
	tt.ClickAt(float32(x), float32(y))
	tt.Frame()
}

func TestFuseMoveZoom(t *testing.T) {
	for _, edge := range []string{"上", "下", "左", "右"} {
		t.Run(edge, func(t *testing.T) {
			a, h := splitTestApp(t)
			f := a.fuse
			start := f.frame
			start.X += 11
			start.Y += 9
			a.fuseMoveTo(start)
			h.wins[f.cur.ID].win.Frame = f.stage
			work := mygo.Rectangle{X: -100, Y: 33, Width: 2200, Height: 1280}
			fuseWorkArea = func(mygo.Point) mygo.Rectangle { return work }
			testFuseZoom(t, a, edge)
			if f.frame != work || f.resize != nil || f.open || h.wins[f.cur.ID].win.Frame != f.stage || a.fuseLastSet().Frame != work {
				t.Fatalf("未铺满当前工作区 %+v", f.frame)
			}
			testFuseZoom(t, a, edge)
			if f.frame != start || h.wins[f.cur.ID].win.Frame != f.stage || a.fuseLastSet().Frame != start {
				t.Fatal("未还原位置和大小", f.frame, start)
			}
		})
	}
}

func TestFuseMoveZoomSplit(t *testing.T) {
	a, h := splitTestApp(t)
	f := a.fuse
	left, right := f.slots[0], f.slots[1]
	a.fusePlaceSplit(f, fuseSplitAt(left, right, .63, true), right, nil)
	fuseTicks(a, 6)
	start, pair := f.frame, *f.split
	testFuseZoom(t, a, "上")
	if f.frame != fuseTestWork || f.cur != right || f.split.ratio() != pair.ratio() || !f.split.oldestRight() || slices.Equal(f.split.frames, pair.frames) {
		t.Fatal("最大化双窗布局异常", f.frame)
	}
	for i, s := range pair.slots {
		if h.wins[s.ID].win.Frame != f.split.frames[i] {
			t.Fatal("分屏窗口未同步", i)
		}
	}
	testFuseZoom(t, a, "右")
	if f.frame != start || !fuseSameSplit(*f.split, pair) || f.cur != right {
		t.Fatal("从另一边双击未还原双窗")
	}
}

func TestFuseMoveZoomBusy(t *testing.T) {
	a, h := splitTestApp(t)
	f := a.fuse
	start := f.frame
	for _, want := range []mygo.Rectangle{fuseTestWork, start} {
		before := f.frame
		h.wins[f.cur.ID].busy = 1
		testFuseZoom(t, a, "上")
		if f.frame != before || f.resize != nil {
			t.Fatal("窗口拒绝调整时应保留当前位置")
		}
		testFuseZoom(t, a, "上")
		if f.frame != want {
			t.Fatal("失败后重试丢失了还原位置", f.frame)
		}
	}
}

func TestFuseMoveSidebarButtons(t *testing.T) {
	a, _ := splitTestApp(t)
	for _, height := range []int{fuseFloorH, 720} {
		rail := ui.NewTester(a.fuseFrameView, 900, height)
		spine := ui.NewTester(a.panelView, fuseSpineW, height-2*fusePad)
		for tt, labels := range map[*ui.Tester][]string{
			rail:  {"Cursor · 空闲", "加入窗口", "窗口总览"},
			spine: {"打开 Toskr", "打开收件箱", "当前窗口的融合工具"},
		} {
			settled(tt, false)
			for _, label := range labels {
				r, ok := tt.Find(label)
				if !ok {
					t.Fatal("找不到入口", label)
				}
				x, y := r.X+r.W/2, r.Y+r.H/2
				tt.Press(x, y)
				tt.Frame()
				if a.fuse.resize != nil {
					t.Fatal("拖动区域遮挡", label, height)
				}
				tt.Release(-20, -20)
				tt.Frame()
			}
		}
	}
}
