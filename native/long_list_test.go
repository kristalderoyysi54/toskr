package main

import (
	"strings"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"

	"github.com/toskr/native/internal/store"
)

// 元素的 key 不能用封顶的计数文字：第 1000 个以后都叫「999+」，几个元素共用一份状态，点一个会作用到另一个。
// 无头测试遇到重复 key 直接 panic，正式应用只记一行日志。这里各造一份超过 1000 的内容。
func TestLongContentKeepsKeysApart(t *testing.T) {
	a, _ := testApp(t)
	add := func(n store.Note) store.Note {
		n.Section = store.SectionInbox
		out, _, err := a.store.Add(n)
		if err != nil {
			t.Fatal(err)
		}
		return out
	}
	md := add(store.Note{Text: strings.Repeat("普通一行\n", 1001) + "- 列表一\n\n正文\n\n- 列表二\n\n```\na\n```\n\n```\nb\n```\n"})
	words := add(store.Note{Text: strings.Repeat("word other ", 700)})
	code := add(store.Note{Kind: "code", Text: strings.Repeat("x := 1\n", 1100)})
	a.reload()
	detailTester(t, a, md).Frame()
	dt := detailTester(t, a, words)
	a.detail.pick = true
	dt.Frame()
	dt = detailTester(t, a, code)
	a.detail.findOn, a.detail.findQuery = true, "x"
	dt.Frame()
}

// 今天页 16:40 之后（当天第 1000 分钟起）有两段空档时，各自的「放入」排到各自的时刻。
func TestLateGapsPutTaskWhereClicked(t *testing.T) {
	a, _ := testApp(t)
	day := time.Date(2026, 12, 10, 0, 0, 0, 0, time.Local)
	a.clock = func() time.Time { return day.Add(16*time.Hour + 45*time.Minute) }
	for _, h := range []int{18, 20, 22} {
		a.store.AddTask(store.Task{Text: "已排期", DueAt: day.Add(time.Duration(h) * time.Hour), DurationMin: 60})
	}
	free := a.store.AddTask(store.Task{Text: "没排期", DurationMin: 30})
	a.reload()
	a.switchPage(pageTasks)
	a.taskSub, a.todayGridFull = 0, true
	tt := ui.NewTester(a.panelView, 380, 1400)
	tt.Frame()
	tt.Advance(time.Second)
	tt.Frame()
	if n := strings.Count(strings.Join(tt.Texts(), "\n"), "放入「没排期」"); n < 2 {
		t.Fatalf("应有两段空档各带「放入」，得 %d 处：%v", n, tt.Texts())
	}
	if err := tt.Click("放入「没排期」"); err != nil { // 第一处 = 最早的空档，从现在起
		t.Fatal(err)
	}
	tt.Frame()
	if got, _ := a.taskByID(free.ID); !got.DueAt.Equal(day.Add(16*time.Hour + 45*time.Minute)) {
		t.Fatalf("点第一段空档应排到 16:45，得 %s", got.DueAt.Format("15:04"))
	}
}

// 编号与数值不封顶：第 1000 行的有序列表、滑块上的 1000ms。
func TestNumbersAreNotCapped(t *testing.T) {
	src := strings.TrimSuffix(strings.Repeat("行\n", 1001), "\n")
	out, _, _ := applyBlockFormat(src, 0, len([]rune(src)), "numbered-list")
	if !strings.Contains(out, "\n1000. 行\n1001. 行") || strings.Contains(out, "999+") {
		t.Fatalf("有序列表编号：%q", out[len(out)-40:])
	}
	a, _ := testApp(t)
	a.patchSettings(func(x *store.Settings) { x.TriggerGapMs = 1000 })
	st := settingsAt(t, a, "捕获")
	_ = st.Click("高级")
	if st.Frame(); !st.HasText("1000ms") {
		t.Fatalf("间隔滑块应显示 1000ms：%v", st.Texts())
	}
}
