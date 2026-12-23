package main

import (
	"maps"
	"regexp"
	"slices"
	"strings"
	"unicode"
	"unicode/utf8"

	"github.com/egoist/mygo/ui"

	"github.com/toskr/native/internal/core"
	"github.com/toskr/native/internal/macos"
	"github.com/toskr/native/internal/store"
)

// ---- C1「粘贴为…」：换个格式再发 / 复制，带预览；不改原条目 ----

type pasteXform struct {
	id, label string
	apply     func(n store.Note) string
}

var pasteXforms = []pasteXform{
	{"code", "代码块", func(n store.Note) string {
		return "```" + n.CodeLang + "\n" + strings.TrimRight(n.Text, "\n") + "\n```"
	}},
	{"quote", "引用 + 出处", quoteWithSource},
	{"plain", "纯文本（去 Markdown）", func(n store.Note) string { return store.MarkdownToPlain(n.Text) }},
	{"oneline", "合成一行", func(n store.Note) string { return oneLine(n.Text) }},
	{"dedent", "去掉缩进", func(n store.Note) string { return dedent(n.Text) }},
	{"pangu", "中英文之间加空格", func(n store.Note) string { return pangu(n.Text) }},
	{"mdlink", "Markdown 链接", func(n store.Note) string {
		u := cmpOr(n.URL, strings.TrimSpace(n.Text))
		return "[" + cmpOr(n.LinkTitle, linkHost(u)) + "](" + u + ")"
	}},
}

// pasteOptions：这一条能用的变换——结果与原文相同的不列（代码块、引用总会变，链接只给 Markdown 链接）。
func pasteOptions(n store.Note) []pasteXform {
	if n.Blur || n.Kind == "image" || len(n.MediaFiles()) > 0 || strings.TrimSpace(n.Text) == "" {
		return nil
	}
	var out []pasteXform
	for _, x := range pasteXforms {
		if (n.Kind == "link") != (x.id == "mdlink") {
			continue
		}
		if x.apply(n) != n.Text {
			out = append(out, x)
		}
	}
	return out
}

func quoteWithSource(n store.Note) string {
	lines := strings.Split(strings.TrimRight(n.Text, "\n"), "\n")
	for i, l := range lines {
		lines[i] = strings.TrimRight("> "+l, " ")
	}
	out := strings.Join(lines, "\n")
	if n.SourceURL != "" || n.SourceTitle != "" {
		out += "\n>\n> —— " + collectSource(n.SourceApp, n.SourceURL, n.SourceTitle)
	}
	return out
}

var wsRun = regexp.MustCompile(`\s+`)

// oneLine：所有换行与连续空白压成一个空格；两侧都是中日文、或挨着全角标点时不留空格。
func oneLine(s string) string {
	rs := []rune(wsRun.ReplaceAllString(strings.TrimSpace(s), " "))
	var b strings.Builder
	for i, r := range rs {
		if r == ' ' && i > 0 && i+1 < len(rs) {
			l, n := rs[i-1], rs[i+1]
			if isCJK(l) && isCJK(n) || isWidePunct(l) || isWidePunct(n) {
				continue
			}
		}
		b.WriteRune(r)
	}
	return b.String()
}

// dedent：去掉所有非空行共同的行首缩进。
func dedent(s string) string {
	lines := strings.Split(s, "\n")
	common := ""
	first := true
	for _, l := range lines {
		if strings.TrimSpace(l) == "" {
			continue
		}
		ind := l[:len(l)-len(strings.TrimLeft(l, " \t"))]
		if first {
			common, first = ind, false
			continue
		}
		for !strings.HasPrefix(ind, common) {
			common = common[:len(common)-1]
		}
	}
	if common == "" {
		return s
	}
	for i, l := range lines {
		lines[i] = strings.TrimPrefix(l, common)
	}
	return strings.Join(lines, "\n")
}

// pangu：汉字与英文字母 / 数字相邻处补一个空格。
func pangu(s string) string {
	var b strings.Builder
	var prev rune
	for i, r := range s {
		if i > 0 && (isHan(prev) && isAlnum(r) || isAlnum(prev) && isHan(r)) {
			b.WriteByte(' ')
		}
		b.WriteRune(r)
		prev = r
	}
	return b.String()
}

