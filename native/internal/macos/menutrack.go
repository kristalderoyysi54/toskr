package macos

import (
	"sync"
	"sync/atomic"
	"time"

	"github.com/ebitengine/purego"
	"github.com/ebitengine/purego/objc"
)

// 原生菜单（「…」弹出菜单、右键菜单、托盘菜单）打开期间主线程停在 AppKit 的菜单追踪循环里：
// Carbon 全局热键不送达（关掉菜单后才补发），鼠标事件也只进菜单。这里记下正在追踪的菜单，
// 供键盘监听线程判断、主线程取消。

var (
	trackingMenu  atomic.Uintptr // 正在追踪的根菜单（NSMenu*，不持有；结束通知先于菜单释放）
	trackingEnded atomic.Int64   // 上一次菜单追踪结束的时刻（UnixNano）
	menuWatchOnce sync.Once
	menuObservers [2]objc.Block // 常驻，不释放
)

// WatchMenuTracking 订阅菜单追踪的开始 / 结束通知（主线程上送达）。只生效一次。
func WatchMenuTracking() {
	menuWatchOnce.Do(func() {
		load()
		menuObservers[0] = objc.NewBlock(func(_ objc.Block, n objc.ID) { trackingMenu.Store(uintptr(n.Send(sel("object")))) })
		menuObservers[1] = objc.NewBlock(func(_ objc.Block, _ objc.ID) {
			trackingMenu.Store(0)
			trackingEnded.Store(time.Now().UnixNano())
		})
		withPool(func() {
			center := class("NSNotificationCenter").Send(sel("defaultCenter"))
			for i, name := range []string{"NSMenuDidBeginTrackingNotification", "NSMenuDidEndTrackingNotification"} {
				center.Send(sel("addObserverForName:object:queue:usingBlock:"), nsString(name), objc.ID(0), objc.ID(0), menuObservers[i])
			}
		})
	})
}

// MenuTracking：此刻有原生菜单开着。任意线程可调。
func MenuTracking() bool { return trackingMenu.Load() != 0 }

// MenuTrackingEnded：上一次原生菜单关掉的时刻；还没关过时为零值。
func MenuTrackingEnded() time.Time {
	if n := trackingEnded.Load(); n != 0 {
		return time.Unix(0, n)
	}
	return time.Time{}
}

// CancelMenuTracking 关掉正在追踪的菜单（不选任何项），返回是否关了一个。主线程调用。
func CancelMenuTracking() bool {
	m := trackingMenu.Load()
	if m == 0 {
		return false
	}
	objc.ID(m).Send(sel("cancelTrackingWithoutAnimation"))
	return true
}

// 系统缺陷（macOS 27.3 实测）：弹出菜单的位置紧挨着和另一块屏相接的边时，AppKit 会时不时把这块屏的原点多加一次，
// 菜单跑到屏幕另一头（融合左栏贴着接缝，右键菜单出现在右侧）。离左边接缝不到 28pt、右边接缝放不下菜单时会错，
// 没有相邻屏的边不会。所以弹出前先从接缝处让开。
const menuSeamGap = 36

var menuSeamOnce sync.Once

// KeepMenusOffSeams 给系统弹出菜单的那个方法包一层，对本进程所有窗口的原生菜单生效。只生效一次，主线程调用。
func KeepMenusOffSeams() {
	menuSeamOnce.Do(func() {
		load()
		lib, err := purego.Dlopen("/usr/lib/libobjc.A.dylib", purego.RTLD_NOW|purego.RTLD_GLOBAL)
		if err != nil {
			return
		}
		var method func(cls objc.Class, s objc.SEL) uintptr
		var setImpl func(m uintptr, imp objc.IMP) uintptr
		purego.RegisterLibFunc(&method, lib, "class_getInstanceMethod")
		purego.RegisterLibFunc(&setImpl, lib, "method_setImplementation")
		var was func(self objc.ID, cmd objc.SEL, item objc.ID, at cgPoint, view objc.ID) bool
		purego.RegisterFunc(&was, setImpl(method(objc.GetClass("NSMenu"), sel("popUpMenuPositioningItem:atLocation:inView:")),
			objc.NewIMP(func(self objc.ID, cmd objc.SEL, item objc.ID, at cgPoint, view objc.ID) bool {
				p := at
				if view != 0 {
					p = objc.Send[cgPoint](view, sel("convertPoint:toView:"), at, objc.ID(0))
					p = objc.Send[cgPoint](view.Send(sel("window")), sel("convertPointToScreen:"), p)
				}
				var screens []cgRect
				list := class("NSScreen").Send(sel("screens"))
				for i, n := 0, objc.Send[int](list, sel("count")); i < n; i++ {
					screens = append(screens, objc.Send[cgRect](list.Send(sel("objectAtIndex:"), i), sel("frame")))
				}
				at.X += menuSeamShift(p, objc.Send[cgPoint](self, sel("size")).X, screens)
				return was(self, cmd, item, at, view)
			})))
	})
}

// menuSeamShift：宽 w 的菜单在屏幕坐标 p 弹出，横向要挪多少才离开接缝。
func menuSeamShift(p cgPoint, w float64, screens []cgRect) float64 {
	for _, s := range screens {
		if p.X < s.X || p.X >= s.X+s.W || p.Y < s.Y || p.Y >= s.Y+s.H {
			continue
		}
		if s.X == 0 && s.Y == 0 { // 主屏的原点是 0，多加一次也不变
			return 0
		}
		x, right := p.X, s.X+s.W-w-menuSeamGap
		for _, o := range screens {
			if o.Y >= s.Y+s.H || o.Y+o.H <= s.Y {
				continue
			}
			if o.X == s.X+s.W {
				x = min(x, right)
			}
			if o.X+o.W == s.X {
				x = max(x, s.X+menuSeamGap)
			}
		}
		return x - p.X
	}
	return 0
}
