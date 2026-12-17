package main

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"slices"
	"strings"
	"sync/atomic"
	"testing"

	"github.com/toskr/native/internal/ai"
	"github.com/toskr/native/internal/macos"
	"github.com/toskr/native/internal/shot"
	"github.com/toskr/native/internal/store"
)

func TestFuseAIPlanEntry(t *testing.T) {
	a, tt, _ := fuseToolsFixture(t)
	tt.SetSize(320, 700)
	a.fuseRuleEdit(actionArea())
	flowShot(t, tt, "entry")
	toolsMenu(t, tt, "AI 生成规则")
	if !tt.HasText("打开 AI 设置") {
		t.Fatal("缺少 AI 设置入口", tt.Texts())
	}
	toolsClick(t, tt, "返回编辑")
	if a.fuse.tools.edit.Pattern != actionArea().Pattern {
		t.Fatal("取消后发生变化")
	}
}

func TestFuseAIPlanPreviewAndRepair(t *testing.T) {
	a, tt, _, input, clicks := webFixture(t)
	f := a.fuse
	u := &f.tools
	f.cur.Bundle, input.front.BundleID, f.cur.App, f.cur.Title = fuseOtty, fuseOtty, "Otty", "私有窗口"
	tt.SetSize(320, 830)
	r := actionArea()
	r.Bundle, r.Action, r.Param, r.Pattern, r.Regex = fuseOtty, fuseWrite, "旧正文", "旧条件", false
	r.Web = store.FusionWebTarget(testOttyTarget())
	orig, err := a.store.SaveFusionRule(r, nil)
	if err != nil {
		t.Fatal(err)
	}
	a.fuseRuleEdit(orig)
	u.example = "私有样例"
	oldAsk, oldKey := aiAsk, aiKey
	t.Cleanup(func() { aiAsk, aiKey = oldAsk, oldKey })
	aiKey = func() string { return "" }
	asked := false
	aiAsk = func(confirmSpec) bool { asked = true; return false }
	const prompt = "第一步看到 ready 就写入 demo 并回车。第二步看到 demo 高亮。第三步看到 done 就按快捷键。"
	var requests atomic.Int32
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, req *http.Request) {
		requests.Add(1)
		var body struct {
			Messages []struct{ Role, Content string }
		}
		if json.NewDecoder(req.Body).Decode(&body) != nil || len(body.Messages) != 2 || body.Messages[1].Content != prompt || !strings.Contains(body.Messages[0].Content, "steps") || strings.ContainsAny(body.Messages[0].Content, "私旧") || strings.Contains(body.Messages[0].Content, r.Web.Label) {
			t.Error("请求包含描述外的私有信息")
		}
		msg := `{"steps":[{"trigger":"keyword","pattern":"ready","action":"write","text":"demo","key":"enter"},{"trigger":"keyword","pattern":"demo","action":"highlight","wait":45},{"trigger":"keyword","pattern":"done","action":"unsupported","issue":"当前不支持全局快捷键，请改选一个动作。","suggestion":"可改用复制匹配行。"}]}`
		raw, _ := json.Marshal(msg)
		_, _ = w.Write([]byte(`{"choices":[{"message":{"role":"assistant","content":` + string(raw) + `}}]}`))
	}))
	defer srv.Close()
	a.patchSettings(func(s *store.Settings) {
		s.AIEnabled = new(true)
		s.AIEndpoint = strings.Replace(srv.URL, "127.0.0.1", "localhost", 1)
		s.AIModel = "test"
	})
	toolsMenu(t, tt, "AI 生成规则")
	d := u.matchDraft
	d.prompt = "联系 alice@example.org"
	toolsClick(t, tt, "生成流程")
	if !asked || requests.Load() != 0 || len(d.flow) > 0 {
		t.Fatal("缺少隐私复核")
	}
	d.prompt = prompt
	toolsClick(t, tt, "生成流程")
	if requests.Load() != 1 || len(d.flow) != 3 || !tt.HasText("不支持") || !tt.HasText("建议") || u.edit.Param != r.Param || u.edit.ID != orig.ID || len(u.plan) != 0 {
		t.Fatal("预览不应影响原稿", tt.Texts())
	}
	flowShot(t, tt, "ai-review")
	toolsClick(t, tt, "带入编辑器")
	if u.planIndex() != 2 || u.editID != "" || u.plan[0].rule.AfterKey != "enter" || u.plan[1].rule.WaitSeconds != 45 || u.plan[0].rule.Web != orig.Web || u.edit.Action != fuseUnsupported {
		t.Fatal(u.planIndex(), u.edit)
	}
	for _, s := range u.plan {
		if s.rule.ID != "" || s.rule.Next != "" || s.rule.Area != orig.Area || !slices.Equal(s.rule.Exclude, orig.Exclude) {
			t.Fatal("关联或监听范围错误")
		}
	}
	if a.fuseCommitPlan(true) == nil || a.fuseCommitPlan(false) == nil || len(a.store.Settings().FusionRules) != 1 || len(u.runs) > 0 {
		t.Fatal("不支持的动作被启用")
	}
	if out := a.fuseSimulate(); len(out) != 3 || out[2].issue == "" {
		t.Fatal(out)
	}
	if tt.HasText("启用一次") || !tt.HasText("第 3 步 · 请在「命中后执行」中选择动作") {
		t.Fatal("未提示如何修复", tt.Texts())
	}
	flowShot(t, tt, "ai-fix")
	toolsClick(t, tt, "复制")
	if out := a.fuseSimulate(); len(out) != 3 || out[2].issue != "" {
		t.Fatal(out)
	}
	toolsClick(t, tt, "编辑步骤 1")
	flowShot(t, tt, "ai-ready")
	toolsClick(t, tt, "仅保存")
	saved := a.store.Settings().FusionRules
	if len(saved) != 4 || saved[0].ID != orig.ID || saved[0].Param != orig.Param || saved[0].Next != "" || saved[1].Next != saved[2].ID || saved[2].Next != saved[3].ID || saved[3].Action != fuseCopy || *clicks > 0 || input.enters > 0 || len(u.runs) > 0 || len(u.history) > 0 || requests.Load() != 1 {
		t.Fatal("原规则被覆盖或出现副作用", saved)
	}
}

