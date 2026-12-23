package main

import (
	"slices"
	"strings"

	"github.com/egoist/mygo/ui"
)

// 设置窗按 Tauri 版 SettingsView 复刻（1040×720；规格取自浏览器实测导出）：
// 左侧栏 176（搜索 32 + 分类 33，间距 4）→ 右侧内容最宽 720 居中：标题 15/20 → 子页签 28 → 分组（标题 13/18 + 圆角 14 卡片，行内边距 10/14）。

type settingsTokens struct {
	bg, aside, asideBorder, input, inputBorder ui.Color
	primary, navSel, navSelBorder              ui.Color
	card, cardBorder, rowBorder                ui.Color
	toggleOff, toggleOffBorder, toggleInset    ui.Color
	knob, knobOn                               ui.Color // 开关滑块（关 / 开；shadcn：浅色均为 background，深色关为 foreground、开为 primary-foreground）
	btn, btnFg, btnBorder, btnShadow           ui.Color
	btnHover                                   ui.Color   // --button-primary-hover
	th                                         styleTheme // 当前主题（同 tokens.th）
}

var (
	lightSet = func() settingsTokens {
		p := oklch(0.56, 0.19, 259.8, 1)
		return settingsTokens{
			bg: gray(1, 1), aside: gray(0.97, 0.4), asideBorder: gray(0.922, 0.6), input: gray(1, 1), inputBorder: gray(0.922, 1),
			primary: p, navSel: p.Alpha(0.1), navSelBorder: p.Alpha(0.5),
			card: gray(1, 1), cardBorder: gray(0.922, 0.6), rowBorder: gray(0.922, 0.5),
			toggleOff: gray(0.86, 1), toggleOffBorder: gray(0, 0.14), toggleInset: gray(0, 0.18), knob: gray(1, 1), knobOn: gray(1, 1),
			btn: gray(1, 1), btnFg: gray(0.145, 1), btnBorder: gray(0, 0.1), btnShadow: gray(0, 0.12), btnHover: gray(0.955, 1),
		}
	}()
	darkSet = func() settingsTokens {
		p := oklch(0.685, 0.19, 259.8, 1)
		return settingsTokens{
			bg: gray(0.145, 1), aside: gray(0.269, 0.4), asideBorder: gray(1, 0.06), input: gray(0.145, 1), inputBorder: gray(1, 0.1),
			primary: p, navSel: p.Alpha(0.1), navSelBorder: p.Alpha(0.5),
			card: gray(0.205, 1), cardBorder: gray(1, 0.06), rowBorder: gray(1, 0.05),
			toggleOff: gray(1, 0.14), toggleOffBorder: gray(1, 0.12), toggleInset: gray(0, 0.45), knob: gray(0.985, 1), knobOn: gray(0.985, 1),
			btn: gray(0.92, 1), btnFg: gray(0.205, 1), btnBorder: gray(1, 0.08), btnShadow: gray(0, 0.3), btnHover: gray(0.87, 1),
		}
	}()
)

func stok(c *ui.Context) settingsTokens {
	motionGate(c)
	s := setSchemed(lightSet, false)
	if c.Theme().Dark {
		s = setSchemed(darkSet, true)
	}
	if c.Preferences().HighContrast && !isTheme(curScheme) {
		fg := tok(c).fg
		for _, line := range []*ui.Color{&s.asideBorder, &s.inputBorder, &s.cardBorder, &s.rowBorder, &s.btnBorder} {
			*line = mixColor(*line, fg, strongLine)
		}
	}
	return s
}

