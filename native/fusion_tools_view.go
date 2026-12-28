package main

import (
	"slices"
	"strings"

	"github.com/egoist/mygo/ui"
	"github.com/toskr/native/internal/core"
	"github.com/toskr/native/internal/macos"
	"github.com/toskr/native/internal/store"
)

func fuseTip(c *ui.Context, k tokens, msg string) {
	text(c, msg, 11, 16, 400, k.muted)
}

func fuseToolRow(c *ui.Context, k tokens, key, icon, label, hint string) bool {
	b := ui.Row(c).FillWidth().Padding(7, 5).Gap(8).Radius(rr(8)).AlignItems(ui.Center).Key(key).Role(ui.RoleButton).Label(label)
	bg := ui.Transparent
	if b.Hovered() {
		bg = k.track
	}
	fadeColor(b, "bg", bg, tweenControl)
	b.Children(func() {
		licon(c, icon, 15, stok(c).primary).Shrink(0)
		ui.Column(c).Grow(1).Basis(0).Gap(1).Children(func() {
			text(c, label, 12, 17, 550, k.fg).SingleLine()
			if hint != "" {
				text(c, hint, 11, 16, 400, k.muted).SingleLine()
			}
		})
		licon(c, "chevron-right", 12, k.muted)
	})
	return b.Clicked()
}

func fuseConfirm(c *ui.Context, k tokens, label string) bool {
	b := ui.Row(c).FillWidth().Height(32).Radius(rr(9)).Center().Key("fusion-confirm-" + label).Role(ui.RoleButton).Label(label)
	col := stok(c).primary
	if b.Hovered() {
		col = col.Alpha(0.87)
	}
	b.Background(col).Children(func() { text(c, label, 12, 17, 600, gray(1, 1)).SingleLine() })
	return b.Clicked()
}

func fuseCheckLine(c *ui.Context, k tokens, key, label string, on bool) bool {
	b := ui.Row(c).FillWidth().Padding(5, 2).Gap(7).AlignItems(ui.Center).Key(key).Role(ui.RoleButton).Label(label)
	bg := ui.Transparent
	if b.Hovered() {
		bg = k.track
	}
	fadeColor(b, "bg", bg, tweenControl)
	b.Children(func() {
		if on {
			licon(c, "square-check-big", 14, stok(c).primary)
		} else {
			licon(c, "square", 14, k.muted)
		}
		text(c, label, 12, 17, 400, k.fg).Grow(1).Basis(0)
	})
	return b.Clicked()
}

