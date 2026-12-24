package main

import (
	"context"
	"errors"
	"slices"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"

	"github.com/toskr/native/internal/ai"
	"github.com/toskr/native/internal/macos"
	"github.com/toskr/native/internal/store"
)

func withEN(t *testing.T, fn func()) {
	t.Helper()
	langEN.Store(true)
	defer langEN.Store(false)
	fn()
}

func dailyTalk(id, title string, busy time.Duration, to time.Time, said string) macos.AgentTalk {
	return macos.AgentTalk{Agent: "claude", ID: id, Title: title, Dir: "/Users/me/pay", Asks: []string{"把" + title + "做掉"}, Turns: 3, Said: said, From: to.Add(-busy), To: to, Busy: busy}
}

// 一天的材料归成三段：对话按用时取前几段、同名并掉，临时目录里跑的、没等到回答的不列；任务按状态和到期日归；笔记只摆出来。
func TestDayOf(t *testing.T) {
	setTestRegion(t, "zh-CN")
	now := day(2026, 12, 22, 18, 10) // 周二
	at := func(h, m int) time.Time { return day(2026, 12, 22, h, m) }
	open := dailyTalk("open", "支付回调超时", time.Hour, at(18, 6), "定位到连接池")
	open.Open = true
	cut := dailyTalk("cut", "对账表", 30*time.Minute, at(11, 0), "") // 问了，没等到回答就关掉了
	cut.Open = true
	stop := dailyTalk("stop", "拆分模块", 40*time.Minute, at(12, 0), "拆完了三个") // 上一轮答过，最后一轮被打断
	stop.Open = true
	tmp := dailyTalk("tmp", "跑脚本", 5*time.Hour, at(13, 0), "跑完了")
	tmp.Dir = "/private/tmp/x"
	bare := dailyTalk("bare", "", time.Minute, at(9, 0), "好")
	bare.Asks = []string{"\n看一下日志\n第二行"}
	none := dailyTalk("none", "", time.Hour, at(9, 0), "好")
	none.Asks = nil
	talks := []macos.AgentTalk{
		dailyTalk("a", "退款接口加上幂等", 20*time.Minute, at(10, 0), "旧回答"), open, cut, stop, tmp, bare, none,
		dailyTalk("a2", "退款接口加上幂等", 90*time.Minute, at(16, 0), "212 项测试通过"),
		dailyTalk("run", "跑全量测试", 10*time.Minute, at(14, 0), "上一轮的回答"),
	}
	tasks := []store.Task{
		{ID: "1", Text: "发版\n备注", Status: "done", CompletedAt: at(15, 0)},
		{ID: "2", Text: "昨天做完的", Status: "done", CompletedAt: at(-10, 0)},
		{ID: "3", Text: "接口文档", Status: "doing", Checklist: []store.ChecklistItem{{Done: true}, {}, {}}},
		{ID: "4", Text: "灰度", Status: "todo", DueAt: day(2026, 12, 23, 10, 0)},
		{ID: "5", Text: "今天该做没做的", Status: "todo", DueAt: at(9, 0)},
		{ID: "6", Text: "上周逾期的", Status: "todo", DueAt: day(2026, 12, 15, 9, 0)},
		{ID: "7", Text: "后天的", Status: "todo", DueAt: day(2026, 12, 24, 9, 0)},
		{ID: "8", Text: "没排期的", Status: "todo"},
		{ID: "9", Text: "闪念", Status: "todo", Spark: true, DueAt: day(2026, 12, 23, 9, 0)},
	}
	notes := []store.Note{
		{ID: "n1", Section: "inbox", Text: "评审定了先上补扫", CreatedAt: at(11, 0)},
		{ID: "n2", Section: "inbox", Text: "划词收的", SourceApp: "Chrome", CreatedAt: at(11, 0)},
		{ID: "n3", Section: "inbox", Text: "发出去的提示词", CreatedAt: at(11, 0), SentAt: at(11, 1)},
		{ID: "n4", Section: "inbox", Text: "昨天的", CreatedAt: at(-10, 0)},
		{ID: "n5", Section: store.SectionClipboard, Text: "剪贴的", CreatedAt: at(11, 0)},
		{ID: "n6", Section: "inbox", Text: "打码的", Blur: true, CreatedAt: at(11, 0)},
		{ID: "n7", Section: "inbox", Text: "旧的今天改过", CreatedAt: at(-90, 0), UpdatedAt: at(12, 0)},
	}
	f := dayOf(now, talks, func(agent, id string) bool { return agent == "claude" && id == "run" }, tasks, notes)
	parts := func(f dayFacts) (out [dailyParts][]string) {
		for _, x := range f.things {
			out[x.part] = append(out[x.part], x.text)
		}
		return out
	}
	want := [dailyParts][]string{
		{"发版", "退款接口加上幂等", "拆分模块", "看一下日志"},
		{"接口文档（1/3）", "支付回调超时", "跑全量测试"},
		{"灰度", "今天该做没做的"},
	}
	for i, got := range parts(f) {
		if !slices.Equal(got, want[i]) {
			t.Errorf("第 %d 段 %q，应为 %q", i, got, want[i])
		}
	}
	if f.talks != 5 || f.more != 1 || f.tasks != 4 {
		t.Errorf("用了 %d 段对话（没列 %d）、%d 个任务", f.talks, f.more, f.tasks)
	}
	if !slices.Equal(f.notes, []string{"评审定了先上补扫", "旧的今天改过"}) {
		t.Errorf("笔记 %q", f.notes)
	}
	if x := f.things[slices.IndexFunc(f.things, func(x dayThing) bool { return x.text == "退款接口加上幂等" })].talk; x.ID != "a2" || x.Busy != 110*time.Minute || x.Turns != 6 || x.Said != "212 项测试通过" {
		t.Errorf("同名的并成一段、内容取后一次的：%+v", *x)
	}

	var many []macos.AgentTalk
	for i := range 12 {
		many = append(many, dailyTalk(itoa(i), "第"+itoa(i)+"件", time.Duration(i+1)*time.Minute, at(10, i), "好了"))
	}
	f = dayOf(now, many, func(string, string) bool { return false }, nil, nil)
	if got := parts(f)[dailyDone]; len(got) != dailyTalks || got[0] != "第11件" || f.more != 4 {
		t.Errorf("按用时取前 %d 段，其余只写个数：%q more=%d", dailyTalks, got, f.more)
	}
	if f = dayOf(day(2026, 12, 31, 18, 0), nil, nil, []store.Task{{ID: "x", Text: "节后做", Status: "todo", DueAt: day(2027, 1, 4, 9, 0)}}, nil); len(f.things) != 1 {
		t.Error("放假前一天，「明天」是节后第一个工作日", f.next)
	}
}

