package main

import (
	"image"
	"os"
	"path/filepath"
	"runtime"
	"sync"
	"testing"
	"time"

	"github.com/toskr/native/internal/macos"
	"github.com/toskr/native/internal/store"
)

// 无头测试没有窗口，后台协程「回主线程」的更新在这里排队，由测试协程在 waitFor 里执行——
// 同正式运行时的 Window.Update 一样，不和正在画的帧、正在读状态的用例并发。测试协程自己调的照旧当场执行。
var headlessQ struct {
	sync.Mutex
	fns []func()
}

func init() {
	// 融合存在本机的几份文件（恢复清单、组合、隐藏账本、静音记录）：没有自己换目录的用例指到不存在的地方，不读也不写真实数据
	fuseRestorePath = func() string { return filepath.Join(os.TempDir(), "toskr-test-no-such-dir", fuseRestoreFile) }
	fuseAudio = &fakeAudio{uid: "扬声器", can: true}         // 任何用例都不碰这台机器的声音
	focusBadges = func() map[string]string { return nil } // 也不读这台机器的 Dock
	hotkeyOn, hotkeyOff = func(string, func()) error { return nil }, func(string) {}
	hotkeyTaken = func(string) bool { return false }
	// 选打码工具时不真去识别
	lineOCR = func(*image.RGBA) ([]macos.OCRLine, error) { return nil, nil }
	detailAutosave = time.Hour                           // 默认 2 秒：用例早结束了，才在后面的用例里写那个已经删掉的库
	fusePhotoWait = time.Minute                          // 机器忙时假取图也会超过 250ms，那张图就被丢掉
	store.FileSync = func(*os.File) error { return nil } // 每次真刷盘约 6ms，多进程同时跑还要在磁盘上排队
	headlessMain = func(fn func()) {
		if onTestGoroutine() {
			fn()
			return
		}
		headlessQ.Lock()
		headlessQ.fns = append(headlessQ.fns, fn)
		headlessQ.Unlock()
	}
}

// onTestGoroutine：当前协程最外层是不是 testing 起的用例函数。
func onTestGoroutine() bool {
	pcs := make([]uintptr, 512)
	frames := runtime.CallersFrames(pcs[:runtime.Callers(0, pcs)])
	for {
		f, more := frames.Next()
		if f.Function == "testing.tRunner" {
			return true
		}
		if !more {
			return false
		}
	}
}

func drainHeadless() {
	headlessQ.Lock()
	fns := headlessQ.fns
	headlessQ.fns = nil
	headlessQ.Unlock()
	for _, fn := range fns {
		fn()
	}
}

// skipInShort：把每种宽度、每个页面都画一遍的慢用例，日常（-short）跳过，全量照跑。
func skipInShort(t *testing.T) {
	if testing.Short() {
		t.Skip("慢用例，-short 下跳过")
	}
}
