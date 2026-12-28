package main

import (
	"encoding/json"
	"errors"
	"fmt"
	"math"
	"os"
	"path/filepath"
	"slices"
	"sync"
	"sync/atomic"
	"time"

	"github.com/egoist/mygo"
	"github.com/egoist/mygo/native"
	"github.com/egoist/mygo/ui"

	"github.com/toskr/native/internal/diag"
	"github.com/toskr/native/internal/macos"
	"github.com/toskr/native/internal/store"
)

// 小窗（用户 2026-12-22，参考视频网站的画中画）：把别的应用的一扇窗口收成置顶的小画面，停在屏幕角上、边上，或拖到任意位置；
// 一键回主窗口、全屏、半屏，也能弹出成真窗口。一次只开一扇。界面在 mini_view.go，位置和大小怎么算在 mini_geom.go。
//
// 小窗是 Toskr 自己的窗口，画的是真窗口的实时画面（internal/macos/winstream.go），所以能比应用允许的最小尺寸更小、也不会被盖住。
// 真窗口收起期间停在屏幕角外，只有角上一点还在屏上：留在原处的话，被别的窗口整个盖住应用就不再画了，小窗会变成一张死画面。
// 它的原位记在融合共用的恢复清单里（fuseSaveRestore），崩溃、被强杀之后下次启动照着放回。
//
// 除了标明「后台」的，都在界面线程上。每一步等完应用或系统的答复回来，先看 a.mini 还是不是这一扇。

const (
	miniFPS   = 30
	miniMaxPx = 2560                   // 画面最宽取多少像素：窗口可能铺满一整块 5K 屏
	miniFlyMs = 280 * time.Millisecond // 飞到位用多久
	miniOutMs = 140 * time.Millisecond // 淡出用多久
	miniStep  = 1.2                    // 一档放大多少
	miniCalm  = 30                     // 真窗口好好停着这么多拍（约 3 秒），才算安稳了
	miniTries = 3                      // 连着重新停几次还停不住就算了

	miniSmall, miniMedium, miniLarge = 300, 420, 600 // 小、中、大（16:10 的窗口有多宽）
)

var miniFirst = 3 * time.Second // 第一帧最多等多久（测试缩短）

// miniTo：小窗换成什么样子。
type miniTo int

const (
	miniMain miniTo = iota // 原来的位置和大小
	miniFull               // 系统全屏
	miniLeft               // 半屏
	miniRight
	miniTop
	miniBottom
	miniPop  // 真窗口摆到小窗现在的位置和大小
	miniFuse // 回融合里原来的那一格（mini_fuse.go）
)

// 小窗暂时藏起来的原因（miniHold）。
const (
	miniForBoss uint8 = 1 << iota // 秒切工作台
	miniForShot                   // 截图时隐藏 Toskr
)

type miniWin struct {
	host fuseHost
	dock fuseDock   // 真窗口和它的原位
	seat *miniSeat  // 从融合里收走的：在融合的哪；nil = 不是
	out  bool       // 真窗口可能已经不在原位：要记在恢复清单里
	park macos.Rect // 真窗口停在角外的哪；零 = 没停过去（应用不肯挪，小窗照样播）
	left bool       // 真窗口的应用离开过前台：之后再切到它，就是要回主窗口
	away string     // 盖在画面上的说明；空 = 画面正常

	feed    miniFeed
	retryAt time.Time // 系统停掉了取画面，什么时候再试
	retries int
	pic     ui.ImageSource
	ar      float64  // 真窗口的宽高比
	veil    shadeWin // 私密名单里的应用：画面该不该蒙着（只用它的 on 和计时，fusion_shade.go）
	screens []mygo.Rectangle

	frame  pinFrame       // 小窗的窗口框（测试换成假的）
	win    *mygo.Window   // 同一扇；测试里没有
	box    mygo.Rectangle // 小窗现在在哪
	drag   pinResize
	flight int   // 飞行的序号：再飞一次、按住拖动都会顶掉前一次
	busy   bool  // 正在打开、正在换样子、已经在收：不接别的动作
	still  bool  // 减弱动态
	hold   uint8 // 暂时藏着的原因
	tick   int
	lost   int        // 真窗口连续几拍不在屏上
	seen   macos.Rect // 上一拍看到它在哪；和这一拍不同 = 还在动
	odd    int        // 不在该停的地方，连续几拍了
	calm   int        // 好好停着，连续几拍了
	system bool       // 刚从隐藏里回来、刚解锁、刚插拔屏幕：这时它挪了地方，是系统挪的，不是用户
	tries  int        // 连着重新停了几次
}

// miniPopped：弹出成真窗口的那扇。没动过又收回来时，原位还是当初的，不是弹出后的小尺寸。
type miniPopped struct {
	dock fuseDock
	at   macos.Rect
}

// —— 打开 ——

// miniToggle：快捷键、⌘K、托盘和面板菜单共用。开着就回去（miniHome），没开就把最前面的窗口收成小窗。
func (a *app) miniToggle() {
	if a.mini != nil {
		a.miniGo(a.miniHome(a.mini))
		return
	}
	t := a.target
	if f, ok := a.sys.Frontmost(); ok && f.PID != a.sys.SelfPID() {
		t = f
	}
	if t.PID == 0 || t.PID == a.sys.SelfPID() {
		a.showHUD("warn", trAs("没有可以收成小窗的窗口", "No window to shrink"))
		return
	}
	a.miniOpen(func(w macos.Win) bool { return w.PID == t.PID })
}

