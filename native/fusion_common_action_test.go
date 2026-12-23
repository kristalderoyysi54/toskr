package main

import (
	"strings"
	"testing"

	"github.com/egoist/mygo/ui"
	"github.com/toskr/native/internal/core"
	"github.com/toskr/native/internal/macos"
	"github.com/toskr/native/internal/store"
)

func TestFuseCommonReplace(t *testing.T) {
	a, sys := draftTestApp(t)
	rule := actionArea()
	rule.Action, rule.Param = fuseReplace, "版本 v\\1"
	run := fuseActivate(t, a, rule, nil)
	input, expected := "构建成功 #18 → 构建成功 #20，已归档", "版本 v18 → 版本 v20，已归档"
	if preview := a.fuseTrialAction(run.rule, run.re, input); !strings.HasSuffix(preview, expected) || sys.writes != 0 {
		t.Fatal(preview, sys)
	}
	batch := &fuseActionBatch{}
	a.fuseMatchBatch(run, []string{"构建成功 #16", input}, batch)
	if sys.clip != expected || sys.writes != 1 || run.pending.hits != 2 || run.pending.failed || strings.Contains(run.event.status, "归档") {
		t.Fatal(sys, run.pending, run.event)
	}
	a.fuseMatchBatch(run, []string{"构建成功 #21"}, batch)
	if sys.writes != 1 || !run.pending.yielded || run.pending.failed {
		t.Fatal("同批不能覆盖剪贴板")
	}
	rule.Regex, rule.Pattern, rule.Param = false, "fail", "已处理"
	re, _ := fuseCompile(rule)
	if result, issue := a.fuseRenderParam(rule, re, "FAIL / Fail"); result != "已处理 / 已处理" || issue != "" {
		t.Fatal(result, issue)
	}
	for _, param := range []string{"", "\\1", strings.Repeat("x", 32769)} {
		rule.Param = param
		if _, issue := a.fuseRenderParam(rule, re, "FAIL / Fail"); issue == "" {
			t.Fatal("错误分组、缺失或过长的替换不得执行")
		}
	}
	rule.Kind, rule.Bundle, rule.Pane, rule.Param = fuseTerm, fuseAlma, herdrTestID, "已处理"
	rule.Area, rule.Exclude = store.FusionRect{}, nil
	a.fuse.cur.Bundle = fuseAlma
	if _, err := a.fuseMakeRun(rule, nil, nil); err != nil {
		t.Fatal(err)
	}
}

func TestFuseCommonEditor(t *testing.T) {
	a, tt, _, d, clicks := webFixture(t)
	f := a.fuse
	f.cur.Bundle, f.cur.App, f.cur.Title = "com.openai.codex", "Codex", "发布检查"
	d.front.BundleID = f.cur.Bundle
	target := macos.FusionWebTarget{Origin: "app", Role: "AXTextArea", Page: strings.Repeat("a", 64), Label: "询问 Codex", X: .45, Y: .90}
	inspect := inspectFuseInput
	t.Cleanup(func() { inspectFuseInput = inspect })
	inspectFuseInput = func(pid int32, id uint32, b macos.Rect, x, y float64) (macos.FusionWebTarget, bool) {
		return target, pid == f.cur.PID && id == f.cur.ID && b == f.markBounds()
	}
	clickFuseWeb = func(v macos.FusionWebTarget, pid int32, id uint32, b macos.Rect) bool {
		*clicks++
		return v == target && pid == f.cur.PID && id == f.cur.ID && b == f.markBounds()
	}
	u := &f.tools
	a.fuseRuleEdit(actionArea())
	tt.SetSize(327, 490)
	tt.Frame()
	for _, label := range []string{"写入", "替换", "高亮", "复制", "更多"} {
		if b, ok := tt.Find(label); !ok || b.Y+b.H > 440 {
			t.Fatal(label, b)
		}
	}
	for _, label := range []string{"展开", "存笔记"} {
		if _, ok := tt.Find(label); ok {
			t.Fatal("低频选项仍占用主栏", label)
		}
	}
	toolsClick(t, tt, "高亮")
	flowShot(t, tt, "common-highlight")
	toolsClick(t, tt, "替换")
	tt.SetSize(327, 690)
	toolsClick(t, tt, "将匹配内容替换为…")
	tt.Type("发布版本 v")
	tt.Frame()
	toolsClick(t, tt, "变量")
	if err := tt.ChooseMenuItem("分组 1"); err != nil {
		t.Fatal(err, tt.Menu())
	}
	tt.Frame()
	if u.edit.Param != "发布版本 v\\1" {
		t.Fatal(u.edit.Param)
	}
	u.example = "桌面端 · 构建成功 #128"
	toolsClick(t, tt, "试跑")
	if !strings.Contains(u.feedback, "桌面端 · 发布版本 v128") {
		t.Fatal(u.feedback)
	}
	flowShot(t, tt, "common-replace")
	toolsClick(t, tt, "输入框")
	if u.edit.Action != fuseReplaceWrite || u.feedback != "" {
		t.Fatal(u.edit, u.feedback)
	}
	toolsClick(t, tt, "选取输入框")
	if u.picking == nil || !u.picking.web {
		t.Fatal("未进入选取输入框")
	}
	frame := ui.NewTester(a.fuseFrameView, f.frame.Width, f.frame.Height)
	b := f.markFrame()
	frame.Frame()
	frame.Press(float32(b.X+180), float32(b.Y+460))
	frame.Release(float32(b.X+180), float32(b.Y+460))
	frame.Frame()
	toolsClick(t, frame, "使用此位置")
	if u.edit.Web != store.FusionWebTarget(target) {
		t.Fatal(u.edit.Web, u.webIssue)
	}
	toolsClick(t, tt, "试跑")
	flowShot(t, tt, "common-destination")
	en := langEN.Load()
	langEN.Store(true)
	flowShot(t, tt, "common-en")
	langEN.Store(en)
	if *clicks != 0 || d.writes != 0 || len(u.history) != 0 || len(u.runs) != 0 {
		t.Fatal("试跑执行了动作")
	}
	toolsClick(t, tt, "仅保存")
	saved := a.store.Settings().FusionRules[0]
	if saved.Action != fuseReplaceWrite || saved.Web != store.FusionWebTarget(target) || saved.Param != "发布版本 v\\1" {
		t.Fatal(saved)
	}
	a.fuseRuleEdit(saved)
	toolsClick(t, tt, "写入")
	u.edit.Param = "请核对第 \\1 次构建的测试结果"
	flowShot(t, tt, "common-insert")
	toolsClick(t, tt, "启用一次")
	run := u.runs[saved.ID]
	a.fuseConsider(run, "构建成功 #128")
	a.fuseConsider(run, "构建成功 #129")
	core.WaitIdle()
	if *clicks != 1 || d.value != "请核对第 128 次构建的测试结果" || d.enters != 0 || d.clip != "原剪贴板" || !run.flow.stopped.Load() || run.event.failed || !run.event.done {
		t.Fatal(d.fakeDraftField, run.pending, run.event)
	}
}

