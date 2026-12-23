package main

import (
	"image"
	"testing"

	"github.com/egoist/mygo/ui"
	"github.com/toskr/native/internal/shot"
	"github.com/toskr/native/internal/store"
)

// stubLongEditor：替换 openLongEditorFn，不开窗、记下交过去的图与来源。
func stubLongEditor(t *testing.T) **longEditor {
	t.Helper()
	var got *longEditor
	orig := openLongEditorFn
	t.Cleanup(func() { openLongEditorFn = orig })
	openLongEditorFn = func(a *app, img *image.RGBA, scale float64, _ shot.Rect, origin longOrigin) *longEditor {
		d := &shotDisplay{W: float64(img.Rect.Dx()) / scale, H: float64(img.Rect.Dy()) / scale, pxW: img.Rect.Dx(), pxH: img.Rect.Dy(),
			sx: scale, sy: scale, img: img, bm: ui.NewBitmap(img)}
		got = &longEditor{d: d, origin: origin, z: 1}
		return got
	}
	return &got
}

// ⌥⏎：不入库，选区原图（无圆角阴影）交给标注窗，已画的标注挪到选区原点仍可编辑；标注窗 ✓ 才存入「剪贴」。
// 默认 ⏎ 仍直接存入「剪贴」（TestShotCalloutPromptExcludesCroppedOut 等覆盖）。
func TestShotAltEnterOpensEditor(t *testing.T) {
	a, d, tt := shotTest(t)
	got := stubLongEditor(t)
	shotSelect(t, tt, d) // (20, 20, 200, 150)
	_ = tt.Click("矩形")
	tt.Frame()
	dragOn(tt, 40, 80, 120, 140)
	if len(d.ed.hist.Shapes) != 1 {
		t.Fatal("遮罩上画矩形")
	}
	a.setShotFrame(shotFrame{Radius: 8, Shadow: 12, ShadowAlpha: 30}) // 遮罩出图会加的边框：转标注窗时不应先烤进去
	tt.Key(ui.Alt, ui.KeyEnter)
	tt.Frame()
	le := *got
	if le == nil {
		t.Fatal("⌥⏎ 应打开标注窗")
	}
	if a.shot != nil {
		t.Fatal("⌥⏎ 后遮罩应关闭")
	}
	if n := len(a.store.Section(store.SectionClipboard)); n != 0 {
		t.Fatalf("⌥⏎ 不应先入库，剪贴里有 %d 条", n)
	}
	if le.d.pxW != 400 || le.d.pxH != 300 || le.d.sx != 2 {
		t.Fatalf("交给标注窗的应是选区原图 400×300（2x、无边框），实为 %d×%d @%v", le.d.pxW, le.d.pxH, le.d.sx)
	}
	if !le.origin.shot || le.origin.front != "Safari" {
		t.Fatalf("来源 %+v", le.origin)
	}
	sh := le.d.ed.hist.Shapes
	if len(sh) != 1 || sh[0].X1 != 20 || sh[0].Y1 != 60 || sh[0].X2 != 100 || sh[0].Y2 != 120 {
		t.Fatalf("标注应平移到选区原点 %+v", sh)
	}
	if len(le.d.ed.hist.Undo) != 0 {
		t.Fatal("带过去的标注是起点，不应能撤销成空")
	}

	v := ui.NewTester(func(c *ui.Context) { a.longEditorView(c, le) }, longEditFullW, 600)
	v.Frame()
	v.Key(0, ui.KeyEnter)
	v.Frame()
	clips := a.store.Section(store.SectionClipboard)
	if !le.closed || len(clips) != 1 || clips[0].SourceApp != "Safari" || clips[0].Kind != "image" {
		t.Fatalf("标注窗 ✓ 存入剪贴 %+v", clips)
	}
}

// ⌥ 双击选区：同 ⌥⏎；不按 ⌥ 双击照旧直接存入「剪贴」。
func TestShotAltDoubleClickOpensEditor(t *testing.T) {
	a, d, tt := shotTest(t)
	got := stubLongEditor(t)
	shotSelect(t, tt, d)
	a.shotInput(d, ui.InputEvent{Kind: ui.InputPointerDown, X: 100, Y: 100, Clicks: 2, Mods: ui.Alt})
	a.shotInput(d, ui.InputEvent{Kind: ui.InputPointerUp, X: 100, Y: 100, Clicks: 2, Mods: ui.Alt})
	if *got == nil || a.shot != nil || len(a.store.Section(store.SectionClipboard)) != 0 {
		t.Fatalf("⌥ 双击应转标注窗且不入库 editor=%v shot=%v", *got != nil, a.shot != nil)
	}

	a2, d2, tt2 := shotTest(t)
	got2 := stubLongEditor(t)
	shotSelect(t, tt2, d2)
	a2.shotInput(d2, ui.InputEvent{Kind: ui.InputPointerDown, X: 100, Y: 100, Clicks: 2})
	a2.shotInput(d2, ui.InputEvent{Kind: ui.InputPointerUp, X: 100, Y: 100, Clicks: 2})
	if *got2 != nil || len(a2.store.Section(store.SectionClipboard)) != 1 {
		t.Fatal("普通双击应直接存入剪贴、不开标注窗")
	}
}

// 工具条「在编辑窗中打开」按钮：同 ⌥⏎。
func TestShotEditButtonOpensEditor(t *testing.T) {
	a, _, tt := wideShotTest(t, 300, 200, 700, 400)
	got := stubLongEditor(t)
	if err := tt.Click("在编辑窗中打开"); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	if *got == nil || a.shot != nil || len(a.store.Section(store.SectionClipboard)) != 0 {
		t.Fatalf("按钮应转标注窗且不入库 editor=%v shot=%v", *got != nil, a.shot != nil)
	}
	if le := *got; le.d.pxW != 800 || le.d.pxH != 400 {
		t.Fatalf("选区原图 %d×%d", le.d.pxW, le.d.pxH)
	}
}

