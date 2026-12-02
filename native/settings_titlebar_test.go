package main

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/egoist/mygo/ui"
)

// 设置窗不用系统标题栏：侧栏与内容区直通窗顶，顶栏与下方同底色；
// 导航、页内容都在 40pt 顶栏之下，不被红绿灯压住。
func TestSettingsTitleBarMatchesContent(t *testing.T) {
	a, _ := testApp(t)
	for _, dark := range []bool{false, true} {
		a.openSettingsState()
		a.setJump = "窗口与外观"
		tt := ui.NewTester(a.settingsView, 1040, 720)
		tt.SetDark(dark)
		tt.Frame()
		tt.Frame()
		for _, s := range []string{"快捷键", "通用"} {
			r, ok := tt.Find(s)
			if !ok {
				t.Fatalf("缺「%s」 %v", s, tt.Texts())
			}
			if r.Y < setTitleBarH {
				t.Fatalf("「%s」y=%v 压进了顶栏（%d）", s, r.Y, setTitleBarH)
			}
		}
		img := tt.Image()
		sc := img.Bounds().Dx() / 1040
		at := func(x, y int) any { return img.At(x*sc, y*sc) }
		if top, below := at(1000, 10), at(1000, 300); top != below {
			t.Fatalf("内容区顶栏 %v ≠ 下方 %v（dark=%v）", top, below, dark)
		}
		if top, below := at(170, 10), at(170, 700); top != below {
			t.Fatalf("侧栏顶栏 %v ≠ 下方 %v（dark=%v）", top, below, dark)
		}
		if dir := os.Getenv("TOSKR_SHOT_DIR"); dir != "" {
			save(t, filepath.Join(dir, "settings-titlebar-"+map[bool]string{false: "light", true: "dark"}[dark]+".png"), img)
		}
	}
}
