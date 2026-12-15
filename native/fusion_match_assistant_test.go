package main

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync/atomic"
	"testing"

	"github.com/toskr/native/internal/ai"
	"github.com/toskr/native/internal/store"
)

func TestFuseMatchSimple(t *testing.T) {
	for _, test := range []struct {
		kind             int
		words, hit, miss string
	}{
		{0, "失败， [Err]+ ,a|b, ,c\\d", "file [ERR]+", "err"},
		{0, "foo|bar,xyz", "a foo|bar", "foo"},
		{1, "description:", "Description: foo", "a description:"},
		{2, "(ok)?", "build (OK)?", "(ok)? ok"},
		{3, "版本: 1.0, A", "版本: 1.0, a", "版本: 110, A"},
	} {
		r := store.FusionRule{Kind: fuseArea, Pattern: fuseSimplePattern(test.kind, test.words), Regex: true}
		re, err := fuseCompile(r)
		kind, words := fuseSimpleFields(r)
		if err != nil || !fuseHasMatch(re, test.hit) || fuseHasMatch(re, test.miss) || kind != test.kind || fuseSimplePattern(kind, words) != r.Pattern || strings.Contains(fuseCondition(r), "(?i:") {
			t.Fatal(test, r.Pattern, err, words)
		}
	}
	if fuseSimplePattern(0, ",，   ") != "" {
		t.Fatal("空关键词")
	}
	for _, s := range []string{"(?i:a.*)", "(?i:(a))", "^(?i:a|b)$", "(?i:a,b)", "(?i:a\\x20b)"} {
		if _, words := fuseSimpleFields(store.FusionRule{Pattern: s, Regex: true}); words != "" {
			t.Fatal("误改手写正则", s)
		}
	}
}

func TestFuseMatchSimpleEditor(t *testing.T) {
	a, tt, _, input, clicks := webFixture(t)
	tt.SetSize(320, 700)
	u := &a.fuse.tools
	orig := testWebRule(fuseWebClick)
	a.fuseRuleEdit(orig)
	flowShot(t, tt, "match-editor")
	toolsClick(t, tt, "简单匹配")
	toolsClick(t, tt, "包含任一词")
	if err := tt.ChooseMenuItem("开头是"); err != nil {
		t.Fatal(err, tt.Menu())
	}
	tt.Frame()
	toolsClick(t, tt, "填写要匹配的文字")
	tt.Type("[ERROR]")
	tt.Frame()
	u.matchDraft.positive = "[error] 构建失败"
	u.matchDraft.negative = "[ERROR] 结束"
	tt.Frame()
	if tt.HasText("采用匹配条件") {
		t.Fatal("反例命中仍可提交")
	}
	u.matchDraft.negative = "已处理 [ERROR]"
	tt.Frame()
	flowShot(t, tt, "match-simple")
	toolsClick(t, tt, "采用匹配条件")
	if u.edit.Web != orig.Web || u.edit.Action != orig.Action || !u.edit.Regex || u.example != "[error] 构建失败" || *clicks != 0 || input.enters != 0 || len(u.runs) != 0 || len(a.store.Settings().FusionRules) != 0 {
		t.Fatal("误改目标或执行了动作", u.edit)
	}
	toolsClick(t, tt, "仅保存")
	if len(a.store.Settings().FusionRules) != 1 {
		t.Fatal(tt.Texts())
	}
	a.fuseRuleEdit(a.store.Settings().FusionRules[0])
	toolsClick(t, tt, "简单匹配")
	if u.matchDraft.kind != 1 || u.matchDraft.words != "[ERROR]" {
		t.Fatal("重开条件丢失")
	}
	toolsClick(t, tt, "返回编辑")
	u.edit.Change = true
	tt.Frame()
	if tt.HasText("简单匹配") || tt.HasText("AI 写条件") {
		t.Fatal("画面变化不应展示文字条件")
	}
}

func TestFuseMatchExtract(t *testing.T) {
	a := &app{}
	for _, test := range []struct {
		value, other string
		kind         int
	}{
		{"4021", "153", 0}, {"DEV-42", "BUG-99", 1}, {"/tmp/a b.txt", "~/项目/测试.go", 2}, {"hello world", "重新 构建", 3},
	} {
		d := fuseExtractDraft("构建 [a]+ ", test.value, " 完成.")
		r := store.FusionRule{Kind: fuseArea, Regex: true, Pattern: d.pattern(), Action: fuseCopy, Param: "\\1"}
		re, err := fuseCompile(r)
		if err != nil || d.kind != test.kind || !fuseHasMatch(re, d.positive) || fuseHasMatch(re, "构建 aaa "+test.value+" 完成.") {
			t.Fatal(d, err)
		}
		if value, issue := a.fuseRenderParam(r, re, d.before+test.other+d.after); value != test.other || issue != "" {
			t.Fatal(value, issue)
		}
	}
}

