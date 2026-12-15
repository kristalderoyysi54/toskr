package main

import (
	"bytes"
	"slices"
	"strings"
	"testing"

	"github.com/toskr/native/internal/core"
	"github.com/toskr/native/internal/macos"
	"github.com/toskr/native/internal/store"
)

func TestFuseNoteVariableEditor(t *testing.T) {
	a, tt, _ := fuseToolsFixture(t)
	tt.SetSize(327, 780)
	f := a.fuse
	u := &f.tools
	g := a.store.AddSection("开发常用")
	a.fuseSetFolder(f.cur.Bundle, g)
	add := func(title, body string, blur bool) store.Note {
		n, _, err := a.store.Add(store.Note{Section: g, Title: title, Text: body, Blur: blur})
		if err != nil {
			t.Fatal(err)
		}
		return n
	}
	n := add("代码审查", "请按影响范围排序，给出修复建议。", false)
	add("发布检查", "请核对版本和验证结果。", false)
	add("个人草稿", "不可选", true)
	a.fuseRuleEdit(actionArea())
	toolsClick(t, tt, "复制")
	toolsClick(t, tt, "留空取整行，或填写自定义内容")
	tt.Type("项目 A · ")
	tt.Frame()
	choose := func(name string) {
		toolsClick(t, tt, "变量")
		if err := tt.ChooseMenuItem(name); err != nil {
			t.Fatal(err, tt.Menu())
		}
		tt.Frame()
	}
	tt.SetSize(327, 490)
	choose("引用笔记")
	flowShot(t, tt, "prompt-short")
	tt.SetSize(327, 780)
	tt.Frame()
	if !tt.HasText("代码审查") || tt.HasText("个人草稿") || tt.HasText("开发框架 Go + mygo") {
		t.Fatal(tt.Texts())
	}
	flowShot(t, tt, "prompt-picker")
	toolsClick(t, tt, "代码审查")
	choose("分组 1")
	r := u.edit
	if r.Note != n.ID || r.Param != "项目 A · {{note}}\\1" {
		t.Fatal(r)
	}
	u.example = "构建成功 #128"
	toolsClick(t, tt, "试跑")
	if !strings.Contains(u.feedback, "项目 A · "+n.Text+"128") || len(u.runs) > 0 {
		t.Fatal(u.feedback)
	}
	flowShot(t, tt, "prompt-preview")
	toolsClick(t, tt, "仅保存")
	saved := a.store.Settings().FusionRules
	if len(saved) != 1 || saved[0].Note != n.ID || saved[0].Param != r.Param || strings.Contains(saved[0].Param, n.Text) {
		t.Fatal(saved)
	}
	a.fuseRuleEdit(saved[0])
	toolsClick(t, tt, "换笔记")
	toolsClick(t, tt, "全部笔记")
	toolsClick(t, tt, "搜索笔记标题或内容")
	tt.Type("arm64")
	tt.Frame()
	if tt.HasText("代码审查") {
		t.Fatal("笔记搜索未生效")
	}
	toolsClick(t, tt, "开发框架 Go + mygo")
	if u.edit.Note == n.ID || u.edit.Param != r.Param {
		t.Fatal(u.edit)
	}
	toolsClick(t, tt, "移除笔记引用")
	if u.edit.Note != "" || u.edit.Param != "项目 A · \\1" {
		t.Fatal(u.edit)
	}
}

