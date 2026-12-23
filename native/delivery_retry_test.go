package main

import (
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"

	"github.com/toskr/native/internal/macos"
	"github.com/toskr/native/internal/store"
)

// stuckSys：deny 里的应用拿不到前台。
type stuckSys struct {
	recSys
	deny atomic.Int32
}

func (s *stuckSys) Activate(pid int32) bool {
	if pid == s.deny.Load() {
		return false
	}
	return s.recSys.Activate(pid)
}

func retryApp(t *testing.T, text string) (*app, *ui.Tester, *stuckSys) {
	a, tt := testApp(t, text)
	sys := &stuckSys{}
	sys.deny.Store(42)
	a.sys = sys
	a.target = macos.FrontApp{PID: 42, Name: "Cursor", BundleID: "com.example.cursor"}
	return a, tt, sys
}

// 目标没到前台：气泡和卡片底缘给「重试」；点了原样再发一次，预检里替换过的不用重做。
func TestRetryAfterTargetNotReady(t *testing.T) {
	a, tt, sys := retryApp(t, "联系 "+pfMail)
	id := a.store.Notes()[0].ID
	a.send(a.store.Notes())
	tt.Frame()
	a.pfReplaceAllSend()
	deliverSettled(t, a)
	if a.retry == nil {
		t.Fatal("应留下重试")
	}
	tt.Frame()
	tt.Advance(time.Second)
	tt.Frame()
	if len(sys.sent()) != 0 || a.hudActLabel != "重试" || !tt.HasText("发送未完成") || !tt.HasText("重试") {
		t.Fatalf("应留下重试 %q %v", a.hudActLabel, tt.Texts())
	}
	shotLD(t, a, tt, "retry-band")
	sys.deny.Store(0)
	a.target = macos.FrontApp{PID: 77, Name: "Notes"} // 期间切到了别的应用：仍发回原来的
	mustClick(t, tt, "重试")
	waitFor(t, func() bool { return len(sys.sent()) > 0 })
	deliverSettled(t, a)
	if got := sys.sent()[0]; got != "联系 [EMAIL_01]" || a.target.PID != 42 {
		t.Fatalf("应按替换后的内容发给原目标 %q %+v", got, a.target)
	}
	if n := mustNote(t, a, id); !n.Done || a.retry != nil {
		t.Fatal("发成后标完成、不再留重试")
	}
}

// 原卡改过、应用重启过：不直接发，带着上次的正文回到预检；过了 5 分钟不再留。
func TestRetryGoesBackToPreflightWhenChanged(t *testing.T) {
	a, tt, sys := retryApp(t, "早上好")
	id := a.store.Notes()[0].ID
	now := time.Now()
	a.clock = func() time.Time { return now }
	fail := func() *sendRetry {
		t.Helper()
		sys.Activate(1) // 前台换到别处
		a.send(a.store.Notes())
		deliverSettled(t, a)
		if a.retry == nil {
			t.Fatal("应留下重试")
		}
		return a.retry
	}
	r := fail()
	sys.deny.Store(0)
	_ = a.store.Update(id, "改过了")
	a.retrySend(r)
	tt.Frame()
	if len(a.pending) == 0 || a.pf.final != "早上好" || len(sys.sent()) != 0 {
		t.Fatalf("应回到预检带上次的正文 %q %v", a.pf.final, sys.sent())
	}
	submitPending(a)
	waitFor(t, func() bool { return len(sys.sent()) == 1 })
	deliverSettled(t, a)
	_ = a.store.SetDone(id, false)

	sys.deny.Store(42)
	r = fail()
	oldAlive, oldRun := targetAlive, runningTargets
	t.Cleanup(func() { targetAlive, runningTargets = oldAlive, oldRun })
	targetAlive = func(pid int32, _ int64) bool { return pid != 42 }
	runningTargets = func() []macos.AppInfo { return nil }
	a.retrySend(r)
	if len(a.pending) != 0 || !strings.Contains(a.hudText, "没在运行") || a.hudActLabel != "重试" {
		t.Fatalf("应用没开着 %q", a.hudText)
	}
	runningTargets = func() []macos.AppInfo {
		return []macos.AppInfo{{PID: 43, Name: "Cursor", BundleID: "com.example.cursor", StartedMs: 5}}
	}
	a.retrySend(r)
	if len(a.pending) == 0 || a.target.PID != 43 {
		t.Fatalf("重启过要先核对 %+v", a.target)
	}
	a.cancelPending()
	targetAlive = oldAlive

	a.target = macos.FrontApp{PID: 42, Name: "Cursor", BundleID: "com.example.cursor"}
	r = fail()
	now = now.Add(6 * time.Minute)
	before := len(sys.sent())
	a.retrySend(r)
	drainHeadless()
	if len(a.pending) != 0 || a.retry != nil || len(sys.sent()) != before {
		t.Fatal("过期后不再发")
	}
}

// 同时发到：写明哪家没发到，补发只发那一家。
func TestFanoutResendsMissed(t *testing.T) {
	a, _, sys := retryApp(t, "同一个问题")
	a.startFanout([]store.Note{a.store.Notes()[0]}, []macos.AppInfo{
		{PID: 41, Name: "ChatGPT", BundleID: "com.openai.chat", StartedMs: 1}, {PID: 42, Name: "Gemini", BundleID: "com.google.gemini", StartedMs: 1}})
	waitFor(t, func() bool { a.drainUpdates(); return a.fanout == nil && !a.deliverBusy })
	if a.hudText != "Gemini 没发到，其余已发" || a.hudActLabel != "补发 1 家" {
		t.Fatalf("%q %q", a.hudText, a.hudActLabel)
	}
	sys.deny.Store(0)
	n := len(sys.sent())
	a.hudActNow()
	waitFor(t, func() bool { a.drainUpdates(); return a.fanout == nil && !a.deliverBusy && len(sys.sent()) > n })
	ds := a.store.Deliveries()
	if a.hudText != "已发到 Gemini" || ds[0].TargetName != "Gemini" || ds[0].Status != "sent" || ds[0].Fanout != ds[2].Fanout {
		t.Fatalf("%q %+v", a.hudText, ds)
	}
}