// miniOpenID：指定窗口（换一个窗口、撤销、融合左栏右键）。
func (a *app) miniOpenID(id uint32) { a.miniOpen(func(w macos.Win) bool { return w.ID == id }) }

// miniOpen：把屏上最靠前的一扇满足 pick 的标准窗口收成小窗；已经开着一扇就换掉。
func (a *app) miniOpen(pick func(macos.Win) bool) {
	h := fuseSys
	switch {
	case !h.Trusted():
		diag.Push("小窗: 没有辅助功能授权")
		a.showHUD("warn", trAs("小窗需要辅助功能授权", "The mini window needs Accessibility access"))
		return
	case !fuseCanCapture():
		diag.Push("小窗: 没有屏幕录制授权")
		a.showHUD("warn", trAs("小窗需要屏幕录制授权", "The mini window needs Screen Recording access"))
		fuseAllowCapture()
		return
	}
	a.miniShut("换一个窗口", true)
	m := &miniWin{host: h, busy: true}
	a.mini = m
	a.fuseWhenFree(fuseBossTries, func() bool { return a.mini == m }, func() { // 换下来的那扇还在放回原位的途中
		fuseAsync(func() {
			w, at, err := miniFind(h, pick)
			a.onMain(func() {
				if a.mini == m {
					a.miniBegin(m, w, at, err)
				}
			})
		})
	})
}

// miniFind：找到要收的窗口和它的位置；它正全屏着就先退出来，等它停稳。后台。
func miniFind(h fuseHost, pick func(macos.Win) bool) (w macos.Win, at macos.Rect, err error) {
	ws := h.Windows() // 自顶向下
	i := slices.IndexFunc(ws, pick)
	if i < 0 {
		return w, at, macos.ErrNoWindow
	}
	w = ws[i]
	full, err := h.ExitFullScreen(w.ID)
	if err != nil {
		return w, at, err
	}
	for range 30 {
		if !full {
			break
		}
		fuseSleep(100 * time.Millisecond)
		b, ok := h.Bounds(w.ID)
		full = !ok || b != at || fuseFullDisplay(b)
		at = b
	}
	at, err = h.Frame(w.ID)
	return w, at, err
}

// miniBegin：开始取画面，等第一帧。这时候还什么都没动，取不到就当没发生过。
func (a *app) miniBegin(m *miniWin, w macos.Win, at macos.Rect, err error) {
	switch {
	case errors.Is(err, macos.ErrNoWindow):
		a.miniFail(m, trAs("没有可以收成小窗的窗口", "No window to shrink"), err)
		return
	case err != nil || at.W < 1 || at.H < 1:
		a.miniFail(m, tr("这个应用暂时没有响应，稍后再试"), err)
		return
	}
	m.dock = fuseDock{ID: w.ID, PID: w.PID, App: w.App, Bundle: w.Bundle, Title: w.Title, Origin: at}
	m.ar, m.box = at.W/at.H, miniRectOf(at)
	if p := a.miniPopped; p.dock.ID == w.ID && p.dock.PID == w.PID && fuseNear(p.at, at) {
		m.dock.Origin = p.dock.Origin
	}
	m.veil.on = a.shadePrivate(w.Bundle) // 私密的先蒙上，鼠标停上去再揭开
	pic, show := miniPicture()
	m.pic = pic
	first := make(chan struct{})
	var once sync.Once
	m.feed.id = w.ID
	m.feed.frame = func(surface uintptr) {
		show(surface)
		once.Do(func() { close(first) })
	}
	m.feed.stopped = func(err error) { a.onMain(func() { a.miniCut(m, err) }) }
	m.feed.want.Store(miniPixels(m.box))
	fuseAsync(func() {
		err := m.feed.sync()
		if err == nil {
			select {
			case <-first:
			case <-time.After(miniFirst):
				err = errors.New("一直没有画面")
			}
		}
		a.onMain(func() {
			switch {
			case a.mini != m:
			case err != nil:
				a.miniFail(m, trAs("取不到这扇窗口的画面", "Can't show this window"), err)
			default:
				a.miniLand(m, at)
			}
		})
	})
}

// miniFail：没打开。
func (a *app) miniFail(m *miniWin, msg string, why error) {
	diag.Push("小窗: 没有打开: %v", why)
	a.mini = nil
	m.feed.set(0)
	a.showHUD("warn", msg)
	a.refreshTray()
}

