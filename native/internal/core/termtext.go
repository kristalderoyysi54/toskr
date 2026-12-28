package core

import (
	"regexp"
	"slices"
	"strings"
	"unicode"
)

// 从终端里复制出来的 AI 回答，变回它原来的 Markdown：去掉颜色码、开头的圆点和整体缩进，被窗口宽度截断的行接回去，
// 画出来的表格换成竖线表格，代码补上围栏。规则参考 Quiet 的 terminal_text（github.com/s1dashu/quiet-md，MIT，
// Copyright (c) 2026 s1dashu），按 Go 重写。和它不同的三处：只接写满一行的，日志、目录树、命令帮助不会被接起来；
// 一次选中几条回答、从回答中间选起也认；工具记录（⎿ 开头的那些）原样留着。

const termMinCols = 40 // 比这还窄的不是窗口截断的，是本来就分行写的

var (
	termANSI  = regexp.MustCompile("\x1b(?:\\[[0-?]*[ -/]*[@-~]|\\][^\x07\x1b]*(?:\x07|\x1b\\\\)|.)")
	termStart = regexp.MustCompile("^(?:[-*+] |#{1,6} |>|\\||\\d+[.)] )") // 自成一块的行：列表、标题、引用、表格
	termCode  = regexp.MustCompile(`[{};\[\]]$|^[})\]@]| = |=>|::|:=|\(\);|^[\w.]+\(.*\)[;,]?$|^"[^"]+":|^</?[a-zA-Z]|` +
		`^(?:fn|pub|let|use|impl|struct|enum|match|if|for|while|def|class|import|from|const|var|function|async|await|export|int|void|package|func|type|\$|>>>|//|SELECT|git|npm|pnpm|curl|docker|sudo|cd) |^(?:return|try|except|catch|#include|\} else)\b`)
)

const (
	termBox   = "─━═│┃║┌┐└┘├┤┬┴┼╭╮╰╯┏┓┗┛┣┫┳┻╋╔╗╚╝╠╣╦╩╬╞╡╪╒╕╘╛"
	termBars  = "│┃║"
	termRules = "─━═"
)

type termText struct {
	raw, lines []string // 原样的行；制表符换成空格、去掉行尾空格的行
	cols       int      // 窗口大约多宽：最宽的那一行占几列
	sure       bool     // 有终端才会画的记号
}

// TidyTerminal：整理 s；没什么可整理的就原样返回。sure = 一看就是终端里画出来的（菜单据此把这一项排在最前）。
func TidyTerminal(s string) (out string, sure bool) {
	clean := strings.ReplaceAll(termANSI.ReplaceAllString(s, ""), "\r\n", "\n")
	t := termText{raw: strings.Split(clean, "\n"), sure: strings.Contains(s, "\x1b")}
	for _, l := range t.raw {
		l = strings.TrimRight(strings.ReplaceAll(l, "\t", "    "), " ")
		if f := strings.TrimLeft(l, " "); strings.HasPrefix(f, "```") || strings.HasPrefix(f, "~~~") {
			return clean, t.sure // 看得见围栏的是 Markdown 原文，终端画代码时不带围栏
		}
		t.lines = append(t.lines, l)
		w := termCols(l)
		if !slices.ContainsFunc(strings.Fields(l), func(f string) bool { return !strings.ContainsFunc(f, termWide) && termCols(f)*2 > w }) {
			t.cols = max(t.cols, w) // 一个长网址占去大半行的不算：有的终端让它伸出去，不截断
		}
	}
	var res []string
	for i := 0; i < len(t.lines); {
		if t.lines[i] == "" {
			res = append(res, t.raw[i])
			i++
			continue
		}
		j, end := i+1, i+1 // 空行之后又顶格写的，是另一段
		for ; j < len(t.lines) && (t.lines[j] == "" || t.lines[j-1] != "" || termIndent(t.lines[j]) > 0); j++ {
			if t.lines[j] != "" {
				end = j + 1
			}
		}
		if base := t.answer(t.lines[i:end]); base > 0 {
			res = append(res, t.tidy(t.lines[i:end], base)...)
		} else {
			res = append(res, t.tables(i, end)...)
		}
		i = end
	}
	return strings.Join(res, "\n"), t.sure
}

