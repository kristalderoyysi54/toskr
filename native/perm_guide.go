package main

import (
	"fmt"
	"math"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"time"

	"github.com/egoist/mygo"
	"github.com/egoist/mygo/transfer"
	"github.com/egoist/mygo/ui"

	"github.com/toskr/native/internal/core"
	"github.com/toskr/native/internal/diag"
	"github.com/toskr/native/internal/macos"
)

// 授权指引：点「授权」打开系统设置后，它的窗口下面挂一条提示：打开 Toskr 右边的开关；列表里没有，就把图标拖进去。
// 跟着系统设置的窗口走，它不在最前面就藏起来，授权成功后自己收起。已经授权的不出现。
// 这是「提示只走气泡」的例外（用户 2026-12-25 选「授权时，系统设置旁边就有指引」）。
//
// 系统设置停在哪一页读不到：翻到别的页，这条也还在，要点 ✕。

const (
	guideW, guideH = 352, 52
	guidePad       = 24 // 四周留给投影
	guideGap       = 6
	guideFlyTime   = 720 * time.Millisecond
	guideWait      = 20 * time.Second // 系统设置一直没开出来
	guideAway      = 5 * time.Minute  // 开着，但一直没回到它那儿
	guideAsk       = 250 * time.Millisecond

	sysSettingsApp = "com.apple.systempreferences"
)

// permGuide 是挂着的那一条。
type permGuide struct {
	win    *mygo.Window
	on     bool
	gen    int // 第几次打开：晚到的一拍据此作废
	pane   string
	from   mygo.Point // 点授权时指针在哪：从那里飞过来
	opened time.Time
	found  bool      // 看到过系统设置的窗口
	last   time.Time // 上一次露着
	done   time.Time // 授权成功
	shown  bool
	asked  time.Time      // 上一次问系统授权了没有
	flyAt  time.Time      // 什么时候起飞；零值 = 没在飞
	at     mygo.Rectangle // 该挂在哪（不含投影边）
	moved  time.Time      // 上一次跟着挪
	scale  float32        // 飞着时的大小、不透明度
	alpha  float32
}

// guideSeen 是一拍看到的。
type guideSeen struct {
	running bool       // 系统设置开着
	front   bool       // 它是最前面的应用
	win     macos.Rect // 它的窗口；宽 0 = 没露着
	granted bool
}

// 只管能在列表里拨开关的三项；日历、提醒事项由系统弹框决定，拖不进去。
var guideGranted = map[string]func() bool{
	"Privacy_Accessibility": func() bool { return macos.AXTrusted(false) },
	"Privacy_ListenEvent":   macos.ListenAuthorized,
	"Privacy_ScreenCapture": macos.ScreenCaptureAllowed,
}

// guideOpen：openPrivacy 打开系统设置后调用。启动时接到 a.guideStart；测试里不接。
var guideOpen = func(pane string) {}

// appBundle：正在运行的 .app 的路径；不是从 .app 运行时为空。
var appBundle = func() string {
	exe, err := os.Executable()
	if err != nil {
		return ""
	}
	if p := filepath.Dir(filepath.Dir(filepath.Dir(exe))); strings.HasSuffix(p, ".app") {
		return p
	}
	return ""
}

func (a *app) guideStart(pane string) {
	granted := guideGranted[pane]
	if granted == nil || granted() {
		return
	}
	g := &a.guide
	now := fuseNow()
	*g = permGuide{win: g.win, on: true, gen: g.gen + 1, pane: pane, from: fuseCursor(), opened: now, last: now, scale: 1, alpha: 1}
	diag.Push("授权指引: 打开 %s", pane)
	if g.win != nil { // 上一条还挂着：先收走，等看到窗口再飞过来
		g.win.Hide()
	}
	if a.panel != nil {
		a.guideNext(g.gen, guideAsk)
	}
}

// guideNext：过一会儿再看一眼。看在后台，改窗口在主线程；上一眼看完才排下一眼。
func (a *app) guideNext(gen int, wait time.Duration) {
	granted := func() bool { return false }
	if now := fuseNow(); now.Sub(a.guide.asked) >= guideAsk { // 跟着挪、飞着的时候一秒看几十眼，授权不用问这么勤
		a.guide.asked, granted = now, guideGranted[a.guide.pane]
	}
	time.AfterFunc(wait, func() {
		s := guideLook(a.sys, granted)
		a.onMain(func() {
			if a.guide.gen != gen || !a.guide.on {
				return
			}
			a.guideApply(fuseNow(), s)
			if a.guide.on {
				a.guideNext(gen, a.guide.pace(fuseNow()))
			}
		})
	})
}

