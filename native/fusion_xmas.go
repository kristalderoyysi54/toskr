package main

import (
	"fmt"
	"math"
	"strings"
	"time"

	"github.com/egoist/mygo/ui"

	"github.com/toskr/native/internal/diag"
	"github.com/toskr/native/internal/store"
)

// 融合的节日装饰（用户 2026-12-18）：圣诞贴纸叠在外框、左轨、侧脊和窗口总览的空位上，不改原有的颜色和布局。
// 贴纸是自带配色的 SVG：白色模切边 + 偏移剪影当阴影（mygo 的 SVG 不画滤镜）。外框底色随当前窗口变，白边让贴纸在哪种底上都清楚。
// 外框压在应用窗口之上，贴纸一律不画进舞台洞（会挡住应用的标题栏）；画面静止，不申请动画帧。

// fuseHolidayNow：装饰按哪天算。测试换成固定日期（不跟着跑测试那天的季节变）。
var fuseHolidayNow = time.Now

// fuseHolidayOn：设置为自动（空）时每年 12 月 1 日到 1 月 6 日出现；"on" 一直开，"off" 关。
func fuseHolidayOn(mode string, t time.Time) bool {
	switch mode {
	case "on":
		return true
	case "off":
		return false
	}
	return t.Month() == time.December || t.Month() == time.January && t.Day() <= 6
}

func (a *app) fuseXmas() bool {
	return fuseHolidayOn(a.store.Settings().FuseHoliday, fuseHolidayNow())
}

// fuseXmasEve：12 月 25 日当天（日历贴纸换上金星）。
func fuseXmasEve(t time.Time) bool { return t.Month() == time.December && t.Day() == 25 }

// fuseXmasGreet：12 月 25 日第一次进融合时弹一个节日气泡，一年一次。
func (a *app) fuseXmasGreet() {
	now := fuseHolidayNow()
	st := a.store.Settings()
	// 隐身模式下气泡本来就不弹：先不记年份，当天关了隐身再进融合还能看到
	if !fuseHolidayOn(st.FuseHoliday, now) || !fuseXmasEve(now) || st.FuseXmasGreeted == now.Year() || st.Stealth || a.fuseSwapped() {
		return
	}
	a.patchSettings(func(s *store.Settings) { s.FuseXmasGreeted = now.Year() })
	diag.Push("融合: 节日气泡 %d", now.Year())
	a.showHUD("xmas", trAs("圣诞快乐", "Merry Christmas"))
}

// —— 贴纸 ——

const (
	xmRed    = "#c65b4e"
	xmRedLit = "#d8705e"
	xmRedDim = "#a9473c"
	xmPine   = "#3f6b50"
	xmPine2  = "#568466"
	xmCream  = "#f4eee3"
	xmCream2 = "#e6dccb"
	xmGold   = "#d9a64a"
	xmTrunk  = "#2c2727"
)

// xmasSticker 拼一枚贴纸：sil 是轮廓（不带颜色），先画偏移的半透明剪影当阴影，再描一圈白边，最后画 body。
func xmasSticker(w, h, cut float64, sil, body string) *ui.SVG {
	s := fmt.Sprintf(`<svg xmlns="http://www.w3.org/2000/svg" width="%[1]g" height="%[2]g" viewBox="-5 -5 %[1]g %[2]g">`+
		`<g transform="translate(0,1.3)" fill="#28140c" fill-opacity=".2" stroke="#28140c" stroke-opacity=".2" stroke-width="%[3]g" stroke-linejoin="round">%[5]s</g>`+
		`<g fill="#fff" stroke="#fff" stroke-width="%[4]g" stroke-linejoin="round">%[5]s</g>%[6]s</svg>`,
		w+10, h+10, cut+1.4, cut, sil, body)
	return ui.MustParseSVG([]byte(s))
}

