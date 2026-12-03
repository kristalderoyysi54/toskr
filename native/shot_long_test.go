package main

import (
	"image"
	"strings"
	"testing"

	"github.com/egoist/mygo/ui"

	"github.com/toskr/native/internal/macos"
	"github.com/toskr/native/internal/shot"
	"github.com/toskr/native/internal/store"
)

func longTest(t *testing.T, pin *pinWin) (*app, *longEditor, *ui.Tester) {
	t.Helper()
	a, _ := testApp(t)
	img := image.NewRGBA(image.Rect(0, 0, 800, 3000))
	for i := 3; i < len(img.Pix); i += 4 {
		img.Pix[i-3], img.Pix[i] = uint8(i/3200), 255
	}
	d := &shotDisplay{W: 400, H: 1500, pxW: 800, pxH: 3000, sx: 2, sy: 2, img: img, bm: ui.NewBitmap(img)}
	le := &longEditor{d: d, z: 1, origin: longOrigin{front: "Safari", pin: pin}}
	tt := ui.NewTester(func(c *ui.Context) { a.longEditorView(c, le) }, 900, 600)
	tt.Frame()
	return a, le, tt
}

func press(a *app, le *longEditor, kind ui.InputKind, x, y float32) {
	a.longInput(le, ui.InputEvent{Kind: kind, X: x * float32(le.z), Y: y * float32(le.z)})
}

func TestLongEditorDrawCropAndSave(t *testing.T) {
	a, le, tt := longTest(t, nil)
	if !tt.HasText("800 × 3000") {
		t.Fatalf("出图尺寸 %v", tt.Texts())
	}
	_ = tt.Click("矩形")
	tt.Frame()
	press(a, le, ui.InputPointerDown, 20, 20)
	press(a, le, ui.InputPointerMove, 120, 90)
	press(a, le, ui.InputPointerUp, 120, 90)
	tt.Frame()
	if len(le.d.ed.hist.Shapes) != 1 {
		t.Fatal("长图上画矩形")
	}
	_ = tt.Click("裁剪")
	tt.Frame()
	press(a, le, ui.InputPointerDown, 400, 1500) // 右下角手柄
	press(a, le, ui.InputPointerMove, 300, 1000)
	press(a, le, ui.InputPointerUp, 300, 1000)
	tt.Frame()
	if le.crop == nil || *le.crop != (shot.Rect{W: 300, H: 1000}) || !tt.HasText("600 × 2000") {
		t.Fatalf("裁剪 %+v %v", le.crop, tt.Texts())
	}
	tt.Key(0, ui.KeyEscape) // 结束裁剪
	tt.Key(0, ui.KeyEnter)
	tt.Frame()
	clips := a.store.Section(store.SectionClipboard)
	if !le.closed || len(clips) != 1 || clips[0].ImageW != 600 || clips[0].ImageH != 2000 || clips[0].SourceApp != "Safari" {
		t.Fatalf("✓ 存入剪贴 %+v", clips)
	}
}

// 裁剪框内按住拖动：整体平移、尺寸不变、贴边停住，光标是移动手型（用户 2026-12-02）。
func TestLongEditorCropMoves(t *testing.T) {
	a, le, tt := longTest(t, nil)
	_ = tt.Click("裁剪")
	tt.Frame()
	le.crop = &shot.Rect{X: 50, Y: 100, W: 200, H: 300}
	press(a, le, ui.InputPointerMove, 150, 250)
	if le.hover != ui.CursorMove {
		t.Fatalf("框内悬停应是移动光标 %v", le.hover)
	}
	press(a, le, ui.InputPointerDown, 150, 250)
	press(a, le, ui.InputPointerMove, 180, 230)
	if *le.crop != (shot.Rect{X: 80, Y: 80, W: 200, H: 300}) {
		t.Fatalf("平移 %+v", *le.crop)
	}
	press(a, le, ui.InputPointerMove, -500, -500) // 拖出左上：贴边停住
	press(a, le, ui.InputPointerUp, -500, -500)
	if *le.crop != (shot.Rect{W: 200, H: 300}) {
		t.Fatalf("贴边 %+v", *le.crop)
	}
	press(a, le, ui.InputPointerDown, 350, 900) // 框外按下不动框
	press(a, le, ui.InputPointerMove, 380, 950)
	press(a, le, ui.InputPointerUp, 380, 950)
	if *le.crop != (shot.Rect{W: 200, H: 300}) {
		t.Fatalf("框外不动 %+v", *le.crop)
	}
}