func TestFuseAIPlanSelectLocations(t *testing.T) {
	a, tt, _, d, _ := webFixture(t)
	f := a.fuse
	u := &f.tools
	f.cur.Bundle, d.front.BundleID, f.cur.App = "com.openai.codex", "com.openai.codex", "Codex"
	tt.SetSize(319, 840)
	oldKey, oldRewrite := aiKey, aiRewrite
	t.Cleanup(func() { aiKey, aiRewrite = oldKey, oldRewrite })
	aiKey = func() string { return "" }
	aiRewrite = func(ctx context.Context, cfg ai.Config, system, prompt string) (string, error) {
		if !strings.Contains(system, "write") || !strings.Contains(prompt, "第一步") {
			t.Fatal(prompt)
		}
		return `{"steps":[{"trigger":"keyword","pattern":"需要补充","action":"write","text":"请继续"},{"trigger":"regex","pattern":"构建 #([0-9]+)","action":"write","text":"检查 \\1","example":"构建 #42","key":"tab"},{"trigger":"keyword","pattern":"other","action":"write","text":"另一个输入框","input":2}]}`, nil
	}
	a.patchSettings(func(s *store.Settings) { s.AIEnabled = new(true); s.AIModel = "test" })
	flowShot(t, tt, "ai-home")
	toolsMenu(t, tt, "AI 生成规则")
	toolsClick(t, tt, "返回融合工具")
	if u.edit != nil || u.matchDraft != nil {
		t.Fatal("取消后应返回原页面")
	}
	toolsMenu(t, tt, "AI 生成规则")
	toolsClick(t, tt, "填入示例")
	if u.matchDraft.prompt == "" {
		t.Fatal("示例没有填入")
	}
	u.matchDraft.prompt = "第一步看到需要补充，写请继续。第二步提取构建编号，写入检查和编号再按 Tab。第三步看到 other，写入另一个输入框。"
	toolsClick(t, tt, "生成流程")
	if !tt.HasText("待选择") || !tt.HasText("写入文本 · 输入框 2") {
		t.Fatal(tt.Texts())
	}
	flowShot(t, tt, "ai-pick")
	toolsClick(t, tt, "带入并编辑第 1 步")
	if u.edit.Area.W != 0 || u.edit.Web.Role != "" {
		t.Fatal("模型不应指定位置")
	}
	a.fuseApplyArea(&fuseRegionPick{draft: u.edit, frame: f.markBounds(), box: shot.Rect{X: 30, Y: 55, W: 270, H: 155}}, 400, 450)
	u.stopSample()
	target := macos.FusionWebTarget{Origin: "app", Role: "AXTextArea", Page: strings.Repeat("a", 64), X: .45, Y: .91}
	old := inspectFuseInput
	t.Cleanup(func() { inspectFuseInput = old })
	inspectFuseInput = func(int32, uint32, macos.Rect, float64, float64) (macos.FusionWebTarget, bool) { return target, true }
	a.fuseVerifyPoint(&fuseRegionPick{draft: u.edit, frame: f.markBounds()}, .45, .91)
	if u.edit.Web != store.FusionWebTarget(target) || u.plan[1].rule.Web != u.edit.Web || u.plan[2].rule.Web.Role != "" || u.plan[2].rule.Area != u.edit.Area {
		t.Fatal("同组位置复用错误", u.edit, u.plan[1].rule)
	}
	tt.Frame()
	flowShot(t, tt, "ai-jump")
	toolsClick(t, tt, "去设置第 3 步")
	if u.planIndex() != 2 || !tt.HasText("选取输入框") {
		t.Fatal("没有跳转到缺少位置的那一步", tt.Texts())
	}
	target.X = .83
	a.fuseVerifyPoint(&fuseRegionPick{draft: u.edit, frame: f.markBounds()}, .83, .91)
	if out := a.fuseSimulate(); len(out) != 3 || !strings.Contains(out[1].value, "检查 42") || u.plan[0].rule.Web.X == target.X || u.edit.Web.X != target.X {
		t.Fatal(out)
	}
	if len(u.runs) != 0 || len(a.store.Settings().FusionRules) != 0 || len(d.keys) > 0 {
		t.Fatal("生成时不应执行或保存")
	}
}