func xmasHatSVG() *ui.SVG {
	cone := "M7 23C7 12 15 4.5 23 4.5C28.5 4.5 32.5 8 34.5 12.5C31.5 13 29.5 15.5 30 23Z"
	var ticks strings.Builder
	for x := 9; x <= 29; x += 4 {
		fmt.Fprintf(&ticks, `<line x1="%d" y1="23.6" x2="%d" y2="27.6" stroke="#d6cab6" stroke-width=".9" stroke-linecap="round"/>`, x, x)
	}
	return xmasSticker(40, 31, 3.6,
		`<path d="`+cone+`"/><rect x="3" y="21" width="32" height="9" rx="4.5"/><circle cx="34.5" cy="12.5" r="4.6"/>`,
		`<path d="`+cone+`" fill="`+xmRed+`"/><path d="M7 23C7 12 15 4.5 23 4.5C17 7.5 13.5 14 14 23Z" fill="`+xmRedLit+`"/>`+
			`<rect x="3" y="21" width="32" height="9" rx="4.5" fill="`+xmCream+`"/><rect x="3" y="25.6" width="32" height="4.4" rx="2.2" fill="`+xmCream2+`"/>`+ticks.String()+
			`<circle cx="34.5" cy="12.5" r="4.6" fill="`+xmCream+`"/><circle cx="35.6" cy="13.8" r="3" fill="`+xmCream2+`"/><circle cx="33.2" cy="11.2" r="1.3" fill="#fff"/>`)
}

func xmasTreeSVG() *ui.SVG {
	tiers := [][2]string{{"M20 22L38 42L2 42Z", "M20 22L20 42L2 42Z"}, {"M20 14L34 31L6 31Z", "M20 14L20 31L6 31Z"}, {"M20 8L30 21L10 21Z", "M20 8L20 21L10 21Z"}}
	star := "M20 .5Q21 5 25.5 6Q21 7 20 11.5Q19 7 14.5 6Q19 5 20 .5Z"
	var sil, body strings.Builder
	body.WriteString(`<rect x="16" y="41" width="8" height="7" rx="1.5" fill="` + xmTrunk + `"/>`)
	for _, t := range tiers {
		sil.WriteString(`<path d="` + t[0] + `"/>`)
		body.WriteString(`<path d="` + t[0] + `" fill="` + xmPine + `" stroke="` + xmPine + `" stroke-width="1.6" stroke-linejoin="round"/><path d="` + t[1] + `" fill="` + xmPine2 + `"/>`)
	}
	sil.WriteString(`<rect x="16" y="41" width="8" height="7" rx="1.5"/><path d="` + star + `"/>`)
	body.WriteString(`<path d="M8 37Q20 41 33 34M11 27Q19 30 29 24" stroke="#efe4cf" stroke-width="1" fill="none" opacity=".85"/>`)
	for _, o := range []struct {
		x, y float64
		c    string
	}{{14, 35, xmCream}, {26, 38, xmRed}, {24, 28, xmGold}, {13, 26, xmRed}, {21, 18.5, xmCream}} {
		fmt.Fprintf(&body, `<circle cx="%g" cy="%g" r="1.8" fill="%s"/>`, o.x, o.y, o.c)
	}
	body.WriteString(`<path d="` + star + `" fill="` + xmGold + `"/><circle cx="20" cy="6" r="1.2" fill="#f3d48c"/>`)
	return xmasSticker(40, 48, 3.6, sil.String(), body.String())
}

var xmasMonths = [...]string{"JAN", "FEB", "MAR", "APR", "MAY", "JUN", "JUL", "AUG", "SEP", "OCT", "NOV", "DEC"}

// xmasCalendarSVG：撕页日历，写当天的月份和日子；12 月 25 日右上角多一颗金星。
func xmasCalendarSVG(t time.Time) *ui.SVG {
	body := `<rect x="0" y="0" width="38" height="38" rx="7" fill="#f3e7e2"/>` +
		`<path d="M0 26h38v5a7 7 0 0 1-7 7H7a7 7 0 0 1-7-7Z" fill="#e9d5d0" opacity=".8"/>` +
		`<path d="M0 7a7 7 0 0 1 7-7h24a7 7 0 0 1 7 7v5H0Z" fill="` + xmRed + `"/>` +
		`<circle cx="6.5" cy="6" r="1.5" fill="#f3e7e2"/><circle cx="31.5" cy="6" r="1.5" fill="#f3e7e2"/>` +
		`<text x="19" y="8.6" text-anchor="middle" font-family="Menlo" font-weight="700" font-size="6.2" letter-spacing=".8" fill="#f7efe6">` + xmasMonths[t.Month()-1] + `</text>` +
		fmt.Sprintf(`<text x="19" y="31.5" text-anchor="middle" font-family="Helvetica Neue" font-weight="700" font-size="17" fill="#22243a">%d</text>`, t.Day())
	sil := `<rect x="0" y="0" width="38" height="38" rx="7"/>`
	if fuseXmasEve(t) {
		star := "M33 -3Q34 1 38 2Q34 3 33 7Q32 3 28 2Q32 1 33 -3Z" // 压在表头右角上，描边不出画布
		sil += `<path d="` + star + `"/>`
		body += `<path d="` + star + `" fill="` + xmGold + `"/><circle cx="33" cy="2" r="1.1" fill="#f3d48c"/>`
	}
	return xmasSticker(38, 38, 3.6, sil, body)
}

