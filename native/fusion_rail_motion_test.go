package main

import (
	"image"
	"slices"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
)

func TestFuseRailCancelPress(t *testing.T) {
	a, _ := splitTestApp(t)
	f := a.fuse
	before := fuseIDs(f)
	tt := ui.NewTester(a.fuseFrameView, 900, 560)
	settled(tt, false)
	to, _ := tt.Find("Claude · 空闲")
	dragRailTo(t, tt, "Cursor · 空闲", to.X+16, to.Y+16)
	tt.Advance(100 * time.Millisecond)
	tt.CancelPress()
	tt.Frame()
	if f.railDrag != nil || f.railSort.active != "" || f.split != nil || !slices.Equal(before, fuseIDs(f)) {
		t.Fatal("系统取消抓取后不应提交排序或保留拖动")
	}
	dragRailTo(t, tt, "Cursor · 空闲", 170, 150)
	if !tt.HasText("松开放在左侧") {
		t.Fatal("取消后应能立即重新拖起")
	}
	tt.CancelPress()
	tt.Frame()
	if f.railDrag != nil || f.split != nil || !slices.Equal(before, fuseIDs(f)) {
		t.Fatal("取消分屏拖动后不应触发排序或分屏")
	}
}

// 黑底白块测实际绘制范围，命中区和布局框不参与测量。
func railMotionBounds(tt *ui.Tester) image.Rectangle {
	img := tt.Image()
	var r image.Rectangle
	for y := range img.Bounds().Dy() {
		for x := range img.Bounds().Dx() {
			if img.RGBAAt(x, y).R > 90 {
				r = r.Union(image.Rect(x, y, x+1, y+1))
			}
		}
	}
	return r
}

func TestFuseRailSelectionMotion(t *testing.T) {
	y, key := float32(10), false
	tt := ui.NewTester(func(c *ui.Context) {
		list := ui.Box(c).Fill().Background(ui.RGB(0, 0, 0))
		fuseRailSelection(list, y, ui.RGB(255, 255, 255), key, false, reduceMotion(c))
	}, 44, 160)
	tt.SetScale(1)
	check := func(ms, want int) {
		t.Helper()
		tt.Advance(time.Duration(ms) * time.Millisecond)
		tt.Frame()
		r := railMotionBounds(tt)
		if r.Dx() != 32 || r.Dy() != 32 || absInt(r.Min.Y-want) > 1 {
			t.Fatalf("选中底变形或落点不对：%v，期望 y=%d", r, want)
		}
	}
	check(0, 10)
	y = 110
	tt.Frame()
	check(140, 60)
	y, key = 10, true
	check(0, 60)
	check(190, 10)
	tt.SetPreferences(ui.Preferences{ReduceMotion: true})
	y = 110
	tt.Frame()
	tt.Advance(75 * time.Millisecond)
	tt.Frame()
	if v := pxAt(tt, 44, 22, 126).R; v < 50 || v > 230 || pxAt(tt, 44, 22, 76).R != 0 {
		t.Fatalf("减弱动态应原地淡入，无中途位移：%d", v)
	}
	check(75, 110)
}

func TestFuseRailIconLift(t *testing.T) {
	for _, reduced := range []bool{false, true} {
		var vx, vy float32
		tt := ui.NewTester(func(c *ui.Context) {
			list := ui.Box(c).Fill().Background(ui.RGB(0, 0, 0))
			_, landed := ui.Drop[int](list)
			x, y, _ := list.PointerPosition()
			list.Children(func() {
				slot := ui.Box(c).Size(32, 32).Absolute().Left(44).Top(44)
				slot.Children(func() {
					icon := ui.Box(c).Fill().Background(ui.RGB(255, 255, 255)).Drag(1)
					if icon.Dragging() {
						slot.Opacity(0)
					}
					fuseRailIconMotion(c, slot, icon, false, icon.Dragging(), landed, x-60, y-60)
					if landed {
						vx, vy = icon.Velocity("dx"), icon.Velocity("dy")
					}
				})
			})
		}, 160, 160)
		tt.SetScale(1)
		tt.SetPreferences(ui.Preferences{ReduceMotion: reduced})
		tt.Frame()
		start := railMotionBounds(tt)
		tt.Press(65, 55)
		tt.Move(95, 80)
		r := railMotionBounds(tt)
		if reduced && r.Size() != start.Size() || !reduced && (absInt(r.Dx()-26) > 1 || absInt(r.Dy()-26) > 1) {
			t.Fatalf("减弱动态=%v，拖起前后图标尺寸不符：%v → %v", reduced, start, r)
		}
		tt.Advance(20 * time.Millisecond)
		tt.Move(102, 91)
		if got := railMotionBounds(tt); got != r.Add(image.Pt(7, 11)) {
			t.Fatalf("图标没有按抓取点跟随鼠标：%v → %v", r, got)
		}
		tt.Release(102, 91)
		if !reduced && (vx <= 0 || vx > 600 || vy <= 0 || vy > 600) {
			t.Fatalf("回落未接续受限的松手速度：%f, %f", vx, vy)
		}
		got := railMotionBounds(tt)
		if reduced && got != start || !reduced && got != r.Add(image.Pt(7, 11)) {
			t.Fatalf("减弱动态=%v，松手首帧错位：%v", reduced, got)
		}
		tt.Advance(time.Second)
		tt.Frame()
		if got := railMotionBounds(tt); got != start {
			t.Fatalf("回落后图标未复位：%v → %v", start, got)
		}
	}
}
