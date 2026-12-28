package main

import (
	"maps"
	"slices"
	"sort"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/egoist/mygo/transfer"
	"github.com/egoist/mygo/ui"
	"github.com/egoist/mygo/ui/editor"

	"github.com/toskr/native/internal/diag"
	"github.com/toskr/native/internal/linkmeta"
	"github.com/toskr/native/internal/store"
)

// 详情窗正文的编辑框（mygo 的 ui/editor）。改的是原文本身，一个字不多一个字不少；记号怎么显示见 detail_live.go。
// 草稿仍然是 a.detail.text（图文卡是 blocks 里的每个文字块，各一个编辑框），选区仍按字数记在 editRange / editSel
// （图文卡是 blkRange / blkSet）；编辑框里按字节，两边只在这个文件里换算。

// draftEd：一个编辑框。
type draftEd struct {
	st    editor.State
	ver   uint64  // 上次对齐时编辑框改到第几版
	text  string  // 上次对齐时的草稿
	box   ui.Rect // 上一帧在窗口里的位置
	drawn float32 // 上次画的时候多宽
	blk   int     // 图文卡的第几块；纯文字卡是 -1
	idle  bool    // 图文卡里光标不在这一段：记号都藏着

	// 「排版」（detail_live.go）。代码卡、网址卡没有（live = false）
	live    bool
	doc     liveDoc
	look    liveLook // 这一帧要的样子；worn、wornVer、open 是编辑框现在的样子
	worn    liveLook
	wornVer uint64
	open    []bool // 每一处记号有没有露出来
	pts     []int  // 照哪几个位置露出来的：各个选区的两头
	boxed   bool   // 有画成表的表格
	near    int    // 正要往前（-1）、往后（1）走一步：旁边那一行也露出来
	down    bool   // 鼠标按着
	hold    time.Time
	back    []editor.Selection // 在画出来的表格上按了右键：光标放回这里。移进表格会露出原文，挂着菜单的那张表就没了
	shapes  map[string]*ui.TextLayout

	// 查找（detail_replace.go）：hitFor 在第 hitVer 版里的每一处；hit 是当前这一处，-1 = 不在这个编辑框里
	hitOn  bool
	hitFor string
	hitVer uint64
	hitAt  [][2]int
	hit    [2]int
}

func newDraftEd(text string, live bool) *draftEd {
	text = lf(text)
	e := &draftEd{text: text, live: live, blk: -1, hit: [2]int{-1, -1}}
	e.st = editor.State{
		Buffer: editor.NewBuffer(text), SoftWrap: true, FitContent: true, NoScrollbars: true, LineNumbers: editor.LineNumbersOff,
		Whitespace: editor.WhitespaceNone, Indent: editor.IndentSpaces, TabSize: 4,
		NoFolding: true, NoActiveLine: true, NoAutoClose: true, NoIndentGuides: true, NoPointerHover: true, Bindings: draftKeys,
	}
	e.ver = e.st.Buffer.Version()
	if live {
		e.st.Buffer.SetLanguage(liveLang(&e.doc))
	}
	return e
}

