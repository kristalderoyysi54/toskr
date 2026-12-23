package main

import (
	"image/color"
	"slices"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"

	"github.com/toskr/native/internal/core"
	"github.com/toskr/native/internal/macos"
	"github.com/toskr/native/internal/store"
)

// 置顶多于 3 条只露最近 3 条，点「还有 N 条」展开；搜索时不限；没露出的不参与 ↑↓ 和全选。
func TestClipPinsFold(t *testing.T) {
	a, tt := testApp(t)
	now := time.Now()
	for i := range 5 {
		n, _, _ := a.store.Add(store.Note{Section: store.SectionClipboard, Text: "置顶内容 " + itoa(i), CreatedAt: now.Add(-time.Duration(i+1) * time.Minute)})
		_ = a.store.SetKept(n.ID, true)
	}
	_, _, _ = a.store.Add(store.Note{Section: store.SectionClipboard, Text: "刚复制的", CreatedAt: now})
	a.switchPage(pageClip)
	a.reload()
	tt.Frame()
	if len(a.notes) != 4 || len(a.clipList) != 6 || tt.HasText("置顶内容 3") || !tt.HasText("刚复制的") {
		t.Fatalf("%d %d %v", len(a.notes), len(a.clipList), tt.Texts())
	}
	shotLD(t, a, tt, "clippins")
	mustClick(t, tt, "还有 2 条")
	tt.Frame()
	if len(a.notes) != 6 || !tt.HasText("置顶内容 4") {
		t.Fatalf("展开后全列 %d", len(a.notes))
	}
	mustClick(t, tt, "收起")
	tt.Frame()
	if len(a.notes) != 4 {
		t.Fatal("收起")
	}
	searchFor(a, tt, "置顶内容")
	if len(a.notes) != 5 || tt.HasText("还有 2 条") {
		t.Fatalf("搜索时不限 %d", len(a.notes))
	}
}

// 应用里点「复制」登记为自己写的，监听不会再收一次；连着复制两次自动置顶时有气泡，可撤销。
func TestClipCopyOwnAndAutoPin(t *testing.T) {
	a, _ := testApp(t)
	n, _, _ := a.store.Add(store.Note{Section: store.SectionClipboard, Text: "已有的一条", SourceApp: "备忘录"})
	got := 0
	w := &core.ClipWatcher{Sys: a.sys, Enabled: func() bool { return true }, Excluded: func() []string { return nil }}
	poll := func() {
		if _, ok := w.Tick(); ok {
			got++
		}
	}
	poll()
	got = 0
	a.clipDo(n, "copy")
	poll()
	a.copyNote(n)
	poll()
	if got != 0 {
		t.Fatalf("自己复制的不该再收 %d", got)
	}
	src := macos.FrontApp{Name: "微信"}
	x, _ := a.addClip(core.ClipEvent{Text: "连着复制", Source: src})
	_, _ = a.addClip(core.ClipEvent{Text: "连着复制", Source: src})
	waitFor(t, func() bool { return a.hudUndo != nil })
	if n, _ := a.store.Note(x.ID); !n.Kept {
		t.Fatal("应置顶")
	}
	a.hudUndo()
	if n, _ := a.store.Note(x.ID); n.Kept {
		t.Fatal("撤销后不置顶")
	}
}

// ⌥⌘⏎ 和 d 只在笔记页有效：剪贴页会把整份历史放进预检。
func TestClipIgnoresQueueKeys(t *testing.T) {
	a, tt := testApp(t)
	n, _, _ := a.store.Add(store.Note{Section: store.SectionClipboard, Text: "剪贴一条"})
	a.switchPage(pageClip)
	a.reload()
	a.focusList, a.selected = true, 0
	tt.Frame()
	tt.Key(0, ui.KeyD)
	tt.Key(ui.Cmd|ui.Alt, ui.KeyEnter)
	tt.Frame()
	if x, _ := a.store.Note(n.ID); x.Done || len(a.pending) > 0 {
		t.Fatal("剪贴页不响应")
	}
}

