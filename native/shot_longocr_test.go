package main

import (
	"image"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/egoist/mygo/ui"

	"github.com/toskr/native/internal/macos"
	"github.com/toskr/native/internal/shot"
	"github.com/toskr/native/internal/store"
)

// 标注窗识别文字：顶栏开关、结果停靠右侧；图上行框用真实点击选行；复制 / 存入不关窗；有裁剪框只认框内；Esc 收起。
func TestLongEditorOCR(t *testing.T) {
	a, le, tt := longTest(t, nil)
	sys := &recSys{}
	a.sys = sys
	orig := ocrImageCodes
	t.Cleanup(func() { ocrImageCodes = orig })
	lines := []macos.OCRLine{ // 识别图像素坐标（2 倍图）
		{Text: "名称", X: 40, Y: 40, W: 80, H: 30}, {Text: "金额", X: 400, Y: 40, W: 80, H: 30},
		{Text: "视频会员", X: 40, Y: 120, W: 160, H: 30}, {Text: "¥68", X: 400, Y: 120, W: 80, H: 30},
		{Text: "云盘", X: 40, Y: 200, W: 80, H: 30}, {Text: "¥21", X: 400, Y: 200, W: 80, H: 30},
	}
	var gotW, gotH int
	ocrImageCodes = func(img *image.RGBA, codes bool, _ func(int, int)) ([]macos.OCRLine, []string, error) {
		gotW, gotH = img.Rect.Dx(), img.Rect.Dy()
		return lines, nil, nil
	}
	le.crop = &shot.Rect{X: 10, Y: 20, W: 300, H: 200}
	if err := tt.Click("识别文字"); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	o := le.d.ed.ocr
	if o == nil || o.busy || len(o.lines) != 6 || gotW != 600 || gotH != 400 || le.ocrAt != *le.crop {
		t.Fatalf("只认裁剪框内（像素 600×400）：%+v %d×%d", o, gotW, gotH)
	}
	if !tt.HasText("识别结果") || !tt.HasText("6 行") || !tt.HasText("在图上点选或拖框，只取其中几行") || !tt.HasText("复制为表格") {
		t.Fatalf("%v", tt.Texts())
	}
	a.target = macos.FrontApp{PID: 77, Name: "Microsoft Remote Desktop Beta"} // 三个链接 + 最长目标名同一行放得下
	tt.Frame()
	if l, ok := tt.Find("发到 Microsof…"); !ok || l.X < 600 {
		t.Fatalf("发送链接 %+v %v", l, tt.Texts())
	}
	if r, ok := tt.Find("复制为表格"); !ok || r.X+r.W > longEditFullW-12 || r.H > 20 {
		t.Fatalf("链接行不出界、不折行 %+v", r)
	}
	a.target = macos.FrontApp{}
	if pw, ok := tt.Find("复制"); !ok || pw.X < 900-longOCRPanelW {
		t.Fatalf("结果停靠在右侧 %+v", pw)
	}
	// 真实点击「视频会员」行框中心（经元素树命中行框层，坐标为层内坐标）
	box, ok := tt.Find("视频会员")
	if !ok {
		t.Fatal("缺行框")
	}
	tt.ClickAt(box.X+box.W/2, box.Y+box.H/2)
	tt.Frame()
	if o.text != "视频会员" || !tt.HasText("已选 1 / 6 行") {
		t.Fatalf("点选一行 %q %v", o.text, tt.Texts())
	}
	if err := tt.Click("复制"); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	if le.closed || len(sys.writes) != 1 || sys.writes[0] != "视频会员" || !strings.Contains(a.hudText, "4") {
		t.Fatalf("复制不关窗：closed=%v writes=%v hud=%q", le.closed, sys.writes, a.hudText)
	}
	if err := tt.Click("存入「剪贴」"); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	var clips []store.Note
	for _, n := range a.store.Notes() {
		if n.Section == store.SectionClipboard {
			clips = append(clips, n)
		}
	}
	if le.closed || len(clips) != 1 || clips[0].Text != "视频会员" || clips[0].SourceApp != "Safari" {
		t.Fatalf("存入「剪贴」不关窗、来源沿用 %+v", clips)
	}
	if dir := os.Getenv("TOSKR_SHOT_DIR"); dir != "" {
		for _, dark := range []bool{false, true} {
			v := ui.NewTester(func(c *ui.Context) { a.longEditorView(c, le) }, longEditFullW, 600)
			v.SetDark(dark)
			v.Frame()
			v.Frame()
			save(t, filepath.Join(dir, "long-ocr-"+map[bool]string{false: "light", true: "dark"}[dark]+".png"), v.Image())
		}
	}
	tt.Key(0, ui.KeyEnter)
	tt.Frame()
	if le.closed {
		t.Fatal("结果开着时 ⏎ 不出图")
	}
	tt.Key(0, ui.KeyEscape)
	tt.Frame()
	if le.d.ed.ocr != nil || le.closed || tt.HasText("识别结果") {
		t.Fatal("Esc 先收起识别结果，不关窗")
	}
	_ = tt.Click("识别文字")
	tt.Frame()
	_ = tt.Click("识别文字")
	tt.Frame()
	if le.d.ed.ocr != nil {
		t.Fatal("再点一次收起")
	}
}