// draftKeys：编辑框自带的代码编辑键里，窗口要用的和写卡片用不上的都让出来；⌥↑ / ⌥↓ 照系统输入框的习惯按段移动，不搬行。
var draftKeys = func() []editor.Binding {
	cmd, alt, ctrl, sh := ui.Cmd, ui.Alt, ui.Ctrl, ui.Shift
	out := []editor.Binding{
		{Mods: alt, Key: ui.KeyUp, Command: editor.MoveParagraphUp}, {Mods: alt, Key: ui.KeyDown, Command: editor.MoveParagraphDown},
		{Mods: alt | sh, Key: ui.KeyUp, Command: editor.SelectParagraphUp}, {Mods: alt | sh, Key: ui.KeyDown, Command: editor.SelectParagraphDown},
	}
	for _, k := range []struct {
		m ui.Modifiers
		k ui.Key
	}{
		{cmd, ui.KeyEnter}, {cmd | sh, ui.KeyEnter}, {cmd, ui.KeyK}, {cmd | sh, ui.KeyK}, {cmd, ui.KeySlash}, {cmd, ui.KeySemicolon},
		{cmd, ui.KeyL}, {cmd | sh, ui.KeyL}, {cmd | alt, ui.KeyL}, {cmd, ui.KeyU}, {cmd | sh, ui.KeyU}, {cmd, ui.KeyE},
		{cmd, ui.KeyF}, {cmd | alt, ui.KeyF}, {cmd | sh, ui.KeyH}, {cmd, ui.KeyG}, {cmd | sh, ui.KeyG}, {ctrl, ui.KeyG},
		{cmd | alt, ui.KeyBracketLeft}, {cmd | alt, ui.KeyBracketRight}, {cmd, ui.KeyBracketLeft}, {cmd, ui.KeyBracketRight},
		{cmd | sh, ui.KeyBackslash}, {ctrl, ui.KeyM}, {ctrl, ui.KeyJ}, {ctrl, ui.KeyL}, {ctrl, ui.KeySpace}, {ctrl, ui.KeyPageUp}, {ctrl, ui.KeyPageDown},
		{0, ui.KeyF12}, {cmd, ui.KeyF2}, {cmd, ui.KeyF8}, {cmd | sh, ui.KeyF8}, {cmd | alt, ui.KeyZ},
	} {
		out = append(out, editor.Binding{Mods: k.m, Key: k.k, Command: editor.NoCommand})
	}
	return out
}()

// lf：换行一律写成 \n（编辑框里也是），字数才对得上。
func lf(s string) string {
	if !strings.Contains(s, "\r") {
		return s
	}
	return strings.ReplaceAll(strings.ReplaceAll(s, "\r\n", "\n"), "\r", "\n")
}

// byteAt：第 n 个字在第几个字节；runeAt 反过来。
func byteAt(s string, n int) int {
	for i := range s {
		if n <= 0 {
			return i
		}
		n--
	}
	return len(s)
}

func runeAt(s string, b int) int { return utf8.RuneCountInString(s[:max(0, min(b, len(s)))]) }

// diffSpan：from 变成 to，最少要把哪一段（字节）换成什么。
func diffSpan(from, to string) (lo, hi int, in string) {
	for lo < len(from) && lo < len(to) && from[lo] == to[lo] {
		lo++
	}
	for lo > 0 && lo < len(from) && !utf8.RuneStart(from[lo]) || lo > 0 && lo < len(to) && !utf8.RuneStart(to[lo]) {
		lo--
	}
	hi, end := len(from), len(to)
	for hi > lo && end > lo && from[hi-1] == to[end-1] {
		hi, end = hi-1, end-1
	}
	for hi < len(from) && !utf8.RuneStart(from[hi]) {
		hi, end = hi+1, end+1
	}
	return lo, hi, to[lo:end]
}

// sync：编辑框里打过字就写回草稿；草稿在别处改过，只把变动的那一段写进编辑框，自成一步撤销。
func (e *draftEd) sync(text *string) {
	b := e.st.Buffer
	if v := b.Version(); v != e.ver {
		e.ver, e.text = v, b.String()
		*text = e.text
		return
	}
	if *text == e.text {
		return
	}
	*text = lf(*text)
	lo, hi, in := diffSpan(e.text, *text)
	b.Edit(editor.Edit{Start: lo, End: hi, Text: in})
	e.ver, e.text = b.Version(), *text
}

// syncDraft：编辑框和草稿对齐。每帧开头调一次；在帧外读写草稿之前也要调，不然刚打的字会丢。
// 图文卡按「第几段文字」对应：加图、删图时后面几段的光标和撤销都还在。
func (a *app) syncDraft() {
	d := a.detail
	switch {
	case !d.edit:
	case d.blocks == nil:
		if d.ed == nil {
			d.ed = newDraftEd(d.text, !d.editPlain)
		}
		d.ed.sync(&d.text)
	default:
		n := 0
		for i := range d.blocks {
			b := &d.blocks[i]
			if b.Type == "image" {
				continue
			}
			if n == len(d.eds) {
				d.eds = append(d.eds, newDraftEd(b.Text, !d.editPlain))
			}
			d.eds[n].blk = i
			d.eds[n].sync(&b.Text)
			n++
		}
		d.eds = d.eds[:n]
	}
}

