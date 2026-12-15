package main

import (
	"slices"
	"time"

	"github.com/egoist/mygo/ui"
)

// 一次融合只保留最近 50 条执行状态，不引用规则正文、网址、命中内容或笔记。
type fuseEvent struct {
	bark                   fuseBarkStatus
	bundle, action, status string
	at                     time.Time
	elapsed                time.Duration
	step, total            int
	done, failed           bool
}

func (t *fuseTools) recordStart(r *fuseRunState) {
	e := &fuseEvent{bundle: r.rule.Bundle, action: r.rule.Action, at: fuseNow(), status: trAs("执行中", "Running")}
	if q := r.flow; q != nil {
		e.step, e.total = q.index+1, len(q.steps)
	}
	r.event = e
	if len(t.history) == 50 {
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
	case r.rule.Confirm:
		e.status = trAs("已确认网页成功提示", "Success confirmed")
	case fuseWebAction(r.rule.Action):
		e.status = trAs("已执行，未设置结果确认", "Performed · result unchecked")
	case r.rule.Action == fuseReply || r.rule.Action == fuseText:
		e.status = trAs("已生成待确认内容", "Ready for review")
	case r.rule.Action == "":
		e.status = trAs("已提醒", "Alerted")
	case fuseMouse(r.rule.Action) || r.rule.Action == fuseReveal || r.rule.Action == fuseCopy || r.rule.Action == fuseHighlight || fuseWrites(r.rule.Action) || r.rule.Action == fuseReplace:
		e.status = p.result
	default:
		e.status = trAs("已处理", "Done")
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
		reason = seconds + trAs(" 秒未确认网页结果，已停止，未重试", "s without a result. No retry.")
	}
	a.fuse.tools.stopFlow(q, reason)
	a.fuseBarkResult(r, true)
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
	fuseTip(c, k, trAs("仅本次融合，最多 50 条。不记录正文和网址。", "Last 50 in this session. No content or URLs."))
	count := 0
	for i := len(t.history) - 1; i >= 0; i-- {
		e := t.history[i]
		if e.bundle != f.cur.Bundle {
			continue
		}
		count++
		todayCard(c, k, "event-"+itoa(i), func() {
			icon, col := "circle-check", k.ok
			if !e.done {
				icon, col = "clock", fuseBlue(k)
			} else if e.failed {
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
		})
	}
	if count == 0 {
		fuseTip(c, k, trAs("当前应用还没有执行记录", "No activity for this app yet"))
	}
}
