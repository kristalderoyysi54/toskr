//go:build darwin

package macos

import (
	"image"
	"math"
	"runtime"
	"sync"
	"unsafe"

	"github.com/ebitengine/purego"
)

// 只取一个窗口的画面（融合布局取边缘色用）。

// SystemDark：系统现在是不是深色外观（别的应用跟的是它；本应用自己可以固定浅 / 深色，所以不看本应用的）。
func SystemDark() (dark bool) {
	load()
	withPool(func() {
		v := class("NSUserDefaults").Send(sel("standardUserDefaults")).Send(sel("stringForKey:"), nsString("AppleInterfaceStyle"))
		dark = goString(uintptr(v)) == "Dark"
	})
	return dark
}

// StageManagerOn：台前调度开着没有（系统设置里的开关）。
func StageManagerOn() (on bool) {
	load()
	withPool(func() {
		d := class("NSUserDefaults").Send(sel("alloc")).Send(sel("initWithSuiteName:"), nsString("com.apple.WindowManager"))
		on = d.Send(sel("boolForKey:"), nsString("GloballyEnabled")) != 0
		d.Send(sel("release"))
	})
	return on
}

var (
	wcOnce                        sync.Once
	wcSRGB                        uintptr // CGColorSpace（sRGB），进程内一直留着
	cgColorSpaceCreateWithName    func(name uintptr) uintptr
	cgBitmapContextCreate         func(data unsafe.Pointer, w, h, bitsPerComponent, bytesPerRow uintptr, space uintptr, info uint32) uintptr
	cgContextDrawImage            func(ctx uintptr, r cgRect, img uintptr)
	cgBitmapContextGetData        func(ctx uintptr) unsafe.Pointer
	cgBitmapContextGetBytesPerRow func(ctx uintptr) uintptr
	cgDisplayCopyDisplayMode      func(display uint32) uintptr
	cgDisplayModeGetWidth         func(mode uintptr) uintptr
	cgDisplayModeGetPixelWidth    func(mode uintptr) uintptr
	cgDisplayModeRelease          func(mode uintptr)
)

func loadWinCapture() {
	loadScreen()
	wcOnce.Do(func() {
		purego.RegisterLibFunc(&cgColorSpaceCreateWithName, cg, "CGColorSpaceCreateWithName")
		purego.RegisterLibFunc(&cgBitmapContextCreate, cg, "CGBitmapContextCreate")
		purego.RegisterLibFunc(&cgContextDrawImage, cg, "CGContextDrawImage")
		purego.RegisterLibFunc(&cgBitmapContextGetData, cg, "CGBitmapContextGetData")
		purego.RegisterLibFunc(&cgBitmapContextGetBytesPerRow, cg, "CGBitmapContextGetBytesPerRow")
		purego.RegisterLibFunc(&cgDisplayCopyDisplayMode, cg, "CGDisplayCopyDisplayMode")
		purego.RegisterLibFunc(&cgDisplayModeGetWidth, cg, "CGDisplayModeGetWidth")
		purego.RegisterLibFunc(&cgDisplayModeGetPixelWidth, cg, "CGDisplayModeGetPixelWidth")
		purego.RegisterLibFunc(&cgDisplayModeRelease, cg, "CGDisplayModeRelease")
		wcSRGB = cgColorSpaceCreateWithName(deref(cg, "kCGColorSpaceSRGB"))
	})
}

// CaptureWindow 只取一个窗口（CGWindowID）落在全局 pt 矩形内的画面，不管它上面盖着什么；1pt 一个像素。
// below=true 时连它下面的窗口一起合成——半透明窗口在屏幕上看到的就是这个结果。
//
// 返回 sRGB 下未预乘的 RGBA：矩形里什么都没有的地方（圆角之外、超出窗口的部分）alpha 为 0。失败返回 nil。
// 窗口服务器给的像素是显示器色域下的数值（内建屏是 P3），直接当 sRGB 用，饱和的颜色会差出十来个色阶——
// 所以先画进一块 sRGB 位图，由系统换算；显示器能显示而 sRGB 表示不了的颜色取最接近的。
func CaptureWindow(id uint32, x, y, w, h float64, below bool) (pix []byte, pw, ph int) {
	return captureWindow(id, x, y, w, h, below, false, 0, 0)
}

// WindowThumbnail 只取指定窗口，直接绘制到小位图，不复制全尺寸 RGBA，也不合成下面的窗口。
func WindowThumbnail(id uint32, r Rect) *image.NRGBA {
	return windowThumbnail(id, r, false, 216, 216)
}

