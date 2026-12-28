package main

import (
	"testing"
	"time"

	"github.com/egoist/mygo/ui"

	"github.com/toskr/native/internal/macos"
)

// Dock 角标只提示后台的新变化。进融合时已有、前台变化、读取失败都不能产生任务标记。
func TestFuseStatusOnRail(t *testing.T) {
	a, _, h, _ := fuseTestApp(t)
	sys := &frontSys{front: macos.FrontApp{PID: 42}}
	a.sys = sys
	a.fuseEnterTarget()
	f := a.fuse
	fuseAddWin(a, h, 8, 43, "Ghostty", fuseWinB)
	a.fuseEnterTarget()
	fuseTicks(a, fuseStillTicks+2)
	sys.front.PID = 43
	cursor, ghostty := f.slots[0], f.slots[1]
	a.fuseDockBadges(map[string]uint64{"Cursor": 7})
	a.fuseDockBadges(nil)
	a.fuseDockBadges(map[string]uint64{"Cursor": 7, "Ghostty": 1})
	if f.stateOf(cursor) != fuseQuiet || f.stateOf(ghostty) != fuseQuiet {
		t.Fatal("原有角标和前台角标变化不产生提醒")
	}
	a.fuseDockBadges(map[string]uint64{})
	if f.stateOf(cursor) != fuseQuiet {
		t.Fatal("角标消失不产生提醒")
	}
	a.fuseDockBadges(map[string]uint64{"Cursor": 9})
	a.fuseDockBadges(nil)
	if f.stateOf(cursor) != fuseNews || f.stateOf(ghostty) != fuseQuiet {
		t.Fatal("后台新角标应保留到查看，前台仍空闲")
	}
	tt := ui.NewTester(a.fuseFrameView, 900, 560)
	tt.Frame()
	if _, ok := tt.Find("Cursor · 有更新"); !ok {
		t.Fatal("轨道图标的名字应带着状态")
	}
	if _, ok := tt.Find("Ghostty · 空闲"); !ok {
		t.Fatal("空闲的应用名字后面是「空闲」")
	}
	a.fuseTick()
	if f.stateOf(cursor) != fuseNews {
		t.Fatal("还没换过去：有更新留着")
	}
	a.fuseSwitch(cursor)
	sys.front.PID = 42
	fuseTicks(a, 3)
	if f.stateOf(cursor) != fuseQuiet {
		t.Fatalf("换到它、它到了前台：有更新消掉，实际 %v", f.stateOf(cursor))
	}
	// Dock 角标：Ghostty 在后面来了新提醒
	a.fuseDockBadges(map[string]uint64{})
	a.fuseDockBadges(map[string]uint64{"Ghostty": 11})
	if f.stateOf(ghostty) != fuseNews {
		t.Fatalf("没在看的应用角标出现：有更新，实际 %v", f.stateOf(ghostty))
	}
	a.fuseSwitch(ghostty)
	fuseTicks(a, 3)
	a.fuseDetachCur()
	fuseTicks(a, 2)
	a.fuseDockBadges(map[string]uint64{})
	if _, ok := f.badges[43]; ok || len(f.slots) != 1 {
		t.Fatalf("分出去的应用不再留状态记录：%v", f.badges)
	}
}

