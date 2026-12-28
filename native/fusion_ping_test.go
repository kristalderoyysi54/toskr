package main

import (
	"os"
	"strings"
	"testing"
	"time"

	"github.com/toskr/native/internal/macos"
	"github.com/toskr/native/internal/store"
)

type pingTest struct {
	*app
	t    *testing.T
	h    *fakeFuseHost
	now  *time.Time
	sys  *frontSys
	last int // 上次看时气泡的代次
}

// pingApp：融合里 Cursor 两扇（7、8）、Claude 一扇（9，当前），前台是融合外的应用。会话 500 在 8 里，600 在 9 里。
func pingApp(t *testing.T) *pingTest {
	t.Helper()
	a, h, now, _ := sameAppTest(t)
	old := shadeWatched
	shadeWatched = func() bool { return false }
	t.Cleanup(func() { shadeWatched = old })
	d := &pingTest{app: a, t: t, h: h, now: now, sys: &frontSys{front: macos.FrontApp{PID: 99}}}
	a.sys = d.sys
	f := a.fuse
	f.agents.owner = map[int32]int32{500: 42, 501: 42, 600: 43}
	f.agents.sess = map[string]*fuseSess{
		"claude:a": {agent: "claude", pid: 500, window: 8, bound: true},
		"codex:b":  {agent: "codex", pid: 501, window: 7, bound: true},
		"claude:c": {agent: "claude", pid: 600, window: 9, bound: true},
	}
	a.fuseTick()
	d.last = a.hudGen
	return d
}

// hear：事件文件里来了一行，过一拍。
func (d *pingTest) hear(lines ...string) {
	d.t.Helper()
	fh, err := os.OpenFile(agentEventsFile(), os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0o600)
	if err != nil {
		d.t.Fatal(err)
	}
	_, _ = fh.WriteString(strings.Join(lines, "\n") + "\n")
	_ = fh.Close()
	d.fuseTick()
}

func (d *pingTest) wait(by time.Duration) {
	*d.now = d.now.Add(by)
	d.fuseTick()
}

// told：从上次看到现在弹了什么；空 = 没弹新的。
func (d *pingTest) told() string {
	if d.hudGen == d.last {
		return ""
	}
	d.last = d.hudGen
	if d.fuse != nil && d.fuse.bell.gen != d.hudGen {
		return "收起"
	}
	return d.hudKind + " " + d.hudText
}

func (d *pingTest) want(what, want string) {
	d.t.Helper()
	if got := d.told(); got != want {
		d.t.Fatalf("%s：应是「%s」，得到「%s」", what, want, got)
	}
}

// 等确认马上弹，挂着；答了就收。
func TestPingAsk(t *testing.T) {
	d := pingApp(t)
	d.hear("claude run 500 a")
	d.want("在跑不弹", "")
	d.hear("claude ask 500 a")
	d.want("等确认马上弹", "ask Claude 在等你确认")
	if d.hudSub != "Cursor · 第二个项目" || d.hudActLabel != "去看看" {
		t.Fatalf("要写清是哪扇、给「去看看」：%q %q", d.hudSub, d.hudActLabel)
	}
	d.hear("claude ask 500 a") // 同一次等确认报了两遍
	d.wait(10 * time.Minute)
	d.want("一直挂着，不重弹", "")
	d.hear("claude run 500 a")
	d.want("答了就收", "收起")
	d.hear("claude ask 500 a") // 过了 10 分钟，又停下
	d.want("新的一次照弹", "ask Claude 在等你确认")
	d.closeHUD()
	d.last = d.hudGen
	d.wait(time.Minute)
	d.want("用户关掉的不再出来", "")
	d.hear("claude run 500 a", "claude ask 500 a") // 同一拍里答完又停下，两分钟内没去看过
	d.want("两分钟内不重复", "")
}

// 被别的气泡顶掉的等确认，那条收起后再出来；点「去看看」切过去，其余还在等的接着提醒。
func TestPingAskSeveral(t *testing.T) {
	d := pingApp(t)
	d.hear("claude ask 500 a")
	d.want("第一扇", "ask Claude 在等你确认")
	d.showHUD("ok", "别的事")
	d.last = d.hudGen
	d.fuseTick()
	d.want("别的气泡收起后再出来", "ask Claude 在等你确认")
	d.wait(time.Second)
	d.hear("codex ask 501 b")
	d.want("两扇合成一条", "ask 2 个 AI 在等你确认")
	if d.hudSub != "第二个项目、main.go" {
		t.Fatalf("等得久的在前：%q", d.hudSub)
	}
	d.hudActNow()
	if d.fuse.cur.ID != 8 {
		t.Fatalf("去看等得最久的那扇，得到 %d", d.fuse.cur.ID)
	}
	d.sys.front.PID = 42
	d.last = d.hudGen
	d.fuseTick()
	d.want("剩下那扇接着提醒", "ask Codex 在等你确认")
	d.hudOpen() // 点气泡本体也是去看
	if d.fuse.cur.ID != 7 {
		t.Fatalf("点气泡本体应切过去，得到 %d", d.fuse.cur.ID)
	}
	d.last = d.hudGen
	d.wait(time.Second)
	d.want("都看过了", "")
}

