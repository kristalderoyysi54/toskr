package main

import (
	"time"

	"github.com/egoist/mygo"

	"github.com/toskr/native/internal/macos"
)

// 监督循环每 0.1 秒要看一遍屏上所有窗口。这一问平时 3–8ms，别的应用正被叫到最上面时窗口服务器会堵住约半秒，
// 放在界面线程上问，动画就跟着停（用户 2026-12-19：动效不顺滑；真机日志里换窗口的遮罩停过 533ms）。
// 所以先在后台问好，再回界面线程走这一拍；fuseTick 本身不变，没有备好的就自己问。

// fuseQuietMain：回界面线程，不触发重绘（onMain 会让面板重画一次）。测试里换掉。
var fuseQuietMain = func(fn func()) { mygo.RunOnMain(fn) }

// fuseLook：查窗口期间这些变了，查回来的位置和叠放顺序就对不上现在的融合。
type fuseLook struct {
	stage                                 macos.Rect
	frame                                 mygo.Rectangle
	frameID                               uint32
	cur, want                             *fuseSlot
	split                                 *fuseSplit
	slots                                 int
	asked, wantAt                         time.Time
	placing, aligning, adrift, tow, cover bool
}

func (f *fusion) look() fuseLook {
	return fuseLook{f.stage, f.frame, f.frameID, f.cur, f.want, f.split, len(f.slots), f.askedAt, f.wantAt,
		f.placing, f.aligning, f.adrift, f.tow.on, f.cover}
}

// fuseSupervise：监督循环的一拍（界面线程）。后台还没查完就跳过这一拍。
func (a *app) fuseSupervise() {
	f := a.fuse
	if f == nil || f.shot || f.resize != nil { // 这几种不看别的窗口；拖边缩放要跟手，也不能晚
		a.fuseTick()
		return
	}
	if f.reading {
		return
	}
	f.reading = true
	before, h, ask := f.look(), f.host, a.shadeAsk()
	fuseAsync(func() {
		stack := h.Stack()
		var sight *shadeSight
		if ask != nil {
			sight = ask(h, stack)
		}
		fuseQuietMain(func() {
			f.reading = false
			if a.fuse != f {
				return
			}
			if before != f.look() { // 查的时候融合变了：作废，下一拍重查。拖着走时位置一直在变，不能每次都作废
				if f.stale++; f.stale < 2 {
					return
				}
				f.stale = 0
				a.fuseTick()
				return
			}
			f.stale, f.ahead = 0, &stack
			a.fuseTick()
			f.ahead = nil
			a.shadeTick(sight)
		})
	})
}

// fuseStackNow：屏上的窗口，自顶向下。这一拍后台已经查好的直接用。
func (a *app) fuseStackNow(h fuseHost) []macos.StackWin {
	if f := a.fuse; f != nil && f.ahead != nil {
		return *f.ahead
	}
	return h.Stack()
}
