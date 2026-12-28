package main

import (
	"cmp"
	"slices"
	"strings"
	"unicode"
)

// 行内格式（粗体、斜体、删除线、行内代码）的加上与去掉：按画出来的样子看选中的字有没有这一层，再改原文里的记号。

// inlineMark：一种行内格式。mark 是写进原文的记号；alt 是它和旁边的星号连成一串、分不清谁是谁时换用的写法。
type inlineMark struct {
	mark, alt string
	flag      func(*mdStyle) *bool
}

var (
	markBold   = inlineMark{"**", "__", func(s *mdStyle) *bool { return &s.bold }}
	markItalic = inlineMark{"*", "_", func(s *mdStyle) *bool { return &s.italic }}
	markStrike = inlineMark{"~~", "", func(s *mdStyle) *bool { return &s.strike }}
	markCode   = inlineMark{"`", "", func(s *mdStyle) *bool { return &s.code }}
)

func (k inlineMark) on(s mdStyle) bool { return *k.flag(&s) }

// width：标记 w 的一头有几个字属于 k 这一层；0 = 不是这一种。粗斜体的三个星号里粗体占两个。
func (k inlineMark) width(r []rune, w mdWrap) int {
	n := w.cs - w.os
	switch ch := r[w.os]; {
	case k.mark == "`" && ch == '`', k.mark == "~~" && ch == '~':
		return n
	case ch != '*' && ch != '_':
		return 0
	case k.mark == "**" && n >= 2:
		return 2
	case k.mark == "*" && n != 2:
		return 1
	}
	return 0
}

// mdCut：把 [lo, hi) 换成 s。tail：加的是收尾的记号，跟着前面的字走。
type mdCut struct {
	lo, hi int
	s      string
	tail   bool
}

// inlineLine：选区碰到的一行：body 是正文（不含列表、标题、引用的记号），[lo, hi) 是选中的部分，都是整篇里的位置。
type inlineLine struct{ body, end, lo, hi int }

// inlineLines：选区分到各行。空行、代码块里的行没有行内格式，不算。
func inlineLines(src string, lo, hi int) []inlineLine {
	var out []inlineLine
	fence, at := false, 0
	for _, l := range mdLines(src, 0) {
		start, end := at, at+len(l.r)
		at = end + 1
		if start > hi {
			break
		}
		if isFence(l.String()) {
			fence = !fence
			continue
		}
		b := start + bodyStart(l)
		if x := (inlineLine{b, end, max(lo, b), min(hi, end)}); !fence && x.lo < x.hi {
			out = append(out, x)
		}
	}
	return out
}

// linePrefix：一行开头的引用、列表、待办、标题记号，位置都是行内第几个字。
type linePrefix struct {
	quote, inner int  // 几层引用；最里层引用的正文从哪里开始
	rule         bool // 是分隔线
	level        int  // 标题几级；0 = 不是标题
	mark, end    int  // 列表记号（「-」「1.」）的起止；end = 0 = 不是列表项
	box          int  // 勾选框方括号里的那个字；0 = 没有
	body         int  // 正文从哪里开始
}

func prefixOf(l mdLine) linePrefix {
	var p linePrefix
	i := 0
	for {
		s := string(l.r[i:])
		p.inner, p.body = i, i
		if p.rule = isRule(s); p.rule {
			return p
		}
		if isQuote(s) {
			for l.r[i] != '>' {
				i++
			}
			if i++; i < len(l.r) && l.r[i] == ' ' {
				i++
			}
			p.quote++
			continue
		}
		at := func(b int) int { return i + len([]rune(s[:b])) }
		if m := hRe.FindStringSubmatchIndex(s); m != nil {
			p.level, p.body = m[3]-m[2], at(m[4])
			return p
		}
		if m := liRe.FindStringSubmatchIndex(s); m != nil {
			p.mark, p.end, p.body = at(m[2]), at(m[3]), at(m[4])
			if box := boxRe.FindString(string(l.r[p.body:])); box != "" {
				p.box = p.body + 1
				p.body += len([]rune(box))
			}
		}
		return p
	}
}

