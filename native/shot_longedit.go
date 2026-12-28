package main

import (
	"bytes"
	"fmt"
	"image"
	"image/draw"
	"image/png"
	"math"
	"slices"
	"strings"
	"time"

	"github.com/egoist/mygo"
	"github.com/egoist/mygo/ui"

	"github.com/toskr/native/internal/diag"
	"github.com/toskr/native/internal/macos"
	"github.com/toskr/native/internal/shot"
	"github.com/toskr/native/internal/store"
)

// 长图标注窗（LongShotView）：可滚动查看拼好的长截屏，用与遮罩相同的工具标注，可裁剪；
// 完成后存入「剪贴」/ 分组 / 另存为。从钉图打开时 ✓ 改为更新那张钉图。

type longOrigin struct {
	front, frontID string
	web            *shotWeb
	clip           *shotClip
	pin            *pinWin     // 非空：✓ 写回这张钉图
	note           *store.Note // 非空：✓ 替换卡片里的 file 这张图（可撤销）
	file           string
	draft          string // 非空：✓ 替换输入区里这张暂存图（同 Tauri 草稿图 quickLook kind=draft）
	shot           bool   // 区域截图 ⌥⏎ 转来（标题写「编辑截图」）；✓ 同长截屏存入「剪贴」
	reopen         bool   // 截图前面板开着：存入 / 没出图就关掉后恢复面板（同遮罩 endShot，发送 / 钉图 / 另存为不恢复）
}

type longCropDrag struct {
	handle shot.Handle // "" = 框内拖动整体平移
	x, y   float64
	orig   shot.Rect
	was    *shot.Rect // 按下前的 le.crop（nil = 整张）：取消拖动时原样放回
}

type longEditor struct {
	d        *shotDisplay // 图片当作一块「屏」：W/H 为图片 pt，sx = sy = 像素 / pt
	origin   longOrigin
	display  shot.Rect // 开在哪块屏（全局 pt）：撤销关闭时原处重开
	win      *mygo.Window
	crop     *shot.Rect // 裁剪框（图片 pt），nil = 整张
	cropping bool
	cropDrag *longCropDrag
	ocrAt    shot.Rect // 识别文字时的范围（图片 pt）：行框按它定位
	hover    ui.Cursor
	z        float64 // 显示倍率
	zoom     float64 // 用户选的倍率；0 = 适合宽度（宽于窗口时等比缩小，不放大）
	closed   bool

	// 放大后的平移（shot_zoom.go）：视口大小、按着空格、拖动起点（指针与滚动量）
	viewW, viewH float64
	pan          bool
	panFrom      *[4]float32

	// cropRatio：锁定的宽高比（0 = 自由）；cropGuides：拖动中吸住的参考线（shot_cropbar.go）
	cropRatio  float64
	cropGuides shot.SnapGuides

	// 拖动中贴边自动滚动（打码等拖到视口以外）：scroll 是画布外的纵向滚动区；ptrX/ptrY 是最近一次指针事件的图片 pt 坐标，
	// ptrScrollY 是那时的滚动量，ptrShift 是拖动预览按的 ⇧；laidY 是上一帧布局的滚动量（指针局部坐标按它算）。
	// 拖动中滚动量或 ⇧ 一变，终点跟过去（followScroll）。
	scroll            ui.ScrollState
	ptrX, ptrY        float64
	ptrScrollX, laidX float32
	ptrScrollY, laidY float32
	ptrShift          bool
}

// longEditFullW：顶栏 21 个按钮 + 最长尺寸标签（「99999 × 99999」与显示比例）一行放下的宽，新开窗口不窄于它；
// 窄于它时次要操作（识别文字 / 识别敏感文字 / 圆角与阴影 / 另存为 / 存入分组 / 发送）收进「⋯」，longEditMinW 是收起后仍放得下的最小宽。
// 此前固定最小 680 / 640 又不收：小图打开时尺寸标签被挤成三行、右端 ✓ 被裁掉（用户 2026-12-02）。
const longEditFullW, longEditMinW = 920, 746

// openLongEditorFn 可替换（测试里不开窗）。init 里赋值：openLongEditor → 撤销关闭重开又经由它，直接初始化会成环。
var openLongEditorFn func(a *app, img *image.RGBA, scale float64, display shot.Rect, origin longOrigin) *longEditor

func init() { openLongEditorFn = (*app).openLongEditor }

func (a *app) openLongEditor(img *image.RGBA, scale float64, display shot.Rect, origin longOrigin) *longEditor {
	pxW, pxH := img.Rect.Dx(), img.Rect.Dy()
	d := &shotDisplay{W: float64(pxW) / scale, H: float64(pxH) / scale, pxW: pxW, pxH: pxH, sx: scale, sy: scale, img: img, bm: ui.NewBitmap(img)}
	le := &longEditor{d: d, origin: origin, z: 1, display: display}
	winW := math.Min(math.Max(d.W+48, longEditFullW), display.W*0.9)
	winH := math.Min(math.Max(d.H+120, 400), display.H*0.85)
	title := fmt.Sprintf(tr("长截屏 %d×%d"), pxW, pxH)
	if origin.pin != nil {
		title = fmt.Sprintf(tr("编辑钉图 %d×%d"), pxW, pxH)
	} else if origin.note != nil || origin.draft != "" {
		title = fmt.Sprintf(tr("标注图片 %d×%d"), pxW, pxH)
	} else if origin.shot {
		title = fmt.Sprintf(tr("编辑截图 %d×%d"), pxW, pxH)
	}
	le.win = mygo.NewWindow(mygo.WindowOptions{
		Title: title, Width: int(winW), Height: int(winH), UseContentSize: true, MinWidth: longEditMinW, MinHeight: 400, AlwaysOnTop: true, Hidden: true,
		X: int(display.X + (display.W-winW)/2), Y: int(display.Y + (display.H-winH)/2),
		Content: ui.View(func(c *ui.Context) { a.longEditorView(c, le) }),
	})
	a.longOpen++
	le.win.OnClosed(func() { // 标题栏关闭：同 Esc（close() 先置 closed，出图 / Esc 关窗不会再走这里）
		a.longOpen--
		if !le.closed {
			le.closed = true
			a.longDiscarded(le)
		}
	})
	le.win.SetVisibleOnAllWorkspaces(true)
	macos.ActivateSelf()
	le.win.Show()
	le.win.Focus()
	return le
}

