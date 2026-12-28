package core

import (
	"net/url"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"unicode"
	"unicode/utf8"

	"golang.org/x/net/html"

	"github.com/toskr/native/internal/codehl"
)

// 网页上复制的内容，按它的结构写成 Markdown：标题、列表、待办、表格、代码块、引用、公式、粗体、斜体、删除线、行内代码、
// 链接。规则参考 Quiet 的 paste.rs（github.com/s1dashu/quiet-md，MIT，Copyright (c) 2026 s1dashu），按 Go 重写。
// 各家网页的写法用 Chrome 复制时真正给出的内容核对过：GitHub、VitePress、Mintlify、MDN、KaTeX、维基百科、公众号、
// 掘金、博客园、阿里云、Stack Overflow（2026-12-26）。

// WebMarkdown：plain 是同一次复制得到的纯文字，用来核对没有丢字。images 为真时图片各占一块，位置照原来的。
// 没有结构可写、整个是一段代码、只有一句话，或者和纯文字对不上，返回 nil。
func WebMarkdown(htmlSrc, plain, sourceURL string, images bool) []RichBlock {
	doc, err := html.Parse(strings.NewReader(htmlSrc))
	if err != nil {
		return nil
	}
	w := webConv{base: validHTTP(sourceURL), images: images}
	w.kids(doc, webCtx{})
	w.flush(webCtx{})
	if bold, code := w.bold == w.chars, w.mono == w.chars; w.chars > 0 && (bold || code) { // 通篇一个样的，不是强调
		w = webConv{base: w.base, images: images, noBold: bold, noCode: code}
		w.kids(doc, webCtx{})
		w.flush(webCtx{})
	}
	var out []RichBlock
	var text []webBlock
	flush := func() {
		if len(text) > 0 {
			out = append(out, RichBlock{Text: joinWeb(text)})
		}
		text = nil
	}
	for _, b := range w.out {
		if b.kind == webImage {
			flush()
			out = append(out, RichBlock{Image: true, Alt: b.s})
			continue
		}
		text = append(text, b)
	}
	flush()
	if !w.rich || len(w.out) == 1 && w.out[0].kind == webCode {
		return nil
	}
	if len(out) == 1 && !strings.Contains(out[0].Text, "\n") && webLead.ReplaceAllString(out[0].Text, "") == strings.TrimSpace(plain) {
		return nil // 只复制了一个标题、一条列表：加个记号没有用
	}
	if n := wordCount(plain); (w.chars+w.drop)*10 < n*8 || w.chars > n*3/2+50 {
		return nil
	}
	return out
}

var (
	webLead  = regexp.MustCompile(`^(?:#{1,6}|[-*+>]|\d+\.) +(?:\[[ x]\] +)?`)
	webGaps  = regexp.MustCompile(`\n{3,}`)
	webNums  = regexp.MustCompile(`(?i)linenumber|lineno|hljs-ln-n|pre-numbering|line-index|blob-num|code-?gutter`)
	webLangs = regexp.MustCompile(`(?:^|\s)(?:language-|lang-|highlight-source-|brush: ?)([\w+#-]+)`)
	webHljs  = regexp.MustCompile(`(?:^|\s)hljs ([\w+#-]+)`)
	webLabel = regexp.MustCompile(`(?i)^(?:copy|copied!?|code|run|edit|preview|download|wrap|expand|collapse|复制|已复制|复制代码|代码|运行|编辑|预览|下载|换行|自动换行|展开|收起|折叠|解释)$`)
	webNamed = regexp.MustCompile(`(?i)^(?:text|plaintext|txt|diff|mermaid|dockerfile|nginx|ini|toml|lua|perl|r|ruby|makefile|http|graphql|latex|tex|powershell|bat|csv|markdown|md|vim|elixir|haskell|julia|matlab)$`)
	webPower = regexp.MustCompile(`(?:^|[^A-Za-z])[A-Za-z]{1,2}$|[0-9)]$`)
	webExp   = regexp.MustCompile(`^[-+−]?(?:\d{1,3}|[A-Za-z])$`)
	webFuncs = regexp.MustCompile(`^(?:sin|cos|tan|cot|sec|csc|log|ln|lg|exp|lim|max|min|sup|inf|det|arg|deg|gcd|sinh|cosh|tanh|arcsin|arccos|arctan)$`)
	webSkip  = webSet("head title meta link style script noscript template iframe object embed video audio canvas svg button select option textarea input map area source track annotation annotation-xml")
	webBoxes = webSet("p div section article header footer main aside nav figure figcaption center address dl dt dd form fieldset legend details summary hgroup html body tbody thead tfoot tr td th caption")
)

func webSet(s string) map[string]bool {
	m := map[string]bool{}
	for _, f := range strings.Fields(s) {
		m[f] = true
	}
	return m
}

