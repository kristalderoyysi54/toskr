package main

import (
	"context"
	"slices"
	"strings"
	"testing"

	"github.com/egoist/mygo/ui"
	"github.com/toskr/native/internal/ai"
	"github.com/toskr/native/internal/macos"
	"github.com/toskr/native/internal/store"
)

func TestFuseMentionTyping(t *testing.T) {
	a, tt, _ := fuseToolsFixture(t)
	u := &a.fuse.tools
	tt.SetSize(327, 710)
	n, _, _ := a.store.Add(store.Note{Section: store.SectionInbox, Title: "排查步骤", Text: "先复现，再给出修复方案。"})
	a.fuseRuleEdit(actionArea())
	toolsClick(t, tt, "写入")
	toolsClick(t, tt, "要自动写入的文本")
	tt.Type("🔍 请使用 @排查")
	tt.Frame()
	if u.notePick == nil || u.query != "排查" || tt.HasText("开发框架 Go + mygo") {
		t.Fatal(u.notePick, u.query, tt.Texts())
	}
	toolsClick(t, tt, "排查步骤")
	tt.Type(" 判断原因")
	tt.Frame()
	if u.edit.Note != n.ID || u.edit.Param != "🔍 请使用 {{note}} 判断原因" {
		t.Fatal(u.edit)
	}
	flowShot(t, tt, "mention-write")
	_ = a.store.SetTitle(n.ID, "上线前复核与异常处理操作规范")
	flowShot(t, tt, "mention-long")
	_ = a.store.SetTitle(n.ID, "新名字")
	v := a.fuseMentionDisplay(lightTokens, u.edit.Param, n.ID, nil, nil)
	if v.text != "🔍 请使用 @新名字 判断原因" || v.edit("🔍 请使用 @新名 判断原因", runeLen("🔍 请使用 @新名")) != "🔍 请使用  判断原因" {
		t.Fatal(v)
	}
	tt.Key(ui.Cmd, ui.KeyA)
	tt.Type("abc@example.org")
	tt.Frame()
	if u.edit.Note != "" || u.notePick != nil || u.edit.Param != "abc@example.org" {
		t.Fatal(u.edit, u.notePick)
	}
}

func TestFuseMentionFlow(t *testing.T) {
	a, tt, _, field, clicks := webFixture(t)
	tt.SetSize(335, 890)
	u := &a.fuse.tools
	a.fuseRuleEdit(testWebRule(fuseWrite))
	g := a.store.AddSection("项目提示词")
	a.fuseSetFolder(egoLite, g)
	n1, _, _ := a.store.Add(store.Note{Section: g, Title: "需求分析", Text: "按优先级列出需求。"})
	n2, _, _ := a.store.Add(store.Note{Section: g, Title: "验收清单", Text: "生成验收用例。"})
	oldKey, oldRewrite := aiKey, aiRewrite
	t.Cleanup(func() { aiKey, aiRewrite = oldKey, oldRewrite })
	aiKey = func() string { return "" }
	aiRewrite = func(ctx context.Context, cfg ai.Config, system, prompt string) (string, error) {
		for _, private := range []string{n1.ID, n2.ID, n1.Title, n2.Title, n1.Text, n2.Text} {
			if strings.Contains(prompt+system, private) {
				t.Fatalf("不应向模型传递笔记数据 %q", private)
			}
		}
		for _, act := range []string{fuseMouseLeft, fuseMouseRight, fuseMouseDouble, fuseFillMatch, fuseFillLine, fuseFillClip} {
			if !strings.Contains(system, act) {
				t.Fatal(act)
			}
		}
		if !strings.Contains(prompt, "{{note:1}}") || !strings.Contains(prompt, "{{note:2}}") {
			t.Fatal(prompt)
		}
		return `{"steps":[
		{"trigger":"keyword","pattern":"准备完成","action":"write","text":"{{note:1}} · {{note:2}}"},
		{"trigger":"keyword","pattern":"分析完成","action":"mouse-right"},
		{"trigger":"keyword","pattern":"可验收","action":"write","text":"请执行 {{note:2}}"},
		{"trigger":"keyword","pattern":"打开","action":"mouse-double"},
		{"trigger":"keyword","pattern":"确认","action":"mouse-left"},
		{"trigger":"keyword","pattern":"状态","action":"fill-match"},
		{"trigger":"keyword","pattern":"进度","action":"fill-line"},
		{"trigger":"keyword","pattern":"备注","action":"fill-clipboard"}
		]}`, nil
	}
	a.patchSettings(func(s *store.Settings) { s.AIEnabled = new(true); s.AIModel = "test" })
	toolsMenu(t, tt, "AI 生成规则")
	d := u.matchDraft
	toolsClick(t, tt, "第一步看到什么，做什么？\n第二步等到什么，再做什么？")
	tt.Type("看到准备完成，写入 @")
	tt.Frame()
	toolsClick(t, tt, n1.Title)
	tt.Type(" · @")
	tt.Frame()
	toolsClick(t, tt, n2.Title)
	tt.Type("。分析完成后右键。可验收时写入「请执行 ")
	tt.Frame()
	toolsClick(t, tt, "@ 引用笔记")
	toolsClick(t, tt, n2.Title)
	tt.Type("」。打开时双击，确认时左键。状态填匹配文字，进度填整行，备注填剪贴板。")
	tt.Frame()
	if len(d.notes) != 2 || strings.Contains(d.prompt, "@") {
		t.Fatal(d.notes, d.prompt)
	}
	toolsClick(t, tt, "生成流程")
	if len(d.flow) != 8 || !slices.Equal(d.flow[0].rule.NoteIDs, []string{n1.ID, n2.ID}) || d.flow[2].rule.Note != n2.ID || d.flow[2].rule.Param != "请执行 {{note}}" {
		t.Fatal(d.prompt, d.noteIssue, tt.Texts())
	}
	flowShot(t, tt, "mention-ai")
	toolsClick(t, tt, "选取点击位置")
	if u.planIndex() != 1 || u.picking == nil || !u.picking.web || u.picking.draft != u.edit {
		t.Fatal("选择位置应打开对应的鼠标步骤")
	}
	a.fuse.cancelScope()
	a.fuseToolsOpen(false)
	inspect := inspectFusePointer
	t.Cleanup(func() { inspectFusePointer = inspect })
	inspectFusePointer = func(pid int32, id uint32, b macos.Rect, x, y float64, browser bool) (macos.FusionWebTarget, bool) {
		return macos.FusionWebTarget{Origin: "https://example.test", Role: "mouse", Page: strings.Repeat("a", 64), X: x, Y: y}, browser
	}
	for i, action := range []string{fuseWrite, fuseMouseRight, fuseWrite, fuseMouseDouble, fuseMouseLeft, fuseFillMatch, fuseFillLine, fuseFillClip} {
		a.fusePlanSelect(i)
		if u.edit.Action != action {
			t.Fatal(i, u.edit)
		}
		if fuseMouse(action) {
			if u.edit.Web.Role != "" {
				t.Fatal("生成时不应自行选定点击位置")
			}
			x := .2 + float64(i)*.1
			a.fuseVerifyPoint(&fuseRegionPick{draft: u.edit, frame: a.fuse.markBounds()}, x, .5)
			if u.edit.Web.X != x || u.edit.Web.Role != "mouse" {
				t.Fatal("手选位置未带入", i, u.edit.Web)
			}
		}
	}
	results := a.fuseSimulate()
	if len(results) != 8 || results[0].value != n1.Text+" · "+n2.Text || results[2].value != "请执行 "+n2.Text || results[5].value != "状态" || results[6].value != "进度" || !strings.Contains(results[7].value, "剪贴板") || *clicks != 0 || field.writes != 0 {
		t.Fatal(results)
	}
	toolsMenu(t, tt, "AI 生成规则")
	if u.matchDraft.prompt != d.prompt || len(u.matchDraft.notes) != 2 {
		t.Fatal("返回 AI 时引用丢失")
	}
}

