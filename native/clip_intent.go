package main

import (
	"fmt"
	"maps"
	"slices"
	"unicode"

	"github.com/egoist/mygo/ui"

	"github.com/toskr/native/internal/store"
)

// ---- C2 发给 AI 时按内容推荐模板 ----

// clipIntent：内容类型——报错、代码、外文长文、链接；其余没有推荐。
func (a *app) clipIntent(n store.Note) string {
	switch {
	case n.Blur || n.Kind == "image" || len(n.MediaFiles()) > 0:
		return ""
	case n.Kind == "link":
		return "link"
	case a.isLog(n):
		return "error"
	case isCode(n):
		return "code"
	case foreignLong(n.Text):
		return "foreign"
	}
	return ""
}

// foreignLong：200 字以上、几乎没有汉字的外文。
func foreignLong(s string) bool {
	letters, han := 0, 0
	for _, r := range s {
		switch {
		case unicode.Is(unicode.Han, r):
			han++
		case unicode.IsLetter(r):
			letters++
		}
	}
	return letters >= 200 && han*50 < letters
}

// intentDefaults：没改过时的推荐（内置模板 ID）。
var intentDefaults = map[string]string{"error": "workflow-diagnose", "code": "review", "foreign": "translate", "link": "summarize"}

func intentLabel(intent string) string {
	return map[string]string{"error": tr("按报错推荐"), "code": tr("按代码推荐"), "foreign": tr("按外文推荐"), "link": tr("按链接推荐")}[intent]
}

// intentSnippet：这类内容推荐的模板（用户删掉了那个模板就没有推荐）。
func (a *app) intentSnippet(intent string) (store.PromptSnippet, bool) {
	if intent == "" {
		return store.PromptSnippet{}, false
	}
	st := a.store.Settings()
	if id := st.ClipIntentTemplates[intent]; id != "" {
		if i := slices.IndexFunc(st.PromptSnippets, func(s store.PromptSnippet) bool { return s.ID == id }); i >= 0 {
			return st.PromptSnippets[i], true
		}
	}
	// 没选过：内置模板（从旧版导入的带内置 ID），其次同名的自建模板；都没有就不推荐
	id := intentDefaults[intent]
	if i := slices.IndexFunc(st.PromptSnippets, func(s store.PromptSnippet) bool { return s.ID == id }); i >= 0 {
		return st.PromptSnippets[i], true
	}
	label := tr(store.BuiltinSnippetLabel(id))
	if i := slices.IndexFunc(st.PromptSnippets, func(s store.PromptSnippet) bool { return label != "" && s.Label == label }); i >= 0 {
		return st.PromptSnippets[i], true
	}
	return store.PromptSnippet{}, false
}

// rememberIntent：在某类内容上选了别的模板，下次这类内容就推荐它。
func (a *app) rememberIntent(intent, id string) {
	if intent == "" {
		return
	}
	if cur, ok := a.intentSnippet(intent); ok && cur.ID == id {
		return
	}
	a.patchSettings(func(x *store.Settings) {
		m := maps.Clone(x.ClipIntentTemplates)
		if m == nil {
			m = map[string]string{}
		}
		m[intent] = id
		x.ClipIntentTemplates = m
	})
}

// sendRecommended：⇧⌘⏎——选中的一条（或键盘焦点那条）按推荐模板发送；没有推荐时提示。
func (a *app) sendRecommended() {
	notes := a.actionNotes()
	if len(notes) != 1 {
		a.showHUD("info", tr("按推荐模板发送只对单条生效"))
		return
	}
	sn, ok := a.intentSnippet(a.clipIntent(notes[0]))
	if !ok {
		a.showHUD("info", tr("这条没有推荐的模板，右键「用模板发送」可选"))
		if b, ok := builtinSnippet(intentDefaults[a.clipIntent(notes[0])]); ok { // 认得出内容，只是还没加那个模板
			a.hudOfferAction(fmt.Sprintf(trAs("添加「%s」并发送", "Add “%s” and send"), snippetLabel(b)), "plus", func() {
				a.addBuiltinSnippet(b)
				a.sendWithTemplate(notes, b)
			})
		}
		return
	}
	a.sendWithTemplate(notes, sn)
}

// actionNotes：勾选的几条；没勾选时取键盘焦点那条。
func (a *app) actionNotes() []store.Note {
	if ns := a.chosenNotes(); len(ns) > 0 {
		return ns
	}
	if a.focusList && a.selected >= 0 && a.selected < len(a.notes) {
		return []store.Note{a.notes[a.selected]}
	}
	return nil
}

// intentMenuHead：「用模板发送」子菜单最上面的推荐项（单条时）；返回推荐的模板 ID 以便下面去重。
func (a *app) intentMenuHead(sm *ui.Menu, notes []store.Note, pick func(store.PromptSnippet)) string {
	if len(notes) != 1 {
		return ""
	}
	intent := a.clipIntent(notes[0])
	sn, ok := a.intentSnippet(intent)
	if !ok {
		return ""
	}
	sm.Item(intentLabel(intent)).Disabled(true)
	if sm.Item(snippetLabel(sn)).Shortcut(ui.Cmd|ui.Shift, ui.KeyEnter).Chosen() {
		pick(sn)
	}
	sm.Separator()
	return sn.ID
}

func init() {
	for k, v := range map[string]string{
		"按报错推荐":          "Suggested for errors",
		"剪贴：按内容推荐的模板发送":  "Clipboard: send with the suggested template",
		"剪贴：粘贴为…（换格式再发）": "Clipboard: paste as… (reformat, then send)",
		"按代码推荐":          "Suggested for code",
		"按外文推荐":          "Suggested for foreign text",
		"按链接推荐":          "Suggested for links",
		"按推荐模板发送只对单条生效":  "Sending with the suggested template works on one clip",
		"这条没有推荐的模板，右键「用模板发送」可选": "No suggested template; right-click “Send with template”",
	} {
		if _, ok := en[k]; !ok {
			en[k] = v
		}
	}
}
