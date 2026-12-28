package main

import (
	"fmt"
	"image"
	"math"
	"slices"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/egoist/mygo/ui"

	"github.com/toskr/native/internal/diag"
	"github.com/toskr/native/internal/macos"
	"github.com/toskr/native/internal/shot"
	"github.com/toskr/native/internal/store"
)

// 截图遮罩的界面与交互（逐项对照 ScreenshotView.tsx / ShotToolParts / ShotCallouts / ShapeEditFrame / useShapeEdit）。

const (
	shotDragSlop    = 3.0 // 起拖阈值：更短的按放视为单击（选中悬停窗口）
	shotLoupeSample = 15  // 放大镜取样边长（冻结帧像素）
	shotLoupeSize   = 120.0
	shotLoupePanelH = shotLoupeSize + 58
	shotToolbarWEst = 868.0 // 工具条宽度估值：选区右缘离左边不足此宽时改为贴左
	shotToolbarH    = 44.0  // 工具条一行按钮的高度
	shotToolbarFull = 72.0  // 带样式行的高度：放哪一侧一律按它算，选工具后不换边
	shotFrameBarW   = 480.0
	shotFrameBarH   = 38.0 // 30 的按钮上下各留 4
	shotBarGap      = 8.0  // 浮条与选框、浮条之间的间隔（尺寸条、工具条、识别面板、操作提示共用）
	shotNoticeH     = 24.0 // 操作提示条高度
	shotEditTol     = 6.0  // 已画图形的命中容差
	shotMinBox      = 6.0  // 框类调整后的最小边长
	shotTipDelay    = 400 * time.Millisecond
	shotTipWarm     = 400 * time.Millisecond // 热切窗口：刚看过提示后滑到相邻图标立即显示
	shotLongPress   = 500 * time.Millisecond
)

type shotDrag struct {
	kind   string // create | move | resize
	x, y   float64
	orig   shot.Rect
	handle shot.Handle
	moved  bool
}

type shotEditDrag struct {
	x, y   float64
	orig   *shot.Shape
	handle shot.EditHandle
}

type shotUndoOp struct {
	isSel bool      // true = 选区调整；false = 图形历史步进
	rect  shot.Rect // isSel 为 true 时记录恢复目标选区
}

type shotEditor struct {
	sel          *shot.Rect
	cursor       *shot.Point
	dragging     bool
	drag         *shotDrag
	tool         shot.Kind
	hist         shot.History
	undoOps      []shotUndoOp
	redoOps      []shotUndoOp
	nudgeAt      time.Time
	typedAt      time.Time    // 上次写完标注文字（justTyped）
	nudged       *shot.Shape  // 刚用方向键挪过的标注（连按并成一步）
	cleared      *shotCleared // Esc 清掉的选区与标注，⌘Z 放回（shot_keys.go）
	solo         *shotSolo    // 选区是单击一扇窗口得来的：只截它自己（shot_solo.go）
	snapGuides   shot.SnapGuides
	draft        *shot.Shape
	editing      *shot.TextDraft
	hintFor      *shot.TextDraft // 首次用文字工具时带「⏎ 换行 · ⌘⏎ 完成」提示的那段（见 shotTextEditor）
	note         *shot.NoteDraft
	picked       *shot.Shape // 选中的已画图形（按指针认，撤销后自然失效）
	preview      *shot.Shape // 拖动中的预览
	edrag        *shotEditDrag
	lag          shotLag
	walk         shotWalk
	gotPointer   bool // 收到过真实指针事件（之后光标以事件为准）
	sampled      string
	copiedAt     time.Time
	copiedRGB    bool // 刚复制的是 rgb() 那一行
	sectionMenu  bool
	notice       string
	noticeAt     time.Time
	tip          string // 悬停中的工具条按钮说明
	tipRect      ui.Rect
	tipBar       ui.Rect // 工具条（含样式行）：说明出在它外侧，不盖住另一行
	tipAt        time.Time
	tipShownAt   time.Time // 上次提示可见的时间：短时间内移到相邻按钮直接显示
	tipHidden    string    // 点过的按钮：收起说明直到移开
	tipSeen      bool      // 本帧有按钮在悬停
	checkDownAt  time.Time
	checkLong    bool
	mosaics      map[*shot.Shape]mosaicEntry
	fills        map[*shot.Shape]fillEntry // 取色打码的颜色缓存（redact_scan.go）
	lines        *textLines                // 打码工具下可以点的文字行（shot_lines.go）
	scanning     bool                      // 正在识别敏感文字（redactScan）
	redactBad    []*shot.Shape             // 打码复检未通过的那几块（标红；图形改动后指针失效即不再标）
	verifying    bool                      // 正在打码复检
	patches      map[*image.RGBA]*ui.Bitmap
	ocr          *shotOCR
	translating  bool
	translateGen int
	translated   *shotTranslateJob
	trans        *shot.Shape // 取消掉的译文：选区没变，再点直接放回（shot_translate.go）
	transSel     shot.Rect
	peekAt       time.Time // 正按着翻译按钮看原文
	peeked       bool      // 这一下是看原文，松手不取消
}

func (e *shotEditor) reset() { *e = shotEditor{} }

// shotLag：拖选区时，从收到指针移动到画出那一帧等了多久。松手时记一行诊断。
type shotLag struct {
	from     time.Time // 还没画出来的第一次移动
	n        int
	sum, top time.Duration
}

func (l *shotLag) drawn() {
	if l.from.IsZero() {
		return
	}
	d := time.Since(l.from)
	l.from, l.n, l.sum, l.top = time.Time{}, l.n+1, l.sum+d, max(l.top, d)
}

func (l *shotLag) log() {
	if l.n > 0 {
		diag.Push("截图: 拖动 %d 帧 从移动到画出平均 %.1fms 最长 %.1fms", l.n, float64(l.sum.Microseconds())/1000/float64(l.n), float64(l.top.Microseconds())/1000)
	}
	*l = shotLag{}
}

// shotWalk：圈选前十字线跟着光标走得匀不匀。按下或关掉遮罩时记一行诊断。
type shotWalk struct {
	last     time.Time // 上一帧
	at       shot.Point
	n, slow  int // 光标在动的帧；其中离上一帧超过 25ms 的
	events   int // 这期间收到的鼠标移动事件
	sum, top time.Duration
}

func (w *shotWalk) frame(p shot.Point) {
	now := time.Now()
	if !w.last.IsZero() && p != w.at {
		gap := now.Sub(w.last)
		w.n, w.sum, w.top = w.n+1, w.sum+gap, max(w.top, gap)
		if gap > 25*time.Millisecond {
			w.slow++
		}
	}
	w.last, w.at = now, p
}

func (w *shotWalk) log(d *shotDisplay) {
	if w.n > 0 {
		diag.Push("截图: 圈选前 %.0f×%.0f 屏 光标在动 %d 帧 平均间隔 %.1fms 最长 %.1fms 超过 25ms %d 次 移动事件 %d 次", d.W, d.H, w.n,
			float64(w.sum.Microseconds())/1000/float64(w.n), float64(w.top.Microseconds())/1000, w.slow, w.events)
	}
	*w = shotWalk{}
}

// followCursor：圈选前每画一帧就现读一次光标，十字线、悬停窗口、放大镜都跟它走，和屏幕刷新同步。
func (d *shotDisplay) followCursor(c *ui.Context) {
	e := &d.ed
	if d.cursorAt == nil || !e.showCross() || e.drag != nil {
		e.walk.last = time.Time{}
		return
	}
	p := d.cursorAt()
	if p.X < 0 || p.Y < 0 || p.X >= d.W || p.Y >= d.H { // 去了别的屏：那块屏由 pollShotCursor 接上
		e.cursor, e.walk.last = nil, time.Time{}
		return
	}
	e.cursor = &p
	e.walk.frame(p)
	c.AnimationFrame()
}

// ---- 使用习惯（颜色 / 粗细 / 圆角阴影 / 十字线色），存设置 ----

type shotFrame struct{ Radius, Shadow, ShadowAlpha float64 }

func (a *app) shotFrame() shotFrame {
	p := a.store.Settings().Shot
	alpha := p.ShadowAlpha
	if alpha == 0 {
		alpha = shot.ShadowAlphaDefault
	}
	return shotFrame{p.Radius, p.Shadow, alpha}
}

func (a *app) setShotFrame(f shotFrame) {
	st := a.store.Settings()
	st.Shot.Radius, st.Shot.Shadow, st.Shot.ShadowAlpha = f.Radius, f.Shadow, f.ShadowAlpha
	_ = a.store.SetSettings(st)
}

// shotStyle：批注单独一套颜色粗细（默认蓝），其余工具共用一套（默认红）。
func (a *app) shotStyle(kind shot.Kind) (string, int) {
	p := a.store.Settings().Shot
	ink, lv, def := p.Ink, p.SizeLv-1, shot.Colors[0]
	if kind == shot.Callout {
		ink, lv, def = p.CalloutInk, p.CalloutSizeLv-1, shot.Colors[3]
	}
	if !slices.Contains(shot.Colors, ink) {
		ink = def
	}
	if lv < 0 || lv > 2 {
		lv = 1
	}
	if kind == shot.Mosaic { // 马赛克工具的「颜色」是遮法（redact_scan.go）
		return a.redactFill, lv
	}
	return ink, lv
}

func (a *app) setShotStyle(kind shot.Kind, ink string, lv int) {
	st := a.store.Settings()
	if kind == shot.Callout {
		st.Shot.CalloutInk, st.Shot.CalloutSizeLv = ink, lv+1
	} else {
		st.Shot.Ink, st.Shot.SizeLv = ink, lv+1
	}
	_ = a.store.SetSettings(st)
}

// shotCross：十字线、选框与手柄的颜色（设置 → 截图线条颜色）。
func (a *app) shotCross() ui.Color {
	p := a.store.Settings().Shot
	c := shot.DefaultCrosshair
	if _, ok := shot.CrosshairPresets[p.Crosshair]; ok {
		c.Preset = p.Crosshair
	}
	if p.CrosshairAlpha > 0 {
		c.Alpha = math.Min(shot.CrosshairAlphaMax, math.Max(shot.CrosshairAlphaMin, p.CrosshairAlpha))
	}
	rgb := shot.CrosshairPresets[c.Preset]
	return ui.RGBA(rgb[0], rgb[1], rgb[2], f32(c.Alpha/100))
}

// ---- 编辑状态的派生 ----

func (d *shotDisplay) hover() *shot.Rect {
	e := &d.ed
	if e.sel != nil || e.cursor == nil || e.dragging {
		return nil
	}
	r := shot.Rect{W: d.W, H: d.H}
	if i := shot.WindowAt(d.windows, e.cursor.X, e.cursor.Y); i >= 0 {
		r = d.windows[i]
	}
	c, ok := shot.ClipToScreen(r, d.W, d.H)
	if !ok {
		return nil
	}
	return &c
}

