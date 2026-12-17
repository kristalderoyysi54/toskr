package main

import (
	"time"

	"github.com/egoist/mygo/ui"
)

// 动效常量逐条照抄 Tauri：src/lib/motion.ts（motion 弹簧 / 补间）与 index.css 的 --duration-* / --ease-*，
// 以及 Tailwind v4 的默认过渡（150ms cubic-bezier(0.4,0,0.2,1)）。motion 的 easeIn / easeInOut 是三次贝塞尔，
// 与 mygo 自带的同名三次多项式不同，这里一律用 CubicBezier 精确复现。
var (
	easeStandard = ui.CubicBezier(0.2, 0.9, 0.3, 1)   // --ease-standard / tweenMenu / tweenOverlay / tweenValue
	easePop      = ui.CubicBezier(0.2, 0.9, 0.3, 1.2) // --ease-pop（开关滑块，带回弹）
	easeTw       = ui.CubicBezier(0.4, 0, 0.2, 1)     // Tailwind 默认 transition
	easePulse    = ui.CubicBezier(0.4, 0, 0.6, 1)     // Tailwind animate-pulse
	easeMIn      = ui.CubicBezier(0.42, 0, 1, 1)      // motion "easeIn"
	easeMInOut   = ui.CubicBezier(0.42, 0, 0.58, 1)   // motion "easeInOut"（只给 duration 的补间默认值）
	easeMOut     = ui.CubicBezier(0, 0, 0.58, 1)      // motion "easeOut" = CSS ease-out（捕获闪烁）
	easeCSS      = ui.CubicBezier(0.25, 0.1, 0.25, 1) // CSS ease（tw-animate-css 默认、dnd-kit）
	easeExpand   = ui.CubicBezier(0.32, 0.72, 0, 1)   // 界面连续性规范：展开 / 收起的快起慢收
	easeZoom     = ui.CubicBezier(0.2, 0, 0, 1)       // 融合窗口总览缩放：起步柔、后段长滑行，不像 easeExpand 一出手就冲

	springSnappy  = ui.Animation{Spring: ui.SpringOptions{Stiffness: 480, Damping: 40}}             // 面板显隐、换页、详情正文
	springControl = ui.Animation{Spring: ui.SpringOptions{Stiffness: 600, Damping: 42, Mass: 0.65}} // 页签胶囊、分段滑块、下划线
	springModal   = ui.Animation{Spring: ui.SpringOptions{Stiffness: 500, Damping: 38}}             // 预览、更新弹窗

	tweenExit    = tw(140, easeMIn)      // 面板收起
	tweenFade    = tw(120, easeMInOut)   // 秘文遮罩
	tweenMenu    = tw(120, easeStandard) // HUD 关闭、任务展开、秘文淡出
	tweenOverlay = tw(160, easeStandard) // HUD 进入、浮层（--duration-overlay）
	tweenControl = tw(100, easeTw)       // duration-(--duration-control) 的颜色 / 透明度
	tweenTw      = tw(150, easeTw)       // Tailwind 默认 transition
	tweenKnob    = tw(180, easePop)      // 开关滑块
	tweenSlow    = tw(280, easeStandard) // --duration-slow 280ms（笔记分组侧栏展开收起）
	tweenExpand  = tw(260, easeExpand)   // 控件长出弹层 / 菜单（规范：桌面端取手机 350–500ms 的三分之二）
)

func tw(ms int, e ui.Easing) ui.Animation {
	return ui.Animation{Duration: time.Duration(ms) * time.Millisecond, Ease: e}
}

// fadeColor 让元素的底色按 a 过渡（CSS transition-colors）；key 区分同一元素上的多个颜色。
func fadeColor(e ui.Element, key string, to ui.Color, a ui.Animation) ui.Element {
	return e.Background(e.AnimateColor(key, to, a))
}

// Shared-layout 指示器（motion layoutId）的身份：同一 id 的元素在两帧间换了位置时从旧位置滑过去。
type layoutID struct{ name string }

// pressScale：按下时的 active:scale-[…]。
func pressScale(pressed bool, s float32) float32 {
	if pressed {
		return s
	}
	return 1
}

// pressY：Button 的 active:translate-y-[0.5px]。
func pressY(pressed bool) float32 {
	if pressed {
		return 0.5
	}
	return 0
}

// mixColor 在 a、b 之间按 t 线性插值（sRGB 分量）。
func mixColor(a, b ui.Color, t float32) ui.Color {
	l := func(x, y uint8) uint8 { return uint8(float32(x) + (float32(y)-float32(x))*t + 0.5) }
	return ui.RGBA(l(a.R, b.R), l(a.G, b.G), l(a.B, b.B), float32(l(a.A, b.A))/255)
}

