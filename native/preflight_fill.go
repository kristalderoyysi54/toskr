package main

import (
	"maps"
	"slices"
	"strings"
	"unicode/utf8"

	"github.com/egoist/mygo/ui"

	"github.com/toskr/native/internal/core"
	"github.com/toskr/native/internal/store"
)

// 模板里的变量在预检里展开：自动填的写一行说明，要用户填的给输入框或分段按钮。
// 填进去的值（含剪贴板里的文字）和卡片一样过隐私检查：命中的 note 用 fillNote(i)。

type pfFill struct {
	v     store.TemplateVar
	raw   string // 填的 / 取到的原文
	value string // 化名和占位符替换之后，实际发出去的
	miss  string // 剪贴板没取到的原因
}

func fillNote(i int) int { return -2 - i }

// pfFillSync：换了模板就重建各个空；目标变了顺带更新 {目标应用}。
func (a *app) pfFillSync() {
	p := &a.pf
	if p.fillFor != a.pendingTmpl {
		p.fillFor, p.fills = a.pendingTmpl, nil
		last := a.store.Settings().TemplateFills
		for _, v := range store.TemplateVars(a.pendingTmpl) {
			f := pfFill{v: v}
			switch v.Kind {
			case store.VarUnknown:
				continue
			case store.VarDate:
				f.raw = a.now().Format("2006-01-02")
			case store.VarClip:
				s, ok := core.ReadFillText(a.sys)
				switch {
				case !ok:
					f.miss = trAs("没有能用的文字", "no usable text")
				case !core.ScanComplete(s):
					f.miss = trAs("太长，没带上", "too long, left out")
				default:
					f.raw = s
				}
			case store.VarInput:
				f.raw = last[v.Label]
			case store.VarChoice:
				if f.raw = last[v.Label]; !slices.Contains(v.Options, f.raw) {
					f.raw = v.Options[0]
				}
			}
			f.value = a.pfRedoText(f.raw)
			p.fills = append(p.fills, f)
		}
	}
	for i := range p.fills {
		if f := &p.fills[i]; f.v.Kind == store.VarApp {
			f.raw, f.value = a.target.Name, a.target.Name
		}
	}
}

func (a *app) pfRedoText(s string) string {
	return a.pfRedo(finalNote, store.Note{Text: s}, a.store.Settings())
}

// pfTmpl：变量都填好的模板，只剩 {内容}；raw = 化名和替换之前的（对比窗左栏）。
func (a *app) pfTmpl(raw bool) string {
	a.pfFillSync()
	return store.ExpandTemplate(a.pendingTmpl, func(v store.TemplateVar) (string, bool) {
		for _, f := range a.pf.fills {
			if f.v.Kind == v.Kind && f.v.Label == v.Label {
				if raw {
					return f.raw, true
				}
				return f.value, true
			}
		}
		return "", false
	})
}

func (a *app) pfSetFill(i int, s string) {
	p := &a.pf
	f := &p.fills[i]
	f.raw, f.value = s, a.pfRedoText(s)
	a.patchSettings(func(x *store.Settings) {
		m := maps.Clone(x.TemplateFills)
		if m == nil {
			m = map[string]string{}
		}
		m[f.v.Label] = s
		x.TemplateFills = m
	})
	if !p.edited {
		p.final = a.pfAssembled()
	}
	a.pfScan()
}

// pfHasFills：模板里有变量或没认出的花括号，要显示这一块。
func (a *app) pfHasFills() bool {
	a.pfFillSync()
	return len(a.pf.fills) > 0 || len(unknownVars(a.pendingTmpl)) > 0
}

