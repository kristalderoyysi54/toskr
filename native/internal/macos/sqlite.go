//go:build darwin

package macos

import (
	"sync"

	"github.com/ebitengine/purego"
)

// 用系统 SQLite 只读查询别的应用的本地库（Codex、Antigravity），避免在融合期间不断启动命令行进程。
var sqliteLib struct {
	sync.Once
	open      func(string, *uintptr, int32, uintptr) int32
	close     func(uintptr) int32
	prepare   func(uintptr, string, int32, *uintptr, uintptr) int32
	step      func(uintptr) int32
	finalize  func(uintptr) int32
	columnInt func(uintptr, int32) int32
}

func loadSQLite() bool {
	sqliteLib.Do(func() {
		lib, err := purego.Dlopen("/usr/lib/libsqlite3.dylib", purego.RTLD_NOW)
		if err != nil {
			return
		}
		purego.RegisterLibFunc(&sqliteLib.open, lib, "sqlite3_open_v2")
		purego.RegisterLibFunc(&sqliteLib.close, lib, "sqlite3_close")
		purego.RegisterLibFunc(&sqliteLib.prepare, lib, "sqlite3_prepare_v2")
		purego.RegisterLibFunc(&sqliteLib.step, lib, "sqlite3_step")
		purego.RegisterLibFunc(&sqliteLib.finalize, lib, "sqlite3_finalize")
		purego.RegisterLibFunc(&sqliteLib.columnInt, lib, "sqlite3_column_int")
	})
	return sqliteLib.open != nil
}
