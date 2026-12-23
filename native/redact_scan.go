package main

import (
	"fmt"
	"image"
	"slices"
	"strings"

	"github.com/egoist/mygo"
	"github.com/egoist/mygo/ui"

	"github.com/toskr/native/internal/core"
	"github.com/toskr/native/internal/diag"
	"github.com/toskr/native/internal/macos"
	"github.com/toskr/native/internal/shot"
)

// 图片打码（用户 2026-12-01：原先独立的「图片打码」窗并进编辑图片 / 截图工具条，只留一个入口）：
//   - 马赛克工具有四种遮法：马赛克（颗粒三档）· 黑色 · 白色 · 取色（框外一圈的平均色）。遮法记在马赛克图形的 Color 里
//     （fill: 开头为实色；其余一律按马赛克——此前画的马赛克带的是标注色）；
//   - 「识别敏感文字并打码」：OCR 命中的凭据 / 证件号 / 手机号等与自定义字段各盖一块（当前遮法），一步进历史、⌘Z 撤销；
//   - 编辑图片完成时，有打码就把成品重新 OCR 一遍：仍能在打码处认出字的不出图、标红那几处（复检 OCR 不可用时不阻断）。

const (
	redactMosaic = ""           // 马赛克
	redactBlack  = "fill:black" // 实色黑
	redactWhite  = "fill:white" // 实色白
	redactPick   = "fill:pick"  // 取框外一圈的平均色
)

var redactFills = []struct{ val, icon, tip string }{
	{redactMosaic, "mosaic", "马赛克"},
	{redactBlack, "", "黑色"},
	{redactWhite, "", "白色"},
	{redactPick, "pipette", "取色（框外平均色）"},
}

// redactFillOf：图形的遮法（不认识的一律是马赛克）。
func redactFillOf(color string) string {
	if strings.HasPrefix(color, "fill:") {
		return color
	}
	return redactMosaic
}

type fillEntry struct {
	box shot.Rect
	col ui.Color
}

// redactFillColor：实色遮法的颜色；马赛克返回 false。取色按框外一圈的原图像素平均（按框缓存，拖动中框变了才重算）。
func redactFillColor(d *shotDisplay, s *shot.Shape) (ui.Color, bool) {
	switch s.Color {
	case redactBlack:
		return ui.RGB(shot.RedactBlack[0], shot.RedactBlack[1], shot.RedactBlack[2]), true
	case redactWhite:
		return ui.RGB(255, 255, 255), true
	case redactPick:
	default:
		return ui.Color{}, false
	}
	b := shot.Box(s)
	if e, ok := d.ed.fills[s]; ok && e.box == b {
		return e.col, true
	}
	col := ringAverage(d.img, int(b.X*d.sx), int(b.Y*d.sy), int((b.X+b.W)*d.sx), int((b.Y+b.H)*d.sy))
	if d.ed.fills == nil {
		d.ed.fills = map[*shot.Shape]fillEntry{}
	}
	d.ed.fills[s] = fillEntry{b, col}
	return col, true
}

// ringAverage：框 [x0,x1)×[y0,y1) 外紧贴的一圈像素的平均色（长边隔点取样）；一圈都在图外时用黑色。
func ringAverage(img *image.RGBA, x0, y0, x1, y1 int) ui.Color {
	black := ui.RGB(shot.RedactBlack[0], shot.RedactBlack[1], shot.RedactBlack[2])
	if img == nil {
		return black
	}
	W, H := img.Rect.Dx(), img.Rect.Dy()
	var r, g, b, n int
	add := func(x, y int) {
		if x < 0 || y < 0 || x >= W || y >= H {
			return
		}
		o := y*img.Stride + x*4
		r, g, b, n = r+int(img.Pix[o]), g+int(img.Pix[o+1]), b+int(img.Pix[o+2]), n+1
	}
	step := max(1, max(x1-x0, y1-y0)/256)
	for x := x0 - 1; x <= x1; x += step {
		add(x, y0-1)
		add(x, y1)
	}
	for y := y0; y < y1; y += step {
		add(x0-1, y)
		add(x1, y)
	}
	if n == 0 {
		return black
	}
	return ui.RGB(uint8(r/n), uint8(g/n), uint8(b/n))
}

type redactCandidate struct {
	box   shot.PxBox
	label string
}

// secretBox：OCR 行里 [start, end) 那几个字要盖的像素框——按字的真实位置，左右各放宽 4、上下各 2；系统没给字的位置就盖整行。
func secretBox(l macos.OCRLine, start, end, W, H int) (shot.PxBox, bool) {
	x0, x1 := l.Span(start, end)
	return shot.BoxFromDrag(x0-4, l.Y-2, x1+4, l.Y+l.H+2, W, H)
}

// sensitiveBoxes：OCR 行里命中隐私检查的片段各要盖的像素框。
func sensitiveBoxes(lines []macos.OCRLine, W, H int, rules core.Rules) []redactCandidate {
	var out []redactCandidate
	for _, l := range lines {
		for _, f := range core.Scan(l.Text, rules) {
			if b, ok := secretBox(l, f.Start, f.End, W, H); ok {
				out = append(out, redactCandidate{b, f.Kind})
			}
		}
	}
	return out
}

