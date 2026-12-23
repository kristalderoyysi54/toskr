package main

import (
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/toskr/native/internal/store"
)

func TestFuseRuleGroups(t *testing.T) {
	a, tt, _ := fuseToolsFixture(t)
	tt.SetSize(327, 670)
	f := a.fuse
	r := actionArea()
	r.Action, r.Param = fuseCopy, "构建 \\1"
	first := fuseActivate(t, a, r, nil)
	first.primed = true
	r.Pattern, r.Regex, r.Action, r.Param = "需要确认", false, "", ""
	r.Area, r.Exclude = store.FusionRect{X: .11, Y: .12, W: .38, H: .32}, nil
	second := fuseActivate(t, a, r, nil)
	a.fusePauseRule(second)
	r = actionArea()
	r.Pattern, r.Regex, r.Action = "编译出错", false, fuseReveal
	last := fuseActivate(t, a, r, nil)
	last.primed = true
	saved := a.store.Settings().FusionRules
	groups := f.ruleGroups(saved)
	if len(groups) != 2 || len(groups[0]) != 2 || groups[0][1].ID != last.rule.ID || groups[1][0].ID != second.rule.ID || saved[1].ID != second.rule.ID {
		t.Fatal("分组不应改变执行顺序", groups)
	}
	for _, change := range []func(*store.FusionRule){
		func(x *store.FusionRule) { x.Exclude = nil },
		func(x *store.FusionRule) { x.Follow = true },
		func(x *store.FusionRule) { x.Area.W += .01 },
	} {
		v := last.rule
		change(&last.rule)
		if len(f.ruleGroups(saved)) != 3 {
			t.Fatal("范围、排除或跟随方式不同被合并")
		}
		last.rule = v
	}
	other := saved[1]
	other.Bundle = egoLite
	if len(f.ruleGroups([]store.FusionRule{other})) != 0 {
		t.Fatal("泄露其他应用的规则")
	}
	tt.Move(318, 50)
	flowShot(t, tt, "rule-groups")
	tt.Frame()
	if !tt.HasText("监听区域 · 2 条") || !tt.HasText("已暂停") || !tt.HasText("正在监听") {
		t.Fatal(tt.Texts())
	}
	toolsClick(t, tt, "暂停")
	if f.tools.runs[first.rule.ID] != nil || f.tools.runs[last.rule.ID] != last {
		t.Fatal("同一区域的暂停操作应独立")
	}
}

func TestFuseTimelineProgress(t *testing.T) {
	a, tt, now, input, clicks := webFixture(t)
	tt.SetSize(327, 740)
	defer langEN.Store(langEN.Load())
	u := &a.fuse.tools
	save := func(pattern, action, next string) store.FusionRule {
		r := actionArea()
		r.Bundle, r.Regex, r.Action, r.Pattern, r.Next = egoLite, false, action, pattern, next
		saved, err := a.store.SaveFusionRule(r, nil)
		if err != nil {
			t.Fatal(err)
		}
		return saved
	}
	end := save("测试通过", fuseReveal, "")
	middle := save("编译完成", fuseCopy, end.ID)
	start := save("任务就绪", "", middle.ID)
	a.fuseResumeRule(start)
	q := u.runs[start.ID].flow
	for _, s := range q.steps {
		s.primed = true
	}
	if !a.fuseConsider(q.steps[0], start.Pattern) || q.index != 1 {
		t.Fatal("流程未推进")
	}
	toolsClick(t, tt, "标为已读")
	if !tt.HasText("执行进度  2 / 3") || !tt.HasText("已执行") || !tt.HasText("等待") {
		t.Fatal(tt.Texts())
	}
	tt.Move(318, 50)
	flowShot(t, tt, "flow-progress")
	*now = now.Add(61 * time.Second)
	if !a.flowExpired(q) {
		t.Fatal("超时未停止")
	}
	toolsClick(t, tt, "标为已读")
	if !tt.HasText("失败") || !tt.HasText("未执行") || !tt.HasText("再运行") {
		t.Fatal("关闭提示后丢失失败状态", tt.Texts())
	}
	tt.Move(318, 50)
	flowShot(t, tt, "flow-failure")
	langEN.Store(true)
	flowShot(t, tt, "flow-en")
	langEN.Store(false)
	toolsClick(t, tt, "失败")
	if len(u.plan) != 3 || u.planIndex() != 1 || u.edit.ID != middle.ID || u.plan[0].rule.ID != start.ID || !tt.HasText("失败") {
		t.Fatal("点失败步骤丢失前序或位置", tt.Texts())
	}
	u.edit.Pattern = ""
	tt.Frame()
	if !tt.HasText("缺条件") {
		t.Fatal(tt.Texts())
	}
	tt.Move(318, 50)
	flowShot(t, tt, "flow-missing")
	toolsClick(t, tt, "返回融合工具")
	if *clicks != 0 || input.enters != 0 || input.clip != "原剪贴板" || len(u.history) != 2 {
		t.Fatal("查看或编辑步骤不得触发动作")
	}
	toolsClick(t, tt, "再运行")
	q = u.runs[start.ID].flow
	if q.index != 0 || q.stopped.Load() || tt.HasText("失败") {
		t.Fatal("重新启用保留了旧状态", tt.Texts())
	}
	toolsClick(t, tt, "暂停")
	if len(u.runs) != 0 || tt.HasText("执行进度  1 / 3") {
		t.Fatal("暂停后仍有在跑的流程")
	}
}

