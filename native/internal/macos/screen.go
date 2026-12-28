//go:build darwin

package macos

import (
	"fmt"
	"strings"
	"sync"
	"unsafe"

	"github.com/ebitengine/purego"
	"github.com/ebitengine/purego/objc"
)

// 截图用的系统接口：屏幕录制权限、屏上窗口列表（悬停吸附）、遮罩窗层级。
// 对应 Rust 版 screenshot.rs 的 copy_window_info / create_overlay。

var (
	scrOnce                                sync.Once
	cgGetDisplaysWithRect                  func(cgRect, uint32, *uint32, *uint32) int32
	cgSessionCopyCurrentDictionary         func() uintptr
	cgPreflightScreenCaptureAccess         func() bool
	cgRequestScreenCaptureAccess           func() bool
	cgWindowListCopyWindowInfo             func(option, relative uint32) uintptr
	cgRectMakeWithDictionaryRepresentation func(dict uintptr, rect *cgRect) bool
	cfArrayGetCount                        func(a uintptr) int
	cfArrayGetValueAtIndex                 func(a uintptr, i int) uintptr
	cfDictionaryGetValue                   func(d, key uintptr) uintptr
	cfNumberGetValue                       func(n uintptr, typ int, out unsafe.Pointer) bool
	kWinLayer, kWinBounds, kWinOwnerPID    uintptr
	cgWindowListCreateImage                func(rect cgRect, option, relative, imageOption uint32) uintptr
	cgImageGetWidth, cgImageGetHeight      func(img uintptr) uintptr
	cgImageGetBytesPerRow                  func(img uintptr) uintptr
	cgImageGetBitsPerPixel                 func(img uintptr) uintptr
	cgImageGetBitmapInfo                   func(img uintptr) uint32
	cgImageGetDataProvider                 func(img uintptr) uintptr
	cgDataProviderCopyData                 func(p uintptr) uintptr
	cfDataGetBytePtr                       func(d uintptr) unsafe.Pointer
	cfDataGetLength                        func(d uintptr) int
	cgWarpMouseCursorPosition              func(p cgPoint) int32
)

type cgPoint struct{ X, Y float64 }

type cgRect struct{ X, Y, W, H float64 }

func loadScreen() {
	scrOnce.Do(func() {
		load()
		purego.RegisterLibFunc(&cgGetDisplaysWithRect, cg, "CGGetDisplaysWithRect")
		purego.RegisterLibFunc(&cgSessionCopyCurrentDictionary, cg, "CGSessionCopyCurrentDictionary")
		purego.RegisterLibFunc(&cgPreflightScreenCaptureAccess, cg, "CGPreflightScreenCaptureAccess")
		purego.RegisterLibFunc(&cgRequestScreenCaptureAccess, cg, "CGRequestScreenCaptureAccess")
		purego.RegisterLibFunc(&cgWindowListCopyWindowInfo, cg, "CGWindowListCopyWindowInfo")
		purego.RegisterLibFunc(&cgRectMakeWithDictionaryRepresentation, cg, "CGRectMakeWithDictionaryRepresentation")
		purego.RegisterLibFunc(&cfArrayGetCount, cf, "CFArrayGetCount")
		purego.RegisterLibFunc(&cfArrayGetValueAtIndex, cf, "CFArrayGetValueAtIndex")
		purego.RegisterLibFunc(&cfDictionaryGetValue, cf, "CFDictionaryGetValue")
		purego.RegisterLibFunc(&cfNumberGetValue, cf, "CFNumberGetValue")
		purego.RegisterLibFunc(&cgWindowListCreateImage, cg, "CGWindowListCreateImage")
		purego.RegisterLibFunc(&cgImageGetWidth, cg, "CGImageGetWidth")
		purego.RegisterLibFunc(&cgImageGetHeight, cg, "CGImageGetHeight")
		purego.RegisterLibFunc(&cgImageGetBytesPerRow, cg, "CGImageGetBytesPerRow")
		purego.RegisterLibFunc(&cgImageGetBitsPerPixel, cg, "CGImageGetBitsPerPixel")
		purego.RegisterLibFunc(&cgImageGetBitmapInfo, cg, "CGImageGetBitmapInfo")
		purego.RegisterLibFunc(&cgImageGetDataProvider, cg, "CGImageGetDataProvider")
		purego.RegisterLibFunc(&cgDataProviderCopyData, cg, "CGDataProviderCopyData")
		purego.RegisterLibFunc(&cfDataGetBytePtr, cf, "CFDataGetBytePtr")
		purego.RegisterLibFunc(&cfDataGetLength, cf, "CFDataGetLength")
		purego.RegisterLibFunc(&cgWarpMouseCursorPosition, cg, "CGWarpMouseCursorPosition")
		kWinLayer = deref(cg, "kCGWindowLayer")
		kWinBounds = deref(cg, "kCGWindowBounds")
		kWinOwnerPID = deref(cg, "kCGWindowOwnerPID")
	})
}

