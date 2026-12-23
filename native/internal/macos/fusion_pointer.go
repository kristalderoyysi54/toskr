//go:build darwin

package macos

import (
	"os"
	"slices"
	"strings"
	"time"
	"unicode"
)

func FusionPointerAvailable() bool {
	load()
	return cgSetWindowLocation != nil
}

// 鼠标位置只供用户明确选取的坐标动作使用，不能将未识别的网页控件草稿升级为点击。
func (t FusionWebTarget) ValidPointer(browser bool) bool {
	if t.Role != "mouse" || !(t.X >= 0 && t.X < 1 && t.Y >= 0 && t.Y < 1) {
		return false
	}
	if browser {
		return t.Origin != "" && t.Origin == webOrigin(t.Origin) && len(t.Page) == 64
	}
	return t.Origin == "app" && t.Page == ""
}

// InspectFusionPointer：用户选定位置时读那一点。Label 里顺带记下控件的名字和类型（PointerLabel），点击前再核对。
func InspectFusionPointer(pid int32, id uint32, frame Rect, x, y float64, browser bool) (FusionWebTarget, bool) {
	t, ok := pointerTarget(pid, id, frame, x, y, browser)
	if ok {
		t.Label = ReadPointerLabel(pid, id, frame, x, y)
	}
	return t, ok
}

func pointerTarget(pid int32, id uint32, frame Rect, x, y float64, browser bool) (FusionWebTarget, bool) {
	t := FusionWebTarget{X: x, Y: y, Origin: "app", Role: "mouse"}
	if browser {
		ok := webPage.inspect(pid, id, frame, x, y, nil, func(page FusionWebTarget, _ string, _, _ uintptr) bool {
			t.Origin, t.Page = page.Origin, page.Page
			return t.ValidPointer(true)
		})
		return t, ok
	}
	owner, ok := WindowOwner(id)
	return t, ok && pid > 0 && owner == pid && WindowOnScreen(id) && t.ValidPointer(false) && frame.W > 0 && frame.H > 0 && AXTrusted(false)
}

// PointerLabel：位置上那个控件的名字和类型（AXRole），中间用制表符隔开；读不到为空。
func PointerLabel(name, role string) string {
	if name == "" {
		return ""
	}
	return name + "\t" + role
}

// SplitPointerLabel：拆出名字和类型。
func SplitPointerLabel(label string) (name, role string) {
	name, role, _ = strings.Cut(label, "\t")
	return name, role
}

// SamePointerLabel：还是不是同一个按钮。名字里的数字（倒计时、未读数）和空白每次都可能变，不比。
func SamePointerLabel(a, b string) bool {
	bare := func(label string) string {
		name, _ := SplitPointerLabel(label)
		return strings.ToLower(strings.Map(func(r rune) rune {
			if unicode.IsDigit(r) || unicode.IsSpace(r) {
				return -1
			}
			return r
		}, name))
	}
	return (a == "") == (b == "") && bare(a) == bare(b)
}

// ReadPointerLabel：窗口里那一点上现在是哪个控件。只认按钮、链接这类有名字的控件；输入框只取它的标签，不读内容。
// Electron 应用、浏览器第一次被问时辅助功能树还没建好，等一下再读一次。
func ReadPointerLabel(pid int32, id uint32, frame Rect, x, y float64) string {
	loadFusionWeb()
	app := NewPasteTarget(FrontApp{PID: pid}, id)
	defer app.Close()
	if app.app == 0 {
		return ""
	}
	for _, name := range []string{"AXManualAccessibility", "AXEnhancedUserInterface"} {
		key := cfString(name)
		axSetAttr(app.app, key, kCFBooleanTrue)
		CFRelease(key)
	}
	for try := 0; ; try++ {
		var node uintptr
		if webHit(app.app, float32(frame.X+x*frame.W), float32(frame.Y+y*frame.H), &node) == 0 && node != 0 {
			if label := pointerLabelAt(node); label != "" {
				return label
			}
		}
		if try == 1 {
			return ""
		}
		time.Sleep(400 * time.Millisecond)
	}
}

var pointerRoles = []string{"AXButton", "AXLink", "AXCheckBox", "AXRadioButton", "AXPopUpButton", "AXMenuButton", "AXMenuItem", "AXTextField", "AXTextArea", "AXComboBox"}

