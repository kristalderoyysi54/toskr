package main

import (
	"math"
	"slices"
	"sort"
	"strings"
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/egoist/mygo/ui/editor"

	"github.com/toskr/native/internal/codehl"
)

// 详情窗编辑时的「排版」：原文一个字不改，只换显示。标题放大，粗体、代码、链接的记号藏起来，列表画圆点和勾选框，
// 表格画成表；光标碰到哪一处，那一处就露出原来的记号。「原文」什么都不藏，只给记号上色。
// 两种显示是同一个编辑框，切换时光标和撤销都在。哪些字算记号，和阅读页同一套规则；阅读页里跨行的粗体这里不认。

// 编辑框里每种字的颜色编号。前四组各四个：平常、斜、粗、粗斜。
const (
	inkText editor.TokenKind = 4 * iota
	inkSoft                  // 引用
	inkLink                  // 链接
	inkDone                  // 勾上的待办
	inkMark                  // 记号
	inkItem = inkMark + 1    // 列表记号、勾选框
	inkCode = inkMark + 2    // 行内代码
	inkHL   = inkMark + 3    // 代码块着色，后面依次是 codehl.Kind
)

type liveKind uint8

const (
	livePlain    liveKind = iota
	liveItem              // 列表项
	liveMore              // 列表项里接着写的一行，自己没有记号
	liveRule              // 分隔线
	liveFence             // 代码块开头的 ```
	liveCode              // 代码块里的一行
	liveFenceEnd          // 代码块结尾的 ```
	liveTable             // 表格里的一行
)

type markKind uint8

const (
	markOpen  markKind = iota // 粗体、代码、链接开头的记号，转义的反斜杠
	markClose                 // 结尾的记号
	markHash                  // 标题的 #
	markPad                   // 引用、列表的行首：换成同样宽的空格，折下来的行跟着缩进
	markWhole                 // 整行或几行：分隔线、```、表格
)

// liveMark：一处记号。[lo, hi) 平时藏着，光标落在 [from, to] 里就露出来。
type liveMark struct {
	kind             markKind
	lo, hi, from, to int
	line             int    // markPad：第几行
	label            string // 换成这几个字（代码块的语言名）
}

// liveText：一行自己看得出来的东西，位置都是行内第几个字节。只和这一行的字有关，没改过的行接着用。
type liveText struct {
	linePrefix
	indent                int // 引用记号后面缩进几格
	marks                 []liveMark
	codes, strikes, links [][2]int // 要垫底色、画删除线、画下划线的几段
	toks                  []editor.Token
}

func readLine(s string) *liveText {
	l := mdLineAt([]rune(s), 0, len([]rune(s)))
	off := make([]int, 0, len(l.r)+1) // 第几个字在第几个字节
	for b := range s {
		off = append(off, b)
	}
	off = append(off, len(s))
	p := prefixOf(l)
	t := &liveText{linePrefix: p, indent: l.from(p.inner).indent()}
	for _, x := range []*int{&t.inner, &t.mark, &t.end, &t.box, &t.body} {
		*x = off[*x]
	}
	inks := make([]editor.TokenKind, len(l.r))
	for i := range inks {
		if inks[i] = inkMark; p.end > 0 && i >= p.mark && i < p.body {
			inks[i] = inkItem
		}
	}
	if !p.rule {
		base := inkText
		switch {
		case p.quote > 0:
			base = inkSoft
		case p.box > 0 && l.r[p.box] != ' ':
			base = inkDone
		}
		t.readInline(l, off, inks, base)
	}
	for i := 0; i < len(inks); {
		j := i + 1
		for j < len(inks) && inks[j] == inks[i] {
			j++
		}
		t.toks = append(t.toks, editor.Token{End: off[j], Kind: inks[i]})
		i = j
	}
	return t
}