// draftEds：正文的编辑框，从上到下。
func (a *app) draftEds() []*draftEd {
	switch d := a.detail; {
	case d.edit && d.blocks != nil:
		return d.eds
	case d.edit && d.ed != nil:
		return []*draftEd{d.ed}
	}
	return nil
}

// draftTie：一次改了几段（处理整篇、全部替换），改之前和之后各段的字。
type draftTie struct{ old, new map[*draftEd]string }

// tieDraft：do 改了不止一段的话，⌘Z 一起退、⇧⌘Z 一起重做。
func (a *app) tieDraft(do func()) {
	texts := func() map[*draftEd]string {
		a.syncDraft()
		m := map[*draftEd]string{}
		for _, e := range a.draftEds() {
			m[e] = e.text
		}
		return m
	}
	t := draftTie{old: texts()}
	do()
	t.new = texts()
	maps.DeleteFunc(t.new, func(e *draftEd, s string) bool { return s == t.old[e] })
	if len(t.new) > 1 {
		a.detail.tie = t
	}
}

// undoTied：在 e 里撤销或重做，正好走过绑着的那一步时，其余几段跟着走。返回 false = 没绑，照常撤销。
func (a *app) undoTied(e *draftEd, redo bool) bool {
	from, to := a.detail.tie.new, a.detail.tie.old
	run, step := editor.Undo, (*editor.Buffer).Undo
	if redo {
		from, to, run, step = to, from, editor.Redo, (*editor.Buffer).Redo
	}
	if _, ok := a.detail.tie.new[e]; !ok || e.st.Buffer.String() != from[e] {
		return false
	}
	e.st.Run(run)
	if e.st.Buffer.String() == to[e] {
		for x := range a.detail.tie.new {
			if x != e && x.st.Buffer.String() == from[x] {
				step(x.st.Buffer)
			}
		}
	}
	return true
}

// rng：选区（字数），起点在前、光标在后，往回选的时候后面那个更小。
func (e *draftEd) rng() [2]int {
	s := e.st.Selection()
	return [2]int{runeAt(e.text, s.Anchor), runeAt(e.text, s.Head)}
}

// place：落选区（字数）。
func (e *draftEd) place(lo, hi int) { e.st.Select(byteAt(e.text, lo), byteAt(e.text, hi)) }

// lineAt：编辑框里纵坐标 y 在第几行；onTable：那里是不是一张画出来的表。
func (e *draftEd) lineAt(y float32) int {
	n := e.st.Buffer.LineCount()
	return min(sort.Search(n, func(i int) bool { return float32(e.st.LineTop(i+1)) > y }), n-1)
}

func (e *draftEd) onTable(y float32) bool {
	d, line := &e.doc, e.lineAt(y)
	return e.boxed && line < len(d.lines) && d.lines[line].kind == liveTable && !e.open[d.lines[line].own]
}

// at：编辑框里的一点落在哪个字前面（字节），以及那里的光标。不会停在藏着的记号中间；画成表的表格只落在它的前面或后面。
func (e *draftEd) at(x, y float32) (int, ui.Rect) {
	b := e.st.Buffer
	line := e.lineAt(y)
	if d := &e.doc; e.onTable(y) {
		m := d.marks[d.lines[line].own]
		first := sort.Search(line, func(i int) bool { return d.lines[i].end >= m.lo })
		off := m.hi
		if first > 0 && y < (float32(e.st.LineTop(first))+float32(e.st.LineTop(line+1)))/2 {
			off = d.lines[first-1].end
		}
		r, _ := e.st.Rect(off)
		return off, r
	}
	start, s := b.Offset(editor.Pos{Line: line}), b.Line(line)
	at := make([]int, 0, len(s)+1)
	for i := range s {
		at = append(at, start+i)
	}
	at = append(at, start+len(s))
	i := sort.Search(len(at), func(i int) bool { // 第一个在这一点后面的位置
		r, _ := e.st.Rect(at[i])
		return r.Y > y || r.Y+r.H > y && r.X > x
	})
	if i == len(at) {
		i--
	} else if i > 0 {
		p, _ := e.st.Rect(at[i-1])
		if r, _ := e.st.Rect(at[i]); r.Y > p.Y && x < p.X+p.H*0.3 || r.Y == p.Y && x-p.X < r.X-x {
			i--
		}
	}
	off := e.settle(at[i])
	r, _ := e.st.Rect(off)
	return off, r
}