// 做完的先等 2.5 秒，中途又跑起来就不弹；看过就收。
func TestPingDone(t *testing.T) {
	d := pingApp(t)
	d.hear("claude run 600 c", "claude done 600 c")
	d.wait(2 * time.Second)
	d.want("还没等够", "")
	d.hear("claude run 600 c")
	d.wait(5 * time.Second)
	d.want("又跑起来就不弹", "")
	d.hear("claude done 600 c")
	d.wait(pingSettle)
	d.want("真停了", "aidone Claude 做完了")
	if d.hudSub != "" {
		t.Fatalf("Claude 自己的窗口，不用再写是哪扇：%q", d.hudSub)
	}
	d.hear("claude fail 500 a")
	d.wait(pingSettle)
	d.want("上一条还在，一条一条来", "")
	d.sys.front.PID = 43
	d.fuseTick()
	d.want("看过就收", "收起")
	d.fuseTick()
	d.want("轮到出错的", "aifail Claude 出错停下了")
}

// 正看着、隐身、进融合之前就停着的都不弹；忙的时候先记着。
func TestPingQuiet(t *testing.T) {
	d := pingApp(t)
	d.sys.front.PID = 43
	d.hear("claude ask 600 c")
	d.want("正看着那扇", "")
	d.sys.front.PID = 99
	d.fuseTick()
	d.want("看见过再走开，也不弹", "")
	d.patchSettings(func(s *store.Settings) { s.Stealth = true })
	d.hear("claude ask 500 a")
	d.want("隐身模式", "")
	d.patchSettings(func(s *store.Settings) { s.Stealth = false })
	d.fuseTick()
	d.want("退出隐身不补弹", "")
	if d.fuse.stateOf(d.fuse.slotOf(8)) != fuseAsk {
		t.Fatal("角标照旧亮")
	}

	shadeWatched = func() bool { return true }
	d.hear("codex ask 501 b")
	d.want("有程序在看屏幕", "")
	shadeWatched = func() bool { return false }
	d.fuseTick()
	d.want("看完还停着就弹", "ask Codex 在等你确认")

	d.fuseExit("测试")
	d.want("退出融合时收掉", "ask Codex 在等你确认")
	if d.hudGen == 0 || d.fuse != nil {
		t.Fatal("应已退出")
	}
}

// 回看事件文件重建出来的状态不弹，之后新停下的照弹。
func TestPingReplay(t *testing.T) {
	a, _, _, now := fuseTestApp(t)
	d := &pingTest{app: a, t: t, now: now, sys: &frontSys{front: macos.FrontApp{PID: 99}}}
	a.sys = d.sys
	_ = os.WriteFile(agentEventsFile(), []byte("claude run 500 s1\nclaude ask 500 s1\n"), 0o600)
	a.fuseEnterTarget()
	fuseTicks(a, fuseSettleTicks)
	d.last = a.hudGen
	a.fuseOwned(map[int32]int32{500: 42}, nil) // 归属晚一两秒才知道
	d.fuseTick()
	if a.fuse.stateOf(a.fuse.cur) != fuseAsk {
		t.Fatal("状态照旧标着")
	}
	d.want("进融合前就停着", "")
	d.hear("claude run 500 s1", "claude ask 500 s1")
	d.want("新的一次", "ask Claude 在等你确认")
}

// 外框不在当前桌面时也读事件、也弹。
func TestPingOtherSpace(t *testing.T) {
	d := pingApp(t)
	d.fuse.frameID = 777 // 叠放里没有它：外框不在当前桌面
	d.hear("claude ask 500 a")
	if d.fuse.park&fuseParkSpace == 0 {
		t.Fatal("应算在别的桌面")
	}
	d.want("在别的桌面干活", "ask Claude 在等你确认")
}

// 屏上有别的气泡时等它收起；到期提醒自己会回来，没弹过的可以先顶掉它。
func TestPingBusyHUD(t *testing.T) {
	d := pingApp(t)
	s := d.fuse.slotOf(8)
	free := func(what string, want, other bool) {
		t.Helper()
		if why := d.pingBusy(d.fuse, []*fuseSlot{s}, other); (why == "") != want {
			t.Fatalf("%s：%q", what, why)
		}
	}
	s.ping.step = pingNew
	free("没有气泡时可以弹", true, false)
	free("等别的气泡收起", false, true)
	d.hudDue = []string{"x"}
	free("没弹过的可以顶掉到期提醒", true, true)
	d.hudHover = true
	free("指针停在到期提醒上时不顶", false, true)
	d.hudHover, s.ping.step = false, pingTold
	free("被到期提醒顶掉过的，等它收起", false, true)
	d.fuse.overview = &fuseOverview{}
	free("总览开着时先不弹", false, false)
	d.fuse.overview, d.h.locked = nil, true
	free("锁着屏时先不弹", false, false)
}

// 实拍：四种样子，浅色 + 深色。
func TestShotPing(t *testing.T) {
	if os.Getenv("TOSKR_SHOT_DIR") == "" {
		t.Skip("只在要看图时跑")
	}
	d := pingApp(t)
	d.hear("claude ask 500 a")
	shotHUD(t, d.app, "ping-ask")
	d.hear("codex ask 501 b")
	shotHUD(t, d.app, "ping-ask2")
	d.hear("claude run 500 a", "codex run 501 b", "claude done 600 c")
	d.wait(pingSettle)
	shotHUD(t, d.app, "ping-done")
	d.closeHUD()
	d.hear("codex fail 501 b")
	d.wait(pingSettle)
	shotHUD(t, d.app, "ping-fail")
}