// ScreenCaptureAllowed：是否已有屏幕录制权限（不弹窗）。
func ScreenCaptureAllowed() bool { loadScreen(); return cgPreflightScreenCaptureAccess() }

// RequestScreenCapture：请求屏幕录制权限（首次弹系统窗，之后由用户去设置里开）。
func RequestScreenCapture() bool { loadScreen(); return cgRequestScreenCaptureAccess() }

// WinRect 是屏上的一扇窗口：全局坐标（pt，原点为主屏左上角）、编号、进程、层级。
type WinRect struct {
	X, Y, W, H float64
	ID         uint32
	PID, Layer int32
	Named      bool // 有标题：菜单、气泡、下拉这类附属窗口没有
	Snap       bool // 截图时可以点选、吸附
}

// WindowRects：屏上的窗口，自顶向下；宽或高小于 8pt 的、桌面层的不算。其他应用只有普通层（0）的能点选。
// self 为本进程：includeSelf 时本进程的窗口（面板、钉图常在浮动层 0–19）也能点选，否则不列出来。
func WindowRects(self int32, includeSelf bool) []WinRect {
	loadWinhost()
	const onScreenOnly, excludeDesktop = 1 << 0, 1 << 4
	arr := cgWindowListCopyWindowInfo(onScreenOnly|excludeDesktop, 0)
	if arr == 0 {
		return nil
	}
	defer CFRelease(arr)
	const sint32, kind = 3, 3
	var out []WinRect
	for i := range cfArrayGetCount(arr) {
		d := cfArrayGetValueAtIndex(arr, i)
		var layer, pid int32
		if n := cfDictionaryGetValue(d, kWinLayer); n == 0 || !cfNumberGetValue(n, sint32, unsafe.Pointer(&layer)) {
			continue
		}
		if n := cfDictionaryGetValue(d, kWinOwnerPID); n != 0 {
			cfNumberGetValue(n, kind, unsafe.Pointer(&pid))
		}
		snap := layer == 0
		if pid == self {
			snap = layer < 20
		}
		if layer < 0 || pid == self && !includeSelf {
			continue
		}
		var r cgRect
		if b := cfDictionaryGetValue(d, kWinBounds); b == 0 || !cgRectMakeWithDictionaryRepresentation(b, &r) || r.W < 8 || r.H < 8 {
			continue
		}
		id, _ := dictInt32(d, kWinNumber)
		name := cfDictionaryGetValue(d, kWinName)
		out = append(out, WinRect{r.X, r.Y, r.W, r.H, uint32(id), pid, layer, name != 0 && goString(name) != "", snap})
	}
	return out
}

// MakeOverlay 把窗口设成截图遮罩：层级 1000（盖过菜单栏与 Dock）、所有桌面、全屏 Space 上也显示、不进窗口循环。
// OverlayLevel：截图遮罩的窗口层级（高于菜单栏与全屏应用）。
const OverlayLevel = 1000

func MakeOverlay(nsWindow uintptr) {
	if nsWindow == 0 {
		return
	}
	load()
	w := objc.ID(nsWindow)
	// 去掉 titled 样式改为无边框：带 titled 的窗口（mygo 的 Frameless 仍是 titled + fullSizeContentView）在上屏时会被系统
	// 约束到菜单栏下方——实测主屏下移 38pt、外接屏 25pt，截图冻结画面整体下沉、Dock 被切掉。保留 nonactivatingPanel。
	makeBorderless(w, true)
	w.Send(sel("setLevel:"), OverlayLevel)
	const joinAll, stationary, ignoresCycle, fullScreenAux = 1 << 0, 1 << 4, 1 << 6, 1 << 8
	w.Send(sel("setCollectionBehavior:"), uint(joinAll|stationary|ignoresCycle|fullScreenAux))
	w.Send(sel("setAcceptsMouseMovedEvents:"), true)
}