func (e *shotEditor) showLoupe() bool { return e.cursor != nil && (e.sel == nil || e.dragging) }

// showCross：全屏十字线只在还没有选区时画；拖出 / 移动 / 缩放选区时不画（放大镜仍在）。
func (e *shotEditor) showCross() bool { return e.cursor != nil && e.sel == nil }

// allShapes：出图与历史用：正在输入的文字 / 批注说明也算进去。
func (e *shotEditor) allShapes() []*shot.Shape {
	return shot.WithNoteDraft(shot.WithTextDraft(e.hist.Shapes, e.editing), e.note)
}

func (e *shotEditor) setHist(next shot.History) {
	if len(next.Undo) > len(e.hist.Undo) {
		e.undoOps = append(e.undoOps, shotUndoOp{})
		e.redoOps = nil
		e.nudgeAt = time.Time{}
		e.cleared = nil
	}
	e.hist = next
}

func (e *shotEditor) pushSelUndo(prev shot.Rect) {
	e.undoOps = append(e.undoOps, shotUndoOp{isSel: true, rect: prev})
	e.redoOps = nil
	e.hist.Redo = nil
}

func (e *shotEditor) canUndo() bool {
	return len(e.undoOps) > 0 || len(e.hist.Undo) > 0 || e.cleared != nil
}
func (e *shotEditor) canRedo() bool { return len(e.redoOps) > 0 || len(e.hist.Redo) > 0 }

func (e *shotEditor) undo() {
	e.nudgeAt = time.Time{}
	if len(e.undoOps) == 0 {
		if len(e.hist.Undo) == 0 && e.cleared != nil {
			e.restoreCleared()
			return
		}
		e.hist = shot.Undo(e.hist)
		return
	}
	op := e.undoOps[len(e.undoOps)-1]
	e.undoOps = e.undoOps[:len(e.undoOps)-1]
	if op.isSel {
		if e.sel != nil {
			e.redoOps = append(e.redoOps, shotUndoOp{isSel: true, rect: *e.sel})
		}
		r := op.rect
		e.sel = &r
		e.ocr = nil
		return
	}
	e.hist = shot.Undo(e.hist)
	e.redoOps = append(e.redoOps, shotUndoOp{})
}

func (e *shotEditor) redo() {
	e.nudgeAt = time.Time{}
	if len(e.redoOps) == 0 {
		e.hist = shot.Redo(e.hist)
		return
	}
	op := e.redoOps[len(e.redoOps)-1]
	e.redoOps = e.redoOps[:len(e.redoOps)-1]
	if op.isSel {
		if e.sel != nil {
			e.undoOps = append(e.undoOps, shotUndoOp{isSel: true, rect: *e.sel})
		}
		r := op.rect
		e.sel = &r
		e.ocr = nil
		return
	}
	e.hist = shot.Redo(e.hist)
	e.undoOps = append(e.undoOps, shotUndoOp{})
}

// justTyped：刚写完标注文字。⌘⏎ 既是「写完」又是「发送」，写完时多按的那一下不能把截图发出去。
func (e *shotEditor) justTyped() bool { return time.Since(e.typedAt) < 600*time.Millisecond }

func (e *shotEditor) commitEditing() {
	if e.editing != nil || e.note != nil {
		e.typedAt = time.Now()
	}
	if e.editing != nil {
		e.setHist(shot.CommitText(e.hist, *e.editing))
		e.editing = nil
	}
	if e.note != nil {
		e.setHist(shot.CommitNote(e.hist, *e.note))
		e.note = nil
	}
}

func (e *shotEditor) clearSel() {
	if e.sel != nil && len(e.hist.Shapes) > 0 {
		e.cleared = &shotCleared{*e.sel, e.hist, e.undoOps, e.redoOps, e.solo}
	}
	e.sel, e.ocr, e.solo = nil, nil, nil
	e.hist = shot.History{}
	e.undoOps, e.redoOps = nil, nil
	e.nudgeAt = time.Time{}
	e.snapGuides = shot.SnapGuides{}
	e.picked, e.preview, e.edrag = nil, nil, nil
}

// ---- 已画图形的选中与调整（useShapeEdit）----

func (e *shotEditor) pickedShape() *shot.Shape {
	if e.picked == nil || e.picked.Kind == shot.Translate || !slices.Contains(e.hist.Shapes, e.picked) {
		return nil
	}
	return e.picked
}

func (e *shotEditor) canPick(s *shot.Shape) bool { return e.tool == "" || s.Kind == e.tool }

// editShapes：带拖动预览的图形列表（显示用）。
func (e *shotEditor) editShapes() []*shot.Shape {
	p := e.pickedShape()
	if p == nil || e.preview == nil {
		return e.hist.Shapes
	}
	out := slices.Clone(e.hist.Shapes)
	out[slices.Index(out, p)] = e.preview
	return out
}

func replaceShape(shapes []*shot.Shape, old, next *shot.Shape) []*shot.Shape {
	out := make([]*shot.Shape, 0, len(shapes))
	for _, s := range shapes {
		switch {
		case s != old:
			out = append(out, s)
		case next != nil:
			out = append(out, next)
		}
	}
	return out
}

func (e *shotEditor) replacePicked(target, next *shot.Shape) {
	e.setHist(shot.CommitShapes(e.hist, replaceShape(e.hist.Shapes, target, next)))
	e.picked = next
}

func (e *shotEditor) editDown(x, y float64) bool {
	p := e.pickedShape()
	var handle shot.EditHandle
	if p != nil {
		handle = shot.HandleAt(p, x, y, shotEditTol)
	}
	var target *shot.Shape
	if handle != "" {
		target = p
	} else {
		tol := shotEditTol
		if e.lineAt(x, y) >= 0 { // 按在一行字上：隔壁行刚盖住的那块离得近也不算
			tol = 0
		}
		if i := shot.ShapeAt(e.hist.Shapes, x, y, tol, e.canPick); i >= 0 {
			target = e.hist.Shapes[i]
		}
	}
	e.picked = target
	if target == nil {
		return false
	}
	e.edrag = &shotEditDrag{x, y, target, handle}
	return true
}

func (e *shotEditor) editMove(d *shotDisplay, x, y float64) bool {
	g := e.edrag
	if g == nil {
		return false
	}
	e.preview = shot.EditShape(g.orig, g.handle, x-g.x, y-g.y, d.W, d.H)
	return true
}

func (e *shotEditor) editUp(d *shotDisplay, x, y float64) bool {
	g := e.edrag
	if g == nil {
		return false
	}
	e.edrag, e.preview = nil, nil
	next := shot.EditShape(g.orig, g.handle, x-g.x, y-g.y, d.W, d.H)
	if next == g.orig || (x == g.x && y == g.y) || !shot.IsMeaningful(next) {
		return true
	}
	if shot.IsBox(next) && (shot.Box(next).W < shotMinBox || shot.Box(next).H < shotMinBox) {
		return true
	}
	e.replacePicked(g.orig, next)
	return true
}

func (e *shotEditor) editCursor(x, y float64) (ui.Cursor, bool) {
	if p := e.pickedShape(); p != nil {
		if h := shot.HandleAt(p, x, y, shotEditTol); h != "" {
			if h == "start" || h == "end" {
				return ui.CursorCrosshair, true
			}
			return handleCursor(shot.Handle(h)), true
		}
	}
	if shot.ShapeAt(e.hist.Shapes, x, y, shotEditTol, e.canPick) >= 0 {
		if e.lineAt(x, y) >= 0 {
			return ui.CursorPointer, true
		}
		return ui.CursorMove, true
	}
	return 0, false
}

func handleCursor(h shot.Handle) ui.Cursor {
	switch h {
	case "nw", "se":
		return ui.CursorResizeNWSE
	case "ne", "sw":
		return ui.CursorResizeNESW
	case "n", "s":
		return ui.CursorResizeNS
	}
	return ui.CursorResizeEW
}

// ---- 指针 ----

func (a *app) shotInput(d *shotDisplay, ev ui.InputEvent) bool {
	e := &d.ed
	x, y := float64(ev.X), float64(ev.Y)
	switch ev.Kind {
	case ui.InputPointerDown:
		e.walk.log(d)
		e.gotPointer = true
		e.cursor = &shot.Point{X: x, Y: y}
		if d.win != nil && !d.win.IsFocused() {
			d.win.Focus()
		}
		if ev.Button == 1 {
			a.shotBack(d, false)
			return true
		}
		if ev.Button == 0 {
			a.shotDown(d, x, y)
		}
		return true
	case ui.InputPointerMove:
		if e.showCross() {
			e.walk.events++
		}
		e.gotPointer = true
		e.cursor = &shot.Point{X: x, Y: y}
		a.shotMove(d, x, y, ev.Mods&ui.Shift != 0, ev.Mods&(ui.Alt|ui.Cmd) == 0)
		if e.dragging && e.lag.from.IsZero() {
			e.lag.from = time.Now()
		}
		return true
	case ui.InputPointerUp:
		if ev.Button != 0 {
			return true
		}
		a.shotUp(d, x, y, ev.Mods&ui.Shift != 0)
		e.lag.log()
		if ev.Clicks == 2 {
			a.shotDoubleClick(d, x, y, ev.Mods&ui.Alt != 0)
		}
		return true
	}
	return false
}

func (a *app) shotDown(d *shotDisplay, x, y float64) {
	e := &d.ed
	wasEditing := e.editing != nil
	if e.editing != nil || e.note != nil {
		e.commitEditing()
	}
	if e.sel != nil && e.editDown(x, y) {
		return
	}
	// 选框四边与八角手柄始终可调（即使已选标注工具或已有标注）；标注按屏幕坐标锚定底图、出图自动裁切，不会错位。
	if e.sel != nil {
		if h := shot.HitHandle(*e.sel, x, y, 6); h != "" {
			e.picked = nil
			e.ocr = nil
			e.drag = &shotDrag{kind: "resize", x: x, y: y, orig: *e.sel, handle: h}
			return
		}
	}
	if e.sel != nil && e.tool != "" {
		if !shot.Inside(*e.sel, x, y) {
			return
		}
		ink, lv := a.shotStyle(e.tool)
		switch e.tool {
		case shot.Text:
			// 文字框以光标为左上角，字号的一半上提让首行落在点击处
			if !wasEditing {
				e.editing = &shot.TextDraft{X: x, Y: y - shot.FontSize[lv]/2, Color: ink, Size: lv}
			}
			return
		case shot.Number:
			e.setHist(shot.PushShape(e.hist, &shot.Shape{Kind: shot.Number, X: x, Y: y, N: shot.NextNumber(e.hist.Shapes), Color: ink, Size: lv}))
			return
		case shot.Pen:
			e.draft = &shot.Shape{Kind: shot.Pen, Points: []shot.Point{{X: x, Y: y}}, Color: ink, Size: lv}
		default:
			e.draft = &shot.Shape{Kind: e.tool, X1: x, Y1: y, X2: x, Y2: y, Color: ink, Size: lv}
		}
		return
	}
	switch {
	case e.sel != nil && shot.Inside(*e.sel, x, y):
		e.ocr = nil
		e.drag = &shotDrag{kind: "move", x: x, y: y, orig: *e.sel}
	case e.sel != nil && len(e.hist.Shapes) > 0:
		// 已有标注时点击选区外部不重拉新选区，避免误触丢弃标注
		return
	default:
		e.drag = &shotDrag{kind: "create", x: x, y: y}
	}
}

