//go:build darwin

package macos

import (
	"strings"
	"sync"
	"time"

	"github.com/ebitengine/purego"
)

var (
	draftOnce  sync.Once
	draftEqual func(a, b uintptr) bool
	draftPost  func(pid int32, ev uintptr)
)

// DraftField 在一次填入事务里保留首次确认的输入框，避免同进程切窗口、同窗口切控件后误填。
type DraftField struct{ field uintptr }

func (d *DraftField) Close() {
	if d.field != 0 {
		CFRelease(d.field)
		d.field = 0
	}
}

func loadDraft() {
	loadWinhost()
	draftOnce.Do(func() {
		purego.RegisterLibFunc(&draftEqual, cf, "CFEqual")
		purego.RegisterLibFunc(&draftPost, cg, "CGEventPostToPid")
	})
}

func (d *DraftField) Value(pid int32, window uint32) (string, bool) {
	loadDraft()
	app := axUIElementCreateApplication(pid)
	if app == 0 {
		return "", false
	}
	defer CFRelease(app)
	axUIElementSetMessagingTimeout(app, axMessagingTimeout)
	win := copyAttr(app, "AXFocusedWindow")
	if win == 0 {
		return "", false
	}
	defer CFRelease(win)
	var id uint32
	if axUIElementGetWindow(win, &id) != 0 || id != window {
		return "", false
	}
	if d.field == 0 { // 跨客户端续接时，目标 Electron 窗口可能还没有启用辅助功能树。
		key := cfString("AXManualAccessibility")
		axSetAttr(app, key, kCFBooleanTrue)
		CFRelease(key)
	}
	field := copyAttr(app, "AXFocusedUIElement")
	if field == 0 {
		return "", false
	}
	defer CFRelease(field)
	axUIElementSetMessagingTimeout(field, axMessagingTimeout)
	if d.field != 0 && !draftEqual(field, d.field) {
		return "", false
	}
	owner := copyAttr(field, "AXWindow")
	if owner == 0 {
		return "", false
	}
	defer CFRelease(owner)
	if axUIElementGetWindow(owner, &id) != 0 || id != window || elString(field, "AXRole") != "AXTextArea" {
		return "", false
	}
	if terminalField(field) {
		return "", false
	}
	value := copyAttr(field, "AXValue")
	if value == 0 {
		return "", false
	}
	defer CFRelease(value)
	if CFGetTypeID(value) != CFStringGetTypeID() {
		return "", false
	}
	if d.field == 0 {
		d.field = CFRetain(field)
	}
	return goString(value), true
}

// Codex 同一窗口也可打开内置终端，xterm 的辅助输入区在辅助功能树中同样是 AXTextArea。
func terminalField(field uintptr) bool {
	desc := strings.ToLower(elString(field, "AXDescription") + " " + elString(field, "AXTitle"))
	if strings.Contains(desc, "terminal") || strings.Contains(desc, "终端") || strings.Contains(desc, "終端") {
		return true
	}
	classes := copyAttr(field, "AXDOMClassList")
	if classes == 0 {
		return false
	}
	defer CFRelease(classes)
	if CFGetTypeID(classes) == cfArrayGetTypeID() {
		for i := range axArrCount(classes) {
			name := axArrAt(classes, i)
			if name != 0 && CFGetTypeID(name) == CFStringGetTypeID() && strings.Contains(strings.ToLower(goString(name)), "xterm") {
				return true
			}
		}
	}
	return false
}

// Paste 定向发给已经核对过的应用，按键不会随前台切换落入另一个应用。
func (d *DraftField) Paste(pid int32) {
	if d.field == 0 {
		return
	}
	postToPID(pid, KeyV, FlagCommand)
}

func postToPID(pid int32, key uint16, flags uint64) bool {
	for _, down := range []bool{true, false} {
		ev := CGEventCreateKeyboardEvent(0, key, down)
		if ev == 0 {
			return false
		}
		CGEventSetFlags(ev, flags)
		CGEventSetIntegerValueField(ev, fieldSourceUser, SynthMarker)
		draftPost(pid, ev)
		CFRelease(ev)
		time.Sleep(12 * time.Millisecond)
	}
	return true
}