// onWin：有窗口时异步跑 work、结果回窗口主线程；无窗口（测试）同步。
func onWin(win *mygo.Window, work func(update func(func()))) {
	if win == nil {
		work(func(fn func()) { fn() })
		return
	}
	go work(win.Update)
}

// redactScan：识别 sel（pt）里的敏感文字并按当前遮法打码。截图工具条与编辑图片共用；win 是收结果的窗口。
func (a *app) redactScan(d *shotDisplay, sel shot.Rect, win *mygo.Window) {
	e := &d.ed
	if e.scanning {
		return
	}
	img, pr := d.crop(sel)
	if img == nil {
		return
	}
	e.scanning = true
	rules := a.scanRules()
	rules.Off = false // 主动点「识别」不受发送前检查总开关影响；类别与自定义字段照用
	fill, W, H := a.redactFill, img.Rect.Dx(), img.Rect.Dy()
	onWin(win, func(update func(func())) {
		lines, err := ocrImage(img)
		update(func() {
			e.scanning = false
			if err != nil {
				a.shotSay(e, "warn", tr("识别失败，再点一次"), fmt.Sprintf(tr("识别失败：%v"), errText(err)))
				return
			}
			_, lv := a.shotStyle(shot.Mosaic)
			shapes := slices.Clone(e.hist.Shapes)
			added, found := 0, 0
			for _, cd := range sensitiveBoxes(lines, W, H, rules) {
				found++
				x1, y1 := (pr.X+float64(cd.box.X))/d.sx, (pr.Y+float64(cd.box.Y))/d.sy
				x2, y2 := (pr.X+float64(cd.box.X+cd.box.W))/d.sx, (pr.Y+float64(cd.box.Y+cd.box.H))/d.sy
				if slices.ContainsFunc(shapes, func(s *shot.Shape) bool {
					return s.Kind == shot.Mosaic && min(s.X1, s.X2) <= x1 && min(s.Y1, s.Y2) <= y1 && max(s.X1, s.X2) >= x2 && max(s.Y1, s.Y2) >= y2
				}) {
					continue
				}
				shapes = append(shapes, &shot.Shape{Kind: shot.Mosaic, X1: x1, Y1: y1, X2: x2, Y2: y2, Color: fill, Size: lv})
				added++
			}
			diag.Push("打码: 识别敏感文字 命中 %d 处，新打码 %d 处", found, added)
			switch {
			case added > 0:
				e.setHist(shot.CommitShapes(e.hist, shapes))
				a.shotSay(e, "ok", trn("已打码 %d 处 · ⌘Z 撤销", added), trn("已打码 %d 处敏感文字 · ⌘Z 撤销", added))
			case found > 0:
				a.shotSay(e, "info", tr("识别到的敏感文字都已遮挡"), tr("识别到的敏感文字都已遮挡"))
			case len(lines) == 0:
				a.shotSay(e, "warn", tr("没有读到文字，无法检查"), tr("没有读到文字，无法检查，请用马赛克手动框选"))
			default:
				a.shotSay(e, "info", tr("没有发现敏感文字"), tr("没有发现敏感文字，可以用马赛克手动框选"))
			}
		})
	})
}

// recheckOCR：打码复检用的识别（测试替换）。
var recheckOCR = ocrImage

// redactFailing：成品图 out（sel 按无边框出图，与 sel 的像素框对齐）里仍能在打码处认出字的那几块打码（同 Rust verify_redaction：
// 识别框有一半及以上落在打码框内即未通过）。
func redactFailing(d *shotDisplay, sel shot.Rect, shapes []*shot.Shape, out *image.RGBA, lines []macos.OCRLine) []*shot.Shape {
	pr := shot.ToPixelRect(sel, d.sx, d.sy, float64(d.pxW), float64(d.pxH))
	W, H := out.Rect.Dx(), out.Rect.Dy()
	var masks []shot.PxBox
	var owners []*shot.Shape
	for _, s := range shapes {
		if s.Kind != shot.Mosaic {
			continue
		}
		b := shot.Box(s)
		if m, ok := shot.BoxFromDrag(b.X*d.sx-pr.X, b.Y*d.sy-pr.Y, (b.X+b.W)*d.sx-pr.X, (b.Y+b.H)*d.sy-pr.Y, W, H); ok {
			masks, owners = append(masks, m), append(owners, s)
		}
	}
	if len(masks) == 0 {
		return nil
	}
	obs := make([]shot.PxBox, 0, len(lines))
	for _, l := range lines {
		if o, ok := shot.BoxFromDrag(l.X, l.Y, l.X+l.W, l.Y+l.H, W, H); ok {
			obs = append(obs, o)
		}
	}
	var bad []*shot.Shape
	for _, i := range shot.FailingRegions(obs, masks) {
		bad = append(bad, owners[i])
	}
	return bad
}

// hasRedact：图形里有打码。
func hasRedact(shapes []*shot.Shape) bool {
	return slices.ContainsFunc(shapes, func(s *shot.Shape) bool { return s.Kind == shot.Mosaic })
}