func (a *app) shotMove(d *shotDisplay, x, y float64, shift, snap bool) {
	e := &d.ed
	if e.editMove(d, x, y) {
		return
	}
	if s := e.draft; s != nil {
		n := *s
		if s.Kind == shot.Pen {
			n.Points = append(slices.Clip(s.Points), shot.Point{X: x, Y: y})
		} else {
			n.X2, n.Y2 = shot.DragEnd(s.Kind, s.X1, s.Y1, x, y, shift)
		}
		e.draft = &n
		return
	}
	g := e.drag
	if g == nil {
		return
	}
	dx, dy := x-g.x, y-g.y
	switch g.kind {
	case "create":
		if !g.moved && math.Hypot(dx, dy) < shotDragSlop {
			return
		}
		g.moved = true
		e.dragging = true
		e.solo = nil // 拖框按屏幕原样截
		e.snapGuides = shot.SnapGuides{}
		r := shot.RectFromPoints(g.x, g.y, x, y, d.W, d.H)
		e.sel = &r
	case "move":
		e.dragging = true
		r := shot.MoveRect(g.orig, dx, dy, d.W, d.H)
		if snap {
			r, e.snapGuides = shot.SnapMove(r, d.windows, d.W, d.H, shot.SnapTol)
		} else {
			e.snapGuides = shot.SnapGuides{}
		}
		e.sel = &r
	default:
		e.dragging = true
		r := shot.ResizeRect(g.orig, g.handle, dx, dy, d.W, d.H)
		if snap {
			r, e.snapGuides = shot.SnapResize(r, g.handle, d.windows, d.W, d.H, shot.SnapTol)
		} else {
			e.snapGuides = shot.SnapGuides{}
		}
		e.sel = &r
	}
}

func (a *app) shotUp(d *shotDisplay, x, y float64, shift bool) {
	e := &d.ed
	if a.clickLine(d, x, y) || e.editUp(d, x, y) {
		return
	}
	if s := e.draft; s != nil {
		// 按松手处收尾：最后一次移动可能还没进草稿
		done := *s
		if s.Kind == shot.Pen {
			done.Points = append(slices.Clip(s.Points), shot.Point{X: x, Y: y})
		} else {
			done.X2, done.Y2 = shot.DragEnd(s.Kind, s.X1, s.Y1, x, y, shift)
		}
		// 批注框画完先填说明，说明连同框一起入历史
		if done.Kind == shot.Callout && shot.IsMeaningful(&done) {
			e.note = &shot.NoteDraft{Shape: &done}
		} else {
			e.setHist(shot.PushShape(e.hist, &done))
		}
		e.draft = nil
		return
	}
	g := e.drag
	e.drag = nil
	e.dragging = false
	e.snapGuides = shot.SnapGuides{}
	if g != nil && g.kind == "create" && !g.moved && e.sel == nil {
		if h := d.hover(); h != nil {
			e.sel = h
			a.pickSolo(d, shot.WindowAt(d.windows, e.cursor.X, e.cursor.Y))
		}
	}
	// 拖出零宽高的选区视为无效
	if e.sel != nil && (e.sel.W < 2 || e.sel.H < 2) {
		e.sel = nil
		return
	}
	if g != nil && (g.kind == "move" || g.kind == "resize") && e.sel != nil && *e.sel != g.orig {
		e.nudgeAt = time.Time{}
		e.pushSelUndo(g.orig)
	}
}

func (a *app) shotDoubleClick(d *shotDisplay, x, y float64, alt bool) {
	e := &d.ed
	if e.sel == nil || !shot.Inside(*e.sel, x, y) {
		return
	}
	// 双击已有文字 / 批注：改内容；否则无工具时双击完成截图（按住 ⌥ 转标注窗）
	if e.beginTextEdit(x, y) {
		return
	}
	if e.tool == "" && alt {
		a.shotOpenEditor(d)
	} else if e.tool == "" {
		a.shotConfirm(d, shotSave, "")
	}
}

func (e *shotEditor) beginTextEdit(x, y float64) bool {
	if e.tool == "" || e.tool == shot.Callout {
		if i := shot.ShapeAt(e.hist.Shapes, x, y, 4, func(s *shot.Shape) bool { return s.Kind == shot.Callout }); i >= 0 {
			c := e.hist.Shapes[i]
			e.picked = nil
			e.note = &shot.NoteDraft{Shape: c, Text: c.Note, Orig: c}
			return true
		}
	}
	if e.tool != "" && e.tool != shot.Text {
		return false
	}
	i := shot.ShapeAt(e.hist.Shapes, x, y, 4, func(s *shot.Shape) bool { return s.Kind == shot.Text })
	if i < 0 {
		return false
	}
	s := e.hist.Shapes[i]
	e.picked = nil
	e.editing = &shot.TextDraft{X: s.X, Y: s.Y, Text: s.Text, Color: s.Color, Size: s.Size, Orig: s}
	return true
}

// shotBack：右键 / Esc 逐级退出：工具 → 选区 → 结束截图。Esc 先收起菜单与选中的图形。
func (a *app) shotBack(d *shotDisplay, esc bool) {
	e := &d.ed
	switch {
	case esc && e.sectionMenu:
		e.sectionMenu = false
	case esc && e.pickedShape() != nil:
		e.picked = nil
	case e.tool != "":
		e.tool = ""
	case e.sel != nil:
		e.clearSel()
	default:
		a.endShot(true)
	}
}

func (a *app) shotConfirm(d *shotDisplay, act shotAction, section string) {
	e := &d.ed
	if e.sel == nil {
		return
	}
	shapes := e.allShapes()
	fr := a.shotFrame()
	out := renderShot(d, *e.sel, shapes, fr)
	if out == nil {
		return
	}
	place := shot.Point{X: e.sel.X - fr.Shadow, Y: e.sel.Y - fr.Shadow}
	caption := shot.CalloutPromptIn(shapes, *e.sel, tr(calloutHead))
	a.commitShot(d, act, out, place, section, caption)
}

// shotOpenEditor：⌥⏎ / ⌥ 双击——不入库，选区原图交给标注窗（同长截屏），已画的标注挪过去仍可编辑；
// 标注窗 ✓ 才复制并存入「剪贴」（圆角阴影那时再加），Esc 关窗什么都不留。
func (a *app) shotOpenEditor(d *shotDisplay) {
	keep := a.shotKeep(d)
	if keep == nil {
		return
	}
	a.keepShotArea(d)
	a.endShot(false)
	diag.Push("截图: 转标注窗 %d×%d 标注 %d", keep.d.pxW, keep.d.pxH, len(keep.d.ed.hist.Shapes))
	a.reopenLongEditor(keep)
}

// shotKeep：把遮罩里的选区（原图 + 已画的标注）装成一个还没开窗的标注窗，reopenLongEditor 能打开它。
func (a *app) shotKeep(d *shotDisplay) *longEditor {
	e := &d.ed
	if e.sel == nil || a.shot == nil {
		return nil
	}
	img := renderShot(d, *e.sel, nil, shotFrame{})
	if img == nil {
		return nil
	}
	pr := shot.ToPixelRect(*e.sel, d.sx, d.sy, float64(d.pxW), float64(d.pxH))
	kd := &shotDisplay{pxW: img.Rect.Dx(), pxH: img.Rect.Dy(), sx: d.sx, img: img}
	kd.ed.hist = shot.History{Shapes: shot.ShiftShapes(e.allShapes(), -pr.X/d.sx, -pr.Y/d.sy)}
	from := a.shot.from(d)
	return &longEditor{d: kd, display: d.bounds(), closed: true,
		origin: longOrigin{front: from.front, frontID: from.frontID, web: from.web, clip: from.clip, shot: true, reopen: a.shot.wasVisible}}
}

func (e *shotEditor) flash(c *ui.Context, text string) {
	e.notice, e.noticeAt = text, c.Now()
	c.After(2500 * time.Millisecond)
}

func (a *app) shotCopyColor(c *ui.Context, d *shotDisplay, rgb bool) {
	// 按键可能落在别的屏的遮罩窗：交给光标所在、正在显示放大镜的屏
	if !d.ed.showLoupe() && a.shot != nil {
		for _, o := range a.shot.displays {
			if o.ed.showLoupe() {
				d = o
				break
			}
		}
	}
	e := &d.ed
	if !e.showLoupe() || e.sampled == "" {
		return
	}
	v := e.sampled
	if rgb {
		col := shotColor(v)
		v = fmt.Sprintf("rgb(%d, %d, %d)", col.R, col.G, col.B)
	}
	a.copyShotColor(v)
	e.copiedAt, e.copiedRGB = c.Now(), rgb
	c.After(900 * time.Millisecond)
	if d.win != nil {
		d.win.Invalidate()
	}
}

// ---- 键盘（遮罩临时接管；输入文字时交给输入框）----

