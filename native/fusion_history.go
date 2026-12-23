package main

import (
	"slices"
	"time"

	"github.com/egoist/mygo/ui"
)

// 一次融合只保留最近 50 条执行状态，不引用规则正文、网址、命中内容或笔记。
type fuseEvent struct {
	app                    string
	window                 int
	bark                   fuseBarkStatus
	bundle, action, status string
	at                     time.Time
	elapsed                time.Duration
	step, total            int
	done, failed           bool
}

func (t *fuseTools) recordStart(r *fuseRunState) {
	e := &fuseEvent{bundle: r.rule.Bundle, action: r.rule.Action, at: fuseNow(), status: trAs("执行中", "Running")}
	if src := r.source; src != nil {
		if src.historyNumber == 0 {
			t.historySerial++
			src.historyNumber = t.historySerial
		}
		e.app, e.window = src.App, src.historyNumber
	}
	if q := r.flow; q != nil {
		e.step, e.total = q.index+1, len(q.steps)
	}
	r.event = e
	if len(t.history) == 50 {
		if t.historyDetail == t.history[0] {
			t.historyDetail = nil
		}
		t.history = slices.Delete(t.history, 0, 1)
	}
	t.history = append(t.history, e)
}

func (r *fuseRunState) recordEnd() {
	e := r.event
	if e == nil || e.done {
		return
	}
	e.elapsed = max(0, fuseNow().Sub(e.at))
	e.done = true
	p := r.pending
	switch {
	case p == nil:
		e.failed, e.status = true, trAs("目标不可用，已停止", "Target unavailable")
	case p.failed:
		e.failed, e.status = true, p.result
	case r.rule.Action == fuseSave:
		e.status = p.outcome
	case r.rule.Confirm:
		e.status = trAs("已确认网页成功提示", "Success confirmed")
	case fuseWebAction(r.rule.Action):
		e.status = trAs("已执行，未设置结果确认", "Performed · result unchecked")
	case r.rule.Action == fuseReply || r.rule.Action == fuseText:
		e.status = trAs("已生成待确认内容", "Ready for review")
		if r.flow != nil {
			e.status = trAs("已填入，未发送", "Filled without sending")
		}
	case r.rule.Action == "":
		e.status = trAs("已提醒", "Alerted")
	case fuseMouse(r.rule.Action) || r.rule.Action == fuseReveal || r.rule.Action == fuseCopy || r.rule.Action == fuseHighlight || fuseWrites(r.rule.Action) || r.rule.Action == fuseReplace:
		e.status = p.result
	default:
		e.status = trAs("已处理", "Done")
	}
	switch {
	case e.failed:
		r.noteDecision(decisionFailed)
	case p.yielded:
		r.noteDecision(decisionYielded)
	case p.duplicate:
		r.noteDecision(decisionDuplicate)
	case r.rule.Action == "":
		r.noteDecision(decisionAlert)
	case r.flow == nil && (r.rule.Action == fuseReply || r.rule.Action == fuseText):
		r.noteDecision(decisionReview)
	default:
		r.noteDecision(decisionDone)
	}
}

func (a *app) flowExpired(q *fuseSequence) bool {
	if q.stopped.Load() || q.busy || q.until.IsZero() || fuseNow().Before(q.until) {
		return false
	}
	r := q.steps[q.index]
	seconds := itoa(int(fuseStepWait(r.rule) / time.Second))
	reason := seconds + trAs(" 秒内未匹配，已停止", "s without a match. Stopped.")
	if r.waitingResult() {
		reason = seconds + trAs(" 秒内没等到网页结果，已停止", "s without a page result. Stopped.")
	}
	a.fuse.tools.stopFlow(q, reason)
	a.fuseReport(r, true)
	return true
}

func (t *fuseTools) stopFlow(q *fuseSequence, reason string) {
	if q.stopped.Swap(true) {
		return
	}
	r := q.steps[q.index]
	if r.event == nil {
		t.recordStart(r)
		if !q.until.IsZero() {
			r.event.at = q.until.Add(-fuseStepWait(r.rule))
		}
	}
	if r.receipt != nil {
		r.receipt.waiting = false
	}
	r.pending = &fuseSuggestion{reason: trAs("流程停止", "Stopped"), failed: true, result: reason}
	r.recordEnd()
}

func fuseEventLabel(action string) string {
	switch action {
	case fuseMouseLeft:
		return trAs("左键单击", "Left click")
	case fuseMouseRight:
		return trAs("右键单击", "Right click")
	case fuseMouseDouble:
		return trAs("左键双击", "Double click")
	case fuseFillMatch:
		return trAs("填入匹配文字", "Fill match")
	case fuseFillLine:
		return trAs("填入命中整行", "Fill line")
	case fuseFillClip:
		return trAs("填入剪贴板文字", "Fill clipboard")
	case fuseWebClick:
		return trAs("网页点击", "Web click")
	case fuseWebSend:
		return trAs("发送文本", "Send text")
	case fuseWebEnter:
		return trAs("按回车", "Return")
	case fuseWrite:
		return trAs("写入文本", "Insert text")
	case fuseReplace:
		return trAs("替换并复制", "Replace & copy")
	case fuseReplaceWrite:
		return trAs("替换并写入", "Replace & insert")
	case fuseHighlight:
		return trAs("原位高亮", "Highlight match")
	case fuseCopy:
		return trAs("复制", "Copy")
	case fuseSave:
		return trAs("存笔记", "Save note")
	case fuseReveal:
		return trAs("展开右栏", "Open sidebar")
	case fuseReply, fuseText:
		return trAs("准备填入", "Prepare text")
	}
	return trAs("提醒", "Alert")
}

