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
			text(c, tr("监听规则"), 13, 18, 600, k.fg).SingleLine()
			tipOf(c, licon(c, "info", 13, k.muted), tr("规则保存在本机。移除窗口或退出融合后停止监听，下次需手动启用。"))
			ui.Box(c).Grow(1)
			a.terminalLink(c, k)
			if fuseAreaLink(c, k, "new-area", "plus", trAs("新建区域提醒", "New area trigger")) {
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
					run := f.tools.runs[rule.ID]
					return run == nil || run.source == f.cur
				})
				label := trAs("同区加规则", "Add rule here")
				if directTerminal(first) {
					label = trAs("同窗加规则", "Add to pane")
				}
				if i >= 0 && (first.Area.W > 0 || directTerminal(first)) && fuseAreaLink(c, k, "add-area-"+first.ID, "plus", label) {
					a.fuseAddAreaRule(group[i])
				}
			})
		})
	}
	return len(groups)
}

func (a *app) fuseRuleControl(c *ui.Context, k tokens, rule store.FusionRule, r *fuseRunState) {
	switch {
	case r == nil:
		if button(c, stok(c), tr("启用")) {
			a.fuseResumeRule(rule)
		}
	case r.source != a.fuse.cur:
		return
	case r.flow != nil && r.flow.stopped.Load():
		if r.flow.steps[0] == r && button(c, stok(c), trAs("再运行", "Run again")) {
			a.fuseResumeRule(rule)
		}
	default:
		label := tr("暂停")
		if r.panelLost {
			label = trAs("停止", "Stop")
		}
		if linkButton(c, k, "pause-"+rule.ID, label) {
			a.fusePauseRule(r)
		}
	}
}

func (a *app) fuseAreaRuleRow(c *ui.Context, k tokens, rule store.FusionRule) {
	f := a.fuse
	r := f.tools.runs[rule.ID]
	state := f.ruleState(k, r)
	if r == nil && fuseWebAction(rule.Action) && rule.Web.Role == fuseWebPoint {
		state = fuseRuleState{trAs("待核对", "Verify"), trAs("启用前请核对网页控件", "Verify the target before enabling"), k.amberText}
	}
	linked := r != nil && r.source == f.cur && r.flow != nil && len(r.flow.steps) > 1
	ui.Column(c).Key("rule-" + rule.ID).FillWidth().Gap(1).Children(func() {
		ui.Row(c).AlignItems(ui.Center).Gap(5).Children(func() {
			if n := a.fuseAreaNumber(rule); n != "" {
				number := ui.Box(c).Height(18).Padding(0, 4).Radius(rr(5)).Background(k.track).Center()
				tipOf(c, number, trAs("监听框编号 ", "Marker ")+n)
				number.Children(func() { text(c, "#"+n, 11, 14, 600, k.muted).SingleLine() })
			}
			if rule.Regex && !rule.Change {
				tipOf(c, text(c, ".*", 12, 16, 600, fuseBlue(k)), tr("正则表达式"))
			}
			label := fuseCondition(rule)
			tipOf(c, text(c, label, 13, 18, 600, k.fg).SingleLine().Grow(1).Basis(0), label)
			state.badge(c)
			if !linked {
				a.fuseRuleControl(c, k, rule, r)
			}
		})
		ui.Row(c).AlignItems(ui.Center).Gap(5).Children(func() {
			licon(c, "arrow-right", 13, k.muted)
			name := a.fuseActionName(rule)
			tipOf(c, text(c, name, 12, 16, 450, k.muted).Grow(1).Basis(0).SingleLine(), name)
			if r != nil && r.source == f.cur && r.flow == nil && !directTerminal(rule) {
				title := trAs("调整范围", "Adjust area")
				if r.panelLost {
					title = trAs("重新吸附", "Reselect")
				}
				if a.iconButton(c, k, "focus", 24, 14, title) {
					a.fuseStartPick(rule, r)
				}
			}
			if a.iconButton(c, k, "pencil", 24, 14, tr("编辑规则")) {
				if linked {
					a.fuseEditRunStep(r)
				} else {
					a.fuseRuleEdit(rule)
				}
			}
		})
		if !linked && rule.Next != "" {
			fuseTip(c, k, a.fuseNextLabel(rule))
		}
		if r != nil && r.source == f.cur && r.issue != "" && !linked {
			text(c, r.issue, 11, 16, 500, k.amberText).Wrap()
		}
	})
}
