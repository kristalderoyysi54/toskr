package main

import (
	"math"
	"slices"
	"time"

	"github.com/egoist/mygo"
	"github.com/egoist/mygo/ui"

	"github.com/toskr/native/internal/diag"
	"github.com/toskr/native/internal/shot"
)

// 打码工具下，图里每行文字都有一圈虚线：点一下按当前遮法盖住，再点取消；拖框照旧。截图遮罩和编辑图片共用。
// 选中工具时在后台认一次文字（本机识别），换了范围再认；还没认出来、图里没有文字时和原来一样。

type textLines struct {
	area  shot.Rect   // 认的是哪一块（图片像素）
	boxes []shot.Rect // 每行要盖的框，和图形同一坐标（pt）
}

var lineOCR = ocrImage // 测试替换

func init() {
	en["点一行字就盖住，也能拖框"] = "Click a line of text to cover it, or drag a box"
}

// findLines：打码工具正用着、sel 这一块还没认过，就去认。
func (a *app) findLines(d *shotDisplay, sel shot.Rect, win *mygo.Window) {
	e := &d.ed
	area := shot.ToPixelRect(sel, d.sx, d.sy, float64(d.pxW), float64(d.pxH))
	if e.tool != shot.Mosaic || e.dragging || e.lines != nil && e.lines.area == area {
		return
	}
	img, _ := d.crop(sel)
	if img == nil {
		return
	}
	l, W, H, start := &textLines{area: area}, img.Rect.Dx(), img.Rect.Dy(), time.Now()
	e.lines = l
	onWin(win, func(update func(func())) {
		found, err := lineOCR(img)
		update(func() {
			for _, f := range found {
				if b, ok := shot.BoxFromDrag(f.X-4, f.Y-2, f.X+f.W+4, f.Y+f.H+2, W, H); ok { // 和识别敏感文字放宽得一样多
					l.boxes = append(l.boxes, shot.Rect{X: (area.X + float64(b.X)) / d.sx, Y: (area.Y + float64(b.Y)) / d.sy, W: float64(b.W) / d.sx, H: float64(b.H) / d.sy})
				}
			}
			diag.Push("打码: 认出 %d 行可以点 %dms 出错 %v", len(l.boxes), time.Since(start).Milliseconds(), err != nil)
		})
	})
}

// lineAt：在 (x, y) 点一下会盖住（或取消）的那一行；没有返回 -1。上面压着自己拖的打码时也是 -1，点的是那块打码。
func (e *shotEditor) lineAt(x, y float64) int {
	if e.tool != shot.Mosaic || e.lines == nil {
		return -1
	}
	at, near := -1, math.Inf(1)
	for i, b := range e.lines.boxes { // 行挨得近时框会叠一点：取离中线近的
		if dy := math.Abs(y - b.Y - b.H/2); shot.Inside(b, x, y) && dy < near {
			at, near = i, dy
		}
	}
	if at < 0 {
		return -1
	}
	if i := shot.ShapeAt(e.hist.Shapes, x, y, 0, e.canPick); i >= 0 && e.hist.Shapes[i] != e.lineCover(at) {
		return -1
	}
	return at
}

// lineCover：正好盖着第 i 行的打码——点出来的，或识别敏感文字时盖了整行的。
func (e *shotEditor) lineCover(i int) *shot.Shape {
	b := e.lines.boxes[i]
	same := func(p, q float64) bool { return math.Abs(p-q) <= 2 }
	for _, s := range slices.Backward(e.hist.Shapes) {
		if m := shot.Box(s); s.Kind == shot.Mosaic && same(m.X, b.X) && same(m.Y, b.Y) && same(m.X+m.W, b.X+b.W) && same(m.Y+m.H, b.Y+b.H) {
			return s
		}
	}
	return nil
}

// clickLine：打码工具下按下又在原地松开。点在一行字上就盖住或取消，算一步，能撤销；别处返回 false，照原来的规矩。
func (a *app) clickLine(d *shotDisplay, x, y float64) bool {
	e := &d.ed
	var x0, y0 float64
	sel := e.sel
	switch {
	case e.draft != nil:
		x0, y0 = e.draft.X1, e.draft.Y1
	case e.edrag != nil && e.edrag.handle == "":
		x0, y0 = e.edrag.x, e.edrag.y
	case e.drag != nil && e.drag.kind == "resize": // 选区贴着字框：按在边上也算点这行字
		orig := e.drag.orig
		x0, y0, sel = e.drag.x, e.drag.y, &orig
	default:
		return false
	}
	i := e.lineAt(x0, y0)
	if i < 0 || math.Hypot(x-x0, y-y0) >= shotDragSlop {
		return false
	}
	shapes := e.hist.Shapes
	if s := e.lineCover(i); s != nil {
		shapes = replaceShape(shapes, s, nil)
	} else {
		b := e.lines.boxes[i]
		fill, lv := a.shotStyle(shot.Mosaic)
		shapes = append(slices.Clip(shapes), &shot.Shape{Kind: shot.Mosaic, X1: b.X, Y1: b.Y, X2: b.X + b.W, Y2: b.Y + b.H, Color: fill, Size: lv})
	}
	e.setHist(shot.CommitShapes(e.hist, shapes))
	e.draft, e.edrag, e.preview, e.picked, e.drag, e.dragging = nil, nil, nil, nil, nil, false
	e.sel, e.snapGuides = sel, shot.SnapGuides{} // 手抖了一两点也不改选区
	return true
}

// paintLines：每行一圈虚线，指针 (x, y) 下的那行铺一层浅色。画在图片坐标里，z 是显示倍率。
func (e *shotEditor) paintLines(p *ui.Painter, x, y, z float64, primary ui.Color) {
	if e.tool != shot.Mosaic || e.lines == nil || e.dragging {
		return
	}
	over := -1
	if e.draft == nil && e.edrag == nil {
		over = e.lineAt(x, y)
	}
	for i, b := range e.lines.boxes {
		r := ui.Rect{X: f32(b.X * z), Y: f32(b.Y * z), W: f32(b.W * z), H: f32(b.H * z)}
		ring := primary.Alpha(0.7)
		if i == over {
			ring = primary
			p.Fill(r, primary.Alpha(0.18), 3)
		}
		p.Stroke(r, gray(1, 0.18), 3, 1) // 虚线的空档里垫一点白：蓝底上也看得见
		p.StrokeDashed(r, ring, 3, 1)
	}
}
