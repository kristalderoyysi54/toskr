package main

import (
	"bytes"
	"compress/zlib"
	"encoding/binary"
	"errors"
	"hash/crc32"
	"image"
	"image/png"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/egoist/mygo"
	"github.com/egoist/mygo/ui"

	"github.com/toskr/native/internal/ai"
	"github.com/toskr/native/internal/macos"
	"github.com/toskr/native/internal/shot"
	"github.com/toskr/native/internal/store"
)

// 数字键选工具（再按一次退出）；选中标注后方向键只挪标注，连按并成一步撤销。
func TestShotNumberAndArrowKeys(t *testing.T) {
	_, d, tt := shotTest(t)
	shotSelect(t, tt, d)
	tt.Key(0, ui.Key2)
	tt.Frame()
	if d.ed.tool != shot.RectK {
		t.Fatalf("2 选矩形，实为 %q", d.ed.tool)
	}
	dragOn(tt, 40, 80, 120, 140)
	tt.Key(0, ui.Key2)
	tt.Frame()
	if d.ed.tool != "" || len(d.ed.hist.Shapes) != 1 {
		t.Fatalf("再按 2 退出工具：%q %d", d.ed.tool, len(d.ed.hist.Shapes))
	}
	sel, was := *d.ed.sel, *d.ed.hist.Shapes[0]
	d.ed.picked = d.ed.hist.Shapes[0]
	tt.Frame()
	tt.Key(0, ui.KeyRight)
	tt.Key(ui.Shift, ui.KeyDown)
	tt.Frame()
	if s := d.ed.hist.Shapes[0]; s.X1 != was.X1+1 || s.Y1 != was.Y1+10 || *d.ed.sel != sel {
		t.Fatalf("方向键挪标注、选区不动：%+v → %+v，选区 %+v", was, *s, *d.ed.sel)
	}
	tt.Key(ui.Cmd, ui.KeyZ)
	tt.Frame()
	if s := d.ed.hist.Shapes[0]; s.X1 != was.X1 || s.Y1 != was.Y1 {
		t.Fatalf("连按算一步撤销：%+v", *s)
	}
}

// ⌘⏎ 直接发送；刚用 ⌘⏎ 写完标注文字的那一下不算（TestShotTextAndCallout），过后照常。
func TestShotCmdEnterSends(t *testing.T) {
	a, d, tt := shotTest(t)
	a.sys = &recSys{}
	a.target = macos.FrontApp{PID: 77, Name: "备忘录"}
	shotSelect(t, tt, d)
	d.ed.typedAt = time.Now()
	tt.Key(ui.Cmd, ui.KeyEnter)
	tt.Frame()
	if a.shot == nil {
		t.Fatal("刚写完文字时 ⌘⏎ 不发送")
	}
	d.ed.typedAt = time.Now().Add(-time.Second)
	tt.Key(ui.Cmd, ui.KeyEnter)
	tt.Frame()
	if a.shot != nil || len(a.store.Section(store.SectionClipboard)) != 1 {
		t.Fatal("⌘⏎ 应结束截图并存入「剪贴」后发送")
	}
	submitPending(a)
	deliverSettled(t, a)
}

// Esc 清掉带标注的选区：原处提示可找回，⌘Z 连选区带标注放回。
func TestShotClearedRestore(t *testing.T) {
	a, d, tt := shotTest(t)
	shotSelect(t, tt, d)
	tt.Key(0, ui.Key2)
	tt.Frame()
	dragOn(tt, 40, 80, 120, 140)
	sel := *d.ed.sel
	for i := 0; i < 4 && d.ed.sel != nil; i++ {
		tt.Key(0, ui.KeyEscape)
		tt.Frame()
	}
	if a.shot == nil || d.ed.sel != nil || !tt.HasText("已清空 1 个标注 · ⌘Z 恢复") {
		t.Fatalf("Esc 清掉选区、截图还在、说明怎么找回 %v", tt.Texts())
	}
	tt.Key(ui.Cmd, ui.KeyZ)
	tt.Frame()
	if d.ed.sel == nil || *d.ed.sel != sel || len(d.ed.hist.Shapes) != 1 || tt.HasText("已清空") {
		t.Fatalf("⌘Z 放回选区和标注 %+v %d", d.ed.sel, len(d.ed.hist.Shapes))
	}
}

