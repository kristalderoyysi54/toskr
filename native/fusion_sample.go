package main

import (
	"slices"
	"strings"
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/toskr/native/internal/store"
)

// 草稿只借用监听的读窗路径，不加入已启用的规则，不建立历史或读取笔记。
type fuseSample struct {
	run           fuseRunState
	lines         []string
	more, waiting bool
	held          bool // 拖选时固定原文，不让下一帧覆盖
	selectionID   int
	pressed       int  // 原始行号，从 1 开始
	reveal        bool // 点按行后将试跑结果滚入可见区一次
}

func (t *fuseTools) startSample(cur *fuseSlot) {
	r := t.edit
	if r == nil || r.Bundle != cur.Bundle || r.Area.W == 0 && !directTerminal(*r) || !validFuseArea(*r) {
		return
	}
	t.sample = &fuseSample{run: fuseRunState{source: cur, target: cur, rule: *r, anchor: t.anchor}}
	t.next = time.Time{}
}

func (t *fuseTools) stopSample() {
	t.stopMatch()
	// 收起工具时清除窗格正文，并使迟到的预览回调失效。框选标识期间面板临时收起。
	if b := t.binding; b != nil && (t.picking == nil || !t.picking.herdr) {
		t.binding = &terminalBinding{address: b.address, fromHome: b.fromHome}
	}
	if t.sample != nil {
		t.revision.Add(1)
		t.sample = nil
	}
}

func (p *fuseSample) accept(scan fuseScan, lines []string) bool {
	if p.run.screen.Unchanged {
		return false
	}
	old, primed := p.lines, p.run.primed
	p.run.issue, p.run.ocr, p.run.primed = scan.issue, scan.ocr, scan.issue == ""
	p.lines, p.pressed = nil, 0
	if p.run.primed {
		ls := fuseLines(strings.Join(lines, "\n"))
		p.more = len(ls) > 3
		for _, line := range ls[max(0, len(ls)-3):] {
			p.lines = append(p.lines, strings.Clone(line))
		}
	}
	return p.run.primed && (!primed || !slices.Equal(old, p.lines))
}

func (a *app) fuseSampleView(c *ui.Context, k tokens, rule store.FusionRule) {
	f := a.fuse
	t := &f.tools
	p := t.sample
	if p == nil {
		if linkButton(c, k, "inspect-region", trAs("查看内容", "Preview text")) {
			t.startSample(f.cur)
			a.fuseToolsRepaint()
		}
		return
	}
	body := func() {
		ui.Row(c).FillWidth().Gap(6).AlignItems(ui.Center).Children(func() {
			licon(c, "scan-text", 14, fuseBlue(k))
			title := trAs("实时预览", "Live preview")
			if p.held {
				title = trAs("选词中", "Selecting")
			}
			text(c, title, 12, 18, 600, k.fg)
			source := ""
			if p.run.primed {
				source = trAs("辅助功能", "Accessibility")
				if directTerminal(rule) {
					source = trAs("窗格快照", "Pane snapshot")
				}
				if p.run.ocr {
					source = p.run.ocrName()
					if p.run.screen.Unchanged {
						source += trAs(" · 画面未变", " · Unchanged")
					}
				}
				if !p.held {
					source += " · " + t.interval().String()
				}
			}
			detail := source
			if rule.Kind == fuseArea && source != "" {
				source, _, _ = strings.Cut(source, " · ")
			}
			tipOf(c, text(c, source, 11, 16, 450, k.muted).Grow(1).Basis(0).SingleLine(), detail)
			if linkButton(c, k, "hide-region", trAs("关闭预览", "Close")) {
				t.stopSample()
				a.fuseToolsRepaint()
			}
		})
		switch {
		case p.run.issue != "":
			text(c, p.run.issue, 11, 16, 500, k.amberText)
		case rule.Change:
			fuseTip(c, k, trAs("只比对框内画面，不识别文字。预览不执行动作。", "Compares pixels only. Preview runs no actions."))
		case !p.run.primed:
			fuseTip(c, k, trAs("请保持目标窗口在前台，正在读取…", "Keep the target window in front to preview."))
		case len(p.lines) == 0 && directTerminal(rule):
			fuseTip(c, k, trAs("当前屏幕为空", "Empty screen"))
		case len(p.lines) == 0:
			fuseTip(c, k, trAs("框内暂无文字，可调整范围", "No text found. Try adjusting the area."))
		default:
			re, _ := fuseCompile(rule)
			pick := rule.Kind == fuseArea && rule.TerminalEvent == "" || rule.Kind == fuseAnswer
			read := ui.Column(c).FillWidth().Gap(3)
			if pick {
				read.Selectable().Key("sample-text-" + itoa(p.selectionID))
			}
			var hovered int
			var ids [3]uint64
			read.Children(func() {
				for i, line := range p.lines {
					row := ui.Column(c).FillWidth()
					if pick && row.Hovered() {
						hovered = i + 1
						row.Background(fuseBlue(k).Alpha(.09)).Radius(rr(4))
					}
					row.Children(func() {
						m := fuseMatches(re, line)
						if len(m.ranges) > 0 {
							ids[i] = m.view(c, k, false).ID()
						} else {
							ids[i] = text(c, clipRunes(line, 96), 12, 18, 450, k.fg).Wrap().ID()
						}
					})
				}
			})
			if pick {
				a.fuseSampleSelection(c, k, p, read, hovered, ids)
				return
			}
			hint := trAs("只预览，不触发规则", "Preview only")
			if p.more {
				hint = trAs("仅显示末 3 行，不触发规则", "Last 3 lines · Preview only")
			}
			fuseTip(c, k, hint)
		}
	}
	if rule.Kind == fuseArea {
		ui.Column(c).FillWidth().Key("sample").Padding(6, 8).Gap(3).Background(k.track).Radius(rr(8)).Children(body)
	} else {
		todayCard(c, k, "sample", body)
	}
}

