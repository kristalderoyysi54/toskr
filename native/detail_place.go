package main

import (
	"cmp"
	"slices"
	"sort"
	"strings"
	"unicode/utf8"

	"github.com/egoist/mygo/ui"

	"github.com/toskr/native/internal/store"
)

// 读到哪，编辑就停在哪：进出编辑时，正看着的那一段留在原来的高度。
// 阅读页和编辑框的段距、折行不一样，要两边都排出来才对得上：换过去之前的两三帧，原来那一边照常看得见，
// 要换过去的那一边藏着排版（detailBody），对齐了再换，中间不闪。停在最顶上时不用对，直接换。

// unseen：看不出来，但照样画的不透明度（框架在 0.001 以下就不画了）。编辑框画过一次才知道自己多宽，没画过的一直按 600 折行。
const unseen = 0.0011

// placeHold：正在换。
type placeHold struct {
	on, done bool
	n        int     // 等了几遍
	top      float32 // 正文上边距停在这里：查找栏收起的动画不能和换过去混在一起
	dy       float32 // 藏着的那一边往下挪这么多，就是换过去以后在窗口里的位置
	plain    map[plainKey][]placeRow
}

type plainKey struct {
	base  int
	w, fs float32
}

// placeRow：阅读页里的一段，是原文第几个字到第几个字，上沿和下沿（窗口坐标）。
type placeRow struct {
	from, to int
	y0, y1   float32
	table    bool
}

type rowY = func(placeRow) (y0, y1 float32)

// editShown：现在看见的是编辑框，还是阅读页。
func (d *detailState) editShown() bool { return d.edit != d.hold.on }

// holdPlace：要换到另一边了。上一次还没换完，就是又换回来：看见的那一边没变，不用对。
func (a *app) holdPlace() {
	d := a.detail
	d.hold = placeHold{on: !d.hold.on && d.scroll.Y > 0, top: d.bodyInset[0] - d.bodyLag}
}

// alignPlace：两边都排好以后，算出换过去要滚到哪，先把藏着的那一边挪到位；上一帧已经在位了，下一遍就换。
func (a *app) alignPlace(c *ui.Context, n store.Note, hidden ui.Element, top, bottom float32) {
	d := a.detail
	h, box, view := &d.hold, hidden.LayoutBounds(), d.bodyView
	c.Invalidate()
	if h.n++; box.W <= 0 { // 刚建，还没排过
		return
	}
	lo, hi, at, to := view.Y+h.top, view.Y+view.H-bottom, float32(0), d.scroll.Y
	rows := a.readRows()
	if len(rows) > 0 {
		var old, now rowY = func(r placeRow) (float32, float32) { return r.y0, r.y1 }, a.draftRow(n.Text)
		if !d.edit {
			old, now = now, old
		}
		if y, ok := a.eyeY(rows); ok && y >= lo && y < hi {
			at = y
		} else {
			y0, _ := old(rows[topRow(rows, old, lo, view.H/3)])
			at = max(lo, y0)
		}
		to = view.Y + top + matchPlace(rows, old, now, at) - box.Y - at
	}
	to = max(0, min(to, top+box.H+bottom-view.H))
	h.dy = d.scroll.Y - to
	hidden.Top(top + h.dy)
	shift := view.Y + top - to - box.Y
	moving := slices.ContainsFunc(a.draftEds(), func(e *draftEd) bool { // 还没画过，或者这一遍才知道真正多高：上面用的位置是旧的
		return e.drawn != e.box.W || abs32(e.box.H-float32(e.st.LineTop(e.st.Buffer.LineCount()))) > 0.5
	})
	h.done = h.n > 12 || !moving && abs32(shift) < 1
	if h.done && d.edit && d.autoCaret && len(rows) > 0 { // 那一段比窗口还长，末尾看不见：光标改放在第一行完整的字开头
		e := a.caretEd()
		if r, _ := e.st.Rect(e.st.Cursor()); e.box.Y+r.Y+r.H+shift > hi {
			off, _ := e.at(0, at-shift-e.box.Y+r.H*0.99)
			e.st.Select(off, off)
			if e.blk < 0 {
				d.editRange = e.rng()
			} else {
				d.blkRange = e.rng()
			}
		}
	}
}

