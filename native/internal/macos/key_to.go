//go:build darwin

package macos

import (
	"encoding/binary"
	"sync"
	"time"

	"github.com/ebitengine/purego"
)

// 把键盘交给别的应用的某一扇窗口，不置前它、不动窗口的前后。
// 后台应用收不到 ⌘V（实测 Chromium 和原生文本框都丢掉），辅助功能写选中文字在 Chromium 里报成功却没写进去，
// 所以拖文字到融合左栏图标时，让目标短暂成为前台进程，贴完再用同一个函数把键盘交回去。做法同 yabai 的 focus without raise。

type procSerial struct{ hi, lo uint32 }

var (
	keyToOnce    sync.Once
	procForPID   func(pid int32, out *procSerial) int32
	slpsSetFront func(to *procSerial, window, options uint32) int32
	slpsPost     func(to *procSerial, record *[0xf8]byte) int32
)

func loadKeyTo() {
	loadWinhost()
	keyToOnce.Do(func() {
		sky, err := purego.Dlopen("/System/Library/PrivateFrameworks/SkyLight.framework/SkyLight", purego.RTLD_NOW)
		if err != nil {
			return
		}
		for _, f := range []struct {
			lib  uintptr
			name string
			fn   any
		}{{ax, "GetProcessForPID", &procForPID}, {sky, "_SLPSSetFrontProcessWithOptions", &slpsSetFront}, {sky, "SLPSPostEventRecordTo", &slpsPost}} {
			if p, err := purego.Dlsym(f.lib, f.name); err == nil && p != 0 {
				purego.RegisterFunc(f.fn, p)
			}
		}
	})
}

// KeyTo：键盘从 from 应用的 fromWindow 交给 pid 应用的 window。系统没有这几个接口或进程已退出时返回 false，什么都没做。
func KeyTo(pid int32, window uint32, from int32, fromWindow uint32) bool {
	loadKeyTo()
	var to procSerial
	if procForPID == nil || slpsSetFront == nil || slpsPost == nil || window == 0 || procForPID(pid, &to) != 0 {
		return false
	}
	if pid == from && fromWindow != 0 { // 同一应用的两扇：先告诉它原来那扇不再是键盘窗口
		slpsPost(&to, keyRecord(0x0d, fromWindow, 0x8a, 2))
		time.Sleep(10 * time.Millisecond)
		slpsPost(&to, keyRecord(0x0d, window, 0x8a, 1))
	}
	const userGenerated = 0x200
	if slpsSetFront(&to, window, userGenerated) != 0 {
		return false
	}
	for _, kind := range []byte{1, 2} { // 一对落在窗口外的按下 / 松开：只让它成为键盘窗口，不点中任何东西
		r := keyRecord(kind, window, 0x3a, 0x10)
		for i := 0x20; i < 0x30; i++ {
			r[i] = 0xff
		}
		slpsPost(&to, r)
	}
	return true
}

func keyRecord(kind byte, window uint32, at int, v byte) *[0xf8]byte {
	r := &[0xf8]byte{4: 0xf8, 8: kind}
	binary.LittleEndian.PutUint32(r[0x3c:], window)
	r[at] = v
	return r
}

// KeyWindow：应用 pid 自己记着的键盘窗口，读不到为 0。
func KeyWindow(pid int32) (id uint32) {
	loadWinhost()
	app := axUIElementCreateApplication(pid)
	if app == 0 {
		return 0
	}
	defer CFRelease(app)
	axUIElementSetMessagingTimeout(app, axMessagingTimeout)
	if win := copyAttr(app, "AXFocusedWindow"); win != 0 {
		defer CFRelease(win)
		if axUIElementGetWindow(win, &id) != 0 {
			return 0
		}
	}
	return id
}
