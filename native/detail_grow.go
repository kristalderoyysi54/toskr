package main

import (
	"slices"
	"sync/atomic"
	"time"

	"github.com/toskr/native/internal/diag"

	"github.com/egoist/mygo"
	"github.com/egoist/mygo/ui"
)

// 卡片 → 详情窗的连续过渡（界面连续性规范模式 b，桌面端：从原卡片生长为目标窗口）：
// 详情窗是独立的系统窗口，窗内的共享元素配对够不着，这里按同样的坐标插值规则直接插值窗口外框——
// 先把新窗放在卡片在屏幕上的位置与大小，再按快起慢收曲线长到目标外框；正文等窗口长开过半再淡入。
// 只在卡片此刻在面板里看得见时这么做（从 HUD、命令面板、详情窗内翻页打开的照旧原地出现）；减弱动态效果时不做。

// detailGrowSpan：桌面端全屏展开取手机 450–700ms 的三分之二。
const detailGrowSpan = 340 * time.Millisecond

// noteRowRect：记下列表行本帧在面板窗口里的位置（窗口坐标），详情窗从这里长出来。
func (a *app) noteRowRect(c *ui.Context, id string, box ui.Element) {
	if a.rowRects == nil {
		a.rowRects = map[string]ui.Rect{}
	}
	r := winRect(c, box.LayoutBounds())
	if _, h := c.Size(); r.W > 0 && r.H > 0 && r.Y+r.H > 0 && r.Y < h*c.Zoom() { // 只记面板里露出来的行（窗口化会在视口外预建一段）
		a.rowRects[id] = r
	}
}

// detailGrowFrom：卡片在屏幕上的外框；卡片不在面板里可见、或要减弱动效时 ok = false。
func (a *app) detailGrowFrom(id string) (mygo.Rectangle, bool) {
	r, ok := a.rowRects[id]
	if !ok || reduceMotionPref || a.panel == nil || !a.panel.IsVisible() || a.panelHiding {
		return mygo.Rectangle{}, false
	}
	px, py := a.panel.Position()
	return mygo.Rectangle{X: px + int(r.X), Y: py + int(r.Y), Width: max(int(r.W), 1), Height: max(int(r.H), 1)}, true
}

// detailShrinkSpan：关闭时缩回卡片，比展开略快（规范：收起取展开同一曲线，桌面端从快）。
const detailShrinkSpan = 260 * time.Millisecond

// winTween：窗口外框插值。每 16ms 回主线程设一次外框；stop 后不再动（主线程上判断，后台协程只负责计时）。
type winTween struct {
	win  *mygo.Window
	stop atomic.Bool
}

// tweenWindow：from → to 走 span（easeExpand 快起慢收）；step 在主线程上每步、设外框之后调用（p 是时间进度 0–1），
// 走完调用 done。窗口已被换掉 / 关掉时自行停下。
func (a *app) tweenWindow(win *mygo.Window, from, to mygo.Rectangle, span time.Duration, step func(p float32), done func()) *winTween {
	tw := &winTween{win: win}
	start := time.Now()
	lerp := func(x, y int, k float32) int { return x + int(float32(y-x)*k+0.5) }
	go func() {
		tick := time.NewTicker(16 * time.Millisecond)
		defer tick.Stop()
		for range tick.C {
			p := min(float32(time.Since(start))/float32(span), 1)
			a.onMain(func() {
				if tw.stop.Load() {
					return
				}
				if a.detailWin != win && !slices.ContainsFunc(a.panes, func(x *detailPane) bool { return x.win == win }) {
					tw.stop.Store(true)
					return
				}
				k := easeExpand(p)
				r := mygo.Rectangle{X: lerp(from.X, to.X, k), Y: lerp(from.Y, to.Y, k), Width: lerp(from.Width, to.Width, k), Height: lerp(from.Height, to.Height, k)}
				if p >= 1 {
					r = to
				}
				win.SetBounds(r)
				if step != nil {
					step(p)
				}
				if p >= 1 {
					tw.stop.Store(true)
					if done != nil {
						done()
					}
				}
			})
			if p >= 1 || tw.stop.Load() {
				return
			}
		}
	}()
	return tw
}

