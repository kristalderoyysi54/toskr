package main

import (
	"slices"
	"time"

	"github.com/egoist/mygo/ui"
)

// 判断只留最近六种连续结果，不引用输入、命中内容、网址或错误原文。
type fuseDecision struct {
	at    time.Time
	why   fuseReason
	count int
}

type fuseReason uint8

const (
	decisionFront fuseReason = iota
	decisionUnreadable
	decisionEmpty
	decisionSame
	decisionMiss
	decisionStable
	decisionInitial
	decisionMethod
	decisionReview
	decisionAlert
	decisionDone
	decisionDuplicate
	decisionFailed
	decisionYielded
)

// readsNothing：连着 5 次没读到文字（中间切走的不算断）。空白处等文字出现也是正常用法，只在行上写一句。
func (r *fuseRunState) readsNothing() bool {
	n := 0
	for i := len(r.decisions) - 1; i >= 0; i-- {
		switch d := r.decisions[i]; d.why {
		case decisionFront:
		case decisionEmpty:
			n += d.count
		default:
			return n >= 5
		}
	}
	return n >= 5
}

// scanning：正靠截图识别（每截一次，菜单栏的紫点就亮十几秒）。
func (r *fuseRunState) scanning() bool {
	if q := r.flow; q != nil && (q.stopped.Load() || q.steps[q.index] != r) {
		return false
	}
	return r.ocr && r.issue == ""
}

func (r *fuseRunState) noteDecision(why fuseReason) {
	now := fuseNow()
	if n := len(r.decisions); n > 0 && r.decisions[n-1].why == why {
		r.decisions[n-1].at = now
		r.decisions[n-1].count++
		return
	}
	if len(r.decisions) == 6 {
		r.decisions = slices.Delete(r.decisions, 0, 1)
	}
	r.decisions = append(r.decisions, fuseDecision{now, why, 1})
}

func (r *fuseRunState) observed(previous *fuseSuggestion, event *fuseEvent, changed, empty bool) {
	switch {
	case event != r.event:
		// 已执行的步骤由 recordEnd 记录最终结果，含异步操作。
		if r.pending != nil && r.flow != nil && r.needsConfirmation() {
			r.noteDecision(decisionReview)
		}
	case r.flow != nil && r.flow.steps[r.flow.index] != r:
		return
	case r.pending != previous && r.pending != nil:
		if !r.pending.noted {
			r.noteDecision(decisionReview)
		}
	case r.issue != "":
		r.noteDecision(decisionUnreadable)
	case empty:
		r.noteDecision(decisionEmpty)
	case !changed:
		r.noteDecision(decisionSame)
	case r.rule.Change:
		r.noteDecision(decisionStable)
	default:
		r.noteDecision(decisionMiss)
	}
}

func (why fuseReason) describe(action string) (string, string) {
	switch why {
	case decisionFront:
		return trAs("等待前台", "Waiting for foreground"), trAs("切回来源窗口，保持它在前台。", "Bring the source window to the front.")
	case decisionUnreadable:
		return trAs("读取中断", "Read interrupted"), trAs("检查窗口是否可见、权限是否开启。", "Check visibility and permissions.")
	case decisionEmpty:
		return trAs("未读到文字", "No text found"), trAs("核对选区是否包含目标文字。", "Check the selected area for visible text.")
	case decisionSame:
		return trAs("内容未变", "Unchanged"), trAs("等待新内容，同一内容不会重复提醒。", "Wait for new content. Repeats are skipped.")
	case decisionMiss:
		return trAs("已读未命中", "No match"), trAs("核对条件，或用样例试跑。", "Check the condition or try a sample.")
	case decisionStable:
		return trAs("等待画面稳定", "Waiting for stable view"), trAs("画面变化并稳定后才会触发。", "A change must settle before it triggers.")
	case decisionInitial:
		return trAs("首屏只提醒", "Initial match · alert only"), trAs("启用时已有的内容不执行动作，请等待新命中。", "Only new matches run actions.")
	case decisionMethod:
		return trAs("换读法只提醒", "Read method changed · alert only"), trAs("读取方式改变，等待同一读法下的新命中。", "Wait for another match using the same method.")
	case decisionReview:
		return trAs("待确认", "Review"), trAs("在右栏检查待处理内容。", "Review the item in the sidebar.")
	case decisionAlert:
		return trAs("只提醒", "Alert only"), trAs("在右栏查看最新提醒。", "Check the latest alert in the sidebar.")
	case decisionDuplicate:
		return trAs("笔记已存在", "Already saved"), trAs("没有重复添加笔记。", "No duplicate note added.")
	case decisionYielded:
		return trAs("已让给前一条", "Earlier rule won"), trAs("同一区域每次只复制排在最前的那条。", "Only the first copy rule in an area runs.")
	case decisionFailed:
		return trAs("执行失败", "Failed"), trAs("打开执行记录，查看原因。", "Open activity for the reason.")
	default:
		label := trAs("已执行", "Performed")
		if action == fuseCopy || action == fuseReplace {
			label = trAs("已复制", "Copied")
		}
		return label, trAs("打开执行记录，查看结果。", "Open activity for the result.")
	}
}

func (r *fuseRunState) decisionView(c *ui.Context, k tokens) {
	if r == nil || !r.showDecisions {
		return
	}
	ui.Column(c).FillWidth().Padding(8).Gap(4).Radius(rr(8)).Background(k.track).Children(func() {
		ui.Row(c).AlignItems(ui.Center).Children(func() {
			text(c, trAs("最近判断", "Recent checks"), 12, 17, 600, k.fg).Grow(1)
			if fuseRuleLink(c, k, "close-checks-"+r.rule.ID, trAs("收起", "Collapse")) {
				r.showDecisions = false
			}
		})
		hint := trAs("等待第一次读取。", "Waiting for the first read.")
		for i := len(r.decisions) - 1; i >= 0; i-- {
			d := r.decisions[i]
			label, next := d.why.describe(r.rule.Action)
			if i == len(r.decisions)-1 {
				hint = next
			}
			ui.Row(c).AlignItems(ui.Center).Gap(7).Children(func() {
				fuseTip(c, k, d.at.Format("15:04:05"))
				text(c, label, 12, 17, 500, k.fg).Grow(1).Basis(0).Wrap()
				if d.count > 1 {
					fuseTip(c, k, "×"+itoa(d.count))
				}
			})
		}
		text(c, hint, 11, 16, 450, k.muted).Wrap()
	})
}