// 选不选工具，按钮行的位置都不变；没有标注的选区清掉时不提示。
func TestShotToolbarStaysPut(t *testing.T) {
	for _, sel := range [][4]float32{{300, 200, 900, 400}, {300, 380, 900, 590}, {4, 4, 1196, 596}} {
		_, d, tt := wideShotTest(t, sel[0], sel[1], sel[2], sel[3])
		tt.Frame()
		was, _ := tt.Find("矩形")
		tt.Key(0, ui.Key2)
		tt.Frame()
		tt.Frame()
		now, _ := tt.Find("矩形")
		if d.ed.tool != shot.RectK || was != now || now.Y < 0 || now.Y+now.H > 600 {
			t.Fatalf("选区 %v：选工具前 %+v 后 %+v", sel, was, now)
		}
	}
}

// 打码等结果写在选区旁（遮罩盖住气泡），编辑窗照旧用气泡。
func TestShotSayPlace(t *testing.T) {
	a, d, tt := shotTest(t)
	shotSelect(t, tt, d)
	a.shotSay(&d.ed, "ok", "已打码 2 处", "气泡里的话")
	tt.Frame()
	if !tt.HasText("已打码 2 处") || a.hudText != "" {
		t.Fatalf("遮罩里写在选区旁 %v / %q", tt.Texts(), a.hudText)
	}
	a.shotSay(&shotEditor{}, "ok", "已打码 2 处", "气泡里的话")
	if a.hudText != "气泡里的话" {
		t.Fatalf("编辑窗用气泡 %q", a.hudText)
	}
}

// 聚光灯框内的像素与没加聚光灯时逐个相同（以前位图重采样，字会发虚）。
func TestShotSpotlightKeepsPixels(t *testing.T) {
	_, d, _ := shotTest(t)
	sel := shot.Rect{W: 100, H: 100}
	plain := renderShot(d, sel, nil, shotFrame{})
	lit := renderShot(d, sel, []*shot.Shape{{Kind: shot.Spotlight, X1: 10, Y1: 10, X2: 80, Y2: 80}}, shotFrame{})
	for y := 24; y < 156; y++ {
		o := y*plain.Stride + 24*4
		if !bytes.Equal(plain.Pix[o:o+132*4], lit.Pix[o:o+132*4]) {
			t.Fatalf("第 %d 行与原图不同", y)
		}
	}
}

// 放大镜：十六进制与 rgb 两行，说明各自的复制键。
func TestShotLoupeTwoLines(t *testing.T) {
	a, _, tt := shotTest(t)
	a.sys = &recSys{}
	tt.Move(100, 80)
	tt.Frame()
	if !tt.HasText("#C8A080") || !tt.HasText("200, 160, 128") {
		t.Fatalf("两行色值 %v", tt.Texts())
	}
	tt.Key(ui.Shift, ui.KeyC)
	tt.Frame()
	if clips := a.store.Section(store.SectionClipboard); len(clips) != 1 || clips[0].Text != "rgb(200, 160, 128)" {
		t.Fatalf("⇧C 复制 rgb %+v", clips)
	}
}

// pngWithICC：一张纯色 PNG，带上指定的色彩配置。
func pngWithICC(t *testing.T, icc []byte, r, g, b uint8) string {
	t.Helper()
	img := image.NewRGBA(image.Rect(0, 0, 4, 4))
	for i := 0; i < len(img.Pix); i += 4 {
		img.Pix[i], img.Pix[i+1], img.Pix[i+2], img.Pix[i+3] = r, g, b, 255
	}
	var raw, z bytes.Buffer
	_ = png.Encode(&raw, img)
	w := zlib.NewWriter(&z)
	_, _ = w.Write(icc)
	w.Close()
	body := append([]byte("iCCPicc\x00\x00"), z.Bytes()...)
	chunk := binary.BigEndian.AppendUint32(nil, uint32(len(body)-4))
	chunk = append(chunk, body...)
	chunk = binary.BigEndian.AppendUint32(chunk, crc32.ChecksumIEEE(body))
	const ihdr = 8 + 25
	p := filepath.Join(t.TempDir(), "icc.png")
	if err := os.WriteFile(p, slices.Concat(raw.Bytes()[:ihdr], chunk, raw.Bytes()[ihdr:]), 0o600); err != nil {
		t.Fatal(err)
	}
	return p
}

