package main

import (
	"time"

	"github.com/egoist/mygo"
	"github.com/egoist/mygo/ui"
)

// 左栏顶上一枚「视图」按钮：点了照旧开关窗口总览；指针停上去，右边展开「总览 | 焦点」分段条（用户 2026-12-16：两枚按钮合成一枚）。
// 分段条落在舞台的洞上：开着时它的矩形加进外框接鼠标的区域，关掉时立即撤回——漏撤会在用户窗口上留一块点不动的地方。
// 开关按 fuseCursor 轮询（fuseTick），不靠界面的悬停：指针进到洞里外框收不到新一帧。
type fuseViewMenu struct {
	y, half       int // 按钮中心、上下各算多高（外框局部坐标）
	since, leftAt time.Time
	rect          mygo.Rectangle // 展开后的分段条；宽 0 = 还在等指针停够
}

const (
	fuseViewMenuDwell = 180 * time.Millisecond // 指针停这么久才展开：路过不弹
	fuseViewMenuGrace = 150 * time.Millisecond // 移出后再等这么久才收：从按钮斜着划到分段条，中途短暂出界不收
	fuseViewMenuH     = 32
)

// fuseViewMenuW：分段条宽，两段等宽，按最长的那段文字留够。
func fuseViewMenuW() int {
	if langEN.Load() {
		return 192
	}
	return 140
}

func (f *fusion) viewMenuShown() bool { return f.viewMenu != nil && f.viewMenu.rect.Width > 0 }

func (f *fusion) closeViewMenu() {
	if m := f.viewMenu; m != nil {
		f.viewMenu = nil
		if m.rect.Width > 0 {
			f.previewRegion()
		}
	}
}

// fuseCanViewMenu：能不能展开分段条——和左栏悬停预览同一组忙碌闸门，外加拖着左栏图标、介绍开着。
func (a *app) fuseCanViewMenu(f *fusion) bool {
	return a.fuseRailHoverFree(f) && f.railDrag == nil && !f.tourShown()
}

func (m *fuseViewMenu) contains(f *fusion) bool {
	pt := fuseCursor()
	x, y := pt.X-f.frame.X, pt.Y-f.frame.Y
	if r := m.rect; r.Width > 0 && x >= r.X && x < r.X+r.Width && y >= r.Y && y < r.Y+r.Height {
		return true
	}
	// 按钮那一格横跨整条左栏、伸到分段条起点：中间没有缝
	return x >= fuseEdgeOut && x < fuseRailW+6 && y >= m.y-m.half && y < m.y+m.half
}

// fuseViewMenuTick：fuseTick 每拍调（有 f.viewMenu 时）。
func (a *app) fuseViewMenuTick(f *fusion) {
	m := f.viewMenu
	if !a.fuseCanViewMenu(f) {
		f.closeViewMenu()
		return
	}
	now := fuseNow()
	if !m.contains(f) {
		if m.rect.Width > 0 && m.leftAt.IsZero() {
			m.leftAt = now
			return
		}
		if m.rect.Width == 0 || now.Sub(m.leftAt) >= fuseViewMenuGrace {
			f.closeViewMenu()
			a.fuseRepaint()
		}
		return
	}
	m.leftAt = time.Time{}
	if m.rect.Width > 0 || fuseMouseDown() || now.Sub(m.since) < fuseViewMenuDwell {
		return
	}
	f.closePreview()
	w := min(fuseViewMenuW(), f.frame.Width-fuseRailW-12)
	if w <= 0 {
		return
	}
	m.rect = mygo.Rectangle{X: fuseRailW + 4, Y: max(fusePad, m.y-fuseViewMenuH/2), Width: w, Height: fuseViewMenuH}
	f.previewRegion()
	a.fuseRepaint()
}

// fuseViewChoice：分段条里选过哪一项。按钮显示它的图标，直接点 = 再做一次它。
type fuseViewChoice uint8

const (
	fuseViewNone     fuseViewChoice = iota // 还没选过：通用「布局」图标，点了开总览
	fuseViewOverview                       // 总览
	fuseViewFocus                          // 焦点（点了开关焦点模式）
)

