package main

import (
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"

	"github.com/toskr/native/internal/ai"
	"github.com/toskr/native/internal/store"
)

func searchApp(t *testing.T) (*app, *ui.Tester) {
	t.Helper()
	a, _ := testApp(t)
	a.patchSettings(func(x *store.Settings) { x.MessagesEnabled, x.SecretEnabled = true, true })
	a.openSettingsState()
	return a, ui.NewTester(a.settingsView, 1040, 900)
}

// 设12：22 个页名（中文、英文）都能搜到自己，点「打开」跳过去；别名命中对应的行。
func TestSettingsSearchFindsPages(t *testing.T) {
	a, set := searchApp(t)
	var pages []setPage
	settingsPagesSeen = func(ps []setPage) { pages = ps }
	t.Cleanup(func() { settingsPagesSeen = nil; setLanguage("zh", nil) })
	for _, lang := range []string{"zh", "en"} {
		setLanguage(lang, nil)
		set.Frame()
		n := 0
		for pi, p := range pages {
			names := p.subs
			if len(names) == 0 {
				names = []string{p.label}
			}
			for si, name := range names {
				n++
				if setPageAlias[name] == "" {
					t.Errorf("%s 没有别名", name)
				}
				a.setQuery = tr(name)
				set.Frame()
				path := tr(p.label)
				if len(p.subs) > 0 {
					path += " › " + tr(name)
				}
				if !set.HasText(path) {
					t.Errorf("%s 搜「%s」没有「%s」：%v", lang, tr(name), path, set.Texts()[:12])
					continue
				}
				// 同名的只有「面板内快捷键」这类分组：点第一条就是这一页，或它的上级
				a.openSettingsRow(name, "", false)
				set.Frame()
				if a.setPage != pi || a.setSub != si || a.setQuery != "" {
					t.Errorf("跳到 %s 得 %d/%d %q", name, a.setPage, a.setSub, a.setQuery)
				}
			}
		}
		if n != 22 {
			t.Fatalf("页签 %d 个，和清单的 22 个对不上：别名表也要一起改", n)
		}
	}
	setLanguage("zh", nil)
	for q, want := range map[string]string{"深色": "模式", "热键": "快捷键", "声音": "音效", "字体": "列表字号", "脱敏": "粘贴与隐私 › 隐私保护", "发送方案": "粘贴与隐私 › 粘贴规则"} {
		a.setQuery = q
		set.Frame()
		if !slices.ContainsFunc(set.Texts(), func(s string) bool { return strings.Contains(s, want) }) || set.HasText("没有匹配的设置") {
			t.Errorf("搜「%s」应有「%s」：%v", q, want, set.Texts())
		}
	}
	a.setQuery = "提醒方式"
	set.Frame()
	flowShot(t, set, "set-search")
	if !set.HasText("更多功能 › 到期提醒 › 提醒") {
		t.Fatalf("%v", set.Texts())
	}
	if err := set.Click("查看"); err != nil {
		t.Fatal(err)
	}
	set.Frame()
	if a.setQuery != "" || a.setLit == nil || a.setLit.title != "任务提醒方式" || a.setLit.page != "更多功能/到期提醒" {
		t.Fatalf("%q %+v", a.setQuery, a.setLit)
	}
	flowShot(t, set, "set-lit")
	set.Advance(2 * time.Second)
	set.Frame()
	set.Frame()
	if a.setLit != nil {
		t.Fatalf("亮一秒后清掉 %+v", a.setLit)
	}
	// 收在「高级」里的行：跳过去时展开
	a.openSettingsRow("通用", "减弱动态效果", false)
	set.Frame()
	set.Frame()
	if !set.HasText("减弱动态效果") {
		t.Fatal("高级折叠应展开")
	}
}

// 设5：AI 没配好分三种，按钮带到缺的那一行，补上后小点消失。
func TestAIMissingHints(t *testing.T) {
	a, set := searchApp(t)
	for _, x := range []struct {
		err      error
		act, row string
	}{{ai.ErrDisabled, "打开 AI", "AI 智能"}, {ai.ErrNoKey, "填密钥", "API Key"}, {ai.ErrNoModel, "选模型", "模型名"}} {
		a.aiFailed(x.err)
		if _, _, row := aiNeed(x.err); a.hudActLabel != x.act || row != x.row || a.hudKind != "warn" {
			t.Fatalf("%v：%q %q %q", x.err, a.hudActLabel, row, a.hudKind)
		}
	}
	on := true
	a.patchSettings(func(x *store.Settings) { x.AIEnabled, x.AIEndpoint, x.AIModel = &on, "http://localhost:8080", "" })
	a.openSettingsState()
	a.aiFailed(ai.ErrNoModel)
	a.hudActNow()
	set.Frame()
	set.Frame()
	if a.setLit == nil || a.setLit.title != "模型名" || !a.setLit.warn {
		t.Fatalf("%+v", a.setLit)
	}
	flowShot(t, set, "set-ai-need")
	a.patchSettings(func(x *store.Settings) { x.AIModel = "m" })
	set.Frame()
	if a.setLit != nil {
		t.Fatal("补上后不再标")
	}
	if msg, _, _ := a.aiMissing(); msg != "" {
		t.Fatal(msg)
	}
}

