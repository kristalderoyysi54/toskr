package diag

import (
	"os"
	"os/exec"
	"path/filepath"
	"runtime/debug"
	"strings"
	"testing"
)

func crashHere() { panic("boom") }

// 真崩一次：子进程 panic 后堆栈落到 toskr-crash.log；下次启动在诊断日志记一行摘要，堆栈改名留档，新文件清空。
func TestCaptureCrash(t *testing.T) {
	if dir := os.Getenv("TOSKR_DIAG_CRASH_DIR"); dir != "" {
		Init(dir)
		CaptureCrash()
		crashHere()
	}
	dir := t.TempDir()
	cmd := exec.Command(os.Args[0], "-test.run=^TestCaptureCrash$")
	cmd.Env = append(os.Environ(), "TOSKR_DIAG_CRASH_DIR="+dir)
	if err := cmd.Run(); err == nil {
		t.Fatal("子进程应当崩溃退出")
	}
	p := filepath.Join(dir, crashName)
	if raw, _ := os.ReadFile(p); !strings.Contains(string(raw), "panic: boom") {
		t.Fatalf("堆栈没落盘：%q", raw)
	}
	Init(dir)
	CaptureCrash()
	t.Cleanup(func() { _ = debug.SetCrashOutput(nil, debug.CrashOptions{}) })
	got := Recent(1)
	if len(got) != 1 || !strings.HasPrefix(got[0].Msg, "上次异常退出：panic: boom") || !strings.Contains(got[0].Msg, " @ crash_test.go:") {
		t.Fatalf("诊断日志摘要不对：%+v", got)
	}
	if raw, _ := os.ReadFile(p + ".prev"); !strings.Contains(string(raw), "panic: boom") {
		t.Fatal("旧堆栈应改名留档")
	}
	if raw, err := os.ReadFile(p); err != nil || len(raw) != 0 {
		t.Fatalf("新的崩溃文件应为空：%q %v", raw, err)
	}
	CaptureCrash() // 没崩过：不重复记
	if n := len(Recent(10)); n != 1 {
		t.Fatalf("正常退出后不该再记摘要，共 %d 条", n)
	}
}

// 摘要位置按函数的模块路径认：仓库检出在任意目录（临时 worktree）、或 -trimpath 构建，都取第一处本项目帧，跳过运行时帧。
func TestCrashSummaryFindsOurFrame(t *testing.T) {
	for _, file := range []string{"/private/tmp/wt/native/internal/diag/crash_test.go", "github.com/toskr/native/internal/diag/crash_test.go"} {
		dump := "panic: boom [recovered, repanicked]\n\ngoroutine 1 [running]:\n" +
			"panic({0x1, 0x2})\n\t/opt/homebrew/go/src/runtime/panic.go:787 +0x124\n" +
			"github.com/toskr/native/internal/diag.crashHere(...)\n\t" + file + ":12 +0x30\n" +
			"github.com/toskr/native/internal/diag.TestCaptureCrash(0x1)\n\t" + file + ":19 +0x40\n"
		if got, want := crashSummary(dump), "panic: boom [recovered, repanicked] @ crash_test.go:12"; got != want {
			t.Errorf("%s: %q, want %q", file, got, want)
		}
	}
}
