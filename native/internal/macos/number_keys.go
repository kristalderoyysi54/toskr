//go:build darwin

package macos

import (
	"slices"

	"github.com/ebitengine/purego"
)

// 只挂到指定进程的按键派发队列。主线程装卸和回调，不改变全局只读监听。
var (
	numberPorts    = map[int32]uintptr{}
	numberCallback uintptr
	numberHandler  func(int32, int, bool) bool
	createPIDTap   func(int32, uint32, uint32, uint64, uintptr, uintptr) uintptr
	invalidatePort func(uintptr)
)

// NumberModifiers 序号提示与实际切换使用同一组修饰键。
func NumberModifiers(flags uint64) bool {
	const fn = 0x800000
	return flags&(FlagCommand|FlagOption|FlagShift|FlagControl|fn) == FlagCommand
}

// NumberZero 是数字行 ⌘0 的回调标识，前九项为 ⌘1–9 的槽位序号。
const NumberZero = 9

func numberIndex(key int64, flags uint64) int {
	if !NumberModifiers(flags) {
		return -1
	}
	// ANSI 数字行物理键位并不连续，保留小键盘。
	return slices.Index([]int64{18, 19, 20, 21, 23, 22, 26, 28, 25, 29}, key)
}

func numberEvent(_ uintptr, typ uint32, ev, info uintptr) uintptr {
	pid := int32(info)
	port := numberPorts[pid]
	if port == 0 {
		return ev
	}
	if typ == tapDisabledByTimeout || typ == tapDisabledByUserInput {
		CGEventTapEnable(port, true)
		return ev
	}
	if typ != EventKeyDown || numberHandler == nil {
		return ev
	}
	idx := numberIndex(CGEventGetIntegerValueField(ev, fieldKeycode), CGEventGetFlags(ev))
	const autoRepeat = 8
	if idx >= 0 && CGEventGetIntegerValueField(ev, fieldSourceUser) != SynthMarker && numberHandler(pid, idx, CGEventGetIntegerValueField(ev, autoRepeat) != 0) {
		return 0
	}
	return ev
}

// SetNumberKeys 按进程增量注册，返回未能注册的进程号。传 nil 释放所有注册。
func SetNumberKeys(pids []int32, handler func(int32, int, bool) bool) (failed []int32) {
	numberHandler = handler
	for pid, port := range numberPorts {
		if !slices.Contains(pids, pid) {
			delete(numberPorts, pid)
			invalidatePort(port)
			CFRelease(port)
		}
	}
	for _, pid := range pids {
		if pid <= 0 || numberPorts[pid] != 0 {
			continue
		}
		if numberCallback == 0 {
			load()
			purego.RegisterLibFunc(&createPIDTap, cg, "CGEventTapCreateForPid")
			purego.RegisterLibFunc(&invalidatePort, cf, "CFMachPortInvalidate")
			numberCallback = purego.NewCallback(numberEvent)
		}
		port := createPIDTap(pid, 0, 0, 1<<EventKeyDown, numberCallback, uintptr(pid))
		if port == 0 {
			failed = append(failed, pid)
			continue
		}
		numberPorts[pid] = port
		src := CFMachPortCreateRunLoopSource(0, port, 0)
		CFRunLoopAddSource(CFRunLoopGetCurrent(), src, kCFRunLoopCommonModes)
		CFRelease(src)
		CGEventTapEnable(port, true)
	}
	return
}
