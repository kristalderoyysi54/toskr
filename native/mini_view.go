package main

import (
	"fmt"
	"strings"
	"time"

	"github.com/egoist/mygo"
	"github.com/egoist/mygo/ui"

	"github.com/toskr/native/internal/macos"
	"github.com/toskr/native/internal/shot"
)

// 小窗的界面：画面铺满，鼠标移上来才出现按钮——上面是应用名和 ✕，下面是主窗口、全屏、四个半屏、缩小 / 放大、更多。
// 拖画面移动，拖边缘和四角改大小，双击回去（miniHome），右键同「更多」。压在画面上的一律黑底白字，不跟配色走。

const (
	miniCorner = 12
	miniEdge   = 6  // 按钮离小窗边的距离；也是四边缩放把手的厚度
	miniBtn    = 26 // 图标按钮的边长
	miniGrip   = 14 // 四角缩放把手的边长
)

// miniOpenWin：给小窗开窗（测试替换）。在 init 里赋值：界面一路引用回打开小窗的函数，写在声明里是初始化环。
var miniOpenWin func(a *app, m *miniWin)

func init() {
	miniOpenWin = (*app).miniWindow
	en["收成小窗"] = "Shrink to mini window"
}

func (a *app) miniWindow(m *miniWin) {
	m.win = mygo.NewWindow(mygo.WindowOptions{
		Title: "Toskr Mini", Panel: true, Hidden: true, Frameless: true, AlwaysOnTop: true,
		DisableMove: true, DisableResize: true, CornerRadius: miniCorner, BackgroundColor: "#000000",
		X: m.box.X, Y: m.box.Y, Width: m.box.Width, Height: m.box.Height,
		Content: ui.View(func(c *ui.Context) { a.miniView(c, m) }),
	})
	m.frame = m.win
	m.win.SetBounds(m.box)
	m.win.SetVisibleOnAllWorkspaces(true)
	macos.NeverKey(m.win.NativeHandle())    // 点按钮、拖动都不拿走用户正在打字的窗口的键盘
	macos.HoverAlways(m.win.NativeHandle()) // Toskr 不在前台时也有悬停
	m.win.ShowInactive()
}

// miniAction：⌘K、托盘和面板菜单里这一项写什么（按下去是 miniToggle）。写明收的是哪扇，免得以为是把面板收小。
func (a *app) miniAction() string {
	if a.mini != nil {
		if a.miniHome(a.mini) == miniFuse {
			return trAs("小窗回到融合", "Return mini window to Fusion")
		}
		return trAs("小窗回主窗口", "Restore mini window")
	}
	return trAs("把前面的窗口收成小窗", "Shrink front window")
}

func miniName(to miniTo) string {
	return [...]string{
		miniMain: trAs("主窗口", "Restore"), miniFull: trAs("全屏", "Full Screen"),
		miniLeft: trAs("左半屏", "Left Half"), miniRight: trAs("右半屏", "Right Half"),
		miniTop: trAs("上半屏", "Top Half"), miniBottom: trAs("下半屏", "Bottom Half"),
		miniPop: trAs("弹出为独立窗口", "Pop Out as Window"), miniFuse: trAs("回到融合", "Return to Fusion"),
	}[to]
}

func miniSpotName(spot string) string {
	return map[string]string{
		miniTL: trAs("左上角", "Top Left"), miniT: trAs("顶部居中", "Top Center"), miniTR: trAs("右上角", "Top Right"),
		miniL: trAs("左侧居中", "Middle Left"), miniR: trAs("右侧居中", "Middle Right"),
		miniBL: trAs("左下角", "Bottom Left"), miniB: trAs("底部居中", "Bottom Center"), miniBR: trAs("右下角", "Bottom Right"),
	}[spot]
}

