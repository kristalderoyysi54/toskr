//go:build darwin

package macos

import (
	"bytes"
	"net/url"
	"sync"
	"unsafe"

	"github.com/ebitengine/purego"
)

// 用系统 SQLite 只读查询别的应用的本地库（Codex、Antigravity），避免在融合期间不断启动命令行进程。
var sqliteLib struct {
	sync.Once
	open        func(string, *uintptr, int32, uintptr) int32
	close       func(uintptr) int32
	prepare     func(uintptr, string, int32, *uintptr, uintptr) int32
	step        func(uintptr) int32
	finalize    func(uintptr) int32
	columnInt   func(uintptr, int32) int32
	columnBlob  func(uintptr, int32) unsafe.Pointer
	columnBytes func(uintptr, int32) int32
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
		purego.RegisterLibFunc(&sqliteLib.columnBlob, lib, "sqlite3_column_blob")
		purego.RegisterLibFunc(&sqliteLib.columnBytes, lib, "sqlite3_column_bytes")
	})
	return sqliteLib.open != nil
}

// sqliteRows：只读打开一个库（mode 是 URI 参数，如 mode=ro），逐行交给 row，它返回 false 就停。打不开或查不了时返回 false。
func sqliteRows(path, mode, sql string, row func(stmt uintptr) bool) bool {
	if !loadSQLite() {
		return false
	}
	const readOnlyURI, hasRow, done = 0x01 | 0x40, 100, 101
	uri := url.URL{Scheme: "file", Path: path, RawQuery: mode}
	var db, stmt uintptr
	code := sqliteLib.open(uri.String(), &db, readOnlyURI, 0)
	if db != 0 {
		defer sqliteLib.close(db)
	}
	if code != 0 || sqliteLib.prepare(db, sql, -1, &stmt, 0) != 0 {
		return false
	}
	defer sqliteLib.finalize(stmt)
	for {
		switch sqliteLib.step(stmt) {
		case hasRow:
			if !row(stmt) {
				return true
			}
		case done:
			return true
		default:
			return false
		}
	}
}

// sqliteBlob：这一行某一列的字节（文本列也这样取）。SQLite 的内存到下一次 step 就失效，所以拷一份。
func sqliteBlob(stmt uintptr, col int32) []byte {
	p := sqliteLib.columnBlob(stmt, col)
	n := sqliteLib.columnBytes(stmt, col)
	if p == nil || n <= 0 {
		return nil
	}
	return bytes.Clone(unsafe.Slice((*byte)(p), n))
}
