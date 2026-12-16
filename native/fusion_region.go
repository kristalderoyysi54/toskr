package main

import (
	"math"
	"slices"

	"github.com/egoist/mygo"
	"github.com/egoist/mygo/ui"
	"github.com/toskr/native/internal/macos"
	"github.com/toskr/native/internal/shot"
	"github.com/toskr/native/internal/store"
)

type fuseRegionPick struct {
	draft              *store.FusionRule
	run                *fuseRunState
	pausedID           string
	returnToTools      bool
	web, result, herdr bool
	awaitOtty          bool // 仅等待真实窗格点击，不用框选层拦截鼠标
	frame              macos.Rect
	box, start         shot.Rect
	down               shot.Point
	handle             shot.Handle
	candidates         []*macos.FusionPanel
	anchor             *macos.FusionPanel
	hover, cut         shot.Rect
	cutting            bool
	cuts               []shot.Rect // 相对主选框，移动和缩放时一起变化
}

var fuseSnapAreas = macos.FusionSnapAreas

// canMark：现在能不能在当前窗口上标区域。当前是 Toskr 自己的笔记窗时不能：规则按应用记，笔记不是被盯着的应用。
func (f *fusion) canMark() bool {
	return f.cur != nil && f.cur.own == nil && !f.cur.away && !f.parked && !f.shot && !f.moving() && f.want == nil &&
		f.overview == nil && !f.cover && f.resize == nil && f.railDrag == nil && f.markFrame().Width > 0
}

func (f *fusion) markBounds() macos.Rect {
	if f.split != nil {
		for i, s := range f.split.slots {
			if s == f.cur {
				return f.split.frames[i]
			}
		}
	} else if f.seenID == f.cur.ID {
		return f.seen
	}
	return macos.Rect{}
}

func (f *fusion) markFrame() mygo.Rectangle {
	b := f.markBounds()
	return mygo.Rectangle{X: int(math.Round(b.X)) - f.frame.X, Y: int(math.Round(b.Y)) - f.frame.Y, Width: int(b.W), Height: int(b.H)}
}

func (f *fusion) cancelScope() {
	if f.tools.picking == nil {
		return
	}
	f.tools.picking = nil
	f.previewRegion()
}

func (a *app) fuseAreaPrefix(rule store.FusionRule) string {
	if number := a.fuseAreaNumber(rule); number != "" {
		return number + "  ·  "
	}
	return ""
}

func (a *app) fuseAreaNumber(rule store.FusionRule) string {
	if rule.Area.W == 0 {
		return ""
	}
	n := 0
	for _, other := range a.store.Settings().FusionRules {
		if other.Bundle == rule.Bundle && other.Area.W > 0 {
			n++
			if other.ID == rule.ID {
				return itoa(n)
			}
		}
	}
	return ""
}

func (a *app) fuseScopeControls(c *ui.Context, k tokens, r store.FusionRule, run *fuseRunState) {
	f := a.fuse
	draft := f.tools.edit
	scoped := r.Area.W > 0
	if draft == nil && run == nil && !scoped {
		return
	}
	if draft != nil && directTerminal(r) {
		a.terminalScope(c, k, draft)
		return
	}
	if draft != nil && r.Kind == fuseArea {
		fuseEditorCard(c, k, draft, "watch-area", func() {
			ui.Row(c).FillWidth().AlignItems(ui.Center).Gap(5).Children(func() {
				fuseAreaHeading(c, k, "focus", trAs("监听范围", "Watch area"))
				if scoped && f.tools.sample == nil && fuseAreaLink(c, k, "inspect-region", "eye", trAs("查看内容", "Preview text")) {
					f.tools.startSample(f.cur)
					a.fuseToolsRepaint()
				}
				ocr := trAs("本地 OCR 设置", "Local OCR settings")
				b := tipOf(c, ui.Row(c).Key("local-ocr-settings").Height(24).Padding(0, 4).AlignItems(ui.Center).Gap(3).Radius(rr(6)).Role(ui.RoleButton).Label(ocr), ocr)
				col := hoverLink(b, k)
				b.Children(func() {
					licon(c, "settings-2", 13, col)
					text(c, "OCR", 11, 16, 500, col).SingleLine()
				})
				if b.Clicked() {
					a.setJump = "融合"
					a.openSettings()
				}
			})
			a.fuseScopeRow(c, k, r, nil)
			a.terminalLink(c, k)
			if scoped && f.tools.sample != nil {
				a.fuseSampleView(c, k, *draft)
			}
		})
		return
	}
	a.fuseScopeRow(c, k, r, run)
	if draft != nil && scoped {
		a.fuseSampleView(c, k, *draft)
		ui.Row(c).FillWidth().AlignItems(ui.Center).Children(func() {
			tipOf(c, text(c, trAs("请排除输入框，避免重复触发", "Exclude inputs to avoid repeats"), 11, 16, 400, k.muted).Grow(1).Basis(0).SingleLine(), trAs("读不到文字时使用本机 OCR，需屏幕录制权限。", "Local OCR requires Screen Recording access."))
			if linkButton(c, k, "local-ocr-settings", trAs("本地 OCR 设置", "Local OCR settings")) {
				a.setJump = "融合"
				a.openSettings()
			}
		})
	}
}

