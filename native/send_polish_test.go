package main

import (
	"strings"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"

	"github.com/toskr/native/internal/core"
	"github.com/toskr/native/internal/macos"
	"github.com/toskr/native/internal/store"
)

// 默认规则里「粘贴后」「隐私检查」是固定值，写出原因；默认方案存了自动回车，摘要仍按生效的写。
func TestDefaultRuleFixedValues(t *testing.T) {
	a, _ := testApp(t, "甲")
	a.editProfile(store.SafetyProfileID, func(p *store.TargetProfile) { p.EnterPolicy = "allow" })
	_, ps, def := a.store.Settings().ProfileConfig()
	if s := profileSummary(ps[0], ps[0].ID == def); strings.Contains(s, "自动按回车") || !strings.Contains(s, "作为默认时不按回车") {
		t.Fatalf("默认方案摘要 %q", s)
	}
	if s := profileSummary(ps[0], false); !strings.Contains(s, "自动按回车") {
		t.Fatalf("不是默认时照写 %q", s)
	}
	a.openSettingsState()
	a.setJump = "粘贴规则"
	st := ui.NewTester(a.settingsView, 1040, 900)
	st.Frame()
	st.Frame()
	for _, s := range []string{"输出格式", "粘贴后", "隐私检查", "发完后", "从不按回车", "没单独设置的应用不自动回车；要改，先选应用"} {
		if !st.HasText(s) {
			t.Fatalf("缺 %q：%v", s, st.Texts())
		}
	}
	shotLD(t, a, st, "rule-default")
	_ = st.Click("从不按回车")
	st.Frame()
	if len(st.Menu()) != 0 {
		t.Fatal("固定值不该弹菜单")
	}
}

// 使用概览：代号都有中文，没有对照的归到「其他原因」；点「没贴成」看原因；没改过方案也能按内置方案筛选。
func TestOutcomeReasonsReadable(t *testing.T) {
	a, _ := testApp(t, "甲")
	a.target = macos.FrontApp{PID: 42, Name: "ChatGPT", BundleID: "com.openai.chat"}
	for _, r := range []string{"profile-needs-confirmation", "source-changed", "something-new"} {
		a.outcomeBlocked(r)
	}
	a.outcomeDraftCreated(0)
	a.out = a.outcomeStarted()
	a.finishDeliver(a.target, nil, []string{"甲"}, nil, 0, sendRedaction{}, "稳妥发送", core.CheckVerified, nil)
	a.openSettingsState()
	a.setJump = "帮助与更新"
	st := ui.NewTester(a.settingsView, 1040, 2400)
	st.Frame()
	st.Frame()
	for _, s := range []string{"1 次", "3 次", "看原因", "只统计粘贴，是否收到以目标应用为准"} {
		if !st.HasText(s) {
			t.Fatalf("缺 %q：%v", s, st.Texts())
		}
	}
	mustClick(t, st, "没贴成的原因")
	for _, s := range []string{"换应用后没选方案", "预检期间原卡被改", "其他原因"} {
		if !st.HasText(s) {
			t.Fatalf("缺 %q：%v", s, st.Texts())
		}
	}
	if st.HasText("something-new") || st.HasText("source-changed") {
		t.Fatalf("不该露代号 %v", st.Texts())
	}
	a.outUI.detail = true
	st.Frame()
	shotLD(t, a, st, "outcome")
	_ = st.Click("全部发送方案")
	st.Frame()
	if m := strings.Join(st.Menu(), "|"); !strings.Contains(m, "稳妥发送") || !strings.Contains(m, "终端（安全）") {
		t.Fatalf("筛选要有内置方案 %v", st.Menu())
	}
}

