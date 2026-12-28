package main

import (
	"regexp"
	"slices"
	"strings"
	"unicode"

	"github.com/egoist/mygo/ui"

	"github.com/toskr/native/internal/codehl"
)

// 详情窗阅读态的 Markdown：标题、多级列表、任务框、引用、表格、分隔线、代码块；行内有粗体、斜体、删除线、代码和可点的链接。
// 画出来的字和原文不再逐字相同（符号去掉了），所以每一段都记着「显示的第几个字是原文的第几个字」，
// 划词换算回原文时按它来（mapMDSelection）。单个换行照原样换行，不按 Markdown 规则并成一行。

// mdLine：一行原文，at 是各字在整张卡原文里的位置（rune）。
type mdLine struct {
	r  []rune
	at []int
}

func (l mdLine) String() string { return string(l.r) }

func (l mdLine) from(i int) mdLine { return mdLine{l.r[i:], l.at[i:]} }

func (l mdLine) blank() bool { return strings.TrimSpace(string(l.r)) == "" }

func (l mdLine) indent() int {
	n := 0
	for _, c := range l.r {
		switch c {
		case ' ':
			n++
		case '\t':
			n += 4
		default:
			return n
		}
	}
	return n
}

// mdLines 按行切开；base 是 src 在整张卡原文里的起点。
func mdLines(src string, base int) []mdLine {
	r := []rune(src)
	at := make([]int, len(r))
	for i := range at {
		at[i] = base + i
	}
	var out []mdLine
	start := 0
	for i := 0; i <= len(r); i++ {
		if i < len(r) && r[i] != '\n' {
			continue
		}
		end := i
		if end > start && r[end-1] == '\r' {
			end--
		}
		out = append(out, mdLine{r[start:end], at[start:end]})
		start = i + 1
	}
	return out
}

// mdJoin 把几行接成一段，中间是换行。
func mdJoin(ls []mdLine) mdLine {
	var out mdLine
	for i, l := range ls {
		if i > 0 {
			p := 0
			if n := len(out.at); n > 0 {
				p = out.at[n-1] + 1
			} else if len(l.at) > 0 {
				p = max(0, l.at[0]-1)
			}
			out.r, out.at = append(out.r, '\n'), append(out.at, p)
		}
		out.r, out.at = append(out.r, l.r...), append(out.at, l.at...)
	}
	return out
}

// ---- 行内 ----

type mdStyle struct {
	bold, italic, strike, code bool
	link                       string
	tok                        codehl.Kind // 代码块里的着色类别
	mark                       bool        // 代码块里这一行改过
}

// mdWrap：一处行内标记在原文里的范围：[os, cs) 开头的符号、[cs, ce) 内容、[ce, oe) 结尾的符号。
type mdWrap struct{ os, cs, ce, oe int }

type mdInline struct {
	r     []rune
	at    []int
	style []mdStyle
	wraps []mdWrap // 里层在前
}

func (m *mdInline) put(l mdLine, i int, st mdStyle) {
	m.r, m.at, m.style = append(m.r, l.r[i]), append(m.at, l.at[i]), append(m.style, st)
}

func (m *mdInline) wrap(l mdLine, open, from, to, end int) {
	m.wraps = append(m.wraps, mdWrap{l.at[open], l.at[from], l.at[to-1] + 1, l.at[end-1] + 1})
}

func parseInline(l mdLine) *mdInline {
	m := &mdInline{}
	m.parse(l, 0, len(l.r), mdStyle{})
	return m
}

