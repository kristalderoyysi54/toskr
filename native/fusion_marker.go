package main

import (
	"math"
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/toskr/native/internal/macos"
	"github.com/toskr/native/internal/shot"
)

type fuseMarker struct {
	key, label, icon                 string
	ink                              ui.Color
	box, word                        shot.Rect
	exclude                          []shot.Rect
	paused, picking, preview, scoped bool
	breathing, highlight             bool
}

func fuseBlue(k tokens) ui.Color {
	if k.dark {
		return ui.RGB(111, 174, 255)
	}
	return ui.RGB(34, 111, 242)
}

// 每个显式范围保留自己的状态。仅无框的全窗规则共用一个状态位，优先显示需处理的规则。
func (a *app) fuseMarkers(k tokens, f *fusion) []fuseMarker {
	base := fuseMarker{ink: fuseBlue(k), icon: "focus"}
	if q := f.tools.picking; q != nil {
		m := base
		m.label, m.box, m.picking = trAs("选择区域", "Select area"), q.box, true
		if q.herdr {
			m.label = trAs("窗格标识", "Pane ID")
		}
		if q.result {
			m.label = trAs("结果区域", "Result area")
		}
		if q.web {
			m.label, m.preview = trAs("操作目标", "Target"), true
			return []fuseMarker{m}
		}
		if q.box.W == 0 && q.hover.W > 0 {
			m.box, m.preview, m.label = q.hover, true, trAs("单击吸附", "Click to select")
		}
		for _, x := range q.cuts {
			m.exclude = append(m.exclude, q.cutBox(x))
		}
		if q.cutting {
			m.label = trAs("监听范围", "Watch area")
			if q.cut.W > 0 {
				m.exclude = append(m.exclude, q.cut)
			}
		}
		return []fuseMarker{m}
	}
	b := f.markFrame()
	var marks []fuseMarker
	var previewID string
	if p := f.tools.sample; p != nil && !directTerminal(p.run.rule) && f.tools.visible && f.open {
		previewID = p.run.rule.ID
		m := base
		m.key, m.label, m.scoped = "preview", trAs("预览中", "Preview"), true
		if p.waiting {
			m.label, m.paused, m.ink = trAs("等待前台", "Waiting"), true, k.muted
		} else if p.run.issue != "" {
			m.label, m.paused, m.ink = trAs("读取中断", "Unavailable"), true, k.muted
		}
		m.box = scopeBox(macos.Rect(p.run.rule.Area), f.markFrame())
		for _, x := range p.run.rule.Exclude {
			m.exclude = append(m.exclude, scopeBox(macos.Rect(x), f.markFrame()))
		}
		marks = append(marks, m)
	}
	if len(f.tools.runs) == 0 && len(f.cur.pausedRules) == 0 {
		return marks
	}
	var main fuseMarker
	best := 0
	for _, rule := range a.store.Settings().FusionRules {
		live := f.tools.runs[rule.ID]
		if rule.ID == previewID {
			continue
		}
		p, paused := f.cur.pausedRules[rule.ID]
		content := p.content
		if paused {
			rule = p.rule
		}
		if live == nil && !paused {
			continue
		}
		m := base
		m.key = rule.ID
		if live != nil {
			if live.source != f.cur && (live.target != f.cur || live.pending == nil) {
				continue
			}
			if live.source == f.cur {
				content, rule = live.content, live.rule
				if live.pending != nil && live.primed {
					m.word = scopeBox(live.pending.word, b)
				}
			}
		}
		if canScope(rule.Kind) && (paused || live.source == f.cur) {
			if rule.Area.W > 0 {
				m.scoped = true
				content = macos.Rect(rule.Area)
				for _, x := range rule.Exclude {
					m.exclude = append(m.exclude, scopeBox(macos.Rect(x), b))
				}
			}
			m.box = scopeBox(content, b)
		}
		rank := 1
		switch {
		case live != nil && live.flow != nil && live.flow.stopped.Load() && live.pending == nil:
			m.label, m.ink, m.paused = trAs("已停止", "Stopped"), k.muted, true
		case live != nil && live.waitingResult():
			m.label, m.icon, m.ink = trAs("等待网页结果", "Awaiting result"), "clock", k.amberText
			if live.rule.ResultArea.W > 0 {
				m.box = scopeBox(macos.Rect(live.rule.ResultArea), b)
				m.exclude = nil
				m.word = shot.Rect{}
			}
		case live != nil && live.flow != nil && live.flow.busy && live.flow.steps[live.flow.index] == live:
			m.label = trAs("执行中", "Running")
		case live == nil || live.issue != "" && live.pending == nil:
			m.label, m.icon, m.ink, m.paused = trAs("暂停监听", "Paused"), "eye-off", k.muted, true
			if !p.left.IsZero() {
				m.label = trAs("已停止", "Stopped")
			}
			if live != nil {
				m.label = trAs("读取中断", "Unavailable")
				if live.panelLost {
					m.label = trAs("跟随暂停", "Follow paused")
				}
			}
		case live.pending != nil && (live.pending.noted || live.pending.duplicate):
			m.label, m.icon, m.ink = live.pending.outcome, "info", k.amberText
			rank = 4
		case live.pending != nil && f.tools.visible && f.tools.edit == nil && !f.tools.creating && f.open && live.target == f.cur && rule.Kind != fuseTerm && (rule.Kind != fuseArea || (rule.Action == fuseReply || rule.Action == fuseText) && !live.pending.failed):
			m.label, m.icon, m.ink = trAs("待确认", "Review"), "clock", k.amberText
			rank = 5
		case live.pending != nil && live.pending.failed:
			m.label, m.icon, m.ink = trAs("未执行", "Not run"), "circle-alert", k.amberText
			if live.rule.Confirm {
				m.label = trAs("已停止", "Stopped")
			}
			rank = 4
		case live.pending != nil:
			m.label, m.icon, m.ink = trAs("已匹配", "Matched"), "sparkles", ui.RGB(130, 72, 224)
			if live.pending.outcome != "" {
				m.label = live.pending.outcome
			} else if e := live.event; e != nil && e.done && !e.failed {
				switch e.action {
				case fuseMouseLeft, fuseMouseRight, fuseMouseDouble:
					m.label, m.icon = trAs("已发出点击", "Click sent"), "mouse-pointer-click"
				case fuseWrite, fuseReplaceWrite, fuseFillMatch, fuseFillLine, fuseFillClip:
					m.label = trAs("已写入", "Filled")
				case fuseHighlight:
					if m.word.W > 0 {
						m.label, m.icon, m.highlight = trAs("已高亮", "Highlighted"), "pen-line", true
					}
				case fuseWebClick, fuseWebEnter, fuseWebSend:
					m.label = trAs("已执行", "Done")
					if live.rule.Confirm {
						m.label = trAs("结果已确认", "Confirmed")
					}
				}
			}
			if k.dark {
				m.ink = ui.RGB(193, 158, 255)
			}
			rank = 4
		case !live.primed:
			m.label = trAs("正在连接", "Connecting")
			rank = 2
		case rule.Kind == fuseMemory:
			m.label = trAs("监听选文", "Watching selections")
			rank = 2
		case rule.Kind != fuseTerm && !directTerminal(rule) && content.W == 0:
			m.label = trAs("等待可读正文", "Waiting for text")
		default:
			m.label = trAs("正在监听", "Listening")
			m.breathing = m.scoped
			rank = 3
		}
		if rule.Kind == fuseTerm {
			m.label += "  ·  " + herdrShort(rule.Pane)
		} else if directTerminal(rule) {
			m.label += "  ·  " + paneName(rule)
		}
		if m.scoped {
			m.label = a.fuseAreaPrefix(rule) + m.label
			marks = append(marks, m)
		} else if rank > best {
			main, best = m, rank
		}
	}
	if best > 0 {
		marks = append(marks, main)
	}
	return marks
}