func (a *app) fuseToolsView(c *ui.Context, k tokens) {
	f := a.fuse
	t := &f.tools
	back := t.examples || t.edit != nil || t.creating || t.showHistory || t.groupTrial != nil
	var closeTools, full bool
	// 页头只有一行：首页是当前窗口（应用名加粗、标题灰色缩写），子页是返回和页名；其余入口都收进 ⋯。
	ui.Row(c).Height(42).Padding(0, 11).Gap(6).AlignItems(ui.Center).Children(func() {
		if !back {
			title := f.cur.Title
			if a.shadeHides(f.cur) {
				title = ""
			}
			a.fusePanelHeading(text(c, a.slotName(f.cur), 13, 18, 600, k.fg).SingleLine())
			text(c, clipRunes(title, 42), 11, 16, 400, k.muted).Grow(1).Basis(0).SingleLine()
		} else {
			backLabel := tr("返回融合工具")
			if t.binding != nil && !t.binding.fromHome || t.simulation != nil || t.matchDraft != nil && !t.matchDraft.fromHome || t.examples && t.edit != nil {
				backLabel = trAs("返回编辑", "Back to editor")
			}
			if b := t.binding; b != nil && (b.selected != nil || b.manual) {
				backLabel = trAs("返回终端列表", "Back to terminals")
			}
			closeTools = a.iconButton(c, k, "chevron-left", 23, 14, backLabel)
			label := tr("新建规则")
			if d := t.matchDraft; d != nil {
				label = []string{trAs("简单匹配", "Simple match"), trAs("AI 写条件", "AI condition"), trAs("提取变量", "Extract value"), trAs("AI 生成", "AI generator")}[d.mode]
			} else if t.binding != nil {
				label = trAs("绑定终端", "Bind terminal")
			} else if t.examples {
				label = trAs("示例", "Examples")
			} else if t.groupTrial != nil {
				label = trAs("一起试跑", "Test together")
			} else if t.simulation != nil {
				label = trAs("流程试跑", "Test flow")
			} else if t.edit != nil {
				label = fuseKindName(t.edit.Kind)
			} else if t.showHistory {
				label = trAs("执行记录", "History")
			}
			a.fusePanelHeading(text(c, label, 13, 18, 600, k.fg).Grow(1).SingleLine())
		}
		full = a.fuseToolsMenu(c, k, back)
		if a.iconButton(c, k, "chevrons-right", 22, 14, tr("收起")) {
			back = false
			closeTools = true
		}
	})
	if full {
		f.cancelScope()
		a.fuseShowMain(-1, false)
		return
	}
	keyboard := c.Shortcut(0, ui.KeyEscape)
	if (keyboard || closeTools) && t.checking != nil && t.edit != nil && ottyWrite(*t.edit) {
		t.checking = nil
		a.fuseToolsRepaint()
		if keyboard {
			return
		}
	}
	if d := t.matchDraft; d != nil {
		if !keyboard && !closeTools {
			if d.mode == matchFlow {
				a.fuseFlowAssistant(c, k, d)
			} else {
				a.fuseMatchAssistant(c, k, d)
			}
			return
		}
		t.stopMatch()
		if back || keyboard {
			if d.fromHome {
				t.clearEditor()
			} else if d.resume {
				t.startSample(f.cur)
			}
			a.fuseToolsRepaint()
			return
		}
	}
	if b := t.binding; b != nil {
		if !keyboard && !closeTools {
			a.terminalBindingView(c, k, b)
			return
		}
		if (back || keyboard) && (b.selected != nil || b.manual) {
			t.binding = b.backToList()
		} else if b.fromHome {
			t.clearEditor()
		} else {
			t.binding = nil
		}
		a.fuseToolsRepaint()
		if back || keyboard {
			return
		}
	}
	if t.examples && (!closeTools || back) {
		if keyboard || closeTools {
			t.examples, t.replaceExample = false, ""
			a.fuseToolsRepaint()
		} else {
			a.fuseExamplesView(c, k)
		}
		return
	}
	if (keyboard || closeTools && back) && t.simulation != nil {
		t.simulation = nil
		a.fuseToolsRepaint()
		return
	}
	if keyboard && t.newFolder != nil {
		t.newFolder = nil
		a.fuseToolsRepaint()
		return
	}
	if closeTools || keyboard {
		f.cancelScope()
		if back {
			t.clearEditor()
			t.creating = false
			a.fuseToolsRepaint()
		} else {
			fuseAsync(func() {
				a.onMain(func() {
					if a.fuse == f && t.visible {
						f.slide.keyboard = keyboard
						a.fuseSetOpen(false)
					}
				})
			})
		}
		return
	}
	if t.simulation != nil {
		a.fuseSimulationView(c, k)
		return
	}
	var issues []string
	page := "overview"
	if t.groupTrial != nil {
		page = "group-trial"
	}
	if t.showHistory {
		page = "history"
	}
	if t.edit != nil {
		page = t.edit.Kind
		if len(t.plan) > 0 {
			page += "-" + itoa(t.planIndex())
		}
	} else if t.creating {
		page = "create"
	}
	// 换页横滑：往里走（规则 → 编辑 → 下一步）从右边进来，退回时从左边进来；旧页原地淡出
	depth := 0
	switch {
	case t.edit != nil:
		depth = 2 + t.planIndex()
	case t.creating || t.showHistory || t.groupTrial != nil:
		depth = 1
	}
	var dir float32 // 同一层换页（换了当前应用）只交叉淡化
	switch {
	case depth > t.pageDepth:
		dir = 1
	case depth < t.pageDepth:
		dir = -1
	}
	t.pageDepth = depth
	ui.Scroll(c).Grow(1).Basis(0).FillWidth().Scrollbars(false).Key("fusion-" + page + "-" + f.cur.Bundle).
		Transition(fusePageTr(c, dir)).Children(func() {
		col := ui.Column(c).FillWidth().Padding(0, 11, 14, 11).Gap(10)
		if t.edit != nil {
			fuseSections(c, k, col)
		}
		col.Children(func() {
			if !back {
				for i, q := range slices.Clone(t.outbox) {
					a.fuseOutboxView(c, k, q, i)
				}
			}
			if slices.Contains(a.store.Settings().ExcludedApps, f.cur.Bundle) {
				fuseTip(c, k, tr("此应用已排除捕获，无法启用规则。"))
				return
			}
			if t.edit != nil {
				if len(t.plan) > 1 || len(t.plan) == 1 && t.plan[0].ai != nil {
					issues = a.fusePlanIssues()
					a.fusePlanView(c, k, issues)
					if t.simulation != nil {
						return
					}
				}
				if canScope(t.edit.Kind) {
					a.fuseScopeControls(c, k, *t.edit, nil)
				}
				a.fuseEditor(c, k, t.edit)
				return
			}
			if t.groupTrial != nil {
				a.fuseGroupTrialView(c, k, t.groupTrial)
				return
			}
			if t.showHistory {
				a.fuseHistoryView(c, k)
				return
			}
			if t.creating {
				a.fuseStartRules(c, k)
				return
			}
			a.fuseResumeView(c, k, f.cur)
			rules := a.store.Settings().FusionRules
			// 先处理失败和需要确认的内容。同级沿用存储顺序，不改变规则执行顺序。
			first := true
			for _, review := range []bool{true, false} {
				for _, rule := range rules {
					r := t.runs[rule.ID]
					if r == nil || r.pending == nil || rule.Kind != fuseTerm && r.target != f.cur {
						continue
					}
					if (r.pending.failed || r.needsConfirmation()) == review {
						a.fuseSuggestionView(c, k, r, first)
						first = false
					}
				}
			}
			a.fuseLiveFlows(c, k, rules)
			if a.fuseSavedRules(c, k, rules) == 0 {
				a.fuseStartRules(c, k)
			}
			if f.cur.Bundle != "" {
				a.fuseFolderView(c, k, f.cur.Bundle)
			}
		})
	})
	if g := t.groupTrial; g != nil {
		a.fuseGroupTrialBar(c, k, g)
	}
	// 保存 / 启用固定在面板底部，不随编辑页滚走（所有规则类型同区域提醒，用户 2026-12-17 选「其余规则编辑器也平铺」）
	if r := t.edit; t.simulation == nil && r != nil {
		ui.Column(c).FillWidth().Padding(7, 11, 10, 11).Gap(8).Children(func() {
			if t.flowPrompt != "" && t.deleting == nil && a.fuseFlowCorrection(c, k, issues) {
				return
			}
			if r.Kind == fuseAnswer && r.Area.W > 0 {
				fuseTip(c, k, trAs("只匹配框内的新问句，确认后填入勾选行。", "Check new questions in the area. Confirm to fill selected lines."))
			} else if r.Kind == fuseAnswer {
				fuseTip(c, k, trAs("匹配新问句或选文，确认后填入。", "Review before filling a reply."))
			} else if r.Kind != fuseTerm && r.Kind != fuseArea && t.feedback != "" {
				text(c, t.feedback, 11, 17, 500, k.amberText)
			}
			a.fuseRuleFooter(c, k, r)
		})
	}
}

// fuseToolsMenu：页头的 ⋯，首页和子页同一个。挂着菜单，所以常驻、不随悬停显隐。返回是否选了「打开 Toskr」。
func (a *app) fuseToolsMenu(c *ui.Context, k tokens, back bool) bool {
	f := a.fuse
	t := &f.tools
	open := false
	more := ghostIconButton(c, k, "tools-more", "ellipsis", tr("更多操作"), 22, 14, false, true)
	more.PopoverMenuButton(func(m *ui.Menu) {
		items := false
		if !t.examples && t.binding == nil && t.matchDraft == nil {
			if !t.showHistory && t.groupTrial == nil && t.deleting == nil && t.simulation == nil && t.checking == nil && (t.edit == nil || t.edit.Kind == fuseArea) && !slices.Contains(a.store.Settings().ExcludedApps, f.cur.Bundle) {
				if m.Item(trAs("AI 生成规则", "Generate with AI")).ID("tools-ai").Disabled(t.webIssue != "").Chosen() {
					fromHome := t.edit == nil
					if fromHome {
						a.fuseRuleEdit(store.FusionRule{Kind: fuseArea})
					}
					t.startMatch(&fuseMatchDraft{mode: matchFlow, prompt: t.flowPrompt, notes: slices.Clone(t.flowNotes), fromHome: fromHome})
					a.fuseToolsRepaint()
				}
				if m.Item(trAs("示例", "Examples")).ID("tools-examples").Chosen() {
					t.newFolder = nil
					t.examples = true
					a.fuseToolsRepaint()
				}
				items = true
			}
			if r := t.edit; t.simulation == nil && r != nil && r.Kind == fuseArea && r.ID == "" && a.fuseHasPresets(*r) {
				m.Submenu(trAs("套用规则", "Reuse"), func(m *ui.Menu) { a.fusePresetMenu(m, r) })
				items = true
			}
			if !back {
				if m.Item(trAs("执行记录", "History")).ID("tools-history").Chosen() {
					t.newFolder = nil
					t.showHistory = true
					a.fuseToolsRepaint()
				}
				items = true
			}
		}
		if items {
			m.Separator()
		}
		if m.Item(trAs("打开 Toskr", "Open Toskr")).ID("tools-open").Chosen() {
			open = true
		}
	}, ui.PopoverMenuButtonOptions{At: ui.AnchorBottomEnd, Self: ui.AnchorTopEnd})
	return open
}

