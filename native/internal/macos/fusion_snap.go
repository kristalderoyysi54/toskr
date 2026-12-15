//go:build darwin

package macos

import (
	"math"
	"runtime"
	"slices"
	"time"
)

func snapSameFrame(frame, r Rect) bool {
	return frame.W > 0 && frame.H > 0 && math.Abs(frame.X-r.X) <= 1 && math.Abs(frame.Y-r.Y) <= 1 &&
		math.Abs(frame.W-r.W) <= 1 && math.Abs(frame.H-r.H) <= 1
}

// 滚动区里的编辑器可能高于整个窗口，只吸附到它实际可见的部分。
func snapArea(role string, r, viewport, frame Rect) Rect {
	x, y := max(r.X, viewport.X), max(r.Y, viewport.Y)
	w, h := min(r.X+r.W, viewport.X+viewport.W)-x, min(r.Y+r.H, viewport.Y+viewport.H)-y
	if !(w >= 72 && h >= 36) {
		return Rect{}
	}
	switch role {
	case "AXScrollArea", "AXTextArea", "AXWebArea", "AXList", "AXTable", "AXOutline", "AXBrowser":
	case "AXGroup":
		// Electron 的对话主区常是普通组。跳过整窗包装层和单条消息。
		if w < 120 || h < frame.H*.3 || (w >= frame.W-1 && h >= frame.H-1) {
			return Rect{}
		}
	default:
		return Rect{}
	}
	return Rect{(x - frame.X) / frame.W, (y - frame.Y) / frame.H, w / frame.W, h / frame.H}
}

// FusionPanel 仅在本次融合保留原控件，不以名称或相似位置猜测替代控件。
type FusionPanel struct {
	Box  Rect
	role string
	el   uintptr
}

// AppKit 隐藏分栏后，原控件可能仍返回旧坐标和 AXParent，且不支持 AXHidden。
// 必须从父级当前公开的子项反向确认身份，避免读到占用原位的另一栏。
func snapContains(parent, child uintptr) bool {
	arr := copyAttr(parent, "AXChildren")
	if arr == 0 {
		return false
	}
	defer CFRelease(arr)
	if CFGetTypeID(arr) != cfArrayGetTypeID() {
		return false
	}
	loadDraft() // CFEqual
	for i := range axArrCount(arr) {
		if v := axArrAt(arr, i); v != 0 && draftEqual(v, child) {
			return true
		}
	}
	return false
}

// Bounds 重新核对原控件、滚动区与所属窗口。与框选时一样只取可见交集。
func (p *FusionPanel) Bounds(pid int32, id uint32, frame Rect) Rect {
	if p == nil || p.el == 0 || frame.W <= 0 || frame.H <= 0 {
		return Rect{}
	}
	defer runtime.KeepAlive(p)
	if owner, ok := WindowOwner(id); !ok || owner != pid || !AXIsProcessTrustedWithOptions(0) {
		return Rect{}
	}
	until := time.Now().Add(200 * time.Millisecond)
	node, ok := elFrame(p.el)
	if !ok || elString(p.el, "AXRole") != p.role || elBool(p.el, "AXHidden") {
		return Rect{}
	}
	viewport := frame
	el := p.el
	for depth := 0; depth < 36 && time.Now().Before(until); depth++ {
		child := el
		el = copyAttr(child, "AXParent")
		if el == 0 {
			break
		}
		defer CFRelease(el)
		axUIElementSetMessagingTimeout(el, .06)
		role := elString(el, "AXRole")
		if role == "" || elBool(el, "AXHidden") || !snapContains(el, child) {
			break
		}
		switch role {
		case "AXWindow":
			var n uint32
			r, ok := elFrame(el)
			if ok && snapSameFrame(frame, r) && axUIElementGetWindow(el, &n) == 0 && n == id {
				return snapArea(p.role, node, viewport, frame)
			}
			return Rect{}
		case "AXScrollArea", "AXWebArea":
			r, ok := elFrame(el)
			b := snapArea(role, r, viewport, frame)
			if !ok || b.W == 0 {
				return Rect{}
			}
			viewport = Rect{frame.X + b.X*frame.W, frame.Y + b.Y*frame.H, b.W * frame.W, b.H * frame.H}
		}
	}
	return Rect{}
}

// FusionSnapAreas 在框选开始时后台调用一次。此时焦点可能在 Toskr，
// 按 PID 和窗口号定位，只读取控件类型和边界，返回相对窗口的归一化矩形。
func FusionSnapAreas(pid int32, id uint32, frame Rect) []*FusionPanel {
	if pid <= 0 || id == 0 || frame.W <= 0 || frame.H <= 0 {
		return nil
	}
	loadWinhost()
	if owner, ok := WindowOwner(id); !ok || owner != pid || !AXIsProcessTrustedWithOptions(0) {
		return nil
	}
	until := time.Now().Add(380 * time.Millisecond)
	wins, _ := axWindows(pid)
	if wins == 0 {
		return nil
	}
	defer CFRelease(wins)
	if CFGetTypeID(wins) != cfArrayGetTypeID() {
		return nil
	}
	var win uintptr
	for i := range axArrCount(wins) {
		if time.Now().After(until) {
			return nil
		}
		el := axArrAt(wins, i)
		axUIElementSetMessagingTimeout(el, .06)
		var n uint32
		if axUIElementGetWindow(el, &n) == 0 && n == id {
			win = el
			break
		}
	}
	if win == 0 {
		return nil
	}
	if r, ok := elFrame(win); !ok || !snapSameFrame(frame, r) {
		return nil
	}
	var out []*FusionPanel
	left := 320
	var visit func(uintptr, int, Rect)
	visit = func(el uintptr, depth int, viewport Rect) {
		left--
		axUIElementSetMessagingTimeout(el, .06)
		role := elString(el, "AXRole")
		switch role {
		case "AXButton", "AXStaticText", "AXToolbar", "AXMenu", "AXTextField", "AXLink", "AXImage", "AXScrollBar":
			return
		case "AXWindow", "AXSplitGroup", "AXTabGroup":
		default:
			if r, ok := elFrame(el); ok {
				b := snapArea(role, r, viewport, frame)
				if b.W > 0 && !slices.ContainsFunc(out, func(p *FusionPanel) bool { return p.Box == b }) {
					p := &FusionPanel{b, role, CFRetain(el)}
					runtime.AddCleanup(p, CFRelease, p.el)
					out = append(out, p)
				}
				if role == "AXScrollArea" || role == "AXWebArea" {
					if b.W == 0 {
						return
					}
					viewport = Rect{frame.X + b.X*frame.W, frame.Y + b.Y*frame.H, b.W * frame.W, b.H * frame.H}
				}
			}
			if role == "AXTextArea" || role == "AXList" || role == "AXOutline" || role == "AXTable" {
				return
			}
		}
		if depth >= 36 || left <= 0 || time.Now().After(until) {
			return
		}
		// 大列表不预先复制所有元素，按剩余预算从末尾找输出区。
		arr := copyAttr(el, "AXChildren")
		if arr == 0 {
			return
		}
		defer CFRelease(arr)
		if CFGetTypeID(arr) != cfArrayGetTypeID() {
			return
		}
		for i := axArrCount(arr) - 1; i >= 0 && left > 0 && time.Now().Before(until); i-- {
			if child := axArrAt(arr, i); child != 0 {
				visit(child, depth+1, viewport)
			}
		}
	}
	visit(win, 0, frame)
	if r, ok := elFrame(win); !ok || !snapSameFrame(frame, r) {
		return nil
	}
	return out
}