func (m fuseMarker) draw(p *ui.Painter, r ui.Rect) {
	if m.paused || m.picking {
		p.StrokeDashed(r, m.ink, 6, 1)
		if m.picking {
			p.Fill(r, m.ink.Alpha(.05), 5)
			if m.preview {
				return
			}
			for _, h := range shot.Handles {
				pt := shot.HandlePoint(m.box, h)
				handle := ui.Rect{X: r.X + float32(pt.X-m.box.X) - 3, Y: r.Y + float32(pt.Y-m.box.Y) - 3, W: 6, H: 6}
				p.Fill(handle, ui.RGB(255, 255, 255), 1)
				p.Stroke(handle, m.ink, 1, 1)
			}
		}
		return
	}
	if m.breathing {
		m.drawBreathing(p, r)
		return
	}
	side := min(float32(14), r.W/3, r.H/3)
	for _, x := range []float32{r.X, r.X + r.W - side} {
		for _, y := range []float32{r.Y, r.Y + r.H - side} {
			p.Clip(ui.Rect{X: x, Y: y, W: side, H: side}, 0, func() { p.Stroke(r, m.ink, 7, 2) })
		}
	}
}

// 同屏选区共用三秒呼吸周期。仅重绘可见标记，不重建视图或触发采样。
func (m fuseMarker) drawBreathing(p *ui.Painter, r ui.Rect) {
	p.After(50 * time.Millisecond)
	t := .5 - .5*float32(math.Cos(float64(p.Now().UnixMilli()%3000)*2*math.Pi/3000))
	// 横竖两臂分别限长，单行小框也留出空隙。
	scale := .5 + .5*t
	w, h := min(25, r.W*.4)*scale, min(25, r.H*.4)*scale
	radius := min(7, w, h)
	ink := m.ink.Alpha(.75 + .25*t)
	detail := m.ink.Alpha(.38 + .48*t)
	glow := ui.RadialGradient{Radius: min(9+6*t, r.W/3, r.H/3), Stops: []ui.GradientStop{
		{Color: m.ink.Alpha(.14 + .23*t)}, {At: 1, Color: m.ink.Alpha(0)},
	}}
	for _, dx := range []float32{0, 1} {
		for _, dy := range []float32{0, 1} {
			x, y := r.X+dx*r.W, r.Y+dy*r.H
			g := glow.Radius
			p.FillRadialGradient(ui.Rect{X: x - g, Y: y - g, W: 2 * g, H: 2 * g}, glow, 0)
			clip := ui.Rect{X: x - dx*w, Y: y - dy*h, W: w, H: h}
			p.Clip(clip, 0, func() {
				p.Stroke(r, m.ink.Alpha(.08+.10*t), radius, 4)
				p.Stroke(r, ink, radius, 2)
			})
			if r.W >= 88 {
				p.Fill(ui.Rect{X: x + (1-2*dx)*(w+4) - 1, Y: y - 2*dy, W: 2, H: 2}, detail, 1)
			}
			if r.H >= 64 {
				p.Fill(ui.Rect{X: x - 2*dx, Y: y + (1-2*dy)*(h+4) - 1, W: 2, H: 2}, detail, 1)
			}
		}
	}
	if r.W >= 88 {
		length := 6 + 12*t
		for _, y := range []float32{r.Y, r.Y + r.H - 2} {
			p.Fill(ui.Rect{X: r.X + (r.W-length)/2, Y: y, W: length, H: 2}, detail, 1)
		}
	}
}

