package main

import (
	"fmt"
	"os"
	"os/signal"
	"path/filepath"
	"runtime"
	"runtime/pprof"
	"syscall"
	"time"

	"github.com/toskr/native/internal/diag"
)

// watchMemProbe：迭代期定位内存用。kill -INFO <pid> → 先回收一次，把 Go 堆画像写到数据目录
// mem-<秒>.pprof（只有调用栈和字节数，没有内容），诊断日志记一行内存概况。正式版不装。
func (a *app) watchMemProbe() {
	if released() {
		return
	}
	ch := make(chan os.Signal, 1)
	signal.Notify(ch, syscall.SIGINFO)
	go func() {
		for range ch {
			runtime.GC()
			name := fmt.Sprintf("mem-%d.pprof", time.Now().Unix())
			if f, err := os.Create(filepath.Join(defaultDir(), name)); err == nil {
				_ = pprof.Lookup("heap").WriteTo(f, 0)
				_ = f.Close()
			}
			a.onMain(func() { diag.Push("内存: %s · 画像 %s", a.memLine(), name) })
		}
	}()
}
