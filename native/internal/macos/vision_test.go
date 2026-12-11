//go:build darwin

package macos

import (
	"bytes"
	"image"
	"image/color"
	"image/png"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"golang.org/x/image/draw"
	"golang.org/x/image/font"
	"golang.org/x/image/font/gofont/goregular"
	"golang.org/x/image/font/opentype"
	"golang.org/x/image/math/fixed"
)

// 测试图用矢量字体、抗锯齿渲染，像屏幕上的真实文字。原来用 7×13 点阵字体最近邻放大 6 倍，
// macOS 27.2.1 起系统把这张图里的「OCR」读成「DCR」（放大 4 / 8 倍、双线性放大都读得对）：
// 测的是识别通路，不该押在系统模型对极端点阵图的判读上。
func TestOCRReadsRenderedText(t *testing.T) {
	tt, err := opentype.Parse(goregular.TTF)
	if err != nil {
		t.Fatal(err)
	}
	face, err := opentype.NewFace(tt, &opentype.FaceOptions{Size: 32, DPI: 72, Hinting: font.HintingFull})
	if err != nil {
		t.Fatal(err)
	}
	img := image.NewRGBA(image.Rect(0, 0, 400, 64))
	draw.Draw(img, img.Bounds(), image.White, image.Point{}, draw.Src)
	d := font.Drawer{Dst: img, Src: image.NewUniform(color.Black), Face: face, Dot: fixed.P(16, 44)}
	d.DrawString("TOSKR OCR 2026")
	path := filepath.Join(t.TempDir(), "ocr.png")
	f, _ := os.Create(path)
	_ = png.Encode(f, img)
	f.Close()
	got, err := OCR(path, []string{"en-US"})
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(strings.ToUpper(strings.NewReplacer(" ", "", "\n", "").Replace(got)), "TOSKROCR2026") {
		t.Fatalf("识别结果 %q", got)
	}
}

// 截图光标：替换 +[NSCursor crosshairCursor]，开关切换即时生效，关掉后回到系统光标。
func TestCrossCursorSwap(t *testing.T) {
	sys, _ := CrosshairCursor()
	img := image.NewRGBA(image.Rect(0, 0, 50, 50))
	img.Pix[0] = 255
	var buf bytes.Buffer
	_ = png.Encode(&buf, img)
	if !InstallCrossCursor(buf.Bytes(), 25, 12) {
		t.Fatal("安装失败")
	}
	SetCrossCursor(true)
	cur, custom := CrosshairCursor()
	if cur != custom || custom == 0 {
		t.Fatalf("开：%x 应为自定义 %x", cur, custom)
	}
	SetCrossCursor(false)
	if cur, _ = CrosshairCursor(); cur != sys {
		t.Fatalf("关：%x 应回到系统 %x", cur, sys)
	}
}

// 二维码识别：TOSKR_QR_PNG 指向一张二维码图时核对内容（没有现成的二维码生成器，默认跳过）；空白图返回空、不报错。
func TestDetectBarcodes(t *testing.T) {
	blank := image.NewRGBA(image.Rect(0, 0, 200, 200))
	draw.Draw(blank, blank.Bounds(), image.White, image.Point{}, draw.Src)
	path := filepath.Join(t.TempDir(), "blank.png")
	f, _ := os.Create(path)
	_ = png.Encode(f, blank)
	f.Close()
	if got, err := DetectBarcodes(path); err != nil || len(got) != 0 {
		t.Fatalf("空白图 %v %v", got, err)
	}
	qr := os.Getenv("TOSKR_QR_PNG")
	if qr == "" {
		return
	}
	got, err := DetectBarcodes(qr)
	if err != nil || len(got) != 1 || got[0] != os.Getenv("TOSKR_QR_TEXT") {
		t.Fatalf("%v %v", got, err)
	}
}
