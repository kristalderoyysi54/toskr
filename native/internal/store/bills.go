package store

import (
	"slices"
	"strings"
	"time"
)

// Bill 是订阅 / 信用卡还款。语义参照 Tauri 版 lib/bills.ts。
type Bill struct {
	ID        string    `json:"id"`
	Kind      string    `json:"kind"` // subscription | creditCard
	Name      string    `json:"name"`
	Amount    float64   `json:"amount"`
	Currency  string    `json:"currency,omitempty"`
	Cycle     string    `json:"cycle"` // weekly | monthly | quarterly | semiannual | yearly
	NextDueAt time.Time `json:"nextDueAt"`
	// 原定的扣款 / 还款日：本期被小月钳到月末时由它让下一期回到原定日（1/31 → 2/28 → 3/31）；0 = 就是到期日那天（见 PayDay）
	DueDay     int       `json:"dueDay,omitempty"`
	Status     string    `json:"status"` // active | paused | canceled
	RemindDays []int     `json:"remindDays,omitempty"`
	Reminded   []int     `json:"reminded,omitempty"` // 当前账期已提醒的档位
	PayMethod  string    `json:"payMethod,omitempty"`
	History    []Payment `json:"history,omitempty"`
	// 与 Tauri Bill 同名字段
	IconFile      string    `json:"iconFile,omitempty"`      // 媒体库里的站点图标
	FallbackColor string    `json:"fallbackColor,omitempty"` // 首字色块兜底色
	Category      string    `json:"category,omitempty"`
	Note          string    `json:"note,omitempty"`
	StartedAt     time.Time `json:"startedAt,omitzero"`
	CreatedAt     time.Time `json:"createdAt,omitzero"`
	CatalogID     string    `json:"catalogId,omitempty"`
	// 免费试用截止日（含当天）：之前不算扣款，结束前提醒（原生版新增）
	TrialUntil time.Time `json:"trialUntil,omitzero"`
	// 信用卡本期账单金额（每期不同）：PeriodFor 是它对应的到期日；与 NextDueAt 不同期即视为「待填」
	PeriodAmount float64   `json:"periodAmount,omitempty"`
	PeriodFor    time.Time `json:"periodFor,omitzero"`
	// 扣费前「还在用」确认过的那一期（= 当时的 NextDueAt）：同一期不再问
	KeptFor time.Time `json:"keptFor,omitzero"`
}

// trialRemindKey：试用结束前提醒档在 Reminded 里的记法（与扣款提醒档的非负天数区分）。
func trialRemindKey(days int) int { return -100 - days }

// inTrial：该期到期日落在免费试用内（试用截止日含当天），不算扣款。
func (b Bill) inTrial(due time.Time) bool {
	if b.TrialUntil.IsZero() {
		return false
	}
	end := time.Date(b.TrialUntil.Year(), b.TrialUntil.Month(), b.TrialUntil.Day(), 0, 0, 0, 0, due.Location())
	return due.Before(end.AddDate(0, 0, 1))
}

// TrialDays：距试用结束还有几天（含当天为 0）；没有试用或已结束返回 -1。
func (b Bill) TrialDays(now time.Time) int {
	if b.TrialUntil.IsZero() {
		return -1
	}
	today := time.Date(now.Year(), now.Month(), now.Day(), 0, 0, 0, 0, now.Location())
	end := time.Date(b.TrialUntil.Year(), b.TrialUntil.Month(), b.TrialUntil.Day(), 0, 0, 0, 0, now.Location())
	if end.Before(today) {
		return -1
	}
	return int(end.Sub(today).Hours()/24 + 0.5)
}

// OverdueDays：在用的信用卡过了还款日几天还没标记已还；没逾期返回 0。订阅会自动续到下一期，不算。
func (b Bill) OverdueDays(now time.Time) int {
	if b.Kind != "creditCard" || b.Status != "active" {
		return 0
	}
	today := time.Date(now.Year(), now.Month(), now.Day(), 0, 0, 0, 0, now.Location())
	due := b.NextDueAt.In(now.Location())
	due = time.Date(due.Year(), due.Month(), due.Day(), 0, 0, 0, 0, now.Location())
	return max(0, int(today.Sub(due).Hours()/24+0.5))
}

type Payment struct {
	At     time.Time `json:"at"`
	Amount float64   `json:"amount"`
	Period time.Time `json:"periodDueAt,omitzero"` // 记的是哪一期（推进前的到期日）
	Manual bool      `json:"manual,omitempty"`     // 手工「标记已还」；自动续期为 false
}

