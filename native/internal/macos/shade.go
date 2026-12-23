//go:build darwin

package macos

import (
	"math"
	"runtime"
	"sync"

	"github.com/ebitengine/purego"
	"github.com/ebitengine/purego/objc"
)

// 盖在别的应用窗口上的一层磨砂（私密窗口自动蒙上）。糊的是系统在窗口服务器里现做的，这边读不到底下的画面，不要录屏授权。
// 自己建窗口而不走 mygo：mygo 每扇窗带一块和窗口一样大的画布，这里只有中间一块牌子要画。
//
// 揭开是一块会变大的圆洞：磨砂图层的遮罩是「一大块矩形减去一个圆」，圆的半径由 Core Animation 在渲染进程里推，不经过界面线程。
// 圆角由外面的容器裁：圆角若画在遮罩里，圆洞伸出圆角的那部分会被填上，擦完四个角还剩一小块灰。

// ShadeLook 是蒙层中间那块牌子：图标固定是「眼睛划掉」。Button 空 = 没有按钮。
type ShadeLook struct {
	Title, Sub, Button string
	Dark               bool
}

// Shade 是一扇蒙层窗口。只在主线程上用。
type Shade struct {
	win, frost, mask, hit objc.ID
	wash                  objc.ID // 磨砂上再盖一层半透明底色：图片、视频糊了以后还剩大块颜色，压淡一些
	plate, icon           objc.ID // 牌子和它里面的东西，都在磨砂里：揭开时一起被圆洞擦掉
	title, sub, btn       objc.ID
	btnText               objc.ID
	r                     Rect
	look                  ShadeLook
	btnAt                 cgRect // 按钮在窗口里的位置（左下角原点）
	hot                   bool
	click                 func(x, y float64, button bool)
}

const (
	shadeCorner   = 26.0 // 同融合外框的洞；窗口自己的圆角更小时，四角漏出来的只有窗口边角，没有内容
	shadePlateH   = 34.0
	shadeRichH    = 48.0
	shadeMaterial = 13 // NSVisualEffectMaterialHUDWindow
)

var (
	shadeOnce              sync.Once
	shadeViews             = map[objc.ID]*Shade{}
	cgPathCreateMutable    func() uintptr
	cgPathAddRect          func(p, m uintptr, r cgRect)
	cgPathAddEllipseInRect func(p, m uintptr, r cgRect)
	shadeAqua, shadeNight  objc.ID
)

func loadShade() {
	shadeOnce.Do(func() {
		load()
		_, _ = purego.Dlopen("/System/Library/Frameworks/QuartzCore.framework/QuartzCore", purego.RTLD_NOW|purego.RTLD_GLOBAL)
		purego.RegisterLibFunc(&cgPathCreateMutable, cg, "CGPathCreateMutable")
		purego.RegisterLibFunc(&cgPathAddRect, cg, "CGPathAddRect")
		purego.RegisterLibFunc(&cgPathAddEllipseInRect, cg, "CGPathAddEllipseInRect")
		look := func(name string) objc.ID {
			return class("NSAppearance").Send(sel("appearanceNamed:"), nsString(name)).Send(sel("retain"))
		}
		shadeAqua, shadeNight = look("NSAppearanceNameAqua"), look("NSAppearanceNameDarkAqua")
		yes := func(objc.ID, objc.SEL, objc.ID) bool { return true }
		// 盖在最上面、收所有点击的透明视图：蒙着时点一下不能点到底下的应用，也不能把蒙层自己叫到别的窗口前面。
		_, _ = objc.RegisterClass("ToskrShadeHit", objc.GetClass("NSView"), nil, nil, []objc.MethodDef{
			{Cmd: sel("mouseDown:"), Fn: shadeDown},
			{Cmd: sel("rightMouseDown:"), Fn: func(objc.ID, objc.SEL, objc.ID) {}},
			{Cmd: sel("scrollWheel:"), Fn: func(objc.ID, objc.SEL, objc.ID) {}},
			{Cmd: sel("acceptsFirstMouse:"), Fn: yes},
			{Cmd: sel("shouldDelayWindowOrderingForEvent:"), Fn: yes},
		})
	})
}

func shadeDown(self objc.ID, _ objc.SEL, ev objc.ID) {
	class("NSApplication").Send(sel("sharedApplication")).Send(sel("preventWindowOrdering"))
	s := shadeViews[self]
	if s == nil || s.click == nil {
		return
	}
	p := objc.Send[cgPoint](ev, sel("locationInWindow"))
	s.click(s.r.X+p.X, s.r.Y+s.r.H-p.Y, s.look.Button != "" && shadeIn(s.btnAt, p))
}

