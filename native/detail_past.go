package main

import (
	"fmt"
	"slices"
	"strings"
	"time"
	"unicode"
	"unicode/utf8"

	"github.com/egoist/mygo/ui"

	"github.com/toskr/native/internal/codehl"
	"github.com/toskr/native/internal/diag"
	"github.com/toskr/native/internal/store"
)

// 以前的版本：改过的笔记，详情窗标题栏多一枚钟表钮。点开后正文原地换成旧的那一版，这一版相对上一版改过的段落垫底色；
// 右边按天列着各版。「返回当前」接着写，「恢复」把那一版放回来，气泡里能撤销。怎么存见 internal/store/history.go。

type pastView struct {
	at         string     // 正在看哪一版（store.Version.ID；空 = 现在的内容）
	diff       []pastDiff // 各版相对上一版，和 pastVs 一一对应；nil = 待算
	body, rail ui.ScrollState
	jump       bool // 待把第一处改动滚进来
	show       bool // 待把右边选中的那一行滚进来
}

// pastDiff：一版相对上一版改了什么。
type pastDiff struct {
	add, del     int    // 多、少了几行（空行不算）
	mark         []bool // 这一版里哪些字在改过的行上
	title, image bool
}

const pastDiffMax = 400 // 改动超过这么多行就不细分，当成整段换掉

// lineDiff：按行比，行尾空白不算。
func lineDiff(from, to string) (d pastDiff) {
	split := func(s string) []string {
		ls := strings.Split(s, "\n")
		for i, l := range ls {
			ls[i] = strings.TrimRightFunc(l, unicode.IsSpace)
		}
		return ls
	}
	a, b := split(from), split(to)
	head, tail, least := 0, 0, min(len(a), len(b))
	for head < least && a[head] == b[head] {
		head++
	}
	for tail < least-head && a[len(a)-1-tail] == b[len(b)-1-tail] {
		tail++
	}
	a, b = a[head:len(a)-tail], b[head:len(b)-tail]
	ops, ok := myersOps(a, b, pastDiffMax)
	if !ok {
		ops = nil
		for _, l := range a {
			ops = append(ops, diffSeg{diffDel, l})
		}
		for _, l := range b {
			ops = append(ops, diffSeg{diffIns, l})
		}
	}
	d.mark = make([]bool, utf8.RuneCountInString(to))
	raw, line, pos := strings.Split(to, "\n"), 0, 0
	next := func(on bool) {
		n := utf8.RuneCountInString(raw[line])
		for i := range n {
			d.mark[pos+i] = on
		}
		line, pos = line+1, pos+n+1
	}
	for range head {
		next(false)
	}
	for _, s := range ops {
		switch s.kind {
		case diffEq:
			next(false)
		case diffDel:
			if s.text != "" {
				d.del++
			}
		case diffIns:
			if next(s.text != ""); s.text != "" {
				d.add++
			}
		}
	}
	return d
}

func noteDiff(from, to store.Note) pastDiff {
	d := lineDiff(from.Text, to.Text)
	d.title, d.image = strings.TrimSpace(from.Title) != strings.TrimSpace(to.Title), !slices.Equal(from.MediaFiles(), to.MediaFiles())
	return d
}

// —— 存 ——

// keepVersion：正文改完之后调，before 是改之前的样子，why 见 store.Why*。没存下只记日志：改动本身已经生效，不打断。
func (a *app) keepVersion(id string, before store.Note, why string) {
	if err := a.store.KeepVersion(id, before, why, a.now()); err != nil {
		diag.Push("历史: 没存下（%s）%v", why, err)
	}
	a.pastStale()
}

// keepOrigin：这次编辑第一次写回时就把改之前的样子存下，不等结束编辑：中途退出应用也找得回来。
func (a *app) keepOrigin() {
	d := a.detail
	if !d.edit || d.seen.kept || d.origin == nil || blankNote(*d.origin) {
		return
	}
	if cur, ok := a.store.Note(d.id); ok && !sameEdited(cur, *d.origin) {
		d.seen.kept = true
		a.keepVersion(d.id, *d.origin, store.WhyEdit)
	}
}

// —— 看 ——

