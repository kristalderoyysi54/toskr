package main

import (
	"strings"

	"github.com/egoist/mygo/ui"

	"github.com/toskr/native/internal/store"
)

// 搜索命中高亮（同 Tauri NoteCard splitHighlight：琥珀底 mark，大小写不敏感）。

type hlSeg struct {
	text string
	hit  bool
}

// splitHighlight：搜索词拆开后逐个标（过滤词 app: / #标签 / 已发送… 不参与）。
func splitHighlight(s, q string) []hlSeg { return splitWords(s, store.SearchMarks(q)) }

// splitPhrase：整句照原样标，用在文内查找。
func splitPhrase(s, q string) []hlSeg {
	if q = strings.TrimSpace(q); q == "" {
		return []hlSeg{{s, false}}
	}
	return splitWords(s, []string{strings.ToLower(q)})
}

// firstHit：words（小写）里最先在 ls 出现的位置和长度，同一处取最长的；没有为 -1。
func firstHit(ls string, words []string) (at, n int) {
	at = -1
	for _, w := range words {
		if j := strings.Index(ls, w); j >= 0 && (at < 0 || j < at || j == at && len(w) > n) {
			at, n = j, len(w)
		}
	}
	return
}

func splitWords(s string, words []string) []hlSeg {
	ls := strings.ToLower(s)
	if len(words) == 0 || len(ls) != len(s) { // 大小写转换改变了字节长度（极少数字符）：不高亮，避免切错 UTF-8
		return []hlSeg{{s, false}}
	}
	var out []hlSeg
	for i := 0; i < len(s); {
		j, n := firstHit(ls[i:], words)
		if j < 0 {
			out = append(out, hlSeg{s[i:], false})
			break
		}
		if j > 0 {
			out = append(out, hlSeg{s[i : i+j], false})
		}
		out = append(out, hlSeg{s[i+j : i+j+n], true})
		i += j + n
	}
	return out
}

// highlightText：卡面正文；有搜索词时命中处加琥珀底。
// cardPreviewRunes：列表卡片预览最多交给排版的字数。mygo 排版会测量整段文字（MaxLines 只截显示），
// 2MB 的文字卡单帧要几分钟、面板卡死；预览最多四十来行，4000 字足够填满。
const cardPreviewRunes = 4000

// previewCap：截到前 cardPreviewRunes 个字（按字符边界）。
func previewCap(s string) string {
	if len(s) <= cardPreviewRunes {
		return s
	}
	n := 0
	for i := range s {
		if n == cardPreviewRunes {
			return s[:i]
		}
		n++
	}
	return s
}

func highlightText(c *ui.Context, k tokens, s, q string, size, lh float32, col ui.Color) ui.Element {
	s = previewCap(s)
	segs := splitHighlight(s, q)
	if len(segs) == 1 && !segs[0].hit {
		return text(c, s, size, lh, 400, col)
	}
	return ui.RichText(c, hitSpans(k, segs, col)...).Font(fontSans).FontSize(size).FixedLineHeight(lh)
}

// marksFor：在这张卡上标色、取摘要用的搜索词。按拼音对上的，补上对应的那几个字：搜 zb，标题里的「周报」照样标出来。
func (a *app) marksFor(n store.Note) string {
	if a.query == "" {
		return ""
	}
	return store.WithSpelled(a.query, append([]string{store.SpellName(&n)}, n.Tags...)...)
}

func hitSpans(k tokens, segs []hlSeg, col ui.Color) []ui.Span {
	mark := k.amberBar.Alpha(0.6) // token-exception: 同 Tauri bg-amber-300/60 搜索 mark
	if k.dark {
		mark = k.amberBar.Alpha(0.4)
	}
	spans := make([]ui.Span, len(segs))
	for i, sg := range segs {
		spans[i] = ui.Span{Text: sg.text, Color: col}
		if sg.hit {
			spans[i].Background, spans[i].Radius = mark, 2
		}
	}
	return spans
}

// searchMatchCount 同 Tauri matchCount：剪贴页 = 剪贴命中；秘文 / 消息子页 = 各自命中；笔记 = 各分组（含已完成）命中合计。
func (a *app) searchMatchCount() int {
	switch {
	case a.page == pageClip:
		return len(a.clipList)
	case a.page == pageNotes && a.noteSub == subMessages:
		return len(a.visibleMessages())
	case a.page == pageNotes && a.noteSub != 0:
		return len(a.secrets)
	}
	n := 0
	for _, g := range a.noteGroups {
		n += len(g.open) + len(g.done)
	}
	return n
}