func (le *longEditor) close() {
	if le.closed {
		return
	}
	le.closed = true
	if le.win != nil {
		le.win.Destroy()
	}
}

// restorePanelFn：截图前开着的面板在流程结束后恢复（同 endShot）。可替换：无头测试没有面板。
var restorePanelFn = func(a *app) {
	if a.panel != nil {
		a.panel.Show()
	}
}

// longCancel：Esc 关窗不出图。
func (a *app) longCancel(le *longEditor) {
	le.close()
	a.longDiscarded(le)
}

// longDiscarded：标注窗没出图就关了（Esc / 标题栏关闭）。图本身还没存（区域截图转来、长截屏）或有标注 / 裁剪时，
// 气泡可「撤销」原样重开（图、标注、裁剪都在）；撤销闭包只经 a.longGone 取图，30 秒后放掉，不让整张长图一直占着内存。
func (a *app) longDiscarded(le *longEditor) {
	if le.origin.reopen {
		restorePanelFn(a)
	}
	o := le.origin
	unstored := o.pin == nil && o.note == nil && o.draft == ""
	if !unstored && len(le.d.ed.hist.Shapes) == 0 && le.crop == nil {
		return
	}
	msg := tr("标注未保存，编辑窗已关闭")
	if unstored {
		msg = tr("截图未保存，编辑窗已关闭")
	}
	diag.Push("标注窗未出图关闭 %d×%d 标注 %d（可撤销）", le.d.pxW, le.d.pxH, len(le.d.ed.hist.Shapes))
	a.longLost(le, "info", msg)
}

// longLost：图没存下来——气泡可「撤销」，把 le 里的图、标注、裁剪放回编辑窗。
func (a *app) longLost(le *longEditor, kind, msg string) {
	if a.store.Settings().Stealth { // 隐身只放行 warn：丢图是用户刚按出来的、要能撤回，不能被静默
		kind = "warn"
	}
	a.longGone = le
	a.showHUDUndo(kind, msg, func() {
		if g := a.longGone; g != nil {
			a.longGone = nil
			a.reopenLongEditor(g)
		}
	})
	time.AfterFunc(30*time.Second, func() {
		a.onMain(func() {
			if a.longGone == le {
				a.longGone = nil
			}
		})
	})
}

// reopenLongEditor：撤销关闭——同一张图在原来那块屏重开，标注（含撤销历史）与裁剪原样带回。
func (a *app) reopenLongEditor(old *longEditor) {
	le := old.origin.pin.edited(openLongEditorFn(a, old.d.img, old.d.sx, old.display, old.origin))
	le.d.ed.hist, le.crop, le.cropRatio = old.d.ed.hist, old.crop, old.cropRatio
	if le.win != nil {
		le.win.Invalidate()
	}
}

// finish：出图（标注 + 裁剪 + 圆角阴影）后写回来源，或按动作存入 / 另存为，随后关窗。
// longFinish：出图前，有打码就把成品重新 OCR 一遍（redactFailing）：打码处仍能认出字的不出图、标红那几处并提示；
// 通过或复检 OCR 不可用时照常出图（longFinishNow）。
func (a *app) longFinish(le *longEditor, act shotAction, section string) {
	d, e := le.d, &le.d.ed
	if e.verifying {
		return
	}
	sel := le.cropRect()
	shapes := e.allShapes()
	if !hasRedact(shapes) {
		a.longFinishNow(le, act, section)
		return
	}
	out := renderShot(d, sel, shapes, shotFrame{}) // 无边框：与选区像素对齐
	if out == nil {
		return
	}
	e.verifying, e.redactBad = true, nil
	onWin(le.win, func(update func(func())) {
		lines, err := recheckOCR(out)
		update(func() {
			e.verifying = false
			if le.closed {
				return
			}
			if err != nil || len(lines) == 0 { // 一行都没认出：可能真没字，也可能没认出来，不能当成通过
				diag.Push("打码复检跳过：复检 OCR 不可用（%v）识别行=%d", err, len(lines))
				gen := a.hudGen
				a.longFinishNow(le, act, section)
				note := tr("没读到文字，打码没有复检")
				if a.hudGen != gen && a.hudKind != "warn" { // 出图有自己的气泡：写在第二行
					a.hudSub = note
				} else if a.hudGen == gen {
					a.showHUD("info", note)
				}
				return
			}
			bad := redactFailing(d, sel, shapes, out, lines)
			if len(bad) == 0 {
				diag.Push("打码复检通过 识别行=%d", len(lines))
				a.longFinishNow(le, act, section)
				return
			}
			e.redactBad = bad
			diag.Push("打码复检未通过：%d 处", len(bad))
			a.showHUD("warn", trn("打码校验未通过：%d 处打码里仍能认出文字（已标红），请扩大范围或改用实色", len(bad)))
		})
	})
}

// calloutHead：批注说明那一段的标题。
const calloutHead = "图上的标注（序号对应图中区域）："

// withCallouts 把批注说明接到正文末尾：只有占位标题时直接用说明；正文已经以一段说明结尾就接在那段里，同样的不再加一遍
// （不替换上一次的说明：那次的编号还画在图上）。
func withCallouts(body, caption string) string {
	b := strings.TrimRight(body, " \n")
	if caption == "" {
		return body
	}
	if strings.TrimSpace(b) == "" || store.IsImagePlaceholder(b) {
		return caption
	}
	head := tr(calloutHead)
	items := strings.TrimPrefix(caption, head+"\n")
	if i := strings.LastIndex(b, head); i >= 0 && !strings.Contains(b[i:], "\n\n") {
		if strings.Contains(b[i:], items) {
			return b
		}
		return b + "\n" + items
	}
	return b + "\n\n" + caption
}