const (
	webLine  = iota // 一行：<div> 之类，连着的两行之间只换行
	webPara         // 一段：<p>
	webList         // 正在写的列表
	webEnded        // 写完的列表
	webTable
	webHeadOnly // 只有表头的表格
	webCode
	webOther // 标题、引用、分隔线、公式
	webImage
)

type webBlock struct {
	kind int
	s    string
}

func joinWeb(bs []webBlock) string {
	var b strings.Builder
	for i, x := range bs {
		if i > 0 {
			b.WriteByte('\n')
			if x.kind != webLine || bs[i-1].kind != webLine {
				b.WriteByte('\n')
			}
		}
		b.WriteString(x.s)
	}
	return b.String()
}

type webMark struct {
	bold, italic, strike, code bool
	link                       string
}

// webItem：正在写的列表项。mark 是记号（「- 」「2. 」「- [x] 」），写过一次就清空；pad 是它下面接着写的行多缩进几格。
type webItem struct {
	ind, mark string
	pad       int
}

type webCtx struct {
	st   webMark
	item *webItem
	p    bool // 在 <p> 里
	pre  bool // 换行是写的人换的（white-space: pre-wrap）
}

type webRun struct {
	s  string
	st webMark
}

type webConv struct {
	base              *url.URL
	images            bool
	noBold, noCode    bool
	head, cell        bool // 在标题里、在表格的格子里
	out               []webBlock
	para              []webRun
	rich              bool
	chars, bold, mono int    // 写了多少个字（和 wordCount 同一个数法），其中粗体、代码各多少
	drop              int    // 有意不要的字：按钮、代码块旁边的语言名、行号
	listTag           string // 上一个写完的列表：ul / ol，和它的下一个编号
	listNext          int
}

func wordCount(s string) (n int) {
	for _, r := range s {
		if unicode.IsLetter(r) || unicode.IsDigit(r) {
			n++
		}
	}
	return n
}

func webAttr(n *html.Node, key string) string {
	for _, a := range n.Attr {
		if a.Key == key {
			return a.Val
		}
	}
	return ""
}

func webFind(n *html.Node, ok func(*html.Node) bool) *html.Node {
	for k := n.FirstChild; k != nil; k = k.NextSibling {
		if k.Type == html.ElementNode && ok(k) {
			return k
		}
		if f := webFind(k, ok); f != nil {
			return f
		}
	}
	return nil
}

func webTag(tag string) func(*html.Node) bool {
	return func(n *html.Node) bool { return n.Data == tag }
}

type webStyle struct {
	weight, slant             int // 1 = 粗 / 斜，-1 = 明写着不粗 / 不斜
	strike, hidden, pre, mono bool
	inline, block             bool
	align                     string
}

func webStyleOf(n *html.Node) (st webStyle) {
	st.align = strings.ToLower(webAttr(n, "align"))
	for _, d := range strings.Split(webAttr(n, "style"), ";") {
		k, v, _ := strings.Cut(d, ":")
		v = strings.TrimSpace(strings.TrimSuffix(strings.ToLower(strings.TrimSpace(v)), "!important"))
		is := func(ps ...string) bool {
			for _, p := range ps {
				if strings.HasPrefix(v, p) {
					return true
				}
			}
			return false
		}
		switch strings.ToLower(strings.TrimSpace(k)) {
		case "font-weight":
			if w, err := strconv.Atoi(v); w >= 600 || is("bold") {
				st.weight = 1
			} else if err == nil || is("normal", "lighter") { // inherit 之类跟着外面走
				st.weight = -1
			}
		case "font-style":
			if is("italic", "oblique") {
				st.slant = 1
			} else if is("normal") {
				st.slant = -1
			}
		case "text-decoration", "text-decoration-line":
			st.strike = st.strike || strings.Contains(v, "line-through")
		case "display":
			st.hidden, st.inline, st.block = st.hidden || is("none"), is("inline"), is("block", "flex", "grid", "list-item")
		case "visibility":
			st.hidden = st.hidden || is("hidden")
		case "white-space", "white-space-collapse":
			st.pre = is("pre", "break-spaces")
		case "font-family", "font":
			for _, f := range []string{"monospace", "menlo", "consolas", "monaco", "courier", "sfmono", "sf mono", "jetbrains mono"} {
				st.mono = st.mono || strings.Contains(v, f)
			}
		case "text-align":
			st.align = v
		}
	}
	return st
}

func (w *webConv) kids(n *html.Node, cx webCtx) {
	for k := n.FirstChild; k != nil; k = k.NextSibling {
		w.node(k, cx)
	}
}

