package main

import (
	"context"
	"errors"
	"slices"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/egoist/mygo"
	"github.com/egoist/mygo/ui"

	"github.com/toskr/native/internal/ai"
	"github.com/toskr/native/internal/core"
	"github.com/toskr/native/internal/macos"
	"github.com/toskr/native/internal/store"
)

// 句子：最近的三件各一句（新的在前），再加一句说全部；明天的不单独成句。
func TestProgressLines(t *testing.T) {
	now := day(2026, 12, 22, 18, 10)
	at := func(h int) time.Time { return day(2026, 12, 22, h, 0) }
	f := dayFacts{at: now, next: day(2026, 12, 23, 0, 0), things: []dayThing{
		{part: dailyDone, text: "发版说明", at: at(9)},
		{part: dailyDone, text: "退款接口加上幂等", at: at(17)},
		{part: dailyDone, text: "对账表", at: at(11)},
		{part: dailyDoing, text: "支付回调超时", at: at(18)},
		{part: dailyNext, text: "上灰度"},
	}}
	check := func(what string, want ...string) {
		t.Helper()
		if _, got := progressLines(f); !slices.Equal(got, want) {
			t.Errorf("%s：\n%s\n应为\n%s", what, strings.Join(got, "\n"), strings.Join(want, "\n"))
		}
	}
	check("一天的", "支付回调超时，正在处理。", "退款接口加上幂等，已经做完了。", "对账表，已经做完了。", "今天做完 3 件，1 件在处理，明天上灰度。")
	withEN(t, func() {
		check("英文", "支付回调超时 is in progress.", "退款接口加上幂等 is done.", "对账表 is done.", "3 items done today, 1 in progress, next: 上灰度.")
	})
	f.things = f.things[:2]
	check("都做完了、没有安排", "退款接口加上幂等，已经做完了。", "发版说明，已经做完了。", "今天做完 2 件。")
	f.things = f.things[:1]
	check("只有一件，不用再说总数", "发版说明，已经做完了。")
	f.things = []dayThing{{part: dailyNext, text: "上灰度"}}
	check("只有明天的，不拿来当进度")
}

// 窗口摆在目标窗口中间偏上；顶边不随高度变，放不下才往上挪，不出工作区。
func TestProgressRect(t *testing.T) {
	wa := mygo.Rectangle{X: 0, Y: 30, Width: 1440, Height: 870}
	over := mygo.Rectangle{X: 300, Y: 100, Width: 800, Height: 700}
	r := progressRect(over, wa, 120)
	if cx := r.X + r.Width/2; cx != 700 || r.Y+progressPad != 100+294-100 {
		t.Fatalf("%+v", r)
	}
	if tall := progressRect(over, wa, 260); tall.Y != r.Y || tall.Height != 260+2*progressPad {
		t.Fatalf("变高时顶边不动 %+v", tall)
	}
	for _, x := range []mygo.Rectangle{{X: -200, Y: 700, Width: 400, Height: 400}, {X: 1300, Y: -300, Width: 400, Height: 200}} {
		r := progressRect(x, wa, 240)
		if r.X+progressPad < wa.X || r.X+r.Width-progressPad > wa.X+wa.Width || r.Y+progressPad < wa.Y || r.Y+r.Height-progressPad > wa.Y+wa.Height {
			t.Errorf("出了工作区 %+v", r)
		}
	}
}

// chatSys：前台是聊天窗口，记下写进剪贴板的和按过的键。
type chatSys struct {
	keySys
	fmu sync.Mutex
	app macos.FrontApp
}

func (s *chatSys) Frontmost() (macos.FrontApp, bool) {
	s.fmu.Lock()
	defer s.fmu.Unlock()
	return s.app, true
}
func (s *chatSys) SelfPID() int32      { return 1 }
func (s *chatSys) Activate(int32) bool { return true }
func (s *chatSys) front(f macos.FrontApp) {
	s.fmu.Lock()
	s.app = f
	s.fmu.Unlock()
}

type progressRig struct {
	a    *app
	sys  *chatSys
	keys *fakeHotkeys
	tt   *ui.Tester
	now  time.Time
	idle float64 // 上一次按键距今几秒
	down bool
	at   mygo.Point
}

