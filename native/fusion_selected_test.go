package main

import (
	"reflect"
	"slices"
	"strings"
	"testing"

	"github.com/egoist/mygo/ui"
	"github.com/toskr/native/internal/store"
)

func TestFuseOutboxReview(t *testing.T) {
	a, tt, h, _ := fuseTestApp(t, "修复登录模块", "构建日志", "验收步骤")
	sys := &recSys{}
	a.sys = sys
	a.fuseEnterTarget()
	f := a.fuse
	one := f.cur
	fuseAddWin(a, h, 8, 43, "Ghostty", fuseWinB)
	a.fuseEnterTarget()
	two := f.cur
	a.fuseSetOpen(true)
	tt.Frame()
	if err := tt.RightClick("构建日志"); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	if err := tt.ChooseMenuItem("放入待发", "1 · Cursor"); err != nil {
		t.Fatal(err, tt.Menu())
	}
	tt.Frame()
	q := f.tools.outboxFor(one)
	if q == nil || len(q.refs) != 1 || f.cur != two || len(a.pending) != 0 || len(sys.sent()) != 0 {
		t.Fatal("放入待发不应切窗、预检或发送")
	}
	a.fuseQueueFor(one, a.notes)
	a.fuseQueueFor(two, a.notes[:1])
	if len(q.refs) != 3 || len(f.tools.outbox) != 2 {
		t.Fatal("按窗口去重")
	}
	a.fuseToolsOpen(false)
	tt = ui.NewTester(a.panelView, 327, 720)
	tt.Frame()
	flowShot(t, tt, "07-outbox")
	first := q.refs[0]
	toolsClick(t, tt, "下移")
	if q.refs[1] != first {
		t.Fatal("没有调整待发顺序", q.refs)
	}
	toolsClick(t, tt, "切到目标窗口核对")
	if f.cur != one || len(a.pending) > 0 || len(sys.sent()) != 0 {
		t.Fatal("只切窗")
	}
	a.reviewOutbox(q, len(q.refs))
	if len(a.pending) != 3 || a.pending[1].ID != first.id || a.draftTarget.window != one.ID || a.draftTarget.outbox == nil {
		t.Fatalf("待发必须先逐窗核对，pending=%v hud=%q", a.pending, a.hudText)
	}
	a.cancelPending()
	if len(f.tools.outbox) != 2 || a.draftTarget.outbox != nil {
		t.Fatal("取消后应保留待发并解除冻结")
	}
	a.reviewOutbox(q, len(q.refs))
	if err := a.store.Update(first.id, "新的构建日志"); err != nil {
		t.Fatal(err)
	}
	a.pfSubmit()
	a.reviewOutbox(q, len(q.refs))
	if len(a.pending) > 0 || len(sys.sent()) != 0 {
		t.Fatal("源卡变化保护失效")
	}
	a.fuseToolsOpen(false)
	tt.Frame()
	toolsClick(t, tt, "采用新版")
	a.reviewOutbox(q, len(q.refs))
	if len(a.pending) != 3 || a.pending[1].Text != "新的构建日志" {
		t.Fatal("未采用新内容", a.hudText)
	}
	a.pfSubmit()
	waitFor(t, func() bool { a.drainUpdates(); return !a.deliverBusy })
	if len(sys.sent()) == 0 || f.tools.outboxFor(one) != nil || f.tools.outboxFor(two) == nil {
		t.Fatal("只应清除成功目标", sys.sent(), a.hudText)
	}
}

func TestFuseOutboxIdentity(t *testing.T) {
	a, _, h, _ := fuseTestApp(t, "不能改投")
	a.fuseEnterTarget()
	f := a.fuse
	s := f.cur
	a.fuseQueueFor(s, a.notes)
	q := f.tools.outboxFor(s)
	a.reviewOutbox(q, len(q.refs))
	if len(a.pending) == 0 {
		t.Fatal("应进入预检", a.hudText)
	}
	fuseAddWin(a, h, 8, 43, "Ghostty", fuseWinB)
	a.fuseEnterTarget()
	a.fuseDetach(s, "测试", false)
	if q.slot != nil || len(a.outboxNotes(q)) > 0 {
		t.Fatal("应移除目标身份")
	}
	if !a.draftTargetChanged() {
		t.Fatal("应作废发送")
	}
	a.cancelPending()
	replacement := *s
	f.slots = append(f.slots, &replacement)
	a.fuseSetCur(&replacement, "相同应用和窗口号")
	a.reviewOutbox(q, len(q.refs))
	if len(a.pending) != 0 {
		t.Fatal("不能改投重用窗口号的新窗口")
	}
	f.tools.retargetOutbox(q, &replacement)
	if q.slot != &replacement {
		t.Fatal("未重新指定目标")
	}
	a.store.Delete(q.refs[0].id)
	if a.outboxNotes(q) != nil {
		t.Fatal("不能发送已删除卡片")
	}
}