// ActivateSelf 让本应用到前台（遮罩要接键盘）。
func ActivateSelf() {
	load()
	withPool(func() {
		app := class("NSApplication").Send(sel("sharedApplication"))
		app.Send(sel("activateIgnoringOtherApps:"), true)
	})
}

// CaptureRect 截取全局 pt 矩形内的屏幕（原生像素，RGBA，不透明）。长截屏逐帧取用，
// 进程内调用比起 screencapture 子进程快一个数量级。失败返回 nil。
// below 非 0 时只截该窗口（CGWindowID）之下的内容：长截屏的边框与提示不会被截进去。
func CaptureRect(x, y, w, h float64, below uint32) (pix []byte, pw, ph int) {
	loadScreen()
	const onScreenOnly, onScreenBelow, bestResolution = 1 << 0, 1 << 2, 1 << 3
	opt := uint32(onScreenOnly)
	if below != 0 {
		opt = onScreenBelow
	}
	img := cgWindowListCreateImage(cgRect{x, y, w, h}, opt, below, bestResolution)
	if img == 0 {
		return nil, 0, 0
	}
	defer CFRelease(img)
	pw, ph = int(cgImageGetWidth(img)), int(cgImageGetHeight(img))
	stride := int(cgImageGetBytesPerRow(img))
	if cgImageGetBitsPerPixel(img) != 32 || pw == 0 || ph == 0 {
		return nil, 0, 0
	}
	data := cgDataProviderCopyData(cgImageGetDataProvider(img))
	if data == 0 {
		return nil, 0, 0
	}
	defer CFRelease(data)
	n := cfDataGetLength(data)
	src := unsafe.Slice((*byte)(cfDataGetBytePtr(data)), n)
	// 32 位小端（kCGBitmapByteOrder32Little）为 BGRA，否则按 RGBA / ARGB 处理
	info := cgImageGetBitmapInfo(img)
	little := info&0x7000 == 0x2000
	alphaFirst := info&0x1f == 2 || info&0x1f == 4 || info&0x1f == 6
	pix = make([]byte, pw*ph*4)
	for row := range ph {
		s := src[row*stride : row*stride+pw*4]
		d := pix[row*pw*4 : (row+1)*pw*4]
		for i := 0; i < pw*4; i += 4 {
			switch {
			case little: // BGRA
				d[i], d[i+1], d[i+2] = s[i+2], s[i+1], s[i]
			case alphaFirst: // ARGB
				d[i], d[i+1], d[i+2] = s[i+1], s[i+2], s[i+3]
			default: // RGBA
				d[i], d[i+1], d[i+2] = s[i], s[i+1], s[i+2]
			}
			d[i+3] = 255
		}
	}
	return pix, pw, ph
}

// WarpCursor 把光标移到全局 pt 位置（长截屏开始时移到选区中央，滚轮才落在要截的区域上）。
func WarpCursor(x, y float64) {
	loadScreen()
	cgWarpMouseCursorPosition(cgPoint{x, y})
}

// WindowNumber：NSWindow 的 windowNumber（即 CGWindowID）。
func WindowNumber(nsWindow uintptr) uint32 {
	if nsWindow == 0 {
		return 0
	}
	load()
	return uint32(objc.Send[int](objc.ID(nsWindow), sel("windowNumber")))
}

// RaiseIMEWindows：输入法候选窗由系统画在本进程里（实测层级 20），会被遮罩挡住（同 Tauri raise_ime_windows）：
// 把本进程中可见、不属于 ours（mygo 窗口）、层级不高于遮罩的窗口提到遮罩之上，返回被提升的窗口类名与尺寸。仅限主线程。
func RaiseIMEWindows(ours map[uintptr]bool) []string {
	load()
	var raised []string
	withPool(func() {
		wins := class("NSApplication").Send(sel("sharedApplication")).Send(sel("windows"))
		for i, n := 0, objc.Send[int](wins, sel("count")); i < n; i++ {
			w := wins.Send(sel("objectAtIndex:"), i)
			if ours[uintptr(w)] || !objc.Send[bool](w, sel("isVisible")) || objc.Send[int](w, sel("level")) > OverlayLevel {
				continue
			}
			cls := goString(uintptr(w.Send(sel("className"))))
			if strings.Contains(cls, "StatusBar") { // 菜单栏托盘图标也是本进程窗口，不能提上来
				continue
			}
			w.Send(sel("setLevel:"), OverlayLevel+1)
			f := objc.Send[cgRect](w, sel("frame"))
			raised = append(raised, fmt.Sprintf("%s %.0f×%.0f", cls, f.W, f.H))
		}
	})
	return raised
}