// CardPaidForCurrentCycle：信用卡本期已还（有一笔手工记账，其账期推进一个周期恰为当前到期日）。
func CardPaidForCurrentCycle(b Bill, now time.Time) bool {
	if b.Kind != "creditCard" || !b.NextDueAt.After(now) {
		return false
	}
	for _, p := range b.History {
		if p.Manual && !p.Period.IsZero() && b.Advance(p.Period).Equal(b.NextDueAt) {
			return true
		}
	}
	return false
}

const BillHistoryMax = 60 // 每张账单只留最近几笔

func (s *Store) Bills() []Bill { s.mu.Lock(); defer s.mu.Unlock(); return slices.Clone(s.bills) }
func (s *Store) billIndex(id string) int {
	return slices.IndexFunc(s.bills, func(b Bill) bool { return b.ID == id })
}

func (s *Store) AddBill(b Bill) Bill {
	if b.Name = strings.TrimSpace(b.Name); b.Name == "" {
		return Bill{}
	}
	b.ID = newID()
	if b.Status == "" {
		b.Status = "active"
	}
	if b.Cycle == "" || b.Kind == "creditCard" {
		b.Cycle = "monthly"
	}
	if b.RemindDays == nil {
		b.RemindDays = []int{3, 0}
	}
	b.setDue(b.NextDueAt, b.PayDay()) // 这一期落得到原定日就不用记
	if b.Kind == "subscription" && !b.StartedAt.IsZero() && len(b.History) == 0 {
		b.Backfill()
	}
	_ = s.mutate(func() bool { s.bills = append(s.bills, b); return true })
	return b
}

// Backfill 按开始日期重建往期（同 Tauri backfillHistoryEvents）：开始以来、下一期之前每期一笔。原来就记着的那期沿用当时的金额。
func (b *Bill) Backfill() {
	old := b.History
	var periods []time.Time
	first := Bill{Cycle: b.Cycle, NextDueAt: b.StartedAt}
	due := b.StartedAt
	for guard := 0; due.Before(b.NextDueAt) && guard < 400; guard++ {
		periods = append(periods, due)
		due = first.Advance(due)
	}
	if b.DueDay == 0 && due.Equal(b.NextDueAt) { // 从开始那天一期期推过来正好是它：停在小月月末的话，原定日是开始那天
		b.setDue(due, first.PayDay())
	}
	b.History = nil
	for _, p := range periods[max(0, len(periods)-BillHistoryMax):] {
		if b.inTrial(p) {
			continue
		}
		pay := Payment{At: p, Amount: b.Amount, Period: p}
		if i := slices.IndexFunc(old, func(x Payment) bool { return x.Period.Equal(p) }); i >= 0 {
			pay = old[i]
		}
		b.History = append(b.History, pay)
	}
}

// ResumeBill 恢复启用：下次到期推到今天起的第一期，停着的那几期不记账。返回改后的账单。
func (s *Store) ResumeBill(id string, now time.Time) (out Bill, err error) {
	today := time.Date(now.Year(), now.Month(), now.Day(), 0, 0, 0, 0, now.Location())
	err = s.mutate(func() bool {
		i := s.billIndex(id)
		if i < 0 {
			return false
		}
		b := &s.bills[i]
		b.Status = "active"
		for b.NextDueAt.Before(today) {
			b.setDue(b.Advance(b.NextDueAt), b.PayDay())
			b.Reminded = slices.DeleteFunc(slices.Clone(b.Reminded), func(k int) bool { return k > trialRemindKey(0) })
		}
		out = *b
		return true
	})
	return out, err
}

func (s *Store) UpdateBill(b Bill) error {
	return s.mutate(func() bool {
		i := s.billIndex(b.ID)
		if i < 0 {
			return false
		}
		// 续费日与试用截止日各管各的提醒档：只改其一时只重置那一组，另一组的已提醒记录保留
		dueChanged := !s.bills[i].NextDueAt.Equal(b.NextDueAt)
		b.setDue(b.NextDueAt, b.PayDay()) // 到期日已经不是被钳到的月末：原定日作废
		trialChanged := !s.bills[i].TrialUntil.Equal(b.TrialUntil)
		if dueChanged || trialChanged {
			b.Reminded = slices.DeleteFunc(slices.Clone(b.Reminded), func(k int) bool {
				if k <= trialRemindKey(0) {
					return trialChanged
				}
				return dueChanged
			})
		}
		s.bills[i] = b
		return true
	})
}

