package main

import (
	"regexp"
	"strings"
	"unicode/utf8"

	"github.com/egoist/mygo/ui"
)

func fuseHasMatch(re *regexp.Regexp, s string) bool {
	if re == nil {
		return false
	}
	p := re.FindStringIndex(s)
	return p != nil && p[1] > p[0]
}

// 先在原文中定位，再截取可显示的上下文，避免截断改变 ^、$ 的含义。
type fuseMatch struct {
	excerpt string
	ranges  [][2]int
}

func fuseMatches(re *regexp.Regexp, s string) (m fuseMatch) {
	if re == nil {
		return
	}
	s = strings.TrimSpace(s)
	pairs := re.FindAllStringIndex(s, 161)
	if len(pairs) == 0 || pairs[0][0] == pairs[0][1] {
		return
	}
	start, end := 0, len(s)
	for _, p := range pairs {
		if p[0] == p[1] {
			continue
		}
		if len(m.ranges) == 0 {
			if utf8.RuneCountInString(s) > 160 && utf8.RuneCountInString(s[:p[0]]) > 40 {
				start = p[0]
				for range 40 {
					_, n := utf8.DecodeLastRuneInString(s[:start])
					start -= n
				}
			}
			m.excerpt = strings.Clone(clipRunes(s[start:], 160))
			if utf8.RuneCountInString(s[start:]) > 160 {
				end = start + len(m.excerpt) - len("…")
			}
		}
		if p[0] >= end {
			break
		}
		m.ranges = append(m.ranges, [2]int{p[0] - start, min(p[1], end) - start})
	}
	if start > 0 {
		m.excerpt = "…" + m.excerpt
		for i := range m.ranges {
			m.ranges[i][0] += len("…")
			m.ranges[i][1] += len("…")
		}
	}
	return
}

func (m fuseMatch) view(c *ui.Context, k tokens, mono bool) ui.Element {
	var spans []ui.Span
	at := 0
	for _, p := range m.ranges {
		if at < p[0] {
			spans = append(spans, ui.Span{Text: m.excerpt[at:p[0]], Color: k.fg})
		}
		spans = append(spans, ui.Span{Text: m.excerpt[p[0]:p[1]], Color: k.fg, Background: k.amberBar.Alpha(.48), Radius: 3})
		at = p[1]
	}
	if at < len(m.excerpt) {
		spans = append(spans, ui.Span{Text: m.excerpt[at:], Color: k.fg})
	}
	font := fontSans
	if mono {
		font = fontMono
	}
	return ui.RichText(c, spans...).Font(font).FontSize(12).FixedLineHeight(18).Wrap()
}