// miniLand：有画面了。小窗盖在真窗口上出现，真窗口停到角外，小窗飞到该停的地方。
func (a *app) miniLand(m *miniWin, at macos.Rect) {
	id := m.dock.ID
	if i := slices.IndexFunc(a.fuseOwed, func(o fuseDock) bool { return o.ID == id && o.PID == m.dock.PID }); i >= 0 {
		m.dock.Origin = a.fuseOwed[i].Origin // 之前没放回去的：原位是当初记的
		a.fuseOwed = slices.Delete(a.fuseOwed, i, i+1)
	}
	var slot *fuseSlot
	if f := a.fuse; f != nil {
		if i := slices.IndexFunc(f.slots, func(s *fuseSlot) bool { return s.ID == id }); i >= 0 {
			slot = f.slots[i]
			m.dock.Origin, m.seat = slot.Origin, f.seatOf(slot)
		}
	}
	m.out = true
	if err := a.fuseSaveRestore(); err != nil { // 没记下原位就不挪：中途崩溃会回不去
		a.miniFail(m, trAs("小窗没有打开", "The mini window didn't open"), err)
		return
	}
	if slot != nil {
		a.fuseDetach(slot, "收成小窗", false)
	}
	m.screens = fuseDisplays()
	miniOpenWin(a, m)
	a.refreshTray()
	diag.Push("小窗: 打开 app=%s 窗口=%d 现在=%.0f×%.0f 原位=%.0f,%.0f %.0f×%.0f", m.dock.Bundle, id, at.W, at.H, m.dock.Origin.X, m.dock.Origin.Y, m.dock.Origin.W, m.dock.Origin.H)
	a.miniPark(m, at, true)
	a.miniFly(m, a.miniRest(m), func() {
		m.busy = false
		m.stream(m.box)
	})
}

// miniPark：真窗口（现在多大、挪不动时放回哪，都看 at）停到屏幕角外。first = 刚收起来：键盘原来在它那里的话交给下一扇，不留在看不见的窗口里。
func (a *app) miniPark(m *miniWin, at macos.Rect, first bool) {
	h, id, pid := m.host, m.dock.ID, m.dock.PID
	want := miniParkAt(m.screens, m.box, at.W, at.H)
	miniAt.Store(&want)
	next := uint32(0) // 融合开着：键盘给它的当前窗口
	if f := a.fuse; f != nil && f.cur.own == nil {
		next = f.cur.ID
	}
	names, self := fuseAppNames(), a.sys.SelfPID()
	fuseAsync(func() {
		stack := h.Stack()
		front, ok := a.sys.Frontmost()
		typing := first && ok && front.PID == pid && miniUpper(stack, pid) == id
		got, err := h.SetFrame(id, want)
		if err == nil && math.Abs(got.X-want.X) > 8 { // 应用把自己拉回了屏幕里
			err = fmt.Errorf("停在 %.0f,%.0f，不肯到 %.0f,%.0f", got.X, got.Y, want.X, want.Y)
			_, _ = h.SetFrame(id, at)
		}
		if err == nil && typing {
			for _, w := range stack {
				if next == 0 && w.Layer == 0 && !w.Shelved && w.ID != id && w.PID != self && names[w.PID] != "" && w.Frame.W >= 320 && w.Frame.H >= 200 {
					next = w.ID
				}
			}
			if next != 0 {
				_ = h.Raise(next)
			}
		}
		a.onMain(func() {
			if a.mini != m {
				return
			}
			if err != nil {
				diag.Push("小窗: 真窗口留在原处，被整个盖住时画面可能停住: %v", err)
				m.park = macos.Rect{}
				miniAt.Store(nil)
				return
			}
			m.park = got
			miniAt.Store(&got)
		})
	})
}

// miniUpper：进程 pid 最上面的那扇普通窗口（系统压在上面的小控件不算，见 Tiny）。
func miniUpper(stack []macos.StackWin, pid int32) uint32 {
	for _, w := range stack {
		if w.PID == pid && w.Layer == 0 && !w.Shelved && !w.Tiny() {
			return w.ID
		}
	}
	return 0
}

// —— 停在哪、多大 ——

// miniRest：小窗平时停的地方，按记着的屏幕、位置和大小；那块屏幕没接着就停在现在这块。一直展开着的主面板占着那里时，让到它旁边。
func (a *app) miniRest(m *miniWin) mygo.Rectangle {
	work, p := m.work(), miniPref()
	if w, ok := miniScreens()[p.Screen]; ok {
		work = w
	}
	r := p.rect(work, m.ar)
	if p.Spot != "" && a.panel != nil && a.fuse == nil && (a.pinned || a.docked) && a.panel.IsVisible() {
		r = miniClear(work, r, a.panel.Bounds())
	}
	return r
}

// miniSettle：回到该停的地方，画面跟着换成那么大。
func (a *app) miniSettle(m *miniWin) {
	r := a.miniRest(m)
	m.stream(r)
	a.miniFly(m, r, nil)
}

// stream：画面按小窗在 r 时的大小取；在工作台上藏着时不取，紫点也灭着。
func (m *miniWin) stream(r mygo.Rectangle) {
	if m.hold&miniForBoss == 0 {
		m.feed.set(miniPixels(r))
	}
}

// miniEdit：改位置或大小，记下来，小窗跟着动。
func (a *app) miniEdit(m *miniWin, f func(p *miniPrefs)) {
	if m.busy {
		return
	}
	p := *miniPref()
	size := p.Size
	if f(&p); p.Size != size { // 超出最小、最大的不记；没改大小就不动它：这扇窗口太高放不下，不等于用户要它变小
		w, _ := miniSize(p.Size, m.ar, m.work())
		p.Size = miniSizeOf(w, m.ar)
	}
	saveMiniPref(p)
	a.miniSettle(m)
}

// miniDropped：拖完松手，记住在哪块屏幕的哪里（resized = 拖的是把手，大小也记）。靠近停靠位置就停过去，否则留在原地。
func (a *app) miniDropped(m *miniWin, resized bool) {
	work := m.work()
	r := miniKeepIn(work, m.box)
	a.miniEdit(m, func(p *miniPrefs) {
		if resized {
			p.Size = miniSizeOf(r.Width, m.ar)
		}
		if p.Spot = miniNearest(work, r); p.Spot == "" {
			p.Own = miniOwnAt(work, r)
		}
		p.Screen = ""
		for id, w := range miniScreens() {
			if w == work {
				p.Screen = id
			}
		}
	})
}