func fuseScopeThumb(c *ui.Context, k tokens, r store.FusionRule, editingArea bool) {
	// 位置示意图只画几何，不做窗口截图。
	thumb := ui.Box(c).Size(48, 30).Shrink(0).Background(k.track).Border(1, k.floatBorder).Radius(rr(4))
	if editingArea {
		thumb.Size(56, 36)
	}
	thumb.Draw(func(p *ui.Painter, b ui.Rect) {
		if editingArea {
			for i := range 3 {
				p.Fill(ui.Rect{X: b.X + 4 + float32(i)*4, Y: b.Y + 3, W: 2, H: 2}, k.muted.Alpha(.6), 1)
			}
			b = ui.Rect{X: b.X + 3, Y: b.Y + 8, W: b.W - 6, H: b.H - 11}
			p.Fill(b, k.card, 2)
		}
		draw := func(x store.FusionRect, col ui.Color) {
			rect := ui.Rect{X: b.X + float32(x.X)*b.W, Y: b.Y + float32(x.Y)*b.H, W: max(2, float32(x.W)*b.W), H: max(2, float32(x.H)*b.H)}
			p.Fill(rect, col.Alpha(.22), 1)
			p.Stroke(rect, col, 1, 1)
		}
		draw(r.Area, fuseBlue(k))
		for _, x := range r.Exclude {
			draw(x, k.amberText)
		}
	})
}

func (a *app) fuseScopeRow(c *ui.Context, k tokens, r store.FusionRule, run *fuseRunState) {
	f := a.fuse
	draft := f.tools.edit
	scoped := r.Area.W > 0
	ui.Row(c).FillWidth().AlignItems(ui.Center).Gap(6).Children(func() {
		label := trAs("可见正文", "Visible text")
		editingArea := draft != nil && r.Kind == fuseArea
		if scoped {
			fuseScopeThumb(c, k, r, editingArea)
			box := scopeBox(macos.Rect(r.Area), f.markFrame())
			label = areaSize(box)
			if !editingArea {
				if r.Follow {
					label = trAs("跟随面板", "Follow panel")
				}
				if len(r.Exclude) > 0 {
					label += " · " + trAs("排除 ", "Skip ") + itoa(len(r.Exclude))
				}
			}
		} else if r.Kind == fuseArea {
			label = trAs("选择监听区域", "Select an area")
		}
		if editingArea && scoped {
			info := ui.Column(c).Grow(1).Basis(0).Gap(1)
			tipOf(c, info, trAs("请排除输入框，避免重复触发。使用本机 OCR 需屏幕录制权限。", "Exclude inputs to avoid repeats. Local OCR requires Screen Recording access."))
			info.Children(func() {
				text(c, label, 12, 17, 550, k.fg).SingleLine()
				hint := trAs("请避开输入框", "Avoid input fields")
				if r.Follow {
					hint = trAs("跟随面板", "Follow panel")
				}
				if len(r.Exclude) > 0 {
					hint = fuseExclusionLabel(r)
				}
				tipOf(c, text(c, hint, 11, 16, 400, k.muted).SingleLine(), hint)
			})
		} else {
			text(c, label, 11, 16, 500, k.muted).Grow(1).Basis(0).SingleLine()
		}
		if draft != nil && scoped && r.Kind != fuseArea && linkButton(c, k, "reset-area", trAs("清除范围", "Clear")) {
			f.tools.stopSample()
			draft.Area, draft.Exclude, draft.Follow, f.tools.anchor = store.FusionRect{}, nil, false, nil
			a.fuseToolsRepaint()
		}
		if draft != nil || run != nil {
			label := trAs("框选范围", "Select area")
			if scoped {
				label = trAs("调整范围", "Adjust area")
				if run != nil && run.panelLost {
					label = trAs("重新吸附", "Reselect")
				}
			}
			if button(c, stok(c), label) {
				a.fuseStartPick(r, run)
			}
		}
	})
}