// setRow 是卡片里的一行：左侧标题（可带说明），右侧控件；below 画在标题下方的整宽内容（文本框、列表等）。
type setRow struct {
	title, hint string
	tip         string   // 说明的悬停全文（说明只留一行，细节放这里）
	alert       bool     // 说明写的是有问题要处理：琥珀色
	keys        []string // 这一行的快捷键，搜索时按组合键也能找到
	control     func()
	below       func()
	foldBelow   bool    // below 是点开才出现的：出现时向下展开、收起时折回（foldTransition）
	hidden      bool    // 条件行（如固定浅色方案下的「主题」）
	icon        string  // 有值时按 Tauri FeatureRow 画：左侧 32 图标格 + 加粗标题（功能开关、系统权限）
	badge       string  // 标题后的小标签（如「实验」）
	warn        bool    // 标题后的琥珀小点（如同步失败）
	dot         string  // 标题前的状态点：ok 绿 / bad 红（自动备份）
	reveal      *bool   // 从别处跳到这一行：为真时滚到看得见的地方，滚过就清掉
	lit         *setLit // 正跳到这一行：滚过去、亮一下（settings_search.go）
}

type setSection struct {
	title      string
	action     func() // 小标题右边的操作（如「恢复默认」）
	rows       []setRow
	intro      string // 小标题下面的一句说明
	footer     string // 卡片下方的汇总说明（同 Tauri Group footer）
	footerWarn bool   // 汇总为待处理状态：琥珀色
	body       func() // 有值时不画行卡片，改画自定义内容（如粘贴规则的主从布局）
	key        string // 同页多张无标题卡片时区分身份
	advanced   bool   // 低频项：收进子页签底部唯一的「高级」折叠（渐进披露，只两层）；搜索照常命中
}

type setPage struct {
	label, icon string
	subs        []string       // 子页签（为空则不显示）
	sections    [][]setSection // 每个子页签一组分组
	warn        string         // 左栏名字后面的琥珀小点；内容是悬停说明
}

// navDot：这一页里有事要处理时，左栏名字后面的琥珀小点。
func navDot(c *ui.Context, k tokens, p setPage) {
	if p.warn != "" {
		tipOf(c, ui.Box(c).Size(6, 6).Radius(3).Shrink(0).Background(k.amberText).Key("nav-dot"), p.warn)
	}
}

// dotTitle：标题前带状态点的行标题。
func dotTitle(c *ui.Context, k tokens, r setRow, fg ui.Color) {
	ui.Row(c).Gap(7).AlignItems(ui.Center).Children(func() {
		col := k.ok
		if r.dot == "bad" {
			col = k.danger
		}
		ui.Box(c).Size(7, 7).Radius(3.5).Shrink(0).Background(col)
		tightText(c, r.title, 13, 18, 400, fg)
	})
}

func (r setRow) show(c *ui.Context, row ui.Element) {
	if l := r.lit; l != nil && !l.done {
		if l.at.IsZero() {
			l.at = c.Now()
		}
		d := c.Now().Sub(l.at)
		if d < rowJumpScroll { // 换页动画走完前一直对准
			row.ScrollIntoView()
		}
		row.Background(stok(c).primary.Alpha(0.12))
		l.done = d >= setLitFor
		c.AnimationFrame()
	}
	if r.reveal != nil && *r.reveal {
		row.ScrollIntoView()
		*r.reveal = false
	}
}

func (r setRow) matches(q string) bool {
	q = strings.ToLower(q)
	return strings.Contains(strings.ToLower(r.title), q) || (strings.Contains(strings.ToLower(r.hint), q) || strings.Contains(strings.ToLower(r.tip), q))
}

// setTitleBarH 是设置窗自绘顶栏的高度（系统标题栏已隐藏，红绿灯在 12,13）。
const setTitleBarH = 40

// settingsPagesSeen：测试用的观察点，每帧拿到本帧构建的全部设置页（copy_rules_test 按它检查设置行文案）。
var settingsPagesSeen func([]setPage)