func TestFuseAIPlanBoundaries(t *testing.T) {
	a, _, _, _, _ := webFixture(t)
	r := testWebRule(fuseWrite)
	a.fuseRuleEdit(r)
	for _, raw := range []string{"", "bad", "{}", strings.Repeat("x", (128<<10)+1), "{\"steps\":[" + strings.Repeat("{},", 64) + "{}]}", `{"steps":[]}`, `{"steps":{}}`} {
		if _, err := parseFuseFlow(raw); err == nil {
			t.Fatal(clipRunes(raw, 80))
		}
	}
	const raw = `{"steps":[
		{"trigger":"keyword","pattern":"ready","action":"write","web":{"role":"AXTextField"}},
		{"trigger":"keyword","pattern":"ready","action":"copy","next":"saved"},
		{"trigger":"keyword","pattern":"ready","action":"save","section":"private"},
		{"trigger":"keyword","pattern":"ready","action":"write","key":"cmd","text":"content","bark":true},
		{"trigger":"keyword","pattern":"ready","action":"run"},
		{"trigger":"keyword","pattern":"ready"},
		{"trigger":"change","action":"highlight"},
		{"trigger":"command","action":"copy"},
		{"trigger":"change","action":"click"},
		{"trigger":"keyword","pattern":"done","action":"notify"},
		{"trigger":"regex","pattern":"^.*$","action":"copy"}
	]}`
	specs, err := parseFuseFlow("```json\n" + raw + "\n```")
	if err != nil || len(specs) != 11 {
		t.Fatal(err, specs)
	}
	plan := a.fuseDraftFlow(specs)
	for i, step := range plan[:8] {
		r := step.rule
		if r.Action != fuseUnsupported || r.AfterKey != "" || r.Bark || r.Param != "" || r.Next != "" || r.Section != "" || r.Web.Role != "" || step.ai.problem == "" {
			t.Fatal(i, r)
		}
		if _, err := a.fuseMakeStep(*r, nil, nil, true); err == nil {
			t.Fatal("错误的动作被接受", i)
		}
	}
	if r := plan[8].rule; !r.Change || r.Action != fuseWebClick || r.Web.Role != "" {
		t.Fatal(r)
	}
	if r := plan[9].rule; r.Action != "" || r.Pattern != "done" {
		t.Fatal(r)
	}
	if _, err := a.fuseMakeStep(*plan[10].rule, nil, nil, false); err == nil {
		t.Fatal("无效正则通过校验")
	}
	if len(a.store.Settings().FusionRules) != 0 || a.fuse.tools.edit.Web != r.Web {
		t.Fatal("已影响原规则")
	}
}

