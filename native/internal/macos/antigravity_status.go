//go:build darwin

package macos

import (
	"fmt"
	"net/url"
	"os"
	"path/filepath"
	"strings"
	"time"
)

// Antigravity 自带的代理没有钩子。它把每个会话存成 conversations/<会话>.db（SQLite），表 steps 一步一行。
// 这里只读最后一步的类型和状态两个整数，不取内容。2026-12-17 实测（28 个已结束会话 + 运行中、后台命令、中途停止）：
//   - 类型：14 用户消息、15 模型回复、17 系统步骤、101 后台命令结束、132 工具执行
//   - 状态：8 正在生成、2 命令在跑、3 完成、6 被停止、7 出错
//   - 一轮做完 = 最后一步是「模型回复 · 完成」；已结束的会话最后一步全是它，被停止的以「模型回复 · 被停止」结尾
const (
	agStepAsk   = 14
	agStepReply = 15
	agStepWake  = 101
	agRunning   = 2
	agDone      = 3
	agCanceled  = 6
	agError     = 7
	agGenerate  = 8
	// 两步之间（工具刚执行完、模型在想下一步）不写库，实测最长 13 秒。超过这么久还没写入就不再当在跑（崩溃留下的半截）。
	agGap = 5 * time.Minute
)

// antigravityActive：会话最后一步是这样时，这一轮还没做完。fresh = 库还开着，而且最近 agGap 内写过（agWritten）。
func antigravityActive(stepType, status int32, fresh bool) bool {
	switch {
	case status == agGenerate || status == agRunning:
		return true // 长时间的前台命令期间不写库：不限时
	case status == agCanceled || status == agError:
		return false
	case status == agDone && stepType == agStepReply:
		return false
	}
	return fresh // 两步之间，或没见过的状态：只在最近写过时算
}

// AntigravityRunning：Antigravity 本次启动（startedMs）后写过的会话里，有没有一轮还没做完。
// why 是判为在跑的那个会话（文件名前 8 位 + 最后一步）。ok=false：有会话这次读不了、又没找到在跑的，调用方保留上次结果。
func AntigravityRunning(dir string, startedMs int64, now time.Time) (running bool, why string, ok bool) {
	if startedMs <= 0 || !loadSQLite() {
		return false, "", false
	}
	entries, err := os.ReadDir(dir)
	if err != nil {
		return false, "", os.IsNotExist(err)
	}
	ok = true
	for _, e := range entries {
		if !strings.HasSuffix(e.Name(), ".db") {
			continue
		}
		path := filepath.Join(dir, e.Name())
		at, wal := modTime(path), agWritten(path)
		if wal.After(at) { // 一轮当中只有 WAL 在变
			at = wal
		}
		if at.UnixMilli() < startedMs {
			continue
		}
		stepType, status, read := agLastStep(path)
		if !read {
			// 正被改写的读不了：这次不作数。很久没写过还读不了（格式变了）就当没在跑，免得一直卡在上次的结果上
			ok = ok && now.Sub(at) > agGap
			continue
		}
		if antigravityActive(stepType, status, now.Sub(wal) <= agGap) {
			return true, fmt.Sprintf("%.8s %d:%d", e.Name(), stepType, status), true
		}
	}
	return false, "", ok
}

// agWritten：会话库最近一次写入、还没合并的时刻；没有就是零值。一轮当中写入都留在 -wal 里，做完约 30 秒后合并并删掉。
// 空的 -wal 只说明库被打开过：反重力会一次打开所有旧会话，每个都冒出一个空文件（2026-12-22 实机 33 个），时间不能当成写入。
func agWritten(path string) time.Time {
	if fi, err := os.Stat(path + "-wal"); err == nil && fi.Size() > 0 {
		return fi.ModTime()
	}
	return time.Time{}
}

func modTime(path string) time.Time {
	if fi, err := os.Stat(path); err == nil {
		return fi.ModTime()
	}
	return time.Time{}
}

// agLastStep：会话库最后一步的类型和状态。有 WAL 时按只读读（读得到还没合并的写入）；
// 没有 WAL 时只读模式建不了共享内存文件——打开照样成功，到查询才报打不开（14）。这时库已合并完整，按不可变文件读。
func agLastStep(path string) (stepType, status int32, ok bool) {
	if stepType, status, ok = agQuery(path, "mode=ro"); !ok {
		if _, err := os.Stat(path + "-wal"); os.IsNotExist(err) {
			return agQuery(path, "mode=ro&immutable=1")
		}
	}
	return stepType, status, ok
}

func agQuery(path, query string) (stepType, status int32, ok bool) {
	const readOnlyURI, row, done = 0x01 | 0x40, 100, 101
	var db uintptr
	uri := url.URL{Scheme: "file", Path: path, RawQuery: query}
	code := sqliteLib.open(uri.String(), &db, readOnlyURI, 0)
	if db != 0 {
		defer sqliteLib.close(db)
	}
	if code != 0 {
		return 0, 0, false
	}
	var stmt uintptr
	if sqliteLib.prepare(db, "SELECT step_type, status FROM steps ORDER BY idx DESC LIMIT 1", -1, &stmt, 0) != 0 {
		return 0, 0, false
	}
	defer sqliteLib.finalize(stmt)
	switch sqliteLib.step(stmt) {
	case row:
		return sqliteLib.columnInt(stmt, 0), sqliteLib.columnInt(stmt, 1), true
	case done: // 还没有步骤：没在跑
		return agStepReply, agDone, true
	}
	return 0, 0, false
}
