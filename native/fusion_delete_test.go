package main

import (
	"errors"
	"reflect"
	"testing"

	"github.com/toskr/native/internal/store"
)

func saveDeleteStep(t *testing.T, a *app, id, next string) store.FusionRule {
	t.Helper()
	r := actionArea()
	r.Bundle, r.ID, r.Next = a.fuse.cur.Bundle, id, next
	r.Pattern, r.Regex, r.Action = id, false, fuseHighlight
	saved, err := a.store.SaveFusionRule(r, nil)
	if err != nil {
		t.Fatal(err)
	}
	return saved
}

func TestFuseDeleteStrategyFromLastStep(t *testing.T) {
	a, tt, _ := fuseToolsFixture(t)
	tt.SetSize(320, 570)
	u := &a.fuse.tools
	notes := a.store.Notes()
	last := saveDeleteStep(t, a, "p2", "")
	first := saveDeleteStep(t, a, "P1", last.ID)
	keep := saveDeleteStep(t, a, "同区独立规则", "")
	a.fuseRuleEdit(last)
	a.fuseStartPlan()
	a.fuseLinkSteps(first.ID)
	if u.feedback == "" {
		t.Fatal("应拒绝反向关联")
	}
	toolsClick(t, tt, "删除规则")
	if u.feedback != "" || !tt.HasText("整条规则") || !tt.HasText("P1 → p2") {
		t.Fatal(tt.Texts())
	}
	flowShot(t, tt, "delete-flow")
	toolsClick(t, tt, "确认删除")
	if got := a.store.Settings().FusionRules; len(got) != 1 || got[0].ID != keep.ID || u.edit != nil {
		t.Fatalf("从末步确认后仍有 %d 条规则，编辑器关闭=%v，提示=%q", len(got), u.edit == nil, u.feedback)
	}
	if !reflect.DeepEqual(notes, a.store.Notes()) {
		t.Fatal("原笔记被改动")
	}
}

func TestFuseDeleteRunningStrategy(t *testing.T) {
	a, tt, _ := fuseToolsFixture(t)
	last := saveDeleteStep(t, a, "p2", "")
	first := saveDeleteStep(t, a, "P1", last.ID)
	a.fuseResumeRule(first)
	u := &a.fuse.tools
	q := u.runs[first.ID].flow
	a.fuseEditRunStep(q.steps[1])
	toolsClick(t, tt, "删除规则")
	toolsClick(t, tt, "取消")
	if len(a.store.Settings().FusionRules) != 2 || q.stopped.Load() {
		t.Fatal("取消改动了策略")
	}
	toolsClick(t, tt, "删除规则")
	a.store.SetHold(errors.New("只读"))
	toolsClick(t, tt, "确认删除")
	if len(a.store.Settings().FusionRules) != 2 || q.stopped.Load() || u.edit == nil {
		t.Fatal("写入失败时不应改变监听")
	}
	a.store.SetHold(nil)
	toolsClick(t, tt, "确认删除")
	if len(a.store.Settings().FusionRules) != 0 || !q.stopped.Load() || len(u.runs) != 0 {
		t.Fatal("未停止整个流程")
	}
}

func TestFuseDeleteOneStep(t *testing.T) {
	for _, tc := range []struct {
		step       int
		head, tail string
	}{{0, "P2", "P3"}, {1, "P1", "P3"}, {2, "P1", "P2"}} {
		t.Run(itoa(tc.step+1), func(t *testing.T) {
			a, tt, _ := fuseToolsFixture(t)
			tt.SetSize(320, 570)
			f := a.fuse
			last := saveDeleteStep(t, a, "P3", "")
			mid := saveDeleteStep(t, a, "P2", last.ID)
			first := saveDeleteStep(t, a, "P1", mid.ID)
			f.cur.pausedRules = map[string]fusePaused{first.ID: {rule: first}, mid.ID: {rule: mid}, last.ID: {rule: last}}
			a.fuseRuleEdit(first)
			a.fusePlanSelect(tc.step)
			toolsClick(t, tt, "删除规则")
			toolsClick(t, tt, "仅此步骤")
			if tc.step == 1 {
				if !tt.HasText("删除后连接 P1 → P3") {
					t.Fatal(tt.Texts())
				}
				flowShot(t, tt, "delete-step")
			}
			toolsClick(t, tt, "确认删除")
			if err := a.store.Flush(); err != nil {
				t.Fatal(err)
			}
			if err := a.store.ReloadFromDisk(); err != nil {
				t.Fatal(err)
			}
			saved := a.store.Settings().FusionRules
			if len(saved) != 2 || saved[0].ID != tc.tail || saved[1].ID != tc.head || saved[1].Next != tc.tail || len(f.tools.runs) != 0 {
				t.Fatal(saved)
			}
			for id, p := range f.cur.pausedRules {
				if id != tc.head && id != tc.tail || id == tc.head && p.rule.Next != tc.tail {
					t.Fatal("暂停快照仍引用已删除的步骤")
				}
			}
			a.fuseResumeRule(saved[1])
			if r := f.tools.runs[tc.head]; r == nil || r.flow == nil || len(r.flow.steps) != 2 || r.flow.steps[1].rule.ID != tc.tail {
				t.Fatal("剩余步骤未正确串联")
			}
		})
	}
}

