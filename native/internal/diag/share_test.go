package diag

import (
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"testing"
	"time"
)

// 要公开贴出去的内容：用户目录、分组名、网站名、路径里的名字都不能留下；判断问题要用的部分要留下。
func TestShareHidesNames(t *testing.T) {
	home := "/Users/zhangsan"
	t.Setenv("HOME", home)
	names := []string{"客户甲", "客户甲 合同", "周报"}
	for _, x := range []struct{ in, want string }{
		{"分组速览: 打开「客户甲 合同」3 条", "分组速览: 打开「…」3 条"},
		{"自动备份完成 笔记=9 媒体=2 清理旧备份=0 目录=" + home + "/Documents/公司（新）/备份", "自动备份完成 笔记=9 媒体=2 清理旧备份=0 目录=~/…"},
		{"自动备份失败: open " + home + "/Documents/甲方 A/x.toskr: permission denied", "自动备份失败: open ~/…: permission denied"},
		{"数据目录切换到 /Volumes/甲方硬盘/toskr（迁移），重启生效", "数据目录切换到 /Volumes/…"},
		{"数据目录: " + home + "/Library/Application Support/com.toskr.native/v1", "数据目录: ~/Library/Application Support/com.toskr.native/v1"},
		{"旧目录 " + home + "/Library/Application Support/com.toskr.app/v1 → " + home + "/公司/x", "旧目录 ~/Library/Application Support/com.toskr.app/v1 → ~/…"},
		{"打开 /Users/lisi/x", "打开 ~/…"},
		{"链接预览失败 https://jira.corp.com：404", "链接预览失败 …：404"},
		{`AI: 请求没走完 Post "https://ai.corp.cn/v1": dial tcp: lookup ai.corp.cn on 10.2.3.4:53: no such host`, `AI: 请求没走完 Post "…": dial tcp: lookup … on …:53: no such host`},
		{"x509: certificate is valid for *.corp.com, not wiki.corp.com", "x509: certificate is valid for *.…, not …"},
		{"提醒事项同步失败: li.si@corp.com 没有权限", "提醒事项同步失败: … 没有权限"},
		{"  分组失联 n12 text 9字", "分组失联 …"},
		{"保存「客户甲", "保存「…」"},
		{"周报 已导出", "… 已导出"},
		{"panic: ui: duplicate key \"sub-客户甲\" @ note.go:12", "panic: ui: duplicate key \"…\" @ note.go:12"},
		{"第一行\n目录 " + home + "/甲", "第一行 目录 ~/…"},
		// 要留下的
		{"发送: 1 条 → com.apple.finder 方案=default", "发送: 1 条 → com.apple.finder 方案=default"},
		{"更新: 已从 v1.1.3 更新到 v1.1.4", "更新: 已从 v1.1.3 更新到 v1.1.4"},
		{"上次异常退出：panic: boom @ crash_test.go:12（堆栈见 toskr-crash.log.prev）", "上次异常退出：panic: boom @ crash_test.go:12（堆栈见 toskr-crash.log.prev）"},
	} {
		if got := Share(x.in, names); got != x.want {
			t.Errorf("%q\n得 %q\n应 %q", x.in, got, x.want)
		}
	}
}

func TestFailedTodayAndLastCrash(t *testing.T) {
	dir := t.TempDir()
	now := time.Now()
	line := func(at time.Time, s string) string { return strconv.FormatInt(at.UnixMilli(), 10) + " " + s + "\n" }
	noon := time.Date(now.Year(), now.Month(), now.Day(), 0, 0, 1, 0, time.Local)
	log := line(noon.Add(-time.Hour), "发送失败: 昨天的") + line(noon, "截图快捷键 X 注册失败: 今天第一次") +
		strings.Repeat(line(noon, "双击触发"), 4000) + line(noon, "收图文 3 图（失败 0）")
	if err := os.WriteFile(filepath.Join(dir, "toskr-diag.log"), []byte(log), 0o600); err != nil {
		t.Fatal(err)
	}
	Init(dir)
	Push("自动备份失败: x")
	if n := FailedToday(now); n != 2 {
		t.Fatalf("今天 %d 次，应为 2（第一次在 64 KB 之前）", n)
	}
	if n := FailedToday(now.AddDate(0, 0, 1)); n != 0 {
		t.Fatalf("明天 %d", n)
	}
	if _, _, ok := LastCrash(); ok {
		t.Fatal("没崩过")
	}
	_ = os.WriteFile(filepath.Join(dir, crashName+".prev"), []byte("panic: boom\n"), 0o600)
	if _, why, ok := LastCrash(); !ok || why != "panic: boom" {
		t.Fatalf("%q %v", why, ok)
	}
}
