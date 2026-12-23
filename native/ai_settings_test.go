package main

import (
	"context"
	"errors"
	"strings"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"

	"github.com/toskr/native/internal/ai"
	"github.com/toskr/native/internal/store"
)

func waitUpd(a *app, cond func() bool) {
	for i := 0; i < 100 && !cond(); i++ {
		time.Sleep(5 * time.Millisecond)
		a.drainUpdates()
	}
}

// 设置 → AI：总开关、提供商预设、获取模型列表并选择、连接测试、删除密钥。
func TestAISettings(t *testing.T) {
	a, _ := testApp(t)
	oldKey, oldList, oldTest, oldDel := aiKey, aiListModels, aiTest, aiDeleteKey
	t.Cleanup(func() { aiKey, aiListModels, aiTest, aiDeleteKey = oldKey, oldList, oldTest, oldDel })
	key := "sk-test"
	aiKey = func() string { return key }
	var gotCfg ai.Config
	aiListModels = func(_ context.Context, cfg ai.Config) ([]string, error) {
		gotCfg = cfg
		return []string{"deepseek-chat", "deepseek-reasoner"}, nil
	}
	aiTest = func(_ context.Context, cfg ai.Config) error { return errors.New("AI 返回 401") }
	aiDeleteKey = func() error { key = ""; return nil }

	a.patchSettings(func(s *store.Settings) { s.AIKeyHost = "api.deepseek.com" })
	a.openSettingsState()
	set := ui.NewTester(a.settingsView, 1040, 4000)
	a.setJump = "AI 智能"
	set.Frame()
	a.setAIEnd = "https://api.deepseek.com"
	set.Frame()
	for _, s := range []string{"AI 智能", "DeepSeek", "通义", "Base URL", "API Key", "已配置", "模型名", "连接测试"} {
		if !set.HasText(s) {
			t.Fatalf("缺 %q：%v", s, set.Texts())
		}
	}
	mustClick(t, set, "OpenAI")
	mustClick(t, set, "DeepSeek")
	set.Frame()
	if a.setAIEnd != "https://api.deepseek.com" {
		t.Fatalf("预设应填入 Base URL：%q", a.setAIEnd)
	}
	if st := a.store.Settings(); st.AIEndpoint != "https://api.deepseek.com" {
		t.Fatalf("改动应保存 %q", st.AIEndpoint)
	}
	set.Click("获取列表")
	waitUpd(a, func() bool { return !a.aiUI.fetching })
	set.Frame()
	if gotCfg.Endpoint != "https://api.deepseek.com" || gotCfg.Key != "sk-test" || !set.HasText("已获取 2 个模型") {
		t.Fatalf("%+v %v", gotCfg, set.Texts())
	}
	set.Click("测试连接")
	waitUpd(a, func() bool { return !a.aiUI.testing })
	if !strings.Contains(a.hudText, "连接失败：AI 返回 401") {
		t.Fatalf("%q", a.hudText)
	}
	a.deleteAIKey()
	set.Frame()
	if key != "" || a.hudText != tr("AI 密钥已删除") || !set.HasText("未配置") {
		t.Fatalf("%q", a.hudText)
	}
}