func (a *app) fuseStartArea() {
	a.fuseRuleEdit(store.FusionRule{Kind: fuseArea})
	a.fuseStartPick(*a.fuse.tools.edit, nil)
}

// 没有规则时只说用途、给一个开始的按钮；终端直连这类次入口是按钮下的文字链接。
func (a *app) fuseStartRules(c *ui.Context, k tokens) {
	ui.Column(c).FillWidth().Gap(8).Padding(10, 2).Key("start").Children(func() {
		text(c, trAs("窗口里出现指定内容时提醒你", "Get alerted when something appears in this window"), 13, 18, 600, k.fg).Wrap()
		if fuseConfirm(c, k, trAs("框选区域", "Select an area")) {
			a.fuseStartArea()
		}
		if terminalApp(a.fuse.cur.Bundle) {
			ui.Row(c).FillWidth().Justify(ui.Center).Children(func() { a.terminalLink(c, k) })
		}
	})
}

func (a *app) fuseRuleCard(c *ui.Context, k tokens, rule store.FusionRule) {
	f := a.fuse
	t := &f.tools
	r := t.runs[rule.ID]
	todayCard(c, k, "rule-"+rule.ID, func() {
		info := fuseCondition(rule)
		switch rule.Kind {
		case fuseTerm:
			info = herdrShort(rule.Pane) + "  ·  " + info
		case fuseMemory:
			info = tr("保存到") + " " + a.sectionName(rule.Section)
		case fuseAnswer:
			if _, ok := a.fuseAllowed(rule); !ok {
				info = tr("原文或授权已变更，请编辑规则重新选行")
			} else {
				info += trn("  ·  笔记 %d 行", len(rule.Rows))
			}
		case fuseCarry:
			info = tr("切到另一个客户端时预览")
			if r != nil {
				info = r.source.App + " → " + r.target.App
			}
		}
		if rule.Kind == fuseTerm {
			info = clipRunes(info, 38) + "  →  " + a.fuseActionName(rule)
		}
		// 同区域提醒的规则行（用户 2026-12-17）：状态只用行首的点，编辑、启停在指针停在这一行或键盘焦点进来时才出现。
		head := ui.Column(c).FillWidth().Gap(4).Key("rule-head-" + rule.ID)
		show := head.Hovered() || head.FocusWithin()
		head.Children(func() {
			ui.Row(c).Gap(7).AlignItems(ui.Center).Children(func() {
				f.ruleState(k, r).dot(c, r)
				text(c, a.fuseAreaPrefix(rule)+fuseKindName(rule.Kind), 13, 18, 600, k.fg).Grow(1).SingleLine()
				ops := ui.Row(c).AlignItems(ui.Center).Gap(2).Key("rule-ops-" + rule.ID)
				if !show {
					ops.Opacity(0)
				}
				ops.Children(func() {
					if rule.Kind == fuseTerm && rule.Bundle == fuseAlma {
						if fuseRuleLink(c, k, "convert-area-"+rule.ID, trAs("改为区域提醒", "Use area")) {
							a.fuseRuleEdit(rule)
						}
					} else if a.iconButtonElement(c, k, "pencil", 24, 14, tr("编辑规则")).Focusable().Clicked() {
						a.fuseRuleEdit(rule)
					}
					if rule.Kind != fuseTerm || r != nil {
						a.fuseRuleControl(c, k, rule, r)
					}
				})
			})
			text(c, clipRunes(info, 85), 12, 17, 400, k.fg)
		})
		r.decisionView(c, k)
		if canScope(rule.Kind) && (r == nil || r.source == f.cur) {
			a.fuseScopeControls(c, k, rule, r)
		}
		if r == nil {
			fuseTip(c, k, tr("已暂停"))
			return
		}
		if r.source != f.cur {
			fuseTip(c, k, tr("在同一应用的另一个窗口运行"))
			return
		}
		switch {
		case r.issue != "":
			text(c, r.issue, 11, 16, 500, k.amberText)
		case !r.primed && r.initial && rule.Kind == fuseArea && !rule.Change && rule.TerminalEvent == "" && !directTerminal(rule):
			fuseTip(c, k, trAs("正在读取，已在画面上的命中会提醒一次", "Reading… Matches on screen alert once"))
		case !r.primed:
			fuseTip(c, k, trAs("只检查之后的新内容", "Checks new content only"))
		case rule.Kind == fuseTerm:
		case rule.Kind == fuseCarry && r.pending != nil:
			fuseTip(c, k, tr("已准备好选文，切换后可确认带入"))
		case rule.Area.W > 0:
		case rule.Kind == fuseAnswer:
			fuseTip(c, k, tr("检查新问题和选文。读不到时可手动粘贴。"))
		default:
			fuseTip(c, k, tr("请在对话中选中文字，或在下方粘贴。"))
		}
		if rule.Kind != fuseTerm && rule.Kind != fuseArea {
			ui.Row(c).Gap(6).AlignItems(ui.Center).Children(func() {
				ui.Column(c).Grow(1).Basis(0).Children(func() { formInput(c, k, &r.manual, tr("粘贴选文…")) })
				if button(c, stok(c), tr("预览")) {
					if a.fuseConsider(r, r.manual) {
						r.manual = ""
						a.fuseToolsRepaint()
					} else {
						a.showHUD("info", tr("没有匹配，请核对选文与规则"))
					}
				}
			})
		}
	})
}