func (t *liveText) readInline(l mdLine, off []int, inks []editor.TokenKind, base editor.TokenKind) {
	from := sort.SearchInts(off, t.body)
	in := parseInline(l.from(from))
	mark := func(kind markKind, lo, hi, from, to int) {
		t.marks = append(t.marks, liveMark{kind: kind, lo: off[lo], hi: off[hi], from: off[from], to: off[to]})
	}
	for i, at := range in.at {
		st := in.style[i]
		ink := base
		if st.link != "" {
			ink = inkLink
			if i == 0 || in.style[i-1].link != st.link {
				t.links = append(t.links, [2]int{off[at], 0})
			}
			t.links[len(t.links)-1][1] = off[at+1]
		}
		if st.italic {
			ink++
		}
		if st.bold {
			ink += 2
		}
		if st.code && st.link == "" {
			ink = inkCode
		}
		inks[at] = ink
		if at > from && l.r[at-1] == '\\' && !st.code && (i == 0 || in.at[i-1] < at-1) { // 转义用的反斜杠
			mark(markOpen, at-1, at, at-1, at+1)
		}
	}
	for _, w := range in.wraps {
		mark(markOpen, w.os, w.cs, w.os, w.oe)
		mark(markClose, w.ce, w.oe, w.os, w.oe)
		switch l.r[w.os] {
		case '`':
			t.codes = append(t.codes, [2]int{off[w.os], off[w.oe]})
		case '~':
			t.strikes = append(t.strikes, [2]int{off[w.cs], off[w.ce]})
		}
	}
}

// liveLine：一行放在整篇里看是什么。
type liveLine struct {
	t       *liveText // 代码块、表格里是 nil
	kind    liveKind
	at, end int    // 从整篇第几个字节到第几个
	depth   int    // 列表第几级
	item    string // 这一项的记号；接着写的一行记的是上面那一项的
	pre     int    // 行首记号、整行记号（分隔线、```、表格）是 marks 里的第几处；-1 = 没有
	own     int
	toks    []editor.Token
}

type liveTab struct{ first, last int } // 表格从第几行到第几行

type liveCodeHL struct {
	label string
	lines [][]editor.Token
}

// liveDoc：整篇的解析结果。
type liveDoc struct {
	src    string
	ver    uint64
	raw    []string
	text   []*liveText
	lines  []liveLine
	marks  []liveMark
	fences []liveTab // 代码块，连同两头的 ```
	tables []liveTab
	hl     map[string]liveCodeHL
}

func (d *liveDoc) read(src string, ver uint64) {
	d.ver = ver
	if d.lines != nil && src == d.src {
		return
	}
	raw := strings.Split(src, "\n")
	text := make([]*liveText, len(raw))
	n, i, j := min(len(raw), len(d.raw)), 0, 0
	for ; i < n && raw[i] == d.raw[i]; i++ {
		text[i] = d.text[i]
	}
	for ; j < n-i && raw[len(raw)-1-j] == d.raw[len(d.raw)-1-j]; j++ {
		text[len(raw)-1-j] = d.text[len(d.raw)-1-j]
	}
	hl := d.hl
	*d = liveDoc{src: src, ver: ver, raw: raw, text: text, lines: make([]liveLine, len(raw)), marks: d.marks[:0], hl: map[string]liveCodeHL{}}
	at := 0
	for i, s := range raw {
		d.lines[i] = liveLine{at: at, end: at + len(s), pre: -1, own: -1}
		at += len(s) + 1
	}
	var levels []int
	quote, item := 0, ""
	for i := 0; i < len(raw); i++ {
		l, s := &d.lines[i], raw[i]
		if isFence(s) {
			i, levels = d.readFence(i, hl), nil
			continue
		}
		if text[i] == nil {
			text[i] = readLine(s)
		}
		t := text[i]
		if t.quote == 0 && t.level == 0 && !t.rule {
			if last := d.tableEnd(i); last > 0 {
				d.readTable(i, last)
				i, levels = last, nil
				continue
			}
		}
		l.t, l.toks = t, t.toks
		if t.quote != quote {
			quote, levels = t.quote, nil
		}
		pad := t.inner
		switch {
		case t.rule || t.level > 0:
			levels = nil
		case t.end > 0:
			levels = nestLevel(levels, t.indent)
			item = s[t.mark:t.end]
			l.kind, l.depth, l.item, pad = liveItem, len(levels)-1, item, t.body
		case len(levels) > 0 && t.indent >= 2 && strings.TrimSpace(s[t.inner:]) != "":
			l.kind, l.depth, l.item = liveMore, len(levels)-1, item
			pad = len(s) - len(strings.TrimLeft(s[t.inner:], " \t"))
		default:
			levels = nil
		}
		if pad > 0 {
			l.pre = d.mark(liveMark{kind: markPad, lo: l.at, hi: l.at + pad, from: l.at, to: l.at + pad - 1, line: i})
		}
		if t.rule {
			l.kind = liveRule
			l.own = d.mark(liveMark{kind: markWhole, lo: l.at + t.inner, hi: l.end, from: l.at, to: l.end})
		} else if t.level > 0 {
			d.mark(liveMark{kind: markHash, lo: l.at + t.inner, hi: l.at + t.body, from: l.at, to: l.end})
		}
		for _, m := range t.marks {
			d.mark(liveMark{kind: m.kind, lo: l.at + m.lo, hi: l.at + m.hi, from: l.at + m.from, to: l.at + m.to})
		}
	}
}