func xmasHollySVG() *ui.SVG {
	l := "M17 12C12 6 5 6 1 9C3 10 3 12 2 13C4 13.5 5 15 5 16.5C9 15 14 15 17 12Z"
	r := "M17 12C22 6 29 6 33 9C31 10 31 12 32 13C30 13.5 29 15 29 16.5C25 15 20 15 17 12Z"
	sil := `<path d="` + l + `"/><path d="` + r + `"/>`
	body := `<path d="` + l + `" fill="` + xmPine2 + `"/><path d="` + r + `" fill="` + xmPine + `"/>` +
		`<path d="M16 12Q9 9.8 3 10.5M18 12Q25 9.8 31 10.5" stroke="#7fa88d" stroke-width=".8" fill="none"/>`
	for _, b := range [][2]float64{{14, 15.5}, {20, 15.5}, {17, 19.5}} {
		sil += fmt.Sprintf(`<circle cx="%g" cy="%g" r="3"/>`, b[0], b[1])
		body += fmt.Sprintf(`<circle cx="%g" cy="%g" r="3" fill="%s"/><circle cx="%g" cy="%g" r=".9" fill="#f1b8aa"/>`, b[0], b[1], xmRed, b[0]-1, b[1]-1)
	}
	return xmasSticker(34, 23, 3.2, sil, body)
}

func xmasBowSVG() *ui.SVG {
	p := []string{"M22 12C16 2 4 3 5 11C6 17 15 17 22 12Z", "M22 12C28 2 40 3 39 11C38 17 29 17 22 12Z", "M20 13L14 27L18 25.5L20 28L22 14Z", "M24 13L30 27L26 25.5L24 28L22 14Z"}
	knot := `<rect x="18.5" y="8.5" width="7" height="7" rx="2.5"`
	sil := ""
	for _, d := range p {
		sil += `<path d="` + d + `"/>`
	}
	sil += knot + `/>`
	body := `<path d="` + p[2] + `" fill="` + xmRedDim + `"/><path d="` + p[3] + `" fill="` + xmRedDim + `"/>` +
		`<path d="` + p[0] + `" fill="` + xmRed + `"/><path d="` + p[1] + `" fill="` + xmRed + `"/>` +
		`<path d="M21 12C17 7 10 7 10 11C11 13.5 16 13.5 21 12Z M23 12C27 7 34 7 34 11C33 13.5 28 13.5 23 12Z" fill="` + xmRedDim + `" opacity=".55"/>` +
		knot + ` fill="` + xmRedLit + `"/>`
	return xmasSticker(44, 28, 3.2, sil, body)
}

// 贴纸只解析一次；日历按日子换。都在界面线程上用。
var (
	xmasHat, xmasTree, xmasHolly, xmasBow *ui.SVG
	xmasCal                               *ui.SVG
	xmasCalDay                            string
)

func xmasLoad() {
	if xmasHat == nil {
		xmasHat, xmasTree, xmasHolly, xmasBow = xmasHatSVG(), xmasTreeSVG(), xmasHollySVG(), xmasBowSVG()
	}
}

func xmasCalendar(t time.Time) *ui.SVG {
	if day := t.Format("2006-01-02"); day != xmasCalDay || xmasCal == nil {
		xmasCal, xmasCalDay = xmasCalendarSVG(t), day
	}
	return xmasCal
}

// xmasPut 把贴纸画成宽 w（高按贴纸比例），中心落在 (cx, cy)，转 deg 度。
func xmasPut(p *ui.Painter, s *ui.SVG, cx, cy, w, deg float32) {
	sw, sh := ui.ImageSize(s)
	h := w * sh / sw
	r := ui.Rect{X: cx - w/2, Y: cy - h/2, W: w, H: h}
	if deg == 0 {
		p.Image(s, r, ui.Contain)
		return
	}
	p.Transform(ui.Rotation(deg), cx, cy, func() { p.Image(s, r, ui.Contain) })
}

