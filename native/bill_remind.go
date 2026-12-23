package main

import (
	"fmt"
	"slices"
	"strings"

	"github.com/toskr/native/internal/diag"
	"github.com/toskr/native/internal/store"
)

// 账单提醒：和任务一样按「任务提醒方式」出气泡、系统通知或两者。气泡挂到处理完为止；同时到的几笔合成一个。

// billRemindText：提醒的标题与小字。
func billRemindText(r store.BillReminder, cur string) (title, sub string) {
	b := r.Bill
	amt := ""
	if b.Amount != 0 {
		amt = money(billCur(b, cur), b.Amount)
	}
	switch card := b.Kind == "creditCard"; {
	case r.Days < 0:
		return trn("%s 已逾期 %d 天", b.Name, -r.Days), amt
	case r.Trial:
		title = fmt.Sprintf(tr("%s · 试用今天结束"), b.Name)
		if r.Days > 0 {
			title = fmt.Sprintf(tr("%s · 试用明天结束"), b.Name)
		}
		return title, fmt.Sprintf(tr("之后自动扣 %s，不用了记得取消"), amt)
	case card && r.Days == 0:
		return fmt.Sprintf(tr("%s · 今天还款"), b.Name), amt
	case card:
		return trn("%s · %d 天后还款", b.Name, r.Days), amt
	case r.Days == 0:
		return fmt.Sprintf(tr("%s · 今天扣款"), b.Name), amt
	}
	return trn("%s · %d 天后扣款", b.Name, r.Days), amt
}

func (a *app) remindBills(rs []store.BillReminder) {
	st := a.store.Settings()
	body := func() (id, s string) {
		if len(rs) > 1 {
			_, names := billNames(rs)
			return "bill-", names
		}
		title, sub := billRemindText(rs[0], st.Currency)
		return "bill-" + rs[0].Bill.ID, strings.TrimSuffix(title+" · "+sub, " · ")
	}
	bubble := func() {
		for _, r := range rs {
			a.billPend = append(slices.DeleteFunc(a.billPend, func(x store.BillReminder) bool { return x.Bill.ID == r.Bill.ID }), r)
		}
		busy := len(a.duePend) > 0 || a.hud != nil && a.hud.IsVisible() && a.hudHover && len(a.hudBills) == 0
		if !busy { // 任务的到期气泡正挂着、鼠标停在别的气泡上：等它收起再出
			a.raiseDue()
		}
	}
	a.panelUpdate(func() {
		if st.ReminderVia != "system" {
			bubble()
		}
		if st.ReminderVia == "system" || st.ReminderVia == "both" {
			id, s := body()
			if err := sysNotify(a, id, tr("账单提醒"), s); err != nil {
				diag.Push("通知失败(%v)", err)
				if st.ReminderVia == "system" {
					bubble()
				}
			}
		}
	})
}

func billNames(rs []store.BillReminder) (ids []string, names string) {
	var ns []string
	for _, r := range rs {
		ids, ns = append(ids, r.Bill.ID), append(ns, r.Bill.Name)
	}
	return ids, strings.Join(ns, tr("、"))
}

// raiseBills：按还没处理的账单提醒出气泡。一笔时能直接处理，几笔时去订阅页。
func (a *app) raiseBills() {
	a.pruneBills()
	if len(a.billPend) == 0 {
		return
	}
	r := a.billPend[0]
	ids, names := billNames(a.billPend)
	if len(a.billPend) > 1 {
		a.showHUDForce("due", trn("%d 笔账单提醒", len(a.billPend)))
		a.hudSub, a.hudBills = names, ids
		a.hudOfferAction(tr("去处理"), "credit-card", a.openBills)
		return
	}
	title, sub := billRemindText(r, a.store.Settings().Currency)
	a.showHUDForce("due", title)
	a.hudSub, a.hudBills = sub, ids
	if r.Bill.Kind == "creditCard" {
		a.hudOfferAction(tr("标记已还"), "check", func() { a.markPaidNow(r.Bill) })
		return
	}
	a.hudOfferAction(tr("还在用"), "check", func() {
		if b, ok := a.billByID(r.Bill.ID); ok {
			b.KeptFor = b.NextDueAt
			_ = a.store.UpdateBill(b)
			a.reload()
		}
	})
	a.hudAct2Label, a.hudAct2 = tr("已取消"), func() {
		b, ok := a.billByID(r.Bill.ID)
		if !ok {
			return
		}
		before := b
		b.Status = "canceled"
		_ = a.store.UpdateBill(b)
		a.showHUDUndo("ok", fmt.Sprintf(tr("已标记取消「%s」"), b.Name), func() {
			_ = a.store.UpdateBill(before)
			a.reload()
		})
		a.reload()
	}
}

func (a *app) billByID(id string) (store.Bill, bool) {
	for _, b := range a.store.Bills() {
		if b.ID == id {
			return b, true
		}
	}
	return store.Bill{}, false
}

// pruneBills：已处理的去掉（还了、暂停、取消、删了、确认还在用、换了日期）。
func (a *app) pruneBills() bool {
	n := len(a.billPend)
	a.billPend = slices.DeleteFunc(a.billPend, func(r store.BillReminder) bool {
		b, ok := a.billByID(r.Bill.ID)
		return !ok || b.Status != "active" || !b.NextDueAt.Equal(r.Bill.NextDueAt) || !b.KeptFor.Equal(r.Bill.KeptFor)
	})
	return len(a.billPend) != n
}

func (a *app) syncBills() {
	if len(a.billPend) == 0 || !a.pruneBills() || len(a.hudBills) == 0 {
		return
	}
	if len(a.billPend) == 0 {
		a.dismissHUD()
		return
	}
	a.raiseBills()
}

func init() {
	for k, v := range map[string]string{
		"任务已删除": "Task was deleted", "账单已删除": "Bill was deleted",
		"%s · 试用今天结束": "%s · trial ends today", "%s · 试用明天结束": "%s · trial ends tomorrow",
		"之后自动扣 %s，不用了记得取消": "Then charges %s. Cancel if you don't need it",
		"%s · 今天还款":        "%s · payment due today", "%s · %d 天后还款": "%s · payment due in %d {day|days}",
		"%s · 今天扣款": "%s · charges today", "%s · %d 天后扣款": "%s · charges in %d {day|days}",
		"%d 笔账单提醒": "%d {bill|bills} coming up", "Toskr 没开时不提醒，下次打开补上": "Missed while Toskr is closed? Shown next time",
	} {
		if _, ok := en[k]; !ok {
			en[k] = v
		}
	}
}