// 状态标记在各种底色上都看得见；「有更新」的点压在分不开的底色上时改用前景色。
func TestFuseStateMarkRender(t *testing.T) {
	a, _, h, _ := fuseTestApp(t)
	h.tintOK = true
	amber := fuseAmbers[0]
	for _, ground := range []ui.Color{ui.RGB(0x19, 0x19, 0x19), ui.RGB(0xf2, 0xef, 0xe7), ui.RGB(0x58, 0x9e, 0xe7), amber, ui.RGB(0x80, 0x80, 0x80)} {
		ink := fuseInkOn(ground)
		if c := contrast(fuseNewsColor(ground, ink), ground); c < 3 {
			t.Errorf("「有更新」的点在底色 %v 上对比度 %.2f < 3", ground, c)
		}
		h.tint = ground
		if a.fuse != nil {
			a.fuseExit("测试")
		}
		a.fuseEnterTarget()
		f := a.fuse
		if c := contrast(fuseDoneColor(ground, ink), ground); c < 3 {
			t.Errorf("「已完成」的勾在底色 %v 上对比度 %.2f < 3", ground, c)
		}
		if c := contrast(fuseFailColor(ground, ink), ground); c < 3 {
			t.Errorf("「出错停下」的三角在底色 %v 上对比度 %.2f < 3", ground, c)
		}
		for _, st := range []fuseState{fuseNews, fuseRun, fuseAsk, fuseDone, fuseFail} {
			f.badges = map[int32]fuseBadge{42: {news: st == fuseNews}}
			if st >= fuseRun {
				f.agents = fuseAgents{sess: map[string]*fuseSess{"claude:s": {pid: 500, state: st}}, owner: map[int32]int32{500: 42}}
				f.agents.bind(f.slots)
			}
			tt := ui.NewTester(a.fuseFrameView, 900, 560)
			settled(tt, false)
			cell, ok := tt.Find("Cursor · " + fuseStateNames[st])
			if !ok {
				t.Fatalf("未显示 %s 状态", fuseStateNames[st])
			}
			top, right := int(cell.Y), int(cell.X+cell.W)
			far := 0 // 按窗口实际布局检查右上角，分组标题不在取样范围内。
			for y := top; y < top+fuseMarkSize; y++ {
				for x := right - fuseMarkSize; x < right; x++ {
					p := pxAt(tt, 900, x, y)
					far = max(far, absInt(int(p.R)-int(ground.R)), absInt(int(p.G)-int(ground.G)), absInt(int(p.B)-int(ground.B)))
				}
			}
			if far < 60 {
				t.Errorf("状态 %s 的标记在底色 %v 上看不清（最大色差 %d）", fuseStateNames[st], ground, far)
			}
		}
	}
}

func TestFuseCodexDesktopStatus(t *testing.T) {
	a, _, h, _ := fuseTestApp(t)
	a.fuseEnterTarget()
	f := a.fuse
	other := f.cur
	fuseAddWin(a, h, 8, 43, "Codex", fuseWinB)
	h.wins[8].win.Bundle = "com.openai.codex"
	a.target.BundleID = "com.openai.codex"
	a.fuseEnterTarget()
	slot := f.cur
	if f.codexSlot.Load() != slot || f.stateOf(slot) != fuseQuiet {
		t.Fatal("唯一的 Codex 初始应为空闲")
	}
	a.fuseCodexStatus(f, slot, true)
	a.fuseSeen()
	if f.stateOf(slot) != fuseRun || f.stateOf(other) != fuseQuiet {
		t.Fatal("只有当前 Codex 窗口应显示运行中")
	}
	a.fuseSwitch(other)
	fuseTicks(a, 5)
	if f.stateOf(slot) != fuseRun {
		t.Fatal("切换应用不应清除运行状态")
	}
	f.agents.apply("codex ask 43 test")
	a.fuseOwned(map[int32]int32{43: 43}, nil)
	if f.stateOf(slot) != fuseAsk {
		t.Fatal("等待确认优先")
	}
	f.agents.apply("codex done 43 test")
	a.fuseCodexStatus(f, slot, false)
	if f.stateOf(slot) != fuseDone {
		t.Fatal("保留钩子的完成提示")
	}
	f.agents.apply("codex end 43 test")
	if f.stateOf(slot) != fuseQuiet {
		t.Fatal("已结束的任务不显示运行")
	}
	a.fuseCodexStatus(f, slot, true)
	fuseAddWin(a, h, 9, 43, "Codex", fuseWinC)
	h.wins[9].win.Bundle = "com.openai.codex"
	a.target.BundleID = "com.openai.codex"
	a.fuseEnterTarget()
	a.fuseCodexStatus(f, slot, true)
	if f.codexSlot.Load() != nil || f.stateOf(slot) != fuseQuiet || f.stateOf(f.cur) != fuseQuiet {
		t.Fatal("不能把桌面状态猜给同进程的多个窗口")
	}
	a.fuseExit("测试")
	a.fuseCodexStatus(f, slot, true)
	if f.codexRun {
		t.Fatal("退出后不接收迟到结果")
	}
}