// PinOverlayFrame 把遮罩窗精确放到全局 pt 矩形（左上原点，同 mygo 坐标）：直接 setFrame:display:，不经
// constrainFrameRect。带标题栏样式的无边框窗在显示时会被系统推到菜单栏下方，截图冻结画面整体下移一个菜单栏高。
// 返回设置后的实际 frame（Cocoa 左下原点，诊断用）。
func PinOverlayFrame(nsWindow uintptr, x, y, w, h float64) (before, after [4]float64) {
	if nsWindow == 0 {
		return
	}
	load()
	withPool(func() {
		win := objc.ID(nsWindow)
		screens := class("NSScreen").Send(sel("screens"))
		if objc.Send[int](screens, sel("count")) == 0 {
			return
		}
		primary := objc.Send[cgRect](screens.Send(sel("objectAtIndex:"), 0), sel("frame"))
		f := objc.Send[cgRect](win, sel("frame"))
		before = [4]float64{f.X, f.Y, f.W, f.H}
		want := cgRect{X: x, Y: primary.H - (y + h), W: w, H: h}
		if f != want {
			win.Send(sel("setFrame:display:"), want, true)
		}
		g := objc.Send[cgRect](win, sel("frame"))
		after = [4]float64{g.X, g.Y, g.W, g.H}
	})
	return
}

// MakeBorderless：把 mygo 的 Frameless 窗（titled + fullSizeContentView）改为真正无边框，系统不再把它约束到菜单栏下方。
// 截图遮罩、长截屏边框 / 预览、钉图这类必须落在精确屏幕坐标上的窗用。panel = 保留 nonactivatingPanel。
func MakeBorderless(nsWindow uintptr, panel bool) {
	if nsWindow == 0 {
		return
	}
	load()
	withPool(func() { makeBorderless(objc.ID(nsWindow), panel) })
}

func makeBorderless(w objc.ID, panel bool) {
	frame := objc.Send[cgRect](w, sel("frame"))
	mask := uint(0)
	if panel {
		mask = 1 << 7 // NSWindowStyleMaskNonactivatingPanel
	}
	w.Send(sel("setStyleMask:"), mask)
	w.Send(sel("setFrame:display:"), frame, false)
}

// KeyOnlyIfNeeded：浮窗（NSPanel）只在点到需要键盘的视图时才成为键盘窗口（setBecomesKeyOnlyIfNeeded:）。
// 剪贴页侧边速览用：点里面的按钮不抢面板的键盘焦点，面板不会因此失焦收起。主线程调用。
func KeyOnlyIfNeeded(nsWindow uintptr) {
	if nsWindow == 0 {
		return
	}
	load()
	withPool(func() { objc.ID(nsWindow).Send(sel("setBecomesKeyOnlyIfNeeded:"), true) })
}

