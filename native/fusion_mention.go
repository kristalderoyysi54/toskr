package main

import (
	"regexp"
	"slices"
	"strconv"
	"strings"
	"unicode"

	"github.com/egoist/mygo/ui"
	"github.com/toskr/native/internal/store"
)

var fuseNoteMarker = regexp.MustCompile(`{{note(?::[0-9]+)?}}`)
var fuseTemplateMarker = regexp.MustCompile(fuseNoteMarker.String() + `|\\[\\0-9]`)

type fuseNoteRefs []string

func fuseNoteKey(i int) string { return "{{note:" + itoa(i+1) + "}}" }

func (ids fuseNoteRefs) lookup(key string) string {
	if len(key) > len("{{note:}}") {
		n, err := strconv.Atoi(key[len("{{note:") : len(key)-2])
		if err == nil && n > 0 && n <= len(ids) && key == fuseNoteKey(n-1) {
			return ids[n-1]
		}
	}
	return ""
}

func fuseReferenceID(key, single string, ids fuseNoteRefs) string {
	if key == fuseNoteToken {
		return single
	}
	return ids.lookup(key)
}

// 模板每次编辑都按首次出现的顺序重新编号，只保留当前步骤实际使用的 ID。
// 一篇仍写成旧版 Note + {{note}}，AI 描述的编号不能直接存进某一步。
func fuseSetTemplate(r *store.FusionRule, raw string, refs fuseNoteRefs) {
	var ids fuseNoteRefs
	r.Param = fuseNoteMarker.ReplaceAllStringFunc(raw, func(key string) string {
		id := fuseReferenceID(key, r.Note, refs)
		i := slices.Index(ids, id)
		if i < 0 {
			i = len(ids)
			ids = append(ids, id)
		}
		return fuseNoteKey(i)
	})
	r.Note, r.NoteIDs = "", ids
	if len(ids) == 1 {
		r.Note, r.NoteIDs = ids[0], nil
		r.Param = strings.ReplaceAll(r.Param, fuseNoteKey(0), fuseNoteToken)
	}
}

func (a *app) fuseNoteLabel(id string) string {
	n, ok := a.fuseNoteByID(id)
	if !ok {
		return "@" + trAs("笔记不可用", "Unavailable")
	}
	return "@" + clipRunes(strings.Join(strings.Fields(fuseNoteName(n)), " "), 16)
}

func (a *app) fuseMention(k tokens, id string, ids fuseNoteRefs) (string, ui.Color) {
	label := a.fuseNoteLabel(id)
	col := fuseBlue(k)
	switch slices.Index(ids, id) % 3 {
	case 1:
		col = k.violetText
	case 2:
		col = k.repeatIcon
	}
	return label, col
}

type fuseMentionSpan struct {
	start, end int // 输入框按字符计数，模板按字节存储
	key        string
	ink        ui.Color
}

type fuseMentionText struct {
	text  string
	spans []fuseMentionSpan
}

// 标题仅用于本地显示。模板中保留占位符，避免同名或重命名改变引用。
func (a *app) fuseMentionDisplay(k tokens, raw, note string, ids, palette fuseNoteRefs) fuseMentionText {
	out := fuseMentionText{text: raw}
	if len(raw) > fuseTextLimit || !strings.Contains(raw, "{{note") && !strings.Contains(raw, "\\") {
		return out
	}
	var b strings.Builder
	pos, start := 0, 0
	for _, loc := range fuseTemplateMarker.FindAllStringIndex(raw, -1) {
		key := raw[loc[0]:loc[1]]
		if key == `\\` {
			continue
		}
		label, col := key, k.repeatIcon
		if key[0] != '\\' {
			label, col = a.fuseMention(k, fuseReferenceID(key, note, ids), palette)
		}
		part := raw[pos:loc[0]]
		b.WriteString(part)
		start += runeLen(part)
		end := start + runeLen(label)
		out.spans = append(out.spans, fuseMentionSpan{start, end, key, col})
		b.WriteString(label)
		pos, start = loc[1], end
	}
	b.WriteString(raw[pos:])
	out.text = b.String()
	return out
}

// 用输入后的光标限定修改区间。同名引用的文字可能完全相同，不能只比较公共前后缀。
func (v fuseMentionText) edit(next string, caret int) string {
	if len(v.spans) == 0 {
		return next
	}
	old, now := []rune(v.text), []rune(next)
	start := 0
	for start < min(len(old), len(now), caret) && old[start] == now[start] {
		start++
	}
	end, tail := len(old), len(now)
	for end > start && tail > max(start, caret) && old[end-1] == now[tail-1] {
		end--
		tail--
	}
	return v.splice(start, end, string(now[start:tail]))
}