func (m *mdInline) parse(l mdLine, i, end int, st mdStyle) {
	r := l.r
	for i < end {
		ch := r[i]
		switch {
		case ch == '\\' && i+1 < end && r[i+1] < 128 && (unicode.IsPunct(r[i+1]) || unicode.IsSymbol(r[i+1])):
			m.put(l, i+1, st)
			i += 2
			continue
		case ch == '`':
			n := runLen(r, i, end)
			if j := codeEnd(r, i+n, end, n); j > i+n {
				a, b := i+n, j
				if b-a > 2 && r[a] == ' ' && r[b-1] == ' ' {
					a, b = a+1, b-1
				}
				in := st
				in.code = true
				for k := a; k < b; k++ {
					m.put(l, k, in)
				}
				m.wrap(l, i, a, b, j+n)
				i = j + n
				continue
			}
			for range n { // 没有配对的反引号原样留着
				m.put(l, i, st)
				i++
			}
			continue
		case (ch == '[' || ch == '!' && i+1 < end && r[i+1] == '[') && st.link == "":
			a := i + 1
			if ch == '!' {
				a++
			}
			if b, url, e := linkAt(r, a, end); e > 0 && b > a {
				in := st
				in.link = url
				m.parse(l, a, b, in)
				m.wrap(l, i, a, b, e)
				i = e
				continue
			}
		case ch == 'h' && st.link == "" && (i == 0 || !unicode.IsLetter(r[i-1]) || r[i-1] > 127):
			if e := bareURL(r, i, end); e > i {
				in := st
				in.link = string(r[i:e])
				for ; i < e; i++ {
					m.put(l, i, in)
				}
				continue
			}
		case ch == '*' || ch == '_' || ch == '~':
			n := runLen(r, i, end)
			if n > 3 || ch == '~' && n != 2 {
				break
			}
			if j := markEnd(r, i, end, n); j > 0 {
				in := st
				switch {
				case ch == '~':
					in.strike = true
				case n == 1:
					in.italic = true
				case n == 2:
					in.bold = true
				default:
					in.bold, in.italic = true, true
				}
				m.parse(l, i+n, j, in)
				m.wrap(l, i, i+n, j, j+n)
				i = j + n
				continue
			}
			for range n {
				m.put(l, i, st)
				i++
			}
			continue
		}
		m.put(l, i, st)
		i++
	}
}

func runLen(r []rune, i, end int) int {
	n := 1
	for i+n < end && r[i+n] == r[i] {
		n++
	}
	return n
}

func codeEnd(r []rune, i, end, n int) int {
	for i < end {
		if r[i] != '`' {
			i++
			continue
		}
		k := runLen(r, i, end)
		if k == n {
			return i
		}
		i += k
	}
	return -1
}

func wordRune(c rune) bool { return c < 0x2E80 && (unicode.IsLetter(c) || unicode.IsDigit(c)) }

// markEnd：从 i 开始的 n 个强调符号在哪里结束（内容的末尾），没有配对返回 -1。
// 开头后面、结尾前面不能是空白；下划线和单个星号贴着字母数字的不算（snake_case、2*3）。
func markEnd(r []rune, i, end, n int) int {
	ch, a := r[i], i+n
	if a >= end || unicode.IsSpace(r[a]) {
		return -1
	}
	if (ch == '_' || n == 1) && i > 0 && wordRune(r[i-1]) {
		return -1
	}
	for k := a; k < end; {
		switch {
		case r[k] == '\\':
			k += 2
			continue
		case r[k] == '`':
			q := runLen(r, k, end)
			if j := codeEnd(r, k+q, end, q); j > 0 {
				k = j + q
			} else {
				k += q
			}
			continue
		case r[k] != ch:
			k++
			continue
		}
		q := runLen(r, k, end)
		at := -1
		switch {
		case q == n:
			at = k
		case q == 3 && n < 3 && ch != '~': // 里层和外层一起结束：里层先占
			at = k + 3 - n
		}
		if at > a && !unicode.IsSpace(r[k-1]) && !((ch == '_' || n == 1) && k+q < end && wordRune(r[k+q])) {
			return at
		}
		k += q
	}
	return -1
}

// linkAt：a 是「[」后一位。返回文字末尾、地址、整个链接的末尾；不是链接时末尾为 0。
func linkAt(r []rune, a, end int) (b int, url string, e int) {
	depth := 1
	for b = a; b < end; b++ {
		if r[b] == '\\' {
			b++
		} else if r[b] == '[' {
			depth++
		} else if r[b] == ']' {
			if depth--; depth == 0 {
				break
			}
		}
	}
	if b+1 >= end || r[b+1] != '(' {
		return 0, "", 0
	}
	depth = 1
	for e = b + 2; e < end && r[e] != '\n'; e++ {
		if r[e] == '(' {
			depth++
		} else if r[e] == ')' {
			if depth--; depth == 0 {
				url = strings.TrimSpace(string(r[b+2 : e]))
				if k := strings.IndexAny(url, " \t"); k >= 0 { // 地址后面的 "标题"
					url = url[:k]
				}
				if url = strings.Trim(url, "<>"); url == "" {
					return 0, "", 0
				}
				return b, url, e + 1
			}
		}
	}
	return 0, "", 0
}