func TestFuseMentionRejectBadFlow(t *testing.T) {
	a, _, _ := fuseToolsFixture(t)
	a.fuseRuleEdit(actionArea())
	for _, params := range [][]string{{"{{note:2}}", "{{note:1}}"}, {"{{note:1}}"}, {"{{note:1}}", "{{note:3}}"}, {"{{note:1}} {{note:1}} {{note:2}}"}} {
		d := &fuseMatchDraft{prompt: "{{note:1}} 和 {{note:2}}", notes: fuseNoteRefs{"first", "second"}}
		var specs []fuseFlowSpec
		for _, p := range params {
			specs = append(specs, fuseFlowSpec{Trigger: "keyword", Pattern: "ok", Action: fuseCopy, Text: p})
		}
		d.flow = a.fuseDraftFlow(specs)
		d.bindFlowNotes()
		if len(d.flow) != 0 || d.noteIssue == "" {
			t.Fatal(params)
		}
	}
}

func TestFuseMentionAdjacent(t *testing.T) {
	a, _, _ := fuseToolsFixture(t)
	add := func(name string) string {
		n, _, _ := a.store.Add(store.Note{Section: store.SectionInbox, Title: name, Text: "记录" + name})
		return n.ID
	}
	first, second := add("甲"), add("乙")
	for _, title := range []string{"乙", "甲"} {
		_ = a.store.SetTitle(second, title)
		v := a.fuseMentionDisplay(lightTokens, "{{note:1}} {{note:2}}", "", fuseNoteRefs{first, second}, nil)
		if got := v.edit("@"+title, 0); got != "{{note:2}}" {
			t.Fatal("误删了第二篇", title, got)
		}
		if got := v.edit("@甲", 2); got != "{{note:1}}" {
			t.Fatal("误删了第一篇", title, got)
		}
		if got := v.splice(0, 2, "{{note:3}}"); got != "{{note:3}} {{note:2}}" {
			t.Fatal("替换了错误的笔记", got)
		}
	}
}

func TestFuseMultiNoteFlowOrder(t *testing.T) {
	a, _, _ := fuseToolsFixture(t)
	a.fuseRuleEdit(actionArea())
	d := &fuseMatchDraft{prompt: "{{note:3}} {{note:2}} {{note:3}} {{note:1}}", notes: fuseNoteRefs{"A", "B", "C"}}
	d.flow = a.fuseDraftFlow([]fuseFlowSpec{
		{Trigger: "keyword", Pattern: "ok", Action: fuseCopy, Text: "{{note:3}}-{{note:2}}-{{note:3}}"},
		{Trigger: "keyword", Pattern: "next", Action: fuseCopy, Text: "{{note:1}}"},
	})
	d.bindFlowNotes()
	if len(d.flow) != 2 {
		t.Fatal(d.noteIssue)
	}
	first, last := d.flow[0].rule, d.flow[1].rule
	if !slices.Equal(first.NoteIDs, []string{"C", "B"}) || first.Param != "{{note:1}}-{{note:2}}-{{note:1}}" || last.Note != "A" || len(last.NoteIDs) != 0 {
		t.Fatal(first, last)
	}
	fuseSetTemplate(first, "{{note:2}}", first.NoteIDs)
	if first.Note != "B" || first.Param != fuseNoteToken || len(first.NoteIDs) > 0 {
		t.Fatal(first)
	}
}