// Antigravity 自带代理没有钩子：只有一个它的窗口时，会话库读出的「在跑」显示在这个窗口上（12-17 实机：一直显示空闲）。
func TestFuseAntigravityStatus(t *testing.T) {
	a, _, h, _ := fuseTestApp(t)
	a.fuseEnterTarget()
	f := a.fuse
	other := f.cur
	fuseAddWin(a, h, 8, 43, "Antigravity", fuseWinB)
	h.wins[8].win.Bundle = fuseAntigravity
	a.target.BundleID = fuseAntigravity
	a.fuseEnterTarget()
	slot := f.cur
	if f.agSlot.Load() != slot || f.stateOf(slot) != fuseQuiet {
		t.Fatal("唯一的 Antigravity 初始应为空闲")
	}
	a.fuseAgStatus(f, slot, true, "test 15:8")
	if f.stateOf(slot) != fuseRun || f.stateOf(other) != fuseQuiet {
		t.Fatal("只有 Antigravity 窗口应显示运行中")
	}
	a.fuseSwitch(other)
	fuseTicks(a, 5)
	if f.stateOf(slot) != fuseRun {
		t.Fatal("切换应用不应清除运行状态")
	}
	a.fuseAgStatus(f, slot, false, "")
	if f.stateOf(slot) != fuseQuiet {
		t.Fatal("一轮做完回到空闲")
	}
	a.fuseAgStatus(f, slot, true, "test 132:2")
	fuseAddWin(a, h, 9, 43, "Antigravity", fuseWinC)
	h.wins[9].win.Bundle = fuseAntigravity
	a.target.BundleID = fuseAntigravity
	a.fuseEnterTarget()
	a.fuseAgStatus(f, slot, true, "test 132:2")
	if f.agSlot.Load() != nil || f.stateOf(slot) != fuseQuiet || f.stateOf(f.cur) != fuseQuiet {
		t.Fatal("不能把会话库状态猜给同一应用的多个窗口")
	}
	a.fuseExit("测试")
	a.fuseAgStatus(f, slot, true, "test 15:8")
	if f.agRun {
		t.Fatal("退出后不接收迟到结果")
	}
}

func TestFuseClaudeBackgroundStatus(t *testing.T) {
	a, _, _, _ := fuseTestApp(t)
	a.sys = &frontSys{front: macos.FrontApp{PID: 42}}
	a.fuseEnterTarget()
	f := a.fuse
	s := f.cur
	s.App, s.Bundle = "Claude", macos.ClaudeDesktop
	f.sync()
	w := (*f.claudeWindows.Load())[0]
	f.agents.apply("claude done 500 turn")
	a.fuseOwned(map[int32]int32{500: 42}, nil)
	check := func(count int, state fuseState) {
		t.Helper()
		if s.claudeTasks != count || f.stateOf(s) != state {
			t.Fatalf("后台 %d、状态 %v，期望 %d、%v", s.claudeTasks, f.stateOf(s), count, state)
		}
	}
	check(0, fuseDone)
	a.fuseClaudeStatus(f, w, 2, true)
	check(2, fuseRun)
	a.fuseSeen()
	check(2, fuseRun)
	tt := ui.NewTester(a.fuseFrameView, 520, 420)
	tt.Frame()
	if _, ok := tt.Find("Claude · 运行中 · 2 个后台命令"); !ok {
		t.Fatal("轨道没有显示后台命令数", tt.Texts())
	}
	a.fuseClaudeStatus(f, w, 1, true)
	check(1, fuseRun)
	tt.Frame()
	if _, ok := tt.Find("Claude · 运行中 · 1 个后台命令"); !ok {
		t.Fatal("计数未更新", tt.Texts())
	}
	a.fuseClaudeStatus(f, w, 0, true)
	check(0, fuseQuiet)
	f.agents.apply("claude ask 500 turn")
	f.agents.bind(f.slots)
	a.fuseClaudeStatus(f, w, 1, true)
	check(1, fuseAsk)
	f.agents.apply("claude run 500 turn")
	a.fuseClaudeStatus(f, w, 0, true)
	check(0, fuseRun)
	f.agents.apply("claude done 500 turn")
	a.fuseClaudeStatus(f, w, 2, true)
	check(2, fuseRun)
	a.fuseClaudeStatus(f, w, 0, true)
	check(0, fuseDone)
}

