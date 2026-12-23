package main

import (
	"image"
	"testing"

	"github.com/toskr/native/internal/macos"
)

// 长图识别时面板标题写第几段；盾牌一行都没读到时说清没检查。
func TestLongOCRProgressAndEmptyScan(t *testing.T) {
	a, le, tt := longTest(t, nil)
	orig := ocrImageCodes
	t.Cleanup(func() { ocrImageCodes = orig })
	ocrImageCodes = func(_ *image.RGBA, _ bool, step func(int, int)) ([]macos.OCRLine, []string, error) {
		if step != nil {
			step(3, 12)
			tt.Frame()
			if !tt.HasText("识别中 3 / 12") {
				t.Errorf("标题没有进度 %v", tt.Texts())
			}
			shotLD(t, a, tt, "long-ocr-step")
		}
		return nil, nil, nil
	}
	a.longToggleOCR(le)
	tt.Frame()
	if le.d.ed.ocr.err != "未识别到文字" {
		t.Fatalf("%+v", le.d.ed.ocr)
	}
	a.redactScan(le.d, le.cropRect(), nil)
	if a.hudKind != "warn" || a.hudText != "没有读到文字，无法检查，请用马赛克手动框选" {
		t.Fatalf("%s %q", a.hudKind, a.hudText)
	}
}
