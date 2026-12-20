package store

import (
	"bytes"
	"encoding/json"
	"slices"
	"testing"
	"time"
)

func bday(y, m, d int) time.Time { return time.Date(y, time.Month(m), d, 0, 0, 0, 0, time.Local) }

func billDue(t *testing.T, s *Store, id string) Bill {
	t.Helper()
	i := slices.IndexFunc(s.Bills(), func(b Bill) bool { return b.ID == id })
	if i < 0 {
		t.Fatal("账单不见了")
	}
	return s.Bills()[i]
}

// 31 日扣款的账单过了小月要回到 31 日，不能一直停在 28 日。
func TestBillReturnsToDueDay(t *testing.T) {
	for _, c := range []struct {
		kind, cycle string
		dues        []time.Time
	}{
		{"subscription", "monthly", []time.Time{bday(2027, 1, 31), bday(2027, 2, 28), bday(2027, 3, 31), bday(2027, 4, 30), bday(2027, 5, 31)}},
		{"subscription", "monthly", []time.Time{bday(2027, 1, 30), bday(2027, 2, 28), bday(2027, 3, 30), bday(2027, 4, 30), bday(2027, 5, 30)}},
		{"creditCard", "monthly", []time.Time{bday(2028, 1, 31), bday(2028, 2, 29), bday(2028, 3, 31), bday(2028, 4, 30)}},
		{"subscription", "quarterly", []time.Time{bday(2026, 8, 31), bday(2026, 11, 30), bday(2027, 2, 28), bday(2027, 5, 31)}},
		{"subscription", "semiannual", []time.Time{bday(2026, 8, 31), bday(2027, 2, 28), bday(2027, 8, 31)}},
		{"subscription", "yearly", []time.Time{bday(2028, 2, 29), bday(2029, 2, 28), bday(2030, 2, 28), bday(2031, 2, 28), bday(2032, 2, 29)}},
		{"subscription", "weekly", []time.Time{bday(2027, 1, 31), bday(2027, 2, 7), bday(2027, 2, 14), bday(2027, 2, 21), bday(2027, 2, 28), bday(2027, 3, 7)}},
	} {
		s, _ := OpenDir(t.TempDir(), bytes.Repeat([]byte{6}, 32))
		b := s.AddBill(Bill{Kind: c.kind, Name: "x", Amount: 1, Cycle: c.cycle, NextDueAt: c.dues[0]})
		for i, want := range c.dues[1:] {
			ahead := billDue(t, s, b.ID)
			for due, k := ahead.NextDueAt, i+1; k < len(c.dues); k++ { // 从任一期往后预测，也要和真推进的一样
				if due = ahead.Advance(due); !due.Equal(c.dues[k]) {
					t.Fatalf("%s 从 %v 预测第 %d 期得 %v，应 %v", c.cycle, ahead.NextDueAt, k, due, c.dues[k])
				}
			}
			if c.kind == "creditCard" {
				_ = s.MarkPaid(b.ID, 1, c.dues[i])
				if got := billDue(t, s, b.ID); !CardPaidForCurrentCycle(got, c.dues[i]) {
					t.Fatalf("还过 %v 这期，应认得出本期已还：%+v", c.dues[i], got)
				}
			} else if n := s.RollForward(c.dues[i].AddDate(0, 0, 1)); n != 1 {
				t.Fatalf("应续 1 期，实为 %d", n)
			}
			if got := billDue(t, s, b.ID).NextDueAt; !got.Equal(want) {
				t.Fatalf("%s %s：%v 的下一期是 %v，应 %v", c.kind, c.cycle, c.dues[i], got, want)
			}
		}
	}
}

// 停在小月月末时改了到期日，就按新的日子算；改别的不影响原定日。
func TestBillDueDayFollowsEdit(t *testing.T) {
	s, _ := OpenDir(t.TempDir(), bytes.Repeat([]byte{6}, 32))
	b := s.AddBill(Bill{Kind: "subscription", Name: "x", Cycle: "monthly", NextDueAt: bday(2027, 2, 28), DueDay: 31})
	b.Amount = 5
	_ = s.UpdateBill(b)
	if got := billDue(t, s, b.ID); got.PayDay() != 31 {
		t.Fatalf("改金额不应动原定日：%+v", got)
	}
	b.NextDueAt = bday(2027, 3, 15)
	_ = s.UpdateBill(b)
	if got := billDue(t, s, b.ID); got.DueDay != 0 || !got.Advance(got.NextDueAt).Equal(bday(2027, 4, 15)) {
		t.Fatalf("应按 15 日：%+v", got)
	}
}