func herdrShort(id string) string {
	v := strings.Split(id, ":")
	if len(v) >= 2 {
		return "Herdr · " + v[1]
	}
	return "Herdr"
}

func (r *fuseRunState) needsConfirmation() bool {
	switch r.rule.Kind {
	case fuseTerm:
		return false
	case fuseArea:
		return !r.pending.failed && !r.pending.noted && (r.rule.Action == fuseReply || r.rule.Action == fuseText)
	default:
		return true
	}
}

// fuseFailedFoot：失败卡的底部。原因单独一行；下一行先给改规则的入口，只跑一遍的规则先给「再运行」。
func (a *app) fuseFailedFoot(c *ui.Context, k tokens, r *fuseRunState, first bool) {
	if s := r.pending.result; s != "" {
		text(c, s, 12, 17, 450, k.danger).Wrap()
	}
	main := linkButton
	if first {
		main = primaryButton
	}
	edit := func(draw func(*ui.Context, tokens, string, string) bool) {
		if draw(c, k, "fix-"+r.rule.ID, trAs("修改规则", "Edit rule")) {
			if r.flow != nil && len(r.flow.steps) > 1 {
				a.fuseEditRunStep(r)
			} else {
				a.fuseRuleEdit(r.rule)
			}
		}
	}
	ui.Row(c).FillWidth().Gap(8).AlignItems(ui.Center).Children(func() {
		ui.Box(c).Grow(1)
		if linkButton(c, k, "read-"+r.rule.ID, tr("标为已读")) {
			r.pending = nil
		}
		if r.flow == nil {
			edit(main)
			return
		}
		edit(linkButton)
		if main(c, k, "again-"+r.rule.ID, trAs("再运行", "Run again")) {
			a.fuseResumeRule(r.flow.steps[0].rule)
		}
	})
}

func (a *app) fuseSuggestionView(c *ui.Context, k tokens, r *fuseRunState, first bool) {
	p := r.pending
	f := a.fuse
	defer func() {
		if r.pending != p {
			a.fuseToolsRepaint()
		}
	}()
	confirm := r.needsConfirmation()
	ink, icon := k.amberText, "sparkles"
	title := p.reason
	if p.failed {
		ink, icon = k.danger, "circle-alert"
		if p.excerpt != "" || r.rule.Change {
			title = trAs("执行失败", "Action failed")
		}
	} else if !confirm && p.excerpt != "" {
		title = trAs("最新命中", "Latest match")
	}
	border := k.inputBorder
	if first {
		border = ink.Alpha(.38)
	}
	ui.Column(c).FillWidth().Padding(12).Gap(9).Radius(rr(12)).Background(k.card).Border(1, border).Key("suggest-" + r.rule.ID).Children(func() {
		ui.Row(c).FillWidth().Gap(6).AlignItems(ui.Center).Children(func() {
			ui.Box(c).Size(23, 23).Radius(rr(7)).Background(ink.Alpha(.12)).Center().Children(func() {
				licon(c, icon, 15, ink)
			})
			text(c, title, 14, 20, 600, k.fg).SingleLine()
			if p.hits > 1 {
				fuseTip(c, k, trn("共 %d 次", p.hits))
			}
			source := ""
			if r.rule.Kind == fuseTerm {
				source = "Alma · " + herdrShort(r.rule.Pane)
			} else if n := a.fuseAreaNumber(r.rule); n != "" {
				source = trAs("规则 #", "Rule #") + n
			}
			tipOf(c, text(c, source, 11, 16, 450, k.muted).SingleLine().Grow(1).Basis(0).TextAlign(ui.End), fuseCondition(r.rule))
			if confirm && a.iconButton(c, k, "x", 24, 14, tr("忽略本次")) {
				if r.flow != nil {
					f.tools.stopFlow(r.flow, trAs("已忽略，流程停止", "Dismissed. Flow stopped."))
				}
				r.pending = nil
				return
			}
		})
		if r.pending == nil {
			return
		}
		if r.event != nil && !p.noted {
			r.event.bark.view(c, k)
		}
		if !confirm {
			if p.excerpt != "" {
				p.fuseMatch.view(c, k, r.rule.Kind == fuseTerm).FontSize(14).FixedLineHeight(21)
			}
			if p.failed {
				a.fuseFailedFoot(c, k, r, first)
				return
			}
			ui.Row(c).FillWidth().Gap(5).AlignItems(ui.Center).Children(func() {
				if p.result != "" {
					if p.noted || p.duplicate || p.yielded {
						licon(c, "info", 14, k.amberText)
					} else if r.waitingResult() || r.flow != nil && r.flow.busy {
						licon(c, "clock", 14, k.amberText)
					} else {
						licon(c, "check", 14, k.ok)
					}
					text(c, p.result, 12, 17, 450, k.muted).Grow(1).Basis(0).Wrap()
				} else {
					ui.Box(c).Grow(1)
				}
				read := linkButton
				if first {
					read = primaryButton
				}
				if read(c, k, "read-"+r.rule.ID, tr("标为已读")) {
					r.pending = nil
				}
			})
			return
		}
		if r.rule.Action == fuseText {
			if fuseNoteMarker.MatchString(r.rule.Param) {
				_, digest, issue := a.fuseNoteValues(r.rule, fuseNoteMarker.FindAllStringIndex(r.rule.Param, -1))
				if issue != "" || digest != p.noteHash {
					fuseTip(c, k, trAs("引用的笔记已变更或不可用，请忽略本次并重新匹配。", "Note changed or unavailable. Dismiss and match again."))
					return
				}
			}
			p.fuseMatch.view(c, k, false)
		}
		if fuseUsesNote(r.rule) {
			if _, ok := a.fuseAllowed(r.rule); !ok {
				fuseTip(c, k, tr("原文已更改，需重新选择笔记行。"))
				return
			}
			n, _ := a.store.Note(r.rule.Note)
			fuseTip(c, k, tr("来自")+" "+a.sectionName(n.Section)+" / "+fuseNoteName(n))
			p.fuseMatch.view(c, k, false)
		}
		if r.rule.Kind == fuseMemory {
			text(c, p.text[0], 13, 20, 500, k.fg)
			fuseTip(c, k, tr("请确认这是你自己的长期约定，原有笔记会保留。"))
			if fuseConfirm(c, k, tr("保存到")+" "+a.sectionName(r.rule.Section)) {
				if !a.fuseSectionOK(r.rule.Section) {
					a.showHUD("warn", tr("请重新选择笔记分组"))
					return
				}
				_, dup, err := a.store.Add(store.Note{Section: r.rule.Section, Text: p.text[0], Title: tr("长期约定"), SourceApp: r.source.App, BundleID: r.source.Bundle})
				if err != nil {
					a.showHUD("warn", tr("未能保存约定"))
					return
				}
				r.pending = nil
				if dup {
					a.showHUD("duplicate", tr("这条约定已在笔记中"))
				} else {
					a.showHUD("ok", tr("已存为笔记"))
				}
			}
			return
		}
		raw := p.draft
		if p.editing {
			ui.Row(c).AlignItems(ui.Center).Children(func() {
				text(c, r.source.App+" → "+r.target.App, 12, 17, 550, k.muted).Grow(1)
				if linkButton(c, k, "cancel-summary", trAs("取消编辑", "Cancel edit")) {
					p.editing, p.draft = false, ""
				}
			})
			if !p.editing {
				return
			}
			fuseAnswerText(c, k, &p.draft, trAs("编辑交接内容", "Edit handoff"))
			raw = p.draft
		} else {
			if r.rule.Kind == fuseCarry {
				fuseTip(c, k, r.source.App+" → "+r.target.App+" · "+tr("仅带入勾选的进度行"))
			}
			var lines []string
			for j, line := range p.text {
				if fuseCheckLine(c, k, "inc-"+itoa(j), line, !p.skip[j]) {
					p.skip[j] = !p.skip[j]
				}
				if !p.skip[j] {
					lines = append(lines, line)
				}
			}
			raw = strings.Join(lines, "\n")
			if r.rule.Kind == fuseCarry && len(lines) > 0 && linkButton(c, k, "edit-summary", trAs("编辑摘要", "Edit summary")) {
				p.editing, p.draft = true, raw
				return
			}
		}
		safe, issue := a.fuseDraftText(raw)
		if issue != "" {
			text(c, issue, 11, 17, 500, k.amberText)
			return
		}
		if safe != raw {
			text(c, tr("化名后")+" · "+safe, 11, 17, 500, k.muted)
		}
		fuseTip(c, k, tr("只填入当前窗口的空输入框，不按回车。"))
		ui.Row(c).AlignItems(ui.Center).Gap(6).Children(func() {
			if primaryButton(c, k, "confirm-draft", tr("确认填入")+" "+r.target.App) {
				a.fuseInsertDraft(r.target, raw, func(ok bool, msg string) {
					if a.fuse != f {
						return
					}
					if ok {
						if r.pending == p {
							if r.flow != nil {
								p.result = msg
								a.fuseStepDone(r)
							}
							r.pending = nil
						}
					} else {
						a.showHUD("warn", msg)
					}
					a.fuseToolsRepaint()
				})
			}
			if button(c, stok(c), copyLabel(c, "fuse-draft", tr("仅复制"))) {
				copyBy(c, "fuse-draft", func() {
					if !a.deliverBusy && core.TryWriteOwn(a.sys, []macos.Item{{macos.TypeString: []byte(safe)}}) {
						a.saidCopied(tr("已复制，未发送"))
					} else {
						a.showHUD("warn", trAs("未能复制，请检查剪贴板", "Clipboard unavailable. Copy failed."))
					}
				})
			}
		})
	})
}