// lineOf：第 off 个字节在第几行。
func (d *liveDoc) lineOf(off int) int {
	return min(sort.Search(len(d.lines), func(i int) bool { return d.lines[i].end >= off }), len(d.lines)-1)
}

func (d *liveDoc) mark(m liveMark) int {
	d.marks = append(d.marks, m)
	return len(d.marks) - 1
}

// readFence：第 i 行是 ```，一直读到收尾的那行；没收尾就到最后。返回末行。
func (d *liveDoc) readFence(i int, was map[string]liveCodeHL) int {
	j := i + 1
	for j < len(d.raw) && !isFence(d.raw[j]) {
		j++
	}
	name := fenceLang(d.raw[i])
	src := strings.Join(d.raw[i+1:min(j, len(d.raw))], "\n")
	key := name + "\x00" + src
	hl, ok := was[key]
	if !ok {
		lang := codehl.Named(name)
		if name == "" {
			lang = codehl.Detect(src)
			name = tr(codehl.Label(lang))
		}
		hl = liveCodeHL{name, codeTokens(src, lang)}
	}
	d.hl[key] = hl
	edge := func(i int, kind liveKind, label string) {
		l := &d.lines[i]
		l.kind, l.toks = kind, []editor.Token{{End: l.end - l.at, Kind: inkMark}}
		l.own = d.mark(liveMark{kind: markWhole, lo: l.at, hi: l.end, from: l.at, to: l.end, label: label})
	}
	edge(i, liveFence, hl.label)
	for x := i + 1; x < min(j, len(d.raw)); x++ {
		if d.lines[x].kind = liveCode; x-i-1 < len(hl.lines) {
			d.lines[x].toks = hl.lines[x-i-1]
		}
	}
	if j < len(d.raw) {
		edge(j, liveFenceEnd, "")
	}
	last := min(j, len(d.raw)-1)
	d.fences = append(d.fences, liveTab{i, last})
	return last
}

// codeTokens：一段代码着色后按行分开；认不出语言的返回 nil。
func codeTokens(src, lang string) [][]editor.Token {
	if lang == "" || lang == "plaintext" {
		return nil
	}
	out, col := [][]editor.Token{nil}, 0
	for _, t := range codehl.Highlight(src, lang) {
		for i, s := range strings.Split(t.Text, "\n") {
			if i > 0 {
				out, col = append(out, nil), 0
			}
			if s != "" {
				col += len(s)
				out[len(out)-1] = append(out[len(out)-1], editor.Token{End: col, Kind: inkHL + editor.TokenKind(t.Kind)})
			}
		}
	}
	return out
}