// guideLook：看一眼系统设置和授权。后台调用。
func guideLook(sys core.System, granted func() bool) (s guideSeen) {
	s.granted = granted()
	pids := macos.RunningPIDs(sysSettingsApp)
	if s.running = len(pids) > 0; !s.running {
		return s
	}
	if f, _ := sys.Frontmost(); f.BundleID != sysSettingsApp {
		return s
	}
	s.front = true
	for _, w := range macos.WindowStack() {
		if w.Layer == 0 && !w.Shelved && slices.Contains(pids, w.PID) && w.Frame.W > 320 && w.Frame.H > 240 && w.Frame.W*w.Frame.H > s.win.W*s.win.H {
			s.win = w.Frame // 最大的那扇：上面可能还压着输密码、问要不要重启的小窗
		}
	}
	return s
}

// step：这一拍该露着还是藏着；end 不为空就是该收起了。
func (g *permGuide) step(now time.Time, s guideSeen) (show bool, end string) {
	if show = s.front && s.win.W > 0; show {
		g.found, g.last = true, now
	}
	if s.granted && g.done.IsZero() {
		g.done = now
	}
	switch {
	case !g.done.IsZero() && (!show || now.Sub(g.done) >= g.linger()):
		return show, "已授权"
	case !g.found && now.Sub(g.opened) >= guideWait:
		return false, "系统设置没开出来"
	case g.found && !s.running:
		return false, "系统设置关了"
	case g.found && now.Sub(g.last) >= guideAway:
		return false, "一直没回到系统设置"
	}
	return show, ""
}

// linger：授权成功后再停多久。要重启的那两项多一句话，停久一点。
func (g *permGuide) linger() time.Duration {
	if g.restart() {
		return 2400 * time.Millisecond
	}
	return 1200 * time.Millisecond
}

// restart：这一项打开后要重启应用才生效（同设置 → 权限页）。
func (g *permGuide) restart() bool { return g.pane != "Privacy_Accessibility" }

// pace：多久之后再看下一眼。
func (g *permGuide) pace(now time.Time) time.Duration {
	switch {
	case !g.flyAt.IsZero():
		return 8 * time.Millisecond
	case g.shown && now.Sub(g.moved) < 300*time.Millisecond: // 窗口正被拖着走
		return 16 * time.Millisecond
	}
	return 120 * time.Millisecond
}

// guideRect：窗口正下方居中；下面放不下就往上挪，压在窗口下沿上。
func guideRect(win macos.Rect, wa mygo.Rectangle) mygo.Rectangle {
	x := int(math.Round(win.X + (win.W-guideW)/2))
	y := int(math.Round(win.Y+win.H)) + guideGap
	x = max(wa.X+4, min(x, wa.X+wa.Width-guideW-4))
	y = max(wa.Y+4, min(y, wa.Y+wa.Height-guideH-4))
	return mygo.Rectangle{X: x, Y: y, Width: guideW, Height: guideH}
}

var guideEase = ui.CubicBezier(0.16, 1, 0.3, 1)

// guideFlight：飞到 p（0–1）时在哪、多大、多不透明。起点是指针，终点是 to。
func guideFlight(from mygo.Point, to mygo.Rectangle, p float32) (at mygo.Rectangle, scale, alpha float32) {
	e := guideEase(p)
	at = to
	at.X += int(math.Round(float64(1-e) * float64(from.X-to.X-to.Width/2)))
	at.Y += int(math.Round(float64(1-e) * float64(from.Y-to.Y-to.Height/2)))
	return at, 0.3 + 0.7*e, 0.6 + 0.4*e
}

// guideApply：主线程上处理一眼看到的。
func (a *app) guideApply(now time.Time, s guideSeen) {
	g := &a.guide
	first, done := !g.found, g.done
	show, end := g.step(now, s)
	if end != "" {
		a.guideClose(end)
		return
	}
	if !show {
		if g.shown && g.win != nil {
			g.win.Hide()
		}
		g.shown, g.flyAt = false, time.Time{}
		return
	}
	if first {
		diag.Push("授权指引: 挂到系统设置下面 窗口 %.0f×%.0f", s.win.W, s.win.H)
		if !reduceMotionPref {
			g.flyAt = now
		}
	}
	to := guideRect(s.win, guideArea(int(s.win.X+s.win.W/2), int(s.win.Y+s.win.H/2)))
	if to != g.at {
		g.at, g.moved = to, now
	}
	at := to
	g.scale, g.alpha = 1, 1
	flying := !g.flyAt.IsZero()
	if flying {
		p := min(float32(now.Sub(g.flyAt))/float32(guideFlyTime), 1)
		at, g.scale, g.alpha = guideFlight(g.from, to, p)
		if p >= 1 {
			g.flyAt = time.Time{}
		}
	}
	fresh := !g.shown
	g.shown = true
	if a.panel == nil { // 视图测试
		return
	}
	if g.win == nil {
		g.win = mygo.NewWindow(mygo.WindowOptions{
			Title: "Toskr Permission", Panel: true, Hidden: true, Frameless: true, Transparent: true, DisableShadow: true,
			Width: guideW + 2*guidePad, Height: guideH + 2*guidePad, DisableResize: true, AlwaysOnTop: true,
			Content: ui.View(a.guideView),
		})
		g.win.SetVisibleOnAllWorkspaces(true)
		macos.NeverKey(g.win.NativeHandle())
		macos.HoverAlways(g.win.NativeHandle())
	}
	if r := (mygo.Rectangle{X: at.X - guidePad, Y: at.Y - guidePad, Width: guideW + 2*guidePad, Height: guideH + 2*guidePad}); r != g.win.Bounds() {
		g.win.SetBounds(r)
	}
	if fresh || flying || done != g.done {
		g.win.Invalidate()
	}
	if fresh {
		g.win.SetIgnoreMouseEvents(false)
		g.win.ShowInactive()
	}
}