func shadeIn(r cgRect, p cgPoint) bool {
	return p.X >= r.X && p.X < r.X+r.W && p.Y >= r.Y && p.Y < r.Y+r.H
}

// NewShade 建一扇还没显示的蒙层。click 在点按时调：屏幕坐标，和点的是不是牌子上的按钮。
func NewShade(click func(x, y float64, button bool)) *Shade {
	loadShade()
	s := &Shade{click: click}
	withPool(func() {
		const nonactivating = 1 << 7
		s.win = objc.Send[objc.ID](class("NSPanel").Send(sel("alloc")), sel("initWithContentRect:styleMask:backing:defer:"), cgRect{0, 0, 200, 200}, uint(nonactivating), uint(2), false)
		w := s.win
		w.Send(sel("setReleasedWhenClosed:"), false)
		w.Send(sel("setHidesOnDeactivate:"), false)
		w.Send(sel("setBecomesKeyOnlyIfNeeded:"), true)
		w.Send(sel("setOpaque:"), false)
		w.Send(sel("setBackgroundColor:"), class("NSColor").Send(sel("clearColor")))
		w.Send(sel("setHasShadow:"), false)
		w.Send(sel("setMovable:"), false)
		w.Send(sel("setAnimationBehavior:"), 2) // NSWindowAnimationBehaviorNone
		w.Send(sel("setTitle:"), nsString("Toskr Shade"))
		objc.Send[struct{}](w, sel("setAlphaValue:"), 0.0)
		// 留在显示它时所在的那个桌面（含别的应用的全屏），和它盖着的窗口一起滑走、滑回来；不进调度中心和窗口轮换
		const transient, ignoresCycle, auxiliary = 1 << 3, 1 << 6, 1 << 8
		w.Send(sel("setCollectionBehavior:"), uint(transient|ignoresCycle|auxiliary))

		view := w.Send(sel("contentView"))
		view.Send(sel("setWantsLayer:"), true)
		view.Send(sel("layer")).Send(sel("setMasksToBounds:"), true)
		full := cgRect{0, 0, 200, 200}
		const stretch = 2 | 16 // 宽高跟着窗口
		s.frost = objc.Send[objc.ID](class("NSVisualEffectView").Send(sel("alloc")), sel("initWithFrame:"), full)
		s.frost.Send(sel("setMaterial:"), shadeMaterial)
		s.frost.Send(sel("setBlendingMode:"), 0) // 糊窗口后面的东西
		s.frost.Send(sel("setState:"), 1)        // 本应用不在前台时也照样糊
		s.frost.Send(sel("setWantsLayer:"), true)
		s.frost.Send(sel("setAutoresizingMask:"), uint(stretch))
		view.Send(sel("addSubview:"), s.frost)
		s.mask = class("CAShapeLayer").Send(sel("alloc")).Send(sel("init"))
		s.mask.Send(sel("setFillRule:"), nsString("even-odd"))
		s.frost.Send(sel("layer")).Send(sel("setMask:"), s.mask)

		s.wash = shadeLayerView(s.frost)
		s.plate = shadeLayerView(s.frost)
		s.icon = objc.Send[objc.ID](class("NSImageView").Send(sel("alloc")), sel("initWithFrame:"), cgRect{0, 0, 18, 18})
		img := class("NSImage").Send(sel("imageWithSystemSymbolName:accessibilityDescription:"), nsString("eye.slash"), objc.ID(0))
		if img != 0 {
			cfg := objc.Send[objc.ID](class("NSImageSymbolConfiguration"), sel("configurationWithPointSize:weight:"), 13.0, .23)
			s.icon.Send(sel("setImage:"), img.Send(sel("imageWithSymbolConfiguration:"), cfg))
		}
		s.plate.Send(sel("addSubview:"), s.icon)
		s.title, s.sub = shadeText(s.plate, 13, .23), shadeText(s.plate, 11, 0)
		s.btn = shadeLayerView(s.plate)
		s.btnText = shadeText(s.btn, 12, .23)

		s.hit = objc.Send[objc.ID](class("ToskrShadeHit").Send(sel("alloc")), sel("initWithFrame:"), full)
		s.hit.Send(sel("setAutoresizingMask:"), uint(stretch))
		view.Send(sel("addSubview:"), s.hit)
		shadeViews[s.hit] = s
	})
	return s
}