var progressChat = macos.FrontApp{PID: 77, BundleID: "com.example.chat", Name: "聊天"}

func progressApp(t *testing.T) *progressRig {
	t.Helper()
	r := &progressRig{sys: &chatSys{app: progressChat}, keys: useFakeHotkeys(t), now: day(2026, 12, 22, 18, 10), idle: 60, at: mygo.Point{X: -5000, Y: -5000}}
	r.a, _ = testApp(t)
	r.a.sys = r.sys
	r.a.clock = func() time.Time { return r.now }
	talks, now, cur, down, idle, frame := dayTalks, fuseNow, fuseCursor, fuseMouseDown, keyIdle, windowFrameOf
	t.Cleanup(func() {
		dayTalks, fuseNow, fuseCursor, fuseMouseDown, keyIdle, windowFrameOf = talks, now, cur, down, idle, frame
	})
	fuseNow = func() time.Time { return r.now }
	fuseCursor = func() mygo.Point { return r.at }
	fuseMouseDown = func() bool { return r.down }
	keyIdle = func() float64 { return r.idle }
	dayTalks = func(time.Time, time.Time) []macos.AgentTalk {
		open := dailyTalk("c", "支付回调超时", 70*time.Minute, r.now.Add(-4*time.Minute), "已定位到连接池")
		open.Open = true
		return []macos.AgentTalk{dailyTalk("a", "退款接口加上幂等", 2*time.Hour, r.now.Add(-time.Hour), "加好了，**212 项**测试通过。"), open}
	}
	r.a.store.AddTask(store.Task{Text: "退款接口上灰度", DueAt: day(2026, 12, 23, 10, 0)})
	r.tt = ui.NewTester(r.a.progressView, progressW+2*progressPad, 300)
	return r
}

func (r *progressRig) open(t *testing.T) {
	t.Helper()
	r.a.progressKey()
	settled(r.tt, false)
	waitFor(t, func() bool { return !r.a.progress.reading })
	settled(r.tt, false)
}

func (r *progressRig) filled(t *testing.T) {
	t.Helper()
	deliverSettled(t, r.a)
}

// 只粘贴，绝不回车：发送方案允许自动回车、「粘贴后回车」也开着，按键记录里仍然只有 ⌘V；不记成一次发送。
func TestProgressNeverPressesReturn(t *testing.T) {
	r := progressApp(t)
	a := r.a
	a.patchSettings(func(s *store.Settings) {
		s.PasteThenEnter = true
		groups, profiles, def := s.ProfileConfig()
		for i := range profiles {
			profiles[i].EnterPolicy = "allow"
		}
		s.PromptGroups, s.TargetProfiles, s.DefaultProfileID = groups, profiles, def
	})
	r.open(t)
	if got := r.keys.held(); got != "1 2 3 Escape" {
		t.Fatalf("开着时占着的键 %q", got)
	}
	r.keys.on["2"]()
	if r.a.progress.on || r.keys.held() != "" {
		t.Fatalf("选了就收起、放开按键 %q", r.keys.held())
	}
	r.filled(t)
	time.Sleep(50 * time.Millisecond)
	if got := r.sys.sent(); len(got) == 0 || got[0] != "退款接口加上幂等，已经做完了。" {
		t.Fatalf("粘贴的 %q", got)
	}
	if got := r.sys.posted(); !slices.Equal(got, []uint16{macos.KeyV}) || slices.Contains(got, core.KeyReturn) {
		t.Fatalf("只该按一次 ⌘V，按了 %v", got)
	}
	if a.hudText != "已粘贴，回车由你按" || a.hudKind != "ok" {
		t.Fatalf("%s %q", a.hudKind, a.hudText)
	}
	if n := len(a.store.Deliveries()); n != 0 {
		t.Fatalf("不是一次发送，不进发送记录：%d", n)
	}
}

