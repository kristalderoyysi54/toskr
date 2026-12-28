package macos

import (
	"sync"
	"unsafe"

	"github.com/ebitengine/purego"
)

var (
	tabsOnce         sync.Once
	cgsConnection    func() int32
	cgsWindowsSpaces func(conn, mask int32, ids uintptr) uintptr
	cfNumberCreate   func(alloc uintptr, typ int, v unsafe.Pointer) uintptr
)

// 问哪些桌面（windowSpaces）。
const (
	otherSpaces = 6 // 此刻没显示着的
	allSpaces   = 7
)

// WindowFolded：应用自己把窗口收起来了，编号还在、画面没了，切哪个桌面都等不到它：微信登录后的登录窗口就这样。
// 只数桌面认不出来（2026-12-25 实测）：orderOut 的所属桌面数仍是 1，close 了但留着对象的是 0。看的是它不在屏上、
// 也不在没显示着的桌面，应用没隐藏、窗口没最小化。没选中的标签页也符合，要分清的先问 ShownTab。
// 台前调度左侧条放不下的那几组也不在屏上（2026-12-16 实测），开着时分不清；应用没答复时不知道最小化没有：都答否。会等应用答复。
func WindowFolded(id uint32) bool {
	pid, ok := WindowOwner(id)
	if !ok || WindowOnScreen(id) || StageManagerOn() || windowSpaces(id, otherSpaces) != 0 {
		return false
	}
	arr, _ := axWindows(pid)
	if arr == 0 {
		return false
	}
	CFRelease(arr)
	why := WindowAbsence(id)
	return why != HiddenWindow && why != FullScreen && !WindowOnScreen(id)
}

// windowSpaces：窗口属于 which 里的几个桌面，问不到时 -1。系统没有公开的接口问这件事，符号缺失时总是 -1。
func windowSpaces(id uint32, which int32) int {
	tabsOnce.Do(func() {
		load()
		purego.RegisterLibFunc(&cfNumberCreate, cf, "CFNumberCreate")
		a, errA := purego.Dlsym(cg, "CGSMainConnectionID")
		b, errB := purego.Dlsym(cg, "CGSCopySpacesForWindows")
		if errA == nil && errB == nil && a != 0 && b != 0 {
			purego.RegisterFunc(&cgsConnection, a)
			purego.RegisterFunc(&cgsWindowsSpaces, b)
		}
	})
	if cgsWindowsSpaces == nil {
		return -1
	}
	loadWinhost()
	v := int32(id)
	num := cfNumberCreate(0, 3, unsafe.Pointer(&v)) // kCFNumberSInt32Type
	if num == 0 {
		return -1
	}
	defer CFRelease(num)
	ids := cfArrayCreate(0, &num, 1, 0) // 不 retain：num 比 ids 活得久
	if ids == 0 {
		return -1
	}
	defer CFRelease(ids)
	arr := cgsWindowsSpaces(cgsConnection(), which, ids)
	if arr == 0 {
		return -1
	}
	defer CFRelease(arr)
	return cfArrayGetCount(arr)
}

// ShownTab：id 是一扇窗口里没选中的标签页时，返回正露着的那一页（窗口号、进程、标题）。
// 系统标签页（访达、终端、文本编辑这类）每页各是一扇窗口，只有选中的那页在屏上，其余的不属于任何桌面；
// 最小化、隐藏、在别的桌面的窗口都还有所属桌面（2026-12-23 实测）。应用自己收起来的窗口也可能没有桌面，
// 所以还要在同一应用里找到一扇标签栏里有它标题的窗口；对不上或不止一扇都算认不出。
func ShownTab(id uint32) (Win, bool) {
	loadWinhost()
	if WindowOnScreen(id) || windowSpaces(id, allSpaces) != 0 || !AXTrusted(false) {
		return Win{}, false
	}
	pid, ok := WindowOwner(id)
	el := retainedWindow(id) // 没选中的页应用不再列出，只能用之前够到的那份
	if !ok || el == 0 {
		return Win{}, false
	}
	title := elString(el, "AXTitle")
	CFRelease(el)
	arr, _ := axWindows(pid)
	if title == "" || arr == 0 {
		if arr != 0 {
			CFRelease(arr)
		}
		return Win{}, false
	}
	defer CFRelease(arr)
	var out Win
	var found uintptr
	for i := range cfArrayGetCount(arr) {
		w := cfArrayGetValueAtIndex(arr, i)
		var num uint32
		if axUIElementGetWindow(w, &num) != 0 || !WindowOnScreen(num) || !hasTab(w, title) {
			continue
		}
		if found != 0 {
			return Win{}, false
		}
		found, out = w, Win{ID: num, PID: pid, Title: elString(w, "AXTitle")}
	}
	if found == 0 {
		return Win{}, false
	}
	reachedWindow(out.ID, found) // 它再被切走时还要靠这份元素问标题
	return out, true
}

// hasTab：窗口 win 带系统标签栏（两页以上），其中一页叫 title。
func hasTab(win uintptr, title string) bool {
	arr, kids := children(win)
	if arr == 0 {
		return false
	}
	defer CFRelease(arr)
	for _, k := range kids {
		if elString(k, "AXRole") != "AXTabGroup" {
			continue
		}
		tabs := copyAttr(k, "AXTabs")
		if tabs == 0 {
			continue
		}
		n, hit := cfArrayGetCount(tabs), false
		for i := range n {
			hit = hit || elString(cfArrayGetValueAtIndex(tabs, i), "AXTitle") == title
		}
		CFRelease(tabs)
		if n > 1 && hit {
			return true
		}
	}
	return false
}
