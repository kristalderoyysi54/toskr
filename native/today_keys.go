package main

import (
	"slices"
	"time"

	"github.com/egoist/mygo/ui"

	"github.com/toskr/native/internal/store"
)

// 今天页、订阅页的键盘与子页切换（12-23 清单 任8）。任务的按键在 tasks_keys.go，两页共用。

// todayNavIDs：今天页从上到下看得到的任务——往日未完成（露出来的）、时间轴、未排期。
func (a *app) todayNavIDs(now time.Time) []string {
	ag := agendaFor(a.tasks, now)
	un := a.unscheduledTasks()
	var ids []string
	for _, ts := range [][]store.Task{a.earlierShown(ag.earlier), ag.timeline, un[:min(len(un), unscheduledMax)]} {
		for _, t := range ts {
			ids = append(ids, t.ID)
		}
	}
	return ids
}

// navScroll：键盘刚移到这一行时滚进视口（只滚一次，之后照常手动滚）。
func (a *app) navScroll(el ui.Element, id string) {
	if a.navTo == id && id != "" {
		el.ScrollIntoView()
		a.navTo = ""
	}
}

// openTaskSub：切到今天 / 任务 / 订阅子页。
func (a *app) openTaskSub(i int) {
	a.switchPage(pageTasks)
	a.endTriage()
	a.taskSub = i
}

func (a *app) taskSubStep(d int) {
	n := 2
	if a.store.Settings().SubscriptionsEnabled {
		n = 3
	}
	if i := a.taskSub + d; i >= 0 && i < n {
		a.openTaskSub(i)
	}
}

// billNavIDs：订阅页列表里从上到下的账单。
func (a *app) billNavIDs(now time.Time) []string {
	var ids []string
	add := func(bs []store.Bill) {
		for _, b := range bs {
			ids = append(ids, b.ID)
		}
	}
	if a.billFilter != "all" {
		for _, g := range a.billUpcomingSegs(now) {
			add(g.items)
		}
		return ids
	}
	subs, cards := splitBills(a.bills)
	add(subs)
	add(cards)
	return ids
}

// payable：能「标记已还」的信用卡。
func payable(b store.Bill, now time.Time) bool {
	return b.Kind == "creditCard" && b.Status == "active" && !store.CardPaidForCurrentCycle(b, now)
}

func (a *app) billKeys(c *ui.Context) {
	if a.billForm.open || a.billAnalytics || a.paying != "" || a.periodEdit != "" || a.billHist.adding || a.billHist.id != "" && a.billHist.edit >= 0 {
		return
	}
	now := a.now()
	ids := a.billNavIDs(now)
	if len(ids) == 0 {
		return
	}
	i := slices.Index(ids, a.billFocus)
	if c.Shortcut(0, ui.KeyDown) {
		a.billFocus = ids[min(i+1, len(ids)-1)]
		a.navTo = a.billFocus
	}
	if c.Shortcut(0, ui.KeyUp) {
		a.billFocus = ids[max(i-1, 0)]
		a.navTo = a.billFocus
	}
	b, ok := a.billByID(a.billFocus)
	if !ok || !slices.Contains(ids, b.ID) {
		return
	}
	if c.Shortcut(0, ui.KeyEnter) {
		a.openBillForm(&b)
	}
	if c.Shortcut(0, ui.KeySpace) && payable(b, now) {
		a.askPaid(b)
	}
}

// askPaid：在行下展开「本期实付」，金额先填账单上的。
func (a *app) askPaid(b store.Bill) {
	a.paying, a.payAmount = b.ID, ""
	if b.Amount != 0 {
		a.payAmount = fmtAmount(b.Amount)
	}
}

// taskHints：提醒页底部的键位提示，跟着子页和键盘焦点变；没有焦点为空。
func (a *app) taskHints() [][2]string {
	now := a.now()
	if a.hbar() || a.triage != nil || a.taskQuickFocused {
		return nil
	}
	if a.taskSub == 2 {
		b, ok := a.billByID(a.billFocus)
		if !ok || a.paying != "" || !slices.Contains(a.billNavIDs(now), b.ID) {
			return nil
		}
		hints := [][2]string{{"⏎", tr("编辑")}}
		if payable(b, now) {
			hints = append(hints, [2]string{"Space", tr("标记已还")})
		}
		return hints
	}
	ids := a.taskNavIDs(now)
	if a.taskSub == 0 {
		ids = a.todayNavIDs(now)
	}
	if !slices.Contains(ids, a.taskFocus) {
		return nil
	}
	return [][2]string{{"Space", tr("完成")}, {"⏎", tr("编辑")}, {"t / m / w", trAs("改到期", "Reschedule")}}
}
