package main

import (
	"slices"
	"strings"
	"testing"

	"github.com/egoist/mygo"
	"github.com/egoist/mygo/ui"
	"github.com/toskr/native/internal/macos"
	"github.com/toskr/native/internal/shot"
)

func testOttyTarget() macos.FusionWebTarget {
	return macos.FusionWebTarget{Origin: "otty", Role: "pane", Label: "p_12345678", Page: strings.Repeat("a", 64)}
}

func TestFuseOttyTemplate(t *testing.T) {
	a, _, _ := fuseToolsFixture(t)
	r := fuseExamples(fuseOtty)[0].rule
	r.Pattern, r.AfterKey = "^(.+)$", ""
	re, _ := fuseCompile(r)
	for _, x := range []struct{ param, line, want string }{
		{`demo\n`, "abc", `demo\n`}, {`\n`, "abc", `\n`}, {`demo\\n`, "abc", `demo\n`},
		{`\1`, `test\n`, `test\n`}, {"test", "abc", "test"},
		{"a\\nb\\n", "abc", "a\\nb\\n"}, {"dir\\new\\notes", "abc", "dir\\new\\notes"},
	} {
		r.Param = x.param
		v, err := a.fuseRenderParam(r, re, x.line)
		if err != "" || v != x.want {
			t.Fatalf("%q => %q %s", x, v, err)
		}
		if safe, err := a.fuseSafeAction(r, v); err != "" || safe != v {
			t.Fatal(safe, err)
		}
	}
	if ottyEcho("ready", "y") || !ottyEcho("Answer: y", "y") {
		t.Fatal("短回答回显判断错误")
	}
	r.Param, r.AfterKey = `\1`, "enter"
	if _, err := a.fuseRenderParam(r, re, "echo unexpected"); err == "" {
		t.Fatal("不得直接执行屏幕输出")
	}
	r.Param, r.AfterKey = `\1`, ""
	for _, s := range []string{"x\ny", "y\r", "\x1b[A", "x\x03"} {
		if _, err := a.fuseRenderParam(r, re, s); err == "" {
			t.Fatal("接受了控制字符")
		}
	}
}

func TestFuseOttySteps(t *testing.T) {
	a, tt, _, d, clicks := webFixture(t)
	f := a.fuse
	u := &f.tools
	f.cur.Bundle, d.front.BundleID, f.cur.App, f.cur.Title = fuseOtty, fuseOtty, "Otty", "npm init"
	target := testOttyTarget()
	oldPane, oldWrite := currentOttyPane, writeOttyPane
	t.Cleanup(func() { currentOttyPane, writeOttyPane = oldPane, oldWrite })
	var writes []string
	currentOttyPane = func(pid int32, window uint32) (macos.FusionWebTarget, bool) {
		return target, pid == f.cur.PID && window == f.cur.ID
	}
	writeOttyPane = func(id, text string) error {
		if id != target.Label {
			t.Fatal("错误的窗格")
		}
		writes = append(writes, text)
		return nil
	}
	tt.SetSize(320, 690)
	toolsClick(t, tt, "实例")
	flowShot(t, tt, "examples-otty")
	toolsClick(t, tt, "npm init · 连续回答两次")
	if len(u.plan) != 2 || u.edit.Area.W != 0 || !tt.HasText("框选监听区域") {
		t.Fatal(tt.Texts())
	}
	a.fuseApplyArea(&fuseRegionPick{draft: u.edit, frame: f.markBounds(), box: shot.Rect{X: 10, Y: 60, W: 310, H: 200}}, 400, 450)
	if u.edit.Area.W == 0 || u.edit.Area != u.plan[1].rule.Area {
		t.Fatal("应共用首次选区")
	}
	u.stopSample()
	if err := a.fuseCommitPlan(false); err == nil {
		t.Fatal("未绑定不能启动")
	}
	toolsClick(t, tt, "选择写入窗格")
	clickOttyText(t, a)
	if !ottyTarget(macos.FusionWebTarget(u.edit.Web)) || u.edit.Web != u.plan[1].rule.Web {
		t.Fatal("步骤没有共用绑定", tt.Texts())
	}
	tt.SetSize(320, 920)
	flowShot(t, tt, "otty-flow")
	u.plan[1].rule.Web.Page = strings.Repeat("b", 64)
	if a.fusePlanIssues()[1] == "" || a.fuseCommitPlan(false) == nil {
		t.Fatal("同一流程不能跨窗格")
	}
	a.bindOtty(u.edit)
	clickOttyText(t, a)
	if result := a.fuseSimulate(); len(result) != 2 || !strings.Contains(result[1].value, "↵") || len(writes) != 0 {
		t.Fatal(result)
	}
	if err := a.fuseCommitPlan(false); err != nil {
		t.Fatal(err)
	}
	saved := a.store.Settings().FusionRules
	r := u.runs[saved[0].ID]
	q := r.flow
	a.fuseMatchBatch(r, []string{"description："}, &fuseActionBatch{})
	a.fuseMatchBatch(q.steps[1], []string{"entry point: demo"}, &fuseActionBatch{})
	if len(writes) != 1 || q.index != 1 {
		t.Fatal("回显误触发", writes, r.pending)
	}
	a.fuseMatchBatch(q.steps[1], []string{"entry point: (index.js)"}, &fuseActionBatch{})
	if !slices.Equal(writes, []string{"demo\r", "index.js\r"}) || !q.stopped.Load() || d.writes != 0 || d.enters != 0 || *clicks != 0 {
		t.Fatal(writes, d)
	}
	a.fuseResumeRule(saved[0])
	r = u.runs[saved[0].ID]
	target.Label = "p_wrong"
	a.fuseMatchBatch(r, []string{"description:"}, &fuseActionBatch{})
	if !r.flow.stopped.Load() || !r.pending.failed || len(writes) != 2 {
		t.Fatal("切换窗格未停止")
	}
}

