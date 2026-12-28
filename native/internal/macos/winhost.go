//go:build darwin

package macos

import (
	"errors"
	"fmt"
	"math"
	"os"
	"sync"
	"unsafe"

	"github.com/ebitengine/purego"
	"github.com/ebitengine/purego/objc"
)

// 别的应用的窗口：列出、读写位置大小、置前。融合布局用——把真实窗口摆到融合框的舞台上，退出时放回原位。
// 窗口列表与叠放顺序只问窗口服务器（不需要授权）；标题、位置大小、置前走辅助功能接口，需辅助功能授权。

var (
	// ErrNotTrusted：没有辅助功能授权。
	ErrNotTrusted = errors.New("没有辅助功能授权")
	// ErrNoWindow：窗口已经关掉了。
	ErrNoWindow = errors.New("窗口已不存在")
	// ErrWindowBusy：窗口还在，但它的应用这次没有答复（卡住或正忙）；稍后再试可能成功。
	ErrWindowBusy = errors.New("应用暂时没有响应")
	// ErrNoFullScreen：这扇窗口不能进系统全屏。
	ErrNoFullScreen = errors.New("窗口不支持系统全屏")
)

// Win 是别的应用的一个窗口。Title 只有辅助功能授权后才有。
type Win struct {
	ID         uint32 // 窗口服务器的窗口号
	PID        int32
	App        string
	Bundle     string
	Title      string
	Frame      Rect
	FullScreen bool // 预览候选额外读取，Chrome 全屏时工具栏可能是单独的窗口
}

// StackWin 是屏上叠放顺序里的一个窗口（含本应用自己的）。Layer 0 是普通窗口，浮动面板在 3 上下。
type StackWin struct {
	ID    uint32
	PID   int32
	Layer int32
	Frame Rect
	// Shelved：台前调度把它收在屏幕左侧那一条里（或正在收进、放出）。Frame 是缩略图，不是窗口真实的位置大小。
	Shelved bool
}

// Tiny：系统压在应用窗口上的小控件，不算应用自己的窗口。窗口正被单独取画面时，系统会在它的进程里给它左上角压一扇，
// 也在第 0 层（实测 66×20）。台前调度的缩略图本来就小，不算。
func (w StackWin) Tiny() bool { return !w.Shelved && (w.Frame.W < 120 || w.Frame.H < 80) }

// ShelfMax：台前调度左侧缩略图的边长上限（实测 50–250pt）。窗口本身在左侧条外按住标题栏拖动时也有替身，但大小是窗口原样。
const ShelfMax = 320

// stageManagerOwner：台前调度画左侧条与拖动替身的进程名（窗口服务器列表里的 owner）。
const stageManagerOwner = "WindowManager"

// markShelved 去掉台前调度自己的窗口，并标出被它收在左侧的窗口。
// 台前调度给左侧条里每个缩略图、以及按住标题栏拖动中的窗口，都叠一个同位置同大小的替身窗口，压在真窗口上面；
// 替身不是谁的窗口，留在列表里会被当成「拖着的窗口上面还压着别的窗口」或「被拖着的窗口」。
func markShelved(ws []StackWin, stage []Rect) []StackWin {
	for i := range ws {
		ws[i].Shelved = onShelf(ws[i].Frame, stage)
	}
	return ws
}

// onShelf：r 是台前调度左侧条里的缩略图（够小，且压着一个同框替身）。
func onShelf(r Rect, stage []Rect) bool {
	if r.W >= ShelfMax || r.H >= ShelfMax {
		return false
	}
	for _, s := range stage {
		if math.Abs(s.X-r.X) <= .5 && math.Abs(s.Y-r.Y) <= .5 && math.Abs(s.W-r.W) <= .5 && math.Abs(s.H-r.H) <= .5 {
			return true
		}
	}
	return false
}