// 打开先读今天的记录，读完摆出来几句；点一句也能填；再按快捷键、Esc、点 ✕ 收起。
func TestProgressOpen(t *testing.T) {
	r := progressApp(t)
	hold := make(chan struct{})
	said := dayTalks
	dayTalks = func(from, to time.Time) []macos.AgentTalk { <-hold; return said(from, to) }
	r.a.progressKey()
	settled(r.tt, false)
	if !r.tt.HasText("正在看今天做了什么…") || r.keys.held() != "Escape" {
		t.Fatal(r.tt.Texts(), r.keys.held())
	}
	close(hold)
	waitFor(t, func() bool { return !r.a.progress.reading })
	settled(r.tt, false)
	for _, s := range []string{"回一句进度", "支付回调超时，正在处理。", "退款接口加上幂等，已经做完了。", "今天做完 1 件，1 件在处理，明天退款接口上灰度。", "点一句或按数字键，粘贴到「聊天」，回车由你按"} {
		if !r.tt.HasText(s) {
			t.Fatalf("缺 %q：%v", s, r.tt.Texts())
		}
	}
	if slices.ContainsFunc(r.tt.Texts(), func(s string) bool { return strings.Contains(s, "AI") }) {
		t.Fatal("没配 AI 就不出「换个说法」", r.tt.Texts())
	}

	if r.a.progressKey(); r.a.progress.on || r.keys.held() != "" {
		t.Fatal("再按一次收起")
	}
	settled(r.tt, false)
	if r.tt.HasText("回一句进度") {
		t.Fatal("收起后不该还画着", r.tt.Texts())
	}
	dayTalks = func(time.Time, time.Time) []macos.AgentTalk { return nil }
	r.a.progressKey() // 十分钟内读过：直接摆出来，新读到的不当场换掉
	if len(r.a.progress.lines) != 3 || r.a.progress.reading {
		t.Fatal("读过的应直接用", r.a.progress.lines)
	}
	waitFor(t, func() bool { return len(r.a.dayFacts.things) == 1 })
	if len(r.a.progress.lines) != 3 {
		t.Fatal("人正看着，不换句子")
	}
	r.keys.on["Escape"]()
	if r.a.progress.on {
		t.Fatal("Esc 收起")
	}

	r.now = r.now.Add(11 * time.Minute)
	r.open(t)
	if !r.tt.HasText("今天还没有对话和任务，没有可以说的") || r.keys.held() != "Escape" {
		t.Fatal(r.tt.Texts(), r.keys.held())
	}
	mustClick(t, r.tt, "关闭")
	if r.a.progress.on {
		t.Fatal("点 ✕ 收起")
	}

	dayTalks = said
	r.now = r.now.Add(11 * time.Minute)
	r.open(t)
	mustClick(t, r.tt, "支付回调超时，正在处理。")
	r.filled(t)
	if got := r.sys.sent(); len(got) == 0 || got[0] != "支付回调超时，正在处理。" {
		t.Fatalf("点一句也能填 %q", got)
	}
}

// 不挡着人：换了应用、按了别的键、点了别处、半分钟没理它都收起；光标停在上面、AI 正在写时不因为没理它而收。
func TestProgressAutoClose(t *testing.T) {
	r := progressApp(t)
	step := func(d time.Duration) { r.now, r.idle = r.now.Add(d), r.idle+d.Seconds(); r.a.progressTick() }
	reopen := func() {
		t.Helper()
		r.down, r.idle, r.at = false, .05, mygo.Point{X: -5000, Y: -5000} // 刚按过快捷键
		r.sys.front(progressChat)
		if !r.a.progress.on {
			r.open(t)
		}
		r.a.progress.rect = mygo.Rectangle{X: 100, Y: 100, Width: 370, Height: 240}
		for range 10 {
			step(100 * time.Millisecond)
		}
		if !r.a.progress.on {
			t.Fatal("什么都没做，不该收")
		}
	}
	gone := func(what string) {
		t.Helper()
		if r.a.progress.on || r.keys.held() != "" {
			t.Fatalf("%s应收起并放开按键", what)
		}
	}
	reopen()
	r.sys.front(macos.FrontApp{PID: 88, BundleID: "com.apple.Safari"})
	step(100 * time.Millisecond)
	gone("换了应用")

	reopen()
	r.idle = 0
	step(100 * time.Millisecond)
	gone("按了别的键")

	reopen()
	r.down, r.at = true, mygo.Point{X: 200, Y: 200}
	step(100 * time.Millisecond)
	if !r.a.progress.on {
		t.Fatal("点在小窗上不收")
	}
	r.at = mygo.Point{X: 600, Y: 200}
	step(100 * time.Millisecond)
	gone("点了别处")

	reopen()
	r.at = mygo.Point{X: 200, Y: 200}
	step(40 * time.Second)
	if !r.a.progress.on {
		t.Fatal("光标停在上面，在看")
	}
	r.at = mygo.Point{X: -5000}
	step(100 * time.Millisecond)
	gone("半分钟没理它")
}

