package main

import (
	"fmt"
	"slices"
	"strings"

	"github.com/egoist/mygo/ui"

	"github.com/toskr/native/internal/store"
)

// noteNoMatch：笔记搜不到时的空状态——下面最多三条能点的建议，每条写明点了有几张。
func (a *app) noteNoMatch(c *ui.Context, k tokens) {
	a.emptyState(c, k, "search", fmt.Sprintf(tr("没有匹配「%s」的卡片"), preview(a.query, 24)), "", a.searchSuggest(c)...)
}

// searchSuggest：去掉一个过滤词、只搜其中一个词、去剪贴里找；有结果的才列，最后总有「清除搜索」。
func (a *app) searchSuggest(c *ui.Context) []emptyLink {
	if s := &a.suggest; s.q != a.query { // 每条建议都要全搜一遍，画每一帧时不重算
		*s = searchSuggestion{q: a.query, links: a.buildSuggest(c)}
	}
	return append(a.suggest.links[:len(a.suggest.links):len(a.suggest.links)], emptyLink{trAs("清除搜索", "Clear search"), func() { a.applySearch(c, "") }})
}

type searchSuggestion struct {
	q     string
	links []emptyLink
}

func (a *app) buildSuggest(c *ui.Context) (out []emptyLink) {
	pool := a.searchPool(false)
	if a.noteFilter != "" && a.noteFilter != doneFilter {
		pool = store.InSection(pool, a.noteFilter)
	}
	fields := store.SearchTokens(a.query)
	try := func(q, zh, en, word string) {
		if n := len(store.Search(pool, q)); n > 0 && strings.TrimSpace(q) != "" {
			label := fmt.Sprintf(trAs(zh, en), strings.Trim(word, "\"“”"), n)
			out = append(out, emptyLink{label, func() { a.applySearch(c, q+" ") }})
		}
	}
	isWord := func(f string) bool { return len(store.ParseSearch(f).Words) > 0 }
	for i, f := range fields { // 过滤词先试：多半是它收得太窄
		if !isWord(f) && len(out) == 0 {
			try(strings.Join(slices.Delete(slices.Clone(fields), i, i+1), " "), "去掉「%s」 · %d 张", "Without “%s” · %d", f)
		}
	}
	if len(fields) > 1 {
		for _, f := range fields {
			if isWord(f) && len(out) == 0 {
				try(f, "只搜「%s」 · %d 张", "Only “%s” · %d", f)
			}
		}
	}
	if n := len(store.Search(a.searchPool(true), a.query)); n > 0 {
		out = append(out, emptyLink{fmt.Sprintf(trAs("剪贴里有 %d 条", "%d in Clipboard"), n), func() { a.switchPage(pageClip) }})
	}
	return out
}