// stageRects：台前调度自己的窗口（替身、图标块）各在哪。
func stageRects(arr uintptr) []Rect {
	var stage []Rect
	for i := range cfArrayGetCount(arr) {
		d := cfArrayGetValueAtIndex(arr, i)
		layer, ok := dictInt32(d, kWinLayer)
		r, okR := dictRect(d)
		if ok && okR && layer >= 0 && goString(cfDictionaryGetValue(d, kWinOwnerName)) == stageManagerOwner {
			stage = append(stage, r)
		}
	}
	return stage
}

const (
	axErrCannotComplete = -25204 // kAXErrorCannotComplete：应用没在时限内答复
	axMessagingTimeout  = 0.3    // 每个窗口元素的答复时限（秒）；系统默认 6 秒，卡住的应用会把调用方拖住
	// 改位置大小的答复时限（秒）：Chromium 系应用（Alma、Claude、Chrome…）按新尺寸排好版才答复，实测 0.4–0.65 秒，
	// 按 0.3 秒算会把改成了的窗口当成没响应（实机 2026-12-16：笔记停进融合摆并排失败、弹回独立窗口，Alma 随后才缩到半宽）
	axWriteTimeout   = 1.5
	winMinW, winMinH = 120, 80
)

var (
	whOnce                                            sync.Once
	axUIElementGetWindow                              func(el uintptr, id *uint32) int32
	axUIElementSetMessagingTimeout                    func(el uintptr, seconds float32) int32
	axValueCreate                                     func(typ int32, v *[2]float64) uintptr
	cgWindowListCreateDescriptionFromArray            func(ids uintptr) uintptr
	cfArrayCreate                                     func(alloc uintptr, values *uintptr, n int, callbacks uintptr) uintptr
	cfBooleanGetValue                                 func(b uintptr) bool
	kWinNumber, kWinName, kWinOwnerName, kWinOnscreen uintptr

	whMu      sync.Mutex
	whReached = map[uint32]uintptr{} // 找到过的窗口元素（已 retain）：应用把窗口藏起来后不再列它，之前拿到的元素仍能答复
)

func loadWinhost() {
	whOnce.Do(func() {
		loadScreen()
		loadLocate()
		// 辅助功能窗口元素 → 窗口号：系统没有公开的对应方式，窗口管理类工具都用这个符号
		purego.RegisterLibFunc(&axUIElementGetWindow, ax, "_AXUIElementGetWindow")
		purego.RegisterLibFunc(&axUIElementSetMessagingTimeout, ax, "AXUIElementSetMessagingTimeout")
		purego.RegisterLibFunc(&axValueCreate, ax, "AXValueCreate")
		purego.RegisterLibFunc(&cgWindowListCreateDescriptionFromArray, cg, "CGWindowListCreateDescriptionFromArray")
		purego.RegisterLibFunc(&cfArrayCreate, cf, "CFArrayCreate")
		purego.RegisterLibFunc(&cfBooleanGetValue, cf, "CFBooleanGetValue")
		kWinNumber = deref(cg, "kCGWindowNumber")
		kWinName = deref(cg, "kCGWindowName")
		kWinOwnerName = deref(cg, "kCGWindowOwnerName")
		kWinOnscreen = deref(cg, "kCGWindowIsOnscreen")
	})
}

func dictInt32(d, key uintptr) (int32, bool) {
	var v int32
	n := cfDictionaryGetValue(d, key)
	return v, n != 0 && cfNumberGetValue(n, 3, unsafe.Pointer(&v)) // kCFNumberSInt32Type
}

func dictRect(d uintptr) (Rect, bool) {
	var r cgRect
	b := cfDictionaryGetValue(d, kWinBounds)
	if b == 0 || !cgRectMakeWithDictionaryRepresentation(b, &r) {
		return Rect{}, false
	}
	return Rect{X: r.X, Y: r.Y, W: r.W, H: r.H}, true
}