func TestFuseCommonWrite(t *testing.T) {
	for _, mode := range []string{"替换写入", "非空", "切换应用", "换窗口", "敏感内容", "地址栏", "桌面目标", "按钮", "画面变化", "不可替换画面", "终端"} {
		t.Run(mode, func(t *testing.T) {
			a, _, _, d, clicks := webFixture(t)
			rule := testWebRule(fuseReplaceWrite)
			rule.Param = "已验证 v\\1"
			block := false
			switch mode {
			case "非空":
				d.value = "正在撰写"
			case "切换应用":
				d.front.PID++
			case "换窗口":
				d.afterWrite = func() { d.window++ }
			case "敏感内容":
				st := a.store.Settings()
				st.FirewallCustomFields = []string{"customer_id"}
				if err := a.store.SetSettings(st); err != nil {
					t.Fatal(err)
				}
				rule.Param = "customer_id=4487163"
			case "地址栏":
				rule.Web.Role, rule.Web.Label, rule.Web.Page = macos.FusionAddressBar, "搜索或输入地址", strings.Repeat("a", 64)
				block = true
			case "桌面目标":
				rule.Web.Origin = "app"
				block = true
			case "按钮":
				rule.Web.Role = "AXButton"
				block = true
			case "画面变化":
				rule.Change, rule.Action, rule.Param = true, fuseWrite, "页面已就绪"
			case "不可替换画面":
				rule.Change, block = true, true
			case "终端":
				a.fuse.cur.Bundle, rule.Bundle, rule.Web.Origin = "com.apple.Terminal", "com.apple.Terminal", "app"
				block = true
			}
			if block {
				if _, err := a.fuseMakeRun(rule, nil, nil); err == nil {
					t.Fatal("应禁止启用")
				}
				return
			}
			run := fuseActivate(t, a, rule, nil)
			a.fuseHit(run, "桌面端 · 构建成功 #128", 1, &fuseActionBatch{})
			core.WaitIdle()
			if d.enters != 0 || !run.flow.stopped.Load() {
				t.Fatal("不得自动提交或重试")
			}
			switch mode {
			case "替换写入":
				if d.value != "桌面端 · 已验证 v128" || run.event.failed {
					t.Fatal(d.value, run.pending)
				}
			case "画面变化":
				if d.value != rule.Param || run.event.failed {
					t.Fatal(d.value, run.pending)
				}
			default:
				if !run.event.failed || d.pastedTo != 0 || mode == "非空" && d.value != "正在撰写" || mode == "敏感内容" && *clicks != 0 {
					t.Fatal(d.fakeDraftField, run.pending)
				}
			}
		})
	}
}

