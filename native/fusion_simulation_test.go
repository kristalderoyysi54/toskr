package main

import (
	"bytes"
	"strings"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/toskr/native/internal/store"
)

func TestFuseSimulationUI(t *testing.T) {
	a, tt, _, d, clicks := webFixture(t)
	tt.SetSize(327, 550)
	u := &a.fuse.tools
	first := testWebRule(fuseWebClick)
	first.Pattern, first.Regex = "任务就绪", false
	a.fuseRuleEdit(first)
	a.fuseTrialLine(first, "任务就绪")
	a.fusePlanAdd()
	*u.edit = testWebRule(fuseWebSend)
	u.edit.Confirm, u.edit.Success, u.edit.Failure = true, "发布成功", "失败"
	u.edit.WaitSeconds = 125
	a.fusePlanAdd()
	u.edit.Action, u.edit.Section, u.edit.Param, u.edit.Change = fuseSave, store.SectionInbox, "确认发布", true
	notes := len(a.store.Notes())
	toolsClick(t, tt, "整条试跑")
	if tt.HasText("仅保存") || tt.HasText("启用一次") || !tt.HasText("开始模拟") {
		t.Fatal(tt.Texts())
	}
	toolsClick(t, tt, "第 2 步样例")
	tt.Type("构建成功 #128")
	toolsClick(t, tt, "第 2 步回执")
	tt.Type("发布成功")
	toolsClick(t, tt, "开始模拟")
	if !tt.HasText("全部通过") || !tt.HasText("请检查构建 128") {
		t.Fatal(tt.Texts())
	}
	tt.Move(319, 42)
	flowShot(t, tt, "sim-pass")
	toolsClick(t, tt, "第 2 步回执")
	tt.Type(" 失败")
	tt.Frame()
	if tt.HasText("全部通过") {
		t.Fatal("改动样例后仍显示旧结果")
	}
	toolsClick(t, tt, "开始模拟")
	if !tt.HasText("未试跑") || !tt.HasText("回执失败") {
		t.Fatal("失败提示优先，后续步骤应停止", tt.Texts())
	}
	tt.SetSize(327, 490)
	flowShot(t, tt, "sim-fail")
	tt.SetSize(327, 550)
	flowShot(t, tt, "sim-issue")
	defer langEN.Store(langEN.Load())
	langEN.Store(true)
	toolsClick(t, tt, "Run again")
	flowShot(t, tt, "sim-en")
	langEN.Store(false)
	tt.SetSize(327, 490)
	toolsClick(t, tt, "修改第 2 步")
	if u.planIndex() != 1 || !tt.HasText("启用一次") {
		t.Fatal("未定位到中断步骤", tt.Texts())
	}
	flowShot(t, tt, "sim-edit")
	toolsClick(t, tt, "整条试跑")
	tt.Key(0, ui.KeyEscape)
	tt.Frame()
	if u.planIndex() != 1 || len(u.plan) != 3 || !tt.HasText("整条试跑") {
		t.Fatal("返回应保留草稿", tt.Texts())
	}
	if *clicks != 0 || d.enters != 0 || d.clip != "原剪贴板" || len(u.history) != 0 || len(u.runs) != 0 || len(a.store.Notes()) != notes || len(a.store.Settings().FusionRules) != 0 {
		t.Fatal("模拟产生了真实副作用")
	}
}

func TestFuseStepWaitUI(t *testing.T) {
	a, tt, now, _, _ := webFixture(t)
	tt.SetSize(327, 720)
	u := &a.fuse.tools
	a.fuseRuleEdit(testWebRule(fuseWebClick))
	a.fusePlanAdd()
	u.edit.Pattern = "构建完成"
	toolsClick(t, tt, "最长等待秒数")
	tt.Type("125")
	tt.Frame()
	toolsClick(t, tt, "编辑步骤 1")
	toolsClick(t, tt, "最长等待秒数")
	tt.Type("8")
	tt.Frame()
	toolsClick(t, tt, "仅保存")
	saved := a.store.Settings().FusionRules
	if len(saved) != 2 {
		t.Fatal(tt.Texts())
	}
	if err := a.store.Flush(); err != nil {
		t.Fatal(err)
	}
	reopened, err := store.OpenDir(a.store.Dir(), bytes.Repeat([]byte{1}, 32))
	if err != nil {
		t.Fatal(err)
	}
	stored := reopened.Settings().FusionRules
	if len(stored) != 2 || stored[0].WaitSeconds != 8 || stored[1].WaitSeconds != 125 {
		t.Fatal("等待时限未落盘", stored)
	}
	a.fuseRuleEdit(saved[0])
	toolsClick(t, tt, "编辑步骤 2")
	tt.Move(317, 44)
	flowShot(t, tt, "wait-editor")
	toolsClick(t, tt, "启用一次")
	q := u.runs[saved[0].ID].flow
	if q.until.Sub(*now) != 8*time.Second {
		t.Fatal("首步未使用自定义秒数", q.until)
	}
	a.fuseConsider(q.steps[0], "构建成功 #78")
	if q.index != 1 || q.until.Sub(*now) != 125*time.Second {
		t.Fatal("第二步计时不正确", q.index, q.until)
	}
	*now = q.until.Add(-time.Nanosecond)
	if a.flowExpired(q) {
		t.Fatal("提前停止")
	}
	*now = q.until
	if !a.flowExpired(q) || !strings.Contains(q.steps[1].pending.result, "125") || q.steps[1].event.elapsed != 125*time.Second {
		t.Fatal("超时信息、耗时或边界错误", q.steps[1].event)
	}
}

