//go:build darwin

package macos

import (
	"os"
	"strings"
	"testing"
	"time"
)

func TestClaudeTaskService(t *testing.T) {
	for _, title := range []string{"用 16.5.1 重新启动开发服务器（后台常驻）", "常驻服务 · 网页预览", "启动开发服务器", "pnpm run dev", "Start local dev server", "啟動開發伺服器"} {
		if !isClaudeService(title) {
			t.Errorf("漏判常驻 %q", title)
		}
	}
	for _, title := range []string{"后台跑全站回归", "启动开发服务器并运行测试", "检查常驻服务状态", "等待服务就绪", "start dev server and run tests", "npm run build", "运行耗时任务", ""} {
		if isClaudeService(title) {
			t.Errorf("误判常驻 %q", title)
		}
	}
}

func TestClaudeTaskElapsed(t *testing.T) {
	now := time.Unix(1800000000, 0)
	for label, seconds := range map[string]int{"1小时 16分钟 36秒": 4596, "13分钟 38秒": 818, "2小時 3分 8秒": 7388, "6s": 6, "22h 31m 10s": 81070, "0秒": 0} {
		if got := claudeStart(label, now); !got.Equal(now.Add(-time.Duration(seconds) * time.Second)) {
			t.Errorf("%s: %v", label, got)
		}
	}
	for _, label := range []string{"", "已完成 134", "10分钟 70秒", "2 个后台命令正在运行"} {
		if !claudeStart(label, now).IsZero() {
			t.Errorf("无效时间 %s", label)
		}
	}
}

func TestClaudeTaskName(t *testing.T) {
	f, err := os.CreateTemp(t.TempDir(), "*.jsonl")
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	const call = `{"type":"assistant","uuid":"msg","sessionId":"s","message":{"content":[{"type":"tool_use","name":"Bash","id":"other","input":{"description":"另一个任务"}},{"type":"tool_use","name":"Bash","id":"t1","input":{"description":"后台   回归","command":"不应展示"}}]}}`
	const link = `{"type":"user","sessionId":"s","sourceToolAssistantUUID":"msg","message":{"content":[{"type":"tool_result","tool_use_id":"t1"}]},"toolUseResult":{"backgroundTaskId":"job1"}}`
	write := func(s string) {
		t.Helper()
		if _, err := f.WriteString(s + "\n"); err != nil {
			t.Fatal(err)
		}
	}
	write(call)
	name, off := claudeTaskName(f, "s", "job1", 0)
	if name != "" {
		t.Fatal("无后台回执")
	}
	write(link)
	if name, _ := claudeTaskName(f, "s", "job1", off); name != "后台 回归" {
		t.Fatalf("增量识别 %q", name)
	}
	write(strings.Repeat("x", 300<<10))
	if name, _ := claudeTaskName(f, "s", "job1", 0); name != "后台 回归" {
		t.Fatalf("跨块 %q", name)
	}
	if name, _ := claudeTaskName(f, "s", "job2", 0); name != "" {
		t.Fatal("任务串用")
	}
	if name, _ := claudeTaskName(f, "other", "job1", 0); name != "" {
		t.Fatal("会话串用")
	}
	if name := claudeTaskDescription([]byte(call+"\n"+strings.Replace(link, "t1", "t2", 1)), "s", "job1"); name != "" {
		t.Fatal("工具调用串用")
	}
}