// work：小窗所在屏幕的可用区域。
func (m *miniWin) work() mygo.Rectangle {
	return fuseWorkArea(mygo.Point{X: m.box.X + m.box.Width/2, Y: m.box.Y + m.box.Height/2})
}

func (m *miniWin) place(r mygo.Rectangle) {
	m.box = r
	if m.frame != nil {
		m.frame.SetBounds(r)
	}
}

// miniFly：小窗飞到 to，落定了做 then（可为 nil）。中途又飞去别处、被按住拖走时，then 不做。
func (a *app) miniFly(m *miniWin, to mygo.Rectangle, then func()) {
	m.flight++
	n, from, start := m.flight, m.box, time.Now()
	land := func() {
		m.place(to)
		if then != nil {
			then()
		}
	}
	if m.win == nil || m.hold != 0 || m.still || reduceMotionPref || from == to {
		land()
		return
	}
	go func() {
		for on := true; on; {
			time.Sleep(8 * time.Millisecond)
			mygo.RunOnMain(func() {
				if a.mini != m || m.flight != n {
					on = false
					return
				}
				e := min(1, float64(time.Since(start))/float64(miniFlyMs))
				if on = e < 1; on {
					m.place(miniLerp(from, to, float64(easeExpand(float32(e)))))
				} else {
					land()
				}
			})
		}
	}()
}

// —— 换样子、收起 ——

// homeRect：真窗口该回哪。原来那块屏幕拔掉了就摆在小窗这块屏的中间：停在角外的窗口用户够不着，不能等屏幕插回来。
func (m *miniWin) homeRect() macos.Rect {
	if o := m.dock.Origin; m.host.HasDisplay(o) {
		return o
	}
	return m.centered()
}

// centered：真窗口摆在小窗这块屏的中间，还是原来那么大。
func (m *miniWin) centered() macos.Rect {
	o, work := m.dock.Origin, m.work()
	o.W, o.H = min(o.W, float64(work.Width)), min(o.H, float64(work.Height))
	o.X, o.Y = float64(work.X)+(float64(work.Width)-o.W)/2, float64(work.Y)+(float64(work.Height)-o.H)/2
	return o
}

// miniGo：小窗长到目标那么大，真窗口在它底下摆好，小窗淡掉。
func (a *app) miniGo(to miniTo) {
	m := a.mini
	if m == nil || m.busy {
		return
	}
	if to == miniFuse && a.miniHome(m) != miniFuse {
		to = miniMain
	}
	m.busy = true
	work, want := m.work(), m.homeRect()
	switch to {
	case miniFuse:
		want = m.seat.rect()
	case miniLeft, miniRight, miniTop, miniBottom:
		want = fuseRectOf(fuseTileRect(work, map[miniTo]int{miniLeft: fuseTileLeft, miniRight: fuseTileRight, miniTop: fuseTileTop, miniBottom: fuseTileBottom}[to]))
	case miniFull: // 在小窗这块屏上全屏，同半屏
		if x, y := int(want.X+want.W/2), int(want.Y+want.H/2); x < work.X || x >= work.X+work.Width || y < work.Y || y >= work.Y+work.Height {
			want = m.centered()
		}
	case miniPop:
		want = fuseRectOf(m.box)
	}
	diag.Push("小窗: 切换：%s", miniName(to))
	m.stream(miniRectOf(want))
	a.miniFly(m, miniRectOf(want), func() {
		h, id := m.host, m.dock.ID
		fuseAsync(func() {
			got, err := miniPut(h, id, want, work, to != miniMain && to != miniFull && to != miniFuse)
			a.onMain(func() {
				switch {
				case a.mini != m:
				case err != nil || to != miniFuse:
					a.miniPlaced(m, to, got, work, err)
				default:
					m.place(miniRectOf(got))
					a.miniArrive(m)
				}
			})
		})
	})
}

// miniPut：真窗口摆到 want 并置前，返回它实际落在哪。inside = 应用不肯缩到那么小时往里收，不伸出屏幕。后台。
func miniPut(h fuseHost, id uint32, want macos.Rect, work mygo.Rectangle, inside bool) (got macos.Rect, err error) {
	if !h.OnScreen(id) { // 应用隐藏了、窗口最小化了，或在别的桌面：先叫回来，等它飞完停稳
		if err = h.Raise(id); err != nil {
			return got, err
		}
		var last macos.Rect
		for range 20 {
			b, ok := h.Bounds(id)
			if ok && b == last && h.OnScreen(id) {
				break
			}
			last = b
			fuseSleep(100 * time.Millisecond)
		}
	}
	for range 2 { // 应用正忙时再等它一次
		if got, err = h.SetFrame(id, want); !errors.Is(err, macos.ErrWindowBusy) {
			break
		}
	}
	if err != nil {
		return got, err
	}
	if in := fuseRectOf(miniKeepIn(work, miniRectOf(got))); inside && !fuseNear(in, got) {
		if at, err := h.SetFrame(id, in); err == nil {
			got = at
		}
	}
	if err := h.Raise(id); err != nil { // 摆好了只是没到最前面：不算没切成
		diag.Push("小窗: 窗口没能置前: %v", err)
	}
	return got, nil
}

