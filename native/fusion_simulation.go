package main

import (
	"strings"
	"time"

	"github.com/egoist/mygo/ui"
)

// 只保留当前编辑会话的样例和预演结果，不创建监听、执行事件或外部输入。
type fuseSimulation struct {
	results []fuseSimResult
}

type fuseSimResult struct {
	value, issue string
}

func (a *app) fuseSimulate() []fuseSimResult {
	t := &a.fuse.tools
	steps, issues := a.fuseCheckPlan()
	results := make([]fuseSimResult, len(steps))
	for i, step := range steps {
		out, sample := &results[i], t.plan[i]
		if issues[i] != "" {
			out.issue = issues[i]
			return results[:i+1]
		}
		r := step.rule
		line := strings.TrimSpace(sample.sample)
		switch {
		case r.TerminalEvent != "":
			line = fuseCondition(r)
			if sample.unchanged {
				out.issue = trAs("事件未发生", "Event did not occur")
			}
		case r.Change:
			line = ""
			if sample.unchanged {
				out.issue = trAs("画面未变化", "No visual change")
			}
		case line == "":
			out.issue = trAs("缺少样例", "Missing sample")
		case !fuseHasMatch(step.re, line):
			out.issue = tr("样例未命中")
		}
		if out.issue == "" {
			out.value, out.issue = a.fusePreviewValue(r, step.re, line)
		}
		if out.issue == "" && r.Confirm {
			yes, no := fuseReceiptCounts(r, fuseLines(sample.result))
			switch {
			case no > 0:
				out.issue = trAs("回执失败", "Failed result")
			case yes == 0:
				out.issue = trAs("未匹配成功提示", "No success message")
			}
		}
		if out.issue != "" {
			return results[:i+1]
		}
	}
	return results
}

func (sim *fuseSimulation) input(c *ui.Context, k tokens, value *string, title, hint, label string) {
	ui.Row(c).FillWidth().AlignItems(ui.Center).Gap(6).Children(func() {
		text(c, title, 11, 16, 500, k.muted).Width(textW(c, trAs("样例", "Sample"), 11, 500) + 1)
		ui.Column(c).Grow(1).Basis(0).Children(func() {
			if formInput(c, k, value, hint).Label(label).Changed() {
				sim.results = nil
			}
		})
	})
}

func (a *app) fuseSimulationView(c *ui.Context, k tokens) {
	t := &a.fuse.tools
	sim := t.simulation
	edit := -1
	ui.Row(c).Padding(0, 14, 7, 14).Gap(5).AlignItems(ui.Center).Children(func() {
		licon(c, "shield-check", 14, fuseBlue(k))
		text(c, trAs("仅用样例模拟，不读取窗口或执行动作。", "Samples only. No window access or actions."), 11, 16, 450, k.muted).Grow(1).Wrap()
	})
	ui.Scroll(c).Grow(1).Basis(0).FillWidth().Scrollbars(false).Key("sim-steps").Children(func() {
		ui.Column(c).FillWidth().Padding(0, 11, 8, 11).Gap(7).Children(func() {
			for i := range t.plan {
				s := &t.plan[i]
				r := *s.rule
				n := itoa(i + 1)
				state := fuseRuleState{ink: fuseBlue(k)}
				var out fuseSimResult
				if sim.results != nil {
					if i >= len(sim.results) {
						state = fuseRuleState{trAs("未试跑", "Skipped"), "", k.muted}
					} else {
						out = sim.results[i]
						state = fuseRuleState{trAs("通过", "Pass"), "", k.ok}
						if out.issue != "" {
							state = fuseRuleState{trAs("中断", "Stopped"), out.issue, k.danger}
						}
					}
				}
				todayCard(c, k, "sim-"+n, func() {
					ui.Row(c).FillWidth().Height(22).AlignItems(ui.Center).Children(func() {
						if a.fuseStepSummary(c, k, i, len(t.plan), 22, r, state) {
							edit = i
						}
					})
					if r.Change || r.TerminalEvent != "" {
						label := trAs("模拟画面变化并稳定", "Simulate a stable change")
						if r.TerminalEvent != "" {
							label = trAs("模拟事件 · ", "Simulate · ") + fuseCondition(r)
						}
						if fuseCheckLine(c, k, "stable-"+n, label, !s.unchanged) {
							s.unchanged = !s.unchanged
							sim.results = nil
						}
					} else {
						hint := trAs("输入一行新内容", "Enter a new line")
						if !r.Regex {
							hint = trAs("例如 ", "e.g. ") + r.Pattern
						}
						sim.input(c, k, &s.sample, trAs("样例", "Sample"), hint, trAs("第 "+n+" 步样例", "Step "+n+" sample"))
					}
					if r.Confirm && fuseWebAction(r.Action) {
						sim.input(c, k, &s.result, trAs("回执", "Result"), trAs("网页新提示，如 ", "New result, e.g. ")+r.Success, trAs("第 "+n+" 步回执", "Step "+n+" result"))
					}
					if out.value != "" {
						ui.Row(c).AlignItems(ui.Center).Gap(5).Children(func() {
							licon(c, "arrow-right", 13, fuseBlue(k))
							text(c, out.value, 11, 16, 450, k.fg).Grow(1).Basis(0).Wrap()
						})
					}
					if out.issue != "" {
						text(c, out.issue, 11, 16, 500, k.danger).Wrap()
					}
					if validFuseWait(r.WaitSeconds) {
						wait := itoa(int(fuseStepWait(r)/time.Second)) + trAs(" 秒", "s")
						match := wait
						if i == 0 && r.WaitSeconds == 0 {
							match = trAs("不限", "No limit")
						}
						label := trAs("等匹配 ", "Match · ") + match
						if r.Confirm && fuseWebAction(r.Action) {
							label += trAs("  ·  等回执 ", "    Result · ") + wait
						}
						fuseTip(c, k, label)
					}
				})
			}
		})
	})
	ui.Column(c).FillWidth().Padding(6, 11, 10, 11).Gap(6).Children(func() {
		if n := len(sim.results); n > 0 {
			ui.Row(c).FillWidth().AlignItems(ui.Center).Gap(5).Children(func() {
				if sim.results[n-1].issue != "" {
					licon(c, "circle-alert", 14, k.danger)
					text(c, trAs("第 "+itoa(n)+" 步中断", "Stopped at "+itoa(n)), 12, 17, 550, k.danger).Grow(1)
					if linkButton(c, k, "sim-fix", trAs("修改第 "+itoa(n)+" 步", "Edit step "+itoa(n))) {
						edit = n - 1
					}
				} else {
					licon(c, "circle-check", 14, k.ok)
					text(c, trAs("全部通过", "All passed"), 12, 17, 550, k.ok).Grow(1)
					fuseTip(c, k, itoa(n)+" / "+itoa(len(t.plan)))
				}
			})
		}
		label := trAs("开始模拟", "Simulate")
		if sim.results != nil {
			label = trAs("重新模拟", "Run again")
		}
		if fuseConfirm(c, k, label) {
			sim.results = a.fuseSimulate()
			a.fuseToolsRepaint()
		}
	})
	if edit >= 0 {
		t.simulation = nil
		a.fusePlanSelect(edit)
	}
}