const draftPadL, draftPadR = 8, 4 // 编辑框自带的左右内缩；往外挪同样多，字才和阅读时对齐

// draftView 画编辑框。
func (a *app) draftView(c *ui.Context, k tokens, n store.Note, e *draftEd) ui.Element {
	st, link := &e.st, a.onGround(k, stok(c).primary)
	e.look = liveLook{fs: a.detailFS(), raw: a.detail.editRaw, muted: k.muted}
	st.Font, st.LineHeight, st.Theme = ui.Font{Family: fontSans, Size: e.look.fs}, 1.625, draftTheme(k, link, e.look.raw)
	st.Label = tr("笔记内容")
	clip := c.Services()
	st.OnInput = func(ev ui.InputEvent) bool { return a.draftInput(n, e, clip.ReadClipboard, ev) }
	wait := e.hold.Sub(c.Now())
	if e.dress(e.down || wait > 0 || a.dropHov.on); wait > 0 {
		c.After(wait)
	}
	var ta ui.Element
	menu := func(m *ui.Menu) {
		ta.Focus(ui.FocusOptions{PreventScroll: true})
		s := st.Selection()
		none := s.Anchor == s.Head
		if m.Item(trAs("剪切", "Cut")).Disabled(none).Chosen() {
			st.Run(editor.Cut)
		}
		if m.Item(tr("复制")).Disabled(none).Chosen() {
			st.Run(editor.Copy)
		}
		if m.Item(trAs("粘贴", "Paste")).Chosen() && !a.draftPaste(n, e, clip.ReadClipboard()) {
			st.Run(editor.Paste)
		}
		m.Separator()
		if m.Item(trAs("全选", "Select All")).Chosen() {
			st.Run(editor.SelectAll)
		}
	}
	if e.live {
		a.liveTables(k, e, link, menu)
	}
	ta = editor.View(c.Key("ed"), st).Margin(0, -draftPadR, 0, -draftPadL)
	ta.Children(func() { // 自带的右键菜单都是写代码的命令（注释、改大小写）；同一元素上再挂一次不生效，挂在里面一层才换得掉
		layer := func(key string, top, h float32) {
			ui.Box(c).Absolute().Top(top).Left(0).Right(0).Height(h).Key(key).ContextMenu(menu)
		}
		y := float32(0)
		if e.boxed { // 画成表的几处自己有菜单，这里空出来，宽表格才能横着滚
			for i, t := range e.doc.tables {
				if e.open[e.doc.lines[t.first].own] {
					continue
				}
				layer("ed-menu"+itoa(i), y, float32(st.LineTop(t.first))-y)
				y = float32(st.LineTop(t.last + 1))
			}
		}
		layer("ed-menu", y, float32(st.LineTop(st.Buffer.LineCount()))-y)
		a.liveTicks(c, k, e, menu)
	})
	ta.DrawOver(func(p *ui.Painter, r ui.Rect) {
		e.drawn = r.W
		e.over(p, ui.Point{X: r.X, Y: r.Y}, k, link)
	})
	return ta
}