func (a *app) shotKeys(c *ui.Context, d *shotDisplay) {
	e := &d.ed
	if e.ocr != nil && !e.sectionMenu { // 文字面板打开时只接管 Esc（先清查找词，再关面板），其余交给面板里的输入框
		if c.Shortcut(0, ui.KeyEscape) {
			if e.ocr.query != "" {
				e.ocr.setQuery("")
			} else {
				e.ocr = nil
			}
		}
		return
	}
	if e.editing != nil || e.note != nil {
		return
	}
	if c.Shortcut(0, ui.KeyEscape) {
		a.shotBack(d, true)
		return
	}
	if e.sectionMenu {
		return
	}
	if t, ok := shotToolKey(c); ok && e.sel != nil {
		e.pickTool(t)
		return
	}
	if e.sel == nil && c.Shortcut(0, ui.KeyR) {
		a.shotAgain()
	}
	switch {
	case c.Shortcut(ui.Cmd, ui.KeyZ):
		e.undo()
	case c.Shortcut(ui.Cmd|ui.Shift, ui.KeyZ):
		e.redo()
	case e.pickedShape() != nil && (c.Shortcut(0, ui.KeyBackspace) || c.Shortcut(0, ui.KeyDelete)):
		e.replacePicked(e.pickedShape(), nil)
	case c.Shortcut(ui.Alt, ui.KeyEnter):
		a.shotOpenEditor(d)
	case c.Shortcut(ui.Cmd, ui.KeyEnter) && !e.justTyped():
		a.shotConfirm(d, shotSend, "")
	case c.Shortcut(0, ui.KeyEnter) || c.Shortcut(ui.Cmd, ui.KeyC):
		a.shotConfirm(d, shotSave, "")
	case c.Shortcut(0, ui.KeyC):
		a.shotCopyColor(c, d, false)
	case c.Shortcut(ui.Shift, ui.KeyC):
		a.shotCopyColor(c, d, true)
	}
	if e.pickedShape() != nil { // 选中标注时方向键挪标注，不挪选区
		if dx, dy, ok := arrowStep(c); ok {
			e.nudgeShape(c.Now(), dx, dy, d.W, d.H)
		}
		return
	}
	if e.sel == nil || e.tool != "" {
		return
	}
	for _, mods := range []ui.Modifiers{0, ui.Shift} {
		step := 1.0
		if mods != 0 {
			step = 10
		}
		for _, k := range []struct {
			key    ui.Key
			dx, dy float64
		}{{ui.KeyLeft, -1, 0}, {ui.KeyRight, 1, 0}, {ui.KeyUp, 0, -1}, {ui.KeyDown, 0, 1}} {
			if c.Shortcut(mods, k.key) {
				prev := *e.sel
				r := shot.MoveRect(prev, k.dx*step, k.dy*step, d.W, d.H)
				if r != prev {
					now := c.Now()
					merged := !e.nudgeAt.IsZero() && now.Sub(e.nudgeAt) < 500*time.Millisecond && len(e.undoOps) > 0 && e.undoOps[len(e.undoOps)-1].isSel
					if !merged {
						e.pushSelUndo(prev)
					}
					e.nudgeAt, e.nudged = now, nil
					e.sel = &r
					e.ocr = nil
				}
			}
		}
	}
}

// ---- 视图 ----

// shotPalette：遮罩浮层的颜色（floatingSurface / border / accent / primary，随系统明暗）。
type shotPalette struct {
	surface, border, edge, accent, primary, fg, muted, hover ui.Color
	k                                                        tokens
}

func shotColors(c *ui.Context) shotPalette {
	k := tok(c)
	p := shotPalette{surface: k.floatBtn.Alpha(0.95), edge: k.floatBorder, fg: k.fg, muted: k.muted, primary: stok(c).primary, k: k}
	if k.dark {
		p.border, p.accent, p.hover = gray(1, 0.1), gray(0.269, 1), gray(1, 0.1)
	} else {
		p.border, p.accent, p.hover = gray(0.922, 1), gray(0.97, 1), gray(0, 0.05)
	}
	return p
}

// swatch：黑、白色块的描边，和工具条底色的对比不低于 3:1。
func (p shotPalette) swatch() ui.Color {
	if p.k.dark {
		return gray(0.65, 1)
	}
	return gray(0.6, 1)
}

// float：遮罩上的浮层底。常驻的操作条用 shadeLift，点开的面板和菜单用 shadePop。
func (p shotPalette) float(e ui.Element, n shadeTier) ui.Element {
	k := p.k
	return shade(e.Background(p.surface).Border(1, p.edge), k, n).InsetShadow(0, 1, 0, 0, k.floatInset)
}

func (a *app) shotView(c *ui.Context, d *shotDisplay) {
	e := &d.ed
	shot.TextWidth = func(line string, fs float64) float64 {
		w, _ := c.MeasureText(0, ui.Span{Text: line, Font: shotFont, Size: f32(fs), Weight: 600})
		return float64(w)
	}
	c.Root().Background(colBlack)
	a.shotKeys(c, d)
	if a.shot == nil || d.bm == nil {
		return
	}
	d.followCursor(c)
	d.syncSolo()
	if e.sel != nil {
		a.findLines(d, *e.sel, d.win)
	}
	if e.translated != nil {
		a.applyTranslation(c, d)
	}
	pal := shotColors(c)
	cross := a.shotCross()
	fr := a.shotFrame()
	hover := d.hover()
	active := e.sel
	if active == nil {
		active = hover
	}
	shapes := shot.WithNoteDraft(e.editShapes(), e.note)
	if tl := e.translation(); tl != nil && !e.peekAt.IsZero() { // 按着翻译按钮：临时看原文
		shapes = replaceShape(shapes, tl, nil)
	}
	if e.editing != nil && e.editing.Orig != nil {
		shapes = replaceShape(shapes, e.editing.Orig, nil) // 改已有文字时原文字先藏起来，由输入框显示
	}

	// 底层：冻结帧、压暗、标注、选框手柄、十字线（接全部指针）
	base := ui.Box(c).Size(f32(d.W), f32(d.H)).Cursor(a.shotCursorStyle(d)).
		HandleInput(func(ev ui.InputEvent) bool { return a.shotInput(d, ev) })
	base.Draw(func(p *ui.Painter, r ui.Rect) {
		if d.bm == nil {
			return
		}
		p.ImageRegion(d.bm, ui.Rect{}, r, ui.ImageOptions{})
		a.paintShotBase(p, d, active, shapes, fr, cross, pal.primary)
		e.lag.drawn()
	})

	var pr shot.Rect
	if active != nil {
		pr = shot.ToPixelRect(*active, d.sx, d.sy, float64(d.pxW), float64(d.pxH))
	}
	if e.sel != nil {
		a.shotCallouts(c, d, shapes, 1, *e.sel)
	}
	if active != nil && (e.sel == nil || e.dragging) {
		ui.Box(c).Absolute().Left(f32(active.X)).Top(f32(shotSizeTop(*active))).Padding(2, 6).Radius(rr(6)).Background(gray(0, 0.7)).IgnoreInput(true).Children(func() {
			text(c, fmt.Sprintf("%d × %d", int(pr.W), int(pr.H)), 10, 14, 400, colWhite).Font(fontMono).FontFeatures("tnum")
		})
	}
	e.clearedHint(c)
	a.shotAgainHint(c, d, active)
	toolbarH := shotToolbarH
	styleKind, styleInk, styleLv := a.shotStyleTarget(e)
	showStyle := styleKind != "" && styleKind != shot.Spotlight
	var toolbarTop float64
	styleUp := false
	if e.sel != nil {
		toolbarTop, styleUp = shotToolbarPlace(*e.sel, d.H)
	}
	if showStyle { // 样式行加在远离选区的一侧，按钮行不动
		toolbarH = shotToolbarFull
		if styleUp {
			toolbarTop -= shotToolbarFull - shotToolbarH
		}
	}
	if e.sel != nil && !e.dragging {
		frameTop := shotFrameBarTop(*e.sel, toolbarTop)
		if e.ocr == nil { // 识别面板开着时收起尺寸条：两者都贴选区上沿，窄处会叠在一起，且此时用不到圆角阴影
			a.shotFrameBar(c, d, pal, pr, fr, frameTop)
		}
		if e.noticeAt.IsZero() {
			e.noticeAt = c.Now()
		}
		if left := 2500*time.Millisecond - c.Now().Sub(e.noticeAt); e.notice != "" && left > 0 {
			c.After(left)
			top := toolbarTop - shotBarGap - shotNoticeH
			if top < shotBarGap { // 工具条在选区上方又贴着屏幕上沿：写到尺寸条下面
				top = frameTop + shotFrameBarH + shotBarGap
			}
			shotNotice(c, e.sel.X, top, e.notice)
		}
		a.shotToolbar(c, d, pal, toolbarTop, toolbarH, showStyle, styleUp, styleKind, styleInk, styleLv)
		if a.shot == nil || d.bm == nil { // 工具条动作结束了截图
			return
		}
	}
	if e.sel != nil && e.ocr != nil {
		a.shotOCRLines(c, d) // 行框在面板之下：面板盖在选区内侧时仍可操作面板
		a.shotOCRPanel(c, d, pal, toolbarTop, toolbarH)
	}
	if e.editing != nil {
		a.shotTextEditor(c, d, 1, gray(1, 0.7))
	}
	if e.sel != nil {
		a.shotNoteCard(c, d, shapes, 1, *e.sel)
	}
	if e.sel != nil && !e.dragging && !e.sectionMenu {
		a.shotHoverTip(c, d, d.W, d.H)
	} else {
		e.tip, e.tipHidden, e.tipSeen = "", "", false
	}
	if e.showLoupe() {
		a.shotLoupe(c, d)
	}
}

// shotStyleTarget：样式行改谁：输入中的文字 > 选中的图形 > 当前工具。
func (a *app) shotStyleTarget(e *shotEditor) (shot.Kind, string, int) {
	if t := e.editing; t != nil {
		return shot.Text, t.Color, t.Size
	}
	if p := e.pickedShape(); p != nil {
		if e.preview != nil {
			p = e.preview
		}
		return p.Kind, p.Color, p.Size
	}
	if e.tool == "" {
		return "", "", 0
	}
	ink, lv := a.shotStyle(e.tool)
	return e.tool, ink, lv
}

func (a *app) shotCursorStyle(d *shotDisplay) ui.Cursor {
	e := &d.ed
	if e.cursor == nil {
		return ui.CursorCrosshair
	}
	x, y := e.cursor.X, e.cursor.Y
	if e.sel != nil && e.draft == nil {
		if cur, ok := e.editCursor(x, y); ok {
			return cur
		}
	}
	if e.sel != nil && !e.dragging {
		if h := shot.HitHandle(*e.sel, x, y, 6); h != "" {
			return handleCursor(h)
		}
	}
	inSel := e.sel != nil && shot.Inside(*e.sel, x, y)
	if e.tool != "" {
		switch {
		case inSel && e.tool == shot.Text:
			return ui.CursorText
		case inSel && e.draft == nil && e.lineAt(x, y) >= 0:
			return ui.CursorPointer
		case inSel:
			return ui.CursorCrosshair
		}
		return ui.CursorDefault
	}
	switch {
	case inSel:
		return ui.CursorMove
	case e.sel != nil && len(e.hist.Shapes) > 0:
		return ui.CursorDefault
	}
	return ui.CursorCrosshair
}

