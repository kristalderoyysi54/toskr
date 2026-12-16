//go:build darwin

package macos

import (
	"bytes"
	"image"
	"testing"
	"unsafe"
)

// 取图直接画进 Go 的内存：同尺寸画出来与原图逐像素相同（不透明、半透明、全透明），去预乘就地完成；缩小也能画。
func TestDrawIntoGoMemory(t *testing.T) {
	loadWinCapture()
	loadFusionMask()
	const w, h = 4, 2
	ctx := cgBitmapContextCreate(nil, w, h, 8, 0, wcSRGB, 1)
	if ctx == 0 {
		t.Fatal("无法创建测试位图")
	}
	defer CFRelease(ctx)
	stride := int(cgBitmapContextGetBytesPerRow(ctx))
	src := unsafe.Slice((*byte)(cgBitmapContextGetData(ctx)), stride*h)
	want := []byte{ // 预乘 R G B A
		255, 0, 0, 255, 0, 128, 0, 128, 64, 64, 64, 128, 0, 0, 0, 0,
		10, 20, 30, 255, 100, 50, 0, 200, 1, 1, 1, 2, 255, 255, 255, 255,
	}
	for y := range h {
		copy(src[y*stride:], want[y*w*4:(y+1)*w*4])
	}
	img := fusionBitmapImage(ctx)
	if img == 0 {
		t.Fatal("无法生成测试图")
	}
	defer CFRelease(img)
	dst := image.NewRGBA(image.Rect(0, 0, w, h))
	if !drawInto(img, dst) || !bytes.Equal(dst.Pix, want) {
		t.Fatalf("同尺寸应逐像素相同：%v", dst.Pix)
	}
	unpremultiply(dst.Pix)
	if got := dst.Pix[4:8]; !bytes.Equal(got, []byte{0, 255, 0, 128}) {
		t.Fatalf("半透明绿去预乘 %v", got)
	}
	if got := dst.Pix[12:16]; !bytes.Equal(got, []byte{0, 0, 0, 0}) {
		t.Fatalf("全透明应保持 %v", got)
	}
	half := image.NewRGBA(image.Rect(0, 0, 2, 1))
	if !drawInto(img, half) || half.Pix[3] == 0 {
		t.Fatalf("缩小画出 %v", half.Pix)
	}
	if drawInto(img, &image.RGBA{}) {
		t.Fatal("空图应失败")
	}
}
