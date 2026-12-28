package main

import (
	"fmt"
	"time"

	"github.com/toskr/native/internal/diag"
	"github.com/toskr/native/internal/store"
)

// 融合的当前窗口里，AI 正停在「要不要执行」：这时贴过去的文字可能被当成对那个问题的回答。先不发，气泡给两个选择。
// 批准之后没有事件，要等那一步跑完状态才变回来，所以可能拦错：同一次等确认只拦一回，再发就照常发。

// holdAgain：拦下之后这么久内又按了发送，多半是连按，仍然拦着。
const holdAgain = time.Second

// holdForAsk：内容都备好、就要粘贴时调（deliver）。拦下返回 true；r 是这次备好的全部内容，picked 是单独选过的输出格式。
func (a *app) holdForAsk(r *sendRetry, picked string, queued *fuseOutbox) bool {
	f := a.fuse
	if f == nil || a.deliveryWindow() != f.cur.ID || f.stateOf(f.cur) != fuseAsk {
		return false
	}
	s := f.cur
	who, asked := f.agents.halted(s, fuseAsk)
	if !s.heldAt.IsZero() && s.heldAsk.Equal(asked) && fuseNow().Sub(s.heldAt) >= holdAgain {
		return false
	}
	s.heldAsk, s.heldAt = asked, fuseNow()
	diag.Push("发送: %s 窗口 %d 在等确认，先没发", s.Bundle, s.ID)
	a.outcomeBlocked("agent-asking")
	r.at, r.outbox = a.now(), queued
	if m := a.fanout; m != nil { // 同时发到几家：汇总里写没发到，给「补发」
		if m.again == nil {
			m.again = map[int32]*sendRetry{}
		}
		m.again[r.target.PID] = r
		return true
	}
	a.pfStash.auto = r.final != "" && a.pfStash.final == r.final // 预检里改过的正文留着，之后从待发里发还带得上
	a.showHUD("warn", fmt.Sprintf(trAs("%s 在等你确认，先没发", "%s is waiting for you. Not sent yet"), a.agentWho(s, who)))
	send := func() {
		s.heldAt = s.heldAt.Add(-holdAgain)
		a.retrySend(r)
	}
	cards := a.queueable(r.notes)
	if queued != nil || cards == nil { // 本来就在待发里，或者不是列表里的卡片
		a.hudOfferAction(trAs("仍然发送", "Send anyway"), "send", send)
		return true
	}
	a.hudOfferAction(trAs("放进待发", "Queue it"), "clipboard-list", func() { a.fuseQueueAs(s, cards, r.tmpl, picked) })
	a.hudAct2Label, a.hudAct2 = trAs("仍然发送", "Send anyway"), send
	return true
}

// queueable：notes 都是列表里的卡片时，返回它们现在的样子；有一条不是就返回空。
func (a *app) queueable(notes []store.Note) []store.Note {
	var cards []store.Note
	for _, n := range notes {
		cur, ok := a.outNote(n.ID)
		if !ok {
			return nil
		}
		cards = append(cards, cur)
	}
	return cards
}
