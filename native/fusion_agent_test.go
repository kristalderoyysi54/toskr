package main

import (
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/egoist/mygo/ui"
	"github.com/toskr/native/internal/macos"
)

// 读事件文件：只取完整的行，半行留到下次；文件被清空后从头读；不存在不报错。
func TestAgentRead(t *testing.T) {
	path := filepath.Join(t.TempDir(), agentEventsName)
	if lines, next := agentRead(path, 0); lines != nil || next != 0 {
		t.Fatalf("文件不存在：%v %d", lines, next)
	}
	add := func(s string) {
		fh, _ := os.OpenFile(path, os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0o600)
		_, _ = fh.WriteString(s)
		_ = fh.Close()
	}
	add("claude run 10 a\nclaude ask 10 a\ncodex do")
	lines, off := agentRead(path, 0)
	if !slices.Equal(lines, []string{"claude run 10 a", "claude ask 10 a"}) {
		t.Fatalf("应只取完整的两行：%q", lines)
	}
	if lines, next := agentRead(path, off); lines != nil || next != off {
		t.Fatalf("半行还没写完：%q %d", lines, next)
	}
	add("ne 11 b\n")
	if lines, off = agentRead(path, off); !slices.Equal(lines, []string{"codex done 11 b"}) {
		t.Fatalf("半行补全后：%q", lines)
	}
	_ = os.WriteFile(path, []byte("claude end 10 a\n"), 0o600) // 被清空后重写，比上次读到的位置短
	if lines, _ = agentRead(path, off); !slices.Equal(lines, []string{"claude end 10 a"}) {
		t.Fatalf("文件变短后应从头读：%q", lines)
	}
	_ = os.WriteFile(path, []byte(strings.Repeat("x", agentChunk+10)), 0o600) // 不是我们的格式：跳过去，不卡住
	if lines, next := agentRead(path, 0); lines != nil || next != agentChunk {
		t.Fatalf("没有换行的一大块应跳过：%d 行 %d", len(lines), next)
	}
}

// 一行事件怎么记；一个应用里几个会话取哪个状态。
func TestAgentApplyAndRank(t *testing.T) {
	var g fuseAgents
	for _, bad := range []string{"", "claude", "other run 10 a", "claude fly 10 a", "claude run x a", "claude run 1 a", "claude run 10 a b", "claude end 10 zz"} {
		if g.apply(bad) || len(g.sess) != 0 {
			t.Fatalf("不合格式的行不应记：%q", bad)
		}
	}
	if !g.apply("claude run 10 a") || g.apply("claude run 10 a") {
		t.Fatal("新会话算变化，重复的不算")
	}
	g.apply("claude done 11 b")
	g.apply("codex ask 12 a") // 会话号和 claude 的相同：来源不同，是另一个会话
	g.apply("codex run 13")   // 没有会话号：按进程记
	if len(g.sess) != 4 {
		t.Fatalf("应有 4 个会话：%v", g.sess)
	}
	g.owner = map[int32]int32{10: 42, 11: 42, 12: 43}
	slots := []*fuseSlot{{fuseDock: fuseDock{ID: 7, PID: 42}}, {fuseDock: fuseDock{ID: 8, PID: 43}}, {fuseDock: fuseDock{ID: 9, PID: 44}}}
	g.bind(slots)
	if g.of(slots[0]) != fuseRun || g.of(slots[1]) != fuseAsk || g.of(slots[2]) != fuseQuiet {
		t.Fatalf("42 在跑压过做完、43 等确认、44 没有会话：%v %v %v", g.of(slots[0]), g.of(slots[1]), g.of(slots[2]))
	}
	g.apply("claude ask 11 b")
	g.bind(slots)
	if g.of(slots[0]) != fuseAsk {
		t.Fatal("有等确认的压过在跑的")
	}
	g.apply("claude run 11 b")
	g.apply("claude done 10 a")
	g.apply("claude done 11 b")
	if g.of(slots[0]) != fuseDone {
		t.Fatal("都做完了")
	}
	if len(g.seen(slots[0])) != 2 || g.of(slots[0]) != fuseQuiet || len(g.seen(slots[0])) != 0 {
		t.Fatal("看过之后已完成消掉")
	}
	if len(g.seen(slots[1])) != 0 || g.of(slots[1]) != fuseAsk {
		t.Fatal("等确认不因为看了一眼就消")
	}
	if !g.apply("codex end 12 a") || g.of(slots[1]) != fuseQuiet {
		t.Fatal("会话结束后不再留")
	}
}