// 识别结果里查找：命中行全选并定位（屏外的行滚进视野）、⏎ 下一处、Esc 先清查找词；文本框选中一段时复制只取这段；
// 「发到 <目标>」走投递链路且不关窗。
func TestLongEditorOCRFindSelectSend(t *testing.T) {
	a, le, tt := longTest(t, nil)
	sys := &recSys{}
	a.sys = sys
	orig := ocrImageCodes
	t.Cleanup(func() { ocrImageCodes = orig })
	lines := []macos.OCRLine{ // 2 倍图像素；第 3、4 行在 1400pt 以下，窗口 600 高看不到
		{Text: "渠道商户号", X: 40, Y: 40, W: 200, H: 30}, {Text: "1607695263", X: 40, Y: 120, W: 200, H: 30},
		{Text: "1603430874", X: 40, Y: 2800, W: 200, H: 30}, {Text: "1607 695263", X: 40, Y: 2900, W: 200, H: 30},
	}
	ocrImageCodes = func(*image.RGBA, bool, func(int, int)) ([]macos.OCRLine, []string, error) { return lines, nil, nil }
	_ = tt.Click("识别文字")
	tt.Frame()
	o := le.d.ed.ocr
	if err := tt.Click("在识别结果里查找"); err != nil {
		t.Fatal(err)
	}
	tt.Type("1603")
	tt.Frame()
	tt.Frame()
	if len(o.found) != 1 || o.found[0] != 2 || o.text != "1603430874" || !tt.HasText("1 / 1") {
		t.Fatalf("查找命中 %+v %q %v", o.found, o.text, tt.Texts())
	}
	if r, ok := tt.Find("1603430874"); !ok || r.X > 600 || r.Y < 40 || r.Y+r.H > 600 {
		t.Fatalf("命中的行滚进视野 %+v", r)
	}
	tt.Key(ui.Cmd, ui.KeyA)
	tt.Type("1607")
	tt.Frame()
	if len(o.found) != 2 || o.curLine() != 1 || o.text != "1607695263\n1607 695263" || !tt.HasText("1 / 2") {
		t.Fatalf("去空白匹配两处 %+v %q", o.found, o.text)
	}
	a.target = macos.FrontApp{PID: 77, Name: "Microsoft Remote Desktop Beta"} // 最长的目标名
	if dir := os.Getenv("TOSKR_SHOT_DIR"); dir != "" {
		for _, dark := range []bool{false, true} {
			v := ui.NewTester(func(c *ui.Context) { a.longEditorView(c, le) }, longEditMinW, 600)
			v.SetDark(dark)
			v.Frame()
			v.Frame()
			save(t, filepath.Join(dir, "long-ocr-find-"+map[bool]string{false: "light", true: "dark"}[dark]+".png"), v.Image())
		}
	}
	a.target = macos.FrontApp{}
	tt.Key(0, ui.KeyEnter)
	tt.Frame()
	tt.Frame()
	if o.curLine() != 3 || !tt.HasText("2 / 2") || le.closed {
		t.Fatalf("⏎ 下一处、不出图 cur=%d closed=%v", o.curLine(), le.closed)
	}
	tt.Key(0, ui.KeyEscape)
	tt.Frame()
	if le.d.ed.ocr == nil || o.query != "" || len(o.found) != 0 || strings.Count(o.text, "\n") != 3 {
		t.Fatalf("Esc 先清查找词、回到全部 %q %q", o.query, o.text)
	}
	if !tt.HasText("复制") || tt.HasText("复制选中") {
		t.Fatal("未选文字时是「复制」")
	}
	tt.ClickAt(760, 140) // 结果文本框
	tt.Key(ui.Cmd, ui.KeyUp)
	for range 5 {
		tt.Key(ui.Shift, ui.KeyRight)
	}
	tt.Frame()
	if err := tt.Click("复制选中的 5 字"); err != nil {
		t.Fatalf("%v %v", err, tt.Texts())
	}
	tt.Frame()
	if w := sys.sent(); len(w) == 0 || w[len(w)-1] != "渠道商户号" {
		t.Fatalf("只复制选中的一段 %v", w)
	}
	a.target = macos.FrontApp{PID: 77, Name: "备忘录"}
	tt.Frame()
	if err := tt.Click("发到 备忘录"); err != nil {
		t.Fatalf("%v %v", err, tt.Texts())
	}
	submitPending(a)
	waitFor(t, func() bool { w := sys.sent(); return len(w) > 1 && w[len(w)-1] == "渠道商户号" })
	if le.closed {
		t.Fatal("发送不关窗")
	}
}