func (a *app) pfFillForm(c *ui.Context, k tokens) {
	p := &a.pf
	var act func()
	defer func() {
		if act != nil {
			act()
		}
	}()
	var auto []string
	for i := range p.fills {
		f := &p.fills[i]
		switch f.v.Kind {
		case store.VarDate, store.VarApp:
			auto = append(auto, fillName(f.v)+" "+cmpOr(f.raw, "—"))
		case store.VarClip:
			auto = append(auto, fillName(f.v)+" "+cmpOr(f.miss, trn("%d 字", utf8.RuneCountInString(f.raw))))
		default:
			ui.Row(c).Gap(8).AlignItems(ui.Center).Key("fill-" + itoa(i)).Children(func() {
				text(c, f.v.Label, 11, 16, 500, k.fg).SingleLine().Width(64).Shrink(0)
				if p.edited {
					text(c, cmpOr(f.raw, "—"), 11, 16, 400, k.muted).SingleLine().Grow(1).Basis(0)
					return
				}
				if f.v.Kind == store.VarInput {
					box := ui.Row(c).Grow(1).Basis(0).Height(26).Padding(0, 8).Radius(rr(8)).Background(k.window).Border(1, k.inputBorder).AlignItems(ui.Center)
					box.Children(func() {
						s := f.raw
						in := ui.TextInputBase(c, &s).Grow(1).Font(fontSans).FontSize(11).FixedLineHeight(16).TextColor(k.fg).PlaceholderColor(k.muted).
							Placeholder(trAs("留空就不写", "Leave empty to skip")).Label(f.v.Label)
						if in.Changed() {
							act = func() { a.pfSetFill(i, s) }
						}
					})
					return
				}
				n := 0
				for _, o := range f.v.Options {
					n += utf8.RuneCountInString(o) + 2
				}
				if n <= 22 {
					opts := make([][2]string, len(f.v.Options))
					for j, o := range f.v.Options {
						opts[j] = [2]string{o, o}
					}
					if v, ok := miniSegmented(c, k, f.raw, opts); ok {
						act = func() { a.pfSetFill(i, v) }
					}
					return
				}
				b := ui.Row(c).Grow(1).Basis(0).Height(26).Padding(0, 8).Gap(4).Radius(rr(8)).Background(k.window).Border(1, k.inputBorder).AlignItems(ui.Center).
					Key("pick").Role(ui.RoleButton).Label(f.v.Label)
				b.Children(func() {
					text(c, f.raw, 11, 16, 500, k.fg).SingleLine().Grow(1).Basis(0)
					licon(c, "chevron-down", 12, k.muted)
				})
				b.Menu(func(m *ui.Menu) {
					for _, o := range f.v.Options {
						if m.Item(o).Checked(o == f.raw).Chosen() {
							act = func() { a.pfSetFill(i, o) }
						}
					}
				})
			})
		}
	}
	if len(auto) > 0 {
		text(c, trAs("自动填入：", "Filled in: ")+strings.Join(auto, " · "), 11, 16, 400, k.muted).Wrap()
	}
	unknownVarNote(c, k, a.pendingTmpl)
}

func fillName(v store.TemplateVar) string {
	return map[string]string{store.VarDate: trAs("日期", "date"), store.VarApp: trAs("目标应用", "target app"), store.VarClip: trAs("剪贴板", "clipboard")}[v.Kind]
}

func unknownVars(tmpl string) (out []string) {
	for _, v := range store.TemplateVars(tmpl) {
		if v.Kind == store.VarUnknown {
			out = append(out, v.Token)
		}
	}
	return
}

// unknownVarNote：没认出的花括号照原样发出去，说一声。
func unknownVarNote(c *ui.Context, k tokens, tmpl string) {
	if u := unknownVars(tmpl); len(u) > 0 {
		text(c, trAs("没认出 ", "Not recognized: ")+strings.Join(u, tr("、"))+trAs("，会原样发出", "; sent as is"), 11, 16, 400, k.amberText).Wrap()
	}
}

// previewVars：编辑模板时的试用预览，变量换成看得懂的样子。
func (a *app) previewVars(tmpl string) string {
	return store.ExpandTemplate(tmpl, func(v store.TemplateVar) (string, bool) {
		switch v.Kind {
		case store.VarDate:
			return a.now().Format("2006-01-02"), true
		case store.VarApp:
			return "Claude", true
		case store.VarClip:
			return trAs("（剪贴板里的文字）", "(text on the clipboard)"), true
		case store.VarChoice:
			return v.Options[0], true
		}
		return trAs("（", "(") + v.Label + trAs("）", ")"), true
	})
}

// varMenu：编辑模板时「插入…」里的变量。
func varMenu(m *ui.Menu, insert func(string)) {
	for i, x := range [][3]string{
		{"{日期}", "{date}", trAs("今天的日期", "Today's date")},
		{"{目标应用}", "{app}", trAs("发送到的应用", "App it's sent to")},
		{"{剪贴板}", "{clipboard}", trAs("剪贴板里的文字", "Text on the clipboard")},
		{"{输入:关注点}", "{input:focus}", trAs("发送前填一句", "Ask before sending")},
		{"{选项:语气=正式|口语}", "{choice:tone=formal|casual}", trAs("发送前选一个", "Pick before sending")},
	} {
		if i == 3 {
			m.Separator()
		}
		tok := trAs(x[0], x[1])
		if m.Item(x[2] + "  " + tok).Chosen() {
			insert(tok)
		}
	}
}