// tableEnd：第 i 行是表头时，表格到哪一行为止；不是返回 0。
func (d *liveDoc) tableEnd(i int) int {
	if i+1 >= len(d.raw) || !strings.Contains(d.raw[i], "|") || !strings.Contains(d.raw[i+1], "-") ||
		!isTable(mdLines(d.raw[i]+"\n"+d.raw[i+1], 0), 0) {
		return 0
	}
	j := i + 2
	for j < len(d.raw) && strings.TrimSpace(d.raw[j]) != "" && strings.Contains(d.raw[j], "|") {
		j++
	}
	return j - 1
}

func (d *liveDoc) readTable(i, last int) {
	m := liveMark{kind: markWhole, lo: d.lines[i].at, hi: d.lines[last].end, from: d.lines[i].at, to: d.lines[last].end}
	if last+1 < len(d.raw) { // 连同末尾的换行一起换掉，表格下面才不多一个空行
		m.hi++
	}
	own := d.mark(m)
	d.tables = append(d.tables, liveTab{i, last})
	for x := i; x <= last; x++ {
		l, s := &d.lines[x], d.raw[x]
		l.kind, l.own = liveTable, own
		for b := 0; b < len(s); {
			ink, e := inkText, strings.IndexByte(s[b:], '|')
			if e == 0 || x == i+1 {
				ink, e = inkMark, 1
			} else if e < 0 {
				e = len(s) - b
			}
			b += e
			l.toks = append(l.toks, editor.Token{End: b, Kind: ink})
		}
	}
}

// liveHL 把解析好的颜色交给编辑框。
type liveHL struct{ d *liveDoc }

func (h liveHL) Edit(_, s editor.Snapshot, _ []editor.Change) { h.d.read(s.String(), s.Version()) }

func (h liveHL) Highlight(int, time.Duration) bool { return true }

func (h liveHL) Tokens(i int, s string, dst []editor.Token) ([]editor.Token, bool) {
	if i < len(h.d.lines) && h.d.raw[i] == s {
		dst = append(dst, h.d.lines[i].toks...)
	}
	return dst, true
}

// liveLang：名字必须是 Markdown，编辑框按它回车续列表；Tokenizer 只用来告诉它哪些行在代码块里（第 40 位）。
func liveLang(d *liveDoc) *editor.Language {
	return &editor.Language{
		Name: "Markdown",
		Tokenizer: editor.TokenizerFunc(func(s string, st uint64, toks []editor.Token) ([]editor.Token, uint64) {
			if isFence(s) {
				st ^= 1 << 40
			}
			return toks, st
		}),
		Highlighter: func(s editor.Snapshot, _ func()) editor.Highlighter {
			d.read(s.String(), s.Version())
			return liveHL{d}
		},
	}
}

// ---- 藏记号 ----

// liveLook：和原文无关、变了也要重排的几样。
type liveLook struct {
	fs    float32
	raw   bool // 「原文」
	muted ui.Color
}

const liveHold = 300 * time.Millisecond // 按下以后这么久才露出记号：双击的第二下还要点在原来的字上

// thaw：键盘来了，马上照光标的位置露出记号。往前、往后走一步会碰到的那一行也先露出来：
// 编辑框把藏着的一段当成一个字，不然在表格下一行退格会删掉整张表。
func (e *draftEd) thaw(ev ui.InputEvent) {
	e.down, e.hold = false, time.Time{}
	switch ctrl := ev.Mods&ui.Ctrl != 0; {
	case ev.Kind != ui.InputKeyDown:
	case ev.Key == ui.KeyBackspace, ev.Key == ui.KeyLeft, ctrl && (ev.Key == ui.KeyH || ev.Key == ui.KeyW):
		e.near = -1
	case ev.Key == ui.KeyDelete, ctrl && ev.Key == ui.KeyD:
		e.near = 1
	}
	e.dress(false)
	e.near = 0
}

