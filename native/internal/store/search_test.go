package store

import (
	"testing"
	"time"
)

func TestSearchFilters(t *testing.T) {
	now := time.Date(2026, 12, 4, 14, 0, 0, 0, time.Local) // 周五
	ns := []Note{
		{ID: "a", Text: "flush failed", SourceApp: "Ghostty", CreatedAt: now.Add(-2 * time.Hour)},
		{ID: "b", Text: "flush ok", SourceApp: "Ghostty", SendCount: 3, CreatedAt: now.AddDate(0, 0, -10)},
		{ID: "c", Text: "论文摘句", SourceApp: "微信读书", Tags: []string{"论文第二章"}, CreatedAt: now.AddDate(0, 0, -3)},
		{ID: "d", Text: "截图", Kind: "image", ImageFile: "x.png", CreatedAt: now},
		{ID: "e", Text: "正文", Title: "周会纪要", Section: SectionClipboard, CreatedAt: now.AddDate(0, 0, -10)},
		{ID: "f", Kind: "link", Text: "https://go.dev", URL: "https://go.dev", LinkTitle: "The Go Programming Language", CreatedAt: now.AddDate(0, 0, -10)},
	}
	ids := func(q string) string {
		s := ""
		for _, n := range SearchAt(ns, q, now) {
			s += n.ID
		}
		return s
	}
	for q, want := range map[string]string{
		"":                      "abcdef",
		"周会":                    "e", // 自定义标题
		"programming":           "f", // 链接卡网页标题
		"flush":                 "ab",
		"app:ghostty 未发送":       "a",
		"app:Ghostty 已发送 flush": "b",
		"#论文第二章":                "c",
		"#不存在":                  "",
		"本周":                    "acd", // 周一 11-30 起
		"有图":                    "d",
		"app:":                  "abcdef", // 还在挑应用：先不收窄
	} {
		if got := ids(q); got != want {
			t.Errorf("%q = %q，应为 %q", q, got, want)
		}
	}
	if got := SearchFreeText("app:x #t 未发送 hello  world"); got != "hello world" {
		t.Fatalf("free text %q", got)
	}
}

func TestSimilarNote(t *testing.T) {
	base := Note{ID: "old", Section: "p", Text: "请用中文逐条审查下面的 diff，只指出会导致 bug 的问题，按严重程度排序。"}
	ns := []Note{base,
		{ID: "other", Section: "p", Text: "把下面这段话改写得更口语、更短，保留所有事实。"},
		{ID: "clip", Section: SectionClipboard, Text: base.Text},
	}
	n := Note{ID: "new", Section: SectionInbox, Text: "请用中文逐条审查下面的 diff，只指出会导致 bug 的问题，按严重程度排列。"}
	if o, ok := SimilarNote(ns, n); !ok || o.ID != "old" {
		t.Fatalf("应命中 old，得 %v %v", o.ID, ok)
	}
	if _, ok := SimilarNote(ns, Note{ID: "x", Text: "完全不相关的一句话，讲的是今天的天气不错。"}); ok {
		t.Fatal("不相关的不应命中")
	}
	if _, ok := SimilarNote(ns, Note{ID: "y", Text: "好的"}); ok {
		t.Fatal("太短的不比")
	}
	done := base
	done.Done = true
	if _, ok := SimilarNote([]Note{done}, n); ok {
		t.Fatal("已完成的不比")
	}
}