func (w *webConv) node(n *html.Node, cx webCtx) {
	if n.Type == html.TextNode {
		w.text(n.Data, cx)
		return
	}
	if n.Type != html.ElementNode {
		w.kids(n, cx)
		return
	}
	class, st := webAttr(n, "class"), webStyleOf(n)
	if webSkip[n.Data] || st.hidden || webAttr(n, "role") == "button" || strings.Contains(class, "sr-only") || strings.Contains(class, "visually-hidden") {
		w.drop += wordCount(webRaw(n))
		return
	}
	if src, display := webTeX(n, class); src != "" {
		w.rich = true
		w.chars += wordCount(webText(n)) // 按画出来的字数，和纯文字才对得上
		if display {
			w.emit(webOther, "$$"+src+"$$", cx)
		} else {
			w.push("$"+src+"$", cx.st)
		}
		return
	}
	cx.pre = cx.pre || st.pre || strings.Contains(class, "whitespace-pre-wrap")
	switch n.Data {
	case "br":
		w.push("\n", cx.st)
	case "sup": // 平方、负指数写成 x^2；脚注和 1st 照原样
		if webExp.MatchString(strings.TrimSpace(webText(n))) && webPower.MatchString(w.tail()) {
			w.push("^", cx.st)
		}
		w.kids(n, cx)
	case "img":
		if src, _ := normalizeImageSource(webAttr(n, "src"), w.base); w.images && src != "" {
			w.emit(webImage, strings.TrimSpace(anyWS.ReplaceAllString(webAttr(n, "alt"), " ")), cx)
		}
	case "hr":
		w.emit(webOther, "---", cx)
	case "h1", "h2", "h3", "h4", "h5", "h6":
		s, imgs := w.inside(n, webConv{noBold: true, noCode: w.noCode, head: true})
		if s != "" {
			w.rich = true
			w.emit(webOther, strings.Repeat("#", int(n.Data[1]-'0'))+" "+webOneLine(s), cx)
		}
		w.out = append(w.out, imgs...)
	case "ul", "ol", "menu":
		w.flush(cx)
		w.list(n, cx)
	case "li":
		w.flush(cx)
		w.item(n, cx, &webItem{mark: "- ", pad: 2})
	case "blockquote":
		s, imgs := w.inside(n, webConv{noBold: w.noBold, noCode: w.noCode})
		if s != "" {
			w.rich = true
			w.emit(webOther, strings.ReplaceAll("> "+strings.ReplaceAll(s, "\n", "\n> "), "> \n", ">\n"), cx)
		}
		w.out = append(w.out, imgs...)
	case "pre":
		words := ""
		if code := webFind(n, webTag("code")); code != nil { // ChatGPT 把语言名和按钮放在 <pre> 里
			words = webBeside(n, code)
		}
		w.code(n, n, words, cx)
	case "table":
		if webFind(n, func(k *html.Node) bool { return k.Data == "td" && webNums.MatchString(webAttr(k, "class")) }) != nil {
			w.code(n, n, "", cx) // 一行一格、旁边一列行号的代码
			return
		}
		w.table(n, cx)
	default:
		box := st.block || webBoxes[n.Data] && !st.inline
		if box || strings.Contains(n.Data, "-") {
			if pre, words := webCodeBox(n); pre != nil {
				w.code(n, pre, words, cx)
				return
			}
		}
		if box {
			w.flush(cx)
			cx.p = n.Data == "p"
			w.kids(n, cx)
			w.flush(cx)
			return
		}
		w.inline(n, st, cx)
	}
}

// inline：行内的标签和样式加到文字上的记号。
func (w *webConv) inline(n *html.Node, st webStyle, cx webCtx) {
	switch n.Data {
	case "b", "strong":
		cx.st.bold = true
	case "i", "em", "cite", "dfn", "var":
		cx.st.italic = true
	case "s", "strike", "del":
		cx.st.strike = true
	case "code", "kbd", "samp", "tt":
		cx.st.code = true
	case "span": // 等宽字的词就是行内代码（Notion、Google Docs）
		cx.st.code = cx.st.code || st.mono
	case "a":
		if s := strings.TrimSpace(webText(n)); (s == "#" || s == "¶" || s == "§") && strings.Contains(webAttr(n, "href"), "#") {
			return // 标题旁边的锚点
		}
		cx.st.link = w.href(n)
	}
	if st.weight != 0 && n.Data != "a" { // 链接的粗细是网页给链接的样子，不是强调
		cx.st.bold = st.weight > 0
	}
	if st.slant != 0 {
		cx.st.italic = st.slant > 0
	}
	cx.st.strike = cx.st.strike || st.strike
	w.kids(n, cx)
}

