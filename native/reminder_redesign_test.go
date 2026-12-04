package main

import (
	"image"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"

	"github.com/toskr/native/internal/macos"
	"github.com/toskr/native/internal/store"
)

// 提醒页改版（tasks/reminder-redesign）的回归用例。数据：2026-12-04 周五 14:30。

var rdNow = time.Date(2026, 12, 4, 14, 30, 0, 0, time.Local)

type rdIDs struct{ report, review, lease, car, shots, cat, gym, spark, expense, work, life string }

func rdSeed(t *testing.T) (*app, *ui.Tester, rdIDs) {
	t.Helper()
	a, tt := testApp(t)
	now := rdNow
	day := dayStart(now)
	a.clock = func() time.Time { return now }
	a.patchSettings(func(x *store.Settings) { x.CalendarOn = true; x.SubscriptionsEnabled = true; x.Currency = "¥" })
	a.calEvents = []macos.CalendarEvent{
		{ID: "e1", Title: "产品周会", StartMs: day.Add(15 * time.Hour).UnixMilli(), EndMs: day.Add(16 * time.Hour).UnixMilli(), CalendarColor: "#2a78d6", CalendarTitle: "工作"},
		{ID: "e2", Title: "妈妈生日", AllDay: true, StartMs: day.UnixMilli(), EndMs: day.Add(24 * time.Hour).UnixMilli(), CalendarColor: "#e0457b", CalendarTitle: "家庭"},
	}
	var id rdIDs
	id.work = a.store.AddTaskSection("工作")
	id.life = a.store.AddTaskSection("生活")
	add := func(t store.Task) string { return a.store.AddTask(t).ID }
	id.report = add(store.Task{Text: "交 Q4 复盘报告", DueAt: day.Add(16*time.Hour + 30*time.Minute), DurationMin: 90, Priority: "high", Section: id.work,
		Checklist: []store.ChecklistItem{{ID: "c1", Text: "数据", Done: true}, {ID: "c2", Text: "结论"}, {ID: "c3", Text: "排版"}}})
	id.review = add(store.Task{Text: "回复设计评审意见", DueAt: day.Add(18*time.Hour + 15*time.Minute), Section: id.work, Priority: "mid"})
	id.lease = add(store.Task{Text: "续签房租合同", DueAt: now.Add(-50 * time.Hour), Priority: "high", Section: id.life})
	id.car = add(store.Task{Text: "给车做年检", DueAt: now.Add(-26 * time.Hour), Section: id.life})
	id.shots = add(store.Task{Text: "整理截图标注需求", Section: id.work, DurationMin: 30})
	id.cat = add(store.Task{Text: "买猫粮", Section: id.life, Recurrence: "monthly", DueAt: day.AddDate(0, 0, 3).Add(20 * time.Hour)})
	id.gym = add(store.Task{Text: "健身 45 分钟", Recurrence: "weekdays", DueAt: day.AddDate(0, 0, 1).Add(7 * time.Hour), Priority: "low", Section: id.life})
	id.spark = add(store.Task{Text: "做一个按地点触发的提醒？", Spark: true})
	d := a.store.AddTask(store.Task{Text: "提交报销单", Section: id.work})
	d.Status, d.CompletedAt = "done", now.Add(-2*time.Hour)
	_ = a.store.UpdateTask(d)
	id.expense = d.ID
	a.store.AddBill(store.Bill{Kind: "subscription", Name: "Netflix", Amount: 68, Cycle: "monthly", NextDueAt: day.Add(9 * time.Hour), Status: "active", Category: "影音"})
	a.store.AddBill(store.Bill{Kind: "subscription", Name: "iCloud+", Amount: 21, Cycle: "monthly", NextDueAt: day.AddDate(0, 0, 2), Status: "active", Category: "云服务"})
	a.store.AddBill(store.Bill{Kind: "creditCard", Name: "招商银行信用卡", Amount: 3280, Cycle: "monthly", NextDueAt: day.AddDate(0, 0, 5), Status: "active"})
	a.store.AddBill(store.Bill{Kind: "subscription", Name: "ChatGPT Plus", Amount: 140, Cycle: "monthly", NextDueAt: day.AddDate(0, 0, 12), Status: "active", Category: "工具"})
	a.reload()
	a.switchPage(pageTasks)
	tt.Frame()
	return a, tt, id
}

