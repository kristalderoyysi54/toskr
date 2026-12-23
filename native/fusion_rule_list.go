package main

import (
	"slices"

	"github.com/egoist/mygo/ui"
	"github.com/toskr/native/internal/macos"
	"github.com/toskr/native/internal/store"
)

// 只对当前窗口的显示副本分组。读取和执行仍按存储顺序，同区的每条规则也保留原来的框号。
func (f *fusion) ruleGroups(saved []store.FusionRule) [][]store.FusionRule {
	var groups [][]store.FusionRule
	for _, rule := range saved {
		if rule.Bundle != f.cur.Bundle {
			continue
		}
		if r := f.tools.runs[rule.ID]; r != nil && r.source == f.cur {
			rule = r.rule
		} else if p, ok := f.cur.pausedRules[rule.ID]; ok {
			rule = p.rule
		}
		if rule.Kind == fuseArea && (rule.Area.W > 0 || directTerminal(rule)) {
			i := slices.IndexFunc(groups, func(group []store.FusionRule) bool {
				first := group[0]
				return first.Kind == fuseArea && first.Pane == rule.Pane && first.Area == rule.Area && first.Follow == rule.Follow && slices.Equal(first.Exclude, rule.Exclude)
			})
			if i >= 0 {
				groups[i] = append(groups[i], rule)
				continue
			}
		}
		groups = append(groups, []store.FusionRule{rule})
	}
	return groups
}

func (a *app) fuseSavedRules(c *ui.Context, k tokens, saved []store.FusionRule) int {
	f := a.fuse
	groups := f.ruleGroups(saved)
	if len(groups) > 0 {
		ui.Row(c).FillWidth().Gap(5).AlignItems(ui.Center).Children(func() {
			text(c, trAs("规则", "Rules"), 13, 18, 600, k.fg).SingleLine()
			tipOf(c, licon(c, "info", 13, k.muted), trAs("窗口在最前面时才监听；退出融合后停止，下次需手动启用", "Listens only while the window is in front. Stops when you exit Fusion. Turn rules on again next time."))
			ui.Box(c).Grow(1)
			a.terminalLink(c, k)
			if fuseAreaLink(c, k, "new-area", "plus", trAs("新建规则", "New rule")) {
				a.fuseStartArea()
			}
		})
	}
	for _, group := range groups {
		first := group[0]
		if first.Kind != fuseArea {
			a.fuseRuleCard(c, k, first)
			continue
		}
		todayCard(c, k, "area-"+first.ID, func() {
			for _, rule := range group {
				a.fuseAreaRuleRow(c, k, rule)
				ui.Box(c).FillWidth().Height(1).Background(k.inputBorder.Alpha(.6))
			}
			ui.Row(c).Gap(7).AlignItems(ui.Center).Children(func() {
				if directTerminal(first) {
					licon(c, "text-cursor-input", 16, fuseBlue(k))
				} else {
					fuseScopeThumb(c, k, first, false)
				}
				ui.Column(c).Grow(1).Basis(0).Children(func() {
					if len(group) > 1 {
						title := trAs("监听区域", "Watch area") + " · " + itoa(len(group)) + trAs(" 条", " rules")
						text(c, title, 12, 17, 550, k.fg).SingleLine()
					}
					info := areaSize(scopeBox(macos.Rect(first.Area), f.markFrame()))
					if directTerminal(first) {
						info = paneName(first)
					}
					if first.Follow {
						info = trAs("跟随面板", "Follow panel")
					}
					if len(first.Exclude) > 0 {
						info += trAs(" · 排除 ", " · Skip ") + itoa(len(first.Exclude))
					}
					tipOf(c, text(c, info, 11, 15, 400, k.muted).SingleLine(), info)
				})
				i := slices.IndexFunc(group, func(rule store.FusionRule) bool {
					run := f.runHere(rule.ID)
					return run == nil || run.source == f.cur
				})
				label := trAs("同区加规则", "Add rule here")
				if directTerminal(first) {
					label = trAs("同窗加规则", "Add to pane")
				}
				ui.Column(c).AlignItems(ui.End).Children(func() {
					if len(group) > 1 && fuseAreaLink(c, k, "trial-area-"+first.ID, "play", trAs("一起试跑", "Test together")) {
						f.tools.groupTrial = &fuseGroupTrial{saved: group, rules: slices.Clone(group)}
						a.fuseToolsRepaint()
					}
					if i >= 0 && (first.Area.W > 0 || directTerminal(first)) && fuseAreaLink(c, k, "add-area-"+first.ID, "plus", label) {
						a.fuseAddAreaRule(group[i])
					}
				})
			})
		})
	}
	return len(groups)
}

// fuseRuleLink：规则的启停操作，文字链接样式，能用 Tab 走到（规则行里它只在悬停或键盘焦点进来时出现）。
func fuseRuleLink(c *ui.Context, k tokens, key, label string) bool {
	b := ui.Row(c).Padding(2, 6).Radius(rr(6)).Key(key).Role(ui.RoleButton).Label(label).Focusable()
	col := hoverLink(b, k)
	b.Children(func() { text(c, label, 11, 16, 500, col).SingleLine() })
	return b.Clicked()
}

