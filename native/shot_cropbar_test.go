package main

import (
	"math"
	"os"
	"path/filepath"
	"testing"

	"github.com/egoist/mygo/ui"

	"github.com/toskr/native/internal/shot"
)

// 裁剪辅助：比例分段收框、锁比例拖角、方向键微调、平移吸中线（用户 2026-12-03 选做 2 / 3 / 4）。
func TestLongEditorCropRatioNudgeSnap(t *testing.T) {
	a, le, tt := longTest(t, nil) // 图片 400 × 1500 pt
	_ = tt.Click("裁剪")
	tt.Frame()
	if !tt.HasText("16:9") || !tt.HasText("拖动框内移动 · 方向键微调，⇧ 每次 10") {
		t.Fatalf("裁剪时出比例行 %v", tt.Texts())
	}
	if dir := os.Getenv("TOSKR_SHOT_DIR"); dir != "" {
		defer func() {
			for _, dark := range []bool{false, true} {
				tt.SetDark(dark)
				tt.Frame()
				save(t, filepath.Join(dir, "crop-ratio-"+map[bool]string{false: "light", true: "dark"}[dark]+".png"), tt.Image())
			}
		}()
	}

	if err := tt.Click("裁剪比例 1:1"); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	if le.crop == nil || *le.crop != (shot.Rect{Y: 550, W: 400, H: 400}) {
		t.Fatalf("没裁过时以整张图为界、居中取 1:1 %+v", le.crop)
	}

	press(a, le, ui.InputPointerDown, 400, 950) // 右下角手柄
	press(a, le, ui.InputPointerMove, 300, 850)
	press(a, le, ui.InputPointerUp, 300, 850)
	if c := *le.crop; c.W != c.H || c.W != 300 {
		t.Fatalf("锁比例拖角仍是正方形 %+v", c)
	}

	_ = tt.Click("裁剪比例 自由")
	tt.Frame()
	tt.Key(0, ui.KeyRight)
	tt.Frame()
	tt.Key(ui.Shift, ui.KeyDown)
	tt.Frame()
	if c := *le.crop; c.X != 1 || c.Y != 560 || c.W != 300 {
		t.Fatalf("方向键 1pt、⇧ 10pt %+v", c)
	}

	// 平移到中心离竖中线 4pt：吸到中线，并在拖动中给出参考线
	press(a, le, ui.InputPointerDown, 100, 700)
	press(a, le, ui.InputPointerMove, 145, 700) // 框中心 151 + 45 = 196 → 200
	if c := *le.crop; math.Abs(c.X+c.W/2-200) > 1e-9 || len(le.cropGuides.X) != 1 {
		t.Fatalf("吸竖中线 %+v %+v", c, le.cropGuides)
	}
	press(a, le, ui.InputPointerUp, 145, 700)
	if len(le.cropGuides.X) != 0 {
		t.Fatal("松手收参考线")
	}
}