// pastVersions：这张卡的各版，[0] 是现在的内容；没有以前的就是空。内容没变时用上次读到的：解密、解压不能每帧做。
func (a *app) pastVersions(n store.Note) []store.Version {
	d := a.detail
	if d.virt != nil {
		return nil
	}
	if !d.pastOK || d.pastOf.ID != n.ID || !sameEdited(d.pastOf, n) || !slices.Equal(d.pastOf.MediaFiles(), n.MediaFiles()) {
		d.pastOf, d.pastVs, d.pastOK = n, a.store.History(n.ID, a.now()), true
		if d.past != nil {
			d.past.diff = nil
		}
	}
	return d.pastVs
}

func (a *app) pastStale() {
	a.detail.pastOK = false
	for _, p := range a.panes {
		p.st.pastOK = false
	}
}

// detailPastBtn：标题栏的「以前的版本」，改过的卡才有。
func (a *app) detailPastBtn(c *ui.Context, k tokens, n store.Note) {
	if a.detailHasPast(n) && ghostIconButton(c, k, "detail-past", "history", trAs("以前的版本", "Version history"), 22, 13, false, true).Clicked() {
		a.openPast(n)
		c.Invalidate()
	}
}

// detailHasPast：AI 改写核对中不给入口：恢复会把核对着的原文换掉。
func (a *app) detailHasPast(n store.Note) bool {
	return a.activeReview(n) == nil && len(a.pastVersions(n)) > 0
}

// openPast 停在上一版。正在编辑的先写回，草稿和光标留着，返回后接着写。
func (a *app) openPast(n store.Note) {
	d := a.detail
	if d.edit {
		a.saveDetail()
		a.keepOrigin()
		n, _ = a.store.Note(d.id)
	}
	if vs := a.pastVersions(n); len(vs) > 1 {
		d.past = &pastView{at: vs[1].ID, jump: true}
	}
}

func (a *app) closePast() {
	d := a.detail
	d.past = nil
	if d.edit && d.blocks != nil {
		d.blkSet = [3]int{d.blkActive, d.blkRange[0], d.blkRange[1]}
	} else if d.edit {
		d.editSel = d.editRange
	}
}

func (p *pastView) pick(v store.Version) {
	if v.ID != p.at {
		p.at, p.body.Y, p.jump, p.show = v.ID, 0, true, true
	}
}

// restorePast 把旧的一版放回来，换掉的也留成一版。
func (a *app) restorePast(v store.Version) {
	d := a.detail
	id, when := d.id, dayClock(v.At, a.now())
	a.finishDetailEdit()
	prev, err := a.store.RestoreVersion(id, v.ID, a.now())
	a.pastStale()
	if err != nil {
		a.showHUD("warn", trAs("没恢复成：", "Not restored: ")+errText(err))
		return
	}
	a.closePast()
	d.pick, d.pickAnchor, d.pickEnd = false, -1, -1
	fresh := func() {
		if n, ok := a.store.Note(id); ok && d.id == id && !d.edit {
			d.text, d.title = n.Text, n.Title
		}
		a.invalidateAll()
	}
	fresh()
	a.showHUDUndo("ok", fmt.Sprintf(trAs("已恢复到%s 的版本", "Restored · %s"), when), func() {
		_ = a.store.PutContent(id, prev)
		fresh()
	})
}

// clearPast 去掉一张卡以前的版本（写过不该留的内容时用）。
func (a *app) clearPast() {
	d := a.detail
	undo := a.store.ClearHistory(d.id)
	if cur, ok := a.store.Note(d.id); ok && d.edit { // 编辑到一半：结束时从现在这份算起，不把刚清掉的又存回去
		d.origin = &cur
	}
	a.closePast()
	a.pastStale()
	a.showHUDUndo("ok", trAs("已清除以前的版本", "Earlier versions cleared"), func() {
		undo()
		a.pastStale()
		a.invalidateAll()
	})
}

func pastWhy(v store.Version) string {
	switch v.Why {
	case store.WhyEdit:
		return trAs("编辑", "Edited")
	case store.WhyAI:
		return trAs("AI 改写", "AI rewrite")
	case store.WhyMerge:
		return trAs("合并", "Merged")
	case store.WhyRestore:
		return trAs("恢复", "Restored")
	case "":
		return trAs("最早", "Earliest")
	}
	return trAs("其他改动", "Other change")
}

