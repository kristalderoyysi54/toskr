//go:build darwin

package macos

import (
	"image"
	"image/draw"
	"math"
	"strings"
	"testing"
	"unsafe"

	"golang.org/x/image/font"
	"golang.org/x/image/font/gofont/goregular"
	"golang.org/x/image/font/opentype"
	"golang.org/x/image/math/fixed"
)

func TestFusionOCRWindowAndCrop(t *testing.T) {
	frame := Rect{-1000, 80, 800, 500}
	w := StackWin{ID: 8, PID: 7, Frame: frame}
	if !fusionOCRFront([]StackWin{{ID: 5, PID: 7, Layer: 3}, w}, 7, 8, frame) {
		t.Fatal("浮层不能取代普通窗口")
	}
	if !fusionOCRFront([]StackWin{{ID: 9, PID: 7, Frame: Rect{frame.X + 6, frame.Y + 6, 66, 20}}, w}, 7, 8, frame) {
		t.Error("窗口正被单独录着，系统压上的小控件不算另一扇窗口")
	}
	if fusionOCRFront([]StackWin{{ID: 9, PID: 7, Frame: frame}, w}, 7, 8, frame) ||
		fusionOCRFront([]StackWin{w}, 6, 8, frame) || fusionOCRFront([]StackWin{w}, 7, 8, Rect{}) {
		t.Fatal("同应用切窗、窗口号复用或位置变化须丢弃结果")
	}
	if crop := fusionCrop(frame, Rect{.2005, .101, .5, .6}); crop != (Rect{-839, 131, 399, 299}) {
		t.Fatal("跨屏非整数框须向内截取", crop)
	}
	for _, bad := range []Rect{{}, {-.1, 0, .2, .2}, {.9, 0, .2, .3}, {0, 0, .5, math.NaN()}} {
		if crop := fusionCrop(frame, bad); crop != (Rect{}) {
			t.Fatal("无效区域不得触发截图", crop)
		}
	}
}

func TestFusionOCRMemoryMask(t *testing.T) {
	// 负坐标屏上的窗口，画面按 2 倍像素采集。全程不调用系统截屏。
	frame := Rect{-1100, 30, 1000, 500}
	limit := Rect{.2, .25, .3, .25}
	crop := fusionCrop(frame, limit)
	w, h := int(crop.W*2), int(crop.H*2)
	loadFusionMask()
	ctx := cgBitmapContextCreate(nil, uintptr(w), uintptr(h), 8, 0, wcSRGB, 1)
	if ctx == 0 {
		t.Fatal("无法创建测试位图")
	}
	defer CFRelease(ctx)
	stride := int(cgBitmapContextGetBytesPerRow(ctx))
	img := &image.RGBA{Pix: unsafe.Slice((*byte)(cgBitmapContextGetData(ctx)), stride*h), Stride: stride, Rect: image.Rect(0, 0, w, h)}
	clear(img.Pix)
	blank := fusionBitmapImage(ctx)
	if blank == 0 {
		t.Fatal("无法生成透明测试图")
	}
	_, err := fusionRecognize(blank, frame, crop, nil, &FusionOCRState{}, FusionOCRConfig{})
	CFRelease(blank)
	if err != errFusionCapture {
		t.Fatal("全透明帧应中断读取", err)
	}
	draw.Draw(img, img.Bounds(), image.White, image.Point{}, draw.Src)
	tt, err := opentype.Parse(goregular.TTF)
	if err != nil {
		t.Fatal(err)
	}
	face, err := opentype.NewFace(tt, &opentype.FaceOptions{Size: 36, DPI: 72, Hinting: font.HintingFull})
	if err != nil {
		t.Fatal(err)
	}
	defer face.Close()
	d := font.Drawer{Dst: img, Src: image.Black, Face: face}
	for i, s := range []string{"BUILD 2121", "IGNORE 7575", "HIDDEN 9898"} {
		d.Dot = fixed.P(36, 55+i*80)
		d.DrawString(s)
	}
	src := fusionBitmapImage(ctx)
	if src == 0 {
		t.Fatal("无法生成测试图")
	}
	defer CFRelease(src)
	base, err := fusionRecognize(src, frame, crop, nil, &FusionOCRState{}, FusionOCRConfig{})
	if err != nil || len(base) != 3 {
		t.Fatalf("识别基线 %v %v", base, err)
	}
	exclude := []Rect{{.2, .33, .3, .08}, {.2, .41, .3, .09}}
	maskedCtx := fusionMaskedBitmap(src, limit, exclude, &FusionOCRState{})
	if maskedCtx == 0 {
		t.Fatal("创建遮盖位图失败")
	}
	masked := fusionBitmapImage(maskedCtx)
	CFRelease(maskedCtx)
	if masked == 0 {
		t.Fatal("无法遮盖排除区")
	}
	raw, err := ocrLines("", masked, 1, 1, false)
	CFRelease(masked)
	if err != nil || len(raw) != 1 || !strings.Contains(raw[0].Text, "2121") {
		t.Fatalf("Vision 在文字过滤前就不应看到排除内容 %v %v", raw, err)
	}
	var state FusionOCRState
	lines, err := fusionRecognize(src, frame, crop, exclude, &state, FusionOCRConfig{})
	if err != nil || len(lines) != 1 || !strings.Contains(lines[0].Text, "2121") {
		t.Fatalf("排除两块区域后 %v %v", lines, err)
	}
	line := lines[0]
	t.Logf("遮盖前 %v，遮盖后 %v", base, lines)
	if line.X < .2 || line.X > .24 || line.Y < .25 || line.Y > .29 || line.H <= 0 || line.Y+line.H > .33 || line.W <= 0 || line.X+line.W > .5 {
		t.Fatal("识别框须相对原窗口归一化", line)
	}
	if state.Unchanged || state.Digest == ([32]byte{}) {
		t.Fatal("首屏未正确识别")
	}
	baseHash := state.Digest
	check := func(name string, skip bool) {
		t.Helper()
		current := fusionBitmapImage(ctx)
		defer CFRelease(current)
		got, err := fusionRecognize(current, frame, crop, exclude, &state, FusionOCRConfig{})
		if err != nil || state.Unchanged != skip || (len(got) == 0) != skip {
			t.Fatalf("%s 跳过=%t 结果=%v 错误=%v", name, state.Unchanged, got, err)
		}
		t.Logf("%s 跳过 Vision=%t", name, state.Unchanged)
	}
	check("静止", true)
	draw.Draw(img, image.Rect(18, 120, 220, 144), image.Black, image.Point{}, draw.Src)
	check("排除区有变化", true)
	if state.Digest != baseHash {
		t.Fatal("遮挡前的像素进入摘要")
	}
	draw.Draw(img, image.Rect(540, 15, 555, 30), image.Black, image.Point{}, draw.Src)
	check("监听范围有变化", false)
	check("变化后静止", true)
	if lines, err = fusionRecognize(src, frame, crop, []Rect{{}}, &state, FusionOCRConfig{}); err == nil || len(lines) != 0 {
		t.Fatal("无效遮罩不得改为识别整图")
	}
}
