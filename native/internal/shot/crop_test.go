package shot

import (
	"math"
	"testing"
)

func near(a, b Rect) bool {
	return math.Abs(a.X-b.X) < 1e-9 && math.Abs(a.Y-b.Y) < 1e-9 && math.Abs(a.W-b.W) < 1e-9 && math.Abs(a.H-b.H) < 1e-9
}

func TestFitRatio(t *testing.T) {
	if r := FitRatio(Rect{0, 0, 400, 300}, 1); !near(r, Rect{50, 0, 300, 300}) {
		t.Fatal("横框取 1:1 居中", r)
	}
	if r := FitRatio(Rect{10, 10, 160, 400}, 16.0/9); !near(r, Rect{10, 165, 160, 90}) {
		t.Fatal("竖框取 16:9 居中", r)
	}
}

func TestResizeRatio(t *testing.T) {
	o := Rect{100, 100, 200, 100} // 2:1
	cases := []struct {
		name   string
		h      Handle
		dx, dy float64
		want   Rect
	}{
		{"右下角跟随远的一轴", "se", 100, 10, Rect{100, 100, 300, 150}},
		{"右下角纵向更远", "se", 0, 50, Rect{100, 100, 300, 150}},
		{"左上角以右下为锚", "nw", -40, 0, Rect{60, 80, 240, 120}},
		{"右下角贴边停住", "se", 900, 0, Rect{100, 100, 300, 150}}, // 高度先到顶：H=250 → maxH 150
		{"缩到最小", "se", -500, -500, Rect{100, 100, 32, 16}},
		{"右边：纵向绕中心", "e", 40, 0, Rect{100, 90, 240, 120}},
		{"下边：横向绕中心", "s", 0, 20, Rect{80, 100, 240, 120}},
	}
	for _, c := range cases {
		if got := ResizeRatio(o, c.h, c.dx, c.dy, 2, 1000, 250, 16); !near(got, c.want) {
			t.Errorf("%s: %+v，期望 %+v", c.name, got, c.want)
		}
	}
	if got := ResizeRatio(Rect{0, 0, 20, 10}, "e", 5, 0, 2, 100, 10, 16); got != (Rect{0, 0, 20, 10}) {
		t.Error("放不下最小尺寸时不动", got)
	}
}

func TestCropSnapMove(t *testing.T) {
	r, g := CropSnapMove(Rect{3, 0, 100, 50}, 400, 300, 6)
	if r.X != 0 || len(g.X) != 1 || g.X[0] != 0 {
		t.Fatal("左边吸到图片左缘", r, g)
	}
	r, g = CropSnapMove(Rect{146, 120, 100, 50}, 400, 300, 6) // 中心 196 → 200；纵向中心 145 → 150
	if r.X != 150 || r.Y != 125 || len(g.X) != 1 || g.X[0] != 200 || g.Y[0] != 150 {
		t.Fatal("中心吸到中线", r, g)
	}
	r, g = CropSnapMove(Rect{120, 20, 100, 50}, 400, 300, 6)
	if r.X != 120 || len(g.X)+len(g.Y) != 0 {
		t.Fatal("远处不吸", r, g)
	}
}

func TestCropSnapResize(t *testing.T) {
	r, g := CropSnapResize(Rect{10, 10, 186, 100}, "e", 400, 300, 6, 16)
	if r.W != 190 || len(g.X) != 1 || g.X[0] != 200 {
		t.Fatal("右边吸到竖中线", r, g)
	}
	if r, _ := CropSnapResize(Rect{10, 10, 100, 100}, "n", 400, 300, 12, 16); r.Y != 0 || r.H != 110 {
		t.Fatal("上边吸到顶", r)
	}
	if r, g := CropSnapResize(Rect{190, 10, 14, 100}, "w", 400, 300, 12, 16); r.X != 190 || len(g.X) != 0 {
		t.Fatal("吸附后小于最小尺寸就不吸", r, g)
	}
}