func (a *app) miniView(c *ui.Context, m *miniWin) {
	motionGate(c)
	m.still = reduceMotion(c)
	c.Root().Background(colBlack)
	root := ui.Box(c).Fill().Key("mini")
	over := root.Hovered()
	if over {
		a.miniScout() // 「换一个窗口」的菜单打开前先把窗口列好
	}
	bars := root.Animate("bars", map[bool]float32{true: 1}[over || m.drag.edge != ""], 120*time.Millisecond)
	root.Children(func() {
		layer := func() ui.Element { return ui.Box(c).Absolute().Left(0).Top(0).Fill() }
		if !m.veil.on {
			// 四边各多画一点：宽高取整后比例差的那半点、真窗口更大的圆角，都不露出底色
			ui.Image(c, m.pic).Absolute().Left(-1.5).Top(-1.5).Right(-1.5).Bottom(-1.5).Fit(ui.Cover).PassThrough()
		}
		cur := ui.CursorGrab
		if m.drag.edge == "move" {
			cur = ui.CursorGrabbing
		}
		layer().Background(colBlack.Alpha(.18 * bars)).PassThrough() // 画面多亮，按钮都看得清
		layer().Key("mini-drag").Cursor(cur).HandleInput(a.miniDrag(m, "move")).ContextMenu(func(menu *ui.Menu) { a.miniMenu(menu, m) })
		switch {
		case m.veil.on: // 私密名单里的应用：同蒙上的窗口一样，鼠标停一会儿揭开
			layer().Background(gray(.2, 1)).Center().PassThrough().Children(func() { licon(c, "eye-off", 22, colWhite.Alpha(.6)).PassThrough() })
		case m.away != "":
			layer().Background(colBlack.Alpha(.5)).PassThrough()
			miniNote(c, m.away)
		}
		a.miniGrips(c, m) // 压在按钮下面：四角的把手和 ✕、「主窗口」叠着的那点归按钮
		a.miniTopBar(c, m, bars)
		a.miniBottomBar(c, m, bars)
		if s := m.dragLabel(); s != "" {
			miniNote(c, s)
		}
		layer().Border(1, colWhite.Alpha(.14)).Radius(miniCorner).PassThrough()
	})
}

// miniNote：画面正中的一句话，垫一小块黑底。
func miniNote(c *ui.Context, s string) {
	ui.Box(c).Absolute().Left(0).Top(0).Fill().Center().PassThrough().Children(func() {
		ui.Box(c).Padding(4, 9).Radius(rr(8)).Background(colBlack.Alpha(.76)).PassThrough().Children(func() {
			text(c, s, 12, 17, 500, colWhite).FontFeatures("tnum").PassThrough()
		})
	})
}

// miniTopBar：应用图标、应用名、设为 / 取消私密、✕。画面蒙着时名字也不写。
func (a *app) miniTopBar(c *ui.Context, m *miniWin, show float32) {
	ui.Row(c).Absolute().Left(0).Right(0).Top(0).Height(48).Padding(0, miniEdge-2, 16, 10).Gap(6).AlignItems(ui.Center).PassThrough().Opacity(show).
		LinearGradient(ui.LinearGradient{From: colBlack.Alpha(.78), To: colBlack.Alpha(0), Angle: 180}).Children(func() {
		name := m.dock.App
		if m.veil.on {
			name = shadeTitle()
			licon(c, "eye-off", 14, colWhite).PassThrough()
		} else if img := a.appIcon(m.dock.Bundle); img != nil {
			ui.Image(c, img).Size(16, 16).Shrink(0).PassThrough()
		}
		text(c, name, 12, 17, 600, colWhite).SingleLine().Grow(1).Basis(0).MinWidth(0).PassThrough()
		if veil, eye, flip := a.shadeFlipApp(m.dock.Bundle); flip != nil && miniButton(c, "veil", veil, func() { licon(c, eye, 14, colWhite) }).Clicked() {
			flip()
		}
		if miniButton(c, "close", trAs("收起小窗", "Close Mini Window"), func() { licon(c, "x", 14, colWhite) }).Clicked() {
			a.miniSoon(m, func() { a.miniDismiss(m) })
		}
	})
}