// 回复检查：没替换过、内容完整就写「规则内未发现问题」；原卡改过换一句说明，不影响结论。
func TestVerifySaysClean(t *testing.T) {
	a, tt := testApp(t, "把这份周报整理成三段，每段一个主题")
	src := a.store.Notes()[0]
	a.finishDeliver(a.target, []string{src.ID}, []string{src.Text}, nil, 0, sendRedaction{}, "稳妥发送", core.CheckVerified, nil)
	d := a.store.Deliveries()[0]
	reply, _, _ := a.store.Add(store.Note{Section: store.SectionInbox, Text: "第一段讲进度，第二段讲风险，第三段讲下周计划，三段都写完整了。"})
	a.store.LinkResult(d.ID, reply.ID)
	reply, _ = a.store.Note(reply.ID)
	a.openVerify(reply)
	tt.Frame()
	if a.verify.report.Status != core.VerifyPass || !tt.HasText("规则内未发现问题") || !tt.HasText("原卡发送后没有改过") {
		t.Fatalf("%+v %v", a.verify.report, tt.Texts())
	}
	shotLD(t, a, tt, "verify-clean")
	a.redactions = nil // 相当于重启过：发送记录写着没替换，仍然不算问题
	time.Sleep(2 * time.Millisecond)
	_ = a.store.Update(src.ID, "改过的原文，换了要求")
	a.openVerify(reply)
	tt.Frame()
	if a.verify.report.Status != core.VerifyPass || !tt.HasText("对照的是原卡现在的内容") {
		t.Fatalf("%+v %v", a.verify.report, tt.Texts())
	}
}

// 空清单也记，但满了先丢空的，真的替换记录留得住。
func TestRedactionSessionsKeepReal(t *testing.T) {
	a, _ := testApp(t, "甲")
	a.rememberRedactionMap("real", sendRedaction{raw: map[string]string{"x@y.z": "[EMAIL_01]"}, counts: map[string]int{"[EMAIL_01]": 1}})
	for i := range maxRedactionSessions + 5 {
		a.rememberRedactionMap("e"+itoa(i), sendRedaction{})
	}
	if len(a.redactions) != maxRedactionSessions || a.redactionMap("real") == nil {
		t.Fatalf("%d %v", len(a.redactions), a.redactionMap("real"))
	}
}

// 内置模板点了才加；⇧⌘⏎ 认得出是报错但没有模板时，气泡给「添加「分析问题」并发送」；名称留空点保存有提示。
func TestBuiltinTemplates(t *testing.T) {
	log := "panic: runtime error: invalid memory address or nil pointer dereference\ngoroutine 1 [running]:\nmain.main()\n\t/tmp/x.go:12 +0x1d\nexit status 2"
	a, tt := testApp(t, log)
	sys := &recSys{}
	a.sys = sys
	a.target = macos.FrontApp{PID: 42, Name: "ChatGPT", BundleID: "com.openai.chat"}
	a.openSettingsState()
	a.setJump = "提示词模板"
	st := ui.NewTester(a.settingsView, 1040, 900)
	st.Frame()
	st.Frame()
	if len(a.store.Settings().PromptSnippets) != 0 || !st.HasText("内置模板") || !st.HasText("外文译成中文") {
		t.Fatalf("%v", st.Texts())
	}
	shotLD(t, a, st, "builtin-empty")
	mustClick(t, st, "翻译成中文")
	st.Frame()
	if ss := a.store.Settings().PromptSnippets; len(ss) != 1 || ss[0].ID != "translate" {
		t.Fatalf("%+v", ss)
	}
	a.undoLast()
	if len(a.store.Settings().PromptSnippets) != 0 {
		t.Fatal("撤销应移除")
	}
	a.startSnippetAdd()
	st.Frame()
	mustClick(t, st, "保存")
	st.Frame()
	if !a.snipAdd || !st.HasText("先写个名称") || !st.HasText("先写内容") {
		t.Fatalf("%v", st.Texts())
	}
	shotLD(t, a, st, "builtin-missing")
	a.snipAdd = false

	tt.Key(0, ui.KeyDown)
	tt.Frame()
	a.sendRecommended()
	if a.hudActLabel != "添加「分析问题」并发送" {
		t.Fatalf("%q %q intent=%q", a.hudText, a.hudActLabel, a.clipIntent(a.store.Notes()[0]))
	}
	a.hudActNow()
	submitPending(a)
	waitFor(t, func() bool { return len(sys.sent()) == 1 })
	if !strings.HasPrefix(sys.sent()[0], "分析以下问题") || len(a.store.Settings().PromptSnippets) != 1 {
		t.Fatalf("%q", sys.sent())
	}
}