// bareURL：正文里直接写的网址到哪里结束（末尾的标点不算）。
func bareURL(r []rune, i, end int) int {
	head := string(r[i:min(end, i+8)])
	n := 0
	switch {
	case strings.HasPrefix(head, "https://"):
		n = 8
	case strings.HasPrefix(head, "http://"):
		n = 7
	default:
		return 0
	}
	e := i + n
	for e < end && r[e] > ' ' && r[e] < 0x2E80 && !strings.ContainsRune("<>\"`*|", r[e]) {
		e++
	}
	for e > i+n && strings.ContainsRune(".,;:!?'", r[e-1]) || e > i+n && r[e-1] == ')' && !strings.ContainsRune(string(r[i:e]), '(') {
		e--
	}
	if e == i+n {
		return 0
	}
	return e
}

// ---- 画一段 ----

type mdPaint struct {
	a      *app
	k      tokens
	fs, lh float32
	link   ui.Color
	mark   []bool // 看以前的版本时：原文里哪些字在改过的行上（detail_past.go）
	jump   *bool  // 待把第一处改动滚进来
}

func (p mdPaint) line(c *ui.Context, l mdLine, size, lh float32, weight int) ui.Element {
	return p.draw(c, parseInline(l), size, lh, weight, fontSans)
}

func (p mdPaint) draw(c *ui.Context, in *mdInline, size, lh float32, weight int, font string) ui.Element {
	k := p.k
	s := string(in.r)
	hits, hasCur := mdHits(s)
	el := ui.RichText(c)
	el.Font(font).FontSize(size).FixedLineHeight(lh).FontWeight(weight).TextColor(k.fg)
	el.Children(func() {
		for i := 0; i < len(in.r); {
			j := i + 1
			for j < len(in.r) && in.style[j].link == in.style[i].link {
				j++
			}
			var spans []ui.Span
			for a := i; a < j; {
				b := a + 1
				for b < j && in.style[b] == in.style[a] && hits.at(b) == hits.at(a) {
					b++
				}
				spans = append(spans, p.span(string(in.r[a:b]), in.style[a], hits.at(a), size))
				a = b
			}
			if url := in.style[i].link; url != "" {
				a := tipOf(c, ui.RichText(c, spans...).Key("a"+itoa(i)).Role(ui.RoleLink).Cursor(ui.CursorPointer), url)
				if a.Clicked() {
					openLink(url)
				}
			} else {
				ui.RichText(c, spans...)
			}
			i = j
		}
	})
	if m := mdActive; m != nil {
		if hasCur {
			m.curAt(c, el, ui.Span{Text: string(in.r[:slices.Index(hits, 2)]), Size: size, Font: font, Weight: weight}, lh)
		}
		m.segs[el.ID()] = mdSeg{at: in.at, wraps: in.wraps, box: el.LayoutBounds()}
	}
	return el
}

func (p mdPaint) span(s string, st mdStyle, hit int, size float32) ui.Span {
	k := p.k
	out := ui.Span{Text: s, Color: k.codeColor(st.tok), Italic: st.italic, Strikethrough: st.strike}
	if st.bold {
		out.Weight = 600
	}
	if st.code {
		out.Font, out.Size, out.Background, out.Radius = fontMono, size*0.92, k.fg.Alpha(0.07), 3
	}
	if st.mark {
		out.Background = pastTint(k).Over(k.track.Over(k.window)) // 实色：半透明的话，相邻两段叠着的地方会深一道
	}
	if st.link != "" {
		out.Color, out.Underline, out.DecorationColor = p.link, true, p.link.Alpha(0.35)
	}
	switch hit {
	case 1:
		out.Background, out.Radius = k.amberBar.Alpha(0.35), 2
	case 2:
		out.Background, out.Radius = k.amberBar.Alpha(0.85), 2
		if k.dark {
			out.Color = ui.RGB(20, 20, 20)
		}
	}
	return out
}

