//go:build darwin

package macos

import (
	"io"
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
	// 开着库写：和一轮进行当中一样，写入留在 -wal 里还没合并。返回关库（合并并删掉 -wal）。
	live := func(name, query string) func() {
		t.Helper()
		cmd := exec.Command("/usr/bin/sqlite3", "-batch", "-init", "/dev/null", filepath.Join(dir, name))
		in, _ := cmd.StdinPipe()
		out, _ := cmd.StdoutPipe()
		if err := cmd.Start(); err != nil {
			t.Fatal(err)
		}
		_, _ = io.WriteString(in, query+"\n.print ok\n")
		if b := make([]byte, 3); true {
			if _, err := io.ReadFull(out, b); err != nil || string(b) != "ok\n" {
				t.Fatalf("%v %q", err, b)
			}
		}
		if fi, err := os.Stat(filepath.Join(dir, name+"-wal")); err != nil || fi.Size() == 0 {
			t.Fatal("应有还没合并的写入", err)
		}
		return func() {
			_ = in.Close()
			_ = cmd.Wait()
			_ = os.Remove(filepath.Join(dir, name+"-wal"))
			_ = os.Remove(filepath.Join(dir, name+"-shm"))
		}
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
	end := live("a.db", "INSERT INTO steps VALUES(6,101,3,NULL);")
	check(true) // 后台命令结束，模型要接着回
	end()
	check(false) // 库已经关上：停在半截就结束了，不会再接着跑
	// 12-22 实机：反重力一次打开所有旧会话，每个都冒出一个空的 -wal，停在「工具执行完」的旧会话因此亮了 5 分钟运行中
	sql("a.db", "INSERT INTO steps VALUES(7,132,3,NULL);")
	_ = os.WriteFile(filepath.Join(dir, "a.db-wal"), nil, 0o600)
	check(false)
	// 上次启动时崩在生成当中的会话，这次只是被打开：也不算
	sql("d.db", schema+"INSERT INTO steps VALUES(0,14,3,NULL),(1,15,8,NULL);")
	_ = os.Chtimes(filepath.Join(dir, "d.db"), now.Add(-3*time.Hour), now.Add(-3*time.Hour))
	_ = os.WriteFile(filepath.Join(dir, "d.db-wal"), nil, 0o600)
	check(false)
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