// caretEd：光标所在的编辑框。
func (a *app) caretEd() *draftEd {
	d := a.detail
	for _, e := range d.eds {
		if d.blocks != nil && e.blk == d.blkActive-1 {
			return e
		}
	}
	return d.ed
}

// eyeY：眼睛大概在哪一行（窗口坐标）：进编辑看划着的词，双击空白接着写的看末尾；退出看光标。光标一直没动过的就是 false。
func (a *app) eyeY(rows []placeRow) (float32, bool) {
	d := a.detail
	switch {
	case d.edit && d.sel.ok:
		return d.sel.top, true
	case d.autoCaret:
		return 0, false
	case d.edit:
		return rows[len(rows)-1].y1 - 1, true
	}
	e := a.caretEd()
	if e == nil {
		return 0, false
	}
	r, ok := e.st.Rect(e.st.Cursor())
	return e.box.Y + r.Y, ok
}

// topRow：窗口最上面看得见的是哪一段：从露出开头的第一段算起；它离顶上不止 reach 远（上面是一大段的中间、一张大图），就算前面那一段。
func topRow(rows []placeRow, y rowY, lo, reach float32) int {
	i := sort.Search(len(rows), func(i int) bool { y0, _ := y(rows[i]); return y0 >= lo-1 })
	if i == len(rows) {
		return i - 1
	}
	if y0, _ := y(rows[i]); i > 0 && y0 > lo+reach {
		return i - 1
	}
	return i
}

// matchPlace：旧的一边里 at 这个高度，在新的一边是哪里。同一段里离上沿一样远，两边高矮不同就按比例；段与段之间也按比例。
func matchPlace(rows []placeRow, old, now rowY, at float32) float32 {
	i := sort.Search(len(rows), func(i int) bool { y0, _ := old(rows[i]); return y0 > at })
	r := rows[max(0, i-1)]
	a0, a1 := old(r)
	b0, b1 := now(r)
	if i > 0 && at >= a1 {
		a0, b0 = a1, b1
		if i < len(rows) {
			a1, _ = old(rows[i])
			b1, _ = now(rows[i])
		}
	}
	if x, y := a1-a0, b1-b0; at > a0 && at < a1 && abs32(x-y) > 1.5 {
		return b0 + (at-a0)*y/x
	}
	return b0 + at - a0
}

// readRows：阅读页里的各段，从上到下（照上一帧的排版）。
func (a *app) readRows() []placeRow {
	var out []placeRow
	for _, s := range a.detail.mdSegs {
		switch {
		case s.box.W <= 0:
		case s.src != "":
			out = append(out, a.plainRows(s)...)
		case len(s.at) > 0:
			out = append(out, placeRow{s.at[0], s.at[len(s.at)-1] + 1, s.box.Y, s.box.Y + s.box.H, s.table})
		}
	}
	slices.SortFunc(out, func(x, y placeRow) int { return cmp.Compare(x.from, y.from) })
	return out
}

// plainRows：代码卡、「原文」是一整块字，按原文的行分段。长文量一次要几十毫秒，换的这几帧里只量一次。
func (a *app) plainRows(s mdSeg) []placeRow {
	h, key := &a.detail.hold, plainKey{s.base, s.box.W, a.detailFS()}
	rows, ok := h.plain[key]
	if !ok {
		lay, at, u := ui.ShapeText(s.src, ui.Font{Family: fontMono, Size: key.fs, LineHeight: 1.625}, key.w), s.base, 0
		for _, line := range strings.Split(s.src, "\n") {
			r := []rune(line)
			w := utf16Len(r)
			p, q := lay.Caret(u), lay.Caret(u+w)
			rows = append(rows, placeRow{from: at, to: at + len(r), y0: p.Y, y1: q.Y + q.H})
			at, u = at+len(r)+1, u+w+1
		}
		if h.plain == nil {
			h.plain = map[plainKey][]placeRow{}
		}
		h.plain[key] = rows
	}
	out := slices.Clone(rows)
	for i := range out {
		out[i].y0, out[i].y1 = out[i].y0+s.box.Y, out[i].y1+s.box.Y
	}
	return out
}

