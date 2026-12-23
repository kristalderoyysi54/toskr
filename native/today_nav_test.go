package main

import (
	"fmt"
	"slices"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"

	"github.com/toskr/native/internal/macos"
	"github.com/toskr/native/internal/store"
)

// 任15：往日未完成先露两条，区头写总数和「还有 N 条」，点开原地展开；全天日程一行小片，悬停的「＋」建准备任务；数字为 0 的不写。
func TestTodayCompact(t *testing.T) {
	a, tt, _ := rdSeed(t)
	a.taskSub = 0
	for i := range 3 {
		a.store.AddTask(store.Task{Text: fmt.Sprintf("旧账 %d", i+1), DueAt: rdNow.Add(-time.Duration(20+i) * time.Hour)})
	}
	a.reload()
	tt.SetSize(360, 720)
	tt.Frame()
	tt.Advance(time.Second)
	tt.Frame()
	if !tt.HasText("还有 3 条") || tt.HasText("旧账 1") || !tt.HasText("续签房租合同") {
		t.Fatalf("先露最早的两条：%v", tt.Texts())
	}
	if g, ok := tt.Find("今天的时间轴"); !ok || g.Y > 460 { // 以前 5 条往日任务会把它推到 660 多
		t.Fatalf("时间轴应在第一屏靠上：%v", g)
	}
	shotLD(t, a, tt, "today-compact")
	mustClick(t, tt, "还有 3 条")
	tt.Frame()
	if !tt.HasText("旧账 1") || !tt.HasText("收起") {
		t.Fatalf("展开后全部列出：%v", tt.Texts())
	}
	r, ok := tt.Find("妈妈生日")
	if !ok {
		t.Fatal("全天日程小片")
	}
	tt.Move(r.X+r.W/2, r.Y+r.H/2)
	tt.Frame()
	mustClick(t, tt, "建「准备」任务，提前 3 天到期")
	if !slices.ContainsFunc(a.store.Tasks(), func(x store.Task) bool { return x.Text == "准备：妈妈生日" }) {
		t.Fatal("应建准备任务")
	}
	b, tt2 := testApp(t)
	b.clock = func() time.Time { return rdNow }
	b.switchPage(pageTasks)
	b.taskSub = 0
	tt2.Frame()
	if tt2.HasText("逾期") || tt2.HasText("扣款") || tt2.HasText("0/0") {
		t.Fatalf("没有内容时整行不画：%v", tt2.Texts())
	}
}

// 任11：开始前 10 分钟到结束给「加入会议」（卡片、时间块、⌘K），用默认浏览器打开；没有地址的和以前一样。
func TestJoinMeeting(t *testing.T) {
	a, tt, _ := rdSeed(t)
	a.taskSub = 0
	const link = "https://meeting.tencent.com/dm/AbC123"
	a.calEvents[0].Meeting = link
	opened := ""
	old := openLink
	openLink = func(u string) { opened = u }
	defer func() { openLink = old }()
	joins := func(at time.Time) (n int, cmd bool) {
		a.clock = func() time.Time { return at }
		tt.Frame()
		tt.Frame()
		return rdCount(tt, "加入会议"), slices.ContainsFunc(a.commandItems("加入会议"), func(it cmdItem) bool { return it.label == "加入会议：产品周会" })
	}
	day := dayStart(rdNow)
	for _, c := range []struct {
		h, m, n int
		cmd     bool
	}{{14, 49, 0, false}, {14, 50, 2, true}, {15, 40, 2, true}, {16, 0, 0, false}} {
		if n, cmd := joins(day.Add(time.Duration(c.h)*time.Hour + time.Duration(c.m)*time.Minute)); n != c.n*2 || cmd != c.cmd { // 每处的名字和文字各算一次
			t.Fatalf("%d:%02d 应有 %d 处、⌘K %v，得 %d %v：%v", c.h, c.m, c.n, c.cmd, n, cmd, tt.Texts())
		}
	}
	joins(day.Add(14*time.Hour + 52*time.Minute))
	shotLD(t, a, tt, "today-join")
	mustClick(t, tt, "加入会议")
	if opened != link {
		t.Fatalf("应打开会议地址：%q", opened)
	}
	joins(day.Add(15*time.Hour + 40*time.Minute))
	if !tt.HasText("进行中") || !tt.HasText("· 还剩 20 分钟") {
		t.Fatalf("进行中：%v", tt.Texts())
	}
	shotLD(t, a, tt, "today-joining")
	a.calEvents = append(a.calEvents, macos.CalendarEvent{ID: "all", Title: "全天", AllDay: true, Meeting: link})
	if joinable(a.calEvents[2], rdNow) {
		t.Fatal("全天日程不给加入会议")
	}
}