func TestFuseNoteVariableLive(t *testing.T) {
	a, _, _, field, _ := webFixture(t)
	g := a.store.AddSection("常用")
	n, _, _ := a.store.Add(store.Note{Section: g, Title: "审查", Text: "旧版"})
	r := testWebRule(fuseWrite)
	r.Note, r.Param = n.ID, "任务 \\1 · {{note}}"
	run := fuseActivate(t, a, r, nil)
	if run.rule.Note != n.ID {
		t.Fatal("保存丢失笔记引用")
	}
	body := "检查修改\n保留 \\0、\\1、\\n 和 {{note}}"
	if err := a.store.Update(n.ID, body); err != nil {
		t.Fatal(err)
	}
	want := "任务 128 · " + body
	if s, issue := a.fusePreviewValue(run.rule, run.re, "构建成功 #128"); s != want || issue != "" || field.writes != 0 {
		t.Fatal(s, issue, field.writes)
	}
	a.fuseConsider(run, "构建成功 #128")
	core.WaitIdle()
	if field.value != want || len(field.keys) != 0 || field.enters != 0 || strings.Contains(run.event.status, "检查修改") {
		t.Fatal(field.value, field.keys, run.event)
	}
}

func TestFuseNoteVariableUnavailable(t *testing.T) {
	a, sys := draftTestApp(t)
	r := actionArea()
	n, _, _ := a.store.Add(store.Note{Section: store.SectionInbox, Text: "示例正文"})
	r.Action, r.Note, r.Param = fuseReplace, n.ID, "{{note}} #\\1"
	run := fuseActivate(t, a, r, nil)
	a.fuseConsider(run, "构建成功 #1 + 构建成功 #2")
	if sys.clip != "示例正文 #1 + 示例正文 #2" {
		t.Fatal(sys.clip)
	}
	_ = a.store.SetBlur(n.ID, true)
	a.fuseConsider(run, "构建成功 #3")
	if sys.writes != 1 || !run.pending.failed || strings.Contains(run.pending.result, n.Text) {
		t.Fatal(run.pending)
	}
	a.store.Delete(n.ID)
	if _, err := a.fuseMakeRun(run.rule, nil, nil); err == nil {
		t.Fatal("删除后仍能启用")
	}
}

func TestFuseNoteVariableTerminalAndURL(t *testing.T) {
	a, _, _ := fuseToolsFixture(t)
	n, _, _ := a.store.Add(store.Note{Section: store.SectionInbox, Text: "第一行\n第二行"})
	r := actionArea()
	r.Action, r.Note, r.Param, r.Bundle = fuseWrite, n.ID, "{{note}}", fuseOtty
	r.Web = store.FusionWebTarget(testOttyTarget())
	a.fuse.cur.Bundle = fuseOtty
	if _, err := a.fuseMakeRun(r, nil, nil); err == nil {
		t.Fatal("终端接受了多行")
	}
	_ = a.store.Update(n.ID, "单行")
	if _, err := a.fuseMakeRun(r, nil, nil); err != nil {
		t.Fatal(err)
	}
	r.AfterKey = "enter"
	if _, err := a.fuseMakeRun(r, nil, nil); err == nil {
		t.Fatal("终端动态笔记不允许自动按键")
	}
	r.Bundle, r.Action, r.AfterKey, r.Web.Role = egoLite, fuseWebSend, "", macos.FusionAddressBar
	if _, issue := a.fusePreviewValue(r, nil, ""); issue == "" {
		t.Fatal("笔记内容不可作为跳转网址")
	}
}