// onScreenList：屏上窗口自顶向下（不含桌面元素）。调用方 CFRelease。
func onScreenList() uintptr {
	const onScreenOnly, excludeDesktop = 1 << 0, 1 << 4
	return cgWindowListCopyWindowInfo(onScreenOnly|excludeDesktop, 0)
}

// WindowStack：屏上所有窗口自顶向下，含本应用自己的和各层级的（台前调度自己的窗口除外，见 markShelved）；
// 只问窗口服务器，可以高频调用。
func WindowStack() []StackWin {
	loadWinhost()
	arr := onScreenList()
	if arr == 0 {
		return nil
	}
	defer CFRelease(arr)
	var out []StackWin
	var stage []Rect
	for i := range cfArrayGetCount(arr) {
		d := cfArrayGetValueAtIndex(arr, i)
		id, ok1 := dictInt32(d, kWinNumber)
		pid, ok2 := dictInt32(d, kWinOwnerPID)
		layer, ok3 := dictInt32(d, kWinLayer)
		r, ok4 := dictRect(d)
		if !ok1 || !ok2 || !ok3 || !ok4 {
			continue
		}
		if layer >= 0 && goString(cfDictionaryGetValue(d, kWinOwnerName)) == stageManagerOwner {
			stage = append(stage, r)
			continue
		}
		out = append(out, StackWin{ID: uint32(id), PID: pid, Layer: layer, Frame: r})
	}
	return markShelved(out, stage)
}

// Windows：别的应用显示在当前桌面上的普通窗口，自顶向下。有辅助功能授权时只留用户叫得出名字的
// 标准窗口（不含面板、弹层、对话框）并带标题；没有授权时按窗口服务器的列表给，标题为空。
func Windows() []Win { return WindowsForPID(0) }

// WindowsForPID 只向指定进程查询标准窗口，0 代表全部应用。
func WindowsForPID(only int32) []Win { return windowsForPID(only, false) }

// PreviewWindows 仅枚举指定进程的标准窗口，包含其他桌面；不扩大普通停靠的候选范围。
func PreviewWindows(pid int32) []Win {
	if pid <= 0 || !AXTrusted(false) {
		return nil
	}
	return windowsForPID(pid, true)
}

func windowsForPID(only int32, preview bool) []Win {
	loadWinhost()
	var arr uintptr
	if preview {
		const excludeDesktop = 1 << 4
		arr = cgWindowListCopyWindowInfo(excludeDesktop, 0)
	} else {
		arr = onScreenList()
	}
	if arr == 0 {
		return nil
	}
	defer CFRelease(arr)
	self := int32(os.Getpid())
	trusted := AXIsProcessTrustedWithOptions(0)
	stage := stageRects(arr) // 收在台前调度左侧的窗口只有缩略图大小，不按最小尺寸滤掉
	standard := map[int32]map[uint32]Win{}
	var out []Win
	for i := range cfArrayGetCount(arr) {
		d := cfArrayGetValueAtIndex(arr, i)
		layer, ok := dictInt32(d, kWinLayer)
		if !ok || layer != 0 {
			continue
		}
		pid, ok := dictInt32(d, kWinOwnerPID)
		if !ok || pid == self || (only != 0 && pid != only) {
			continue
		}
		num, ok := dictInt32(d, kWinNumber)
		r, okR := dictRect(d)
		if !ok || !okR || (r.W < winMinW || r.H < winMinH) && !onShelf(r, stage) ||
			goString(cfDictionaryGetValue(d, kWinOwnerName)) == stageManagerOwner {
			continue
		}
		w := Win{ID: uint32(num), PID: pid, Frame: r, App: goString(cfDictionaryGetValue(d, kWinOwnerName))}
		if trusted {
			if standard[pid] == nil {
				standard[pid] = standardWindows(pid, preview)
			}
			info, ok := standard[pid][w.ID]
			// Chrome 切换桌面后 AXWindows 不再列出原桌面的窗口，但已停靠的元素仍能答复。
			if !ok && preview {
				if el := retainedWindow(w.ID); el != 0 {
					ok = elString(el, "AXSubrole") == "AXStandardWindow"
					if ok {
						info.Title = elString(el, "AXTitle")
						info.FullScreen = elBool(el, "AXFullScreen")
					}
					CFRelease(el)
				}
			}
			if !ok {
				continue
			}
			w.Title, w.FullScreen = info.Title, info.FullScreen
		}
		out = append(out, w)
	}
	names := map[int32][2]string{}
	withPool(func() {
		for i := range out {
			pid := out[i].PID
			nb, ok := names[pid]
			if !ok {
				if app := class("NSRunningApplication").Send(sel("runningApplicationWithProcessIdentifier:"), pid); app != 0 {
					nb = [2]string{goString(uintptr(app.Send(sel("localizedName")))), goString(uintptr(app.Send(sel("bundleIdentifier"))))}
				}
				names[pid] = nb
			}
			if nb[0] != "" {
				out[i].App = nb[0]
			}
			out[i].Bundle = nb[1]
			// 部分 Codex 客户端上报的进程名仍是 ChatGPT，避免多选或恢复时认错应用。
			if nb[1] == "com.openai.codex" && out[i].App == "ChatGPT" {
				out[i].App = "Codex"
			}
		}
	})
	return out
}

