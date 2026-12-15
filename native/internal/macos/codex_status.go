//go:build darwin

package macos

import (
	"fmt"
	"net/url"
	"path/filepath"
	"strings"
	"sync"
	"time"

	"github.com/ebitengine/purego"
)

// 用系统 SQLite 只读查询，避免在融合期间不断启动命令行进程。
var codexDB struct {
	sync.Once
	open     func(string, *uintptr, int32, uintptr) int32
	close    func(uintptr) int32
	prepare  func(uintptr, string, int32, *uintptr, uintptr) int32
	step     func(uintptr) int32
	finalize func(uintptr) int32
}

// CodexDesktopRunning 只返回是否有正在运行的桌面任务，不取会话标题、提示词、路径或正文。
// 两个库都是客户端内部格式。版本不符、文件不存在或被锁时交给原有钩子。
func CodexDesktopRunning(dir string, startedMs int64, now time.Time) bool {
	if startedMs <= 0 {
		return false
	}
	codexDB.Do(func() {
		lib, err := purego.Dlopen("/usr/lib/libsqlite3.dylib", purego.RTLD_NOW)
		if err != nil {
			return
		}
		purego.RegisterLibFunc(&codexDB.open, lib, "sqlite3_open_v2")
		purego.RegisterLibFunc(&codexDB.close, lib, "sqlite3_close")
		purego.RegisterLibFunc(&codexDB.prepare, lib, "sqlite3_prepare_v2")
		purego.RegisterLibFunc(&codexDB.step, lib, "sqlite3_step")
		purego.RegisterLibFunc(&codexDB.finalize, lib, "sqlite3_finalize")
	})
	if codexDB.open == nil {
		return false
	}
	const readOnlyURI, row, done = 0x01 | 0x40, 100, 101
	var db uintptr
	code := codexDB.open(filepath.Join(dir, "state_5.sqlite"), &db, readOnlyURI, 0)
	if db != 0 {
		defer codexDB.close(db)
	}
	if code != 0 {
		return false
	}
	step := func(sql string, want int32) bool {
		var stmt uintptr
		if codexDB.prepare(db, sql, -1, &stmt, 0) != 0 {
			return false
		}
		defer codexDB.finalize(stmt)
		return codexDB.step(stmt) == want
	}
	history := url.URL{Scheme: "file", Path: filepath.Join(dir, "thread_history_1.sqlite"), RawQuery: "mode=ro"}
	if !step("ATTACH DATABASE '"+strings.ReplaceAll(history.String(), "'", "''")+"' AS history", done) {
		return false
	}

	// 仅认当前客户端启动后、各桌面对话的最后一轮。更新时间只用来淘汰异常中断后残留的状态。
	const query = `SELECT 1 FROM main.threads t
		WHERE t.updated_at_ms >= %d AND NOT t.archived
		AND t.originator='Codex Desktop' AND t.source='vscode'
		AND (SELECT h.status='inProgress' AND h.completed_at IS NULL AND h.started_at >= %d
		     FROM history.thread_turns h WHERE h.thread_id=t.id
		     ORDER BY h.rollout_ordinal DESC LIMIT 1)
		LIMIT 1`
	return step(fmt.Sprintf(query, now.Add(-5*time.Minute).UnixMilli(), startedMs/1000), row)
}