func (a *app) longFinishNow(le *longEditor, act shotAction, section string) {
	d, e := le.d, &le.d.ed
	sel := le.cropRect()
	shapes := e.allShapes()
	out := renderShot(d, sel, shapes, a.shotFrame())
	if out == nil {
		return
	}
	caption := shot.CalloutPromptIn(shapes, sel, tr(calloutHead))
	le.close()
	if le.origin.reopen && (act == shotSave || act == shotSection) {
		restorePanelFn(a)
	}
	if act == shotSave && le.origin.pin != nil {
		a.pinReplace(le.origin.pin, out, caption)
		return
	}
	var buf bytes.Buffer
	_ = (&png.Encoder{CompressionLevel: png.BestSpeed}).Encode(&buf, out)
	if f := le.origin.draft; act == shotSave && f != "" {
		a.replaceDraftImage(f, buf.Bytes(), out.Rect.Dx(), out.Rect.Dy(), caption)
		return
	}
	if n := le.origin.note; act == shotSave && n != nil {
		a.replaceNoteImage(*n, le.origin.file, buf.Bytes(), out.Rect.Dx(), out.Rect.Dy(), tr("已替换卡片里的图片"), caption)
		return
	}
	if act == shotSaveAs {
		go a.saveShotAs(buf.Bytes(), le, caption)
		return
	}
	a.storeShot(out, buf.Bytes(), act, section, caption, shotFrom{le.origin.front, le.origin.frontID, le.origin.web, le.origin.clip})
}

// longEsc：标注窗的 Esc 登记成浮层快捷键（OverlayShortcut）——不占键：画布拿着焦点时 Esc 先同步交给 longInput（拖动中当场放弃），
// 画布不接才排到下一帧走这里。用 c.Shortcut 登记会占键（mygo ui/input.go claimedBy），按下画布到首帧布局之间按的 Esc 会被它抢走、
// 排到下一帧，落在随后的松手之后（先提交后取消）。
func longEsc(c *ui.Context) bool { return c.Root().OverlayShortcut(0, ui.KeyEscape) }

func (a *app) longKeys(c *ui.Context, le *longEditor) {
	e := &le.d.ed
	if e.verifying { // 正在复查打码：画面不能改，只留 Esc 关窗
		if longEsc(c) {
			a.longCancel(le)
		}
		return
	}
	if le.dragging() { // 拖动中不登记快捷键：Esc 由画布 longInput 当场接（带不带 ⇧ 都放弃这一下拖动），⌘Z / ⏎ 拖完再按
		return
	}
	if e.editing != nil || e.note != nil {
		return
	}
	if le.zoomKeys(c) {
		return
	}
	if e.ocr != nil && !e.sectionMenu { // 识别结果开着时只接管 Esc（先清查找词，再收起），其余交给结果里的输入框
		if longEsc(c) {
			if e.ocr.fanOpen { // 先关「同时发到」，再清查找词，最后收起
				e.ocr.fanOpen = false
			} else if e.ocr.query != "" {
				e.ocr.setQuery("")
			} else {
				e.ocr = nil
			}
		}
		return
	}
	if !e.sectionMenu && e.pickedShape() != nil {
		switch {
		case c.Shortcut(0, ui.KeyBackspace) || c.Shortcut(0, ui.KeyDelete):
			e.replacePicked(e.pickedShape(), nil)
			return
		case longEsc(c):
			e.picked = nil
			return
		}
		if dx, dy, ok := arrowStep(c); ok {
			e.nudgeShape(c.Now(), dx, dy, le.d.W, le.d.H)
			return
		}
	}
	if !e.sectionMenu && le.longCropKeys(c) {
		return
	}
	if t, ok := shotToolKey(c); ok && !e.sectionMenu {
		le.cropping = false
		e.pickTool(t)
		return
	}
	switch {
	case longEsc(c):
		switch {
		case e.sectionMenu:
			e.sectionMenu = false
		case le.cropping:
			le.cropping = false
		case e.tool != "":
			e.tool = ""
		default:
			a.longCancel(le)
		}
	case c.Shortcut(ui.Cmd, ui.KeyZ):
		e.hist = shot.Undo(e.hist)
	case c.Shortcut(ui.Cmd|ui.Shift, ui.KeyZ):
		e.hist = shot.Redo(e.hist)
	case !e.sectionMenu && c.Shortcut(ui.Cmd, ui.KeyEnter) && !e.justTyped():
		a.longFinish(le, shotSend, "")
	case !e.sectionMenu && c.Shortcut(0, ui.KeyEnter):
		a.longFinish(le, shotSave, "")
	}
}

// cropHit：裁剪时指针落点——手柄（8pt 内）返回该手柄，框内返回 ""（整体平移），框外 ok=false。
func (le *longEditor) cropHit(x, y float64) (shot.Handle, bool) {
	cr := le.cropRect()
	for _, h := range shot.Handles {
		p := shot.HandlePoint(cr, h)
		if math.Abs(p.X-x)*le.z <= 8 && math.Abs(p.Y-y)*le.z <= 8 {
			return h, true
		}
	}
	return "", le.crop != nil && shot.Inside(cr, x, y)
}

func (le *longEditor) cropRect() shot.Rect {
	if le.crop != nil {
		return *le.crop
	}
	return shot.Rect{W: le.d.W, H: le.d.H}
}