func (a *app) settingsShell(c *ui.Context, pages []setPage) {
	if settingsPagesSeen != nil {
		settingsPagesSeen(pages)
	}
	k, s := tok(c), stok(c)
	if c.Vibrancy() {
		c.Root().Background(ui.Transparent) // 侧栏透出系统侧栏材质；内容区仍是不透明底，与 Tauri 一致
	} else {
		c.Root().Background(s.bg)
	}
	if a.setJump != "" { // 按页名跳转（页序号随「秘文」开关变化）
		for i, p := range pages { // 一级分类名，或子页签名（如「诊断」「秘文」）
			if p.label == a.setJump {
				a.setPage, a.setSub, a.setQuery = i, 0, ""
				break
			}
			if j := slices.Index(p.subs, a.setJump); j >= 0 {
				a.setPage, a.setSub, a.setQuery = i, j, ""
				break
			}
		}
		a.setJump = ""
	}
	if a.setQuery == "" && a.setPage < len(pages) && pages[a.setPage].label == "权限" {
		a.pollPermissions()
	}
	if s.th.SettingsShell(a, c, k, s, pages) {
		return
	}
	a.setPage = min(a.setPage, len(pages)-1)
	ui.Row(c).Fill().AlignItems(ui.Stretch).Children(func() {
		ui.Column(c).Width(176).Padding(0, 8, 8, 8).Background(s.aside).BorderWidth(0, 1, 0, 0).BorderColor(s.asideBorder).Children(func() {
			ui.Box(c).Height(setTitleBarH).DragWindow().Key("set-drag-aside") // 红绿灯所在的顶栏
			ui.Row(c).Height(32).Padding(0, 8).Gap(6).Radius(rr(10)).Background(s.input).Border(1, s.inputBorder).AlignItems(ui.Center).Children(func() {
				licon(c, "search", 14, k.muted)
				ui.TextInputBase(c, &a.setQuery).Bind(&a.setSearch).Grow(1).Font(fontSans).FontSize(12).FixedLineHeight(17).
					TextColor(k.fg).PlaceholderColor(k.muted).Placeholder(tr("搜索设置"))
			})
			ui.Column(c).Margin(6, 2, 0, 0).Gap(4).Children(func() {
				for i, p := range pages {
					sel := a.setPage == i && a.setQuery == ""
					b := ui.Row(c).Height(33).Padding(8, 10).Gap(8).Radius(rr(10)).AlignItems(ui.Center).Key("nav-" + p.label)
					b.AnimatePose(ui.Pose{Scale: pressScale(b.Pressed(), 0.97)}, tweenControl)
					w, col := 400, k.muted
					if sel {
						w, col = 500, k.fg
						b.Background(s.navSel)
					} else if b.Hovered() {
						b.Background(k.track)
					}
					b.Children(func() {
						licon(c, p.icon, 16, col)
						text(c, tr(p.label), 12, 17, w, col)
						navDot(c, k, p)
					})
					if b.Clicked() {
						a.setPage, a.setSub, a.setQuery = i, 0, ""
					}
				}
			})
		})
		ui.Column(c).Grow(1).Background(s.bg).Children(func() {
			ui.Box(c).Height(setTitleBarH).DragWindow().Key("set-drag-main") // 与内容同底的顶栏，可拖窗、双击缩放
			ui.Scroll(c).Grow(1).Children(func() {
				// 右侧留 5px 与 Tauri 的经典滚动条占位一致，720 内容列在剩余宽度内居中
				ui.Column(c).Padding(8, 25, 20, 20).AlignItems(ui.Center).Children(func() { // 顶部 8 + 顶栏 40 = 原系统标题栏 28 + 20
					view := a.setPage*16 + a.setSub
					if a.setQuery != "" {
						view = -1
					}
					a.swapView(ui.Column(c).FillWidth().MaxWidth(720), "set-page", view).Children(func() {
						if a.setQuery != "" {
							a.searchResults(c, k, s, pages)
							return
						}
						p := pages[a.setPage]
						text(c, tr(p.label), 15, 20, 600, k.fg)
						if len(p.subs) > 0 {
							a.setSub = min(a.setSub, len(p.subs)-1)
							ui.Row(c).Wrap().MinHeight(28).Margin(12, 0, 0, 0).Gap(6).Children(func() {
								for i, sub := range p.subs {
									sel := a.setSub == i
									b := ui.Row(c).Height(28).Padding(0, 10).Radius(rr(10)).AlignItems(ui.Center).Shrink(0).Key("sub-" + sub)
									bg, bd := ui.Transparent, ui.Transparent
									if sel {
										bg, bd = s.navSel, s.navSelBorder
									} else if b.Hovered() {
										bg = k.track
									}
									ctl := tw(100, easeStandard) // Button：color / bg / border / shadow / transform 100ms ease-standard
									fadeColor(b, "bg", bg, ctl).Border(1, b.AnimateColor("bd", bd, ctl))
									b.AnimatePose(ui.Pose{Y: pressY(b.Pressed())}, ctl)
									b.Children(func() { text(c, tr(sub), 12, 17, 500, k.fg).SingleLine() })
									if b.Clicked() {
										a.setSub = i
									}
								}
							})
						}
						secs := p.sections[min(a.setSub, len(p.sections)-1)]
						ui.Column(c).Margin(16, 0, 0, 0).Gap(24).Children(func() {
							a.drawSections(c, k, advKey(p, a.setSub), secs, advStyle{k.fg, k.muted, s.rowBorder}, func(_ int, sec setSection) {
								settingsSection(c, k, s, sec)
							})
						})
					})
				})
			})
		})
	})
}

