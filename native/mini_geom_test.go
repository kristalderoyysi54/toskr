package main

import (
	"math"
	"testing"

	"github.com/egoist/mygo"

	"github.com/toskr/native/internal/macos"
)

var miniTestWork = mygo.Rectangle{X: 0, Y: 25, Width: 1440, Height: 835}

func TestMiniDockSpots(t *testing.T) {
	const w, h = 400, 250
	want := map[string][2]int{ // 左上角
		miniTL: {16, 41}, miniT: {520, 41}, miniTR: {1024, 41},
		miniL: {16, 317}, miniR: {1024, 317},
		miniBL: {16, 594}, miniB: {520, 594}, miniBR: {1024, 594},
	}
	for spot, at := range want {
		r := miniDock(miniTestWork, spot, w, h)
		if r.X != at[0] || r.Y != at[1] || r.Width != w || r.Height != h {
			t.Errorf("%s = %+v，应在 %v", spot, r, at)
		}
		if got := miniNearest(miniTestWork, r); got != spot {
			t.Errorf("停在 %s 时认成了 %q", spot, got)
		}
		near, far := r, r
		near.X, near.Y = r.X+20, r.Y-20 // 偏开 28pt：吸回去
		if got := miniNearest(miniTestWork, near); got != spot {
			t.Errorf("%s 附近松手认成了 %q", spot, got)
		}
		far.X, far.Y = r.X+40, r.Y-40 // 偏开 57pt：用户就想放在这儿
		if got := miniNearest(miniTestWork, far); got != "" {
			t.Errorf("离 %s 有 57pt 还是吸到了 %q", spot, got)
		}
	}
	if got := miniNearest(miniTestWork, mygo.Rectangle{X: 760, Y: 180, Width: w, Height: h}); got != "" {
		t.Errorf("离哪儿都远时不该吸：%q", got)
	}
}

// 第二块屏在左上方（坐标是负的）也停得对。
func TestMiniDockOtherDisplay(t *testing.T) {
	work := mygo.Rectangle{X: -1080, Y: -400, Width: 1080, Height: 1895}
	if r := miniDock(work, miniBR, 300, 200); r.X != -316 || r.Y != 1279 {
		t.Fatalf("右下角 = %+v", r)
	}
}

func TestMiniSizeSameAreaForAnyShape(t *testing.T) {
	for _, ar := range []float64{16. / 10, 1, 9. / 16, 21. / 9} {
		w, h := miniSize(400, ar, miniTestWork)
		if area := float64(w * h); math.Abs(area-100000) > 1500 {
			t.Errorf("宽高比 %.2f：%d×%d 面积 %.0f", ar, w, h, area)
		}
		if math.Abs(float64(w)/float64(h)-ar) > .02 {
			t.Errorf("宽高比 %.2f 变成了 %d×%d", ar, w, h)
		}
		if got := miniSizeOf(w, ar); got < 398 || got > 402 {
			t.Errorf("宽高比 %.2f：反算出 %d，应是 400", ar, got)
		}
	}
	if w, h := miniSize(400, 1.6, miniTestWork); w != 400 || h != 250 {
		t.Errorf("16:10 应正好 400×250，得 %d×%d", w, h)
	}
}

func TestMiniSizeLimits(t *testing.T) {
	if w, h := miniSize(50, 1.6, miniTestWork); w != 200 || h != 125 {
		t.Errorf("太小 = %d×%d", w, h)
	}
	if w, h := miniSize(50, 4, miniTestWork); h < miniMinH || w != miniMinH*4 {
		t.Errorf("又扁又小 = %d×%d", w, h)
	}
	w, h := miniSize(5000, 1.6, miniTestWork)
	if w > 1296 || h > 752 || h < 750 {
		t.Errorf("太大 = %d×%d，应缩到可用区域的九成", w, h)
	}
	w, h = miniSize(5000, .5, miniTestWork)
	if h > 752 || w > 376 {
		t.Errorf("竖窗口太大 = %d×%d", w, h)
	}
}

func TestMiniKeepIn(t *testing.T) {
	r := miniKeepIn(miniTestWork, mygo.Rectangle{X: 1300, Y: -90, Width: 400, Height: 250})
	if r.X != 1040 || r.Y != 25 {
		t.Fatalf("没收进屏幕：%+v", r)
	}
}

func TestMiniLerpEnds(t *testing.T) {
	a, b := mygo.Rectangle{X: 100, Y: 50, Width: 1200, Height: 750}, mygo.Rectangle{X: 1024, Y: 594, Width: 400, Height: 250}
	if miniLerp(a, b, 0) != a || miniLerp(a, b, 1) != b {
		t.Fatal("飞行的两头要正好是起点和终点")
	}
	if m := miniLerp(a, b, .5); m.X != 562 || m.Width != 800 {
		t.Fatalf("半程 = %+v", m)
	}
}