// 广色域屏的截图：像素按图里带的配置换算到 sRGB（Display P3 的 EB4E3D 就是 sRGB 的 FF3B30）。
func TestScreenshotColorProfile(t *testing.T) {
	icc, err := os.ReadFile("/System/Library/ColorSync/Profiles/Display P3.icc")
	if err != nil {
		t.Skip("没有 Display P3 配置")
	}
	p := pngWithICC(t, icc, 0xEB, 0x4E, 0x3D)
	head, _ := os.ReadFile(p)
	if name := pngProfile(head); !strings.Contains(name, "Display P3") || !needsSRGB(name) {
		t.Fatalf("配置名 %q", name)
	}
	img := macos.PNGToSRGB(p)
	if img == nil {
		t.Fatal("换算失败")
	}
	for i, want := range []int{0xFF, 0x3B, 0x30} {
		if d := int(img.Pix[i]) - want; d < -2 || d > 2 {
			t.Fatalf("换算后 %v，应约为 FF3B30", img.Pix[:4])
		}
	}
	if needsSRGB("") || needsSRGB("sRGB IEC61966-2.1") {
		t.Fatal("没带配置或就是 sRGB 的不换算")
	}
}

// 长截屏不是自己按完成结束的，要说明原因；快到上限前先提醒。
func TestLongStopAndLeftNotes(t *testing.T) {
	for _, tc := range []struct {
		stop shot.Stop
		err  error
		kind string
	}{{shot.StopFinished, nil, ""}, {shot.StopLimit, nil, "warn"}, {shot.StopIdle, nil, "info"}, {shot.StopFinished, errors.New("x"), "warn"}} {
		if kind, msg := longStopNote(tc.stop, tc.err); kind != tc.kind || (msg == "") != (tc.kind == "") {
			t.Fatalf("%v %v → %q %q", tc.stop, tc.err, kind, msg)
		}
	}
	if longLeftNote(3) != "" || longLeftNote(1) != "还能再截约 1 屏" || longLeftNote(0.2) != "快到长度上限了" {
		t.Fatal("上限提醒")
	}
}

// 收起全部钉图单独记着：截图、秒切工作台放回自己藏的那些时，不把用户收起的带出来。
func TestPinStowAndUndoClose(t *testing.T) {
	a, _ := testApp(t)
	old := pinOpen
	t.Cleanup(func() { pinOpen = old })
	pinOpen = func(_ *app, p *pinWin, r mygo.Rectangle) { p.frame = &fakePinFrame{r: r} }
	img := image.NewRGBA(image.Rect(0, 0, 20, 10))
	a.pinShot(img, 300, 200, 100, 50, "说明")
	a.pinStow()
	if a.pins[0].frame.IsVisible() || len(a.pinStowItems()) != 1 || a.pinStowItems()[0].label != "显示全部钉图（1）" {
		t.Fatalf("收起后只剩「显示」 %v", a.pinStowItems())
	}
	a.pinShot(img, 10, 20, 100, 50, "")
	if len(a.pinStowItems()) != 2 {
		t.Fatalf("屏上又有新钉的：收起、显示都在 %v", a.pinStowItems())
	}
	hidden := a.hideAllPins() // 截图开始
	a.restoreHiddenPins(hidden)
	if len(hidden) != 1 || a.pins[0].frame.IsVisible() || !a.pins[1].frame.IsVisible() {
		t.Fatal("截图只放回自己藏的")
	}
	a.pinUnstow()
	if !a.pins[0].frame.IsVisible() || a.pinStowItems()[0].label != "收起全部钉图（2）" {
		t.Fatal("显示全部")
	}

	a.pins[0].alpha, a.pins[0].factor = 60, 1.5
	a.pinDismiss(slices.Clone(a.pins)...)
	if len(a.pins) != 0 || a.hudText != "已关闭 2 张钉图" {
		t.Fatalf("关闭 %d %q", len(a.pins), a.hudText)
	}
	a.hudUndo()
	if len(a.pins) != 2 || a.pins[0].alpha != 60 || a.pins[0].factor != 1.5 || a.pins[0].caption != "说明" ||
		a.pins[0].frame.Bounds() != (mygo.Rectangle{X: 300, Y: 200, Width: 100, Height: 50}) {
		t.Fatalf("撤销按原样放回 %+v", a.pins)
	}
}