func fuseExclusionLabel(r store.FusionRule) string {
	label := trAs("排除 ", "Skip ") + itoa(len(r.Exclude)) + trAs(" 处", "")
	if r.Follow {
		label = trAs("跟随 · ", "Follow · ") + label
	}
	return label
}

func areaSize(b shot.Rect) string {
	return itoa(int(math.Round(b.W))) + " × " + itoa(int(math.Round(b.H)))
}

func (a *app) fuseStartPick(rule store.FusionRule, run *fuseRunState) {
	a.fuseBeginPick(rule, run, "")
}
func (a *app) fuseBeginPick(rule store.FusionRule, run *fuseRunState, purpose string) {
	f := a.fuse
	source, draft := f.cur, f.tools.edit
	if !f.canMark() {
		a.showHUD("info", trAs("请等窗口停稳后再框选", "Wait for the window to settle"))
		return
	}
	fuseAsync(func() {
		a.onMain(func() {
			if a.fuse != f || f.cur != source || f.tools.edit != draft || !f.canMark() || slices.Contains(a.store.Settings().ExcludedApps, source.Bundle) {
				return
			}
			f.closePreview()
			f.tools.revision.Add(1)
			frame := f.markFrame()
			q := &fuseRegionPick{draft: draft, run: run, returnToTools: f.open && f.tools.visible, frame: f.markBounds(), box: scopeBox(macos.Rect(rule.Area), frame)}
			q.anchor = f.tools.anchor
			if run != nil {
				q.anchor = run.anchor
			} else if draft == nil {
				p, ok := source.pausedRules[rule.ID]
				if !ok {
					return
				}
				q.pausedID, q.anchor = rule.ID, p.anchor
			}
			if q.box.W > 0 && q.box.H > 0 {
				for _, x := range rule.Exclude {
					q.cuts = append(q.cuts, relativeBox(scopeBox(macos.Rect(x), frame), q.box))
				}
			}
			if rule.Follow && (q.anchor == nil || run != nil && run.panelLost || f.tools.sample != nil && f.tools.sample.run.panelLost) {
				q.box, q.anchor = shot.Rect{}, nil
			}
			if purpose == "herdr" {
				q.herdr, q.cuts, q.box, q.anchor = true, nil, shot.Rect{}, nil
			}
			if purpose == "result" {
				q.result, q.cuts, q.anchor = true, nil, nil
				q.box = scopeBox(macos.Rect(rule.ResultArea), frame)
			}
			if purpose == "web" {
				q.web, q.cuts, q.box = true, nil, shot.Rect{}
			}
			f.tools.picking = q
			a.fuseSetOpen(false)
			f.previewRegion()
			if f.win != nil {
				f.win.Focus()
			}
			if q.web || q.result || q.herdr {
				return
			}
			pid, id := source.PID, source.ID
			fuseAsync(func() {
				areas := fuseSnapAreas(pid, id, q.frame)
				a.onMain(func() {
					if a.fuse != f || f.tools.picking != q || f.cur != source || f.markBounds() != q.frame {
						return
					}
					q.candidates = areas
					a.fuseToolsRepaint()
				})
			})
		})
	})
}

func scopeBox(b macos.Rect, frame mygo.Rectangle) shot.Rect {
	w, h := float64(frame.Width), float64(frame.Height)
	return shot.Rect{X: b.X * w, Y: b.Y * h, W: b.W * w, H: b.H * h}
}

func relativeBox(b, outer shot.Rect) shot.Rect {
	return shot.Rect{X: (b.X - outer.X) / outer.W, Y: (b.Y - outer.Y) / outer.H, W: b.W / outer.W, H: b.H / outer.H}
}

func (q *fuseRegionPick) cutBox(r shot.Rect) shot.Rect {
	return insideBox(r, q.box)
}

func insideBox(r, outer shot.Rect) shot.Rect {
	return shot.Rect{X: outer.X + r.X*outer.W, Y: outer.Y + r.Y*outer.H, W: r.W * outer.W, H: r.H * outer.H}
}

func (q *fuseRegionPick) snap(x, y float64) (best shot.Rect, anchor *macos.FusionPanel) {
	frame := mygo.Rectangle{Width: int(q.frame.W), Height: int(q.frame.H)}
	for _, panel := range q.candidates {
		b := scopeBox(panel.Box, frame)
		if shot.Inside(b, x, y) && (best.W == 0 || b.W*b.H < best.W*best.H) {
			best, anchor = b, panel
		}
	}
	return
}