func TestFuseDeleteSharedSteps(t *testing.T) {
	a, tt, _ := fuseToolsFixture(t)
	tt.SetSize(320, 570)
	end := saveDeleteStep(t, a, "尾步", "")
	shared := saveDeleteStep(t, a, "共用", end.ID)
	first := saveDeleteStep(t, a, "策略 A", shared.ID)
	second := saveDeleteStep(t, a, "策略 B", shared.ID)
	a.fuseRuleEdit(end)
	toolsClick(t, tt, "删除规则")
	if tt.HasText("确认删除") || !tt.HasText("请从规则的第一步删除") {
		t.Fatal("共用步骤不能自动选择所属策略")
	}
	flowShot(t, tt, "delete-choose")
	toolsClick(t, tt, "返回列表")
	if a.fuse.tools.edit != nil {
		t.Fatal("未返回列表")
	}
	a.fuseRuleEdit(first)
	toolsClick(t, tt, "删除规则")
	if !tt.HasText("删除 1 步，共用步骤和笔记将保留。") {
		t.Fatal(tt.Texts())
	}
	flowShot(t, tt, "delete-shared")
	toolsClick(t, tt, "确认删除")
	if !reflect.DeepEqual(a.store.Settings().FusionRules, []store.FusionRule{end, shared, second}) {
		t.Fatal("删掉了共用步骤或其它入口")
	}
	a.fuseResumeRule(second)
	if q := a.fuse.tools.runs[second.ID].flow; len(q.steps) != 3 {
		t.Fatal(q)
	}
}

func TestFuseDeleteSavedOnly(t *testing.T) {
	a, tt, _ := fuseToolsFixture(t)
	u := &a.fuse.tools
	last := saveDeleteStep(t, a, "p2", "")
	first := saveDeleteStep(t, a, "P1", last.ID)
	extra := saveDeleteStep(t, a, "另一个已存规则", "")
	a.fuseRuleEdit(first)
	a.fuseLinkSteps(extra.ID)
	u.plan[2], u.plan[0] = u.plan[0], u.plan[2]
	toolsClick(t, tt, "删除规则")
	saveDeleteStep(t, a, "另一个入口", last.ID)
	toolsClick(t, tt, "确认删除")
	if len(a.store.Settings().FusionRules) != 4 || u.edit == nil {
		t.Fatal("范围已变仍删除了策略")
	}
	toolsClick(t, tt, "取消")
	toolsClick(t, tt, "删除规则")
	toolsClick(t, tt, "确认删除")
	saved := a.store.Settings().FusionRules
	if len(saved) != 3 || saved[0].ID != last.ID || saved[1].ID != extra.ID {
		t.Fatal(saved)
	}
}

func TestFuseDeleteWatch(t *testing.T) {
	a, _, _ := fuseToolsFixture(t)
	first := saveDeleteStep(t, a, "首步", "")
	step := saveDeleteStep(t, a, "终端", "")
	step.Pane = herdrTestID
	first.Next = step.ID
	for _, r := range []store.FusionRule{first, step} {
		if _, err := a.store.SaveFusionRule(r, nil); err != nil {
			t.Fatal(err)
		}
	}
	u := &a.fuse.tools
	q := &fuseSequence{}
	u.runs = map[string]*fuseRunState{}
	for _, r := range []store.FusionRule{first, step} {
		run := &fuseRunState{rule: r, source: a.fuse.cur, flow: q}
		q.steps = append(q.steps, run)
		u.runs[r.ID] = run
	}
	closed := false
	u.watches = map[string]*herdrWatch{step.Pane: {cancel: func() { closed = true }}}
	a.fuseRuleEdit(first)
	a.fuseAskDelete()
	if err := a.fuseDeleteRule(first.ID); err != nil || !closed || len(u.watches) > 0 {
		t.Fatal(err, closed)
	}
}

func TestFuseDeleteBackLink(t *testing.T) {
	a, tt, _ := fuseToolsFixture(t)
	tt.SetSize(320, 900)
	last := saveDeleteStep(t, a, "P3", "")
	mid := saveDeleteStep(t, a, "P2", last.ID)
	saveDeleteStep(t, a, "P1", mid.ID)
	a.fuseRuleEdit(last)
	tt.Frame()
	if tt.HasText("不关联下一步") {
		t.Fatal("上游步骤不应出现在下一步选项中")
	}
	saveDeleteStep(t, a, "独立", "")
	toolsClick(t, tt, "不关联下一步")
	if err := tt.ChooseMenuItem("独立"); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	if len(a.fuse.tools.plan) != 2 {
		t.Fatal("独立规则应可关联")
	}
}

func TestFuseDeleteInvalidLink(t *testing.T) {
	for _, next := range []string{"missing", "P1", "P2"} {
		t.Run(next, func(t *testing.T) {
			a, tt, _ := fuseToolsFixture(t)
			first := saveDeleteStep(t, a, "P1", next)
			if next == "P2" {
				saveDeleteStep(t, a, "P2", first.ID)
			}
			a.fuseRuleEdit(first)
			toolsClick(t, tt, "删除规则")
			toolsClick(t, tt, "确认删除")
			if len(a.store.Settings().FusionRules) > 0 {
				t.Fatal("应允许清理断链或孤立环")
			}
		})
	}
}
