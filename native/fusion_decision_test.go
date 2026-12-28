package main

import (
	"fmt"
	"strings"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/toskr/native/internal/macos"
	"github.com/toskr/native/internal/store"
)

func TestFuseDecisionCopy(t *testing.T) {
	a, tt, now, d, _ := webFixture(t)
	tt.SetSize(327, 740)
	f := a.fuse
	page := stubWatchPage(t, "库存已到货")
	r := fuseActivate(t, a, store.FusionRule{Kind: fuseArea, Area: watchArea, Action: fuseCopy, Pattern: "已到货"}, nil)
	tick := watchTicker(a, now)
	for range 2 {
		*now = now.Add(2 * time.Second)
		a.fuseToolsTick(macos.FrontApp{})
	}
	if len(r.decisions) != 1 || r.decisions[0].why != decisionFront || r.decisions[0].count != 2 || r.primed {
		t.Fatal(r.decisions)
	}
	tick()
	check := func(want string, writes int, why fuseReason) {
		t.Helper()
		tt.Frame()
		label := a.fuseMarkers(tokens{}, f)[0].label
		if r.pending == nil || !strings.Contains(label, want) || !strings.Contains(f.ruleState(tokens{}, r).label, want) || !strings.Contains(r.pending.result, want) || d.writes != writes || r.decisions[len(r.decisions)-1].why != why {
			t.Fatal(label, r.pending, d.writes, r.decisions)
		}
	}
	check("未复制", 0, decisionInitial)
	if len(f.tools.history) != 0 || d.clip != "原剪贴板" {
		t.Fatal("首屏不可写入")
	}
	toolsClick(t, tt, "查看最近判断")
	tourShot(t, tt, "watch-noted")
	if !tt.HasText("首屏只提醒") || !tt.HasText("×2") || !tt.HasText("只提醒 · 未复制") || tt.HasText("已复制") {
		t.Fatal(tt.Texts())
	}
	frame := ui.NewTester(a.fuseFrameView, f.frame.Width, f.frame.Height)
	tourShot(t, frame, "watch-marker")
	if !frame.HasText("1  ·  只提醒 · 未复制") {
		t.Fatal(frame.Texts())
	}
	tick()
	tick()
	page.lines = append(page.lines, "private://example.test")
	tick()
	page.ax = false
	page.ocr = []string{"库存已到货", "商品二 已到货"}
	tick()
	check("未复制", 0, decisionMethod)
	if len(r.decisions) != 5 || r.decisions[2].why != decisionSame || r.decisions[2].count != 2 || r.decisions[3].why != decisionMiss {
		t.Fatal(r.decisions)
	}
	page.ocr = append(page.ocr, "商品三 已到货")
	tick()
	check("已复制", 1, decisionDone)
	if d.clip != "商品三 已到货" {
		t.Fatal(d.clip)
	}
	tourShot(t, tt, "watch-copied")
	if !tt.HasText("已读未命中") || !tt.HasText("已复制") || tt.HasText("未复制") || strings.Contains(fmt.Sprint(r.decisions), "private") {
		t.Fatal(tt.Texts())
	}
	a.deliverBusy = true
	page.ocr = append(page.ocr, "商品四 已到货")
	tick()
	if len(r.decisions) != 6 || r.decisions[5].why != decisionFailed || !r.pending.failed || strings.Contains(a.fuseMarkers(tokens{}, f)[0].label, "已复制") || d.writes != 1 {
		t.Fatal(r.decisions, r.pending)
	}
	toolsClick(t, tt, "查看最近判断")
	if r.showDecisions {
		t.Fatal("展开后应能收起")
	}
}

func TestFuseDecisionNotedActions(t *testing.T) {
	for _, v := range []struct{ action, want string }{{fuseReplace, "未复制"}, {fuseSave, "未保存"}, {fuseText, "未填入"}, {fuseFillClip, "未填入"}, {fuseWrite, "未填入"}, {fuseHighlight, "只提醒"}, {fuseWebClick, "只提醒"}} {
		t.Run(v.action, func(t *testing.T) {
			a, _, _ := fuseToolsFixture(t)
			r := fuseActivate(t, a, actionArea(), nil)
			r.primed = true
			r.rule.Action = v.action
			a.fuseNotedHit(r, []string{"构建成功 #8"}, true)
			if r.pending == nil || r.needsConfirmation() || !strings.Contains(a.fuseMarkers(tokens{}, a.fuse)[0].label, v.want) || !strings.Contains(a.fuse.ruleState(tokens{}, r).label, v.want) || len(a.fuse.tools.history) != 0 {
				t.Fatal(r.pending)
			}
		})
	}
}