// overThumb 画压在共享布局滑块之上的标签：mygo 的绝对定位元素总在流内兄弟之上，
// 所以流内只放一份不可见的占位撑开尺寸，可见的一份绝对定位、排在滑块之后。
func overThumb(c *ui.Context, content func()) {
	ui.Box(c).Invisible().Children(content)
	ui.Box(c).Absolute().Top(0).Left(0).Right(0).Bottom(0).Center().Children(content)
}

// swapView 给「同一位置换内容」的容器（子页签、筛选、视图切换、设置页）加进场：新内容从切换方向 10pt 外横移淡入
// （180ms ease-standard），旧内容直接让位——旧版旧内容原地淡出，与新内容叠在一起成重影（用户 2026-11-09 定为
// 剪贴视图切换同款）；减弱动效时 mygo 只保留淡入。容器内不要放切换器本身，否则滑块的共享布局动画会被一起重挂打断。
// Tauri 只有顶层页签有 PageSlide、其余瞬切；用户 2026-11-06 要求所有切换统一带过渡。
func (a *app) swapView(e ui.Element, group string, idx int) ui.Element {
	return e.Key(group + "-" + itoa(idx)).Transition(a.swapTransition(group, idx))
}

func (a *app) swapTransition(group string, idx int) ui.ElementTransition {
	if a.swapIdx == nil {
		a.swapIdx = map[string]int{}
	}
	dx := float32(0)
	if prev, ok := a.swapIdx[group]; ok && prev != idx {
		dx = 10 * sign(idx-prev)
	}
	a.swapIdx[group] = idx
	return ui.ElementTransition{Duration: 180 * time.Millisecond, Ease: easeStandard, Colors: true, Enter: &ui.Motion{X: dx}}
}

// foldTransition：分组折叠 / 展开时内容沿纵向收拢并淡出、展开时反向（200ms ease-standard）；减弱动效时只淡入淡出。
var foldTransition = ui.ElementTransition{Duration: 200 * time.Millisecond, Ease: easeStandard, Colors: true,
	Enter: &ui.Motion{Collapse: true}, Exit: &ui.Motion{Collapse: true}}

// reduceMotionPref：设置 → 「减弱动态效果」总开关（reload 时从设置同步）。
var reduceMotionPref bool

// reduceMotion：本帧按「减弱动态效果」画——应用里的总开关或系统的同名设置。各处自绘动效（跑马灯、呼吸、轮播）读它。
func reduceMotion(c *ui.Context) bool { return reduceMotionPref || c.Preferences().ReduceMotion }

// motionGate：总开关开着时，本帧所有补间 / 弹簧 / 进出场过渡直接到位（加载转圈这类循环动画照常）。每个窗口每帧取配色时调用。
func motionGate(c *ui.Context) {
	if reduceMotionPref {
		c.DisableAnimations()
	}
}

// foldSlide：分组展开时框里的内容从区头下面向下滑出并淡入、折叠时反向（外层裁切窗用 foldTransition 同步放开高度）。
var foldSlide = ui.ElementTransition{Duration: 200 * time.Millisecond, Ease: easeStandard, Colors: true,
	Enter: &ui.Motion{Y: -14}, Exit: &ui.Motion{Y: -14}}

// foldFolder：分组头的小文件夹（用户 2026-11-18：代替折叠箭头）。合上 = 带浅底的文件夹，展开 = 打开的文件夹；
// 两个图标叠放，切换时一个弹出一个缩回（springControl），不是瞬切。
// peek：卡片正拖在合上的分组头上——文件夹先打开并放大一点，表示松手会放进去。
func foldFolder(c *ui.Context, collapsed, peek bool, size float32, col ui.Color) {
	collapsed = collapsed && !peek
	ui.Box(c).Size(size, size).Key("fold-folder").Children(func() {
		layer := func(key string, show bool, tilt float32, draw func()) {
			b := ui.Box(c).Absolute().Left(0).Top(0).Size(size, size).Center().PassThrough().Key(key).TransformOrigin(0.5, 1)
			pose := ui.Pose{Scale: 0.7, Rotate: tilt}
			if show {
				pose = ui.Pose{Scale: map[bool]float32{true: 1.2, false: 1}[peek]}
			}
			b.AnimatePose(pose, springControl)
			b.Opacity(b.AnimateTo("op", map[bool]float32{true: 1}[show], tweenControl))
			b.Children(draw)
		}
		layer("shut", collapsed, 8, func() {
			liconFilled(c, "folder", size, col.Alpha(0.22)).Absolute().Left(0).Top(0)
			licon(c, "folder", size, col)
		})
		layer("open", !collapsed, -8, func() { licon(c, "folder-open", size, col) })
	})
}

func foldChevronSized(c *ui.Context, collapsed bool, size float32, col ui.Color) {
	rot := float32(0)
	if collapsed {
		rot = -90
	}
	ic := ui.Box(c).Size(size, size).Center()
	ic.AnimatePose(ui.Pose{Rotate: rot}, springControl).Children(func() { licon(c, "chevron-down", size, col) })
}

