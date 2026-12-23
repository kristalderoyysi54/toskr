//go:build darwin

package macos

import (
	"fmt"
	"os"
	"testing"
	"time"
)

func TestClaudeTaskCount(t *testing.T) {
	for _, tc := range []struct {
		label   string
		heading bool
		want    int
	}{
		{"运行中 2", true, 2},
		{"运行中\u00a01", true, 1},
		{"Running 12", true, 12},
		{"2 个后台命令正在运行", false, 2},
		{"1 個背景指令正在執行", false, 1},
		{"1 background command is running", false, 1},
		{"2 background commands running", false, 2},
		{"运行中 2", false, 0},
		{"已完成 134 · 4 个失败", true, 0},
		{"已运行 2 个命令，已完成 1 个后台命令", false, 0},
		{"0 个后台命令正在运行", false, 0},
		{"还有 2 个后台命令正在运行", false, 0},
		{"2 个后台命令正在运行，稍后结束", false, 0},
		{"后台任务", true, 0},
		{"运行中 -1", true, 0},
		{"Running 3 tests", true, 0},
	} {
		if got := claudeTaskCount(tc.label, tc.heading); got != tc.want {
			t.Errorf("%q heading=%t got %d want %d", tc.label, tc.heading, got, tc.want)
		}
	}
}

// 侧边栏的行名在跑时多一截状态：「初中数学, 运行中」（2026-12-22 实机），日语界面用「、」分隔。
func TestClaudeRowRunning(t *testing.T) {
	for title, want := range map[string]bool{
		"初中数学, 运行中":           true,
		"Math, Running":       true,
		"數學, 執行中":             true,
		"a, b, Running":       true,
		"初中数学":                false,
		"初中数学, 未读":            false,
		"初中数学, 需要关注":          false,
		"为什么一直显示运行中":          false,
		"查一下, 运行中的服务":         false,
		"Fix running":         false,
		"初中数学, 运行中 的更多选项":     false,
		"岳阳楼模型 包含 Artifact":   false,
		"Running":             false,
		"Long, still running": false,
	} {
		if got := claudeRowRunning.MatchString(title); got != want {
			t.Errorf("%q got %t want %t", title, got, want)
		}
	}
}

// 侧边栏里的行停下来：做完了才算 Done，等用户处理、出错、行不见了都不算；闪掉一拍不算停。
func TestClaudeSettle(t *testing.T) {
	const run = "初中数学, 运行中"
	type step struct {
		titles []string
		whole  bool
		want   ClaudeWork
	}
	on, stop, done, off := ClaudeWork{Busy: true}, ClaudeWork{Busy: true, Stopped: true}, ClaudeWork{Done: true}, ClaudeWork{}
	for name, steps := range map[string][]step{
		"做完":          {{[]string{"项目", run}, true, on}, {[]string{"项目", "初中数学"}, true, stop}, {[]string{"项目", "初中数学"}, true, done}, {[]string{"初中数学"}, true, off}},
		"做完未读":        {{[]string{run}, true, on}, {[]string{"初中数学, 未读"}, true, stop}, {[]string{"初中数学, 未读"}, true, done}},
		"英文":          {{[]string{"A, B, Running"}, true, on}, {[]string{"A, B"}, true, stop}, {[]string{"A, B, Unread"}, true, done}},
		"等你处理":        {{[]string{run}, true, on}, {[]string{"初中数学, 需要关注"}, true, stop}, {[]string{"初中数学, 需要关注"}, true, off}},
		"出错":          {{[]string{run}, true, on}, {[]string{"初中数学, 错误"}, true, stop}, {[]string{"初中数学, 错误"}, true, off}},
		"侧边栏收起":       {{[]string{run}, true, on}, {nil, true, stop}, {nil, true, off}},
		"只剩名字相近的":     {{[]string{run}, true, on}, {[]string{"初中数学二"}, true, stop}, {[]string{"初中数学二"}, true, off}},
		"闪掉一拍":        {{[]string{run}, true, on}, {[]string{"初中数学"}, true, stop}, {[]string{run}, true, on}, {[]string{"初中数学"}, true, stop}},
		"没看全":         {{[]string{run}, true, on}, {nil, false, off}, {nil, false, off}, {[]string{"初中数学"}, true, stop}, {[]string{"初中数学"}, true, done}},
		"没看全但看到了":     {{[]string{run}, false, on}},
		"两个里停一个":      {{[]string{run, "普及组, 运行中"}, true, on}, {[]string{"初中数学", "普及组, 运行中"}, true, stop}, {[]string{"初中数学", "普及组, 运行中"}, true, ClaudeWork{Busy: true, Done: true}}, {[]string{"初中数学", "普及组, 运行中"}, true, on}},
		"本来就没在跑的不算做完": {{[]string{"初中数学"}, true, off}, {[]string{"初中数学, 未读"}, true, off}},
	} {
		var r ClaudeTaskReader
		for i, s := range steps {
			var got ClaudeWork
			if r.settle(s.titles, s.whole, &got); got != s.want {
				t.Errorf("%s 第 %d 拍：%+v，期望 %+v", name, i+1, got, s.want)
			}
		}
	}
}

func TestClaudeWorkingLabel(t *testing.T) {
	for label, want := range map[string]bool{
		"Claude 正在处理": true, "Claude is working": true, "Claude 正在處理": true,
		"Claude 正在处理图片": false, "Claude": false, "正在处理": false, "": false,
	} {
		if got := claudeWorking.MatchString(label); got != want {
			t.Errorf("%q got %t want %t", label, got, want)
		}
	}
}

// 实机只读核对：TOSKR_LIVE_CLAUDE=<进程号>:<窗口号>（窗口号见诊断日志「Claude 窗口 N」）。只报有没有在跑和耗时，不输出名称。
func TestClaudeBusyLive(t *testing.T) {
	var pid, id int
	if n, _ := fmt.Sscanf(os.Getenv("TOSKR_LIVE_CLAUDE"), "%d:%d", &pid, &id); n != 2 {
		t.Skip("真机检查：TOSKR_LIVE_CLAUDE=<进程号>:<窗口号>")
	}
	loadWinhost()
	for range 5 {
		start := time.Now()
		n, known, _, pane := claudeWindowTasks(int32(pid), uint32(id))
		mid := time.Now()
		titles, whole := claudeSidebar(int32(pid), uint32(id))
		took := time.Since(mid)
		running := 0
		for _, title := range titles {
			if claudeRowRunning.MatchString(title) {
				running++
			}
		}
		t.Logf("后台命令 %d 可核对=%t 主窗格在跑=%t（%dms） 侧边栏 %d 行、在跑 %d、看全了=%t（%dms）", n, known, pane, mid.Sub(start).Milliseconds(), len(titles), running, whole, took.Milliseconds())
		time.Sleep(300 * time.Millisecond)
	}
}
