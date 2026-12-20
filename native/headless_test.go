package main

import (
	"runtime"
	"sync"
	"testing"
)

// 无头测试没有窗口，后台协程「回主线程」的更新在这里排队，由测试协程在 waitFor 里执行——
// 同正式运行时的 Window.Update 一样，不和正在画的帧、正在读状态的用例并发。测试协程自己调的照旧当场执行。
var headlessQ struct {
	sync.Mutex
	fns []func()
}

func init() {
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
