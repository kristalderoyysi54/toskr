package main

import (
	"fmt"
	"math"
	"sync/atomic"
	"time"

	"github.com/egoist/mygo"
	"github.com/egoist/mygo/ui"

	"github.com/toskr/native/internal/macos"
)

const fuseCenterDwell = 250 * time.Millisecond

// 在同一块屏幕内取最大的可见舞台，避免跨屏时提示被截断或落到屏幕之外。
func fuseDropStage(f *fusion, panel mygo.Rectangle) mygo.Rectangle {
	r := fuseOnScreen(f.frame, fuseStage(f.frame.Width, f.frame.Height))
	if f.open {
		r.Width = min(r.Width, panel.X-r.X)
	}
	var stage mygo.Rectangle
	for _, screen := range fuseDisplays() {
		x, y := max(r.X, screen.X), max(r.Y, screen.Y)
		w, h := min(r.X+r.Width, screen.X+screen.Width)-x, min(r.Y+r.Height, screen.Y+screen.Height)-y
		if w >= 212 && h >= 180 && w*h > stage.Width*stage.Height {
			stage = mygo.Rectangle{X: x, Y: y, Width: w, Height: h}
		}
	}
	return stage
}

// 中央落点与悬浮提示共用一个矩形，面板展开时不挡住右侧。
func fuseCenterBox(f *fusion, panel mygo.Rectangle) mygo.Rectangle {
	r := fuseDropStage(f, panel)
	if r.Width == 0 {
		return mygo.Rectangle{}
	}
	w, h := min(r.Width-16, max(196, min(540, r.Width*62/100))), max(164, min(278, r.Height*48/100))
	return mygo.Rectangle{X: r.X + (r.Width-w)/2, Y: r.Y + (r.Height-h)/2, Width: w, Height: h}
}

// 只认跟随光标移动的原窗口，且下面直接是融合舞台。防止拖文件、缩放、后台窗口自行移动或隔着其他窗口误加入。
// 融合里的窗口被台前调度收到左侧时舞台是空的，下面是什么都算（shelved）。
// 拖的是台前调度左侧的缩略图时窗口不跟着光标（d.thumb）：跳过被拖应用自己的窗口和缩略图大小的（拖动中的影像），
// 下面第一扇正常大小的窗口得是融合的当前窗口。
func (d *fuseDrag) canDropCenter(p mygo.Point) bool {
	f := d.group
	if d.thumb && d.id == f.cur.ID { // 成员的缩略图：台前调度已经把它放回台上、成了当前窗口
		return true
	}
	x, y := float64(p.X), float64(p.Y)
	found := false
	for _, w := range f.host.Stack() {
		r := w.Frame
		if w.Layer != 0 || w.ID == f.frameID || x < r.X || x >= r.X+r.W || y < r.Y || y >= r.Y+r.H {
			continue
		}
		if d.thumb {
			if w.PID == d.pid || w.Shelved || r.W < macos.ShelfMax && r.H < macos.ShelfMax {
				continue
			}
			return w.ID == f.cur.ID || f.shelved()
		}
		if found {
			return w.ID == f.cur.ID || f.shelved()
		}
		if w.ID != d.id || w.PID != d.pid || math.Abs(r.W-d.origin.W) > 1 || math.Abs(r.H-d.origin.H) > 1 ||
			math.Abs(r.X-d.origin.X-float64(p.X-d.start.X)) > 24 || math.Abs(r.Y-d.origin.Y-float64(p.Y-d.start.Y)) > 24 {
			return false
		}
		found = true
	}
	return found && f.shelved()
}

// 监督循环和进度环共用停留时间。只有按住期间实际停稳才点亮，松手时不补算下一拍的时间。
func (d *fuseDrag) holdCenter(p mygo.Point) float32 {
	if !d.ready && (d.hot == 0 || math.Hypot(float64(p.X-d.anchor.X), float64(p.Y-d.anchor.Y)) > 13) {
		d.anchor, d.since = p, fuseNow()
	}
	frac := min(1, float32(fuseNow().Sub(d.since))/float32(fuseCenterDwell))
	d.ready = frac == 1
	return frac
}

func (a *app) fuseDropUndo(f *fusion, slot, previous *fuseSlot) {
	a.showHUDUndo("ok", fmt.Sprintf(trAs("%s 已加入融合", "%s joined Fusion"), a.slotName(slot)), func() {
		if a.fuse == f {
			if previous != nil && f.cur == slot {
				a.fuseSwitch(previous) // 期间主动切过应用时，保留用户选择。
			}
			a.fuseDetach(slot, "撤销拖入", true)
		}
	})
}

// 独立的浮动层不接鼠标也不激活，外框让到被拖窗口背后时仍能看到提示。
type fuseDropGuide struct {
	win        *mygo.Window
	box        mygo.Rectangle
	introUntil time.Time
	fading     *atomic.Bool // 正在淡入：收起时让它停下，从当前的不透明度接着淡出
}

