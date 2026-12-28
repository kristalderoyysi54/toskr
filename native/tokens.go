package main

import (
	_ "embed"
	"math"
	"sync"

	"github.com/egoist/mygo/ui"
)

// 设计变量逐项取自 Tauri 版 index.css 的计算值（浏览器实测导出，见 tasks/mygo-report）。
// 颜色保留 oklch 原值，运行时换算到 sRGB，便于与 CSS 逐字对照。

//go:embed resources/fonts/Geist-Variable.ttf
var geistTTF []byte

const fontSans = "Geist, PingFang SC, Hiragino Sans GB, Helvetica Neue"
const fontMono = "SF Mono, JetBrains Mono, Menlo, monospace"

var fontOnce sync.Once

func registerFonts() {
	fontOnce.Do(func() { _ = ui.RegisterFont(geistTTF, "Geist") })
}

// oklch 把 CSS oklch(L C H / A) 换算为 sRGB（CSS Color 4 公式，越界钳制）。
func oklch(l, c, h, a float64) ui.Color {
	hr := h * math.Pi / 180
	A, B := c*math.Cos(hr), c*math.Sin(hr)
	l_ := l + 0.3963377774*A + 0.2158037573*B
	m_ := l - 0.1055613458*A - 0.0638541728*B
	s_ := l - 0.0894841775*A - 1.2914855480*B
	L, M, S := l_*l_*l_, m_*m_*m_, s_*s_*s_
	r := 4.0767416621*L - 3.3077115913*M + 0.2309699292*S
	g := -1.2684380046*L + 2.6097574011*M - 0.3413193965*S
	b := -0.0041960863*L - 0.7034186147*M + 1.7076147010*S
	enc := func(x float64) uint8 {
		if x <= 0.0031308 {
			x *= 12.92
		} else {
			x = 1.055*math.Pow(x, 1/2.4) - 0.055
		}
		return uint8(math.Round(math.Max(0, math.Min(1, x)) * 255))
	}
	return ui.RGBA(enc(r), enc(g), enc(b), float32(a))
}

func gray(l, a float64) ui.Color { return oklch(l, 0, 0, a) }

func srgbf(r, g, b float64) ui.Color {
	return ui.RGB(uint8(math.Round(r*255)), uint8(math.Round(g*255)), uint8(math.Round(b*255)))
}

// tokens 是一种配色下的全部设计变量。
type tokens struct {
	dark                                   bool
	window                                 ui.Color // 面板底（叠在系统模糊材质上）
	fg, muted                              ui.Color
	track                                  ui.Color // 分段控件槽、输入框底
	pill                                   ui.Color // 分段控件选中块
	btnShadow, pillShadow                  ui.Color // 投影第一、二档（shade）
	pillHighlight                          ui.Color // 选中块顶部内高光（仅浅色）
	chip                                   ui.Color // 目标应用图标底
	ok                                     ui.Color // 「可发送」绿点
	card                                   ui.Color
	cardBottom                             ui.Color // 配色方案的卡片底部渐变终点（零值 = 纯色）
	cardHeadFrom, cardHeadTo               ui.Color // 卡片标题条（浅色为 135° 渐变，深色为纯色）
	cardHeadText                           ui.Color
	floatBtn                               ui.Color // 卡片悬浮操作钮
	floatBorder                            ui.Color
	floatShadowA, floatShadowB, floatInset ui.Color
	askShadow                              ui.Color // 对话框的环境影
	floatFill, floatLine, floatRim         ui.Color // 双线边（floatEdge）：灰填充、外暗线、整圈内亮线
	floatCastA, floatCastB                 ui.Color // 双线边的贴身影 / 环境影
	inputBorder                            ui.Color
	insetShadow                            ui.Color
	codeKeyword, codeString, codeNumber    ui.Color
	// 任务页语义色（--destructive 与 tailwind amber/teal/violet 色阶）
	danger, amberBar, amberText, tealBar ui.Color
	repeatIcon, violetText, violetIcon   ui.Color
	sparkRow, laterChip                  ui.Color
	bandLine                             ui.Color   // 剪贴页分段头细线
	pressed                              ui.Color   // 浮钮按下态（如已置顶）
	hoverBg                              ui.Color   // hover:bg-black/5（深色 white/5）
	selRim, selHalo                      ui.Color   // 选中柔光（--selection-rim / --selection-halo）
	th                                   styleTheme // 当前主题（没有主题生效时是 modernTheme）；共用代码经它问主题要不要接管 / 修饰
}