func TestFuseStepWaitInvalidAndReset(t *testing.T) {
	a, tt, _, _, _ := webFixture(t)
	u := &a.fuse.tools
	a.fuseRuleEdit(testWebRule(fuseWebClick))
	a.fusePlanAdd()
	u.edit.Pattern = "结束"
	for _, v := range []string{"-1", "1.5", "0", "86401", "过长"} {
		toolsClick(t, tt, "最长等待秒数")
		tt.Key(ui.Cmd, ui.KeyA)
		tt.Type(v)
		tt.Frame()
		toolsClick(t, tt, "启用一次")
		if len(u.runs) > 0 || len(a.store.Settings().FusionRules) > 0 || !tt.HasText(fuseWaitIssue()) {
			t.Fatal(v, tt.Texts())
		}
	}
	toolsClick(t, tt, "默认")
	toolsClick(t, tt, "最长等待秒数")
	tt.Type("83")
	tt.Frame()
	if u.edit.WaitSeconds != 83 {
		t.Fatal(u.edit.WaitSeconds)
	}
	tt.Key(ui.Cmd, ui.KeyA)
	tt.Key(0, ui.KeyBackspace)
	tt.Frame()
	if u.edit.WaitSeconds != 0 {
		t.Fatal("删除未重置秒数", u.edit.WaitSeconds)
	}
	toolsClick(t, tt, "启用一次")
	q := u.runs[a.store.Settings().FusionRules[0].ID].flow
	if !q.until.IsZero() || fuseStepWait(q.steps[1].rule) != time.Minute {
		t.Fatal("旧规则期限变化")
	}
}

func TestFuseStepWaitReceipt(t *testing.T) {
	a, _, now, d, clicks := webFixture(t)
	rule := testWebRule(fuseWebSend)
	rule.WaitSeconds, rule.Confirm, rule.Success = 9, true, "成功"
	r := fuseActivate(t, a, rule, nil)
	r.receipt.read.primed = true
	*now = now.Add(8 * time.Second)
	a.fuseConsider(r, "构建成功 #128")
	if !r.waitingResult() || r.flow.until.Sub(*now) != 9*time.Second || d.enters != 1 {
		t.Fatal("回执没有独立计时", r.pending)
	}
	*now = r.flow.until
	a.fuse.tools.next = now.Add(15 * time.Second)
	a.fuseToolsTick(d.front)
	if !r.flow.stopped.Load() || !strings.Contains(r.event.status, "9 秒") || !r.event.failed || d.enters != 1 || *clicks != 1 {
		t.Fatal("回执超时未停止或重试了", r.event)
	}
	a.fuseResumeRule(r.rule)
	q := a.fuse.tools.runs[r.rule.ID].flow
	if q.until.Sub(*now) != 9*time.Second {
		t.Fatal("重新启用未重置期限")
	}
	*now = q.until
	a.fuseConsider(q.steps[0], "构建成功 #132")
	if !q.stopped.Load() || d.enters != 1 || *clicks != 1 {
		t.Fatal("过期后执行了动作")
	}
}