func fuseNoteName(n store.Note) string {
	if n.Title != "" {
		return clipRunes(n.Title, 25)
	}
	return clipRunes(strings.TrimSpace(strings.SplitN(n.Text, "\n", 2)[0]), 25)
}

func (a *app) fuseEditor(c *ui.Context, k tokens, r *store.FusionRule) {
	f := a.fuse
	t := &f.tools
	if r.Kind == fuseAnswer && r.ID == "" {
		a.fuseAnswerStart(c, k, r)
	}
	if r.Kind == fuseTerm || r.Kind == fuseAnswer || r.Kind == fuseArea {
		fuseEditorCard(c, k, "condition", func() {
			textMode := r.Kind == fuseArea && !r.Change && r.TerminalEvent == ""
			menu := directTerminal(*r) || fuseBrowser(r.Bundle)
			simple, method := "", ""
			if textMode && r.Regex && !t.matchRaw {
				if kind, words := fuseSimpleFields(*r); words != "" {
					method = fuseSimpleKinds()[kind]
					simple = words
					if !menu {
						simple = method + " · " + words
					}
				}
			}
			selector := func() {
				if directTerminal(*r) {
					a.terminalTriggerMenu(c, k, r, method, simple)
					return
				}
				if r.Kind == fuseArea && fuseBrowser(r.Bundle) {
					opt := trAs("关键词", "Keyword")
					if r.Regex {
						opt = trAs("正则表达式", "Regex")
					}
					if method != "" {
						opt = method
					}
					if r.Change {
						opt = trAs("画面变化", "Visual change")
					}
					formSelect(c, k, "when", opt, max(96, 36+textW(c, opt, 12, 400)), func(m *ui.Menu) {
						for i, label := range []string{trAs("关键词", "Keyword"), trAs("正则表达式", "Regex"), trAs("画面变化", "Visual change")} {
							if m.Item(label).Checked(opt == label).Chosen() {
								if simple != "" && i == 0 {
									r.Pattern = simple
								}
								t.matchRaw = i == 1
								r.Change, r.Regex, t.feedback = i == 2, i == 1, ""
								if fuseNoFillText(*r) || r.Change && (fuseReplaces(r.Action) || r.Action == fuseHighlight) {
									a.fuseChooseAction(r, "")
								}
								if t.sample != nil {
									t.startSample(f.cur)
								}
							}
						}
					})
					return
				}
				label := tr("正则表达式")
				if r.Kind == fuseArea {
					label = trAs("正则", "Regex")
				}
				fuseTip(c, k, label)
				if toggle(c, stok(c), &r.Regex) {
					t.feedback = ""
				}
			}
			ui.Row(c).AlignItems(ui.Center).Gap(5).Children(func() {
				fuseAreaHeading(c, k, tr("匹配条件"))
				if !textMode {
					selector()
					return
				}
				if fuseAreaLink(c, k, "match-simple", "list-checks", trAs("简单匹配", "Simple")) {
					t.startMatch(&fuseMatchDraft{})
				}
				if fuseAreaLink(c, k, "match-ai", "sparkles", trAs("AI 写条件", "AI condition")) {
					t.startMatch(&fuseMatchDraft{mode: matchAI})
				}
			})
			if directTerminal(*r) && r.TerminalEvent != "" {
				a.terminalTriggerDetail(c, k, r)
				return
			}
			if r.Change {
				ui.Row(c).FillWidth().AlignItems(ui.Center).Gap(6).Children(func() {
					ui.Box(c).Grow(1)
					if fuseAreaLink(c, k, "test-change", "flask-conical", tr("试跑")) {
						t.feedback = a.fuseTrialAction(*r, nil, "")
					}
				})
				if t.feedback != "" {
					fuseTip(c, k, t.feedback)
				}
				return
			}
			ph := tr("关键词，例如 FAIL")
			if r.Kind == fuseAnswer {
				ph = tr("关键词，例如 架构")
			}
			if r.Regex {
				ph = tr("正则，例如 ^(FAIL|ERROR)")
				if r.Kind == fuseAnswer {
					ph = tr("正则，例如 架构|框架")
				}
			}
			expanded := r.Kind != fuseArea || t.trialOpen || t.example != ""
			ui.Row(c).AlignItems(ui.Center).Gap(6).Children(func() {
				if textMode && menu {
					selector()
				}
				ui.Column(c).Grow(1).Basis(0).Children(func() {
					if simple != "" {
						b := ui.Row(c).FillWidth().Height(28).Gap(5).AlignItems(ui.Center).Key("edit-simple").Role(ui.RoleButton).Label(simple)
						tipOf(c, b, simple)
						b.Children(func() {
							text(c, simple, 12, 17, 500, k.fg).SingleLine().Grow(1).Basis(0)
							licon(c, "pencil", 12, fuseBlue(k))
						})
						if b.Clicked() {
							t.startMatch(&fuseMatchDraft{})
						}
						return
					}
					if formInput(c, k, &r.Pattern, ph).Changed() {
						t.feedback, t.matchRaw = "", r.Regex
					}
				})
				if simple != "" {
					if a.iconButton(c, k, "braces", 23, 14, trAs("编辑正则", "Edit regex")) {
						t.matchRaw = true
					}
				} else if textMode && !menu {
					selector()
				}
				if !expanded && fuseAreaLink(c, k, "show-trial", "flask-conical", tr("试跑")) {
					t.trialOpen = true
				}
			})
			if expanded || t.trialOpen {
				ui.Row(c).AlignItems(ui.Center).Gap(6).Children(func() {
					ui.Column(c).Grow(1).Basis(0).Children(func() {
						sample := formInput(c, k, &t.example, tr("输入一行样例试跑"))
						if !expanded {
							sample.Focus(ui.FocusOptions{})
						}
						if sample.Changed() {
							if i := t.planIndex(); i >= 0 {
								t.plan[i].sample = t.example
							}
							t.feedback = ""
						}
					})
					if button(c, stok(c), tr("试跑")) {
						a.fuseTrialLine(*r, t.example)
					}
					if r.Kind == fuseArea && a.iconButton(c, k, "chevron-up", 22, 13, trAs("清除并收起试跑", "Clear and close test")) {
						t.trialOpen, t.example, t.feedback = false, "", ""
					}
				})
			}
			if t.feedback == "" {
				t.trial = fuseMatch{}
			}
			if t.feedback != "" {
				result := func() {
					if len(t.trial.ranges) > 0 {
						t.trial.view(c, k, r.Kind == fuseTerm)
					}
					text(c, t.feedback, 11, 17, 500, k.fg).Wrap()
				}
				if r.Kind == fuseArea {
					box := ui.Column(c).FillWidth().Padding(6, 8).Gap(3).Background(k.track).Radius(rr(8))
					if p := t.sample; p != nil && p.reveal {
						box.ScrollIntoView()
						p.reveal = false
					}
					box.Children(result)
				} else {
					result()
				}
			}
		})
	}
	switch r.Kind {
	case fuseArea, fuseTerm:
		a.fuseActionEditor(c, k, r)
	case fuseAnswer:
		a.fuseNotePicker(c, k, r)
	case fuseMemory:
		fuseEditorCard(c, k, "where", func() {
			ui.Row(c).FillWidth().Children(func() { fuseAreaHeading(c, k, tr("确认后存入笔记分组")) })
			formSelect(c, k, "pick-section", a.sectionName(r.Section), 0, func(m *ui.Menu) {
				for _, g := range a.store.Sections() {
					if g.ID != store.SectionClipboard && m.Item(sectionName(g)).Chosen() {
						r.Section = g.ID
					}
				}
			})
			fuseTip(c, k, trAs("选中你的约定，例如「以后发版只加修订号」", "Select your convention, such as “Only bump the patch version”"))
		})
	case fuseCarry:
		fuseEditorCard(c, k, "where", func() {
			ui.Row(c).FillWidth().Children(func() { fuseAreaHeading(c, k, tr("切换到哪个窗口时提示")) })
			choices := 0
			for _, s := range f.slots {
				if s.Bundle == f.cur.Bundle || !isFuseAI(s.Bundle) {
					continue
				}
				choices++
				if fuseCheckLine(c, k, "carry-"+itoa(int(s.ID)), s.App+"  ·  "+clipRunes(s.Title, 29), s == t.carryTo) {
					t.carryTo = s
				}
			}
			if choices == 0 {
				fuseTip(c, k, tr("请先通过左侧「＋」加入另一个 AI 客户端。"))
			}
			if r.Area.W > 0 {
				fuseTip(c, k, trAs("只从框内识别新增的进度行，切换后再确认。", "Check this area for new progress. Review after switching."))
			} else {
				fuseTip(c, k, trAs("切到另一个 AI 时带上进度", "Bring progress along when you switch AI"))
			}
		})
	}
}