func (a *app) longInput(le *longEditor, ev ui.InputEvent) bool {
	if le.panInput(ev) {
		return true
	}
	if ev.Kind == ui.InputKeyDown { // 画布拿着焦点（Focusable，按下即得）：拖动中的 Esc 在这里同步处理，早于随后的松手
		if ev.Key == ui.KeyEscape && le.dragging() {
			le.cancelDrag()
			return true
		}
		return false
	}
	d, e, z := le.d, &le.d.ed, le.z
	// 指针局部坐标按上一帧布局（滚动量 laidY）算；滚轮 / 触控板在那之后已滚的一并补上——下一帧布局前移动 / 松手也落在实时位置
	x, y := float64(ev.X+le.scroll.X-le.laidX)/z, float64(ev.Y+le.scroll.Y-le.laidY)/z
	shift := ev.Mods&ui.Shift != 0
	if ev.Kind == ui.InputPointerDown || ev.Kind == ui.InputPointerMove {
		le.ptrX, le.ptrY, le.ptrShift = x, y, shift
		le.ptrScrollX, le.ptrScrollY = le.scroll.X, le.scroll.Y
	}
	switch ev.Kind {
	case ui.InputPointerDown:
		if ev.Button != 0 {
			return false
		}
		if le.cropping {
			if h, ok := le.cropHit(x, y); ok {
				le.cropDrag = &longCropDrag{h, x, y, le.cropRect(), le.crop}
			}
			return true
		}
		wasEditing := e.editing != nil
		if e.editing != nil || e.note != nil {
			e.commitEditing()
		}
		if e.editDown(x, y) || e.tool == "" {
			return true
		}
		ink, lv := a.shotStyle(e.tool)
		switch e.tool {
		case shot.Text:
			if !wasEditing {
				e.editing = &shot.TextDraft{X: x, Y: y - shot.FontSize[lv]/2, Color: ink, Size: lv}
			}
		case shot.Number:
			e.hist = shot.PushShape(e.hist, &shot.Shape{Kind: shot.Number, X: x, Y: y, N: shot.NextNumber(e.hist.Shapes), Color: ink, Size: lv})
		case shot.Pen:
			e.draft = &shot.Shape{Kind: shot.Pen, Points: []shot.Point{{X: x, Y: y}}, Color: ink, Size: lv}
		default:
			e.draft = &shot.Shape{Kind: e.tool, X1: x, Y1: y, X2: x, Y2: y, Color: ink, Size: lv}
		}
		return true
	case ui.InputPointerMove:
		if le.dragTo(x, y, shift) {
			return true
		}
		le.hover = 0
		if le.cropping {
			if h, ok := le.cropHit(x, y); ok {
				le.hover = ui.CursorMove
				if h != "" {
					le.hover = handleCursor(h)
				}
			}
		} else if cur, ok := e.editCursor(x, y); ok {
			le.hover = cur
		} else if e.lineAt(x, y) >= 0 {
			le.hover = ui.CursorPointer
		}
		return true
	case ui.InputPointerUp:
		if ev.Button != 0 {
			return false
		}
		if le.cropDrag != nil && (x != le.ptrX || y != le.ptrY) {
			le.cropDragTo(x, y) // 松手处与上次拖到的位置不同（之后又滚过）才补一次；原地单击不动框，免得被贴边吸附拉偏
		}
		le.cropDrag, le.cropGuides = nil, shot.SnapGuides{}
		if a.clickLine(d, x, y) || e.editUp(d, x, y) {
			return true
		}
		if s := e.draft; s != nil {
			done := le.draftTo(s, x, y, shift)
			if done.Kind == shot.Callout && shot.IsMeaningful(&done) {
				e.note = &shot.NoteDraft{Shape: &done}
			} else {
				e.hist = shot.PushShape(e.hist, &done)
			}
			e.draft = nil
		} else if ev.Clicks == 2 {
			e.beginTextEdit(x, y) // 双击已有文字改内容、双击批注改说明
		}
		return true
	}
	return false
}

// dragTo：拖动中指针到了图片 pt (x, y)——裁剪框 / 已有图形 / 新画的图形跟过去；没在拖返回 false。
func (le *longEditor) dragTo(x, y float64, shift bool) bool {
	e := &le.d.ed
	if le.cropDrag != nil {
		le.cropDragTo(x, y)
		return true
	}
	if e.editMove(le.d, x, y) {
		return true
	}
	if s := e.draft; s != nil {
		n := le.draftTo(s, x, y, shift)
		e.draft = &n
		return true
	}
	return false
}

// draftTo：新画的图形拖到 (x, y)，终点留在图里——拖出窗口、自动滚到头时不画到图外。指针先夹进图里；
// ⇧ 直线吸附 45° 后可能又出界，沿吸附方向截短到图边（角度不变）。
func (le *longEditor) draftTo(s *shot.Shape, x, y float64, shift bool) shot.Shape {
	W, H := le.d.W, le.d.H
	x, y = min(max(x, 0), W), min(max(y, 0), H)
	n := *s
	if s.Kind == shot.Pen {
		n.Points = append(slices.Clip(s.Points), shot.Point{X: x, Y: y})
		return n
	}
	n.X2, n.Y2 = shot.DragEnd(s.Kind, s.X1, s.Y1, x, y, shift)
	t := 1.0
	for _, a := range [][3]float64{{s.X1, n.X2, W}, {s.Y1, n.Y2, H}} {
		from, to, lim := a[0], a[1], a[2]
		if to > lim {
			t = min(t, (lim-from)/(to-from))
		} else if to < 0 {
			t = min(t, from/(from-to))
		}
	}
	if t < 1 {
		t = max(t, 0)
		n.X2, n.Y2 = s.X1+(n.X2-s.X1)*t, s.Y1+(n.Y2-s.Y1)*t
	}
	return n
}

func (le *longEditor) dragging() bool {
	return le.cropDrag != nil || le.d.ed.edrag != nil || le.d.ed.draft != nil
}

