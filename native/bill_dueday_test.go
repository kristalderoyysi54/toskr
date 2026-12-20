package main

import (
	"slices"
	"testing"
	"time"

	"github.com/toskr/native/internal/store"
)

// 2 月里填「每月 31 日还款」：本期停在 28 日，但表单、列表都还是 31 日，下期回到 3/31。
func TestBillForm31stInFebruary(t *testing.T) {
	a, tt := testApp(t)
	day := func(m, d int) time.Time { return time.Date(2027, time.Month(m), d, 0, 0, 0, 0, time.Local) }
	now := day(2, 10)
	a.clock = func() time.Time { return now }
	a.patchSettings(func(x *store.Settings) { x.SubscriptionsEnabled = true })
	a.openBillForm(nil)
	a.billForm.kind, a.billForm.name, a.billForm.repayDay = 1, "招行", "31"
	a.saveBillForm()
	b := a.store.Bills()[0]
	if !b.NextDueAt.Equal(day(2, 28)) || b.PayDay() != 31 {
		t.Fatalf("%+v", b)
	}
	a.openBillForm(&b)
	if a.billForm.repayDay != "31" {
		t.Fatalf("再打开编辑应还是 31 日，实为 %s", a.billForm.repayDay)
	}
	a.saveBillForm()
	a.switchPage(pageTasks)
	a.taskSub = 2
	tt.Frame()
	if !slices.Contains(tt.Texts(), "每月 31 日还款") {
		t.Fatalf("列表应写 31 日：%v", tt.Texts())
	}
	_ = a.store.MarkPaid(b.ID, 1, now)
	if b = a.store.Bills()[0]; !b.NextDueAt.Equal(day(3, 31)) {
		t.Fatalf("下一期应是 3/31：%v", b.NextDueAt)
	}

	sub := a.store.AddBill(store.Bill{Kind: "subscription", Name: "云盘", Amount: 10, Cycle: "monthly", NextDueAt: day(2, 28), DueDay: 31})
	var got []time.Time
	for _, c := range upcomingCharges([]store.Bill{sub}, now, 90) {
		got = append(got, c.at)
	}
	if !slices.EqualFunc(got, []time.Time{day(2, 28), day(3, 31), day(4, 30)}, time.Time.Equal) {
		t.Fatalf("未来扣款：%v", got)
	}
	a.openBillForm(&sub)
	a.billForm.due = day(4, 30) // 自己挑了 4/30：就按 30 日
	a.saveBillForm()
	i := slices.IndexFunc(a.store.Bills(), func(x store.Bill) bool { return x.ID == sub.ID })
	if x := a.store.Bills()[i]; x.PayDay() != 30 {
		t.Fatalf("应按新选的 30 日：%+v", x)
	}
}