// 拖到的位置按空当的比例记：同样大小回到原处，换大小、换屏幕仍在屏幕里、还在差不多的地方。
func TestMiniOwnPosition(t *testing.T) {
	p := &miniPrefs{Size: 400}
	for _, at := range [][2]int{{0, 25}, {1040, 610}, {333, 401}, {700, 25}} { // 贴着左上、贴着右下、中间、贴着上边
		r := mygo.Rectangle{X: at[0], Y: at[1], Width: 400, Height: 250}
		p.Own = miniOwnAt(miniTestWork, r)
		if got := p.rect(miniTestWork, 1.6); got != r {
			t.Errorf("停在 %+v，回来成了 %+v", r, got)
		}
	}
	p.Own = miniOwnAt(miniTestWork, mygo.Rectangle{X: 1040, Y: 610, Width: 400, Height: 250})
	p.Size = 700
	if r := p.rect(miniTestWork, 1.6); r.X+r.Width != 1440 || r.Y+r.Height != 860 {
		t.Errorf("贴着右下角放大后应仍贴着：%+v", r)
	}
	small := mygo.Rectangle{X: -1000, Y: 0, Width: 800, Height: 600}
	if r := p.rect(small, 1.6); r != miniKeepIn(small, r) || r.X+r.Width != -200 {
		t.Errorf("换到小屏幕上跑出去了：%+v", r)
	}
	p.Own = &[2]float64{-3, 9} // 文件被改坏
	if r := p.rect(miniTestWork, 1.6); r != miniKeepIn(miniTestWork, r) {
		t.Errorf("记的数不对时也要在屏幕里：%+v", r)
	}
	p.Spot = miniTL // 停靠位置优先
	if r := p.rect(miniTestWork, 1.6); r.X != 16 || r.Y != 41 {
		t.Errorf("左上角 = %+v", r)
	}
}

// 主面板压着停靠位置：横着让到近的那边；没压着、两边都放不下就不动。
func TestMiniClear(t *testing.T) {
	br := miniDock(miniTestWork, miniBR, 400, 250) // X 1024–1424，Y 594–844
	panel := mygo.Rectangle{X: 1060, Y: 40, Width: 360, Height: 800}
	if r := miniClear(miniTestWork, br, panel); r.X != 1060-16-400 || r.Y != br.Y {
		t.Errorf("面板在右边：%+v", r)
	}
	bl := miniDock(miniTestWork, miniBL, 400, 250)
	if r := miniClear(miniTestWork, bl, panel); r != bl {
		t.Errorf("没压着却动了：%+v", r)
	}
	if r := miniClear(miniTestWork, bl, mygo.Rectangle{X: 10, Y: 40, Width: 360, Height: 800}); r.X != 386 {
		t.Errorf("面板在左边：%+v", r)
	}
	if r := miniClear(miniTestWork, br, mygo.Rectangle{X: 200, Y: 40, Width: 1100, Height: 800}); r != br {
		t.Errorf("两边都放不下时不动：%+v", r)
	}
}

// 真窗口停在屏幕角外：露在各块屏上的越少越好，右下优先；右边紧挨着别的屏时改停左下。
func TestMiniParkCorner(t *testing.T) {
	one := []mygo.Rectangle{{Width: 1440, Height: 900}}
	near := mygo.Rectangle{X: 1000, Y: 600, Width: 400, Height: 250}
	if r := miniParkAt(one, near, 900, 600); r != (macos.Rect{X: 1439, Y: 899, W: 900, H: 600}) {
		t.Errorf("一块屏：%+v", r)
	}
	beside := []mygo.Rectangle{{Width: 1440, Height: 900}, {X: 1440, Width: 1920, Height: 1080}}
	if r := miniParkAt(beside, near, 900, 600); r.X != -899 || r.Y != 899 {
		t.Errorf("右边挨着别的屏：%+v", r)
	}
	if r := miniParkAt(beside, mygo.Rectangle{X: 2000, Y: 100, Width: 400, Height: 250}, 900, 600); r.X != 3359 || r.Y != 1079 {
		t.Errorf("小窗在右边那块屏：%+v", r)
	}
	three := []mygo.Rectangle{{Width: 1440, Height: 900}, {X: -1920, Width: 1920, Height: 1080}, {X: 1440, Width: 1920, Height: 1080}}
	if r := miniParkAt(three, near, 900, 600); r.X != -1 || r.Y != 1079 { // 左边那块屏的右下角：主屏矮一截，伸过去的部分在它下面
		t.Errorf("两边都挨着别的屏：%+v", r)
	}
}

// 只露着一条边的窗口用户找不回来，还算在屏幕外。
func TestMiniShows(t *testing.T) {
	screens := []mygo.Rectangle{{Width: 1440, Height: 900}, {X: 1440, Width: 1920, Height: 1080}}
	for r, want := range map[macos.Rect]bool{
		{X: 100, Y: 80, W: 900, H: 600}:   true,
		{X: 3300, Y: 900, W: 900, H: 600}: false, // 右下角只露 60 点宽
		{X: 3359, Y: 990, W: 900, H: 600}: false,
		{X: -899, Y: 700, W: 900, H: 600}: false,
		{X: -600, Y: 700, W: 900, H: 600}: true,
		{X: 1200, Y: 860, W: 900, H: 600}: true, // 主屏上只露一条，右边那块屏上露着一大片
	} {
		if miniShows(screens, r) != want {
			t.Errorf("%+v 应是 %v", r, want)
		}
	}
}

func TestTileRectHalves(t *testing.T) {
	work := mygo.Rectangle{X: 10, Y: 25, Width: 1441, Height: 835}
	for tile, want := range map[int]mygo.Rectangle{
		fuseTileLeft:   {X: 10, Y: 25, Width: 720, Height: 835},
		fuseTileRight:  {X: 730, Y: 25, Width: 721, Height: 835},
		fuseTileTop:    {X: 10, Y: 25, Width: 1441, Height: 417},
		fuseTileBottom: {X: 10, Y: 442, Width: 1441, Height: 418},
	} {
		if got := fuseTileRect(work, tile); got != want {
			t.Errorf("第 %d 块 = %+v，应是 %+v", tile, got, want)
		}
	}
}