func TestAgentMissingSessionID(t *testing.T) {
	for _, tc := range []struct {
		name, first, next string
		want              fuseState
		count             int
	}{
		{"无号结束", "codex run 10 a", "codex end 10", fuseQuiet, 0},
		{"无号中断", "claude run 10 a", "claude idle 10", fuseQuiet, 1},
		{"无号完成", "codex ask 10 a", "codex done 10", fuseDone, 1},
		{"无号等确认", "claude run 10 a", "claude ask 10", fuseAsk, 1},
		{"开始缺号", "codex run 10", "codex done 10 a", fuseDone, 1},
		{"开始缺号后中断", "claude run 10", "claude idle 10 a", fuseQuiet, 1},
		{"开始缺号后结束", "codex run 10", "codex end 10 a", fuseQuiet, 0},
		{"已完成后无号结束", "codex done 10 a", "codex end 10", fuseQuiet, 0},
		{"独立会话", "codex run 10 a", "codex done 10 b", fuseRun, 2},
		{"不同来源", "codex run 10 a", "claude end 10", fuseRun, 1},
		{"不同进程", "codex run 10 a", "codex end 11", fuseRun, 1},
		{"数字会话号", "codex run 11 10", "codex end 10", fuseRun, 1},
	} {
		t.Run(tc.name, func(t *testing.T) {
			g := fuseAgents{owner: map[int32]int32{10: 42, 11: 42}}
			slot := &fuseSlot{fuseDock: fuseDock{ID: 7, PID: 42}}
			for _, line := range []string{tc.first, tc.next} {
				g.apply(line)
				g.bind([]*fuseSlot{slot})
			}
			if got := g.of(slot); got != tc.want || len(g.sess) != tc.count {
				t.Fatalf("状态 %s，会话数 %d", fuseStateNames[got], len(g.sess))
			}
		})
	}
}

func TestAgentMultipleSessionsSamePID(t *testing.T) {
	var g fuseAgents
	g.apply("codex run 10 a")
	g.apply("codex ask 10 b")
	for _, line := range []string{"codex idle 10", "codex done 10", "codex end 10"} {
		if g.apply(line) || g.sess["codex:a"].state != fuseRun || g.sess["codex:b"].state != fuseAsk {
			t.Fatalf("歧义事件 %q 不能改动其他会话", line)
		}
	}
	g.apply("codex done 10 b")
	if !g.apply("codex end 10") || len(g.sess) != 1 || g.sess["codex:b"].state != fuseDone {
		t.Fatal("只有一个活跃会话时应结束它，保留其他完成标记")
	}
}

// 会话进程归到哪个停靠应用；进程不在了的报出来。
func TestFuseOwners(t *testing.T) {
	oTrees, oAlive := fuseTrees, fuseAlive
	t.Cleanup(func() { fuseTrees, fuseAlive = oTrees, oAlive })
	trees := map[int32][]int32{42: {42, 100, 101}, 43: {43, 200}}
	fuseTrees = func() func(int32) []int32 { return func(pid int32) []int32 { return trees[pid] } }
	fuseAlive = func(pid int32) bool { return pid != 999 }
	owner, dead := fuseOwners([]int32{101, 200, 300, 999}, []int32{42, 43}, nil)
	if owner[101] != 42 || owner[200] != 43 || len(owner) != 2 || !slices.Equal(dead, []int32{999}) {
		t.Fatalf("归属 %v 不在的 %v", owner, dead)
	}
}

// Alma 终端的会话挂在 herdr-core 下，不在 Alma 的进程树里：应用树里找不到的再按代管关系归属；都找到了不去查。
func TestFuseOwnersHosted(t *testing.T) {
	oTrees, oAlive := fuseTrees, fuseAlive
	t.Cleanup(func() { fuseTrees, fuseAlive = oTrees, oAlive })
	trees := map[int32][]int32{42: {42, 100}, 900: {900, 901, 300}}
	fuseTrees = func() func(int32) []int32 { return func(pid int32) []int32 { return trees[pid] } }
	fuseAlive = func(int32) bool { return true }
	asked := 0
	hosted := func() map[int32]int32 { asked++; return map[int32]int32{900: 42} }
	if owner, _ := fuseOwners([]int32{100}, []int32{42}, hosted); owner[100] != 42 || asked != 0 {
		t.Fatalf("都在应用树里不该查代管：归属 %v，查了 %d 次", owner, asked)
	}
	owner, _ := fuseOwners([]int32{100, 300, 400}, []int32{42}, hosted)
	if owner[100] != 42 || owner[300] != 42 || len(owner) != 2 || asked != 1 {
		t.Fatalf("herdr 下的会话应归到 Alma：归属 %v，查了 %d 次", owner, asked)
	}
}