// cancelDrag：放弃进行中的拖动（Esc / 换工具）——新画的图形丢掉，已有图形与裁剪框回到按下前；不再贴边滚动，松手也不提交。
func (le *longEditor) cancelDrag() {
	e := &le.d.ed
	if g := le.cropDrag; g != nil {
		le.crop = g.was
	}
	le.cropDrag, le.cropGuides = nil, shot.SnapGuides{}
	e.draft, e.edrag, e.preview = nil, nil, nil
}

// followScroll：拖动（新画图形 / 改已有图形 / 拖裁剪框）时指针靠近滚动区上下缘自动滚（sortAutoScroll：48pt 内越靠边越快，
// 按全局指针算，拖出窗口也接着滚），再把滚动带来的位移补给拖动终点——自动滚、滚轮 / 触控板滚，指针不动也跟上新露出的内容。
// 画直线时指针不动按下 / 松开 ⇧ 也按当前修饰键重算预览，与松手提交一致。在 TrackScroll 之后、建内容之前调用：本帧布局即用改过的滚动量。
func (le *longEditor) followScroll(c *ui.Context, sc ui.Element) {
	if le.dragging() {
		sortAutoScroll(c, sc, &le.scroll)
		dx, dy, shift := le.scroll.X-le.ptrScrollX, le.scroll.Y-le.ptrScrollY, c.Modifiers()&ui.Shift != 0
		// ⇧ 只约束新画的直线（shot.DragEnd）：指针不动时切 ⇧ 只重算直线预览，裁剪框 / 已有图形不动（重算会触发贴边吸附把框拉偏）
		reshape := shift != le.ptrShift && le.d.ed.draft != nil && le.d.ed.draft.Kind == shot.Line
		le.ptrShift = shift
		if dx != 0 || dy != 0 || reshape {
			le.ptrX += float64(dx) / le.z
			le.ptrY += float64(dy) / le.z
			le.ptrScrollX, le.ptrScrollY = le.scroll.X, le.scroll.Y
			le.dragTo(le.ptrX, le.ptrY, shift)
		}
	}
	le.laidX, le.laidY = le.scroll.X, le.scroll.Y
}

func (a *app) longEditorView(c *ui.Context, le *longEditor) {
	d, e := le.d, &le.d.ed
	shot.TextWidth = func(line string, fs float64) float64 {
		w, _ := c.MeasureText(0, ui.Span{Text: line, Font: shotFont, Size: f32(fs), Weight: 600})
		return float64(w)
	}
	k := tok(c)
	pal := shotColors(c)
	bg, muted := gray(1, 1), gray(0.97, 0.4)
	if k.dark {
		bg, muted = gray(0.145, 1), gray(0.269, 0.4)
	}
	c.Root().Background(bg)
	a.longKeys(c, le)
	if le.closed {
		return
	}
	a.findLines(d, shot.Rect{W: d.W, H: d.H}, le.win)
	fr := a.shotFrame()
	W, H := c.Size()
	pageW := float64(W) - 32
	if e.ocr != nil {
		pageW -= longOCRPanelW
	}
	le.viewW = pageW + 2*longPad
	if le.z = le.zoom; le.z == 0 {
		le.z = math.Min(1, pageW/d.W)
	}
	narrow := float64(W) < longEditFullW
	styleKind, styleInk, styleLv := a.shotStyleTarget(e)
	showStyle := styleKind != "" && styleKind != shot.Spotlight
	cr := le.cropRect()
	out := shot.ToPixelRect(cr, d.sx, d.sy, float64(d.pxW), float64(d.pxH))
	ui.Column(c).Fill().Children(func() {
		top := ui.Column(c).Padding(6, 8).Gap(4).BorderWidth(0, 0, 1, 0).BorderColor(pal.border)
		e.tipBar = top.Bounds()
		top.Children(func() {
			ui.Row(c).Gap(4).AlignItems(ui.Center).Children(func() {
				for i, t := range shotTools {
					if a.shotButton(c, d, pal, string(t.tool), t.icon, shotToolTip(i), e.tool == t.tool, false, nil).Clicked() {
						le.cancelDrag()
						le.cropping = false
						e.pickTool(t.tool)
					}
				}
				if a.shotButton(c, d, pal, "crop", "crop", tr("裁剪"), le.cropping, false, nil).Clicked() {
					e.commitEditing()
					le.cancelDrag()
					e.tool = ""
					le.cropping = !le.cropping
				}
				// 图片打码并进这里（用户 2026-12-01：详情窗的「图片打码」整合进编辑图片）：识别敏感文字、命中处直接盖马赛克；
				// 手动打码用马赛克工具
				scanIcon := "shield"
				if e.scanning {
					scanIcon = "loader-circle"
				}
				if !narrow && a.shotButton(c, d, pal, "redact-scan", scanIcon, tr("识别敏感文字并打码"), false, e.scanning, nil).Clicked() && !e.scanning {
					a.longRedactScan(le)
				}
				if !narrow && a.shotButton(c, d, pal, "ocr", "scan-text", tr("识别文字"), e.ocr != nil, false, nil).Clicked() {
					a.longToggleOCR(le)
				}
				shotSep(c, pal)
				if a.shotButton(c, d, pal, "undo", "undo-2", tr("撤销 ⌘Z"), false, len(e.hist.Undo) == 0, nil).Clicked() && len(e.hist.Undo) > 0 {
					e.hist = shot.Undo(e.hist)
				}
				if a.shotButton(c, d, pal, "redo", "redo-2", tr("重做 ⇧⌘Z"), false, len(e.hist.Redo) == 0, nil).Clicked() && len(e.hist.Redo) > 0 {
					e.hist = shot.Redo(e.hist)
				}
				if !narrow {
					shotSep(c, pal)
					a.shotFrameToggle(c, d, pal, fr)
				}
				ui.Spacer(c)
				if e.verifying {
					text(c, trAs("正在复查打码", "Checking redaction"), 11, 16, 500, pal.muted).SingleLine().Shrink(0)
				}
				if !e.verifying { // 让位给上面那句，✓ 才不会被挤出窗口
					text(c, fmt.Sprintf("%d × %d", int(out.W), int(out.H)), 11, 16, 400, pal.muted).Font(fontMono).FontFeatures("tnum").SingleLine().Shrink(0)
				}
				a.longZoomButton(c, le, pal)
				if narrow {
					a.longMoreButton(c, le, pal)
				} else {
					if a.shotButton(c, d, pal, "saveas", "download", tr("另存为…"), false, false, nil).Clicked() {
						a.longFinish(le, shotSaveAs, "")
						return
					}
					if a.shotButton(c, d, pal, "section", "folder-input", tr("存入分组…"), e.sectionMenu, false, nil).Clicked() {
						e.commitEditing()
						e.sectionMenu = true
					}
					if a.longSendButton(c, le, pal) {
						return
					}
				}
				cancelTip := tr("取消 Esc")
				word, doneTip := tr("完成"), tr("复制并存入「剪贴」 ⏎ · 长按选分组")
				doneLabel := word
				if le.origin.pin != nil {
					word, doneTip = trAs("更新", "Update"), tr("更新钉图 ⏎ · 长按选分组")
				} else if le.origin.note != nil {
					word, doneTip = trAs("替换", "Replace"), tr("替换原图 ⏎ · 长按选分组")
				} else if le.origin.draft != "" {
					word, doneTip = trAs("替换", "Replace"), tr("替换草稿图 ⏎")
				}
				if word != doneLabel {
					doneLabel = shotTipLabel(doneTip)
				}
				if a.shotButton(c, d, pal, "cancel", "x", cancelTip, false, false, nil).Clicked() {
					a.longCancel(le)
					return
				}
				a.shotCheckButton(c, d, pal, word, doneLabel, doneTip, e.verifying, func() { a.longFinish(le, shotSave, "") })
			})
			if a.shotFrameOpen { // 滑块另起一行：窄窗里不再把右侧的尺寸与完成挤出去
				ui.Row(c).Gap(8).Height(30).Padding(0, 6).AlignItems(ui.Center).Children(func() { a.shotFrameSliders(c, d, pal, fr) })
			}
			if le.cropping {
				a.longCropRow(c, le, pal)
			}
			if showStyle {
				a.shotStyleRow(c, d, pal, styleKind, styleInk, styleLv)
			}
		})
		if le.closed {
			return
		}
		ui.Row(c).Grow(1).Basis(0).AlignItems(ui.Stretch).Children(func() {
			sc := ui.ScrollBoth(c).Grow(1).Basis(0).Background(muted).TrackScroll(&le.scroll).HandleInput(le.zoomInput)
			le.viewH = float64(sc.Bounds().H)
			le.followScroll(c, sc)
			sc.Children(func() {
				ui.Row(c).Padding(longPad).MinWidth(f32(le.viewW)).Justify(ui.Center).Children(func() { a.longPage(c, le, pal, fr) })
			})
			if e.ocr != nil {
				a.longOCRPanel(c, le, pal)
			}
		})
	})
	if le.closed {
		return
	}
	if e.sectionMenu {
		a.shotSectionMenu(c, d, pal, float64(W), float64(H), func(m ui.Element) { m.Right(8).Top(44) },
			func(id string) { a.longFinish(le, shotSection, id) })
	}
	if e.verifying { // 复查期间盖一层，点什么都不改（Esc 仍可关窗）
		ui.Box(c).Absolute().Top(0).Left(0).Size(W, H).Cursor(ui.CursorDefault).HandleInput(func(ui.InputEvent) bool { return true })
		return
	}
	if !e.sectionMenu {
		a.shotHoverTip(c, d, float64(W), float64(H))
	} else {
		e.tip, e.tipHidden, e.tipSeen = "", "", false
	}
}

