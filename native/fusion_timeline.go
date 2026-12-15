package main

import (
	"slices"
	"strings"

	"github.com/egoist/mygo/ui"
	"github.com/toskr/native/internal/store"
)

type fuseRuleState struct {
	label, detail string
	ink           ui.Color
}

func (s fuseRuleState) badge(c *ui.Context) {
	if s.label == "" {
		return
	}
	box := ui.Box(c).Height(18).Padding(0, 6).Center().Radius(rr(6)).Background(s.ink.Alpha(.10))
	if s.detail != "" {
		tipOf(c, box, s.detail)
	}
	box.Children(func() {
		text(c, s.label, 10, 14, 550, s.ink).SingleLine()
	})
}

func (f *fusion) ruleState(k tokens, r *fuseRunState) fuseRuleState {
	if r == nil {
		return fuseRuleState{tr("已暂停"), "", k.muted}
	}
	if r.source != f.cur {
		return fuseRuleState{trAs("其他窗口", "Elsewhere"), tr("在同一应用的另一个窗口运行"), k.muted}
	}
	if q := r.flow; q != nil {
		i := slices.Index(q.steps, r)
		switch {
		case i < q.index:
			return fuseRuleState{trAs("已执行", "Done"), "", k.ok}
		case i > q.index && q.stopped.Load():
			return fuseRuleState{trAs("未执行", "Skipped"), "", k.muted}
		case i > q.index:
			return fuseRuleState{trAs("等待", "Queued"), trAs("等待上一步", "Waiting for previous step"), k.muted}
		case q.stopped.Load():
			// 标为已读会清空 pending，本次执行的结论由步骤事件保留。
			if e := r.event; e != nil && e.done {
				if e.failed {
					return fuseRuleState{trAs("失败", "Failed"), e.status, k.danger}
				}
				return fuseRuleState{trAs("已完成", "Done"), e.status, k.ok}
			}
			return fuseRuleState{trAs("已停止", "Stopped"), "", k.muted}
		case r.waitingResult():
			return fuseRuleState{trAs("等结果", "Verifying"), trAs("等待网页结果", "Awaiting result"), k.amberText}
		case q.busy:
			return fuseRuleState{trAs("执行中", "Running"), "", fuseBlue(k)}
		}
	}
	if r.issue != "" || r.panelLost {
		return fuseRuleState{trAs("需处理", "Check"), r.issue, k.amberText}
	}
	if !r.primed {
		return fuseRuleState{trAs("正在连接", "Connecting"), tr("正在连接，仅检查启用后的新内容"), k.amberText}
	}
	if r.pending != nil && !r.pending.failed && (r.rule.Action == fuseReply || r.rule.Action == fuseText) {
		return fuseRuleState{trAs("待确认", "Review"), "", k.amberText}
	}
	return fuseRuleState{trAs("正在监听", "Listening"), f.scanDetail(r), fuseBlue(k)}
}

func (f *fusion) scanDetail(r *fuseRunState) string {
	method := trAs("辅助功能", "Accessibility")
	if directTerminal(r.rule) {
		if herdrStream(r.rule) && !r.poll {
			return trAs("Herdr · 实时输出流", "Herdr · Live stream")
		}
		if r.rule.TerminalEvent != "" && r.rule.TerminalEvent != termQuiet {
			return trAs("窗格状态轮询", "Pane status polling")
		}
		return trAs("窗格快照", "Pane snapshot")
	}
	if r.rule.Change {
		method = trAs("画面变化", "Visual change")
	} else if r.ocr {
		method = r.ocrName()
	}
	method += " · " + f.tools.interval().String()
	if r.screen.Unchanged {
		method += trAs(" · 画面未变，跳过识别", " · Unchanged, recognition skipped")
	} else {
		method += trAs(" · 自适应采样", " · Adaptive sampling")
	}
	return method
}