// axWindows：pid 的窗口元素列表（CFArray，调用方 CFRelease）。应用没答复时 busy=true。
func axWindows(pid int32) (arr uintptr, busy bool) {
	app := axUIElementCreateApplication(pid)
	if app == 0 {
		return 0, false
	}
	defer CFRelease(app)
	axUIElementSetMessagingTimeout(app, axMessagingTimeout)
	attr := cfString("AXWindows")
	defer CFRelease(attr)
	switch AXUIElementCopyAttributeValue(app, attr, &arr) {
	case 0:
		return arr, false
	case axErrCannotComplete:
		return 0, true
	}
	return 0, false
}

// standardWindows：pid 的标准窗口，窗口号 → 标题与预览状态。
func standardWindows(pid int32, preview bool) map[uint32]Win {
	out := map[uint32]Win{}
	arr, _ := axWindows(pid)
	if arr == 0 {
		return out
	}
	defer CFRelease(arr)
	for i := range cfArrayGetCount(arr) {
		el := cfArrayGetValueAtIndex(arr, i)
		if elString(el, "AXSubrole") != "AXStandardWindow" {
			continue
		}
		var num uint32
		if axUIElementGetWindow(el, &num) == 0 {
			out[num] = Win{Title: elString(el, "AXTitle"), FullScreen: preview && elBool(el, "AXFullScreen")}
		}
	}
	return out
}

// windowInfo：窗口服务器对这个窗口的记录（在不在屏上都有），窗口没了返回 0。调用方 CFRelease 返回的数组。
func windowInfo(id uint32) (arr, dict uintptr) {
	v := uintptr(id)
	ids := cfArrayCreate(0, &v, 1, 0)
	if ids == 0 {
		return 0, 0
	}
	defer CFRelease(ids)
	arr = cgWindowListCreateDescriptionFromArray(ids)
	if arr == 0 {
		return 0, 0
	}
	if cfArrayGetCount(arr) == 0 {
		CFRelease(arr)
		return 0, 0
	}
	return arr, cfArrayGetValueAtIndex(arr, 0)
}

// WindowOwner：窗口属于哪个进程；窗口没了 ok=false。
func WindowOwner(id uint32) (pid int32, ok bool) {
	loadWinhost()
	arr, d := windowInfo(id)
	if arr == 0 {
		return 0, false
	}
	defer CFRelease(arr)
	return dictInt32(d, kWinOwnerPID)
}

