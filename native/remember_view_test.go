package main

import (
	"testing"
	"time"

	"github.com/egoist/mygo/ui"

	"github.com/toskr/native/internal/store"
)

// 剪贴页滚过第一段后右上角浮出换视图的小钮：选完换过去并回到顶部，小钮消失；重开应用沿用上次的视图。
func TestClipViewButtonFollowsScroll(t *testing.T) {
	a, tt, _ := objFixture(t, 380)
	for i := range 30 {
		_, _, _ = a.store.Add(store.Note{Section: store.SectionClipboard, Text: "很多条 " + itoa(i), SourceApp: "微信"})
	}
	a.reload()
	tt.Advance(time.Second)
	if _, ok := tt.Find("换视图"); ok {
		t.Fatal("段头还看得见时不该出现")
	}
	tt.Scroll(180, 400, 0, 400)
	tt.Advance(time.Second)
	flowShot(t, tt, "clip-view-button")
	mustClick(t, tt, "换视图")
	if m := tt.Menu(); len(m) != 3 {
		t.Fatal(m)
	}
	if err := tt.ChooseMenuItem("按来源"); err != nil {
		t.Fatal(err)
	}
	for range 4 {
		tt.Advance(500 * time.Millisecond)
	}
	if a.clipView != "source" || a.clipScroll.Y > 1 || a.store.Settings().ClipView != "source" {
		t.Fatal(a.clipView, a.clipScroll.Y, a.store.Settings().ClipView)
	}
	if _, ok := tt.Find("换视图"); ok {
		t.Fatal("回到顶部后应收起")
	}
	if b := newApp(nopSys{}, a.store); b.clipView != "source" {
		t.Fatal("重开应沿用", b.clipView)
	}
}

// 今天任务的默认时间：速记、月历、到期弹层都跟着设置走，过了取下一个整点。
func TestTodayDefaultHour(t *testing.T) {
	a, _ := testApp(t)
	now := time.Date(2026, 12, 23, 10, 0, 0, 0, time.Local)
	a.clock = func() time.Time { return now }
	set := settingsAt(t, a, "更多功能")
	a.setJump = "到期提醒"
	set.Frame()
	set.Frame()
	flowShot(t, set, "today-hour")
	mustClick(t, set, "18:00")
	if a.store.Settings().TodayHour != 18 {
		t.Fatal(a.store.Settings().TodayHour)
	}
	is := func(what string, got time.Time, want string) {
		t.Helper()
		if got.Format("01-02 15:04") != want {
			t.Fatal(what, got)
		}
	}
	a.openDuePopover(store.Task{ID: "x"}, now)
	is("弹层", a.dueDraft, "12-23 18:00")
	a.taskCalDay, a.taskCalDraft = dayStart(now), "月历加的"
	a.addTaskForDay(dayStart(now))
	is("月历", a.store.Tasks()[0].DueAt, "12-23 18:00")
	is("过了取下一个整点", a.todayDue(now.Add(9*time.Hour)), "12-23 20:00")
}

// 任务月历默认一周一行，比整月矮；翻周、换到月、选中日在两种视图里对得上，并记住选择。
func TestTaskWeekView(t *testing.T) {
	a, tt, _ := rdSeed(t)
	now := a.now()
	a.taskSub, a.taskCalOn = 1, true
	tt.Frame()
	tt.Frame()
	flowShot(t, tt, "task-week")
	row := func(day time.Time) (ui.Rect, bool) { return tt.Find(monthDay(day)) }
	if _, ok := row(monday(now).AddDate(0, 0, 7)); ok {
		t.Fatal("周视图只列一周")
	}
	mustClick(t, tt, "下一周")
	tt.Frame()
	next := monday(now).AddDate(0, 0, 7)
	if _, ok := row(next); !ok {
		t.Fatal("应翻到下一周", tt.Texts())
	}
	mustClick(t, tt, monthDay(next))
	mustClick(t, tt, "月")
	tt.Frame()
	tt.Frame()
	if _, ok := row(next); !ok || a.store.Settings().TaskCalView != "month" {
		t.Fatal("换到月应翻到选中那天所在的月")
	}
	flowShot(t, tt, "task-month")
	mustClick(t, tt, "周")
	tt.Frame()
	if _, ok := row(next); !ok || a.taskCalWeek != 1 || a.store.Settings().TaskCalView != "" {
		t.Fatal("换回周应停在选中那天所在的周", a.taskCalWeek)
	}
}
