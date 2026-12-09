package store

import (
	"bytes"
	"slices"
	"testing"
	"time"
)

func d(m time.Month, day int) time.Time { return time.Date(2026, m, day, 0, 0, 0, 0, time.Local) }

// 免费试用期内的往期不补记：每周 $10，12/1 开始、试用到 12/14、12/15 首扣 → 账本无记录。
func TestAddBillBackfillSkipsTrial(t *testing.T) {
	s, _ := OpenDir(t.TempDir(), bytes.Repeat([]byte{6}, 32))
	b := s.AddBill(Bill{Kind: "subscription", Name: "X", Amount: 10, Cycle: "weekly", StartedAt: d(12, 1), TrialUntil: d(12, 14), NextDueAt: d(12, 15)})
	if len(b.History) != 0 {
		t.Fatalf("试用期被记成付款：%+v", b.History)
	}
	// 试用截止日当天到期也算免费（含当天），之后的期照常补记
	b = s.AddBill(Bill{Kind: "subscription", Name: "Y", Amount: 10, Cycle: "weekly", StartedAt: d(11, 17), TrialUntil: d(11, 24), NextDueAt: d(12, 15)})
	if len(b.History) != 2 || !b.History[0].Period.Equal(d(12, 1)) || !b.History[1].Period.Equal(d(12, 8)) {
		t.Fatalf("%+v", b.History)
	}
}

// 自动续期滚过试用期内的到期日时不记付款。
func TestRollForwardSkipsTrial(t *testing.T) {
	s, _ := OpenDir(t.TempDir(), bytes.Repeat([]byte{6}, 32))
	s.AddBill(Bill{Kind: "subscription", Name: "X", Amount: 10, Cycle: "weekly", TrialUntil: d(12, 8), NextDueAt: d(12, 1)})
	if n := s.RollForward(d(12, 16)); n != 3 {
		t.Fatalf("rolled %d", n)
	}
	b := s.Bills()[0]
	if len(b.History) != 1 || !b.History[0].Period.Equal(d(12, 15)) || !b.NextDueAt.Equal(d(12, 22)) {
		t.Fatalf("%+v next=%v", b.History, b.NextDueAt)
	}
}

// 只改试用截止日：重置试用提醒、保留续费提醒；只改续费日则反过来。
func TestUpdateBillResetsRemindersSeparately(t *testing.T) {
	s, _ := OpenDir(t.TempDir(), bytes.Repeat([]byte{6}, 32))
	s.AddBill(Bill{Kind: "subscription", Name: "X", Amount: 10, Cycle: "monthly", RemindDays: []int{3}, TrialUntil: d(12, 8), NextDueAt: d(12, 10)})
	// 12/7：续费提前 3 天 + 试用结束前 1 天各提醒一次
	if r := s.BillsToRemind(d(12, 7).Add(9 * time.Hour)); len(r) != 2 {
		t.Fatalf("12/7 提醒 %+v", r)
	}
	b := s.Bills()[0]
	b.TrialUntil = d(12, 10)
	_ = s.UpdateBill(b)
	if got := s.Bills()[0].Reminded; !slices.Equal(got, []int{3}) {
		t.Fatalf("只改试用截止日后 Reminded=%v", got)
	}
	if r := s.BillsToRemind(d(12, 7).Add(10 * time.Hour)); len(r) != 0 {
		t.Fatalf("续费提醒重复：%+v", r)
	}
	if r := s.BillsToRemind(d(12, 9).Add(9 * time.Hour)); len(r) != 1 || !r[0].Trial || r[0].Days != 1 {
		t.Fatalf("12/9 应有新试用提醒：%+v", r)
	}
	// 只改续费日：续费档重置，试用档保留
	b = s.Bills()[0]
	b.NextDueAt = d(12, 20)
	_ = s.UpdateBill(b)
	if got := s.Bills()[0].Reminded; !slices.Equal(got, []int{trialRemindKey(1)}) {
		t.Fatalf("只改续费日后 Reminded=%v", got)
	}
}
