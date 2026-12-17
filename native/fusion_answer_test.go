package main

import (
	"bytes"
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"sync/atomic"
	"testing"

	"github.com/egoist/mygo/ui"
	"github.com/toskr/native/internal/ai"
	"github.com/toskr/native/internal/store"
)

func answerFixture(t *testing.T) (*app, *ui.Tester) {
	t.Helper()
	a, _, _, _ := fuseTestApp(t)
	a.fuseEnterTarget()
	slot := a.fuse.cur
	slot.Bundle, slot.App, slot.Title = "com.openai.codex", "Codex", "查看当前功能修改"
	a.fuseToolsOpen(false)
	tt := ui.NewTester(a.panelView, 320, 620)
	a.fuseRuleEdit(store.FusionRule{Kind: fuseAnswer})
	tt.Frame()
	return a, tt
}

func TestFuseAnswerFromScratch(t *testing.T) {
	a, tt := answerFixture(t)
	u := &a.fuse.tools
	toolsClick(t, tt, "发版")
	u.example = "发版说明"
	toolsClick(t, tt, "试跑")
	if !strings.Contains(u.feedback, "问号") {
		t.Fatal("无问号时应区分选文与自动触发")
	}
	u.example = "发版前要检查什么？"
	toolsClick(t, tt, "试跑")
	if u.feedback != "样例命中，未执行任何操作" || len(a.store.Notes()) != 0 || len(u.runs) != 0 {
		t.Fatal("试跑不能写入或启用", u.feedback)
	}
	toolsClick(t, tt, "保存笔记并启用规则")
	if len(a.store.Notes()) != 0 || u.edit == nil {
		t.Fatal("没有授权行仍然保存")
	}
	tt.Scroll(160, 300, 0, 300) // 保存按钮固定在底部，编辑页下半要滚上来
	toolsClick(t, tt, "发布前等我确认。")
	u.edit.Regex, u.edit.Pattern = true, "["
	toolsClick(t, tt, "保存笔记并启用规则")
	if len(a.store.Notes()) != 0 || len(a.store.Settings().FusionRules) != 0 {
		t.Fatal("错误条件留下孤立笔记")
	}
	u.edit.Regex, u.edit.Pattern = false, "发版"
	toolsClick(t, tt, "保存笔记并启用规则")
	rules := a.store.Settings().FusionRules
	if len(rules) != 1 || len(a.store.Notes()) != 1 || u.edit != nil {
		t.Fatalf("笔记与规则未一起保存 %v", tt.Texts())
	}
	run := u.runs[rules[0].ID]
	if run == nil || !a.fuseConsider(run, "发版前要检查什么？") || strings.Join(run.pending.text, "\n") != "发布前等我确认。" {
		t.Fatal("必须只使用授权内容")
	}
	if err := a.store.Flush(); err != nil {
		t.Fatal(err)
	}
	reopened, err := store.OpenDir(a.store.Dir(), bytes.Repeat([]byte{1}, 32))
	if err != nil {
		t.Fatal(err)
	}
	if n, ok := reopened.Note(rules[0].Note); !ok || n.Text != fuseAnswerIdeas()[2].Reply || len(reopened.Settings().FusionRules) != 1 {
		t.Fatal("重开后笔记或规则丢失")
	}
}

func TestFuseAnswerManualAndCancel(t *testing.T) {
	a, tt := answerFixture(t)
	u := &a.fuse.tools
	toolsClick(t, tt, "写下希望补全的内容，每行一条")
	tt.Type("只运行单元测试")
	tt.Frame()
	toolsClick(t, tt, "允许取用上面这一行")
	if len(u.edit.Rows) != 1 {
		t.Fatal("未勾选")
	}
	toolsClick(t, tt, "写下希望补全的内容，每行一条")
	tt.Type("。")
	tt.Frame()
	before := u.answer.body
	if u.edit.Digest != "" || len(u.edit.Rows) != 0 || !strings.Contains(before, "。") {
		t.Fatal("正文变更应清空授权", before, u.edit)
	}
	toolsClick(t, tt, "技术栈")
	if u.answer.body != before || u.answer.proposal == nil {
		t.Fatal("示例覆盖了手写内容")
	}
	toolsClick(t, tt, "取消")
	toolsClick(t, tt, "已有笔记")
	toolsClick(t, tt, "新建笔记")
	if u.answer.body != before || u.edit.Note != "" {
		t.Fatal("切换来源丢失草稿")
	}
	toolsClick(t, tt, "返回融合工具")
	if len(a.store.Notes()) != 0 || len(a.store.Settings().FusionRules) != 0 || u.answer.body != "" {
		t.Fatal("取消后残留笔记或规则")
	}
}

