package main

import (
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/toskr/native/internal/macos"
	"github.com/toskr/native/internal/store"
)

func ruleAt(id, pattern, action string, x float64) store.FusionRule {
	r := actionArea()
	r.ID, r.Regex, r.Pattern, r.Param, r.Action = id, false, pattern, "", action
	r.Area.X, r.Area.W, r.Exclude = x, .3, nil
	return r
}

// 启用后第一次切走说一声；同一窗口几条规则只说一次，之后再切不说；点进 Toskr 不算；重新启用后再说一次。
func TestFuseToldWhenLeaving(t *testing.T) {
	a, _, now := fuseToolsFixture(t)
	f := a.fuse
	one := fuseActivate(t, a, ruleAt("", "甲", "", .1), nil)
	fuseActivate(t, a, ruleAt("", "乙", "", .3), nil)
	here := macos.FrontApp{PID: f.cur.PID, BundleID: f.cur.Bundle}
	away := macos.FrontApp{PID: 900, BundleID: "com.example.other"}
	tick := func(front macos.FrontApp) string {
		a.hudText = ""
		f.parked = front.PID == away.PID
		*now = now.Add(3 * time.Second)
		a.fuseToolsTick(front)
		return a.hudText
	}
	if s := tick(here); s != "" {
		t.Fatal("在最前面时不说", s)
	}
	if s := tick(macos.FrontApp{PID: a.sys.SelfPID()}); s != "" {
		t.Fatal("点进 Toskr 不算切走", s)
	}
	if s := tick(away); s != "已暂停监听 · 切回 Claude 继续" {
		t.Fatal("第一次切走应说", s)
	}
	tick(here)
	if s := tick(away); s != "" {
		t.Fatal("之后再切不说", s)
	}
	a.fusePauseRule(one)
	fuseActivate(t, a, one.rule, nil)
	tick(here)
	if s := tick(away); s == "" {
		t.Fatal("重新启用后应再说一次")
	}
}

// 动作失败：右栏收着时弹气泡，10 秒内一次；按顺序让开的不算失败、不弹。
func TestFuseActionFailHUD(t *testing.T) {
	a, _, now := fuseToolsFixture(t)
	f := a.fuse
	r := fuseActivate(t, a, ruleAt("", "构建", fuseCopy, .1), nil)
	r.primed = true
	hit := func(b *fuseActionBatch) string {
		a.hudText = ""
		a.fuseMatchBatch(r, []string{"构建完成 私密内容"}, b)
		return a.hudText
	}
	a.sys = fuseRejectedCopy{}
	if s := hit(&fuseActionBatch{}); s != "" || !r.pending.failed {
		t.Fatal("右栏开着时卡片就在眼前，不弹", s)
	}
	a.fuseSetOpen(false)
	if s := hit(&fuseActionBatch{}); s != "没复制成 · 请检查剪贴板" || a.hudKind != "warn" || a.hudAct == nil {
		t.Fatal("应弹失败气泡", s)
	}
	if s := hit(&fuseActionBatch{}); s != "" {
		t.Fatal("10 秒内只弹一次", s)
	}
	*now = now.Add(fuseHitHUDGap + time.Second)
	if s := hit(&fuseActionBatch{copied: true}); s != "" || r.pending.failed || r.event.failed || r.pending.result != "前一条已复制，这条没覆盖" {
		t.Fatal("让开的不算失败", s, r.pending.result)
	}
	if st := f.ruleState(tokens{}, r); st.label != "没覆盖" {
		t.Fatal(st.label)
	}
	for in, want := range map[string]string{
		"未能复制，请检查剪贴板": "请检查剪贴板", "未能保存笔记": "", "文字位置不可用，未高亮": "文字位置不可用",
		"窗口忙，已停止。请重新启用。": "窗口忙，已停止。请重新启用", "30 秒内未匹配，已停止": "30 秒内未匹配", "未找到输入框，已停止": "未找到输入框",
	} {
		if got := fuseFailWhy(in); got != want {
			t.Errorf("%q → %q，要 %q", in, got, want)
		}
	}
}

// 手机推送失败：连着失败只弹第一次，成功一次后重新计；设备那行换成「上次推送失败」。
func TestBarkPushFailHUD(t *testing.T) {
	a, _, _ := fuseToolsFixture(t)
	said := func(failed bool) string {
		a.hudText = ""
		a.barkPushed(failed)
		return a.hudText
	}
	if s := said(true); s != "手机推送没发出 · 请检查网络与服务" || a.hudAct == nil {
		t.Fatal(s)
	}
	if said(true) != "" || said(false) != "" || a.bark.pushFailed || said(true) == "" || !a.bark.pushFailed {
		t.Fatal("连着失败只弹第一次，成功后重新计")
	}
}

