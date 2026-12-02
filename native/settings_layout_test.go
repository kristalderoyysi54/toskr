package main

import (
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"

	"github.com/toskr/native/internal/store"
)

func settingsAt(t *testing.T, a *app, jump string) *ui.Tester {
	t.Helper()
	a.openSettingsState()
	a.setJump = jump
	tt := ui.NewTester(a.settingsView, 1040, 2000)
	tt.Frame()
	return tt
}

// 快捷键页只放按键录制；划词捕获、截图、排除名单都在「捕获」页，双击触发键只留一行跳转。
func TestShortcutsPageOnlyKeys(t *testing.T) {
	a, _ := testApp(t)
	tt := settingsAt(t, a, "快捷键")
	for _, s := range []string{"开关面板", "新建笔记", "双击触发键", "面板内快捷键"} {
		if !tt.HasText(s) {
			t.Fatalf("快捷键页缺「%s」 %v", s, tt.Texts())
		}
	}
	for _, s := range []string{"捕获存入", "截图线条颜色", "截图时隐藏 Toskr", "在这些应用中不读取选区", "本机翻译"} {
		if tt.HasText(s) {
			t.Fatalf("「%s」不该留在快捷键页", s)
		}
	}
	if err := tt.Click(fmt.Sprintf(tr("%s 连按两次"), modifierLabels[a.setModifier])); err != nil {
		t.Fatal(err, tt.Texts())
	}
	tt.Frame()
	if !tt.HasText("双击修饰键") || !tt.HasText("捕获存入") {
		t.Fatalf("双击触发键应跳到「捕获 › 划词捕获」 %v", tt.Texts())
	}
}

// 「截图」子页签随区域截图开关出现，子页签与分组同源，不错位。
func TestCaptureScreenshotSubpage(t *testing.T) {
	a, _ := testApp(t)
	tt := settingsAt(t, a, "截图")
	if !tt.HasText("截图线条颜色") || !tt.HasText("本机翻译") {
		t.Fatalf("开启截图时应有「捕获 › 截图」 %v", tt.Texts())
	}
	a.patchSettings(func(x *store.Settings) { x.ScreenshotOff = true })
	if subs := captureSubs(a.store.Settings()); slices.Contains(subs, "截图") {
		t.Fatalf("关闭截图后不该有截图子页签 %v", subs)
	}
	tt = settingsAt(t, a, "剪贴板")
	if !tt.HasText("剪贴板历史") || tt.HasText("截图线条颜色") {
		t.Fatalf("关闭截图后「剪贴板」子页签应照常 %v", tt.Texts())
	}
}

// 低频分组收进底部「高级」：默认收起、点开可见；搜索不受折叠影响。
func TestSettingsAdvancedFold(t *testing.T) {
	a, _ := testApp(t)
	a.patchSettings(func(x *store.Settings) { x.ClipboardWatch = true })
	tt := settingsAt(t, a, "剪贴板")
	if !tt.HasText("高级") || tt.HasText("忽略瞬时内容") {
		t.Fatalf("「收集规则」应收在高级里 %v", tt.Texts())
	}
	if err := tt.Click("高级"); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	if !tt.HasText("忽略瞬时内容") || !tt.HasText("连续复制两次自动置顶") {
		t.Fatalf("展开高级后应可见 %v", tt.Texts())
	}

	b, _ := testApp(t)
	gen := settingsAt(t, b, "通用")
	if gen.HasText("窗口整体不透明度") || gen.HasText("减弱动态效果") || !gen.HasText("音效") {
		t.Fatalf("通用页：外观细节、提示与动效收起，音效留在主区 %v", gen.Texts())
	}
	b.setQuery = "瞬时"
	gen.Frame()
	if !gen.HasText("忽略瞬时内容") {
		t.Fatalf("高级里的行仍应能搜到 %v", gen.Texts())
	}
}

// TestSettingsLayoutShots：快捷键页、捕获三子页签、通用页（高级收起 / 展开）浅 / 深 / Platinum / 英文截图目检（TOSKR_SHOT_DIR 未设时跳过）。
func TestSettingsLayoutShots(t *testing.T) {
	dir := os.Getenv("TOSKR_SHOT_DIR")
	if dir == "" {
		t.Skip("set TOSKR_SHOT_DIR")
	}
	old := curScheme
	t.Cleanup(func() { curScheme = old; setLanguage("zh", nil) })
	for _, v := range []struct {
		name, scheme, lang string
		dark               bool
	}{{"light", "", "zh", false}, {"dark", "", "zh", true}, {"platinum", "platinum", "zh", false}, {"en", "", "en", false}} {
		curScheme = cmpOr(v.scheme, old)
		setLanguage(v.lang, nil)
		a, _ := testApp(t)
		a.patchSettings(func(x *store.Settings) { x.ColorScheme = v.scheme; x.ClipboardWatch = true })
		a.openSettingsState()
		s := ui.NewTester(a.settingsView, 1040, 1100)
		s.SetDark(v.dark)
		shot := func(jump, name string, openAdv bool) {
			a.setJump = jump
			a.setAdvOpen = nil
			s.Frame()
			if openAdv {
				_ = s.Click(tr("高级"))
				s.Frame()
			}
			s.Advance(time.Second)
			s.Frame()
			save(t, filepath.Join(dir, "set-"+name+"-"+v.name+".png"), s.Image())
		}
		shot("快捷键", "shortcuts", false)
		shot("划词捕获", "capture", false)
		shot("剪贴板", "clipboard", true)
		shot("截图", "shot", false)
		shot("通用", "general", false)
		shot("通用", "general-adv", true)
	}
}
