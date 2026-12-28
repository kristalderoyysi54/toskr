package main

import (
	"fmt"
	"slices"
	"strings"
	"time"

	"github.com/toskr/native/internal/store"
)

// 详情窗离开一张卡（保存、关窗、换卡）时的收尾，编辑中的静默保存，以及用 ↑↓ 换卡。

// editDraft：编辑态的草稿，用来看有没有再动过。
type editDraft struct {
	on          bool
	text, title string
	blocks      []store.ContentBlock
	timer       *time.Timer
	kept        bool // 进编辑前的样子已经存成一版（keepOrigin）
}

var detailAutosave = 2 * time.Second // 停手多久静默保存（测试里调短）

// leaveDetail：关窗、换卡前。没写完的 AI 请求停掉（结果没有地方看了），改动存好并给「撤销」。
func (a *app) leaveDetail() {
	if rv := a.detail.review; a.aiBusy != "" && a.aiBusy == a.detail.id && (rv != nil && !rv.done || a.aiSel) {
		a.cancelAI()
	}
	a.finishDetailEdit()
	a.markRead()
	if a.detail.imgNote {
		a.saveImageNote()
	}
}

// finishDetailEdit：结束编辑。改过就写回并出「已保存「…」」气泡，撤销恢复到进编辑前；正文删空了算放弃，退回进编辑前。
func (a *app) finishDetailEdit() {
	d := a.detail
	if !d.edit || d.id == "" {
		return
	}
	if d.seen.timer != nil {
		d.seen.timer.Stop()
	}
	cur, ok := a.store.Note(d.id)
	before := cur
	if d.origin != nil {
		before = *d.origin
	}
	if ok && a.detailDraftEmpty(cur) {
		a.restoreEdited(before)
	} else {
		a.saveDetail()
	}
	a.holdPlace()
	d.edit, d.origin, d.seen = false, nil, editDraft{}
	after, ok := a.store.Note(d.id)
	if !ok || sameEdited(after, before) {
		return
	}
	if !blankNote(before) {
		a.keepVersion(d.id, before, store.WhyEdit)
	}
	a.showHUDUndo("ok", fmt.Sprintf(trAs("已保存「%s」", "Saved “%s”"), preview(shownTitle(a.withBlur(after)), 16)), func() { a.restoreEdited(before) })
}

func sameEdited(x, y store.Note) bool {
	return x.Text == y.Text && x.Title == y.Title && slices.Equal(x.Blocks, y.Blocks)
}

func (a *app) restoreEdited(n store.Note) {
	if cur, ok := a.store.Note(n.ID); !ok || sameEdited(cur, n) {
		return
	}
	if len(n.Blocks) > 0 {
		_, _ = a.store.SetBlocks(n.ID, n.Blocks)
	} else {
		_ = a.store.Update(n.ID, n.Text)
	}
	_ = a.store.SetTitle(n.ID, n.Title)
}

// autosaveDetail：每帧看一眼草稿，停手 2 秒写回一次，不出气泡。
func (a *app) autosaveDetail() {
	d := a.detail
	if !d.edit {
		return
	}
	s := &d.seen
	if !s.on { // 刚进编辑
		s.on, s.text, s.title, s.blocks = true, d.text, d.title, slices.Clone(d.blocks)
		return
	}
	if s.text == d.text && s.title == d.title && slices.Equal(s.blocks, d.blocks) {
		return
	}
	s.text, s.title, s.blocks = d.text, d.title, slices.Clone(d.blocks)
	if s.timer != nil {
		s.timer.Stop()
	}
	p := a.curPane
	s.timer = time.AfterFunc(detailAutosave, func() {
		a.onMain(func() {
			if p != nil && p.st != d || p == nil && a.detail != d || !d.edit || d.id == "" || strings.TrimSpace(d.text) == "" && d.blocks == nil {
				return
			}
			if p != nil {
				a.usePane(p)
				defer a.parkKeyPane()
			}
			a.saveDetail()
			a.keepOrigin()
		})
	})
}