// 按行识别的条件只接受单行原文，不能把预览的截断省略号写进规则。
func (p *fuseSample) keyword(sel []ui.SelectedText) string {
	if len(sel) != 1 {
		return ""
	}
	x := sel[0]
	runes := []rune(x.Text)
	if x.Start < 0 || x.Start >= x.End || x.End > len(runes) {
		return ""
	}
	word := strings.TrimSpace(string(runes[x.Start:x.End]))
	if word != "" && len(word) <= 512 {
		for _, line := range p.lines {
			if strings.Contains(line, word) {
				return word
			}
		}
	}
	return ""
}

func (a *app) fuseSampleSelection(c *ui.Context, k tokens, p *fuseSample, read ui.Element, hovered int, ids [3]uint64) {
	t := &a.fuse.tools
	selecting, sel := read.Selecting(), read.SelectedTexts()
	// Clicked 会截走可选文本的拖动。只有按下、松开都在同一原文行且没有选区才试跑。
	if selecting && !p.held {
		p.pressed = hovered
	}
	if p.pressed != hovered || len(sel) > 0 {
		p.pressed = 0
	}
	if !selecting && p.pressed != 0 {
		a.fuseTrialLine(*t.edit, p.lines[p.pressed-1])
		p.reveal, p.pressed = true, 0
	}
	p.held = selecting || len(sel) > 0
	if !p.held || selecting {
		hint := trAs("单击试跑 · 拖选设为关键词 · 不执行动作", "Click to test · Drag for keyword")
		if p.more {
			hint = trAs("末 3 行 · 单击试跑 · 拖选设为关键词", "Last 3 lines · Click to test · Drag for keyword")
		}
		if t.edit.Kind == fuseArea {
			hint = trAs("单击试跑 · 拖选设关键词或提取变量", "Click to test · Drag for keyword or variable")
			if p.more {
				hint = trAs("末 3 行 · 单击试跑 · 拖选设词或提取变量", "Last 3 lines · Click to test · Drag to extract")
			}
		}
		ui.Row(c).Gap(4).AlignItems(ui.Center).Children(func() {
			licon(c, "flask-conical", 12, fuseBlue(k))
			fuseTip(c, k, hint)
		})
		return
	}
	word := p.keyword(sel)
	ui.Row(c).FillWidth().AlignItems(ui.Center).Gap(6).Children(func() {
		label := word
		if word == "" {
			label = trAs("请在一行内重新选词", "Select part of one line")
		}
		text(c, label, 12, 18, 500, k.muted).SingleLine().Grow(1).Basis(0)
		cancel := linkButton(c, k, "sample-cancel", tr("取消"))
		if word != "" && t.edit.Kind == fuseArea && fuseAreaLink(c, k, "sample-extract", "braces", trAs("提取变量", "Extract")) {
			x := sel[0]
			i := slices.Index(ids[:len(p.lines)], x.ID)
			// 用文字段落 ID 和字符位置定位，重复值不能只取第一次。绝不将省略号或隐藏内容存入条件。
			if i < 0 || p.lines[i] != x.Text {
				a.showHUD("info", trAs("请选择完整显示的一行，或缩小监听范围", "Choose a fully visible line or narrow the watch area"))
				return
			}
			chars := []rune(x.Text)
			pos := len(string(chars[:x.Start])) + strings.Index(string(chars[x.Start:x.End]), word)
			t.startMatch(fuseExtractDraft(x.Text[:pos], word, x.Text[pos+len(word):]))
			a.fuseToolsRepaint()
			return
		}
		use := trAs("用作关键词", "Use keyword")
		if t.edit.Pattern != "" {
			use = trAs("替换为关键词", "Replace keyword")
		}
		if !cancel && (word == "" || !primaryButton(c, k, "sample-use", use)) {
			return
		}
		if !cancel {
			t.edit.Pattern, t.edit.Regex = word, false
			t.feedback, t.trial = "", fuseMatch{}
		}
		p.selectionID++
		p.held = false
		a.fuseToolsRepaint()
	})
}

// 输入样例和点按预览共用纯试跑路径，不启用规则、不执行命中动作。
func (a *app) fuseTrialLine(r store.FusionRule, line string) {
	t := &a.fuse.tools
	t.example, t.trialOpen = line, r.Kind == fuseArea
	if i := t.planIndex(); i >= 0 {
		t.plan[i].sample = line
	}
	re, err := fuseCompile(r)
	t.trial = fuseMatches(re, line)
	switch {
	case err != nil:
		t.feedback = tr(err.Error())
	case line == "":
		t.feedback = tr("请先输入一行样例")
	case len(t.trial.ranges) == 0:
		t.feedback = tr("样例未命中")
	case r.Kind == fuseAnswer && !strings.ContainsAny(line, "?？"):
		t.feedback = trAs("选文可匹配。自动识别的问句需带问号。", "Selection matches. Automatic detection needs a question mark.")
	case r.Action != "" || r.Bark:
		t.feedback = a.fuseTrialAction(r, re, strings.TrimSpace(line))
	default:
		t.feedback = tr("样例命中，未执行任何操作")
	}
}