func TestDailyHead(t *testing.T) {
	now := day(2026, 12, 22, 18, 0)
	for _, x := range []struct {
		part int
		next time.Time
		zh   string
		en   string
	}{
		{dailyDone, time.Time{}, "做完", "Done"},
		{dailyDoing, time.Time{}, "还在做", "In progress"},
		{dailyNext, day(2026, 12, 23, 0, 0), "明天", "Tomorrow"},
		{dailyNext, day(2026, 12, 25, 0, 0), "周五", "Friday"},
		{dailyNext, day(2027, 1, 4, 0, 0), "1月4日", "Jan 4"},
	} {
		if got := dailyHead(x.part, x.next, now); got != x.zh {
			t.Errorf("%d %q，应为 %q", x.part, got, x.zh)
		}
		withEN(t, func() {
			if got := dailyHead(x.part, x.next, now); got != x.en {
				t.Errorf("%d %q，应为 %q", x.part, got, x.en)
			}
		})
	}
}

func TestParseDaily(t *testing.T) {
	for name, in := range map[string]string{
		"标准":   "## 做完\n- 退款接口加上幂等\n- 对账表改成分批导出\n\n## 还在做\n- 回调超时\n## 明天\n",
		"加粗冒号": "**做完：**\n1. 退款接口加上幂等\n2、对账表改成分批导出\n还在做:\n* 回调超时\n明天：\n",
		"英文标题": "Done\n• 退款接口加上幂等\n• **对账表**改成分批导出\n# In progress\n回调超时",
	} {
		parts, ok := parseDaily(in)
		if !ok || !slices.Equal(parts[0], []string{"退款接口加上幂等", "对账表改成分批导出"}) || !slices.Equal(parts[1], []string{"回调超时"}) || len(parts[2]) != 0 {
			t.Errorf("%s：%q %v", name, parts, ok)
		}
	}
	for _, in := range []string{"", "好的，我来写。", "## 做完\n\n## 明天\n"} {
		if parts, ok := parseDaily(in); ok {
			t.Errorf("%q 不该当成日报：%q", in, parts)
		}
	}
	if parts, _ := parseDaily("## 做完\n- 明天要用的脚本写好了\n"); len(parts[0]) != 1 {
		t.Error("以段名开头的一条不是标题", parts)
	}
}

