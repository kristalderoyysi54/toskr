package main

import (
	"errors"
	"fmt"
	"maps"
	"reflect"
	"slices"
	"time"

	"github.com/toskr/native/internal/core"
	"github.com/toskr/native/internal/diag"
	"github.com/toskr/native/internal/macos"
	"github.com/toskr/native/internal/store"
)

// 没贴进去的重试：一个字都没贴出去的失败（目标没到前台、已退出或重启、Claude 输入框没找到）留下这次要发的内容，
// 气泡和卡片底缘给「重试」。只放内存，留到下一次发送或 5 分钟后。

const retryKeep = 5 * time.Minute

type sendRetry struct {
	at      time.Time
	notes   []store.Note // 已化名 / 替换过的发送副本
	sigs    map[string]string
	enter   bool
	tmpl    string
	mode    string
	png     map[string][]byte
	ph      sendRedaction
	final   string
	keep    *bool
	redact  int
	finds   int
	pf      *preflightState // 从预检发出的：带回替换、遮挡和保留的决定
	target  macos.FrontApp
	started int64
	window  uint32
	profile store.TargetProfile
	rules   core.Rules
	outbox  *fuseOutbox // 从待发里发的，被「AI 在等确认」拦下（send_hold.go）
}

// retryable：还没有任何一段粘贴出去、也没按过回车的失败。
func retryable(err error, pasted int) bool {
	return pasted == 0 && (errors.Is(err, core.ErrTargetFocus) || errors.Is(err, core.ErrTargetExited) ||
		errors.Is(err, core.ErrTargetChanged) || errors.Is(err, core.ErrClaudeInput))
}

// noteSigs：各源卡在库里的样子（临时副本没有）。
func (a *app) noteSigs(notes []store.Note) map[string]string {
	m := map[string]string{}
	for _, n := range notes {
		if cur, ok := a.store.Note(n.ID); ok {
			m[n.ID] = sendSig(cur)
		}
	}
	return m
}

// offerRetry：在刚弹出的失败气泡上加「重试」，5 分钟后清掉内容。
func (a *app) offerRetry(r *sendRetry) {
	a.retry = r
	a.hudOfferAction(tr("重试"), "rotate-ccw", func() { a.retrySend(r) })
	time.AfterFunc(retryKeep, func() {
		a.panelUpdate(func() {
			if a.retry == r {
				a.retry = nil
				if a.band != nil && a.band.phase == "failed" {
					a.band = nil
				}
			}
		})
	})
}

// retrySend：目标还是那个进程、原卡、方案和隐私设置都没变就再贴一次；有一项变了就打开预检核对。
func (a *app) retrySend(r *sendRetry) {
	if a.rejectBusySend() {
		return
	}
	if len(a.pending) > 0 || len(a.enterAsk) > 0 {
		a.showHUD("info", trAs("先处理正在检查的这次发送", "Finish the send you're reviewing first"))
		return
	}
	if a.now().Sub(r.at) > retryKeep {
		a.retry = nil
		a.showHUD("info", trAs("隔太久了，请重新发送", "That was a while ago. Send it again"))
		return
	}
	same := a.fuse == nil || a.deliveryWindow() == r.window && r.window != 0
	if !targetAlive(r.target.PID, r.started) { // 退出或重启过：找同一个应用现在的进程
		apps := runningTargets()
		i := slices.IndexFunc(apps, func(x macos.AppInfo) bool { return x.BundleID == r.target.BundleID })
		if i < 0 {
			a.showHUD("warn", fmt.Sprintf(trAs("%s 没在运行，打开后再重试", "%s isn't running. Open it, then retry"), r.target.Name))
			a.hudOfferAction(tr("重试"), "rotate-ccw", func() { a.retrySend(r) })
			return
		}
		same = false
		if a.fuse == nil {
			a.adoptTarget(apps[i])
		}
	} else if a.fuse == nil {
		a.target, a.targetStarted = r.target, r.started
	}
	a.retry = nil
	res, stale := a.resolution()
	changed := !maps.Equal(a.noteSigs(r.notes), r.sigs)
	if same && !stale && !changed && a.deliveryWindow() == r.window && reflect.DeepEqual(res.Profile, r.profile) && reflect.DeepEqual(a.scanRules(), r.rules) {
		diag.Push("发送: 重试 → %s", r.target.BundleID)
		a.outcomeDraftCreated(r.finds)
		a.sendMode, a.sendPNG, a.sendPH, a.sendFinal, a.sendKeep, a.lastRedactions, a.sendPF = r.mode, r.png, r.ph, r.final, r.keep, r.redact, r.pf
		a.draftTarget = draftTarget{outbox: r.outbox}
		a.deliver(r.notes, r.enter, r.tmpl)
		return
	}
	diag.Push("发送: 重试前有变化，回到预检")
	a.outcomeDraftCreated(r.finds)
	a.pending, a.pendingTmpl, a.sendMode = r.notes, r.tmpl, r.mode
	if r.pf != nil {
		a.pf = *r.pf
		if a.pf.fillFor != "" { // r.tmpl 是变量填好之后的
			a.pendingTmpl = a.pf.fillFor
		}
	} else {
		a.pf = preflightState{preAlias: r.notes}
		a.pfScanImages()
	}
	a.pf.auto = false
	a.pfScan()
	a.pfSnapshotSources(r.notes)
	a.freezeDraftTarget()
	a.draftTarget.outbox = r.outbox
	a.revealPanelForConfirm("重试前核对")
	if changed {
		a.showHUD("info", trAs("原卡改过了，这里还是上次要发的内容", "The card has changed. This is what you were sending"))
	}
}