// advStyle：「高级」折叠头的配色（现代 / Platinum 各给一套）。
type advStyle struct{ fg, muted, line ui.Color }

// advOpen：「高级」折叠展开态，键见 advKey。
type advOpen = map[string]bool

// advKey：折叠展开态按「页名/子页签名」记（只在内存里，应用重启后恢复收起）。
func advKey(p setPage, sub int) string {
	if sub < len(p.subs) {
		return p.label + "/" + p.subs[sub]
	}
	return p.label
}

// visibleSection：分组里有可见的行或自定义内容。
func visibleSection(sec setSection) bool {
	return sec.body != nil || slices.ContainsFunc(sec.rows, func(r setRow) bool { return !r.hidden })
}

// drawSections 画一个子页签的分组：常改的直接画，advanced 的收进底部唯一的「高级」折叠——
// 收起时折叠头列出里面有哪些分组，点开后原样画出。分组全隐藏时不出折叠头。
func (a *app) drawSections(c *ui.Context, k tokens, key string, secs []setSection, st advStyle, draw func(int, setSection)) {
	secs = a.litRows(key, secs)
	var adv []int
	var names []string
	for i, sec := range secs {
		switch {
		case !sec.advanced:
			draw(i, sec)
		case visibleSection(sec):
			adv = append(adv, i)
			if sec.title != "" {
				names = append(names, sec.title)
			}
		}
	}
	if len(adv) == 0 {
		return
	}
	open := a.setAdvOpen[key]
	if advancedHeader(c, key, open, strings.Join(names, " · "), st) {
		if a.setAdvOpen == nil {
			a.setAdvOpen = map[string]bool{}
		}
		open = !open
		a.setAdvOpen[key] = open
	}
	if open {
		for _, i := range adv {
			draw(i, secs[i])
		}
	}
}

// advancedHeader：细分隔线 + 箭头 +「高级」+ 收起时的内容摘要（悬停全文）。整行可点，返回是否点了。
func advancedHeader(c *ui.Context, key string, open bool, summary string, st advStyle) bool {
	b := ui.Row(c).Height(36).Padding(10, 2, 0, 2).Gap(6).AlignItems(ui.Center).BorderWidth(1, 0, 0, 0).BorderColor(st.line).
		Key("adv-" + key).Role(ui.RoleButton).Label(tr("高级"))
	icon, col := "chevron-right", st.muted
	if open {
		icon = "chevron-down"
	}
	if b.Hovered() {
		col = st.fg
	}
	b.Children(func() {
		licon(c, icon, 14, col)
		text(c, tr("高级"), 13, 18, 600, st.fg).SingleLine().Shrink(0)
		if !open && summary != "" {
			tipOf(c, text(c, summary, 12, 17, 400, st.muted).SingleLine().Grow(1).Basis(0), summary)
		}
	})
	return b.Clicked()
}