// guideArea：(x, y) 那块屏的工作区。测试替换。
var guideArea = func(x, y int) mygo.Rectangle {
	d, _ := displayNear(mygo.Screen.Displays(), x, y)
	return d.WorkArea
}

func (a *app) guideClose(why string) {
	g := &a.guide
	if !g.on {
		return
	}
	g.on, g.shown = false, false
	diag.Push("授权指引: 收起（%s）", why)
	win, gen := g.win, g.gen
	if win == nil {
		return
	}
	win.SetIgnoreMouseEvents(true) // 淡出期间不挡下面的窗口
	win.Invalidate()
	time.AfterFunc(progressExit+30*time.Millisecond, func() {
		a.onMain(func() {
			if g.gen == gen { // 没有又开一次
				g.win = nil
				win.Close()
			}
		})
	})
}

func (a *app) guideView(c *ui.Context) {
	registerFonts()
	k := tok(c)
	c.Root().Background(ui.Transparent)
	g := &a.guide
	if !g.on { // 收起后这一帧不画：mygo 接着放它的淡出
		return
	}
	done := !g.done.IsZero()
	title := fmt.Sprintf(trAs("打开「%s」右边的开关", "Turn on %s in the list"), appName())
	if done {
		title = trAs("已经打开", "It's on")
	}
	card := shade(ui.Row(c).Absolute().Left(guidePad).Top(guidePad).Size(guideW, guideH).Padding(0, 9, 0, 9).Gap(8).AlignItems(ui.Center).
		Background(k.card).Radius(rr(12)).Border(1, k.floatBorder), k, shadePop).
		Key("perm-guide-" + itoa(g.gen)).Role(ui.RoleDialog).Label(title)
	if g.scale != 1 {
		card.TransformOrigin(0.5, 0.5).Scale(g.scale, g.scale).Opacity(g.alpha)
	}
	if !reduceMotion(c) {
		card.Transition(ui.ElementTransition{Animation: &springSnappy, Exit: &ui.Motion{}, ExitDuration: progressExit})
	}
	card.Children(func() {
		app := appBundle()
		if done {
			ui.Box(c).Size(34, 34).Center().Shrink(0).Children(func() {
				ui.Box(c).Size(24, 24).Radius(12).Background(k.ok).Center().Children(func() { licon(c, "check", 14, gray(1, 1)) })
			})
		} else {
			icon := ui.Box(c).Size(34, 34).Radius(rr(8)).Center().Shrink(0).Key("perm-guide-icon")
			if app != "" {
				if icon.Cursor(ui.CursorGrab).Hovered() {
					icon.Background(k.hoverBg)
				}
				icon.DragDataFrom(func() transfer.Data { return guideDrag(app) })
			}
			icon.Children(func() {
				hudLogoOnce.Do(loadHUDLogo)
				if hudLogo != nil {
					ui.Image(c, hudLogo).Size(26, 26)
				}
			})
		}
		ui.Column(c).Grow(1).Basis(0).Children(func() {
			text(c, title, 13, 18, 600, k.fg).SingleLine()
			switch {
			case done && g.restart():
				text(c, trAs("重启 Toskr 后生效", "Restart Toskr to apply"), 11, 16, 400, k.muted).SingleLine()
			case !done && app != "":
				text(c, trAs("列表里没有？把这个图标拖进去", "Not listed? Drag this icon in"), 11, 16, 400, k.muted).SingleLine()
			}
		})
		if done {
			return
		}
		licon(c, "arrow-up", 16, hudIcons["sent"].color)
		if ghostIconButton(c, k, "perm-guide-close", "x", tr("关闭"), 22, 12, false, true).Clicked() {
			a.guideClose("点关闭")
		}
	})
}

// guideDrag：拖出去的是应用本身，系统设置的列表收到就加进去。
func guideDrag(app string) transfer.Data {
	d, err := transfer.FileData(app)
	if err != nil {
		diag.Push("授权指引: 拖不出去 %v", err)
	}
	return d
}
