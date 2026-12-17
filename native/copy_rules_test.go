package main

import (
	"regexp"
	"strings"
	"testing"

	"github.com/egoist/mygo/ui"

	"github.com/toskr/native/internal/store"
)

// 设置窗文案规则（用户 2026-12-17 定）：说明一行讲一个意思，细节放悬停；不向用户讲实现。
// 按运行时真实构建的设置页检查（动态拼出来的说明也算），打开所有功能域，让能出现的页都出现。
// 融合子页签与「融合」分组归另一条线维护，不在这里管。

// copyWidth：按「字」计的宽度——汉字和全角标点算 1，字母、数字、半角符号算 0.5。
func copyWidth(s string) float64 {
	w := 0.0
	for _, r := range s {
		if r >= 0x2E80 {
			w++
		} else {
			w += 0.5
		}
	}
	return w
}

const copyHintMax = 18

var copyJargon = regexp.MustCompile(`(?i)\b(AES|PBKDF2|GCM|SHA-?256|token|Tauri|JSON|WebView|goroutine|CDP)\b|占位符映射|磁盘版本`)

func TestSettingsCopyRules(t *testing.T) {
	stubPermissions(t)
	a, _ := testApp(t)
	a.patchSettings(func(x *store.Settings) {
		x.MessagesEnabled, x.SecretEnabled, x.SubscriptionsEnabled, x.CalendarOn, x.RemindersOn = true, true, true, true, true
	})
	a.openSettingsState()
	var pages []setPage
	settingsPagesSeen = func(p []setPage) { pages = p }
	defer func() { settingsPagesSeen = nil }()
	ui.NewTester(a.settingsView, 1040, 900).Frame()
	if len(pages) == 0 {
		t.Fatal("没拿到设置页")
	}
	var long, jargon []string
	check := func(where, s string, limit bool) {
		if s == "" {
			return
		}
		if copyJargon.MatchString(s) {
			jargon = append(jargon, where+"：「"+s+"」")
		}
		value := strings.HasPrefix(s, "/") || strings.HasPrefix(s, "~") // 路径是值，不是说明
		if limit && !value && copyWidth(s) > copyHintMax {
			long = append(long, where+"：「"+s+"」")
		}
	}
	rows := 0
	for _, p := range pages {
		for i, secs := range p.sections {
			sub := ""
			if i < len(p.subs) {
				sub = p.subs[i]
			}
			if sub == "融合" {
				continue
			}
			for _, sec := range secs {
				if strings.Contains(sec.title, "融合") {
					continue
				}
				where := p.label + " › " + cmpOr(sub, "-") + " › " + cmpOr(sec.title, "-")
				check(where+" 页首", sec.intro, true)
				check(where+" 页脚", sec.footer, true)
				for _, r := range sec.rows {
					rows++
					check(where+" › "+r.title, r.title, false)
					check(where+" › "+r.title+" 说明", r.hint, true)
					check(where+" › "+r.title+" 悬停", r.tip, false) // 悬停放细节，不限长度，但同样不讲实现
				}
			}
		}
	}
	if rows < 80 {
		t.Fatalf("只检查到 %d 行，设置页可能没建全", rows)
	}
	if len(long) > 0 {
		t.Errorf("说明超过 %d 字（细节挪进悬停 tip）：\n%s", copyHintMax, strings.Join(long, "\n"))
	}
	if len(jargon) > 0 {
		t.Errorf("设置文案里出现了实现细节：\n%s", strings.Join(jargon, "\n"))
	}
}