// pastNote：右边每一版的第二行，「编辑 +2 −1」；正文没动时写动了什么。
func pastNote(v store.Version, d pastDiff, last bool) string {
	s := pastWhy(v)
	if last { // 最老的一份没有可比的
		return s
	}
	if d.add > 0 {
		s += " +" + itoa(d.add)
	}
	if d.del > 0 {
		s += " −" + itoa(d.del)
	}
	if d.add+d.del == 0 && d.title {
		s += " · " + trAs("标题", "Title")
	} else if d.add+d.del == 0 && d.image {
		s += " · " + tr("图片")
	}
	return s
}

func pastDay(t, now time.Time) string {
	switch daysUntil(t, now) {
	case 0:
		return trAs("今天", "Today")
	case -1:
		return trAs("昨天", "Yesterday")
	}
	return shortDay(t, now)
}

// pastPane 占整窗画以前的版本；正看着的那一版没了（清掉、过期）就收起，返回 false。
func (a *app) pastPane(c *ui.Context, k tokens, s settingsTokens, n store.Note) bool {
	d := a.detail
	p, vs := d.past, a.pastVersions(n)
	at := slices.IndexFunc(vs, func(v store.Version) bool { return v.ID == p.at })
	if at < 0 {
		a.closePast()
		return false
	}
	if p.diff == nil {
		p.diff = make([]pastDiff, len(vs))
		for i := range vs[1:] {
			p.diff[i] = noteDiff(vs[i+1].Note, vs[i].Note)
		}
	}
	a.noteRim(c, s.bg, ui.Transparent)
	if over, ok := k.th.DetailFrame(c); ok {
		defer over()
	}
	w, _ := c.Size()
	narrow := w < 360 // 停在融合里最窄 300
	side, rail := float32(20), float32(122)
	if narrow {
		side, rail = 14, 100
	}
	jump, show := p.jump, p.show // 只在换了一版后的第一帧滚
	p.jump, p.show = false, false
	ui.Column(c).Fill().Key("detail-past").Label(trAs("以前的版本", "Version history")).Children(func() {
		a.pastBar(c, k, vs[at], at, narrow)
		ui.Row(c).Grow(1).Basis(0).AlignItems(ui.Stretch).Children(func() {
			ui.Scroll(c).Grow(1).Basis(0).Scrollbars(false).Key("past-body").TrackScroll(&p.body).Children(func() {
				body := ui.Column(c).Padding(14, side, 24, side).Gap(5.85).Selectable().Key("past-" + vs[at].ID)
				body.Children(func() { a.pastBody(c, k, vs[at].Note, p.diff[at], &jump, w-rail-2*side) })
			})
			a.pastRail(c, k, p, vs, at, show, rail)
		})
	})
	switch { // 画完再看按键：收起后下一帧才轮到平时那些键，同一下 Esc 不会又去关窗
	case c.Shortcut(0, ui.KeyEscape):
		a.closePast()
	case c.Shortcut(0, ui.KeyUp) && at > 0:
		p.pick(vs[at-1])
	case c.Shortcut(0, ui.KeyDown) && at < len(vs)-1:
		p.pick(vs[at+1])
	case c.Shortcut(ui.Cmd, ui.KeyEnter) && at > 0:
		a.restorePast(vs[at])
	case c.Shortcut(ui.Cmd, ui.KeyW):
		a.closeDetailWin()
		return true
	default:
		return true
	}
	c.Invalidate()
	return true
}

// pastBar：顶上一条。看旧的那几版时垫一层琥珀底，和正在写的内容分得开。
func (a *app) pastBar(c *ui.Context, k tokens, v store.Version, at int, narrow bool) {
	left, docked := float32(84), a.detailOnStage() // 系统红绿灯
	if docked || k.th.SquareWindows() {
		left = 12
	}
	gap := map[bool]float32{false: 8, true: 4}[narrow]
	bar := ui.Row(c).Height(40).Padding(0, gap+4, 0, left).Gap(gap).AlignItems(ui.Center).Shrink(0).DragWindow().
		BorderWidth(0, 0, 1, 0).BorderColor(k.fg.Alpha(0.08)).Key("past-bar")
	if at > 0 {
		bar.Background(k.amberBar.Alpha(0.13))
	}
	bar.Children(func() {
		if docked {
			a.detailGrip(c, k, a.curPane)
			defer a.detailDockBtns(c, k, a.curPane)
		}
		title := trAs("现在的内容", "Current")
		if at > 0 {
			if title = dayClock(v.At, a.now()); !narrow {
				title = fmt.Sprintf(trAs("%s 的版本", "%s version"), title)
			}
		}
		text(c, title, 12, 17, 600, k.fg).FontFeatures("tnum").SingleLine().Grow(1).Basis(0)
		if reviewLink(c, k, "past-back", trAs("返回当前", "Back")) {
			a.closePast()
			c.Invalidate()
		}
		ui.Box(c).Shrink(0).IgnoreInput(at == 0).Opacity(map[bool]float32{false: 1, true: 0.4}[at == 0]).Children(func() { // 现在的内容没有什么可恢复的
			if pfButton(c, k, "past-restore", trAs("恢复", "Restore"), "⌘⏎", true, false) {
				a.restorePast(v)
				c.Invalidate()
			}
		})
	})
}