func (s *Store) DeleteBill(id string) bool {
	ok := false
	_ = s.mutate(func() bool {
		i := s.billIndex(id)
		if i < 0 {
			return false
		}
		s.bills, ok = slices.Delete(s.bills, i, i+1), true
		return true
	})
	return ok
}

// MarkPaid 记一笔付款并把下次到期推进一个周期。
func (s *Store) MarkPaid(id string, amount float64, at time.Time) error {
	return s.mutate(func() bool {
		i := s.billIndex(id)
		if i < 0 {
			return false
		}
		b := &s.bills[i]
		b.History = append(b.History, Payment{At: at, Amount: amount, Period: b.NextDueAt, Manual: true})
		if len(b.History) > BillHistoryMax {
			b.History = b.History[len(b.History)-BillHistoryMax:]
		}
		b.setDue(b.Advance(b.NextDueAt), b.PayDay())
		b.Reminded = nil
		return true
	})
}

// RollForward 把已过期的活跃订阅自动续到未来（订阅默认自动扣费，信用卡不滚动），
// 每滚一期记一笔历史付款。返回滚动的期数。
func (s *Store) RollForward(now time.Time) int {
	rolled := 0
	_ = s.mutate(func() bool {
		today := time.Date(now.Year(), now.Month(), now.Day(), 0, 0, 0, 0, now.Location())
		for i := range s.bills {
			b := &s.bills[i]
			if b.Kind != "subscription" || b.Status != "active" {
				continue
			}
			for b.NextDueAt.Before(today) {
				if !b.inTrial(b.NextDueAt) {
					b.History = append(b.History, Payment{At: b.NextDueAt, Amount: b.Amount, Period: b.NextDueAt})
				}
				b.setDue(b.Advance(b.NextDueAt), b.PayDay())
				b.Reminded = nil
				rolled++
			}
			if len(b.History) > BillHistoryMax {
				b.History = b.History[len(b.History)-BillHistoryMax:]
			}
		}
		return rolled > 0
	})
	return rolled
}

// SkipPassedReminders：新建或改了账单时，已经过去的提醒档不算漏掉的。
func (s *Store) SkipPassedReminders(id string, now time.Time) {
	today := time.Date(now.Year(), now.Month(), now.Day(), 0, 0, 0, 0, now.Location())
	_ = s.mutate(func() bool {
		i := s.billIndex(id)
		if i < 0 {
			return false
		}
		b := &s.bills[i]
		days, n := int(b.NextDueAt.Sub(today).Hours()/24), len(b.Reminded)
		for _, d := range b.RemindDays {
			if days < d && !slices.Contains(b.Reminded, d) {
				b.Reminded = append(slices.Clone(b.Reminded), d)
			}
		}
		return len(b.Reminded) != n
	})
}

// BillsToRemind 返回现在应提醒的（账单, 剩余天数），并记入已提醒档位。每天 9:00 起；那天没开着的，下次打开补最近一档。
func (s *Store) BillsToRemind(now time.Time) []BillReminder {
	var out []BillReminder
	if now.Hour() < 9 {
		return nil
	}
	today := time.Date(now.Year(), now.Month(), now.Day(), 0, 0, 0, 0, now.Location())
	_ = s.mutate(func() bool {
		for i := range s.bills {
			b := &s.bills[i]
			if b.Status != "active" {
				continue
			}
			days := int(b.NextDueAt.Sub(today).Hours() / 24)
			hit := false
			for _, d := range b.RemindDays {
				if days >= 0 && days <= d && !slices.Contains(b.Reminded, d) {
					b.Reminded = append(b.Reminded, d)
					hit = true
				}
			}
			if hit {
				out = append(out, BillReminder{Bill: *b, Days: days})
			}
			if od := b.OverdueDays(now); od > 0 && od < -trialRemindKey(0) && len(b.RemindDays) > 0 && !slices.Contains(b.Reminded, -od) { // 逾期没还的卡：每天 9:00 起一次，直到标记已还或暂停
				b.Reminded = append(slices.DeleteFunc(slices.Clone(b.Reminded), func(k int) bool { return k < 0 && k > trialRemindKey(0) }), -od)
				out = append(out, BillReminder{Bill: *b, Days: -od})
			}
			if td := b.TrialDays(now); td == 0 || td == 1 { // 试用结束前 1 天与当天各提醒一次
				if k := trialRemindKey(td); !slices.Contains(b.Reminded, k) {
					b.Reminded = append(b.Reminded, k)
					out = append(out, BillReminder{Bill: *b, Days: td, Trial: true})
				}
			}
		}
		return len(out) > 0
	})
	return out
}