func isHan(r rune) bool { return unicode.Is(unicode.Han, r) }
func isCJK(r rune) bool {
	return unicode.In(r, unicode.Han, unicode.Hiragana, unicode.Katakana, unicode.Hangul)
}

// isWidePunct：中日文标点与全角符号（。，、「」（）！？ 等）。
func isWidePunct(r rune) bool { return r >= 0x3000 && r <= 0x303F || r >= 0xFF00 && r <= 0xFFEF }
func isAlnum(r rune) bool     { return r < utf8.RuneSelf && (unicode.IsLetter(r) || unicode.IsDigit(r)) }

// pasteAsState：「粘贴为…」弹层。
type pasteAsState struct {
	id  string // 打开的条目（空 = 关着）
	sel string // 选中的变换
}

// openPasteAs：从右键 / 速览 / ⌥⏎ 打开；默认选中这个来源上次用的变换。
func (a *app) openPasteAs(n store.Note) {
	opts := pasteOptions(n)
	if len(opts) == 0 {
		a.showHUD("info", tr("这条没有可换的格式"))
		return
	}
	sel := opts[0].id
	if last := a.store.Settings().ClipPasteAs[store.ClipSourceKey(n)]; slices.ContainsFunc(opts, func(x pasteXform) bool { return x.id == last }) {
		sel = last
	}
	a.pasteAs = pasteAsState{id: n.ID, sel: sel}
	if a.cp.id != "" {
		a.closeClipPeek("粘贴为", true)
	}
	if a.panel != nil {
		a.panel.Invalidate()
	}
}

// pasteAsDo：发送或复制变换后的副本，并记住这个来源用的变换。
func (a *app) pasteAsDo(n store.Note, x pasteXform, send bool) {
	a.pasteAs = pasteAsState{}
	out := x.apply(n)
	a.patchSettings(func(s *store.Settings) {
		m := maps.Clone(s.ClipPasteAs)
		if m == nil {
			m = map[string]string{}
		}
		m[store.ClipSourceKey(n)] = x.id
		s.ClipPasteAs = m
	})
	if !send {
		core.WriteOwn(a.sys, []macos.Item{{macos.TypeString: []byte(out)}}) // 派生出来的文字：不再收成一条
		a.showHUD("ok", tr("已复制")+" · "+tr(x.label))
		return
	}
	cp := n // 副本：ID 不变（发送次数记在原条目上），正文换成变换结果
	cp.Text, cp.HTML, cp.Blocks, cp.Kind = out, "", nil, "text"
	a.sendWithMode([]store.Note{cp}, "plain") // 用户亲手选的格式优先于方案的输出格式
}