// rowFollow：列表里跟着别的行增删一起平移的块（分组槽、「已完成」行），与 rowTransition 同一弹簧，步调一致。
var rowFollow = ui.ElementTransition{Animation: &springSnappy, Position: true}

// rowTransition：列表行的连续过渡（界面连续性规范模式 h）：增删、排序、换组、搜索过滤时，每行从旧坐标移到新坐标、
// 其余行平移腾位；换到别的分组 / 收件箱抽屉的行按卡片 ID 配对（Match），从原位置移过去，不是消失再出现。
// scope 区分页面（笔记页 / 剪贴页同一张卡各算各的，换页时不互相配对）。
// 进出场只给视口内的行（a.rowInView）：新出现的行在让位过半后淡入，删掉 / 滤掉的行原地淡出（快起慢收，前三成基本褪完）；
// 窗口化在视口外 600pt 处构建 / 回收的行不做进出场，免得滚动时白造残影。只动 transform 与透明度，不动布局高度。
func (a *app) rowTransition(scope, id string) ui.ElementTransition {
	inView := a.rowInView
	a.rowInView = false
	t := ui.ElementTransition{Animation: &springSnappy, Position: true, Match: layoutID{"row-" + scope + "-" + id}}
	if scope == "clip" && (a.clipSwapLive || a.clipNextArmed) {
		t.Match = nil // 换视图：行跟着自己的分段整体滑入，不各自从旧视图的位置飞过来
	}
	if s, pid, ok := a.pfSheetSrc(); ok && s == scope && pid == id {
		t.Match = nil // 预检对话框正从这一行长出来（pfSheetTransition）：配对身份让给对话框，免得同帧争用
		a.rowsSeen.yielded = scope + "/" + id
	}
	seen := a.rowsSeen.mark(scope+"/"+id, 1) > 0
	if !inView {
		return t
	}
	t.Exit = &ui.Motion{Scale: 0.98}
	if !seen {
		t.Animation, t.Enter = &springRowIn, &ui.Motion{Scale: 0.98}
	}
	return t
}

// rowMove：rowTransition 去掉跨容器配对（Match）。用于切筛选 / 分段会整列换内容的列表（消息、秘文、账单、横栏瓷砖）：
// 换筛选时整列按 swapTransition 滑入，卡片不能各自从旧筛选里的位置飞过来；同一列里的增删平移照常。
func (a *app) rowMove(scope, id string) ui.ElementTransition {
	t := a.rowTransition(scope, id)
	t.Match = nil
	return t
}

// springRowIn：新行等其余行让位走过一半（springSnappy 约 290ms 走完）再淡入。
var springRowIn = ui.Animation{Spring: springSnappy.Spring, Delay: 110 * time.Millisecond}

// tileTransition：方格墙瓷砖（模式 h 的网格版）：同一行里横向平移；插入 / 删除让瓷砖换行时，不斜穿网格——
// 从原行末尾向外滑出、从新一行开头滑进（删除时反过来：从行首滑出、从上一行末尾滑进）。
// 退场方向在上一帧就得定：末列的瓷砖离开多半是被挤到下一行（向右滑出），首列的多半是补到上一行（向左），中间的是被删（原地淡出）。
func (a *app) tileTransition(id string, row, col, cols int, step float32) ui.ElementTransition {
	inView := a.rowInView
	a.rowInView = false
	t := ui.ElementTransition{Animation: &springSnappy, Position: true}
	prev := a.rowsSeen.mark("tile/"+id, row+1) - 1
	if !inView {
		return t
	}
	switch {
	case cols > 1 && col == cols-1:
		t.Exit = &ui.Motion{X: step}
	case cols > 1 && col == 0:
		t.Exit = &ui.Motion{X: -step}
	default:
		t.Exit = &ui.Motion{Scale: 0.96}
	}
	switch {
	case prev < 0: // 新来的
		t.Animation, t.Enter = &springRowIn, &ui.Motion{Scale: 0.96}
	case prev < row: // 从上一行被挤下来：从行首左侧滑进
		t.Enter = &ui.Motion{X: -step}
	case prev > row: // 从下一行补上来：从行尾右侧滑进
		t.Enter = &ui.Motion{X: step}
	}
	return t
}

// rowSeen 记上一帧与本帧构建过的行 ID 及其所在的行号（+1；0 = 没构建）；主面板每帧开头 next 换代。
// yielded 是本帧把配对身份让给预检对话框的行。
type rowSeen struct {
	prev, cur map[string]int
	yielded   string
}

func (s *rowSeen) next() { s.prev, s.cur, s.yielded = s.cur, map[string]int{}, "" }