// 只保留两侧完整的引用，部分选中再删除时一起移除整个标签。
func (v fuseMentionText) splice(start, end int, inserted string) string {
	r := []rune(v.text)
	var out strings.Builder
	keep := func(lo, hi int) {
		for _, s := range v.spans {
			if s.key[0] == '\\' || s.end <= lo || s.start >= hi {
				continue
			}
			if lo <= s.start {
				out.WriteString(string(r[lo:s.start]))
				if s.end <= hi {
					out.WriteString(s.key)
				}
			}
			lo = min(hi, s.end)
		}
		out.WriteString(string(r[lo:hi]))
	}
	keep(0, start)
	out.WriteString(inserted)
	keep(end, len(r))
	return out.String()
}

func (v fuseMentionText) decorate(input ui.Element, scroll *ui.ScrollState) {
	if len(v.spans) == 0 {
		return
	}
	for _, s := range v.spans {
		input.TextRanges(ui.TextRange{Start: s.start, End: s.end, Color: s.ink})
	}
	input.TrackScroll(scroll)
	input.Draw(func(p *ui.Painter, box ui.Rect) {
		l := ui.ShapeText(v.text, ui.Font{Family: fontSans, Size: 12, Weight: 400, LineHeight: 17.0 / 12}, box.W)
		r := []rune(v.text)
		p.Clip(box, 0, func() {
			for _, s := range v.spans {
				for _, rc := range l.SelectionRects(ui.TextInputRange{Start: utf16Len(r[:s.start]), End: utf16Len(r[:s.end])}) {
					rc.X += box.X - 1
					rc.Y += box.Y - scroll.Y
					rc.W += 2
					p.Fill(rc, s.ink.Alpha(.13), 4)
				}
			}
		})
	})
}

func (v fuseMentionText) preview(c *ui.Context, k tokens) {
	var spans []ui.Span
	r := []rune(v.text)
	pos := 0
	for _, s := range v.spans {
		spans = append(spans, ui.Span{Text: string(r[pos:s.start])}, ui.Span{Text: string(r[s.start:s.end]), Color: s.ink, Background: s.ink.Alpha(.12), Weight: 550, Radius: 4, PaddingX: 3, PaddingY: 1})
		pos = s.end
	}
	spans = append(spans, ui.Span{Text: string(r[pos:])})
	ui.RichText(c, spans...).Font(fontSans).FontSize(12).FixedLineHeight(19).TextColor(k.fg).Wrap()
}

func (v fuseMentionText) insertNote(input ui.Element, pick *fuseNotePick, key, label string) string {
	r := []rune(v.text)
	start, end := min(len(r), pick.start), min(len(r), pick.end)
	input.ReplaceText(start, end, label).Focus()
	return v.splice(start, end, key)
}

func (t *fuseTools) openNotePicker(input ui.Element) {
	start, end := input.TextSelection()
	t.notePick = &fuseNotePick{start: start, end: end, reveal: true}
	t.query, t.answer.source = "", 1
}

func (t *fuseTools) typedMention(input ui.Element, value string, previous fuseMentionText) {
	_, end := input.TextSelection()
	r := []rune(value)
	t.notePick = nil
	if end <= 0 || end > len(r) {
		return
	}
	for i := end - 1; i >= 0; i-- {
		ch := r[i]
		if ch == '@' || ch == '＠' {
			for _, s := range previous.spans {
				if s.start == i && s.key[0] != '\\' {
					return
				}
			}
			adjacent := slices.ContainsFunc(previous.spans, func(s fuseMentionSpan) bool { return s.end == i && s.key[0] != '\\' })
			if !adjacent && i > 0 && r[i-1] < 128 && (unicode.IsLetter(r[i-1]) || unicode.IsDigit(r[i-1]) || strings.ContainsRune("._-+", r[i-1])) {
				return // 邮箱
			}
			t.notePick = &fuseNotePick{start: i, end: end, reveal: i == end-1}
			t.query, t.answer.source = string(r[i+1:end]), 1
			return
		}
		if !unicode.IsLetter(ch) && !unicode.IsDigit(ch) && ch != '_' && ch != '-' {
			return
		}
	}
}

func (a *app) fuseMentionChoices(c *ui.Context, k tokens, r *store.FusionRule) string {
	t := &a.fuse.tools
	ui.Row(c).FillWidth().AlignItems(ui.Center).Gap(5).Children(func() {
		fuseAreaHeading(c, k, "notebook-pen", trAs("引用笔记", "Reference note"))
		if linkButton(c, k, "cancel-note-pick", tr("取消")) {
			t.notePick = nil
		}
	})
	return a.fuseNoteChoices(c, k, r)
}