// 填了开始日期：往期按开始那天补记；下次续费正好是它推到的小月月末时，记下原定日。
func TestAddBillFromMonthEnd(t *testing.T) {
	s, _ := OpenDir(t.TempDir(), bytes.Repeat([]byte{6}, 32))
	b := s.AddBill(Bill{Kind: "subscription", Name: "x", Cycle: "monthly", StartedAt: bday(2027, 1, 31), NextDueAt: bday(2027, 5, 31)})
	var got []int
	for _, p := range b.History {
		got = append(got, p.Period.Day())
	}
	if !slices.Equal(got, []int{31, 28, 31, 30}) {
		t.Fatalf("补记的往期：%v", got)
	}
	if b = s.AddBill(Bill{Kind: "subscription", Name: "y", Cycle: "monthly", StartedAt: bday(2027, 1, 31), NextDueAt: bday(2027, 2, 28)}); b.PayDay() != 31 {
		t.Fatalf("应记下 31 日：%+v", b)
	}
	if b = s.AddBill(Bill{Kind: "subscription", Name: "z", Cycle: "monthly", StartedAt: bday(2027, 1, 31), NextDueAt: bday(2027, 2, 20)}); b.PayDay() != 20 {
		t.Fatalf("用户填的是 20 日：%+v", b)
	}
}

// 旧数据里已经漂走的账单：能从记账接回去的改回原定日，拿不准的不动；新版本的数据不再猜。
func TestSnapshotRestoresDueDay(t *testing.T) {
	pay := func(ds ...time.Time) (out []Payment) {
		for _, d := range ds {
			out = append(out, Payment{At: d, Period: d})
		}
		return out
	}
	drift := pay(bday(2026, 8, 31), bday(2026, 9, 30), bday(2026, 10, 30), bday(2026, 11, 30))
	load := func(version int, b Bill) Bill {
		raw, err := json.Marshal(snapshot{Version: version, Bills: []Bill{b}})
		if err != nil {
			t.Fatal(err)
		}
		var sn snapshot
		if err := json.Unmarshal(raw, &sn); err != nil || sn.Version != version {
			t.Fatal(err, sn.Version)
		}
		return sn.Bills[0]
	}
	made := bday(2026, 8, 1)
	for _, c := range []struct {
		name string
		v    int
		in   Bill
		due  time.Time
		day  int
	}{
		{"漂到 30 日", 31, Bill{Cycle: "monthly", CreatedAt: made, NextDueAt: bday(2026, 12, 30), History: drift}, bday(2026, 12, 31), 31},
		{"正停在小月月末", 31, Bill{Cycle: "monthly", CreatedAt: made, NextDueAt: bday(2026, 9, 30), History: drift[:1]}, bday(2026, 9, 30), 31},
		{"本来就是 15 日", 31, Bill{Cycle: "monthly", CreatedAt: made, NextDueAt: bday(2026, 12, 15), History: pay(bday(2026, 10, 15), bday(2026, 11, 15))}, bday(2026, 12, 15), 15},
		{"中途手动改过", 31, Bill{Cycle: "monthly", CreatedAt: made, NextDueAt: bday(2026, 12, 20), History: drift}, bday(2026, 12, 20), 20},
		{"创建前补记的往期不算", 31, Bill{Cycle: "monthly", CreatedAt: bday(2026, 12, 5), StartedAt: bday(2026, 8, 31), NextDueAt: bday(2026, 12, 30), History: drift}, bday(2026, 12, 30), 30},
		{"新版本的数据", 32, Bill{Cycle: "monthly", CreatedAt: made, NextDueAt: bday(2026, 12, 30), History: drift}, bday(2026, 12, 30), 30},
	} {
		c.in.Reminded, c.in.PeriodFor, c.in.KeptFor = []int{3, trialRemindKey(1)}, c.in.NextDueAt, c.in.NextDueAt
		got := load(c.v, c.in)
		if !got.NextDueAt.Equal(c.due) || got.PayDay() != c.day || !got.PeriodFor.Equal(c.due) || !got.KeptFor.Equal(c.due) {
			t.Errorf("%s：%+v", c.name, got)
		}
		want := []int{3, trialRemindKey(1)}
		if !c.due.Equal(c.in.NextDueAt) { // 日期改了：扣款提醒重新来，试用提醒保留
			want = want[1:]
		}
		if !slices.Equal(got.Reminded, want) {
			t.Errorf("%s 提醒档：%v", c.name, got.Reminded)
		}
	}
}