// miniPlaced：真窗口摆好了（或没摆成）。
func (a *app) miniPlaced(m *miniWin, to miniTo, got macos.Rect, work mygo.Rectangle, err error) {
	if err != nil { // 真窗口还在角外：小窗回去接着播，点别的还能再试
		diag.Push("小窗: 没切换成：%s: %v", miniName(to), err)
		m.busy = false
		a.miniSettle(m)
		if !errors.Is(err, macos.ErrNoWindow) { // 窗口没了的，下一拍 miniTick 会收
			a.showHUD("warn", tr("这个应用暂时没有响应，稍后再试"))
		}
		return
	}
	h, id := m.host, m.dock.ID
	if to == miniPop {
		a.miniPopped = miniPopped{m.dock, got}
	}
	m.place(miniRectOf(got))
	a.miniEnd(m)
	if to != miniFull {
		h.Forget(id)
		return
	}
	fuseAsync(func() {
		err := miniEnterFull(id)
		if errors.Is(err, macos.ErrNoFullScreen) { // 应用没有全屏：铺满屏幕
			_, err = h.SetFrame(id, fuseRectOf(work))
		}
		if h.Forget(id); err != nil {
			a.onMain(func() {
				diag.Push("小窗: 没能进全屏: %v", err)
				a.showHUD("warn", tr("这个应用暂时没有响应，稍后再试"))
			})
		}
	})
}

// miniEnd：小窗用完了，淡掉。真窗口放不放回由调用方管。
func (a *app) miniEnd(m *miniWin) {
	a.mini = nil
	m.out = false
	miniAt.Store(nil)
	if err := a.fuseSaveRestore(); err != nil {
		diag.Push("小窗: 恢复清单没写成: %v", err)
	}
	a.refreshTray()
	m.flight++
	m.busy = true
	w := m.win
	if w == nil || m.hold != 0 || m.still || reduceMotionPref {
		if m.frame != nil {
			m.frame.Hide()
		}
		if w != nil {
			fuseAsync(w.Destroy) // 可能正在它自己的一帧里
		}
		m.feed.set(0)
		return
	}
	go func() {
		for start, e := time.Now(), 0.; e < 1; {
			time.Sleep(8 * time.Millisecond)
			e = min(1, float64(time.Since(start))/float64(miniOutMs))
			w.SetOpacity(1 - e)
		}
		w.Destroy()
		m.feed.set(0)
	}()
}

// miniClose：收起小窗，真窗口放回去（融合里来的、融合还开着就回融合，其余回原位），不抢前台。没开着时什么都不做。
func (a *app) miniClose(why string) { a.miniShut(why, false) }

// miniShut：同上。next = 接着要收另一扇。
func (a *app) miniShut(why string, next bool) {
	m := a.mini
	if m == nil {
		return
	}
	diag.Push("小窗: 收起（%s）", why)
	d, out := m.dock, m.out
	if out && a.miniSeated(m) {
		a.miniSit(m, false, next)
		return
	}
	if out {
		d.Origin = m.homeRect()
	}
	a.miniEnd(m)
	if out {
		a.fuseGiveBackAsync(m.host, []fuseDock{d})
	}
}

// miniDismiss：用户点 ✕。
func (a *app) miniDismiss(m *miniWin) {
	if m.busy {
		return
	}
	id, said := m.dock.ID, trAs("小窗已收起，窗口回到原位", "Mini window closed. The window is back.")
	if a.miniSeated(m) {
		said = trAs("小窗已收起，窗口回到融合", "Mini window closed. The window is back in Fusion.")
	}
	a.miniClose("用户点 ✕")
	a.showHUDUndo("ok", said, func() { a.miniOpenID(id) })
}

// miniYield：融合要把这扇窗口摆进去。小窗收起，交出它的原位。
func (a *app) miniYield(id uint32) (origin macos.Rect, ok bool) {
	m := a.mini
	if m == nil || m.dock.ID != id || !m.out {
		return origin, false
	}
	diag.Push("小窗: 收起（窗口加入融合）")
	a.miniEnd(m)
	return m.dock.Origin, true
}

func (a *app) miniHas(id uint32) bool { return a.mini != nil && a.mini.dock.ID == id }

// miniQuit：应用退出，真窗口放回原位。只试一次，不拖住退出；没放回的留在恢复清单里下次启动再放。
func (a *app) miniQuit() {
	m := a.mini
	if m == nil || !m.out || m.host.Locked() {
		return
	}
	a.mini = nil
	m.dock.Origin = m.homeRect()
	if err := fuseGiveBackAll(m.host, []fuseDock{m.dock})[0]; err != nil {
		diag.Push("小窗: 退出应用时没放回原位，下次启动再放: %v", err)
		a.fuseOwed = append(a.fuseOwed, m.dock)
	}
	_ = a.fuseSaveRestore()
}

// miniHold：暂时藏起来（秒切工作台、截图时隐藏 Toskr）。几个原因可以叠着，都撤了才放出来。返回这次是不是藏掉了一扇看得见的。
func (a *app) miniHold(why uint8) bool {
	m := a.mini
	if m == nil {
		return false
	}
	if m.frame == nil { // 还在等第一帧：当没打开过，免得过一会儿冒出来
		a.mini = nil
		m.feed.set(0)
		return false
	}
	seen := m.hold == 0
	m.hold |= why
	if seen {
		m.frame.Hide()
	}
	if why == miniForBoss { // 藏得久：紫点也灭掉
		m.feed.set(0)
	}
	return seen
}