// 同一列内的节点上下各画半段线，首尾只连接相邻步骤。
func fuseStepNode(c *ui.Context, k tokens, i, total int, h float32, col ui.Color) {
	ui.Box(c).Size(20, h).Center().Draw(func(p *ui.Painter, b ui.Rect) {
		y := b.Y + b.H/2
		if i > 0 {
			p.Fill(ui.Rect{X: b.X + 9.5, Y: b.Y, W: 1, H: h/2 - 9}, k.muted.Alpha(.42), 0)
		}
		if i+1 < total {
			p.Fill(ui.Rect{X: b.X + 9.5, Y: y + 9, W: 1, H: h/2 - 9}, k.muted.Alpha(.42), 0)
		}
	}).Children(func() {
		ui.Box(c).Size(18, 18).Radius(9).Background(col.Alpha(.14)).Center().Children(func() {
			text(c, itoa(i+1), 11, 14, 600, col)
		})
	})
}

func (a *app) fuseStepSummary(c *ui.Context, k tokens, i, total int, h float32, r store.FusionRule, state fuseRuleState) bool {
	label := strings.TrimSpace(fuseCondition(r))
	if label == "" {
		label = trAs("待设置条件", "Set condition")
	}
	action := a.fuseActionName(r)
	b := ui.Row(c).AlignItems(ui.Center).Gap(5).Grow(1).Basis(0).FillHeight().Key("edit-" + itoa(i)).Role(ui.RoleButton).Label(trAs("编辑步骤 ", "Edit step ") + itoa(i+1))
	b.Children(func() {
		fuseStepNode(c, k, i, total, h, state.ink)
		tipOf(c, text(c, label, 12, 16, 550, k.fg).SingleLine().Grow(1).Basis(0), label)
		licon(c, "arrow-right", 12, k.muted)
		tipOf(c, text(c, action, 11, 15, 500, k.muted).SingleLine().Grow(1).Basis(0), action)
		state.badge(c)
	})
	return b.Clicked()
}

func (a *app) fuseEditRunStep(r *fuseRunState) {
	t := &a.fuse.tools
	a.fuseRuleEdit(r.flow.steps[0].rule)
	for i, s := range t.plan {
		if s.rule.ID == r.rule.ID {
			a.fusePlanSelect(i)
			return
		}
	}
}

// 单独按真实执行顺序绘制一次。保存顺序、分组顺序都可能不同。
func (a *app) fuseLiveFlows(c *ui.Context, k tokens, saved []store.FusionRule) {
	f := a.fuse
	for _, rule := range saved {
		first := f.tools.runs[rule.ID]
		if first == nil || first.source != f.cur || first.flow == nil || first.flow.steps[0] != first || len(first.flow.steps) < 2 {
			continue
		}
		q := first.flow
		todayCard(c, k, "flow-live-"+rule.ID, func() {
			ui.Row(c).AlignItems(ui.Center).Gap(6).Children(func() {
				fuseAreaHeading(c, k, "list-ordered", trAs("执行进度", "Progress")+"  "+itoa(q.index+1)+" / "+itoa(len(q.steps)))
				a.fuseRuleControl(c, k, first.rule, first)
			})
			ui.Column(c).FillWidth().Children(func() {
				for i, step := range q.steps {
					state := f.ruleState(k, step)
					row := ui.Row(c).Height(32).FillWidth().Gap(6).Padding(0, 4).Radius(rr(7)).AlignItems(ui.Center)
					if q.index == i {
						row.Background(state.ink.Alpha(.07))
					} else if row.Hovered() {
						row.Background(k.track)
					}
					row.Children(func() {
						if a.fuseStepSummary(c, k, i, len(q.steps), 32, step.rule, state) {
							a.fuseEditRunStep(step)
						}
					})
				}
			})
			now := q.steps[q.index]
			if e := now.event; q.stopped.Load() && e != nil && e.failed {
				text(c, trAs("第 ", "Step ")+itoa(q.index+1)+trAs(" 步 · ", " · ")+e.status, 11, 16, 500, k.danger).Wrap()
			} else if !q.stopped.Load() && now.issue != "" {
				text(c, now.issue, 11, 16, 500, k.amberText).Wrap()
			}
		})
	}
}
