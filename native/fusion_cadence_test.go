package main

import (
	"testing"
	"time"

	"github.com/toskr/native/internal/macos"
	"github.com/toskr/native/internal/store"
)

func TestFuseAdaptiveSampling(t *testing.T) {
	a, tt, now := fuseToolsFixture(t)
	f := a.fuse
	front := macos.FrontApp{PID: f.cur.PID, BundleID: f.cur.Bundle}
	rule := store.FusionRule{Kind: fuseArea, Pattern: "FAIL", Area: store.FusionRect{X: .02, Y: .1, W: .35, H: .3}}
	r := fuseActivate(t, a, rule, nil)
	rule.Area.X = .5
	other := fuseActivate(t, a, rule, nil)
	beforeAX, beforeOCR := fuseReadAI, fuseReadOCR
	t.Cleanup(func() { fuseReadAI, fuseReadOCR = beforeAX, beforeOCR })
	calls, frame := 0, byte(0)
	msg := "FAIL old"
	fuseReadAI = func(_ int32, _ uint32, _ macos.Rect, _ bool, areas []macos.FusionArea) (string, bool) {
		calls++
		for i, b := range areas {
			if b.Limit.X == .5 {
				areas[i].Lines = []string{"unchanged"}
				areas[i].Content = b.Limit
			}
		}
		return "", true
	}
	fuseReadOCR = func(_ int32, _ uint32, _, _ macos.Rect, _ []macos.Rect, s *macos.FusionOCRState, _ macos.FusionOCRConfig) ([]macos.OCRLine, error) {
		frame++
		s.Digest[0] = frame // 光标闪动，像素始终不同
		return []macos.OCRLine{{Text: msg}}, nil
	}
	tick := func() { a.fuseToolsTick(front) }
	tick()
	if r.pending == nil || !r.pending.noted || other.pending != nil {
		t.Fatal("首屏已有的命中应提醒一次")
	}
	r.pending = nil
	check := func(ms int) {
		t.Helper()
		last := calls
		d := time.Duration(ms) * time.Millisecond
		if f.tools.next.Sub(*now) != d {
			t.Fatalf("间隔 %v 预期 %v", f.tools.next.Sub(*now), d)
		}
		*now = now.Add(d - time.Millisecond)
		tick()
		if calls != last {
			t.Fatal("提前读取")
		}
		*now = now.Add(time.Millisecond)
		tick()
		if calls != last+1 {
			t.Fatal("漏读或重复读取")
		}
	}
	for _, ms := range []int{500, 500, 500, 1000, 1000, 1000, 2000} {
		check(ms)
	}
	if r.pending != nil || other.pending != nil {
		t.Fatal("重放首屏")
	}
	msg = "activity"
	check(2000)
	if r.pending != nil || f.tools.interval() != 500*time.Millisecond {
		t.Fatal("未命中的变化也应提速")
	}
	msg = "FAIL new"
	check(500)
	if r.pending == nil || r.pending.hits != 1 || other.pending != nil {
		t.Fatal("新内容未按规则触发")
	}
	for _, ms := range []int{500, 500, 500, 1000, 1000, 1000} {
		check(ms)
	}
	a.fuseToolsTick(macos.FrontApp{})
	last := calls
	tick()
	if calls != last+1 {
		t.Fatal("回到前台没有立即读取")
	}
	a.fuseRuleEdit(rule)
	toolsClick(t, tt, "查看内容")
	tick()
	if calls != last+2 || !f.tools.sample.run.primed {
		t.Fatal("预览首屏延迟")
	}
	t.Logf("完成 %d 次双区读取，静止 500ms → 1s → 2s，变化后 500ms", calls)
}

func TestFuseSamplingInFlight(t *testing.T) {
	a, _, now := fuseToolsFixture(t)
	f := a.fuse
	front := macos.FrontApp{PID: f.cur.PID, BundleID: f.cur.Bundle}
	rule := store.FusionRule{Kind: fuseArea, Pattern: "FAIL", Area: store.FusionRect{X: .1, Y: .1, W: .8, H: .3}}
	r := fuseActivate(t, a, rule, nil)
	old := fuseReadAI
	t.Cleanup(func() { fuseReadAI = old })
	fuseReadAI = func(_ int32, _ uint32, _ macos.Rect, _ bool, areas []macos.FusionArea) (string, bool) {
		for i := range areas {
			areas[i].Lines = []string{"FAIL old"}
		}
		return "", true
	}
	var work []func()
	fuseAsync = func(fn func()) { work = append(work, fn) }
	tick := func() { a.fuseToolsTick(front) }
	tick()
	*now = now.Add(5 * time.Second)
	tick()
	if len(work) != 1 {
		t.Fatal("慢调用重叠")
	}
	a.fuseRuleEdit(rule)
	f.tools.startSample(f.cur)
	work[0]()
	tick()
	if len(work) != 2 {
		t.Fatal("旧结果延迟了新预览")
	}
	*now = now.Add(5 * time.Second)
	work[1]()
	tick()
	if len(work) != 2 || !f.tools.sample.run.primed || f.tools.next.Sub(*now) != 500*time.Millisecond {
		t.Fatal("慢读取后立即追赶")
	}
	*now = now.Add(time.Second)
	tick()
	a.fuseToolsSwitch(f.cur, nil)
	work[2]()
	if r.primed || f.tools.sample != nil || !f.tools.next.IsZero() || f.tools.reading {
		t.Fatal("切窗后接受了旧结果或旧频率")
	}
}

func TestFuseAdaptiveHerdr(t *testing.T) {
	a, _, now := fuseToolsFixture(t)
	f := a.fuse
	f.cur.Bundle = fuseAlma
	front := macos.FrontApp{PID: f.cur.PID, BundleID: fuseAlma}
	rule := store.FusionRule{Kind: fuseTerm, Pattern: "FAIL", Pane: herdrTestID}
	r := fuseActivate(t, a, rule, nil)
	r.poll = true
	before := fuseReadPane
	t.Cleanup(func() { fuseReadPane = before })
	output := "FAIL initial"
	calls := 0
	fuseReadPane = func(string) (string, error) { calls++; return output, nil }
	for range 7 {
		a.fuseToolsTick(front)
		*now = f.tools.next
	}
	if f.tools.interval() != 2*time.Second || r.pending != nil {
		t.Fatal("兼容模式未降频或重放初始内容")
	}
	output += "\nFAIL updated"
	a.fuseToolsTick(front)
	if f.tools.interval() != 500*time.Millisecond || r.pending == nil || r.pending.hits != 1 {
		t.Fatal("兼容模式未提速或重复提醒")
	}
	r.poll = false
	w := &herdrWatch{cancel: func() {}, ready: true, hits: map[*fuseRunState]*herdrHits{r: {}}}
	f.tools.watches = map[string]*herdrWatch{rule.Pane: w}
	w.line("FAIL live", false)
	f.tools.next = now.Add(2 * time.Second)
	a.fuseToolsTick(front)
	if r.pending.hits != 2 || calls != 8 {
		t.Fatal("实时订阅被轮询频率限制")
	}
}
