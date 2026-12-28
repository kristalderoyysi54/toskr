package main

import (
	"os"
	"strings"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"

	"github.com/toskr/native/internal/macos"
	"github.com/toskr/native/internal/store"
)

// holdApp：融合里一扇 Cursor，里面的 Claude 正等确认。
func holdApp(t *testing.T, texts ...string) (*app, *recSys, *time.Time, *ui.Tester) {
	t.Helper()
	a, tt, _, now := fuseTestApp(t, texts...)
	sys := &recSys{}
	a.sys = sys
	a.fuseEnterTarget()
	fuseTicks(a, fuseSettleTicks)
	a.fuse.agents.owner = map[int32]int32{500: 42}
	a.fuse.agents.sess = map[string]*fuseSess{"claude:s": {agent: "claude", pid: 500, window: a.fuse.cur.ID, bound: true, state: fuseAsk, asked: *now}}
	if a.fuse.stateOf(a.fuse.cur) != fuseAsk || a.deliveryWindow() != a.fuse.cur.ID {
		t.Fatal("前提不成立：当前窗口应在等确认，而且就是发送的去处")
	}
	return a, sys, now, tt
}

func sentAll(t *testing.T, a *app) {
	t.Helper()
	waitFor(t, func() bool { a.drainUpdates(); return !a.deliverBusy })
}

// 等确认时先不发：放进待发，或者仍然发送；同一次等确认只拦一回。
func TestHoldForAsk(t *testing.T) {
	a, sys, now, _ := holdApp(t, "第一条", "第二条", "第三条")
	first, second, third := noteByText(a, "第一条"), noteByText(a, "第二条"), noteByText(a, "第三条")
	a.sendT([]store.Note{first}, "")
	if len(sys.sent()) != 0 || a.hudKind != "warn" || a.hudText != "Claude 在等你确认，先没发" || a.hudActLabel != "放进待发" || a.hudAct2Label != "仍然发送" {
		t.Fatalf("应先不发、给两个选择：%v %q %q %q", sys.sent(), a.hudText, a.hudActLabel, a.hudAct2Label)
	}
	a.hudActNow()
	if q := a.fuse.tools.outboxFor(a.fuse.cur); q == nil || len(q.refs) != 1 || q.refs[0].id != first.ID || len(sys.sent()) != 0 {
		t.Fatal("应放进待发，没有发出去")
	}

	a.send([]store.Note{second}) // 连按：还拦着
	if len(sys.sent()) != 0 || a.hudAct2 == nil {
		t.Fatal("一秒内再按不算再发一次", sys.sent())
	}
	a.hudAct = a.hudAct2
	a.hudActNow()
	sentAll(t, a)
	if got := sys.sent(); len(got) == 0 || got[0] != "第二条" {
		t.Fatalf("「仍然发送」应发出去：%v", got)
	}

	*now = now.Add(time.Minute)
	n := len(sys.sent())
	a.send([]store.Note{third})
	sentAll(t, a)
	if len(sys.sent()) == n {
		t.Fatal("同一次等确认只拦一回")
	}

	a.fuse.agents.apply("claude run 500 s")
	*now = now.Add(time.Second)
	a.fuse.agents.apply("claude ask 500 s")
	n = len(sys.sent())
	a.send([]store.Note{third})
	if len(sys.sent()) != n || a.hudText != "Claude 在等你确认，先没发" {
		t.Fatal("新的一次等确认要再拦")
	}
}

// 没在等确认、目标是融合外的窗口、临时内容，各按各的来。
func TestHoldForAskNot(t *testing.T) {
	a, sys, _, _ := holdApp(t, "第一条")
	n := a.notes[0]
	a.fuse.agents.sess["claude:s"].state = fuseRun
	a.send([]store.Note{n})
	sentAll(t, a)
	if len(sys.sent()) == 0 {
		t.Fatal("在跑时照常发", a.hudText)
	}
	a.fuse.agents.sess["claude:s"].state = fuseAsk
	n.ID = "" // 截图认出来的字、任务：不是列表里的卡片，进不了待发
	a.deliver([]store.Note{n}, false, "")
	if a.hudActLabel != "仍然发送" || a.hudAct2 != nil {
		t.Fatalf("只给「仍然发送」：%q %q", a.hudActLabel, a.hudAct2Label)
	}
	a.adoptTarget(macos.AppInfo{PID: 77, BundleID: "com.example.other", Name: "Other"})
	had := len(sys.sent())
	a.deliver([]store.Note{n}, false, "")
	sentAll(t, a)
	if len(sys.sent()) == had {
		t.Fatal("发给融合外的应用不拦", a.hudText)
	}
}

// 预检里改过的正文：拦下后「仍然发送」发的是改过的。
func TestHoldKeepsEdited(t *testing.T) {
	a, sys, _, _ := holdApp(t, "原来的话")
	a.forceCheck = true
	a.send(a.notes[:1])
	if len(a.pending) != 1 {
		t.Fatal("应先进预检")
	}
	a.pf.final, a.pf.edited = "改过的话", true
	a.pfScan()
	a.pfSubmit()
	if len(sys.sent()) != 0 || a.hudAct2 == nil || len(a.pending) != 0 {
		t.Fatalf("预检过了才拦：%v %q", sys.sent(), a.hudText)
	}
	a.hudAct = a.hudAct2
	a.hudActNow()
	sentAll(t, a)
	if got := sys.sent(); len(got) == 0 || got[0] != "改过的话" {
		t.Fatalf("应发改过的正文：%v", got)
	}
}