// 图片墙底行：备注 → 图里第一行字 → 尺寸；搜索时换成命中的那一行；图里只有邮箱这类时识别文字照留。
func TestClipTileLine(t *testing.T) {
	a, tt := testApp(t)
	oldFn, oldAsync := ocrLinesFn, ocrAsync
	ocrLinesFn = func(string, int, int) ([]macos.OCRLine, error) {
		return []macos.OCRLine{{Text: "订单 #8812 退款超时", W: 90, H: 9}, {Text: "联系 help@example.com", Y: 20, W: 90, H: 9}}, nil
	}
	ocrAsync = func(f func()) { f() }
	t.Cleanup(func() { ocrLinesFn, ocrAsync = oldFn, oldAsync })
	n, err := a.addClip(core.ClipEvent{PNG: colorPNG(t, 400, 300, color.RGBA{230, 140, 90, 255}), W: 400, H: 300, Source: macos.FrontApp{Name: "截图"}})
	if err != nil {
		t.Fatal(err)
	}
	a.switchPage(pageClip)
	a.clipView = "image"
	a.reload()
	tt.Frame()
	tt.Frame()
	if !tt.HasText("订单 #8812 退款超时") {
		t.Fatal(tt.Texts())
	}
	shotLD(t, a, tt, "cliptile")
	n, _ = a.store.Note(n.ID)
	if got := clipTileLine(n, "help"); got != "联系 help@example.com" {
		t.Fatal(got)
	}
	if got := clipTileTip(n); got != "订单 #8812 退款超时\n联系 help@example.com\n400 × 300" {
		t.Fatalf("%q", got)
	}
	n.Blur = true
	if clipTileLine(n, "") != "400 × 300" {
		t.Fatal("模糊的不写图里的字")
	}
}

// 设置里列出单独设过保留时长的来源：✕ 恢复默认；没有例外时不出现这一行。预置忽略名单里没装的应用写名字和「未安装」。
func TestClipRetentionExceptions(t *testing.T) {
	a, _ := testApp(t)
	old := appDisplayName
	appDisplayName = func(b string) string { return map[string]string{"com.tencent.xinWeChat": "微信"}[b] }
	t.Cleanup(func() { appDisplayName = old })
	a.patchSettings(func(s *store.Settings) {
		s.ClipboardWatch, s.ClipAppRetention = true, map[string]int{"com.tencent.xinWeChat": 1, "飞书": 30}
	})
	a.openSettingsState()
	a.setJump = "剪贴板"
	set := ui.NewTester(a.settingsView, 1040, 900)
	set.Frame()
	for _, s := range []string{"微信 · 1 天", "飞书 · 1 个月", "1Password 7", "Bitwarden", "未安装"} {
		if !set.HasText(s) {
			t.Fatalf("缺「%s」%v", s, set.Texts())
		}
	}
	shotLD(t, a, set, "clipretention")
	mustClick(t, set, "「微信」恢复默认时长")
	if m := a.store.Settings().ClipAppRetention; len(m) != 1 || m["飞书"] != 30 {
		t.Fatal(m)
	}
	mustClick(t, set, "「飞书」恢复默认时长")
	set.Frame()
	if slices.Contains(set.Texts(), "单独设置") {
		t.Fatal("没有例外就不出现")
	}
}

// 紧凑行的操作钮和物件行同一组。
func TestClipCompactActs(t *testing.T) {
	a, tt := testApp(t)
	a.patchSettings(func(s *store.Settings) { s.CardDensity = "compact" })
	n, _, _ := a.store.Add(store.Note{Section: store.SectionClipboard, Text: "紧凑的一条", SourceApp: "Safari"})
	a.switchPage(pageClip)
	a.reload()
	for range 3 { // 等切页动画走完再定位
		tt.Frame()
		tt.Advance(300 * time.Millisecond)
	}
	tt.Frame()
	r, _ := tt.Find("紧凑的一条")
	tt.Move(r.X+4, r.Y+r.H/2)
	tt.Frame()
	tt.Advance(150 * time.Millisecond)
	tt.Frame()
	shotLD(t, a, tt, "clipcompact")
	mustClick(t, tt, "置顶（不被清理）")
	if n, _ := a.store.Note(n.ID); !n.Kept {
		t.Fatal("置顶")
	}
}