func TestFuseMatchDrag(t *testing.T) {
	a, tt, _ := fuseToolsFixture(t)
	tt.SetSize(320, 830)
	f := a.fuse
	u := &f.tools
	r := actionArea()
	r.Pattern, r.Regex, r.Action = "", false, fuseCopy
	a.fuseRuleEdit(r)
	a.fusePlanAdd()
	u.edit.Action = fuseCopy
	u.startSample(f.cur)
	line := "构建 4021 失败"
	u.sample.accept(fuseScan{}, []string{"构建 4021 成功", line})
	settled(tt, false)
	b, ok := tt.Find(line)
	if !ok {
		t.Fatal(tt.Texts())
	}
	y := b.Y + b.H/2
	tt.Press(b.X+27, y)
	tt.Move(b.X+55, y)
	tt.Release(b.X+55, y)
	tt.Frame()
	flowShot(t, tt, "match-drag")
	toolsClick(t, tt, "提取变量")
	d := u.matchDraft
	if d == nil || d.value != "4021" || d.before != "构建 " || d.after != " 失败" || u.sample != nil {
		t.Fatal(d, tt.Texts())
	}
	d.negative = "构建 4021 成功"
	flowShot(t, tt, "match-extract")
	toolsClick(t, tt, "采用匹配条件")
	if u.matchDraft != nil || u.sample == nil || u.plan[1].sample != line || u.plan[0].sample != "" || u.plan[0].rule.Pattern != "" {
		t.Fatal("没有隔离当前步骤或预览未恢复")
	}
	toolsClick(t, tt, "关闭预览")
	toolsClick(t, tt, "变量")
	if err := tt.ChooseMenuItem("分组 1"); err != nil {
		t.Fatal(err, tt.Menu())
	}
	tt.Frame()
	toolsClick(t, tt, "试跑")
	if u.edit.Param != "\\1" || !strings.Contains(u.feedback, "\n4021") || len(u.runs) > 0 || len(a.store.Settings().FusionRules) > 0 {
		t.Fatal(u.edit.Param, u.feedback)
	}
}

const matchResponse = `{"pattern":"^构建 #([0-9]+) 失败$","summary":"只提取失败构建的编号","positive":"构建 #4021 失败","negative":"构建 #4021 成功"}`

func TestFuseMatchAI(t *testing.T) {
	a, tt, _, input, clicks := webFixture(t)
	tt.SetSize(320, 660)
	u := &a.fuse.tools
	orig := testWebRule(fuseWebSend)
	a.fuseRuleEdit(orig)
	u.example = "私有样例"
	oldAsk, oldKey := aiAsk, aiKey
	t.Cleanup(func() { aiAsk, aiKey = oldAsk, oldKey })
	asked := false
	aiKey = func() string { return "" }
	aiAsk = func(confirmSpec) bool { asked = true; return false }
	var requests atomic.Int32
	const prompt = "只在构建失败时提取 # 后面的数字"
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, req *http.Request) {
		requests.Add(1)
		var payload struct {
			Messages []struct{ Role, Content string }
		}
		if json.NewDecoder(req.Body).Decode(&payload) != nil || len(payload.Messages) != 2 || payload.Messages[0].Role != "system" || strings.ContainsAny(payload.Messages[0].Content, "私构建") || payload.Messages[1].Role != "user" || payload.Messages[1].Content != prompt {
			t.Error("请勿附带原规则、样例、笔记或画面")
		}
		raw, _ := json.Marshal(matchResponse)
		_, _ = w.Write([]byte("{\"choices\":[{\"message\":{\"role\":\"assistant\",\"content\":" + string(raw) + "}}]}"))
	}))
	defer srv.Close()
	toolsClick(t, tt, "AI 写条件")
	toolsClick(t, tt, "打开 AI 设置")
	if a.setJump != "AI 智能" || requests.Load() != 0 {
		t.Fatal("未启用 AI")
	}
	a.patchSettings(func(s *store.Settings) {
		s.AIEnabled = new(true)
		s.AIEndpoint = strings.Replace(srv.URL, "127.0.0.1", "localhost", 1)
		s.AIModel = "test"
	})
	d := u.matchDraft
	d.prompt = "提醒 alice@example.org"
	toolsClick(t, tt, "生成条件")
	if !asked || requests.Load() != 0 || d.idea != nil {
		t.Fatal("隐私复核未生效")
	}
	d.prompt = prompt
	toolsClick(t, tt, "生成条件")
	if requests.Load() != 1 || d.idea == nil || u.edit.Pattern != orig.Pattern || !tt.HasText("4021") {
		t.Fatal(tt.Texts())
	}
	flowShot(t, tt, "match-ai")
	d.negative = "构建 #18 失败"
	tt.Frame()
	if tt.HasText("采用匹配条件") {
		t.Fatal("反例误匹配")
	}
	d.negative = d.idea.Negative
	u.edit.Param = "\\2"
	tt.Frame()
	if tt.HasText("采用匹配条件") {
		t.Fatal("旧模板失效")
	}
	u.edit.Param = orig.Param
	toolsClick(t, tt, "采用匹配条件")
	if u.edit.Param != orig.Param || !strings.Contains(u.feedback, "4021") || requests.Load() != 1 || *clicks != 0 || input.enters != 0 || len(u.runs) > 0 || len(a.store.Settings().FusionRules) > 0 {
		t.Fatal("AI 只能生成匹配草稿", u.feedback, tt.Texts())
	}
}