// 点穿：钉图变淡、点击落到下面；它自己收不到右键了，菜单栏和 ⌘K 里要有取消，取消后回到原来的透明度。
func TestPinThru(t *testing.T) {
	a, _ := testApp(t)
	old := pinOpen
	t.Cleanup(func() { pinOpen = old })
	pinOpen = func(_ *app, p *pinWin, r mygo.Rectangle) {
		p.frame = &fakePinFrame{r: r}
		p.look()
	}
	img := image.NewRGBA(image.Rect(0, 0, 200, 100))
	a.pinShot(img, 300, 200, 100, 50, "")
	a.pinShot(img, 10, 20, 100, 50, "")
	p := a.pins[0]
	win := func(p *pinWin) *fakePinFrame { return p.frame.(*fakePinFrame) }
	p.alpha = 80
	has := func(label string) bool {
		return slices.ContainsFunc(a.sharedActions(), func(x cmdItem) bool { return x.label == label })
	}
	key := a.trayKey()
	tt := ui.NewTester(func(c *ui.Context) { a.pinView(c, p) }, 100, 50)
	tt.Frame()
	tt.RightClickAt(50, 25)
	if err := tt.ChooseMenuItem("点穿"); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	if f := win(p); !f.thru || f.opacity != .45 || win(a.pins[1]).thru {
		t.Fatalf("只点穿这一张 %+v", f)
	}
	if !has("取消点穿（1）") || a.trayKey() == key || a.hudActLabel != "取消点穿" {
		t.Fatalf("取消的入口 %q", a.hudActLabel)
	}

	a.pinDismiss(p) // 关掉再撤销：还是点穿的
	a.hudUndo()
	p = a.pins[1]
	if f := win(p); !f.thru || f.opacity != .45 || p.alpha != 80 {
		t.Fatalf("撤销关闭要原样放回 %+v", f)
	}
	a.pinSolid()
	if f := win(p); f.thru || f.opacity != .8 || has("取消点穿（1）") {
		t.Fatalf("取消后回到原来的透明度 %+v", f)
	}

	p.alpha = 40 // 本来就更淡的，不会变浓
	a.pinThru(p)
	if f := win(p); f.opacity != .4 {
		t.Fatalf("点穿不该变浓 %v", f.opacity)
	}
}

// 整块都是界面语言时换方向翻；本机翻不了的语种交给 AI，用不了就说清楚。
func TestTranslateDirections(t *testing.T) {
	old := translateLocal
	t.Cleanup(func() { translateLocal = old })
	var targets []string
	translateLocal = func(l []string, target string) ([]string, error) {
		targets = append(targets, target)
		if target == "en" {
			return []string{"Hello"}, nil
		}
		return slices.Clone(l), nil // 已是中文：原样返回
	}
	if out, msg, _ := translateTexts(ai.Config{}, []string{"你好"}); len(out) != 1 || out[0] != "Hello" || msg != "" || !slices.Equal(targets, []string{"zh-Hans", "en"}) {
		t.Fatalf("中文整块翻成英文 %v %q %v", out, msg, targets)
	}
	translateLocal = func(l []string, _ string) ([]string, error) { return slices.Clone(l), nil }
	if out, msg, _ := translateTexts(ai.Config{}, []string{"12345"}); out != nil || msg != "没有需要翻译的文字" {
		t.Fatalf("只有数字 %v %q", out, msg)
	}
	if out, msg, _ := translateTexts(ai.Config{}, []string{"こんにちは"}); out != nil || msg != "本机只能翻中英文" {
		t.Fatalf("日文且没配 AI %v %q", out, msg)
	}
	translateLocal = func([]string, string) ([]string, error) { return []string{"你好", "こんにちは"}, nil }
	if out, msg, _ := translateTexts(ai.Config{}, []string{"Hello", "こんにちは"}); len(out) != 2 || out[0] != "你好" || msg != "本机只能翻中英文" {
		t.Fatalf("翻好的照样给 %v %q", out, msg)
	}
}