// setLabelMinW：设置行标题列最少留这么宽（英文标题长，窗口拉窄时先让控件换行，不把说明挤成一列单词）。
const setLabelMinW = 130

func settingsSection(c *ui.Context, k tokens, s settingsTokens, sec setSection) {
	if s.th.SettingsSection(c, k, s, sec) {
		return
	}
	rows := slices.DeleteFunc(slices.Clone(sec.rows), func(r setRow) bool { return r.hidden })
	if len(rows) == 0 && sec.body == nil {
		return
	}
	title := sec.title
	ui.Column(c).Gap(8).Key("sec-" + title + sec.intro + sec.key).Children(func() {
		if title != "" {
			ui.Column(c).Gap(2).Padding(0, 2).Children(func() {
				if sec.action == nil {
					text(c, title, 13, 18, 600, k.fg)
				} else {
					ui.Row(c).Height(18).AlignItems(ui.Center).Children(func() {
						text(c, title, 13, 18, 600, k.fg).SingleLine().Grow(1).Basis(0)
						sec.action()
					})
				}
				if sec.intro != "" {
					text(c, sec.intro, 12, 17, 400, k.muted).Wrap()
				}
			})
		}
		if sec.body != nil {
			sec.body()
			return
		}
		ui.Column(c).Radius(rr(14)).Background(s.card).Border(1, s.cardBorder).Children(func() {
			for i, r := range rows {
				row := ui.Column(c).Padding(10, 14).Radius(rr(10))
				r.show(c, row)
				if r.icon != "" {
					row.Padding(12, 14)
				}
				if i < len(rows)-1 {
					row.BorderWidth(0, 0, 1, 0).BorderColor(s.rowBorder)
				}
				row.Children(func() {
					gap := float32(16)
					if r.icon != "" {
						gap = 12
					}
					ui.Row(c).Wrap().GapX(gap).GapY(8).AlignItems(ui.Center).Children(func() { // 标题列不足 setLabelMinW 时控件换到下一行
						if r.icon != "" { // 同 Tauri FeatureRow：size-8 rounded-lg bg-muted，图标 16、前景 75%
							ui.Box(c).Size(32, 32).Radius(rr(8)).Background(k.track).Center().Children(func() {
								licon(c, r.icon, 16, k.fg.Alpha(0.75))
							})
						}
						ui.Column(c).Grow(1).Basis(setLabelMinW).Gap(2).Children(func() {
							if r.icon != "" {
								ui.Row(c).Gap(6).AlignItems(ui.Center).Children(func() {
									tightText(c, r.title, 13, 18, 600, k.fg)
									if r.badge != "" {
										ui.Box(c).Height(16).Padding(0, 4).Radius(3).Background(k.track).Center().Children(func() {
											text(c, r.badge, 10, 14, 500, k.muted).SingleLine()
										})
									}
								})
							} else if r.dot != "" {
								dotTitle(c, k, r, k.fg)
							} else if r.warn {
								ui.Row(c).Gap(6).AlignItems(ui.Center).Children(func() {
									tightText(c, r.title, 13, 18, 400, k.fg)
									ui.Box(c).Size(6, 6).Radius(3).Background(k.amberText)
								})
							} else {
								tightText(c, r.title, 13, 18, 400, k.fg)
							}
							if r.hint != "" {
								col := k.muted
								if r.alert {
									col = k.amberText
								}
								h := text(c, r.hint, 11, 16, 400, col).Wrap()
								if r.tip != "" {
									tipOf(c, h, r.tip)
								}
							}
						})
						if r.control != nil {
							r.control()
						}
					})
					if r.below != nil {
						below := ui.Column(c).Margin(8, 0, 0, 0).Gap(6)
						if r.foldBelow { // 过渡挂在这层：它是这次新出现的最外层，进场 / 退场只对它生效
							below.Transition(foldTransition)
						}
						if r.icon != "" { // 与标题左缘对齐（图标格 32 + 间距 12）
							below.Margin(6, 0, 0, 44)
						}
						below.Children(r.below)
					}
				})
			}
		})
		if sec.footer != "" {
			col := k.muted
			if sec.footerWarn {
				col = k.amberText
			}
			text(c, sec.footer, 11, 16, 400, col).Wrap().Padding(0, 2)
		}
	})
}