func (a *app) miniUnhold(why uint8) {
	m := a.mini
	if m == nil || m.hold&why == 0 {
		return
	}
	m.hold &^= why
	m.stream(m.box)
	if m.hold == 0 {
		m.frame.ShowInactive()
	}
}

// —— 看着真窗口 ——

// miniTick：约 0.1 秒一拍（startEdgeSupervisor）。真窗口关了、藏了、被挪走、换了大小，或者用户切到了它。
// 平时只问窗口服务器，不等应用答复；看着像挪了地方，才到后台问应用。
func (a *app) miniTick() {
	m := a.mini
	if m == nil || m.busy || m.drag.edge != "" {
		return
	}
	m.tick++
	a.miniVeilTick(m)
	h, id := m.host, m.dock.ID
	if h.Locked() { // 锁着屏：所有窗口的位置都报成缩小一圈（实测九成），前台是登录窗口，都不作数
		m.system = true
		return
	}
	if pid, ok := h.Owner(id); !ok || pid != m.dock.PID {
		a.miniGone(m)
		return
	}
	if m.tick%10 == 0 && a.miniReplug(m) {
		return
	}
	if !m.retryAt.IsZero() && !fuseNow().Before(m.retryAt) {
		m.retryAt = time.Time{}
		m.stream(m.box)
	}
	if !h.OnScreen(id) {
		a.miniAway(m)
		return
	}
	b, ok := h.Bounds(id)
	if !ok || b != m.seen { // 切桌面、最小化、恢复的动画途中：等它停稳
		m.seen, m.odd = b, 0
		return
	}
	m.lost = 0
	if m.away != "" { // 从隐藏、最小化里回来了：它的应用在前台，就是用户叫它回来的
		m.left, m.system = true, true
		m.say("")
	}
	if front, ok := a.sys.Frontmost(); ok && (front.PID != m.dock.PID || miniUpper(h.Stack(), m.dock.PID) != id) {
		m.left = true
	} else if ok && m.left && !a.deliverBusy { // 正往它那里发送的等发完
		diag.Push("小窗: 切到了真窗口")
		a.miniGo(a.miniHome(m))
		return
	}
	if m.park.W == 0 || fuseNear(b, m.park) {
		if m.calm++; m.calm >= miniCalm {
			m.system, m.tries = false, 0
		}
		return
	}
	m.calm = 0
	if m.odd++; m.odd%10 != 1 { // 马上问一次，之后约 1 秒一次
		return
	}
	if slices.ContainsFunc(h.Stack(), func(w macos.StackWin) bool { return w.ID == id && w.Shelved }) { // 台前调度收到左侧了：看到的是缩略图的位置
		return
	}
	if a.miniReplug(m) {
		return
	}
	fuseAsync(func() {
		at, err := h.Frame(id) // 应用答复可能要几百毫秒：回来先看问的那件事还在不在
		a.onMain(func() {
			if err != nil || a.mini != m || m.busy || m.drag.edge != "" || h.Locked() || !h.OnScreen(id) {
				return
			}
			if now, ok := h.Bounds(id); ok && now == b {
				a.miniMoved(m, at)
			}
		})
	})
}

// miniMoved：窗口服务器说真窗口不在停的地方了，应用说它在 at。
func (a *app) miniMoved(m *miniWin, at macos.Rect) {
	switch same := math.Abs(at.X-m.park.X) <= 1 && math.Abs(at.Y-m.park.Y) <= 1; {
	case fuseNear(at, m.park): // 没动：切桌面切到一半，看到的是动画里的位置
	case !same && !m.system && miniShows(m.screens, at): // 用户或别的工具把它挪回来了：跟着它，不再动它
		diag.Push("小窗: 真窗口被挪到 %.0f,%.0f，收起小窗", at.X, at.Y)
		m.host.Forget(m.dock.ID)
		a.miniEnd(m)
	default: // 应用自己改了窗口大小，或者是系统挪的（显示回来时拉进屏幕、程序坞变高时往上推）：按现在的大小重新停过去
		diag.Push("小窗: 真窗口到了 %.0f,%.0f %.0f×%.0f，重新停靠", at.X, at.Y, at.W, at.H)
		m.ar = at.W / at.H
		if m.tries++; m.tries > miniTries { // 总有什么在挪它：不和它争，就当停在这里
			m.park = at
			miniAt.Store(&at)
		} else {
			a.miniRepark(m, at)
		}
		a.miniSettle(m)
	}
}

// miniRepark：真窗口（现在和 at 一样大）重新停到角外；停不过去就放回原位。
func (a *app) miniRepark(m *miniWin, at macos.Rect) {
	r := m.homeRect()
	r.W, r.H = at.W, at.H
	a.miniPark(m, r, false)
}

// miniReplug：屏幕接上、拔掉了，真窗口和小窗都重新停。返回屏幕是不是变了。
func (a *app) miniReplug(m *miniWin) bool {
	now := fuseDisplays()
	if slices.Equal(now, m.screens) {
		return false
	}
	diag.Push("小窗: 屏幕变了，重新停靠")
	m.screens, m.system = now, true
	if m.park.W > 0 {
		a.miniRepark(m, m.park)
	}
	a.miniSettle(m)
	return true
}