// fuseViewButton：左栏顶上的合并按钮。悬停展开分段条选；直接点做上次选的那项（总览开着时点了是收起总览）。
// 图标跟着选的走，那项正开着时铺选中底。键盘可聚焦，总览收起时焦点回到它。
// 不挂文字提示：悬停弹的是分段条（同一个位置、自己带字）；提示若随分段条能不能开而挂上 / 摘掉，总览开着时会冒出来、吃掉关总览的 Esc。
func (a *app) fuseViewButton(c *ui.Context, k tokens, f *fusion, ink fuseInk, size, y, gap float32) (overview, focus, keyFocus bool) {
	icon, on, label := "layout-dashboard", false, trAs("窗口总览", "Window overview")
	switch {
	case f.overview != nil:
		icon, on = "window-overview", true
	case a.fuseViewPick == fuseViewFocus:
		icon, on, label = a.fuseFocusIcon(f), f.focus != nil, trAs("开关焦点模式", "Toggle focus mode")
	case a.fuseViewPick == fuseViewOverview:
		icon = "window-overview"
	}
	b := ui.Box(c).Size(size, size).Radius(rr(8)).Center().Role(ui.RoleButton).Label(label)
	b.Focusable()
	keyFocus = b.FocusVisible()
	if f.overviewReturn {
		b.Focus(ui.FocusOptions{PreventScroll: true})
		f.overviewReturn = false
	}
	if a.fuseCanViewMenu(f) && b.Hovered() && !b.Pressed() && f.viewMenu == nil {
		f.viewMenu = &fuseViewMenu{y: int(y), half: int(size+gap) / 2, since: fuseNow()}
	}
	if col, ok := k.th.IconFace(b, ink.muted, ink.fg, on); ok {
		b.Children(func() { licon(c, icon, 15, col) })
	} else {
		bg, fg := ui.Transparent, ink.muted
		switch {
		case on:
			bg, fg = ink.sel, ink.fg
		case b.Hovered() || f.viewMenuShown():
			bg, fg = ink.track, ink.fg
		}
		fadeColor(b, "bg", bg, tweenControl)
		if !reduceMotion(c) {
			b.AnimatePose(ui.Pose{Scale: pressScale(b.Pressed(), 0.94)}, tweenControl)
		}
		b.Children(func() { licon(c, icon, 15, fg) })
	}
	if b.Clicked() {
		focus = f.overview == nil && a.fuseViewPick == fuseViewFocus
		overview = !focus
	}
	return overview, focus, keyFocus
}

// fuseViewMenuView：分段条（浮层层，压在焦点侧栏、悬停预览之上）。返回点了「总览」「焦点」。
func (a *app) fuseViewMenuView(c *ui.Context, k tokens, f *fusion) (overview, focus bool) {
	ui.Overlay(c, func() {
		m := f.viewMenu
		if m == nil || m.rect.Width == 0 {
			return
		}
		r, accent := m.rect, stok(c).primary
		segment := func(key, icon, name, label string, on bool) bool {
			s := ui.Row(c).Key(key).Grow(1).Basis(0).FillHeight().Center().Gap(5).Radius(rr(7)).Role(ui.RoleButton).Label(label)
			fg, bg := k.muted, ui.Transparent
			switch {
			case on:
				fg, bg = accent, accent.Alpha(.14)
			case s.Hovered():
				fg, bg = k.fg, k.track
			}
			fadeColor(s, "bg", bg, tweenControl)
			if !reduceMotion(c) {
				s.AnimatePose(ui.Pose{Scale: pressScale(s.Pressed(), 0.96)}, tweenControl)
			}
			s.Children(func() {
				licon(c, icon, 14, fg)
				text(c, name, 12, 16, 500, fg).SingleLine()
			})
			return s.Clicked()
		}
		ui.Row(c).Absolute().Left(float32(r.X)).Top(float32(r.Y)).Size(float32(r.Width), float32(r.Height)).Padding(3).Gap(2).
			Background(k.card).Radius(rr(10)).Border(1, k.floatBorder).Shadow(0, 8, 24, -4, k.floatShadowB).Shadow(0, 2, 6, 0, k.floatShadowA).
			Key("fuse-view-menu").Transition(fuseFadeTr(c, ui.Motion{Opacity: 0, X: -6})).Children(func() {
			overview = segment("fuse-view-overview", "window-overview", trAs("总览", "Overview"), trAs("打开窗口总览", "Open window overview"), false)
			focusLabel := fuseFocusTip(f)
			if f.focus != nil {
				focusLabel = trAs("关闭焦点模式", "Turn off focus mode")
			}
			focus = segment("fuse-view-focus", a.fuseFocusIcon(f), trAs("焦点", "Focus"), focusLabel, f.focus != nil)
		})
	})
	return
}
