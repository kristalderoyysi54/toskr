package main

import (
	"fmt"
	"slices"
	"strings"
	"unicode"
	"unicode/utf8"

	"github.com/egoist/mygo/ui"

	"github.com/toskr/native/internal/store"
)

// 预检里的「N 张卡」：几张卡一起发时能拖动换顺序、这次不带某一张、选拼法。只动这次发送的副本，原卡不变。

type pfCardDrag struct{ id string }

type pfCards struct {
	rows cardRows
	out  []pfDropped // 这次不带的，能加回来
}

// cardRows：按先后排着的几张卡，能拖动换位（预检与批量条的清单共用一份画法，见 cardRowList）。
type cardRows struct {
	drag       sortDrag
	jump, seen bool
}

type pfDropped struct {
	raw    store.Note
	images []*pfImage
}

var joinOpts = [][2]string{{"", "编号"}, {"blank", "空一行"}, {"line", "分隔线"}}

// joinTexts：几张卡的文字拼成一段；单张保持原文。
func joinTexts(texts []string, style string) string {
	switch style {
	case "blank":
		return strings.Join(texts, "\n\n")
	case "line":
		return strings.Join(texts, "\n\n---\n\n")
	}
	return sendText(texts)
}

// tokenEstimate：粗算 token 数——中日韩每字 1 个，其余每 4 个字符 1 个；留两位有效数字，免得看着像准数。
func tokenEstimate(s string) int {
	wide, rest := 0, 0
	for _, r := range s {
		if unicode.In(r, unicode.Han, unicode.Hiragana, unicode.Katakana, unicode.Hangul) {
			wide++
		} else {
			rest++
		}
	}
	n, unit := wide+(rest+3)/4, 1
	for n/unit >= 100 {
		unit *= 10
	}
	return (n + unit/2) / unit * unit
}

// pfArrange 按 order（现在的下标）重排待发的卡，没列到的就是去掉。已保留、已还原化名、图片遮挡都跟着卡走。
func (a *app) pfArrange(order []int) {
	p := &a.pf
	at := map[int]int{}
	notes, raws := make([]store.Note, len(order)), make([]store.Note, len(order))
	for to, from := range order {
		at[from], notes[to], raws[to] = to, a.pending[from], p.preAlias[from]
	}
	kept := map[string]bool{}
	for _, it := range p.items {
		to, ok := at[it.note]
		if it.note < 0 {
			to, ok = it.note, true
		}
		if ok && p.kept[it.id] {
			kept[pfID(to, it.f)] = true
		}
	}
	skip := map[string]bool{}
	for key := range p.aliasSkip {
		var note, start int
		if _, err := fmt.Sscanf(key, "%d:%d", &note, &start); err == nil {
			if to, ok := at[note]; ok {
				skip[aliasKey(to, start)] = true
			}
		}
	}
	p.images = slices.DeleteFunc(p.images, func(im *pfImage) bool {
		to, ok := at[im.note]
		im.note = to
		return !ok
	})
	slices.SortStableFunc(p.images, func(x, y *pfImage) int { return x.note - y.note })
	a.pending, p.preAlias, p.kept, p.aliasSkip = notes, raws, kept, skip
	if a.fanout != nil { // 接着发的几个应用用同一组
		a.fanout.notes = slices.Clone(raws)
	}
	p.final = a.pfAssembled()
	a.pfScan()
}

func (a *app) pfMoveCard(from, to string) {
	ids := a.pfCardIDs()
	i, j := slices.Index(ids, from), slices.Index(ids, to)
	if i < 0 || j < 0 {
		return
	}
	order := make([]int, len(ids))
	for x := range order {
		order[x] = x
	}
	a.pfArrange(slices.Insert(slices.Delete(order, i, i+1), j, i))
}

// pfDropCard：这次不带这一张（不删卡，发完也不标成已发送）。
func (a *app) pfDropCard(i int) {
	p := &a.pf
	if len(a.pending) < 2 {
		return
	}
	d := pfDropped{raw: p.preAlias[i]}
	for _, im := range p.images {
		if im.note == i {
			d.images = append(d.images, im)
		}
	}
	p.cards.out = append(p.cards.out, d)
	delete(p.srcSig, d.raw.ID)
	var order []int
	for x := range a.pending {
		if x != i {
			order = append(order, x)
		}
	}
	a.pfArrange(order)
	a.pfScanMissing()
}

// pfAddBack：把去掉的都加回末尾；这次做过的替换也用到它们身上。
func (a *app) pfAddBack() {
	p, st := &a.pf, a.store.Settings()
	for _, d := range p.cards.out {
		for _, im := range d.images {
			im.note = len(a.pending)
			if slices.ContainsFunc(p.images, func(x *pfImage) bool { return x.file == im.file }) {
				continue
			}
			if im.status == "scanning" { // 去掉时还没查完，结果已经丢了
				im.status = "again"
			}
			p.images = append(p.images, im)
		}
		n := d.raw
		n.Text = a.pfRedo(len(a.pending), d.raw, st)
		a.pending, p.preAlias = append(slices.Clip(a.pending), n), append(slices.Clip(p.preAlias), d.raw)
		if cur, ok := a.store.Note(d.raw.ID); ok {
			p.srcSig[d.raw.ID] = sendSig(cur)
		}
	}
	p.cards.out = nil
	if a.fanout != nil {
		a.fanout.notes = slices.Clone(p.preAlias)
	}
	p.final = a.pfAssembled()
	a.pfScan()
	a.pfScanMissing()
}

// pfManyCards：几张卡一起发（去掉后只剩一张也留着清单，好加回来）。
func (a *app) pfManyCards() bool {
	return !a.pfRehearsal && len(a.pf.preAlias) == len(a.pending) && len(a.pending)+len(a.pf.cards.out) > 1
}