func shadeLayerView(parent objc.ID) objc.ID {
	v := objc.Send[objc.ID](class("NSView").Send(sel("alloc")), sel("initWithFrame:"), cgRect{0, 0, 10, 10})
	v.Send(sel("setWantsLayer:"), true)
	parent.Send(sel("addSubview:"), v)
	return v
}

func shadeText(parent objc.ID, size, weight float64) objc.ID {
	t := class("NSTextField").Send(sel("labelWithString:"), nsString(""))
	t.Send(sel("setFont:"), objc.Send[objc.ID](class("NSFont"), sel("systemFontOfSize:weight:"), size, weight))
	parent.Send(sel("addSubview:"), t)
	return t
}

// ID 是窗口号。
func (s *Shade) ID() uint32 { return WindowNumber(uintptr(s.win)) }

// SetLook 换牌子上的字和深浅。
func (s *Shade) SetLook(l ShadeLook) {
	if s.look == l {
		return
	}
	s.look = l
	withPool(func() {
		s.win.Send(sel("setAppearance:"), map[bool]objc.ID{false: shadeAqua, true: shadeNight}[l.Dark])
		s.title.Send(sel("setStringValue:"), nsString(l.Title))
		s.sub.Send(sel("setStringValue:"), nsString(l.Sub))
		s.btnText.Send(sel("setStringValue:"), nsString(l.Button))
		s.layout()
	})
}

// SetHot：光标在不在按钮上（蒙层窗口不跟踪鼠标，由调用方按屏幕坐标轮询）。
func (s *Shade) SetHot(x, y float64) {
	hot := s.look.Button != "" && shadeIn(s.btnAt, cgPoint{x - s.r.X, s.r.Y + s.r.H - y})
	if hot != s.hot {
		s.hot = hot
		withPool(s.paint)
	}
}

func shadeInk(r, g, b, a float64) objc.ID {
	return objc.Send[objc.ID](class("NSColor"), sel("colorWithSRGBRed:green:blue:alpha:"), r, g, b, a)
}

func shadeColor(r, g, b, a float64) objc.ID { return shadeInk(r, g, b, a).Send(sel("CGColor")) }

func (s *Shade) paint() {
	// 字和图标用写死的颜色：系统的标签色放在磨砂里会和底下混在一起变淡
	ink, soft := shadeInk(.11, .11, .12, 1), shadeInk(.4, .4, .43, 1)
	plate, line := shadeColor(1, 1, 1, .82), shadeColor(0, 0, 0, .08)
	if s.look.Dark {
		ink, soft = shadeInk(.95, .95, .96, 1), shadeInk(.68, .68, .7, 1)
		plate, line = shadeColor(.17, .17, .18, .82), shadeColor(1, 1, 1, .12)
	}
	wash := shadeColor(.96, .96, .97, .5)
	if s.look.Dark {
		wash = shadeColor(.13, .13, .14, .5)
	}
	s.wash.Send(sel("layer")).Send(sel("setBackgroundColor:"), wash)
	s.title.Send(sel("setTextColor:"), ink)
	s.icon.Send(sel("setContentTintColor:"), ink)
	s.sub.Send(sel("setTextColor:"), soft)
	s.btnText.Send(sel("setTextColor:"), shadeInk(1, 1, 1, 1))
	l := s.plate.Send(sel("layer"))
	l.Send(sel("setBackgroundColor:"), plate)
	l.Send(sel("setBorderColor:"), line)
	objc.Send[struct{}](l, sel("setBorderWidth:"), 1.0)
	alpha := 1.0
	if s.hot {
		alpha = .86
	}
	b := s.btn.Send(sel("layer"))
	b.Send(sel("setBackgroundColor:"), shadeColor(.16, .42, .88, alpha))
	objc.Send[struct{}](b, sel("setCornerRadius:"), 7.0)
}

