package main

import (
	"math"
	"time"

	"github.com/egoist/mygo"
	"github.com/egoist/mygo/ui"
)

type fusePanelSlide struct {
	active, keyboard, reduced bool
	leavingTools              bool
	motion                    *fusePanelMotion
	frame                     mygo.Rectangle // 屏幕坐标下实际可见、可点击的部分
	opacity, content          float32        // 侧脊与面板内容；底板始终不透明
}

type fusePanelMotion struct {
	from     fusePanelSlide
	to       mygo.Rectangle
	start    time.Time
	duration time.Duration
}

func fuseSlideFrame(from, to mygo.Rectangle, t float64) mygo.Rectangle {
	p := easeExpand(float32(min(max(t, 0), 1)))
	width := from.Width + int(math.Round(float64(to.Width-from.Width)*float64(p)))
	to.X += to.Width - width
	to.Width = width
	return to
}

func (s fusePanelSlide) duration(open bool) time.Duration {
	switch {
	case s.reduced:
		return 150 * time.Millisecond
	case s.keyboard:
		return 180 * time.Millisecond
	case open:
		return 300 * time.Millisecond
	default:
		return 240 * time.Millisecond
	}
}

// 保留反向时实际画出的两种透明度，避免把未淡入的内容从 100% 重播。
func (s fusePanelSlide) sample(to mygo.Rectangle, open bool, t float64) fusePanelSlide {
	p := float32(min(max(t, 0), 1))
	if !s.reduced {
		s.frame = fuseSlideFrame(s.frame, to, t)
	} else if open || p == 1 {
		s.frame = to
	}
	out, in := &s.opacity, &s.content
	if !open {
		out, in = in, out
	}
	*out *= max(0, 1-p/0.3)
	arrive := max(0, 2*p-1)
	if *in > 0 {
		arrive = p
	}
	*in += (1 - *in) * arrive
	return s
}

func (a *app) fuseResetSlide(f *fusion) {
	if f.slide.active && a.panel != nil {
		a.panel.SetInputRegion(nil)
		a.panel.SetVibrancy(vibrancyFor(a.store.Settings().Glass))
	}
	f.slide = fusePanelSlide{reduced: f.slide.reduced}
}

// 原生窗口只在两端换尺寸。中途固定展开宽度，移动绘制层，透明区的鼠标交给下方应用。
func (a *app) fuseSlidePanel() {
	f := a.fuse
	if a.panel == nil {
		a.fuseResetSlide(f)
		return
	}
	if f.hidesSpine() || !a.panel.IsVisible() {
		a.fuseApplyPanel()
		return
	}
	from, to := f.slide, a.fusePanelBounds()
	canvas := a.panel.Bounds()
	if !from.active {
		from.frame = canvas
		if f.open {
			from.opacity = 1
		} else {
			from.content = 1
		}
	}
	if canvas.X+canvas.Width != to.X+to.Width || canvas.Y != to.Y || canvas.Height != to.Height || (!from.active && canvas == to) {
		a.fuseApplyPanel()
		return
	}
	first := !from.active
	from.motion = nil
	from.reduced = from.reduced || reduceMotionPref
	m := &fusePanelMotion{to: to, start: time.Now(), duration: from.duration(f.open)}
	from.active, from.keyboard = true, false
	m.from = from
	f.slide = from.sample(to, f.open, 0)
	f.slide.motion = m
	if first {
		a.panel.SetHasShadow(false)
		a.panel.SetVibrancy(mygo.VibrancyNone)
	}
	if f.open && canvas != to {
		a.placed = to
		a.edgeMachineUntil = time.Now().Add(250 * time.Millisecond)
		a.panel.SetBounds(to)
		a.followHUD()
	}
	a.fuseSlideHit(f.slide.frame)
	// 即使被别的窗口遮住而暂停绘制，也要还原窗口与命中区域。中途反向会更换 motion。
	time.AfterFunc(m.duration, func() {
		mygo.RunOnMain(func() {
			if a.fuse == f && f.slide.motion == m {
				a.fuseApplyPanel()
				a.panel.Invalidate()
			}
		})
	})
}

func (a *app) fuseSlideHit(hit mygo.Rectangle) {
	hit.X, hit.Y = hit.X-a.placed.X, 0
	a.panel.SetInputRegion([]mygo.Rectangle{hit})
}

// 侧脊停在右端，底板和面板内容共用同一个偏移。不要叠加独立面板的显隐弹簧。
func (a *app) fusePanelGround(c *ui.Context, k tokens) float32 {
	f := a.fuse
	s := &f.slide
	s.reduced = reduceMotion(c)
	if m := s.motion; m != nil {
		p := float64(c.Now().Sub(m.start)) / float64(m.duration)
		m.from.reduced = m.from.reduced || s.reduced
		sample := m.from.sample(m.to, f.open, p)
		if a.panel != nil && sample.frame != s.frame {
			a.fuseSlideHit(sample.frame)
		}
		s.frame, s.opacity, s.content = sample.frame, sample.opacity, sample.content
		if p < 1 {
			c.AnimationFrame()
		}
	}
	bg := k.window
	bg.A = 255
	if !s.active && f.open {
		c.Root().Background(bg)
		return 0
	}
	c.Root().Background(ui.Transparent)
	if !s.active {
		return 0
	}
	w, h := c.Size()
	dx := float32(0)
	if !s.reduced {
		dx = max(0, w-float32(s.frame.Width)/c.Zoom())
	}
	ui.Box(c).Absolute().Left(0).Top(0).Size(w, h).Radius(rr(18)).Background(bg).Translate(dx, 0).PassThrough()
	return dx
}

func (a *app) fusePanelHeading(title ui.Element) {
	if f := a.fuse; f != nil {
		title.Role(ui.RoleHeading).Level(1).Focusable()
		if f.panelFocus {
			title.Focus(ui.FocusOptions{PreventScroll: true})
			f.panelFocus = false
		}
	}
}