// miniBottomBar：小窗窄了就少放几个，没放下的都在「更多」和右键菜单里。
func (a *app) miniBottomBar(c *ui.Context, m *miniWin, show float32) {
	pill := float32(56)
	if langEN.Load() {
		pill = 66
	}
	n := int((float32(m.box.Width) - 2*miniEdge - pill - 8 - miniBtn) / miniBtn) // 「主窗口」和「更多」之间还放得下几个
	ui.Row(c).Absolute().Left(0).Right(0).Bottom(0).Height(64).Padding(32, miniEdge, miniEdge, miniEdge).AlignItems(ui.Center).PassThrough().Opacity(show).
		LinearGradient(ui.LinearGradient{From: colBlack.Alpha(0), To: colBlack.Alpha(.78), Angle: 180}).Children(func() {
		home, label, tip := a.miniHome(m), miniName(miniMain), trAs("回到原来的位置 · 也可以双击画面", "Back to where it was · Or double-click")
		if home == miniFuse {
			label, tip = trAs("回融合", "Fusion"), trAs("回到融合里原来的那一格 · 也可以双击画面", "Back to its place in Fusion · Or double-click")
			if a.fuse == nil {
				tip = trAs("重新打开融合 · 也可以双击画面", "Reopen Fusion · Or double-click")
			}
		}
		main := tipOf(c, ui.Row(c).Size(pill, miniBtn).Radius(rr(8)).Center().Shrink(0).Margin(0, 8, 0, 0).Key("mini-main"), tip).
			Role(ui.RoleButton).Label(miniName(home))
		fadeColor(main, "bg", colWhite.Alpha(map[bool]float32{true: .84, false: 1}[main.Hovered()]), tweenControl)
		main.AnimatePose(ui.Pose{Scale: pressScale(main.Pressed(), .96)}, tweenControl)
		main.Children(func() { text(c, label, 12, 17, 600, ui.RGB(17, 17, 17)) })
		if main.Clicked() {
			a.miniSoon(m, func() { a.miniGo(home) })
		}
		tiles := []miniTo{miniFull, miniLeft, miniRight, miniTop, miniBottom}
		if n < 5 {
			tiles = tiles[:3]
		}
		if n < 3 {
			tiles = nil
		}
		for _, to := range tiles {
			if miniButton(c, "to-"+itoa(int(to)), miniName(to), func() { miniTile(c, to) }).Clicked() {
				a.miniSoon(m, func() { a.miniGo(to) })
			}
		}
		ui.Spacer(c).PassThrough()
		if n >= 7 {
			step := func(key, label, icon string, k float64) {
				if miniButton(c, key, label, func() { licon(c, icon, 14, colWhite) }).Clicked() {
					a.miniSoon(m, func() { a.miniEdit(m, func(p *miniPrefs) { p.Size = int(float64(p.Size) * k) }) })
				}
			}
			step("smaller", trAs("缩小", "Smaller"), "minus", 1/miniStep)
			step("larger", trAs("放大", "Larger"), "plus", miniStep)
		}
		// 一直在，不随悬停增减：菜单的选择下一帧才送达，那时它得还在
		miniButton(c, "more", trAs("更多", "More"), func() { licon(c, "ellipsis", 15, colWhite) }).Menu(func(menu *ui.Menu) { a.miniMenu(menu, m) })
	})
}

func miniButton(c *ui.Context, key, label string, face func()) ui.Element {
	b := tipOf(c, ui.Box(c).Size(miniBtn, miniBtn).Radius(rr(7)).Center().Shrink(0).Key("mini-"+key), label).Role(ui.RoleButton).Label(label)
	fadeColor(b, "bg", map[bool]ui.Color{true: colWhite.Alpha(.22)}[b.Hovered()], tweenControl)
	b.AnimatePose(ui.Pose{Scale: pressScale(b.Pressed(), .92)}, tweenControl)
	b.Children(face)
	return b
}