// mdHitMap：各字是不是查找命中（0 不是、1 命中、2 当前命中）；nil = 没有命中。
type mdHitMap []int

func (h mdHitMap) at(i int) int {
	if h == nil {
		return 0
	}
	return h[i]
}

func mdHits(s string) (mdHitMap, bool) {
	m := mdActive
	if m == nil || strings.TrimSpace(m.query) == "" {
		return nil, false
	}
	segs := splitPhrase(s, m.query)
	if len(segs) == 1 && !segs[0].hit {
		return nil, false
	}
	var out mdHitMap
	cur := false
	for _, sg := range segs {
		v := 0
		if sg.hit {
			if v = 1; m.n == m.cur {
				v, cur = 2, true
			}
			m.n++
		}
		for range []rune(sg.text) {
			out = append(out, v)
		}
	}
	return out, cur
}

// ---- 块 ----

var (
	liRe  = regexp.MustCompile(`^[ \t]*([-*+]|\d{1,9}[.)])[ \t]+(.*)$`)
	hRe   = regexp.MustCompile(`^ {0,3}(#{1,6})[ \t]+(.*)$`)
	boxRe = regexp.MustCompile(`^\[([ xX])\][ \t]+`)
	colRe = regexp.MustCompile(`^:?-+:?$`)
)

var mdHeadSize = [6]float32{1.54, 1.31, 1.15, 1.08, 1, 1} // 各级标题是正文字号的几倍

func isRule(s string) bool {
	s = strings.TrimSpace(s)
	n := 0
	for _, c := range s {
		if c == ' ' || c == '\t' {
			continue
		}
		if c != '-' && c != '*' && c != '_' || c != rune(s[0]) {
			return false
		}
		n++
	}
	return n >= 3
}

func isFence(s string) bool { return strings.HasPrefix(strings.TrimSpace(s), "```") }

func isQuote(s string) bool { return strings.HasPrefix(strings.TrimLeft(s, " "), ">") }

// isTable：第 i 行是表头、下一行是「| --- | --- |」。
func isTable(ls []mdLine, i int) bool {
	if i+1 >= len(ls) || !strings.Contains(ls[i].String(), "|") || !strings.Contains(ls[i+1].String(), "-") {
		return false
	}
	head, sep := tableCells(ls[i]), tableCells(ls[i+1])
	if len(sep) != len(head) || len(head) < 2 && !strings.HasPrefix(strings.TrimSpace(ls[i].String()), "|") {
		return false
	}
	for _, s := range sep {
		if !colRe.MatchString(s.String()) {
			return false
		}
	}
	return true
}

// tableCells：按「|」切开并去掉两头空白；「\|」和反引号里的不算。
func tableCells(l mdLine) []mdLine {
	var out []mdLine
	r := l.r
	add := func(i, j int) {
		for i < j && unicode.IsSpace(r[i]) {
			i++
		}
		for j > i && unicode.IsSpace(r[j-1]) {
			j--
		}
		out = append(out, mdLine{r[i:j], l.at[i:j]})
	}
	i, end := 0, len(r)
	for i < end && unicode.IsSpace(r[i]) {
		i++
	}
	for end > i && unicode.IsSpace(r[end-1]) {
		end--
	}
	if i < end && r[i] == '|' {
		i++
	}
	if end > i && r[end-1] == '|' && (end-2 < i || r[end-2] != '\\') {
		end--
	}
	start, code := i, false
	for ; i < end; i++ {
		switch {
		case r[i] == '\\':
			i++
		case r[i] == '`':
			code = !code && codeEnd(r, i+1, end, 1) > 0
		case r[i] == '|' && !code:
			add(start, i)
			start = i + 1
		}
	}
	add(start, end)
	return out
}

// base：这一块从原文第几个字开始。图文卡一块一块地画，从上一块后面接着找。
func (m *mdCtx) base(src string) int {
	if m == nil || m.src == "" {
		return 0
	}
	i := strings.Index(m.src[m.srcFrom:], src)
	if i < 0 {
		return 0
	}
	i += m.srcFrom
	m.srcFrom = i + len(src)
	return len([]rune(m.src[:i]))
}