// 截图复现：第一步写入缺目标，第二步高亮。核对失败后仍应可编辑。
func TestFuseOttyEditAfterFailure(t *testing.T) {
	a, tt, _, d, _ := webFixture(t)
	f := a.fuse
	u := &f.tools
	f.cur.Bundle, d.front.BundleID, f.cur.App, f.cur.Title = fuseOtty, fuseOtty, "Otty", "终端"
	tt.SetSize(318, 915)
	r := actionArea()
	r.Pattern, r.Regex, r.Action, r.Param = "ls", false, fuseWrite, "123"
	a.fuseRuleEdit(r)
	a.fusePlanAdd()
	u.edit.Pattern, u.edit.Action = "123", fuseHighlight
	a.fusePlanSelect(0)
	old := currentOttyPane
	t.Cleanup(func() { currentOttyPane = old })
	currentOttyPane = func(int32, uint32) (macos.FusionWebTarget, bool) { return macos.FusionWebTarget{}, false }
	flowShot(t, tt, "otty-unbound")
	toolsClick(t, tt, "选择写入窗格")
	if u.checking == nil || !tt.HasText("取消选择") {
		t.Fatal("未进入选择状态", tt.Texts())
	}
	flowShot(t, tt, "otty-picking")
	toolsClick(t, tt, "取消选择")
	if u.checking != nil || u.webIssue != "" {
		t.Fatal("取消后仍在核对")
	}
	toolsClick(t, tt, "选择写入窗格")
	clickOttyText(t, a)
	tt.Frame()
	if u.webIssue == "" {
		t.Fatal("未呈现绑定错误")
	}
	flowShot(t, tt, "otty-failed")
	toolsClick(t, tt, "编辑步骤 2")
	if u.planIndex() != 1 || u.edit.Action != fuseHighlight {
		t.Fatal("绑定失败后无法切换到第 2 步", tt.Texts())
	}
	tt.Move(5, 50)
	flowShot(t, tt, "otty-step2")
	toolsClick(t, tt, "复制")
	toolsClick(t, tt, "编辑步骤 1")
	if u.planIndex() != 0 || u.edit.Param != "123" || u.plan[1].rule.Action != fuseCopy {
		t.Fatal("修改未保留")
	}
	if a.fuseCommitPlan(true) == nil || a.fuseCommitPlan(false) == nil || len(u.runs) > 0 {
		t.Fatal("缺目标不能保存或启用")
	}
	attempts := 0
	currentOttyPane = func(pid int32, id uint32) (macos.FusionWebTarget, bool) {
		attempts++
		return testOttyTarget(), attempts > 1 && pid == f.cur.PID && id == f.cur.ID
	}
	toolsClick(t, tt, "选择写入窗格")
	clickOttyText(t, a)
	if attempts != 2 || !ottyTarget(macos.FusionWebTarget(u.edit.Web)) || u.webIssue != "" {
		t.Fatal("焦点稍后到达未绑定", attempts)
	}
	flowShot(t, tt, "otty-bound")
	toolsClick(t, tt, "编辑步骤 2")
	toolsClick(t, tt, "仅保存")
	saved := a.store.Settings().FusionRules
	if len(saved) != 2 || saved[1].Action != fuseCopy || saved[0].Param != "123" || saved[0].Web.Label != testOttyTarget().Label || len(u.runs) > 0 {
		t.Fatal("保存流程错误", saved)
	}
}

