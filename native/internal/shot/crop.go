package shot

import (
	"math"
	"strings"
)

// 图片裁剪框的比例锁定与吸附（长图标注窗用）。坐标为图片 pt，W/H 为图片尺寸。

// FitRatio：r 里能放下的最大 ratio（宽 / 高）矩形，居中。
func FitRatio(r Rect, ratio float64) Rect {
	w, h := r.W, r.W/ratio
	if h > r.H {
		h, w = r.H, r.H*ratio
	}
	return Rect{r.X + (r.W-w)/2, r.Y + (r.H-h)/2, w, h}
}

// ResizeRatio：锁定比例拖手柄。角手柄以对角为锚、跟随离得远的那一轴；边手柄沿该边伸缩，另一轴绕原中心等比变化。
// 不翻转，宽高不小于 minSide，放不下时贴边停住；连最小尺寸都放不下返回原框。
func ResizeRatio(o Rect, h Handle, dx, dy, ratio, W, H, minSide float64) Rect {
	s := string(h)
	west, east := strings.Contains(s, "w"), strings.Contains(s, "e")
	north, south := strings.HasPrefix(s, "n"), strings.HasPrefix(s, "s")
	l, t, r, b := o.X, o.Y, o.X+o.W, o.Y+o.H
	minW := math.Max(minSide, minSide*ratio)
	fit := func(w, maxW float64) (float64, bool) {
		if maxW < minW {
			return 0, false
		}
		return math.Min(math.Max(w, minW), maxW), true
	}
	var w, maxW float64
	switch {
	case (west || east) && (north || south):
		w, maxW = r-l-dx, r
		if east {
			w, maxW = r-l+dx, W-l
		}
		hh, maxH := b-t-dy, b
		if south {
			hh, maxH = b-t+dy, H-t
		}
		w, ok := fit(math.Max(w, hh*ratio), math.Min(maxW, maxH*ratio))
		if !ok {
			return o
		}
		x, y := l, t
		if west {
			x = r - w
		}
		if north {
			y = b - w/ratio
		}
		return Rect{x, y, w, w / ratio}
	case west || east:
		w, maxW = r-l-dx, r
		if east {
			w, maxW = r-l+dx, W-l
		}
		cy := o.Y + o.H/2
		w, ok := fit(w, math.Min(maxW, 2*math.Min(cy, H-cy)*ratio))
		if !ok {
			return o
		}
		x := l
		if west {
			x = r - w
		}
		return Rect{x, cy - w/ratio/2, w, w / ratio}
	case north || south:
		hh, maxH := b-t-dy, b
		if south {
			hh, maxH = b-t+dy, H-t
		}
		cx := o.X + o.W/2
		w, ok := fit(hh*ratio, math.Min(maxH*ratio, 2*math.Min(cx, W-cx)))
		if !ok {
			return o
		}
		y := t
		if north {
			y = b - w/ratio
		}
		return Rect{cx - w/2, y, w, w / ratio}
	}
	return o
}

// snapAxis：几个当前位置里离某条目标线最近（tol 内）的那一对，返回要挪的量与目标线；ok 回调否决越界的挪法。
func snapAxis(cur, targets []float64, tol float64, ok func(d float64) bool) (delta, target float64, hit bool) {
	best := tol + 1
	for _, c := range cur {
		for _, t := range targets {
			if d := t - c; math.Abs(d) <= tol && math.Abs(d) < best && ok(d) {
				best, delta, target, hit = math.Abs(d), d, t, true
			}
		}
	}
	return
}

// CropSnapMove：平移时框的左 / 中 / 右（上 / 中 / 下）向图片边缘与中线吸附，尺寸不变、不出界。
func CropSnapMove(r Rect, W, H, tol float64) (Rect, SnapGuides) {
	var g SnapGuides
	if d, t, ok := snapAxis([]float64{r.X, r.X + r.W/2, r.X + r.W}, []float64{0, W / 2, W}, tol,
		func(d float64) bool { return r.X+d >= 0 && r.X+r.W+d <= W }); ok {
		r.X += d
		g.X = append(g.X, t)
	}
	if d, t, ok := snapAxis([]float64{r.Y, r.Y + r.H/2, r.Y + r.H}, []float64{0, H / 2, H}, tol,
		func(d float64) bool { return r.Y+d >= 0 && r.Y+r.H+d <= H }); ok {
		r.Y += d
		g.Y = append(g.Y, t)
	}
	return r, g
}

// CropSnapResize：自由比例拖手柄时，被拖的边向图片边缘与中线吸附；吸附后宽高仍不小于 minSide。
func CropSnapResize(r Rect, h Handle, W, H, tol, minSide float64) (Rect, SnapGuides) {
	s := string(h)
	l, t, ri, b := r.X, r.Y, r.X+r.W, r.Y+r.H
	xs, ys := []float64{0, W / 2, W}, []float64{0, H / 2, H}
	var g SnapGuides
	if strings.Contains(s, "w") {
		if tx, ok := nearestEdge(l, xs, tol); ok && ri-tx >= minSide {
			l = tx
			g.X = append(g.X, tx)
		}
	} else if strings.Contains(s, "e") {
		if tx, ok := nearestEdge(ri, xs, tol); ok && tx-l >= minSide {
			ri = tx
			g.X = append(g.X, tx)
		}
	}
	if strings.HasPrefix(s, "n") {
		if ty, ok := nearestEdge(t, ys, tol); ok && b-ty >= minSide {
			t = ty
			g.Y = append(g.Y, ty)
		}
	} else if strings.HasPrefix(s, "s") {
		if ty, ok := nearestEdge(b, ys, tol); ok && ty-t >= minSide {
			b = ty
			g.Y = append(g.Y, ty)
		}
	}
	return Rect{l, t, ri - l, b - t}, g
}
