package store

import (
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"regexp"
	"slices"
	"strings"
	"time"
	"unicode/utf8"
)

// 模板里的变量。自动填：{日期} {目标应用} {剪贴板}；发送前填：{输入:关注点}、{选项:语气=正式|口语}。
// 冒号、竖线、等号写成全角也认；英文写法 {date} {app} {clipboard} {input:…} {choice:…=a|b}。

const (
	VarDate    = "date"
	VarApp     = "app"
	VarClip    = "clip"
	VarInput   = "input"
	VarChoice  = "choice"
	VarUnknown = "unknown"
)

type TemplateVar struct {
	Token, Kind, Label string
	Options            []string
}

// Fill：要用户在预检里填的（不是自动填的）。
func (v TemplateVar) Fill() bool { return v.Kind == VarInput || v.Kind == VarChoice }

var (
	templateToken = regexp.MustCompile(`\{([^{}\n]{1,200})\}`)
	templateWord  = regexp.MustCompile(`^[\p{L}\p{N}_ -]{1,16}(?:[:：].*)?$`) // 像变量名的才提示「没认出」，代码里的花括号不管
	templateAuto  = map[string]string{"日期": VarDate, "date": VarDate, "目标应用": VarApp, "app": VarApp, "剪贴板": VarClip, "clipboard": VarClip}
	wideMarks     = strings.NewReplacer("：", ":", "｜", "|", "＝", "=")
)

func parseVar(token string) TemplateVar {
	in := strings.TrimSpace(strings.Trim(token, "{}"))
	if k, ok := templateAuto[strings.ToLower(in)]; ok {
		return TemplateVar{Token: token, Kind: k, Label: in}
	}
	head, rest, ok := strings.Cut(wideMarks.Replace(in), ":")
	head, rest = strings.ToLower(strings.TrimSpace(head)), strings.TrimSpace(rest)
	switch {
	case ok && rest != "" && (head == "输入" || head == "input"):
		return TemplateVar{Token: token, Kind: VarInput, Label: rest}
	case ok && (head == "选项" || head == "choice"):
		label, list, _ := strings.Cut(rest, "=")
		var opts []string
		for _, o := range strings.Split(list, "|") {
			if o = strings.TrimSpace(o); o != "" && !slices.Contains(opts, o) {
				opts = append(opts, o)
			}
		}
		if label = strings.TrimSpace(label); label != "" && len(opts) >= 2 {
			return TemplateVar{Token: token, Kind: VarChoice, Label: label, Options: opts}
		}
	}
	return TemplateVar{Token: token, Kind: VarUnknown, Label: in}
}

// TemplateVars 列出模板里的变量；同名的只列一次，{内容} 不算。
func TemplateVars(tmpl string) []TemplateVar {
	var out []TemplateVar
	for _, tok := range templateToken.FindAllString(tmpl, -1) {
		if templateSlot.MatchString(tok) {
			continue
		}
		v := parseVar(tok)
		if v.Kind == VarUnknown && !templateWord.MatchString(v.Label) {
			continue
		}
		if !slices.ContainsFunc(out, func(x TemplateVar) bool { return x.Kind == v.Kind && x.Label == v.Label }) {
			out = append(out, v)
		}
	}
	return out
}

// slotGuard 顶替填进去的值里的「{」：值里碰巧写着 {内容} 时，不能再被当成占位处。
const slotGuard = "\uE000"

// ExpandTemplate 把变量换成值；value 说不认的原样留着。结果交给 ApplyPromptTemplate 放进内容。
func ExpandTemplate(tmpl string, value func(TemplateVar) (string, bool)) string {
	return templateToken.ReplaceAllStringFunc(tmpl, func(tok string) string {
		if templateSlot.MatchString(tok) {
			return tok
		}
		v := parseVar(tok)
		if v.Kind == VarUnknown {
			return tok
		}
		s, ok := value(v)
		if !ok {
			return tok
		}
		return strings.ReplaceAll(s, "{", slotGuard)
	})
}

// ---- 导入 ----

const (
	importTemplateBytes = 1 << 20
	importTemplateMax   = 200
)

// ReadPromptTemplates 读「导出所有模板」得到的文件；格式不对、太大、条数太多都不收。
func ReadPromptTemplates(path string) ([]PromptSnippet, []PromptGroup, error) {
	f, err := os.Open(path)
	if err != nil {
		return nil, nil, err
	}
	defer f.Close()
	raw, err := io.ReadAll(io.LimitReader(f, importTemplateBytes+1))
	if err != nil {
		return nil, nil, err
	}
	if len(raw) > importTemplateBytes {
		return nil, nil, errors.New("文件太大，不像是模板文件")
	}
	var p PromptTemplatesExport
	if json.Unmarshal(raw, &p) != nil || p.Format != "toskr-prompt-templates" {
		return nil, nil, errors.New("不是 Toskr 导出的模板文件")
	}
	if p.Version != 1 {
		return nil, nil, errors.New("模板文件来自更新的版本，请先更新 Toskr")
	}
	if len(p.Snippets) > importTemplateMax {
		return nil, nil, errors.New("模板太多，一次最多导入 200 个")
	}
	var out []PromptSnippet
	for _, s := range p.Snippets {
		s.Label = strings.TrimSpace(s.Label)
		if s.Label == "" || strings.TrimSpace(s.Text) == "" || utf8.RuneCountInString(s.Label) > 80 || utf8.RuneCountInString(s.Text) > 12000 {
			continue
		}
		out = append(out, s)
	}
	if len(out) == 0 {
		return nil, nil, errors.New("文件里没有可用的模板")
	}
	return out, p.Groups, nil
}

// SplitImport 把要导入的分成新增和重名的（和现有的、或文件里前面的同名）。
func SplitImport(have, in []PromptSnippet) (fresh, dup []PromptSnippet) {
	seen := map[string]bool{}
	for _, s := range have {
		seen[strings.TrimSpace(s.Label)] = true
	}
	for _, s := range in {
		if seen[s.Label] {
			dup = append(dup, s)
			continue
		}
		seen[s.Label] = true
		fresh = append(fresh, s)
	}
	return
}

// ImportSnippets 加进列表末尾：编号重新生成；提示词组按编号、再按名字对上，对不上的归「通用」。
func (st *Settings) ImportSnippets(in []PromptSnippet, from []PromptGroup, now time.Time) []string {
	groups, _, _ := st.ProfileConfig()
	st.PromptSnippets = slices.Clone(st.PromptSnippets)
	var ids []string
	for i, s := range in {
		if !slices.ContainsFunc(groups, func(g PromptGroup) bool { return g.ID == s.GroupID }) {
			name, to := "", GeneralPromptGroup
			for _, g := range from {
				if g.ID == s.GroupID {
					name = g.Name
				}
			}
			for _, g := range groups {
				if name != "" && g.Name == name {
					to = g.ID
				}
			}
			s.GroupID = to
		}
		s.ID, s.Hotkey, s.App = fmt.Sprintf("snippet-%x-%d", now.UnixNano(), i), "", ""
		ids = append(ids, s.ID)
		st.PromptSnippets = append(st.PromptSnippets, s)
	}
	return ids
}
