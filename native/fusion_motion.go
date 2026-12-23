package main

import (
	"math"
	"slices"
	"strings"
	"time"

	"github.com/egoist/mygo"
	"github.com/egoist/mygo/ui"
)

type fusePanelSlide struct {
	active, keyboard, reduced bool
	leavingTools              bool
	fromCard                  bool // 从单页卡片换成完整面板：从侧脊开始滑，不从加宽的窗口开始
	motion                    *fusePanelMotion
	frame                     mygo.Rectangle // 屏幕坐标下实际可见、可点击的部分
	opacity, content          float32        // 侧脊与面板内容；底板不淡
}

type fusePanelMotion struct {
	from     fusePanelSlide
	to       mygo.Rectangle
	start    time.Time
	duration time.Duration
	meter    fuseFrameMeter // 逐帧间隔，滑完写一行诊断日志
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
	case open: // 用户 2026-12-16 选「高频动效缩短」：原 300 / 240
		return 220 * time.Millisecond
	default:
		return 200 * time.Millisecond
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
	arrive := max(0, (p-.35)/.65) // 侧脊三成时淡完，内容紧接着显，不等过半
	if *in > 0 {
		arrive = p
	}
	*in += (1 - *in) * arrive
	return s
}

func (a *app) fuseResetSlide(f *fusion) {
	if f.slide.active && a.panel != nil {
		a.panel.SetInputRegion(nil)
		f.cardHit = nil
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
		if from.fromCard {
			from.frame.X, from.frame.Width = canvas.X+canvas.Width-fuseSpineW, fuseSpineW
		}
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
	}
	if f.open && canvas != to {
		a.placed = to
		a.edgeMachineUntil = time.Now().Add(250 * time.Millisecond)
		a.panel.SetBounds(to)
		a.followHUD()
	}
	a.fuseSlideHit(f.slide.frame)
	// 即使被别的窗口遮住而暂停绘制，也要还原窗口与命中区域。中途反向会更换 motion。
	a.watchStalls(m.duration + 100*time.Millisecond)
	a.fuseSlideEnd(f, m, m.duration)
}

// fuseSlideEnd：滑完后还原窗口与命中区域。起点因第一帧慢而推后的（tick），等它真的滑完。
func (a *app) fuseSlideEnd(f *fusion, m *fusePanelMotion, wait time.Duration) {
	time.AfterFunc(wait, func() {
		mygo.RunOnMain(func() {
			if a.fuse != f || f.slide.motion != m {
				return
			}
			if left := m.duration - time.Since(m.start); left > 0 {
				a.fuseSlideEnd(f, m, left)
				return
			}
			what := "侧脊收回滑动"
			if f.open {
				what = "侧脊展开滑动"
			}
			m.meter.report(what)
			a.fuseApplyPanel()
			a.panel.Invalidate()
		})
	})
}

func (a *app) fuseSlideHit(hit mygo.Rectangle) {
	hit.X, hit.Y = hit.X-a.placed.X, 0
	a.panel.SetInputRegion([]mygo.Rectangle{hit})
}