func (a *app) paintShotBase(p *ui.Painter, d *shotDisplay, active *shot.Rect, shapes []*shot.Shape, fr shotFrame, cross, primary ui.Color) {
	e := &d.ed
	dim := ui.RGBA(0, 0, 0, 0.45)
	if active == nil {
		p.Fill(ui.Rect{W: f32(d.W), H: f32(d.H)}, dim, 0)
	} else {
		ar := uiRect(*active)
		var radius float32
		if e.sel != nil {
			radius = f32(shot.ClampRadius(fr.Radius, active.W, active.H))
			if s := e.soloAt(*e.sel); s != nil { // 圆角外不进图：照着压暗
				radius = max(radius, f32(s.radius))
			}
		}
		dimOutside(p, ui.Rect{W: f32(d.W), H: f32(d.H)}, ar, radius, dim)
		if e.sel != nil && fr.Shadow > 0 {
			blur, offY := shot.ShadowGeometry(fr.Shadow)
			p.Shadow(ar, radius, 0, f32(offY), f32(blur), 0, ui.RGBA(0, 0, 0, f32(fr.ShadowAlpha/100)))
		}
		outline := ui.Rect{X: ar.X - 2, Y: ar.Y - 2, W: ar.W + 4, H: ar.H + 4}
		or := radius
		if or > 0 {
			or += 2
		}
		p.Stroke(outline, cross, or, 2)
	}
	if e.sel != nil && (len(shapes) > 0 || e.draft != nil) {
		all := shapes
		if e.draft != nil {
			all = append(slices.Clip(shapes), e.draft)
		}
		p.Clip(uiRect(*e.sel), 0, func() { drawShapes(p, d, all, *e.sel, false) })
	}
	if e.sel != nil {
		if e.cursor != nil {
			e.paintLines(p, e.cursor.X, e.cursor.Y, 1, primary)
		}
		if pk := e.pickedShape(); pk != nil {
			if e.preview != nil {
				pk = e.preview
			}
			paintEditFrame(p, pk, primary, 1)
		}
	}
	if e.sel != nil && !e.dragging {
		for _, h := range shot.Handles {
			pt := shot.HandlePoint(*e.sel, h)
			var dot ui.Path
			dot.Circle(f32(pt.X), f32(pt.Y), 4)
			p.FillPath(&dot, colWhite)
			var ring ui.Path
			ring.Circle(f32(pt.X), f32(pt.Y), 3)
			p.StrokePath(&ring, 2, cross)
		}
	}
	if e.dragging && (len(e.snapGuides.X) > 0 || len(e.snapGuides.Y) > 0) {
		guide := primary.Alpha(0.85)
		for _, gx := range e.snapGuides.X {
			p.Fill(ui.Rect{X: f32(math.Round(gx)), Y: 0, W: 1, H: f32(d.H)}, guide, 0)
		}
		for _, gy := range e.snapGuides.Y {
			p.Fill(ui.Rect{X: 0, Y: f32(math.Round(gy)), W: f32(d.W), H: 1}, guide, 0)
		}
	}
	if e.showCross() {
		cy, cx := f32(math.Round(e.cursor.Y)-1), f32(math.Round(e.cursor.X)-1)
		p.Fill(ui.Rect{Y: cy, W: f32(d.W), H: 2}, cross, 0)
		p.Fill(ui.Rect{X: cx, W: 2, H: f32(d.H)}, cross, 0)
	}
}

// paintEditFrame：选中图形的虚线外框与手柄（箭头 / 直线只显示两端手柄）。
func paintEditFrame(p *ui.Painter, s *shot.Shape, primary ui.Color, z float64) {
	if b, ok := shot.ShapeBounds(s); ok && s.Kind != shot.Arrow && s.Kind != shot.Line {
		r := ui.Rect{X: f32(b.X*z - 2), Y: f32(b.Y*z - 2), W: f32(b.W*z + 4), H: f32(b.H*z + 4)}
		p.Stroke(ui.Rect{X: r.X - 1, Y: r.Y - 1, W: r.W + 2, H: r.H + 2}, gray(0, 0.4), 0, 1)
		p.StrokeDashed(r, colWhite, 0, 1)
	}
	for _, h := range shot.EditHandles(s) {
		r := ui.Rect{X: f32(h.X*z - 5), Y: f32(h.Y*z - 5), W: 10, H: 10}
		p.Shadow(r, 5, 0, 1, 2, 0, gray(0, 0.05))
		p.Fill(r, colWhite, 5)
		p.Stroke(r, primary, 5, 1)
	}
}

// shotLoupe：放大镜（冻结帧取样放大）+ 像素坐标与色值。不用 PassThrough：里面的字照样会接走按下，拖不出选框。
func (a *app) shotLoupe(c *ui.Context, d *shotDisplay) {
	e := &d.ed
	cur := *e.cursor
	pos := shot.PlaceNear(cur.X, cur.Y, shotLoupeSize, shotLoupePanelH, d.W, d.H, 20)
	px, py := int(math.Floor(cur.X*d.sx)), int(math.Floor(cur.Y*d.sy))
	e.sampled = ""
	if px >= 0 && py >= 0 && px < d.pxW && py < d.pxH {
		o := py*d.img.Stride + px*4
		e.sampled = fmt.Sprintf("#%02X%02X%02X", d.img.Pix[o], d.img.Pix[o+1], d.img.Pix[o+2])
	}
	half := shotLoupeSample / 2
	shade(ui.Column(c).Absolute().Left(f32(pos.X)).Top(f32(pos.Y)).Width(shotLoupeSize).Radius(rr(8)).Clip().
		Background(gray(0, 0.8)).Border(1, gray(1, 0.6)), lightTokens, shadeLift). // 放大镜、批注卡和说明的颜色不分深浅，投影也固定用浅色那组
		IgnoreInput(true).Children(func() {
		ui.Box(c).Size(shotLoupeSize, shotLoupeSize).Draw(func(p *ui.Painter, r ui.Rect) {
			p.Fill(r, colBlack, 0)
			cell := r.W / shotLoupeSample
			// 取样区越出画面的部分留黑：按可见部分裁剪源与目标
			x0, y0 := px-half, py-half
			sx0, sy0 := max(x0, 0), max(y0, 0)
			sx1, sy1 := min(x0+shotLoupeSample, d.pxW), min(y0+shotLoupeSample, d.pxH)
			if sx1 > sx0 && sy1 > sy0 {
				dst := ui.Rect{X: r.X + float32(sx0-x0)*cell, Y: r.Y + float32(sy0-y0)*cell, W: float32(sx1-sx0) * cell, H: float32(sy1-sy0) * cell}
				p.ImageRegion(d.bm, ui.Rect{X: float32(sx0), Y: float32(sy0), W: float32(sx1 - sx0), H: float32(sy1 - sy0)}, dst, ui.ImageOptions{})
			}
			p.Stroke(ui.Rect{X: r.X + float32(half)*cell, Y: r.Y + float32(half)*cell, W: cell, H: cell}, ui.RGBA(56, 132, 255, 0.9), 0, 1)
		})
		ui.Column(c).Padding(4, 6).Gap(2).Children(func() {
			mono := func(s string) ui.Element {
				return text(c, s, 10, 14, 400, colWhite).Font(fontMono).FontFeatures("tnum").SingleLine()
			}
			ui.Row(c).AlignItems(ui.Center).Justify(ui.SpaceBetween).Children(func() {
				mono(fmt.Sprintf("%d, %d", int(math.Round(cur.X*d.sx)), int(math.Round(cur.Y*d.sy))))
				sw := ui.Box(c).Size(10, 10).Radius(2).Border(1, gray(1, 0.5))
				if e.sampled != "" {
					sw.Background(shotColor(e.sampled))
				}
			})
			if e.sampled == "" {
				return
			}
			left := 900*time.Millisecond - c.Now().Sub(e.copiedAt)
			copied := !e.copiedAt.IsZero() && left > 0
			if copied {
				c.After(left)
			}
			col := shotColor(e.sampled)
			for _, r := range []struct {
				v, key string
				rgb    bool
			}{{e.sampled, "C", false}, {fmt.Sprintf("%d, %d, %d", col.R, col.G, col.B), "⇧C", true}} {
				ui.Row(c).Height(15).AlignItems(ui.Center).Justify(ui.SpaceBetween).Children(func() {
					if copied && e.copiedRGB == r.rgb {
						mono(tr("已复制"))
					} else {
						mono(r.v)
					}
					shotKeycap(c, r.key)
				})
			}
		})
	})
}

// shotToolbarPlace：按钮那一行放哪里，styleUp = 样式行加在它上面。选区下方 → 上方 → 都放不下就进选区内侧、
// 离底边 8（不占菜单栏和刘海那一行）。一律按带样式行的高度判断，选工具前后在同一侧。
func shotToolbarPlace(s shot.Rect, dH float64) (top float64, styleUp bool) {
	switch {
	case s.Y+s.H+shotBarGap+shotToolbarFull <= dH:
		return s.Y + s.H + shotBarGap, false
	case s.Y-shotBarGap-shotToolbarFull >= 0:
		return s.Y - shotBarGap - shotToolbarH, true
	}
	return s.Y + s.H - shotBarGap - shotToolbarH, true
}

// shotFrameBarTop：尺寸条的纵向位置。与选框的间隔同工具条（shotBarGap），且不与工具条重叠：
// 工具条在选区上方 → 尺寸条进选区内侧；否则贴选区上沿外侧，上方放不下也进内侧。
func shotFrameBarTop(s shot.Rect, toolbarTop float64) float64 {
	if toolbarTop > s.Y && s.Y >= shotFrameBarH+shotBarGap {
		return s.Y - shotBarGap - shotFrameBarH
	}
	return s.Y + shotBarGap
}

// shotFrameBar：选区上方：尺寸 + 圆角 / 阴影开合按钮，展开后跟滑块（参照 iShot）。
func (a *app) shotFrameBar(c *ui.Context, d *shotDisplay, pal shotPalette, pr shot.Rect, fr shotFrame, top float64) {
	s := d.ed.sel
	left := math.Min(s.X, math.Max(0, d.W-shotFrameBarW))
	bar := ui.Row(c).Absolute().Left(f32(left)).Top(f32(top)).Height(shotFrameBarH).Padding(0, 8).Gap(8).Radius(rr(10)).AlignItems(ui.Center).Cursor(ui.CursorDefault).Key("shot-frame-bar")
	pal.float(bar, shadeLift).Children(func() {
		text(c, fmt.Sprintf("%d × %d", int(pr.W), int(pr.H)), 11, 16, 400, pal.muted).Font(fontMono).FontFeatures("tnum")
		ui.Box(c).Size(1, 16).Background(pal.border)
		a.shotFrameToggle(c, d, pal, fr)
		if a.shotFrameOpen {
			a.shotFrameSliders(c, d, pal, fr)
		}
	})
}