// draftInput：按键和编辑命令先到这里，返回 true 编辑框就不再管。
func (a *app) draftInput(n store.Note, e *draftEd, clip func() string, ev ui.InputEvent) bool {
	switch ev.Kind {
	case ui.InputPointerDown:
		if e.down, e.hold = ev.Button == 0, ev.Time.Add(liveHold); ev.Button == 1 && e.onTable(ev.Y) {
			e.back = e.st.Selections()
		}
	case ui.InputPointerUp:
		e.down = false
	case ui.InputKeyDown, ui.InputText, ui.InputCommand:
		e.thaw(ev)
	}
	if ev.Kind == ui.InputPointerDown || ev.Kind == ui.InputKeyDown || ev.Kind == ui.InputText || ev.Kind == ui.InputCommand {
		a.detail.autoCaret = false
	}
	if ev.Kind == ui.InputKeyDown && ev.Key == ui.KeyTab && ev.Mods&^ui.Shift == 0 {
		dir, cmd := 1, editor.Tab
		if ev.Mods != 0 {
			dir, cmd = -1, editor.Backtab
		}
		if !e.live || !e.listTab(dir) {
			e.st.Run(cmd)
		}
		return true // 没有可改的时编辑框会放行，键盘就跳到别的按钮上，接着打的字丢掉
	}
	if ev.Kind == ui.InputKeyDown && e.live { // 代码卡、网址卡不排版，没有分好的行
		at, ok := 0, false
		switch m := ev.Mods &^ ui.Shift; {
		case ev.Key == ui.KeyLeft && m == ui.Cmd, ev.Key == ui.KeyHome && m == 0, ev.Key == ui.KeyA && m == ui.Ctrl:
			at, ok = e.leadStart()
		case ev.Key == ui.KeyUp && m == 0:
			at, ok = e.tableUp()
		case ev.Key == ui.KeyEnter && ev.Mods == 0:
			return e.listOut()
		}
		if ok {
			from := at
			if ev.Mods&ui.Shift != 0 {
				from = e.st.Selection().Anchor
			}
			e.st.Select(from, at)
			return true
		}
	}
	cmd := ""
	switch {
	case ev.Kind == ui.InputCommand:
		cmd = ev.Text
	case ev.Kind == ui.InputKeyDown && ev.Mods == ui.Cmd:
		cmd = map[ui.Key]string{ui.KeyC: "copy", ui.KeyX: "cut", ui.KeyV: "paste", ui.KeyZ: "undo"}[ev.Key]
	case ev.Kind == ui.InputKeyDown && ev.Mods == ui.Cmd|ui.Shift && ev.Key == ui.KeyZ:
		cmd = "redo"
	}
	switch cmd {
	case "undo", "redo":
		return a.undoTied(e, cmd == "redo")
	case "paste":
		return a.draftPaste(n, e, clip())
	case "pasteAndMatchStyle":
		return a.pasteIntoDetail(n, clip())
	case "copy", "cut": // 没选中字时什么都不做；编辑框自己会拿走整行
		s := e.st.Selection()
		return s.Anchor == s.Head
	}
	return false
}

// draftPaste：所有粘贴（⌘V、「编辑」菜单、右键菜单）先到这里，返回 true 就不再照原样插入。
// 剪贴板里是图片就加进卡；选中一行里的几个字、贴的是一个网址，变成链接。选中的本来就是网址、在代码里的，照常替换。
func (a *app) draftPaste(n store.Note, e *draftEd, clip string) bool {
	if a.pasteIntoDetail(n, clip) {
		return true
	}
	s, url := e.st.Selection(), strings.TrimSpace(clip)
	if !e.live || s.Anchor == s.Head || len(e.st.Selections()) > 1 || !strings.Contains(url, "://") || linkmeta.Detect(url) == "" {
		return false
	}
	lo, hi := min(s.Anchor, s.Head), max(s.Anchor, s.Head)
	l := &e.doc.lines[e.doc.lineOf(lo)]
	if sel := e.text[lo:hi]; strings.TrimSpace(sel) == "" || strings.Contains(sel, "\n") || linkmeta.Detect(sel) != "" || l.kind == liveCode || l.kind == liveFence {
		return false
	}
	if l.t != nil && slices.ContainsFunc(l.t.codes, func(c [2]int) bool { return lo > l.at+c[0] && hi < l.at+c[1] }) {
		return false
	}
	out, _, at := applyMarkdownLink(e.text, runeAt(e.text, lo), runeAt(e.text, hi), url)
	at += utf8.RuneCountInString("](" + url + ")") // 光标放在链接后面，接着打字
	a.applyDetailEdit(n, out, at, at)
	return true
}

// revealDraft：正文随内容长高，外层滚动区不跟光标。光标出了看得见的一段（扣掉标题栏和操作坞）就滚到刚好露出它。
func (a *app) revealDraft(e *draftEd, box ui.Rect) {
	if cr, ok := e.st.Rect(e.st.Cursor()); ok && box.W > 0 {
		a.revealBand(box.Y+cr.Y, cr.H)
	}
}