// dress：照当前的字和光标决定藏哪些、标题和代码用什么字。要在画编辑框之前调；没有变化时不花时间。
// still：鼠标按着、刚按过或拖着东西，露出的保持原样。
func (e *draftEd) dress(still bool) {
	if !e.live || e.look.fs == 0 {
		return
	}
	b, d := e.st.Buffer, &e.doc
	if v := b.Version(); v != d.ver || d.lines == nil {
		d.read(b.String(), v)
	}
	if e.idle {
		e.pts = e.pts[:0]
	} else if !still {
		e.pts = e.pts[:0]
		for _, s := range e.st.Selections() {
			e.pts = append(e.pts, s.Anchor, s.Head)
			if l := d.lines[d.lineOf(s.Head)]; e.near < 0 {
				e.pts = append(e.pts, l.at-1)
			} else if e.near > 0 {
				e.pts = append(e.pts, l.end+1)
			}
		}
	}
	pts := e.pts
	if e.hit[0] >= 0 { // 查找的当前这一处也露出来
		pts = append(slices.Clone(pts), e.hit[0], e.hit[1])
	}
	open := make([]bool, len(d.marks))
	for i, m := range d.marks {
		open[i] = e.look.raw || slices.ContainsFunc(pts, func(p int) bool { return p >= m.from && p <= m.to })
	}
	if e.worn == e.look && e.wornVer == d.ver && slices.Equal(open, e.open) {
		return
	}
	if e.worn.fs != e.look.fs {
		e.shapes = nil
	}
	e.worn, e.wornVer, e.open = e.look, d.ver, open
	if e.look.raw {
		e.st.SetReplacements(nil)
		e.st.SetLineStyles(nil)
		return
	}
	reps := make([]editor.Replacement, 0, len(d.marks))
	for i, m := range d.marks {
		if open[i] {
			continue
		}
		r := editor.Replacement{Start: m.lo, End: m.hi, Text: m.label, Color: e.look.muted}
		if m.kind == markPad {
			r.Text = strings.Repeat(" ", max(1, int(math.Round(float64(e.lead(&d.lines[m.line])/e.space())))))
		}
		reps = append(reps, r)
	}
	e.st.SetReplacements(reps)
	fs := e.look.fs
	var styles []editor.LineStyle
	for i := range d.lines {
		l := &d.lines[i]
		s := editor.LineStyle{Line: i}
		switch {
		case l.kind == liveCode:
			s.Font, s.LineHeight = ui.Font{Family: fontMono, Size: fs * 12 / 13}, 1.5
		case l.kind == liveFence:
			s.Font.Size, s.LineHeight = 11, 24.0/11
		case l.kind == liveFenceEnd:
			s.Font.Size, s.LineHeight = 11, 14.0/11
		case l.t != nil && l.t.level > 0:
			s.Font, s.LineHeight = ui.Font{Size: fs * mdHeadSize[l.t.level-1], Weight: 600}, 1.4
		default:
			continue
		}
		styles = append(styles, s)
	}
	e.st.SetLineStyles(styles)
}

// shape：用正文字号排好的几个字，画圆点、编号和量宽度用。
func (e *draftEd) shape(s string) *ui.TextLayout {
	l := e.shapes[s]
	if l == nil {
		if e.shapes == nil {
			e.shapes = map[string]*ui.TextLayout{}
		}
		l = ui.ShapeText(s, ui.Font{Family: fontSans, Size: e.look.fs}, 0)
		e.shapes[s] = l
	}
	return l
}

func (e *draftEd) width(s string) float32 { w, _ := e.shape(s).Size(); return w }

func (e *draftEd) space() float32 { return (e.width("n          n") - e.width("nn")) / 10 }

// lead：这一行的正文从多远处开始，和阅读页一样：引用每层 14，列表每级 1.4 个字，记号占 18.2（编号长的加宽）。
func (e *draftEd) lead(l *liveLine) float32 {
	x := float32(14 * l.t.quote)
	if l.item != "" {
		x += float32(l.depth)*e.look.fs*1.4 + max(e.markW(), e.width(l.item)+3.6)
	}
	return x
}