// longSendButton：发到当前目标；没有目标时点开列表选一个。返回 true = 已经出图关窗。
func (a *app) longSendButton(c *ui.Context, le *longEditor, pal shotPalette) bool {
	send := func() { a.longFinish(le, shotSend, "") }
	if _, _, ready := a.sendLinkLabel(); !ready {
		a.shotButton(c, le.d, pal, "send", "send", tr("选择发送目标"), false, false, nil).Menu(func(m *ui.Menu) { a.sendTargetMenu(m, false, send) })
		return false
	}
	if a.shotButton(c, le.d, pal, "send", "send", a.shotSendTip(), false, false, nil).Clicked() {
		send()
	}
	return le.closed
}

func (a *app) longRedactScan(le *longEditor) {
	le.d.ed.commitEditing()
	a.redactScan(le.d, shot.Rect{W: le.d.W, H: le.d.H}, le.win)
}

// longMoreButton：窄窗时收起的次要操作。其中一项开着（识别结果 / 圆角滑块 / 分组列表）时「⋯」显示按下态。
func (a *app) longMoreButton(c *ui.Context, le *longEditor, pal shotPalette) {
	d, e := le.d, &le.d.ed
	on := e.ocr != nil || a.shotFrameOpen || e.sectionMenu
	a.shotButton(c, d, pal, "more", "ellipsis", tr("更多操作"), on, false, nil).Menu(func(m *ui.Menu) {
		if m.Item(tr("识别文字")).Checked(e.ocr != nil).Chosen() {
			a.longToggleOCR(le)
		}
		if m.Item(tr("识别敏感文字并打码")).Disabled(e.scanning).Chosen() && !e.scanning {
			a.longRedactScan(le)
		}
		if m.Item(tr("圆角与阴影")).Checked(a.shotFrameOpen).Chosen() {
			a.shotFrameOpen = !a.shotFrameOpen
		}
		m.Separator()
		if m.Item(tr("另存为…")).Chosen() {
			a.longFinish(le, shotSaveAs, "")
		}
		if m.Item(tr("存入分组…")).Chosen() {
			e.commitEditing()
			e.sectionMenu = true
		}
		send := func() { a.longFinish(le, shotSend, "") }
		if _, _, ready := a.sendLinkLabel(); !ready {
			m.Submenu(tr("发送到…"), func(sm *ui.Menu) { a.sendTargetMenu(sm, false, send) })
		} else if m.Item(fmt.Sprintf(tr("发到 %s"), a.target.Name)).Chosen() {
			send()
		}
	})
}