func TestFuseMatchAICancel(t *testing.T) {
	a, _, _ := fuseToolsFixture(t)
	oldKey, oldRewrite := aiKey, aiRewrite
	t.Cleanup(func() { aiKey, aiRewrite = oldKey, oldRewrite })
	aiKey = func() string { return "" }
	a.patchSettings(func(s *store.Settings) { s.AIEnabled = new(true) })
	u := &a.fuse.tools
	a.fuseRuleEdit(actionArea())
	d := &fuseMatchDraft{mode: matchAI, prompt: "构建"}
	u.startMatch(d)
	aiRewrite = func(ctx context.Context, _ ai.Config, _, _ string) (string, error) {
		a.fuseToolsSwitch(a.fuse.cur, nil)
		a.fuseRuleEdit(store.FusionRule{Kind: fuseArea, Pattern: "新规则"})
		if ctx.Err() == nil {
			t.Fatal("未取消")
		}
		return matchResponse, nil
	}
	a.fuseGenerateMatch()
	if d.idea != nil || u.matchDraft != nil || u.edit.Pattern != "新规则" {
		t.Fatal("过期结果回填")
	}
	for _, s := range []string{"bad", "{}", strings.Replace(matchResponse, "([0-9]+)", "(?=x)", 1), strings.Replace(matchResponse, "成功", "失败", 1), strings.Replace(matchResponse, "([0-9]+)", "x", 1), strings.Replace(matchResponse, "^构建 #([0-9]+) 失败$", ".*", 1)} {
		if _, err := parseFuseMatchIdea(s); err == nil {
			t.Fatal("无效 AI 条件", s)
		}
	}
}

func TestFuseMatchBoundTerminal(t *testing.T) {
	a, tt, _ := fuseToolsFixture(t)
	tt.SetSize(320, 740)
	f := a.fuse
	u := &f.tools
	f.cur.Bundle, f.cur.App, f.cur.Title = fuseOtty, "Otty", "npm init"
	target := testOttyTarget()
	r := store.FusionRule{Kind: fuseArea, Pane: ottyPaneKey(target), Action: fuseWrite, Web: store.FusionWebTarget(target), Param: "demo", AfterKey: "enter"}
	a.fuseRuleEdit(r)
	toolsClick(t, tt, "简单匹配")
	u.matchDraft.kind, u.matchDraft.words = 3, "description:"
	u.matchDraft.negative = "description: demo"
	toolsClick(t, tt, "采用匹配条件")
	re, err := fuseCompile(*u.edit)
	if err != nil || !fuseHasMatch(re, "Description:") || fuseHasMatch(re, "description: demo") || u.edit.Param != r.Param || u.edit.Pane != r.Pane || !strings.Contains(u.feedback, "demo ↵") || len(u.runs) > 0 {
		t.Fatal(u.edit, u.feedback)
	}
	flowShot(t, tt, "match-otty")
	toolsClick(t, tt, "编辑正则")
	tt.Frame()
	if !u.matchRaw || u.edit.Pattern != fuseSimplePattern(3, "description:") {
		t.Fatal(tt.Texts())
	}
	u.edit.Param = "\\1"
	u.startMatch(fuseExtractDraft("ID ", "42", ""))
	tt.Frame()
	if tt.HasText("采用匹配条件") {
		t.Fatal("不应允许捕获内容与自动回车组合")
	}
	toolsClick(t, tt, "返回编辑")
	f.cur.Bundle, f.cur.App = fuseAlma, "Alma"
	a.fuseRuleEdit(store.FusionRule{Kind: fuseArea, Pane: herdrTestID, Pattern: "ready"})
	toolsClick(t, tt, "简单匹配")
	u.matchDraft.words = "ready，完成"
	toolsClick(t, tt, "采用匹配条件")
	re, err = fuseCompile(*u.edit)
	if err != nil || !fuseHasMatch(re, "READY") || !fuseHasMatch(re, "已完成") || u.edit.Pane != herdrTestID {
		t.Fatal(u.edit)
	}
	u.edit.TerminalEvent = termQuiet
	tt.Frame()
	if tt.HasText("AI 写条件") || tt.HasText("简单匹配") {
		t.Fatal("终端事件误显示条件")
	}
}