type BillReminder struct {
	Bill  Bill
	Days  int  // 负数 = 已逾期几天
	Trial bool // 试用结束提醒（Days = 距试用结束天数）
}

// cycleMonths：一个周期几个月；每周的为 0。
func cycleMonths(cycle string) int {
	switch cycle {
	case "weekly":
		return 0
	case "quarterly":
		return 3
	case "semiannual":
		return 6
	case "yearly":
		return 12
	}
	return 1
}

// PayDay：每期原定的扣款 / 还款日。DueDay 只在本期正是它被钳到的月末时有效，到期日改到了别的日子就按新的日子。
func (b Bill) PayDay() int { return plannedDay(b.NextDueAt, b.DueDay) }

// Advance：due 这一期的下一期。推进和预测都走这里，短月之后回到原定日。
func (b Bill) Advance(due time.Time) time.Time {
	if m := cycleMonths(b.Cycle); m > 0 {
		return addMonthsOnDay(due, m, b.PayDay())
	}
	return due.AddDate(0, 0, 7)
}

// setDue 改到期日；day 是原定日，只在这一期落不到那天时才要记。
func (b *Bill) setDue(due time.Time, day int) {
	b.NextDueAt, b.DueDay = due, 0
	if cycleMonths(b.Cycle) > 0 && day > due.Day() {
		b.DueDay = day
	}
}

// restoreDueDay：数据版本 32 之前不记原定日，过一次小月就一直停在 28 / 30 日。从记账往回接：哪一期按旧算法推一期正好是后一期，
// 就是应用自己推过来的；接得上的几期里最大的日子是原定日，本期一并改回去。中间手动改过日期的接不上，到那里为止；
// 创建之前的记账是按开始日期补记的，不算。
func (b *Bill) restoreDueDay() {
	months := cycleMonths(b.Cycle)
	if b.DueDay != 0 || months == 0 {
		return
	}
	y, m, d := b.CreatedAt.Date()
	born := time.Date(y, m, d, 0, 0, 0, 0, b.CreatedAt.Location())
	old, day := b.NextDueAt, b.NextDueAt.Day()
	for due := old; ; {
		i := slices.IndexFunc(b.History, func(p Payment) bool {
			return !p.Period.IsZero() && (b.StartedAt.IsZero() || !p.Period.Before(born)) && AddMonthsClamped(p.Period, months).Equal(due)
		})
		if i < 0 {
			break
		}
		due = b.History[i].Period
		day = max(day, due.Day())
	}
	if day == old.Day() {
		return
	}
	b.setDue(addMonthsOnDay(old, 0, day), day)
	if b.NextDueAt.Equal(old) {
		return
	}
	if b.PeriodFor.Equal(old) { // 本期金额、「还在用」的确认跟着到期日走
		b.PeriodFor = b.NextDueAt
	}
	if b.KeptFor.Equal(old) {
		b.KeptFor = b.NextDueAt
	}
	b.Reminded = slices.DeleteFunc(b.Reminded, func(k int) bool { return k > trialRemindKey(0) })
}

// MonthlyCost 把活跃订阅折算成月均支出（跨币种直接相加，与 Tauri 版一致不做汇率）。
func MonthlyCost(bills []Bill) float64 {
	total := 0.0
	for _, b := range bills {
		if b.Status != "active" || b.Kind != "subscription" {
			continue
		}
		switch b.Cycle {
		case "weekly":
			total += b.Amount * 52 / 12
		case "quarterly":
			total += b.Amount / 3
		case "semiannual":
			total += b.Amount / 6
		case "yearly":
			total += b.Amount / 12
		default:
			total += b.Amount
		}
	}
	return total
}

// SpentInMonth 统计某月实际付款总额。
func SpentInMonth(bills []Bill, y int, m time.Month) float64 {
	total := 0.0
	for _, b := range bills {
		for _, p := range b.History {
			if p.At.Year() == y && p.At.Month() == m {
				total += p.Amount
			}
		}
	}
	return total
}

// RestoreBill 撤销删除：放回列表末尾（列表按到期排序展示，位置无关）。
func (s *Store) RestoreBill(b Bill) error {
	return s.mutate(func() bool {
		if s.billIndex(b.ID) >= 0 {
			return false
		}
		s.bills = append(s.bills, b)
		return true
	})
}