// —— 悬停动效 ——
// 指针移到贴纸（或戴帽的图标）上那一刻播一遍小动作：帽子晃、树摆、日历跳、蝴蝶结弹。停着不动、移开都不再播，
// 播完回到原样，不留常驻的动画帧；减弱动态时不播。

var xmasLinear = ui.CubicBezier(0, 0, 1, 1)

// xmasHover：返回这段动效的进度 0→1（1 = 原样）。hot 从假变真时从 0 重播；第一次出现时就悬停着不算。
func xmasHover(c *ui.Context, e ui.Element, key string, hot bool, d time.Duration) float32 {
	type state struct{ seen, hot bool }
	s := ui.Local(e, "xmas-"+key, func() state { return state{} })
	start := hot && !s.hot && s.seen
	if !s.seen {
		e.Jump(key, 1)
		s.seen = true
	}
	s.hot = hot
	if reduceMotion(c) {
		e.Jump(key, 1)
		return 1
	}
	if start {
		e.Jump(key, 0)
	}
	return e.AnimateTo(key, 1, ui.Animation{Duration: d, Ease: xmasLinear})
}

// xmasShake：衰减的来回摆，走完 cycles 个来回回到 0。
func xmasShake(t, cycles float32) float32 {
	if t >= 1 {
		return 0
	}
	d := 1 - t
	return float32(math.Sin(float64(t*cycles)*2*math.Pi)) * d * d
}

// xmasBump：起落一次（0 → 1 → 0）。
func xmasBump(t float32) float32 {
	if t >= 1 {
		return 0
	}
	return float32(math.Sin(float64(t) * math.Pi))
}

// xmasOver：指针在 e 上以 (cx, cy) 为中心、w×h 的那块里（e 自己的坐标）。
func xmasOver(e ui.Element, cx, cy, w, h float32) bool {
	x, y, over := e.PointerPosition()
	return over && math.Abs(float64(x-cx)) <= float64(w/2) && math.Abs(float64(y-cy)) <= float64(h/2)
}

// —— 绘制耗时（真机核对用）——
// 外框窗口每次绘制的耗时，以及其中节日装饰占多少；每 600 次写一行诊断日志，退出融合时把余下的写掉。
// 只在节日期间或手动开关过「节日装饰」时记，装饰开 / 关都记，切换前后对比。只量绘制命令，不含光栅化
// （真实掉帧看同一段里「换窗口遮罩 … 最长间隔 / 超过 25ms」那行）。

type xmasCostStat struct {
	n, decoN           int // 外框画了几次；装饰画了几次（左栏、总览可能单独重画）
	frame, deco, worst time.Duration
	on                 bool
}

var xmasCost xmasCostStat

// xmasTimed：量一段装饰的绘制。
func xmasTimed(fn func()) {
	t0 := time.Now()
	fn()
	d := time.Since(t0)
	xmasCost.decoN++
	xmasCost.deco += d
	xmasCost.worst = max(xmasCost.worst, d)
}

// xmasFrameBegin：外框开画。on = 这次有没有节日装饰；中途开关了装饰时前一段先单独报，这一帧的装饰记进新的一段。
func xmasFrameBegin(on bool) time.Time {
	if xmasCost.n > 0 && xmasCost.on != on {
		xmasCostReport()
	}
	xmasCost.on = on
	return time.Now()
}

// xmasFramePainted：外框画完一次。
func xmasFramePainted(d time.Duration) {
	xmasCost.n++
	xmasCost.frame += d
	if xmasCost.n >= 600 {
		xmasCostReport()
	}
}

func xmasCostReport() {
	c := &xmasCost
	if c.n > 0 {
		state := "关"
		if c.on {
			state = "开"
		}
		deco := "未画"
		if c.decoN > 0 {
			deco = fmt.Sprintf("画 %d 次 平均 %dµs 最长 %dµs", c.decoN, (c.deco / time.Duration(c.decoN)).Microseconds(), c.worst.Microseconds())
		}
		diag.Push("融合: 外框绘制 %d 次 平均 %dµs · 节日装饰=%s %s", c.n, (c.frame / time.Duration(c.n)).Microseconds(), state, deco)
	}
	*c = xmasCostStat{}
}