// dailyApp：打开了日报窗，今天有几段对话、几个任务和一条笔记，都读完了。
func dailyApp(t *testing.T) (*app, *ui.Tester) {
	t.Helper()
	a, _ := testApp(t)
	now := day(2026, 12, 22, 18, 10)
	a.clock = func() time.Time { return now }
	old := dayTalks
	t.Cleanup(func() { dayTalks = old })
	open := dailyTalk("c", "支付回调超时", 70*time.Minute, now.Add(-4*time.Minute), "已定位到连接池")
	open.Open = true
	dayTalks = func(from, to time.Time) []macos.AgentTalk {
		if !from.Equal(dayStart(now)) || !to.Equal(now) {
			t.Errorf("应读今天零点到此刻：%v %v", from, to)
		}
		return []macos.AgentTalk{
			dailyTalk("a", "退款接口加上幂等", 2*time.Hour, now.Add(-3*time.Hour), "加好了，**212 项**测试通过。"),
			dailyTalk("b", "对账表改成分批导出，一次五千行，导出前先估一下要多久", time.Hour, now.Add(-5*time.Hour), "改好了"), open,
		}
	}
	a.store.AddTask(store.Task{Text: "退款接口上灰度", DueAt: day(2026, 12, 23, 10, 0)})
	done := a.store.AddTask(store.Task{Text: "发版说明写完"})
	a.store.CompleteTask(done.ID, true, now.Add(-time.Hour))
	a.openDaily()
	tt := ui.NewTester(a.dailyView, dailyW, dailyH)
	waitFor(t, func() bool { return a.daily.reading == 0 })
	settled(tt, false)
	return a, tt
}

func rowsOf(d *daily, part int) (out []string) {
	for _, r := range d.rows[part] {
		out = append(out, r.text)
	}
	return out
}

