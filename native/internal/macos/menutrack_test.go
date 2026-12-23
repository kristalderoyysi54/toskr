package macos

import "testing"

// 菜单从和另一块屏相接的边让开，没有相邻屏的边不动（三屏实际布局：左 -1920、内置 0、右 1728）。
func TestMenuSeamShift(t *testing.T) {
	screens := []cgRect{{0, 0, 1728, 1117}, {-1920, -94, 1920, 1080}, {1728, -87, 1920, 1080}}
	for _, c := range []struct {
		name string
		at   cgPoint
		want float64
	}{
		{"右屏左栏", cgPoint{1748, 500}, 16},
		{"右屏左栏外", cgPoint{1770, 500}, 0},
		{"右屏最右：没有相邻屏", cgPoint{3640, 500}, 0},
		{"左屏右缘", cgPoint{-20, 500}, -136},
		{"左屏最左：没有相邻屏", cgPoint{-1915, 500}, 0},
		{"主屏左缘：原点是 0，不会错", cgPoint{5, 500}, 0},
		{"屏外", cgPoint{9000, 500}, 0},
	} {
		if got := menuSeamShift(c.at, 120, screens); got != c.want {
			t.Errorf("%s：挪 %v，应为 %v", c.name, got, c.want)
		}
	}
	if got := menuSeamShift(cgPoint{1748, 500}, 120, screens[2:]); got != 0 {
		t.Errorf("单屏不该挪：%v", got)
	}
}
