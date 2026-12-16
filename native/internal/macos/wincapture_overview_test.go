//go:build darwin

package macos

import (
	"math"
	"testing"
)

// 总览取图的像素必须不少于显示尺寸 × 屏幕倍率，否则 2x 屏上是放大着看（用户 2026-12-15：总览画面模糊）。
func TestOverviewPixelsCoverDisplay(t *testing.T) {
	for _, c := range []struct {
		name         string
		win          Rect
		w, h, s      float64
		best         bool
		wantW, wantH int
	}{
		// 5K 屏上的实际融合：舞台 1576×1106 pt、6 个窗口，卡片里画面 365×252 pt
		{"2x 大窗口", Rect{W: 1576, H: 1106}, 365, 252, 2, false, 719, 504},
		{"1x 屏", Rect{W: 1576, H: 1106}, 365, 252, 1, false, 360, 252},
		// 窗口比要的像素还小：1pt 一像素的图不够，改取原生分辨率
		{"2x 小窗口", Rect{W: 600, H: 400}, 460, 260, 2, true, 780, 520},
	} {
		pw, ph, best := overviewPixels(c.win, c.w, c.h, c.s)
		if pw != c.wantW || ph != c.wantH || best != c.best {
			t.Errorf("%s：得到 %d×%d best=%t，要 %d×%d best=%t", c.name, pw, ph, best, c.wantW, c.wantH, c.best)
		}
		k := min(c.w/c.win.W, c.h/c.win.H) // 画面在卡片里实际显示的 pt
		if float64(pw) < math.Floor(c.win.W*k*c.s) || float64(ph) < math.Floor(c.win.H*k*c.s) {
			t.Errorf("%s：%d×%d 像素少于显示 %.0f×%.0f pt × %g", c.name, pw, ph, c.win.W*k, c.win.H*k, c.s)
		}
	}
}