// growDetail：打开时从卡片长到目标外框。
func (a *app) growDetail(win *mygo.Window, from, to mygo.Rectangle) {
	diag.Push("详情: 从卡片长出 %v → %v", from, to)
	a.detailGrow = a.tweenWindow(win, from, to, detailGrowSpan, nil, func() { a.detailGrow = nil })
}

// detailGrowingWin：正从卡片长开的详情窗（还没长完，尺寸不是用户定的）。
func (a *app) detailGrowingWin(win *mygo.Window) bool {
	return a.detailGrow != nil && a.detailGrow.win == win && !a.detailGrow.stop.Load()
}

// shrinkRun：正在缩回卡片的详情窗。from 是开始缩时的外框（关完前还原，记尺寸用）。
type shrinkRun struct {
	tw   *winTween
	from mygo.Rectangle
	done bool
}

// shrinkDetail：关闭详情窗时先缩回它那张卡片（模式 b 的关闭：缩回原位置的同一张卡），缩完再真正关。
// OnClose 里调用：返回 true = 本次关闭先拦下、动画走完后自己再关一次；卡片不在面板里看得见 / 减弱动效时直接关。
// 正文在前 30% 淡出，窗口在后 35% 淡出，把画面交给卡片。
func (a *app) shrinkDetail(p *detailPane, win *mygo.Window) bool {
	if run := a.detailShrink[win]; run != nil {
		if !run.done {
			return true // 缩着的途中又按了一次关闭：照旧等它缩完
		}
		delete(a.detailShrink, win)
		return false
	}
	a.usePane(p)
	to, ok := a.detailGrowFrom(a.detail.id)
	if !ok || !win.IsVisible() {
		return false
	}
	if a.detailGrow != nil && a.detailGrow.win == win { // 还在长开：从当前帧接着往回缩
		a.detailGrow.stop.Store(true)
		a.detailGrow = nil
	}
	from := win.Bounds()
	diag.Push("详情: 缩回卡片 %v → %v", from, to)
	a.detail.leavingAt, a.detail.left = time.Now(), a.detail.readPos()
	run := &shrinkRun{from: from}
	if a.detailShrink == nil {
		a.detailShrink = map[*mygo.Window]*shrinkRun{}
	}
	a.detailShrink[win] = run
	run.tw = a.tweenWindow(win, from, to, detailShrinkSpan, func(t float32) {
		win.SetOpacity(float64(min(1, max(0, (1-t)/0.35))))
	}, func() {
		run.done = true
		win.SetOpacity(0)
		win.SetBounds(run.from) // 已不可见：还原外框再关，OnClose 记下的是用户的窗口尺寸
		win.Close()
	})
	return true
}

// cancelShrink：缩回途中又打开了同一条：停下、还原外框与透明度。
func (a *app) cancelShrink(win *mygo.Window) {
	run := a.detailShrink[win]
	if run == nil || run.done {
		return
	}
	run.tw.stop.Store(true)
	delete(a.detailShrink, win)
	win.SetBounds(run.from)
	win.SetOpacity(1)
	a.detail.leavingAt = time.Time{}
}

// detailLeaveFade：缩回卡片时正文的不透明度（前 30% 淡出）；不在缩回时为 1。
func (a *app) detailLeaveFade(c *ui.Context) float32 {
	at := a.detail.leavingAt
	if at.IsZero() {
		return 1
	}
	v := 1 - float32(c.Now().Sub(at))/float32(detailShrinkSpan*3/10)
	if v > 0 {
		c.AnimationFrame()
	}
	return max(v, 0)
}