// 提示框出现、收起各淡 120ms，不再瞬现瞬消（用户 2026-12-16 选「拖入提示框淡入淡出」）。减弱动态时照旧直接出现、直接关。
const fuseGuideFade = 120 * time.Millisecond

func (g *fuseDropGuide) close() {
	if w := g.win; w != nil {
		if g.fading != nil {
			g.fading.Store(true)
		}
		if reduceMotionPref || !w.IsVisible() {
			w.Close()
		} else {
			fuseFadeWin(w, w.Opacity(), 0, nil, w.Close)
		}
	}
	*g = fuseDropGuide{}
}

// fuseFadeWin：窗口不透明度从 from 渐到 to，到了之后 then。在后台走（SetOpacity、Close 自己回主线程）；stop 置位就停。
func fuseFadeWin(w *mygo.Window, from, to float64, stop *atomic.Bool, then func()) {
	w.SetOpacity(from)
	go func() {
		start := time.Now()
		for {
			time.Sleep(16 * time.Millisecond)
			if stop != nil && stop.Load() {
				return
			}
			p := min(float32(time.Since(start))/float32(fuseGuideFade), 1)
			w.SetOpacity(from + (to-from)*float64(easeStandard(p)))
			if p >= 1 {
				if then != nil {
					then()
				}
				return
			}
		}
	}()
}

func (a *app) fuseGuideBounds(f *fusion) mygo.Rectangle {
	g, d := &f.dropGuide, &a.fdrag
	if !f.acceptsDrop() || f.age < fuseFreshTicks || a.fuseDropBusy() {
		return mygo.Rectangle{}
	}
	if d.near {
		return fuseCenterBox(f, a.fusePanelHit())
	}
	if d.down || f.open || f.parked || f.apart != 0 {
		return mygo.Rectangle{}
	}
	stage := fuseDropStage(f, mygo.Rectangle{})
	if stage.Width == 0 {
		return mygo.Rectangle{}
	}
	if !a.dropGuideSeen {
		a.dropGuideSeen = true
		g.introUntil = fuseNow().Add(4200 * time.Millisecond)
	}
	if !fuseNow().Before(g.introUntil) {
		return mygo.Rectangle{}
	}
	w := min(280, stage.Width-16)
	return mygo.Rectangle{X: stage.X + (stage.Width-w)/2, Y: stage.Y + min(56, stage.Height/8), Width: w, Height: 38}
}

func (a *app) fuseGuideTick() {
	f := a.fuse
	if f == nil || a.panel == nil {
		return
	}
	g, d := &f.dropGuide, &a.fdrag
	if g.win == nil && a.dropGuideSeen && !d.near {
		return
	}
	box := a.fuseGuideBounds(f)
	if box.Width == 0 {
		g.close()
		return
	}
	g.show("Toskr Fusion Drop", box, a.fuseGuideView)
	if d.near {
		g.win.Invalidate()
	}
}

func (g *fuseDropGuide) show(title string, box mygo.Rectangle, view func(*ui.Context)) {
	first := g.win == nil
	if first {
		g.win = mygo.NewWindow(mygo.WindowOptions{
			Title: title, Panel: true, Hidden: true, Frameless: true, Transparent: true, AlwaysOnTop: true,
			IgnoreMouseEvents: true, DisableShadow: true, DisableMove: true, DisableResize: true,
			Width: box.Width, Height: box.Height, Content: ui.View(view),
		})
		g.win.SetVisibleOnAllWorkspaces(false)
	}
	if g.box != box {
		g.box = box
		g.win.SetBounds(box)
	}
	if first {
		if reduceMotionPref {
			g.win.ShowInactive()
			return
		}
		g.fading = new(atomic.Bool)
		g.win.SetOpacity(0)
		g.win.ShowInactive()
		fuseFadeWin(g.win, 0, 1, g.fading, nil)
	}
}