// 采用试跑的顺序：只换这一组占着的位置，别的规则不动；能撤销；「还原」回到打开时的顺序。
func TestFuseGroupTrialAdopt(t *testing.T) {
	a, tt, _ := fuseToolsFixture(t)
	st := a.store.Settings()
	x, y, z := ruleAt("a", "构建", fuseCopy, .1), ruleAt("b", "别处", fuseCopy, .6), ruleAt("c", "构建通过", fuseCopy, .1)
	for _, r := range []*store.FusionRule{&x, &y, &z} {
		r.Bundle = a.fuse.cur.Bundle
	}
	st.FusionRules = []store.FusionRule{x, y, z}
	if err := a.store.SetSettings(st); err != nil {
		t.Fatal(err)
	}
	order := func() string { return strings.Join(ruleIDs(a.store.Settings().FusionRules), "") }
	tt.SetSize(327, 560)
	toolsClick(t, tt, "一起试跑")
	if tt.HasText("采用这个顺序") {
		t.Fatal("没调过顺序不出操作条")
	}
	toolsClick(t, tt, "试跑时下移")
	flowShot(t, tt, "trial-adopt")
	toolsClick(t, tt, "还原")
	if tt.HasText("采用这个顺序") || !slices.Equal(ruleIDs(a.fuse.tools.groupTrial.rules), []string{"a", "c"}) {
		t.Fatal("应还原")
	}
	toolsClick(t, tt, "试跑时下移")
	toolsClick(t, tt, "采用这个顺序")
	if order() != "cba" || a.fuse.tools.groupTrial != nil || a.hudText != "已调整顺序" {
		t.Fatal(order(), a.hudText)
	}
	a.hudUndo()
	if order() != "abc" {
		t.Fatal("撤销", order())
	}
}

// 规则行：连着 5 次没读到文字时写出来，读到就消失；悬停出「最近判断」；靠截图读的才标紫点说明。
func TestFuseRuleRowWhy(t *testing.T) {
	a, tt, _ := fuseToolsFixture(t)
	r := fuseActivate(t, a, ruleAt("", "构建", fuseCopy, .1), nil)
	r.primed = true
	for range 3 {
		r.noteDecision(decisionEmpty)
	}
	r.noteDecision(decisionFront)
	r.noteDecision(decisionEmpty)
	tt.Frame()
	if tt.HasText("框里没读到文字") {
		t.Fatal("还不到 5 次")
	}
	r.noteDecision(decisionEmpty)
	tt.SetSize(327, 560)
	tt.Frame()
	if _, on := tt.Find("最近判断"); on || !tt.HasText("框里没读到文字") {
		t.Fatal("满 5 次应写出来", tt.Texts())
	}
	r.ocr = true
	at, _ := tt.Find("构建")
	tt.Move(at.X+20, at.Y+8)
	flowShot(t, tt, "rule-why")
	toolsClick(t, tt, "最近判断")
	if !r.showDecisions || !tt.HasText("未读到文字") {
		t.Fatal("应展开判断", tt.Texts())
	}
	r.noteDecision(decisionMiss)
	if r.readsNothing() || !r.scanning() {
		t.Fatal("读到文字后应消失")
	}
	r.issue = "读取中断"
	if r.scanning() {
		t.Fatal("读不了的时候没有在截图")
	}
}

// 失败卡：先给「修改规则」；只跑一遍的先给「再运行」。
func TestFuseFailedCard(t *testing.T) {
	a, tt, _ := fuseToolsFixture(t)
	tt.SetSize(327, 560)
	r := fuseActivate(t, a, ruleAt("", "构建", fuseCopy, .1), nil)
	r.primed = true
	a.sys = fuseRejectedCopy{}
	a.fuseMatchBatch(r, []string{"构建完成"}, &fuseActionBatch{})
	tt.Frame()
	flowShot(t, tt, "failed-card")
	read, _ := tt.Find("标为已读")
	fix, ok := tt.Find("修改规则")
	if !ok || fix.X < read.X || tt.HasText("再运行") {
		t.Fatal("主按钮应是修改规则", tt.Texts())
	}
	toolsClick(t, tt, "修改规则")
	if a.fuse.tools.edit == nil || a.fuse.tools.edit.ID != r.rule.ID {
		t.Fatal("应打开这条规则")
	}
	if !tt.HasText("窗口在最前面时才监听") {
		t.Fatal("编辑器应写明什么时候监听", tt.Texts())
	}
}

func TestFuseFailedCardOnce(t *testing.T) {
	a, tt, _, _, _ := webFixture(t)
	tt.SetSize(327, 660)
	r := fuseActivate(t, a, testWebRule(fuseWebClick), nil)
	a.fuse.tools.stopFlow(r.flow, "窗口忙，已停止。请重新启用。")
	tt.Frame()
	flowShot(t, tt, "failed-once")
	again, ok := tt.Find("再运行")
	fix, ok2 := tt.Find("修改规则")
	if !ok || !ok2 || again.X < fix.X {
		t.Fatal("主按钮应是再运行", tt.Texts())
	}
	toolsClick(t, tt, "再运行")
	if now := a.fuse.tools.runs[r.rule.ID]; now == nil || now == r || now.flow.stopped.Load() {
		t.Fatal("应重新启用")
	}
}

// 「命中后执行」右边写明当前结果。
func TestFuseActionSummary(t *testing.T) {
	a, tt, _ := fuseToolsFixture(t)
	tt.SetSize(327, 560)
	r := ruleAt("", "构建", "", .1)
	a.fuseRuleEdit(r)
	tt.Frame()
	if !tt.HasText("仅提醒") {
		t.Fatal(tt.Texts())
	}
	flowShot(t, tt, "action-none")
	a.fuse.tools.edit.Action = fuseReveal
	tt.Frame()
	if tt.HasText("仅提醒") || !tt.HasText("展开右栏") {
		t.Fatal(tt.Texts())
	}
	a.fuse.tools.edit.Action = fuseCopy
	tt.Frame()
	if tt.HasText("仅提醒") || tt.HasText("展开右栏") {
		t.Fatal("格子高亮已经说明", tt.Texts())
	}
}
