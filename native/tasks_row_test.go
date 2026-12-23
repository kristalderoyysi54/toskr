package main

import (
	"testing"
	"time"

	"github.com/toskr/native/internal/macos"
	"github.com/toskr/native/internal/store"
)

// 进行中的任务写明发给了谁、多久前；有回复的能点开，完成后不再显示。到期片贴行尾，悬停按钮不挪动它。
func TestTaskRowSentAndDueRight(t *testing.T) {
	a, tt := testApp(t)
	now := time.Date(2026, 11, 10, 10, 0, 0, 0, time.Local)
	a.clock = func() time.Time { return now }
	task := a.store.AddTask(store.Task{Text: "整理用户反馈里关于导入失败的问题并给出三个方案", DueAt: now.Add(5 * time.Hour), Status: "doing"})
	a.store.AddTask(store.Task{Text: "普通任务", DueAt: now.Add(6 * time.Hour)})
	reply := addNote(t, a, store.Note{Section: store.SectionInbox, Text: "方案一……", BundleID: "com.anthropic.claudefordesktop"})
	a.store.AddDelivery(store.Delivery{ID: "d1", TargetName: "Claude", TargetBundle: "com.anthropic.claudefordesktop", Status: "sent", SourceIDs: []string{"task:" + task.ID}, At: now.Add(-12 * time.Minute)})
	a.switchPage(pageTasks)
	a.taskSub = 1
	step := func() { tt.Frame(); tt.Advance(time.Second); tt.Frame() }
	step()
	if !tt.HasText("→ Claude") || !tt.HasText("· 12 分钟前") || tt.HasText("看回复") {
		t.Fatalf("要写发到哪 %v", tt.Texts())
	}
	a.store.LinkResult("d1", reply.ID)
	step()
	if !tt.HasText("看回复") {
		t.Fatal("有回复时给入口")
	}
	before, _ := tt.Find("今天 15:00")
	r, _ := tt.Find("整理用户反馈里关于导入失败的问题并给出三个方案")
	tt.Move(r.X+20, r.Y+5)
	step()
	after, _ := tt.Find("今天 15:00")
	if before != after || !tt.HasText("删除任务") || before.X+before.W < 360-12-9-8 {
		t.Fatalf("到期片贴行尾、悬停不动 %v %v", before, after)
	}
	shotLD(t, a, tt, "task-row")
	sys := &recSys{}
	a.sys = sys
	old := runningTargets
	t.Cleanup(func() { runningTargets = old })
	runningTargets = func() []macos.AppInfo { return []macos.AppInfo{{PID: 88, BundleID: "com.anthropic.claudefordesktop"}} }
	mustClick(t, tt, "切到这个应用")
	if f, _ := sys.Frontmost(); f.PID != 88 {
		t.Fatal("点应用名切过去")
	}
	a.setTaskStatus(task, "done")
	a.bandOpen["done"] = true
	step()
	if tt.HasText("→ Claude") {
		t.Fatal("完成后不再显示")
	}
	a.taskFocus = a.store.Tasks()[0].ID
	step()
	a.startTriage([]string{a.store.Tasks()[0].ID})
	step()
	shotLD(t, a, tt, "task-triage")
}