func (a *app) fuseGuideView(c *ui.Context) {
	registerFonts()
	k := tok(c)
	c.Root().Background(ui.Transparent) // tok 可能设置主题，之后再清除窗口底色
	d := &a.fdrag
	w, _ := c.Size()
	if !d.near {
		msg := trAs("拖动标题栏到中央加入融合", "Drag a title bar to the center to join")
		if w < 250 {
			msg = trAs("拖入窗口即可融合", "Drag a window to join")
		}
		ui.Row(c).Fill().Radius(rr(14)).Background(k.fg.Alpha(.94)).Gap(7).Center().Children(func() {
			ink := ui.RGB(255, 255, 255)
			if k.dark {
				ink = ui.RGB(24, 24, 26)
			}
			licon(c, "plus", 16, ink)
			text(c, msg, 12, 17, 500, ink).SingleLine()
		})
		return
	}
	inside := d.side == fuseDropCenter
	frac := float32(0)
	if inside && !d.ready {
		if fuseMouseDown() {
			frac = d.holdCenter(fuseCursor())
		}
		if !d.ready {
			c.AnimationFrame()
		}
	}
	// 只有真正进过中央落点才有停留起点。移出后提示取消，再进入仍按原规则重新计时。
	left := !inside && !d.since.IsZero()
	title := trAs("拖入融合", "Drag here")
	switch {
	case left:
		title = trAs("松开取消", "Release to cancel")
	case d.ready:
		title = tr("松开加入")
	case inside:
		title = trAs("稍停一下", "Hold here")
	}
	accent := fuseDropColor(k, d.ready, left)
	ground := fuseMixColor(k.window, accent, .08)
	ground.A = 112
	if left {
		ground.A = 64
	}
	ui.Box(c).Fill().Radius(rr(20)).Background(ground).Center().Draw(func(p *ui.Painter, r ui.Rect) {
		if inside {
			p.Stroke(r, accent, rr(20), 2)
		} else {
			p.StrokeDashed(r, accent.Alpha(.8), rr(20), 1.5)
		}
	}).Children(func() {
		a.fuseDropCard(c, k, w, title, accent, d.ready, left, frac)
	})
}

func fuseDropColor(k tokens, ready, left bool) ui.Color {
	if left {
		return k.muted
	}
	if ready {
		if k.dark {
			return ui.RGB(113, 230, 190)
		}
		return ui.RGB(0, 112, 85)
	}
	if k.dark {
		return ui.RGB(140, 194, 255)
	}
	return ui.RGB(30, 97, 199)
}

// 保持提示位置不变，进度只在图标角标中显示，停稳后原位变成对勾。
func (a *app) fuseDropCard(c *ui.Context, k tokens, w float32, title string, accent ui.Color, ready, left bool, frac float32) {
	d := &a.fdrag
	bg := k.card
	bg.A = 255
	width := min(w-24, 238)
	if left {
		width = min(width, 186)
	}
	card := ui.Row(c)
	// 两种提示各只布局一次。底板从上一帧的外形缩到新尺寸，图标与文字不横向拉伸。
	plate := ui.Box(c).Attach(ui.AnchorCenter, ui.AnchorCenter).Size(width, 68).ZIndex(-1).Background(bg).Radius(rr(16)).Border(1, k.floatBorder).
		Shadow(0, 8, 22, -5, k.floatShadowB).Shadow(0, 2, 6, 0, k.floatShadowA)
	if !reduceMotion(c) {
		plate.Scale(plate.AnimateTo("extent", width, tw(180, easeMInOut))/width, 1)
	}
	showEsc := !left && width >= 228
	if showEsc {
		card.Padding(0, 15).Gap(14)
	} else {
		card.Padding(0, 11).Gap(10)
	}
	card.Size(width, 68).AlignItems(ui.Center).Border(1, ui.Transparent).Children(func() {
		ui.Box(c).Size(38, 38).Center().Radius(rr(11)).Background(accent.Alpha(.1)).Children(func() {
			if img := a.appIcon(d.bundle); img != nil {
				ui.Image(c, img).Size(38, 38)
			} else {
				licon(c, "blend", 22, accent)
			}
			ui.Box(c).Absolute().Right(-5).Bottom(-4).Size(19, 19).Radius(10).Background(accent).Border(2, bg).Center().Children(func() {
				ink := fuseInkOn(accent).fg
				switch {
				case ready:
					licon(c, "check", 11, ink)
				case left:
					licon(c, "undo-2", 11, ink)
				case frac > 0:
					ui.Box(c).Size(11, 11).Draw(func(p *ui.Painter, r ui.Rect) {
						var points [25][2]float32
						for i := range points {
							t := 2*math.Pi*float64(frac)*float64(i)/24 - math.Pi/2
							points[i] = [2]float32{r.X + 5.5 + 4*float32(math.Cos(t)), r.Y + 5.5 + 4*float32(math.Sin(t))}
						}
						p.StrokePolyline(points[:], 1.5, ink)
					})
				default:
					licon(c, "plus", 11, ink)
				}
			})
		})
		ui.Column(c).Grow(1).Basis(0).Gap(1).Children(func() {
			if d.app != "" {
				text(c, d.app, 11, 15, 500, k.muted).SingleLine()
			}
			size := float32(16)
			if langEN.Load() {
				size = 13
				if width < 212 {
					size = 11
				}
			}
			label := text(c, title, size, 21, 600, k.fg).SingleLine()
			if !reduceMotion(c) && langEN.Load() {
				scale := label.AnimateTo("type", size, tw(180, easeMInOut)) / size
				label.TransformOrigin(0, .5).Scale(scale, scale)
			}
		})
		if showEsc {
			ui.Row(c).Gap(4).AlignItems(ui.Center).Children(func() {
				kbdHint(c, "Esc", k.muted)
				if !langEN.Load() {
					text(c, tr("取消"), 11, 15, 400, k.muted).SingleLine()
				}
			})
		}
	})
}