// miniTile：一块屏幕，窗口会占的那部分填满。
func miniTile(c *ui.Context, to miniTo) {
	ui.Box(c).Size(16, 12).Draw(func(p *ui.Painter, r ui.Rect) {
		p.Stroke(r, colWhite, 2.5, 1.3)
		r = ui.Rect{X: r.X + 2.5, Y: r.Y + 2.5, W: r.W - 5, H: r.H - 5}
		switch to {
		case miniRight:
			r.X += r.W/2 + .5
			fallthrough
		case miniLeft:
			r.W = r.W/2 - .5
		case miniBottom:
			r.Y += r.H / 2
			fallthrough
		case miniTop:
			r.H /= 2
		}
		p.Fill(r, colWhite, 1)
	})
}

// miniSoon：按钮和菜单选中的动作等这一帧画完再做（会关掉按钮所在的窗口）；这期间小窗已经收了、换了就不做。
func (a *app) miniSoon(m *miniWin, fn func()) {
	a.sceneSoon(func() {
		if a.mini == m {
			fn()
		}
	})
}

// miniMenu：「更多」和右键共用。
func (a *app) miniMenu(menu *ui.Menu, m *miniWin) {
	item := func(menu *ui.Menu, label string, fn func()) *ui.MenuItem {
		it := menu.Item(label)
		if it.Chosen() {
			a.miniSoon(m, fn)
		}
		return it
	}
	fused := a.miniHome(m) == miniFuse
	if fused {
		item(menu, miniName(miniFuse), func() { a.miniGo(miniFuse) })
	}
	for to := miniMain; to <= miniBottom; to++ {
		name := miniName(to)
		if to == miniMain && fused {
			name = trAs("放到融合外", "Leave Fusion")
		}
		item(menu, name, func() { a.miniGo(to) })
		if to == miniFull {
			menu.Separator()
		}
	}
	menu.Separator()
	if veil, _, flip := a.shadeFlipApp(m.dock.Bundle); flip != nil {
		if menu.Item(veil).ID("veil").Chosen() {
			flip()
		}
		menu.Separator()
	}
	p := miniPref()
	menu.Submenu(trAs("停靠位置", "Position"), func(sm *ui.Menu) {
		for _, spot := range miniSpots {
			if spot != "" {
				item(sm, miniSpotName(spot), func() { a.miniEdit(m, func(p *miniPrefs) { p.Spot = spot }) }).Radio(p.Spot == spot)
			}
		}
		sm.Separator()
		own := item(sm, trAs("上次拖到的位置", "Where You Last Dragged It"), func() { a.miniEdit(m, func(p *miniPrefs) { p.Spot = "" }) })
		own.Radio(p.Spot == "").Disabled(p.Own == nil)
	})
	menu.Submenu(trAs("大小", "Size"), func(sm *ui.Menu) {
		custom := true
		for _, s := range []struct {
			name string
			size int
		}{{trAs("小", "Small"), miniSmall}, {trAs("中", "Medium"), miniMedium}, {trAs("大", "Large"), miniLarge}} {
			w, h := miniSize(s.size, m.ar, m.work())
			item(sm, s.name, func() { a.miniEdit(m, func(p *miniPrefs) { p.Size = s.size }) }).Radio(p.Size == s.size).Subtitle(fmt.Sprintf("%d × %d", w, h))
			custom = custom && p.Size != s.size
		}
		if custom {
			sm.Separator()
			sm.Item(fmt.Sprintf(trAs("现在 %d × %d", "Now %d × %d"), m.box.Width, m.box.Height)).Radio(true).Disabled(true)
		}
	})
	menu.Submenu(trAs("换一个窗口", "Switch Window"), func(sm *ui.Menu) {
		cands := a.menuWins(&a.miniPick, m.host, a.miniHas)
		if len(cands) == 0 {
			sm.Item(trAs("没有别的窗口", "No other windows")).Disabled(true)
		}
		fuseCandItems(sm, "mini-pick-", cands, func(id uint32) { a.miniSoon(m, func() { a.miniOpenID(id) }) })
	})
	menu.Separator()
	item(menu, miniName(miniPop), func() { a.miniGo(miniPop) })
	item(menu, trAs("收起小窗", "Close Mini Window"), func() { a.miniDismiss(m) })
}