// 不该填的地方：前台是 Toskr 自己又没有别的应用、排除名单里的应用、另一次发送还没完、目标已经重启。
func TestProgressRefuses(t *testing.T) {
	r := progressApp(t)
	r.sys.front(macos.FrontApp{PID: 1})
	r.a.target = macos.FrontApp{}
	r.a.progressKey()
	if r.a.progress.on || r.a.hudText != "先点到聊天窗口，再用「回一句进度」" {
		t.Fatal(r.a.progress.on, r.a.hudText)
	}
	r.a.target = progressChat
	r.a.progressKey()
	if !r.a.progress.on || r.a.progress.target != progressChat {
		t.Fatal("前台是 Toskr 时填给刚才那个应用")
	}
	r.a.progressClose("")
	r.a.patchSettings(func(s *store.Settings) { s.ExcludedApps = []string{progressChat.BundleID} })
	r.a.progressKey()
	if r.a.progress.on {
		t.Fatal("排除名单里的应用不填")
	}
	r.a.patchSettings(func(s *store.Settings) { s.ExcludedApps = nil })
	r.open(t)
	r.a.deliverBusy = true
	r.a.progressPick(0)
	if len(r.sys.sent()) != 0 || r.a.hudText != "已有发送正在进行" {
		t.Fatal(r.sys.sent(), r.a.hudText)
	}
	r.a.deliverBusy = false
}

// 句子里带着手机号、密钥这类内容时不粘贴，小窗留着换一句；关掉隐私检查的照常。
func TestProgressSensitive(t *testing.T) {
	r := progressApp(t)
	done := r.a.store.AddTask(store.Task{Text: "回访 13812345678"})
	r.a.store.CompleteTask(done.ID, true, r.now.Add(-time.Minute))
	r.open(t)
	if r.a.progress.lines[0] != "回访 13812345678，已经做完了。" {
		t.Fatalf("%q", r.a.progress.lines)
	}
	r.now, r.idle = r.now.Add(3*time.Second), 0
	r.keys.on["1"]()
	r.a.progressTick()
	if !r.a.progress.on || r.a.hudKind != "warn" || r.a.deliverBusy {
		t.Fatal("应留着小窗、说一声", r.a.progress.on, r.a.hudText)
	}
	r.keys.on["2"]()
	r.filled(t)
	if got := r.sys.sent(); len(got) == 0 || slices.ContainsFunc(got, func(s string) bool { return strings.Contains(s, "138") }) {
		t.Fatalf("粘贴的 %q", got)
	}
	r.a.patchSettings(func(s *store.Settings) { s.FirewallOff = true })
	r.open(t)
	r.keys.on["1"]()
	r.filled(t)
	if got := r.sys.sent(); !slices.Contains(got, "回访 13812345678，已经做完了。") {
		t.Fatalf("关掉隐私检查的照常 %q", got)
	}
}