// 换了服务，原来那把密钥不外发：密钥行写明属于谁，测试连接和各 AI 入口都不发请求；填了新的才放行。
// 模型按家记住，手填的地址切回「自定义」时还在。
func TestAIKeyStaysWithItsHost(t *testing.T) {
	a, _ := testApp(t)
	oldKey, oldTest, oldSave := aiKey, aiTest, aiSaveKey
	t.Cleanup(func() { aiKey, aiTest, aiSaveKey = oldKey, oldTest, oldSave })
	key := "sk-old"
	aiKey = func() string { return key }
	aiSaveKey = func(k string) error { key = k; return nil }
	var sent []ai.Config
	aiTest = func(_ context.Context, cfg ai.Config) error { sent = append(sent, cfg); return nil }
	on := true
	a.patchSettings(func(s *store.Settings) {
		s.AIEnabled, s.AIEndpoint, s.AIModel, s.AIKeyHost = &on, "https://api.deepseek.com", "deepseek-reasoner", "api.deepseek.com"
	})
	a.openSettingsState()
	a.aiUI.keyKnown, a.aiUI.keySaved = true, true
	set := ui.NewTester(a.settingsView, 1040, 4000)
	a.setJump = "AI 智能"
	set.Frame()
	set.Frame()
	pick := func(name, end, model string) {
		t.Helper()
		mustClick(t, set, name)
		set.Frame()
		if a.setAIEnd != end || a.setAIModel != model {
			t.Fatalf("%s：%q %q", name, a.setAIEnd, a.setAIModel)
		}
	}
	pick("OpenAI", "https://api.openai.com", "gpt-4o-mini")
	flowShot(t, set, "ai-key-other")
	if !set.HasText("现有密钥属于 api.deepseek.com，不会发给这里") {
		t.Fatal(set.Texts())
	}
	mustClick(t, set, "测试连接")
	if len(sent) != 0 || a.hudText != "先填这个服务的密钥" {
		t.Fatal("旧密钥不该发给新服务", sent, a.hudText)
	}
	if cfg := a.aiConfig(""); cfg.Key != "" || !cfg.OtherKey {
		t.Fatal("各入口也不该带上旧密钥", cfg)
	}
	if msg, _, row := a.aiMissing(); msg != "还没填这个服务的密钥" || row != "API Key" {
		t.Fatal(msg, row)
	}
	a.setAIKey = "sk-new"
	mustClick(t, set, "覆盖")
	set.Frame()
	mustClick(t, set, "测试连接")
	waitUpd(a, func() bool { return !a.aiUI.testing })
	if len(sent) != 1 || sent[0].Key != "sk-new" || a.store.Settings().AIKeyHost != "api.openai.com" {
		t.Fatal(sent, a.store.Settings().AIKeyHost)
	}

	a.setAIModel = "gpt-x"
	a.saveSettings()
	pick("DeepSeek", "https://api.deepseek.com", "deepseek-reasoner")
	pick("OpenAI", "https://api.openai.com", "gpt-x")
	pick("自定义", "https://api.openai.com", "gpt-x") // 还没手填过：地址留着，在它上面改
	a.setAIEnd, a.setAIModel = "https://gw.example.com/v1", "mine"
	a.saveSettings()
	pick("自定义", "https://gw.example.com/v1", "mine") // 再点一次不清空
	pick("DeepSeek", "https://api.deepseek.com", "deepseek-reasoner")
	pick("自定义", "https://gw.example.com/v1", "mine")
	a.setAIEnd = "http://localhost:3425"
	if cfg := a.aiDraftConfig(); cfg.Key != "" || !cfg.Local() {
		t.Fatal("本机地址照发请求，但不带别家的密钥", cfg)
	}
}

