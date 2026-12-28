package main

import (
	"fmt"

	"github.com/toskr/native/internal/macos"
	"github.com/toskr/native/internal/store"
)

// 冻结发送目标（同 Tauri validate_target_snapshot / ensure_token_current 的 draft-target-changed）：
// 预检条或「粘贴后按回车？」出现时记下当时的目标；真正投递前目标换了（在目标条改选、目标重启）就中止，
// 不把为 A 准备好的内容（替换方案、方案策略都按 A 定的）发给 B，也不标完成。
type draftTarget struct {
	pid     int32
	started int64
	name    string
	window  uint32
	outbox  *fuseOutbox
}

// targetAlive：目标进程还在且没重启（启动时刻对得上）。测试替换。
var targetAlive = func(pid int32, started int64) bool {
	now := macos.ProcessStartMs(pid)
	return now != 0 && (started == 0 || now == started)
}

// deliveryWindow：发给融合的当前窗口时定向到它；目标应用最上面那扇不是它（同一应用开着融合外的窗口，用户在那扇里）时不定向，
// 和不融合时一样发给前台窗口（用户 2026-12-15：融合不能影响非融合的发送）。
func (a *app) deliveryWindow() uint32 {
	f := a.fuse
	if f == nil || f.cur == nil || f.cur.PID != a.target.PID {
		return 0
	}
	for _, w := range f.stack {
		if w.PID == a.target.PID && w.Layer == 0 && !w.Tiny() {
			if !f.has(w.ID) { // 另一扇融合里的窗口在上面：正切换中，照旧按当前窗口
				return 0
			}
			break
		}
	}
	return f.cur.ID
}

func (a *app) freezeDraftTarget() {
	a.draftTarget = draftTarget{a.target.PID, a.targetStarted, a.target.Name, a.deliveryWindow(), nil}
}

// draftTargetChanged 在投递入口调用：冻结过且与当前目标不同 → 作废这次准备并提示，返回 true。
func (a *app) draftTargetChanged() bool {
	d := a.draftTarget
	a.draftTarget = draftTarget{}
	changed := d.outbox != nil && len(a.outboxNotes(d.outbox)) == 0
	if !changed && (d.pid == 0 || d.pid == a.target.PID && d.started == a.targetStarted && d.window == a.deliveryWindow()) {
		return false
	}
	a.pfStash.auto = a.sendFinal != "" && a.pfStash.final == a.sendFinal // 改过的正文留着，重新发时直接带上
	a.sendMode, a.sendPNG, a.sendPH, a.lastRedactions, a.sendFinal, a.sendKeep = "", nil, sendRedaction{}, 0, "", nil
	if a.out.id != "" { // 使用概览：记为这次准备的受阻（同 Tauri draft-target-changed）
		a.store.RecordOutcome(store.OutcomeEvent{DeliveryID: a.out.id, Type: store.OutBlocked, Reason: "draft-target-changed"})
		a.out = outcomeDraft{}
	} else {
		a.outcomeBlocked("draft-target-changed")
	}
	if changed {
		a.showHUD("warn", trAs("待发窗口或卡片已变化，未发送，请重新核对", "Queued window or card changed. Review again."))
		return true
	}
	a.showHUD("warn", fmt.Sprintf(tr("目标已变化：这次内容是为 %s 准备的，未发送，请重新发送"), d.name))
	return true
}
