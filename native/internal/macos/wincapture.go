//go:build darwin

package macos

import (
	"image"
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

var (
	wcOnce                        sync.Once
	wcSRGB                        uintptr // CGColorSpace（sRGB），进程内一直留着
	cgColorSpaceCreateWithName    func(name uintptr) uintptr
	cgBitmapContextCreate         func(data unsafe.Pointer, w, h, bitsPerComponent, bytesPerRow uintptr, space uintptr, info uint32) uintptr
	cgContextDrawImage            func(ctx uintptr, r cgRect, img uintptr)
	cgBitmapContextGetData        func(ctx uintptr) unsafe.Pointer
	cgBitmapContextGetBytesPerRow func(ctx uintptr) uintptr
)

func loadWinCapture() {
	loadScreen()
	wcOnce.Do(func() {
		purego.RegisterLibFunc(&cgColorSpaceCreateWithName, cg, "CGColorSpaceCreateWithName")
		purego.RegisterLibFunc(&cgBitmapContextCreate, cg, "CGBitmapContextCreate")
		purego.RegisterLibFunc(&cgContextDrawImage, cg, "CGContextDrawImage")
		purego.RegisterLibFunc(&cgBitmapContextGetData, cg, "CGBitmapContextGetData")
		purego.RegisterLibFunc(&cgBitmapContextGetBytesPerRow, cg, "CGBitmapContextGetBytesPerRow")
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
	return captureWindow(id, x, y, w, h, below, 0)
}

// WindowThumbnail 只取指定窗口，直接绘制到小位图，不复制全尺寸 RGBA，也不合成下面的窗口。
func WindowThumbnail(id uint32, r Rect) *image.NRGBA {
	return windowThumbnail(id, r, 216)
}

// WindowOverview 读取同一屏上窗口的当前标题和独立画面，不合成桌面或遮在它上面的窗口。
// 总览和并排预览在已有录屏权限时调用。窗口可能在上一拍后已经被隐藏或被另一进程复用。
func WindowOverview(id uint32, pid int32) (*image.NRGBA, string) {
	loadWinhost()
	arr, d := windowInfo(id)
	if arr == 0 {
		return nil, ""
	}
	defer CFRelease(arr)
	if owner, ok := dictInt32(d, kWinOwnerPID); !ok || owner != pid {
		return nil, ""
	}
	if on := cfDictionaryGetValue(d, kWinOnscreen); on == 0 || !cfBooleanGetValue(on) {
		return nil, ""
	}
	r, ok := dictRect(d)
	if !ok || r.W <= 0 || r.H <= 0 {
		return nil, ""
	}
	var title string
	if name := cfDictionaryGetValue(d, kWinName); name != 0 && CFGetTypeID(name) == CFStringGetTypeID() {
		title = goString(name)
	}
	return windowThumbnail(id, r, 560), title
}

func windowThumbnail(id uint32, r Rect, side int) *image.NRGBA {
	pix, w, h := captureWindow(id, r.X, r.Y, r.W, r.H, false, side)
	if pix == nil || pix[((h/2)*w+w/2)*4+3] == 0 {
		return nil
	}
	return &image.NRGBA{Pix: pix, Stride: w * 4, Rect: image.Rect(0, 0, w, h)}
}

func captureWindow(id uint32, x, y, w, h float64, below bool, maxSide int) (pix []byte, pw, ph int) {
	loadWinCapture()
	const onScreenBelow, including = 1 << 2, 1 << 3         // CGWindowListOption
	const ignoreFraming, nominalResolution = 1 << 0, 1 << 4 // CGWindowImageOption
	opt := uint32(including)
	if below {
		opt |= onScreenBelow
	}
	img := cgWindowListCreateImage(cgRect{x, y, w, h}, opt, id, ignoreFraming|nominalResolution)
	if img == 0 || wcSRGB == 0 {
		return nil, 0, 0
	}
	defer CFRelease(img)
	pw, ph = int(cgImageGetWidth(img)), int(cgImageGetHeight(img))
	if pw == 0 || ph == 0 {
		return nil, 0, 0
	}
	if size := max(pw, ph); maxSide > 0 && size > maxSide {
		pw, ph = max(1, pw*maxSide/size), max(1, ph*maxSide/size)
	}
	const premultipliedLast = 1 // kCGImageAlphaPremultipliedLast：内存里是 R G B A
	ctx := cgBitmapContextCreate(nil, uintptr(pw), uintptr(ph), 8, 0, wcSRGB, premultipliedLast)
	if ctx == 0 {
		return nil, 0, 0
	}
	defer CFRelease(ctx)
	cgContextDrawImage(ctx, cgRect{0, 0, float64(pw), float64(ph)}, img)
	data, stride := cgBitmapContextGetData(ctx), int(cgBitmapContextGetBytesPerRow(ctx))
	if data == nil || stride < pw*4 {
		return nil, 0, 0
	}
	src := unsafe.Slice((*byte)(data), stride*ph)
	pix = make([]byte, pw*ph*4)
	for row := range ph {
		s, d := src[row*stride:row*stride+pw*4], pix[row*pw*4:(row+1)*pw*4]
		for i := 0; i < pw*4; i += 4 {
			a := uint32(s[i+3])
			d[i], d[i+1], d[i+2], d[i+3] = s[i], s[i+1], s[i+2], s[i+3]
			if a != 0 && a != 255 { // 还原成未预乘
				for j := range 3 {
					d[i+j] = uint8(min(255, (uint32(s[i+j])*255+a/2)/a))
				}
			}
		}
	}
	return pix, pw, ph
}