// 本机网关（用户 2026-12-12）：钥匙串里没密钥也能获取模型列表、测试连接；提示写「本机地址可不填」，点空的「保存」给说明。
// 换成远程地址后照旧要求先存密钥。
func TestAISettingsLocalGatewayWithoutKey(t *testing.T) {
	a, _ := testApp(t)
	oldKey, oldList, oldTest := aiKey, aiListModels, aiTest
	t.Cleanup(func() { aiKey, aiListModels, aiTest = oldKey, oldList, oldTest })
	aiKey = func() string { return "" }
	var listed, tested []ai.Config
	aiListModels = func(_ context.Context, cfg ai.Config) ([]string, error) {
		listed = append(listed, cfg)
		return []string{"cursor/claude-haiku-5-5@30"}, nil
	}
	aiTest = func(_ context.Context, cfg ai.Config) error { tested = append(tested, cfg); return nil }

	a.openSettingsState()
	a.setAIEnd, a.setAIModel = "http://127.0.0.1:3425", "cursor/claude-haiku-5-5@30"
	a.aiUI.keyKnown = true
	set := ui.NewTester(a.settingsView, 1040, 4000)
	a.setJump = "AI 智能"
	set.Frame()
	set.Frame()
	if !set.HasText("本机地址可不填；网关要求密钥时再保存") {
		t.Fatalf("本机地址的密钥提示：%v", set.Texts())
	}
	if err := set.Click("保存"); err != nil {
		t.Fatal(err)
	}
	if a.hudText != tr("本机地址不填密钥也能用，可直接测试连接") {
		t.Fatalf("空的保存给说明：%q", a.hudText)
	}
	set.Click("测试连接")
	waitUpd(a, func() bool { return !a.aiUI.testing })
	if len(tested) != 1 || tested[0].Endpoint != "http://127.0.0.1:3425" || a.hudText != tr("AI 连接成功") {
		t.Fatalf("没存密钥也应发测试：%+v %q", tested, a.hudText)
	}
	set.Click("获取列表")
	waitUpd(a, func() bool { return !a.aiUI.fetching })
	if len(listed) != 1 {
		t.Fatalf("没存密钥也应获取列表：%+v %q", listed, a.hudText)
	}
	// 远程地址：照旧要先存密钥，不发请求
	a.setAIEnd = "https://api.deepseek.com"
	set.Frame()
	set.Click("测试连接")
	if len(tested) != 1 || a.hudText != tr("请先填写 AI 密钥") {
		t.Fatalf("远程没密钥不发：%d %q", len(tested), a.hudText)
	}
	if !set.HasText("未配置") {
		t.Fatalf("远程地址的密钥提示：%v", set.Texts())
	}
}

// 「AI 智能」关掉后所有入口不发请求；旧数据没有这个字段时按开启；新装默认关闭（同 Tauri aiEnabled: false）。
func TestAIEnabledGate(t *testing.T) {
	if (store.Settings{}).AIOn() != true || store.DefaultSettings().AIOn() {
		t.Fatal("旧数据按开启，新装默认关闭")
	}
	a, _ := testApp(t)
	off := false
	st := a.store.Settings()
	st.AIEnabled = &off
	_ = a.store.SetSettings(st)
	if !a.aiConfig("").Off {
		t.Fatal("关掉后 aiConfig 应带 Off")
	}
	if _, err := ai.Rewrite(context.Background(), a.aiConfig(""), "", "x"); !errors.Is(err, ai.ErrDisabled) {
		t.Fatal(err)
	}
}

func TestSplitSubtasks(t *testing.T) {
	a, _ := testApp(t)
	old := aiJSON
	t.Cleanup(func() { aiJSON = old })
	var gotUser string
	aiJSON = func(_ ai.Config, system, user string, v any) error {
		gotUser = user
		r := v.(*struct {
			Items []string `json:"items"`
		})
		r.Items = []string{" 列出要点 ", "", "写初稿", "发给老板"}
		return nil
	}
	on := true
	st := a.store.Settings()
	st.AIEnabled = &on
	_ = a.store.SetSettings(st)
	task := a.store.AddTask(store.Task{Text: "写周报", Note: "周五前", Checklist: []store.ChecklistItem{{ID: "c0", Text: "收集数据"}}})
	a.splitSubtasks(task)
	waitUpd(a, func() bool { return a.hudText != tr("AI 正在拆解子任务…") })
	got := a.store.Tasks()[0]
	if len(got.Checklist) != 4 || got.Checklist[1].Text != "列出要点" || !strings.Contains(gotUser, "备注：周五前") || !strings.Contains(gotUser, "已有检查项：收集数据") {
		t.Fatalf("%+v %q", got.Checklist, gotUser)
	}
	a.hudUndo()
	if len(a.store.Tasks()[0].Checklist) != 1 {
		t.Fatal("撤销应整体还原")
	}
}