// grantedPill：已就绪状态（小面积绿色：对勾 + 文字，同 Tauri text-success「已授权」）。
func grantedPill(c *ui.Context, k tokens, label string) {
	ui.Row(c).Height(24).Padding(0, 8).Gap(4).Radius(12).Background(k.ok.Alpha(0.12)).AlignItems(ui.Center).Children(func() {
		licon(c, "check", 12, k.ok)
		text(c, label, 11, 16, 500, k.ok).SingleLine()
	})
}

// ---- 控件（与 Tauri 的 SegmentedControl / Switch / Button / Input 同规格） ----

func segmented(c *ui.Context, k tokens, sel *int, labels ...string) bool {
	if changed, ok := k.th.Segmented(c, sel, labels...); ok {
		return changed
	}
	changed := false
	ui.Row(c).Height(28).Padding(2).Radius(rr(10)).Background(k.track).InsetShadow(0, 1, 2, 0, k.insetShadow).Children(func() {
		for i, l := range labels {
			on := *sel == i
			b := ui.Box(c).Height(24).Padding(4, 8).Radius(rr(8)).Center().Key("seg-" + l)
			w, col := 400, k.muted
			if on {
				w, col = 500, k.fg
			} else if b.Hovered() {
				col = k.fg
			}
			b.Children(func() {
				if on { // 共享选中滑块：换选项时从旧选项伸过来，前缘先走、后缘跟进（与面板页签同款，thumbEdgesIn）
					l, r, dy := thumbEdgesIn(c, segThumbs, "seg-"+strings.Join(labels, "|"), i, b)
					thumb := ui.Box(c).Absolute().Top(dy).Left(l).Right(r).Bottom(dy).Radius(rr(8)).Background(k.pill).Shadow(0, 1, 2, 0, k.pillShadow).PassThrough()
					if !k.dark {
						thumb.InsetShadow(0, 1, 0, 0, k.pillHighlight)
					}
				}
				fg := b.AnimateColor("fg", col, tweenControl)
				overThumb(c, func() { text(c, tr(l), 11, 16, w, fg) })
			})
			if b.Clicked() && !on {
				*sel, changed = i, true
			}
		}
	})
	return changed
}

func toggle(c *ui.Context, s settingsTokens, on *bool) bool {
	if changed, ok := s.th.Checkbox(c, on); ok {
		return changed
	}
	changed := false
	ui.Box(c).Size(32, 24).Children(func() {
		sw := ui.Box(c).Size(32, 18).Radius(9).InsetShadow(0, 1, 2, 0, s.toggleInset)
		bg, bd, left := s.toggleOff, s.toggleOffBorder, float32(0)
		if *on {
			bg, bd, left = s.primary, ui.Transparent, 14
		}
		fadeColor(sw, "bg", bg, tweenTw).Border(1, sw.AnimateColor("bd", bd, tweenTw)) // 轨道 150ms
		sw.Children(func() {
			knob := s.knob
			if *on {
				knob = s.knobOn
			}
			// 滑块 translate-x 180ms ease-pop（带一点过冲）
			ui.Box(c).Absolute().Top(0).Left(0).Size(16, 16).Radius(8).Background(knob).
				Shadow(0, 1, 2, 0, gray(0, 0.3)).Shadow(0, 1, 1, 0, gray(0, 0.1)).AnimatePose(ui.Pose{X: left}, tweenKnob)
		})
		if sw.Clicked() {
			*on, changed = !*on, true
		}
	})
	return changed
}