// href：链接的地址。页内跳转、脚本和补不全的相对地址不要。
func (w *webConv) href(n *html.Node) string {
	u, err := url.Parse(strings.TrimSpace(webAttr(n, "href")))
	if err != nil {
		return ""
	}
	if w.base != nil {
		u = w.base.ResolveReference(u)
	}
	if u.Fragment != "" && (w.head || w.base != nil && u.Host == w.base.Host && u.Path == w.base.Path && u.RawQuery == w.base.RawQuery) {
		return ""
	}
	if u.Scheme != "http" && u.Scheme != "https" && u.Scheme != "mailto" {
		return ""
	}
	return u.String()
}

// text：网页的空白规则，连着的空白算一个，行首的不要。
func (w *webConv) text(s string, cx webCtx) {
	last, _ := utf8.DecodeLastRuneInString(w.tail())
	var b strings.Builder
	for _, r := range s {
		switch {
		case r == 0x200B || r == 0xFEFF || r == 0x2060: // 撑住空行、防断行用的零宽字符
			continue
		case r == '\n' && cx.pre:
		case unicode.IsSpace(r):
			if last == ' ' || last == '\n' || last == utf8.RuneError {
				continue
			}
			r = ' '
		case unicode.IsLetter(r) || unicode.IsDigit(r):
			w.chars++
			if cx.st.bold {
				w.bold++
			}
			if cx.st.code {
				w.mono++
			}
		}
		b.WriteRune(r)
		last = r
	}
	w.push(b.String(), cx.st)
}

// tail：这一段已经写了的最后一截，空的是行首。
func (w *webConv) tail() string {
	if len(w.para) == 0 {
		return ""
	}
	return w.para[len(w.para)-1].s
}

// push：接上一截文字。换行单独成一截，记号不跨行。
func (w *webConv) push(s string, st webMark) {
	st.bold, st.code = st.bold && !w.noBold, st.code && !w.noCode
	for i, p := range strings.Split(s, "\n") {
		if i > 0 {
			w.para = append(w.para, webRun{s: "\n"})
		}
		if n := len(w.para); p != "" && n > 0 && w.para[n-1].st == st && w.para[n-1].s != "\n" {
			w.para[n-1].s += p
		} else if p != "" {
			w.para = append(w.para, webRun{p, st})
		}
	}
}

// flush：把攒着的行内文字写成一段；在列表项里就接在那一项上。
func (w *webConv) flush(cx webCtx) {
	s := w.runs()
	if s == "" {
		return
	}
	n, it := len(w.out), cx.item
	on := n > 0 && w.out[n-1].kind == webList
	if it == nil || it.mark == "" && !on { // 列表项里排在代码块后面的话，自成一段
		kind := webLine
		if cx.p || it != nil {
			kind = webPara
		}
		w.out = append(w.out, webBlock{kind, s})
		return
	}
	w.rich = true
	pad := it.ind + strings.Repeat(" ", it.pad)
	line := pad
	if it.mark != "" {
		line, it.mark = it.ind+it.mark, ""
	}
	line += strings.ReplaceAll(strings.ReplaceAll(s, "\n\n", "\n"), "\n", "\n"+pad)
	if on {
		w.out[n-1].s += "\n" + line
		return
	}
	w.out = append(w.out, webBlock{webList, line})
}

func (w *webConv) emit(kind int, s string, cx webCtx) {
	w.flush(cx)
	w.out = append(w.out, webBlock{kind, s})
}

// webPiece：一截有字的文字。gap 是它前面的空白，marks 是要加的记号，链接写成「[](地址)」。
type webPiece struct {
	gap, s string
	marks  []string
}

