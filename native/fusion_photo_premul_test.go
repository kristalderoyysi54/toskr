package main

import (
	"bytes"
	"image"
	"image/draw"
	"testing"
)

// 换窗截图就地换成预乘：与 ui.NewBitmap 自己换算（draw.Draw）逐像素相同，且不另开一块内存。
func TestFusePremulMatchesDraw(t *testing.T) {
	src := image.NewNRGBA(image.Rect(0, 0, 256, 256))
	for a := range 256 {
		for v := range 256 {
			i := (a*256 + v) * 4
			src.Pix[i], src.Pix[i+1], src.Pix[i+2], src.Pix[i+3] = uint8(v), uint8(255-v), uint8(v/2), uint8(a)
		}
	}
	want := image.NewRGBA(src.Rect)
	draw.Draw(want, want.Rect, src, image.Point{}, draw.Src)
	pix := &src.Pix[0]
	got := fusePremul(src)
	if !bytes.Equal(got.Pix, want.Pix) {
		t.Fatal("预乘结果与 draw.Draw 不同")
	}
	if &got.Pix[0] != pix {
		t.Fatal("应就地换算，不另开内存")
	}
	if fusePremul(nil) != nil {
		t.Fatal("没取到图应给 nil")
	}
}