func (p *fuseRegionPick) input(ev ui.InputEvent, w, h float64) bool {
	x, y := float64(ev.X), float64(ev.Y)
	if p.web {
		if ev.Kind == ui.InputPointerDown && ev.Button == 0 && x >= 0 && y >= 0 && x < w && y < h {
			p.box = shot.Rect{X: x - 6, Y: y - 6, W: 12, H: 12}
			return true
		}
		return ev.Kind == ui.InputPointerUp
	}
	switch ev.Kind {
	case ui.InputPointerDown:
		if ev.Button != 0 {
			return false
		}
		p.down, p.start = shot.Point{X: x, Y: y}, p.box
		p.hover = shot.Rect{}
		if p.cutting {
			if !shot.Inside(p.box, x, y) {
				return false
			}
			p.handle = "cut"
			return true
		}
		p.handle = shot.HitHandle(p.box, x, y, 6)
		if p.box.W == 0 || p.handle == "" {
			p.handle = "new"
			if p.box.W > 0 && shot.Inside(p.box, x, y) {
				p.handle = "move"
			}
		}
	case ui.InputPointerMove, ui.InputPointerUp:
		if p.handle == "" {
			if ev.Kind != ui.InputPointerMove || p.cutting || p.box.W > 0 {
				return false
			}
			p.hover, _ = p.snap(x, y)
			return true
		}
		dx, dy := x-p.down.X, y-p.down.Y
		switch p.handle {
		case "cut":
			b := p.box
			r := shot.RectFromPoints(p.down.X-b.X, p.down.Y-b.Y, x-b.X, y-b.Y, b.W, b.H)
			r.X += b.X
			r.Y += b.Y
			p.cut = r
		case "new":
			p.box = shot.RectFromPoints(p.down.X, p.down.Y, x, y, w, h)
		case "move":
			p.box = shot.MoveRect(p.start, dx, dy, w, h)
		default:
			p.box = shot.ResizeRect(p.start, p.handle, dx, dy, w, h)
		}
		if ev.Kind == ui.InputPointerUp {
			if p.handle == "cut" {
				if !ev.Canceled && p.cut.W >= 4 && p.cut.H >= 4 && p.cut != p.box {
					p.cuts = append(p.cuts, relativeBox(p.cut, p.box))
				}
				p.cut = shot.Rect{}
			} else {
				var panel *macos.FusionPanel
				if p.handle == "new" && math.Hypot(dx, dy) <= 3 {
					p.box, panel = p.snap(p.down.X, p.down.Y)
				}
				if ev.Canceled || p.box.W < 36 || p.box.H < 18 {
					p.box = p.start
				} else if p.box != p.start || panel != nil {
					p.anchor = panel
				}
			}
			p.handle = ""
		}
	default:
		return false
	}
	return true
}

func (a *app) fuseApplyArea(q *fuseRegionPick, w, h float64) {
	f := a.fuse
	if f.markBounds() != q.frame || !f.canMark() || slices.Contains(a.store.Settings().ExcludedApps, f.cur.Bundle) {
		a.showHUD("warn", trAs("窗口已变化，请重新框选", "Window changed. Select again."))
		return
	}
	outer := shot.Rect{W: w, H: h}
	b := store.FusionRect(relativeBox(q.box, outer))
	var exclude []store.FusionRect
	for _, cut := range q.cuts {
		exclude = append(exclude, store.FusionRect(relativeBox(q.cutBox(cut), outer)))
	}
	if q.draft != nil && f.tools.edit == q.draft {
		if q.result {
			q.draft.ResultArea = b
			return
		}
		if directTerminal(*q.draft) {
			q.draft.Pane, q.draft.TerminalEvent, q.draft.QuietSeconds = "", "", 0
		}
		f.tools.binding = nil
		q.draft.Area, q.draft.Exclude, q.draft.Follow, f.tools.anchor = b, exclude, q.anchor != nil, q.anchor
		for i := range f.tools.plan {
			step := &f.tools.plan[i]
			if step.rule.Area.W == 0 && step.rule.ID == "" && !directTerminal(*step.rule) {
				step.rule.Area, step.rule.Exclude, step.rule.Follow, step.anchor = b, slices.Clone(exclude), q.anchor != nil, q.anchor
			}
		}
		f.tools.startSample(f.cur)
		return
	}
	if q.pausedID != "" {
		p, ok := f.cur.pausedRules[q.pausedID]
		if !ok {
			return
		}
		p.rule.Area, p.rule.Exclude, p.rule.Follow, p.anchor = b, exclude, q.anchor != nil, q.anchor
		if _, err := a.store.SaveFusionRule(p.rule, nil); err != nil {
			a.showHUD("warn", tr("规则保存失败"))
			return
		}
		f.cur.pausedRules[q.pausedID] = p
		return
	}
	if q.run == nil || f.tools.runs[q.run.rule.ID] != q.run {
		return
	}
	rule := q.run.rule
	rule.Area, rule.Exclude, rule.Follow = b, exclude, q.anchor != nil
	run, err := a.fuseMakeRun(rule, q.run.target, nil)
	if err != nil {
		a.showHUD("warn", tr(err.Error()))
		return
	}
	run.anchor = q.anchor
	if a.fuseSaveRun(run, nil) != nil {
		a.showHUD("warn", tr("规则保存失败"))
	}
}