// miniAway：真窗口不在屏上了。隐藏、最小化时画面不会再动，盖一句说明；在别的桌面时画面多半照常，不挡。
// 应用自己把它收起来的（微信登录后的登录窗口）编号还在，画面却只剩一块黑：先写明，约 2 秒后还没回来就收掉小窗（用户 2026-12-25）。
func (a *app) miniAway(m *miniWin) {
	if m.lost++; m.lost%20 != 1 { // 刚不见时问一次，之后约 2 秒一次
		return
	}
	h, id, again := m.host, m.dock.ID, m.lost > 1
	fuseAsync(func() {
		why := h.Absence(id) // 要等应用答复
		folded := h.Folded(id)
		a.onMain(func() {
			if a.mini != m || m.busy || h.OnScreen(id) {
				return
			}
			if !again {
				diag.Push("小窗: 真窗口不在屏上了，原因=%d 应用自己收起=%v", why, folded)
			}
			if folded && again {
				a.miniClose("应用把真窗口收起来了")
				a.showHUD("info", fmt.Sprintf(trAs("%s 收起了这扇窗口，小窗已关闭", "%s put this window away. Mini window closed."), m.dock.App))
				return
			}
			m.say(map[bool]string{true: trAs("窗口已隐藏", "Window hidden")}[folded || why == macos.HiddenWindow])
		})
	})
}

func (m *miniWin) say(s string) {
	if m.away != s {
		m.away = s
		m.repaint()
	}
}

func (m *miniWin) repaint() {
	if m.win != nil {
		m.win.Invalidate()
	}
}

// miniGone：真窗口关掉了。
func (a *app) miniGone(m *miniWin) {
	diag.Push("小窗: 真窗口关掉了")
	m.host.Forget(m.dock.ID)
	a.miniEnd(m)
	a.showHUD("info", fmt.Sprintf(trAs("%s 的窗口已关闭，小窗收起", "%s closed its window"), m.dock.App))
}

// miniCut：系统停掉了取画面，或者没换成要的大小、没重新开成。
func (a *app) miniCut(m *miniWin, err error) {
	m.feed.drop()
	if a.mini != m || !m.out {
		return
	}
	diag.Push("小窗: 取画面被停掉: %v", err)
	switch pid, ok := m.host.Owner(m.dock.ID); {
	case !ok || pid != m.dock.PID:
		a.miniGone(m)
	case errors.Is(err, macos.ErrStreamRefused) || !fuseCanCapture(): // 用户在菜单栏停掉，或撤了授权
		a.miniClose("停止了屏幕录制")
		a.showHUD("info", trAs("已停止取画面，小窗收起", "Screen capture stopped. Mini window closed."))
	default: // 锁屏、睡眠、换显示器
		m.retries++
		m.retryAt = fuseNow().Add(min(time.Duration(m.retries)*time.Second, 5*time.Second))
	}
}

// miniVeilTick：私密名单里的应用收成小窗，画面和它的窗口一样自动蒙上、停上去才看得到（fusion_shade.go 同一套规则）。
func (a *app) miniVeilTick(m *miniWin) {
	private := a.shadePrivate(m.dock.Bundle)
	p, b := fuseCursor(), m.box
	over := p.X >= b.X && p.X < b.X+b.Width && p.Y >= b.Y && p.Y < b.Y+b.Height
	forced := private && (a.shade.why(m.dock.Bundle, true, false) != shadeOpen || shadeIdleSec() >= shadeAway)
	if on := m.veil.want(fuseNow(), over, false, forced, private); on != m.veil.on {
		m.veil.on = on
		m.repaint()
	}
}

// —— 取画面 ——

// miniStream 是一条正在取画面的流（*macos.WindowStream）。
type miniStream interface {
	Resize(pw, ph, fps int) error
	Close()
}

// 测试替换。
var (
	miniStart = func(id uint32, pw, ph int, frame func(uintptr), stopped func(error)) (miniStream, error) {
		s, err := macos.StartWindowStream(id, pw, ph, miniFPS, frame, nil, stopped)
		if err != nil {
			return nil, err
		}
		return s, nil
	}
	miniPicture = func() (ui.ImageSource, func(surface uintptr)) {
		t := native.NewTexture()
		return t, t.Present
	}
	miniEnterFull = macos.EnterWindowFullScreen
	miniWatchers  = macos.ScreenWatched
	miniScale     = func(p mygo.Point) float64 { return mygo.Screen.DisplayNearestPoint(p).ScaleFactor }
	// miniScreens：接着的屏幕，拔掉重插也不变的编号 → 可用区域。
	miniScreens = func() map[string]mygo.Rectangle {
		out := map[string]mygo.Rectangle{}
		for _, s := range macos.OnlineScreens() {
			for _, d := range mygo.Screen.Displays() {
				if s.UUID != "" && d.ID == int64(s.ID) {
					out[s.UUID] = d.WorkArea
				}
			}
		}
		return out
	}
)

// miniFeed 管着取画面的流。开、改大小、停都要等系统答复，在后台一次做一件；界面线程只说现在要多大。
type miniFeed struct {
	id      uint32
	frame   func(surface uintptr)
	stopped func(error)
	want    atomic.Uint64 // 要多少像素（宽<<32 | 高）；0 = 不取

	mu  sync.Mutex // 守着下面两个，开 / 改 / 停期间一直拿着
	s   miniStream
	got uint64
}