func (a *app) fuseRuleFooter(c *ui.Context, k tokens, r *store.FusionRule) {
	f := a.fuse
	t := &f.tools
	if t.reviewDraft {
		fuseTip(c, k, trAs("已恢复草稿，请核对范围和动作。", "Review the areas and actions in this draft."))
		if fuseConfirm(c, k, trAs("已核对，继续设置", "Reviewed, continue")) {
			t.reviewDraft = false
		}
		return
	}
	if t.deleting != nil {
		a.fuseDeleteConfirm(c, k)
		return
	}
	if (r.Kind == fuseArea || r.Kind == fuseTerm) && t.editID != "" {
		ui.Row(c).FillWidth().AlignItems(ui.Center).Gap(8).Children(func() {
			ui.Column(c).Grow(1).Basis(0).Children(func() { a.fuseSaveControls(c, k, r) })
			if a.iconButton(c, k, "trash-2", 26, 14, tr("删除规则")) {
				a.fuseAskDelete()
			}
		})
		return
	}
	a.fuseSaveControls(c, k, r)
}

func (a *app) fuseSaveControls(c *ui.Context, k tokens, r *store.FusionRule) {
	t := &a.fuse.tools
	if t.notePick != nil && fuseTakesText(r.Action) {
		fuseTip(c, k, trAs("请先选择笔记或取消引用", "Choose a note or cancel the picker first"))
		return
	}
	if r.Kind == fuseArea && r.Area.W == 0 && !directTerminal(*r) {
		if fuseConfirm(c, k, trAs("框选区域", "Select an area")) {
			a.fuseStartPick(*r, nil)
		}
		return
	}
	if fuseNeedsTarget(r.Action) {
		if t.checking != nil && ottyWrite(*r) {
			ui.Row(c).FillWidth().AlignItems(ui.Center).Gap(6).Children(func() {
				licon(c, "mouse-pointer-click", 15, fuseBlue(k))
				label := trAs("请点击左侧 Otty 窗格", "Click the Otty pane")
				if !t.checking.awaitOtty {
					label = trAs("正在核对窗格…", "Checking pane…")
				}
				text(c, label, 12, 18, 550, fuseBlue(k)).Grow(1)
				if linkButton(c, k, "cancel-otty", trAs("取消选择", "Cancel")) {
					t.checking = nil
					a.fuseToolsRepaint()
				}
			})
			return
		}
		if t.checking != nil {
			fuseTip(c, k, trAs("正在核对目标，完成后即可保存", "Checking target before saving…"))
			return
		}
		if ottyWrite(*r) && (!ottyTarget(macos.FusionWebTarget(r.Web)) || t.webIssue != "") {
			if fuseConfirm(c, k, trAs("选择写入窗格", "Choose input pane")) {
				a.bindOtty(r)
			}
			return
		}
		if fuseWrites(r.Action) && !fuseInputTarget(r.Bundle, macos.FusionWebTarget(r.Web)) {
			if fuseConfirm(c, k, trAs("选取输入框", "Pick text field")) {
				a.fuseBeginPick(*r, nil, "web")
			}
			return
		}
		if fuseMouse(r.Action) && !macos.FusionWebTarget(r.Web).ValidPointer(fuseBrowser(r.Bundle)) {
			if fuseConfirm(c, k, trAs("选取点击位置", "Pick click location")) {
				a.fuseBeginPick(*r, nil, "web")
			}
			return
		}
		if fuseWebAction(r.Action) && (r.Web.Role == "" || r.Web.Role != fuseWebPoint && r.Action != fuseWebClick && !macos.FusionWebTarget(r.Web).Editable()) {
			label := trAs("选取网页目标", "Choose a target")
			if r.Action != fuseWebClick {
				label = trAs("选取输入框或地址栏", "Choose field or address bar")
			}
			if fuseConfirm(c, k, label) {
				a.fuseBeginPick(*r, nil, "web")
			}
			return
		}
		if t.webIssue != "" && r.Web.Role != fuseWebPoint {
			ui.Row(c).AlignItems(ui.Center).Gap(6).Children(func() {
				text(c, trAs("新位置未通过核对", "Target not verified"), 11, 16, 500, k.amberText).Grow(1)
				if linkButton(c, k, "keep-target", trAs("继续使用原目标", "Keep original target")) {
					t.webIssue = ""
				}
			})
			return
		}
	}
	if r.Kind == fuseArea {
		when := trAs("窗口在最前面时才监听", "Listens only while the window is in front")
		if directTerminal(*r) && r.Bundle == fuseAlma {
			when = trAs("Alma 是当前窗口时监听", "Listens while Alma is the current window")
		}
		fuseTip(c, k, when)
	}
	var draft *store.Note
	label := tr("保存并启用")
	if r.Kind == fuseAnswer && t.answer.source == 0 {
		draft = t.answer.note()
		label = trAs("保存笔记并启用规则", "Save note and enable rule")
	}
	var start, saveOnly bool
	if r.Kind == fuseTerm || r.Kind == fuseArea {
		label = tr("开始监听")
		if fuseNeedsTarget(r.Action) || r.Next != "" || len(t.plan) > 1 {
			label = trAs("启用一次", "Enable once")
		} else if t.runs[r.ID] != nil {
			label = trAs("更新并继续监听", "Update and resume")
		}
		ui.Row(c).FillWidth().AlignItems(ui.Center).Gap(8).Children(func() {
			pointOnly := fuseWebAction(r.Action) && r.Web.Role == fuseWebPoint || slices.ContainsFunc(t.plan, func(s fusePlanStep) bool { return fuseWebAction(s.rule.Action) && s.rule.Web.Role == fuseWebPoint })
			if !pointOnly && r.Kind == fuseArea && (t.runs[r.ID] == nil || t.runs[r.ID].flow != nil && t.runs[r.ID].flow.stopped.Load()) {
				saveOnly = linkButton(c, k, "save-preset", trAs("仅保存", "Save only"))
			}
			if pointOnly {
				text(c, trAs("有位置待核对，暂不能启用", "Verify point to enable"), 11, 16, 500, k.amberText).Grow(1).Basis(0)
				saveOnly = button(c, stok(c), trAs("仅保存", "Save only"))
			} else {
				ui.Column(c).Grow(1).Basis(0).Children(func() { start = fuseConfirm(c, k, label) })
			}
		})
	} else {
		start = fuseConfirm(c, k, label)
	}
	if start || saveOnly {

		if len(t.plan) > 0 {
			if err := a.fuseCommitPlan(saveOnly); err != nil {
				if !t.planLocked() {
					for i, issue := range a.fusePlanIssues() {
						if issue != "" && !(saveOnly && t.plan[i].rule.Web.Role == fuseWebPoint) {
							if i != t.planIndex() {
								a.fusePlanSelect(i)
							}
							break
						}
					}
				}
				a.showHUD("warn", err.Error())
			}
			return
		}
		run, err := a.fuseBuildRun(*r, t.carryTo, draft, a.store.Settings().FusionRules, saveOnly)
		if err != nil {
			a.showHUD("warn", tr(err.Error()))
			return
		}
		if saveOnly {
			saved, err := a.store.SaveFusionRule(run.rule, nil)
			if err != nil {
				a.showHUD("warn", tr("规则保存失败"))
				return
			}
			run.rule = saved
			a.fuseKeepPaused(run)
			t.clearEditor()
			a.fuseToolsRepaint()
			return
		}
		if err = a.fuseSaveRun(run, draft); err != nil {
			if err == store.ErrFusionNote {
				a.showHUD("warn", tr(err.Error()))
			} else {
				a.showHUD("warn", tr("规则保存失败"))
			}
			return
		}
	}
	if r.Kind != fuseTerm && r.Kind != fuseArea && r.ID != "" && wideButton(c, stok(c), "trash-2", tr("删除规则")) {
		a.fuseAskDelete()
	}
}