// pastBody：标题、正文和图。jump 为真时把第一处改动滚进来，没有的话停在开头；width 是正文能用的宽。
func (a *app) pastBody(c *ui.Context, k tokens, n store.Note, d pastDiff, jump *bool, width float32) {
	fs := a.detailFS()
	md := mdPaint{a: a, k: k, fs: fs, lh: fs * 1.625, link: a.onGround(k, stok(c).primary), mark: d.mark, jump: jump}
	if t := strings.TrimSpace(n.Title); t != "" {
		el := text(c, t, 16, 22, 600, k.fg).Wrap()
		if d.title {
			md.tinted(el)
		}
	}
	switch {
	case isCode(n):
		md.code(c, n.Text, n.CodeLang)
	case store.HasMixedContent(n.Blocks):
		from := 0 // 各块在正文里从哪里开始
		for _, b := range n.ContentBlocks() {
			if b.Type == "image" {
				a.inlineImage(c, k, b.File, n.AltOf(b.File), min(width, detailImgW), nil)
				continue
			}
			base := len(d.mark)
			if x := strings.Index(n.Text[from:], b.Text); x >= 0 {
				base, from = utf8.RuneCountInString(n.Text[:from+x]), from+x+len(b.Text)
			}
			md.blocks(c, mdLines(b.Text, base), 0)
		}
		return
	default:
		md.blocks(c, mdLines(n.Text, 0), 0)
	}
	if files := n.MediaFiles(); len(files) > 0 { // 图不在文字中间的卡：同平时，排成一行小图
		ui.Row(c).Gap(6).Wrap().Margin(8, 0, 0, 0).Children(func() {
			for _, f := range files {
				ui.Box(c).Size(48, 48).Radius(rr(6)).Clip().Border(1, k.fg.Alpha(0.1)).Background(k.fg.Alpha(0.04)).Key("past-img-" + f).Children(func() {
					if img := a.thumb(f); img != nil {
						ui.Image(c, img).Size(48, 48).Fit(ui.Cover)
					}
				})
			}
		})
	}
}

