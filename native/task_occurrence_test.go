package main

import (
	"testing"
	"time"

	"github.com/toskr/native/internal/store"
)

// 完成重复任务的气泡写明下一期，撤销连同刚生成的那期一起收回；右键能跳过这一期；时间轴拖动只改这一期。
func TestRecurringTaskBubbles(t *testing.T) {
	a, _ := testApp(t)
	now := time.Date(2026, 12, 22, 10, 0, 0, 0, time.Local)
	a.clock = func() time.Time { return now }
	due := time.Date(2026, 12, 22, 9, 0, 0, 0, time.Local)
	x := a.store.AddTask(store.Task{Text: "每日", DueAt: due, Recurrence: "daily"})
	a.setTaskStatus(x, "done")
	if a.hudText != "已完成，下一期 明天 09:00" && a.hudText != "已完成，下一期 明天 9:00" {
		t.Fatalf("%q", a.hudText)
	}
	a.hudUndo()
	if ts := a.store.Tasks(); len(ts) != 1 || ts[0].Status == "done" || ts[0].Recurrence != "daily" || !ts[0].DueAt.Equal(due) {
		t.Fatalf("撤销应收回下一期 %+v", ts)
	}

	a.scheduleTask(x.ID, now.Add(5*time.Hour))
	if cur, _ := a.taskByID(x.ID); !cur.PlannedAt.Equal(due) {
		t.Fatal("时间轴拖动只改这一期")
	}
	a.hudUndo()
	if cur, _ := a.taskByID(x.ID); !cur.PlannedAt.IsZero() || !cur.DueAt.Equal(due) {
		t.Fatal("撤销应回到原样")
	}
	cur, _ := a.taskByID(x.ID)
	a.skipOccurrence(cur)
	if cur, _ := a.taskByID(x.ID); !cur.DueAt.Equal(due.AddDate(0, 0, 1)) || len(a.store.Tasks()) != 1 {
		t.Fatal(cur.DueAt)
	}
	cur, _ = a.taskByID(x.ID)
	cur.Postpone(now.Add(2 * time.Hour))
	_ = a.store.UpdateTask(cur)
	a.setTaskDue(cur, now.Add(8*time.Hour))
	if cur, _ := a.taskByID(x.ID); !cur.PlannedAt.IsZero() {
		t.Fatal("到期弹层里手动改 = 改整个系列")
	}
}
