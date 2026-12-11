package main

import (
	"image"
	"testing"

	"github.com/egoist/mygo/ui"

	"github.com/toskr/native/internal/shot"
)

// 大屏（5K：5120×2880 像素）上选区再大，选区外也保持压暗、选区内保持原亮度。
// mygo 对超过 4095px 的路径分片出掩码，边线触及的片多到图集放不下时整条路径不画——
// 压暗曾是「整屏矩形挖洞」的一条路径，选区一大就整层消失。
func TestShotDimSurvivesLargeSelection(t *testing.T) {
	a, _ := testApp(t)
	const w, h = 2560, 1440
	img := grayImage(w*2, h*2)
	d := &shotDisplay{W: w, H: h, pxW: w * 2, pxH: h * 2, sx: 2, sy: 2, img: img, bm: ui.NewBitmap(img).Pixelated()}
	a.shot = &shotSession{displays: []*shotDisplay{d}, done: make(chan struct{}), front: "Safari"}
	tt := ui.NewTester(func(c *ui.Context) { a.shotView(c, d) }, w, h)
	tt.SetScale(2)
	tt.Frame()
	for _, tc := range []struct {
		name string
		sel  shot.Rect
		fr   shotFrame
	}{
		{"小选区", shot.Rect{X: 1000, Y: 600, W: 300, H: 200}, shotFrame{}},
		{"大选区", shot.Rect{X: 300, Y: 200, W: 2000, H: 1000}, shotFrame{}},
		{"大选区带圆角", shot.Rect{X: 300, Y: 200, W: 2000, H: 1000}, shotFrame{Radius: 40}},
		{"贴满屏", shot.Rect{W: w, H: h}, shotFrame{}},
	} {
		sel := tc.sel
		d.ed.sel = &sel
		a.setShotFrame(tc.fr)
		tt.Frame()
		out := tt.Image()
		lum := func(x, y float64) int { return int(out.Pix[int(y*2)*out.Stride+int(x*2)*4]) }
		// 选区内：原亮度
		if v := lum(sel.X+sel.W/2+37, sel.Y+sel.H/2+37); v < 195 {
			t.Fatalf("%s：选区内应保持原亮度，得 %d", tc.name, v)
		}
		// 选区外四侧各取一点、四个屏角：压暗（200 × 0.55 = 110）
		for _, pt := range [][2]float64{
			{sel.X / 2, sel.Y + sel.H/2}, {(sel.X + sel.W + w) / 2, sel.Y + sel.H/2},
			{sel.X + sel.W/2, sel.Y / 2}, {sel.X + sel.W/2, (sel.Y + sel.H + h) / 2},
			{3, 3}, {w - 3, 3}, {3, h - 3}, {w - 3, h - 3},
		} {
			if shot.Inside(sel, pt[0], pt[1]) || pt[0] >= w || pt[1] >= h {
				continue
			}
			if v := lum(pt[0], pt[1]); v < 100 || v > 120 {
				t.Fatalf("%s：选区外 (%.0f,%.0f) 应压暗到约 110，得 %d", tc.name, pt[0], pt[1], v)
			}
		}
		if tc.fr.Radius > 0 { // 圆角外的尖角属于选区外：压暗（取点避开角上手柄与描边）；圆弧内侧属于选区：原亮度
			if v := lum(sel.X+7, sel.Y+7); v < 100 || v > 120 {
				t.Fatalf("%s：圆角外应压暗，得 %d", tc.name, v)
			}
			if v := lum(sel.X+20, sel.Y+20); v < 195 {
				t.Fatalf("%s：圆角内应保持原亮度，得 %d", tc.name, v)
			}
		}
	}
}

func grayImage(w, h int) *image.RGBA {
	img := image.NewRGBA(image.Rect(0, 0, w, h))
	for i := 0; i < len(img.Pix); i += 4 {
		img.Pix[i], img.Pix[i+1], img.Pix[i+2], img.Pix[i+3] = 200, 200, 200, 255
	}
	return img
}

// 长截图标注窗的裁剪压暗：大窗口（6K 屏全屏）里裁剪框再大也在；滚动落在半个像素上时框外没有拼接出的浅线。
func TestLongEditorCropDim(t *testing.T) {
	a, _ := testApp(t)
	open := func(pw, ph, ww, wh int) (*longEditor, *ui.Tester) {
		d := &shotDisplay{W: float64(pw), H: float64(ph), pxW: pw * 2, pxH: ph * 2, sx: 2, sy: 2}
		d.img = grayImage(pw*2, ph*2)
		d.bm = ui.NewBitmap(d.img)
		le := &longEditor{d: d, z: 1, origin: longOrigin{front: "Safari"}, cropping: true}
		tt := ui.NewTester(func(c *ui.Context) { a.longEditorView(c, le) }, ww, wh)
		tt.SetScale(2)
		tt.Frame()
		return le, tt
	}
	dimmed := func(img *image.RGBA, x, y int) bool {
		v := img.Pix[y*img.Stride+x*4]
		return v >= 107 && v <= 113
	}
	// 一列里压暗像素的个数
	column := func(img *image.RGBA, x int) (n int) {
		for y := 0; y < img.Rect.Dy(); y++ {
			if dimmed(img, x, y) {
				n++
			}
		}
		return
	}

	le, tt := open(2900, 1500, 3008, 1692) // 6K 屏全屏窗口
	le.crop = &shot.Rect{X: 200, Y: 100, W: 2500, H: 1100}
	tt.Frame()
	if n := column(tt.Image(), (54+100)*2); n < 1500 { // 图左缘 54，取裁剪框左侧 100pt 处
		t.Fatalf("大窗口里裁剪框外应压暗，这一列只有 %d 个压暗像素", n)
	}

	le, tt = open(400, 1500, 900, 600)
	le.crop = &shot.Rect{X: 100, Y: 200, W: 200, H: 150}
	for _, sy := range []float32{0, 37.3, 50.25} {
		le.scroll.Y = sy
		tt.Frame()
		img := tt.Image()
		// 裁剪框上下沿所在的行：穿过框的一列（图左缘 250 + 160pt，避开边中点的手柄）里原亮度的一段
		mid, top, bottom := (250+160)*2, 0, -1
		for y, from := 0, 0; y <= img.Rect.Dy(); y++ {
			if y < img.Rect.Dy() && img.Pix[y*img.Stride+mid*4] >= 197 && img.Pix[y*img.Stride+mid*4] <= 203 {
				continue
			}
			if y-1-from > bottom-top { // 最长的一段
				top, bottom = from, y-1
			}
			from = y + 1
		}
		if bottom-top < 290 || bottom-top > 302 {
			t.Fatalf("滚动 %v：没找到裁剪框 %d..%d", sy, top, bottom)
		}
		// 框左侧 50pt 处：上下沿延长线附近的每一行都是同一个压暗值（矩形拼出来的会在这里多一条浅线）
		for _, edge := range []int{top, bottom} {
			for y := edge - 3; y <= edge+3; y++ {
				if x := (250 + 50) * 2; !dimmed(img, x, y) {
					t.Fatalf("滚动 %v：裁剪框外第 %d 行（框沿 %d）应均匀压暗，得 %d", sy, y, edge, img.Pix[y*img.Stride+x*4])
				}
			}
		}
	}
}