func TestFuseTimelineValidation(t *testing.T) {
	a, tt, _, _, clicks := webFixture(t)
	tt.SetSize(327, 490)
	u := &a.fuse.tools
	a.fuseRuleEdit(testWebRule(fuseWebClick))
	a.fusePlanAdd()
	*u.edit = testWebRule(fuseWebSend)
	u.edit.Web = store.FusionWebTarget{}
	a.fusePlanAdd()
	u.edit.Pattern = "已收到回复"
	u.plan[0].rule.Pattern, u.plan[0].rule.Regex = "构建完成", false
	tt.Frame()
	if !tt.HasText("缺目标") {
		t.Fatal(tt.Texts())
	}
	toolsClick(t, tt, "仅保存")
	if u.planIndex() != 1 || !tt.HasText("选取输入框或地址栏") {
		t.Fatal(tt.Texts())
	}
	tt.Move(318, 50)
	flowShot(t, tt, "flow-target")
	*u.edit = testWebRule(fuseWebSend)
	u.edit.Web.Origin = "https://other.test"
	if got := a.fusePlanIssues(); got[1] == "" || got[0] != "" || got[2] != "" {
		t.Fatal(got)
	}
	u.edit.Web.Origin = "https://example.test"
	if !slices.Equal(a.fusePlanIssues(), []string{"", "", ""}) || *clicks != 0 {
		t.Fatal("补齐配置后不应残留警示或触发动作")
	}
}

func TestFuseTimelineResult(t *testing.T) {
	a, tt, _, _, clicks := webFixture(t)
	r := testWebRule(fuseWebClick)
	r.Confirm, r.Success = true, "已提交"
	a.fuseRuleEdit(r)
	a.fusePlanAdd()
	u := &a.fuse.tools
	u.edit.Pattern = "任务完成"
	if err := a.fuseCommitPlan(false); err != nil {
		t.Fatal(err)
	}
	q := u.runs[a.store.Settings().FusionRules[0].ID].flow
	first := q.steps[0]
	first.primed, first.receipt.read.primed = true, true
	a.fuseConsider(first, "构建成功 #123")
	tt.Frame()
	if *clicks != 1 || !tt.HasText("等结果") || q.index != 0 {
		t.Fatal("应先确认回执", tt.Texts())
	}
	a.fuseFinishResult(first, &fuseActionBatch{}, false, "已提交")
	a.fuseConsider(q.steps[1], "任务完成")
	tt.Frame()
	if !q.stopped.Load() || !tt.HasText("已完成") || *clicks != 1 {
		t.Fatal("结束状态或执行次数错误", tt.Texts())
	}
	// 融3：跑完的不再画「在监听」的绿点，行首是对勾，悬停说明要再运行
	for i, st := range q.steps {
		if !strings.Contains(st.doneTip(), "再运行才会继续监听") {
			t.Fatalf("第 %d 步 %q", i+1, st.doneTip())
		}
	}
	if (&fuseRunState{}).doneTip() != "" {
		t.Fatal("在监听的照旧画圆点")
	}
	flowShot(t, tt, "rule-done")
}