func (a *app) fuseHistoryView(c *ui.Context, k tokens) {
	f := a.fuse
	t := &f.tools
	ui.Row(c).Gap(8).AlignItems(ui.Center).Children(func() {
		scope := 0
		if t.historyAll {
			scope = 1
		}
		if segmented(c, k, &scope, trAs("当前应用", "This app"), trAs("全部窗口", "All windows")) {
			t.historyAll, t.historyDetail = scope == 1, nil
		}
		ui.Column(c).Grow(1).Basis(0).Children(func() {
			if fuseCheckLine(c, k, "failures", trAs("只看失败", "Failed only"), t.historyFailed) {
				t.historyFailed, t.historyDetail = !t.historyFailed, nil
			}
		})
	})
	fuseTip(c, k, trAs("本次融合最近 50 条，不含标题、正文和网址", "Last 50 this session · No titles, text or URLs"))
	count := 0
	for i := len(t.history) - 1; i >= 0; i-- {
		e := t.history[i]
		failed := e.failed || e.bark.failed
		if !t.historyAll && e.bundle != f.cur.Bundle || t.historyFailed && !failed {
			continue
		}
		count++
		todayCard(c, k, "event-"+itoa(i), func() {
			icon, col := "circle-check", k.ok
			if !e.done {
				icon, col = "clock", fuseBlue(k)
			} else if failed {
				icon, col = "circle-alert", k.amberText
			}
			ui.Row(c).AlignItems(ui.Center).Gap(5).Children(func() {
				licon(c, icon, 14, col)
				title := fuseEventLabel(e.action)
				if e.total > 1 {
					title = itoa(e.step) + " / " + itoa(e.total) + "  ·  " + title
				}
				text(c, title, 12, 17, 550, k.fg).Grow(1).Basis(0).SingleLine()
				stamp := e.at.Format("15:04:05")
				if e.done {
					stamp += "  ·  " + max(time.Millisecond, e.elapsed.Round(time.Millisecond)).String()
				}
				fuseTip(c, k, stamp)
			})
			text(c, e.status, 11, 16, 450, k.muted).Wrap()
			e.bark.view(c, k)
			ui.Row(c).AlignItems(ui.Center).Gap(5).Children(func() {
				source := e.app + " #" + itoa(e.window)
				if e.window != 0 && e.window == f.cur.historyNumber {
					source += trAs(" · 当前窗口", " · Current")
				}
				tipOf(c, text(c, source, 11, 16, 500, k.muted).Grow(1).Basis(0).SingleLine(), source)
				if failed {
					label := trAs("查看详情", "Details")
					if t.historyDetail == e {
						label = trAs("收起", "Collapse")
					}
					if fuseRuleLink(c, k, "details-"+itoa(i), label) {
						if t.historyDetail == e {
							t.historyDetail = nil
						} else {
							t.historyDetail = e
						}
					}
				}
			})
			if t.historyDetail == e {
				a.fuseHistoryDetail(c, k, e)
			}
		})
	}
	if count == 0 {
		empty := trAs("当前应用还没有执行记录", "No activity for this app yet")
		if t.historyAll {
			empty = trAs("本次融合还没有执行记录", "No activity this session")
		}
		if t.historyFailed {
			empty = trAs("没有符合条件的失败记录", "No matching failures")
		}
		fuseTip(c, k, empty)
	}
}

// 只定位仍在本次融合中的原窗口。切换交给轨道的逻辑，不重新执行失败动作。
func (a *app) fuseHistoryDetail(c *ui.Context, k tokens, e *fuseEvent) {
	f := a.fuse
	hint := trAs("核对来源窗口和规则设置后再启用。", "Check the source and rule before enabling it again.")
	switch {
	case e.bark.failed:
		hint = trAs("检查 Bark 设备和通知设置。", "Check the Bark device and notifications.")
	case e.action == fuseCopy || e.action == fuseReplace:
		hint = trAs("检查剪贴板，核对同区规则的复制顺序。", "Check the clipboard and copy order for this area.")
	case e.action == fuseSave:
		hint = trAs("检查笔记分组和保存权限。", "Check the note group and write access.")
	case fuseWebAction(e.action) || fuseWrites(e.action) || fuseMouse(e.action):
		hint = trAs("核对来源页面、操作目标和等待时间。", "Check the page, target and timeout.")
	}
	text(c, hint, 12, 17, 450, k.fg).Wrap()
	i := slices.IndexFunc(f.slots, func(s *fuseSlot) bool { return e.window > 0 && s.historyNumber == e.window && s.Bundle == e.bundle })
	if i < 0 {
		fuseTip(c, k, trAs("来源窗口已离开融合", "Source window no longer in fusion"))
		return
	}
	target := f.slots[i]
	if target == f.cur {
		if fuseRuleLink(c, k, "history-home", trAs("返回当前窗口工具", "Back to tools")) {
			f.tools.clearEditor()
		}
		return
	}
	label := trAs("定位来源窗口", "Show source window")
	for _, r := range f.tools.runs {
		if r.source == f.cur && r.flow != nil && !r.flow.stopped.Load() {
			text(c, trAs("切换窗口会停止当前流程，不会自动重试。", "Switching stops the current flow. No automatic retry."), 12, 17, 500, k.amberText).Wrap()
			label = trAs("停止流程并切换", "Stop flow and switch")
			break
		}
	}
	if fuseRuleLink(c, k, "history-jump-"+itoa(e.window), label) {
		if pid, ok := f.host.Owner(target.ID); !ok || pid != target.PID {
			a.showHUD("warn", trAs("来源窗口已不可用", "Source window unavailable"))
			return
		}
		a.fuseSwitch(target)
	}
}
