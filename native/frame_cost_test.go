package main

import (
	"fmt"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"

	"github.com/toskr/native/internal/macos"
	"github.com/toskr/native/internal/store"
)

// 各窗口各页画一帧的耗时上限，按真实规模的数据量。本机实测各页在 2.5ms 以内、长文详情约 4–8ms；取多帧里最快的一帧，
// 机器忙时的抖动不会误报，而绘制函数里混进系统查询、读文件、起进程（设置窗曾每帧查两次系统权限，约 23ms）时每一帧都慢，躲不过。
// 权限、钥匙串、应用图标等查询都用真实实现，不打桩。
func TestFrameCost(t *testing.T) {
	skipInShort(t)
	skipUnderRace(t)
	limit := 10 * time.Millisecond
	a, _ := testApp(t)
	now := time.Now()
	for i := range 800 {
		a.store.Add(store.Note{Section: store.SectionClipboard, Text: fmt.Sprintf("第 %d 条：下午的评审改到 4 点，会议室换成 3F。", i), SourceApp: "Safari", BundleID: "com.apple.Safari", CreatedAt: now.Add(-time.Duration(i) * time.Minute)})
	}
	for i := range 200 {
		a.store.Add(store.Note{Section: store.SectionInbox, Text: fmt.Sprintf("笔记 %d：", i) + strings.Repeat("发布前再走一遍更新链路 `code`。", 1+i%12), SourceApp: "备忘录"})
		if i < 30 {
			a.store.AddBill(store.Bill{Kind: "subscription", Name: fmt.Sprintf("订阅 %d", i), Amount: 15, Currency: "¥", Cycle: "monthly", NextDueAt: now.AddDate(0, 0, i), Status: "active"})
		}
		a.store.AddTask(store.Task{Text: fmt.Sprintf("任务 %d", i), DueAt: now.Add(time.Duration(i-40) * 3 * time.Hour), DurationMin: 30})
	}
	a.patchSettings(func(x *store.Settings) {
		x.SubscriptionsEnabled, x.MessagesEnabled, x.SecretEnabled, x.CalendarOn = true, true, true, true
	})
	a.calEvents = []macos.CalendarEvent{{ID: "e1", Title: "周会", StartMs: now.UnixMilli(), EndMs: now.Add(time.Hour).UnixMilli()}}
	a.reload()

	check := func(name string, tt *ui.Tester) {
		t.Helper()
		for range 4 { // 走完首帧的一次性开销与过渡动画
			tt.Frame()
			tt.Advance(400 * time.Millisecond)
		}
		best := time.Hour
		for range 8 {
			s := time.Now()
			tt.Frame()
			best = min(best, time.Since(s))
		}
		t.Logf("%-12s %v", name, best.Round(10*time.Microsecond))
		if best > limit {
			t.Errorf("%s 画一帧最快也要 %v（上限 %v）：绘制函数里不要做系统查询、读文件或起进程", name, best, limit)
		}
	}

	panel := ui.NewTester(a.panelView, 380, 760)
	a.switchPage(pageClip)
	check("剪贴", panel)
	a.switchPage(pageNotes)
	for a.noteSub = range 3 { // 笔记 / 秘文 / 消息
		check("笔记页 "+itoa(a.noteSub), panel)
	}
	a.noteSub = 0
	a.switchPage(pageTasks)
	for a.taskSub = range 3 { // 今天 / 任务 / 订阅
		check("任务页 "+itoa(a.taskSub), panel)
	}

	long, _, err := a.store.Add(store.Note{Section: store.SectionInbox, Text: strings.Repeat("中文 some text，邮箱 ops@example.com\n```go\nfunc main() { x := 1 }\n```\n- 列表\n", 800), SourceApp: "Safari"})
	if err != nil {
		t.Fatal(err)
	}
	limit = 40 * time.Millisecond // 5 万多字的详情：排版本身就要几毫秒
	dt := detailTester(t, a, long)
	check("详情 长文", dt)
	a.enterDetailEdit(long)
	check("详情 编辑", dt)

	limit = 10 * time.Millisecond
	a.openSettingsState()
	set := ui.NewTester(a.settingsView, 1040, 800)
	pages := slices.Concat([]string{"通用", "伴随停靠", "右键菜单", "快捷键", "数据与备份", "权限", "使用概览", "诊断", "关于"},
		captureSubs(a.store.Settings()), pasteSubs, featureSubs(a.store.Settings()))
	for _, p := range pages {
		a.setJump = p
		check("设置 "+p, set)
	}
}