func init() {
	amber, teal, violet := oklch(0.769, 0.188, 70.08, 1), oklch(0.704, 0.14, 182.503, 1), oklch(0.606, 0.25, 292.717, 1)
	l, d := &lightTokens, &darkTokens
	l.danger, d.danger = oklch(0.577, 0.245, 27.325, 1), oklch(0.704, 0.191, 22.216, 1)
	l.amberBar, d.amberBar = amber, amber
	l.tealBar, d.tealBar = teal, teal
	l.violetIcon, d.violetIcon = violet, violet
	l.amberText, d.amberText = oklch(0.666, 0.179, 58.318, 1), oklch(0.828, 0.189, 84.429, 1)
	l.repeatIcon, d.repeatIcon = oklch(0.6, 0.118, 184.704, 1), oklch(0.777, 0.152, 181.912, 1)
	l.violetText, d.violetText = oklch(0.541, 0.281, 293.009, 1), oklch(0.702, 0.183, 293.541, 1)
	l.sparkRow, d.sparkRow = ui.RGB(245, 243, 255), ui.RGBA(167, 139, 250, 0.1)
	l.laterChip, d.laterChip = gray(0, 0.06), gray(1, 0.1)
	l.bandLine, d.bandLine = gray(0.922, 0.6), gray(1, 0.06)
	l.pressed, d.pressed = gray(0, 0.05), gray(1, 0.1)
	l.hoverBg, d.hoverBg = gray(0, 0.05), gray(1, 0.05)
	// 琉璃（默认方案）选中柔光用中性灰（用户 2026-11-10 指定，有意偏离原版的主色蓝）；其他方案在 schemed() 里按主色重算
	l.selRim, l.selHalo, d.selRim, d.selHalo = l.fg.Alpha(0.30), l.fg.Alpha(0.12), d.fg.Alpha(0.45), d.fg.Alpha(0.20)
}

var (
	lightTokens = tokens{
		window: ui.RGBA(252, 252, 252, 0.62), fg: gray(0.145, 1), muted: gray(0.51, 1),
		track: gray(0, 0.04), pill: gray(1, 1), btnShadow: gray(0, 0.12), pillShadow: gray(0, 0.14), pillHighlight: gray(1, 0.45),
		chip: gray(0.97, 1), ok: oklch(0.696, 0.17, 162.48, 1),
		card:         ui.RGB(255, 255, 255),
		cardHeadFrom: srgbf(0.558196, 0.585176, 0.639137), cardHeadTo: srgbf(0.447373, 0.476235, 0.533961), cardHeadText: ui.RGB(255, 255, 255),
		floatBtn: gray(1, 1), floatBorder: gray(0.145, 0.1), floatShadowA: gray(0, 0.08), floatShadowB: gray(0, 0.12), floatInset: gray(1, 0.4), askShadow: gray(0, 0.18),
		floatFill: ui.RGB(245, 245, 246), floatLine: gray(0, 0.09), floatRim: gray(1, 0.85), floatCastA: gray(0, 0.05), floatCastB: gray(0, 0.11),
		inputBorder: gray(0, 0.1), insetShadow: gray(0, 0.05),
		codeKeyword: ui.RGB(166, 38, 164), codeString: ui.RGB(20, 133, 106), codeNumber: ui.RGB(183, 107, 1),
	}
	darkTokens = tokens{
		dark:   true,
		window: ui.RGBA(15, 15, 15, 0.557), fg: gray(0.985, 1), muted: gray(0.72, 1),
		track: gray(1, 0.06), pill: gray(0.38, 1), btnShadow: gray(0, 0.3), pillShadow: gray(0, 0.4),
		chip: gray(0.269, 1), ok: oklch(0.696, 0.17, 162.48, 1),
		card:         ui.RGB(39, 39, 42),
		cardHeadFrom: srgbf(0.201324, 0.210126, 0.227696), cardHeadTo: srgbf(0.201324, 0.210126, 0.227696), cardHeadText: gray(0.985, 1),
		floatBtn: gray(0.205, 1), floatBorder: gray(0.985, 0.1), floatShadowA: gray(0, 0.35), floatShadowB: gray(0, 0.45), floatInset: gray(1, 0.08), askShadow: gray(0, 0.6),
		floatFill: ui.RGB(45, 45, 48), floatLine: gray(0, 0.6), floatRim: gray(1, 0.1), floatCastA: gray(0, 0.3), floatCastB: gray(0, 0.42),
		inputBorder: gray(1, 0.1), insetShadow: gray(0, 0.35),
		codeKeyword: ui.RGB(210, 168, 255), codeString: ui.RGB(126, 231, 135), codeNumber: ui.RGB(255, 166, 87),
	}
)