// runs：攒着的文字加上记号。记号贴着字写，两头的空格留在外面；相邻几截共有的记号只写一次，延续得长的在外层。
func (w *webConv) runs() string {
	var ps []webPiece
	gap := ""
	for _, r := range w.para {
		body := strings.TrimSpace(r.s)
		if body == "" {
			gap += r.s
			continue
		}
		pre, post, _ := strings.Cut(r.s, body)
		p := webPiece{gap: gap + pre, s: body}
		if u := r.st.link; u != "" && webBare(u) != webBare(body) {
			if strings.ContainsAny(u, " ()<>") {
				u = "<" + strings.NewReplacer("<", "%3C", ">", "%3E").Replace(u) + ">"
			}
			p.marks = append(p.marks, "[]("+u+")")
		}
		if r.st.bold {
			p.marks = append(p.marks, "**")
		}
		if r.st.italic {
			p.marks = append(p.marks, "*")
		}
		if r.st.strike {
			p.marks = append(p.marks, "~~")
		}
		w.rich = w.rich || r.st.code || len(p.marks) > 0
		if r.st.code {
			m := "`"
			for strings.Contains(body, m) {
				m += "`"
			}
			if m != "`" {
				body = " " + body + " "
			}
			p.s = m + body + m
		}
		ps, gap = append(ps, p), post
	}
	w.para = nil
	var b strings.Builder
	var open []string
	closeTo := func(k int) {
		for ; len(open) > k; open = open[:len(open)-1] {
			b.WriteString(strings.TrimPrefix(open[len(open)-1], "["))
		}
	}
	for i, p := range ps {
		k := 0
		for k < len(open) && slices.Contains(p.marks, open[k]) && !strings.Contains(p.gap, "\n") {
			k++
		}
		closeTo(k)
		b.WriteString(p.gap)
		long := func(m string) (n int) {
			for _, q := range ps[i+1:] {
				if !slices.Contains(q.marks, m) || strings.Contains(q.gap, "\n") {
					break
				}
				n++
			}
			return n
		}
		slices.SortStableFunc(p.marks, func(x, y string) int { return long(y) - long(x) })
		for _, m := range p.marks {
			if !slices.Contains(open, m) {
				if strings.HasPrefix(m, "[") {
					b.WriteByte('[')
				} else {
					b.WriteString(m)
				}
				open = append(open, m)
			}
		}
		b.WriteString(p.s)
	}
	closeTo(0)
	ls := strings.Split(b.String(), "\n")
	for i := range ls {
		ls[i] = strings.TrimSpace(ls[i])
	}
	return webGaps.ReplaceAllString(strings.Trim(strings.Join(ls, "\n"), "\n"), "\n\n")
}

func webBare(u string) string {
	return strings.TrimSuffix(strings.TrimPrefix(strings.TrimPrefix(u, "https://"), "http://"), "/")
}

// inside：单独转换 n 里面的内容，返回文字和其中的图片（标题、引用、格子里写不下图片，跟在后面）。
func (w *webConv) inside(n *html.Node, sub webConv) (string, []webBlock) {
	sub.base, sub.images = w.base, w.images
	sub.kids(n, webCtx{})
	sub.flush(webCtx{})
	w.chars, w.bold, w.mono, w.drop, w.rich = w.chars+sub.chars, w.bold+sub.bold, w.mono+sub.mono, w.drop+sub.drop, w.rich || sub.rich
	var text, imgs []webBlock
	for _, b := range sub.out {
		if b.kind == webImage {
			imgs = append(imgs, b)
		} else {
			text = append(text, b)
		}
	}
	return joinWeb(text), imgs
}

func webOneLine(s string) string { return strings.Join(strings.Fields(s), " ") }

func (w *webConv) list(n *html.Node, cx webCtx) {
	num, pad, ind := 1, 2, ""
	if v, err := strconv.Atoi(webAttr(n, "start")); err == nil {
		num = v
	}
	top, m := cx.item == nil, len(w.out)
	if !top {
		ind = cx.item.ind + strings.Repeat(" ", cx.item.pad)
	} else if m > 0 && w.out[m-1].kind == webEnded && w.listTag == n.Data && (n.Data != "ol" || num > 1 && num == w.listNext) {
		w.out[m-1].kind = webList // 一项一个列表的写法（飞书）：接着上一个写
	}
	for k := n.FirstChild; k != nil; k = k.NextSibling {
		switch {
		case k.Type != html.ElementNode:
		case k.Data == "li":
			it := &webItem{ind: ind, mark: "- ", pad: 2}
			if n.Data == "ol" {
				if v, err := strconv.Atoi(webAttr(k, "value")); err == nil {
					num = v
				}
				it.mark = strconv.Itoa(num) + ". "
				it.pad = len(it.mark)
				num++
			}
			if on, ok := webCheck(k); ok {
				it.mark, it.pad = "- [ ] ", 2
				if on {
					it.mark = "- [x] "
				}
			}
			pad = it.pad
			w.item(k, cx, it)
		case k.Data == "ul" || k.Data == "ol": // 直接套在列表里的列表，算上一项的
			sub := cx
			sub.item = &webItem{ind: ind, pad: pad}
			w.list(k, sub)
		default:
			w.node(k, cx)
			w.flush(cx)
		}
	}
	if m := len(w.out); top && m > 0 && w.out[m-1].kind == webList {
		w.out[m-1].kind, w.listTag, w.listNext = webEnded, n.Data, num
	}
}

func (w *webConv) item(li *html.Node, cx webCtx, it *webItem) {
	cx.item, cx.p = it, false
	w.kids(li, cx)
	w.flush(cx)
}