// WindowOverview 读取同一屏上窗口的当前标题和独立画面，不合成桌面或遮在它上面的窗口。
// w×h 是画面在总览里显示的大小（pt）：按窗口所在屏的倍率取到这么多像素，2x 屏上不再放大着看。
// 总览和并排预览在已有录屏权限时调用。窗口可能在上一拍后已经被隐藏或被另一进程复用。
func WindowOverview(id uint32, pid int32, w, h float64) (*image.NRGBA, string) {
	r, title, ok := overviewWindow(id, pid)
	if !ok {
		return nil, ""
	}
	pw, ph, best := overviewPixels(r, w, h, displayScale(r))
	return windowThumbnail(id, r, best, pw, ph), title
}

// WindowZoom：窗口按所在屏原生分辨率的画面，和缩一半的一张（预乘 RGBA，ui.NewBitmap 直接用、不再转换），
// 以及每 pt 几个像素。总览缩放动画两端画面铺满窗口原位，卡片大小的图在那里要放大好几倍。
func WindowZoom(id uint32, pid int32) (levels []*image.RGBA, perPt float64) {
	r, _, ok := overviewWindow(id, pid)
	if !ok {
		return nil, 0
	}
	img := windowImage(id, cgRect{r.X, r.Y, r.W, r.H}, false, true)
	if img == 0 {
		return nil, 0
	}
	defer CFRelease(img)
	pw, ph := int(cgImageGetWidth(img)), int(cgImageGetHeight(img))
	for range 2 {
		im := image.NewRGBA(image.Rect(0, 0, pw, ph))
		if !drawInto(img, im) {
			return nil, 0
		}
		if len(levels) == 0 && im.Pix[((ph/2)*pw+pw/2)*4+3] == 0 {
			return nil, 0 // 窗口没画出来（同 windowThumbnail）
		}
		levels = append(levels, im)
		pw, ph = max(1, (pw+1)/2), max(1, (ph+1)/2)
	}
	return levels, float64(levels[0].Rect.Dx()) / r.W
}

// WindowPart：窗口落在全局 pt 矩形 r 里的画面，pw×ph 像素，sRGB 预乘，不管上面盖着什么。
// below 时连它下面的窗口一起合成；否则只有它自己，圆角外透明。取不到返回 nil。
func WindowPart(id uint32, r Rect, pw, ph int, below bool) *image.RGBA {
	img := windowImage(id, cgRect{r.X, r.Y, r.W, r.H}, below, true)
	if img == 0 {
		return nil
	}
	defer CFRelease(img)
	out := image.NewRGBA(image.Rect(0, 0, pw, ph))
	if !drawInto(img, out) {
		return nil
	}
	return out
}

// ScreenImage：屏幕上看到的样子落在全局 pt 矩形 r 里的一块，原生像素，sRGB，不含光标。取不到返回 nil。
func ScreenImage(r Rect) *image.RGBA {
	loadWinCapture()
	const onScreenOnly, bestResolution = 1 << 0, 1 << 3
	img := cgWindowListCreateImage(cgRect{r.X, r.Y, r.W, r.H}, onScreenOnly, 0, bestResolution)
	if img == 0 {
		return nil
	}
	defer CFRelease(img)
	out := image.NewRGBA(image.Rect(0, 0, int(cgImageGetWidth(img)), int(cgImageGetHeight(img))))
	if wcSRGB == 0 || !drawInto(img, out) {
		return nil
	}
	return out
}

// overviewWindow：窗口还是 pid 的、在屏上，返回它的位置和标题。窗口可能在上一拍后已经被隐藏或被另一进程复用。
func overviewWindow(id uint32, pid int32) (r Rect, title string, ok bool) {
	loadWinhost()
	arr, d := windowInfo(id)
	if arr == 0 {
		return Rect{}, "", false
	}
	defer CFRelease(arr)
	if owner, ok := dictInt32(d, kWinOwnerPID); !ok || owner != pid {
		return Rect{}, "", false
	}
	if on := cfDictionaryGetValue(d, kWinOnscreen); on == 0 || !cfBooleanGetValue(on) {
		return Rect{}, "", false
	}
	r, ok = dictRect(d)
	if !ok || r.W <= 0 || r.H <= 0 {
		return Rect{}, "", false
	}
	if name := cfDictionaryGetValue(d, kWinName); name != 0 && CFGetTypeID(name) == CFStringGetTypeID() {
		title = goString(name)
	}
	return r, title, true
}

// overviewPixels：窗口按比例放进 w×h pt、在 scale 倍屏上要的像素。1pt 一像素的图够用时照旧取它；
// 不够（窗口比要显示的像素还小）才按屏幕原生分辨率取——原生图大 scale² 倍，取和缩都慢。
func overviewPixels(win Rect, w, h, scale float64) (pw, ph int, best bool) {
	k := min(w/win.W, h/win.H) * scale // 窗口每 pt 要几个像素
	return int(math.Ceil(win.W * k)), int(math.Ceil(win.H * k)), k > 1
}

