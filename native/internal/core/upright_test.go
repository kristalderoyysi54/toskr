package core

import (
	"bytes"
	"encoding/binary"
	"image"
	"image/color"
	"image/jpeg"
	"image/png"
	"testing"
)

// exifJPEG：左红右蓝的 w×h JPEG，带上拍摄方向（0 = 不写 EXIF）。
func exifJPEG(t *testing.T, w, h, orient int, bo binary.ByteOrder) []byte {
	t.Helper()
	img := image.NewRGBA(image.Rect(0, 0, w, h))
	for y := range h {
		for x := range w {
			c := color.RGBA{R: 220, A: 255}
			if x >= w/2 {
				c = color.RGBA{B: 220, A: 255}
			}
			img.Set(x, y, c)
		}
	}
	var b bytes.Buffer
	if err := jpeg.Encode(&b, img, &jpeg.Options{Quality: 95}); err != nil {
		t.Fatal(err)
	}
	if orient == 0 {
		return b.Bytes()
	}
	tiff := []byte("MM")
	if bo == binary.LittleEndian {
		tiff = []byte("II")
	}
	put16 := func(v int) { b := make([]byte, 2); bo.PutUint16(b, uint16(v)); tiff = append(tiff, b...) }
	put32 := func(v int) { b := make([]byte, 4); bo.PutUint32(b, uint32(v)); tiff = append(tiff, b...) }
	put16(42)
	put32(8)
	put16(2)
	for _, e := range [][2]int{{0x0100, w}, {0x0112, orient}} { // 方向前面还有别的字段
		put16(e[0])
		put16(3)
		put32(1)
		put16(e[1])
		put16(0)
	}
	put32(0)
	seg := append([]byte("Exif\x00\x00"), tiff...)
	out := append([]byte{0xff, 0xd8, 0xff, 0xe1}, binary.BigEndian.AppendUint16(nil, uint16(len(seg)+2))...)
	return append(append(out, seg...), b.Bytes()[2:]...)
}

// 从网页连文字一起复制的竖拍照片：手机存的是横的一张加一个方向，存成 PNG 时要转正，尺寸也跟着换。
func TestToPNGUpright(t *testing.T) {
	red := func(c color.Color) bool { r, _, b, _ := c.RGBA(); return r > b }
	for _, tc := range []struct {
		orient     int
		bo         binary.ByteOrder
		w, h       int
		topLeftRed bool
	}{
		{0, binary.BigEndian, 80, 40, true}, {1, binary.BigEndian, 80, 40, true}, {3, binary.LittleEndian, 80, 40, false},
		{6, binary.BigEndian, 40, 80, true}, {8, binary.LittleEndian, 40, 80, false}, {9, binary.BigEndian, 80, 40, true},
	} {
		out, w, h, err := toPNG(exifJPEG(t, 80, 40, tc.orient, tc.bo))
		if err != nil || w != tc.w || h != tc.h {
			t.Fatalf("方向 %d：%d×%d（%v），应为 %d×%d", tc.orient, w, h, err, tc.w, tc.h)
		}
		img, err := png.Decode(bytes.NewReader(out))
		if err != nil || img.Bounds().Dx() != w || img.Bounds().Dy() != h {
			t.Fatalf("方向 %d：存下的图 %v 和报的尺寸不一致（%v）", tc.orient, img.Bounds(), err)
		}
		if red(img.At(4, 4)) != tc.topLeftRed || red(img.At(w-5, h-5)) == tc.topLeftRed {
			t.Fatalf("方向 %d：转错了", tc.orient)
		}
	}
}

// 八种方向按 EXIF 的定义逐个核对：第 0 行、第 0 列在画面的哪一边。
func TestUprightOrientations(t *testing.T) {
	src := image.NewRGBA(image.Rect(0, 0, 3, 2))
	first, last := color.RGBA{R: 255, A: 255}, color.RGBA{G: 255, A: 255}
	src.Set(0, 0, first)
	src.Set(2, 0, last) // 第 0 行的另一头
	for o, want := range map[int][2]image.Point{
		2: {{X: 2, Y: 0}, {X: 0, Y: 0}}, 3: {{X: 2, Y: 1}, {X: 0, Y: 1}}, 4: {{X: 0, Y: 1}, {X: 2, Y: 1}},
		5: {{X: 0, Y: 0}, {X: 0, Y: 2}}, 6: {{X: 1, Y: 0}, {X: 1, Y: 2}}, 7: {{X: 1, Y: 2}, {X: 1, Y: 0}}, 8: {{X: 0, Y: 2}, {X: 0, Y: 0}},
	} {
		got := upright(src, o)
		if size := got.Bounds().Size(); (o >= 5) != (size == image.Pt(2, 3)) {
			t.Fatalf("方向 %d 的尺寸 %v", o, size)
		}
		if got.At(want[0].X, want[0].Y) != first || got.At(want[1].X, want[1].Y) != last {
			t.Fatalf("方向 %d：%v", o, got)
		}
	}
	if upright(src, 1) != image.Image(src) {
		t.Fatal("本来就是正的不动")
	}
}

// 残缺的 EXIF 当没有，不崩。
func TestJPEGOrientationBroken(t *testing.T) {
	good := exifJPEG(t, 16, 8, 6, binary.BigEndian)
	if jpegOrientation(good) != 6 {
		t.Fatal("应读出 6")
	}
	for i := range 60 {
		if o := jpegOrientation(good[:i]); o != 1 && o != 6 {
			t.Fatalf("截到 %d 字节：%d", i, o)
		}
	}
	for i := range 60 {
		b := bytes.Clone(good)
		b[i] = 0xff
		_ = jpegOrientation(b)
	}
	if jpegOrientation([]byte("\x89PNG\r\n")) != 1 || jpegOrientation(nil) != 1 {
		t.Fatal("不是 JPEG 当正的")
	}
}