func TestFuseHistoryAcrossWindows(t *testing.T) {
	a, tt, _, d, _ := webFixture(t)
	tt.SetSize(327, 660)
	f := a.fuse
	h := fuseSys.(*fakeFuseHost)
	add := func(id uint32, name, bundle string) *fuseSlot {
		s := &fuseSlot{fuseDock: fuseDock{ID: id, PID: 42, App: name, Bundle: bundle, Title: "未公开标题"}}
		f.slots = append(f.slots, s)
		h.add(macos.Win{ID: s.ID, PID: s.PID, App: s.App, Bundle: s.Bundle, Title: s.Title, Frame: f.stage})
		return s
	}
	also := add(8, f.cur.App, f.cur.Bundle)
	other := add(9, "Claude", "com.anthropic.claudefordesktop")
	for _, s := range []*fuseSlot{f.cur, also, other} {
		r := &fuseRunState{source: s, rule: store.FusionRule{Bundle: s.Bundle, Pattern: "私密", Param: "https://example.test"}, pending: &fuseSuggestion{}}
		if s == other {
			r.rule.Action = fuseCopy
			r.pending.failed = true
			r.pending.result = "未能复制，请检查剪贴板"
		}
		f.tools.recordStart(r)
		r.recordEnd()
		if strings.Contains(fmt.Sprint(r.event), "未公开标题") || strings.Contains(fmt.Sprint(r.event), "example.test") || strings.Contains(fmt.Sprint(r.event), "私密") {
			t.Fatal("记录留存了敏感内容", r.event)
		}
	}
	run := fuseActivate(t, a, testWebRule(fuseWebClick), nil)
	if run.flow == nil {
		t.Fatal("测试需要活动流程")
	}
	toolsMenu(t, tt, "执行记录")
	settled(tt, false)
	if !tt.HasText("ego lite #1 · 当前窗口") || !tt.HasText("ego lite #2") || tt.HasText("Claude #3") {
		t.Fatal(tt.Texts())
	}
	toolsClick(t, tt, "全部窗口")
	tourShot(t, tt, "watch-all")
	if !tt.HasText("Claude #3") || !tt.HasText("已提醒") {
		t.Fatal(tt.Texts())
	}
	toolsClick(t, tt, "只看失败")
	toolsClick(t, tt, "查看详情")
	tourShot(t, tt, "watch-failed")
	if tt.HasText("已提醒") || !tt.HasText("未能复制，请检查剪贴板") || !tt.HasText("停止流程并切换") || run.flow.stopped.Load() || f.cur == other {
		t.Fatal(tt.Texts())
	}
	h.wins[9].win.PID = 100
	toolsClick(t, tt, "停止流程并切换")
	if f.cur == other || run.flow.stopped.Load() {
		t.Fatal("已被其他进程占用的窗口不能跳转")
	}
	h.wins[9].win.PID = other.PID
	toolsClick(t, tt, "停止流程并切换")
	if f.cur != other || !run.flow.stopped.Load() || d.writes != 0 {
		t.Fatal("确认后只应停止旧流程、切换来源，不重试")
	}
}

type fuseRejectedCopy struct{ nopSys }

func (fuseRejectedCopy) Write([]macos.Item, bool) int { return -1 }

func TestFuseDecisionManualCopyFailure(t *testing.T) {
	a, tt, _ := fuseToolsFixture(t)
	rule := actionArea()
	rule.Action, rule.Param = fuseText, "稍后查看"
	r := fuseActivate(t, a, rule, nil)
	a.sys = fuseRejectedCopy{}
	a.fuseConsider(r, "构建成功 #8")
	toolsClick(t, tt, "仅复制")
	if a.hudKind != "warn" || !strings.Contains(a.hudText, "未能复制") || r.pending == nil {
		t.Fatal(a.hudKind, a.hudText)
	}
	sys := &fakeDraftField{}
	a.sys = sys
	toolsClick(t, tt, "仅复制")
	if sys.writes != 1 || sys.clip != "稍后查看" || !tt.HasText("已复制") {
		t.Fatal(a.hudKind, a.hudText, sys.clip)
	}
}

func TestFuseDecisionSaveDuplicate(t *testing.T) {
	a, _, _ := fuseToolsFixture(t)
	rule := actionArea()
	rule.Action, rule.Section = fuseSave, store.SectionInbox
	r := fuseActivate(t, a, rule, nil)
	a.fuseConsider(r, "构建成功 #7")
	if r.event.failed || r.event.status != "已保存" {
		t.Fatal(r.event)
	}
	a.fuseConsider(r, "构建成功 #7")
	if r.event.status != "笔记已存在" || !r.pending.duplicate || strings.Contains(a.fuseMarkers(tokens{}, a.fuse)[0].label, "已保存") {
		t.Fatal(r.event, r.pending)
	}
}
