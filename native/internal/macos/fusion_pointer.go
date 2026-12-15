//go:build darwin

package macos

import (
	"os"
	"slices"
	"time"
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

func InspectFusionPointer(pid int32, id uint32, frame Rect, x, y float64, browser bool) (FusionWebTarget, bool) {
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
			page, ok := InspectFusionPointer(pid, id, frame, t.X, t.Y, true)
			if !ok || page != t {
				return n
			}
		}
		if !app.Valid() || !pointerVisible(WindowStack(), pid, id, overlay, frame, p) || !current() ||
			MouseButtonsDown() || HeldModifiers()&(FlagShift|FlagControl|FlagOption|FlagCommand) != 0 || !postPointer(pid, id, p, local, right, int64(n+1)) {
			return n
		}
	}
}
