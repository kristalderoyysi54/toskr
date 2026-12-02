package main

import (
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/egoist/mygo"
	"github.com/egoist/mygo/ui"

	"github.com/toskr/native/internal/store"
)

func TestZoomLevelsAndPanelWidth(t *testing.T) {
	for _, c := range []struct {
		pct  int
		want float32
	}{{0, 1}, {90, 0.9}, {125, 1.25}, {77, 1}} {
		if got := (store.Settings{UIZoom: c.pct}).Zoom(); got != c.want {
			t.Fatalf("UIZoom=%d → %v，应为 %v", c.pct, got, c.want)
		}
	}
	// 宽按内容宽记：窗口宽 = 内容宽 × 缩放；拖出来的窗口宽折回内容宽，往返不漂
	if w, _ := panelSize(store.Settings{UIZoom: 125}); w != 475 {
		t.Fatalf("默认宽 380 × 125%% 应为 475，得 %d", w)
	}
	if w, _ := panelSize(store.Settings{UIZoom: 125, PanelWidth: 100}); w != 400 {
		t.Fatalf("最小内容宽 320 × 125%% 应为 400，得 %d", w)
	}
	wa := mygo.Rectangle{X: 0, Y: 0, Width: 1440, Height: 900}
	for _, pct := range store.ZoomLevels {
		st := store.Settings{UIZoom: pct, PanelWidth: 381}
		w, _ := panelSize(st)
		next := panelFrameSettings(st, mygo.Rectangle{X: 100, Y: 10, Width: w, Height: 600}, wa, false)
		if next.PanelWidth != 381 {
			t.Fatalf("%d%%：窗口宽 %d 折回内容宽应为 381，得 %d", pct, w, next.PanelWidth)
		}
	}
}

func TestSettingsZoomRowAndMenuSubpage(t *testing.T) {
	a, _ := testApp(t)
	a.openSettingsState()
	tt := ui.NewTester(a.settingsView, 1040, 1400)
	tt.Frame()
	if !tt.HasText("界面缩放") {
		t.Fatalf("通用页缺少「界面缩放」 %v", tt.Texts())
	}
	if tt.HasText("各区显隐与顺序") {
		t.Fatal("卡片右键菜单不应再占「通用」页")
	}
	if err := tt.Click("125%"); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	if got := a.store.Settings().UIZoom; got != 125 {
		t.Fatalf("点 125%% 后 UIZoom 应为 125，得 %d", got)
	}
	if err := tt.Click("100%"); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	if got := a.store.Settings().UIZoom; got != 0 {
		t.Fatalf("100%% 记为 0（默认），得 %d", got)
	}
	_ = tt.Click("右键菜单")
	tt.Frame()
	if !tt.HasText("各区显隐与顺序") || !tt.HasText("一级菜单 · 发送") {
		t.Fatalf("「右键菜单」子页签应列出菜单定制 %v", tt.Texts())
	}
}

func TestCardMenuCustomizeJumpsToSettings(t *testing.T) {
	a, tt := testApp(t, "要右键的卡")
	if err := tt.RightClick("要右键的卡"); err != nil {
		t.Fatal(err)
	}
	if err := tt.ChooseMenuItem("自定义此菜单…"); err != nil {
		t.Fatal(err, tt.Menu())
	}
	tt.Frame()
	set := ui.NewTester(a.settingsView, 1040, 1400)
	set.Frame()
	if !set.HasText("各区显隐与顺序") {
		t.Fatalf("应跳到「窗口与外观 → 右键菜单」 %v", set.Texts())
	}
}

// TestZoomShots：最窄面板 × 125%（浅 / 深 / Platinum / 英文）与设置通用页 125% 截图目检（TOSKR_SHOT_DIR 未设时跳过）。
func TestZoomShots(t *testing.T) {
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
		a, _ := testApp(t, "第一条笔记：一段比较长的中文内容，用来看换行和截断的情况是否正常", "第二条笔记 https://example.com/very/long/path")
		a.patchSettings(func(x *store.Settings) { x.UIZoom = 125; x.PanelWidth = panelMinW; x.ColorScheme = v.scheme })
		w, _ := panelSize(a.store.Settings())
		p := ui.NewTester(a.panelView, w, 720)
		p.SetDark(v.dark)
		p.Frame()
		p.Advance(time.Second)
		p.Frame()
		save(t, filepath.Join(dir, "zoom-panel-"+v.name+".png"), p.Image())
		a.openSettingsState()
		s := ui.NewTester(a.settingsView, 1040, 900)
		s.SetDark(v.dark)
		s.Frame()
		s.Advance(time.Second)
		s.Frame()
		save(t, filepath.Join(dir, "zoom-settings-"+v.name+".png"), s.Image())
	}
}
