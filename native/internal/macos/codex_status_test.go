//go:build darwin

package macos

import (
	"os"
	"os/exec"
	"path/filepath"
	"testing"
	"time"
)

func TestCodexDesktopRunning(t *testing.T) {
	dir := filepath.Join(t.TempDir(), "Kai's test #1")
	if err := os.Mkdir(dir, 0700); err != nil {
		t.Fatal(err)
	}
	now := time.Unix(1500, 0)
	check := func(want bool) {
		t.Helper()
		if got := CodexDesktopRunning(dir, 1000000, now); got != want {
			t.Fatalf("运行状态=%v，预期 %v", got, want)
		}
	}
	check(false)
	if files, _ := os.ReadDir(dir); len(files) != 0 {
		t.Fatal("不应创建客户端数据库")
	}
	sql := func(name, query string) {
		t.Helper()
		if b, err := exec.Command("/usr/bin/sqlite3", "-batch", "-init", "/dev/null", filepath.Join(dir, name), query).CombinedOutput(); err != nil {
			t.Fatalf("%v %s", err, b)
		}
	}
	const state, history = "state_5.sqlite", "thread_history_1.sqlite"
	sql(state, `CREATE TABLE threads(id,originator,source,archived,updated_at_ms);
		INSERT INTO threads VALUES
		(1,'Codex Desktop','vscode',0,1490000),
		(2,'Codex Desktop','vscode',0,1490000),
		(3,'Codex Desktop','subagent',0,1490000),
		(4,'codex-tui','cli',0,1490000),
		(5,'Codex Desktop','vscode',1,1490000),
		(6,'Codex Desktop','vscode',0,1000000),
		(7,'Codex Desktop','vscode',0,1490000);`)
	check(false)
	if _, err := os.Stat(filepath.Join(dir, history)); !os.IsNotExist(err) {
		t.Fatal("不应创建缺失的历史库")
	}
	sql(history, `CREATE TABLE thread_turns(thread_id,rollout_ordinal,status,started_at,completed_at);
		INSERT INTO thread_turns VALUES
		(1,1,'inProgress',980,NULL),
		(2,1,'inProgress',1480,1490),
		(3,1,'inProgress',1480,NULL),
		(4,1,'inProgress',1480,NULL),
		(5,1,'inProgress',1480,NULL),
		(6,1,'inProgress',1001,NULL),
		(7,1,'inProgress',1430,NULL),
		(7,2,'completed',1450,1460);`)
	check(false) // 前次进程、已有结束时间、子任务、CLI、归档、过期和旧轮次均不算。
	sql(history, "INSERT INTO thread_turns VALUES(1,2,'inProgress',1480,NULL),(2,2,'inProgress',1485,NULL)")
	check(true)
	sql(history, "UPDATE thread_turns SET status='completed',completed_at=1498 WHERE thread_id=2")
	check(true) // 同时开发的另一个会话还在运行。
	sql(history, "UPDATE thread_turns SET status='interrupted' WHERE thread_id=1")
	check(false)
	sql(history, "DROP TABLE thread_turns")
	check(false)
}
