package main

import (
	"errors"
	"slices"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"

	"github.com/toskr/native/internal/store"
)

func settleRows(tt *ui.Tester) {
	for range 4 {
		tt.Frame()
		tt.Advance(200 * time.Millisecond)
	}
	tt.Frame()
}

// 任2：⌘K、到期气泡、系统通知打开的任务一定看得见：换到有它的子页、清掉筛选、展开折叠的分组、滚过去。
func TestFocusTaskShowsRow(t *testing.T) {
	a, tt := testApp(t)
	tt.SetSize(360, 760)
	now := time.Now()
	sec := a.store.AddTaskSection("工作")
	for i := range 40 {
		a.store.AddTask(store.Task{Text: "垫底的 " + itoa(i)})
	}
	far := a.store.AddTask(store.Task{Text: "下周的评审", Section: sec, DueAt: now.AddDate(0, 0, 7)})
	for _, s := range a.store.TaskSections() {
		if s.ID == sec {
			s.Collapsed = true
			_ = a.store.UpdateTaskSection(s)
		}
	}
	a.patchSettings(func(s *store.Settings) { s.SubscriptionsEnabled = true })
	a.switchPage(pageTasks)
	see := func(when string) {
		t.Helper()
		settleRows(tt)
		var row ui.Rect
		ok := a.taskSub == 1 && a.taskOpen == far.ID
		if ok {
			row, ok = tt.Find("添加检查项…")
		}
		if !ok || row.Y < 60 || row.Y > 740 {
			t.Fatalf("%s：应打开并滚到这一条 sub=%d open=%q %+v", when, a.taskSub, a.taskOpen, row)
		}
	}
	for _, sub := range []int{0, 2} {
		a.taskSub, a.taskOpen = sub, ""
		settleRows(tt)
		cmd := a.commandItems("下周的评审")
		i := slices.IndexFunc(cmd, func(c cmdItem) bool { return c.id == "task:"+far.ID })
		cmd[i].run()
		see("⌘K 从子页 " + itoa(sub))
	}
	a.taskSub, a.taskOpen, a.taskFilterOn, a.taskFilter.query = 1, "", true, "垫底"
	settleRows(tt)
	a.openNotified("task:" + far.ID + ":123")
	if a.taskFilterOn {
		t.Fatal("挡住它的筛选要清掉")
	}
	see("系统通知")
	a.taskSub, a.taskOpen = 2, ""
	a.showDueHUD("下周的评审", []string{far.ID})
	a.hudOpen()
	see("到期气泡")
	a.store.DeleteTask(far.ID)
	a.reload()
	a.focusTask(far.ID)
	if a.hudText != "任务已删除" {
		t.Fatal(a.hudText)
	}
}

// 任2：今天页账单行的「编辑」切页后直接打开表单；账单定位到的那笔不在 30 天内时换成「全部」。
func TestFocusBillShowsRow(t *testing.T) {
	a, tt, _ := rdSeed(t)
	far := a.store.AddBill(store.Bill{Kind: "subscription", Name: "域名年费", Amount: 80, Cycle: "yearly", NextDueAt: dayStart(rdNow).AddDate(0, 0, 200)})
	a.reload()
	a.taskSub = 0
	a.focusBill(far.ID)
	settleRows(tt)
	if a.taskSub != 2 || a.billFilter != "all" || !tt.HasText("域名年费") {
		t.Fatalf("sub=%d filter=%q", a.taskSub, a.billFilter)
	}
}

// 任4：错过的提醒档下次打开补最近一档，写真实天数；9 点前不发；关掉订阅不发；新建时已过去的档不补。
func TestBillReminderCatchesUp(t *testing.T) {
	a, _, _ := rdSeed(t)
	for _, b := range a.store.Bills() {
		a.store.DeleteBill(b.ID)
	}
	for _, x := range a.store.Tasks() {
		_, _, _ = a.store.DeleteTask(x.ID)
	}
	old := sysNotify
	t.Cleanup(func() { sysNotify = old })
	sent := []string{}
	sysNotify = func(_ *app, id, _, body string) error { sent = append(sent, body); return errors.New("denied") }
	a.patchSettings(func(s *store.Settings) { s.DueReminders, s.SubscriptionsEnabled, s.ReminderVia = true, true, "" })
	day := dayStart(rdNow)
	b := a.store.AddBill(store.Bill{Kind: "subscription", Name: "流媒体", Amount: 68, Cycle: "monthly", NextDueAt: day.AddDate(0, 0, 2), RemindDays: []int{7, 3}})
	at := func(h int) { a.remind(day.Add(time.Duration(h) * time.Hour)); a.drainUpdates() }
	at(8)
	if a.hudKind == "due" {
		t.Fatal("9 点前不提醒")
	}
	a.patchSettings(func(s *store.Settings) { s.SubscriptionsEnabled = false })
	at(9)
	if a.hudKind == "due" {
		t.Fatal("关掉订阅后不提醒")
	}
	a.patchSettings(func(s *store.Settings) { s.SubscriptionsEnabled = true })
	at(9)
	if a.hudKind != "due" || a.hudText != "流媒体 · 2 天后扣款" || a.hudActLabel != "还在用" || a.hudAct2Label != "已取消" || len(sent) != 0 {
		t.Fatalf("补一次、只一次、默认走气泡：%q %q %q %v", a.hudText, a.hudActLabel, a.hudAct2Label, sent)
	}
	shotHUD(t, a, "hud-bill")
	a.showHUD("ok", "已复制")
	a.hudGone()
	if a.hudText != "流媒体 · 2 天后扣款" {
		t.Fatalf("被顶掉后回来：%q", a.hudText)
	}
	hud := ui.NewTester(a.hudView, hudW, hudH+28)
	hud.Frame()
	if err := hud.Click("还在用"); err != nil {
		t.Fatal(err)
	}
	if got, _ := a.billByID(b.ID); !got.KeptFor.Equal(got.NextDueAt) || len(a.billPend) != 0 {
		t.Fatalf("还在用：记下并收掉 %+v", got)
	}
	a.hudKind = ""
	at(10)
	if a.hudKind == "due" {
		t.Fatal("同一档不重复")
	}
	// 几笔同时补：合成一个气泡
	for _, n := range []string{"云盘", "音乐"} {
		a.store.AddBill(store.Bill{Kind: "subscription", Name: n, Amount: 10, Cycle: "monthly", NextDueAt: day.AddDate(0, 0, 1), RemindDays: []int{3}})
	}
	at(11)
	if a.hudText != "2 笔账单提醒" || a.hudSub != "云盘、音乐" || a.hudActLabel != "去处理" {
		t.Fatalf("合成一个：%q %q %q", a.hudText, a.hudSub, a.hudActLabel)
	}
	// 新建时已经过去的档不算漏掉
	c := a.store.AddBill(store.Bill{Kind: "subscription", Name: "刚加的", Amount: 10, Cycle: "monthly", NextDueAt: day.AddDate(0, 0, 1), RemindDays: []int{3, 0}})
	a.store.SkipPassedReminders(c.ID, day.Add(12*time.Hour))
	if rs := a.store.BillsToRemind(day.Add(12 * time.Hour)); len(rs) != 0 {
		t.Fatalf("刚加的不马上提醒：%+v", rs)
	}
	if rs := a.store.BillsToRemind(day.AddDate(0, 0, 1).Add(12 * time.Hour)); len(rs) != 1 || rs[0].Days != 0 {
		t.Fatalf("当天那档照常：%+v", rs)
	}
}