// plain：记下一整块照原样显示的文字（代码卡、「原文」）。
func (m *mdCtx) plain(el ui.Element, src string) {
	if m != nil {
		m.segs[el.ID()] = mdSeg{src: src, base: m.base(src), box: el.LayoutBounds()}
	}
}

func (a *app) renderMarkdown(c *ui.Context, k tokens, src string, fs float32) {
	mdPaint{a: a, k: k, fs: fs, lh: fs * 1.625, link: a.onGround(k, stok(c).primary)}.blocks(c, mdLines(src, mdActive.base(src)), 0)
}

func (p mdPaint) blocks(c *ui.Context, ls []mdLine, depth int) {
	k, fs, lh := p.k, p.fs, p.lh
	starts := func(i int) bool { // 第 i 行另起一块（不接在上面的段落里）
		s := ls[i].String()
		return ls[i].blank() || isFence(s) || hRe.MatchString(s) || liRe.MatchString(s) || isQuote(s) || isRule(s) || isTable(ls, i)
	}
	for i := 0; i < len(ls); {
		s := ls[i].String()
		switch {
		case ls[i].blank():
			i++
		case isFence(s):
			j := i + 1
			for j < len(ls) && !isFence(ls[j].String()) {
				j++
			}
			p.codeBlock(c, ls[i], mdJoin(ls[i+1:min(j, len(ls))]))
			i = j + 1
		case isRule(s):
			ui.Box(c).FillWidth().Height(1).Margin(6, 0).Background(k.fg.Alpha(0.12)).Key("hr" + itoa(i))
			i++
		case hRe.MatchString(s):
			m := hRe.FindStringSubmatchIndex(s)
			level := m[3] - m[2]
			size := fs * mdHeadSize[level-1]
			body := ls[i].from(len([]rune(s[:m[4]])))
			mdHeading(p.tint(p.line(c, body, size, size*1.4, 600).Wrap(), body), string(parseInline(body).r), level)
			i++
		case isQuote(s):
			var in []mdLine
			j := i
			for ; j < len(ls) && (isQuote(ls[j].String()) || !starts(j)); j++ { // 引用里折行可以不写「>」
				l := ls[j]
				if isQuote(l.String()) {
					n := l.indent() + 1
					if n < len(l.r) && l.r[n] == ' ' {
						n++
					}
					l = l.from(n)
				}
				in = append(in, l)
			}
			ui.Column(c).Padding(1, 0, 1, 12).Gap(5.85).BorderWidth(0, 0, 0, 2).BorderColor(k.fg.Alpha(0.18)).Key("quote" + itoa(i)).Children(func() {
				q := p
				q.k.fg = k.fg.Alpha(0.72)
				if depth < 6 {
					q.blocks(c, in, depth+1)
				} else {
					q.line(c, mdJoin(in), fs, lh, 400).Wrap()
				}
			})
			i = j
		case isTable(ls, i):
			j := i + 2
			for j < len(ls) && !ls[j].blank() && strings.Contains(ls[j].String(), "|") {
				j++
			}
			p.table(c, ls[i:j], i)
			i = j
		case liRe.MatchString(s):
			j := i + 1
			for j < len(ls) && !ls[j].blank() && (liRe.MatchString(ls[j].String()) && !isRule(ls[j].String()) || ls[j].indent() >= 2 && !isFence(ls[j].String())) {
				j++
			}
			p.list(c, ls[i:j], i)
			i = j
		default:
			j := i + 1
			for j < len(ls) && !starts(j) {
				j++
			}
			p.tint(p.line(c, mdJoin(ls[i:j]), fs, lh, 400).Wrap(), ls[i:j]...)
			i = j
		}
	}
}

