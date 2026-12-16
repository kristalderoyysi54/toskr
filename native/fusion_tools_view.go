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
	s := stok(c)
	back := t.examples || t.edit != nil || t.creating || t.showHistory
	var closeTools, full bool
	ui.Row(c).Height(42).Padding(0, 11).Gap(6).AlignItems(ui.Center).Children(func() {
		if back {
			backLabel := tr("返回融合工具")
			if t.binding != nil && !t.binding.fromHome || t.simulation != nil || t.matchDraft != nil && !t.matchDraft.fromHome || t.examples && t.edit != nil {
				backLabel = trAs("返回编辑", "Back to editor")
			}
			if b := t.binding; b != nil && (b.selected != nil || b.manual) {
				backLabel = trAs("返回终端列表", "Back to terminals")
			}
			closeTools = a.iconButton(c, k, "chevron-left", 23, 14, backLabel)
		} else {
			licon(c, "blend", 17, s.primary)
		}
		label := tr("当前融合")
		if d := t.matchDraft; d != nil {
			label = []string{trAs("简单匹配", "Simple match"), trAs("AI 写条件", "AI condition"), trAs("提取变量", "Extract value"), trAs("AI 生成", "AI generator")}[d.mode]
		} else if t.binding != nil {
			label = trAs("绑定终端", "Bind terminal")
		} else if t.examples {
			label = trAs("规则实例", "Rule examples")
		} else if t.simulation != nil {
			label = trAs("流程试跑", "Test flow")
		} else if t.edit != nil {
			label = fuseKindName(t.edit.Kind)
		} else if t.showHistory {
			label = trAs("执行记录", "History")
		} else if t.creating {
			label = tr("新建规则")
		}
		a.fusePanelHeading(text(c, label, 13, 18, 600, k.fg).Grow(1).SingleLine())
		full = actionButton(c, k, s, "arrow-up-right", trAs("打开 Toskr", "Open Toskr"), back, false)
		if a.iconButton(c, k, "chevrons-right", 22, 14, tr("收起")) {
			back = false
			closeTools = true
		}
	})
	ui.Row(c).Padding(0, 14, 10, 14).Gap(6).AlignItems(ui.Center).Children(func() {
		if img := a.appIcon(f.cur.Bundle); img != nil {
			ui.Image(c, img).Size(16, 16)
		}
		text(c, f.cur.App, 12, 17, 550, k.fg).SingleLine()
		text(c, clipRunes(f.cur.Title, 42), 11, 16, 400, k.muted).Grow(1).Basis(0).SingleLine()
		if t.examples || t.binding != nil || t.matchDraft != nil {
			return
		}
		if !t.showHistory && t.deleting == nil && t.simulation == nil && t.checking == nil && (t.edit == nil || t.edit.Kind == fuseArea) && !slices.Contains(a.store.Settings().ExcludedApps, f.cur.Bundle) {
			if t.webIssue == "" && fuseAreaLink(c, k, "ai-flow", "sparkles", trAs("AI 生成", "AI generator")) {
				fromHome := t.edit == nil
				if fromHome {
					a.fuseRuleEdit(store.FusionRule{Kind: fuseArea})
				}
				t.startMatch(&fuseMatchDraft{mode: matchFlow, prompt: t.flowPrompt, notes: slices.Clone(t.flowNotes), fromHome: fromHome})
				return
			}
			if fuseAreaLink(c, k, "examples", "file-text", trAs("实例", "Examples")) {
				t.newFolder = nil
				t.examples = true
			}
		}
		if r := t.edit; t.simulation == nil && r != nil && r.Kind == fuseArea && r.ID == "" {
			a.fusePresetMenu(c, k, r)
		}
		if !back && linkButton(c, k, "flow-history", trAs("执行记录", "History")) {
			t.newFolder = nil
			t.showHistory = true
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
	case t.creating || t.showHistory:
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
		gap := float32(10)
		if t.edit != nil {
			gap = 6
			if _, h := c.Size(); t.edit.Kind == fuseArea && h >= 560 {
				gap = 10
			}
		}
		ui.Column(c).FillWidth().Padding(0, 11, 14, 11).Gap(gap).Children(func() {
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
			if t.showHistory {
				a.fuseHistoryView(c, k)
				return
			}
			if t.creating {
				a.fuseStartRules(c, k)
				return
			}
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
	if r := t.edit; t.simulation == nil && r != nil && (r.Kind == fuseArea || r.Kind == fuseTerm) {
		ui.Column(c).FillWidth().Padding(7, 11, 10, 11).Children(func() {
			if t.flowPrompt != "" && t.deleting == nil && a.fuseFlowCorrection(c, k, issues) {
				return
			}
			a.fuseRuleFooter(c, k, r)
		})
	}
}

func (a *app) fuseStartArea() {
	a.fuseRuleEdit(store.FusionRule{Kind: fuseArea})
	a.fuseStartPick(*a.fuse.tools.edit, nil)
}

func (a *app) fuseStartRules(c *ui.Context, k tokens) {
	todayCard(c, k, "start", func() {
		ui.Column(c).FillWidth().Gap(10).Padding(4, 2).Children(func() {
			ui.Row(c).Gap(7).AlignItems(ui.Center).Children(func() {
				fuseAreaHeading(c, k, "scan-text", fuseKindName(fuseArea))
			})
			text(c, trAs("指定关键词或画面变化，触发提醒或自动操作。", "Get an alert or run an action when text matches or the view changes."), 12, 18, 400, k.muted).Wrap()
			if fuseConfirm(c, k, trAs("框选监听区域", "Select an area")) {
				a.fuseStartArea()
			}
			a.terminalLink(c, k)
		})
	})
	fuseTip(c, k, tr("规则保存在本机。移除窗口或退出融合后停止监听，下次需手动启用。"))
}

func (a *app) fuseRuleCard(c *ui.Context, k tokens, rule store.FusionRule) {
	f := a.fuse
	t := &f.tools
	r := t.runs[rule.ID]
	todayCard(c, k, "rule-"+rule.ID, func() {
		ui.Row(c).Gap(7).AlignItems(ui.Center).Children(func() {
			col := k.muted
			if r != nil {
				col = k.ok
				if !r.primed || r.issue != "" {
					col = k.amberText
				}
			}
			ui.Box(c).Size(7, 7).Radius(4).Background(col)
			text(c, a.fuseAreaPrefix(rule)+fuseKindName(rule.Kind), 13, 18, 600, k.fg).Grow(1).SingleLine()
			if rule.Kind == fuseTerm && rule.Bundle == fuseAlma {
				if linkButton(c, k, "convert-area-"+rule.ID, trAs("改为区域提醒", "Use area")) {
					a.fuseRuleEdit(rule)
				}
			} else if a.iconButton(c, k, "pencil", 25, 14, tr("编辑规则")) {
				a.fuseRuleEdit(rule)
			}
			if rule.Kind != fuseTerm || r != nil {
				a.fuseRuleControl(c, k, rule, r)
			}
		})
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
		text(c, clipRunes(info, 85), 12, 17, 400, k.fg)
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
		case !r.primed:
			fuseTip(c, k, tr("正在连接，仅检查启用后的新内容"))
		case rule.Kind == fuseTerm:
			if r.poll {
				fuseTip(c, k, trAs("兼容模式 · 快速滚动可能漏报", "Compatibility mode · Fast output may be missed")+" · "+t.interval().String())
			} else {
				fuseTip(c, k, trAs("实时监听 · 不执行命令", "Live · No commands"))
			}
		case rule.Kind == fuseCarry && r.pending != nil:
			fuseTip(c, k, tr("已准备好选文，切换后可确认带入"))
		case rule.Area.W > 0:
			fuseTip(c, k, f.scanDetail(r))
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
		return !r.pending.failed && (r.rule.Action == fuseReply || r.rule.Action == fuseText)
	default:
		return true
	}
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
		if r.event != nil {
			r.event.bark.view(c, k)
		}
		if !confirm {
			if p.excerpt != "" {
				p.fuseMatch.view(c, k, r.rule.Kind == fuseTerm).FontSize(14).FixedLineHeight(21)
			}
			ui.Row(c).FillWidth().Gap(5).AlignItems(ui.Center).Children(func() {
				if p.result != "" {
					col := k.muted
					if p.failed {
						col = k.danger
					} else if r.waitingResult() || r.flow != nil && r.flow.busy {
						licon(c, "clock", 14, k.amberText)
					} else {
						licon(c, "check", 14, k.ok)
					}
					text(c, p.result, 12, 17, 450, col).Grow(1).Basis(0).Wrap()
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
						a.showHUD("ok", msg)
					} else {
						a.showHUD("warn", msg)
					}
					a.fuseToolsRepaint()
				})
			}
			if button(c, stok(c), tr("仅复制")) {
				core.WriteOwn(a.sys, []macos.Item{{macos.TypeString: []byte(safe)}})
				a.showHUD("ok", tr("已复制，未发送"))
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
		fuseEditorCard(c, k, r, "condition", func() {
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
				if r.Kind == fuseArea {
					fuseAreaHeading(c, k, "list-filter", tr("匹配条件"))
				} else {
					text(c, tr("匹配条件"), 12, 18, 550, k.fg).Grow(1)
				}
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
					text(c, trAs("变化后两帧一致才触发，避开光标和动画", "Wait for two stable frames. Avoid cursors and animation."), 11, 16, 400, k.muted).Grow(1).Basis(0).Wrap()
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
		if r.Area.W > 0 {
			fuseTip(c, k, trAs("只匹配框内的新问句，确认后填入勾选行。", "Check new questions in the area. Confirm to fill selected lines."))
		} else {
			fuseTip(c, k, trAs("匹配新问句或选文，确认后填入。", "Review before filling a reply."))
		}
	case fuseMemory:
		todayCard(c, k, "where", func() {
			formField(c, k, tr("确认后存入笔记分组"), func() {
				formSelect(c, k, "pick-section", a.sectionName(r.Section), 0, func(m *ui.Menu) {
					for _, g := range a.store.Sections() {
						if g.ID != store.SectionClipboard && m.Item(sectionName(g)).Chosen() {
							r.Section = g.ID
						}
					}
				})
			})
			fuseTip(c, k, tr("选中自己的话，例如「以后发版只增加修订号」。本机会识别约定词，确认后新增笔记，不覆盖旧内容。"))
		})
	case fuseCarry:
		todayCard(c, k, "where", func() {
			text(c, tr("切换到哪个窗口时提示"), 12, 18, 550, k.fg)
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
				fuseTip(c, k, trAs("从当前窗口的新内容中识别「已完成、待处理、下一步」。也可自己选中进度，切换后再确认。", "Look for new progress lines in this window, or select a summary. Review it after switching."))
			}
		})
	}
	if r.Kind != fuseTerm && r.Kind != fuseAnswer && r.Kind != fuseArea && t.feedback != "" {
		text(c, t.feedback, 11, 17, 500, k.amberText)
	}
	if r.Kind != fuseTerm && r.Kind != fuseArea {
		a.fuseRuleFooter(c, k, r)
	}
}

func (a *app) fuseRuleFooter(c *ui.Context, k tokens, r *store.FusionRule) {
	f := a.fuse
	t := &f.tools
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
		if fuseConfirm(c, k, trAs("框选监听区域", "Select an area")) {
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
			} else if saveOnly {
				a.showHUD("ok", trAs("流程已保存，尚未监听", "Flow saved without enabling"))
			} else {
				a.showHUD("ok", trAs("已从第一步开始监听", "Listening from step one"))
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
			a.showHUD("ok", trAs("已保存，尚未监听", "Saved without enabling"))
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
		a.showHUD("ok", tr("规则已保存，正在连接"))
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
	todayCard(c, k, "source", func() {
		d := &t.answer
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