func TestLongEditorWritesBackToPin(t *testing.T) {
	img := image.NewRGBA(image.Rect(0, 0, 200, 100))
	p := &pinWin{img: img, bm: ui.NewBitmap(img), w: 100, h: 50, factor: 1, alpha: 100}
	a, le, tt := longTest(t, p)
	le.crop = &shot.Rect{W: 100, H: 60}
	tt.Key(0, ui.KeyEnter)
	tt.Frame()
	if p.original != img || p.img.Rect.Dx() != 200 || p.img.Rect.Dy() != 120 || p.w != 100 || p.h != 60 {
		t.Fatalf("写回钉图 %v %v×%v", p.img.Rect, p.w, p.h)
	}
	if n := len(a.store.Section(store.SectionClipboard)); n != 0 {
		t.Fatal("钉图写回不入库")
	}
	a.pinRestore(p)
	if p.img != img || p.original != nil || p.h != 50 {
		t.Fatal("还原原图")
	}
}

func TestLongPreviewPanel(t *testing.T) {
	a, _ := testApp(t)
	lc := &longCapture{}
	st := shot.NewStitcher(make([]byte, 800*600*4), 800, 600)
	lc.stitched(a, st)
	lc.setStalled(a, true)
	tt := ui.NewTester(func(c *ui.Context) { a.longPreviewView(c, lc) }, 220, 400)
	tt.Frame()
	if !tt.HasText("800 × 600") || !tt.HasText("滚太快接不上，往回滚一点") || lc.bm == nil {
		t.Fatalf("预览面板 %v", tt.Texts())
	}
	_ = tt.Click("完成")
	tt.Frame()
	if shot.Stop(lc.stop.Load()) != shot.StopFinished || !lc.done {
		t.Fatal("点完成")
	}
	if a.longEsc() {
		t.Fatal("没有进行中的长截屏时 Esc 不处理")
	}
	a.longCap.Store(lc)
	if !a.longEsc() || shot.Stop(lc.stop.Load()) != shot.StopCancelled {
		t.Fatal("Esc 取消")
	}
}

// 编辑图片里「识别敏感文字并打码」：OCR 命中的敏感文字各盖一块马赛克，一步进历史（⌘Z 撤销）；再点不重复加。
func TestLongEditorRedactScan(t *testing.T) {
	a, le, tt := longTest(t, nil)
	orig := ocrImageCodes
	t.Cleanup(func() { ocrImageCodes = orig })
	key := strings.Join([]string{"sk-", "proj-", strings.Repeat("Ab3", 10)}, "")
	ocrImageCodes = func(*image.RGBA, bool) ([]macos.OCRLine, []string, error) {
		return []macos.OCRLine{{Text: "OPENAI_API_KEY=" + key, X: 40, Y: 100, W: 600, H: 30}, {Text: "普通的一行说明", X: 40, Y: 200, W: 300, H: 30}}, nil, nil
	}
	wait := func() { tt.Frame() } // 无窗口：识别同步完成
	if err := tt.Click("识别敏感文字并打码"); err != nil {
		t.Fatal(err)
	}
	wait()
	sh := le.d.ed.hist.Shapes
	if len(sh) != 1 || sh[0].Kind != shot.Mosaic || sh[0].X1 < 90 || sh[0].X1 > 120 || sh[0].Y1 > 50 || sh[0].X2 > 330 || len(le.d.ed.hist.Undo) != 1 {
		t.Fatalf("命中处盖一块马赛克（pt 坐标）、一步进历史：%+v", sh)
	}
	_ = tt.Click("识别敏感文字并打码")
	wait()
	if len(le.d.ed.hist.Shapes) != 1 {
		t.Fatal("已盖住的不重复加")
	}
	_ = a
}

// 打码遮法：黑色实色在成品里是纯色；完成时复检——打码处仍能认出字的不出图、标红，复检通过才出图。
func TestLongEditorRedactFillAndVerify(t *testing.T) {
	a, le, tt := longTest(t, nil)
	n, _, _ := a.store.Add(store.Note{Section: store.SectionInbox, Kind: "image", Text: "图片"})
	le.origin.note, le.origin.front = &n, ""
	a.redactFill = redactBlack
	_ = tt.Click("马赛克")
	tt.Frame()
	press(a, le, ui.InputPointerDown, 20, 20)
	press(a, le, ui.InputPointerMove, 120, 60)
	press(a, le, ui.InputPointerUp, 120, 60)
	tt.Frame()
	sh := le.d.ed.hist.Shapes
	if len(sh) != 1 || sh[0].Color != redactBlack {
		t.Fatalf("按当前遮法画：%+v", sh)
	}
	out := renderShot(le.d, le.cropRect(), sh, shotFrame{})
	if o := 80*out.Stride + 100*4; out.Pix[o] != shot.RedactBlack[0] || out.Pix[o+2] != shot.RedactBlack[2] {
		t.Fatalf("黑色遮挡出图为纯黑：%v", out.Pix[o:o+4])
	}
	orig := recheckOCR
	t.Cleanup(func() { recheckOCR = orig })
	recheckOCR = func(*image.RGBA) ([]macos.OCRLine, error) { // 识别框整个落在打码框里
		return []macos.OCRLine{{Text: "残留", X: 60, Y: 50, W: 150, H: 50}}, nil
	}
	tt.Key(0, ui.KeyEnter)
	tt.Frame()
	if le.closed || len(le.d.ed.redactBad) != 1 || a.hudText == "" {
		t.Fatalf("复检未通过：不出图、标红：closed=%v bad=%d hud=%q", le.closed, len(le.d.ed.redactBad), a.hudText)
	}
	recheckOCR = func(*image.RGBA) ([]macos.OCRLine, error) { return nil, nil }
	tt.Key(0, ui.KeyEnter)
	tt.Frame()
	if !le.closed {
		t.Fatal("复检通过出图")
	}
}

