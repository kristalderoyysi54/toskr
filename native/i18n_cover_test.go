package main

import (
	"go/ast"
	"go/parser"
	"go/token"
	"maps"
	"os"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"testing"

	"github.com/toskr/native/internal/core"
)

var trVerb = regexp.MustCompile(`%(?:\[(\d+)\])?(?:\.\d+)?([sdvqf%])`)

// trVerbs：格式动词按参数位置排好（%[2]d 这类调过顺序的也对得上）。
func trVerbs(s string) string {
	byArg := map[int]string{}
	next := 1
	for _, m := range trVerb.FindAllStringSubmatch(s, -1) {
		if m[2] == "%" {
			continue
		}
		if m[1] != "" {
			next, _ = strconv.Atoi(m[1])
		}
		byArg[next] = m[2]
		next++
	}
	var out []string
	for _, i := range slices.Sorted(maps.Keys(byArg)) {
		out = append(out, strconv.Itoa(i)+byArg[i])
	}
	return strings.Join(out, " ")
}

var (
	trFuncs = map[string]bool{"tr": true, "trn": true, "button": true, "bannerButton": true, "segmented": true} // 后三个在里面 tr(label)
	// 参数原样上屏的函数：中文字面量直接传进去，英文界面就会露中文。
	rawTextFuncs = map[string]bool{"text": true, "tipOf": true, "showHUD": true, "showHUDUndo": true, "iconButton": true, "toggleIconButton": true,
		"ghostIconButton": true, "linkButton": true, "reviewLink": true, "ptToolButton": true, "Item": true, "Submenu": true, "Label": true, "Placeholder": true, "Tooltip": true, "SetTitle": true}
)

// TestEnglishCoversAllStrings：源码里每个 tr("…中文…") 都要有英文，译文的格式动词要与中文对得上、不夹中文。
// 漏一条英文界面就会直接露出中文。
func TestEnglishCoversAllStrings(t *testing.T) {
	files, err := os.ReadDir(".")
	if err != nil {
		t.Fatal(err)
	}
	fset := token.NewFileSet()
	for _, f := range files {
		if !strings.HasSuffix(f.Name(), ".go") || strings.HasSuffix(f.Name(), "_test.go") {
			continue
		}
		af, err := parser.ParseFile(fset, f.Name(), nil, 0)
		if err != nil {
			t.Fatal(err)
		}
		ast.Inspect(af, func(n ast.Node) bool {
			call, ok := n.(*ast.CallExpr)
			if !ok {
				return true
			}
			name := ""
			switch fn := call.Fun.(type) {
			case *ast.Ident:
				name = fn.Name
			case *ast.SelectorExpr:
				name = fn.Sel.Name
			}
			for _, arg := range call.Args {
				lit, ok := arg.(*ast.BasicLit)
				if !ok || lit.Kind != token.STRING {
					continue
				}
				s, _ := strconv.Unquote(lit.Value)
				if !hasHan(s) || s == "简体中文" { // 语言名用本语言写
					continue
				}
				if rawTextFuncs[name] {
					t.Errorf("%s 直接显示中文，要过 tr：%q", fset.Position(lit.Pos()), s)
				}
				if trFuncs[name] && name != "trn" && pluralMark.MatchString(en[s]) {
					t.Errorf("%s 译文带单复数，要用 trn：%q", fset.Position(lit.Pos()), s)
				}
				if _, ok := en[s]; !ok && trFuncs[name] {
					t.Errorf("%s 缺英文：%q", fset.Position(lit.Pos()), s)
				}
			}
			return true
		})
	}
	for _, m := range []map[string]string{en, enMsgs} {
		for k, v := range m {
			if trVerbs(k) != trVerbs(v) {
				t.Errorf("格式动词对不上：%q → %q", k, v)
			}
			if rest := strings.ReplaceAll(v, "{内容}", ""); hasHan(rest) && k != "明天下午3点 交周报 !!  ↵ 添加" {
				t.Errorf("译文夹中文：%q → %q", k, v)
			}
		}
	}
}

// TestPluralize：{单|复} 按它前面最近的 %d 取词；0 用复数；中文输出与 Sprintf 一致。
func TestPluralize(t *testing.T) {
	setLanguage("en", nil)
	defer setLanguage("zh", nil)
	for _, x := range []struct {
		zh   string
		args []any
		want string
	}{
		{"%d 行", []any{0}, "0 lines"},
		{"%d 行", []any{1}, "1 line"},
		{"%d 行", []any{21}, "21 lines"},
		{"%d 字符 · %d 词 · %d 行", []any{5, 1, 1}, "5 chars · 1 word · 1 line"},
		{"%d/%d 张当前可用来源卡片", []any{0, 1}, "0/1 source card currently available"},
		{"已选中「%s」的 %d 条", []any{"1", 2}, "Selected 2 items from “1”"},
		{"有 %d 条秘文用「%s」加解密，删除后这些卡片将变为锁定态（用相同密钥文本重新添加可救回）。确定删除？", []any{1, "k"},
			"1 secret uses “k”. After deletion it will be locked (re-add the same key text to recover it). Delete?"},
	} {
		if got := trn(x.zh, x.args...); got != x.want {
			t.Errorf("trn(%q, %v) = %q，应为 %q", x.zh, x.args, got, x.want)
		}
	}
	if got := trMsg("来源引用缺失 1 项"); got != "1 source missing" {
		t.Errorf("报错句子：%q", got)
	}
	setLanguage("zh", nil)
	if got := trn("已选中「%s」的 %d 条", "a", 1); got != "已选中「a」的 1 条" {
		t.Error(got)
	}
}

func TestErrTextTranslatesWrapped(t *testing.T) {
	setLanguage("en", nil)
	defer setLanguage("zh", nil)
	for in, want := range map[string]string{
		"AI 返回 500：boom": "AI returned 500: boom",
		"AI 返回 404":      "AI returned 404",
		"恢复点写入失败，已中止导入：数据密钥不可用": "Couldn't write a recovery point, so the import was stopped: The data key is unavailable",
		"缺少 JSON 必填字段：a、b":      "Missing required JSON fields: a, b",
		"permission denied":     "permission denied",
		"我的笔记":                  "我的笔记",
	} {
		if got := trMsg(in); got != want {
			t.Errorf("%q → %q，应为 %q", in, got, want)
		}
	}
	setLanguage("zh", nil)
	if got := trMsg("AI 返回 404"); got != "AI 返回 404" {
		t.Fatal("中文界面不应改动报错", got)
	}
}

// TestFindingKindsTranslated：预检里命中的类别名由 internal/core 给出，每一类都要有英文。
func TestFindingKindsTranslated(t *testing.T) {
	setLanguage("en", nil)
	defer setLanguage("zh", nil)
	for _, k := range core.CategoryLabel {
		if got := trMsg(k); hasHan(got) {
			t.Errorf("类别缺英文：%q", k)
		}
	}
	if got := trMsg("自定义敏感字段：token"); got != "Custom sensitive field: token" {
		t.Errorf("自定义字段类别：%q", got)
	}
}