func (e *draftEd) markW() float32 { return 18.2 * e.look.fs / 13 }

// settle：落点停在藏着的记号上时挪开：粗体、链接的记号挪到外面，标题的挪到 # 后面，其余的挪到近的一头。
func (e *draftEd) settle(off int) int {
	for moved := e.live && len(e.open) == len(e.doc.marks); moved; {
		moved = false
		for i, m := range e.doc.marks {
			if e.open[i] || off < m.lo || off > m.hi {
				continue
			}
			to := off
			switch in := off > m.lo && off < m.hi; {
			case m.kind == markOpen:
				to = m.lo
			case m.kind == markClose || in && (m.kind == markHash || off-m.lo > m.hi-off):
				to = m.hi
			case in:
				to = m.lo
			}
			if to != off {
				off, moved = to, true
				break
			}
		}
	}
	return off
}

// ---- 画 ----

// shown 依次给出看得见的行：第几行、上沿（窗口坐标）。o 是编辑框的左上角。
func (e *draftEd) shown(p *ui.Painter, o ui.Point, fn func(l *liveLine, top float32)) {
	d, vis := &e.doc, p.Visible()
	if e.look.raw || !e.live || len(e.open) != len(d.marks) {
		return
	}
	top := func(i int) float32 { return o.Y + float32(e.st.LineTop(i)) }
	for i := sort.Search(len(d.lines), func(i int) bool { return top(i+1) > vis.Y }); i < len(d.lines) && top(i) < vis.Y+vis.H; i++ {
		fn(&d.lines[i], top(i))
	}
}

// rows：一行里的一段占的地方，折了行就一行一块（编辑框里的坐标）。
func (e *draftEd) rows(lo, hi int) []ui.Rect {
	size := float32(1)
	if d := &e.doc; e.live {
		if t := d.lines[d.lineOf(lo)].t; t != nil && t.level > 0 {
			size = mdHeadSize[t.level-1]
		}
	}
	var out []ui.Rect
	for lo < hi {
		r, ok := e.st.Rect(lo)
		z, _ := e.st.Rect(hi)
		if !ok {
			break
		}
		if z.Y <= r.Y {
			return append(out, ui.Rect{X: r.X, Y: r.Y, W: z.X - r.X, H: r.H})
		}
		var at []int
		for i := range e.text[lo:hi] {
			at = append(at, lo+i)
		}
		i := max(1, sort.Search(len(at), func(i int) bool { q, _ := e.st.Rect(at[i]); return q.Y > r.Y }))
		end := hi
		if i < len(at) {
			end = at[i]
		}
		q, _ := e.st.Rect(at[i-1])
		out = append(out, ui.Rect{X: r.X, Y: r.Y, W: q.X - r.X + e.width(e.text[at[i-1]:end])*size, H: r.H})
		lo = end
	}
	return out
}

// under：垫在字底下的：代码块、行内代码和查找命中的底色、引用的竖线、分隔线。
func (e *draftEd) under(p *ui.Painter, o ui.Point, w float32, k tokens) {
	fs, x0 := e.look.fs, o.X+draftPadL
	w -= draftPadL + draftPadR
	if !e.look.raw && e.live {
		for _, f := range e.doc.fences {
			y := o.Y + float32(e.st.LineTop(f.first))
			p.Fill(ui.Rect{X: x0 - 10, Y: y + 1, W: w + 20, H: o.Y + float32(e.st.LineTop(f.last+1)) - y - 2}, k.track, rr(8))
		}
	}
	chip := func(lo, hi int, col ui.Color, pad, rad float32) {
		for _, r := range e.rows(lo, hi) {
			h := r.H * 0.82
			p.Fill(ui.Rect{X: o.X + r.X - pad, Y: o.Y + r.Y + (r.H-h)/2, W: r.W + 2*pad, H: h}, col, rad)
		}
	}
	e.underHits(p, o, k, chip)
	e.shown(p, o, func(l *liveLine, top float32) {
		if l.t == nil {
			return
		}
		r, _ := e.st.Rect(l.at)
		if l.kind == liveRule && !e.open[l.own] {
			x := x0 + 14*float32(l.t.quote)
			p.Fill(ui.Rect{X: x, Y: top + float32(math.Round(float64(r.H/2))), W: w - (x - x0), H: 1}, k.fg.Alpha(0.12), 0)
		}
		if l.pre >= 0 && !e.open[l.pre] {
			end, _ := e.st.Rect(l.end)
			for i := range l.t.quote {
				p.Fill(ui.Rect{X: x0 + float32(14*i), Y: top, W: 2, H: o.Y + end.Y + end.H - top}, k.fg.Alpha(0.18), 0)
			}
		}
		for _, s := range l.t.codes {
			chip(l.at+s[0], l.at+s[1], k.fg.Alpha(0.07), 1, min(3, fs/4))
		}
	})
}