func TestFuseCommonPlan(t *testing.T) {
	a, _, _, d, clicks := webFixture(t)
	first, next := testWebRule(fuseHighlight), testWebRule(fuseReplaceWrite)
	next.Param = "版本 \\1"
	sample := "桌面端 · 构建成功 #128"
	u := &a.fuse.tools
	u.plan = []fusePlanStep{{rule: &first, sample: sample}, {rule: &next, sample: sample}}
	results := a.fuseSimulate()
	if len(results) != 2 || results[1].issue != "" || results[1].value != "桌面端 · 版本 128" || *clicks != 0 || d.writes != 0 || len(u.history) != 0 {
		t.Fatal(results)
	}
	next.Web.Origin = ""
	if result := a.fuseSimulate(); len(result) != 2 || result[1].issue == "" {
		t.Fatal("模拟时应指出缺失的输入框")
	}
	first.Action, next.Web.Origin = fuseWrite, "https://other.test"
	first.Param = "开始"
	if result := a.fuseSimulate(); len(result) != 2 || !strings.Contains(result[1].issue, "同一网站") {
		t.Fatal("写入步骤没有沿用网页的同站约束", result)
	}
}

func TestFuseCodexWriteThenHighlight(t *testing.T) {
	for _, tc := range []struct{ name, issue string }{
		{"空输入框", ""}, {"已有草稿", "输入框已有内容"}, {"不可读", "无法确认输入框为空"}, {"切会话", "重新选取输入框"},
		{"准备粘贴时输入", "输入框已有内容"}, {"切窗口", "输入焦点已变化"}, {"不在前台", "不在前台"}, {"写入未生效", "无法核实填入结果"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			a, tt, _, field, clicks := webFixture(t)
			f := a.fuse
			f.cur.Bundle, f.cur.App = "com.openai.codex", "Codex"
			field.front.BundleID = f.cur.Bundle
			first := actionArea()
			first.Pattern, first.Regex, first.Action, first.Param = "P1", false, fuseWrite, "仅写入验证"
			first.Web = store.FusionWebTarget{Origin: "app", Role: "AXTextArea", Page: strings.Repeat("a", 64), X: .52, Y: .93}
			clickFuseWeb = func(v macos.FusionWebTarget, pid int32, id uint32, b macos.Rect) bool {
				*clicks++
				return tc.name != "切会话" && v == macos.FusionWebTarget(first.Web) && id == f.cur.ID && pid == f.cur.PID
			}
			switch tc.name {
			case "已有草稿":
				field.value = "保留输入"
			case "不可读":
				field.unreadable = true
			case "准备粘贴时输入":
				field.afterWrite = func() { field.value = "保留输入" }
			case "切窗口":
				field.afterWrite = func() { field.window++ }
			case "不在前台":
				field.front.PID++
			case "写入未生效":
				field.drop = true
			}
			a.fuseRuleEdit(first)
			a.fusePlanAdd()
			u := &f.tools
			u.edit.Pattern, u.edit.Action = "P2", fuseHighlight
			if err := a.fuseCommitPlan(false); err != nil {
				t.Fatal(err)
			}
			q := u.runs[a.store.Settings().FusionRules[0].ID].flow
			batch := &fuseActionBatch{}
			a.fuseMatchBatch(q.steps[0], []string{"P1"}, batch)
			core.WaitIdle()
			if field.enters != 0 || field.clip != "原剪贴板" || *clicks > 1 {
				t.Fatal("不应按回车、重复尝试或污染剪贴板")
			}
			if tc.issue != "" {
				p := q.steps[0].pending
				if p == nil || !p.failed || !strings.Contains(p.result, tc.issue) || q.index != 0 || !q.stopped.Load() || q.steps[1].pending != nil {
					t.Fatal(p, q.index)
				}
				if tc.name != "写入未生效" && field.pastedTo != 0 {
					t.Fatal("错误投递")
				}
				if strings.Contains(tc.issue, "已有内容") && field.value != "保留输入" {
					t.Fatal("覆盖了草稿")
				}
				if tc.name == "切会话" || tc.name == "已有草稿" {
					tt.SetSize(320, 570)
					flowShot(t, tt, "codex-"+tc.name)
				}
				return
			}
			a.fuseMatchBatch(q.steps[1], []string{"P2"}, batch)
			if q.index != 1 || q.stopped.Load() || field.value != first.Param || *clicks != 1 || field.pastedTo != f.cur.PID || q.steps[1].pending != nil {
				t.Fatal("同一批不应触发下一步")
			}
			a.fuseMatchBatch(q.steps[1], []string{"P2"}, &fuseActionBatch{locate: func(string) macos.Rect { return macos.Rect{W: 52, H: 14} }})
			if !q.stopped.Load() || q.steps[1].pending == nil || q.steps[1].pending.failed || q.steps[1].pending.word.W != 52 {
				t.Fatal("未对下一批新内容高亮")
			}
			tt.SetSize(320, 570)
			flowShot(t, tt, "codex-success")
		})
	}
}
