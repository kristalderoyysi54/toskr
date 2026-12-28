package main

import (
	"slices"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"

	"github.com/toskr/native/internal/store"
)

// 提示结尾的快捷键拆出来画键帽；不全是键的括号、窗口标题这类内容原样写。
func TestTipKeysSplit(t *testing.T) {
	for _, x := range [][3]string{
		{"搜索（⌘F）", "搜索", "⌘F"},
		{"设置（⌘,）", "设置", "⌘,"},
		{"Search (⌘F)", "Search", "⌘F"},
		{"上一个（⇧⏎）", "上一个", "⇧⏎"},
		{"下一个（⏎）", "下一个", "⏎"},
		{"返回正文（Esc）", "返回正文", "Esc"},
		{"缩小（⌘−）", "缩小", "⌘−"},
		{"换版（⌘[ / ⌘]）", "换版", "⌘[ / ⌘]"},
		{"发送到 Cursor ⌘⏎", "发送到 Cursor", "⌘⏎"},
		{"还原 · ⌃⌥Z", "还原", "⌃⌥Z"},
		{"⌘⏎", "", "⌘⏎"},
		{"放大阅读（空格 / 双击卡片）", "", ""},
		{"保存（⌘⏎）；Esc 保存并退出", "", ""},
		{"周报（1）", "", ""},
		{"周报 (A)", "", ""},
		{"说明 Esc", "", ""},
		{"列表与面板选项", "", ""},
		{"", "", ""},
	} {
		words, keys, ok := tipKeys(x[0])
		if words != x[1] || keys != x[2] || ok != (x[2] != "") {
			t.Errorf("%q → %q %q %v", x[0], words, keys, ok)
		}
	}
}

// tipTexts：把指针停在 label 上等提示出来，返回提示里的文字。
func tipTexts(t *testing.T, tt *ui.Tester, label string) []string {
	t.Helper()
	r, ok := tt.Find(label)
	if !ok {
		t.Fatalf("没有 %q %v", label, tt.Texts())
	}
	tt.Move(1, 1)
	tt.Advance(time.Second)
	tt.Frame()
	was := len(tt.Texts())
	tt.Move(r.X+r.W/2, r.Y+r.H/2)
	tt.Advance(time.Second)
	tt.Frame()
	return tt.Texts()[was:]
}

func TestTipKeycaps(t *testing.T) {
	a, tt := testApp(t, "一")
	if got := tipTexts(t, tt, "搜索（⌘F）"); !slices.Equal(got, []string{"搜索", "⌘", "F"}) {
		t.Fatalf("字和键分开画 %q", got)
	}
	if got := tipTexts(t, tt, "列表与面板选项"); !slices.Equal(got, []string{"列表与面板选项"}) {
		t.Fatalf("没有键的照旧 %q", got)
	}
	shotLD(t, a, tt, "tip-plain")
	tipTexts(t, tt, "搜索（⌘F）")
	shotLD(t, a, tt, "tip-search")
	tipTexts(t, tt, "设置（⌘,）")
	shotLD(t, a, tt, "tip-settings")

	n, _, _ := a.store.Add(store.Note{Section: store.SectionInbox, Text: "查找这个词"})
	dt := detailTester(t, a, n)
	dt.Key(ui.Cmd, ui.KeyF)
	dt.Type("词")
	dt.Frame()
	if got := tipTexts(t, dt, "上一个（⇧⏎）"); !slices.Equal(got, []string{"上一个", "⇧", "⏎"}) {
		t.Fatalf("%q", got)
	}
	shotLD(t, a, dt, "tip-find")
}

// Platinum 的提示只收文字：照旧写括号。
func TestTipKeysPlatinum(t *testing.T) {
	a, tt := testApp(t, "一")
	was := curScheme
	defer func() { curScheme = was }()
	a.setStyleTheme("platinum")
	tt.Frame()
	if got := tipTexts(t, tt, "搜索（⌘F）"); !slices.Equal(got, []string{"搜索（⌘F）"}) {
		t.Fatalf("%q", got)
	}
}
