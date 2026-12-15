//go:build darwin

package macos

import (
	"slices"
	"strings"
	"time"
)

const ClaudeDesktop = "com.anthropic.claudefordesktop"

// PasteTarget 只活在一次发送中。窗口号来自融合时的选择；普通 Claude 发送在激活后锁定窗口。
type PasteTarget struct {
	app, field uintptr
	pid        int32
	window     uint32
	claude     bool
	searched   bool
}

func NewPasteTarget(app FrontApp, window uint32) *PasteTarget {
	loadDraft()
	t := &PasteTarget{pid: app.PID, window: window, claude: app.BundleID == ClaudeDesktop, app: axUIElementCreateApplication(app.PID)}
	if t.app != 0 {
		axUIElementSetMessagingTimeout(t.app, axMessagingTimeout)
		if t.claude {
			// Electron 未建立辅助功能树时只能看到外层窗口。
			key := cfString("AXManualAccessibility")
			axSetAttr(t.app, key, kCFBooleanTrue)
			CFRelease(key)
		}
	}
	return t
}

func (t *PasteTarget) Close() {
	if t.field != 0 {
		CFRelease(t.field)
	}
	if t.app != 0 {
		CFRelease(t.app)
	}
}

func (t *PasteTarget) focusedWindow() uintptr {
	if t.app == 0 {
		return 0
	}
	win := copyAttr(t.app, "AXFocusedWindow")
	if win == 0 {
		return 0
	}
	var id uint32
	if axUIElementGetWindow(win, &id) != 0 || id == 0 || (t.window != 0 && id != t.window) {
		CFRelease(win)
		return 0
	}
	t.window = id
	return win
}

// 仅识别已聚焦的多行输入，或 Claude 网页编辑器自身标记。搜索、密码框和终端不能接收。
func claudeEditor(el uintptr, role string, focused bool) bool {
	if role != "AXTextArea" && role != "AXGroup" && role != "AXTextField" {
		return false
	}
	if elString(el, "AXSubrole") == "AXSecureTextField" {
		return false
	}
	if focused && role == "AXTextArea" {
		return !terminalField(el)
	}
	return hasEditorClass(el, "prosemirror", "tiptap") && !terminalField(el)
}

func hasEditorClass(el uintptr, names ...string) bool {
	classes := copyAttr(el, "AXDOMClassList")
	if classes == 0 {
		return false
	}
	defer CFRelease(classes)
	if CFGetTypeID(classes) != cfArrayGetTypeID() {
		return false
	}
	for i := range axArrCount(classes) {
		val := axArrAt(classes, i)
		if val != 0 && CFGetTypeID(val) == CFStringGetTypeID() {
			name := strings.ToLower(goString(val))
			if slices.Contains(names, name) {
				return true
			}
		}
	}
	return false
}

func (t *PasteTarget) Ready() bool {
	win := t.focusedWindow()
	if win == 0 {
		return false
	}
	defer CFRelease(win)
	if !t.claude {
		return true
	}
	field := copyAttr(t.app, "AXFocusedUIElement")
	if field != 0 {
		defer CFRelease(field)
		role := elString(field, "AXRole")
		if claudeEditor(field, role, true) {
			if !t.owns(field) {
				return false
			}
			if t.field == 0 {
				t.field = CFRetain(field)
			}
			return draftEqual(field, t.field)
		}
		switch role {
		case "AXTextField", "AXTextArea", "AXComboBox", "AXMenuItem":
			return false
		}
	}
	if t.searched || t.field != 0 {
		return false
	}
	// 焦点留在页面按钮时，只尝试一次唯一可见的已知编辑器。没有标记就让用户点回输入框。
	deadline := time.Now().Add(250 * time.Millisecond)
	var editor uintptr
	seenWeb, ambiguous := false, false
	visits := 0
	bounds, ok := elFrame(win)
	if !ok {
		return false
	}
	walk(win, 800, 40, func(el uintptr) bool {
		visits++
		if visits >= 800 || time.Now().After(deadline) {
			ambiguous = true
			return true
		}
		role := elString(el, "AXRole")
		if role == "AXWebArea" {
			seenWeb = true
		}
		if !seenWeb || !claudeEditor(el, role, false) {
			return false
		}
		if frame, ok := elFrame(el); !ok || frame.W <= 0 || !rowVisible(frame, bounds) {
			return false
		}
		if editor != 0 {
			ambiguous = true
			return true
		}
		editor = CFRetain(el)
		return false
	})
	t.searched = seenWeb
	if editor != 0 {
		defer CFRelease(editor)
		if !ambiguous && t.owns(editor) {
			front, ok := Frontmost()
			if !ok || front.PID != t.pid {
				return false
			}
			// 查找期间用户可能已经主动切换了窗口或焦点，不能再把光标拉回来。
			now := t.focusedWindow()
			if now == 0 {
				return false
			}
			CFRelease(now)
			next := copyAttr(t.app, "AXFocusedUIElement")
			if next != 0 {
				defer CFRelease(next)
			}
			if next != field && (next == 0 || field == 0 || !draftEqual(next, field)) {
				return false
			}
			key := cfString("AXFocused")
			defer CFRelease(key)
			if axSetAttr(editor, key, kCFBooleanTrue) == 0 {
				t.field = CFRetain(editor)
			}
		}
	}
	return false
}

func (t *PasteTarget) owns(el uintptr) bool {
	owner := copyAttr(el, "AXWindow")
	if owner == 0 {
		return false
	}
	defer CFRelease(owner)
	var id uint32
	return axUIElementGetWindow(owner, &id) == 0 && id == t.window
}

func (t *PasteTarget) Valid() bool {
	win := t.focusedWindow()
	if win == 0 {
		return false
	}
	CFRelease(win)
	if !t.claude {
		return true
	}
	field := copyAttr(t.app, "AXFocusedUIElement")
	if field == 0 {
		return false
	}
	defer CFRelease(field)
	return t.field != 0 && draftEqual(field, t.field) && t.owns(field)
}

func (t *PasteTarget) FocusedValue() (string, bool) {
	if !t.claude {
		return FocusedValue()
	}
	if t.field == 0 {
		return "", false
	}
	v := copyAttr(t.field, "AXValue")
	if v == 0 {
		return "", false
	}
	defer CFRelease(v)
	if CFGetTypeID(v) != CFStringGetTypeID() {
		return "", false
	}
	return goString(v), true
}

func (t *PasteTarget) PostKey(key uint16, flags uint64) {
	postToPID(t.pid, key, flags)
}