func (a *app) miniScout() { a.scoutWins(&a.miniPick, fuseSys, a.miniHas, func() bool { return true }) }

// —— 拖动 ——

// miniGrips：四边和四角的透明缩放把手，写法同钉图（pinHandles）。
func (a *app) miniGrips(c *ui.Context, m *miniWin) {
	for _, e := range []string{"n", "s", "w", "e", "nw", "ne", "sw", "se"} {
		b := ui.Box(c).Absolute().Key("mini-grip-" + e).Cursor(handleCursor(shot.Handle(e))).HandleInput(a.miniDrag(m, e))
		switch {
		case len(e) == 2:
			b.Size(miniGrip, miniGrip)
		case e == "n" || e == "s":
			b.Left(miniGrip).Right(miniGrip).Height(miniEdge)
		default:
			b.Top(miniGrip).Bottom(miniGrip).Width(miniEdge)
		}
		if strings.Contains(e, "n") {
			b.Top(0)
		}
		if strings.Contains(e, "s") {
			b.Bottom(0)
		}
		if strings.Contains(e, "w") {
			b.Left(0)
		}
		if strings.Contains(e, "e") {
			b.Right(0)
		}
	}
}

// miniDrag：按下即接管指针，之后的移动和松手都送到这里（同 pinWin.dragInput）。edge = move 是移动，其余是缩放把手。
func (a *app) miniDrag(m *miniWin, edge string) func(ui.InputEvent) bool {
	return func(ev ui.InputEvent) bool {
		switch ev.Kind {
		case ui.InputPointerDown:
			if ev.Button != 0 || m.busy || a.mini != m {
				return false
			}
			if edge == "move" && ev.Clicks >= 2 {
				a.miniSoon(m, func() { a.miniGo(a.miniHome(m)) })
				return true
			}
			m.flight++ // 还在飞的停下，跟着手走
			m.drag = pinResize{edge: edge, from: pinCursor(), bounds: m.box}
			return true
		case ui.InputPointerMove, ui.InputPointerUp:
			if m.drag.edge != edge {
				return false
			}
			m.dragTo(pinCursor())
			if ev.Kind == ui.InputPointerUp {
				from := m.drag.bounds
				if m.drag = (pinResize{}); m.box != from {
					a.miniDropped(m, edge != "move")
				} else {
					a.miniSettle(m) // 只是点了一下：飞到一半被按住的接着飞完
				}
			}
			return true
		}
		return false
	}
}

func (m *miniWin) dragTo(pt mygo.Point) {
	g := m.drag
	dx, dy := pt.X-g.from.X, pt.Y-g.from.Y
	r := g.bounds
	if g.edge == "move" {
		r.X, r.Y = r.X+dx, r.Y+dy
	} else {
		lo, _ := miniFit(0, m.ar, m.work())
		hi, _ := miniFit(1e6, m.ar, m.work())
		r = pinResizeRect(g.edge, r, dx, dy, m.ar, float64(lo), float64(hi))
	}
	if r != m.box {
		m.place(r)
	}
}

// dragLabel：拖着的时候中间写什么——改大小写宽高，移动写松手会吸到哪。
func (m *miniWin) dragLabel() string {
	switch {
	case m.drag.edge == "" || m.box == m.drag.bounds:
		return ""
	case m.drag.edge == "move":
		return miniSpotName(miniNearest(m.work(), miniKeepIn(m.work(), m.box)))
	}
	return fmt.Sprintf("%d × %d", m.box.Width, m.box.Height)
}