func (a *app) fuseNoteChoices(c *ui.Context, k tokens, r *store.FusionRule) string {
	t := &a.fuse.tools
	picked := ""
	folder := ""
	if r.Kind == fuseArea {
		folder = a.fuseFolder(r.Bundle)
		if folder != "" {
			ui.Row(c).AlignItems(ui.Center).Children(func() {
				if t.answer.source == 2 {
					if linkButton(c, k, "bound-only", trAs("返回 ", "Back to ")+a.sectionName(folder)) {
						t.answer.source = 1
					}
					folder = ""
				} else {
					text(c, a.sectionName(folder), 12, 17, 550, k.fg).Grow(1).SingleLine()
					if linkButton(c, k, "all-notes", trAs("全部笔记", "All notes")) {
						t.answer.source = 2
					}
				}
			})
		}
	}
	placeholder := tr("搜索笔记标题或内容")
	search := formInput(c, k, &t.query, placeholder).Label(placeholder)
	if d := t.notePick; d != nil && d.reveal {
		search.ScrollIntoView(ui.ScrollIntoViewOptions{Block: ui.ScrollCenter})
		d.reveal = false
	}
	hits := 0
	query := strings.ToLower(strings.TrimSpace(t.query))
	groups := map[string]string{}
	for _, g := range a.store.Sections() {
		if !g.Blur && g.ID != store.SectionClipboard {
			groups[g.ID] = sectionName(g)
		}
	}
	for _, note := range a.store.Notes() {
		if folder != "" && note.Section != folder || groups[note.Section] == "" || !fuseVariableNoteOK(note) {
			continue
		}
		if query != "" && !strings.Contains(strings.ToLower(note.Title+" "+note.Text), query) {
			continue
		}
		hint := groups[note.Section]
		if folder != "" {
			hint = ""
		}
		if fuseToolRow(c, k, "pick-"+note.ID, "notebook-pen", fuseNoteName(note), hint) {
			picked = note.ID
		}
		hits++
		if hits == 10 {
			break
		}
	}
	if hits == 0 {
		fuseTip(c, k, tr("没有匹配的文字笔记。模糊笔记和剪贴内容不参与。"))
	}
	if hits == 10 {
		fuseTip(c, k, tr("显示前 10 篇，请搜索以缩小范围。"))
	}
	return picked
}

