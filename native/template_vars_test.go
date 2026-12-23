package main

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"

	"github.com/toskr/native/internal/macos"
	"github.com/toskr/native/internal/store"
)

type fillSys struct {
	recSys
	clip   string
	hidden bool
}

func (s *fillSys) ReadString() (string, string) { return s.clip, "" }
func (s *fillSys) Types() []string {
	if s.hidden {
		return []string{macos.TypeString, "org.nspasteboard.ConcealedType"}
	}
	return []string{macos.TypeString}
}

// 带变量的模板：预检里自动填日期、目标应用、剪贴板，要填的给输入框和分段；剪贴板里的内容也过检查；填过的记住；隐藏内容不读。
func TestTemplateFields(t *testing.T) {
	a, _ := testApp(t, "正文")
	sys := &fillSys{clip: "联系 " + pfMail + " {内容}"}
	a.sys = sys
	a.target = macos.FrontApp{PID: 42, Name: "Cursor"}
	a.clock = func() time.Time { return time.Date(2026, 12, 23, 10, 0, 0, 0, time.Local) }
	tmpl := "{日期} 发给 {目标应用}，语气{选项:语气=正式|口语}，关注{输入:关注点}。参考：{剪贴板}\n{xx}\n{内容}"
	a.sendT(a.store.Notes(), tmpl)
	tt := ui.NewTester(a.panelView, 380, 860)
	tt.Frame()
	tt.Advance(time.Second)
	tt.Frame()
	if want := "2026-12-23 发给 Cursor，语气正式，关注。参考：联系 " + pfMail + " {内容}\n{xx}\n正文"; a.pf.final != want {
		t.Fatalf("%q", a.pf.final)
	}
	if len(a.pf.items) != 1 || a.pf.items[0].note != fillNote(1) && a.pf.items[0].note >= finalNote {
		t.Fatalf("剪贴板里的邮箱要查出来 %+v", a.pf.items)
	}
	if !tt.HasText("没认出 {xx}") || !tt.HasText("自动填入：日期 2026-12-23") {
		t.Fatal(tt.Texts())
	}
	mustClick(t, tt, "口语")
	tt.Frame()
	at, _ := tt.Find("关注点")
	tt.ClickAt(at.X+150, at.Y+at.H/2)
	tt.Type("性能")
	tt.Frame()
	flowShot(t, tt, "tmpl-fill")
	if !strings.Contains(a.pf.final, "语气口语，关注性能。") {
		t.Fatalf("%q", a.pf.final)
	}
	if got := a.store.Settings().TemplateFills; got["语气"] != "口语" || got["关注点"] != "性能" {
		t.Fatal(got)
	}
	a.pfReplaceAllSend()
	deliverSettled(t, a)
	if got := sys.sent(); len(got) != 1 || strings.Contains(got[0], pfMail) || !strings.Contains(got[0], "联系 [EMAIL_01] {内容}\n{xx}\n正文") {
		t.Fatalf("%q", got)
	}

	sys.hidden = true
	a.sendT(a.store.Notes(), tmpl)
	tt.Frame()
	tt.Frame()
	if strings.Contains(a.pf.final, pfMail) || !strings.Contains(a.pf.final, "语气口语，关注性能") || !tt.HasText("剪贴板 没有能用的文字") {
		t.Fatalf("隐藏内容不读，上次填的带上 %q", a.pf.final)
	}
}

// 编辑模板：「插入…」插在光标处；导入先列新增和重名，重名默认跳过，可撤销。
func TestTemplateInsertAndImport(t *testing.T) {
	a, _ := testApp(t)
	a.patchSettings(func(x *store.Settings) {
		x.PromptSnippets = []store.PromptSnippet{{ID: "a", Label: "周报", Text: "写周报", GroupID: store.GeneralPromptGroup}}
	})
	set := settingsAt(t, a, "粘贴与隐私")
	a.setJump = "提示词模板"
	set.Frame()
	set.Frame()
	mustClick(t, set, "新增")
	set.Frame()
	a.snipLabel, a.snipText = "回复", "开头\n结尾"
	a.snip.sel = [2]int{2, 2}
	a.snip.insert = "{输入:关注点}"
	set.Frame()
	set.Frame()
	if a.snipText != "开头{输入:关注点}\n结尾" {
		t.Fatalf("%q", a.snipText)
	}
	flowShot(t, set, "tmpl-edit")
	a.snipAdd = false

	path := filepath.Join(t.TempDir(), "t.json")
	raw := `{"format":"toskr-prompt-templates","version":1,"groups":[],"snippets":[{"id":"a","label":"周报","text":"别人的周报","groupId":"x"},{"id":"b","label":"翻译","text":"翻译 {内容}","groupId":"x","isCommon":true}]}`
	if err := os.WriteFile(path, []byte(raw), 0o600); err != nil {
		t.Fatal(err)
	}
	old := openTemplatesPath
	openTemplatesPath = func(*app) (string, error) { return path, nil }
	defer func() { openTemplatesPath = old }()
	sheet := sheetTester(t)
	a.importTemplates()
	w := sheet()
	if !w.HasText("新增 1 个") || !w.HasText("重名 1 个") {
		t.Fatal(w.Texts())
	}
	sheetShot(t, w, "tmpl-import")
	sheetClick(t, w, "导入")
	waitFor(t, func() bool { return len(a.store.Settings().PromptSnippets) == 2 })
	if s := a.store.Settings().PromptSnippets[1]; s.Label != "翻译" || s.ID == "b" || s.GroupID != store.GeneralPromptGroup || s.IsCommon {
		t.Fatalf("%+v", s)
	}
	a.hudUndo()
	if len(a.store.Settings().PromptSnippets) != 1 {
		t.Fatal("撤销导入")
	}
	_ = os.WriteFile(path, []byte(`{"format":"other"}`), 0o600)
	a.importTemplates()
	if !strings.Contains(a.hudText, "不是 Toskr 导出的模板文件") {
		t.Fatal(a.hudText)
	}
}