// answer：这一段是不是终端里画出来的回答；是的话整体缩进了几格（带圆点的行算两格），不是返回 0。
func (t *termText) answer(seg []string) int {
	rest, more := 99, false
	for _, l := range seg[1:] {
		if l != "" {
			rest, more = min(rest, termIndent(l)), true
		}
	}
	head := seg[0]
	if m, _, ok := strings.Cut(head, " "); ok && (m == "⏺" || m == "●" || m == "•") {
		if rest < 2 || !more && m != "⏺" {
			return 0
		}
		for i, l := range seg[1:] { // 工具记录原样留着：命令下面是 ⎿（Claude Code）或 └、│（Codex）
			f, _, _ := strings.Cut(strings.TrimLeft(l, " "), " ")
			if l == "" {
				break
			}
			if f == "⎿" || i == 0 && (f == "└" || f == "│") {
				return 0
			}
		}
		t.sure = t.sure || m != "•"
		return 2
	}
	// 没选到开头的圆点：后面的都缩进两格，才当成回答
	if termLooksCode(seg) {
		return 0
	}
	switch in := termIndent(head); {
	case in == 0 && rest == 2 && !termStart.MatchString(head):
		if seg[1] == "" {
			if r := []rune(head); termWide(r[len(r)-1]) || strings.ContainsRune(".:!?", r[len(r)-1]) {
				return 2
			}
		} else if termIndent(seg[1]) == 2 && seg[1][2] != '-' && t.wraps(head, seg[1][2:]) { // 减号开头的是命令帮助里的选项
			return 2
		}
	case in >= 2 && rest >= 2:
		for i, l := range seg {
			if strings.HasPrefix(strings.TrimLeft(l, " "), "• ") || i > 0 && l != "" && seg[i-1] != "" && t.wraps(seg[i-1], strings.TrimLeft(l, " ")) {
				return min(in, rest)
			}
		}
	}
	return 0
}

// tidy：一段回答，按空行分块处理。
func (t *termText) tidy(seg []string, base int) (out []string) {
	code := false // 上一块是代码：中间的空行也算代码里的
	for i := 0; i < len(seg); i++ {
		if seg[i] == "" {
			continue
		}
		var group, full []string // 去掉缩进的行；它在终端里的样子（量宽度用）
		for ; i < len(seg) && seg[i] != ""; i++ {
			l := seg[i]
			if m, body, _ := strings.Cut(l, " "); i == 0 && termIndent(l) == 0 && (m == "⏺" || m == "●" || m == "•") {
				l = strings.TrimLeft(body, " ")
			} else {
				l = l[min(base, termIndent(l)):]
			}
			n := termIndent(l)
			for _, b := range []string{"• ", "◦ ", "▪ ", "‣ "} {
				if s, ok := strings.CutPrefix(l[n:], b); ok {
					l = l[:n] + "- " + s
				}
			}
			group, full = append(group, l), append(full, seg[i])
		}
		if len(out) > 0 {
			out = append(out, "")
		}
		if tb := termTable(group); tb != nil {
			t.sure = true
			out, code = append(out, tb...), false
		} else if termLooksCode(group) {
			if code { // 接着上一块写，不另起围栏
				out = append(out[:len(out)-2], "")
			} else {
				out = append(out, "```")
			}
			n := 99
			for _, l := range group {
				n = min(n, termIndent(l))
			}
			for _, l := range group {
				out = append(out, l[n:])
			}
			out, code = append(out, "```"), true
		} else {
			out, code = append(out, t.unwrap(group, full)...), false
		}
	}
	return out
}

// tables：不是回答的段落原样留着，只把画出来的表格换掉。
func (t *termText) tables(i, end int) (out []string) {
	for i < end {
		j := i
		for j < end && t.lines[j] != "" {
			j++
		}
		if tb := termTable(t.lines[i:j]); tb != nil {
			t.sure = true
			out = append(out, tb...)
		} else {
			out = append(out, t.raw[i:j]...)
		}
		if i = j; i < end {
			out = append(out, t.raw[i])
			i++
		}
	}
	return out
}

