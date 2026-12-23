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

// windowSpaces：窗口属于几个桌面，问不到时 -1。系统没有公开的接口问这件事，符号缺失时总是 -1。
func windowSpaces(id uint32) int {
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
	const allSpaces = 7
	arr := cgsWindowsSpaces(cgsConnection(), allSpaces, ids)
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
	if WindowOnScreen(id) || windowSpaces(id) != 0 || !AXTrusted(false) {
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
