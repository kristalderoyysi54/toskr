package main

import (
	"strings"

	"github.com/egoist/mygo/ui"

	"github.com/toskr/native/internal/codehl"
)

// 阅读态的 ``` 代码块：左上写语言名，按语法着色；长行不折，横着滚；指针停上来右上角出「复制」，只拿走这段代码。
// 整段仍是一个文字元素、各字记着原文位置，划词照旧换算得回去；语言名那一行不参与划选。

// fenceLang：``` 后面写的语言名；「{1,3}」「title=」这类附加说明不要。
func fenceLang(s string) string {
	f := strings.Fields(strings.TrimLeft(strings.TrimSpace(s), "`"))
	if len(f) == 0 {
		return ""
	}
	name, _, _ := strings.Cut(f[0], "{")
	return runesPrefix(name, 20)
}

func (p mdPaint) codeBlock(c *ui.Context, fence, code mdLine) {
	k, src := p.k, code.String()
	name := fenceLang(fence.String())
	lang := codehl.Named(name)
	if name == "" { // 没写语言：认得出就写上、着色，认不出只写「代码」
		lang = codehl.Detect(src)
		name = tr(codehl.Label(lang))
	}
	in := &mdInline{r: code.r, at: code.at, style: make([]mdStyle, len(code.r))}
	if lang != "" && lang != "plaintext" {
		i := 0
		for _, t := range codehl.Highlight(src, lang) {
			for range []rune(t.Text) {
				in.style[i].tok = t.Kind
				i++
			}
		}
	}
	size := p.fs * 12 / 13
	lh := size * 1.5
	key := "code" + itoa(fence.at[0])
	box := ui.Column(c).Padding(0, 0, 2, 0).Radius(rr(8)).Background(k.track).Clip().Key(key)
	if p.changed(code) {
		for i, at := range code.at {
			in.style[i].mark = p.marked(at)
		}
		p.reveal(box)
	}
	box.Children(func() {
		ui.Row(c).Unselectable().Height(28).Padding(4, 5, 0, 10).AlignItems(ui.Center).Children(func() {
			text(c, name, 11, 16, 400, k.muted).SingleLine().Grow(1).Basis(0)
			if src == "" {
				return
			}
			done := justCopied(c, key)
			label, col := trAs("复制代码", "Copy code"), k.muted
			if done {
				label = tr("已复制")
			}
			b := ui.Row(c).Height(22).Padding(0, 7).Gap(4).Radius(rr(6)).AlignItems(ui.Center).Shrink(0).Key("copy").Role(ui.RoleButton).Label(label)
			if b.Hovered() {
				col = k.fg
				b.Background(k.track)
			}
			if !box.Hovered() && !done {
				b.Opacity(0)
			}
			b.AnimatePose(ui.Pose{Scale: pressScale(b.Pressed(), 0.94)}, tweenControl)
			b.Children(func() {
				licon(c, copyIcon(c, key, "copy"), 12, col)
				text(c, map[bool]string{true: tr("已复制"), false: tr("复制")}[done], 11, 16, 400, col).SingleLine()
			})
			if b.Clicked() {
				copyBy(c, key, func() {
					p.a.copyPrivate(src)
					p.a.saidCopied(tr("已复制"))
				})
			}
		})
		sc := ui.ScrollHorizontal(c).ScrollbarStyle(ui.ScrollbarStyle{TrackWidth: 10, ThumbWidth: 4, Thumb: k.fg.Alpha(0.2), Hover: k.fg.Alpha(0.4)}).Key("code")
		d := p.a.detail
		if d.codeX == nil {
			d.codeX = map[string]*ui.ScrollState{}
		}
		st := d.codeX[key]
		if st == nil {
			st = &ui.ScrollState{}
			d.codeX[key] = st
		}
		sc.TrackScroll(st)
		m, seen := mdActive, 0
		if m != nil {
			seen = m.n
		}
		var el ui.Element
		sc.Children(func() {
			ui.Column(c).Padding(0, 10, 10, 10).Shrink(0).Children(func() {
				el = p.draw(c, in, size, lh, 400, fontMono).NoWrap()
				sweepText(c, el, key)
			})
		})
		if m == nil || m.cur < seen || m.cur >= m.n {
			return
		}
		// ⌘F 跳到的那处在这一块里：不折行，按换行数算在第几行；横着也要滚进来
		row := m.before[strings.LastIndexByte(m.before, '\n')+1:]
		x, _ := c.MeasureText(0, ui.Span{Text: row, Size: size, Font: fontMono, Weight: 400})
		if r := el.Bounds(); r.H > 0 {
			m.curR.Y, m.curR.H = r.Y+float32(strings.Count(m.before, "\n"))*lh, lh
		}
		m.side = func() {
			if w := sc.Bounds().W; w > 0 && (x < st.X || x > st.X+w-60) {
				st.X = max(0, x-w/3)
			}
		}
	})
}