// markDraft：选区的范围，和拖选松手的那一行（划词工具条照着放）。
func (a *app) markDraft(e *draftEd, ta ui.Element) {
	box, g := ta.Bounds(), &a.detail.sel
	s, rng := e.st.Selection(), e.rng()
	if g.edSel != rng && selDragging() && !a.detail.barHover { // 选区随拖动在变：记下指针（按着工具条的按钮不算）
		x, y, _ := ta.PointerPosition()
		g.edPtr, g.edSel = ui.Point{X: x, Y: y}, rng
	}
	lo, hi := min(s.Anchor, s.Head), max(s.Anchor, s.Head)
	if lo == hi || box.W <= 0 {
		return
	}
	if e.text[hi-1] == '\n' { // 选到了下一行行首（点三下选整行）：范围只算到这一行
		hi = max(lo, hi-1)
	}
	r0, _ := e.st.Rect(lo)
	r1, _ := e.st.Rect(hi)
	if r0.Y == r1.Y {
		a.markSel(ui.Rect{X: box.X + r0.X, Y: box.Y + r0.Y, W: r1.X - r0.X, H: r0.H})
	} else {
		a.markSel(ui.Rect{X: box.X + draftPadL, Y: box.Y + r0.Y, W: box.W - draftPadL - draftPadR, H: r1.Y + r1.H - r0.Y})
	}
	if g.edSel != rng {
		return
	}
	_, r := e.at(g.edPtr.X, g.edPtr.Y) // 指针所在的那一行；比第一行还高算第一行
	switch {
	case r.Y <= r0.Y:
		r = r0
	case r.Y >= r1.Y:
		r = r1
	}
	g.let = selLet{ok: true, down: r1.Y > r0.Y && r.Y == r1.Y, x: box.X + g.edPtr.X, top: box.Y + r.Y, bot: box.Y + r.Y + r.H}
}

// draftBody：纯文字卡编辑态的正文。
func (a *app) draftBody(c *ui.Context, k tokens, n store.Note) {
	a.syncDraft() // 这一帧刚进编辑的，编辑框在这里才建
	a.markHits()
	a.draftPane(c, k, n, a.detail.ed, "detail-ta", 12).Margin(5.85, 0, 0, 0)
}

// draftPane：一个编辑框，至少 lines 行高。外面包一层，点文字下面的空白也落得到光标，拖放的插入线画在同一坐标系里。
func (a *app) draftPane(c *ui.Context, k tokens, n store.Note, e *draftEd, key string, lines float32) ui.Element {
	d, mixed := a.detail, e.blk >= 0
	box := ui.Box(c).FillWidth().MinHeight(lines * 1.625 * a.detailFS()).Cursor(ui.CursorText).Key(key)
	if e.back != nil {
		e.st.SetSelections(e.back...)
		e.back = nil
	}
	set := [2]int{-1, -1} // 双击 / 划词进编辑 / 外部插入后：落在同一处（同 Tauri pendingSelectionRef）
	if !mixed {
		set, d.editSel = d.editSel, set
	} else if d.blkSet[0] == e.blk+1 {
		set, d.blkSet, d.blkActive = [2]int{d.blkSet[1], d.blkSet[2]}, [3]int{}, e.blk+1
	}
	if box.Clicked() {
		end := utf8.RuneCountInString(e.text)
		set = [2]int{end, end}
	}
	placed := set[0] >= 0
	if placed {
		e.place(set[0], set[1])
		e.down, e.hold = false, time.Time{}
	}
	if e.idle = mixed && !placed && d.blkActive != e.blk+1; e.idle { // 光标去了别的一段：这一段的选区收掉
		if s := e.st.Selection(); s.Anchor != s.Head {
			e.st.Select(s.Head, s.Head)
		}
	}
	box.Draw(func(p *ui.Painter, r ui.Rect) {
		e.under(p, ui.Point{X: r.X - draftPadL, Y: r.Y}, r.W+draftPadL+draftPadR, k)
	})
	box.Children(func() {
		ta := a.draftView(c, k, n, e)
		if !e.idle || d.blkActive == 0 && e == d.eds[0] { // 只在进编辑时聚焦一次：每帧 Focus 会抢走标题输入框的焦点（标题输入不了）
			ta.AutoFocus(ui.FocusOptions{PreventScroll: true})
		}
		if w := e.box.W; ta.Bounds().W != w { // 折行按上一帧的宽度算，宽度变了要再排一次
			c.Invalidate()
		}
		e.box = ta.LayoutBounds()
		if w := e.box.W; w > 0 && w != e.drawn { // 图文卡里没露面的一段：挪到看得见的地方画一次，不然它的高度不对，往回滚会跳
			ta.Translate(0, d.bodyView.Y+d.bodyView.H/2-e.box.Y)
			if d.editShown() {
				ta.Opacity(unseen)
			}
			c.Invalidate()
		}
		if placed {
			ta.Focus(ui.FocusOptions{PreventScroll: true})
		}
		a.jumpToHit(e)
		if r, ok := a.draftDrop(ta, n, e, e.blk); ok {
			dropCaret(c, r)
		}
		rng, seen := &d.editRange, d.editRange[0] >= 0 // 进编辑那帧不滚
		if mixed {
			if e.st.Focused() && d.blkActive != e.blk+1 {
				d.blkActive = e.blk + 1
				c.Invalidate()
			}
			if d.blkActive != e.blk+1 {
				return
			}
			rng, seen, d.blkSeen = &d.blkRange, d.blkSeen, true
		}
		prev := *rng
		*rng = e.rng()
		if d.hold.on { // 正在换过去：位置由 alignPlace 管，工具条照阅读页的选区放
			return
		}
		if seen && (placed || prev != *rng && e.st.Focused()) { // 键入 / 粘贴 / 面板添加进来后：外层滚到光标处
			a.revealDraft(e, e.box)
		}
		a.markDraft(e, ta)
	})
	return box
}