// —— 各处的摆放 ——

// fuseXmasRailHat：左栏当前应用图标的左上角戴帽（右上角是状态角标，不占）。selY 是选中块此刻的上沿；
// 指针移到当前图标上时帽子晃两下。
func fuseXmasRailHat(c *ui.Context, list ui.Element, selY float32, hot bool) {
	xmasLoad()
	t := xmasHover(c, list, "rail-hat", hot, 650*time.Millisecond)
	deg, lift := -24+14*xmasShake(t, 2), -3*xmasBump(t)
	list.DrawOver(func(p *ui.Painter, r ui.Rect) {
		xmasTimed(func() {
			x := r.X + (r.W-fuseRailCell)/2
			xmasPut(p, xmasHat, x+8, r.Y+selY+3+lift, 22, deg)
		})
	})
}

// fuseXmasRailTree：左栏图标列表下面的空白够高时，底部放一棵小树；指针移上去时树摆两下、顶上的星亮一下。
func fuseXmasRailTree(c *ui.Context, top float32) {
	xmasLoad()
	const w, h, below = 30, 35, 8
	box := ui.Box(c).Absolute().Left(0).Right(0).Top(top).Bottom(0).PassThrough().Key("xmas-tree")
	b := box.Bounds()
	fits := b.H >= h+24
	t := xmasHover(c, box, "tree", fits && xmasOver(box, b.W/2, b.H-h/2-below, w, h), 900*time.Millisecond)
	sway, glow := 7*xmasShake(t, 2), xmasBump(t)
	box.Draw(func(p *ui.Painter, r ui.Rect) {
		if r.H < h+24 {
			return
		}
		xmasTimed(func() {
			cx, base := r.X+r.W/2, r.Y+r.H-below
			p.Transform(ui.Rotation(sway), cx, base, func() { // 绕树根摆
				xmasPut(p, xmasTree, cx, base-h/2, w, 0)
				if glow > 0 { // 星的位置：贴纸画布 50×58 里的 (25, 11)
					sw, sh := ui.ImageSize(xmasTree)
					sy := base - h/2 - (w*sh/sw)/2 + (w*sh/sw)*11/sh
					rad := 2.5 + 3*glow
					p.Fill(ui.Rect{X: cx - rad, Y: sy - rad, W: 2 * rad, H: 2 * rad}, ui.RGBA(255, 236, 170, .55*glow), rad)
				}
			})
		})
	})
}

// fuseXmasLights：外框顶边（舞台洞上沿以上那条 7 点宽的边）挂一串小彩灯。电线按底色配深浅。
func fuseXmasLights(p *ui.Painter, hole ui.Rect, ground ui.Color) {
	if hole.Y < fusePad || hole.W < 80 {
		return // 外框最大化等洞贴到顶的情况：没地方挂
	}
	const step = 23
	x0, x1 := hole.X+12, hole.X+hole.W-12
	n := int((x1 - x0) / step)
	x0 += (x1 - x0 - float32(n)*step) / 2
	wire := fuseInkOn(ground).fg.Alpha(.4)
	pts := make([][2]float32, 0, n*8+1)
	for i := 0; i < n; i++ {
		for j := 0; j < 8; j++ {
			t := float32(j) / 8
			pts = append(pts, [2]float32{x0 + (float32(i)+t)*step, 1 + 5.6*t*(1-t)})
		}
	}
	pts = append(pts, [2]float32{x0 + float32(n)*step, 1})
	p.StrokePolyline(pts, .7, wire)
	colors := []ui.Color{hex(0xc65b4e), hex(0xd9a64a), hex(0x5d8f6e), hex(0xf4eee3)}
	for i := 0; i < n; i++ {
		cx := x0 + (float32(i)+.5)*step
		p.Fill(ui.Rect{X: cx - .9, Y: 2.1, W: 1.8, H: 1.2}, ui.RGBA(60, 60, 60, .85), .3)
		bulb := ui.Rect{X: cx - 1.45, Y: 3, W: 2.9, H: 3.7}
		p.Fill(bulb, colors[i%len(colors)], 1.45)
		p.Stroke(bulb, ui.RGBA(0, 0, 0, .18), 1.45, .4)
		p.Fill(ui.Rect{X: cx - .9, Y: 3.5, W: .8, H: 1.2}, ui.RGBA(255, 255, 255, .7), .4)
	}
}