// over：盖在字上面的：圆点、编号、删除线、链接的下划线。
func (e *draftEd) over(p *ui.Painter, o ui.Point, k tokens, link ui.Color) {
	e.shown(p, o, func(l *liveLine, top float32) {
		if l.t == nil {
			return
		}
		fg := k.fg
		if l.t.quote > 0 {
			fg = k.fg.Alpha(0.72)
		}
		if l.kind == liveItem && l.t.box == 0 && !e.open[l.pre] {
			show := l.item
			if len(show) == 1 {
				show = []string{"•", "◦", "▪"}[min(l.depth, 2)]
			}
			r, _ := e.st.Rect(l.at + l.t.body)
			lay := e.shape(show)
			w, h := lay.Size()
			p.TextLayout(lay, o.X+r.X-3.6-w, o.Y+r.Y+(r.H-h)/2, fg)
		}
		line := func(s [2]int, dy, h float32, col ui.Color) {
			for _, r := range e.rows(l.at+s[0], l.at+s[1]) {
				p.Fill(ui.Rect{X: o.X + r.X, Y: o.Y + r.Y + r.H/2 + dy, W: r.W, H: h}, col, 0)
			}
		}
		for _, s := range l.t.strikes {
			line(s, 0.5, 1, fg)
		}
		for _, s := range l.t.links {
			line(s, e.look.fs*0.52, 1, link.Alpha(0.35))
		}
	})
}

// liveTables：表格照阅读页的样子画在它那几行的位置；点它就露出原文。
func (a *app) liveTables(k tokens, e *draftEd, link ui.Color, menu func(*ui.Menu)) {
	d, fs := &e.doc, e.look.fs
	var out []editor.Block
	for _, t := range d.tables {
		if e.open[d.lines[t.first].own] {
			continue
		}
		src := strings.Join(d.raw[t.first:t.last+1], "\n")
		out = append(out, editor.Block{Line: t.first, Height: float32(t.last-t.first)*(fs*1.5+9) + 7, Content: func(c *ui.Context, el ui.Element, _ editor.Block) {
			el.Padding(3, 0).ContextMenu(menu).Children(func() {
				if a.detail.findEdit { // 表格里的几处也标出来
					was := mdActive
					defer func() { mdActive = was }()
					mdActive = &mdCtx{query: a.detail.findQuery, cur: -1, segs: map[uint64]mdSeg{}}
				}
				mdPaint{a: a, k: k, fs: fs, lh: fs * 1.625, link: link}.table(c, mdLines(src, 0), 0)
			})
		}})
	}
	if len(out) > 0 || e.boxed {
		e.st.SetBlocks(out)
	}
	e.boxed = len(out) > 0
}