// webCheck：这一项是不是待办、勾没勾。
func webCheck(li *html.Node) (on, ok bool) {
	switch webAttr(li, "data-list") { // 飞书
	case "done":
		return true, true
	case "check", "undone", "todo":
		return false, true
	}
	for k := li.FirstChild; k != nil; k = k.NextSibling {
		if k.Type != html.ElementNode || k.Data == "ul" || k.Data == "ol" {
			continue
		}
		if k.Data == "input" && strings.EqualFold(webAttr(k, "type"), "checkbox") {
			for _, a := range k.Attr {
				on = on || a.Key == "checked"
			}
			return on, true
		}
		if on, ok := webCheck(k); ok {
			return on, true
		}
	}
	return false, false
}

// webTeX：公式的 TeX，和它是不是单独占一行。页面留着源码就用源码（Gemini 写在 data-math 里）；浏览器复制 KaTeX 时
// 不带源码，按同时画出来的 MathML 写回去。
func webTeX(n *html.Node, class string) (src string, display bool) {
	for _, k := range []string{"data-math", "data-latex", "data-tex", "data-formula"} {
		if src == "" {
			src = webAttr(n, k)
		}
	}
	if src == "" {
		if n.Data != "math" && !strings.HasPrefix(class, "katex") && !strings.HasPrefix(class, "MathJax") {
			return "", false
		}
		math, note := n, webFind(n, func(k *html.Node) bool {
			return k.Data == "annotation" && strings.Contains(webAttr(k, "encoding"), "tex")
		})
		if n.Data != "math" {
			math = webFind(n, webTag("math"))
		}
		switch {
		case note != nil:
			src = webText(note)
		case math != nil:
			src = webMath(math)
		}
	}
	block := func(k *html.Node) bool {
		c := webAttr(k, "class")
		return webAttr(k, "display") == "block" || strings.Contains(c, "katex-display") || strings.Contains(c, "math-block") || strings.Contains(c, "MathJax_Display") || strings.Contains(c, "math-element-block")
	}
	return webOneLine(src), block(n) || webFind(n, block) != nil
}

var webAccents = map[string]string{"¯": "bar", "‾": "bar", "^": "hat", "ˆ": "hat", "~": "tilde", "˜": "tilde", "→": "vec", "⃗": "vec", "˙": "dot", "¨": "ddot"}