// 打开就有清单；改字、回车加一条、空条退格删掉、点 ✕ 删掉、粘进来几行拆成几条；复制的内容不含时间条和来源。
func TestDailyWindow(t *testing.T) {
	a, tt := dailyApp(t)
	rec := &recSys{}
	a.sys = rec
	d := a.daily
	if got := rowsOf(d, dailyDone); !slices.Equal(got, []string{"发版说明写完", "退款接口加上幂等", "对账表改成分批导出，一次五千行，导出前先估一下要多久"}) {
		t.Fatalf("做完 %q", got)
	}
	if !tt.HasText("来自 3 段对话、2 个任务") || !tt.HasText("12 月 22 日") || tt.HasText("时间条只有你看得到") {
		t.Fatal(tt.Texts())
	}
	mustClick(t, tt, "打开时间条")
	if a.setJump != "融合" {
		t.Fatal("时间条没开时，点一下去设置里打开", a.setJump)
	}
	a.patchSettings(func(s *store.Settings) { s.WorkOn = true })
	if settled(tt, false); tt.HasText("打开时间条") {
		t.Fatal("开着但还没记到时不再提")
	}
	a.worklog = workLog{loaded: true, spans: []workSpan{{workCode, day(2026, 12, 22, 9, 30), day(2026, 12, 22, 12, 0)}, {workMeet, day(2026, 12, 22, 14, 0), day(2026, 12, 22, 15, 0)}}}
	settled(tt, false)
	if !tt.HasText("时间条只有你看得到") || !tt.HasText("2 小时 30 分") || !tt.HasText("开会") || tt.HasText("视频") {
		t.Fatal("有记录才出时间条，没用过的类别不写", tt.Texts())
	}

	focusRow := func(part, i int) *dailyRow {
		t.Helper()
		r := d.rows[part][i]
		d.focus = r.id
		settled(tt, false)
		return r
	}
	focusRow(dailyDone, 1)
	tt.Key(0, ui.KeyEnd)
	tt.Type("，212 项测试通过")
	tt.Key(0, ui.KeyEnter)
	settled(tt, false)
	tt.Type("评审定了先上补扫")
	settled(tt, false)
	if got := rowsOf(d, dailyDone); len(got) != 4 || got[1] != "退款接口加上幂等，212 项测试通过" || got[2] != "评审定了先上补扫" || !d.edited {
		t.Fatalf("改字、回车加一条 %q", got)
	}
	tt.Key(0, ui.KeyEnter)
	settled(tt, false)
	if n := len(d.rows[dailyDone]); n != 5 {
		t.Fatal("应多一条空的", n)
	}
	tt.Key(0, ui.KeyBackspace)
	settled(tt, false)
	if got := rowsOf(d, dailyDone); len(got) != 4 || d.focus != d.rows[dailyDone][2].id {
		t.Fatalf("空的一条按退格删掉，光标回到上一条 %q", got)
	}
	tt.Type("，\n第二行\n\n第三行")
	settled(tt, false)
	if got := rowsOf(d, dailyDone); len(got) != 6 || got[2] != "评审定了先上补扫，" || got[3] != "第二行" || got[4] != "第三行" {
		t.Fatalf("粘进来几行拆成几条 %q", got)
	}
	for range 2 {
		d.remove(dailyDone, 3, false)
	}
	settled(tt, false)
	if err := tt.Click("删掉：对账表改成分批导出，一次五千行，导出前先估一下要多久"); err != nil {
		t.Fatal(err)
	}
	settled(tt, false)
	if got := rowsOf(d, dailyDone); len(got) != 3 {
		t.Fatalf("点 ✕ 删掉一条 %q", got)
	}
	if err := tt.Click("明天：加一条"); err != nil {
		t.Fatal(err)
	}
	settled(tt, false)
	tt.Type("排查队列积压")
	settled(tt, false)
	if err := tt.Click("复制日报"); err != nil {
		t.Fatal(err)
	}
	settled(tt, false)
	if len(rec.writes) != 1 {
		t.Fatal("应写一次剪贴板", rec.writes)
	}
	got := rec.writes[0]
	if !strings.HasPrefix(got, "12 月 22 日\n\n做完\n- 发版说明写完\n- 退款接口加上幂等，212 项测试通过\n- ") ||
		!strings.HasSuffix(got, "\n\n还在做\n- 支付回调超时\n\n明天\n- 退款接口上灰度\n- 排查队列积压") {
		t.Fatalf("复制的日报：\n%s", got)
	}
	for _, s := range []string{"代码和 AI", "开会", "小时", "来自", "Claude", "段对话"} {
		if strings.Contains(got, s) {
			t.Errorf("复制出去的内容里不该有 %q", s)
		}
	}

	a.openDaily() // 改过的：再打开还在，不重读
	if d != a.daily || d.reading != 0 || !slices.Contains(rowsOf(d, dailyNext), "排查队列积压") {
		t.Fatal("同一天再打开，改过的应还在")
	}
	if err := tt.Click("按今天的记录重新整理"); err != nil {
		t.Fatal(err)
	}
	waitFor(t, func() bool { return a.daily.reading == 0 })
	settled(tt, false)
	if slices.Contains(rowsOf(d, dailyNext), "排查队列积压") {
		t.Fatal("重新整理应换掉改过的")
	}
	a.hudUndo()
	if !slices.Contains(rowsOf(d, dailyNext), "排查队列积压") {
		t.Fatal("撤销后应换回来")
	}
	next := day(2026, 12, 23, 18, 0)
	dayTalks = func(time.Time, time.Time) []macos.AgentTalk { return nil }
	a.clock = func() time.Time { return next }
	a.openDaily()
	waitFor(t, func() bool { return a.daily.reading == 0 })
	if a.daily == d {
		t.Fatal("第二天打开是新的一份")
	}
}

