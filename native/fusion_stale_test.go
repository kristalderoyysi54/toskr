package main

import (
	"os"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"

	"github.com/toskr/native/internal/macos"
)

// 「运行中」只来自钩子、又很久没有新事件：改标「久无动静」；来了新事件、或桌面端确认还在跑，就回到运行中。
// 「等你确认」可以等很久，不算；只有常驻服务的窗口也不算。
func TestFuseAgentStale(t *testing.T) {
	a, _, h, now := fuseTestApp(t)
	a.sys = &frontSys{front: macos.FrontApp{PID: 43}} // 正看着别的应用
	a.fuseEnterTarget()
	f := a.fuse
	fuseAddWin(a, h, 8, 43, "Ghostty", fuseWinB)
	a.fuseEnterTarget()
	fuseTicks(a, fuseStillTicks+2)
	cursor, ghostty := f.slots[0], f.slots[1]
	say := func(line string) {
		fh, _ := os.OpenFile(agentEventsFile(), os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0o600)
		_, _ = fh.WriteString(line + "\n")
		_ = fh.Close()
		fuseTicks(a, 1)
	}
	say("claude run 500 s1")
	a.fuseOwned(map[int32]int32{500: 42}, nil)
	*now = now.Add(fuseStaleAfter - time.Second)
	fuseTicks(a, 1)
	if st := f.stateOf(cursor); st != fuseRun {
		t.Fatalf("没到时间仍是运行中：%v", fuseStateNames[st])
	}
	*now = now.Add(2 * time.Second)
	fuseTicks(a, 1)
	if st := f.stateOf(cursor); st != fuseStale {
		t.Fatalf("很久没有新事件应标久无动静：%v", fuseStateNames[st])
	}
	tt := ui.NewTester(a.fuseFrameView, 900, 560)
	tt.Frame()
	if _, ok := tt.Find("Cursor · 久无动静"); !ok {
		t.Fatal("左栏提示应写明久无动静")
	}
	cursor.claudeTasks = 1 // 桌面端确认有任务在跑：以它为准
	if st := f.stateOf(cursor); st != fuseRun {
		t.Fatalf("确认在跑时不降级：%v", fuseStateNames[st])
	}
	cursor.claudeTasks = 0
	say("claude run 500 s1") // 又有动静了
	if st := f.stateOf(cursor); st != fuseRun {
		t.Fatalf("来了新事件应回到运行中：%v", fuseStateNames[st])
	}

	say("codex ask 600 c1")
	a.fuseOwned(map[int32]int32{500: 42, 600: 43}, nil)
	ghostty.claudeServices, ghostty.claudeTasks = 0, 0
	*now = now.Add(3 * fuseStaleAfter)
	fuseTicks(a, 1)
	if st := f.stateOf(ghostty); st != fuseAsk {
		t.Fatalf("等你确认等多久都留着：%v", fuseStateNames[st])
	}
	say("codex done 600 c1")
	ghostty.claudeServices, ghostty.claudeTasks = 1, 1
	*now = now.Add(3 * fuseStaleAfter)
	fuseTicks(a, 1)
	if st := f.stateOf(ghostty); st == fuseStale {
		t.Fatal("常驻服务跑多久都不算久无动静")
	}
}