// list：连着的列表行。缩进比上一级多就深一级；没有符号的缩进行接在上一项里。
func (p mdPaint) list(c *ui.Context, ls []mdLine, key int) {
	k, fs, lh := p.k, p.fs, p.lh
	ui.Column(c).Gap(2).Key("list" + itoa(key)).Children(func() {
		var levels []int // 各级的缩进
		for i := 0; i < len(ls); {
			s := ls[i].String()
			m := liRe.FindStringSubmatchIndex(s)
			ind := ls[i].indent()
			levels = nestLevel(levels, ind)
			depth := len(levels) - 1
			mark := s[m[2]:m[3]]
			markAt := ls[i].at[len([]rune(s[:m[2]]))]
			body := ls[i].from(len([]rune(s[:m[4]])))
			box, boxAt := boxRe.FindStringSubmatch(body.String()), 0
			if box != nil {
				boxAt = body.at[1]
				body = body.from(len([]rune(box[0])))
			}
			j := i + 1
			parts := []mdLine{body}
			for ; j < len(ls) && !liRe.MatchString(ls[j].String()); j++ {
				n := 0
				for n < len(ls[j].r) && unicode.IsSpace(ls[j].r[n]) {
					n++
				}
				parts = append(parts, ls[j].from(n))
			}
			li := ui.Row(c).AlignItems(ui.Start).Key("li" + itoa(i))
			pad := float32(depth) * fs * 1.4
			if p.changed(ls[i:j]...) {
				p.tinted(li)
				pad += 5
			}
			li.PaddingLeft(pad).Children(func() {
				if box != nil {
					p.taskBox(c, box[1] != " ", boxAt, string(parseInline(body).r))
				} else {
					show := mark
					if len(mark) == 1 {
						show = []string{"•", "◦", "▪"}[min(depth, 2)]
					}
					el := text(c, show, fs, lh, 400, k.fg).SingleLine().MinWidth(18.2*fs/13).Padding(0, 3.6, 0, 0).TextAlign(ui.End).Shrink(0)
					if a := mdActive; a != nil {
						at := make([]int, len([]rune(show)))
						for x := range at {
							at[x] = markAt + x
						}
						a.segs[el.ID()] = mdSeg{at: at}
					}
				}
				p.line(c, mdJoin(parts), fs, lh, 400).Wrap().Grow(1).Basis(0)
			})
			i = j
		}
	})
}

// nestLevel：levels 是上面各级列表项的缩进，再来一项缩进 ind 的，返回算上它以后的各级；比上一级多 2 格才算深一级。
func nestLevel(levels []int, ind int) []int {
	for len(levels) > 1 && ind < levels[len(levels)-1] {
		levels = levels[:len(levels)-1]
	}
	if len(levels) == 0 || ind >= levels[len(levels)-1]+2 {
		levels = append(levels, ind)
	}
	return levels
}

// taskBox：待办前面的勾选框。at 是方括号里那个字在原文里的位置；能改的地方整格都能点（同一行高），方框本身只有一个字大。
func (p mdPaint) taskBox(c *ui.Context, done bool, at int, label string) {
	k, fs := p.k, p.fs
	cell := ui.Row(c).Width(18.2 * fs / 13).Height(p.lh).Shrink(0).AlignItems(ui.Center).Key("box")
	line, fill := k.fg.Alpha(0.35), k.fg.Alpha(0.75)
	m := mdActive
	if m == nil || m.tick == nil {
		cell.Role(ui.RoleImage).Label(map[bool]string{true: tr("已完成"), false: trAs("未完成", "Not done")}[done])
	} else {
		cell.Role(ui.RoleCheckBox).Checked(done).Label(label).Cursor(ui.CursorPointer)
		if cell.Hovered() {
			m.overTick = true
			line, fill = k.fg.Alpha(0.7), k.fg
		}
		cell.AnimatePose(ui.Pose{Scale: pressScale(cell.Pressed(), 0.9)}, tweenControl)
		if cell.Clicked() {
			m.tick(at)
		}
	}
	cell.Children(func() {
		b := ui.Box(c).Size(fs, fs).Radius(rr(3.5)).Center()
		if done {
			b.Background(fill).Children(func() { licon(c, "check", fs*0.75, k.window) })
		} else {
			b.Border(1.2, line)
		}
	})
}

