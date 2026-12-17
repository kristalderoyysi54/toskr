package main

import (
	"image"
	"os"
	"path/filepath"
	"slices"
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

// A1 / A2：下一个卡 + 一行统计；开始专注。
func TestRDTodayNextAndStats(t *testing.T) {
	a, tt, id := rdSeed(t)
	a.taskSub = 0
	tt.Frame()
	for _, s := range []string{"下一个 · 30 分钟后", "15:00 产品周会", "有 30 分钟空档，可以做「整理截图标注需求」", "今天完成 1/3", "已逾期", "扣款"} {
		if !tt.HasText(s) {
			t.Fatalf("缺 %q %v", s, tt.Texts())
		}
	}
	rdShot(t, a, "rd-today", 1000)
	if err := tt.Click("开始专注 30 分钟"); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	if a.focus == nil || a.focus.taskID != id.shots {
		t.Fatal("应开始专注「整理截图标注需求」")
	}
	if tt.HasText("15:00 产品周会") && tt.HasText("下一个 · 30 分钟后") {
		t.Fatal("专注中不再显示「下一个」卡")
	}
}

// A3 / A4：长段空闲折叠，点开展开；空档里推荐放入。
func TestRDGridCollapseAndGapPut(t *testing.T) {
	a, tt := testApp(t)
	now := rdNow
	day := dayStart(now)
	a.clock = func() time.Time { return now }
	late := a.store.AddTask(store.Task{Text: "晚上写周报", DueAt: day.Add(21 * time.Hour)})
	a.reload()
	a.switchPage(pageTasks)
	a.taskSub = 0
	tt.Frame()
	if !tt.HasText("空闲 15:00–21:00") {
		t.Fatalf("应折叠 15–21 点 %v", tt.Texts())
	}
	_ = tt.Click("空闲 15:00–21:00")
	tt.Frame()
	if tt.HasText("空闲 15:00–21:00") || !a.todayGridFull {
		t.Fatal("点开后应展开")
	}
	_ = late
	// 空档推荐：15:00–16:00 会、16:45 任务 → 16:00–16:45 空档放得下 30 分钟的任务
	b, tt2 := testApp(t)
	b.clock = func() time.Time { return now }
	b.patchSettings(func(x *store.Settings) { x.CalendarOn = true })
	b.calEvents = []macos.CalendarEvent{{ID: "e1", Title: "会", StartMs: day.Add(15 * time.Hour).UnixMilli(), EndMs: day.Add(16 * time.Hour).UnixMilli()}}
	b.store.AddTask(store.Task{Text: "评审", DueAt: day.Add(16*time.Hour + 45*time.Minute)})
	un := b.store.AddTask(store.Task{Text: "整理截图标注需求", DurationMin: 30})
	b.reload()
	b.switchPage(pageTasks)
	b.taskSub = 0
	tt2.Frame()
	if err := tt2.Click("放入「整理截图标注需求」"); err != nil {
		t.Fatalf("%v %v", err, tt2.Texts())
	}
	got, _ := b.taskByID(un.ID)
	if !got.DueAt.Equal(day.Add(16 * time.Hour)) {
		t.Fatalf("应排到 16:00：%v", got.DueAt)
	}
}

// A5：20:00 后收尾卡，全部移到明天 9:00，可撤销。
func TestRDEveningCard(t *testing.T) {
	a, tt, id := rdSeed(t)
	eve := time.Date(2026, 12, 4, 20, 30, 0, 0, time.Local)
	a.clock = func() time.Time { return eve }
	a.taskSub = 0
	tt.Frame()
	if !tt.HasText("今天完成 1 件，还剩 4 件") {
		t.Fatalf("%v", tt.Texts())
	}
	rdShot(t, a, "rd-evening", 700)
	before, _ := a.taskByID(id.lease)
	_ = tt.Click("全部移到明天 9:00")
	tt.Frame()
	moved, _ := a.taskByID(id.lease)
	if !moved.DueAt.Equal(dayStart(eve).AddDate(0, 0, 1).Add(9 * time.Hour)) {
		t.Fatalf("应移到明天 9:00：%v", moved.DueAt)
	}
	a.hudUndo()
	back, _ := a.taskByID(id.lease)
	if !back.DueAt.Equal(before.DueAt) {
		t.Fatal("撤销应恢复原到期")
	}
	tt.Frame()
	if err := tt.Click("今晚不再提示"); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	if tt.HasText("今天收尾") {
		t.Fatalf("今晚不再提示后应隐藏 off=%v %v", a.eveningOffDay, tt.Texts())
	}
}

// A6：之后几天的全天日程 + 准备任务到期。
func TestRDAllDayPrep(t *testing.T) {
	a, tt, _ := rdSeed(t)
	day := dayStart(rdNow)
	a.calEvents = append(a.calEvents, macos.CalendarEvent{ID: "e3", Title: "结婚纪念日", AllDay: true, StartMs: day.AddDate(0, 0, 2).UnixMilli(), EndMs: day.AddDate(0, 0, 3).UnixMilli()})
	a.taskSub = 0
	tt.Frame()
	if !tt.HasText("结婚纪念日") || !tt.HasText("周日") {
		t.Fatalf("应列出后天的全天日程 %v", tt.Texts())
	}
	far := macos.CalendarEvent{Title: "旅行", AllDay: true, StartMs: day.AddDate(0, 0, 6).UnixMilli()}
	if p := prepTaskFor(far, rdNow); p.Text != "准备：旅行" || !p.DueAt.Equal(day.AddDate(0, 0, 3).Add(20*time.Hour)) {
		t.Fatalf("%+v", p)
	}
	if p := prepTaskFor(a.calEvents[1], rdNow); !p.DueAt.Equal(todayDefaultDue(rdNow)) {
		t.Fatalf("已过的提前日应落到今天默认时刻 %v", p.DueAt)
	}
}

// B1：逐条处理——数字键决定去向，Esc 结束，一次撤销整批。
func TestRDTriage(t *testing.T) {
	a, tt, id := rdSeed(t)
	a.taskSub = 1
	tt.Frame()
	a.startTriage([]string{id.lease, id.car})
	tt.Frame()
	if !tt.HasText("续签房租合同") || !tt.HasText("1 / 2") {
		t.Fatalf("%v", tt.Texts())
	}
	rdShot(t, a, "rd-triage", 520)
	tt.Key(0, ui.Key2)
	tt.Frame()
	got, _ := a.taskByID(id.lease)
	if !got.DueAt.Equal(dayStart(rdNow).AddDate(0, 0, 1).Add(9 * time.Hour)) {
		t.Fatalf("2 = 明天 9:00：%v", got.DueAt)
	}
	tt.Key(0, ui.Key5)
	tt.Frame()
	if _, ok := a.taskByID(id.car); ok {
		t.Fatal("5 = 删除")
	}
	if a.triage != nil || a.hudText != "已处理 2 个任务" {
		t.Fatalf("处理完应结束并提示 %q", a.hudText)
	}
	a.hudUndo()
	if _, ok := a.taskByID(id.car); !ok {
		t.Fatal("撤销应恢复删除的任务")
	}
	if back, _ := a.taskByID(id.lease); back.DueAt.Equal(got.DueAt) {
		t.Fatal("撤销应恢复改过的到期")
	}
}

// B2：逾期超过 7 天进灰色「积压」，不计入页签徽标。
func TestRDStaleBacklog(t *testing.T) {
	a, tt, _ := rdSeed(t)
	old := a.store.AddTask(store.Task{Text: "三周前的事", DueAt: rdNow.AddDate(0, 0, -21)})
	a.reload()
	if n := a.overdueCount(); n != 2 {
		t.Fatalf("徽标只计 7 天内逾期，应为 2，实际 %d", n)
	}
	a.taskSub = 1
	tt.Frame()
	if !tt.HasText("积压 · 超过 7 天") || tt.HasText("三周前的事") {
		t.Fatalf("积压区应默认折叠 %v", tt.Texts())
	}
	a.taskSub = 0
	tt.Frame()
	if !tt.HasText("积压 · 超过 7 天") || tt.HasText("三周前的事") {
		t.Fatalf("今天页积压只给一行 %v", tt.Texts())
	}
	ag := agendaFor(a.tasks, rdNow)
	if len(ag.stale) != 1 || ag.stale[0].ID != old.ID || len(ag.earlier) != 2 {
		t.Fatalf("%d %d", len(ag.stale), len(ag.earlier))
	}
}

// B3：按时间 / 优先级视图（记住选择）。
func TestRDTaskViews(t *testing.T) {
	a, tt, _ := rdSeed(t)
	a.taskSub = 1
	a.setTaskViewMode("time")
	tt.Frame()
	for _, s := range []string{"今天", "明天", "7 天内", "无期限"} {
		if !tt.HasText(s) {
			t.Fatalf("按时间缺 %q %v", s, tt.Texts())
		}
	}
	if tt.HasText("新建分组") {
		t.Fatal("按时间视图不出「新建分组」")
	}
	rdShot(t, a, "rd-view-time", 900)
	a.setTaskViewMode("priority")
	tt.Frame()
	if !tt.HasText("高优先级") || !tt.HasText("无优先级") {
		t.Fatalf("%v", tt.Texts())
	}
	segs := priorityBuckets([]store.Task{{Text: "a", Priority: "low"}, {Text: "b", Priority: "high"}, {Text: "c"}})
	if segs[0].tasks[0].Text != "b" || segs[2].tasks[0].Text != "a" || segs[3].tasks[0].Text != "c" {
		t.Fatalf("%+v", segs)
	}
}

// B4：⌘ 点击多选 → 批量条接管 → 批量完成 → 一次撤销。
func TestRDBulkSelect(t *testing.T) {
	a, tt, id := rdSeed(t)
	a.taskSub = 1
	tt.Frame()
	_ = tt.ClickWith(ui.Cmd, "回复设计评审意见")
	tt.Frame()
	_ = tt.Click("健身 45 分钟") // 已有选中时单击也是勾选
	tt.Frame()
	if len(a.taskChosen) != 2 || !tt.HasText("已选 2 个") {
		t.Fatalf("%v %v", a.taskChosen, tt.Texts())
	}
	if a.taskOpen != "" {
		t.Fatal("多选时不应展开编辑")
	}
	rdShot(t, a, "rd-bulk", 600)
	if err := tt.Click("完成"); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	r, _ := a.taskByID(id.review)
	if r.Status != "done" || len(a.taskChosen) != 0 || a.hudText != "已完成 2 个任务" {
		t.Fatalf("%v %v %q", r.Status, a.taskChosen, a.hudText)
	}
	n := len(a.store.Tasks())
	a.hudUndo()
	if r, _ := a.taskByID(id.review); r.Status == "done" {
		t.Fatal("撤销应恢复")
	}
	if g, _ := a.taskByID(id.gym); g.Recurrence != "weekdays" || len(a.store.Tasks()) != n-1 {
		t.Fatalf("撤销应删掉重复任务生成的下一期并恢复重复规则 %q %d→%d", g.Recurrence, n, len(a.store.Tasks()))
	}
}

// B5 / B6 / B8：发送后转进行中；来源小标；放久的灵感。
func TestRDSendSourceSpark(t *testing.T) {
	a, tt, id := rdSeed(t)
	a.tasksSent([]string{"task:" + id.review, "n1"})
	if r, _ := a.taskByID(id.review); r.Status != "doing" {
		t.Fatal("发送成功后应转进行中")
	}
	src := a.store.AddTask(store.Task{Text: "看下这篇文章", SourceApp: "Safari", SourceURL: "https://example.com/a"})
	sp := a.store.AddTask(store.Task{Text: "老灵感", Spark: true})
	sp.CreatedAt = rdNow.AddDate(0, 0, -16)
	_ = a.store.UpdateTask(sp)
	a.reload()
	a.taskSub = 1
	tt.Frame()
	for _, s := range []string{"Safari", "放了 16 天", "1 条已放 14 天以上 · 回顾"} {
		if !tt.HasText(s) {
			t.Fatalf("缺 %q %v", s, tt.Texts())
		}
	}
	_ = src
	_ = tt.Click("1 条已放 14 天以上 · 回顾")
	tt.Frame()
	tt.Key(0, ui.Key4) // 不设期限 = 转为待办
	tt.Frame()
	if g, _ := a.taskByID(sp.ID); g.Spark {
		t.Fatal("回顾里定了去向的灵感应转为待办")
	}
}

// D5：t / m / w 改到期，1–4 优先级，g 换分组。
func TestRDQuickKeys(t *testing.T) {
	a, tt, id := rdSeed(t)
	a.taskSub = 1
	a.taskFocus = id.shots
	tt.Frame()
	tt.Key(0, ui.KeyM)
	tt.Frame()
	if g, _ := a.taskByID(id.shots); !g.DueAt.Equal(dayStart(rdNow).AddDate(0, 0, 1).Add(9 * time.Hour)) {
		t.Fatalf("m = 明天 9:00：%v", g.DueAt)
	}
	tt.Key(0, ui.Key1)
	tt.Frame()
	if g, _ := a.taskByID(id.shots); g.Priority != "high" {
		t.Fatal("1 = 高")
	}
	tt.Key(0, ui.KeyG)
	tt.Frame()
	if g, _ := a.taskByID(id.shots); g.Section != id.life {
		t.Fatalf("g = 下一个分组：%q", g.Section)
	}
}

// C1 / F2b / C2 / C3 / C4：订阅页单列表、还在用吗、试用倒计时、本期金额。
func TestRDBillsPage(t *testing.T) {
	a, tt, _ := rdSeed(t)
	day := dayStart(rdNow)
	trial := a.store.AddBill(store.Bill{Kind: "subscription", Name: "Duolingo", Amount: 88, Cycle: "yearly", NextDueAt: day.AddDate(0, 0, 1), TrialUntil: day.AddDate(0, 0, 1), Status: "active"})
	a.reload()
	a.taskSub = 2
	tt.SetSize(360, 1100)
	tt.Frame()
	tt.Frame()
	if n := rdCount(tt, "Netflix"); n != 1 {
		t.Fatalf("Netflix 应只出现 1 次，实际 %d %v", n, tt.Texts())
	}
	for _, s := range []string{"今天 · 1 笔", "7 天内", "30 天内", "还在用吗？", "试用剩 1 天", "填本期金额", "首次扣款", "≈¥3280"} {
		if !tt.HasText(s) {
			t.Fatalf("缺 %q %v", s, tt.Texts())
		}
	}
	rdShot(t, a, "rd-bills2", 1100)
	if err := tt.Click("还在用"); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	nf := a.bills[slices.IndexFunc(a.bills, func(b store.Bill) bool { return b.Name == "Netflix" })]
	if !sameDay(nf.KeptFor, nf.NextDueAt) {
		t.Fatal("还在用：记下这一期")
	}
	if err := tt.Click("填本期金额"); err != nil {
		t.Fatal(err)
	}
	tt.Advance(time.Second) // 行高变了，下面的账单行平移补位，等它停稳再点
	tt.Frame()
	a.periodAmount = "2999.5"
	if err := tt.Click("保存"); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	card := a.bills[slices.IndexFunc(a.bills, func(b store.Bill) bool { return b.Kind == "creditCard" })]
	if card.Amount != 2999.5 || !sameDay(card.PeriodFor, card.NextDueAt) || tt.HasText("填本期金额") {
		t.Fatalf("%+v", card)
	}
	rs := a.store.BillsToRemind(rdNow)
	if !slices.ContainsFunc(rs, func(r store.BillReminder) bool { return r.Trial && r.Days == 1 && r.Bill.ID == trial.ID }) {
		t.Fatalf("试用结束前一天应提醒 %+v", rs)
	}
}

// D1 / D2 / D3：菜单栏下一件事、行上提醒标记、到期气泡推到今晚 / 明早。
func TestRDReminderChain(t *testing.T) {
	a, tt, id := rdSeed(t)
	a.patchSettings(func(x *store.Settings) { x.TrayNextDue = true })
	if got := a.trayTitle(); got != "产品周会 · 30′" {
		t.Fatalf("一小时内带名字与倒计时：%q", got)
	}
	a.calEvents = nil
	if got := a.trayTitle(); got != "16:30" {
		t.Fatalf("一小时外只给时刻：%q", got)
	}
	offs := []int{15, 0}
	r, _ := a.taskByID(id.review)
	r.ReminderOffsets = &offs
	_ = a.store.UpdateTask(r)
	a.reload()
	a.taskSub = 1
	tt.Frame()
	if !tt.HasText("提前 15 分") {
		t.Fatalf("%v", tt.Texts())
	}
	if o := dueLaterOptions(rdNow); len(o) != 2 || o[0].key != "tonight" {
		t.Fatalf("%+v", o)
	}
	if o := dueLaterOptions(time.Date(2026, 12, 4, 19, 45, 0, 0, time.Local)); len(o) != 1 || o[0].key != "morning" {
		t.Fatalf("19:45 不再给今晚 %+v", o)
	}
	a.hudDueTo([]string{id.review}, dayStart(rdNow).Add(20*time.Hour))
	if g, _ := a.taskByID(id.review); !g.DueAt.Equal(dayStart(rdNow).Add(20 * time.Hour)) {
		t.Fatalf("%v", g.DueAt)
	}
}