func TestFuseEditorResume(t *testing.T) {
	a, tt, _ := fuseToolsFixture(t)
	f := a.fuse
	one := f.cur
	two := &fuseSlot{fuseDock: fuseDock{ID: 8, PID: 42, App: one.App, Bundle: one.Bundle}}
	f.slots = append(f.slots, two)
	u := &f.tools
	area := store.FusionRect{X: .1, Y: .2, W: .5, H: .3}
	a.fuseRuleEdit(store.FusionRule{Kind: fuseArea, Area: area})
	a.fuseSetCur(two, "未修改")
	if one.draft != nil {
		t.Fatal("空白编辑不该产生草稿")
	}
	a.fuseSetCur(one, "回到原窗")
	a.fuseRuleEdit(store.FusionRule{Kind: fuseArea, Area: area})
	u.edit.Pattern = "开始构建"
	a.fusePlanAdd()
	u.edit.Pattern = "构建通过"
	u.edit.Action = fuseCopy
	u.plan[1].waitText = "90"
	u.example = "试读原文"
	u.plan[0].sample = "窗口内容"
	u.flowPrompt = "私有提示"
	u.answer.prompt = "个人输入"
	u.plan[0].rule.Action = fuseWrite
	u.plan[0].rule.Web = store.FusionWebTarget{Role: "field"}
	a.fuseSetCur(two, "切到同应用")
	if one.draft == nil || u.edit != nil || two.draft != nil || one.draft.steps[0].sample != "" || one.draft.answer.prompt != "" {
		t.Fatal("草稿未隔离")
	}
	a.fuseSetCur(one, "回到原窗")
	tt.SetSize(327, 680)
	tt.Frame()
	flowShot(t, tt, "10-resume")
	toolsClick(t, tt, "继续编辑")
	if u.planIndex() != 1 || u.plan[0].rule.Web.Role != "" || u.edit.Pattern != "构建通过" || u.plan[1].waitText != "90" || u.example != "" || u.flowPrompt != "" || !u.reviewDraft || len(u.runs) > 0 || len(a.store.Settings().FusionRules) > 0 {
		t.Fatal("未按原步骤安全恢复")
	}
	flowShot(t, tt, "10-draft")
	toolsClick(t, tt, "已核对，继续设置")
	if u.reviewDraft {
		t.Fatal("未完成核对")
	}
	a.fuseSetCur(two, "再次切换")
	a.fuseSetCur(one, "回到原窗")
	toolsClick(t, tt, "丢弃草稿")
	if one.draft != nil || u.edit != nil {
		t.Fatal("未丢弃")
	}
}

func TestFuseGroupTrial(t *testing.T) {
	a, tt, _ := fuseToolsFixture(t)
	st := a.store.Settings()
	r := store.FusionRule{ID: "whole", Kind: fuseArea, Bundle: a.fuse.cur.Bundle, Pattern: "构建通过", Area: store.FusionRect{X: .1, Y: .2, W: .5, H: .3}, Action: fuseCopy}
	r2 := r
	r2.ID, r2.Regex, r2.Pattern, r2.Param = "number", true, `构建通过.*(#\d+)`, `\1`
	r3 := r
	r3.ID, r3.Pattern, r3.Action = "third", "失败", fuseReveal
	st.FusionRules = []store.FusionRule{r, r2, r3}
	if err := a.store.SetSettings(st); err != nil {
		t.Fatal(err)
	}
	before := slices.Clone(a.store.Settings().FusionRules)
	sys := &recSys{}
	a.sys = sys
	tt.SetSize(327, 680)
	tt.Frame()
	flowShot(t, tt, "11-group")
	toolsClick(t, tt, "一起试跑")
	g := a.fuse.tools.groupTrial
	if g == nil {
		t.Fatal("未进入同区试跑")
	}
	g.line = "构建通过 · #128"
	toolsClick(t, tt, "试跑全部规则")
	if len(g.results) != 3 || g.results[0].value != g.line || !g.results[1].blocked || g.results[1].value != "#128" || g.results[2].hit {
		t.Fatalf("预计冲突结果不符 %+v", g.results)
	}
	flowShot(t, tt, "11-preview")
	toolsClick(t, tt, "试跑时下移")
	if g.results[0].value != "#128" || !g.results[1].blocked || g.results[0].blocked {
		t.Fatal("调序后应重新试跑", g.results)
	}
	if len(sys.sent()) > 0 || !reflect.DeepEqual(before, a.store.Settings().FusionRules) || len(a.fuse.tools.runs) != 0 {
		t.Fatal("试跑不能有真实副作用")
	}
	g.rules[0].Pattern = "("
	a.runGroupTrial(g)
	if !g.results[0].blocked || g.results[1].blocked || !strings.Contains(g.results[1].label, "预计复制") {
		t.Fatal("无效匹配不能占用复制机会", g.results)
	}
	toolsClick(t, tt, "返回融合工具")
	if a.fuse.tools.groupTrial != nil {
		t.Fatal("试跑样例应随离开清除")
	}
}

func TestFuseEditorResumeChangedRule(t *testing.T) {
	a, _, _ := fuseToolsFixture(t)
	f := a.fuse
	s := f.cur
	saved, err := a.store.SaveFusionRule(store.FusionRule{Bundle: s.Bundle, Kind: fuseArea, Pattern: "原条件"}, nil)
	if err != nil {
		t.Fatal(err)
	}
	a.fuseRuleEdit(saved)
	f.tools.edit.Pattern = "手填条件"
	a.fuseToolsSwitch(s, nil)
	saved.Pattern = "另一个窗口已保存"
	if _, err = a.store.SaveFusionRule(saved, nil); err != nil {
		t.Fatal(err)
	}
	a.resumeEditor(s)
	if f.tools.edit == nil || f.tools.edit.ID != "" || f.tools.edit.Pattern != "手填条件" || f.tools.editID != "" || a.store.Settings().FusionRules[0].Pattern != saved.Pattern {
		t.Fatal("不能用旧草稿覆盖新配置")
	}
}