// 换个说法：配了 AI 才有，写明发到哪；只有点了才发，发的是摆出来的那几件；写的时候原来的句子照样能用；失败时不动。
func TestProgressWrite(t *testing.T) {
	r := progressApp(t)
	oldStream, oldKey := aiRewriteStream, aiKey
	t.Cleanup(func() { aiRewriteStream, aiKey = oldStream, oldKey })
	hold, sent := make(chan struct{}), ""
	reply, fail := "1. 退款接口已经做完，测试通过。\n\n- “做完了，明天上灰度。”\n", error(nil)
	aiRewriteStream = func(_ context.Context, _ ai.Config, system, text string, _ func(string)) (string, error) {
		<-hold
		sent = text
		return reply, fail
	}
	on := true
	aiKey = func() string { return "k" }
	r.a.patchSettings(func(s *store.Settings) {
		s.AIEnabled, s.AIEndpoint, s.AIModel, s.AIKeyHost = &on, "https://api.example.com/v1", "m", "api.example.com"
	})
	r.open(t)
	if !slices.ContainsFunc(r.tt.Texts(), func(s string) bool {
		return strings.HasPrefix(s, "约 ") && strings.HasSuffix(s, " 字发给 api.example.com")
	}) {
		t.Fatal("要写明发多少、发到哪", r.tt.Texts())
	}
	mustClick(t, r.tt, "用 AI 换个说法")
	settled(r.tt, false)
	if r.a.progress.cancel == nil || !r.tt.HasText("支付回调超时，正在处理。") || r.keys.held() != "1 2 3 Escape" {
		t.Fatal("写的时候原来的句子照样能用", r.tt.Texts())
	}
	r.now = r.now.Add(time.Minute)
	r.idle += 60
	if r.a.progressTick(); !r.a.progress.on {
		t.Fatal("还在写，不因为没理它而收")
	}
	close(hold)
	waitFor(t, func() bool { return r.a.progress.cancel == nil })
	settled(r.tt, false)
	if !slices.Equal(r.a.progress.lines, []string{"退款接口已经做完，测试通过。", "做完了，明天上灰度。"}) || r.keys.held() != "1 2 Escape" {
		t.Fatalf("%q %q", r.a.progress.lines, r.keys.held())
	}
	if !strings.Contains(sent, "- [还在做] 支付回调超时") || !strings.Contains(sent, "- [明天] 退款接口上灰度") || !strings.Contains(sent, "212 项测试通过") {
		t.Fatalf("发出去的：\n%s", sent)
	}
	r.keys.on["2"]()
	r.filled(t)
	if got := r.sys.sent(); len(got) == 0 || got[0] != "做完了，明天上灰度。" {
		t.Fatalf("%q", got)
	}

	fail = errors.New("网络断了")
	r.open(t)
	before := slices.Clone(r.a.progress.lines)
	mustClick(t, r.tt, "用 AI 换个说法")
	waitFor(t, func() bool { return r.a.progress.cancel == nil })
	if !slices.Equal(r.a.progress.lines, before) || r.a.hudKind != "warn" {
		t.Fatalf("没写成时原来的几句还在、要说一声 %q %s", r.a.progress.lines, r.a.hudKind)
	}
}

// 截图目检（TOSKR_SHOT_DIR）。
func TestProgressShots(t *testing.T) {
	if shotPath("") == "" {
		t.Skip("未设 TOSKR_SHOT_DIR")
	}
	r := progressApp(t)
	oldKey := aiKey
	t.Cleanup(func() { aiKey = oldKey })
	on := true
	aiKey = func() string { return "k" }
	r.a.patchSettings(func(s *store.Settings) {
		s.AIEnabled, s.AIEndpoint, s.AIModel, s.AIKeyHost = &on, "https://api.deepseek.com", "m", "api.deepseek.com"
	})
	r.a.progressKey()
	r.a.progress.reading, r.a.progress.gen = true, r.a.progress.gen+1
	shotLD(t, r.a, r.tt, "progress-reading")
	r.a.progressClose("")
	r.open(t)
	shotLD(t, r.a, r.tt, "progress")
	b, _ := r.tt.Find("退款接口加上幂等，已经做完了。")
	r.tt.Move(b.X+40, b.Y+8)
	r.tt.Advance(time.Second)
	shotLD(t, r.a, r.tt, "progress-hover")
	r.tt.Move(1, 1)
	r.a.progress.lines, r.a.progress.written = []string{"退款接口已经做完，212 项测试通过，明天上灰度。", "做完了，回调超时也定位到了连接池，明天先灰度一天，没问题后天全量。"}, true
	shotLD(t, r.a, r.tt, "progress-written")
	r.a.progress.written = false
	withEN(t, func() {
		r.a.progress.things, r.a.progress.lines = progressLines(r.a.dayFacts)
		shotLD(t, r.a, r.tt, "progress-en")
	})
	r.a.progress.lines = nil
	shotLD(t, r.a, r.tt, "progress-empty")
}