// mark 记下本帧在 slot（≥1）构建了 id，返回它上一帧的 slot（0 = 上一帧没构建）。
func (s *rowSeen) mark(id string, slot int) int {
	if s.cur == nil {
		s.cur = map[string]int{}
	}
	s.cur[id] = slot
	return s.prev[id]
}

// staggerIn：展开类过渡里内容的淡入进度——面板走过一半（span/2）后，第 i 条再晚 25ms 起、120ms 淡满（模式 f）。
// 减弱动态效果时不错开，整体 150ms 淡入。没走完时要下一帧。
func staggerIn(c *ui.Context, openedAt time.Time, i int, span time.Duration) float32 {
	if reduceMotionPref {
		return 1
	}
	start, fade := span/2+time.Duration(i)*25*time.Millisecond, 120*time.Millisecond
	if reduceMotion(c) {
		start, fade = 0, 150*time.Millisecond
	}
	v := float32(c.Now().Sub(openedAt)-start) / float32(fade)
	if v >= 1 {
		return 1
	}
	c.AnimationFrame()
	return max(v, 0)
}

// thumbRun：一组页签的选中胶囊这一次的移动（stretchThumb）。from / to 是窗口坐标里的起止框。
type thumbRun struct {
	sel      int
	from, to ui.Rect
	at       time.Time
}

// thumbSpan：胶囊移动时长（规范：选中胶囊手机 400–450ms，桌面取三分之二）。
const thumbSpan = 280 * time.Millisecond

// edges 返回 now 时胶囊的左右缘与高度压缩比例，done = 已到位。前缘（朝移动方向的一边）先走、后缘晚 20% 起步跟上，
// 途中胶囊被拉长，拉得最长时高度压到 85%，到位恢复。
func (r *thumbRun) edges(now time.Time) (left, right, squeeze float32, done bool) {
	p := float32(now.Sub(r.at)) / float32(thumbSpan)
	if p >= 1 || r.from == r.to {
		return r.to.X, r.to.X + r.to.W, 0, true
	}
	clamp := func(v float32) float32 { return min(max(v, 0), 1) }
	lead, trail := easeExpand(clamp(p/0.8)), easeExpand(clamp((p-0.2)/0.8))
	lk, rk := trail, lead
	if r.to.X < r.from.X { // 往左走：左缘是前缘
		lk, rk = lead, trail
	}
	left = r.from.X + (r.to.X-r.from.X)*lk
	right = r.from.X + r.from.W + (r.to.X+r.to.W-r.from.X-r.from.W)*rk
	return left, right, 0.15 * clamp((lead-trail)/0.45), false
}

// stretchThumb：共享选中胶囊（连续性规范模式 g）——在选中的页签 tab 里（tab.Children 内调用）画一块绝对定位的胶囊，
// 换选中时从旧页签的位置出发，前缘先走、后缘跟进、途中伸长并压扁一点，到位恢复；途中再换选中从当前帧接着走。
// inset 是胶囊相对页签框的四边内缩；返回胶囊元素给调用方上色。
func (a *app) stretchThumb(c *ui.Context, group string, sel int, tab ui.Element, inset float32) ui.Element {
	l, r, dy := a.thumbEdges(c, group, sel, tab)
	return ui.Box(c).Absolute().Left(inset + l).Right(inset + r).Top(inset + dy).Bottom(inset + dy).PassThrough()
}

// thumbEdges：胶囊此刻相对选中页签框左右缘的偏移（正数向内）与上下各压进去多少（见 stretchThumb）。
func (a *app) thumbEdges(c *ui.Context, group string, sel int, tab ui.Element) (left, right, dy float32) {
	if a.tabThumbs == nil {
		a.tabThumbs = map[string]*thumbRun{}
	}
	return thumbEdgesIn(c, a.tabThumbs, group, sel, tab)
}

// segThumbs：设置窗等不经 app 的分段控件（segmented）的胶囊移动，按选项组区分。
var segThumbs = map[string]*thumbRun{}

func thumbEdgesIn(c *ui.Context, runs map[string]*thumbRun, group string, sel int, tab ui.Element) (left, right, dy float32) {
	to := tab.LayoutBounds()
	now := c.Now()
	r := runs[group]
	switch {
	case r == nil || to.W <= 0:
		r = &thumbRun{sel: sel, from: to, to: to, at: now}
		runs[group] = r
	case r.sel != sel:
		l, rt, _, _ := r.edges(now)
		r.from = ui.Rect{X: l, Y: r.to.Y, W: rt - l, H: r.to.H}
		r.sel, r.at = sel, now
	}
	r.to = to
	if reduceMotion(c) {
		r.from = to
	}
	l, rt, sq, done := r.edges(now)
	if !done {
		c.AnimationFrame()
	}
	return l - to.X, to.X + to.W - rt, to.H * sq / 2
}