// rdShot：设了 TOSKR_SHOT_DIR 时按 360 宽拍浅 / 深两张。
func rdShot(t *testing.T, a *app, name string, h int) {
	dir := os.Getenv("TOSKR_SHOT_DIR")
	if dir == "" {
		return
	}
	for _, dark := range []bool{false, true} {
		v := ui.NewTester(a.panelView, 360, h)
		v.SetDark(dark)
		v.Frame()
		v.Advance(time.Second)
		v.Frame()
		save(t, filepath.Join(dir, name+"-"+map[bool]string{false: "light", true: "dark"}[dark]+".png"), v.Image())
	}
}

func rdCount(tt *ui.Tester, s string) int {
	n := 0
	for _, x := range tt.Texts() {
		if x == s {
			n++
		}
	}
	return n
}

// F1：月历待办胶囊只在含逾期的日子用危险色。
func TestRDCalendarPendingColor(t *testing.T) {
	k := tokens{danger: ui.Color{R: 255, A: 255}, muted: ui.Color{R: 128, G: 128, B: 128, A: 255}, fg: ui.Color{A: 255}}
	if bg, _ := calPendingColors(k, true); bg.R == 0 || bg.G != 0 {
		t.Fatalf("逾期应为危险色 %v", bg)
	}
	if bg, _ := calPendingColors(k, false); bg.G == 0 {
		t.Fatalf("未逾期不应是危险色 %v", bg)
	}
}

// F2a / F3：开月历时选中日的任务不在下方列表重复；空分组不画占位行。
func TestRDTaskListNoDuplicates(t *testing.T) {
	a, tt, _ := rdSeed(t)
	a.taskSub = 1
	tt.Frame()
	if tt.HasText("此分组为空") {
		t.Fatal("空分组不应再画「此分组为空」")
	}
	if !tt.HasText("收集箱") {
		t.Fatal("空分组区头仍应在（拖放落点）")
	}
	a.taskCalOn = true
	tt.Frame()
	tt.Frame()
	if n := rdCount(tt, "交 Q4 复盘报告"); n != 1 {
		t.Fatalf("选中今天时「交 Q4 复盘报告」应只出现 1 次，实际 %d", n)
	}
	rdShot(t, a, "rd-tasks-cal", 1100)
}

// F4：时间块第二行带检查项进度。
func TestRDTimeBlockMeta(t *testing.T) {
	a, tt, _ := rdSeed(t)
	a.taskSub = 0
	tt.Frame()
	if !tt.HasText("16:30–18:00 · 1/3") {
		t.Fatalf("时间块应显示检查项进度 %v", tt.Texts())
	}
}

// F5：订阅周条首次显示时选中日格有主色滑块（白字不能落在浅底上）。
func TestRDBillWeekTodayThumb(t *testing.T) {
	a, tt, _ := rdSeed(t)
	a.taskSub = 2
	tt.Frame()
	tt.Advance(time.Second)
	tt.Frame()
	img := tt.Image()
	cell, ok := tt.Find("4")
	if !ok {
		t.Fatal("缺日格 4")
	}
	if !rdIsSaturated(img, int(cell.X+cell.W/2), int(cell.Y-4)) {
		t.Fatal("选中日格下应有主色滑块")
	}
	rdShot(t, a, "rd-bills", 1000)
}

func rdIsSaturated(img *image.RGBA, x, y int) bool {
	c := img.RGBAAt(x*int(float32(img.Bounds().Dx())/360), y*int(float32(img.Bounds().Dx())/360))
	mx, mn := max(c.R, c.G, c.B), min(c.R, c.G, c.B)
	return int(mx)-int(mn) > 60
}
