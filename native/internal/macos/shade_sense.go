//go:build darwin

package macos

import (
	"sync"

	"github.com/ebitengine/purego"
	"github.com/ebitengine/purego/objc"
)

// 私密窗口自动蒙上（fusion_shade.go）要问系统的几件事。都不要授权，不取画面，也不看按了什么键。

// Screen 是接着的一块屏幕。UUID 认得出是不是同一块，拔掉重插不变；取不到时为空。
type Screen struct {
	ID      uint32
	UUID    string
	Builtin bool
}

var (
	senseOnce      sync.Once
	screenWatched  func() bool
	onlineDisplays func(max uint32, ids *uint32, n *uint32) int32
	displayBuiltin func(id uint32) bool
	displayUUID    func(id uint32) uintptr
	uuidString     func(alloc, uuid uintptr) uintptr
)

func loadSense() {
	senseOnce.Do(func() {
		load()
		optional := func(lib uintptr, name string, fn any) { // 没有这个符号就当没有这项能力
			if p, err := purego.Dlsym(lib, name); err == nil && p != 0 {
				purego.RegisterFunc(fn, p)
			}
		}
		optional(cg, "CGSIsScreenWatcherPresent", &screenWatched)
		purego.RegisterLibFunc(&onlineDisplays, cg, "CGGetOnlineDisplayList")
		purego.RegisterLibFunc(&displayBuiltin, cg, "CGDisplayIsBuiltin")
		if lib, err := purego.Dlopen("/System/Library/Frameworks/ColorSync.framework/ColorSync", purego.RTLD_NOW|purego.RTLD_GLOBAL); err == nil {
			optional(lib, "CGDisplayCreateUUIDFromDisplayID", &displayUUID)
		}
		purego.RegisterLibFunc(&uuidString, cf, "CFUUIDCreateString")
	})
}

// ScreenWatched：有别的程序正在持续取屏幕画面（共享屏幕、录屏）。系统没有公开的接口问这件事，符号缺失时总是 false。
func ScreenWatched() bool {
	loadSense()
	return screenWatched != nil && screenWatched()
}

// KeyIdleSeconds：上一次按下键盘按键距今多久。
func KeyIdleSeconds() float64 {
	load()
	return inputIdleSeconds(1, EventKeyDown)
}

// OnlineScreens：接着的全部屏幕，含镜像的那块（投影仪常是镜像，NSScreen 里看不到它）。
func OnlineScreens() []Screen {
	loadSense()
	ids := make([]uint32, 16)
	var n uint32
	if onlineDisplays(uint32(len(ids)), &ids[0], &n) != 0 {
		return nil
	}
	out := make([]Screen, 0, n)
	for _, id := range ids[:min(int(n), len(ids))] {
		s := Screen{ID: id, Builtin: displayBuiltin(id)}
		if displayUUID != nil {
			if u := displayUUID(id); u != 0 {
				str := uuidString(0, u)
				s.UUID = goString(str)
				CFRelease(str)
				CFRelease(u)
			}
		}
		out = append(out, s)
	}
	return out
}

// OwnWindowIgnoresMouse：本应用窗口号为 id 的窗口此刻是不是让鼠标穿过去。界面线程。
func OwnWindowIgnoresMouse(id uint32) bool {
	load()
	on := false
	withPool(func() {
		if w := class("NSApplication").Send(sel("sharedApplication")).Send(sel("windowWithWindowNumber:"), int(id)); w != 0 {
			on = objc.Send[bool](w, sel("ignoresMouseEvents"))
		}
	})
	return on
}
