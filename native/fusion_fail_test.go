package main

import (
	"bytes"
	"os"
	"path/filepath"
	"testing"

	"github.com/toskr/native/internal/macos"
)

// 出错停下（Claude Code 的 StopFailure：接口报错、额度用完）不算做完；看过就消，下一轮开始也消。
func TestAgentFail(t *testing.T) {
	var g fuseAgents
	slot := &fuseSlot{fuseDock: fuseDock{ID: 7, PID: 42}}
	g.owner = map[int32]int32{10: 42, 11: 42}
	at := func(want fuseState, lines ...string) {
		t.Helper()
		for _, l := range lines {
			g.apply(l)
			g.bind([]*fuseSlot{slot})
		}
		if got := g.of(slot); got != want {
			t.Fatalf("%v 之后应是%s，得到%s", lines, fuseStateNames[want], fuseStateNames[got])
		}
	}
	at(fuseFail, "claude run 10 a", "claude fail 10 a")
	at(fuseFail, "claude done 11 b") // 一个窗口里另一个会话做完了：先说出错的
	at(fuseRun, "claude run 11 b")   // 还有在跑的先说在跑
	at(fuseFail, "claude done 11 b")
	if lines := g.seen(slot); len(lines) != 2 || g.of(slot) != fuseQuiet {
		t.Fatalf("看过之后都收掉：%v", lines)
	}
	at(fuseFail, "claude run 10 a", "claude fail 10") // 事件里没带会话号：认同一进程里唯一在跑的
	at(fuseRun, "claude run 10 a")                    // 又跑起来，标记就换掉
	if g.apply("claude seen 10 a") {
		t.Fatal("又跑起来的不该被「看过」收掉")
	}
	if g.apply("claude fail 10 a"); !g.apply("claude seen 10 a") || g.of(slot) != fuseQuiet {
		t.Fatal("回看到「看过」时应收掉")
	}
}

// 看过的「出错停下」和「已完成」一样记进事件文件，重进融合不再标。
func TestFuseFailSeenKept(t *testing.T) {
	a, _, _, _ := fuseTestApp(t)
	enter := func(want fuseState) {
		t.Helper()
		a.sys = &frontSys{front: macos.FrontApp{PID: 43}}
		a.fuseEnterTarget()
		a.fuseOwned(map[int32]int32{500: 42}, nil)
		if st := a.fuse.stateOf(a.fuse.cur); st != want {
			t.Fatalf("%s，期望 %s", fuseStateNames[st], fuseStateNames[want])
		}
	}
	_ = os.WriteFile(agentEventsFile(), []byte("claude run 500 s1\nclaude fail 500 s1\n"), 0o600)
	enter(fuseFail)
	a.sys = &frontSys{front: macos.FrontApp{PID: 42}}
	a.fuseSeen()
	a.fuseExit("测试")
	enter(fuseQuiet)
}

// 点同一应用那一格：先去等确认的，再去出错停下的，再去做完的；叠放格标最要紧的那个。下班时出错停下的也算没完。
func TestFuseFailOrder(t *testing.T) {
	a, h, _, _ := sameAppTest(t)
	f := a.fuse
	fuseAddWin(a, h, 10, 42, "Cursor", fuseWinB)
	a.fuseEnterTarget()
	a.fuseSwitch(f.slotOf(9))
	sess := func(id uint32, st fuseState) *fuseSess {
		return &fuseSess{pid: 421, state: st, bound: true, window: id}
	}
	it := f.railItems()[0]
	f.agents.owner = map[int32]int32{421: 42}
	f.agents.sess = map[string]*fuseSess{"claude:x": sess(7, fuseDone), "claude:y": sess(8, fuseFail)}
	if to := f.railPick(it); to.ID != 8 {
		t.Fatalf("出错停下的在做完的前面：%d", to.ID)
	}
	if st, who := f.fuseUrgent(it.slots); st != fuseFail || who.ID != 8 {
		t.Fatalf("格子上应标出错停下：%s", fuseStateNames[st])
	}
	if left := f.unfinished(); len(left) != 1 || left[0].slot.ID != 8 || offworkAIText(left[0].state) != "出错停下" {
		t.Fatalf("下班时出错停下的也要列出来：%+v", left)
	}
	f.agents.sess["claude:z"] = sess(10, fuseAsk)
	if to := f.railPick(it); to.ID != 10 {
		t.Fatalf("等确认的在最前：%d", to.ID)
	}
	if st, _ := f.fuseUrgent(it.slots); st != fuseAsk {
		t.Fatalf("格子上应标等确认：%s", fuseStateNames[st])
	}
}

// 以前接的把 StopFailure 记成做完：算旧版，要点一次更新；更新之前别的状态照常核对。
func TestAgentFailNeedsUpdate(t *testing.T) {
	home := agentTestHome(t)
	_ = os.MkdirAll(filepath.Join(home, ".claude"), 0o755)
	k := agentKindOf("claude")
	if k.hooked() {
		t.Fatal("没接入时不核对桌面任务")
	}
	if err := k.install(); err != nil || k.state() != agentOn || !k.hooked() {
		t.Fatal(err, k.state())
	}
	b, _ := os.ReadFile(k.file())
	is := func(ev string) []byte { return []byte(`' claude ` + ev + ` \"$PPID\"`) }
	if bytes.Count(b, is("fail")) != 1 {
		t.Fatalf("StopFailure 应记成 fail：%s", b)
	}
	_ = os.WriteFile(k.file(), bytes.ReplaceAll(b, is("fail"), is("done")), 0o600)
	if k.state() != agentStale || !k.hooked() {
		t.Fatal("旧版应算过期，但仍是接入着的", k.state())
	}
	if err := k.install(); err != nil || k.state() != agentOn {
		t.Fatal("点更新后应为已接入", err)
	}
}