func (a *app) longPage(c *ui.Context, le *longEditor, pal shotPalette, fr shotFrame) {
	d, e, z := le.d, &le.d.ed, le.z
	radius := f32(shot.ClampRadius(fr.Radius, d.W, d.H) * z)
	shapes := shot.WithNoteDraft(e.editShapes(), e.note)
	if e.editing != nil && e.editing.Orig != nil {
		shapes = replaceShape(shapes, e.editing.Orig, nil)
	}
	all := shapes
	if e.draft != nil {
		all = append(slices.Clip(shapes), e.draft)
	}
	cursor := le.hover
	if cursor == 0 {
		switch {
		case e.tool == shot.Text:
			cursor = ui.CursorText
		case e.tool != "":
			cursor = ui.CursorCrosshair
		default:
			cursor = ui.CursorDefault
		}
	}
	if le.pan {
		cursor = ui.CursorGrab
		if le.panFrom != nil {
			cursor = ui.CursorGrabbing
		}
	}
	page := ui.Box(c).Size(f32(d.W*z), f32(d.H*z)).Shrink(0).Radius(radius).Cursor(cursor).Focusable().FocusRing(false).AutoFocus(ui.FocusOptions{PreventScroll: true}).
		HandleInput(func(ev ui.InputEvent) bool { return a.longInput(le, ev) })
	if le.pan && !page.Focused() { // 按着空格时焦点走了，收不到松开
		le.pan = false
	}
	if fr.Shadow > 0 {
		blur, offY := shot.ShadowGeometry(fr.Shadow * z)
		page.Shadow(0, f32(offY), f32(blur), 0, ui.RGBA(0, 0, 0, f32(fr.ShadowAlpha/100))) // token-exception: 用户自己调的外框阴影，和出图一致
	} else {
		shade(page, lightTokens, shadeRest)
	}
	full := shot.Rect{W: d.W, H: d.H}
	page.Draw(func(p *ui.Painter, r ui.Rect) {
		at := ui.Scaling(f32(z), f32(z)).Then(ui.Translation(r.X, r.Y))
		p.Clip(r, radius, func() {
			p.ImageRegion(d.bm, ui.Rect{}, r, ui.ImageOptions{})
			if len(all) > 0 {
				p.Transform(at, 0, 0, func() {
					drawShapes(p, d, all, full, false)
					for _, s := range e.redactBad { // 打码复检未通过：标红（图形已改动 / 删掉的不再标）
						if slices.Contains(all, s) {
							p.Stroke(uiRect(shot.Box(s)), ui.RGB(255, 59, 48), 0, f32(2/z))
						}
					}
				})
			}
		})
		p.Transform(ui.Translation(r.X, r.Y), 0, 0, func() {
			e.paintLines(p, le.ptrX, le.ptrY, z, pal.primary)
			if pk := e.pickedShape(); pk != nil {
				if e.preview != nil {
					pk = e.preview
				}
				paintEditFrame(p, pk, pal.primary, z)
			}
			if le.crop != nil {
				cr := le.crop
				// 压暗是一圈宽到盖住整页的描边（单个矩形 op）：不用「整页挖洞」的路径（大窗口里会整条不画，见 dimOutside），
				// 也不用矩形拼——这里随滚动平移，落在半个像素上时拼接处会多出一条浅线。
				far := f32(math.Ceil(float64(r.W + r.H))) // 取整：描边宽度按设备像素取整，框内沿才与裁剪框的描边对齐
				p.Clip(ui.Rect{W: r.W, H: r.H}, 0, func() {
					p.Stroke(ui.Rect{X: f32(cr.X*z) - far, Y: f32(cr.Y*z) - far, W: f32(cr.W*z) + 2*far, H: f32(cr.H*z) + 2*far}, ui.RGBA(0, 0, 0, 0.45), 0, far)
				})
				p.Stroke(ui.Rect{X: f32(cr.X*z) - 1, Y: f32(cr.Y*z) - 1, W: f32(cr.W*z) + 2, H: f32(cr.H*z) + 2}, pal.primary, 0, 1)
				le.paintCropGuides(p, r, pal.primary.Alpha(0.8))
			}
			if le.cropping {
				for _, h := range shot.Handles {
					pt := shot.HandlePoint(le.cropRect(), h)
					hr := ui.Rect{X: f32(pt.X*z) - 6, Y: f32(pt.Y*z) - 6, W: 12, H: 12}
					p.Fill(hr, colWhite, 6)
					p.Stroke(hr, pal.primary, 6, 1)
				}
			}
		})
	})
	page.Children(func() {
		a.shotCallouts(c, d, shapes, z, le.cropRect())
		a.shotNoteCard(c, d, shapes, z, le.cropRect())
		if e.editing != nil {
			a.shotTextEditor(c, d, z, pal.fg.Alpha(0.5))
		}
		a.longOCRLines(c, le)
	})
}

// ---- 钉图：编辑标注 / 还原原图 ----

// pinEdit：钉图交给长图标注窗编辑，✓ 写回。
func (a *app) pinEdit(p *pinWin) *longEditor {
	b := p.win.Bounds()
	d := mygo.Screen.DisplayNearestPoint(mygo.Point{X: b.X + b.Width/2, Y: b.Y + b.Height/2})
	disp := shot.Rect{X: float64(d.Bounds.X), Y: float64(d.Bounds.Y), W: float64(d.Bounds.Width), H: float64(d.Bounds.Height)}
	return p.edited(a.openLongEditor(p.img, float64(p.img.Rect.Dx())/p.w, disp, longOrigin{pin: p}))
}