// Claude 里的项目在云端跑：没有本机会话进程，也没有钩子事件，只有窗口上看得到（2026-12-22 用户反馈一直显示空闲）。
func TestFuseClaudeProjectRunning(t *testing.T) {
	a, _, _, _ := fuseTestApp(t)
	a.sys = &frontSys{front: macos.FrontApp{PID: 42}}
	a.fuseEnterTarget()
	f := a.fuse
	s := f.cur
	s.App, s.Bundle = "Claude", macos.ClaudeDesktop
	f.sync()
	w := (*f.claudeWindows.Load())[0]
	check := func(want fuseState) {
		t.Helper()
		if got := f.stateOf(s); got != want {
			t.Fatalf("状态 %v，期望 %v", fuseStateNames[got], fuseStateNames[want])
		}
	}
	a.fuseClaudeBusy(f, w, macos.ClaudeWork{Busy: true, Sure: true})
	check(fuseRun)
	tt := ui.NewTester(a.fuseFrameView, 520, 420)
	tt.Frame()
	if _, ok := tt.Find("Claude · 运行中"); !ok { // 不是后台命令，不带条数
		t.Fatal("左栏没有显示运行中", tt.Texts())
	}
	// 一两拍读不到不算结束，连着三拍读不到才收掉
	for range 2 {
		a.fuseClaudeBusy(f, w, macos.ClaudeWork{})
		check(fuseRun)
	}
	a.fuseClaudeBusy(f, w, macos.ClaudeWork{Busy: true, Sure: true})
	for range 2 {
		a.fuseClaudeBusy(f, w, macos.ClaudeWork{})
		check(fuseRun)
	}
	a.fuseClaudeBusy(f, w, macos.ClaudeWork{})
	check(fuseQuiet)
	// 读到了、确实没在跑：当场收掉
	a.fuseClaudeBusy(f, w, macos.ClaudeWork{Busy: true, Sure: true})
	a.fuseClaudeBusy(f, w, macos.ClaudeWork{Sure: true})
	check(fuseQuiet)
	// 本机会话等确认时以等确认为准；会话做完了但项目还在跑，仍是运行中，项目停了才露出已完成
	f.agents.apply("claude ask 500 turn")
	a.fuseOwned(map[int32]int32{500: 42}, nil)
	a.fuseClaudeBusy(f, w, macos.ClaudeWork{Busy: true, Sure: true})
	check(fuseAsk)
	f.agents.apply("claude done 500 turn")
	check(fuseRun)
	a.fuseClaudeBusy(f, w, macos.ClaudeWork{Sure: true})
	check(fuseDone)
	// 窗口已换：迟到的结果不收
	w.id++
	a.fuseClaudeBusy(f, w, macos.ClaudeWork{Busy: true, Sure: true})
	check(fuseDone)
}