func TestFuseNoteVariableSequence(t *testing.T) {
	a, tt, _, field, _ := webFixture(t)
	u := &a.fuse.tools
	tt.SetSize(327, 820)
	g := a.store.AddSection("审查流程")
	a.fuseSetFolder(egoLite, g)
	first, _, _ := a.store.Add(store.Note{Section: g, Title: "检查范围", Text: "只检查本次变更"})
	second, _, _ := a.store.Add(store.Note{Section: store.SectionInbox, Title: "回复格式", Text: "请按重要性排序。"})
	r := testWebRule(fuseCopy)
	r.Note, r.Param = first.ID, "{{note}}"
	a.fuseRuleEdit(r)
	u.example = "构建成功 #1"
	a.fusePlanAdd()
	r = testWebRule(fuseWrite)
	r.Pattern, r.Regex = "检查完成", false
	r.Note, r.Param = second.ID, "{{note}} 结果为 \\0"
	*u.edit, u.plan[1].sample = r, "检查完成"
	flowShot(t, tt, "prompt-flow")
	preview := a.fuseSimulate()
	if len(preview) != 2 || preview[0].value != first.Text || preview[1].value != second.Text+" 结果为 检查完成" || field.writes != 0 {
		t.Fatal(preview, field.writes)
	}
	if err := a.fuseCommitPlan(false); err != nil {
		t.Fatal(err)
	}
	if err := a.store.Flush(); err != nil {
		t.Fatal(err)
	}
	db, err := store.OpenDir(a.store.Dir(), bytes.Repeat([]byte{1}, 32))
	if err != nil {
		t.Fatal(err)
	}
	saved := db.Settings().FusionRules
	if len(saved) != 2 || saved[0].Note != first.ID || saved[1].Note != second.ID || saved[1].Param != r.Param {
		t.Fatal(saved)
	}
	q := u.runs[saved[0].ID].flow
	a.fuseConsider(q.steps[0], "构建成功 #1")
	if q.index != 1 || field.clip != first.Text {
		t.Fatal(q.index, field.clip)
	}
	_ = a.store.Update(second.ID, "用中文总结。")
	a.fuseSetFolder(egoLite, "")
	a.fuseConsider(q.steps[1], "检查完成")
	core.WaitIdle()
	if !q.stopped.Load() || field.value != "用中文总结。 结果为 检查完成" || len(field.keys) != 0 {
		t.Fatal(field.value, q.steps[1].pending)
	}
}

func TestFuseNoteVariableReview(t *testing.T) {
	a, tt, _ := fuseToolsFixture(t)
	n := a.store.Section(store.SectionInbox)[0]
	r := actionArea()
	r.Action, r.Note, r.Param = fuseText, n.ID, "{{note}}"
	run := fuseActivate(t, a, r, nil)
	a.fuseConsider(run, "构建成功 #1")
	tt.Frame()
	if !tt.HasText("确认填入 Claude") {
		t.Fatal(tt.Texts())
	}
	_ = a.store.Update(n.ID, "更新后的笔记")
	tt.Frame()
	if tt.HasText("确认填入 Claude") || tt.HasText("仅复制") || tt.HasText("内部备注") {
		t.Fatal("笔记改变后不应允许使用旧的待确认内容", tt.Texts())
	}
	r.Action, r.Param = fuseReply, ""
	r.Rows = []int{0}
	_, r.Digest = fuseNoteLines(n, r.Rows)
	a.fuseRuleEdit(r)
	a.fuseChooseAction(a.fuse.tools.edit, fuseText)
	u := a.fuse.tools.edit
	u.Param = "{{note}}"
	if _, err := a.fuseMakeRun(*u, nil, nil); err == nil || u.Note != "" {
		t.Fatal("勾选部分行或仅输入占位符不能授权全文")
	}
}

func TestFuseNoteVariableGuards(t *testing.T) {
	a, sys := draftTestApp(t)
	st := a.store.Settings()
	st.FirewallCustomFields = []string{"customer_id"}
	_ = a.store.SetSettings(st)
	g := a.store.AddSection("规则笔记")
	n, _, _ := a.store.Add(store.Note{Section: g, Text: "有效"})
	r := actionArea()
	r.Action, r.Note, r.Param = fuseCopy, n.ID, "{{note}}"
	run := fuseActivate(t, a, r, nil)
	for _, value := range []string{"customer_id=4487163", strings.Repeat("x", fuseTextLimit+1), " "} {
		_ = a.store.Update(n.ID, value)
		a.fuseConsider(run, "构建成功 #1")
		if _, issue := a.fusePreviewValue(run.rule, run.re, "构建成功 #1"); issue == "" || !run.pending.failed || sys.writes != 0 {
			t.Fatal("不应输出敏感、过长或空笔记", len(value), run.pending)
		}
	}
	_ = a.store.Update(n.ID, "有效")
	for _, sec := range a.store.Sections() {
		if sec.ID == g {
			sec.Blur = true
			_ = a.store.UpdateSection(sec)
		}
	}
	if _, issue := a.fuseRenderParam(run.rule, run.re, "构建成功 #1"); issue == "" {
		t.Fatal("模糊分组不可用")
	}
	for _, invalid := range []store.Note{{Section: store.SectionClipboard, Text: "复制"}, {Kind: "secret", Text: "私密"}, {Kind: "image", Text: "图片"}} {
		if fuseVariableNoteOK(invalid) {
			t.Fatal(invalid)
		}
	}
}