// 识别结果「发到…」：没有目标时点链接展开目标菜单、选中即改为该目标并发送；▾「同时发到…」在面板里勾 2 个应用依次发送；
// Esc 先关勾选浮层。标注窗一直不关。
func TestLongEditorOCRSendMenuAndFanout(t *testing.T) {
	a, le, tt := longTest(t, nil)
	sys := &recSys{}
	a.sys = sys
	origOCR, origApps := ocrImageCodes, runningTargets
	t.Cleanup(func() { ocrImageCodes, runningTargets = origOCR, origApps })
	runningTargets = fanApps
	ocrImageCodes = func(*image.RGBA, bool, func(int, int)) ([]macos.OCRLine, []string, error) {
		return []macos.OCRLine{{Text: "商户号 1603430874", X: 40, Y: 40, W: 300, H: 30}}, nil, nil
	}
	_ = tt.Click("识别文字")
	tt.Frame()
	if err := tt.Click("发回对话"); err != nil {
		t.Fatalf("%v %v", err, tt.Texts())
	}
	if err := tt.ChooseMenuItem("Claude"); err != nil {
		t.Fatalf("%v %v", err, tt.Menu())
	}
	tt.Frame()
	submitPending(a)
	waitFor(t, func() bool { a.drainUpdates(); return len(sys.sent()) == 1 })
	if a.target.Name != "Claude" || sys.sent()[0] != "商户号 1603430874" || le.closed {
		t.Fatalf("改为所选目标并发送、不关窗 %+v %v", a.target, sys.sent())
	}
	tt.Frame()
	if !tt.HasText("发到 Claude") {
		t.Fatalf("链接换成目标名 %v", tt.Texts())
	}
	openFan := func() {
		t.Helper()
		if err := tt.Click("选择发送目标"); err != nil {
			t.Fatal(err)
		}
		if err := tt.ChooseMenuItem("同时发到…"); err != nil {
			t.Fatalf("%v %v", err, tt.Menu())
		}
		tt.Frame()
		if !le.d.ed.ocr.fanOpen || !tt.HasText("至少选 2 个应用") {
			t.Fatalf("勾选浮层 %v", tt.Texts())
		}
	}
	openFan()
	if dir := os.Getenv("TOSKR_SHOT_DIR"); dir != "" {
		a.fanPick = []string{"com.openai.chat"}
		for _, dark := range []bool{false, true} {
			v := ui.NewTester(func(c *ui.Context) { a.longEditorView(c, le) }, longEditMinW, 600)
			v.SetDark(dark)
			v.Frame()
			v.Frame()
			save(t, filepath.Join(dir, "long-ocr-fan-"+map[bool]string{false: "light", true: "dark"}[dark]+".png"), v.Image())
		}
		a.fanPick = nil
		tt.Frame()
	}
	tt.Key(0, ui.KeyEscape)
	tt.Frame()
	if le.d.ed.ocr == nil || le.d.ed.ocr.fanOpen {
		t.Fatal("Esc 先关勾选浮层，结果面板留着")
	}
	openFan()
	for _, n := range []string{"ChatGPT", "Cursor"} {
		if err := tt.Click(n); err != nil {
			t.Fatal(err)
		}
		tt.Frame()
	}
	if err := tt.Click("发到 2 个应用"); err != nil {
		t.Fatalf("%v %v", err, tt.Texts())
	}
	waitFor(t, func() bool { submitPending(a); a.drainUpdates(); return a.fanout == nil })
	if got := sys.sent(); len(got) != 3 || a.hudText != "已发到 ChatGPT、Cursor" || le.closed || le.d.ed.ocr.fanOpen {
		t.Fatalf("依次发到两个应用 %v hud=%q", got, a.hudText)
	}
}