// pinReplace：标注后的图换进钉图（保留原图供「还原原图」），按原像素密度换算窗口大小。
func (a *app) pinReplace(p *pinWin, img *image.RGBA, caption string) {
	if p.closing {
		return
	}
	if p.original == nil {
		p.original, p.origCaption = p.img, p.caption
	}
	p.caption = withCallouts(p.caption, caption)
	a.pinSetImage(p, img)
}

func (a *app) pinRestore(p *pinWin) {
	if p.original == nil {
		return
	}
	a.pinSetImage(p, p.original)
	p.original, p.caption = nil, p.origCaption
}

func (a *app) pinSetImage(p *pinWin, img *image.RGBA) {
	density := float64(p.img.Rect.Dx()) / p.w
	p.img, p.bm = img, ui.NewBitmap(img)
	p.w, p.h = float64(img.Rect.Dx())/density, float64(img.Rect.Dy())/density
	p.factor = 1
	if p.win != nil {
		p.win.SetSize(max(1, int(math.Round(p.w))), max(1, int(math.Round(p.h))))
		p.win.Invalidate()
	}
}

// openDraftImage：输入区暂存图「查看或编辑」——交给标注窗，✓ 替换这张暂存图。
func (a *app) openDraftImage(file string) {
	raw, err := a.store.LoadImage(file)
	if err != nil {
		a.showHUD("warn", errText(err))
		return
	}
	src, _, err := image.Decode(bytes.NewReader(raw))
	if err != nil {
		a.showHUD("warn", tr("图片读取失败"))
		return
	}
	img := image.NewRGBA(image.Rect(0, 0, src.Bounds().Dx(), src.Bounds().Dy()))
	draw.Draw(img, img.Rect, src, src.Bounds().Min, draw.Src)
	d := mygo.Screen.DisplayNearestPoint(mygo.Screen.CursorScreenPoint())
	disp := shot.Rect{X: float64(d.Bounds.X), Y: float64(d.Bounds.Y), W: float64(d.Bounds.Width), H: float64(d.Bounds.Height)}
	a.openLongEditor(img, math.Max(d.ScaleFactor, 1), disp, longOrigin{draft: file})
}

// replaceDraftImage：标注后的新图入媒体库，换掉输入区里原来那张（还在暂存时），批注说明接到输入区末尾。
func (a *app) replaceDraftImage(old string, raw []byte, w, h int, caption string) {
	file, err := a.store.SaveImage(raw)
	if err != nil {
		a.showHUD("warn", errText(err))
		return
	}
	for i, im := range a.draftImgs {
		if im.file == old {
			imgs := slices.Clone(a.draftImgs)
			imgs[i] = pastedImage{file, w, h}
			a.draftImgs = imgs
			a.draft = withCallouts(a.draft, caption)
			return
		}
	}
}

// annotateFile：卡片里指定的那张图交给标注窗（多图 / 图文卡逐张编辑），✓ 原位替换。
// annotateFileFn 可替换（测试里不开窗）。
var annotateFileFn = (*app).annotateFile

func (a *app) annotateFile(n store.Note, file string) {
	raw, err := a.store.LoadImage(file)
	if err != nil {
		a.showHUD("warn", errText(err))
		return
	}
	src, _, err := image.Decode(bytes.NewReader(raw))
	if err != nil {
		a.showHUD("warn", tr("图片读取失败"))
		return
	}
	img := image.NewRGBA(image.Rect(0, 0, src.Bounds().Dx(), src.Bounds().Dy()))
	draw.Draw(img, img.Rect, src, src.Bounds().Min, draw.Src)
	d := mygo.Screen.DisplayNearestPoint(mygo.Screen.CursorScreenPoint())
	disp := shot.Rect{X: float64(d.Bounds.X), Y: float64(d.Bounds.Y), W: float64(d.Bounds.Width), H: float64(d.Bounds.Height)}
	a.openLongEditor(img, math.Max(d.ScaleFactor, 1), disp, longOrigin{note: &n, file: file, front: n.SourceApp, frontID: n.BundleID})
}

// replaceNoteImage：新图入媒体库、原位换掉卡片里的 old（任意卡型），批注说明接到正文末尾；气泡可撤销（图和正文一起回去）。
func (a *app) replaceNoteImage(n store.Note, old string, raw []byte, w, h int, done, caption string) {
	file, err := a.store.SaveImage(raw)
	if err != nil {
		a.showHUD("warn", errText(err))
		return
	}
	if old == "" {
		old = n.ImageFile
	}
	prev, err := a.store.ReplaceMediaFile(n.ID, old, file, w, h)
	if err != nil {
		if a.detail.id == n.ID && slices.ContainsFunc(a.detail.blocks, func(x store.ContentBlock) bool { return x.File == old }) {
			a.replaceDetailDraftImage(n.ID, old, file, w, h) // 编辑中刚粘贴、尚未保存的图：只换草稿
			a.showHUD("ok", done)
			return
		}
		a.showHUD("warn", errText(err))
		return
	}
	a.replaceDetailDraftImage(n.ID, old, file, w, h)
	if caption != "" {
		a.syncDraft()
		if a.detail.id == n.ID && (a.detail.edit || a.detail.imgNote) { // 正在编辑：接到草稿里，随这次编辑保存
			if bs := slices.Clone(a.detail.blocks); len(bs) > 0 {
				a.detail.blocks = append(bs, store.ContentBlock{Type: "text", Text: "\n" + caption})
			} else {
				a.detail.text = withCallouts(a.detail.text, caption)
			}
		} else {
			_ = a.store.Update(n.ID, withCallouts(prev.Text, caption))
		}
		done = tr("已替换图片，说明已加到正文")
	}
	a.showHUDUndo("ok", done, func() { a.store.RestoreContent(prev) })
}