// draftDrop：给编辑框挂拖放。悬停时编辑框的光标跟着指针走（同系统文本框），落在原选区里则保留选区高亮（= 将替换它）；
// 另画一条 2pt 主色插入线——拖动时详情窗不是前台窗，系统光标不画，插入线保证看得见。松手插在光标显示处。
func (a *app) draftDrop(ta ui.Element, n store.Note, e *draftEd, block int) (ui.Rect, bool) {
	key := itoa(block)
	local, gotLocal := ui.Drop[cardDrag](ta)
	data, gotData := ui.DropData(ta, detailDropOpts)
	_, over := ui.DataDragOver(ta, detailDropOpts)
	h := &a.dropHov
	mine := h.on && h.key == key
	if !gotLocal && !gotData && !over {
		if mine { // 拖出编辑框没放下：选区还原
			if h.moved {
				e.place(h.orig[0], h.orig[1])
			}
			*h = dropHover{}
		}
		return ui.Rect{}, false
	}
	x, y, _ := ta.PointerPosition()
	off, caret := e.at(x, y)
	idx := runeAt(e.text, off)
	if gotLocal || gotData {
		orig := e.rng()
		if mine {
			idx, orig = h.idx, h.orig // 与最后显示的光标同一处
		}
		*h = dropHover{}
		var notes []store.Note
		if gotLocal {
			for _, id := range local.cardIDs() {
				if x, ok := a.store.Note(id); ok {
					notes = append(notes, x)
				}
			}
		} else if b, err := data.Data.Read(transfer.Text); err == nil && strings.TrimSpace(string(b)) != "" {
			notes = []store.Note{{ID: "drop", Text: string(b)}}
		}
		diag.Push("拖入详情: 落点=%d 原选区=%v 卡片=%d 本进程=%v", idx, orig, len(notes), gotLocal)
		a.dropIntoDraft(n, notes, idx, orig, block)
		return ui.Rect{}, false
	}
	if !mine {
		*h = dropHover{on: true, key: key, orig: e.rng(), idx: -1}
	}
	if inRange(h.orig, idx) { // 落在原选区里：保留选区（松手替换它），插入线不画
		if h.moved {
			e.place(h.orig[0], h.orig[1])
			h.moved = false
		}
		h.idx = idx
		return ui.Rect{}, false
	}
	if idx != h.idx || !h.moved {
		ta.Focus()
		e.place(idx, idx)
		h.moved = true
	}
	h.idx = idx
	caret.X -= draftPadL // 编辑框往左挪了这么多，插入线画在外面那层里
	return caret, true
}