func button(c *ui.Context, s settingsTokens, label string) bool {
	if clicked, ok := s.th.TextButton(c, label); ok {
		return clicked
	}
	b := ui.Row(c).Height(28).Padding(0, 10).Radius(rr(10)).Border(1, s.btnBorder).AlignItems(ui.Center).Shrink(0)
	bg, sh := s.btn, s.btnShadow
	if b.Hovered() {
		bg = s.btnHover
	}
	ctl := tw(100, easeStandard)
	if b.Pressed() { // active:shadow-none + translate-y 0.5px
		sh = ui.Transparent
	}
	fadeColor(b, "bg", bg, ctl).Shadow(0, 1, 2, 0, b.AnimateColor("sh", sh, ctl))
	b.AnimatePose(ui.Pose{Y: pressY(b.Pressed())}, ctl)
	b.Children(func() { text(c, tr(label), 12, 17, 500, s.btnFg).SingleLine() })
	return b.Clicked()
}

func textField(c *ui.Context, k tokens, s settingsTokens, v *string, w float32, placeholder string, password bool) bool {
	changed := false
	box := ui.Row(c).Width(w).Height(32).Padding(0, 8).Radius(rr(10)).Background(s.input).Border(1, s.inputBorder).AlignItems(ui.Center)
	s.th.Well(box)
	box.Children(func() {
		in := ui.TextInputBase(c, v).Grow(1).Font(fontSans).FontSize(12).FixedLineHeight(17).TextColor(k.fg).PlaceholderColor(k.muted).Placeholder(placeholder)
		if password {
			in.Password()
		}
		changed = in.Changed()
	})
	return changed
}

func textBox(c *ui.Context, k tokens, s settingsTokens, v *string, minLines, maxLines int) bool {
	changed := false
	box := ui.Column(c).Padding(6, 8).Radius(rr(10)).Background(s.input).Border(1, s.inputBorder)
	s.th.Well(box)
	box.Children(func() {
		changed = ui.TextAreaBase(c, v).FillWidth().Lines(minLines, maxLines).Font(fontMono).FontSize(12).FixedLineHeight(17).TextColor(k.fg).Changed()
	})
	return changed
}

// sliderValue 是滑块 + 右侧数值（Tauri「详情窗字号」同款：128 宽，标签 11/16 右对齐 36 宽）。
func sliderValue(c *ui.Context, k tokens, v *float64, lo, hi, step float64, label string) bool {
	changed := false
	ui.Row(c).Gap(8).AlignItems(ui.Center).Children(func() {
		if ch, ok := k.th.Slider(c, v, lo, hi, step); ok {
			changed = ch
		} else if ui.Slider(c, v, lo, hi).Width(128).Changed() {
			*v = float64(int(*v/step+0.5)) * step
			changed = true
		}
		text(c, label, 11, 16, 400, k.muted).FontFeatures("tnum").Width(36).TextAlign(ui.End)
	})
	return changed
}

// settingsSelect 是设置行右侧的下拉（Tauri SimpleSelect w-36：144×32、圆角 10、描边），点开原生菜单。
func settingsSelect(c *ui.Context, k tokens, s settingsTokens, label string, menu func(*ui.Menu)) {
	b := ui.Row(c).Width(144).Height(32).Padding(0, 8).Gap(4).Radius(rr(10)).Border(1, s.inputBorder).AlignItems(ui.Center)
	if !s.th.SelectTrigger(b) && b.Hovered() {
		b.Background(k.track)
	}
	b.Children(func() {
		text(c, tr(label), 12, 17, 400, k.fg).SingleLine().Grow(1).Basis(0)
		licon(c, "chevron-down", 14, k.muted)
	})
	b.Menu(menu)
}