// WindowBounds：窗口服务器看到的窗口位置大小；窗口没了 ok=false。只问窗口服务器，可以高频调用（跟着拖动的窗口走）。
func WindowBounds(id uint32) (Rect, bool) {
	loadWinhost()
	arr, d := windowInfo(id)
	if arr == 0 {
		return Rect{}, false
	}
	defer CFRelease(arr)
	return dictRect(d)
}

// WindowOnScreen：窗口此刻是否显示着。被它的应用隐藏、最小化，或在别的桌面上时为 false。
func WindowOnScreen(id uint32) bool {
	loadWinhost()
	arr, d := windowInfo(id)
	if arr == 0 {
		return false
	}
	defer CFRelease(arr)
	b := cfDictionaryGetValue(d, kWinOnscreen)
	return b != 0 && cfBooleanGetValue(b)
}

// windowElement：窗口号对应的辅助功能元素。返回的元素已 retain，调用方用完 CFRelease——
// 缓存里那份会被别的线程换掉 / 释放（同一个窗口被两个线程同时问、ForgetWindow），不能借着用。
// 问应用要窗口列表最多等 axMessagingTimeout，这段时间不持锁：一个应用卡住时，别的窗口照常查、照常挪。
func windowElement(id uint32) (uintptr, error) {
	loadWinhost()
	if !AXIsProcessTrustedWithOptions(0) {
		return 0, ErrNotTrusted
	}
	pid, ok := WindowOwner(id)
	if !ok {
		ForgetWindow(id)
		return 0, ErrNoWindow
	}
	arr, busy := axWindows(pid)
	if arr != 0 {
		defer CFRelease(arr) // 列表里的元素归它所有：记进缓存（retain）之后才放
		for i := range cfArrayGetCount(arr) {
			el := cfArrayGetValueAtIndex(arr, i)
			var num uint32
			if axUIElementGetWindow(el, &num) == 0 && num == id {
				axUIElementSetMessagingTimeout(el, axMessagingTimeout)
				reachedWindow(id, el)
				return CFRetain(el), nil
			}
		}
	}
	if el := retainedWindow(id); el != 0 {
		return el, nil
	}
	if busy || WindowOnScreen(id) {
		return 0, ErrWindowBusy
	}
	return 0, ErrNoWindow
}

// reachedWindow 记下够到的窗口元素，换掉之前那份。查找期间别的线程 ForgetWindow 过的会又记回来：
// 多留一个元素，窗口关掉后下次问到它时清掉。
func reachedWindow(id uint32, el uintptr) {
	whMu.Lock()
	defer whMu.Unlock()
	if old := whReached[id]; old != 0 {
		CFRelease(old)
	}
	whReached[id] = CFRetain(el)
}

func elementFrame(el uintptr, id uint32) (Rect, error) {
	var vals [2]uintptr
	for i, name := range [2]string{"AXPosition", "AXSize"} {
		attr := cfString(name)
		code := AXUIElementCopyAttributeValue(el, attr, &vals[i])
		CFRelease(attr)
		if code != 0 {
			if vals[0] != 0 {
				CFRelease(vals[0])
			}
			// 不在屏上、应用也不再为它答复的窗口：已经关了
			if code == axErrCannotComplete || WindowOnScreen(id) {
				return Rect{}, fmt.Errorf("%w（读 %s：%d）", ErrWindowBusy, name, code) // 哪一步、什么码：诊断日志里分得清是超时还是别的
			}
			return Rect{}, ErrNoWindow
		}
	}
	defer CFRelease(vals[0])
	defer CFRelease(vals[1])
	var p, s [2]float64
	if !axValueGetValue(vals[0], 1, &p) || !axValueGetValue(vals[1], 2, &s) { // kAXValueCGPointType / CGSizeType
		return Rect{}, ErrNoWindow
	}
	return Rect{X: p[0], Y: p[1], W: s[0], H: s[1]}, nil
}

type Absence uint8

