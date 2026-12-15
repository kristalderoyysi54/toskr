//go:build darwin

package macos

import (
	"image"
	"image/color"
	"image/draw"
	"os"
	"strings"
	"testing"
	"unsafe"

	"golang.org/x/image/font"
	"golang.org/x/image/font/gofont/goregular"
	"golang.org/x/image/font/opentype"
	"golang.org/x/image/math/fixed"
)

func TestPPWordCheck(t *testing.T) {
	if ppComparable("[INFO] host:80") != ppComparable("［INFO］ host:80") || ppComparable("ERR0R") == ppComparable("ERROR") {
		t.Fatal("仅允许空白或全半角差异")
	}
	for in, want := range map[string]string{"ERR0R": "ERROR", "[INF0] server": "[INFO] server", "Send AB0C: now": "Send ABOC: now", "host:8080": "", "INFO": "", "/tmp/ERR0R.log": "", "ID0": "", "0x0100": "", "TCP0/PORT": "", "AB03": "", "a0c": ""} {
		if got := ppAlternative(in); got != want {
			t.Errorf("%q -> %q want %q", in, got, want)
		}
	}
}

func TestPPRows(t *testing.T) {
	for _, dark := range []bool{true, false} {
		img := image.NewRGBA(image.Rect(0, 0, 320, 200))
		bg, fg := image.White, image.Black
		if dark {
			bg, fg = fg, bg
		}
		draw.Draw(img, img.Rect, bg, image.Point{}, draw.Src)
		if boxes, _ := ppRows(img); len(boxes) > 0 {
			t.Fatal("空屏")
		}
		draw.Draw(img, image.Rect(0, 145, 320, 200), image.Transparent, image.Point{}, draw.Src)
		for i := range 5 {
			draw.Draw(img, image.Rect(20, 10+i*26, 190, 25+i*26), fg, image.Point{}, draw.Src)
			rows, darkBG := ppRows(img)
			if i == 4 {
				if len(rows) > 0 {
					t.Fatal("密集布局应走系统识别")
				}
				break
			}
			if len(rows) != i+1 || darkBG != dark || rows[0].Min.Y != 10 || rows[i].Max.X != 190 {
				t.Fatal(rows, darkBG)
			}
		}
	}
}

func TestPPRealEngine(t *testing.T) {
	dir := os.Getenv("TOSKR_TEST_PP_MODEL")
	if dir == "" {
		t.Skip("需指定已校验的 PP-OCRv6 Small 目录")
	}
	r, err := OpenPPReader(dir)
	if err != nil {
		t.Fatal(err)
	}
	loadFusionMask()
	const w, h = 600, 176
	ctx := cgBitmapContextCreate(nil, w, h, 8, w*4, wcSRGB, 1)
	if ctx == 0 {
		t.Fatal("位图创建失败")
	}
	defer CFRelease(ctx)
	im := &image.RGBA{Pix: unsafe.Slice((*byte)(cgBitmapContextGetData(ctx)), w*h*4), Stride: w * 4, Rect: image.Rect(0, 0, w, h)}
	draw.Draw(im, im.Bounds(), image.NewUniform(color.White), image.Point{}, draw.Src)
	tt, err := opentype.Parse(goregular.TTF)
	if err != nil {
		t.Fatal(err)
	}
	face, err := opentype.NewFace(tt, &opentype.FaceOptions{Size: 36, DPI: 72, Hinting: font.HintingFull})
	if err != nil {
		t.Fatal(err)
	}
	defer face.Close()
	d := font.Drawer{Dst: im, Src: image.Black, Face: face}
	for i, s := range []string{"BUILD 2121", "HIDDEN 9898"} {
		d.Dot = fixed.P(36, 55+i*80)
		d.DrawString(s)
	}
	frame := Rect{-1100, 30, 600, 400}
	crop := Rect{-1100, 30, w / 2, h / 2}
	read := func(s *FusionOCRState, threshold float64) []OCRLine {
		src := fusionBitmapImage(ctx)
		defer CFRelease(src)
		lines, err := fusionRecognize(src, frame, crop, []Rect{{0, .10, .5, .12}}, s, FusionOCRConfig{r, threshold})
		if err != nil {
			t.Fatal(err)
		}
		return lines
	}
	var s FusionOCRState
	got := read(&s, .80)
	if !s.Paddle || len(got) != 1 || !strings.Contains(got[0].Text, "2121") || got[0].Y+got[0].H > .10 || got[0].X+got[0].W > .5 {
		t.Fatal("模型越过遮盖或行框错误", got, s.Paddle)
	}
	t.Log("PP-OCRv6", got)
	draw.Draw(im, image.Rect(0, 120, 300, 144), image.Black, image.Point{}, draw.Src)
	if len(read(&s, .80)) != 0 || !s.Unchanged || !s.Paddle {
		t.Fatal("遮挡内变化不应重读或改变来源")
	}
	s = FusionOCRState{}
	got = read(&s, 1.01)
	if s.Paddle || len(got) != 1 || !strings.Contains(got[0].Text, "2121") {
		t.Fatal("低置信度时必须回退且同样遮盖", got)
	}
	t.Log("强制低置信度回退 Vision", got)
}