func TestFuseAnswerDuplicateAndBlur(t *testing.T) {
	a, tt := answerFixture(t)
	n, _, _ := a.store.Add(store.Note{Section: store.SectionInbox, Text: fuseAnswerIdeas()[0].Reply, Blur: true})
	toolsClick(t, tt, "技术栈")
	toolsClick(t, tt, "允许取用上面这一行")
	toolsClick(t, tt, "保存笔记并启用规则")
	if len(a.store.Notes()) != 1 || len(a.store.Settings().FusionRules) != 0 || len(a.fuse.tools.runs) != 0 {
		t.Fatal("不能复用模糊笔记")
	}
	_ = a.store.SetBlur(n.ID, false)
	toolsClick(t, tt, "保存笔记并启用规则")
	if rules := a.store.Settings().FusionRules; len(rules) != 1 || len(a.store.Notes()) != 1 || rules[0].Note != n.ID {
		t.Fatal("相同笔记应复用", rules)
	}
}

func TestFuseAnswerExistingSource(t *testing.T) {
	a, tt, _ := fuseToolsFixture(t)
	a.fuseRuleEdit(store.FusionRule{Kind: fuseAnswer})
	tt.Frame()
	toolsClick(t, tt, "已有笔记")
	toolsClick(t, tt, "开发框架 Go + mygo")
	toolsClick(t, tt, "支持 arm64、amd64")
	u := &a.fuse.tools
	before := *u.edit
	toolsClick(t, tt, "技术栈")
	if u.edit.Note != before.Note || u.edit.Digest == "" || u.edit.Digest != before.Digest || u.answer.body != "" {
		t.Fatal("已有笔记模式下示例只能填写条件与问句")
	}
	toolsClick(t, tt, "保存并启用")
	if rules := a.store.Settings().FusionRules; len(rules) != 1 || rules[0].Note != before.Note || len(a.store.Notes()) != 1 {
		t.Fatal("不应另存示例笔记")
	}
	toolsClick(t, tt, "编辑规则")
	toolsClick(t, tt, "新建笔记")
	if u.edit.Note != "" || u.edit.Digest != "" || len(u.edit.Rows) > 0 {
		t.Fatal("切换来源时不能沿用旧授权")
	}
	u.answer.body = "改用 Swift"
	toolsClick(t, tt, "允许取用上面这一行")
	toolsClick(t, tt, "保存笔记并启用规则")
	if rules := a.store.Settings().FusionRules; len(rules) != 1 || rules[0].Note == before.Note || len(a.store.Notes()) != 2 {
		t.Fatal("修改规则时必须保留原笔记，不能多建规则")
	}
}

func TestFuseAnswerShots(t *testing.T) {
	dir := os.Getenv("TOSKR_SHOT_DIR")
	if dir == "" {
		t.Skip("set TOSKR_SHOT_DIR")
	}
	a, tt := answerFixture(t)
	shot := func(name string) {
		for _, mode := range []string{"light", "dark"} {
			settled(tt, mode == "dark")
			save(t, filepath.Join(dir, name+"-"+mode+".png"), tt.Image())
		}
	}
	shot("start")
	toolsClick(t, tt, "AI 起草规则")
	shot("disabled")
	a.patchSettings(func(s *store.Settings) { s.AIEnabled = new(true) })
	a.fuse.tools.answer.prompt = "问到测试时，提醒先跑单元测试"
	shot("ai")
	toolsClick(t, tt, "取消")
	toolsClick(t, tt, "发版")
	toolsClick(t, tt, "试跑")
	tt.Scroll(160, 300, 0, 300)
	toolsClick(t, tt, "发布前等我确认。")
	shot("example")
	old := langEN.Load()
	defer langEN.Store(old)
	langEN.Store(true)
	a.fuseRuleEdit(store.FusionRule{Kind: fuseAnswer})
	a.fuse.tools.offerAnswer(fuseAnswerIdeas()[1])
	shot("english")
}

