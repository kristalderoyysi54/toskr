package main

import (
	"slices"
	"sort"
	"strings"

	"github.com/egoist/mygo/ui"
	"github.com/egoist/mygo/ui/editor"
)

// 编辑时的查找和替换（编14）。查找栏沿用阅读时的那条（detail_find.go），下面多一行「替换为」。
// 在原文里找，不分大小写；当前这一处藏着的记号会露出来，和光标碰到一样。

// draftHit：第 ed 个编辑框里的一处，[lo, hi) 是字节。
type draftHit struct {
	e          *draftEd
	ed, lo, hi int
}

// draftFindable：正在编辑正文，能查找和替换。
func (a *app) draftFindable() bool {
	return len(a.draftEds()) > 0 && !a.detail.gallery && a.detail.review == nil
}

// openDraftFind：选中了一行里的几个字就找它；从光标后面最近的一处开始。
func (a *app) openDraftFind() {
	d := a.detail
	if _, _, sel := a.detailSelection(""); (!d.findOn || a.edFocused() >= 0) && strings.TrimSpace(sel) != "" && !strings.Contains(sel, "\n") {
		d.findQuery = strings.TrimSpace(sel)
	}
	a.openDetailFind()
	d.findEdit = true
	a.hitFromCaret()
}

// edFocused：键盘在第几个编辑框里；不在正文里是 -1。
func (a *app) edFocused() int {
	return slices.IndexFunc(a.draftEds(), func(e *draftEd) bool { return e.box.W > 0 && e.st.Focused() })
}

// hits：q 在这个编辑框里的每一处。
func (e *draftEd) hits(q string) [][2]int {
	if e.hitFor != q || e.hitVer != e.ver {
		e.hitFor, e.hitVer, e.hitAt = q, e.ver, nil
		at := 0
		for _, s := range splitPhrase(e.text, q) {
			if s.hit {
				e.hitAt = append(e.hitAt, [2]int{at, at + len(s.text)})
			}
			at += len(s.text)
		}
	}
	return e.hitAt
}

func (a *app) draftHits() (out []draftHit) {
	for i, e := range a.draftEds() {
		for _, h := range e.hits(a.detail.findQuery) {
			out = append(out, draftHit{e, i, h[0], h[1]})
		}
	}
	return out
}

// hitAfter：当前这一处换成第 ed 个编辑框里第 at 个字节以后最近的一处，后面没有就回到第一处，并滚过去。
func (a *app) hitAfter(ed, at int) {
	d := a.detail
	d.findCur, d.findJump = 0, true
	for i, h := range a.draftHits() {
		if h.ed > ed || h.ed == ed && h.lo >= at {
			d.findCur = i
			return
		}
	}
}

func (a *app) hitFromCaret() {
	eds := a.draftEds()
	if i := max(0, slices.IndexFunc(eds, func(e *draftEd) bool { return e.blk+1 == a.detail.blkActive })); i < len(eds) {
		s := eds[i].st.Selection()
		a.hitAfter(i, min(s.Anchor, s.Head))
	}
}

// markHits：每帧画编辑框之前，数一遍有几处，记下当前这一处。
func (a *app) markHits() {
	d := a.detail
	for _, e := range a.draftEds() {
		e.hitOn, e.hit = d.findEdit, [2]int{-1, -1}
	}
	if !d.findEdit {
		return
	}
	hits := a.draftHits()
	d.findTotal, d.findCur = len(hits), max(0, min(d.findCur, len(hits)-1))
	if len(hits) > 0 {
		h := hits[d.findCur]
		h.e.hit = [2]int{h.lo, h.hi}
	}
}

// underHits：看得见的每一处垫上琥珀底，当前这一处更实（深色下字是白的，底色收一点才看得清）。画成表的表格自己标。
func (e *draftEd) underHits(p *ui.Painter, o ui.Point, k tokens, chip func(lo, hi int, col ui.Color, pad, rad float32)) {
	if !e.hitOn || e.hitVer != e.st.Buffer.Version() {
		return
	}
	at, vis, d := e.hitAt, p.Visible(), &e.doc
	y := func(i int) float32 { r, _ := e.st.Rect(at[i][0]); return o.Y + r.Y + r.H }
	for i := sort.Search(len(at), func(i int) bool { return y(i) > vis.Y }); i < len(at) && y(i) < vis.Y+vis.H+60; i++ {
		if e.boxed {
			if l := d.lines[d.lineOf(at[i][0])]; l.kind == liveTable && !e.open[l.own] {
				continue
			}
		}
		col := k.amberBar.Alpha(0.35)
		if at[i] == e.hit {
			if col = k.amberBar.Alpha(0.85); k.dark {
				col = k.amberBar.Alpha(0.6)
			}
		}
		chip(at[i][0], at[i][1], col, 0, 2)
	}
}

