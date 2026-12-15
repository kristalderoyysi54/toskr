package main

import (
	"strings"
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/toskr/native/internal/macos"
	"github.com/toskr/native/internal/store"
)

// 回执读区与触发区共用一次采样。动作前只记两种提示的数量，不保留页面原文。
type fuseReceipt struct {
	read             fuseRunState
	success, failure int
	waiting          bool
}

func (r *fuseRunState) waitingResult() bool {
	return r.receipt != nil && r.receipt.waiting
}

func (r *fuseRunState) prepareResult() {
	if !r.rule.Confirm {
		return
	}
	rule := store.FusionRule{Kind: fuseArea, Bundle: r.rule.Bundle, Area: r.rule.ResultArea, Web: r.rule.Web}
	if rule.Area.W == 0 {
		rule.Area, rule.Exclude, rule.Follow = r.rule.Area, r.rule.Exclude, r.rule.Follow
	}
	r.receipt = &fuseReceipt{read: fuseRunState{rule: rule, source: r.source, target: r.source, anchor: r.anchor}}
}

func (a *app) fuseAcceptResult(r *fuseRunState, s fuseScan, area macos.FusionArea, batch *fuseActionBatch) bool {
	v, q := r.receipt, r.flow
	if a.flowExpired(q) {
		return true
	}
	if s.issue != "" {
		v.read.primed = false
		if !v.waiting {
			return false
		}
		a.fuseFinishResult(r, batch, true, s.issue+trAs("，已停止，未重试", " · stopped without retry"))
		return true
	}
	if s.screen.Unchanged {
		return false
	}
	yes, no := fuseReceiptCounts(r.rule, area.Lines)
	more, failed := yes > v.success, no > v.failure
	ready := v.read.primed
	v.success, v.failure, v.read.primed, v.read.ocr = yes, no, true, s.ocr
	if !v.waiting || !ready || q.last == batch || !more && !failed {
		return false
	}
	if failed {
		a.fuseFinishResult(r, batch, true, trAs("网页提示失败，已停止，未重试", "Page reported failure. No retry."))
	} else {
		a.fuseFinishResult(r, batch, false, trAs("已确认网页成功提示", "Success message confirmed"))
	}
	return true
}

func fuseReceiptCounts(rule store.FusionRule, lines []string) (int, int) {
	count := func(keyword string) int {
		if keyword == "" {
			return 0
		}
		key, n := strings.ToLower(keyword), 0
		for _, line := range lines {
			if strings.Contains(strings.ToLower(line), key) {
				n++
			}
		}
		return n
	}
	return count(rule.Success), count(rule.Failure)
}

func (a *app) fuseFinishResult(r *fuseRunState, batch *fuseActionBatch, failed bool, msg string) {
	r.receipt.waiting = false
	r.flow.last = batch
	if r.pending == nil {
		r.pending = &fuseSuggestion{reason: trAs("网页结果", "Page result")}
	}
	r.pending.failed, r.pending.result = failed, msg
	a.fuseStepDone(r)
}

func (a *app) fuseResultEditor(c *ui.Context, k tokens, r *store.FusionRule) {
	ui.Column(c).FillWidth().Key("web-result").Gap(5).Children(func() {
		ui.Row(c).AlignItems(ui.Center).Gap(6).Children(func() {
			licon(c, "circle-check", 14, fuseBlue(k))
			text(c, trAs("确认网页结果", "Verify result"), 12, 17, 550, k.fg).Grow(1)
			toggle(c, stok(c), &r.Confirm)
		})
		if !r.Confirm {
			return
		}
		ui.Row(c).AlignItems(ui.Center).Gap(5).Children(func() {
			if r.ResultArea.W > 0 {
				text(c, areaSize(scopeBox(macos.Rect(r.ResultArea), a.fuse.markFrame())), 11, 16, 450, k.muted).Grow(1)
				if linkButton(c, k, "use-original", trAs("用监听区", "Use original")) {
					r.ResultArea = store.FusionRect{}
				}
			} else {
				text(c, trAs("在监听区域查找", "In trigger area"), 11, 16, 450, k.muted).Grow(1)
			}
			if linkButton(c, k, "result-scope", trAs("框选结果区", "Pick area")) {
				a.fuseBeginPick(*r, nil, "result")
			}
		})
		for i, v := range []*string{&r.Success, &r.Failure} {
			ui.Row(c).AlignItems(ui.Center).Gap(7).Children(func() {
				label, hint := trAs("成功", "Pass"), trAs("例如 提交成功", "e.g. Submitted")
				if i == 1 {
					label, hint = trAs("失败", "Fail"), trAs("选填，例如 提交失败", "Optional, e.g. Failed")
				}
				icon, col := "circle-check", k.ok
				if i == 1 {
					icon, col = "circle-alert", k.danger
				}
				licon(c, icon, 13, col)
				text(c, label, 11, 16, 500, k.fg)
				ui.Column(c).Grow(1).Basis(0).Children(func() { formInput(c, k, v, hint) })
			})
		}
		if validFuseWait(r.WaitSeconds) {
			sec := itoa(int(fuseStepWait(*r) / time.Second))
			fuseTip(c, k, trAs("只认新提示，失败优先。等待 "+sec+" 秒，不重试。", "Failure wins. Wait "+sec+"s for a new result. No retry."))
		}
	})
}