// shotFrameToggle：圆角 / 阴影滑块的开合按钮（不常用，默认收起；本次运行内记住）。已设了圆角或阴影时图标用前景色提示。
func (a *app) shotFrameToggle(c *ui.Context, d *shotDisplay, pal shotPalette, fr shotFrame) {
	var col *ui.Color
	if fr.Radius > 0 || fr.Shadow > 0 {
		col = &pal.fg
	}
	if a.shotButton(c, d, pal, "frame", "square-round-corner", tr("圆角与阴影"), a.shotFrameOpen, false, col).Clicked() {
		a.shotFrameOpen = !a.shotFrameOpen
	}
}

// shotFrameSliders：出图圆角与阴影滑块（遮罩与长图标注窗共用）。
func (a *app) shotFrameSliders(c *ui.Context, d *shotDisplay, pal shotPalette, fr shotFrame) {
	slider := func(v *float64, icon, tip string, lo, hi, step float64) {
		row := ui.Row(c).Gap(4).AlignItems(ui.Center).Key("fs-" + icon)
		row.Children(func() {
			licon(c, icon, 14, pal.muted)
			if ui.Slider(c, v, lo, hi).Step(step).Width(80).Changed() {
				a.setShotFrame(fr)
			}
			text(c, fmt.Sprintf("%d", int(*v)), 11, 16, 400, pal.fg).Font(fontMono).FontFeatures("tnum").Width(24)
		})
		a.shotTipTarget(c, d, row, tip)
	}
	slider(&fr.Radius, "square-round-corner", tr("圆角"), 0, shot.MaxRadius, 2)
	slider(&fr.Shadow, "layers-2", tr("阴影"), 0, shot.MaxShadow, 2)
	if fr.Shadow > 0 {
		slider(&fr.ShadowAlpha, "blend", tr("阴影浓淡"), shot.ShadowAlphaMin, shot.ShadowAlphaMax, 5)
	}

}

type shotToolDef struct {
	tool             shot.Kind
	icon, label, tip string
}

var shotTools = []shotToolDef{
	{shot.Line, "slash", "直线", "直线"},
	{shot.RectK, "square", "矩形", "矩形"},
	{shot.Ellipse, "circle", "椭圆", "椭圆"},
	{shot.Arrow, "move-up-right", "箭头", "箭头"},
	{shot.Pen, "pencil", "画笔", "画笔"},
	{shot.Text, "type", "文字", "文字"},
	{shot.Mosaic, "mosaic", "马赛克", "点一行字就盖住，也能拖框"},
	{shot.Spotlight, "focus", "聚光灯", "聚光灯"},
	{shot.Number, "hash", "序号", "序号"},
	{shot.Callout, "message-square-text", "批注", "批注"},
}

// shotTipTarget：记下悬停中的元素与说明（HoverTip：遮罩不激活应用，原生 tooltip 不出现，自己画）。
func (a *app) shotTipTarget(c *ui.Context, d *shotDisplay, el ui.Element, tip string) {
	e := &d.ed
	if !el.Hovered() {
		return
	}
	if el.Pressed() {
		e.tipHidden = tip
	}
	if e.tip != tip {
		e.tip, e.tipAt = tip, c.Now()
		if e.tipHidden != tip {
			e.tipHidden = ""
		}
	}
	e.tipRect = el.Bounds()
	e.tipSeen = true
}

// shotTipLabel：从提示语里截出简短无障碍名称（去掉快捷键或补充说明）。
func shotTipLabel(tip string) string {
	for _, sep := range []string{"：", " · ", "（", " ⌘", " ⇧", " ⌥", " ⏎", " Esc"} {
		if l, _, ok := strings.Cut(tip, sep); ok {
			tip = l
		}
	}
	if n := len(tip); n > 2 && tip[n-2] == ' ' && tip[n-1] >= '0' && tip[n-1] <= '9' { // 工具的数字键（shotToolTip）
		tip = tip[:n-2]
	}
	return tip
}

// shotButton：工具条按钮 30pt、图标 18pt（IconButton sm + p-1.5）。
func (a *app) shotButton(c *ui.Context, d *shotDisplay, pal shotPalette, key, icon, tip string, pressed, disabled bool, iconColor *ui.Color) ui.Element {
	b := ui.Box(c).Size(30, 30).Radius(rr(8)).Center().Key("sb-" + key).Label(shotTipLabel(tip)).Role(ui.RoleButton)
	bg, fg := ui.Transparent, pal.muted
	if disabled {
		b.Opacity(0.45)
	} else {
		if b.Hovered() {
			bg, fg = pal.hover, pal.fg
		}
		if pressed { // 正在用的：浅蓝底加蓝图标，和悬停的灰底分得开
			bg, fg = pal.on(), pal.primary
		}
		b.AnimatePose(ui.Pose{Scale: pressScale(b.Pressed(), 0.94)}, tweenControl)
	}
	if iconColor != nil && !pressed {
		fg = *iconColor
	}
	fadeColor(b, "bg", bg, tweenControl)
	b.Children(func() {
		ic := licon(c, icon, 18, fg)
		if icon == "loader-circle" { // animate-spin
			ic.Rotate(b.Loop("spin", time.Second, ui.Linear) * 360)
		}
	})
	a.shotTipTarget(c, d, b, tip)
	return b
}

// on：选中的工具、粗细用的浅蓝底。
func (p shotPalette) on() ui.Color { return p.primary.Alpha(0.16) }

func shotSep(c *ui.Context, pal shotPalette) {
	ui.Box(c).Size(1, 16).Margin(0, 2).Background(pal.border)
}

func (a *app) shotToolbar(c *ui.Context, d *shotDisplay, pal shotPalette, top, h float64, showStyle, styleUp bool, styleKind shot.Kind, styleInk string, styleLv int) {
	e := &d.ed
	s := e.sel
	bar := ui.Column(c).Absolute().Top(f32(top)).Height(f32(h)).Padding(7, 8).Gap(8).Radius(rr(10)).Cursor(ui.CursorDefault)
	e.tipBar = bar.Bounds()
	if s.X+s.W < shotToolbarWEst {
		bar.Left(4)
	} else {
		bar.Right(f32(math.Max(d.W-(s.X+s.W), 0)))
	}
	hasTranslation := e.translation() != nil
	pal.float(bar, shadeLift).Children(func() {
		if showStyle && styleUp {
			a.shotStyleRow(c, d, pal, styleKind, styleInk, styleLv)
		}
		ui.Row(c).Gap(4).AlignItems(ui.Center).Children(func() {
			for i, t := range shotTools {
				if a.shotButton(c, d, pal, string(t.tool), t.icon, shotToolTip(i), e.tool == t.tool, false, nil).Clicked() {
					e.pickTool(t.tool)
				}
			}
			shotSep(c, pal)
			if a.shotButton(c, d, pal, "undo", "undo-2", tr("撤销 ⌘Z"), false, !e.canUndo(), nil).Clicked() && e.canUndo() {
				e.undo()
			}
			if a.shotButton(c, d, pal, "redo", "redo-2", tr("重做 ⇧⌘Z"), false, !e.canRedo(), nil).Clicked() && e.canRedo() {
				e.redo()
			}
			shotSep(c, pal)
			if a.shotButton(c, d, pal, "long", "scroll-text", tr("长截屏"), false, false, nil).Clicked() {
				a.shotStartLong(c, d)
			}
			if a.shotButton(c, d, pal, "ocr", "scan-text", tr("识别文字"), e.ocr != nil, false, nil).Clicked() {
				a.shotRunOCR(c, d)
			}
			trTip := tr("图内翻译")
			if hasTranslation {
				trTip = tr("取消翻译") + trAs(" · 按住看原文", " · Hold for the original")
			}
			trIcon := "languages"
			if e.translating {
				trIcon = "loader-circle"
			}
			tb := a.shotButton(c, d, pal, "translate", trIcon, trTip, hasTranslation, e.translating, nil)
			e.peekOriginal(c, hasTranslation && tb.Pressed())
			if tb.Clicked() && !e.translating && !e.peeked {
				a.shotTranslate(c, d)
			}
			scanIcon := "shield" // 识别敏感文字并打码（用户 2026-12-01：替代原「打码编辑」——存图后再开打码窗）
			if e.scanning {
				scanIcon = "loader-circle"
			}
			if a.shotButton(c, d, pal, "redact-scan", scanIcon, tr("识别敏感文字并打码"), false, e.scanning, nil).Clicked() && !e.scanning && e.sel != nil {
				e.commitEditing()
				a.redactScan(d, *e.sel, d.win)
			}
			shotSep(c, pal) // 左边是继续处理，右边是截图去哪里
			if a.shotButton(c, d, pal, "edit", "app-window", tr("在编辑窗中打开 ⌥⏎"), false, false, nil).Clicked() {
				a.shotOpenEditor(d)
				return
			}
			if a.shotButton(c, d, pal, "section", "folder-input", tr("存入分组…"), e.sectionMenu, false, nil).Clicked() {
				e.commitEditing()
				e.sectionMenu = true
			}
			for _, act := range []struct {
				act       shotAction
				icon, tip string
			}{
				{shotSaveAs, "download", tr("另存为…")},
				{shotPin, "pin", tr("钉在屏幕上")},
				{shotSend, "send", a.shotSendTip()},
			} {
				if a.shotButton(c, d, pal, string(act.act), act.icon, act.tip, false, false, nil).Clicked() {
					a.shotConfirm(d, act.act, "")
					return
				}
			}
			shotSep(c, pal)
			if a.shotButton(c, d, pal, "cancel", "x", tr("取消 Esc"), false, false, nil).Clicked() {
				a.endShot(true)
				return
			}
			a.shotCheckButton(c, d, pal, tr("完成"), tr("完成"), tr("复制并存入「剪贴」 ⏎ · 长按选分组"), false, func() { a.shotConfirm(d, shotSave, "") })
		})
		if showStyle && !styleUp {
			a.shotStyleRow(c, d, pal, styleKind, styleInk, styleLv)
		}
	})
	if e.sectionMenu {
		s := e.sel
		a.shotSectionMenu(c, d, pal, d.W, d.H, func(m ui.Element) {
			// 贴 ✓ 按钮右缘（工具条右内边距 8）
			right := 8.0
			if s.X+s.W < shotToolbarWEst {
				right = d.W - (4 + shotToolbarWEst) + 8 // 工具条贴左时估算右缘
			} else {
				right += math.Max(d.W-(s.X+s.W), 0)
			}
			m.Right(f32(math.Max(right, 0)))
			below := top > s.Y
			if room := d.H - (top + h + 4); below && room < 288 && top-4 > room { // 下方放不下整张列表且上方更宽：向上展开
				below = false
			}
			if below {
				m.Top(f32(top + h + 4))
			} else {
				m.Bottom(f32(d.H - top + 4))
			}
		}, func(id string) { a.shotConfirm(d, shotSection, id) })
	}
}

