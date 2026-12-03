package main

import (
	"testing"

	"github.com/toskr/native/internal/store"
)

// openTestStore：同 store.OpenDir，另外注册测试结束时的同步落盘。
// 存储延时落盘（PersistDelay，time.AfterFunc）：测试结束时计时器可能正好在写，和删临时目录撞上（directory not empty）。
// 清理后进先出：在 t.TempDir() 之后打开的库，这条先于删目录执行，写完并停掉计时器。
func openTestStore(t *testing.T, dir string, key []byte) (*store.Store, error) {
	t.Helper()
	st, err := store.OpenDir(dir, key)
	if err == nil {
		t.Cleanup(func() { _ = st.Flush() })
	}
	return st, err
}
