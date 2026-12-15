//go:build darwin

package macos

// PasteFocus 是发送前只读检查的结果，不能代替真正粘贴时的窗口与焦点校验。
type PasteFocus int

const (
	PasteUnknown PasteFocus = iota
	PasteReady
	PasteUnfocused
	PasteOtherWindow
)

// CheckPasteFocus 只查目标进程的窗口和控件角色，不激活应用，不移动光标，也不读取输入内容。
func CheckPasteFocus(target FrontApp, window uint32) PasteFocus {
	if !AXTrusted(false) {
		return PasteUnknown
	}
	loadWinhost()
	app := axUIElementCreateApplication(target.PID)
	if app == 0 {
		return PasteUnknown
	}
	defer CFRelease(app)
	axUIElementSetMessagingTimeout(app, axMessagingTimeout)
	win := copyAttr(app, "AXFocusedWindow")
	if win == 0 {
		return PasteUnknown
	}
	defer CFRelease(win)
	var id uint32
	if axUIElementGetWindow(win, &id) != 0 || id == 0 {
		return PasteUnknown
	}
	if window != 0 && id != window {
		return PasteOtherWindow
	}
	field := copyAttr(app, "AXFocusedUIElement")
	if field == 0 {
		return PasteUnknown
	}
	defer CFRelease(field)
	axUIElementSetMessagingTimeout(field, axMessagingTimeout)
	role := elString(field, "AXRole")
	switch elString(field, "AXSubrole") {
	case "AXSecureTextField", "AXSearchField":
		return PasteUnfocused
	}
	switch role {
	case "", "AXUnknown", "AXWebArea", "AXWindow":
		return PasteUnknown
	}
	if target.BundleID == ClaudeDesktop {
		if !claudeEditor(field, role, true) {
			return PasteUnfocused
		}
	} else {
		switch role {
		case "AXTextField", "AXTextArea":
			if terminalField(field) {
				return PasteUnknown
			}
		default:
			return PasteUnfocused
		}
	}
	if enabled := copyAttr(field, "AXEnabled"); enabled != 0 {
		defer CFRelease(enabled)
		if !cfBooleanGetValue(enabled) {
			return PasteUnfocused
		}
	}
	if !(&PasteTarget{window: id}).owns(field) {
		return PasteUnknown
	}
	return PasteReady
}