// 接到融合里：任务状态优先于 Dock 新提醒；已完成看过就消；等确认留着；会话进程没了就不再算；轨道上画出来。
func TestFuseAgentStatusOnRail(t *testing.T) {
	a, _, h, _ := fuseTestApp(t)
	sys := &frontSys{front: macos.FrontApp{PID: 42}}
	a.sys = sys
	a.fuseEnterTarget()
	f := a.fuse
	fuseAddWin(a, h, 8, 43, "Ghostty", fuseWinB)
	a.fuseEnterTarget()
	fuseTicks(a, fuseStillTicks+2)
	cursor, ghostty := f.slots[0], f.slots[1]
	sys.front.PID = 43 // 正看着 Ghostty
	say := func(lines ...string) {
		fh, _ := os.OpenFile(agentEventsFile(), os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0o600)
		_, _ = fh.WriteString(strings.Join(lines, "\n") + "\n")
		_ = fh.Close()
		fuseTicks(a, 1)
	}
	say("claude run 500 s1")
	if f.stateOf(cursor) != fuseQuiet {
		t.Fatal("还不知道这个会话在哪个应用里：不显示")
	}
	if got := f.sessPids.Load(); got == nil || !slices.Equal(*got, []int32{500}) {
		t.Fatalf("会话进程应交给后台去核：%v", got)
	}
	a.fuseOwned(map[int32]int32{500: 42}, nil)
	if f.stateOf(cursor) != fuseRun || f.stateOf(ghostty) != fuseQuiet {
		t.Fatalf("Cursor 运行中：%v %v", f.stateOf(cursor), f.stateOf(ghostty))
	}
	a.fuseDockBadges(map[string]uint64{})
	a.fuseDockBadges(map[string]uint64{"Cursor": 1})
	say("claude ask 500 s1")
	if f.stateOf(cursor) != fuseAsk {
		t.Fatalf("等你确认优先于 Dock 新提醒：%v", f.stateOf(cursor))
	}
	tt := ui.NewTester(a.fuseFrameView, 900, 560)
	tt.Frame()
	if _, ok := tt.Find("Cursor · 等你确认"); !ok {
		t.Fatal("轨道图标的提示应带状态")
	}
	say("claude run 500 s1", "claude done 500 s1", "codex run 600 c1")
	a.fuseOwned(map[int32]int32{500: 42, 600: 43}, nil)
	if f.stateOf(cursor) != fuseDone || f.stateOf(ghostty) != fuseRun {
		t.Fatalf("Cursor 已完成（没在看）、Ghostty 运行中：%v %v", f.stateOf(cursor), f.stateOf(ghostty))
	}
	say("codex done 600 c1") // 正看着 Ghostty：做完就算看过
	if f.stateOf(ghostty) != fuseQuiet {
		t.Fatalf("看着的应用做完不留已完成：%v", f.stateOf(ghostty))
	}
	a.fuseSwitch(cursor)
	sys.front.PID = 42
	fuseTicks(a, 3)
	if st := f.stateOf(cursor); st != fuseQuiet {
		t.Fatal("换过去看了：已完成消掉")
	}
	say("claude ask 500 s1")
	fuseTicks(a, 3)
	if f.stateOf(cursor) != fuseAsk {
		t.Fatal("等确认时正看着它也留着")
	}
	a.fuseOwned(map[int32]int32{600: 43}, []int32{500}) // 会话进程没了（终端关了）
	if f.stateOf(cursor) != fuseQuiet || len(f.agents.sess) != 1 {
		t.Fatalf("进程不在的会话应丢掉：%v", f.agents.sess)
	}
}