// 识别面板三格切换；取消翻译后原文回来，再点一次直接用上次的译文；按住翻译按钮看原文，松手不取消。
func TestShotTranslateSwitchAndPeek(t *testing.T) {
	_, d, tt := wideShotTest(t, 20, 20, 900, 300) // 窄屏放不下整条工具条，按不到翻译按钮
	s := &shot.Shape{Kind: shot.Translate, Items: []shot.TranslatedLine{{Src: "Hello", Text: "你好", X: 30, Y: 30, W: 60, H: 12}, {Src: "OK", Text: "OK", X: 30, Y: 60, W: 30, H: 12}}}
	d.ed.hist = shot.PushShape(d.ed.hist, s)
	d.ed.transSel = *d.ed.sel
	o := &shotOCR{lines: []macos.OCRLine{{Text: "Hello"}, {Text: "OK"}}, text: "Hello\nOK", anchor: -1}
	d.ed.ocr = o
	tt.Frame()
	for _, tc := range [][2]string{{"译文", "你好\nOK"}, {"对照", "Hello\n你好\nOK"}, {"原文", "Hello\nOK"}} {
		if err := tt.Click(tc[0]); err != nil {
			t.Fatal(err)
		}
		tt.Frame()
		if o.text != tc[1] {
			t.Fatalf("「%s」 %q", tc[0], o.text)
		}
	}
	_ = tt.Click("译文")
	d.ed.ocr = nil
	tt.Frame()

	calls := 0
	stubLocal(t, func(l []string) ([]string, error) { calls++; return l, nil })
	b, ok := tt.Find("取消翻译")
	if !ok {
		t.Fatalf("没有翻译按钮 %v", tt.Texts())
	}
	tt.Move(b.X+b.W/2, b.Y+b.H/2)
	tt.Press(b.X+b.W/2, b.Y+b.H/2)
	tt.Frame()
	tt.Advance(400 * time.Millisecond)
	if !d.ed.peeked {
		t.Fatal("按住够久是看原文")
	}
	tt.Release(b.X+b.W/2, b.Y+b.H/2)
	tt.Frame()
	if d.ed.translation() == nil {
		t.Fatal("看完松手，译文还在")
	}
	_ = tt.Click("取消翻译")
	tt.Frame()
	if d.ed.translation() != nil {
		t.Fatal("点一下取消译文")
	}
	if err := tt.Click("图内翻译"); err != nil {
		t.Fatalf("%v %v", err, tt.Texts())
	}
	tt.Frame()
	if d.ed.translation() == nil || d.ed.translating || calls != 0 {
		t.Fatalf("再点直接用上次的译文 calls=%d", calls)
	}
}

// 遮罩识别面板：没认出字时只说结果和下一步；二维码网址先结束截图再打开。
func TestShotOCREmptyAndQR(t *testing.T) {
	a, d, tt := shotTest(t)
	shotSelect(t, tt, d)
	d.ed.ocr = &shotOCR{err: tr("未识别到文字"), anchor: -1}
	tt.Frame()
	if !tt.HasText("这块没有认出文字") || tt.HasText("存入「剪贴」") {
		t.Fatalf("空结果 %v", tt.Texts())
	}
	if err := tt.Click("重新框选"); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	if d.ed.sel != nil || a.shot == nil {
		t.Fatal("重新框选：清掉选区、截图还在")
	}
	shotSelect(t, tt, d)
	orig := openURL
	t.Cleanup(func() { openURL = orig })
	opened, during := "", false
	openURL = func(u string) { opened, during = u, a.shot != nil }
	d.ed.ocr = &shotOCR{qr: []string{"https://example.com/a"}, anchor: -1}
	tt.Frame()
	if err := tt.Click("打开"); err != nil {
		t.Fatalf("%v %v", err, tt.Texts())
	}
	if opened != "https://example.com/a" || during {
		t.Fatalf("打开 %q，当时截图还开着=%v", opened, during)
	}
}