// stubRestorePanel：记下「恢复面板」次数（无头测试没有面板）。
func stubRestorePanel(t *testing.T) *int {
	t.Helper()
	n := 0
	orig := restorePanelFn
	t.Cleanup(func() { restorePanelFn = orig })
	restorePanelFn = func(*app) { n++ }
	return &n
}

// 区域截图转来的标注窗：Esc 关窗 → 恢复截图前开着的面板 + 可撤销气泡；撤销原样重开（图、标注都在），✓ 存入后再恢复面板。
func TestShotEditorEscUndoAndRestorePanel(t *testing.T) {
	a, d, tt := shotTest(t)
	got := stubLongEditor(t)
	restored := stubRestorePanel(t)
	a.shot.wasVisible = true
	shotSelect(t, tt, d)
	_ = tt.Click("矩形")
	tt.Frame()
	dragOn(tt, 40, 80, 120, 140)
	tt.Key(ui.Alt, ui.KeyEnter)
	tt.Frame()
	le := *got
	if le == nil || !le.origin.reopen || *restored != 0 {
		t.Fatalf("⌥⏎ 转标注窗时面板先不恢复、来源记下 reopen editor=%v restored=%d", le != nil, *restored)
	}

	v := ui.NewTester(func(c *ui.Context) { a.longEditorView(c, le) }, longEditFullW, 600)
	v.Frame()
	v.Key(0, ui.KeyEscape)
	v.Frame()
	if !le.closed || *restored != 1 || a.hudUndo == nil || a.hudText != "截图未保存，编辑窗已关闭" {
		t.Fatalf("Esc：关窗 + 恢复面板 + 可撤销 closed=%v restored=%d undo=%v hud=%q", le.closed, *restored, a.hudUndo != nil, a.hudText)
	}
	if n := len(a.store.Section(store.SectionClipboard)); n != 0 {
		t.Fatalf("Esc 不应入库，剪贴 %d 条", n)
	}

	a.hudUndo()
	le2 := *got
	if le2 == le || le2.d.img != le.d.img || len(le2.d.ed.hist.Shapes) != 1 || a.longGone != nil || !le2.origin.reopen {
		t.Fatalf("撤销应原样重开 same=%v shapes=%d", le2 == le, len(le2.d.ed.hist.Shapes))
	}
	v2 := ui.NewTester(func(c *ui.Context) { a.longEditorView(c, le2) }, longEditFullW, 600)
	v2.Frame()
	v2.Key(0, ui.KeyEnter)
	v2.Frame()
	if n := len(a.store.Section(store.SectionClipboard)); !le2.closed || n != 1 || *restored != 2 {
		t.Fatalf("重开后 ✓ 存入并恢复面板 剪贴=%d restored=%d", n, *restored)
	}
}

// 卡片图片的标注窗：没改动 Esc 直接关、不弹撤销；有标注时 Esc 给撤销（提示「标注未保存」）；截图前面板没开着时不恢复。
func TestLongEditorEscUndoOnlyWhenSomethingLost(t *testing.T) {
	a, le, tt := longTest(t, nil)
	restored := stubRestorePanel(t)
	le.origin = longOrigin{note: &store.Note{ID: "n1"}, file: "x.png"}
	tt.Key(0, ui.KeyEscape)
	tt.Frame()
	if !le.closed || a.hudUndo != nil || *restored != 0 {
		t.Fatalf("没改动：直接关、无撤销 closed=%v undo=%v restored=%d", le.closed, a.hudUndo != nil, *restored)
	}

	a2, le2, tt2 := longTest(t, nil)
	le2.origin = longOrigin{note: &store.Note{ID: "n1"}, file: "x.png"}
	_ = tt2.Click("矩形")
	tt2.Frame()
	press(a2, le2, ui.InputPointerDown, 20, 20)
	press(a2, le2, ui.InputPointerMove, 120, 90)
	press(a2, le2, ui.InputPointerUp, 120, 90)
	tt2.Key(0, ui.KeyEscape) // 先退出矩形工具
	tt2.Key(0, ui.KeyEscape)
	tt2.Frame()
	if !le2.closed || a2.hudUndo == nil || a2.hudText != "标注未保存，编辑窗已关闭" {
		t.Fatalf("有标注：可撤销 closed=%v undo=%v hud=%q", le2.closed, a2.hudUndo != nil, a2.hudText)
	}
}

// 隐身模式：非 warn 气泡全静默，丢图提示改走 warn，照样可见、可撤销；非隐身仍是 info。
func TestLongEditorDiscardVisibleInStealth(t *testing.T) {
	a, le, tt := longTest(t, nil) // 长截屏来源：图还没存
	stubRestorePanel(t)
	a.patchSettings(func(s *store.Settings) { s.Stealth = true })
	tt.Key(0, ui.KeyEscape)
	tt.Frame()
	if !le.closed || a.hudKind != "warn" || a.hudText != "截图未保存，编辑窗已关闭" || a.hudUndo == nil {
		t.Fatalf("隐身下应弹 warn 可撤销气泡 kind=%q text=%q undo=%v", a.hudKind, a.hudText, a.hudUndo != nil)
	}

	a2, le2, tt2 := longTest(t, nil)
	tt2.Key(0, ui.KeyEscape)
	tt2.Frame()
	if !le2.closed || a2.hudKind != "info" || a2.hudUndo == nil {
		t.Fatalf("非隐身仍是 info kind=%q", a2.hudKind)
	}
}
