package main

import (
	"runtime"
	"strings"
	"sync/atomic"
	"time"

	"github.com/egoist/mygo"

	"github.com/toskr/native/internal/diag"
)

// 动画播着时界面线程被堵住多久、堵在哪个调用上，写一行诊断日志。逐帧计时（fuseFrameMeter）只知道掉了帧，
// 不知道是谁占着；无头测试也量不到等系统和别的应用的时间。只在动画开始后的一小段里看，平时不运行。
const (
	stallEvery = 10 * time.Millisecond
	stallMin   = 40 * time.Millisecond
)

var stallUntil atomic.Int64 // 看到什么时候（UnixNano）；0 = 没在看

// watchStalls：从现在起看 d 这么久。已经在看就只延长。
func (a *app) watchStalls(d time.Duration) {
	if a.panel == nil {
		return // 无头测试：没有界面线程
	}
	if stallUntil.Swap(time.Now().Add(d).UnixNano()) != 0 {
		return
	}
	go stallWatch(mygo.RunOnMain)
}

// stallWatch：隔一会儿让界面线程跑一个空函数，过了 stallMin 还没跑到就记下它停在哪。
// run 要等函数跑完才返回（mygo.RunOnMain 就是），所以放在另一个协程里等，不然永远等不到「超时」。
func stallWatch(run func(func())) {
	for {
		until := stallUntil.Load()
		if time.Now().UnixNano() >= until {
			if stallUntil.CompareAndSwap(until, 0) {
				return
			}
			continue // 刚被延长
		}
		done, at := make(chan struct{}), time.Now()
		go func() {
			run(func() {})
			close(done)
		}()
		select {
		case <-done:
		case <-time.After(stallMin):
			buf := make([]byte, 1<<20)
			where := mainCalls(string(buf[:runtime.Stack(buf, true)]))
			<-done
			diag.Push("界面线程停顿 %dms：%s", time.Since(at).Milliseconds(), where)
		}
		time.Sleep(stallEvery)
	}
}

// mainCalls：全部协程的堆栈里，主协程正停在哪——从里到外最多 6 个函数名，不含参数。
func mainCalls(dump string) string {
	for _, g := range strings.Split(dump, "\n\n") {
		if !strings.HasPrefix(g, "goroutine 1 ") {
			continue
		}
		var out []string
		for _, l := range strings.Split(g, "\n")[1:] {
			if l == "" || strings.HasPrefix(l, "\t") || strings.HasPrefix(l, "runtime.") || strings.HasPrefix(l, "created by") {
				continue
			}
			if i := strings.LastIndex(l, "("); i > 0 {
				l = l[:i]
			}
			if out = append(out, l[strings.LastIndex(l, "/")+1:]); len(out) == 6 {
				break
			}
		}
		return strings.Join(out, " ← ")
	}
	return "没找到主协程"
}
