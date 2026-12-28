package main

import (
	"strings"
	"testing"
	"time"

	"github.com/toskr/native/internal/diag"
	"github.com/toskr/native/internal/macos"
)

// countHost 数 Stack 在界面线程上被问了几次。
type countHost struct {
	fuseHost
	asked *int
}

func (h countHost) Stack() []macos.StackWin { *h.asked++; return h.fuseHost.Stack() }

func superviseApp(t *testing.T) (a *app, asked *int, run func()) {
	a, _ = splitTestApp(t)
	asked = new(int)
	a.fuse.host = countHost{a.fuse.host, asked}
	oldAsync, oldMain := fuseAsync, fuseQuietMain
	t.Cleanup(func() { fuseAsync, fuseQuietMain = oldAsync, oldMain })
	var jobs []func()
	fuseAsync = func(fn func()) { jobs = append(jobs, fn) }
	fuseQuietMain = func(fn func()) { fn() }
	return a, asked, func() {
		now := jobs
		jobs = nil
		for _, fn := range now {
			fn()
		}
	}
}

// 监督循环的一拍：界面线程上不问窗口服务器；后台问到的用在同一拍里，只用一次。
func TestFuseSuperviseReadsInBackground(t *testing.T) {
	a, asked, run := superviseApp(t)
	f := a.fuse
	f.stack = nil
	a.fuseSupervise()
	a.fuseSupervise() // 还没查完：不重复排
	if *asked != 0 || f.stack != nil {
		t.Fatalf("界面线程上不应查窗口：问了 %d 次", *asked)
	}
	run()
	if *asked != 1 || len(f.stack) == 0 || f.ahead != nil || f.reading {
		t.Fatalf("应后台问一次并用在这一拍：%d 次 %d 扇", *asked, len(f.stack))
	}
	a.fuseTick()
	if *asked != 2 {
		t.Fatal("没有备好的就自己问")
	}
}

// 查的途中换了窗口：查回来的作废，不拿旧的叠放顺序判断；一直在变也不能一拍都不走。
func TestFuseSuperviseStale(t *testing.T) {
	a, _, run := superviseApp(t)
	f := a.fuse
	f.stack = nil
	a.fuseSupervise()
	f.stage.X++
	run()
	if f.stack != nil {
		t.Fatal("融合已经变了，查回来的不应再用")
	}
	a.fuseSupervise()
	f.stage.X--
	run()
	if f.stack == nil {
		t.Fatal("连着两次都变了，应当场查一次走完这一拍")
	}
}

// 查的途中退出了融合：什么都不做。
func TestFuseSuperviseAfterExit(t *testing.T) {
	a, _, run := superviseApp(t)
	f := a.fuse
	f.stack = nil
	a.fuseSupervise()
	a.fuse = nil
	run()
	if f.stack != nil || f.reading {
		t.Fatal("融合已经关了，不应再走")
	}
}

// 界面线程堵住时写得出日志：以前是在同一个协程里等它跑完，超时那一支从来没走到过（2026-12-25 查出）。
func TestStallWatchReports(t *testing.T) {
	said := func() (out []string) {
		for _, e := range diag.Recent(200) {
			if strings.HasPrefix(e.Msg, "界面线程停顿 ") {
				out = append(out, e.Msg)
			}
		}
		return out
	}
	before := len(said())
	stallUntil.Store(time.Now().Add(3 * stallMin).UnixNano())
	turns := 0
	stallWatch(func(fn func()) { // 界面线程：第二次来的时候正忙
		if turns++; turns == 2 {
			time.Sleep(2 * stallMin)
		}
		fn()
	})
	got := said()
	if len(got) != before+1 || turns < 3 || stallUntil.Load() != 0 {
		t.Fatalf("堵一次应记一行：%d → %d 行，跑了 %d 次：%v", before, len(got), turns, got)
	}
}

func TestMainCalls(t *testing.T) {
	dump := "goroutine 7 [running]:\nmain.other()\n\t/x/a.go:1\n\ngoroutine 1 [syscall, locked to thread]:\nruntime.cgocall(0x1)\n\t/go/a.go:1\n" +
		"github.com/toskr/native/internal/macos.WindowStack()\n\t/x/b.go:2\nmain.(*app).fuseTick(0x14000)\n\t/x/c.go:3\n"
	if got := mainCalls(dump); got != "macos.WindowStack ← main.(*app).fuseTick" {
		t.Fatal(got)
	}
	if got := mainCalls("goroutine 9 [x]:\nmain.a()"); !strings.Contains(got, "没找到") {
		t.Fatal(got)
	}
}