const (
	UnknownAbsence Absence = iota
	FullScreen
	OtherSpace
	HiddenWindow
	StageShelf // 台前调度收在左侧（只由 WindowStack 的 Shelved 判断，WindowAbsence 不返回它）
)

// WindowAbsence 只用于已不在屏上的窗口。不能将 AX 无响应算成另一个桌面。
func WindowAbsence(id uint32) Absence {
	el, err := windowElement(id)
	if err != nil {
		return UnknownAbsence
	}
	defer CFRelease(el)
	full := copyAttr(el, "AXFullScreen")
	if full != 0 {
		defer CFRelease(full)
		if full == kCFBooleanTrue {
			return FullScreen
		}
	}
	mini := copyAttr(el, "AXMinimized")
	if mini != 0 {
		defer CFRelease(mini)
		if mini == kCFBooleanTrue {
			return HiddenWindow
		}
	}
	pid, ok := WindowOwner(id)
	if !ok {
		return UnknownAbsence
	}
	app := axUIElementCreateApplication(pid)
	if app == 0 {
		return UnknownAbsence
	}
	defer CFRelease(app)
	axUIElementSetMessagingTimeout(app, axMessagingTimeout)
	hidden := copyAttr(app, "AXHidden")
	if hidden == 0 {
		return UnknownAbsence
	}
	defer CFRelease(hidden)
	if hidden == kCFBooleanTrue {
		return HiddenWindow
	}
	if mini == 0 || full == 0 {
		return UnknownAbsence
	}
	return OtherSpace
}

// WindowFrame：窗口现在的位置与大小。
func WindowFrame(id uint32) (Rect, error) {
	el, err := windowElement(id)
	if err != nil {
		return Rect{}, err
	}
	defer CFRelease(el)
	return elementFrame(el, id)
}

// SetWindowFrame 移动并缩放窗口，返回它实际落到的位置大小：应用不会让窗口小于自己的最小尺寸。
func SetWindowFrame(id uint32, r Rect) (Rect, error) {
	el, err := windowElement(id)
	if err != nil {
		return Rect{}, err
	}
	defer CFRelease(el)
	size, pos := axValueCreate(2, &[2]float64{r.W, r.H}), axValueCreate(1, &[2]float64{r.X, r.Y})
	if size == 0 || pos == 0 {
		return Rect{}, ErrNoWindow
	}
	defer CFRelease(size)
	defer CFRelease(pos)
	if !axWriteFrame(el, size, pos) {
		return Rect{}, fmt.Errorf("%w（改位置大小）", ErrWindowBusy)
	}
	return elementFrame(el, id)
}

// axWriteFrame：先设大小、再设位置、最后再设一次大小（窗口还在原来那块屏上时，放不下的大小会被应用拒绝，移过去之后才收）。
// 写入按 axWriteTimeout 等答复，一步没答复就停、返回 false：卡住的应用最多拖住调用方一个时限。之后的读回恢复按 axMessagingTimeout。
func axWriteFrame(el, size, pos uintptr) bool {
	aSize, aPos := cfString("AXSize"), cfString("AXPosition")
	defer CFRelease(aSize)
	defer CFRelease(aPos)
	axUIElementSetMessagingTimeout(el, axWriteTimeout)
	defer axUIElementSetMessagingTimeout(el, axMessagingTimeout)
	for _, step := range [3][2]uintptr{{aSize, size}, {aPos, pos}, {aSize, size}} {
		if axSetAttr(el, step[0], step[1]) == axErrCannotComplete {
			return false
		}
	}
	return true
}

// ExitWindowFullScreen 仅响应融合里的主动点选。只对指定窗口设值，不向前台应用发送切换全屏的按键。
func ExitWindowFullScreen(id uint32) (bool, error) {
	el, err := windowElement(id)
	if err != nil {
		return false, err
	}
	defer CFRelease(el)
	if !elBool(el, "AXFullScreen") {
		return false, nil
	}
	key := cfString("AXFullScreen")
	defer CFRelease(key)
	if axSetAttr(el, key, deref(cf, "kCFBooleanFalse")) != 0 {
		return false, ErrWindowBusy
	}
	return true, nil
}