func TestFuseMultiNoteEditor(t *testing.T) {
	a, tt, _ := fuseToolsFixture(t)
	tt.SetSize(330, 804)
	g := a.store.AddSection("项目约定")
	a.fuseSetFolder(a.fuse.cur.Bundle, g)
	add := func(title, body string) store.Note {
		n, _, err := a.store.Add(store.Note{Section: g, Title: title, Text: body})
		if err != nil {
			t.Fatal(err)
		}
		return n
	}
	first := add("角色 Prompt", "你是资深开发者。")
	second := add("审查规范", "先核对变更范围。")
	third := add("输出格式", "按影响排序。")
	a.fuseRuleEdit(actionArea())
	toolsClick(t, tt, "复制")
	toolsClick(t, tt, "留空取整行，或填写自定义内容")
	for i, n := range []store.Note{first, second, third} {
		tt.Type([]string{"任务 #\\1 · @", "@", " 请遵循 @"}[i])
		tt.Frame()
		toolsClick(t, tt, n.Title)
	}
	r := a.fuse.tools.edit
	if r.Note != "" || !slices.Equal(r.NoteIDs, []string{first.ID, second.ID, third.ID}) {
		t.Fatal(r)
	}
	a.fuse.tools.example = "构建成功 #42"
	toolsClick(t, tt, "试跑")
	if !strings.Contains(a.fuse.tools.feedback, "任务 #42 · "+first.Text+second.Text+" 请遵循 "+third.Text) {
		t.Fatal(a.fuse.tools.feedback)
	}
	flowShot(t, tt, "multi-write")
	toolsClick(t, tt, "仅保存")
	if err := a.store.Flush(); err != nil {
		t.Fatal(err)
	}
	db, err := store.OpenDir(a.store.Dir(), bytes.Repeat([]byte{1}, 32))
	if err != nil {
		t.Fatal(err)
	}
	saved := db.Settings().FusionRules[0]
	if !slices.Equal(saved.NoteIDs, r.NoteIDs) || saved.Param != r.Param || strings.Contains(saved.Param, second.Text) {
		t.Fatal(saved)
	}
	a.fuseRuleEdit(saved)
	toolsClick(t, tt, "换笔记")
	toolsClick(t, tt, third.Title)
	r = a.fuse.tools.edit
	if !slices.Equal(r.NoteIDs, []string{third.ID, second.ID}) || saved.NoteIDs[0] != first.ID {
		t.Fatal(r, saved)
	}
	toolsClick(t, tt, "移除笔记引用")
	if r.Note != second.ID || len(r.NoteIDs) != 0 || r.Param != "任务 #\\1 · {{note}} 请遵循 " {
		t.Fatal(r)
	}
}