// 笔记不自动进日报：看不出是做完的事还是待办，点一下才加。
func TestDailyNotes(t *testing.T) {
	a, tt := dailyApp(t)
	d := a.daily
	d.facts.notes = []string{"评审定了先上补扫", "买牛奶"}
	settled(tt, false)
	if strings.Contains(d.text(), "补扫") || strings.Contains(d.material(), "补扫") {
		t.Fatal("没加进来的笔记不能进正文，也不能交给 AI")
	}
	if err := tt.Click("加进来：评审定了先上补扫"); err != nil {
		t.Fatal(err)
	}
	settled(tt, false)
	if !strings.Contains(d.text(), "- 评审定了先上补扫") || !slices.Equal(d.facts.notes, []string{"买牛奶"}) {
		t.Fatal(d.text(), d.facts.notes)
	}
}

// 写成句子：只有点了才发，发的是清单里此刻列着的；写着发到哪、发多少；能停、能改回清单；失败和格式不对时清单不动。
func TestDailyWrite(t *testing.T) {
	a, tt := dailyApp(t)
	d := a.daily
	oldStream, oldKey := aiRewriteStream, aiKey
	t.Cleanup(func() { aiRewriteStream, aiKey = oldStream, oldKey })
	sent := ""
	reply, fail := "## 做完\n- 退款接口加上幂等，212 项测试通过\n## 还在做\n- 回调超时已定位到连接池\n## 明天\n- 退款接口上灰度", error(nil)
	hold := make(chan struct{})
	close(hold)
	var answered atomic.Int32
	aiRewriteStream = func(ctx context.Context, cfg ai.Config, system, text string, _ func(string)) (string, error) {
		defer answered.Add(1)
		<-hold
		sent = text
		return reply, fail
	}
	aiKey = func() string { return "" }
	settled(tt, false)
	if !tt.HasText("还没配置 AI 服务，点这里去设置。现在只在本机列清单") {
		t.Fatal(tt.Texts())
	}
	if err := tt.Click("用 AI 写成句子"); err != nil {
		t.Fatal(err)
	}
	settled(tt, false)
	if sent != "" || d.cancel != nil || a.setJump != "AI 智能" {
		t.Fatal("没配置时去设置，不发")
	}
	on := true
	aiKey = func() string { return "k" }
	a.patchSettings(func(s *store.Settings) {
		s.AIEnabled, s.AIEndpoint, s.AIModel, s.AIKeyHost = &on, "https://api.example.com/v1", "m", "api.example.com"
	})
	settled(tt, false)
	if !strings.Contains(strings.Join(tt.Texts(), "|"), "会发给 api.example.com") {
		t.Fatal("要写明发到哪", tt.Texts())
	}
	click := func(label string) {
		t.Helper()
		if err := tt.Click(label); err != nil {
			t.Fatal(err)
		}
		settled(tt, false)
	}
	click("删掉：对账表改成分批导出，一次五千行，导出前先估一下要多久")
	before := rowsOf(d, dailyDone)
	click("用 AI 写成句子")
	waitFor(t, func() bool { return d.cancel == nil })
	settled(tt, false)
	if strings.Contains(sent, "对账表") || !strings.Contains(sent, "- [做完] 退款接口加上幂等") || !strings.Contains(sent, "结果：加好了，212 项测试通过。") || !strings.Contains(sent, "项目：pay") {
		t.Fatalf("发出去的应是清单里列着的：\n%s", sent)
	}
	if got := rowsOf(d, dailyDone); !slices.Equal(got, []string{"退款接口加上幂等，212 项测试通过"}) || !d.edited {
		t.Fatalf("写成的句子换进草稿 %q", got)
	}
	click("改回清单")
	if got := rowsOf(d, dailyDone); !slices.Equal(got, before) {
		t.Fatalf("改回清单 %q", got)
	}
	for _, x := range []struct {
		reply string
		err   error
	}{{"好的，我来写", nil}, {"", errors.New("网络断了")}} {
		reply, fail = x.reply, x.err
		click("用 AI 写成句子")
		waitFor(t, func() bool { return d.cancel == nil })
		settled(tt, false)
		if got := rowsOf(d, dailyDone); !slices.Equal(got, before) || d.list != nil || a.hudKind != "warn" {
			t.Fatalf("没写成时清单不动、要说一声 %q %s", got, a.hudKind)
		}
	}
	reply, fail, hold = "## 做完\n- 晚到的", nil, make(chan struct{})
	settled(tt, false)
	click("用 AI 写成句子")
	if !tt.HasText("正在写成句子…") {
		t.Fatal(tt.Texts())
	}
	click("正在写成句子…")
	close(hold)
	waitFor(t, func() bool { return answered.Load() == 4 })
	time.Sleep(20 * time.Millisecond)
	settled(tt, false)
	if got := rowsOf(d, dailyDone); !slices.Equal(got, before) || d.cancel != nil {
		t.Fatalf("停下之后晚到的回答不能换掉清单 %q", got)
	}
}