// displayScale：r 中心所在屏的倍率（屏幕像素 / pt），查不到按 1。
func displayScale(r Rect) float64 {
	loadWinCapture()
	var id, n uint32
	if cgGetDisplaysWithRect(cgRect{r.X + r.W/2, r.Y + r.H/2, 1, 1}, 1, &id, &n) != 0 || n == 0 {
		return 1
	}
	mode := cgDisplayCopyDisplayMode(id)
	if mode == 0 {
		return 1
	}
	defer cgDisplayModeRelease(mode)
	return max(1, float64(cgDisplayModeGetPixelWidth(mode))/float64(max(1, cgDisplayModeGetWidth(mode))))
}

func windowThumbnail(id uint32, r Rect, best bool, maxW, maxH int) *image.NRGBA {
	pix, w, h := captureWindow(id, r.X, r.Y, r.W, r.H, false, best, maxW, maxH)
	if pix == nil || pix[((h/2)*w+w/2)*4+3] == 0 {
		return nil
	}
	return &image.NRGBA{Pix: pix, Stride: w * 4, Rect: image.Rect(0, 0, w, h)}
}

// captureWindow：best=false 时 1pt 一像素，true 时按屏幕原生分辨率；maxW、maxH 大于 0 时按比例缩进这个像素框（不放大）。
func captureWindow(id uint32, x, y, w, h float64, below, best bool, maxW, maxH int) (pix []byte, pw, ph int) {
	img := windowImage(id, cgRect{x, y, w, h}, below, best)
	if img == 0 {
		return nil, 0, 0
	}
	defer CFRelease(img)
	pw, ph = int(cgImageGetWidth(img)), int(cgImageGetHeight(img))
	if maxW > 0 && maxH > 0 && (pw > maxW || ph > maxH) {
		if pw*maxH >= ph*maxW {
			pw, ph = maxW, max(1, ph*maxW/pw)
		} else {
			pw, ph = max(1, pw*maxH/ph), maxH
		}
	}
	dst := image.NewRGBA(image.Rect(0, 0, pw, ph))
	if !drawInto(img, dst) {
		return nil, 0, 0
	}
	unpremultiply(dst.Pix)
	return dst.Pix, pw, ph
}

// unpremultiply：就地把预乘的 R G B A 还原成未预乘。
func unpremultiply(pix []byte) {
	for i := 0; i+3 < len(pix); i += 4 {
		if a := uint32(pix[i+3]); a != 0 && a != 255 {
			for j := range 3 {
				pix[i+j] = uint8(min(255, (uint32(pix[i+j])*255+a/2)/a))
			}
		}
	}
}

// windowImage：窗口在 r 内的画面（CGImage，调用方 CFRelease），失败或空图返回 0。
func windowImage(id uint32, r cgRect, below, best bool) uintptr {
	loadWinCapture()
	const onScreenBelow, including = 1 << 2, 1 << 3                                 // CGWindowListOption
	const ignoreFraming, bestResolution, nominalResolution = 1 << 0, 1 << 3, 1 << 4 // CGWindowImageOption
	opt, res := uint32(including), uint32(nominalResolution)
	if below {
		opt |= onScreenBelow
	}
	if best {
		res = bestResolution
	}
	img := cgWindowListCreateImage(r, opt, id, ignoreFraming|res)
	if img != 0 && (wcSRGB == 0 || cgImageGetWidth(img) == 0 || cgImageGetHeight(img) == 0) {
		CFRelease(img)
		img = 0
	}
	return img
}

// drawInto：把 img 缩放画进 dst（sRGB 预乘 R G B A）。位图直接用 dst 的内存，画的时候钉住——
// 不另开一块系统内存再复制（窗口原生分辨率一张近 30MB）。
func drawInto(img uintptr, dst *image.RGBA) bool {
	const premultipliedLast = 1 // kCGImageAlphaPremultipliedLast：内存里是 R G B A
	b := dst.Rect
	if b.Empty() {
		return false
	}
	var pin runtime.Pinner
	pin.Pin(&dst.Pix[0])
	defer pin.Unpin()
	ctx := cgBitmapContextCreate(unsafe.Pointer(&dst.Pix[0]), uintptr(b.Dx()), uintptr(b.Dy()), 8, uintptr(dst.Stride), wcSRGB, premultipliedLast)
	if ctx == 0 {
		return false
	}
	cgContextDrawImage(ctx, cgRect{0, 0, float64(b.Dx()), float64(b.Dy())}, img)
	CFRelease(ctx)
	return true
}