// NeverKey：这扇浮窗永远不拿键盘，点它里面的按钮、拖它都不拿。KeyOnlyIfNeeded 管不住 mygo 自绘的窗口：它的绘制视图一律答「需要键盘」（实测）。做法同 InstallCrossCursor：给 canBecomeKeyWindow 包一层，
// 打过记号的窗口答「不能」，别的照原来的答；记号随窗口一起销毁。不能给它单独换个类（object_setClass）：
// 系统在窗口上挂着自己的观察者，换了类，销毁时会抛异常、整个应用崩掉（实测）。主线程调用。
func NeverKey(nsWindow uintptr) {
	if nsWindow == 0 {
		return
	}
	load()
	neverKeyOnce.Do(func() {
		lib, err := purego.Dlopen("/usr/lib/libobjc.A.dylib", purego.RTLD_NOW|purego.RTLD_GLOBAL)
		if err != nil {
			return
		}
		var method func(cls objc.Class, s objc.SEL) uintptr
		var setImpl func(m uintptr, imp objc.IMP) uintptr
		purego.RegisterLibFunc(&method, lib, "class_getInstanceMethod")
		purego.RegisterLibFunc(&setImpl, lib, "method_setImplementation")
		purego.RegisterLibFunc(&setAssociated, lib, "objc_setAssociatedObject")
		purego.RegisterLibFunc(&getAssociated, lib, "objc_getAssociatedObject")
		neverKeyWas = setImpl(method(objc.ID(nsWindow).Class(), sel("canBecomeKeyWindow")), objc.NewIMP(func(self objc.ID, cmd objc.SEL) bool {
			if getAssociated(self, sel("toskrNeverKey")) != 0 {
				return false
			}
			r, _, _ := purego.SyscallN(neverKeyWas, uintptr(self), uintptr(cmd))
			return r&0xff != 0
		}))
	})
	if neverKeyWas != 0 {
		withPool(func() {
			const retain = 1 // OBJC_ASSOCIATION_RETAIN_NONATOMIC
			setAssociated(objc.ID(nsWindow), sel("toskrNeverKey"), class("NSNumber").Send(sel("numberWithBool:"), true), retain)
		})
	}
}

var (
	neverKeyOnce  sync.Once
	neverKeyWas   uintptr // 原来的 canBecomeKeyWindow
	setAssociated func(obj objc.ID, key objc.SEL, value objc.ID, policy uintptr)
	getAssociated func(obj objc.ID, key objc.SEL) objc.ID
)

// MakeSquare 把窗口改成无标题栏的直角窗，保留边缘缩放与最小化（Platinum 的设置窗 / 详情窗：
// 标题栏、关闭 / 缩放 / 收起框都由视图自绘）。带标题栏的窗口在 macOS 上一定是圆角，会切掉自绘黑框的四角。
// 关窗走 close（不经 performClose:），所以不需要 closable 位。主线程调用。
func MakeSquare(nsWindow uintptr) {
	if nsWindow == 0 {
		return
	}
	load()
	withPool(func() {
		w := objc.ID(nsWindow)
		frame := objc.Send[cgRect](w, sel("frame"))
		w.Send(sel("setStyleMask:"), uint(1<<2|1<<3)) // NSWindowStyleMaskMiniaturizable | NSWindowStyleMaskResizable
		w.Send(sel("setFrame:display:"), frame, false)
		w.Send(sel("setHasShadow:"), true)
	})
}

// SetCornerRadius 改无边框窗口的圆角（mygo 的 CornerRadius 只在建窗时定）：内容视图与它里面的材质视图一起改，
// 0 = 直角。主题切换时面板用。主线程调用。
func SetCornerRadius(nsWindow uintptr, radius float64) {
	if nsWindow == 0 {
		return
	}
	load()
	withPool(func() {
		w := objc.ID(nsWindow)
		apply := func(v objc.ID) {
			if v == 0 {
				return
			}
			if objc.Send[bool](v, sel("respondsToSelector:"), sel("setCornerRadius:")) { // 液态玻璃视图自己圆角
				v.Send(sel("setCornerRadius:"), radius)
			}
			if layer := objc.Send[objc.ID](v, sel("layer")); layer != 0 { // 视图自己会圆角时图层也一并改，哪条生效都对
				layer.Send(sel("setCornerRadius:"), radius)
			}
		}
		content := objc.Send[objc.ID](w, sel("contentView"))
		apply(content)
		subs := objc.Send[objc.ID](content, sel("subviews"))
		for i, n := uint(0), objc.Send[uint](subs, sel("count")); i < n; i++ {
			apply(objc.Send[objc.ID](subs, sel("objectAtIndex:"), i))
		}
		w.Send(sel("invalidateShadow"))
	})
}

// squareMasks：SetSquarePanel 改成直角前各窗口原来的 styleMask（切回时还原）。主线程读写。
var squareMasks = map[uintptr]uint{}