func TestFuseSimulationGuards(t *testing.T) {
	a, _, _, d, clicks := webFixture(t)
	u := &a.fuse.tools
	a.fuseRuleEdit(testWebRule(fuseWebSend))
	a.fusePlanAdd()
	*u.edit = testWebRule(fuseWebClick)
	u.plan[1].sample = "构建成功 #47"
	check := func(n int, issue string) {
		t.Helper()
		out := a.fuseSimulate()
		if len(out) != n || (issue == "" && out[n-1].issue != "") || (issue != "" && !strings.Contains(out[n-1].issue, issue)) {
			t.Fatalf("预期第%d步 %q，实际 %+v", n, issue, out)
		}
	}
	check(1, "缺少样例")
	u.plan[0].sample = "失败"
	check(1, "未命中")
	u.plan[0].sample = "构建成功 #38"
	check(2, "")
	u.edit.Web.Origin = "https://other.test"
	check(2, "同一网站")
	u.edit.Web = store.FusionWebTarget{}
	check(2, "目标")
	u.edit.Action, u.edit.Change, u.plan[1].unchanged = fuseCopy, true, true
	u.edit.Param = "等待复制"
	check(2, "画面未变化")
	u.plan[1].unchanged = false
	check(2, "")
	u.plan[0].rule.Pattern = "构建成功(可选)?"
	check(1, "未提取到内容")
	u.plan[0].rule.Param = "提取 \\2"
	check(1, "捕获组")
	st := a.store.Settings()
	st.FirewallCustomFields = []string{"customer_id"}
	st.AliasEntities = []store.AliasEntity{{OriginalText: "甲公司", Placeholder: "[ORG_01]"}}
	if err := a.store.SetSettings(st); err != nil {
		t.Fatal(err)
	}
	u.plan[0].rule.Param = "交给甲公司"
	if out := a.fuseSimulate(); out[0].value != "交给[ORG_01]" {
		t.Fatal(out)
	}
	u.plan[0].rule.Param = "customer_id=4487163"
	check(1, "敏感")

	if *clicks != 0 || d.enters != 0 || d.clip != "原剪贴板" || len(u.history) > 0 {
		t.Fatal("不应执行")
	}
}

func TestFuseSimulationReorder(t *testing.T) {
	a, tt, _, _, _ := webFixture(t)
	u := &a.fuse.tools
	tt.SetSize(327, 780)
	start := testWebRule(fuseWebClick)
	start.WaitSeconds = 20
	a.fuseRuleEdit(start)
	a.fusePlanAdd()
	second := u.edit
	second.Pattern, second.Action, second.WaitSeconds = "完成", fuseCopy, 30
	a.fusePlanAdd()
	u.edit.Pattern, u.edit.WaitSeconds = "结束", 45
	u.plan[0].sample, u.plan[1].sample, u.plan[2].sample = "构建成功 #69", "完成", "结束"
	tt.Frame()
	drag(t, tt, "拖动步骤 3", "编辑步骤 2", 0)
	if u.plan[2].rule != second || u.plan[2].sample != "完成" {
		t.Fatal("重排打乱样例")
	}
	trial := a.fuseSimulate()
	if len(trial) != 3 || trial[2].value != "完成" {
		t.Fatal(trial)
	}
	toolsClick(t, tt, "仅保存")
	saved := a.store.Settings().FusionRules
	if len(saved) != 3 || saved[0].WaitSeconds != 20 || saved[1].WaitSeconds != 45 || saved[2].WaitSeconds != 30 {
		t.Fatal(saved)
	}
	a.fuseRuleEdit(saved[0])
	if u.simulation != nil || u.plan[2].sample != "" || u.plan[0].sample != "" {
		t.Fatal("重开后残留样例")
	}
}

func TestFuseStepWaitShared(t *testing.T) {
	a, _, _, _, _ := webFixture(t)
	shared, err := a.store.SaveFusionRule(testWebRule(fuseWebClick), nil)
	if err != nil {
		t.Fatal(err)
	}
	r := testWebRule(fuseWebClick)
	r.Next = shared.ID
	first, err := a.store.SaveFusionRule(r, nil)
	if err != nil {
		t.Fatal(err)
	}
	if _, err = a.store.SaveFusionRule(r, nil); err != nil {
		t.Fatal(err)
	}
	a.fuseRuleEdit(first)
	a.fuse.tools.plan[1].rule.WaitSeconds = 12
	if err := a.fuseCommitPlan(true); err != nil {
		t.Fatal(err)
	}
	saved := a.store.Settings().FusionRules
	if len(saved) != 4 || saved[2].Next != shared.ID || saved[0].WaitSeconds != 0 || saved[1].Next != saved[3].ID || saved[3].WaitSeconds != 12 {
		t.Fatal("共享规则改时限影响另一条流程", saved)
	}
}
