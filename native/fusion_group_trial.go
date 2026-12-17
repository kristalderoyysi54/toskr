package main

import (
	"strings"

	"github.com/egoist/mygo/ui"
	"github.com/toskr/native/internal/store"
)

type fuseGroupTrial struct {
	rules   []store.FusionRule
	line    string
	results []fuseGroupResult
}

type fuseGroupResult struct {
	label, value string
	hit, blocked bool
}

// 独立规则同轮只允许第一次成功复制。只预演手填样例，不调用执行器，也不读剪贴板或检查窗口。
func (a *app) runGroupTrial(g *fuseGroupTrial) {
	line := strings.TrimSpace(g.line)
	if line == "" || strings.ContainsAny(line, "\r\n") {
		g.results = nil
		a.showHUD("info", trAs("请输入一行样例", "Enter one sample line"))
		return
	}
	g.results = make([]fuseGroupResult, len(g.rules))
	parents := fuseParents(a.store.Settings().FusionRules)
	first := 0
	for i, r := range g.rules {
		out := &g.results[i]
		if r.Next != "" || len(parents[r.ID]) > 0 {
			out.label = trAs("关联步骤，请使用流程试跑", "Linked step. Use Test flow.")
			continue
		}
		if r.Change || r.TerminalEvent != "" {
			out.label = trAs("事件触发，跳过文字样例", "Event trigger. Skipped.")
			continue
		}
		re, err := fuseCompile(r)
		if err != nil {
			out.label, out.blocked = tr(err.Error()), true
			continue
		}
		if !fuseHasMatch(re, line) {
			out.label = tr("样例未命中")
			continue
		}
		out.hit = true
		if err := a.fuseCheckAction(r); err != nil {
			out.label, out.blocked = err.Error(), true
			continue
		}
		value, issue := a.fusePreviewValue(r, re, line)
		if issue != "" {
			out.label, out.blocked = issue, true
			continue
		}
		out.value = value
		out.label = trAs("命中 · ", "Match · ") + a.fuseActionName(r)
		if r.Action == fuseCopy || r.Action == fuseReplace {
			if first > 0 {
				out.blocked = true
				out.label = trAs("命中 · 不覆盖第 ", "Match · Keep #") + itoa(first) + trAs(" 条的复制结果", " clipboard value")
			} else {
				first = i + 1
				out.label = trAs("命中 · 预计复制", "Match · Would copy")
			}
		}
	}
}

func (a *app) fuseGroupTrialView(c *ui.Context, k tokens, g *fuseGroupTrial) {
	fuseTip(c, k, trAs("仅用一行样例，假设独立规则同时启用、首次复制成功。调序只影响本次试跑，不执行动作。", "One sample. Assumes independent rules are active and first copy succeeds. Preview order only. No actions run."))
	if formInput(c, k, &g.line, trAs("输入一行新内容", "Enter one line")).Label(trAs("同区样例", "Group sample")).Changed() {
		g.results = nil
	}
	if fuseConfirm(c, k, trAs("试跑全部规则", "Test all rules")) {
		a.runGroupTrial(g)
	}
	move, dest := -1, -1
	for i, r := range g.rules {
		todayCard(c, k, "trial-"+r.ID, func() {
			ui.Row(c).FillWidth().AlignItems(ui.Center).Gap(5).Children(func() {
				text(c, itoa(i+1), 11, 16, 550, k.muted)
				label := fuseCondition(r)
				tipOf(c, text(c, label, 13, 18, 600, k.fg).Grow(1).Basis(0).SingleLine(), label)
				if i > 0 && a.iconButton(c, k, "chevron-up", 22, 14, trAs("试跑时上移", "Move up for test")) {
					move, dest = i, i-1
				}
				if i+1 < len(g.rules) && a.iconButton(c, k, "chevron-down", 22, 14, trAs("试跑时下移", "Move down for test")) {
					move, dest = i, i+1
				}
			})
			text(c, a.fuseActionName(r), 11, 16, 450, k.muted).SingleLine()
			if g.results == nil {
				return
			}
			o := g.results[i]
			ink := k.muted
			if o.blocked {
				ink = k.amberText
			} else if o.hit {
				ink = k.ok
			}
			text(c, o.label, 12, 17, 550, ink).Wrap()
			if o.value != "" {
				text(c, o.value, 12, 17, 400, k.fg).Wrap()
			}
		})
	}
	if move >= 0 {
		g.rules[move], g.rules[dest] = g.rules[dest], g.rules[move]
		if g.results != nil {
			a.runGroupTrial(g)
		}
		a.fuseToolsRepaint()
	}
}