const (
	detailKeyStep = float32(80)
	detailKeyRest = 350 * time.Millisecond // 到底后要停这么久再按才换卡：一路按着滚到底不会顺手翻过去
)

// detailStep：阅读时的 ↑↓。正文还能滚就先滚；到头了、停过一下再按，换成列表里的上一张 / 下一张。
func (a *app) detailStep(now time.Time, n store.Note, dir int) {
	d := a.detail
	s := &d.scroll
	rested := now.Sub(d.keyAt) >= detailKeyRest
	at := s.Y
	if !rested {
		at = d.keyTo // 上一下还在滑
	}
	long := s.MaxY > 1
	if room := map[bool]float32{true: s.MaxY - at, false: at}[dir > 0]; long && room > 1 {
		d.keyAt, d.keyTo = now, max(0, min(s.MaxY, at+float32(dir)*detailKeyStep))
		s.ScrollTo(0, d.keyTo, springSnappy)
		return
	}
	if long && !rested {
		d.keyAt = now
		return
	}
	i := slices.IndexFunc(a.notes, func(x store.Note) bool { return x.ID == n.ID })
	if i < 0 || i+dir < 0 || i+dir >= len(a.notes) || d.pinned || a.detailDocked() {
		return
	}
	next, p := a.notes[i+dir], a.curPane
	a.onMain(func() {
		if a.detail != d && (p == nil || p.st != d) || d.id != n.ID {
			return
		}
		if p != nil {
			a.usePane(p)
			defer a.parkKeyPane()
		}
		a.swapDetail(next)
		if j := slices.IndexFunc(a.notes, func(x store.Note) bool { return x.ID == next.ID }); j >= 0 {
			a.focusAt(j)
		}
		a.invalidateAll()
	})
}

// swapDetail：当前这扇窗原地换成另一张卡。窗口不重建：位置、大小、键盘在谁那里都不变。
func (a *app) swapDetail(n store.Note) {
	a.leaveDetail()
	a.discardBlankDraft()
	d := a.detail
	*d = detailState{id: n.ID, pickAnchor: -1, pickEnd: -1, editSel: [2]int{-1, -1}, title: n.Title, text: n.Text,
		imgSized: d.imgSized, chromeHidden: d.chromeHidden, chromeOver: d.chromeOver, keyAt: d.keyAt}
	a.findFromSearch(n)
	if n.Kind == "image" {
		a.detailImageAt(n, 0)
	}
	if a.detailWin != nil {
		a.detailWin.SetTitle(preview(n.Text, 24))
	}
}

// followDetail：面板里用 ↑↓ 移动时，开着的详情窗跟着换。固定的、停在融合里的、正在编辑 / 选词 / 查找 / 看图的不动。
func (a *app) followDetail() {
	if len(a.panes) == 0 {
		return
	}
	a.followGen++
	gen := a.followGen
	time.AfterFunc(60*time.Millisecond, func() { // 一路按着时只换最后停下的那张
		a.onMain(func() {
			cur, ok := a.current()
			if gen != a.followGen || !ok || !a.focusList || a.headOn() != "" {
				return
			}
			if a.curPane != nil {
				a.curPane.win = a.detailWin
			}
			for _, p := range a.panes {
				if p.st.id == cur.ID {
					return
				}
			}
			for _, p := range a.panes {
				d := p.st
				if d.pinned || a.fuseOwnSlot(p) != nil || d.id == "" || d.edit || d.pick || d.gallery || d.altEdit || d.imgNote || d.tagOn || d.virt != nil ||
					d.findOn && !d.findAuto || d.review != nil || d.compare != "" || d.past != nil || d.fanOpen || p.win != nil && !p.win.IsVisible() {
					continue
				}
				a.usePane(p)
				a.swapDetail(cur)
				a.parkKeyPane()
				a.invalidateAll()
				return
			}
		})
	})
}
