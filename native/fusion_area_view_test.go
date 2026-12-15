package main

import (
	"testing"

	"github.com/egoist/mygo/ui"
)

func TestFuseAreaEditorLayout(t *testing.T) {
	a, tt, _, _, clicks := webFixture(t)
	tt.SetSize(327, 490)
	rule := actionArea()
	rule.Pattern, rule.Regex = "FAIL", false
	a.fuseRuleEdit(rule)
	u := &a.fuse.tools
	u.startSample(a.fuse.cur)
	u.sample.run.primed = true
	u.sample.lines = []string{"准备编译", "检查依赖", "FAIL 1"}
	tt.Frame()
	flowShot(t, tt, "area-small")
	visible := func(label string) ui.Rect {
		t.Helper()
		r, ok := tt.Find(label)
		if !ok || r.X < 0 || r.Y < 0 || r.X+r.W > 327 || r.Y+r.H > 490 {
			t.Fatalf("%s 不在首屏 %+v", label, r)
		}
		return r
	}
	action, footer := visible("网页"), visible("开始监听")
	if action.Y+action.H >= footer.Y || tt.HasText("输入一行样例试跑") {
		t.Fatal("三行预览挤出了常用动作，或试跑未收起")
	}
	toolsClick(t, tt, "关闭预览")
	toolsClick(t, tt, "试跑")
	tt.Type("FAIL 1")
	tt.Frame()
	if u.example != "FAIL 1" || u.edit.Pattern != rule.Pattern {
		t.Fatal("展开时未聚焦试跑输入框", u.example, u.edit.Pattern)
	}
	toolsClick(t, tt, "试跑")
	if len(u.trial.ranges) == 0 || *clicks != 0 || len(u.runs) != 0 {
		t.Fatal("试跑应只预览结果", u.feedback)
	}
	toolsClick(t, tt, "清除并收起试跑")
	if u.example != "" || u.trialOpen || u.feedback != "" || u.edit.Pattern != rule.Pattern {
		t.Fatal("收起时应只清理样例与反馈")
	}
	toolsClick(t, tt, "网页")
	visible("选取网页目标")
	toolsClick(t, tt, "试跑")
	a.fusePlanAdd()
	if u.trialOpen {
		t.Fatal("步骤间误用了试跑状态")
	}
	a.fuseRuleEdit(testWebRule(fuseWebSend))
	tt.SetSize(327, 740)
	en := langEN.Load()
	defer langEN.Store(en)
	langEN.Store(true)
	tt.Frame()
	flowShot(t, tt, "area-en")
	if !tt.HasText("Watch area") || !tt.HasText("On match") || !tt.HasText("Enable once") {
		t.Fatal(tt.Texts())
	}
}
