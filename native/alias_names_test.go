package main

import (
	"slices"
	"strings"
	"testing"

	"github.com/egoist/mygo/ui"

	"github.com/toskr/native/internal/core"
	"github.com/toskr/native/internal/macos"
	"github.com/toskr/native/internal/store"
)

// 一条化名可以有几种叫法、英文可以不分大小写：都换成同一个占位符，还原写回第一个；旧词条仍区分大小写。
func TestAliasNamesMatch(t *testing.T) {
	dict := []store.AliasEntity{
		{ID: "1", OriginalText: "张三", Others: []string{"三哥"}, Placeholder: "[USER_01]"},
		{ID: "2", OriginalText: "Acme", IgnoreCase: true, Placeholder: "[MERCHANT_01]"},
		{ID: "3", OriginalText: "Beta", Placeholder: "[MERCHANT_02]"},
	}
	out, n := core.ApplyAliases("İ 三哥和张三去 ACME、acme、Beta、beta", dict)
	if n != 5 || out != "İ [USER_01]和[USER_01]去 [MERCHANT_01]、[MERCHANT_01]、[MERCHANT_02]、beta" {
		t.Fatalf("%d %q", n, out)
	}
	if back, _ := core.RestoreAliases(out, dict); !strings.HasPrefix(back, "İ 张三和张三去 Acme、Acme") {
		t.Fatalf("%q", back)
	}
	for _, x := range []struct {
		name string
		used bool
	}{{"三哥", true}, {"ACME", true}, {"beta", false}} {
		if got := core.AliasOriginalIssue(x.name, dict, "") != ""; got != x.used {
			t.Fatalf("%s 查重 %v", x.name, got)
		}
	}
	if core.AliasNameIssue("beta", true, dict, "") == "" {
		t.Fatal("新词条不分大小写时，和旧的 Beta 会抢同一处，要拦下")
	}
	if got := store.SplitAliasNames(" 老张、三哥，三哥; Acme, Inc.\n"); !slices.Equal(got, []string{"老张", "三哥", "Acme, Inc."}) {
		t.Fatalf("%q", got)
	}
}

// 设置里编辑词条：填其他叫法、关掉「不分大小写」；和别的词条重名时说明是哪一个。
func TestAliasEditNames(t *testing.T) {
	a, _ := testApp(t)
	_ = a.addAliasEntity("USER", "张三")
	_ = a.addAliasEntity("MERCHANT", "Acme")
	es := a.store.Settings().AliasEntities
	if es[0].IgnoreCase || !es[1].IgnoreCase {
		t.Fatalf("新建的英文词条默认不分大小写 %+v", es)
	}
	set := settingsAt(t, a, "粘贴与隐私")
	a.setJump = "隐私保护"
	set.Frame()
	set.Frame()
	mustClick(t, set, "+ 添加")
	set.Frame()
	if !set.HasText("按写法逐字匹配，英文不分大小写") {
		t.Fatal(set.Texts())
	}
	flowShot(t, set, "alias-add")
	mustClick(t, set, "取消")
	set.Frame()
	mustClick(t, set, "编辑词条")
	set.Frame()
	if set.HasText("英文不分大小写") {
		t.Fatal("没有英文时不出这个开关")
	}
	a.aliasUI.editOthers = "三哥、acme"
	set.Frame()
	if !set.HasText("英文不分大小写") {
		t.Fatal("有英文叫法时出开关")
	}
	mustClick(t, set, "保存")
	set.Frame()
	if a.aliasUI.editID == "" || !set.HasText("「acme」：该原文已存在于词典") {
		t.Fatalf("重名要拦下 %v", set.Texts())
	}
	shotLD(t, a, set, "alias-edit")
	a.aliasUI.editOthers = "三哥、老张"
	set.Frame()
	mustClick(t, set, "保存")
	set.Frame()
	if e := a.store.Settings().AliasEntities[0]; a.aliasUI.editID != "" || !slices.Equal(e.Others, []string{"三哥", "老张"}) || e.Placeholder != "[USER_01]" {
		t.Fatalf("%+v", e)
	}
	st := a.store.Settings()
	st.AliasEntities[1].IgnoreCase = false
	_ = a.store.SetSettings(st)
	set.Frame()
	if !set.HasText("Acme  区分大小写") {
		t.Fatalf("旧的英文词条要写明 %v", set.Texts())
	}
	shotLD(t, a, set, "alias-list")
}

// 预检里每行带命中处前后几个字，误伤能看出来。
func TestPreflightAliasContext(t *testing.T) {
	a, _ := openCheck(t, "武当派的祖师是张三丰，和 ACME 没有关系")
	a.dismissPending()
	_ = a.addAliasEntity("USER", "张三")
	_ = a.addAliasEntity("MERCHANT", "Acme")
	a.target = macos.FrontApp{PID: 42, Name: "Cursor"}
	a.checkSend(a.store.Notes())
	a.pf.aliasOpen = true
	tt := ui.NewTester(a.panelView, 380, 760)
	tt.Frame()
	tt.Advance(1e9)
	tt.Frame()
	if !tt.HasText("…当派的祖师是[张三]丰，和 AC… → [USER_01]") || !tt.HasText("，和 [ACME] 没有关系 → [MERCHANT_01]") {
		t.Fatal(tt.Texts())
	}
	shotLD(t, a, tt, "alias-pf")
	setLanguage("en", nil)
	defer setLanguage("zh", nil)
	tt.Frame()
	flowShot(t, tt, "alias-pf-en")
}