func (a *app) fusePickView(c *ui.Context, k tokens, f *fusion, q *fuseRegionPick, b mygo.Rectangle) {
	w, h := float64(b.Width), float64(b.Height)
	ui.Box(c).Absolute().Left(float32(b.X)).Top(float32(b.Y)).Size(float32(w), float32(h)).Key("fusion-pick-area").
		Cursor(ui.CursorCrosshair).HandleInput(func(ev ui.InputEvent) bool {
		return f.tools.picking == q && q.input(ev, w, h)
	})
	use, back := false, c.Shortcut(0, ui.KeyEscape)
	top := b.Y + 8
	if q.box.W > 0 && q.box.Y < 75 && h > 130 {
		top = b.Y + b.Height - 46
	}
	ui.Row(c).Absolute().Right(float32(f.frame.Width-b.X-b.Width+8)).Top(float32(top)).Gap(5).Padding(5, 8).
		AlignItems(ui.Center).Background(k.card).Radius(rr(10)).Border(1, k.floatBorder).Children(func() {
		if q.web {
			if q.box.W == 0 {
				label := trAs("点选按钮、输入框或地址栏", "Pick a button, field or address bar")
				if q.draft != nil && fuseMouse(q.draft.Action) {
					label = trAs("点选位置，确认前不会点击", "Pick a location. No click during setup.")
				} else if q.draft != nil && fuseWrites(q.draft.Action) {
					label = trAs("点选要写入的空输入框", "Pick the empty field to fill")
				}
				text(c, label, 12, 17, 500, k.fg)
			} else {
				use = primaryButton(c, k, "use-web", trAs("使用此位置", "Use this point"))
			}
		} else if q.box.W == 0 {
			label := trAs("拖动框选输出区", "Drag over output")
			if q.herdr {
				label = trAs("只框选 hc:t… 标识", "Select only the hc:t… ID")
			}
			if q.result {
				label = trAs("拖动框选结果提示", "Select the result message")
			}
			if len(q.candidates) > 0 && w >= 350 {
				label = trAs("单击吸附面板，或拖动框选", "Click a panel or drag freely")
			}
			text(c, label, 12, 17, 500, k.fg)
		} else {
			if w >= 445 {
				label := areaSize(q.box)
				if q.anchor != nil {
					label = trAs("跟随面板", "Follow panel")
				}
				if q.cutting {
					label = trAs("在框内拖动", "Drag inside")
				}
				text(c, label, 11, 16, 500, k.muted)
			}
			apply := trAs("使用范围", "Use area")
			if q.herdr {
				apply = trAs("识别标识", "Read ID")
			}
			use = primaryButton(c, k, "apply-scope", apply)
			label := trAs("添加排除", "Exclude")
			if q.cutting {
				label = trAs("调整主框", "Resize")
			}
			if w >= 400 && !q.cutting && linkButton(c, k, "redraw-scope", trAs("重画", "Redraw")) {
				q.box, q.cuts, q.anchor = shot.Rect{}, nil, nil
			}
			if !q.herdr && !q.result && linkButton(c, k, "cut-scope", label) {
				q.cutting = !q.cutting
			}
			if len(q.cuts) > 0 && a.iconButton(c, k, "undo-2", 23, 14, trAs("撤销排除", "Undo exclusion")) {
				q.cuts = q.cuts[:len(q.cuts)-1]
			}
		}
		back = linkButton(c, k, "cancel-scope", trAs("取消框选", "Cancel")) || back
	})
	if back || use {
		fuseAsync(func() {
			a.onMain(func() {
				if a.fuse != f || f.tools.picking != q {
					return
				}
				if use && !back {
					if q.herdr {
						a.pickHerdrID(q, w, h)
					} else if q.web {
						a.fusePickWeb(q, w, h)
					} else {
						a.fuseApplyArea(q, w, h)
					}
				}
				f.cancelScope()
				f.yieldFrameKey()
				if q.returnToTools || q.draft != nil {
					a.fuseToolsOpen(false)
				}
			})
		})
	}
}