// bodyStart：这一行的正文从第几个字开始，跳过引用、列表、待办、标题的记号。
func bodyStart(l mdLine) int { return prefixOf(l).body }

// inlineOn：选中的字是不是都已经有 k 这一层（空白不算）。
func inlineOn(src string, lo, hi int, k inlineMark) bool {
	r, any := []rune(src), false
	for _, x := range inlineLines(src, lo, hi) {
		in := parseInline(mdLineAt(r, x.body, x.end))
		for i, p := range in.at {
			if p < x.lo || p >= x.hi || unicode.IsSpace(in.r[i]) {
				continue
			}
			if !k.on(in.style[i]) {
				return false
			}
			any = true
		}
	}
	return any
}

func mdLineAt(r []rune, from, to int) mdLine {
	l := mdLine{r: r[from:to], at: make([]int, to-from)}
	for i := range l.at {
		l.at[i] = from + i
	}
	return l
}

// toggleInline：选中的字都有 k 这一层就去掉，否则加上。返回新的原文和选区。
func toggleInline(src string, lo, hi int, k inlineMark) (string, int, int) {
	r, on := []rune(src), inlineOn(src, lo, hi, k)
	var cuts []mdCut
	for _, x := range inlineLines(src, lo, hi) {
		cuts = append(cuts, k.toggle(r, x, on)...)
	}
	out, nlo, nhi := applyCuts(r, cuts, lo, hi)
	return string(out), nlo, nhi
}

// applyCuts：从前往后改几处，并算出原来的选区落在哪里。
func applyCuts(r []rune, cuts []mdCut, lo, hi int) ([]rune, int, int) {
	var out []rune
	at := 0
	for _, c := range cuts {
		out = append(append(out, r[at:c.lo]...), []rune(c.s)...)
		at = c.hi
	}
	return append(out, r[at:]...), cutPos(cuts, lo), cutPos(cuts, hi)
}

// cutPos：原来在 p 的位置改完以后在哪里。正好在 p 加记号：开头的留在右边，收尾的留在左边。
func cutPos(cuts []mdCut, p int) int {
	d := 0
	for _, c := range cuts {
		n := len([]rune(c.s))
		switch {
		case c.lo < p && c.hi <= p, c.lo == p && c.hi == p && c.tail:
			d += n - (c.hi - c.lo)
		case c.lo < p:
			d += c.lo + n - p
		}
	}
	return p + d
}

// toggle：一行里要改哪几处。先按平常的记号写，重新解析一遍核对；对不上换 alt，再不行就整处去掉 / 直接包上。
func (k inlineMark) toggle(r []rune, x inlineLine, on bool) []mdCut {
	in := parseInline(mdLineAt(r, x.body, x.end))
	for _, m := range []string{k.mark, k.alt} {
		if m == "" {
			continue
		}
		if cuts := k.rewrite(r, in, x, on, m, true); k.mark == "`" || k.holds(r, in, x, cuts, on) {
			return cuts
		}
	}
	if on {
		return k.rewrite(r, in, x, on, k.mark, false)
	}
	for x.lo < x.hi && unicode.IsSpace(r[x.lo]) {
		x.lo++
	}
	for x.hi > x.lo && unicode.IsSpace(r[x.hi-1]) {
		x.hi--
	}
	if x.lo == x.hi {
		return nil
	}
	return []mdCut{{x.lo, x.lo, k.mark, false}, {x.hi, x.hi, k.mark, true}}
}