// 编辑窗缩放：⌘+ 换档、⌘0 适合宽度、捏合以指针为中心、按住空格拖动平移且不画图形。
func TestLongEditorZoomAndPan(t *testing.T) {
	_, le, tt := longTest(t, nil)
	tt.Key(ui.Cmd, ui.KeyEqual)
	tt.Frame()
	if le.z != 2 || !tt.HasText("200%") {
		t.Fatalf("⌘+ 到 200%% z=%v", le.z)
	}
	x, y := 460.0, 300.0
	at := func() (float64, float64) {
		return (x + float64(le.scroll.X) - le.pageLeft(le.z)) / le.z, (y + float64(le.scroll.Y) - longPad) / le.z
	}
	ix, _ := at()
	r, _ := tt.Find("显示比例")
	top := float32(600 - le.viewH) // 顶栏等占掉的高
	if r.Y > top {
		t.Fatalf("顶栏在视口上面 %+v %v", r, top)
	}
	tt.Pinch(float32(x), float32(y)+top, 1.5)
	tt.Frame()
	if jx, _ := at(); le.z != 3 || jx-ix > 1 || ix-jx > 1 {
		t.Fatalf("捏合到 300%%、指针下的内容不动 z=%v %v → %v", le.z, ix, jx)
	}
	le.d.ed.tool = shot.Mosaic
	tt.Frame()
	sx, sy := le.scroll.X, le.scroll.Y
	tt.KeyDown(ui.KeySpace)
	tt.Press(400, 400)
	tt.Move(360, 340)
	tt.Frame()
	tt.Release(360, 340)
	tt.KeyUp(ui.KeySpace)
	tt.Frame()
	if le.scroll.X != sx+40 || le.scroll.Y != sy+60 || len(le.d.ed.hist.Shapes) != 0 || le.d.ed.draft != nil {
		t.Fatalf("空格拖动是平移 (%v,%v) → (%v,%v) 图形 %d", sx, sy, le.scroll.X, le.scroll.Y, len(le.d.ed.hist.Shapes))
	}
	tt.Key(ui.Cmd, ui.Key0)
	tt.Frame()
	if le.z != 1 || le.zoom != 0 {
		t.Fatalf("⌘0 适合宽度 z=%v", le.z)
	}
}

// 编辑窗的方向键 / 数字键 / ⌘⏎；复查打码期间什么都改不了，只有 Esc 能关。
func TestLongEditorKeysAndVerifying(t *testing.T) {
	a, le, tt := longTest(t, nil)
	a.sys = &recSys{}
	a.target = macos.FrontApp{PID: 77, Name: "备忘录"}
	tt.Key(0, ui.Key2)
	tt.Frame()
	if le.d.ed.tool != shot.RectK {
		t.Fatalf("2 选矩形 %q", le.d.ed.tool)
	}
	press(a, le, ui.InputPointerDown, 20, 20)
	press(a, le, ui.InputPointerMove, 120, 90)
	press(a, le, ui.InputPointerUp, 120, 90)
	tt.Key(0, ui.Key2)
	le.d.ed.picked = le.d.ed.hist.Shapes[0]
	tt.Frame()
	tt.Key(0, ui.KeyRight)
	tt.Frame()
	if s := le.d.ed.hist.Shapes[0]; s.X1 != 21 {
		t.Fatalf("→ 挪 1 pt %+v", s)
	}
	le.d.ed.verifying = true
	tt.Frame()
	if !tt.HasText("正在复查打码") {
		t.Fatalf("写明正在复查 %v", tt.Texts())
	}
	if done, ok := tt.Find("完成"); !ok || done.X+done.W > longEditFullW-8 {
		t.Fatalf("复查时 ✓ 仍在窗内 %+v", done)
	}
	tt.Key(0, ui.Key3)
	tt.Key(ui.Cmd, ui.KeyZ)
	_ = tt.Click("椭圆")
	tt.Key(ui.Cmd, ui.KeyEnter)
	tt.Frame()
	if le.d.ed.tool != "" || le.d.ed.hist.Shapes[0].X1 != 21 || le.closed {
		t.Fatalf("复查时不能改 %q %+v", le.d.ed.tool, le.d.ed.hist.Shapes)
	}
	le.d.ed.verifying, le.d.ed.picked = false, nil
	tt.Frame()
	tt.Key(ui.Cmd, ui.KeyEnter)
	tt.Frame()
	if !le.closed || len(a.store.Section(store.SectionClipboard)) != 1 {
		t.Fatal("⌘⏎ 发送并关窗")
	}
	submitPending(a)
	deliverSettled(t, a)
}