func (a *app) pfCardIDs() []string {
	ids := make([]string, len(a.pending))
	for i, n := range a.pending {
		ids[i] = n.ID
	}
	return ids
}

// pfCardList 画清单。改过正文后顺序已经不起作用，要先「恢复自动组装」。
func (a *app) pfCardList(c *ui.Context, k tokens) {
	p := &a.pf
	st := &p.cards
	n := len(a.pending)
	var act func()
	defer func() {
		if act != nil {
			act()
		}
	}()
	ui.Row(c).Gap(6).AlignItems(ui.Center).Children(func() {
		text(c, trn("%d 张卡", n), 11, 16, 600, k.fg).SingleLine()
		if p.edited {
			text(c, trAs("改过正文，不能再调整", "Text edited; order is fixed"), 10, 14, 400, k.muted).SingleLine().Grow(1).Basis(0)
			return
		}
		ui.Box(c).Grow(1)
		if m := len(st.out); m > 0 && linkButton(c, k, "pfc-back", trn("加回 %d 张", m)) {
			act = a.pfAddBack
		}
	})
	if p.edited {
		return
	}
	drop := func(store.Note) string { return trAs("这次不带", "Leave out this time") }
	if i := a.cardRowList(c, k, &st.rows, "pfc", 6, func() []store.Note { return a.pending }, false, drop, a.pfMoveCard); i >= 0 {
		act = func() { a.pfDropCard(i) }
	}
	if len(sendTexts(a.pending)) > 1 && a.joinStyleRow(c, k) {
		act = func() { p.final = a.pfAssembled(); a.pfScan() }
	}
}

// cardRowList 画几张卡的清单：把手、（序号、）标题、字数、去掉；拖动换位交给 move。list 返回此刻的顺序，tall 是不滚动时最多露几行。
// 返回点了「去掉」的是第几张，没有就是 -1；只剩一张时不给去掉。
func (a *app) cardRowList(c *ui.Context, k tokens, st *cardRows, key string, tall int, list func() []store.Note, ranked bool,
	drop func(store.Note) string, move func(from, to string)) (dropped int) {
	dropped = -1
	ui.Scroll(c).FillWidth().MaxHeight(float32(26 * tall)).Scrollbars(false).Key(key + "-scroll").Children(func() {
		col := ui.Column(c).FillWidth().Key(key + "-list")
		sortListBegin[pfCardDrag](&st.drag, col, &st.jump, &st.seen, move)
		notes := list()
		ids := noteIDs(notes)
		col.Children(func() {
			for i, x := range notes {
				slot := ui.Column(c).Key(key + "-slot-" + x.ID)
				sortTrack(&st.drag, slot, x.ID)
				slot.Children(func() {
					label, size := shownTitle(a.withBlur(x)), ""
					row := ui.Row(c).Label(trAs("拖动排序：", "Drag to reorder: ")+label).Height(26).Padding(0, 2).Gap(6).Radius(rr(6)).AlignItems(ui.Center).Key(key + "-" + x.ID)
					row.Drag(pfCardDrag{x.ID})
					sortShift(&st.drag, row, ids, x.ID, 0, st.jump)
					switch {
					case row.Dragging():
						st.drag.begin(x.ID)
						st.seen = true
						liftHead(c, row)
					case row.Hovered():
						row.Background(k.hoverBg)
					}
					row.Children(func() {
						if st.drag.active == x.ID {
							slotMark(c)
						}
						licon(c, "grip-vertical", 12, k.muted.Alpha(0.6))
						if ranked {
							rankDot(c, i+1, 15)
						}
						if s, ok := noteSendText(x); ok {
							size = trn("%d 字", utf8.RuneCountInString(s))
						} else {
							size = tr("图片")
						}
						text(c, label, 12, 17, 400, k.fg).SingleLine().Grow(1).Basis(0)
						text(c, size, 10, 14, 400, k.muted).FontFeatures("tnum").SingleLine()
						if len(notes) > 1 && ghostIconButton(c, k, "drop", "minus", drop(x), 20, 12, false, true).Clicked() {
							dropped = i
						}
					})
				})
			}
		})
		sortListEnd(&st.drag, st.seen)
	})
	return dropped
}

// joinStyleRow：几段文字怎么拼（编号 / 空一行 / 分隔线），记在设置里；返回这一帧有没有改。
func (a *app) joinStyleRow(c *ui.Context, k tokens) (changed bool) {
	ui.Row(c).Gap(8).AlignItems(ui.Center).Children(func() {
		text(c, trAs("拼法", "Join with"), 11, 16, 400, k.muted).SingleLine()
		opts := slices.Clone(joinOpts)
		for i := range opts {
			opts[i][1] = tr(opts[i][1])
		}
		if v, ok := miniSegmented(c, k, a.store.Settings().JoinStyle, opts); ok {
			a.patchSettings(func(x *store.Settings) { x.JoinStyle = v })
			changed = true
		}
	})
	return changed
}

// pfSizeLabel：字数后面带一个粗算的 token 数。
func pfSizeLabel(s string) string {
	return trn("%d 字符", utf8.RuneCountInString(s)) + " · " + fmt.Sprintf(trAs("约 %d tokens", "~%d tokens"), tokenEstimate(s))
}

func init() {
	for k, v := range map[string]string{
		"编号": "Numbers", "空一行": "Blank line", "分隔线": "Divider", "加回 %d 张": "Add back %d",
		"笔记：发送列表里全部文字卡，从上到下": "Notes: send every text card in the list, top to bottom",
	} {
		if _, ok := en[k]; !ok {
			en[k] = v
		}
	}
}
