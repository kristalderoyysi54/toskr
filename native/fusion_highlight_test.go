package main

import (
	"slices"
	"strings"
	"testing"

	"github.com/egoist/mygo"
	"github.com/egoist/mygo/ui"
	"github.com/toskr/native/internal/macos"
	"github.com/toskr/native/internal/store"
)

func TestFuseHighlightLocation(t *testing.T) {
	a, _, _ := fuseToolsFixture(t)
	rule := actionArea()
	rule.Action = fuseHighlight
	r := fuseActivate(t, a, rule, nil)
	batch := &fuseActionBatch{}
	area := macos.FusionArea{Limit: macos.Rect(rule.Area), Lines: []string{"构建成功 #1"}}
	scan := fuseScan{r: r}
	tick := func() {
		t.Helper()
		a.fuseAcceptScan(scan, &area, "", batch)
		if batch.locate != nil {
			t.Fatal("同批下一条规则可能沿用旧坐标")
		}
	}
	tick()
	if r.pending == nil || !r.pending.noted || r.event != nil || r.pending.result != "启用时已在画面上，未执行动作" {
		t.Fatal("首屏已有的命中只提醒，不高亮", r.pending)
	}
	line := strings.Repeat("长消息", 95) + "构建成功 #2"
	area.Lines = append(area.Lines, line)
	area.Word = macos.FusionWord{Text: line, Box: macos.Rect{X: .3, Y: .2, W: .1, H: .04}}
	tick()
	if r.pending == nil || r.pending.failed || r.pending.word != area.Word.Box || r.pending.excerpt == line || r.event.failed || !r.event.done {
		t.Fatal("长行命中应准确高亮，展示仍取片段")
	}
	area.Word.Box.Y = .36
	tick()
	if r.pending.word != area.Word.Box || r.pending.hits != 1 {
		t.Fatal("长行移动时应更新位置，不重复计数")
	}
	area.Lines = []string{"构建成功 #3"}
	tick()
	if !r.pending.failed || !r.event.failed || r.pending.word.W > 0 {
		t.Fatal("其他行的位置不能复用，执行记录应标记失败")
	}
}

func TestFuseHighlightOverlay(t *testing.T) {
	a, _, _ := fuseToolsFixture(t)
	f := a.fuse
	f.frame = mygo.Rectangle{Width: 384, Height: 144}
	f.see(macos.Rect{W: 384, H: 144})
	regions := f.inputRegions()
	rule := store.FusionRule{Kind: fuseArea, Pattern: "构建成功", Action: fuseHighlight, Area: store.FusionRect{X: .06, Y: .30, W: .88, H: .50}}
	r := fuseActivate(t, a, rule, nil)
	r.primed = true
	const line = "构建成功 #127，等待部署"
	area := macos.FusionArea{Limit: macos.Rect(rule.Area), Lines: []string{line}, Word: macos.FusionWord{
		Text: line, Box: macos.Rect{X: 47.0 / 384, Y: 76.0 / 144, W: 60.0 / 384, H: 21.0 / 144},
	}}
	batch := &fuseActionBatch{}
	a.fuseAcceptScan(fuseScan{r: r}, &area, "", batch)
	view := ui.NewTester(func(c *ui.Context) {
		k := tok(c)
		ui.Box(c).Absolute().Fill().Background(k.card)
		text(c, "构建队列", 12, 18, 500, k.muted).Absolute().Left(48).Top(53)
		text(c, line, 14, 20, 400, k.fg).Absolute().Left(48).Top(76)
		a.fuseMarkView(c, k, f)
	}, 384, 144)
	view.Frame()
	if !view.HasText("1  ·  已高亮") || !slices.Equal(f.inputRegions(), regions) {
		t.Fatal("高亮状态或鼠标穿透异常", view.Texts())
	}
	flowShot(t, view, "highlight-ax")
	rule.Action = ""
	other := fuseActivate(t, a, rule, nil)
	scan := fuseScan{ocr: true, lines: []macos.OCRLine{
		{Text: line, X: .125, Y: .37, W: .43, H: .14},
		{Text: line, X: .125, Y: .53, W: .43, H: .14},
	}}
	area.Lines = []string{line, line}
	area.Word = macos.FusionWord{}
	for _, run := range []*fuseRunState{r, other} {
		run.primed, run.ocr = true, true
		scan.r = run
		a.fuseAcceptScan(scan, &area, "", batch)
		if run.pending == nil || run.pending.failed || run.pending.word.Y != .53 {
			t.Fatal("OCR 应在最后一处真实行框标注", run.pending)
		}
	}
	view.Frame()
	if !view.HasText("1  ·  已高亮") || !view.HasText("2  ·  已匹配") {
		t.Fatal(view.Texts())
	}
	flowShot(t, view, "highlight-ocr")
	bg := view.Image().RGBAAt(208, 87)
	other.pending = nil
	view.Frame()
	if bg == view.Image().RGBAAt(220, 87) || bg != view.Image().RGBAAt(208, 87) {
		t.Fatal("同一位置应仅绘制一次高亮")
	}
	area.Lines, scan.lines, scan.r = nil, nil, r
	a.fuseAcceptScan(scan, &area, "", batch)
	view.Frame()
	if r.pending.word.W != 0 || view.HasText("1  ·  已高亮") {
		t.Fatal("文字已滚出视野，不能继续标注")
	}
}