// liveTicks：勾选框是盖在编辑框上的小元素，点一下只改一个字，自成一步撤销，不抢键盘。只建看得见的一段和前后各一屏。
func (a *app) liveTicks(c *ui.Context, k tokens, e *draftEd, menu func(*ui.Menu)) {
	d, view := &e.doc, a.detail.bodyView
	if e.look.raw || !e.live {
		return
	}
	y0 := view.Y - e.box.Y - view.H
	y1 := y0 + 3*max(view.H, 400)
	was := mdActive
	defer func() { mdActive = was }()
	mdActive = &mdCtx{tick: func(at int) {
		s := "x"
		if d.src[at] != ' ' {
			s = " "
		}
		e.st.Buffer.Edit(editor.Edit{Start: at, End: at + 1, Text: s})
	}}
	for i := sort.Search(len(d.lines), func(i int) bool { return float32(e.st.LineTop(i+1)) > y0 }); i < len(d.lines) && float32(e.st.LineTop(i)) < y1; i++ {
		l := &d.lines[i]
		if l.kind != liveItem || l.t.box == 0 || e.open[l.pre] {
			continue
		}
		r, ok := e.st.Rect(l.at + l.t.body)
		if !ok {
			continue
		}
		p := mdPaint{a: a, k: k, fs: e.look.fs, lh: r.H}
		if l.t.quote > 0 {
			p.k.fg = k.fg.Alpha(0.72)
		}
		ui.Box(c).Absolute().Left(r.X - e.markW()).Top(r.Y).Key("tick" + itoa(i)).KeepFocus().ContextMenu(menu).
			HandleInput(func(ui.InputEvent) bool { return false }). // 有自己的一份，按下才不会交给编辑框
			Children(func() {
				p.taskBox(c, d.src[l.at+l.t.box] != ' ', l.at+l.t.box, strings.TrimSpace(d.src[l.at+l.t.body:l.end]))
			})
	}
}

// draftTheme：各种字的颜色。「原文」只改颜色，不加粗不倾斜，字的位置和没上色时一样。
func draftTheme(k tokens, link ui.Color, raw bool) *editor.Theme {
	none := ui.RGBA(255, 255, 255, 0)
	t := &editor.Theme{Background: none, Text: k.fg, ActiveLine: none, Occurrence: none, MatchingBracket: none}
	for i := range t.Tokens {
		t.Tokens[i].Color = k.fg
	}
	soft, done := k.fg.Alpha(0.72), k.fg
	if raw {
		soft, done = k.muted, k.muted
	}
	for i, col := range []ui.Color{k.fg, soft, link, done} {
		for j := range 4 {
			t.Tokens[4*i+j] = editor.TokenStyle{Color: col, Italic: !raw && j&1 != 0, Bold: !raw && j&2 != 0}
		}
	}
	t.Tokens[inkMark].Color, t.Tokens[inkItem].Color = k.muted.Alpha(0.6), k.muted.Alpha(0.6)
	if raw {
		t.Tokens[inkItem].Color, t.Tokens[inkCode].Color = link, k.codeString
	}
	for i := codehl.Plain; i <= codehl.Comment; i++ {
		t.Tokens[inkHL+editor.TokenKind(i)].Color = k.codeColor(i)
	}
	return t
}

// leadStart：光标所在行的行首记号藏着时，⌘← 先停在正文开头，不越过圆点。
func (e *draftEd) leadStart() (int, bool) {
	d, at := &e.doc, e.st.Cursor()
	pre := d.lines[d.lineOf(at)].pre
	if pre < 0 || e.open[pre] {
		return 0, false
	}
	hi := d.marks[pre].hi
	r, _ := e.st.Rect(at)
	z, _ := e.st.Rect(hi)
	return hi, at > hi && r.Y == z.Y // 折下来的那几行照常先到这一行的开头
}

// tableUp：光标在画出来的表格的下一行，按 ↑ 到表格最后一行，不跳到第一行。
func (e *draftEd) tableUp() (int, bool) {
	d, at := &e.doc, e.st.Cursor()
	i := d.lineOf(at)
	if i == 0 || d.lines[i-1].kind != liveTable || e.open[d.lines[i-1].own] {
		return 0, false
	}
	r, _ := e.st.Rect(at)
	z, _ := e.st.Rect(d.lines[i].at)
	return d.lines[i-1].at, r.Y == z.Y // 折下来的那几行照常先往上走
}