// 项目跑完：用户不在看就留一个「已完成」，看过才消；看着它停下的不打勾；停了但不是做完（等处理、读不到）也不打勾。
func TestFuseClaudeProjectDone(t *testing.T) {
	run, stop := macos.ClaudeWork{Busy: true, Sure: true}, macos.ClaudeWork{Busy: true, Sure: true, Stopped: true}
	done, off := macos.ClaudeWork{Sure: true, Done: true}, macos.ClaudeWork{Sure: true}
	away, here := &frontSys{front: macos.FrontApp{PID: 43}}, &frontSys{front: macos.FrontApp{PID: 42}}
	setup := func() (*app, *fusion, fuseClaudeWindow, func(fuseState)) {
		a, _, _, _ := fuseTestApp(t)
		a.sys = away
		a.fuseEnterTarget()
		f := a.fuse
		f.cur.App, f.cur.Bundle = "Claude", macos.ClaudeDesktop
		f.sync()
		return a, f, (*f.claudeWindows.Load())[0], func(want fuseState) {
			t.Helper()
			if got := f.stateOf(f.cur); got != want {
				t.Fatalf("状态 %v，期望 %v", fuseStateNames[got], fuseStateNames[want])
			}
		}
	}

	a, f, w, check := setup()
	a.fuseClaudeBusy(f, w, run)
	a.fuseClaudeBusy(f, w, stop)
	check(fuseRun) // 还没确认，不先闪成空闲
	a.fuseClaudeBusy(f, w, done)
	check(fuseDone)
	a.fuseClaudeBusy(f, w, off)
	check(fuseDone)
	a.fuseSeen() // 没在看：不消
	check(fuseDone)
	tt := ui.NewTester(a.fuseFrameView, 520, 420)
	tt.Frame()
	if _, ok := tt.Find("Claude · 已完成"); !ok {
		t.Fatal("左栏没有显示已完成", tt.Texts())
	}
	a.fuseClaudeBusy(f, w, run) // 又跑起来：先显示在跑
	check(fuseRun)
	a.fuseClaudeBusy(f, w, off)
	a.sys = here
	a.fuseSeen()
	check(fuseQuiet)

	// 看着它停下、随即切走
	a, f, w, check = setup()
	a.sys = here
	a.fuseClaudeBusy(f, w, run)
	a.fuseClaudeBusy(f, w, stop)
	a.sys = away
	a.fuseClaudeBusy(f, w, done)
	check(fuseQuiet)
	a.fuseClaudeBusy(f, w, run) // 下一轮没在看：照常打勾
	a.fuseClaudeBusy(f, w, stop)
	a.fuseClaudeBusy(f, w, done)
	check(fuseDone)

	// 停下来等用户处理；一直读不到
	a, f, w, check = setup()
	a.fuseClaudeBusy(f, w, run)
	a.fuseClaudeBusy(f, w, stop)
	a.fuseClaudeBusy(f, w, off)
	check(fuseQuiet)
	a.fuseClaudeBusy(f, w, run)
	for range 3 {
		a.fuseClaudeBusy(f, w, macos.ClaudeWork{})
	}
	check(fuseQuiet)
}