func (a *app) fuseRuleControl(c *ui.Context, k tokens, rule store.FusionRule, r *fuseRunState) {
	switch {
	case r == nil:
		if fuseRuleLink(c, k, "resume-"+rule.ID, tr("启用")) {
			a.fuseResumeRule(rule)
		}
	case r.source != a.fuse.cur:
		return
	case r.flow != nil && r.flow.stopped.Load():
		if r.flow.steps[0] == r && fuseRuleLink(c, k, "rerun-"+rule.ID, trAs("再运行", "Run again")) {
			a.fuseResumeRule(rule)
		}
	default:
		label := tr("暂停")
		if r.panelLost {
			label = trAs("停止", "Stop")
		}
		if fuseRuleLink(c, k, "pause-"+rule.ID, label) {
			a.fusePauseRule(r)
		}
	}
}

func (a *app) fuseAreaRuleRow(c *ui.Context, k tokens, rule store.FusionRule) {
	f := a.fuse
	r := f.runHere(rule.ID)
	state := f.ruleState(k, r)
	if r == nil {
		state = f.idleState(k, rule.ID)
	}
	linked := r != nil && r.source == f.cur && r.flow != nil && len(r.flow.steps) > 1
	issue := ""
	if r != nil && r.source == f.cur && !linked {
		issue = r.issue
	}
	if r == nil && fuseWebAction(rule.Action) && rule.Web.Role == fuseWebPoint {
		state = fuseRuleState{trAs("待核对", "Verify"), trAs("启用前请核对网页控件", "Verify the target before enabling"), k.amberText}
		issue = state.detail
	}
	// 状态只用行首的点表示；暂停、调整、编辑在指针停在这一行或键盘焦点进来时才出现。
	row := ui.Column(c).Key("rule-" + rule.ID).FillWidth().Gap(1)
	show := row.Hovered() || row.FocusWithin()
	row.Children(func() {
		ui.Row(c).AlignItems(ui.Center).Gap(6).Children(func() {
			state.dot(c, r)
			// 编号和外框上监听框的「1 · 正在监听」对应，留作灰字。
			if n := a.fuseAreaNumber(rule); n != "" {
				tipOf(c, text(c, "#"+n, 11, 16, 500, k.muted).SingleLine(), trAs("监听框编号 ", "Marker ")+n)
			}
			if rule.Regex && !rule.Change {
				tipOf(c, text(c, ".*", 12, 16, 600, fuseBlue(k)), tr("正则表达式"))
			}
			label := fuseCondition(rule)
			tipOf(c, text(c, label, 13, 18, 600, k.fg).SingleLine().Grow(1).Basis(0), label)
			ops := ui.Row(c).AlignItems(ui.Center).Gap(2).Key("rule-ops-" + rule.ID)
			if !show {
				ops.Opacity(0)
			}
			ops.Children(func() {
				if r != nil && r.source == f.cur && r.flow == nil && !directTerminal(rule) {
					title := trAs("调整范围", "Adjust area")
					if r.panelLost {
						title = trAs("重新吸附", "Reselect")
					}
					if a.iconButtonElement(c, k, "focus", 24, 14, title).Focusable().Clicked() {
						a.fuseStartPick(rule, r)
					}
				}
				if !linked {
					a.fuseRuleControl(c, k, rule, r)
				}
				if a.iconButtonElement(c, k, "pencil", 24, 14, tr("编辑规则")).Focusable().Clicked() {
					if linked {
						a.fuseEditRunStep(r)
					} else {
						a.fuseRuleEdit(rule)
					}
				}
			})
		})
		ui.Row(c).AlignItems(ui.Center).Gap(5).Padding(0, 0, 0, 13).Children(func() {
			licon(c, "arrow-right", 13, k.muted)
			name := a.fuseActionName(rule)
			tipOf(c, text(c, name, 12, 16, 450, k.muted).Shrink(1).SingleLine(), name)
			if r != nil && r.source == f.cur && r.scanning() {
				tipOf(c, licon(c, "scan-text", 12, k.muted), trAs("靠截图识别，监听时菜单栏会亮紫点；画面只在本机识别，不保存", "Reads screenshots, so the menu bar shows a purple dot while listening. Recognized on this Mac and never saved."))
			}
			if r != nil && r.source == f.cur && r.readsNothing() {
				text(c, trAs("· 框里没读到文字", "· No text in the area"), 11, 16, 450, k.muted).SingleLine().Shrink(0)
			}
			ui.Box(c).Grow(1)
			if r != nil && (show || r.showDecisions) && fuseRuleLink(c, k, "checks-"+rule.ID, trAs("最近判断", "Recent checks")) {
				r.showDecisions = !r.showDecisions
			}
			if r != nil && r.source == f.cur && r.pending != nil && (r.pending.outcome != "" || r.pending.failed) {
				state.badge(c)
			}
		})
		r.decisionView(c, k)
		if !linked && rule.Next != "" {
			fuseTip(c, k, a.fuseNextLabel(rule))
		}
		if issue != "" {
			text(c, issue, 11, 16, 500, k.amberText).Wrap()
		}
	})
}