// unwrap：把被窗口宽度截断的行接回去；目录树、工具记录各占一行。
func (t *termText) unwrap(group, full []string) (out []string) {
	for i, l := range group {
		f := strings.TrimLeft(l, " ")
		if i > 0 && !termStart.MatchString(f) && !strings.ContainsRune("⎿├└│┃", []rune(f)[0]) && t.wraps(full[i-1], f) {
			out[len(out)-1] += termGap(full[i-1], f, t.cols) + f
			continue
		}
		out = append(out, l)
	}
	return out
}

// wraps：a 后面接着写 next 会超出窗口宽度，也就是这一行是被截断的，不是写的人自己换的行。
func (t *termText) wraps(a, next string) bool {
	w, ra := termCols(a), []rune(a)
	x, y := ra[len(ra)-1], []rune(next)[0]
	word, _, _ := strings.Cut(next, " ")
	switch {
	case t.cols < termMinCols || termStart.MatchString(next):
		return false
	case termWide(x) && termWide(y): // 汉字之间随处能断，避开行首标点时会短几列
		return w >= t.cols-6
	case w*4 < t.cols && (x == ':' || x == '：' || strings.ContainsFunc(word, termWide)): // 「参考：」下面单独一行网址、小标题下面接正文
		return false
	}
	return w+1+termCols(word) > t.cols
}

// termGap：接回去时中间要不要空格。汉字之间、全角标点两边不要；一个词太长被从中间截断的（长网址、长路径）也不要。
func termGap(a, next string, cols int) string {
	ra, y := []rune(a), []rune(next)[0]
	x := ra[len(ra)-1]
	punct := func(r rune) bool {
		return r >= 0x3000 && r <= 0x303F || r >= 0xFF00 && r <= 0xFF65 && !unicode.IsLetter(r) && !unicode.IsDigit(r) || strings.ContainsRune("“”‘’…—", r)
	}
	if termWide(x) && termWide(y) || punct(x) || punct(y) {
		return ""
	}
	if n := len(ra); n > 1 && (x == '-' || x == '/') && isWordRune(ra[n-2]) && isWordRune(y) {
		return "" // 在连字符、斜杠后面断开的词
	}
	word, _, _ := strings.Cut(next, " ")
	if last := a[strings.LastIndexByte(a, ' ')+1:]; !termWide(x) && !termWide(y) && termCols(a)+termRuneCols(y) > cols && termCols(last)+termCols(word) > cols {
		return ""
	}
	return " "
}

func isWordRune(r rune) bool { return r < 0x80 && (unicode.IsLetter(r) || unicode.IsDigit(r)) }

// termLooksCode：终端画代码时不带围栏，多数行像代码就算。
func termLooksCode(group []string) bool {
	n, code := 0, 0
	for _, l := range group {
		if l = strings.TrimSpace(l); l != "" {
			if n++; termCode.MatchString(l) {
				code++
			}
		}
	}
	return n > 1 && !termStart.MatchString(strings.TrimSpace(group[0])) && code*5 >= n*3
}

// termRule：表格的横线这一行，返回每一截横线从第几列起；不是横线返回 nil。
func termRule(l string) (cols []int) {
	n, x, on := 0, 0, false
	for _, r := range l {
		if r != ' ' && !strings.ContainsRune(termBox, r) {
			return nil
		}
		if r != ' ' {
			n++
		}
		h := strings.ContainsRune(termRules, r)
		if h && !on {
			cols = append(cols, x)
		}
		on = h
		x++
	}
	if n < 3 {
		return nil
	}
	return cols
}