func TestFuseAIPlanOtty(t *testing.T) {
	a, _, _ := fuseToolsFixture(t)
	a.fuse.cur.Bundle = fuseOtty
	target := testOttyTarget()
	a.fuseRuleEdit(store.FusionRule{Kind: fuseArea, Pane: ottyPaneKey(target)})
	plan := a.fuseDraftFlow([]fuseFlowSpec{
		{Trigger: "command", Action: "write", Text: "demo", Key: "enter"},
		{Trigger: "keyword", Pattern: "ERROR", Action: "highlight"},
		{Trigger: "regex", Pattern: "ID ([0-9]+)", Action: "write", Text: "\\1", Key: "enter"},
		{Trigger: "keyword", Pattern: "next", Action: "write", Text: "demo\\n"},
		{Trigger: "keyword", Pattern: "ok", Action: "write", Text: "other", Input: 2},
	})
	if !ottyTarget(macos.FusionWebTarget(plan[0].rule.Web)) || plan[0].rule.TerminalEvent != termCommand || plan[1].rule.Action != fuseUnsupported {
		t.Fatal(plan[0].rule, plan[1].rule)
	}
	for i := range plan {
		_, err := a.fuseMakeStep(*plan[i].rule, nil, nil, false)
		if (err != nil) != (i == 1 || i == 2 || i == 4) {
			t.Fatal(i, err)
		}
	}
	if plan[3].rule.AfterKey != "" || plan[3].rule.Param != "demo\\n" {
		t.Fatal(plan[3].rule)
	}
}

func TestFuseAIPlanCancel(t *testing.T) {
	a, _, _ := fuseToolsFixture(t)
	oldKey, oldRewrite := aiKey, aiRewrite
	t.Cleanup(func() { aiKey, aiRewrite = oldKey, oldRewrite })
	aiKey = func() string { return "" }
	a.patchSettings(func(s *store.Settings) { s.AIEnabled = new(true); s.AIModel = "test" })
	a.fuseRuleEdit(actionArea())
	u := &a.fuse.tools
	d := &fuseMatchDraft{mode: matchFlow, prompt: "第一步复制 ERROR"}
	u.startMatch(d)
	aiRewrite = func(ctx context.Context, _ ai.Config, _, _ string) (string, error) {
		a.fuseToolsSwitch(a.fuse.cur, nil)
		a.fuseRuleEdit(store.FusionRule{Kind: fuseArea, Pattern: "新规则"})
		if ctx.Err() == nil {
			t.Fatal("切换窗口未取消")
		}
		return `{"steps":[{"trigger":"keyword","pattern":"ERROR","action":"copy"}]}`, nil
	}
	a.fuseGenerateMatch()
	if len(d.flow) != 0 || u.matchDraft != nil || u.edit.Pattern != "新规则" {
		t.Fatal("过期结果回填")
	}
}