// 标注窗顶栏一行放下（用户 2026-12-02 截图：尺寸标签折成三行、✓ 被裁）：全宽时 20 个按钮都在，
// 窄到最小宽时次要操作收进「⋯」；两种宽度下最长尺寸标签（带显示比例）单行、✓ 完整在窗内。估宽与实际宽差不超过 16。
func TestLongEditorToolbarFits(t *testing.T) {
	a, le, _ := longTest(t, nil)
	le.d.W, le.d.H, le.d.pxW, le.d.pxH = 2000, 2000, 99999, 99999 // 宽于窗口：显示比例两位数
	le.d.sx, le.d.sy = 99999.0/2000, 99999.0/2000
	for _, tc := range []struct {
		w      int
		narrow bool
		last   string // 弹簧前最后一个按钮
	}{{longEditFullW, false, "圆角与阴影"}, {longEditMinW, true, "重做"}} {
		tt := ui.NewTester(func(c *ui.Context) { a.longEditorView(c, le) }, tc.w, 600)
		tt.Frame()
		done, ok := tt.Find("完成")
		if !ok || done.W != 30 || done.X+done.W > float32(tc.w)-8 {
			t.Fatalf("w=%d ✓ 应完整在窗内 %+v", tc.w, done)
		}
		label := longSizeLabel(shot.Rect{W: 99999, H: 99999}, le.z)
		sz, ok := tt.Find(label)
		if !ok || sz.H != 16 || !strings.HasSuffix(label, "%") {
			t.Fatalf("w=%d 尺寸标签应单行且带比例 %q %+v %v", tc.w, label, sz, tt.Texts())
		}
		_, more := tt.Find("更多操作")
		_, saveAs := tt.Find("另存为…")
		if more != tc.narrow || saveAs == tc.narrow {
			t.Fatalf("w=%d 收起状态不对 more=%v saveAs=%v", tc.w, more, saveAs)
		}
		last, _ := tt.Find(tc.last)
		gap := float32(8) // 按钮 → 弹簧 → 标签 两个间距
		if tc.narrow {
			gap += 4 + 5 // 重做后还有分隔线（含左右外边距）及其间距
		}
		natural := float32(tc.w) - (sz.X - (last.X + last.W) - gap)
		if lim := float32(tc.w); natural > lim || lim-natural > 16 {
			t.Fatalf("w=%d 顶栏实际宽 %.0f", tc.w, natural)
		}
	}
}

// 窄窗「⋯」：菜单里的项与原按钮同效。
func TestLongEditorMoreMenu(t *testing.T) {
	a, le, _ := longTest(t, nil)
	a.shotFrameOpen = false
	tt := ui.NewTester(func(c *ui.Context) { a.longEditorView(c, le) }, longEditMinW, 600)
	tt.Frame()
	if err := tt.Click("更多操作"); err != nil {
		t.Fatal(err)
	}
	if err := tt.ChooseMenuItem("圆角与阴影"); err != nil {
		t.Fatalf("%v %v", err, tt.Menu())
	}
	tt.Frame()
	tt.Frame()
	if !a.shotFrameOpen {
		t.Fatal("菜单选「圆角与阴影」应展开滑块")
	}
	_ = tt.Click("更多操作")
	if err := tt.ChooseMenuItem("存入分组…"); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	tt.Frame()
	if !le.d.ed.sectionMenu {
		t.Fatal("菜单选「存入分组…」应弹出分组列表")
	}
	a.shotFrameOpen = false
}

// 图比窗口宽才显示比例；放得下时只有尺寸。
func TestLongSizeLabel(t *testing.T) {
	r := shot.Rect{W: 1200, H: 800}
	if got := longSizeLabel(r, 1); got != "1200 × 800" {
		t.Fatal(got)
	}
	if got := longSizeLabel(r, 0.62); got != "1200 × 800 · 62%" {
		t.Fatal(got)
	}
	if got := longSizeLabel(r, 0.001); got != "1200 × 800 · 1%" {
		t.Fatal(got)
	}
}