// termTable：用线框画的表格 → 竖线表格。格子之间有竖线的按竖线分（Claude Code），没有的按横线的位置分（Codex）。
// 两条横线之间算一行；整个表身中间没有横线时，第一格有字的才算新的一行。
func termTable(group []string) []string {
	var cols []int
	var parts [][]string // 横线隔开的各段
	bars, fresh := false, true
	for _, l := range group {
		if c := termRule(l); c != nil {
			if cols == nil {
				cols = c
			}
			fresh = true
			continue
		}
		bars = bars || strings.ContainsAny(l, termBars)
		if fresh {
			parts, fresh = append(parts, nil), false
		}
		parts[len(parts)-1] = append(parts[len(parts)-1], l)
	}
	if bars { // 紧挨着表格的标题、说明不算在表里
		drawn := func(l string) bool { return termRule(l) != nil || strings.ContainsAny(l, termBars) }
		lo, hi := slices.IndexFunc(group, drawn), len(group)
		for !drawn(group[hi-1]) {
			hi--
		}
		if lo > 0 || hi < len(group) {
			tb := termTable(group[lo:hi])
			if tb == nil {
				return nil
			}
			if lo > 0 {
				tb = slices.Concat(group[:lo], []string{""}, tb)
			}
			if hi < len(group) {
				tb = slices.Concat(tb, []string{""}, group[hi:])
			}
			return tb
		}
	}
	if cols == nil || len(parts) < 2 || !bars && len(cols) < 2 {
		return nil
	}
	cells := func(l string) (out []string) {
		if bars {
			l = strings.TrimSpace(strings.NewReplacer("┃", "│", "║", "│").Replace(l))
			for _, c := range strings.Split(strings.TrimSuffix(strings.TrimPrefix(l, "│"), "│"), "│") {
				out = append(out, strings.TrimSpace(c))
			}
			return out
		}
		b, x := make([]strings.Builder, len(cols)), 0
		for _, r := range l {
			k := 0
			for k+1 < len(cols) && cols[k+1] <= x {
				k++
			}
			b[k].WriteRune(r)
			x += termRuneCols(r)
		}
		for i := range b {
			out = append(out, strings.TrimSpace(b[i].String()))
		}
		return out
	}
	var rows [][]string
	for p, ls := range parts {
		for i, l := range ls {
			row := cells(l)
			if i == 0 || p > 0 && len(parts) == 2 && row[0] != "" {
				rows = append(rows, row)
				continue
			}
			last := rows[len(rows)-1]
			for k, c := range row {
				switch {
				case k >= len(last):
					last = append(last, c)
				case last[k] == "":
					last[k] = c
				case c != "":
					last[k] += termGap(last[k], c, 1<<20) + c
				}
			}
			rows[len(rows)-1] = last
		}
	}
	n := 0
	for _, r := range rows {
		n = max(n, len(r))
	}
	if len(rows) < 2 || n < 2 {
		return nil
	}
	var out []string
	for i, r := range rows {
		line := "|"
		for k := range n {
			c := ""
			if k < len(r) {
				c = strings.ReplaceAll(r[k], "|", "\\|")
			}
			line += " " + c + " |"
		}
		if out = append(out, line); i == 0 {
			out = append(out, "|"+strings.Repeat(" --- |", n))
		}
	}
	return out
}

func termIndent(l string) int { return len(l) - len(strings.TrimLeft(l, " ")) }

func termWide(r rune) bool { return termRuneCols(r) == 2 }

// termRuneCols：一个字在终端里占几列。汉字、全角标点、表情两列，组合用的记号不占。
func termRuneCols(r rune) int {
	switch {
	case r < 0x300:
		return 1
	case unicode.In(r, unicode.Mn, unicode.Me, unicode.Cf):
		return 0
	case r >= 0x1100 && r <= 0x115F, r >= 0x2E80 && r <= 0xA4CF, r >= 0xAC00 && r <= 0xD7A3, r >= 0xF900 && r <= 0xFAFF, r >= 0xFE30 && r <= 0xFE6F,
		r >= 0xFF00 && r <= 0xFF60, r >= 0xFFE0 && r <= 0xFFE6, r >= 0x1F300 && r <= 0x1F64F, r >= 0x1F680 && r <= 0x1FAFF, r >= 0x20000 && r <= 0x3FFFD:
		return 2
	}
	return 1
}

func termCols(s string) (n int) {
	for _, r := range s {
		n += termRuneCols(r)
	}
	return n
}
