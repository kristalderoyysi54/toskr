package main

import (
	"image"
	"math"
	"strings"
	"testing"
	"time"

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

func TestLongCaptureTransparency(t *testing.T) {
	a, _ := testApp(t)
	for _, dark := range []bool{false, true} {
		lc := &longCapture{}
		frame := ui.NewTester(func(c *ui.Context) { a.longFrameView(c, lc) }, 640, 400)
		frame.SetDark(dark)
		for _, stalled := range []bool{false, true} {
			lc.stalled = stalled
			frame.Frame()
			if alpha := pxAt(frame, 640, 320, 200).A; alpha != 0 {
				t.Errorf("深色=%v 接不上=%v 长截屏遮住了框内页面，alpha=%d", dark, stalled, alpha)
			}
			if pxAt(frame, 640, 3, 200).A == 0 {
				t.Errorf("深色=%v 接不上=%v 长截屏边框不可见", dark, stalled)
			}
		}
		preview := ui.NewTester(func(c *ui.Context) { a.longPreviewView(c, lc) }, 220, 400)
		preview.SetDark(dark)
		preview.Frame()
		if alpha := pxAt(preview, 220, 110, 20).A; alpha != 0 {
			t.Errorf("深色=%v 预览窗空余区域遮住了页面，alpha=%d", dark, alpha)
		}
	}
}

func TestLongCaptureActions(t *testing.T) {
	a, _ := testApp(t)
	defer setLanguage("zh", nil)
	for _, lang := range []string{"zh", "en"} {
		setLanguage(lang, nil)
		for _, dark := range []bool{false, true} {
			lc := &longCapture{pw: 2560, ph: 19000}
			tt := ui.NewTester(func(c *ui.Context) { a.longPreviewView(c, lc) }, int(shot.LongPanelW), int(shot.LongPanelMinH))
			tt.SetDark(dark)
			tt.Frame()
			done, ok := tt.Find(tr("完成"))
			cancel, hasCancel := tt.Find(tr("取消"))
			if !ok || !hasCancel || done.W <= cancel.W || done.H < 32 || cancel.H < 32 || done.X < cancel.X+cancel.W ||
				done.Y+done.H > shot.LongPanelMinH || done.X+done.W > shot.LongPanelW {
				t.Fatalf("短窗里完成按钮应更突出，两项均可点：完成=%+v 取消=%+v", done, cancel)
			}
			tt.Move(cancel.X+cancel.W/2, cancel.Y+cancel.H/2)
			tt.Frame()
			if !tt.HasText(tr("放弃长截屏")) || !tt.HasText("2560 × 19000") {
				t.Fatalf("取消提示和尺寸应可见：%v", tt.Texts())
			}
			if r, _ := tt.Find(tr("取消")); r != cancel {
				t.Fatalf("%s 悬停后取消按钮移动了：%+v → %+v", lang, cancel, r)
			}
			mustClick(t, tt, tr("取消"))
			if !lc.done || shot.Stop(lc.stop.Load()) != shot.StopCancelled {
				t.Fatal("点取消应放弃长截屏")
			}
		}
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
	ocrImageCodes = func(*image.RGBA, bool, func(int, int)) ([]macos.OCRLine, []string, error) {
		return []macos.OCRLine{evenRunes(macos.OCRLine{Text: "OPENAI_API_KEY=" + key, X: 40, Y: 100, W: 600, H: 30}), {Text: "普通的一行说明", X: 40, Y: 200, W: 300, H: 30}}, nil, nil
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
	if a.hudSub != "没读到文字，打码没有复检" && a.hudText != "没读到文字，打码没有复检" {
		t.Fatalf("一行都没认出不能当成通过：%q / %q", a.hudText, a.hudSub)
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

// longPageOrigin：选好画框类工具后在窗口 (wx, wy) 按下、丢掉草稿再松开，量出滚动为 0 时图片左上角在窗口里的位置（显示 pt）。
// 按下处换算成图片 pt 的正是 X1 / Y1：局部 = 窗口 − 原点 + 滚动量，图片 pt = 局部 / z。
func longPageOrigin(t *testing.T, le *longEditor, tt *ui.Tester, wx, wy float32) (ox, oy float32) {
	t.Helper()
	tt.Move(wx, wy)
	tt.Press(wx, wy)
	s := le.d.ed.draft
	if s == nil {
		t.Fatal("按下应起草稿")
	}
	le.d.ed.draft = nil
	tt.Release(wx, wy)
	tt.Advance(time.Second) // 下一次按下不算双击
	z := float32(le.z)
	return wx - float32(s.X1)*z, wy - float32(s.Y1)*z + le.scroll.Y
}

// longSettleScroll：拖动中指针停着不动，逐帧推进直到滚动停下（到头或离开贴边区），返回推进的轮数。
func longSettleScroll(tt *ui.Tester, le *longEditor) int {
	for i := 1; i <= 100; i++ {
		before := le.scroll.Y
		tt.Frame()
		if le.scroll.Y == before {
			return i
		}
	}
	return 100
}

func nearPt(a, b float64) bool { return math.Abs(a-b) < 1e-3 }

// 长图打码：拖着新画的马赛克贴近视口下缘，视口自动往下滚、打码框终点跟着延伸到初始视口以外，滚到底时终点夹在图的下边；
// 再拖到上缘自动滚回顶部、终点夹在图的上边；松手后指针再停在边缘也不再滚（用户 2026-12-09）。
func TestLongEditorDragAutoScroll(t *testing.T) {
	a, le, tt := longTest(t, nil)
	le.d.ed.tool = shot.Mosaic
	tt.Frame()
	z := float32(le.z)
	ox, oy := longPageOrigin(t, le, tt, 450, 200)
	if z != 1 || ox != 250 {
		t.Fatalf("400pt 宽的图应原大居中 z=%v ox=%v", z, ox)
	}
	imgY := func(wy float32) float64 { return float64((wy - oy + le.scroll.Y) / z) }

	tt.Move(450, 200)
	tt.Press(450, 200)
	startY := imgY(200)
	if s := le.d.ed.draft; s == nil || !nearPt(s.Y1, startY) {
		t.Fatalf("按下起草稿 %+v", s)
	}
	viewBottom := imgY(600) // 初始视口下缘对应的图片 pt
	tt.Move(450, 590)       // 贴近视口下缘（10pt 内）
	if le.scroll.Y <= 0 {
		t.Fatalf("贴近下缘应自动往下滚 %v", le.scroll.Y)
	}
	if s := le.d.ed.draft; !nearPt(s.Y2, imgY(590)) {
		t.Fatalf("滚动中终点跟着指针下的图片位置 Y2=%v want=%v", s.Y2, imgY(590))
	}
	longSettleScroll(tt, le)
	if le.scroll.MaxY <= 0 || le.scroll.Y != le.scroll.MaxY {
		t.Fatalf("指针不动应一直滚到底 %v / %v", le.scroll.Y, le.scroll.MaxY)
	}
	s := le.d.ed.draft
	if s.Y2 <= viewBottom || s.Y2 != le.d.H || !nearPt(s.Y1, startY) {
		t.Fatalf("终点应延伸到初始视口（%v）以外、滚到底夹在图下边 %v：%+v", viewBottom, le.d.H, s)
	}

	top := oy - 16 + 8 // 视口上缘（画布外留白 16）以内 8pt
	tt.Move(450, top)
	longSettleScroll(tt, le)
	if le.scroll.Y != 0 {
		t.Fatalf("贴近上缘应自动滚回顶部 %v", le.scroll.Y)
	}
	if s := le.d.ed.draft; s.Y2 != 0 {
		t.Fatalf("指针在图上方：终点夹在图上边 %+v", s)
	}
	tt.Release(450, top)
	tt.Frame()
	sh := le.d.ed.hist.Shapes
	if le.d.ed.draft != nil || len(sh) != 1 || sh[0].Kind != shot.Mosaic || sh[0].Y2 != 0 || !nearPt(sh[0].Y1, startY) {
		t.Fatalf("松手落下打码框 %+v", sh)
	}
	tt.Move(450, 590)
	tt.Frame()
	tt.Frame()
	if le.scroll.Y != 0 {
		t.Fatalf("松手后贴边不再滚 %v", le.scroll.Y)
	}
	_ = a
}

// 拖着打码框不动鼠标、滚轮 / 触控板滚动：终点随滚动量实时同步（图比窗口宽缩小显示时按倍率换算），松手落在同一处。
func TestLongEditorDragFollowsWheel(t *testing.T) {
	for _, wide := range []bool{false, true} {
		a, le, tt := longTest(t, nil)
		if wide {
			le.d.W, le.d.H = 2000, 7500 // 宽于窗口：等比缩小显示
		}
		le.d.ed.tool = shot.Mosaic
		tt.Frame()
		z := float64(le.z)
		if wide != (z < 1) {
			t.Fatalf("wide=%v z=%v", wide, z)
		}
		ox, oy := longPageOrigin(t, le, tt, 450, 200)
		tt.Move(450, 200)
		tt.Press(450, 200)
		tt.Move(470, 300)
		s := le.d.ed.draft
		if s == nil || !nearPt(s.X2, float64(470-ox)/z) || !nearPt(s.Y2, float64(300-oy)/z) {
			t.Fatalf("z=%v 拖动终点按倍率换算 %+v", z, s)
		}
		y2 := s.Y2
		tt.Scroll(470, 300, 0, 120) // 指针不动滚 120pt（显示）
		if le.scroll.Y != 120 {
			t.Fatalf("z=%v 滚动区应滚 120 %v", z, le.scroll.Y)
		}
		s = le.d.ed.draft
		if !nearPt(s.Y2-y2, 120/z) || !nearPt(s.X2, float64(470-ox)/z) {
			t.Fatalf("z=%v 终点应随滚动下移 120/z=%v，实际 %v", z, 120/z, s.Y2-y2)
		}
		tt.Release(470, 300)
		tt.Frame()
		sh := le.d.ed.hist.Shapes
		if len(sh) != 1 || !nearPt(sh[0].Y2, y2+120/z) {
			t.Fatalf("z=%v 松手位置与同步终点一致 %+v want Y2=%v", z, sh, y2+120/z)
		}
		_ = a
	}
}

// 缩小显示（z<1）时贴边自动滚：每一步滚动量换算成图片 pt 补给终点，与指针下的图片位置一致。
func TestLongEditorDragAutoScrollZoomed(t *testing.T) {
	_, le, tt := longTest(t, nil)
	le.d.W, le.d.H = 2000, 7500
	le.d.ed.tool = shot.RectK
	tt.Frame()
	z := le.z
	if z >= 1 {
		t.Fatalf("z=%v", z)
	}
	_, oy := longPageOrigin(t, le, tt, 450, 200)
	tt.Move(450, 200)
	tt.Press(450, 200)
	tt.Move(450, 595)
	tt.Frame()
	sy := le.scroll.Y
	if sy <= 0 || sy >= le.scroll.MaxY {
		t.Fatalf("应在往下滚、还没到底 %v / %v", sy, le.scroll.MaxY)
	}
	want := float64(595-oy+sy) / z
	if s := le.d.ed.draft; !nearPt(s.Y2, want) {
		t.Fatalf("终点 = (窗口 y − 原点 + 滚动量) / z：%v want %v", s.Y2, want)
	}
	tt.Release(450, 595)
	if sh := le.d.ed.hist.Shapes; len(sh) != 1 || !nearPt(sh[0].Y2, float64(595-oy+le.scroll.Y)/z) {
		t.Fatalf("松手落点 %+v", sh)
	}
}

// 拖动已有打码框（整体平移）贴近下缘：自动滚到底，框跟着下移、夹在图内，松手落下。
func TestLongEditorMoveShapeAutoScroll(t *testing.T) {
	_, le, tt := longTest(t, nil)
	e := &le.d.ed
	e.tool = shot.Mosaic
	e.hist = shot.PushShape(e.hist, &shot.Shape{Kind: shot.Mosaic, X1: 100, Y1: 100, X2: 300, Y2: 200, Color: redactBlack, Size: 1})
	tt.Frame()
	ox, oy := longPageOrigin(t, le, tt, 450, 500) // 图片 y≈400：空白处
	cx, cy := ox+200, oy+150                      // 框中心
	tt.Move(cx, cy)
	tt.Press(cx, cy)
	if e.edrag == nil {
		t.Fatal("按在框上应拿起已有图形")
	}
	tt.Move(cx, 592)
	longSettleScroll(tt, le)
	if le.scroll.Y != le.scroll.MaxY || le.scroll.Y <= 0 {
		t.Fatalf("应滚到底 %v / %v", le.scroll.Y, le.scroll.MaxY)
	}
	if p := e.preview; p == nil || p.Y2 != le.d.H || p.Y1 != le.d.H-100 || p.X1 != 100 {
		t.Fatalf("预览框应下移到图底、夹在图内 %+v", p)
	}
	tt.Release(cx, 592)
	tt.Frame()
	if sh := e.hist.Shapes; len(sh) != 1 || sh[0].Y1 != 1400 || sh[0].Y2 != 1500 || e.edrag != nil {
		t.Fatalf("松手落在图底 %+v", sh)
	}
}

// 拖动裁剪框贴近下缘：自动滚到底，框跟着下移、尺寸不变、贴图下边停住。
func TestLongEditorCropDragAutoScroll(t *testing.T) {
	_, le, tt := longTest(t, nil)
	le.cropping = true
	le.crop = &shot.Rect{X: 50, W: 300, H: 400}
	tt.Frame()
	tt.Move(450, 250)
	tt.Press(450, 250)
	g := le.cropDrag
	if g == nil || g.handle != "" {
		t.Fatalf("框内按下应整体拖动 %+v", g)
	}
	tt.Move(450, 592)
	tt.Frame()
	if le.scroll.Y <= 0 || le.crop.Y <= 0 {
		t.Fatalf("贴边应滚动、框跟着下移 scroll=%v crop=%+v", le.scroll.Y, *le.crop)
	}
	longSettleScroll(tt, le)
	if c := *le.crop; le.scroll.Y != le.scroll.MaxY || c.H != 400 || c.W != 300 || c.Y+c.H != le.d.H {
		t.Fatalf("滚到底：框贴图下边停住 scroll=%v/%v crop=%+v", le.scroll.Y, le.scroll.MaxY, c)
	}
	tt.Release(450, 592)
	tt.Frame()
	if le.cropDrag != nil || le.crop.Y != 1100 {
		t.Fatalf("松手 %+v %+v", le.cropDrag, *le.crop)
	}
}

// 拖动中按 Esc：只放弃这一下拖动——新画的不落下、已有图形与裁剪框回到按下前（含没裁过的整张），不再贴边滚，松手不提交，工具 / 裁剪模式不变。
func TestLongEditorEscCancelsDrag(t *testing.T) {
	t.Run("裁剪框整张", func(t *testing.T) {
		_, le, tt := longTest(t, nil)
		le.cropping = true // 裁剪行把画布往下推：原点在裁剪模式下量（没裁过时框内按下不起拖动，只记下指针的图片坐标）
		tt.Frame()
		tt.Move(450, 300)
		tt.Press(450, 300)
		ox, oy := 450-float32(le.ptrX), 300-float32(le.ptrY)
		tt.Release(450, 300)
		tt.Advance(time.Second)
		tt.Move(ox+398, oy+2)
		tt.Press(ox+398, oy+2) // 右上角手柄（没裁过：整张图的角；8pt 内，落在画布里）
		tt.Move(ox+300, oy+200)
		if le.crop == nil || le.cropDrag == nil {
			t.Fatal("拖手柄应出裁剪框")
		}
		tt.Key(0, ui.KeyEscape)
		if le.crop != nil || le.cropDrag != nil || !le.cropping {
			t.Fatalf("Esc 应放回整张、仍在裁剪 crop=%+v", le.crop)
		}
		tt.Release(ox+300, oy+200)
		if le.crop != nil {
			t.Fatalf("松手不再出框 %+v", le.crop)
		}
	})
	t.Run("新画的打码框", func(t *testing.T) {
		_, le, tt := longTest(t, nil)
		le.d.ed.tool = shot.Mosaic
		tt.Frame()
		tt.Move(450, 200)
		tt.Press(450, 200)
		tt.Move(450, 590)
		if le.scroll.Y <= 0 || le.d.ed.draft == nil {
			t.Fatalf("贴边应在滚 %v", le.scroll.Y)
		}
		tt.Key(0, ui.KeyEscape)
		sy := le.scroll.Y
		tt.Frame()
		tt.Frame()
		if le.d.ed.draft != nil || le.scroll.Y != sy {
			t.Fatalf("Esc 后丢掉草稿、停止滚动 %v → %v", sy, le.scroll.Y)
		}
		tt.Release(450, 590)
		tt.Frame()
		if len(le.d.ed.hist.Shapes) != 0 || le.d.ed.tool != shot.Mosaic {
			t.Fatalf("松手不提交、工具不变 %+v %q", le.d.ed.hist.Shapes, le.d.ed.tool)
		}
	})
	t.Run("已有打码框", func(t *testing.T) {
		_, le, tt := longTest(t, nil)
		e := &le.d.ed
		e.tool = shot.Mosaic
		orig := &shot.Shape{Kind: shot.Mosaic, X1: 100, Y1: 100, X2: 300, Y2: 200, Color: redactBlack, Size: 1}
		e.hist = shot.PushShape(e.hist, orig)
		tt.Frame()
		ox, oy := longPageOrigin(t, le, tt, 450, 500)
		tt.Move(ox+200, oy+150)
		tt.Press(ox+200, oy+150)
		tt.Move(ox+200, 590)
		if e.preview == nil || e.preview.Y1 <= 100 || le.scroll.Y <= 0 {
			t.Fatalf("拖动中预览下移、在滚 %+v %v", e.preview, le.scroll.Y)
		}
		tt.Key(0, ui.KeyEscape)
		sy := le.scroll.Y
		tt.Frame()
		tt.Release(ox+200, 590)
		tt.Frame()
		if e.edrag != nil || e.preview != nil || le.scroll.Y != sy || len(e.hist.Shapes) != 1 || e.hist.Shapes[0] != orig || len(e.hist.Undo) != 1 {
			t.Fatalf("Esc 后框回原处、不滚、松手不进历史 %+v undo=%d", e.hist.Shapes, len(e.hist.Undo))
		}
	})
	t.Run("裁剪框", func(t *testing.T) {
		_, le, tt := longTest(t, nil)
		le.cropping = true
		le.crop = &shot.Rect{X: 50, W: 300, H: 400}
		tt.Frame()
		tt.Move(450, 250)
		tt.Press(450, 250)
		tt.Move(450, 592)
		if le.crop.Y <= 0 || le.scroll.Y <= 0 {
			t.Fatalf("拖动中框下移、在滚 %+v %v", *le.crop, le.scroll.Y)
		}
		tt.Key(0, ui.KeyEscape)
		sy := le.scroll.Y
		tt.Frame()
		tt.Release(450, 592)
		tt.Frame()
		if *le.crop != (shot.Rect{X: 50, W: 300, H: 400}) || le.scroll.Y != sy || !le.cropping {
			t.Fatalf("Esc 后框回按下前、不滚、仍在裁剪 %+v", *le.crop)
		}
	})
}

// 拖动中点工具栏换工具：放弃这一下拖动，松手不提交。
func TestLongEditorToolSwitchCancelsDrag(t *testing.T) {
	a, le, tt := longTest(t, nil)
	le.d.ed.tool = shot.Mosaic
	tt.Frame()
	press(a, le, ui.InputPointerDown, 100, 100)
	press(a, le, ui.InputPointerMove, 200, 300)
	if err := tt.Click("矩形"); err != nil {
		t.Fatal(err)
	}
	if le.d.ed.draft != nil || le.d.ed.tool != shot.RectK {
		t.Fatalf("换工具应丢掉草稿 %+v %q", le.d.ed.draft, le.d.ed.tool)
	}
	press(a, le, ui.InputPointerUp, 200, 300)
	if len(le.d.ed.hist.Shapes) != 0 {
		t.Fatalf("松手不提交 %+v", le.d.ed.hist.Shapes)
	}
}

// 滚轮 / 触控板滚动后、下一帧布局前就移动或松手：指针局部坐标还按上一帧布局算，补上这段滚动量（按倍率换算）——
// 新画图形、移动已有图形、拖裁剪框的落点都不漏算。
func TestLongEditorScrollBeforeLayout(t *testing.T) {
	for _, wide := range []bool{false, true} {
		a, le, tt := longTest(t, nil)
		if wide {
			le.d.W, le.d.H = 2000, 7500
		}
		le.d.ed.tool = shot.Mosaic
		tt.Frame()
		z := le.z
		press(a, le, ui.InputPointerDown, 100, 100)
		press(a, le, ui.InputPointerMove, 100, 200)
		le.scroll.Y = 150 // 滚动区已滚，还没布局
		press(a, le, ui.InputPointerMove, 100, 200)
		if s := le.d.ed.draft; !nearPt(s.Y2, 200+150/z) {
			t.Fatalf("z=%v 移动：终点补上滚动量 %v want %v", z, s.Y2, 200+150/z)
		}
		le.scroll.Y = 250
		press(a, le, ui.InputPointerUp, 100, 200)
		if sh := le.d.ed.hist.Shapes; len(sh) != 1 || !nearPt(sh[0].Y2, 200+250/z) || !nearPt(sh[0].Y1, 100) {
			t.Fatalf("z=%v 松手：落点补上滚动量 %+v want Y2=%v", z, sh, 200+250/z)
		}
	}

	a, le, tt := longTest(t, nil)
	e := &le.d.ed
	e.hist = shot.PushShape(e.hist, &shot.Shape{Kind: shot.Mosaic, X1: 100, Y1: 100, X2: 300, Y2: 200, Color: redactBlack, Size: 1})
	tt.Frame()
	press(a, le, ui.InputPointerDown, 200, 150)
	le.scroll.Y = 100
	press(a, le, ui.InputPointerUp, 200, 150)
	if sh := e.hist.Shapes; sh[0].Y1 != 200 || sh[0].Y2 != 300 {
		t.Fatalf("移动已有图形：指针没动、滚了 100，框下移 100 %+v", sh[0])
	}

	le.scroll.Y = 0
	tt.Frame()
	le.cropping = true
	le.crop = &shot.Rect{X: 50, Y: 100, W: 200, H: 300}
	tt.Frame()
	press(a, le, ui.InputPointerDown, 150, 250)
	le.scroll.Y = 80
	press(a, le, ui.InputPointerUp, 150, 250)
	if *le.crop != (shot.Rect{X: 50, Y: 180, W: 200, H: 300}) || le.cropDrag != nil {
		t.Fatalf("裁剪框：松手时补上滚动量再结束 %+v", *le.crop)
	}
}

func pressMod(a *app, le *longEditor, kind ui.InputKind, x, y float32, mods ui.Modifiers) {
	a.longInput(le, ui.InputEvent{Kind: kind, X: x * float32(le.z), Y: y * float32(le.z), Mods: mods})
}

// ⇧ 直线吸附 45° 后出界：沿吸附方向截短到图边（角度不变），预览与松手一致。
func TestLongEditorShiftLineStaysInside(t *testing.T) {
	a, le, tt := longTest(t, nil)
	le.d.ed.tool = shot.Line
	tt.Frame()
	for _, c := range []struct{ x1, y1, x, y, wx, wy float64 }{
		{390, 100, 400, 120, 400, 110}, // 右缘：吸附到 (406,116) → 截到 (400,110)
		{390, 300, 450, 312, 400, 310}, // 指针在图外：先夹到 (400,312)，吸附到 (401,311) → 截到 (400,310)
		{3, 100, 0, 104, 0, 103},       // 左缘：吸附到 (-1,104) → 截到 (0,103)
	} {
		pressMod(a, le, ui.InputPointerDown, float32(c.x1), float32(c.y1), ui.Shift)
		pressMod(a, le, ui.InputPointerMove, float32(c.x), float32(c.y), ui.Shift)
		if s := le.d.ed.draft; !nearPt(s.X2, c.wx) || !nearPt(s.Y2, c.wy) {
			t.Fatalf("预览 %+v → (%v,%v) want (%v,%v)", c, s.X2, s.Y2, c.wx, c.wy)
		}
		pressMod(a, le, ui.InputPointerUp, float32(c.x), float32(c.y), ui.Shift)
		sh := le.d.ed.hist.Shapes
		if s := sh[len(sh)-1]; !nearPt(s.X2, c.wx) || !nearPt(s.Y2, c.wy) {
			t.Fatalf("松手 %+v → (%v,%v)", c, s.X2, s.Y2)
		}
	}
}

// 指针不动时按下 / 松开 ⇧：预览按当前修饰键重算，松手提交与最后的预览一致（不跳）。
func TestLongEditorShiftTogglePreview(t *testing.T) {
	a, le, tt := longTest(t, nil)
	le.d.ed.tool = shot.Line
	tt.Frame()
	press(a, le, ui.InputPointerDown, 100, 100)
	press(a, le, ui.InputPointerMove, 200, 130)
	sx, sy := shot.DragEnd(shot.Line, 100, 100, 200, 130, true)
	tt.HoldModifiers(ui.Shift)
	if s := le.d.ed.draft; s.X2 != sx || s.Y2 != sy {
		t.Fatalf("按下 ⇧：预览吸附 (%v,%v) want (%v,%v)", s.X2, s.Y2, sx, sy)
	}
	tt.HoldModifiers(0)
	if s := le.d.ed.draft; s.X2 != 200 || s.Y2 != 130 {
		t.Fatalf("松开 ⇧：预览回到指针 %+v", s)
	}
	tt.HoldModifiers(ui.Shift)
	preview := *le.d.ed.draft
	pressMod(a, le, ui.InputPointerUp, 200, 130, ui.Shift)
	if sh := le.d.ed.hist.Shapes; len(sh) != 1 || sh[0].X2 != preview.X2 || sh[0].Y2 != preview.Y2 {
		t.Fatalf("松手与预览一致 %+v vs %+v", sh, preview)
	}
}

// 画笔按住停在下缘：一路自动滚到底，新点都在图内、最后一点贴图下边。
func TestLongEditorPenAutoScroll(t *testing.T) {
	_, le, tt := longTest(t, nil)
	le.d.ed.tool = shot.Pen
	tt.Frame()
	tt.Move(450, 200)
	tt.Press(450, 200)
	tt.Move(450, 592)
	longSettleScroll(tt, le)
	pts := le.d.ed.draft.Points
	if le.scroll.Y != le.scroll.MaxY || len(pts) < 5 || pts[len(pts)-1].Y != le.d.H {
		t.Fatalf("滚到底、最后一点贴图下边 scroll=%v/%v n=%d last=%+v", le.scroll.Y, le.scroll.MaxY, len(pts), pts[len(pts)-1])
	}
	for _, p := range pts {
		if p.Y < 0 || p.Y > le.d.H {
			t.Fatalf("点出界 %+v", p)
		}
	}
	tt.Release(450, 592)
	if len(le.d.ed.hist.Shapes) != 1 {
		t.Fatal("松手落下画笔")
	}
}

// 按住 ⇧ 画直线时按 Esc（键带 ⇧）：同样放弃这一下拖动；画布拿着焦点，Esc 当场处理（拖动中没有登记 Esc 快捷键，只有这条路）。
func TestLongEditorShiftEscCancelsDrag(t *testing.T) {
	_, le, tt := longTest(t, nil)
	le.d.ed.tool = shot.Line
	tt.Frame()
	tt.Move(300, 200)
	tt.Press(300, 200)
	tt.Move(400, 230)
	tt.HoldModifiers(ui.Shift)
	if s := le.d.ed.draft; s == nil || s.Y2 != s.Y1 {
		t.Fatalf("按住 ⇧：预览吸附成水平线 %+v", s)
	}
	tt.Key(ui.Shift, ui.KeyEscape)
	if le.d.ed.draft != nil {
		t.Fatal("⇧Esc 应放弃拖动")
	}
	tt.Release(400, 230)
	tt.Frame()
	if len(le.d.ed.hist.Shapes) != 0 || le.d.ed.tool != shot.Line {
		t.Fatalf("松手不提交、工具不变 %+v %q", le.d.ed.hist.Shapes, le.d.ed.tool)
	}
}

// 先按 Esc、下一帧布局前就松手（Esc 与松手同帧到达）：Esc 在输入回调里当场放弃，随后的松手不提交——不会先提交后取消。
func TestLongEditorEscThenReleaseSameFrame(t *testing.T) {
	for _, mods := range []ui.Modifiers{0, ui.Shift} {
		a, le, tt := longTest(t, nil)
		e := &le.d.ed
		e.tool = shot.Mosaic
		tt.Frame()
		tt.Move(450, 200)
		tt.Press(450, 200)
		tt.Move(500, 300)
		if e.draft == nil {
			t.Fatal("拖动中应有草稿")
		}
		if !a.longInput(le, ui.InputEvent{Kind: ui.InputKeyDown, Key: ui.KeyEscape, Mods: mods}) {
			t.Fatalf("mods=%v 拖动中 Esc 应在输入回调里接下", mods)
		}
		a.longInput(le, ui.InputEvent{Kind: ui.InputPointerUp, X: 250, Y: 284, Clicks: 1})
		if e.draft != nil || len(e.hist.Shapes) != 0 || len(e.hist.Undo) != 0 || e.tool != shot.Mosaic {
			t.Fatalf("mods=%v 同帧松手不提交 %+v", mods, e.hist.Shapes)
		}
		if a.longInput(le, ui.InputEvent{Kind: ui.InputKeyDown, Key: ui.KeyEscape}) {
			t.Fatal("没在拖时 Esc 不在回调里接，交给快捷键（收工具 / 关窗）")
		}
		tt.Release(500, 300)
	}
}

// 裁剪框左缘 X=3（吸附范围内）：框内原地单击松手，框不动；按下后滚过、指针没动就松手，仍按滚动量补算。
func TestLongEditorCropClickNoSnap(t *testing.T) {
	a, le, tt := longTest(t, nil)
	le.cropping = true
	orig := shot.Rect{X: 3, Y: 100, W: 200, H: 300}
	le.crop = &orig
	tt.Frame()
	press(a, le, ui.InputPointerDown, 100, 250)
	press(a, le, ui.InputPointerUp, 100, 250)
	if *le.crop != orig || le.cropDrag != nil {
		t.Fatalf("原地单击不应被吸附拉偏 %+v", *le.crop)
	}
	press(a, le, ui.InputPointerDown, 100, 250)
	le.scroll.Y = 40 // 滚动区已滚、还没布局
	press(a, le, ui.InputPointerUp, 100, 250)
	if c := *le.crop; c.Y != 140 || c.W != 200 || c.H != 300 {
		t.Fatalf("滚过后松手应补算 %+v", c)
	}
}

// 裁剪框左缘 X=3 按住不动、切换 ⇧：⇧ 只约束新画的直线，框不重算、不被贴边吸附拉偏；已有图形同理不出预览。
func TestLongEditorShiftToggleNoSnap(t *testing.T) {
	a, le, tt := longTest(t, nil)
	le.cropping = true
	orig := shot.Rect{X: 3, Y: 100, W: 200, H: 300}
	le.crop = &orig
	tt.Frame()
	press(a, le, ui.InputPointerDown, 100, 250)
	tt.HoldModifiers(ui.Shift)
	tt.HoldModifiers(0)
	if le.cropDrag == nil || *le.crop != orig {
		t.Fatalf("按住裁剪框切 ⇧ 不应吸附 %+v", *le.crop)
	}
	press(a, le, ui.InputPointerUp, 100, 250)
	if *le.crop != orig {
		t.Fatalf("原地松手框不动 %+v", *le.crop)
	}

	le.cropping, le.crop = false, nil
	e := &le.d.ed
	e.hist = shot.PushShape(e.hist, &shot.Shape{Kind: shot.Mosaic, X1: 100, Y1: 100, X2: 300, Y2: 200, Color: redactBlack, Size: 1})
	tt.Frame()
	press(a, le, ui.InputPointerDown, 200, 150)
	tt.HoldModifiers(ui.Shift)
	if e.edrag == nil || e.preview != nil {
		t.Fatalf("按住已有图形切 ⇧ 不重算 %+v", e.preview)
	}
	press(a, le, ui.InputPointerUp, 200, 150)
	tt.HoldModifiers(0)
}

// 拖动首帧布局之前就按 Esc（按下 / 移动 / Esc / 松手都在下一帧前，空闲帧的 Esc 登记还在）：Esc 走真实按键派发——
// 空闲帧登记的是浮层快捷键、不占键，画布拿着焦点当场放弃；随后的松手不提交，工具也没被 Esc 收起。
func TestLongEditorEscBeforeFirstDragFrame(t *testing.T) {
	a, le, tt := longTest(t, nil)
	e := &le.d.ed
	e.tool = shot.Mosaic
	tt.Frame()
	longPageOrigin(t, le, tt, 450, 200) // 真实按下 / 松开一次：画布拿到焦点，随后空闲帧照常登记 Esc
	tt.Frame()
	press(a, le, ui.InputPointerDown, 100, 100) // 不跑帧：没有拖动帧，登记仍是空闲帧那份
	press(a, le, ui.InputPointerMove, 200, 300)
	if e.draft == nil {
		t.Fatal("应在拖")
	}
	tt.Key(0, ui.KeyEscape)
	if e.draft != nil || e.tool != shot.Mosaic {
		t.Fatalf("首帧前的 Esc 应当场放弃拖动、不收工具 draft=%+v tool=%q", e.draft, e.tool)
	}
	press(a, le, ui.InputPointerUp, 200, 300)
	if len(e.hist.Shapes) != 0 {
		t.Fatalf("随后的松手不提交 %+v", e.hist.Shapes)
	}
	tt.Key(0, ui.KeyEscape) // 空闲时 Esc 照常经快捷键：收起工具
	if e.tool != "" {
		t.Fatalf("空闲 Esc 收起工具 %q", e.tool)
	}
}