func TestFuseAgentSameAppWindows(t *testing.T) {
	a, _, h, _ := fuseTestApp(t)
	sys := &frontSys{front: macos.FrontApp{PID: 42}}
	a.sys = sys
	a.fuseEnterTarget()
	f := a.fuse
	first := f.cur
	owner := map[int32]int32{500: 42}
	event := func(line string) {
		t.Helper()
		if !f.agents.apply(line) {
			t.Fatalf("事件没有生效 %q", line)
		}
		a.fuseOwned(owner, nil)
	}
	event("codex run 500")
	fuseAddWin(a, h, 8, 42, "Cursor", fuseWinB)
	a.fuseEnterTarget()
	fuseTicks(a, fuseStillTicks+2)
	second := f.cur
	if first == second || f.stateOf(first) != fuseRun || f.stateOf(second) != fuseQuiet {
		t.Fatal("同进程新窗口不应复制或接管已有任务")
	}
	event("codex ask 500 a")
	if f.stateOf(first) != fuseAsk || f.stateOf(second) != fuseQuiet {
		t.Fatal("补齐会话号时应继续在原窗口等确认")
	}
	event("codex done 500")
	a.fuseSeen()
	if f.stateOf(first) != fuseDone || f.stateOf(second) != fuseQuiet {
		t.Fatal("浏览同进程的另一个窗口不能清掉原窗口的完成标记")
	}
	a.fuseSwitch(first)
	a.fuseSeen()
	if f.stateOf(first) != fuseQuiet {
		t.Fatal("切回原窗口应清除完成标记")
	}
	event("codex run 500 a")
	if f.stateOf(first) != fuseQuiet || f.stateOf(second) != fuseQuiet {
		t.Fatal("新任务开始时有两个候选窗口，不推测归属")
	}
	a.fuseDetachCur()
	a.fuseOwned(owner, nil)
	if f.cur != second || f.stateOf(second) != fuseQuiet {
		t.Fatal("分离窗口不应转移归属不明的任务")
	}
	event("codex idle 500")
	event("codex run 500 a")
	if f.stateOf(second) != fuseRun {
		t.Fatal("下一轮任务重新定位到唯一窗口")
	}
	event("codex end 500")
	if f.stateOf(second) != fuseQuiet {
		t.Fatal("会话结束后立即空闲")
	}
}

// 窗口关了（应用重启），会话还在跑（Alma 的 herdr 终端）：任务跟到重新接回的窗口上（12-17 实机：Alma 重启后一直显示空闲）。
func TestFuseAgentFollowsReopenedWindow(t *testing.T) {
	a, _, h, _ := fuseTestApp(t)
	a.sys = &frontSys{front: macos.FrontApp{PID: 42}}
	a.fuseEnterTarget()
	f := a.fuse
	fuseAddWin(a, h, 8, 43, "Alma", fuseWinB)
	a.fuseEnterTarget()
	fuseTicks(a, fuseStillTicks+2)
	if !f.agents.apply("claude run 500 s1") {
		t.Fatal("事件没有生效")
	}
	a.fuseOwned(map[int32]int32{500: 43}, nil)
	old := f.slots[slices.IndexFunc(f.slots, func(s *fuseSlot) bool { return s.ID == 8 })]
	if f.stateOf(old) != fuseRun {
		t.Fatalf("Alma 运行中：%v", f.stateOf(old))
	}
	delete(h.wins, 8)
	h.order = slices.DeleteFunc(h.order, func(id uint32) bool { return id == 8 })
	a.fuseMissing(old)
	if f.has(8) {
		t.Fatal("窗口关了应移出")
	}
	a.fuseOwned(map[int32]int32{}, nil) // Alma 还没回来：会话暂时归不到
	fuseAddWin(a, h, 9, 44, "Alma", fuseWinB)
	a.fuseEnterTarget()
	fuseTicks(a, fuseStillTicks+2)
	f.agents.apply("claude run 500 s1")
	a.fuseOwned(map[int32]int32{500: 44}, nil)
	reopened := f.slots[slices.IndexFunc(f.slots, func(s *fuseSlot) bool { return s.ID == 9 })]
	if f.stateOf(reopened) != fuseRun {
		t.Fatalf("重开的 Alma 窗口应接着显示运行中：%v", f.stateOf(reopened))
	}
}

// 看过的「已完成」记进事件文件：重进融合、重启应用后回看到同一条完成事件，不再当成没看过（2026-12-22 用户实机，下午做完的会话每次进来都打勾）。
func TestFuseAgentSeenKept(t *testing.T) {
	for _, sid := range []string{" s1", ""} { // 带会话号、不带会话号（按进程记）
		a, _, _, _ := fuseTestApp(t)
		away, here := &frontSys{front: macos.FrontApp{PID: 43}}, &frontSys{front: macos.FrontApp{PID: 42}}
		say := func(ev string) {
			fh, _ := os.OpenFile(agentEventsFile(), os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0o600)
			_, _ = fh.WriteString("claude " + ev + " 500" + sid + "\n")
			_ = fh.Close()
		}
		enter := func(want fuseState) {
			t.Helper()
			a.sys = away
			a.fuseEnterTarget()
			a.fuseOwned(map[int32]int32{500: 42}, nil)
			if st := a.fuse.stateOf(a.fuse.cur); st != want {
				t.Fatalf("会话号 %q：%s，期望 %s", sid, fuseStateNames[st], fuseStateNames[want])
			}
		}
		say("run")
		say("done")
		enter(fuseDone)
		a.fuseExit("测试")
		enter(fuseDone) // 还没看过：再进来仍然打勾
		a.sys = here
		a.fuseSeen()
		a.fuseExit("测试")
		enter(fuseQuiet)
		say("run") // 同一个会话又做完一轮：照常打勾
		say("done")
		fuseTicks(a, 1)
		a.fuseOwned(map[int32]int32{500: 42}, nil)
		if st := a.fuse.stateOf(a.fuse.cur); st != fuseDone {
			t.Fatalf("会话号 %q：新做完的一轮应打勾，%s", sid, fuseStateNames[st])
		}
	}
}

