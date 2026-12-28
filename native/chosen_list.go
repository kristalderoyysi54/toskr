package main

import (
	"fmt"
	"slices"
	"time"
	"unicode/utf8"

	"github.com/egoist/mygo/ui"

	"github.com/toskr/native/internal/store"
)

// 批量条的清单：点「已选 N」在批量条上方展开，看清是哪几张、排先后、去掉一张、选拼法。
// 排好的先后就是发送、复制、导出的先后，卡片上标着同样的序号；清除勾选就还原。

type chosenList struct {
	open   bool
	sorted bool // 拖动排过：合并也按清单的先后，不再按捕获先后
	rows   cardRows
}

const (
	chosenListMax  = 50 // 清单最多列几张（全选几千张时不逐张画）
	chosenListTall = 6  // 不滚动时最多露几行
	chosenListBar  = 3  // 横栏高度有限，少露几行
)

// chosenInList：勾选的全部卡，按列表里的上下顺序；收起的分组、已完成的、被搜索滤掉的也算。
func (a *app) chosenInList() []store.Note {
	var out []store.Note
	for _, n := range a.notes {
		if a.chosen.Has(n.ID) {
			out = append(out, n)
		}
	}
	if len(out) == a.chosen.Len() {
		return out
	}
	if a.page == pageClip { // 被搜索 / 视图滤掉的接在后面
		for _, n := range a.store.Section(store.SectionClipboard) {
			if _, shown := a.noteIdx[n.ID]; a.chosen.Has(n.ID) && !shown {
				out = append(out, n)
			}
		}
		return out
	}
	out = nil // 有没显示的：按不搜索、全展开时的顺序重排一遍
	q, f := a.query, a.noteFilter
	a.query, a.noteFilter = "", ""
	groups := a.groups()
	a.query, a.noteFilter = q, f
	var inbox []store.Note
	for _, g := range groups {
		for _, n := range slices.Concat(g.open, g.done) {
			switch {
			case !a.chosen.Has(n.ID):
			case g.sec.ID == store.SectionInbox && a.drawerMode(): // 收件箱在底部抽屉里，排最后
				inbox = append(inbox, n)
			default:
				out = append(out, n)
			}
		}
	}
	return append(out, inbox...)
}

// syncChosenOrder：记下点选的先后。已取消的去掉；新勾上的按列表顺序接在后面（一次勾上多条时）。
func (a *app) syncChosenOrder() {
	seen := make(map[string]bool, len(a.chosenOrder))
	out := a.chosenOrder[:0]
	for _, id := range a.chosenOrder {
		if a.chosen.Has(id) && !seen[id] {
			out = append(out, id)
			seen[id] = true
		}
	}
	if len(out) < a.chosen.Len() {
		for _, n := range a.chosenInList() {
			if !seen[n.ID] {
				out = append(out, n.ID)
			}
		}
	}
	a.chosenOrder = out
}

// chooseRun：一次勾上连着的几张（全选、⇧ 连选）。它们之间按列表顺序，先前单独点过其中一张也不提到最前。
func (a *app) chooseRun(ns []store.Note) {
	a.syncChosenOrder()
	run := make(map[string]bool, len(ns))
	for _, n := range ns {
		run[n.ID] = true
		a.chosen.Add(n.ID)
	}
	a.chosenOrder = slices.DeleteFunc(a.chosenOrder, func(id string) bool { return run[id] })
	a.chosenOrder = append(a.chosenOrder, noteIDs(ns)...)
}

// chosenRank：这一条在多选里排第几（从 1 起；没选 0）。
func (a *app) chosenRank(id string) int {
	return slices.Index(a.chosenOrder, id) + 1
}

// pickNo：卡片上要标的序号；没选、只选了一张时不标（0）。
func (a *app) pickNo(id string) int {
	if a.chosen.Len() < 2 {
		return 0
	}
	return a.chosenRank(id)
}

// moveChosen：清单里把 from 拖到 to 的位置。
func (a *app) moveChosen(from, to string) {
	i, j := slices.Index(a.chosenOrder, from), slices.Index(a.chosenOrder, to)
	if i < 0 || j < 0 {
		return
	}
	a.chosenOrder = slices.Insert(slices.Delete(a.chosenOrder, i, i+1), j, from)
	a.picked.sorted = true
}

// rankDot：序号圆点（主色底白字）。两位以上的数字自己变宽。
func rankDot(c *ui.Context, r int, size float32) ui.Element {
	d := ui.Row(c).Height(size).MinWidth(size).Padding(0, 3).Radius(size / 2).Background(stok(c).primary).
		Center().Shrink(0).Label(fmt.Sprintf(tr("第 %d 张"), r))
	d.Children(func() { text(c, capCount(r), size*0.6, size-2, 700, colWhite).FontFeatures("tnum") })
	return d
}

// rankOrIcon：行首的一格——多选时是序号，平时是来源图标。同一格里替换，文字不挪位置。
func (a *app) rankOrIcon(c *ui.Context, k tokens, n store.Note, size float32) {
	if r := a.pickNo(n.ID); r > 0 {
		rankDot(c, r, size+2).Margin(-1)
		return
	}
	a.listLeadAt(c, k, n, size)
}

// chosenListView 画清单（批量条上方的一块）。横栏放不下，浮在卡串上面，不占版面。
func (a *app) chosenListView(c *ui.Context, k tokens) {
	st, n := &a.picked, a.chosen.Len()
	tall := chosenListTall
	host := func(build func()) { build() }
	if a.hbar() {
		tall = chosenListBar
		host = func(build func()) {
			ui.Box(c).Height(0).FillWidth().ZIndex(2).Key("chosen-list-host").Children(func() {
				ui.Column(c).Absolute().Left(0).Bottom(0).Width(360).Children(build)
			})
		}
	}
	host(func() {
		box := ui.Column(c).Margin(0, 8, 6, 8).Padding(8).Gap(6).Radius(rr(12)).Key("chosen-list")
		if !floatEdge(box, k) {
			floatSurface(box, k)
		}
		box.Transition(ui.ElementTransition{Duration: 160 * time.Millisecond, Ease: easeStandard, Enter: &ui.Motion{Y: 6}, Exit: &ui.Motion{Y: 6}})
		list := func() []store.Note {
			ns := a.chosenNotes()
			return ns[:min(len(ns), chosenListMax)]
		}
		box.Children(func() {
			all := a.chosenNotes()
			chars := 0
			for _, s := range sendTexts(all) {
				chars += utf8.RuneCountInString(s)
			}
			ui.Row(c).Padding(0, 2).Gap(6).AlignItems(ui.Center).Children(func() {
				head := trn("%d 张", n)
				if chars > 0 {
					head += " · " + trn("%d 字", chars)
				}
				text(c, head, 11, 16, 600, k.fg).FontFeatures("tnum").SingleLine()
				ui.Box(c).Grow(1)
				text(c, tr("拖动排顺序"), 10, 14, 400, k.muted).SingleLine()
			})
			drop := func(x store.Note) string { return tr("去掉：") + shownTitle(a.withBlur(x)) }
			if i := a.cardRowList(c, k, &st.rows, "chl", tall, list, true, drop, a.moveChosen); i >= 0 {
				a.chosen.Remove(list()[i].ID)
			}
			if more := n - chosenListMax; more > 0 {
				text(c, trn("还有 %d 张没列出", more), 10, 14, 400, k.muted).Padding(0, 2)
			}
			if len(sendTexts(all)) > 1 {
				a.joinStyleRow(c, k)
			}
		})
	})
}
