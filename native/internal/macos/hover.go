//go:build darwin

package macos

import "github.com/ebitengine/purego/objc"

// NSTrackingArea 的生效范围位（四选一）。
const (
	trackFirstResponder = 0x10
	trackKeyWindow      = 0x20
	trackActiveApp      = 0x40
	trackAlways         = 0x80
)

// HoverAlways 让窗口里的视图在本应用不在前台时也收到鼠标移进 / 移出 / 移动（悬停）。
// mygo 的绘制视图用「仅活跃应用」（NSTrackingActiveInActiveApp）跟踪鼠标：面板是不激活应用的浮窗，
// 发送后焦点交回目标应用、或用户点去别的应用后，面板还开着却收不到悬停——行的悬停态、侧边速览都不出（用户 2026-11-30）。
// 这里把这类跟踪区换成「始终」（NSTrackingActiveAlways），其余选项、所有者、范围不变。返回换掉了几个。主线程调用。
func HoverAlways(nsWindow uintptr) int {
	if nsWindow == 0 {
		return 0
	}
	load()
	n := 0
	withPool(func() {
		var walk func(v objc.ID)
		walk = func(v objc.ID) {
			if v == 0 {
				return
			}
			areas := objc.Send[objc.ID](v, sel("trackingAreas"))
			var old []objc.ID
			for i, c := uint(0), objc.Send[uint](areas, sel("count")); i < c; i++ {
				ta := objc.Send[objc.ID](areas, sel("objectAtIndex:"), i)
				if objc.Send[uint](ta, sel("options"))&trackActiveApp != 0 && objc.Send[objc.ID](ta, sel("owner")) == v {
					old = append(old, ta)
				}
			}
			for _, ta := range old {
				opts := objc.Send[uint](ta, sel("options"))&^(trackFirstResponder|trackKeyWindow|trackActiveApp) | trackAlways
				rect := objc.Send[cgRect](ta, sel("rect"))
				nt := class("NSTrackingArea").Send(sel("alloc")).Send(sel("initWithRect:options:owner:userInfo:"), rect, opts, v, objc.ID(0))
				v.Send(sel("removeTrackingArea:"), ta) // 原来的仍归 mygo 持有（它销毁视图时自己移除、释放）
				v.Send(sel("addTrackingArea:"), nt)
				nt.Send(sel("release"))
				n++
			}
			subs := objc.Send[objc.ID](v, sel("subviews"))
			for i, c := uint(0), objc.Send[uint](subs, sel("count")); i < c; i++ {
				walk(objc.Send[objc.ID](subs, sel("objectAtIndex:"), i))
			}
		}
		walk(objc.Send[objc.ID](objc.ID(nsWindow), sel("contentView")))
	})
	return n
}