// 「看过」只收掉已完成：记下它的时候会话可能已经又跑起来了。
func TestAgentSeenOnlyDone(t *testing.T) {
	g := &fuseAgents{}
	g.apply("claude done 10 a")
	g.apply("claude run 10 a")
	if g.apply("claude seen 10 a") || g.sess["claude:a"].state != fuseRun {
		t.Fatal("又跑起来的不该被收掉")
	}
	g.apply("claude done 10 a")
	if g.apply("claude seen 11 a") || g.apply("claude seen 10 b") || g.sess["claude:a"].state != fuseDone || len(g.sess) != 1 {
		t.Fatal("进程或会话对不上的不理")
	}
	if !g.apply("claude seen 10 a") || g.sess["claude:a"].state != fuseQuiet {
		t.Fatal("已完成应收掉")
	}
}

// 进融合时回看文件末尾：之前已经在跑的会话也认得出；文件开头那半行不当事件。
func TestFuseAgentCatchUp(t *testing.T) {
	a, _, _, _ := fuseTestApp(t)
	old := strings.Repeat("claude run 700 old\n", agentTail/19+50)
	_ = os.WriteFile(agentEventsFile(), []byte(old+"claude ask 800 live\n"), 0o600)
	a.fuseEnterTarget()
	f := a.fuse
	if s := f.agents.sess["claude:live"]; s == nil || s.state != fuseAsk || s.pid != 800 {
		t.Fatalf("进融合前就在等确认的会话应认得出：%v", f.agents.sess)
	}
	if len(f.agents.sess) != 2 {
		t.Fatalf("应只有两个会话：%v", f.agents.sess)
	}
	agentTrimEvents()
	if fi, _ := os.Stat(agentEventsFile()); fi.Size() == 0 {
		t.Fatal("没超过上限不清空")
	}
	_ = os.WriteFile(agentEventsFile(), make([]byte, agentKeep+1), 0o600)
	agentTrimEvents()
	if fi, _ := os.Stat(agentEventsFile()); fi.Size() != 0 {
		t.Fatal("超过上限应清空")
	}
}

// 四种标记在三种底色、浅深色下的样子（目检用）。
func TestFuseAgentShots(t *testing.T) {
	dir := os.Getenv("TOSKR_SHOT_DIR")
	if dir == "" {
		t.Skip("set TOSKR_SHOT_DIR")
	}
	for _, dark := range []bool{false, true} {
		a, _, h, _ := fuseTestApp(t)
		a.fuseEnterTarget()
		fuseAddWin(a, h, 8, 43, "Ghostty", fuseWinB)
		a.fuseEnterTarget()
		fuseAddWin(a, h, 9, 44, "Linear", fuseWinC)
		a.fuseEnterTarget()
		fuseAddWin(a, h, 10, 45, "Notes", fuseWinC)
		a.fuseEnterTarget()
		f := a.fuse
		f.agents.sess = map[string]*fuseSess{"claude:a": {pid: 500, state: fuseRun}, "claude:b": {pid: 501, state: fuseAsk}, "codex:c": {pid: 502, state: fuseDone}}
		f.agents.owner = map[int32]int32{500: 42, 501: 43, 502: 44}
		f.agents.bind(f.slots)
		f.badges = map[int32]fuseBadge{45: {news: true}}
		for name, tint := range map[string]ui.Color{"appdark": ui.RGB(0x19, 0x19, 0x19), "applight": ui.RGB(0xf2, 0xef, 0xe7), "appblue": ui.RGB(0x58, 0x9e, 0xe7)} {
			f.cur.tint, f.cur.tinted = tint, true
			tt := ui.NewTester(a.fuseFrameView, 900, 560)
			settled(tt, dark)
			save(t, filepath.Join(dir, "fuse-agent-"+name+"-"+map[bool]string{false: "light", true: "dark"}[dark]+".png"), tt.Image())
		}
	}
}