// pasteAsPopover：面板中部的弹层——上半是变换列表（↑↓ 选），下半是实时预览；主操作「发送」，次操作「复制」。
func (a *app) pasteAsPopover(c *ui.Context, k tokens) {
	if a.pasteAs.id == "" {
		return
	}
	n, ok := a.store.Note(a.pasteAs.id)
	opts := pasteOptions(n)
	if !ok || len(opts) == 0 {
		a.pasteAs = pasteAsState{}
		return
	}
	i := max(slices.IndexFunc(opts, func(x pasteXform) bool { return x.id == a.pasteAs.sel }), 0)
	x := opts[i]
	out := x.apply(n)
	last := a.store.Settings().ClipPasteAs[store.ClipSourceKey(n)]
	p := stok(c).primary
	white := ui.RGB(255, 255, 255)
	page := a.pageBox(c)
	w, h := page.W, page.H
	close := func() { a.pasteAs = pasteAsState{} }
	ui.Overlay(c, func() {
		dim := ui.Box(c).Absolute().Left(0).Top(0).Right(0).Bottom(0).Key("pasteas-dim")
		dim.Children(func() {
			ui.Box(c).Absolute().Left(page.X).Top(page.Y).Size(w, h).Radius(a.pageRadius()).Background(k.fg.Alpha(0.06)).PassThrough()
		})
		if dim.Clicked() {
			close()
		}
		pw := min(float32(320), w-16)
		pop := floatSurface(ui.Column(c).Absolute().Left(page.X+(w-pw)/2).Top(page.Y+max(56, h*0.18)).Width(pw).Padding(12).Gap(8).Radius(rr(12)).Key("pasteas-pop"), k)
		switch {
		case pop.OverlayShortcut(0, ui.KeyEscape):
			close()
			return
		case pop.OverlayShortcut(0, ui.KeyDown):
			a.pasteAs.sel = opts[(i+1)%len(opts)].id
		case pop.OverlayShortcut(0, ui.KeyUp):
			a.pasteAs.sel = opts[(i+len(opts)-1)%len(opts)].id
		case pop.OverlayShortcut(0, ui.KeyEnter):
			a.pasteAsDo(n, x, true)
			return
		case pop.OverlayShortcut(ui.Cmd, ui.KeyC):
			a.pasteAsDo(n, x, false)
			return
		}
		pop.Children(func() {
			ui.Row(c).Height(20).Gap(5).AlignItems(ui.Center).Children(func() {
				licon(c, "wand-sparkles", 13, k.fg)
				text(c, tr("粘贴为…"), 11, 16, 600, k.fg)
				ui.Box(c).Grow(1)
				text(c, tr("原条目不变"), 10, 14, 400, k.muted)
			})
			ui.Column(c).Gap(1).Children(func() {
				for _, o := range opts {
					on := o.id == x.id
					r := ui.Row(c).Height(26).Padding(0, 8).Radius(rr(7)).Gap(6).AlignItems(ui.Center).Key("pasteas-" + o.id).Role(ui.RoleButton).Label(tr(o.label))
					fg, sub := k.fg, k.muted
					switch {
					case on:
						r.Background(p)
						fg, sub = white, white.Alpha(0.8)
					case r.Hovered():
						r.Background(k.hoverBg)
					}
					r.Children(func() {
						text(c, tr(o.label), 11.5, 16, map[bool]int{true: 600, false: 400}[on], fg).SingleLine().Grow(1)
						if o.id == last {
							text(c, tr("上次用"), 10, 14, 400, sub).SingleLine()
						}
					})
					if r.Clicked() {
						a.pasteAs.sel = o.id
					}
				}
			})
			text(c, tr("预览"), 10, 14, 500, k.muted).Margin(2, 0, -4, 0)
			ui.Scroll(c).MaxHeight(140).Scrollbars(false).Key("pasteas-pv-" + x.id).Children(func() {
				t := text(c, clipRunes(out, 2000), 11, 16, 400, k.fg).Wrap().Padding(8, 10).Radius(rr(8)).Background(k.track)
				if x.id == "code" || isCode(n) {
					t.Font(fontMono)
				}
			})
			target := cmpOr(a.target.Name, tr("目标"))
			send := ui.Row(c).Height(32).FillWidth().Radius(rr(9)).Gap(6).AlignItems(ui.Center).Justify(ui.Center).Background(p).
				Key("pasteas-send").Role(ui.RoleButton).Label(tr("发送"))
			send.AnimatePose(ui.Pose{Scale: pressScale(send.Pressed(), 0.97)}, tweenControl)
			send.Children(func() {
				licon(c, "send", 13, white)
				text(c, tr("发送到")+" "+target, 12, 16, 600, white).SingleLine()
				text(c, "⏎", 11, 14, 500, white.Alpha(0.75))
			})
			if send.Clicked() {
				a.pasteAsDo(n, x, true)
				return
			}
			ui.Row(c).Justify(ui.Center).Children(func() {
				if linkButton(c, k, "pasteas-copy", tr("只复制")+" ⌘C") {
					a.pasteAsDo(n, x, false)
				}
			})
		})
	})
}

func init() {
	for k, v := range map[string]string{
		"代码块":             "Code block",
		"引用 + 出处":         "Quote + source",
		"纯文本（去 Markdown）": "Plain text (no Markdown)",
		"合成一行":            "Join into one line",
		"去掉缩进":            "Remove indentation",
		"中英文之间加空格":        "Space between CJK and Latin",
		"Markdown 链接":     "Markdown link",
		"这条没有可换的格式":       "No other formats for this clip",
		"粘贴为…":            "Paste as…",
		"原条目不变":           "Original stays unchanged",
		"上次用":             "Last used",
		"预览":              "Preview",
		"发送到":             "Send to",
		"目标":              "target",
		"只复制":             "Copy only",
	} {
		if _, ok := en[k]; !ok {
			en[k] = v
		}
	}
}
