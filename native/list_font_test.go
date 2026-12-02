package main

import (
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"

	"github.com/toskr/native/internal/store"
)

// 列表字号：越界按 12；放大后舒适卡片行高、头行高随之加高，物件行加高，紧凑剪贴行恒 32；设置页滑块存值（12 记为 0）。
func TestListFontSize(t *testing.T) {
	for _, c := range []struct {
		fs   int
		want float32
	}{{0, 1}, {12, 1}, {16, 16.0 / 12}, {11, 11.0 / 12}, {30, 1}} {
		if got := (store.Settings{ListFontSize: c.fs}).ListScale(); got != c.want {
			t.Fatalf("ListFontSize=%d → %v，应为 %v", c.fs, got, c.want)
		}
	}
	a, _ := testApp(t)
	n, _, _ := a.store.Add(store.Note{Section: store.SectionInbox, Title: "标题", Text: "一段正文，用来量列表字号放大后卡片的行高会不会跟着变高。"})
	layout := func() (l cardLayout) {
		ui.NewTester(func(c *ui.Context) { l = a.cardLayoutOf(c, n) }, 380, 600).Frame()
		return
	}
	base := layout()
	if base.headH != cardHeadH || base.lineH != cardLineH || a.objRowHeight() != objRowH {
		t.Fatalf("12 号应与原排版一致 head=%v line=%v obj=%v", base.headH, base.lineH, a.objRowHeight())
	}
	a.patchSettings(func(x *store.Settings) { x.ListFontSize = 16 })
	big := layout()
	if big.headH != 24 || big.lineH != 24 || big.h <= base.h || big.lines != base.lines {
		t.Fatalf("16 号：头行 / 行高应为 24、行变高、行数不变 base=%+v big=%+v", base, big)
	}
	if h := a.objRowHeight(); h <= objRowH || a.clipCardH(clipCompact) != 32 {
		t.Fatalf("16 号物件行应加高（得 %v），紧凑剪贴行恒 32", h)
	}

	a.openSettingsState()
	tt := ui.NewTester(a.settingsView, 1040, 1400)
	tt.Frame()
	if !tt.HasText("列表字号") || !tt.HasText("16px") {
		t.Fatalf("语言与显示应有「列表字号」滑块并显示 16px %v", tt.Texts())
	}
}

// ⌘+ / ⌘− 沿档位走（到头停住），⌘0 复位；面板和设置窗都接。
func TestZoomShortcuts(t *testing.T) {
	a, tt := testApp(t, "一条笔记")
	zoom := func() int { return a.store.Settings().UIZoom }
	for _, step := range []struct {
		key  ui.Key
		want int
	}{{ui.KeyEqual, 110}, {ui.KeyEqual, 125}, {ui.KeyEqual, 125}, {ui.KeyMinus, 110}, {ui.Key0, 0}, {ui.KeyMinus, 90}, {ui.KeyMinus, 90}} {
		tt.Key(ui.Cmd, step.key)
		tt.Frame()
		if zoom() != step.want {
			t.Fatalf("面板按键后 UIZoom 应为 %d，得 %d", step.want, zoom())
		}
	}
	a.openSettingsState()
	st := ui.NewTester(a.settingsView, 1040, 900)
	st.Frame()
	st.Key(ui.Cmd, ui.Key0)
	st.Frame()
	if zoom() != 0 {
		t.Fatalf("设置窗 ⌘0 应复位，得 %d", zoom())
	}
	st.Key(ui.Cmd, ui.KeyEqual)
	st.Frame()
	if zoom() != 110 {
		t.Fatalf("设置窗 ⌘+ 应到 110，得 %d", zoom())
	}
}

// TestListFontShots：16 号下笔记舒适 / 紧凑、剪贴物件 / 紧凑行（浅 / 深）截图目检（TOSKR_SHOT_DIR 未设时跳过）。
func TestListFontShots(t *testing.T) {
	dir := os.Getenv("TOSKR_SHOT_DIR")
	if dir == "" {
		t.Skip("set TOSKR_SHOT_DIR")
	}
	for _, dark := range []bool{false, true} {
		mode := map[bool]string{false: "light", true: "dark"}[dark]
		for _, density := range []string{"comfortable", "compact"} {
			a, p := testApp(t, "第一条笔记：一段比较长的中文内容，用来看换行和截断的情况是否正常，再多写一点让它折到第三行。", "func main() {\n\tfmt.Println(\"hi\")\n}", "第三条 https://example.com/very/long/path")
			a.patchSettings(func(x *store.Settings) { x.ListFontSize = 16; x.CardDensity = density })
			p.SetSize(380, 720)
			p.SetDark(dark)
			p.Frame()
			p.Advance(time.Second)
			p.Frame()
			save(t, filepath.Join(dir, "listfont-notes-"+density+"-"+mode+".png"), p.Image())

			c, ct, _ := objFixture(t, 380)
			c.patchSettings(func(x *store.Settings) { x.ListFontSize = 16; x.CardDensity = density })
			ct.SetDark(dark)
			ct.Frame()
			ct.Advance(time.Second)
			ct.Frame()
			save(t, filepath.Join(dir, "listfont-clip-"+density+"-"+mode+".png"), ct.Image())
		}
	}
}
