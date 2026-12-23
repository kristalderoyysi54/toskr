package main

import (
	"errors"
	"slices"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"

	"github.com/toskr/native/internal/store"
)

func overdueSeed(t *testing.T) (*app, *ui.Tester, store.Bill) {
	a, tt, _ := rdSeed(t)
	card := a.store.AddBill(store.Bill{Kind: "creditCard", Name: "浦发信用卡", Amount: 512, Cycle: "monthly", NextDueAt: dayStart(rdNow).AddDate(0, 0, -2), Status: "active"})
	a.reload()
	return a, tt, card
}

// 任5：过了还款日没标记已还的卡，「即将到期」最上面单列，摘要和今天页都看得到，「标记已还」不用悬停。
func TestOverdueCardStaysVisible(t *testing.T) {
	a, tt, card := overdueSeed(t)
	a.taskSub = 2
	tt.SetSize(360, 1100)
	tt.Frame()
	tt.Frame()
	for _, s := range []string{"已逾期", "浦发信用卡", "逾期 2 天", "1 笔逾期", "未来 7 天有 3 笔到期"} {
		if !tt.HasText(s) {
			t.Fatalf("订阅页缺 %q %v", s, tt.Texts())
		}
	}
	over, _ := tt.Find("浦发信用卡")
	if today, _ := tt.Find("Netflix"); over.Y > today.Y {
		t.Fatal("逾期的排最前")
	}
	rdShot(t, a, "bill-overdue", 1100)
	tt.Move(5, 5) // 不悬停在行上
	tt.Frame()
	if err := tt.Click("标记已还"); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	tt.Frame()
	tt.Key(0, ui.KeyEnter)
	tt.Frame()
	if i := slices.IndexFunc(a.bills, func(b store.Bill) bool { return b.ID == card.ID }); !a.bills[i].NextDueAt.After(rdNow) {
		t.Fatal("标记已还后进入下一期")
	}
	if tt.HasText("1 笔逾期") {
		t.Fatal("还清后摘要不再写逾期")
	}

	a, tt, _ = overdueSeed(t)
	a.taskSub = 0
	tt.SetSize(360, 1100)
	tt.Frame()
	if !tt.HasText("逾期未还") || !tt.HasText("浦发信用卡") || !tt.HasText("今天扣款") {
		t.Fatalf("今天页要先列逾期的卡 %v", tt.Texts())
	}
	rdShot(t, a, "bill-overdue-today", 1300)
}

// 任5：逾期后每天 9:00 起提醒一次，气泡里能直接标记已还并撤销；暂停的不提醒。
func TestOverdueCardRemindsDaily(t *testing.T) {
	a, _, card := overdueSeed(t)
	old := sysNotify
	t.Cleanup(func() { sysNotify = old })
	sysNotify = func(*app, string, string, string) error { return errors.New("denied") }
	due := func(now time.Time) int {
		n := 0
		for _, r := range a.store.BillsToRemind(now) {
			if r.Days < 0 {
				n++
			}
		}
		return n
	}
	day := dayStart(rdNow)
	if due(day.Add(8*time.Hour)) != 0 {
		t.Fatal("9 点前不提醒")
	}
	a.patchSettings(func(s *store.Settings) { s.DueReminders = true })
	for _, x := range a.store.Tasks() { // 只看账单：任务的到期气泡另有用例
		_, _, _ = a.store.DeleteTask(x.ID)
	}
	for _, b := range a.store.Bills() { // 只留这张卡：几笔一起到的另有用例
		if b.ID != card.ID {
			a.store.DeleteBill(b.ID)
		}
	}
	a.remind(day.Add(9 * time.Hour))
	a.drainUpdates()
	if a.hudKind != "due" || a.hudActLabel != "标记已还" {
		t.Fatalf("应出带「标记已还」的提醒 %q %q %q", a.hudKind, a.hudText, a.hudActLabel)
	}
	if due(day.Add(10*time.Hour)) != 0 {
		t.Fatal("同一天只提醒一次")
	}
	if due(day.AddDate(0, 0, 1).Add(9*time.Hour)) != 1 {
		t.Fatal("第二天再提醒")
	}
	a.hudActNow()
	get := func() store.Bill {
		bs := a.store.Bills()
		return bs[slices.IndexFunc(bs, func(b store.Bill) bool { return b.ID == card.ID })]
	}
	if !get().NextDueAt.After(rdNow) || a.hudUndo == nil {
		t.Fatal("点「标记已还」应记账并可撤销")
	}
	a.hudUndo()
	if b := get(); !b.NextDueAt.Equal(card.NextDueAt) || len(b.History) != 0 {
		t.Fatalf("撤销应回到逾期那期 %+v", b)
	}
	if due(day.AddDate(0, 0, 1).Add(10*time.Hour)) != 0 {
		t.Fatal("撤销后当天不重复提醒")
	}
	b := get()
	b.Status = "paused"
	_ = a.store.UpdateBill(b)
	if due(day.AddDate(0, 0, 2).Add(9*time.Hour)) != 0 {
		t.Fatal("暂停的不提醒")
	}
}