// fuseXmasLogoHat：侧脊上 Toskr 标志的左上角戴帽；指针移到「Toskr」那格时像脱帽致意一样抬一下。
func fuseXmasLogoHat(c *ui.Context, logo ui.Element, hot bool) {
	xmasLoad()
	t := xmasHover(c, logo, "logo-hat", hot, 500*time.Millisecond)
	tip := xmasBump(t)
	logo.DrawOver(func(p *ui.Painter, r ui.Rect) {
		xmasPut(p, xmasHat, r.X+r.W*.2, r.Y+r.H*(.06-.18*tip), r.W*.9, -22-16*tip)
	})
}

// fuseXmasSpineCalendar：侧脊按钮下面的空白够高时，底部放一个当天的日历；指针移上去时跳两下。
// top / bottom 是空白的上下沿，w 是侧脊宽，都按界面缩放后的点。
func fuseXmasSpineCalendar(c *ui.Context, top, bottom, w, z float32) {
	size := 30 / z
	if bottom-top < size+20/z {
		return
	}
	cal := xmasCalendar(fuseHolidayNow())
	box := ui.Box(c).Absolute().Left(0).Top(top).Size(w, bottom-top).PassThrough().Key("xmas-calendar")
	cy := bottom - top - size/2 - 8/z
	t := xmasHover(c, box, "calendar", xmasOver(box, w/2, cy, size, size), 700*time.Millisecond)
	hop := -6 / z * float32(math.Abs(math.Sin(float64(t)*2*math.Pi))) * (1 - t)
	deg := 4 + 7*xmasShake(t, 2)
	box.Draw(func(p *ui.Painter, r ui.Rect) {
		xmasPut(p, cal, r.X+r.W/2, r.Y+cy+hop, size, deg)
	})
}

// fuseXmasHolly：总览标题前一枝冬青（画在标题左边，不挤动标题的位置）；指针移到标题或冬青上时摆两下。
// 冬青在标题框左外侧，标题自己的指针范围盖不到它，按标题所在那一栏（bar）的指针算。
func fuseXmasHolly(c *ui.Context, bar, title ui.Element) {
	xmasLoad()
	b, o := title.Bounds(), bar.Bounds() // 都是窗口坐标
	x, y, in := bar.PointerPosition()
	x, y = x+o.X, y+o.Y
	hot := in && x >= b.X-36 && x <= b.X+b.W && y >= b.Y-6 && y <= b.Y+b.H+6
	t := xmasHover(c, title, "holly", hot, 700*time.Millisecond)
	deg := -6 + 12*xmasShake(t, 2)
	title.DrawOver(func(p *ui.Painter, r ui.Rect) {
		xmasTimed(func() { xmasPut(p, xmasHolly, r.X-20, r.Y+r.H/2-1, 30, deg) })
	})
}

// fuseXmasGift：总览里「添加窗口」那张卡系上丝带和蝴蝶结，看着像一份礼物；指针移上去时蝴蝶结弹一下。
func fuseXmasGift(c *ui.Context, tile ui.Element, k tokens) {
	xmasLoad()
	band := hex(0xc65b4e).Alpha(.16)
	if k.dark { // 深底上用亮一档的红，低透明度在深色上发褐
		band = hex(0xe07a68).Alpha(.34)
	}
	radius := rr(10)
	t := xmasHover(c, tile, "bow", tile.Hovered(), 600*time.Millisecond)
	deg, grow := -8+12*xmasShake(t, 2), 1+.15*xmasBump(t)
	tile.Draw(func(p *ui.Painter, r ui.Rect) {
		x, y := r.X+r.W*.85, r.Y+r.H*.17
		p.Clip(r, radius, func() {
			p.Fill(ui.Rect{X: x - 5, Y: r.Y, W: 10, H: r.H}, band, 0)
			p.Fill(ui.Rect{X: r.X, Y: y - 5, W: r.W, H: 10}, band, 0)
		})
	}).DrawOver(func(p *ui.Painter, r ui.Rect) {
		xmasTimed(func() { xmasPut(p, xmasBow, r.X+r.W*.85, r.Y+r.H*.17-2, 46*grow, deg) })
	})
}