func TestFuseAnswerAI(t *testing.T) {
	a, tt := answerFixture(t)
	u := &a.fuse.tools
	oldAsk, oldKey := aiAsk, aiKey
	t.Cleanup(func() { aiAsk, aiKey = oldAsk, oldKey })
	asked := false
	aiAsk = func(confirmSpec) bool { asked = true; return false }
	aiKey = func() string { return "" }
	var requests atomic.Int32
	const prompt = "问到语言时提示用 Go"
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, req *http.Request) {
		requests.Add(1)
		var data struct {
			Messages []struct{ Role, Content string }
		}
		if json.NewDecoder(req.Body).Decode(&data) != nil || len(data.Messages) != 2 ||
			data.Messages[0].Role != "system" || strings.Contains(data.Messages[0].Content, "私人笔记") ||
			strings.Contains(data.Messages[0].Content, "查看当前功能修改") ||
			data.Messages[1].Role != "user" || data.Messages[1].Content != prompt {
			t.Error("不应附加笔记、匹配条件或对话信息")
		}
		_, _ = w.Write([]byte(`{"choices":[{"message":{"role":"assistant","content":"{\"keyword\":\"语言\",\"question\":\"用什么语言？\",\"reply\":\"使用 Go。\"}"}}]}`))
	}))
	defer srv.Close()
	toolsClick(t, tt, "AI 起草规则")
	toolsClick(t, tt, "打开 AI 设置")
	if a.setJump != "AI 智能" || requests.Load() != 0 {
		t.Fatal("未启用 AI 时应提供设置入口")
	}
	a.patchSettings(func(s *store.Settings) {
		s.AIEnabled = new(true)
		s.AIEndpoint = strings.Replace(srv.URL, "127.0.0.1", "localhost", 1)
		s.AIModel = "test"
	})
	_, _, _ = a.store.Add(store.Note{Text: "私人笔记", Section: store.SectionInbox})
	u.answer.prompt = "联系 alice@example.org"
	toolsClick(t, tt, "生成草稿")
	if !asked || requests.Load() != 0 || u.edit.Pattern != "" || !u.answer.assistant {
		t.Fatal("拒绝后不应发出请求或修改规则")
	}
	u.answer.prompt = prompt
	toolsClick(t, tt, "生成草稿")
	if requests.Load() != 1 || u.edit.Pattern != "语言" || u.edit.Regex || u.example != "用什么语言？" || u.answer.body != "使用 Go。" || len(u.edit.Rows) != 0 ||
		len(a.store.Notes()) != 1 || len(a.store.Settings().FusionRules) != 0 || len(u.runs) != 0 {
		t.Fatalf("结果只能成为未授权草稿 %v", tt.Texts())
	}
	toolsClick(t, tt, "试跑")
	toolsClick(t, tt, "允许取用上面这一行")
	toolsClick(t, tt, "保存笔记并启用规则")
	if len(u.runs) != 1 || len(a.store.Notes()) != 2 || requests.Load() != 1 {
		t.Fatal("确认后只应新增一篇笔记并启用一条规则")
	}
}

func TestFuseAnswerCancelAI(t *testing.T) {
	a, tt := answerFixture(t)
	oldKey, oldRewrite := aiKey, aiRewrite
	t.Cleanup(func() { aiKey, aiRewrite = oldKey, oldRewrite })
	aiKey = func() string { return "" }
	a.patchSettings(func(s *store.Settings) { s.AIEnabled = new(true) })
	u := &a.fuse.tools
	toolsClick(t, tt, "AI 起草规则")
	u.answer.prompt = "测试"
	aiRewrite = func(ctx context.Context, _ ai.Config, _, _ string) (string, error) {
		a.fuseToolsSwitch(a.fuse.cur, nil)
		a.fuseRuleEdit(store.FusionRule{Kind: fuseAnswer, Pattern: "另一窗口"})
		if ctx.Err() == nil {
			t.Fatal("切窗未取消")
		}
		return `{"keyword":"测试","question":"怎么测试？","reply":"试跑"}`, nil
	}
	a.fuseDraftAnswer()
	if u.edit.Pattern != "另一窗口" || u.answer.body != "" || u.answer.proposal != nil || u.answer.prompt != "" {
		t.Fatal("过期返回修改了下一份草稿")
	}
}

func TestFuseAnswerValidate(t *testing.T) {
	for _, raw := range []string{
		"bad", "{}", `{"keyword":"买","question":"卖什么？","reply":"答"}`,
		`{"keyword":"买","question":"买","reply":"答"}`,
		`{"keyword":".*","question":"提问？","reply":"答"}`,
		`{"keyword":"买","question":"买什么？","reply":" "}`,
	} {
		if _, err := parseAnswerIdea(raw); err == nil {
			t.Fatal("无效建议未拦截", raw)
		}
	}
	for _, idea := range fuseAnswerIdeas() {
		raw, _ := json.Marshal(idea)
		if x, err := parseAnswerIdea("```json\n" + string(raw) + "\n```"); err != nil || x != idea {
			t.Fatal("示例无法匹配", idea, err)
		}
	}
}