// layout：牌子摆在正中。单行是一枚胶囊；有第二行或按钮时高一些、圆角小一些。窗口窄到放不下时先去掉第二行，再去掉标题，图标和按钮总在。
func (s *Shade) layout() {
	fit := func(v objc.ID) cgPoint { return objc.Send[cgPoint](v, sel("fittingSize")) } // NSSize 和 NSPoint 都是两个 double
	set := func(v objc.ID, r cgRect) { objc.Send[struct{}](v, sel("setFrame:"), r) }
	set(s.wash, cgRect{0, 0, s.r.W, s.r.H})
	t, sub, btn := fit(s.title), fit(s.sub), fit(s.btnText)
	hasSub, hasBtn := s.look.Sub != "", s.look.Button != ""
	btnW := 0.0
	if hasBtn {
		btnW = math.Ceil(btn.X) + 20
	}
	const icon, gap = 18.0, 7.0
	var h, pad, corner, textW, w float64
	measure := func(title, second bool) bool {
		h, pad, corner = shadePlateH, 13, shadePlateH/2
		if second || hasBtn {
			h, pad, corner = shadeRichH, 14, 14
		}
		textW = 0
		if title {
			textW = t.X
		}
		if second {
			textW = max(textW, sub.X)
		}
		textW = math.Ceil(textW)
		w = pad + icon + pad
		if textW > 0 {
			w += gap + textW
		}
		if hasBtn {
			w += btnW + 2
		}
		return w <= s.r.W-24
	}
	title := true
	if !measure(true, hasSub) {
		if hasSub = false; !measure(true, false) {
			title = false
			measure(false, false)
		}
	}
	x, y := math.Round((s.r.W-w)/2), math.Round((s.r.H-h)/2)
	set(s.plate, cgRect{x, y, w, h})
	objc.Send[struct{}](s.plate.Send(sel("layer")), sel("setCornerRadius:"), corner)
	set(s.icon, cgRect{pad, math.Round((h - icon) / 2), icon, icon})
	s.title.Send(sel("setHidden:"), !title)
	s.sub.Send(sel("setHidden:"), !hasSub)
	s.btn.Send(sel("setHidden:"), !hasBtn)
	tx := pad + icon + gap
	if hasSub {
		set(s.title, cgRect{tx, h/2 - 1, textW, t.Y})
		set(s.sub, cgRect{tx, h/2 - 1 - sub.Y, textW, sub.Y})
	} else {
		set(s.title, cgRect{tx, math.Round((h - t.Y) / 2), textW, t.Y})
	}
	s.btnAt = cgRect{}
	if hasBtn {
		b := cgRect{w - btnW - 10, math.Round((h - 28) / 2), btnW, 28}
		set(s.btn, b)
		set(s.btnText, cgRect{10, math.Round((28 - btn.Y) / 2), btnW - 20, btn.Y})
		s.btnAt = cgRect{x + b.X, y + b.Y, b.W, b.H}
	}
	s.paint()
}

// screenTop：主屏的高（AppKit 坐标以主屏左下角为原点，别处都用左上角）。
func screenTop() float64 {
	screens := class("NSScreen").Send(sel("screens"))
	if objc.Send[uint](screens, sel("count")) == 0 {
		return 0
	}
	return objc.Send[cgRect](screens.Send(sel("objectAtIndex:"), uint(0)), sel("frame")).H
}

// Place：蒙层正好盖住屏幕上的 r。
func (s *Shade) Place(r Rect) {
	if s.r == r {
		return
	}
	size := s.r.W != r.W || s.r.H != r.H
	s.r = r
	withPool(func() {
		f := cgRect{r.X, screenTop() - r.Y - r.H, r.W, r.H}
		if !size {
			objc.Send[struct{}](s.win, sel("setFrameOrigin:"), cgPoint{f.X, f.Y})
			return
		}
		objc.Send[struct{}](s.win, sel("setFrame:display:"), f, true)
		s.still(func() {
			objc.Send[struct{}](s.win.Send(sel("contentView")).Send(sel("layer")), sel("setCornerRadius:"), min(shadeCorner, r.W/2, r.H/2))
			objc.Send[struct{}](s.mask, sel("setFrame:"), cgRect{0, 0, r.W, r.H})
			s.setPath(0, 0, 0)
		})
		s.layout()
	})
}

// Order：排到窗口 other 的正上方（above）或正下方，并显示出来；level 是 other 所在的层。
func (s *Shade) Order(level int, above bool, other uint32) {
	SetWindowLevel(uintptr(s.win), level)
	OrderWindow(uintptr(s.win), above, other)
}

// still：里面改的图层属性不带默认动画。
func (s *Shade) still(fn func()) {
	tx := class("CATransaction")
	tx.Send(sel("begin"))
	tx.Send(sel("setDisableActions:"), true)
	fn()
	tx.Send(sel("commit"))
}