// 提示和说明里不再写不存在的设置路径。
func TestNoStaleSettingsPath(t *testing.T) {
	for zh, e := range en {
		if strings.Contains(zh, "设置 → AI") || strings.Contains(e, "Settings → Secrets") || strings.Contains(strings.ReplaceAll(zh, "系统设置 →", ""), "设置 → ") {
			t.Errorf("%q → %q", zh, e)
		}
	}
}

func TestParseCombo(t *testing.T) {
	for q, want := range map[string]keyCombo{
		"⌃⌥M": {"⌃⌥", "M"}, "⌥⌃m": {"⌃⌥", "M"}, "ctrl alt m": {"⌃⌥", "M"}, "Ctrl+Option+M": {"⌃⌥", "M"}, "ctrl-alt-m": {"⌃⌥", "M"},
		"Cmd+Shift+C": {"⇧⌘", "C"}, "command 1": {"⌘", "1"}, "⌘ 回车": {"⌘", "⏎"}, "cmd enter": {"⌘", "⏎"}, "ctrl shift 空格": {"⌃⇧", "SPACE"},
		"⌃⌥": {"⌃⌥", ""}, "ctrl alt": {"⌃⌥", ""}, "⌥": {"⌥", ""}, "⌘-": {"⌘", "-"}, "alt left": {"⌥", "←"},
	} {
		if got, ok := parseCombo(q); !ok || got != want {
			t.Errorf("%q → %+v %v，应为 %+v", q, got, ok, want)
		}
	}
	for _, q := range []string{"", "m", "截图", "shift", "option", "Option key works", "control 音量 大小", "F5"} {
		if got, ok := parseCombo(q); ok {
			t.Errorf("%q 不是组合键：%+v", q, got)
		}
	}
	for _, c := range []struct {
		q, label string
		want     bool
	}{
		{"⌃⌥M", "⌃⌥M", true}, {"⌃⌥M", "⌃⌥⇧M", false}, {"⌃⌥M", "⌃⌥N", false}, {"⌃⌥", "⌃⌥⇧M", true}, {"⌃⌥", "⌃M", false}, {"⌃⌥M", "", false},
		{"⌃⌥7", "⌃⌥1–9", true}, {"⌃⌥0", "⌃⌥1–9", false}, {"cmd 3", "⌘1-9", true}, {"cmd right", "⌘← →", true}, {"⌥⌘→", "⌥⌘← →", true},
		{"cmd ]", "⌘[ / ⌘]", true}, {"ctrl shift space", "⌃⇧空格", true}, {"⌘↩", "⌘⏎", true}, {"cmd delete", "⌘⌫", true},
	} {
		want, _ := parseCombo(c.q)
		if want.in(c.label) != c.want {
			t.Errorf("%q 在 %q 里应为 %v", c.q, c.label, c.want)
		}
	}
}

// 按组合键搜：找到用着它的那一行；面板内的只列搜到的几条，不用先展开。
func TestSettingsSearchByCombo(t *testing.T) {
	a, set := searchApp(t)
	t.Cleanup(func() { setLanguage("zh", nil) })
	a.patchSettings(func(s *store.Settings) { s.NewNoteKey, s.FuseSetDigits = "Ctrl+Shift+Space", "Ctrl+Alt+1" })
	for _, lang := range []string{"zh", "en"} {
		setLanguage(lang, nil)
		for q, want := range map[string]string{
			"⌃⇧空格": "新建笔记", "ctrl shift space": "新建笔记", "⇧⌘C": "开关面板", "ctrl+alt+a": "截图", "⌃⌥7": "数字键直达组合", "cmd k": "命令面板（动作 / 搜索卡片与任务）",
		} {
			a.setQuery = q
			set.Frame()
			if want == "数字键直达组合" {
				want = trAs(want, "Jump to set by number")
			}
			if !set.HasText(tr(want)) || set.HasText(tr("没有匹配的设置")) {
				t.Errorf("%s 搜「%s」应有「%s」：%v", lang, q, tr(want), set.Texts())
			}
			if set.HasText(tr("撤销上一步操作")) || set.HasText(tr("回一句进度")) {
				t.Errorf("%s 搜「%s」列出了不相干的：%v", lang, q, set.Texts())
			}
		}
	}
	setLanguage("zh", nil)
	a.setQuery = "⌃⌥Q"
	if set.Frame(); !set.HasText("没有匹配的设置") {
		t.Fatal("没人用的组合键应说没有", set.Texts())
	}
	a.patchSettings(func(s *store.Settings) { s.ScreenshotOff = true })
	a.setQuery = "⌃⌥A"
	if set.Frame(); !set.HasText("没有匹配的设置") {
		t.Fatal("截图关着，那一行不显示", set.Texts())
	}
}