// 待发一次发一条：发掉的去掉，剩下的顶上来；合并才一起发。
func TestOutboxOneByOne(t *testing.T) {
	a, sys, _, _ := holdApp(t, "第一条", "第二条", "第三条")
	a.fuse.agents.sess["claude:s"].state = fuseDone
	s := a.fuse.cur
	for _, x := range []string{"第一条", "第二条", "第三条"} {
		a.fuseQueueFor(s, []store.Note{noteByText(a, x)})
	}
	q := a.fuse.tools.outboxFor(s)
	a.fuseToolsOpen(false)
	tt := ui.NewTester(a.panelView, 327, 720)
	tt.Frame()
	for _, x := range []string{"下一条", "等这轮做完", "发第 1 条", "合并成一条发"} {
		if !tt.HasText(x) {
			t.Fatalf("缺「%s」：%v", x, tt.Texts())
		}
	}
	flowShot(t, tt, "outbox")
	hoverRow(t, tt, "第二条")
	if tt.Frame(); os.Getenv("TOSKR_SHOT_DIR") != "" {
		save(t, shotPath("outbox-hover.png"), tt.Image())
	}
	toolsClick(t, tt, "发第 1 条")
	if len(a.pending) != 1 || a.pending[0].Text != "第一条" {
		t.Fatalf("只取第一条：%v", a.pending)
	}
	a.pfSubmit()
	sentAll(t, a)
	if got := sys.sent(); len(got) == 0 || got[0] != "第一条" || strings.Contains(strings.Join(got, ""), "第二条") {
		t.Fatalf("只发第一条：%v", got)
	}
	if len(q.refs) != 2 || q.refs[0].id != noteByText(a, "第二条").ID {
		t.Fatalf("剩下的顶上来：%v", q.refs)
	}

	a.fuse.agents.sess["claude:s"].state = fuseAsk // 待发里的也拦：留在待发里，只给「仍然发送」
	n := len(sys.sent())
	a.reviewOutbox(q, 1)
	a.pfSubmit()
	if len(sys.sent()) != n || a.hudActLabel != "仍然发送" || len(q.refs) != 2 {
		t.Fatalf("应拦下、待发不变：%q %v", a.hudActLabel, q.refs)
	}
	a.hudActNow()
	sentAll(t, a)
	if len(sys.sent()) == n || len(q.refs) != 1 {
		t.Fatalf("发出去后也从待发里去掉：%v %q", q.refs, a.hudText)
	}

	a.fuse.agents.sess["claude:s"].state = fuseDone
	a.fuseQueueFor(s, []store.Note{noteByText(a, "第一条")})
	n = len(sys.sent())
	a.reviewOutbox(q, len(q.refs))
	if len(a.pending) != 2 {
		t.Fatalf("合并时两条一起核对：%v", a.pending)
	}
	a.pfSubmit()
	sentAll(t, a)
	if got := sys.sent()[n]; !strings.Contains(got, "第三条") || !strings.Contains(got, "第一条") || a.fuse.tools.outboxFor(s) != nil {
		t.Fatalf("合成一条发完就清空：%q", got)
	}
}

// 发送时套着模板、换了格式，转进待发后还带着；模板不一样的合不到一起。
func TestOutboxKeepsTemplate(t *testing.T) {
	a, _, _, _ := holdApp(t, "第一条", "第二条")
	a.sendMode = "code"
	a.deliver([]store.Note{noteByText(a, "第一条")}, false, "翻译：{{content}}")
	a.hudActNow()
	s := a.fuse.cur
	q := a.fuse.tools.outboxFor(s)
	if q == nil || q.refs[0].tmpl != "翻译：{{content}}" || q.refs[0].mode != "code" {
		t.Fatalf("模板和格式要带着：%+v", q)
	}
	a.fuseQueueFor(s, []store.Note{noteByText(a, "第二条")})
	a.fuseToolsOpen(false)
	tt := ui.NewTester(a.panelView, 327, 720)
	tt.Frame()
	if tt.HasText("合并成一条发") {
		t.Fatal("模板不一样，不给合并")
	}
	a.reviewOutbox(q, 1)
	if a.pendingTmpl != "翻译：{{content}}" || a.sendMode != "code" {
		t.Fatalf("核对时套着原来的模板和格式：%q %q", a.pendingTmpl, a.sendMode)
	}
}

func TestShotHold(t *testing.T) {
	if os.Getenv("TOSKR_SHOT_DIR") == "" {
		t.Skip("只在要看图时跑")
	}
	a, _, _, _ := holdApp(t, "把回调地址改成测试环境")
	a.send(a.notes[:1])
	shotHUD(t, a, "hold")
	setLanguage("en", nil)
	defer setLanguage("zh", nil)
	a.fuse.cur.heldAt = time.Time{}
	a.send(a.notes[:1])
	shotHUD(t, a, "hold-en")
}
