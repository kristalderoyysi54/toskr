package macos

import (
	"sync"

	"github.com/ebitengine/purego"
)

// 组合键被别的应用占着时，普通的注册照样返回成功（2026-12-23 在 macOS 27.3 上用两个进程实测）：
// 对方也是普通注册的，按一下两边都收到；对方是独占注册的，只有它收到，我们没反应，系统也不报错。
// 只有「我们也要独占」时系统才返回 eventHotKeyExistsErr，所以拿这个来问。

type hotKeyID struct{ Signature, ID uint32 }

var (
	carbonOnce       sync.Once
	carbonTarget     func() uintptr
	carbonRegister   func(code, mods uint32, id hotKeyID, target uintptr, options uint32, ref *uintptr) int32
	carbonUnregister func(ref uintptr) int32
)

const (
	hotKeyExclusive  = 1
	hotKeyExistsErr  = -9878
	hotKeyProbeOwner = 0x546F736B // 'Tosk'
)

// HotKeyTaken：这个组合键被别的应用独占着，我们注册了也收不到。自己已经注册着的也会答 true，要先注销再问。主线程调用。
func HotKeyTaken(code int, flags uint64) bool {
	carbonOnce.Do(func() {
		lib, err := purego.Dlopen("/System/Library/Frameworks/Carbon.framework/Carbon", purego.RTLD_NOW)
		if err == nil {
			purego.RegisterLibFunc(&carbonTarget, lib, "GetApplicationEventTarget")
			purego.RegisterLibFunc(&carbonUnregister, lib, "UnregisterEventHotKey")
			purego.RegisterLibFunc(&carbonRegister, lib, "RegisterEventHotKey")
		}
	})
	if carbonRegister == nil {
		return false
	}
	var mods uint32
	for _, m := range []struct {
		flag uint64
		bit  uint32
	}{{FlagCommand, 1 << 8}, {FlagShift, 1 << 9}, {FlagOption, 1 << 11}, {FlagControl, 1 << 12}} {
		if flags&m.flag != 0 {
			mods |= m.bit
		}
	}
	var ref uintptr
	st := carbonRegister(uint32(code), mods, hotKeyID{hotKeyProbeOwner, 1}, carbonTarget(), hotKeyExclusive, &ref)
	if st == 0 {
		carbonUnregister(ref)
	}
	return st == hotKeyExistsErr
}