func (a *app) pastRail(c *ui.Context, k tokens, p *pastView, vs []store.Version, at int, show bool, width float32) {
	now, day := a.now(), ""
	ui.Column(c).Width(width).Shrink(0).BorderWidth(0, 0, 0, 1).BorderColor(k.fg.Alpha(0.08)).Key("past-rail").
		Transition(ui.ElementTransition{Duration: 180 * time.Millisecond, Ease: easeStandard, Enter: &ui.Motion{X: 10}}).Children(func() {
		ui.Scroll(c).Grow(1).Basis(0).Scrollbars(false).TrackScroll(&p.rail).Children(func() {
			ui.Column(c).Padding(8, 8, 8, 8).Gap(2).Children(func() {
				for i, v := range vs {
					if s := pastDay(v.At, now); s != day {
						text(c, s, 11, 16, 400, k.muted).SingleLine().Padding(4, 7, 0, 7).Key("past-day-" + itoa(i))
						day = s
					}
					clock, note := clockText(v.At, "15:04"), pastNote(v, p.diff[i], i == len(vs)-1)
					row := ui.Column(c).Padding(5, 7).Radius(rr(7)).Key("past-v-" + v.ID).Role(ui.RoleButton).Label(clock + " " + note).Selected(i == at)
					switch {
					case i == at:
						row.Background(k.track)
						if show {
							row.ScrollIntoView()
						}
					case row.Hovered():
						row.Background(k.track.Alpha(0.6))
					}
					row.Children(func() {
						ui.Row(c).Gap(4).AlignItems(ui.Center).Children(func() {
							text(c, clock, 11.5, 15, 600, k.fg).FontFeatures("tnum").SingleLine().Grow(1).Basis(0)
							if i == 0 {
								text(c, trAs("现在", "Now"), 10, 14, 500, k.muted).SingleLine().Shrink(0)
							}
						})
						text(c, note, 10.5, 15, 400, k.muted).FontFeatures("tnum").SingleLine()
					})
					if row.Clicked() {
						p.pick(v)
						p.show = false
						c.Invalidate()
					}
				}
			})
		})
		ui.Column(c).Padding(7, 8, 10, 11).Gap(1).BorderWidth(1, 0, 0, 0).BorderColor(k.fg.Alpha(0.08)).Shrink(0).Children(func() {
			ui.Row(c).Wrap().Padding(0, 4).Children(func() { // 窄的时候在逗号后折，不拆开「30 天」
				text(c, fmt.Sprintf(trAs("最多 %d 份，", "Up to %d, "), store.HistoryMax), 10, 14, 400, k.muted).NoWrap()
				text(c, fmt.Sprintf(trAs("留 %d 天", "kept %d days"), int(store.HistoryKeep.Hours()/24)), 10, 14, 400, k.muted).NoWrap()
			})
			ui.Row(c).Children(func() {
				if reviewLink(c, k, "past-clear", trAs("清除旧版本", "Clear older")) {
					a.clearPast()
					c.Invalidate()
				}
			})
		})
	})
}

// —— 改过的段落垫底色（mdPaint.mark 平时为空，不影响别处） ——

func (p mdPaint) changed(ls ...mdLine) bool {
	if len(p.mark) == 0 {
		return false
	}
	return slices.ContainsFunc(ls, func(l mdLine) bool { return slices.ContainsFunc(l.at, p.marked) })
}

func (p mdPaint) marked(at int) bool { return at < len(p.mark) && p.mark[at] }

func (p mdPaint) tint(el ui.Element, ls ...mdLine) ui.Element {
	if p.changed(ls...) {
		p.tinted(el)
	}
	return el
}

func (p mdPaint) tinted(el ui.Element) {
	p.reveal(el.Padding(1, 5).Margin(0, -5).Radius(rr(4)).Background(pastTint(p.k)))
}

func pastTint(k tokens) ui.Color { return k.ok.Alpha(0.18) }

func (p mdPaint) reveal(el ui.Element) {
	if p.jump != nil && *p.jump {
		*p.jump = false
		el.ScrollIntoView(ui.ScrollIntoViewOptions{Block: ui.ScrollCenter})
	}
}

// code：代码卡整份着色，再按「改过 / 没改过」切成几段画；跨行的注释、字符串颜色不断。
func (p mdPaint) code(c *ui.Context, src, lang string) {
	lines := [][]ui.Span{nil}
	for _, t := range codehl.Highlight(src, lang) {
		for i, s := range strings.Split(t.Text, "\n") {
			if i > 0 {
				lines = append(lines, nil)
			}
			if s != "" {
				lines[len(lines)-1] = append(lines[len(lines)-1], ui.Span{Text: s, Color: p.k.codeColor(t.Kind)})
			}
		}
	}
	ui.Column(c).Children(func() {
		pos := make([]int, len(lines)) // 各行从第几个字开始
		for i, l := range lines[:len(lines)-1] {
			pos[i+1] = pos[i] + 1
			for _, s := range l {
				pos[i+1] += utf8.RuneCountInString(s.Text)
			}
		}
		for i := 0; i < len(lines); {
			on := p.marked(pos[i]) && len(lines[i]) > 0
			spans := slices.Clone(lines[i])
			j := i + 1
			for ; j < len(lines) && (p.marked(pos[j]) && len(lines[j]) > 0) == on; j++ {
				spans = append(append(spans, ui.Span{Text: "\n"}), lines[j]...)
			}
			if len(spans) == 0 { // 单独一个空行也占一行高
				spans = []ui.Span{{Text: " "}}
			}
			el := ui.RichText(c, spans...).Font(fontMono).FontSize(p.fs).FixedLineHeight(p.lh).Wrap().Key("code-" + itoa(i))
			if on {
				p.tinted(el)
			}
			i = j
		}
	})
}
