package main

import (
	"image"
	"math"
	"testing"

	"github.com/egoist/mygo/ui"

	"github.com/toskr/native/internal/macos"
	"github.com/toskr/native/internal/shot"
)

// 三行字，每行高 28 像素（14pt）、行距 40 像素：相邻两行的框只隔 4pt，比图形的命中容差（6pt）还近。
func fakeLines(t *testing.T) *int {
	t.Helper()
	old, n := lineOCR, 0
	t.Cleanup(func() { lineOCR = old })
	lineOCR = func(*image.RGBA) ([]macos.OCRLine, error) {
		n++
		return []macos.OCRLine{{Text: "收款人 王小明", X: 100, Y: 60, W: 400, H: 28}, {Text: "金额 12,800", X: 100, Y: 100, W: 400, H: 28}, {Text: "备注", X: 100, Y: 140, W: 120, H: 28}}, nil
	}
	return &n
}

// 打码工具下点一行字就盖住，再点取消，每次算一步；拖框照旧。
func TestShotClickLine(t *testing.T) {
	ran := fakeLines(t)
	a, d, tt := wideShotTest(t, 300, 200, 900, 400)
	e := &d.ed
	if tt.Frame(); *ran != 0 {
		t.Fatal("没选打码工具时不识别")
	}
	mustClick(t, tt, "马赛克")
	tt.Frame()
	if *ran != 1 || e.lines == nil || len(e.lines.boxes) != 3 {
		t.Fatalf("选中工具后认一次 %d %+v", *ran, e.lines)
	}
	a.redactFill = redactWhite
	click(tt, 450, 237) // 第一行：屏幕上 350..550 × 230..244
	sh := e.hist.Shapes
	if len(sh) != 1 || sh[0].Kind != shot.Mosaic || sh[0].Color != redactWhite || shot.Box(sh[0]) != (shot.Rect{X: 348, Y: 229, W: 204, H: 16}) || e.picked != nil {
		t.Fatalf("点一下盖住这一行 %+v", sh)
	}
	click(tt, 450, 251) // 第二行，离第一行的打码 6pt：盖第二行，不是选中第一行的那块
	if len(e.hist.Shapes) != 2 || e.picked != nil {
		t.Fatalf("挨着的一行也要点得中 %+v", e.hist.Shapes)
	}
	click(tt, 450, 237)
	if len(e.hist.Shapes) != 1 || shot.Box(e.hist.Shapes[0]).Y != 249 {
		t.Fatalf("再点第一行只取消第一行 %+v", e.hist.Shapes)
	}
	tt.Key(ui.Cmd, ui.KeyZ)
	tt.Frame()
	if len(e.hist.Shapes) != 2 {
		t.Fatal("取消也能撤销")
	}
	tt.Key(ui.Cmd, ui.KeyZ)
	tt.Key(ui.Cmd, ui.KeyZ)
	tt.Frame()
	if len(e.hist.Shapes) != 0 || *ran != 1 {
		t.Fatalf("一步一步撤到底，不重新识别 %d %d", len(e.hist.Shapes), *ran)
	}

	tt.Move(20, 20)
	tt.Frame()
	dragOn(tt, 380, 255, 420, 300) // 从第二行的字上起拖：照旧是拖框
	if len(e.hist.Shapes) != 1 || shot.Box(e.hist.Shapes[0]) != (shot.Rect{X: 380, Y: 255, W: 40, H: 45}) {
		t.Fatalf("拖框照旧 %+v", e.hist.Shapes)
	}
	click(tt, 400, 258) // 第二行上，但压着自己拖的那块：选中那一块
	if len(e.hist.Shapes) != 1 || e.pickedShape() == nil {
		t.Fatalf("点的是自己拖的打码 %+v", e.hist.Shapes)
	}
	click(tt, 700, 380)                      // 没有字的地方：什么都不画
	if tt.Frame(); len(e.hist.Shapes) != 1 { //
		t.Fatalf("空白处点一下 %+v", e.hist.Shapes)
	}
}

// 换了选区再认一次；选区边正好压着字时，按在边上点一下也算点这行字，手抖一两点不改选区。
func TestShotClickLineEdges(t *testing.T) {
	ran := fakeLines(t)
	_, d, tt := wideShotTest(t, 300, 200, 900, 400)
	e := &d.ed
	mustClick(t, tt, "马赛克")
	tt.Frame()
	tt.Move(20, 20)
	tt.Frame()
	dragOn(tt, 300, 200, 300, 225) // 拖动左上角往下 25
	if tt.Frame(); e.sel.Y != 225 || *ran != 2 || len(e.lines.boxes) != 3 || e.lines.boxes[0].Y != 254 {
		t.Fatalf("选区变了要再认 %+v %d %+v", e.sel, *ran, e.lines)
	}
	want := *e.sel
	e.lines.boxes[0] = shot.Rect{X: 400, Y: 225, W: 200, H: 16} // 字贴着选区上边
	tt.Move(500, 228)
	tt.Press(500, 228)
	tt.Move(501, 229)
	tt.Release(501, 229)
	tt.Frame()
	if len(e.hist.Shapes) != 1 || *e.sel != want || *ran != 2 {
		t.Fatalf("按在选区边上点这行字 %+v 选区 %+v 识别 %d 次", e.hist.Shapes, e.sel, *ran)
	}
	tt.Key(0, ui.KeyEscape) // 收起工具：框没了，点一下不再盖
	tt.Frame()
	if e.tool != "" || e.lineAt(500, 268) >= 0 {
		t.Fatal("没拿着打码工具时点字没有反应")
	}
}

// 编辑图片里也一样，缩放之后按图上的位置算。
func TestLongClickLine(t *testing.T) {
	fakeLines(t)
	a, le, tt := longTest(t, nil)
	le.zoom = 1.5
	e := &le.d.ed
	mustClick(t, tt, "马赛克")
	tt.Frame()
	if len(e.lines.boxes) != 3 {
		t.Fatalf("应认出三行 %+v", e.lines)
	}
	tap := func(x, y float32) {
		press(a, le, ui.InputPointerDown, x, y)
		press(a, le, ui.InputPointerUp, x, y)
		tt.Frame()
	}
	tap(150, 37)
	if len(e.hist.Shapes) != 1 || math.Abs(shot.Box(e.hist.Shapes[0]).Y-29) > .1 {
		t.Fatalf("点第一行 %+v", e.hist.Shapes)
	}
	press(a, le, ui.InputPointerMove, 150, 37)
	if le.hover != ui.CursorPointer {
		t.Fatalf("盖住的行上仍是手形 %v", le.hover)
	}
	press(a, le, ui.InputPointerMove, 150, 57)
	if le.hover != ui.CursorPointer {
		t.Fatalf("没盖的行上是手形 %v", le.hover)
	}
	tap(150, 37)
	if len(e.hist.Shapes) != 0 {
		t.Fatalf("再点取消 %+v", e.hist.Shapes)
	}
}