// draftRow 返回的函数告诉阅读页里的一段在编辑框里的上沿和下沿。两边的字可能差一点：编辑框里换行只有 \n，图文卡保存时去掉空的文字块。
func (a *app) draftRow(src string) rowY {
	d := a.detail
	draft := ""
	if d.blocks != nil {
		draft = store.TextFromBlocks(d.blocks)
	} else {
		draft = d.ed.text
	}
	bytes, cut := make([]int, 0, len(src)+1), 0 // 第几个字在第几个字节，\r\n 算一个字节
	for i, r := range src {
		bytes = append(bytes, i-cut)
		if r == '\r' && strings.HasPrefix(src[i+1:], "\n") {
			cut++
		}
	}
	bytes = append(bytes, len(src)-cut)
	lo, hi, in := diffSpan(lf(src), draft)
	y := func(at int, end bool) float32 {
		b := bytes[max(0, min(at, len(bytes)-1))]
		if b >= hi {
			b += len(in) - (hi - lo)
		} else if b > lo {
			b = min(b, lo+len(in))
		}
		e := d.ed
		if d.blocks != nil {
			blk, local, _ := store.BlockAtRune(d.blocks, runeAt(draft, b))
			i := slices.IndexFunc(d.eds, func(e *draftEd) bool { return e.blk == blk })
			if i < 0 {
				return 0
			}
			e = d.eds[i]
			b = byteAt(e.text, local)
		}
		return e.box.Y + e.yAt(b, end)
	}
	return func(r placeRow) (float32, float32) { return y(r.from, false), y(r.to, true) }
}

// yAt：第 off 个字节那一行的上沿，end = 下沿。画成表的表格没有一行一行的位置，算整张表的（liveTables 上下各留了 3）。
func (e *draftEd) yAt(off int, end bool) float32 {
	if d := &e.doc; e.boxed {
		line := d.lineOf(off)
		for _, t := range d.tables {
			if line >= t.first && line <= t.last && !e.open[d.lines[line].own] {
				if end {
					return float32(e.st.LineTop(t.last+1)) - 3
				}
				return float32(e.st.LineTop(t.first)) + 3
			}
		}
	}
	r, _ := e.st.Rect(off)
	if end {
		return r.Y + r.H
	}
	return r.Y
}

// caretToEnd：光标放到正文末尾，图文卡是最后一段文字。
func (a *app) caretToEnd() {
	d := a.detail
	d.autoCaret = false
	if d.blocks == nil {
		e := utf8.RuneCountInString(d.text)
		d.editSel = [2]int{e, e}
		return
	}
	for i := len(d.blocks) - 1; i >= 0; i-- {
		if b := d.blocks[i]; b.Type != "image" {
			e := utf8.RuneCountInString(b.Text)
			d.blkActive, d.blkSet = i+1, [3]int{i + 1, e, e}
			return
		}
	}
}

// topCaret：没划词就进编辑，光标放在最上面看得见的那一段（原文第几个字）：开头看得见就在第一行末尾，不然在这一段末尾。
// 表格不算：光标进去会露出原文。看得见的都不合适时返回 -1。
func (a *app) topCaret(n store.Note) int {
	d := a.detail
	lo, hi := d.bodyView.Y+d.hold.top, d.bodyView.Y+d.bodyView.H-d.bodyInset[1]
	rows := a.readRows()
	if len(rows) == 0 {
		return -1
	}
	for _, r := range rows[topRow(rows, func(r placeRow) (float32, float32) { return r.y0, r.y1 }, lo, d.bodyView.H/3):] {
		if r.y0 < hi && r.y1 > lo && r.to > r.from && !r.table {
			at := r.to
			if r.y0 >= lo-1 {
				at = r.from
			}
			i := byteAt(n.Text, at)
			if j := strings.IndexByte(n.Text[i:], '\n'); j >= 0 {
				return at + utf8.RuneCountInString(strings.TrimSuffix(n.Text[i:i+j], "\r"))
			}
			return utf8.RuneCountInString(n.Text)
		}
	}
	return -1
}