func (a *app) fuseNotePicker(c *ui.Context, k tokens, r *store.FusionRule) {
	t := &a.fuse.tools
	fuseEditorCard(c, k, "source", func() {
		d := &t.answer
		if r.Kind == fuseAnswer {
			ui.Row(c).FillWidth().Children(func() { fuseAreaHeading(c, k, trAs("补全内容", "Replies")) })
		}
		if r.Kind == fuseAnswer && segmented(c, k, &d.source, "新建笔记", "已有笔记") {
			r.Note, r.Rows, r.Digest = "", nil, ""
			t.query = ""
		}
		if r.Kind == fuseAnswer && d.source == 0 {
			ui.Row(c).Gap(6).AlignItems(ui.Center).Children(func() {
				text(c, tr("保存到"), 11, 16, 400, k.muted)
				ui.Column(c).Grow(1).Basis(0).Children(func() {
					label := trAs("选择分组", "Select group")
					if a.fuseSectionOK(d.section) && !a.sectionBlurred(d.section) {
						label = a.sectionName(d.section)
					}
					formSelect(c, k, "answer-group", label, 0, func(m *ui.Menu) {
						for _, g := range a.store.Sections() {
							if !g.Blur && g.ID != store.SectionClipboard && m.Item(sectionName(g)).Chosen() {
								d.section = g.ID
							}
						}
					})
				})
			})
			if fuseAnswerText(c, k, &d.body, trAs("写下希望补全的内容，每行一条", "Write one reply per line")) {
				r.Rows, r.Digest = nil, ""
			}
			if strings.TrimSpace(d.body) != "" {
				fuseAnswerRows(c, k, r, *d.note())
			}
			return
		}
		n, found := a.store.Note(r.Note)
		if !found || n.Blur || a.sectionBlurred(n.Section) || n.Section == store.SectionClipboard {
			if id := a.fuseNoteChoices(c, k, r); id != "" {
				r.Note, r.Digest, r.Rows = id, "", nil
			}
			return
		}
		ui.Row(c).AlignItems(ui.Center).Gap(6).Children(func() {
			text(c, fuseNoteName(n), 12, 18, 550, k.fg).SingleLine().Grow(1).Basis(0)
			if button(c, stok(c), tr("换笔记")) {
				r.Note = ""
				r.Rows = nil
				r.Digest = ""
				t.query = ""
			}
		})
		if _, sum := fuseNoteLines(n, r.Rows); r.Digest != "" && sum != r.Digest {
			r.Rows = nil
			r.Digest = ""
			t.feedback = tr("原文已变化，请重新勾选允许使用的行")
		}
		fuseAnswerRows(c, k, r, n)
	})
}

func fuseAnswerRows(c *ui.Context, k tokens, r *store.FusionRule, n store.Note) {
	lines := strings.Split(n.Text, "\n")
	if n.ID != "" {
		fuseTip(c, k, trn("允许取用 %d 行，新行不会自动加入", len(r.Rows)))
	} else if len(lines) > 1 {
		fuseTip(c, k, trAs("勾选这条规则可以使用的行", "Select the lines this rule can use"))
	}
	for j, line := range lines {
		if strings.TrimSpace(line) == "" {
			continue
		}
		idx := slices.Index(r.Rows, j)
		if n.ID == "" && len(lines) == 1 {
			line = trAs("允许取用上面这一行", "Allow this line")
		}
		if fuseCheckLine(c, k, "line-"+itoa(j), line, idx >= 0) {
			if idx >= 0 {
				r.Rows = slices.Delete(r.Rows, idx, idx+1)
			} else {
				r.Rows = append(r.Rows, j)
				slices.Sort(r.Rows)
			}
			_, r.Digest = fuseNoteLines(n, r.Rows)
		}
	}
}