func (f *miniFeed) set(px uint64) {
	if f.want.Swap(px) != px {
		fuseAsync(func() {
			if err := f.sync(); err != nil {
				f.stopped(err)
			}
		})
	}
}

// sync：把流调成现在要的样子。排着队的几次都读最新的 want，做完就是最后说的那个。后台。
func (f *miniFeed) sync() error {
	f.mu.Lock()
	defer f.mu.Unlock()
	want := f.want.Load()
	w, h := int(want>>32), int(want&math.MaxUint32)
	switch {
	case want == f.got:
		return nil
	case want == 0:
		f.close()
		return nil
	case f.s != nil:
		if err := f.s.Resize(w, h, miniFPS); err != nil {
			return err
		}
	default:
		miniLooks(true)
		s, err := miniStart(f.id, w, h, f.frame, f.stopped)
		if err != nil {
			miniLooks(false)
			return err
		}
		f.s = s
	}
	f.got = want
	return nil
}

// drop：系统已经停掉的流，收拾干净；下次 set 会重新开。
func (f *miniFeed) drop() {
	f.want.Store(0)
	fuseAsync(func() { _ = f.sync() })
}

func (f *miniFeed) close() {
	if f.s != nil {
		f.s.Close()
		miniLooks(false)
	}
	f.s, f.got = nil, 0
}

// miniPixels：小窗在 r 时画面取多少像素。
func miniPixels(r mygo.Rectangle) uint64 {
	k := miniScale(mygo.Point{X: r.X + r.Width/2, Y: r.Y + r.Height/2})
	k = min(max(k, 1), miniMaxPx/float64(max(r.Width, r.Height, 1)))
	return uint64(math.Round(float64(r.Width)*k))<<32 | uint64(math.Round(float64(r.Height)*k))
}

// 系统的「有程序在看屏幕」标志分不出是谁在看（实测：小窗取着画面时，别的程序也开始看，不会再来通知）。
// 小窗自己不算：取画面期间按开始之前的样子答。代价是这期间才开始的共享屏幕认不出来。
var miniLooking struct {
	sync.Mutex
	n      int  // 几条流在取：换一个窗口时，新旧两条会叠一小会儿
	before bool // 头一条开始之前就有人在看
}

func miniLooks(on bool) {
	l := &miniLooking
	l.Lock()
	defer l.Unlock()
	if !on {
		l.n--
		return
	}
	if l.n++; l.n == 1 {
		l.before = miniWatchers()
	}
}

// screenWatched：有别的程序在看屏幕。后台也调。
func screenWatched() bool {
	l := &miniLooking
	l.Lock()
	defer l.Unlock()
	if l.n > 0 {
		return l.before
	}
	return miniWatchers()
}

// miniAt：真窗口停在角外的哪。伴随停靠的后台循环也读：面板不能跟着它跑到屏幕角上。
var miniAt atomic.Pointer[macos.Rect]

func miniParked(r macos.Rect) bool {
	p := miniAt.Load()
	return p != nil && math.Abs(r.X-p.X) <= 1 && math.Abs(r.W-p.W) <= 1
}

// —— 记住的位置、大小、快捷键 ——

// miniPrefs：小窗停在哪、多大，改了就存，重启后照旧。另存一个小文件，不进设置：设置多一个字段就要升数据格式，旧版打开会变成只读。
type miniPrefs struct {
	Spot   string      `json:"spot"`             // 停靠位置（miniSpots）；空 = 停在 Own
	Own    *[2]float64 `json:"own,omitempty"`    // 拖到的位置：左边、上边的空当各占全部空当的多少，换大小、换屏幕都还在差不多的地方
	Screen string      `json:"screen,omitempty"` // 上次拖到哪块屏幕（miniScreens 的编号）；空 = 没拖过，停在窗口所在的屏幕
	Size   int         `json:"size"`             // 见 miniSize
	Key    string      `json:"key,omitempty"`    // 「收成小窗」快捷键
}

var miniSaved struct {
	path string
	p    miniPrefs
}

func miniPrefPath() string { return filepath.Join(filepath.Dir(fuseRestorePath()), "mini-window.json") }

// miniPref：现在的偏好。只读，要改用 saveMiniPref。
func miniPref() *miniPrefs {
	if path := miniPrefPath(); miniSaved.path != path {
		p := miniPrefs{}
		if raw, err := os.ReadFile(path); err == nil {
			_ = json.Unmarshal(raw, &p)
		}
		if p.Spot == "" && p.Own == nil || p.Spot != "" && !slices.Contains(miniSpots[:], p.Spot) {
			p.Spot = miniBR
		}
		if p.Size <= 0 {
			p.Size = miniMedium
		}
		miniSaved.path, miniSaved.p = path, p
	}
	return &miniSaved.p
}

func saveMiniPref(p miniPrefs) {
	_ = miniPref() // 路径换了先读一遍，不然下次读会盖掉
	if p == miniSaved.p {
		return
	}
	miniSaved.p = p
	raw, _ := json.Marshal(p)
	if err := fuseReplaceFile(miniPrefPath(), raw); err != nil {
		diag.Push("小窗: 位置和大小没记下来: %v", err)
	}
}

func miniKeyOf(store.Settings) string { return miniPref().Key }

func setMiniKey(_ *store.Settings, acc string) {
	p := *miniPref()
	p.Key = acc
	saveMiniPref(p)
}
