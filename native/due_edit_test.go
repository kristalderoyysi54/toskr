package main

import (
	"slices"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"

	"github.com/toskr/native/internal/store"
)

// 任16：到期弹层直接写时间，下面实时显示认出的；回车确定，「每周」连重复一起设；认不出、已经过了的不设。
func TestDuePopoverTyping(t *testing.T) {
	now := time.Date(2026, 11, 6, 10, 0, 0, 0, time.Local) // 周五
	a, tt := testApp(t)
	tt.SetSize(360, 720)
	a.clock = func() time.Time { return now }
	task := a.store.AddTask(store.Task{Text: "交周报", DueAt: now.Add(5 * time.Hour)})
	a.switchPage(pageTasks)
	a.taskSub = 1
	unfold(tt)
	open := func() {
		t.Helper()
		mustClick(t, tt, "修改到期时间")
		tt.Frame()
		tt.Advance(time.Second)
		tt.Frame()
	}
	open()
	shotLD(t, a, tt, "due-pop")
	if c, ok := tt.Find("清除到期"); !ok || c.Y+c.H > 720 {
		t.Fatalf("720 高的面板里要一次看全：%v", c)
	}
	for in, want := range map[string]string{"吃饭": "认不出时间，换个说法试试", "今天 9:00": "这个时间已经过了", "3小时后": "今天 13:00", "每周一三 9:30": "11 月 9 日 09:30 · 每周一、三"} {
		a.dueText = in
		tt.Frame()
		tt.Frame()
		if in == "每周一三 9:30" {
			want = "周一 09:30 · 每周一、三"
		}
		if !tt.HasText(want) {
			t.Errorf("「%s」应显示「%s」：%v", in, want, tt.Texts())
		}
	}
	a.dueText = "今天 9:00"
	tt.Frame()
	tt.Key(0, ui.KeyEnter)
	if x, _ := a.taskByID(task.ID); !x.DueAt.Equal(task.DueAt) || a.dueOpenID == "" {
		t.Fatal("过了的时间不设")
	}
	tt.Key(0, ui.KeyEscape)
	tt.Frame()
	if a.dueOpenID != "" || a.taskSub != 1 {
		t.Fatal("Esc 只关弹层")
	}
	open()
	a.dueText = "每周一三 9:30"
	tt.Frame()
	tt.Frame()
	shotLD(t, a, tt, "due-pop-typed")
	tt.Key(0, ui.KeyEnter)
	x, _ := a.taskByID(task.ID)
	if x.DueAt.Format("01-02 15:04") != "11-09 09:30" || x.Recurrence != "weekly" || !slices.Equal(x.RecurWeekdays, []int{1, 3}) || a.dueOpenID != "" {
		t.Fatalf("回车设时间和重复并关上 %+v", x)
	}
	tt.Frame()
	open()
	if a.dueText != "" || !tt.HasText("每周一、三") {
		t.Fatalf("再打开是空的，摘要写重复：%q %v", a.dueText, tt.Texts())
	}
	mustClick(t, tt, "重复")
	tt.Frame()
	tt.Frame()
	shotLD(t, a, tt, "due-pop-recur")
	mustClick(t, tt, "选日期")
	tt.Frame()
	if !tt.HasText("设定该时间") || tt.HasText("永不") {
		t.Fatalf("一次只展开一段：%v", tt.Texts())
	}
	shotLD(t, a, tt, "due-pop-date")
	mustClick(t, tt, "清除到期")
	if x, _ = a.taskByID(task.ID); !x.DueAt.IsZero() {
		t.Fatal("清除到期")
	}
}

// 任19：到期气泡的按钮在一排里占满宽度，都在能点的高度里；几条一起到期时「逐条处理」打开面板直接逐条处理。
func TestDueHUDButtonsOneRow(t *testing.T) {
	a, _ := testApp(t)
	now := time.Date(2026, 12, 4, 14, 30, 0, 0, time.Local)
	a.clock = func() time.Time { return now }
	long := "把第三季度的客户回访记录整理成一份表格，发给市场部和售后，周五前要用"
	one := a.store.AddTask(store.Task{Text: long, DueAt: now})
	a.showDueHUD(long, []string{one.ID})
	hud := ui.NewTester(a.hudView, hudW, hudH+28)
	row := func(lang string, labels ...string) {
		t.Helper()
		hud.Frame()
		hud.Advance(time.Second)
		hud.Frame()
		var y, right float32
		for i, l := range labels {
			r, ok := hud.Find(l)
			if !ok || i > 0 && (r.Y != y || r.X < right) || int(r.Y+r.H) >= a.hudBubbleH() || r.X+r.W > hudW-12 {
				t.Fatalf("%s「%s」要在同一排、能点的区域里：%v 高 %d %v", lang, l, r, a.hudBubbleH(), hud.Texts())
			}
			y, right = r.Y, r.X+r.W
		}
		if a.hudBubbleH() > hudH-10 {
			t.Fatalf("气泡太高，盖到 logo：%d", a.hudBubbleH())
		}
	}
	row("中文", "完成", "10 分", "1 小时", "今晚", "明早")
	shotHUD(t, a, "hud-due-one")
	setLanguage("en", nil)
	row("英文", "Done", "10m", "1h", "8 PM", "9 AM")
	shotHUD(t, a, "hud-due-en")
	setLanguage("zh", nil)
	two := a.store.AddTask(store.Task{Text: "给客户回电话", DueAt: now})
	a.showDueHUD("给客户回电话", []string{two.ID})
	row("两条", "逐条处理", "1 小时", "今晚", "明早")
	shotHUD(t, a, "hud-due-two")
	mustClick(t, hud, "逐条处理")
	if a.page != pageTasks || a.triage == nil || len(a.triage.ids) != 2 || len(a.duePend) != 0 {
		t.Fatalf("应直接逐条处理这两条 page=%d %+v", a.page, a.triage)
	}
}