// rewrite：拿掉碰到选区的那几处记号，再给改完以后该有这一层的字重新包上。keep = false 时选区外的也不再包。
func (k inlineMark) rewrite(r []rune, in *mdInline, x inlineLine, on bool, mark string, keep bool) []mdCut {
	n := len(in.r)
	want := make([]bool, n)
	var cuts []mdCut
	for _, w := range in.wraps {
		c := k.width(r, w)
		if c == 0 || w.oe < x.lo || w.os > x.hi {
			continue
		}
		cuts = append(cuts, mdCut{lo: w.cs - c, hi: w.cs}, mdCut{lo: w.ce, hi: w.ce + c})
		if k.mark == "`" { // 垫的空格在 [os, cs) 里，一起去掉
			cuts[len(cuts)-2].lo, cuts[len(cuts)-1].hi = w.os, w.oe
		}
		for i, p := range in.at {
			want[i] = want[i] || keep && p >= w.cs && p < w.ce
		}
	}
	for i, p := range in.at {
		if p >= x.lo && p < x.hi {
			want[i] = !on
		}
	}
	for i := 0; i < n; i++ {
		if !want[i] {
			continue
		}
		j := i
		for j+1 < n && want[j+1] {
			j++
		}
		cuts = k.place(cuts, r, in, i, j, mark)
		i = j
	}
	slices.SortStableFunc(cuts, func(p, q mdCut) int { return cmp.Or(p.lo-q.lo, p.hi-q.hi) }) // 同一处先加后删
	return cuts
}

// place：给画出来的第 i 到 j 个字包上记号。别的格式整个在里面就包在它外面；只跨到一半的分成两段，记号才不会交叉。
func (k inlineMark) place(cuts []mdCut, r []rune, in *mdInline, i, j int, mark string) []mdCut {
	for i <= j && unicode.IsSpace(in.r[i]) {
		i++
	}
	for j >= i && unicode.IsSpace(in.r[j]) {
		j--
	}
	if i > j {
		return cuts
	}
	a, b := in.at[i], in.at[j]+1
	if a > 0 && r[a-1] == '\\' && (i == 0 || in.at[i-1] < a-1) { // 转义的字连反斜杠一起包
		a--
	}
	for _, w := range in.wraps {
		if k.width(r, w) == w.cs-w.os { // 同一种的记号已经拿掉了
			continue
		}
		p := slices.IndexFunc(in.at, func(at int) bool { return at >= w.cs })
		q := p
		for q+1 < len(in.at) && in.at[q+1] < w.ce {
			q++
		}
		code := r[w.os] == '`'
		switch {
		case j < p || i > q:
		case i <= p && j >= q && (i < p || j > q || code), code:
			a, b = min(a, w.os), max(b, w.oe)
		case i >= p && j <= q:
		case i < p:
			return k.place(k.place(cuts, r, in, i, p-1, mark), r, in, p, j, mark)
		default:
			return k.place(k.place(cuts, r, in, i, q, mark), r, in, q+1, j, mark)
		}
	}
	head, tail := mark, mark
	if k.mark == "`" { // 里面有反引号时，外面的要多一个；挨着的再垫一个空格
		run, long := 0, 0
		for _, c := range r[a:b] {
			if run++; c != '`' {
				run = 0
			}
			long = max(long, run)
		}
		head = strings.Repeat("`", long+1)
		tail = head
		if r[a] == '`' || r[b-1] == '`' {
			head, tail = head+" ", " "+tail
		}
	}
	return append(cuts, mdCut{a, a, head, false}, mdCut{b, b, tail, true})
}

// holds：改完重新解析一遍，画出来的字没变，选中的字换了样，其余的字和别的格式都和原来一样。
func (k inlineMark) holds(r []rune, in *mdInline, x inlineLine, cuts []mdCut, on bool) bool {
	line := slices.Clone(cuts)
	for i := range line {
		line[i].lo, line[i].hi = line[i].lo-x.body, line[i].hi-x.body
	}
	out, _, _ := applyCuts(r[x.body:x.end], line, 0, 0)
	re := parseInline(mdLineAt(out, 0, len(out)))
	if !slices.Equal(re.r, in.r) {
		return false
	}
	for i, p := range in.at {
		was, now := in.style[i], re.style[i]
		if unicode.IsSpace(in.r[i]) {
			continue
		}
		if p >= x.lo && p < x.hi {
			*k.flag(&was) = !on
		} else if was.code { // 选了半段代码：只能整段一起变
			*k.flag(&was) = *k.flag(&now)
		}
		if was != now {
			return false
		}
	}
	return true
}