// SetSquarePanel 把面板在「带标题样式（系统裁圆角）」与「无标题直角」之间切换，保留不抢焦点与边缘缩放。
// 光把内容图层圆角改成 0 不够：带标题样式的窗口（mygo 的 Frameless 也是，只是藏了标题栏）系统自己会裁圆角。
// radius 是切回圆角时内容图层的圆角。主线程调用，不要在视图构建过程中调（会换掉窗框视图）。
func SetSquarePanel(nsWindow uintptr, square bool, radius float64) {
	if nsWindow == 0 {
		return
	}
	load()
	withPool(func() {
		w := objc.ID(nsWindow)
		frame := objc.Send[cgRect](w, sel("frame"))
		orig, saved := squareMasks[nsWindow]
		switch {
		case square && !saved:
			cur := objc.Send[uint](w, sel("styleMask"))
			squareMasks[nsWindow] = cur
			w.Send(sel("setStyleMask:"), cur&(1<<3|1<<7)) // 只留 resizable 与 nonactivatingPanel
		case !square && saved:
			delete(squareMasks, nsWindow)
			w.Send(sel("setStyleMask:"), orig)
			if orig&1 != 0 { // 还原后标题栏会重新出现：照建窗时那样藏起来
				w.Send(sel("setTitlebarAppearsTransparent:"), true)
				w.Send(sel("setTitleVisibility:"), 1)
				for i := 0; i < 3; i++ {
					if b := objc.Send[objc.ID](w, sel("standardWindowButton:"), i); b != 0 {
						b.Send(sel("setHidden:"), true)
					}
				}
			}
		}
		w.Send(sel("setFrame:display:"), frame, true)
	})
	if square {
		radius = 0
	}
	SetCornerRadius(nsWindow, radius)
}

// InvalidateShadow 让系统按窗口当前画出来的形状重算阴影与外圈描边。改圆角的那一帧内容还没重画，
// 当场重算拿到的仍是旧形状（实测：内容已直角，外圈还留一圈圆角），要等画完再调一次。主线程调用。
func InvalidateShadow(nsWindow uintptr) {
	if nsWindow == 0 {
		return
	}
	load()
	withPool(func() { objc.ID(nsWindow).Send(sel("invalidateShadow")) })
}

// CursorLocation：光标的全局 pt 坐标（原点为主屏左上角，同 WinRect）。主线程调用。
func CursorLocation() (x, y float64) {
	load()
	withPool(func() {
		p := objc.Send[cgPoint](class("NSEvent"), sel("mouseLocation"))
		x, y = p.X, p.Y
		screens := class("NSScreen").Send(sel("screens"))
		if objc.Send[int](screens, sel("count")) > 0 {
			y = objc.Send[cgRect](screens.Send(sel("objectAtIndex:"), 0), sel("frame")).H - p.Y
		}
	})
	return
}

// HasDisplay 检查原位是否仍有屏幕覆盖，不能把断开的屏幕当作应用无响应。
func HasDisplay(r Rect) bool {
	loadScreen()
	var id, n uint32
	return cgGetDisplaysWithRect(cgRect(r), 1, &id, &n) == 0 && n > 0
}

// ScreenLocked 供窗口归位和录屏可用性检查共用。
func ScreenLocked() bool {
	loadScreen()
	d := cgSessionCopyCurrentDictionary()
	if d == 0 {
		return false
	}
	defer CFRelease(d)
	key := cfString("CGSSessionScreenIsLocked")
	defer CFRelease(key)
	return cfDictionaryGetValue(d, key) == kCFBooleanTrue
}

// SetWindowButtonsHidden 藏起 / 露出窗口左上角的三个系统按钮（关闭、缩小、缩放）。详情窗停进融合时藏起，回成独立窗口时露出。主线程调用。
// WindowOnActiveSpace：本进程的窗口是否在当前桌面上（不问窗口服务器的窗口列表：刚露出来的窗口那里还没登记）。
func WindowOnActiveSpace(nsWindow uintptr) bool {
	if nsWindow == 0 {
		return false
	}
	load()
	on := false
	withPool(func() { on = objc.Send[bool](objc.ID(nsWindow), sel("isOnActiveSpace")) })
	return on
}

func SetWindowButtonsHidden(nsWindow uintptr, hidden bool) {
	if nsWindow == 0 {
		return
	}
	load()
	withPool(func() {
		w := objc.ID(nsWindow)
		for i := 0; i < 3; i++ {
			if b := objc.Send[objc.ID](w, sel("standardWindowButton:"), i); b != 0 {
				b.Send(sel("setHidden:"), hidden)
			}
		}
	})
}
