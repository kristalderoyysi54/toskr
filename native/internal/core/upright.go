package core

import (
	"bytes"
	"encoding/binary"
	"image"
	"image/draw"
)

// 手机竖着拍的照片存的是横的一张，另在 EXIF 里记一个方向，由看图的程序转正。
// Go 解码时不管这个方向，重新存成 PNG 又把它丢了，照片就一直横着。

// jpegOrientation：JPEG 里记的方向，1–8；1 是正的，没记、读不出或不是 JPEG 也算 1。
func jpegOrientation(b []byte) int {
	if !bytes.HasPrefix(b, []byte{0xff, 0xd8}) {
		return 1
	}
	for b = b[2:]; len(b) >= 4 && b[0] == 0xff; {
		if b[1] == 0xff { // 段之间的填充
			b = b[1:]
			continue
		}
		end := 2 + int(binary.BigEndian.Uint16(b[2:]))
		if b[1] == 0xda || end < 4 || end > len(b) { // 0xda 之后是图像数据
			break
		}
		if seg, ok := bytes.CutPrefix(b[4:end], []byte("Exif\x00\x00")); ok && b[1] == 0xe1 {
			return exifOrientation(seg)
		}
		b = b[end:]
	}
	return 1
}

// exifOrientation：EXIF 第一张表里的 0x0112 字段。
func exifOrientation(t []byte) int {
	if len(t) < 8 {
		return 1
	}
	var bo binary.ByteOrder = binary.BigEndian
	if t[0] == 'I' {
		bo = binary.LittleEndian
	}
	at := int(bo.Uint32(t[4:]))
	if at < 8 || at+2 > len(t) {
		return 1
	}
	for n, e := int(bo.Uint16(t[at:])), at+2; n > 0 && e+12 <= len(t); n, e = n-1, e+12 {
		if bo.Uint16(t[e:]) == 0x0112 {
			if o := int(bo.Uint16(t[e+8:])); o >= 1 && o <= 8 {
				return o
			}
			break
		}
	}
	return 1
}

// upright：按方向把图转正。5–8 是横竖对调的，宽高跟着换。
func upright(img image.Image, orient int) image.Image {
	if orient < 2 || orient > 8 {
		return img
	}
	b := img.Bounds()
	w, h := b.Dx(), b.Dy()
	src := image.NewRGBA(image.Rect(0, 0, w, h))
	draw.Draw(src, src.Rect, img, b.Min, draw.Src)
	right, down := 4, src.Stride
	lastX, lastY := right*(w-1), down*(h-1)
	// 画面左上角在原图的哪个字节，往右、往下走一步各跨多少字节
	step := [...][3]int{
		2: {lastX, -right, down}, 3: {lastX + lastY, -right, -down}, 4: {lastY, right, -down},
		5: {0, down, right}, 6: {lastY, -down, right}, 7: {lastX + lastY, -down, -right}, 8: {lastX, down, -right},
	}[orient]
	if orient >= 5 {
		w, h = h, w
	}
	dst := image.NewRGBA(image.Rect(0, 0, w, h))
	for y := range h {
		from, row := step[0]+y*step[2], dst.Pix[y*dst.Stride:]
		for x := range w {
			copy(row[4*x:4*x+4], src.Pix[from+x*step[1]:])
		}
	}
	return dst
}