func TestFuseMultiNoteValidation(t *testing.T) {
	a, tt, _ := fuseToolsFixture(t)
	add := func(body string) store.Note {
		n, _, _ := a.store.Add(store.Note{Section: store.SectionInbox, Title: "同名", Text: body})
		return n
	}
	n1, n2 := add("甲"), add("乙丙")
	r := actionArea()
	r.Action = fuseText
	fuseSetTemplate(&r, "{{note:1}}{{note:2}}", fuseNoteRefs{n1.ID, n2.ID})
	run := fuseActivate(t, a, r, nil)
	a.fuseConsider(run, "构建成功 #1")
	tt.Frame()
	if !tt.HasText("确认填入 Claude") {
		t.Fatal(tt.Texts())
	}
	_ = a.store.Update(n2.ID, "丙")
	_ = a.store.Update(n1.ID, "甲乙")
	tt.Frame()
	if tt.HasText("确认填入 Claude") || !tt.HasText("引用的笔记已变更或不可用") {
		t.Fatal(tt.Texts())
	}
	r.Action = fuseReplace
	_ = a.store.Update(n2.ID, "{{note:1}}\\1")
	if got, issue := a.fuseRenderParam(r, run.re, "构建成功 #1+构建成功 #2"); issue != "" || got != "甲乙{{note:1}}\\1+甲乙{{note:1}}\\1" {
		t.Fatal(got, issue)
	}
	r.Action, r.Bundle = fuseWrite, fuseOtty
	r.Web = store.FusionWebTarget(testOttyTarget())
	_ = a.store.Update(n2.ID, "乙\n丙")
	if _, issue := a.fuseRenderParam(r, nil, ""); issue == "" {
		t.Fatal("第二篇换行仍能写入终端")
	}
	r.Bundle, r.Action, r.Web.Role = egoLite, fuseWebSend, macos.FusionAddressBar
	if _, issue := a.fuseRenderParam(r, nil, ""); issue == "" {
		t.Fatal("地址栏不应允许动态内容")
	}
	r.Action = fuseCopy
	for _, body := range []string{strings.Repeat("x", fuseTextLimit), " "} {
		_ = a.store.Update(n2.ID, body)
		if got, issue := a.fuseRenderParam(r, nil, ""); got != "" || issue == "" {
			t.Fatal("异常笔记应阻止输出", issue)
		}
	}
	_ = a.store.Update(n2.ID, "第二篇")
	_ = a.store.SetBlur(n2.ID, true)
	if got, issue := a.fuseRenderParam(r, nil, ""); got != "" || issue == "" {
		t.Fatal("模糊笔记应阻止输出")
	}
	a.store.Delete(n2.ID)
	if _, err := a.fuseMakeRun(r, nil, nil); err == nil {
		t.Fatal("删除后仍能启用")
	}
}

func TestFuseMultiNoteLive(t *testing.T) {
	a, _, _, field, _ := webFixture(t)
	n1, _, _ := a.store.Add(store.Note{Section: store.SectionInbox, Title: "格式", Text: "第一篇"})
	n2, _, _ := a.store.Add(store.Note{Section: store.SectionInbox, Title: "格式", Text: "第二篇"})
	r := testWebRule(fuseWrite)
	fuseSetTemplate(&r, "{{note:1}} #\\1 {{note:2}}", fuseNoteRefs{n1.ID, n2.ID})
	run := fuseActivate(t, a, r, nil)
	_ = a.store.SetTitle(n1.ID, "新标题")
	_ = a.store.Update(n2.ID, "新版第二篇")
	a.fuseConsider(run, "构建成功 #42")
	core.WaitIdle()
	if field.pastedTo != field.front.PID || field.value != "第一篇 #42 新版第二篇" || field.enters != 0 || field.clip != "原剪贴板" {
		t.Fatal(field.writes, field.value, field.enters)
	}
	// 输入框写入是一次性流程，先重新启用再模拟第二篇被隐藏。
	run = fuseActivate(t, a, run.rule, nil)
	writes := field.writes
	field.pastedTo, field.value = 0, ""
	_ = a.store.SetBlur(n2.ID, true)
	a.fuseConsider(run, "构建成功 #43")
	core.WaitIdle()
	if field.writes != writes || field.pastedTo != 0 || run.pending == nil || !run.pending.failed {
		t.Fatal("第二篇不可用时不得填入第一篇", field.writes, field.pastedTo, run.pending)
	}
}