// 任8：今天页 ↑↓ 走往日未完成（露出来的）→ 时间轴 → 未排期，空格完成、m 改到明天、Enter 展开；⌘[ ⌘] 切子页；订阅页 ↑↓ 选账单、空格标记已还。
func TestTodayAndBillKeys(t *testing.T) {
	a, tt, id := rdSeed(t)
	a.taskSub = 0
	tt.Frame()
	var seen []string
	for range 6 {
		tt.Key(0, ui.KeyDown)
		tt.Frame()
		if len(seen) == 0 || seen[len(seen)-1] != a.taskFocus {
			seen = append(seen, a.taskFocus)
		}
	}
	if want := []string{id.lease, id.car, id.report, id.review, id.shots}; !slices.Equal(seen, want) {
		t.Fatalf("顺序 %v 应 %v", seen, want)
	}
	tt.Key(0, ui.KeyUp)
	tt.Key(0, ui.KeyUp)
	tt.Frame()
	if a.taskFocus != id.report || !slices.Contains(tt.Texts(), "Space") {
		t.Fatalf("焦点回到时间块，底部给键位：%v", tt.Texts())
	}
	tt.Advance(time.Second)
	if b, ok := tt.Find("交 Q4 复盘报告"); !ok || b.Y+b.H > 720 {
		t.Fatalf("焦点块要滚到可见：%v", b)
	}
	shotLD(t, a, tt, "today-focus")
	tt.Key(0, ui.KeyM)
	if x, _ := a.taskByID(id.report); !sameDay(x.DueAt, rdNow.AddDate(0, 0, 1)) {
		t.Fatalf("m 应改到明天：%v", x.DueAt)
	}
	a.hudUndo()
	tt.Frame()
	tt.Key(0, ui.KeySpace)
	if x, _ := a.taskByID(id.report); x.Status != "done" {
		t.Fatal("空格完成")
	}
	tt.Key(0, ui.KeyEnter)
	tt.Frame()
	if a.taskOpen != id.report {
		t.Fatal("Enter 展开")
	}
	tt.Key(0, ui.KeyEscape)
	tt.Frame()
	tt.Key(ui.Cmd, ui.KeyBracketRight)
	tt.Frame()
	tt.Key(ui.Cmd, ui.KeyBracketRight)
	tt.Frame()
	if a.taskSub != 2 {
		t.Fatalf("⌘] 两次到订阅：%d", a.taskSub)
	}
	tt.Key(ui.Cmd, ui.KeyBracketRight)
	if a.taskSub != 2 {
		t.Fatal("到头不循环")
	}
	for range 3 { // Netflix → iCloud+ → 信用卡
		tt.Key(0, ui.KeyDown)
		tt.Frame()
	}
	b, _ := a.billByID(a.billFocus)
	if b.Name != "招商银行信用卡" || !tt.HasText("标记已还") {
		t.Fatalf("应停在信用卡：%q %v", b.Name, tt.Texts())
	}
	shotLD(t, a, tt, "bill-focus")
	tt.Key(0, ui.KeySpace)
	tt.Frame()
	tt.Frame()
	if a.paying != b.ID || a.payAmount != "3280" {
		t.Fatalf("空格展开实付 %q %q", a.paying, a.payAmount)
	}
	tt.Key(0, ui.KeyEnter)
	if b, _ = a.billByID(b.ID); !store.CardPaidForCurrentCycle(b, rdNow) {
		t.Fatal("回车确认已还")
	}
	tt.Key(ui.Cmd, ui.KeyBracketLeft)
	if a.taskSub != 1 {
		t.Fatal("⌘[ 回任务")
	}
	for q, sub := range map[string]int{"打开今天": 0, "打开任务": 1, "打开订阅": 2} {
		items := a.commandItems(q)
		if len(items) == 0 || items[0].label != q {
			t.Fatalf("⌘K 应有 %s", q)
		}
		items[0].run()
		if a.taskSub != sub {
			t.Fatalf("%s 停在 %d", q, a.taskSub)
		}
	}
}