// 设置「截图」页第一行直接跳到快捷键页。
func TestShotSettingsKeyJump(t *testing.T) {
	a, _ := testApp(t)
	a.openSettingsState()
	a.setJump = "截图"
	tt := ui.NewTester(a.settingsView, 1040, 900)
	tt.Frame()
	tt.Frame()
	if err := tt.Click("⌃⌥A"); err != nil {
		t.Fatalf("%v %v", err, tt.Texts())
	}
	tt.Frame()
	tt.Frame()
	if a.setPage != 1 || !tt.HasText("截图快捷键：⌃⌥A，点击录制") {
		t.Fatalf("跳到快捷键页 page=%d", a.setPage)
	}
}

// TestShotToolsShots：第 6 批的目检图（TOSKR_SHOT_DIR 未设时跳过）——选中工具、识别面板三格、空结果、放大镜、编辑窗放大与复查、设置页。
func TestShotToolsShots(t *testing.T) {
	dir := os.Getenv("TOSKR_SHOT_DIR")
	if dir == "" {
		t.Skip("set TOSKR_SHOT_DIR")
	}
	for _, dark := range []bool{false, true} {
		mode := map[bool]string{false: "light", true: "dark"}[dark]
		snap := func(tt *ui.Tester, name string) {
			tt.Frame()
			tt.Frame()
			save(t, filepath.Join(dir, "b6-"+name+"-"+mode+".png"), tt.Image())
		}
		_, d, tt := wideShotTest(t, 20, 60, 880, 300)
		tt.SetDark(dark)
		tt.Key(0, ui.Key2)
		dragOn(tt, 60, 100, 200, 180)
		snap(tt, "tool")
		tt.Key(0, ui.Key2)
		s := &shot.Shape{Kind: shot.Translate, Items: []shot.TranslatedLine{{Src: "Hello, world", Text: "你好，世界", X: 60, Y: 100, W: 120, H: 16}, {Src: "Sign in to continue", Text: "登录后继续", X: 60, Y: 130, W: 180, H: 16}}}
		d.ed.hist = shot.PushShape(d.ed.hist, s)
		o := &shotOCR{lines: []macos.OCRLine{{Text: "Hello, world"}, {Text: "Sign in to continue"}}, text: "Hello, world\nSign in to continue", anchor: -1, qr: []string{"https://example.com/a"}}
		d.ed.ocr = o
		tt.Frame()
		tt.Advance(time.Second)
		_ = tt.Click("对照")
		snap(tt, "trans")
		d.ed.ocr = &shotOCR{err: tr("未识别到文字"), anchor: -1}
		snap(tt, "empty")
		d.ed.ocr = nil
		tt.Key(0, ui.KeyEscape)
		tt.Move(600, 450)
		snap(tt, "cleared")

		a, le, lt := longTest(t, nil)
		lt.SetDark(dark)
		a.target = macos.FrontApp{PID: 77, Name: "备忘录"}
		le.d.ed.tool = shot.RectK
		snap(lt, "editor")
		lt.Key(ui.Cmd, ui.KeyEqual)
		snap(lt, "editor-200")
		le.d.ed.verifying = true
		snap(lt, "editor-verify")

		b, _ := testApp(t)
		b.openSettingsState()
		b.setJump = "截图"
		st := ui.NewTester(b.settingsView, 1040, 900)
		st.SetDark(dark)
		st.Frame()
		snap(st, "settings")
	}
}