// path：一大块矩形减去圆心 (x, y)、半径 rad 的圆（左下角原点）；矩形大到圆怎么变都在里面。两条路径的点数总是一样，圆才能一路变大。调用方释放。
func (s *Shade) path(x, y, rad float64) uintptr {
	p := cgPathCreateMutable()
	out := math.Hypot(s.r.W, s.r.H) + 8
	cgPathAddRect(p, 0, cgRect{-out, -out, s.r.W + 2*out, s.r.H + 2*out})
	rad = max(rad, .01)
	cgPathAddEllipseInRect(p, 0, cgRect{x - rad, y - rad, 2 * rad, 2 * rad})
	return p
}

func (s *Shade) setPath(x, y, rad float64) {
	p := s.path(x, y, rad)
	s.mask.Send(sel("setPath:"), p)
	CFRelease(p)
}

// Cover：盖上，fade 秒淡入（0 = 立刻）。显示、排前后由调用方先做（Order）。
func (s *Shade) Cover(fade float64) {
	withPool(func() {
		if fade > 0 {
			s.alpha(0, 0)
		}
		s.mask.Send(sel("removeAllAnimations"))
		s.still(func() { s.setPath(0, 0, 0) })
		s.win.Send(sel("setIgnoresMouseEvents:"), false)
		s.alpha(1, fade)
	})
}

// Here：蒙层是不是在用户此刻看着的桌面上。
func (s *Shade) Here() bool { return WindowOnActiveSpace(uintptr(s.win)) }

// Wipe：从屏幕上的 (x, y) 圆形擦开，sec 秒擦完；一开始就不再挡鼠标。擦完由调用方 Hide。
func (s *Shade) Wipe(x, y, sec float64) {
	x, y = x-s.r.X, s.r.Y+s.r.H-y
	far := 0.0
	for _, c := range [4][2]float64{{0, 0}, {s.r.W, 0}, {0, s.r.H}, {s.r.W, s.r.H}} {
		far = max(far, math.Hypot(c[0]-x, c[1]-y))
	}
	withPool(func() {
		s.win.Send(sel("setIgnoresMouseEvents:"), true)
		from, to := s.path(x, y, 0), s.path(x, y, far+2)
		defer CFRelease(from)
		defer CFRelease(to)
		an := class("CABasicAnimation").Send(sel("animationWithKeyPath:"), nsString("path"))
		an.Send(sel("setFromValue:"), from)
		an.Send(sel("setToValue:"), to)
		objc.Send[struct{}](an, sel("setDuration:"), sec)
		an.Send(sel("setTimingFunction:"), objc.Send[objc.ID](class("CAMediaTimingFunction"), sel("functionWithControlPoints::::"), float32(.3), float32(.7), float32(.2), float32(1)))
		s.still(func() { s.mask.Send(sel("setPath:"), to) })
		s.mask.Send(sel("addAnimation:forKey:"), an, nsString("wipe"))
	})
}

// Fade：淡掉，一开始就不再挡鼠标。淡完由调用方 Hide。
func (s *Shade) Fade(sec float64) {
	withPool(func() {
		s.win.Send(sel("setIgnoresMouseEvents:"), true)
		s.alpha(0, sec)
	})
}

func (s *Shade) alpha(to, sec float64) {
	nc := class("NSAnimationContext") // 立刻生效的也走一遍：时长 0 的动画才能顶掉还没走完的那次
	nc.Send(sel("beginGrouping"))
	objc.Send[struct{}](nc.Send(sel("currentContext")), sel("setDuration:"), sec)
	objc.Send[struct{}](s.win.Send(sel("animator")), sel("setAlphaValue:"), to)
	nc.Send(sel("endGrouping"))
	if sec <= 0 {
		objc.Send[struct{}](s.win, sel("setAlphaValue:"), to)
	}
}

// Hide：从屏上拿掉；下次 Order 再出来时从全透明开始淡入。
func (s *Shade) Hide() {
	withPool(func() {
		s.win.Send(sel("orderOut:"), objc.ID(0))
		s.alpha(0, 0)
	})
}

// Close：销毁。
func (s *Shade) Close() {
	if s.win == 0 {
		return
	}
	withPool(func() {
		delete(shadeViews, s.hit)
		s.win.Send(sel("orderOut:"), objc.ID(0))
		s.win.Send(sel("close"))
		s.mask.Send(sel("release"))
		s.win.Send(sel("release"))
		s.win = 0
	})
	runtime.KeepAlive(s)
}