func TestFuseClaudeServices(t *testing.T) {
	a, _, _, now := fuseTestApp(t)
	a.sys = &frontSys{front: macos.FrontApp{PID: 42}}
	a.fuseEnterTarget()
	f := a.fuse
	s := f.cur
	s.App, s.Bundle = "Claude", macos.ClaudeDesktop
	f.sync()
	w := (*f.claudeWindows.Load())[0]
	service := macos.ClaudeTask{Name: "开发服务器", Started: now.Add(-2 * time.Hour), Service: true}
	job := macos.ClaudeTask{Name: "回归测试", Started: now.Add(-13*time.Minute - 38*time.Second)}
	check := func(want fuseState) {
		t.Helper()
		if got := f.stateOf(s); got != want {
			t.Fatalf("状态 %v，期望 %v", got, want)
		}
	}
	a.fuseClaudeStatus(f, w, 1, true, service)
	check(fuseService)
	a.fuseClaudeStatus(f, w, 1, true, job)
	check(fuseRun)
	a.fuseClaudeStatus(f, w, 2, true, service) // 一条未识别
	check(fuseRun)
	a.fuseClaudeStatus(f, w, 2, true, service, job)
	check(fuseRun)
	tt := ui.NewTester(a.fuseFrameView, 520, 400)
	settled(tt, false)
	r, ok := tt.Find("Claude · 运行中 · 2 个后台命令")
	if !ok {
		t.Fatal("未找到应用图标")
	}
	tt.Move(r.X+r.W/2, r.Y+r.H/2)
	settled(tt, false)
	tt.Advance(time.Second)
	tt.Frame()
	for _, v := range []string{job.Name, "00:13:38", service.Name, "02:00:00"} {
		if _, ok := tt.Find(v); !ok {
			t.Fatalf("悬停缺少 %s %v", v, tt.Texts())
		}
	}
	*now = now.Add(time.Second)
	tt.Advance(time.Second)
	tt.Frame()
	if _, ok := tt.Find("00:13:39"); !ok {
		t.Fatal("时长未更新")
	}
	a.fuseClaudeStatus(f, w, 1, true, service)
	check(fuseService)
	tt.Frame()
	if _, ok := tt.Find(job.Name); ok {
		t.Fatal("结束后任务仍在")
	}
	f.agents.apply("claude run 500 turn")
	a.fuseOwned(map[int32]int32{500: 42}, nil)
	check(fuseRun)
	f.agents.apply("claude ask 500 turn")
	check(fuseAsk)
	f.agents.apply("claude done 500 turn")
	check(fuseDone)
	a.fuseSeen()
	check(fuseService)
	for range 3 {
		a.fuseClaudeStatus(f, w, 0, false)
	}
	check(fuseQuiet)
	if s.claudeServices != 0 || len(s.claudeDetails) != 0 {
		t.Fatal("无法核验后残留明细")
	}
}

func TestFuseClaudeBackgroundOwnership(t *testing.T) {
	a, _, _, _ := fuseTestApp(t)
	a.fuseEnterTarget()
	f := a.fuse
	s := f.cur
	s.App, s.Bundle = "Claude", macos.ClaudeDesktop
	second := &fuseSlot{fuseDock: fuseDock{PID: s.PID, ID: s.ID + 1, Bundle: s.Bundle, App: s.App}}
	f.slots = append(f.slots, second)
	f.sync()
	ws := *f.claudeWindows.Load()
	if len(ws) != 2 {
		t.Fatal("同进程窗口应独立核对")
	}
	a.fuseClaudeStatus(f, ws[0], 2, true)
	if f.stateOf(s) != fuseRun || f.stateOf(second) != fuseQuiet {
		t.Fatal("任务误标到了另一个窗口")
	}
	for range 2 {
		a.fuseClaudeStatus(f, ws[0], 0, false)
	}
	if f.stateOf(s) != fuseRun {
		t.Fatal("短时丢失不该清空")
	}
	a.fuseClaudeStatus(f, ws[0], 1, true)
	for range 3 {
		a.fuseClaudeStatus(f, ws[0], 0, false)
	}
	if f.stateOf(s) != fuseQuiet {
		t.Fatal("失去证据后不应一直转圈")
	}
	replaced := &fuseSlot{fuseDock: s.fuseDock}
	f.slots[0], f.cur = replaced, replaced
	f.sync()
	a.fuseClaudeStatus(f, ws[0], 1, true)
	if s.claudeTasks != 0 || replaced.claudeTasks != 0 {
		t.Fatal("分离重加后不能采纳旧结果")
	}
	a.fuse = nil
	a.fuseClaudeStatus(f, ws[1], 1, true)
	if second.claudeTasks != 0 {
		t.Fatal("退出后不能采纳旧结果")
	}
}
