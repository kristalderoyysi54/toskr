package main

import (
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/toskr/native/internal/macos"
)

// 目标条左段：有目标时点了展开 / 收起发送详情，末尾的提示图标跟着换；展开区最后一行打开最近发送记录。
// 没识别到目标时同一段写「选择应用」，点了列出运行中的应用；右侧不再另放刷新钮。目标已失效时点了重新识别。
func TestTargetLens(t *testing.T) {
	base := curScheme
	t.Cleanup(func() { curScheme = base })
	for _, theme := range []string{"default", "platinum"} {
		t.Run(theme, func(t *testing.T) {
			curScheme = base
			a, tt := testApp(t, "早上好")
			a.target = macos.FrontApp{PID: 42, Name: "Cursor"}
			if theme == "platinum" {
				a.setStyleTheme("platinum")
			}
			tt.SetSize(360, 720)
			settled(tt, false)
			mustClick(t, tt, "展开发送详情")
			settled(tt, false)
			if !a.lensOpen || !tt.HasText("最近发送记录") {
				t.Fatalf("展开后应有最近发送记录：%v", tt.Texts())
			}
			if _, ok := tt.Find("收起发送详情"); !ok {
				t.Fatal("展开后左段的说明应换成收起")
			}
			a.pasteFocus = pasteFocusCheck{target: a.pasteFocusTarget(), state: macos.PasteUnfocused, at: time.Now()}
			settled(tt, false)
			if !tt.HasText("点一下要粘贴的输入框，再发送") {
				t.Fatalf("展开区要说该做什么 %v", tt.Texts())
			}
			if dir := os.Getenv("TOSKR_SHOT_DIR"); dir != "" {
				for _, dark := range []bool{false, true} {
					settled(tt, dark)
					save(t, filepath.Join(dir, "target-lens-"+theme+"-"+map[bool]string{false: "light", true: "dark"}[dark]+".png"), tt.Image())
				}
				settled(tt, false)
			}
			mustClick(t, tt, "最近发送记录")
			if !a.drawerOpen {
				t.Fatal("点最近发送记录应打开发送记录")
			}
			a.drawerOpen = false

			a.target = macos.FrontApp{}
			settled(tt, false)
			if _, ok := tt.Find("展开发送详情"); ok {
				t.Fatal("没识别到目标时左段不再是展开")
			}
			if dir := os.Getenv("TOSKR_SHOT_DIR"); dir != "" {
				for _, dark := range []bool{false, true} {
					settled(tt, dark)
					save(t, filepath.Join(dir, "target-lens-lost-"+theme+"-"+map[bool]string{false: "light", true: "dark"}[dark]+".png"), tt.Image())
				}
				settled(tt, false)
			}
			lens, _ := tt.Find("选择要发送到的应用")
			fuse, _ := tt.Find("融合")
			if lens.W < 60 || lens.X+lens.W > fuse.X {
				t.Fatalf("选择应用应是左侧整段，不是右侧小钮：%+v 融合 %+v", lens, fuse)
			}
			runningTargets = func() []macos.AppInfo {
				return []macos.AppInfo{{PID: 50, BundleID: "com.openai.chat", Name: "ChatGPT", StartedMs: 1}, {PID: 51, BundleID: "com.apple.Notes", Name: "备忘录", StartedMs: 1}}
			}
			t.Cleanup(func() { runningTargets = macos.RegularApps })
			mustClick(t, tt, "选择要发送到的应用")
			settled(tt, false)
			if !a.pickOpen || !tt.HasText("发送到哪个应用") || !tt.HasText("ChatGPT") {
				t.Fatalf("应列出运行中的应用 %v", tt.Texts())
			}
			shotLD(t, a, tt, "target-pick-"+theme)
			settled(tt, false)
			mustClick(t, tt, "备忘录")
			settled(tt, false)
			if a.target.PID != 51 || a.pickOpen || !tt.HasText("手动") {
				t.Fatalf("%+v %v", a.target, tt.Texts())
			}
			a.target, a.pickOpen = macos.FrontApp{}, false
			settled(tt, false)
			mustClick(t, tt, "选择要发送到的应用")
			settled(tt, false)
			mustClick(t, tt, "重新识别发送目标")
			if a.target.PID != 42 || a.lensOpen || a.pickOpen {
				t.Fatalf("点了应采信前台应用：%+v open=%v", a.target, a.lensOpen)
			}
		})
	}
}