// jumpToHit：当前这一处滚到视口上三分之一处（同阅读时）。
func (a *app) jumpToHit(e *draftEd) {
	d, view := a.detail, a.detail.bodyView
	if !d.findJump || e.hit[0] < 0 || e.box.H <= 0 || d.bodyLag > 1 { // 正文还在往下让：让完再滚，不然停得太早
		return
	}
	if r, ok := e.st.Rect(e.hit[0]); ok {
		d.findJump = false
		d.scroll.ScrollTo(0, max(0, e.box.Y+r.Y-view.Y+d.scroll.Y-view.H/3), springSnappy)
	}
}

// replaceHit：换掉当前这一处，停到下一处。
func (a *app) replaceHit() {
	a.syncDraft()
	d, hits := a.detail, a.draftHits()
	if d.findCur >= len(hits) {
		return
	}
	h := hits[d.findCur]
	h.e.st.Buffer.Edit(editor.Edit{Start: h.lo, End: h.hi, Text: d.replace})
	a.syncDraft()
	a.hitAfter(h.ed, h.lo+len(d.replace))
}

// replaceHits：全部换掉，合成一步撤销；键盘还在查找栏里，气泡上也能撤销。
func (a *app) replaceHits() {
	snap := a.draftSnapshot(a.detail.id)
	hits, edits := a.draftHits(), map[*draftEd][]editor.Edit{}
	if len(hits) == 0 {
		return
	}
	for _, h := range hits {
		edits[h.e] = append(edits[h.e], editor.Edit{Start: h.lo, End: h.hi, Text: a.detail.replace})
	}
	a.tieDraft(func() {
		for e, x := range edits {
			e.st.Buffer.Edit(x...)
		}
	})
	a.showHUDUndo("ok", trn("已替换 %d 处", len(hits)), func() { a.undoDraft(snap) })
}

// closeDraftFind：键盘回到正文，选中当前这一处；本来就在正文里打字的，光标不动。
func (a *app) closeDraftFind() {
	d, hits := a.detail, a.draftHits()
	if !d.edit || a.edFocused() >= 0 {
		return
	}
	d.editSel, d.blkSet = d.editRange, [3]int{d.blkActive, d.blkRange[0], d.blkRange[1]}
	if d.findCur < len(hits) {
		h := hits[d.findCur]
		d.editSel = [2]int{runeAt(h.e.text, h.lo), runeAt(h.e.text, h.hi)}
		d.blkSet = [3]int{h.e.blk + 1, d.editSel[0], d.editSel[1]}
	}
}

// replaceRow：查找栏下面那一行。
func (a *app) replaceRow(c *ui.Context, k tokens, top float32) {
	d := a.detail
	row := floatSurface(ui.Row(c).Absolute().Top(top).Right(14).Width(248).Height(30).Padding(0, 4, 0, 8).Gap(4).Radius(9).AlignItems(ui.Center), k).
		Key("detail-replace")
	d.sel.floor = max(d.sel.floor, row.Bounds().Y+row.Bounds().H) // 划词工具条让到这两行下面
	row.Children(func() {
		licon(c, "pencil", 13, k.muted)
		ui.TextInputBase(c, &d.replace).Grow(1).Basis(0).Font(fontSans).FontSize(12).FixedLineHeight(17).TextColor(k.fg).
			PlaceholderColor(k.muted).Placeholder(tr("替换为")).Label(tr("替换为")).OnTextKey(func(key ui.TextKey) bool {
			switch key.Key {
			case ui.KeyEscape:
				a.closeDetailFind()
			case ui.KeyEnter:
				a.replaceHit()
			default:
				return false
			}
			return true
		})
		btn := func(key, label string, do func()) {
			off := d.findTotal == 0
			b := ui.Row(c).Height(22).Padding(0, 7).Radius(rr(6)).Background(k.track).AlignItems(ui.Center).Shrink(0).Key(key).Role(ui.RoleButton).Label(label).Disabled(off).KeepFocus()
			b.AnimatePose(ui.Pose{Scale: pressScale(!off && b.Pressed(), 0.94)}, tweenControl)
			switch {
			case off:
				b.Opacity(0.45)
			case b.Hovered():
				b.Background(k.fg.Alpha(0.12))
			}
			b.Children(func() { text(c, label, 11, 16, 500, k.fg).SingleLine() })
			if b.Clicked() && !off {
				do()
				c.Invalidate()
			}
		}
		btn("replace-one", tr("替换"), a.replaceHit)
		btn("replace-all", tr("全部替换"), a.replaceHits)
	})
}