func tok(c *ui.Context) tokens {
	buildCtx = c
	motionGate(c)
	lib := *c.Theme()
	changed := theme().LibTheme(&lib) // 主题要改库主题（提示气泡底色等）：每帧首次取变量时换上
	if lib.InactiveAccent != lib.Accent {
		// 界面库 v0.11 起，非键盘窗口里滑杆、单选的强调色默认褪成灰。本应用的键盘焦点常在主面板上，
		// 详情、设置等窗口多数时候都算「非键盘窗口」：保持强调色（同升级前）
		lib.InactiveAccent, changed = lib.Accent, true
	}
	if changed {
		c.SetTheme(&lib)
	}
	k := schemed(lightTokens)
	if c.Theme().Dark {
		k = schemed(darkTokens)
	}
	if c.Preferences().HighContrast && !isTheme(curScheme) { // 主题（Platinum）本来就是黑线
		k = k.stronger()
	}
	return k
}

// 系统打开「增强对比度」时，次要文字和各种边线往正文色靠的份量（同界面库给默认主题的做法）。
const strongText, strongLine = 0.4, 0.45

func (k tokens) stronger() tokens {
	k.muted = mixColor(k.muted, k.fg, strongText)
	for _, line := range []*ui.Color{&k.inputBorder, &k.bandLine, &k.floatBorder, &k.floatLine} {
		*line = mixColor(*line, k.fg, strongLine)
	}
	return k
}

var iconCache = map[string]*ui.SVG{}

// lucideIcon 返回与 Tauri 版同源的 lucide 图标（24 viewBox，描边 2，currentColor）。
func lucideIcon(name string) *ui.SVG {
	if s, ok := iconCache[name]; ok {
		return s
	}
	body, ok := lucide[name]
	if !ok {
		panic("缺少 lucide 图标：" + name)
	}
	s := svg(body)
	iconCache[name] = s
	return s
}

// licon 画一个 size×size 的 lucide 图标。
func licon(c *ui.Context, name string, size float32, color ui.Color) ui.Element {
	if name == copiedIcon {
		name, color = "check", tok(c).ok
	}
	return ui.Icon(c, lucideIcon(name)).Size(size, size).TextColor(color)
}

// liconFilled 画实心版 lucide 图标（对应 Tauri 的 fill-current 类，如置顶图钉）。
func liconFilled(c *ui.Context, name string, size float32, color ui.Color) ui.Element {
	key := name + "#fill"
	s, ok := iconCache[key]
	if !ok {
		lucideIcon(name) // 名称校验
		s = svg(`<g fill="currentColor">` + lucide[name] + `</g>`)
		iconCache[key] = s
	}
	return ui.Icon(c, s).Size(size, size).TextColor(color)
}

// amber400 是置顶图钉色（tailwind amber-400，两种配色同值）。
var amber400 = oklch(0.828, 0.189, 84.429, 1)

// tightText 用于行高小于字体自然行高（约 1.4×字号）的场合（CSS leading-tight 等）：
// mygo 不会把行高压到自然行高以下，这里用定高盒裁出 CSS 的行盒，字形按半行距居中。
func tightText(c *ui.Context, s string, size, lineHeight float32, weight int, color ui.Color) ui.Element {
	natural := size * 1.4
	box := ui.Box(c).Height(lineHeight)
	box.Children(func() {
		text(c, s, size, natural, weight, color).SingleLine().FillWidth().Margin((lineHeight-natural)/2, 0, 0, 0)
	})
	return box
}

// text 按 Tauri 的字阶设置字号、字重与固定行高。
func text(c *ui.Context, s string, size, lineHeight float32, weight int, color ui.Color) ui.Element {
	return ui.Text(c, s).Font(fontSans).FontSize(size).FixedLineHeight(lineHeight).FontWeight(weight).TextColor(color)
}

// applyZoom：界面缩放（设置 → 语言与显示）。只在面板、详情窗、设置窗的视图开头调用；
// 截图遮罩、钉图、HUD、速览窗不缩放（截图坐标与屏幕一比一，速览窗按屏幕几何摆放）。
func (a *app) applyZoom(c *ui.Context) { c.SetZoom(a.store.Settings().Zoom()) }

// lsz：列表主文字的字号 / 行高按列表字号放大（r = Settings.ListScale()，设置 → 语言与显示），取半像素。
// 只用于笔记卡片、紧凑行、剪贴页行的主文字；时间、来源、标签这类元数据不放大。
func lsz(r, v float32) float32 { return float32(math.Round(float64(v*r)*2)) / 2 }

// winRect：缩放窗口里元素的位置换回窗口坐标（Bounds 是内容坐标，窗口 / 屏幕几何要乘缩放）。
func winRect(c *ui.Context, r ui.Rect) ui.Rect {
	z := c.Zoom()
	if z <= 0 || z == 1 {
		return r
	}
	return ui.Rect{X: r.X * z, Y: r.Y * z, W: r.W * z, H: r.H * z}
}