// table：列宽按各列最长的一格分，格子里折行；表头浅底。
func (p mdPaint) table(c *ui.Context, ls []mdLine, key int) {
	k := p.k
	head, sep := tableCells(ls[0]), tableCells(ls[1])
	rows := [][]mdLine{head}
	for _, l := range ls[2:] {
		rows = append(rows, tableCells(l))
	}
	size, lh := p.fs*0.93, p.fs*1.5
	w := make([]float32, len(head))
	for _, r := range rows {
		for i := range min(len(r), len(w)) {
			tw, _ := c.MeasureText(0, ui.Span{Text: string(parseInline(r[i]).r), Font: fontSans, Size: size, Weight: 600})
			w[i] = max(w[i], min(tw, 220)+20) // 左右各 8 的留白 + 格线 + 取整
		}
	}
	box := ui.ScrollHorizontal(c).Scrollbars(false).Key("table" + itoa(key))
	if m, last := mdActive, ls[len(ls)-1]; m != nil {
		m.segs[box.ID()] = mdSeg{at: []int{ls[0].at[0], last.at[len(last.at)-1]}, box: box.LayoutBounds(), table: true}
	}
	box.Children(func() {
		ui.Column(c).MinWidth(0).Border(1, k.fg.Alpha(0.12)).Radius(rr(8)).Clip().Shrink(0).Role(ui.RoleTable).Children(func() {
			for y, r := range rows {
				row := ui.Row(c).AlignItems(ui.Stretch).Role(ui.RoleRow).Key("tr" + itoa(y))
				weight := 400
				if y == 0 {
					weight = 600
					row.Background(k.fg.Alpha(0.05))
				} else {
					row.BorderWidth(1, 0, 0, 0).BorderColor(k.fg.Alpha(0.1))
				}
				if at := y + min(y, 1); p.changed(ls[at]) { // 第 1 行是分隔线，不在 rows 里
					row.Background(pastTint(k))
					p.reveal(row)
				}
				row.Children(func() {
					for x := range w {
						cell := ui.Column(c).Width(w[x]).Shrink(0).Padding(4, 8).Key("td" + itoa(x))
						if x > 0 {
							cell.BorderWidth(0, 0, 0, 1).BorderColor(k.fg.Alpha(0.08))
						}
						if x >= len(r) || len(r[x].r) == 0 {
							continue
						}
						cell.Children(func() {
							el := p.line(c, r[x], size, lh, weight).Wrap()
							if m := mdActive; m != nil { // 位置按整张表算
								s := m.segs[el.ID()]
								s.box = ui.Rect{}
								m.segs[el.ID()] = s
							}
							left, right := strings.HasPrefix(sep[x].String(), ":"), strings.HasSuffix(sep[x].String(), ":")
							if right && left {
								el.TextAlign(ui.Center)
							} else if right {
								el.TextAlign(ui.End)
							}
						})
					}
				})
			}
		})
	})
}

// ---- 划词 → 原文 ----

// mdSeg：画出来的一段，第 i 个字在原文里的位置，以及段里的行内标记。
type mdSeg struct {
	at    []int
	wraps []mdWrap

	// 进出编辑时对位置用（detail_place.go）
	box   ui.Rect // 上一帧在窗口里的位置；没有的不参与
	src   string  // 照原样显示的一整块：它的字，从原文第 base 个字开始
	base  int
	table bool // 整张表
}

// mapMDSelection：阅读态各段的选区 → 原文 rune 区间。有记录的段按记录换算；没有的（代码卡、原文视图）按原样在原文里找。
// 选区跨过了标记的一头时把另一头也带上，取出来的原文符号是成对的。
func mapMDSelection(src string, parts []ui.SelectedText, segs map[uint64]mdSeg) [2]int {
	lo, hi := -1, -1
	var wraps []mdWrap
	for _, p := range parts {
		s, ok := segs[p.ID]
		if !ok || len(s.at) != len([]rune(p.Text)) {
			return mapReadSelection(src, parts)
		}
		if p.Start >= p.End || p.End > len(s.at) {
			continue
		}
		if lo < 0 {
			lo = s.at[p.Start]
		}
		hi = s.at[p.End-1] + 1
		wraps = append(wraps, s.wraps...)
	}
	if lo < 0 || hi < lo || hi > len([]rune(src)) {
		return [2]int{-1, -1}
	}
	for _, w := range wraps {
		switch {
		case lo < w.cs && hi >= w.ce && hi < w.oe:
			hi = w.oe
		case hi > w.ce && lo <= w.cs && lo > w.os:
			lo = w.os
		}
	}
	return [2]int{lo, hi}
}
