//go:build darwin

package macos

import (
	"os"
	"os/exec"
	"path/filepath"
	"testing"
	"time"
)

// 判定表取自 2026-12-17 实机采样（类型:状态）。
func TestAntigravityActive(t *testing.T) {
	for _, c := range []struct {
		stepType, status int32
		fresh, want      bool
		why              string
	}{
		{14, 3, true, true, "刚发出消息"},
		{17, 3, true, true, "系统步骤之后"},
		{15, 8, true, true, "正在生成"},
		{132, 3, true, true, "工具执行完，模型在想下一步"},
		{132, 2, true, true, "命令在跑"},
		{132, 2, false, true, "前台命令跑得久、不写库"},
		{101, 3, true, true, "后台命令结束，模型要接着回"},
		{15, 3, true, false, "这一轮做完"},
		{15, 6, true, false, "中途停止"},
		{132, 7, true, false, "出错"},
		{132, 3, false, false, "很久没写入：崩溃留下的半截"},
		{15, 8, false, true, "生成中不限时"},
	} {
		if got := antigravityActive(c.stepType, c.status, c.fresh); got != c.want {
			t.Errorf("%s（%d:%d fresh=%v）= %v，预期 %v", c.why, c.stepType, c.status, c.fresh, got, c.want)
		}
	}
}

func TestAntigravityRunning(t *testing.T) {
	dir := filepath.Join(t.TempDir(), "Kai's test #1")
	if err := os.Mkdir(dir, 0o700); err != nil {
		t.Fatal(err)
	}
	now := time.Now()
	started := now.Add(-time.Hour).UnixMilli()
	check := func(want bool) {
		t.Helper()
		got, why, ok := AntigravityRunning(dir, started, now)
		if !ok || got != want {
			t.Fatalf("运行状态=%v（%s，可读=%v），预期 %v", got, why, ok, want)
		}
	}
	check(false)
	sql := func(name, query string) {
		t.Helper()
		if b, err := exec.Command("/usr/bin/sqlite3", "-batch", "-init", "/dev/null", filepath.Join(dir, name), query).CombinedOutput(); err != nil {
			t.Fatalf("%v %s", err, b)
		}
		// 系统的命令行退出时留着 -wal / -shm（已合并）；Antigravity 一轮结束约 30 秒后会删掉，按删掉后的样子测
		_ = os.Remove(filepath.Join(dir, name+"-wal"))
		_ = os.Remove(filepath.Join(dir, name+"-shm"))
	}
	// 和真实会话库一样是 WAL 模式：没有 -wal / -shm 时只读模式要到查询时才报打不开（12-17 实机：一直卡在运行中）
	const schema = "PRAGMA journal_mode=WAL; CREATE TABLE steps(idx integer PRIMARY KEY, step_type integer, status integer, step_payload blob);"
	sql("a.db", schema+"INSERT INTO steps VALUES(0,14,3,NULL),(1,15,3,NULL);")
	sql("b.db", schema)
	check(false) // 做完了；还没有步骤的会话也不算
	sql("b.db", "INSERT INTO steps VALUES(0,14,3,NULL),(1,15,8,NULL);")
	check(true)
	sql("b.db", "UPDATE steps SET status=6 WHERE idx=1;")
	check(false) // 中途停止
	sql("a.db", "INSERT INTO steps VALUES(2,14,3,NULL),(3,15,3,NULL),(4,132,2,NULL),(5,15,3,NULL);")
	check(false) // 前面的后台命令还挂着 2，最后一步做完：不算
	sql("a.db", "INSERT INTO steps VALUES(6,101,3,NULL);")
	check(true) // 后台命令结束，模型要接着回
	old := now.Add(-2 * time.Hour)
	_ = os.Chtimes(filepath.Join(dir, "a.db"), old, old)
	check(false) // 应用这次启动之前写的不看
	_ = os.WriteFile(filepath.Join(dir, "c.db"), []byte("not sqlite"), 0o600)
	if _, _, ok := AntigravityRunning(dir, started, now); ok {
		t.Fatal("刚写过却读不了：这次不作数")
	}
	_ = os.Chtimes(filepath.Join(dir, "c.db"), now.Add(-10*time.Minute), now.Add(-10*time.Minute))
	check(false) // 很久没写过还读不了：当没在跑
}
