package store

import (
	"testing"
	"time"
)

// 推迟只改这一期：下一期仍按原定时间推；直接写 DueAt（弹层里手动改日期）才改整个系列。
func TestPostponeKeepsSeries(t *testing.T) {
	s, _ := open(t)
	at := func(d, h, m int) time.Time { return time.Date(2026, 12, d, h, m, 0, 0, time.Local) }
	done := func(id string, now time.Time) Task {
		t.Helper()
		next, ok := s.CompleteTask(id, true, now)
		if !ok || !next.PlannedAt.IsZero() {
			t.Fatal("应有下一期", next)
		}
		return next
	}
	daily := s.AddTask(Task{Text: "吃药", DueAt: at(23, 9, 0), Recurrence: "daily"})
	for range 3 {
		s.SnoozeTasks([]string{daily.ID}, 10, at(23, 9, 0))
	}
	s.SnoozeTasks([]string{daily.ID}, 30, at(23, 9, 0))
	if next := done(daily.ID, at(23, 9, 40)); !next.DueAt.Equal(at(24, 9, 0)) {
		t.Fatal("下一期应回到 9:00", next.DueAt)
	}
	weekly := s.AddTask(Task{Text: "周会", DueAt: at(21, 9, 0), Recurrence: "weekly"}) // 周一
	cur := s.Tasks()[0]
	cur.Postpone(at(22, 9, 0))
	_ = s.UpdateTask(cur)
	if next := done(weekly.ID, at(22, 9, 30)); !next.DueAt.Equal(at(28, 9, 0)) {
		t.Fatal("推到周二，下一期仍是周一", next.DueAt)
	}
	cur = s.AddTask(Task{Text: "手动改", DueAt: at(23, 9, 0), Recurrence: "daily"})
	cur.DueAt = at(23, 18, 0)
	_ = s.UpdateTask(cur)
	if next := done(cur.ID, at(23, 18, 5)); !next.DueAt.Equal(at(24, 18, 0)) {
		t.Fatal("手动改日期改整个系列", next.DueAt)
	}
	one := Task{DueAt: at(23, 9, 0)}
	if one.Postpone(at(24, 9, 0)); !one.PlannedAt.IsZero() {
		t.Fatal("不重复的任务不用记原定时间")
	}
}

// 拖了几天才做：过去的各期不再补，直接到还没到的那一期；期数照算，用完就停。跳过这一期不留下已完成的记录。
func TestNextSkipsPastOccurrences(t *testing.T) {
	s, _ := open(t)
	at := func(d, h int) time.Time { return time.Date(2026, 12, d, h, 0, 0, 0, time.Local) }
	late := s.AddTask(Task{Text: "每日", DueAt: at(18, 9), Recurrence: "daily", RecurCount: 10})
	next, ok := s.CompleteTask(late.ID, true, at(23, 10))
	if !ok || !next.DueAt.Equal(at(24, 9)) || next.RecurCount != 4 {
		t.Fatal(next.DueAt, next.RecurCount, ok)
	}
	short := s.AddTask(Task{Text: "只剩三期", DueAt: at(18, 9), Recurrence: "daily", RecurCount: 3})
	if _, ok := s.CompleteTask(short.ID, true, at(23, 10)); ok {
		t.Fatal("期数在过去就用完了，不该再生成")
	}
	month := s.AddTask(Task{Text: "月末", DueAt: time.Date(2026, 8, 31, 9, 0, 0, 0, time.Local), Recurrence: "monthly"})
	if next, _ := s.CompleteTask(month.ID, true, at(23, 10)); !next.DueAt.Equal(at(31, 9)) {
		t.Fatal("跨过小月仍回到 31 日", next.DueAt)
	}
	skip := s.AddTask(Task{Text: "跳过", DueAt: at(24, 9), Recurrence: "daily", RecurCount: 3, Checklist: []ChecklistItem{{ID: "1", Text: "x", Done: true}}})
	n := len(s.Tasks())
	due, ok := s.SkipOccurrence(skip.ID, at(23, 10))
	cur := s.Tasks()[s.taskIndex(skip.ID)]
	if !ok || !due.Equal(at(25, 9)) || !cur.DueAt.Equal(due) || cur.RecurCount != 2 || cur.Checklist[0].Done || len(s.Tasks()) != n {
		t.Fatal(due, cur, ok)
	}
	s.SkipOccurrence(skip.ID, at(23, 10))
	if _, ok := s.SkipOccurrence(skip.ID, at(23, 10)); ok {
		t.Fatal("最后一期不能再跳")
	}
}