func TestDailyEmpty(t *testing.T) {
	a, _ := testApp(t)
	rec := &recSys{}
	a.sys = rec
	old := dayTalks
	t.Cleanup(func() { dayTalks = old })
	dayTalks = func(time.Time, time.Time) []macos.AgentTalk { return nil }
	a.openDaily()
	tt := ui.NewTester(a.dailyView, dailyMinW, dailyMinH)
	waitFor(t, func() bool { return a.daily.reading == 0 })
	settled(tt, false)
	if !tt.HasText("今天还没有对话和任务") {
		t.Fatal(tt.Texts())
	}
	if err := tt.Click("复制日报"); err != nil {
		t.Fatal(err)
	}
	if len(rec.writes) != 0 {
		t.Fatalf("空的不复制 %q", rec.writes)
	}
}

// 截图目检（TOSKR_SHOT_DIR）：平常、AI 写完、空的、英文。
func TestDailyShots(t *testing.T) {
	if shotPath("") == "" {
		t.Skip("未设 TOSKR_SHOT_DIR")
	}
	a, tt := dailyApp(t)
	at := func(h, m int) time.Time { return day(2026, 12, 22, h, m) }
	a.worklog.loaded = true
	a.worklog.spans = []workSpan{
		{workCode, at(9, 32), at(10, 40)}, {workChat, at(10, 40), at(10, 58)}, {workOther, at(10, 58), at(11, 10)}, {workCode, at(11, 10), at(12, 4)},
		{workVideo, at(12, 40), at(13, 5)}, {workMeet, at(14, 0), at(14, 50)}, {workCode, at(14, 50), at(16, 20)}, {workChat, at(16, 20), at(16, 41)}, {workCode, at(16, 41), at(18, 10)},
	}
	a.daily.facts.notes = []string{"评审定了先上补扫，再换延迟队列"}
	a.daily.facts.more = 82
	spans := a.worklog.spans
	a.worklog.spans = nil
	shotLD(t, a, tt, "daily-nobar")
	a.worklog.spans = spans
	oldKey := aiKey
	t.Cleanup(func() { aiKey = oldKey })
	on := true
	aiKey = func() string { return "k" }
	a.patchSettings(func(s *store.Settings) {
		s.AIEnabled, s.AIEndpoint, s.AIModel, s.AIKeyHost = &on, "https://api.deepseek.com", "m", "api.deepseek.com"
	})
	settled(tt, false)
	shotLD(t, a, tt, "daily")
	r, _ := tt.Find("删掉：退款接口加上幂等")
	tt.Move(r.X-60, r.Y+8)
	tt.Advance(2 * time.Second)
	shotLD(t, a, tt, "daily-hover")
	tt.Move(2, 2)
	a.daily.list = &a.daily.rows
	settled(tt, false)
	shotLD(t, a, tt, "daily-written")
	a.daily.list = nil
	tt.SetSize(dailyMinW, dailyMinH)
	withEN(t, func() { shotLD(t, a, tt, "daily-en-min") })
}
