package main

import (
	"image"
	"testing"

	"github.com/egoist/mygo/ui"

	"github.com/toskr/native/internal/core"
	"github.com/toskr/native/internal/macos"
	"github.com/toskr/native/internal/shot"
)

// evenRunes：给测试用的识别行补上每个字的位置（等宽）。
func evenRunes(l macos.OCRLine) macos.OCRLine {
	rs := []rune(l.Text)
	w := l.W / float64(len(rs))
	for i := range rs {
		l.Runes = append(l.Runes, [2]float64{l.X + float64(i)*w, l.X + float64(i+1)*w})
	}
	return l
}

// OCR 行里命中的敏感片段按字的真实位置盖；系统没给位置（一个字也算）就盖整行。
func TestSensitiveBoxes(t *testing.T) {
	text := "KEY=" + testAPIKey() + " 结束"
	l := macos.OCRLine{Text: text, X: 10, Y: 100, W: 380, H: 20}
	for i := range []rune(text) { // 「KEY=」每字宽 20，其余每字宽 8：按字数比例算会偏右
		x := float64(10 + min(i, 4)*20 + max(i-4, 0)*8)
		l.Runes = append(l.Runes, [2]float64{x, x + 8})
	}
	end := 90 + len(testAPIKey())*8
	found := sensitiveBoxes([]macos.OCRLine{l}, 400, 200, core.Rules{})
	if len(found) != 1 || found[0].box.X != 86 || found[0].box.X+found[0].box.W != end+4 {
		t.Fatalf("候选框 %+v，应从 86 到 %d", found, end+4)
	}
	l.Runes[10] = [2]float64{}
	for _, l := range []macos.OCRLine{l, {Text: text, X: 10, Y: 100, W: 380, H: 20}} {
		found = sensitiveBoxes([]macos.OCRLine{l}, 400, 200, core.Rules{})
		if len(found) != 1 || found[0].box.X > 10 || found[0].box.X+found[0].box.W < 390 {
			t.Fatalf("缺位置时盖整行：%+v", found)
		}
	}
}

// 取色遮法：框外一圈的平均色；遮法以 fill: 区分，其余（旧图形带的标注色）都是马赛克。
func TestRedactPickColor(t *testing.T) {
	img := image.NewRGBA(image.Rect(0, 0, 100, 100))
	for i := 0; i < len(img.Pix); i += 4 {
		img.Pix[i], img.Pix[i+1], img.Pix[i+2], img.Pix[i+3] = 200, 100, 50, 255
	}
	for y := 40; y < 60; y++ { // 框内是别的颜色：不该被平均进去
		for x := 40; x < 60; x++ {
			o := y*img.Stride + x*4
			img.Pix[o], img.Pix[o+1], img.Pix[o+2] = 0, 0, 0
		}
	}
	d := &shotDisplay{W: 50, H: 50, pxW: 100, pxH: 100, sx: 2, sy: 2, img: img, bm: ui.NewBitmap(img)}
	col, ok := redactFillColor(d, &shot.Shape{Kind: shot.Mosaic, X1: 20, Y1: 20, X2: 30, Y2: 30, Color: redactPick})
	if !ok || col != ui.RGB(200, 100, 50) {
		t.Fatalf("取色：%v %v", col, ok)
	}
	if _, ok := redactFillColor(d, &shot.Shape{Kind: shot.Mosaic, Color: "#FF3B30"}); ok || redactFillOf("#FF3B30") != redactMosaic {
		t.Fatal("旧图形带标注色：按马赛克")
	}
}

// 截图工具条「识别敏感文字并打码」：只识别选区，命中处按当前遮法盖上（坐标换回屏幕 pt）。
func TestShotRedactScan(t *testing.T) {
	a, d, tt := wideShotTest(t, 300, 200, 900, 400)
	orig := ocrImageCodes
	t.Cleanup(func() { ocrImageCodes = orig })
	var cropW int
	ocrImageCodes = func(img *image.RGBA, _ bool, _ func(int, int)) ([]macos.OCRLine, []string, error) {
		cropW = img.Rect.Dx()
		return []macos.OCRLine{{Text: "KEY=" + testAPIKey(), X: 20, Y: 40, W: 500, H: 30}}, nil, nil
	}
	a.redactFill = redactWhite
	if err := tt.Click("识别敏感文字并打码"); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	sh := d.ed.hist.Shapes
	if cropW != 1200 || len(sh) != 1 || sh[0].Color != redactWhite || sh[0].X1 < 300 || sh[0].Y1 < 200 || sh[0].X2 > 900 {
		t.Fatalf("选区内识别、按当前遮法打码：crop=%d %+v", cropW, sh)
	}
}