// pointerLabelAt：消耗命中节点，向上找所属控件；按钮自己没有名字时用命中的那段文字。
func pointerLabelAt(node uintptr) string {
	words := ""
	until := time.Now().Add(300 * time.Millisecond)
	for depth := 0; node != 0; depth++ {
		defer CFRelease(node)
		if depth >= 12 || time.Now().After(until) {
			return ""
		}
		axUIElementSetMessagingTimeout(node, .08)
		role := elString(node, "AXRole")
		switch {
		case role == "AXStaticText" && words == "":
			words = strings.TrimSpace(elString(node, "AXValue"))
		case slices.Contains(pointerRoles, role):
			name := webLabel(node)
			if name == "" && role != "AXTextField" && role != "AXTextArea" && role != "AXComboBox" {
				name = words
			}
			if rs := []rune(strings.ReplaceAll(name, "\t", " ")); len(rs) > 60 {
				name = string(rs[:60])
			}
			return PointerLabel(strings.ReplaceAll(name, "\t", " "), role)
		case role == "AXWindow":
			return ""
		}
		node = copyAttr(node, "AXParent")
	}
	return ""
}

// Dock 的 20 层全屏透明窗口也出现在窗口列表中。只有系统命中测试
// 确认该点实际落在目标窗口时才允许穿过这层。
func pointerHitsWindow(p cgPoint, id uint32) bool {
	loadFusionWeb()
	sys := AXUIElementCreateSystemWide()
	if sys == 0 {
		return false
	}
	defer CFRelease(sys)
	var node uintptr
	if webHit(sys, float32(p.X), float32(p.Y), &node) != 0 || node == 0 {
		return false
	}
	defer CFRelease(node)
	var number uint32
	return axUIElementGetWindow(node, &number) == 0 && number == id
}

func pointerVisible(stack []StackWin, pid int32, id, overlay uint32, frame Rect, p cgPoint) bool {
	for _, w := range stack {
		if w.ID == overlay && w.PID == int32(os.Getpid()) {
			continue
		}
		r := w.Frame
		if p.X >= r.X && p.X < r.X+r.W && p.Y >= r.Y && p.Y < r.Y+r.H {
			if w.Layer == 20 && slices.Contains(RunningPIDs("com.apple.dock"), w.PID) && pointerHitsWindow(p, id) {
				continue
			}
			return w.ID == id && w.PID == pid && snapSameFrame(frame, r)
		}
	}
	return false
}

// 只向原进程发送一对按下和松开事件，不移动系统指针，不在失败后补点。
func postPointer(pid int32, id uint32, p, local cgPoint, right bool, count int64) bool {
	if cgSetWindowLocation == nil {
		return false
	}
	down, button := uint32(1), uint32(0)
	if right {
		down, button = 3, 1
	}
	events := [2]uintptr{}
	for i := range events {
		e := cgCreateMouseEvent(0, down+uint32(i), p, button)
		if e == 0 {
			return false
		}
		defer CFRelease(e)
		CGEventSetFlags(e, 0)
		CGEventSetIntegerValueField(e, fieldSourceUser, SynthMarker)
		CGEventSetIntegerValueField(e, 1, count)      // kCGMouseEventClickState
		CGEventSetIntegerValueField(e, 51, int64(id)) // AppKit 窗口号，91/92 本身不指定收件窗口
		CGEventSetIntegerValueField(e, 91, int64(id)) // kCGMouseEventWindowUnderMousePointer
		CGEventSetIntegerValueField(e, 92, int64(id)) // kCGMouseEventWindowUnderMousePointerThatCanHandleThisEvent
		cgSetWindowLocation(e, local)
		events[i] = e
	}
	for _, e := range events {
		draftPost(pid, e)
	}
	return true
}

// 返回实际投递的点击次数。双击的第二次仍需核对窗口、遮挡和页面。
func (t FusionWebTarget) ClickPointer(pid int32, id, overlay uint32, frame Rect, right, double bool, current func() bool) int {
	browser := t.Origin != "app"
	if !t.ValidPointer(browser) || pid <= 0 || id == 0 || right && double || !current() {
		return 0
	}
	app := NewPasteTarget(FrontApp{PID: pid}, id)
	defer app.Close()
	local := cgPoint{t.X * frame.W, t.Y * frame.H}
	p := cgPoint{frame.X + local.X, frame.Y + local.Y}
	for n := 0; ; n++ {
		if n > 0 {
			if !double || n == 2 {
				return n
			}
			time.Sleep(60 * time.Millisecond)
		}
		if !current() || ScreenLocked() {
			return n
		}
		if browser {
			page, ok := pointerTarget(pid, id, frame, t.X, t.Y, true)
			if !ok || page.Origin != t.Origin || page.Page != t.Page {
				return n
			}
		}
		if !app.Valid() || !pointerVisible(WindowStack(), pid, id, overlay, frame, p) || !current() ||
			MouseButtonsDown() || HeldModifiers()&(FlagShift|FlagControl|FlagOption|FlagCommand) != 0 || !postPointer(pid, id, p, local, right, int64(n+1)) {
			return n
		}
	}
}