func (a *app) fuseMarkView(c *ui.Context, k tokens, f *fusion) {
	f.tools.markerHits = f.tools.markerHits[:0]
	if !f.canMark() || a.fdrag.id != 0 {
		return
	}
	b := f.markFrame()
	if q := f.tools.checking; q != nil && q.awaitOtty && f.tools.visible {
		ink := fuseBlue(k)
		ui.Box(c).Absolute().Left(float32(b.X)).Top(float32(b.Y)).Size(float32(b.Width), float32(b.Height)).Border(2, ink).Radius(rr(8)).PassThrough()
		ui.Row(c).Absolute().Left(float32(b.X+12)).Top(float32(b.Y+10)).Padding(5, 9).Gap(5).AlignItems(ui.Center).Radius(rr(7)).Background(k.card).Border(1, ink.Alpha(.35)).PassThrough().Children(func() {
			licon(c, "mouse-pointer-click", 14, ink)
			text(c, trAs("点击要写入的 Otty 窗格", "Click the Otty pane to type in"), 12, 17, 550, ink)
		})
		return
	}
	var labels []shot.Rect
	marks := a.fuseMarkers(k, f)
	// 同一行可以同时触发多条规则，只绘制一次底色，高亮动作优先。
	words := make(map[shot.Rect]string)
	for _, m := range marks {
		if m.word.W > 0 && (m.highlight || words[m.word] == "") {
			words[m.word] = m.key
		}
	}
	for _, m := range marks {
		x, y := 10.0, 9.0
		place := func(r shot.Rect) ui.Element {
			return ui.Box(c).Absolute().Left(float32(b.X)+float32(r.X)).Top(float32(b.Y)+float32(r.Y)).Size(float32(r.W), float32(r.H)).PassThrough()
		}
		if word, ok := shot.ClipToScreen(m.word, float64(b.Width), float64(b.Height)); ok && words[m.word] == m.key {
			band := place(word).Radius(rr(3)).Key("fusion-word-" + m.key).Transition(fuseOpacityTr(c)) // 标记出现 / 消失时淡入淡出
			if m.highlight {
				band.Background(k.amberBar.Alpha(.32)).Draw(func(p *ui.Painter, r ui.Rect) {
					h := min(r.H, 2)
					p.Fill(ui.Rect{X: r.X, Y: r.Y + r.H - h, W: r.W, H: h}, k.amberBar, 1)
				})
			} else {
				band.Background(m.ink.Alpha(.20))
			}
		}
		if r := m.box; r.W > 0 && r.H > 0 {
			if !m.picking && !m.scoped {
				r.X -= 5
				r.Y -= 4
				r.W += 10
				r.H += 8
			}
			if clipped, ok := shot.ClipToScreen(r, float64(b.Width), float64(b.Height)); ok {
				x, y = clipped.X, max(3, clipped.Y-25)
				m.breathing = m.breathing && !reduceMotion(c)
				place(clipped).Key("fusion-watch-box-" + m.key).Transition(fuseOpacityTr(c)).Draw(m.draw)
			}
			for i, cut := range m.exclude {
				if clipped, ok := shot.ClipToScreen(cut, float64(b.Width), float64(b.Height)); ok {
					place(clipped).Key("fusion-exclude-" + m.key + itoa(i)).Draw(func(p *ui.Painter, r ui.Rect) {
						col := k.amberText
						if m.paused {
							col = k.muted
						}
						p.Fill(r, col.Alpha(.10), 3)
						p.StrokeDashed(r, col, 3, 1)
					})
					if m.picking && clipped.W >= 82 && clipped.H >= 26 {
						ui.Row(c).Absolute().Left(float32(b.X) + float32(clipped.X+clipped.W) - 76).Top(float32(b.Y) + float32(clipped.Y) + 4).Width(72).Height(18).Center().Background(k.card).Radius(rr(5)).PassThrough().Children(func() {
							text(c, trAs("已排除", "Excluded"), 11, 15, 550, k.amberText).SingleLine()
						})
					}
				}
			}
		}
		if m.picking && m.box.W == 0 {
			continue
		}
		x = max(2, min(x, float64(b.Width-160)))
		// 同高或重叠区域的标签错开，保留各自的编号与命中状态。
		box := shot.Rect{X: x, Y: y, W: 150, H: 24}
		for tries := 0; tries < len(labels); tries++ {
			taken := false
			for _, other := range labels {
				if shot.Intersects(box, other) {
					taken = true
					if other.X+other.W+box.W < float64(b.Width) {
						box.X = other.X + other.W
						continue
					}
					box.X = x
					box.Y = other.Y + other.H
					if box.Y+box.H > float64(b.Height) {
						box.Y = 3
					}
				}
			}
			if !taken {
				break
			}
		}
		labels = append(labels, box)
		if m.key != "" && m.key != "preview" {
			run := f.tools.runs[m.key]
			_, paused := f.cur.pausedRules[m.key]
			if paused || run != nil && run.source == f.cur {
				hit := fuseMarkerHit{id: m.key, x: b.X + int(box.X), y: b.Y + int(box.Y), width: 32 + int(textW(c, m.label, 11, 600))}
				f.tools.markerHits = append(f.tools.markerHits, hit)
				if f.tools.hover.id == m.key && f.tools.hover.bar.Width > 0 {
					continue
				}
			}
		}
		ui.Row(c).Absolute().Left(float32(b.X)+float32(box.X)).Top(float32(b.Y)+float32(box.Y)).Padding(3, 7).Gap(4).AlignItems(ui.Center).Radius(rr(6)).
			Background(k.card).Border(1, m.ink.Alpha(.32)).PassThrough().Key("fusion-watch-state-" + m.key).Transition(fuseLabelTr(c)).Children(func() {
			licon(c, m.icon, 12, m.ink)
			text(c, m.label, 11, 15, 600, m.ink).SingleLine()
		})
	}
	if q := f.tools.picking; q != nil {
		a.fusePickView(c, k, f, q, b)
	} else if f.tools.hover.bar.Width > 0 {
		a.fuseMarkerToolbar(c, k, f)
	}
}