// 截图遮罩的识别面板：查找框能拿到焦点并选中命中行，Esc 先清查找词再关面板；文本框选中一段时复制只取这段。
func TestShotOCRFindAndSelectCopy(t *testing.T) {
	a, d, tt := shotTest(t)
	rec := &recSys{}
	a.sys = rec
	shotSelect(t, tt, d)
	lines := []macos.OCRLine{{Text: "名称", X: 20, Y: 20, W: 60, H: 24}, {Text: "1603 430874", X: 20, Y: 70, W: 160, H: 24}, {Text: "云盘", X: 20, Y: 120, W: 60, H: 24}}
	d.ed.ocr = &shotOCR{text: "名称\n1603 430874\n云盘", lines: lines, anchor: -1}
	o := d.ed.ocr
	tt.Frame()
	tt.Key(ui.Cmd, ui.KeyUp) // 文本框先拿到焦点（AutoFocus）：选前 2 字
	tt.Key(ui.Shift, ui.KeyRight)
	tt.Key(ui.Shift, ui.KeyRight)
	tt.Frame()
	if !tt.HasText("复制选中的 2 字") || tt.HasText("复制为表格") {
		t.Fatalf("%v", tt.Texts())
	}
	if err := tt.Click("在识别结果里查找"); err != nil {
		t.Fatal(err)
	}
	tt.Type("1603430")
	tt.Frame()
	tt.Frame()
	if o.query != "1603430" || len(o.found) != 1 || o.text != "1603 430874" || !tt.HasText("1 / 1") {
		t.Fatalf("查找框保住焦点、去空白命中 q=%q found=%v text=%q", o.query, o.found, o.text)
	}
	tt.Key(0, ui.KeyEscape)
	tt.Frame()
	if d.ed.ocr == nil || o.query != "" || strings.Count(o.text, "\n") != 2 {
		t.Fatalf("Esc 先清查找词 %q", o.text)
	}
	if dir := os.Getenv("TOSKR_SHOT_DIR"); dir != "" {
		o.setQuery("云")
		for _, dark := range []bool{false, true} {
			v := ui.NewTester(func(c *ui.Context) { a.shotView(c, d) }, 400, 300)
			v.SetDark(dark)
			v.Frame()
			v.Frame()
			save(t, filepath.Join(dir, "shot-ocr-find-"+map[bool]string{false: "light", true: "dark"}[dark]+".png"), v.Image())
		}
		o.setQuery("")
		tt.Frame()
	}
	tt.Key(0, ui.KeyEscape)
	tt.Frame()
	if d.ed.ocr != nil {
		t.Fatal("再按 Esc 关面板")
	}
}

// 遮罩识别面板：文本框里选中一段，复制只取这段并结束截图。
func TestShotOCRCopySelection(t *testing.T) {
	a, d, tt := shotTest(t)
	rec := &recSys{}
	a.sys = rec
	shotSelect(t, tt, d)
	d.ed.ocr = &shotOCR{text: "识别出的文字", anchor: -1}
	tt.Frame()
	tt.Key(ui.Cmd, ui.KeyUp)
	tt.Key(ui.Shift, ui.KeyRight)
	tt.Key(ui.Shift, ui.KeyRight)
	tt.Frame()
	if err := tt.Click("复制选中的 2 字"); err != nil {
		t.Fatalf("%v %v", err, tt.Texts())
	}
	if len(rec.writes) != 1 || rec.writes[0] != "识别" || a.shot != nil {
		t.Fatalf("只复制选中的一段 %v", rec.writes)
	}
}