// shotSendTip：发送按钮的说明写出发到哪里。
func (a *app) shotSendTip() string {
	if _, _, ready := a.sendLinkLabel(); !ready {
		return tr("发送到当前目标") + " ⌘⏎"
	}
	return trAs("把截图发到 ", "Send screenshot to ") + a.target.Name + " ⌘⏎" // 识别面板里另有「发到 X」，那个发的是文字
}

// shotCheckButton：主按钮「✓ 完成」；长按或右键选择存入的分组。busy = 正在复查打码：换成转圈，点了不动。
func (a *app) shotCheckButton(c *ui.Context, d *shotDisplay, pal shotPalette, word, label, tip string, busy bool, done func()) {
	e := &d.ed
	b := ui.Row(c).Height(30).Padding(0, 10, 0, 8).Gap(4).Radius(rr(8)).AlignItems(ui.Center).Shrink(0).Key("sb-done").Label(label).Role(ui.RoleButton)
	bg, fg := pal.primary, colWhite
	if contrast(bg, colBlack) > contrast(bg, colWhite) {
		fg = colBlack
	}
	if b.Hovered() && !busy {
		bg = pal.hover.Over(bg)
	}
	fadeColor(b, "bg", bg, tweenControl)
	b.AnimatePose(ui.Pose{Scale: pressScale(b.Pressed() && !busy, 0.96)}, tweenControl)
	b.Children(func() {
		if busy {
			licon(c, "loader-circle", 14, fg).Rotate(b.Loop("spin", time.Second, ui.Linear) * 360)
		} else {
			licon(c, "check", 14, fg)
		}
		text(c, word, 12, 17, 600, fg).SingleLine()
	})
	a.shotTipTarget(c, d, b, tip)
	if busy {
		return
	}
	now := c.Now()
	switch {
	case b.Pressed():
		if e.checkDownAt.IsZero() {
			e.checkDownAt, e.checkLong = now, false
		}
		if !e.checkLong {
			if wait := shotLongPress - now.Sub(e.checkDownAt); wait > 0 {
				c.After(wait)
			} else {
				e.checkLong, e.sectionMenu = true, true
			}
		}
	default:
		e.checkDownAt = time.Time{}
	}
	if b.RightClicked() {
		e.sectionMenu = true
	}
	if b.Clicked() {
		if e.checkLong {
			e.checkLong = false
			return
		}
		done()
	}
}

// shotSectionMenu：「存入分组」列表（长按 / 右键 ✓），点外面关闭。place 摆位置，choose 存入。
func (a *app) shotSectionMenu(c *ui.Context, d *shotDisplay, pal shotPalette, W, H float64, place func(ui.Element), choose func(string)) {
	e := &d.ed
	if ui.Box(c).Absolute().Top(0).Left(0).Size(f32(W), f32(H)).Clicked() {
		e.sectionMenu = false
		return
	}
	m := ui.Column(c).Absolute().Width(192).MaxHeight(288).Padding(4).Radius(rr(8)).Key("shot-sections")
	place(m)
	var secs []store.Section
	for _, sec := range a.store.Sections() {
		if sec.ID != store.SectionClipboard {
			secs = append(secs, sec)
		}
	}
	pal.float(m, shadePop).Children(func() {
		text(c, tr("存入分组"), 11, 16, 400, pal.muted).Padding(4, 8)
		if len(secs) == 0 {
			text(c, tr("没有可存入的分组"), 11, 16, 400, pal.muted).Padding(4, 8)
		}
		ui.Scroll(c).Children(func() {
			for _, sec := range secs {
				row := ui.Box(c).Padding(4, 8).Radius(rr(6)).Key("sec-" + sec.ID)
				if row.Hovered() {
					row.Background(pal.accent)
				}
				row.Children(func() { text(c, sectionName(sec), 12, 17, 400, pal.fg).SingleLine() })
				if row.Clicked() {
					e.sectionMenu = false
					choose(sec.ID)
					return
				}
			}
		})
	})
}

// shotColorNames：标注色的悬停说明。
var shotColorNames = map[string]string{"#FF3B30": "红", "#FFCC00": "黄", "#34C759": "绿", "#007AFF": "蓝", "#FFFFFF": "白", "#000000": "黑"}

// shotStyleRow：粗细三档 + 6 色（马赛克只显示粗细，即颗粒大小）。
func (a *app) shotStyleRow(c *ui.Context, d *shotDisplay, pal shotPalette, kind shot.Kind, ink string, lv int) {
	e := &d.ed
	apply := func(nink string, nlv int) {
		if kind == shot.Mosaic { // 遮法只记在本次运行里；颗粒档与其他工具共用粗细
			a.redactFill = nink
			shared, _ := a.shotStyle(shot.RectK)
			a.setShotStyle(kind, shared, nlv)
		} else {
			a.setShotStyle(kind, nink, nlv)
		}
		if t := e.editing; t != nil {
			t.Color, t.Size = nink, nlv
		} else if p := e.pickedShape(); p != nil {
			n := *p
			n.Color, n.Size = nink, nlv
			e.replacePicked(p, &n)
		}
	}
	lvTips := [3]string{tr("细"), tr("中"), tr("粗")}
	if kind == shot.Mosaic {
		lvTips = [3]string{tr("颗粒：小"), tr("颗粒：中"), tr("颗粒：大")}
	}
	fill := redactFillOf(ink)
	ui.Row(c).Gap(8).Padding(0, 4).AlignItems(ui.Center).Children(func() {
		for i := range 3 {
			if kind == shot.Mosaic && fill != redactMosaic { // 实色没有颗粒
				break
			}
			b := ui.Box(c).Size(20, 20).Radius(rr(6)).Center().Key(fmt.Sprintf("lv-%d", i)).Label(lvTips[i]).Role(ui.RoleButton)
			dot := pal.fg
			if lv == i {
				b.Background(pal.on())
				dot = pal.primary
			}
			sz := float32(4 + i*3)
			b.Children(func() { ui.Box(c).Size(sz, sz).Radius(sz / 2).Background(dot) })
			a.shotTipTarget(c, d, b, lvTips[i])
			if b.Clicked() {
				apply(ink, i)
			}
		}
		if kind == shot.Mosaic {
			if fill == redactMosaic {
				ui.Box(c).Size(1, 16).Background(pal.border)
			}
			for _, f := range redactFills {
				b := ui.Box(c).Size(16, 16).Radius(rr(6)).Center().Border(1, pal.swatch()).Key("fill-" + f.tip).Label(tr(f.tip)).Role(ui.RoleButton)
				switch f.val {
				case redactBlack:
					b.Background(ui.RGB(shot.RedactBlack[0], shot.RedactBlack[1], shot.RedactBlack[2]))
				case redactWhite:
					b.Background(ui.RGB(255, 255, 255))
				}
				if f.icon != "" {
					b.Children(func() { licon(c, f.icon, 11, pal.fg) })
				}
				if f.val == fill {
					b.DrawOver(func(p *ui.Painter, r ui.Rect) {
						p.Stroke(ui.Rect{X: r.X - 3, Y: r.Y - 3, W: r.W + 6, H: r.H + 6}, pal.primary, 9, 2)
					})
				}
				a.shotTipTarget(c, d, b, tr(f.tip))
				if b.Clicked() {
					apply(f.val, lv)
				}
			}
			return
		}
		ui.Box(c).Size(1, 16).Background(pal.border)
		for _, col := range shot.Colors {
			on := col == ink
			edge := pal.border
			if col == "#FFFFFF" || col == "#000000" { // 和工具条底色分不开的两块描一圈看得见的边
				edge = pal.swatch()
			}
			b := ui.Box(c).Size(16, 16).Radius(rr(6)).Background(shotColor(col)).Border(1, edge).Key("ink-" + col).Label(tr(shotColorNames[col])).Role(ui.RoleButton)
			if on {
				b.DrawOver(func(p *ui.Painter, r ui.Rect) {
					p.Stroke(ui.Rect{X: r.X - 3, Y: r.Y - 3, W: r.W + 6, H: r.H + 6}, pal.primary, 9, 2)
				})
			}
			a.shotTipTarget(c, d, b, tr(shotColorNames[col]))
			if b.Clicked() {
				apply(col, lv)
			}
		}
	})
}

// shotTextEditor：文字输入框（600 字重、1.25 行高、虚线框）；⏎ 换行，⌘⏎ / Esc / 点别处完成。
func (a *app) shotTextEditor(c *ui.Context, d *shotDisplay, z float64, border ui.Color) {
	e := &d.ed
	t := e.editing
	fs := shot.FontSize[clampLv(t.Size)]
	lines := strings.Split(t.Text, "\n")
	w := 40.0
	for _, l := range lines {
		w = math.Max(w, shot.TextWidth(l, fs)*z+12)
	}
	ui.TextAreaBase(c, &t.Text).Absolute().Left(f32(t.X*z)).Top(f32(t.Y*z)).Width(f32(w)).Lines(len(lines), len(lines)).
		Font(shotFont).FontSize(f32(fs*z)).FontWeight(600).FixedLineHeight(f32(fs*z*shot.TextLineHeight)).TextColor(shotColor(t.Color)).
		Border(1, border).BorderStyle(ui.BorderDashed).Scrollbars(false).Focus().
		OnTextKey(func(k ui.TextKey) bool {
			if shotEditDone(k) {
				e.commitEditing()
				return true
			}
			return false
		})
	// 头一回用文字工具：框下淡显一次按键提示，这段写完就不再出（⏎ 从「完成」改成了「换行」，老习惯要有个交代）
	if e.hintFor != t {
		seen := true
		a.store.View(func(s *store.Settings) { seen = s.Shot.TextHintSeen })
		if seen {
			return
		}
		e.hintFor = t
		a.patchSettings(func(s *store.Settings) { s.Shot.TextHintSeen = true })
	}
	top := t.Y*z + float64(len(lines))*fs*z*shot.TextLineHeight + 6
	ui.Row(c).Absolute().Left(f32(t.X*z)).Top(f32(top)).Height(20).Padding(0, 7).Radius(rr(6)).AlignItems(ui.Center).
		Background(gray(0, 0.7)).PassThrough().Key("text-hint").
		Children(func() { text(c, tr("⏎ 换行 · ⌘⏎ 完成"), 10.5, 14, 500, colWhite).SingleLine() })
}

