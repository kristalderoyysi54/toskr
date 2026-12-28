package main

import (
	"regexp"
	"strings"
	"time"

	"github.com/egoist/mygo/ui"
)

// 库自带控件（提示气泡、弹层、按钮）不认识主题：共用代码一律走这里的入口，由当前主题决定要不要自绘。

// buildCtx 是正在构建的那一帧的上下文（tok 每次取设计变量时记下），给拿不到 c 的助手函数挂提示用；只在主线程构建期间读写。
var buildCtx *ui.Context

// tipOf 给元素挂提示气泡，代替直接调 Element.Tooltip：主题不接管时用库的外观。
// 结尾写着快捷键的（「搜索（⌘F）」），键画成键帽；能改的键由调用处照当前设置拼进去。换行后面的是第二行小字（Markdown 的写法）。
func tipOf(c *ui.Context, e ui.Element, s string) ui.Element {
	if theme().Tooltip(c, e, s) {
		return e
	}
	first, more, _ := strings.Cut(s, "\n")
	words, keys, ok := tipKeys(first)
	if !ok {
		return e.Tooltip(s)
	}
	th := c.Theme()
	fill, ink := th.Inverse, th.InverseText // 和库的提示同色：窗口配色反过来
	if fill == ui.Transparent {
		fill = th.Text
	}
	if ink == ui.Transparent {
		ink = th.Background
	}
	ui.TooltipBase(c, e.Description(s), func(tip ui.Element) {
		tip.MaxWidth(320).Padding(4, 5, 4, 8).Radius(5).Background(fill).TextColor(ink).FontSize(th.FontSize-1).
			Shadow(0, 2, 8, 0, ui.RGBA(0, 0, 0, 0.2)) // token-exception: 和库画的提示（不带键的那些）同一档影子
		tip.AttachTo(e, ui.AnchorTop, ui.AnchorBottom).Margin(0, 0, 6, 0)
		tip.Children(func() {
			ui.Row(c).Gap(8).AlignItems(ui.Center).Children(func() {
				if words != "" {
					ui.Text(c, words).Shrink(1)
				}
				keycaps(c, tokens{fg: ink, muted: ink.Alpha(0.7)}, keys, capSmall)
			})
			if more != "" {
				ui.Text(c, more).Font(fontMono).FontSize(th.FontSize-2).TextColor(ink.Alpha(0.7)).Margin(0, 3, 0, 0)
			}
		})
	})
	return e
}

// tipKeyRe：提示的结尾是不是快捷键——括号里的「⌘F」「Esc」「⌘[ / ⌘]」，或者隔着空格、「·」的「⌘⏎」（这种必须带修饰键，
// 不然「说明 Esc」也会被当成键）。单个字母、数字不算键：窗口标题常以「（1）」结尾。
var tipKeyRe = func() *regexp.Regexp {
	const mod = `[⌃⌥⇧⌘]+(?:F\d{1,2}|Space|空格|Tab|Esc|[^\s⌃⌥⇧⌘（）()])`
	const key = `(?:` + mod + `|Esc|⏎|⌫|Tab|空格|Space|[↑↓←→]{1,2}|F\d{1,2})`
	return regexp.MustCompile(`^(.*?)(?: ?[（(](` + key + `(?: ?/ ?` + key + `)*)[）)]|(?:^| · | )(` + mod + `))$`)
}()

// tipKeys 把提示拆成文字和结尾的快捷键。
func tipKeys(s string) (words, keys string, ok bool) {
	m := tipKeyRe.FindStringSubmatch(s)
	if m == nil {
		return "", "", false
	}
	return m[1], m[2] + m[3], true
}

// rr：圆角档位。Tauri 的圆角都从 --radius 派生（sm 0.6 / md 0.8 / lg 1 / xl 1.4 / 2xl 1.8 …），默认 --radius 是 10px；
// 主题可以整体缩放（styleTheme.RadiusScale），所有用档位的元素一起变。
// 凡是档位值的圆角都经它换算；整圆 / 胶囊（rounded-full）与写死的像素值不经过它。
func rr(v float32) float32 { return v * theme().RadiusScale() }

// popoverOf 代替 ui.Popover：主题不接管时用库的面板外观。key 是这个弹层的配对身份（每个触发控件一个）。
// 连续性规范模式 f：弹层从触发控件自身长出来——控件在弹层关着时挂同一配对身份（popAnchor），弹层出现那一帧
// 从控件上一帧的位置、大小与底色长到自己的位置（tweenExpand 快起慢收）；里面的内容等面板展开过半再淡入，
// 不在半路的小框里重排给人看。关闭时向控件那一角缩回并淡出。
func popoverOf(c *ui.Context, anchor ui.Element, key string, open *bool, fn func()) ui.Element {
	if !*open {
		popAnchor(c, anchor, key)
		return ui.Element{}
	}
	popShown++
	at, ok := popOpenAt[key]
	if !ok {
		at = c.Now()
		popOpenAt[key] = at
	}
	body := func() {
		w := ui.Column(c)
		if v := staggerIn(c, at, 0, tweenExpand.Duration); v < 1 {
			w.Opacity(v)
		}
		w.Children(fn)
	}
	p, themed := theme().Popover(c, anchor, open, body)
	if !themed {
		p = ui.Popover(c, anchor, open, body)
	}
	p.TransformOrigin(0, 0).Transition(ui.ElementTransition{Animation: &tweenExpand, Match: layoutID{"pop-" + key}, Exit: &ui.Motion{Scale: 0.94}})
	if !*open {
		delete(popOpenAt, key)
	}
	return p
}

// popOpenAt：各弹层这次打开的时刻（内容淡入按它算）；关上即删。
var popOpenAt = map[string]time.Time{}

// popAnchor：弹层关着时给触发控件挂配对身份（见 popoverOf）。弹层开着的帧不挂——否则新弹层会与同帧的控件配对失败。
func popAnchor(c *ui.Context, anchor ui.Element, key string) {
	delete(popOpenAt, key)
	anchor.Transition(ui.ElementTransition{Size: true, Match: layoutID{"pop-" + key}})
}

// sheetBg：盖住整窗的浮层（新手导览、迁移向导、预检对话框等）的底色：默认取库主题的窗口底色。
func sheetBg(c *ui.Context) ui.Color {
	if bg, ok := theme().SheetBg(); ok {
		return bg
	}
	return c.Theme().Background
}

// btnOf 代替 ui.Button：主题不接管时用库的按钮。
func btnOf(c *ui.Context, label string) ui.Element {
	if b, ok := theme().Button(c, label); ok {
		return b
	}
	return ui.Button(c, label)
}

// scrolledOf：滚动区；主题可以在旁边挂自绘滚动条。build 里建 ui.Scroll 并 TrackScroll(s)。
func scrolledOf(c *ui.Context, k tokens, s *ui.ScrollState, build func()) {
	if !k.th.Scrolled(c, s, build) {
		build()
	}
}
