package main

import (
	"regexp"
	"slices"
	"sort"
	"strings"

	"github.com/toskr/native/internal/store"
)

// 回复里的占位符恢复（同 Tauri resultReturn rememberDeliveryRedactionMap / previewRestoredPlaceholders）：
// 发送时把「原文 → 占位符」映射只记在本次运行的内存里（最多 50 次发送），凭据类占位符只出不进、永不还原；
// 关联了这次发送的回复卡，右键「回复关联 → 恢复占位符」把占位符换回原文（可撤销）。

const maxRedactionSessions = 50

var irreversiblePH = regexp.MustCompile(`^\[(?:PRIVATE_KEY|AUTHORIZATION|API_KEY|DATABASE_URL|COOKIE|SESSION)_[0-9]{2,}\]$`)

type redactionSession struct {
	id     string
	raw    map[string]string // 原文 → 占位符（仅可逆项）
	counts map[string]int    // 发出的每个占位符次数（含凭据类，供回复核验）
}

// sendRedaction：预检替换后随本次发送带走的映射与次数。
type sendRedaction struct {
	raw    map[string]string
	counts map[string]int
}

func (a *app) rememberRedactionMap(deliveryID string, ph sendRedaction) {
	m := map[string]string{}
	for raw, p := range ph.raw {
		if raw != "" && p != "" && !irreversiblePH.MatchString(p) {
			m[raw] = p
		}
	}
	if deliveryID == "" {
		return
	}
	if ph.counts == nil { // 什么都没替换过也记一笔：回复检查才分得清「没有占位符」和「记录没了」
		ph.counts = map[string]int{}
	}
	a.redactions = append(a.redactions, redactionSession{deliveryID, m, ph.counts})
	if len(a.redactions) > maxRedactionSessions { // 满了先丢空清单，再丢最早的
		i := max(0, slices.IndexFunc(a.redactions, func(s redactionSession) bool { return len(s.raw)+len(s.counts) == 0 }))
		a.redactions = slices.Delete(a.redactions, i, i+1)
	}
}

func (a *app) redactionSessionOf(deliveryID string) *redactionSession {
	for i := len(a.redactions) - 1; i >= 0; i-- {
		if a.redactions[i].id == deliveryID {
			return &a.redactions[i]
		}
	}
	return nil
}

func (a *app) redactionMap(deliveryID string) map[string]string {
	if s := a.redactionSessionOf(deliveryID); s != nil && len(s.raw) > 0 {
		return s.raw
	}
	return nil
}

// restorePlaceholders：长占位符优先替换，返回还原后的文本与次数。
func restorePlaceholders(m map[string]string, text string) (string, int) {
	type pair struct{ raw, ph string }
	var ps []pair
	for raw, ph := range m {
		ps = append(ps, pair{raw, ph})
	}
	sort.Slice(ps, func(i, j int) bool { return len(ps[i].ph) > len(ps[j].ph) })
	n := 0
	for _, p := range ps {
		if c := strings.Count(text, p.ph); c > 0 {
			n += c
			text = strings.ReplaceAll(text, p.ph, p.raw)
		}
	}
	return text, n
}

// restoreReplyPlaceholders：把回复卡里的占位符换回本次发送的原文。
func (a *app) restoreReplyPlaceholders(n store.Note) {
	if n.Provenance == nil {
		return
	}
	m := a.redactionMap(n.Provenance.DeliveryID)
	if m == nil {
		a.showHUD("info", tr("这次的替换记录已清空，无法还原"))
		return
	}
	out, cnt := restorePlaceholders(m, n.Text)
	if cnt == 0 {
		a.showHUD("info", tr("回复里没有这次发送的占位符"))
		return
	}
	prev := n.Text
	_ = a.store.Update(n.ID, out)
	a.showHUDUndo("ok", trn("已恢复 %d 处占位符", cnt), func() { _ = a.store.Update(n.ID, prev) })
}