// shotEditDone：标注文字 / 批注说明的完成键——⌘⏎ 或 Esc；单按 ⏎ 换行（同详情预览的 ⌘⏎ 保存）。
func shotEditDone(k ui.TextKey) bool {
	return k.Key == ui.KeyEscape || (k.Key == ui.KeyEnter && k.Mods&ui.Cmd != 0)
}

// calloutDraft：按 clip 的批注编号，以及填写中的那条在 shapes 里的图形（替换原图形的位置，或追加在最后）。
func (e *shotEditor) calloutDraft(shapes []*shot.Shape, clip shot.Rect) (map[*shot.Shape]int, *shot.Shape) {
	numbers := shot.CalloutNumbersIn(shapes, clip)
	var drafted *shot.Shape
	if e.note != nil {
		for _, s := range shapes {
			if s.Kind == shot.Callout && s.X1 == e.note.Shape.X1 && s.Y1 == e.note.Shape.Y1 && s.X2 == e.note.Shape.X2 && s.Y2 == e.note.Shape.Y2 {
				drafted = s
			}
		}
	}
	return numbers, drafted
}

// 批注标签 / 输入卡的浅色卡片配色（深浅色界面一致）。
var calloutCardBg, calloutCardBorder, calloutCardText = gray(1, 0.7), gray(0, 0.1), gray(0, 0.85)

// shotCallouts：已填说明以浅色标签贴在编号贴片右侧（只在编辑时显示，不进出图）。正在填写的输入卡见 shotNoteCard。
func (a *app) shotCallouts(c *ui.Context, d *shotDisplay, shapes []*shot.Shape, z float64, clip shot.Rect) {
	numbers, drafted := d.ed.calloutDraft(shapes, clip)
	cardBg, cardBorder, cardText := calloutCardBg, calloutCardBorder, calloutCardText
	for _, s := range shapes {
		n, ok := numbers[s]
		if !ok || strings.TrimSpace(s.Note) == "" || s == drafted {
			continue
		}
		t := shot.CalloutTag(s, n)
		lines := strings.Split(strings.TrimSpace(s.Note), "\n") // 说明换了行的照行显示，每行仍单行截断
		padY := float32(0)
		if len(lines) > 1 {
			padY = 2
		}
		note := strings.Join(lines, "\n")
		// 不穿透：右键「复制说明」（多行说明单独贴到别处）；标签只盖住框内左上角一小块，画图从别处起手即可
		shade(ui.Row(c).Absolute().Left(f32((t.X+t.W)*z)).Top(f32(t.Y*z)).MinHeight(f32(t.H*z)).MaxWidth(240).Padding(padY, 6).AlignItems(ui.Center).
			Radius(0, rr(8), rr(8), 0).Background(cardBg).Border(1, cardBorder), lightTokens, shadeRest).Cursor(ui.CursorDefault).
			Key(fmt.Sprintf("cl-%d", n)).Label(fmt.Sprintf(tr("批注 %d 说明"), n)).
			ContextMenu(func(m *ui.Menu) {
				if m.Item(tr("复制说明")).Chosen() {
					a.sys.Write([]macos.Item{{macos.TypeString: []byte(note)}}, false)
					done := trn("已复制 %d 字", utf8.RuneCountInString(note))
					a.shotSay(&d.ed, "ok", done, done)
				}
			}).
			Children(func() {
				ui.Column(c).Shrink(1).Children(func() {
					for _, l := range lines {
						text(c, l, 11, 16, 400, cardText).SingleLine()
					}
				})
			})
	}
}

// shotNoteCard：正在填写批注说明时在框下方出输入卡。在工具条之后构建（同 shotTextEditor）：
// 框靠近选区底部时卡片随多行长高，压在工具条上而不是被它盖住。
func (a *app) shotNoteCard(c *ui.Context, d *shotDisplay, shapes []*shot.Shape, z float64, clip shot.Rect) {
	e := &d.ed
	if e.note == nil {
		return
	}
	numbers, drafted := e.calloutDraft(shapes, clip)
	cardBg, cardBorder, cardText := gray(1, 0.94), calloutCardBorder, calloutCardText // 输入卡近乎不透明：压在工具条上时底下的图标不透出来
	b := shot.Box(e.note.Shape)
	n := numbers[drafted]
	if n == 0 {
		n = len(numbers)
	}
	color := e.note.Shape.Color
	// 放不下就翻到框上方、底边贴框长高：截图遮罩贴屏幕底、长截图标注窗贴图片底时卡片不出界。
	// 高度按换行估算（自动折行不计，最多 6 行），水平方向收在画布内。
	const cardW = 256.0
	rows := min(strings.Count(e.note.Text, "\n")+1, 6)
	cardH := 8 + math.Max(24, 4+16*float64(rows)) + 2
	W, H := d.W*z, d.H*z
	below := (b.Y+b.H)*z + 6
	card := ui.Row(c).Absolute().Left(f32(math.Max(0, math.Min(b.X*z, W-cardW))))
	if below+cardH > H && b.Y*z-6-cardH >= 0 {
		card.Bottom(f32(H - b.Y*z + 6))
	} else {
		card.Top(f32(below))
	}
	// 多行说明：⏎ 换行、随内容长高（最多 6 行后滚动）；编号贴片与右侧「⌘⏎」完成钮对齐首行。
	shade(card.Width(cardW).Padding(4, 6, 4, 4).Gap(8).Radius(rr(8)).AlignItems(ui.Start).
		Background(cardBg).Border(1, cardBorder), lightTokens, shadePop).Cursor(ui.CursorDefault).
		Children(func() {
			ui.Box(c).Height(24).MinWidth(24).Padding(0, 4).Radius(rr(8)).Center().Shrink(0).Background(shotColor(color)).
				Children(func() { text(c, fmt.Sprint(n), 11, 16, 700, shotColor(shot.NumberTextColor(color))) })
			ui.TextAreaBase(c, &e.note.Text).Grow(1).Margin(4, 0, 0, 0).Lines(1, 6).Font(fontSans).FontSize(12).FixedLineHeight(16).TextColor(cardText).
				Placeholder(tr("这里要怎么改？")).PlaceholderColor(gray(0, 0.4)).Label(tr("批注说明")).Scrollbars(false).Focus().
				OnTextKey(func(k ui.TextKey) bool {
					if shotEditDone(k) {
						e.commitEditing()
						return true
					}
					return false
				})
			done := ui.Box(c).Height(24).Padding(0, 4).Radius(rr(6)).Center().Shrink(0).Role(ui.RoleButton).Label(tr("完成（⌘⏎）")).Key("note-done").
				Children(func() { text(c, "⌘⏎", 10.5, 16, 500, gray(0, 0.4)).SingleLine() })
			if done.Hovered() {
				done.Background(gray(0, 0.06))
			}
			if done.Clicked() {
				e.commitEditing()
			}
		})
}

// shotHoverTip：停留 400ms 后在按钮下方（贴底时上方）显示说明；连续滑过工具条时热切立即显示。
func (a *app) shotHoverTip(c *ui.Context, d *shotDisplay, W, H float64) {
	e := &d.ed
	if !e.tipSeen {
		e.tip, e.tipHidden = "", ""
		return
	}
	e.tipSeen = false
	if e.tip == "" || e.tipHidden == e.tip {
		return
	}
	now := c.Now()
	warm := !e.tipShownAt.IsZero() && e.tipAt.Sub(e.tipShownAt) <= shotTipWarm
	if wait := shotTipDelay - now.Sub(e.tipAt); wait > 0 && !warm {
		// 每帧都要重设 After：按钮悬停过渡等后续帧会清空上一帧的定时器。
		c.After(wait)
		return
	}
	r := e.tipRect
	if r.W <= 0 && r.H <= 0 {
		return
	}
	e.tipShownAt = now
	sp := ui.Span{Text: e.tip, Font: fontSans, Size: 11}
	tw, th := c.MeasureText(224, sp)
	w := float32(math.Ceil(float64(tw))) + 18
	h := max(float32(math.Ceil(float64(th))), 16) + 8
	half := float64(w)/2 + 8
	cx := float64(r.X + r.W/2)
	if W > 2*half {
		cx = math.Min(math.Max(cx, half), W-half)
	} else {
		cx = W / 2
	}
	tip := shade(ui.Box(c).Absolute().Left(f32(cx)-w/2).Width(w).Padding(4, 8).Center().Radius(rr(8)).
		Background(gray(0, 0.82)).Border(1, gray(1, 0.14)), lightTokens, shadeLift).PassThrough().Key("shot-hover-tip").Role(ui.RoleTooltip)
	below, above, up := r.Y+r.H+12, r.Y-12-h, false
	if b := e.tipBar; r.X >= b.X && r.Y >= b.Y && r.X+r.W <= b.X+b.W && r.Y+r.H <= b.Y+b.H { // 工具条里的：说明出在整条外侧，上面一行的往上、下面一行的往下
		below, above = b.Y+b.H+5, b.Y-5-h
		up = r.Y+r.H/2 < b.Y+b.H/2-2 && above >= 4
	}
	if !up && float64(below+h)+4 < H {
		tip.Top(below)
	} else {
		tip.Top(max(4, above))
	}
	tip.Children(func() { text(c, e.tip, 11, 16, 400, colWhite).TextAlign(ui.Center).Wrap() })
}

var crosshairLabels = map[string]string{"sky": "浅天蓝", "white": "白", "lime": "黄绿", "magenta": "品红"}

// crosshairControl 同 Tauri CrosshairColorRow：色条预览 · 四色分段 · 不透明度滑杆（30–100%，步进 5）。
func (a *app) crosshairControl(c *ui.Context, k tokens) {
	p := a.store.Settings().Shot
	cur := cmpOr(p.Crosshair, shot.DefaultCrosshair.Preset)
	sel := max(0, slices.Index(shot.CrosshairPresetNames, cur))
	alpha := p.CrosshairAlpha
	if alpha <= 0 {
		alpha = shot.DefaultCrosshair.Alpha
	}
	ui.Row(c).Wrap().Gap(8).AlignItems(ui.Center).Children(func() {
		ui.Box(c).Size(2, 16).Radius(1).Background(a.shotCross())
		labels := make([]string, len(shot.CrosshairPresetNames))
		for i, n := range shot.CrosshairPresetNames {
			labels[i] = tr(crosshairLabels[n])
		}
		if segmented(c, k, &sel, labels...) {
			a.patchSettings(func(x *store.Settings) { x.Shot.Crosshair = shot.CrosshairPresetNames[sel] })
		}
		if sliderValue(c, k, &alpha, shot.CrosshairAlphaMin, shot.CrosshairAlphaMax, 5, fmt.Sprintf("%d%%", int(alpha))) {
			a.patchSettings(func(x *store.Settings) { x.Shot.CrosshairAlpha = alpha })
		}
	})
}