// 目标条：换了应用、临时方案没确认时收起也写「方案待确认」；⌘⏎ 被拦的气泡点了接着发；隐私检查关着就写关着。
func TestTargetBarHonest(t *testing.T) {
	a, tt := testApp(t, "ls -la")
	sys := &recSys{}
	a.sys = sys
	a.target = macos.FrontApp{PID: 42, Name: "Cursor", BundleID: "com.todesktop.cursor"}
	a.selectTempProfile(store.TerminalProfileID)
	a.target = macos.FrontApp{PID: 43, Name: "Claude", BundleID: "com.anthropic.other"}
	tt.Frame()
	if !tt.HasText("方案待确认") {
		t.Fatalf("%v", tt.Texts())
	}
	a.lensOpen = true
	tt.Frame()
	unfold(tt)
	shotLD(t, a, tt, "lens-stale")
	a.lensOpen = false
	a.send(a.store.Notes())
	if a.hudActLabel != "用 稳妥发送 发出" || len(sys.sent()) != 0 {
		t.Fatalf("%q %v", a.hudActLabel, sys.sent())
	}
	a.hudActNow()
	waitFor(t, func() bool { return len(sys.sent()) == 1 })
	if sys.sent()[0] != "ls -la" || a.tempProfile != "" {
		t.Fatalf("%q %q", sys.sent(), a.tempProfile)
	}
	deliverSettled(t, a)

	if s, off := a.privacyState(); s != "发送时执行" || off {
		t.Fatal(s, off)
	}
	a.patchSettings(func(x *store.Settings) { x.FirewallDisabledWarn = []string{"phone"} })
	if s, _ := a.privacyState(); s != "发送时执行 · 4/5 类" {
		t.Fatal(s)
	}
	a.patchSettings(func(x *store.Settings) { x.FirewallOff = true })
	a.lensOpen = true
	tt.Frame()
	unfold(tt)
	if !tt.HasText("已关闭") || !tt.HasText("去开启") || tt.HasText("提示词组") {
		t.Fatalf("%v", tt.Texts())
	}
	shotLD(t, a, tt, "lens-off")
	mustClick(t, tt, "去开启")
	if a.setPage != setPagePaste || a.setSub != 1 {
		t.Fatal(a.setPage, a.setSub)
	}
}

// 快速切换浮层：点标题换应用，最近发过的排前面；手动选的不被前台切换改掉，重新识别后恢复自动。
func TestQuickSwitchPicksApp(t *testing.T) {
	a, tt := testApp(t, "甲")
	t.Cleanup(func() { runningTargets = macos.RegularApps })
	runningTargets = func() []macos.AppInfo {
		return []macos.AppInfo{{PID: 50, BundleID: "com.a", Name: "甲应用", StartedMs: 1}, {PID: 51, BundleID: "com.b", Name: "乙应用", StartedMs: 1}, {PID: 52, BundleID: "com.c", Name: "丙应用", StartedMs: 1}}
	}
	a.store.AddDelivery(store.Delivery{TargetName: "丙应用", TargetBundle: "com.c", Status: "sent"})
	a.target = macos.FrontApp{PID: 42, Name: "访达", BundleID: "com.apple.finder"}
	for i := range 5 {
		a.updateProfiles(func(ps []store.TargetProfile, def string) ([]store.TargetProfile, string) {
			p := ps[0]
			p.ID, p.Name = "p"+itoa(i), "自建 "+itoa(i)
			return append(ps, p), def
		})
	}
	a.lensOpen, a.quickOpen = true, true
	tt.Frame()
	tt.Advance(time.Second)
	tt.Frame()
	if !tt.HasText("自建 4") || strings.Count(strings.Join(tt.Texts(), "|"), "输出格式") != 1 {
		t.Fatalf("全部方案都在，规则只画一遍 %v", tt.Texts())
	}
	shotLD(t, a, tt, "quick-all")
	mustClick(t, tt, "换一个应用")
	tt.Frame()
	if len(a.pickApps) != 3 || a.pickApps[0].Name != "丙应用" || a.pickRecent != 1 {
		t.Fatalf("%+v", a.pickApps)
	}
	shotLD(t, a, tt, "quick-pick")
	tt.Key(0, ui.KeyDown)
	tt.Key(0, ui.KeyDown)
	tt.Key(0, ui.KeyEnter)
	tt.Frame()
	if a.target.Name != "甲应用" || !a.targetManual() || !tt.HasText("手动") {
		t.Fatalf("%+v", a.target)
	}
	a.refreshTarget()
	if a.targetManual() {
		t.Fatal("重新识别后不再是手动")
	}
}