func clickOttyText(t *testing.T, a *app) {
	t.Helper()
	f := a.fuse
	b := f.markBounds()
	old := fuseCursor
	defer func() { fuseCursor = old }()
	fuseCursor = func() mygo.Point { return mygo.Point{X: int(b.X + b.W/2), Y: int(b.Y + b.H/2)} }
	a.blurHide()
	if !f.open || !f.tools.visible {
		t.Fatal("选择窗格时不应收起侧栏")
	}
}

func TestFuseOttyPickCancel(t *testing.T) {
	a, tt, _, d, _ := webFixture(t)
	tt.SetSize(320, 900)
	f := a.fuse
	f.cur.Bundle, d.front.BundleID, f.cur.App = fuseOtty, fuseOtty, "Otty"
	u := &f.tools
	r := actionArea()
	r.Action, r.Param = fuseWrite, "example"
	a.fuseRuleEdit(r)
	a.fusePlanAdd()
	u.edit.Action, u.edit.Pattern = fuseHighlight, "done"
	a.fusePlanSelect(0)
	calls := 0
	old := currentOttyPane
	t.Cleanup(func() { currentOttyPane = old })
	currentOttyPane = func(int32, uint32) (macos.FusionWebTarget, bool) { calls++; return testOttyTarget(), true }
	before := f.inputRegions()
	toolsClick(t, tt, "选择")
	overlay := ui.NewTester(func(c *ui.Context) {
		k := tok(c)
		ui.Box(c).Absolute().Fill().Background(k.card)
		a.fuseMarkView(c, k, f)
	}, f.frame.Width, f.frame.Height)
	overlay.Frame()
	if !overlay.HasText("点击要写入的 Otty 窗格") || !slices.Equal(before, f.inputRegions()) {
		t.Fatal("选取提示不能拦截终端点击")
	}
	flowShot(t, overlay, "otty-stage")
	a.blurHide() // 默认模拟指针在窗口外
	if calls != 0 || u.checking != nil || u.edit.Web.Role != "" {
		t.Fatal("误选窗口外")
	}
	toolsClick(t, tt, "选择写入窗格")
	tt.Key(0, ui.KeyEscape)
	tt.Frame()
	if u.checking != nil || u.edit == nil {
		t.Fatal("Esc 应只取消选择")
	}
	toolsClick(t, tt, "选择写入窗格")
	toolsClick(t, tt, "编辑步骤 2")
	if u.checking != nil || u.planIndex() != 1 || calls != 0 {
		t.Fatal("切步未退出选择")
	}
	toolsClick(t, tt, "编辑步骤 1")
	toolsClick(t, tt, "选择写入窗格")
	var pending func()
	prev := fuseAsync
	fuseAsync = func(job func()) { pending = job }
	clickOttyText(t, a)
	fuseAsync = prev
	toolsClick(t, tt, "编辑步骤 2")
	pending()
	if u.planIndex() != 1 || u.plan[0].rule.Web.Role != "" || u.edit.Web.Role != "" {
		t.Fatal("迟到的结果污染草稿")
	}
	calls = 0
	toolsClick(t, tt, "编辑步骤 1")
	toolsClick(t, tt, "选择写入窗格")
	clickOttyText(t, a)
	toolsClick(t, tt, "重新绑定")
	toolsClick(t, tt, "取消选择")
	if calls != 1 || u.edit.Web.Label != testOttyTarget().Label {
		t.Fatal("取消重绑应保留原目标")
	}
	currentOttyPane = func(int32, uint32) (macos.FusionWebTarget, bool) { return macos.FusionWebTarget{}, false }
	toolsClick(t, tt, "重新绑定")
	clickOttyText(t, a)
	toolsClick(t, tt, "编辑步骤 2")
	if u.planIndex() != 1 || a.fuseCommitPlan(false) == nil {
		t.Fatal("重绑失败不能把旧目标当作新目标")
	}
}