// EnterWindowFullScreen 让窗口进入系统全屏（独占一个桌面）；已经是全屏就不动。应用没有全屏这回事时返回 ErrNoFullScreen。
func EnterWindowFullScreen(id uint32) error {
	el, err := windowElement(id)
	if err != nil {
		return err
	}
	defer CFRelease(el)
	if elBool(el, "AXFullScreen") {
		return nil
	}
	key := cfString("AXFullScreen")
	defer CFRelease(key)
	axUIElementSetMessagingTimeout(el, axWriteTimeout)
	defer axUIElementSetMessagingTimeout(el, axMessagingTimeout)
	switch code := axSetAttr(el, key, kCFBooleanTrue); code {
	case 0:
		return nil
	case axErrCannotComplete:
		return fmt.Errorf("%w（进系统全屏）", ErrWindowBusy)
	default:
		return fmt.Errorf("%w（%d）", ErrNoFullScreen, code)
	}
}

// RaiseWindow 把窗口排到最前，并把它的应用切成前台应用。最小化着的先还原、应用被隐藏的先显示（融合里点选「已隐藏」的成员）。
func RaiseWindow(id uint32) error {
	el, err := windowElement(id)
	if err != nil {
		return err
	}
	defer CFRelease(el)
	if elBool(el, "AXMinimized") {
		key := cfString("AXMinimized")
		axSetAttr(el, key, deref(cf, "kCFBooleanFalse"))
		CFRelease(key)
	}
	pid, owned := WindowOwner(id)
	if owned {
		UnhideApp(pid) // 整个应用被隐藏（Alma 用快捷键切换就是这样）：先显示出来，AXRaise 才有效
	}
	action := cfString("AXRaise")
	defer CFRelease(action)
	axPerformAction(el, action)
	if owned {
		activateOnly(pid)
	}
	return nil
}

// UnhideApp 把被隐藏的应用显示出来（没隐藏就不动）。只发请求：unhide / hide 成功时也可能返回 false（实测），
// 到底隐没隐藏看 AppHidden 或屏上的窗口列表，不看返回值。
func UnhideApp(pid int32) {
	withPool(func() {
		if app := class("NSRunningApplication").Send(sel("runningApplicationWithProcessIdentifier:"), pid); app != 0 && objc.Send[bool](app, sel("isHidden")) {
			objc.Send[bool](app, sel("unhide"))
		}
	})
}

// HideApp 隐藏整个应用（同 ⌘H，已隐藏就不动）。只发请求，结果同样看 AppHidden。
func HideApp(pid int32) {
	withPool(func() {
		if app := class("NSRunningApplication").Send(sel("runningApplicationWithProcessIdentifier:"), pid); app != 0 && !objc.Send[bool](app, sel("isHidden")) {
			objc.Send[bool](app, sel("hide"))
		}
	})
}

// AppHidden：应用此刻是否隐藏着；进程不在了 ok 为 false。系统只在主线程的事件循环转着时更新这个状态：
// 在主线程上连着问不会变，要等结果就在后台问，或看屏上的窗口列表。
func AppHidden(pid int32) (hidden, ok bool) {
	withPool(func() {
		if app := class("NSRunningApplication").Send(sel("runningApplicationWithProcessIdentifier:"), pid); app != 0 {
			hidden, ok = objc.Send[bool](app, sel("isHidden")), true
		}
	})
	return
}

// activateOnly 把 pid 的应用切成前台应用，只带上它的主窗口和键盘窗口——不同于 Activate 的「所有窗口」：
// 停靠一个窗口时，同一应用的其他窗口不该一起盖到融合框上面。
func activateOnly(pid int32) {
	withPool(func() {
		if app := class("NSRunningApplication").Send(sel("runningApplicationWithProcessIdentifier:"), pid); app != 0 {
			objc.Send[bool](app, sel("activateWithOptions:"), uint(0))
		}
	})
}

