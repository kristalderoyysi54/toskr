package main

import (
	"time"

	"github.com/egoist/mygo"
	"github.com/egoist/mygo/ui"

	"github.com/toskr/native/internal/macos"
)

// 进出融合的去向（用户 2026-12-16 选「进入 / 退出：窗口沿轨迹进出」）：一层盖在最上面的透明窗口，画各窗口的色块和应用图标，
// 进入时从原位飞进舞台，退出时从舞台飞回原位（每块 280ms，依次错开 30ms），到了淡掉。不取图。
// 真窗口照旧当场挪：放回原位不能往后拖（退出 Toskr、会话锁屏时要尽快放回），色块只用来看清每个窗口去了哪。
// 无头测试、减弱动态时不画。
const (
	fuseTrailFly     = 280 * time.Millisecond
	fuseTrailStagger = 30 * time.Millisecond
)

type fuseTrailBlock struct {
	from, to macos.Rect // 屏幕坐标
	tint     ui.Color
	tinted   bool
	bundle   string
	start    time.Time
}

type fuseTrailLayer struct {
	win    *mygo.Window
	area   mygo.Rectangle
	blocks []fuseTrailBlock
}

var fuseTrailNow *fuseTrailLayer // 界面线程

// fuseTrail：加一块从 from 飞到 to 的色块（界面线程）。正在飞的那层还在就接着排，错开 30ms。
func (a *app) fuseTrail(s *fuseSlot, from, to macos.Rect) {
	if a.panel == nil || reduceMotionPref || a.fuseBossBusy() || from.W <= 0 || from.H <= 0 || fuseNear(from, to) {
		return
	}
	area := fuseTrailArea(to)
	if area.Width == 0 {
		return
	}
	l := fuseTrailNow
	if l != nil && (l.area != area || l.win == nil) {
		if l.win != nil {
			l.win.Close()
		}
		l = nil
	}
	start := time.Now()
	if l == nil {
		l = &fuseTrailLayer{area: area}
		l.win = mygo.NewWindow(mygo.WindowOptions{
			Title: "Toskr Fusion Trail", Panel: true, Hidden: true, Frameless: true, Transparent: true, AlwaysOnTop: true,
			IgnoreMouseEvents: true, DisableShadow: true, DisableMove: true, DisableResize: true,
			Width: area.Width, Height: area.Height, Content: ui.View(func(c *ui.Context) { a.fuseTrailView(c, l) }),
		})
		l.win.SetVisibleOnAllWorkspaces(false)
		l.win.SetBounds(area)
		l.win.ShowInactive()
		fuseTrailNow = l
	} else if n := len(l.blocks); n > 0 {
		if next := l.blocks[n-1].start.Add(fuseTrailStagger); next.After(start) {
			start = next
		}
	}
	bundle := s.Bundle
	if a.shadeHides(s) { // 只飞色块，不带图标
		bundle = ""
	}
	l.blocks = append(l.blocks, fuseTrailBlock{from: from, to: to, tint: s.tint, tinted: s.tinted, bundle: bundle, start: start})
	l.win.Invalidate()
}

// fuseTrailArea：色块画在终点所在的那块屏幕上（跨屏的从屏幕边上飞进来）。
func fuseTrailArea(to macos.Rect) mygo.Rectangle {
	x, y := int(to.X+to.W/2), int(to.Y+to.H/2)
	for _, d := range fuseDisplays() {
		if x >= d.X && x < d.X+d.Width && y >= d.Y && y < d.Y+d.Height {
			return d
		}
	}
	return mygo.Rectangle{}
}

func (a *app) fuseTrailView(c *ui.Context, l *fuseTrailLayer) {
	registerFonts()
	k := tok(c)
	c.Root().Background(ui.Transparent)
	now := c.Now()
	live := false
	for i, b := range l.blocks {
		p := float32(now.Sub(b.start)) / float32(fuseTrailFly)
		if p < 0 {
			live = true
			continue
		}
		if p >= 1 {
			continue
		}
		live = true
		e := easeStandard(p)
		lerp := func(x, y float64) float32 { return float32(x + (y-x)*float64(e)) }
		r := ui.Rect{X: lerp(b.from.X, b.to.X) - float32(l.area.X), Y: lerp(b.from.Y, b.to.Y) - float32(l.area.Y),
			W: lerp(b.from.W, b.to.W), H: lerp(b.from.H, b.to.H)}
		alpha := min(1, p/.15) * (1 - max(0, p-.7)/.3) // 起飞时淡入，落地前淡掉
		fill := ui.RGB(k.card.R, k.card.G, k.card.B)
		if b.tinted {
			fill = b.tint
		}
		icon := min(56, r.H*.3, r.W*.3)
		ui.Box(c).Absolute().Left(r.X).Top(r.Y).Size(r.W, r.H).Radius(rr(12)).Background(fill.Alpha(.85)).Opacity(alpha).
			Shadow(0, 14, 32, -10, k.floatShadowB).Center().IgnoreInput(true).AccessHidden(true).Key("trail-" + itoa(i)).Children(func() {
			if img := a.appIcon(b.bundle); img != nil && icon >= 12 {
				ui.Image(c, img).Size(icon, icon)
			}
		})
	}
	if live {
		c.AnimationFrame()
		return
	}
	if fuseTrailNow == l {
		fuseTrailNow = nil
	}
	if w := l.win; w != nil {
		l.win = nil
		w.Close()
	}
}