// webMath：MathML 写成 TeX。希腊字母、≤、∑ 这些照原样的字写。
func webMath(n *html.Node) string {
	var k []*html.Node
	for c := n.FirstChild; c != nil; c = c.NextSibling {
		if c.Type == html.ElementNode {
			k = append(k, c)
		}
	}
	at := func(i int) string {
		if i >= len(k) {
			return ""
		}
		return strings.TrimSpace(webMath(k[i]))
	}
	arg := func(i int) string { // 一个字的不用括起来
		s := at(i)
		if utf8.RuneCountInString(s) == 1 {
			return s
		}
		return "{" + s + "}"
	}
	join := func(sep string) string {
		var ss []string
		for i := range k {
			ss = append(ss, webMath(k[i]))
		}
		return strings.Join(ss, sep)
	}
	leaf := func() string {
		s := strings.NewReplacer("\u2061", "", "\u2062", "", "\u2063", "", "\u2064", "", "\u2060", "").Replace(webText(n))
		return strings.NewReplacer("{", `\{`, "}", `\}`, "%", `\%`, "#", `\#`, "&", `\&`).Replace(webOneLine(s))
	}
	switch n.Data {
	case "mi":
		s := leaf()
		if webFuncs.MatchString(s) {
			return `\` + s + " "
		}
		if utf8.RuneCountInString(s) > 1 {
			return `\mathrm{` + s + "}"
		}
		return s
	case "mn", "mo":
		return leaf()
	case "mtext", "ms":
		if s := leaf(); s != "" {
			return `\text{` + s + "}"
		}
		return " "
	case "mspace":
		return " "
	case "mphantom", "annotation", "annotation-xml":
		return ""
	case "msub":
		return arg(0) + "_" + arg(1)
	case "msup":
		return arg(0) + "^" + arg(1)
	case "msubsup", "munderover":
		return arg(0) + "_" + arg(1) + "^" + arg(2)
	case "munder":
		if s := at(0); strings.HasPrefix(s, `\`) || strings.ContainsAny(s, "∑∏∫⋃⋂") {
			return s + "_" + arg(1)
		}
		return `\underset{` + at(1) + "}{" + at(0) + "}"
	case "mover":
		if a := webAccents[at(1)]; a != "" {
			return `\` + a + "{" + at(0) + "}"
		}
		return `\overset{` + at(1) + "}{" + at(0) + "}"
	case "mfrac":
		return `\frac{` + at(0) + "}{" + at(1) + "}"
	case "msqrt":
		return `\sqrt{` + strings.TrimSpace(join("")) + "}"
	case "mroot":
		return `\sqrt[` + at(1) + "]{" + at(0) + "}"
	case "mtr":
		return join(" & ")
	case "mtable":
		return `\begin{matrix} ` + join(` \\ `) + ` \end{matrix}`
	}
	return join("")
}

// webRaw：里面所有的字，数字数用。
func webRaw(n *html.Node) string {
	if n.Type == html.TextNode {
		return n.Data
	}
	if n.Data == "style" || n.Data == "script" || n.Data == "head" {
		return ""
	}
	var b strings.Builder
	for k := n.FirstChild; k != nil; k = k.NextSibling {
		b.WriteString(webRaw(k))
	}
	return b.String()
}

// webText：原样的文字，<br> 和一行一个的 <div> 换成换行（取代码用）。行号不要。
func webText(n *html.Node) string {
	var b strings.Builder
	line := func() {
		if s := b.String(); s != "" && !strings.HasSuffix(s, "\n") {
			b.WriteByte('\n')
		}
	}
	var walk func(*html.Node)
	walk = func(n *html.Node) {
		if n.Type == html.TextNode {
			b.WriteString(strings.NewReplacer("\u00a0", " ", "\r\n", "\n", "\u200b", "", "\ufeff", "").Replace(n.Data))
			return
		}
		if n.Type == html.ElementNode && (webSkip[n.Data] || webNums.MatchString(webAttr(n, "class"))) {
			return
		}
		box := n.Data == "div" || n.Data == "p" || n.Data == "li" || n.Data == "tr"
		if n.Data == "br" {
			b.WriteByte('\n')
		}
		if box {
			line()
		}
		for k := n.FirstChild; k != nil; k = k.NextSibling {
			walk(k)
		}
		if box {
			line()
		}
	}
	for k := n.FirstChild; k != nil; k = k.NextSibling {
		walk(k)
	}
	return b.String()
}

// webBeside：n 里面、inner 以外的字。
func webBeside(n, inner *html.Node) string {
	var b strings.Builder
	var walk func(*html.Node)
	walk = func(n *html.Node) {
		for k := n.FirstChild; k != nil; k = k.NextSibling {
			switch {
			case k == inner || webSkip[k.Data] || webAttr(k, "role") == "button" || webNums.MatchString(webAttr(k, "class")):
			case k.Type == html.TextNode:
				b.WriteString(" " + k.Data)
			default:
				walk(k)
			}
		}
	}
	walk(n)
	return webOneLine(b.String())
}

// webCodeBox：代码块外面的框（ChatGPT、DeepSeek、Kimi、MDN……）。里面一个 <pre>，旁边只有语言名和按钮上的字；还有别的话就不算，
// 那些话要留着。
func webCodeBox(n *html.Node) (pre *html.Node, words string) {
	if pre = webFind(n, webTag("pre")); pre == nil {
		return nil, ""
	}
	words = webBeside(n, pre)
	lang := webLang(pre)
	for _, f := range strings.Fields(words) {
		if !webLabel.MatchString(f) && !webNamed.MatchString(f) && codehl.Named(f) == "" && !strings.EqualFold(f, lang) {
			return nil, ""
		}
	}
	same := func(k *html.Node) bool { return k.Data == "img" || k.Data == "pre" && k != pre }
	if webFind(n, same) != nil {
		return nil, ""
	}
	return pre, words
}

// code：代码块。box 是它外面的框，words 是框里旁边的几个字，页面没写语言时从里面认。
func (w *webConv) code(box, pre *html.Node, words string, cx webCtx) {
	var codes []string // 公众号一行一个 <code>
	var walk func(*html.Node)
	walk = func(n *html.Node) {
		for k := n.FirstChild; k != nil; k = k.NextSibling {
			if k.Data == "code" && k.Type == html.ElementNode {
				codes = append(codes, strings.TrimSuffix(webText(k), "\n"))
			} else {
				walk(k)
			}
		}
	}
	walk(pre)
	body := strings.Join(codes, "\n")
	if len(codes) == 0 {
		body = webText(pre)
	}
	body = strings.TrimRightFunc(body, unicode.IsSpace)
	for i := strings.IndexByte(body, '\n'); i >= 0 && strings.TrimSpace(body[:i]) == ""; i = strings.IndexByte(body, '\n') {
		body = body[i+1:]
	}
	if body == "" {
		return
	}
	n := wordCount(body)
	w.chars, w.mono, w.drop, w.rich = w.chars+n, w.mono+n, w.drop+max(0, wordCount(webRaw(box))-n), true
	if w.cell {
		w.push(webOneLine(body), webMark{code: true})
		return
	}
	lang := webLang(pre)
	for _, f := range strings.Fields(words) {
		if f = strings.ToLower(f); lang == "" && (codehl.Named(f) != "" || webNamed.MatchString(f)) {
			lang = f
		}
	}
	if lang == "text" || lang == "plaintext" || lang == "txt" || lang == "none" {
		lang = ""
	}
	fence := "```"
	for strings.Contains(body, fence) {
		fence += "`"
	}
	w.emit(webCode, fence+lang+"\n"+body+"\n"+fence, cx)
}

// webLang：属性或类名里写着的语言，在 <pre>、它里面的 <code> 或外面一层上。
func webLang(pre *html.Node) string {
	for _, n := range []*html.Node{pre, webFind(pre, webTag("code")), pre.Parent} {
		if n == nil {
			continue
		}
		for _, k := range []string{"data-lang", "data-language", "data-lark-language", "language"} {
			if v := strings.TrimSpace(webAttr(n, k)); v != "" {
				return strings.ToLower(v)
			}
		}
		if m := webLangs.FindStringSubmatch(webAttr(n, "class")); m != nil {
			return strings.ToLower(m[1])
		}
		if m := webHljs.FindStringSubmatch(webAttr(n, "class")); m != nil && codehl.Named(m[1]) != "" {
			return strings.ToLower(m[1])
		}
	}
	return ""
}

// table：表格。跨列的格子后面补空格子，跨行的在下面留空；排版用的表格（套着表格、只有一列）按普通内容写。
func (w *webConv) table(n *html.Node, cx webCtx) {
	w.flush(cx)
	var trs []*html.Node
	var walk func(*html.Node)
	walk = func(n *html.Node) {
		for k := n.FirstChild; k != nil; k = k.NextSibling {
			if k.Data == "tr" {
				trs = append(trs, k)
			} else if k.Type == html.ElementNode && k.Data != "table" {
				walk(k)
			}
		}
	}
	walk(n)
	var grid [][]*html.Node
	taken := map[[2]int]bool{}
	cols, heads := 0, 0
	for y, tr := range trs {
		var row []*html.Node
		th := true
		for k := tr.FirstChild; k != nil; k = k.NextSibling {
			if k.Data != "td" && k.Data != "th" {
				continue
			}
			for taken[[2]int{y, len(row)}] {
				row = append(row, nil)
			}
			th = th && k.Data == "th"
			x, _ := strconv.Atoi(webAttr(k, "colspan"))
			d, _ := strconv.Atoi(webAttr(k, "rowspan"))
			for i := range min(max(x, 1), 50) {
				for j := 1; j < min(d, 200); j++ {
					taken[[2]int{y + j, len(row)}] = true
				}
				if i == 0 {
					row = append(row, k)
				} else {
					row = append(row, nil)
				}
			}
		}
		if th && len(grid) == heads {
			heads++
		}
		grid = append(grid, row)
		cols = max(cols, len(row))
	}
	if cols < 2 || webAttr(n, "role") == "presentation" || webFind(n, webTag("table")) != nil {
		for _, tr := range trs {
			for k := tr.FirstChild; k != nil; k = k.NextSibling {
				w.kids(k, webCtx{st: cx.st})
				w.flush(webCtx{})
			}
		}
		return
	}
	var ls []string
	var imgs []webBlock
	for y, row := range grid {
		line := "|"
		for x := range cols {
			s := ""
			if x < len(row) && row[x] != nil {
				var im []webBlock
				s, im = w.inside(row[x], webConv{noBold: w.noBold || row[x].Data == "th" && y < max(heads, 1), noCode: w.noCode, cell: true})
				s, imgs = strings.ReplaceAll(webOneLine(s), "|", `\|`), append(imgs, im...)
			}
			line += " " + s + " |"
		}
		ls = append(ls, line)
	}
	w.rich = true
	if m := len(w.out); heads == 0 && m > 0 && w.out[m-1].kind == webHeadOnly && strings.HasSuffix(w.out[m-1].s, "|\n|"+strings.Repeat(" --- |", cols)) {
		w.out[m-1].kind = webTable // 表头单独画成一张表的（Kimi 的吸顶表头），接在一起
		w.out[m-1].s += "\n" + strings.Join(ls, "\n")
		w.out = append(w.out, imgs...)
		return
	}
	rule := "|"
	for x := range cols {
		al := ""
		if y := min(1, len(grid)-1); x < len(grid[y]) && grid[y][x] != nil {
			al = webStyleOf(grid[y][x]).align
		}
		switch al {
		case "right", "end":
			rule += " ---: |"
		case "center", "-webkit-center":
			rule += " :---: |"
		default:
			rule += " --- |"
		}
	}
	kind := webTable
	if len(grid) == heads {
		kind = webHeadOnly
	}
	w.out = append(w.out, webBlock{kind, strings.Join(append([]string{ls[0], rule}, ls[1:]...), "\n")})
	w.out = append(w.out, imgs...)
}
