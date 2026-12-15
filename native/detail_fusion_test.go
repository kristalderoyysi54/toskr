package main

import (
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/toskr/native/internal/store"
)

func TestDetailFusionRules(t *testing.T) {
	a, _ := testApp(t, "请检查本次变更，按影响范围列出问题。", "另一篇内容")
	x, y := a.store.Notes()[0], a.store.Notes()[1]
	for _, n := range []store.Note{x, y} {
		_ = a.store.SetTitle(n.ID, "审查规范")
	}
	dt := detailTester(t, a, x)
	const label = "引用此笔记的规则"
	if _, ok := dt.Find(label); ok {
		t.Fatal("无引用时不应显示入口")
	}
	const codex = "com.openai.codex"
	const claude = "com.anthropic.claudefordesktop"
	a.appNames = map[string]string{codex: "Codex", claude: "Claude"}
	area := store.FusionRect{W: 1, H: 1}
	st := a.store.Settings()
	st.FusionRules = []store.FusionRule{
		{Kind: fuseArea, ID: "a", Bundle: codex, Area: area, Action: fuseWrite, Param: "私有模板{{note:1}}-{{note:2}}-{{note:1}}", NoteIDs: []string{x.ID, y.ID}, Pattern: "构建完成"},
		{Kind: fuseArea, ID: "b", Bundle: claude, Area: area, Action: fuseCopy, Param: "{{note}}", Note: x.ID, Pattern: "收到审查请求"},
		{Kind: fuseArea, ID: "c", Bundle: codex, Area: area, Action: fuseReply, Note: x.ID, Rows: []int{0}, Pattern: "需要核对哪些内容？"},
		{Kind: fuseArea, ID: "d", Bundle: claude, Area: area, Action: fuseWrite, Note: y.ID, Param: "{{note}}", Pattern: "其他笔记"},
		{Kind: fuseArea, ID: "e", Bundle: claude, Area: area, Action: fuseWrite, Note: x.ID, Param: "普通文本", Pattern: "已解除引用"},
	}
	if err := a.store.SetSettings(st); err != nil {
		t.Fatal(err)
	}
	rules := a.detailRules(x)
	if len(rules) != 3 || rules[2].ID != "c" || len(a.detailRules(y)) != 2 {
		t.Fatal(rules)
	}
	defer func() { curScheme = "default" }()
	for _, theme := range []string{"default", "platinum"} {
		curScheme = theme
		dt = detailTester(t, a, x)
		dt.SetSize(380, 355)
		dt.Frame()
		if err := dt.Click(label); err != nil {
			t.Fatal(err, dt.Texts())
		}
		dt.Frame()
		dt.Advance(400 * time.Millisecond)
		dt.Frame()
		flowShot(t, dt, "references-"+theme)
		if !dt.HasText("收到审查请求") || !dt.HasText("构建完成") || dt.HasText("私有模板") || dt.HasText("其他笔记") || dt.HasText("已解除引用") || dt.HasText(y.Text) {
			t.Fatal(theme, dt.Texts())
		}
		dt.Key(0, ui.KeyEscape)
		dt.Frame()
		if a.detail.refsOpen || a.detail.id != x.ID {
			t.Fatal("Esc 应仅关闭引用列表")
		}
	}
	x.Blur = true
	if len(a.detailRules(x)) != 0 {
		t.Fatal("模糊笔记不能展示引用")
	}
	x.Blur = false
	a.detail.virt = &x
	if len(a.detailRules(x)) != 0 {
		t.Fatal("合并预览不能展示引用")
	}
	a.detail.virt = nil
	st.FusionRules = st.FusionRules[3:]
	if err := a.store.SetSettings(st); err != nil {
		t.Fatal(err)
	}
	dt.Frame()
	if _, ok := dt.Find(label); ok || len(a.detailRules(x)) != 0 {
		t.Fatal("移除规则后仍在显示入口")
	}
}