// ForgetWindow 放掉缓存的窗口元素（窗口离开融合框之后）。
func ForgetWindow(id uint32) {
	whMu.Lock()
	defer whMu.Unlock()
	if el := whReached[id]; el != 0 {
		CFRelease(el)
		delete(whReached, id)
	}
}

// WindowIgnoresMouse：本应用的窗口此刻是否让鼠标穿过（NSWindow.ignoresMouseEvents）。须在主线程调用。
func WindowIgnoresMouse(nsWindow uintptr) bool {
	if nsWindow == 0 {
		return false
	}
	return objc.Send[bool](objc.ID(nsWindow), sel("ignoresMouseEvents"))
}

// WindowShows：窗口服务器是否认为本应用的这个窗口有一部分露在屏上（NSWindow.occlusionState 的 Visible 位）。
// 界面库在它为 false 时不画这个窗口。须在主线程调用。
func WindowShows(nsWindow uintptr) bool {
	if nsWindow == 0 {
		return false
	}
	load()
	return objc.Send[uint](objc.ID(nsWindow), sel("occlusionState"))&(1<<1) != 0
}

// SetWindowLevel：本应用窗口的层级（0 普通窗口，3 浮动面板；1 比所有普通窗口高、比浮动面板低）。界面线程调。
func SetWindowLevel(nsWindow uintptr, level int) {
	if nsWindow == 0 {
		return
	}
	load()
	objc.ID(nsWindow).Send(sel("setLevel:"), level)
}

// SetWindowManaged：调度中心里照常列出这扇窗口、⌘` 也轮得到它。普通层级的窗口本来就这样；高一层的，系统默认当浮层藏起来。
func SetWindowManaged(nsWindow uintptr, on bool) {
	if nsWindow == 0 {
		return
	}
	load()
	const managed, cycle = 1 << 2, 1 << 5 // NSWindowCollectionBehaviorManaged、ParticipatesInCycle
	w := objc.ID(nsWindow)
	b := objc.Send[uint](w, sel("collectionBehavior")) &^ (managed | cycle)
	if on {
		b |= managed | cycle
	}
	w.Send(sel("setCollectionBehavior:"), b)
}

// OrderWindow：把本应用的窗口排到窗口 other 的正上方（above）或正下方；other 可以是别的应用的窗口（两者要在同一层级）。界面线程调。
func OrderWindow(nsWindow uintptr, above bool, other uint32) {
	if nsWindow == 0 {
		return
	}
	load()
	place := -1 // NSWindowBelow
	if above {
		place = 1 // NSWindowAbove
	}
	objc.ID(nsWindow).Send(sel("orderWindow:relativeTo:"), place, int(other))
}

// 只取曾经定位过的窗口，跨线程访问时不可借用缓存引用。
func retainedWindow(id uint32) uintptr {
	whMu.Lock()
	defer whMu.Unlock()
	if el := whReached[id]; el != 0 {
		return CFRetain(el)
	}
	return 0
}

// MoveWindow：只改窗口的位置（不动大小、不读回）。给「跟着另一个窗口走」用，一帧调一次：
// 直接用上次够到这个窗口时记下的元素，不重新向应用要窗口列表；没够到过的不动（停稳后由 SetWindowFrame 摆）。
func MoveWindow(id uint32, x, y float64) {
	loadWinhost()
	el := retainedWindow(id)
	if el == 0 {
		return
	}
	defer CFRelease(el)
	pos := axValueCreate(1, &[2]float64{x, y})
	if pos == 0 {
		return
	}
	defer CFRelease(pos)
	aPos := cfString("AXPosition")
	defer CFRelease(aPos)
	axSetAttr(el, aPos, pos)
}