// 侧脊停在右端，底板和面板内容共用同一个偏移。不要叠加独立面板的显隐弹簧。
// 底板是一块跟着滑的玻璃（fuseGlass），滑动中和停稳后是同一个元素：融合期间不用整窗材质——滑动时窗口已是展开的宽度，
// 整窗材质会铺满还没滑到的地方，滑完再换材质又会闪一下。
func (a *app) fusePanelGround(c *ui.Context, k tokens) float32 {
	f := a.fuse
	s := &f.slide
	s.reduced = reduceMotion(c)
	if m := s.motion; m != nil {
		m.start = m.start.Add(m.meter.tick(c.Now()))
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
	c.Root().Background(ui.Transparent)
	if !s.active && !f.open {
		f.groundOn = false
		return 0
	}
	w, h := c.Size()
	dx := float32(0)
	if s.active && !s.reduced {
		dx = max(0, w-float32(s.frame.Width)/c.Zoom())
	}
	at := dx
	if f.groundOn {
		at = f.groundDX
	}
	if at != dx {
		c.AnimationFrame() // 下一帧玻璃跟到位
	}
	f.groundOn, f.groundDX = true, dx
	g := a.fuseGlass(k, "面板底", &f.glassLogged)
	layer := func(key string, m ui.Material, dx float32) {
		ui.Box(c).Absolute().Left(0).Top(0).Size(w, h).Radius(rr(18)).Material(m).Key(key).ZIndex(-1).Translate(dx, 0).PassThrough()
	}
	layer("fuse-ground-glass", fuseGlassPlace{g}, at)
	layer("fuse-ground", fuseGlassFill{g}, dx)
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

// 融合里按 Key 认身份的元素怎么动（用户 2026-12-15：融合里的切换都要有动效，不能一帧切过去）。减弱动态效果时一律一帧到位。

// fuseMoveTr：换了位置、大小时滑过去（侧脊按钮、左栏图标），出现时从小淡入，离开时缩小淡出。
func fuseMoveTr(c *ui.Context) ui.ElementTransition {
	if reduceMotion(c) {
		return ui.ElementTransition{Duration: -1}
	}
	return ui.ElementTransition{Animation: &springSnappy, Position: true, Size: true,
		Enter: &ui.Motion{Opacity: 0, Scale: .8}, Exit: &ui.Motion{Opacity: 0, Scale: .8}, ExitDuration: 140 * time.Millisecond}
}

// fuseSwapTr：同一处换了内容（图标、文字）：旧的模糊淡出，新的模糊淡入。
func fuseSwapTr(c *ui.Context) ui.ElementTransition {
	if reduceMotion(c) {
		return ui.ElementTransition{Duration: -1}
	}
	return ui.ElementTransition{Animation: &springSnappy, Position: true,
		Enter: &ui.Motion{Opacity: 0, Blur: 3, Scale: .9}, Exit: &ui.Motion{Opacity: 0, Blur: 3, Scale: .9}, ExitDuration: 140 * time.Millisecond}
}

// fusePopTr：角标冒出来时从小轻弹到原大，消失时缩小淡出。
func fusePopTr(c *ui.Context) ui.ElementTransition {
	if reduceMotion(c) {
		return ui.ElementTransition{Duration: -1}
	}
	return ui.ElementTransition{Animation: &fusePop, Position: true,
		Enter: &ui.Motion{Opacity: 0, Scale: .4}, Exit: &ui.Motion{Opacity: 0, Scale: .6}, ExitDuration: 120 * time.Millisecond}
}

// fuseFadeTr：浮层、提示淡入淡出，跟着锚点滑。
func fuseFadeTr(c *ui.Context, enter ui.Motion) ui.ElementTransition {
	if reduceMotion(c) {
		return ui.ElementTransition{Duration: -1}
	}
	exit := enter
	return ui.ElementTransition{Animation: &springSnappy, Position: true, Enter: &enter, Exit: &exit, ExitDuration: 120 * time.Millisecond}
}

// 角标弹出：比 springSnappy 欠阻尼一点，停之前略过头
var fusePop = ui.Animation{Spring: ui.SpringOptions{Stiffness: 520, Damping: 26}}

// fuseRailShiftFor：有窗口加入或移走后，左栏各格滑到新位置用的时间（springSnappy 约 300ms 停稳）
const fuseRailShiftFor = 450 * time.Millisecond

// fuseRailShift：左栏这一帧要不要让各格滑到新位置——有窗口加入或移走后的一小会儿；拖动排序时不（它有自己的让位动画）。
func fuseRailShift(c *ui.Context, f *fusion, ids []string, idle bool) bool {
	set := slices.Clone(ids)
	slices.Sort(set)
	key := strings.Join(set, ",")
	if key != f.railSet {
		if f.railSet != "" {
			f.railShift = c.Now()
		}
		f.railSet = key
	}
	return idle && !f.railShift.IsZero() && c.Now().Sub(f.railShift) < fuseRailShiftFor
}

// fuseRailTr：左栏一格（和分类框）。加入时从小淡入、移走时缩小淡出、悬停底色渐变；加入 / 移走后的一小会儿（shift）
// 其余各格滑到新位置。平时不动位置：拖动排序有自己的让位动画，两层叠在一起会先跳回再滑。
func fuseRailTr(c *ui.Context, shift bool) ui.ElementTransition {
	if reduceMotion(c) {
		return ui.ElementTransition{Duration: -1}
	}
	t := ui.ElementTransition{Animation: &springSnappy, Colors: true,
		Enter: &ui.Motion{Opacity: 0, Scale: .6}, Exit: &ui.Motion{Opacity: 0, Scale: .6}, ExitDuration: 140 * time.Millisecond}
	if shift {
		t.Position, t.Size = true, true
	}
	return t
}

// fusePillTr：拖动时才出的胶囊、描边（比例、尺寸、越出外框）：出现时淡入、轻轻放大，消失时淡出。
// 位置不过渡：它跟着分隔线、外框走，慢半拍就对不上。
func fusePillTr(c *ui.Context) ui.ElementTransition {
	if reduceMotion(c) {
		return ui.ElementTransition{Duration: -1}
	}
	return ui.ElementTransition{Animation: &springSnappy, Colors: true,
		Enter: &ui.Motion{Opacity: 0, Scale: .92}, Exit: &ui.Motion{Opacity: 0, Scale: .96}, ExitDuration: 120 * time.Millisecond}
}

// fuseColorTr：只让底色、描边颜色渐变（悬停描边这类），位置、大小照常。
func fuseColorTr(c *ui.Context) ui.ElementTransition {
	if reduceMotion(c) {
		return ui.ElementTransition{Duration: -1}
	}
	return ui.ElementTransition{Animation: &tweenControl, Colors: true}
}

// fusePageTr：面板换页：新页从 dir 那边滑进来，旧页原地淡掉。
// 旧页的 Exit 是它最后一帧时定的，那时还不知道这次往哪走：只淡不滑，免得和新页交叉着走。
func fusePageTr(c *ui.Context, dir float32) ui.ElementTransition {
	if reduceMotion(c) {
		return ui.ElementTransition{Duration: -1}
	}
	return ui.ElementTransition{Animation: &springSnappy, Colors: true,
		Enter: &ui.Motion{Opacity: 0, X: 24 * dir}, Exit: &ui.Motion{Opacity: 0}, ExitDuration: 120 * time.Millisecond}
}

// fuseLabelTr：常驻的小标签（区域标记的状态）：出现、消失时淡入淡出，换文字、换颜色、跟着外框挪时都不过渡——
// 颜色过渡要每帧重建视图，标记在呼吸时会一直重建（TestFuseMarkerBreathing）；位置过渡会让标签落在框后面。
func fuseLabelTr(c *ui.Context) ui.ElementTransition {
	if reduceMotion(c) {
		return ui.ElementTransition{Duration: -1}
	}
	return ui.ElementTransition{Animation: &springSnappy, Shadows: true, // 只选阴影（它没有）：位置、大小、颜色都不过渡
		Enter: &ui.Motion{Opacity: 0, Scale: .92}, Exit: &ui.Motion{Opacity: 0, Scale: .96}, ExitDuration: 120 * time.Millisecond}
}

// fuseOpacityTr：铺满整块的层（介绍的压暗、越出外框的描边）：只淡入淡出，不缩放（缩了洞就对不上），也不过渡位置、大小。
func fuseOpacityTr(c *ui.Context) ui.ElementTransition {
	if reduceMotion(c) {
		return ui.ElementTransition{Duration: -1}
	}
	return ui.ElementTransition{Animation: &springSnappy, Shadows: true,
		Enter: &ui.Motion{Opacity: 0}, Exit: &ui.Motion{Opacity: 0}, ExitDuration: 140 * time.Millisecond}
}
