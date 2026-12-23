//go:build darwin

package macos

import (
	"image"
	"sync"
	"unsafe"

	"github.com/ebitengine/purego"
)

var (
	pngOnce                        sync.Once
	cgDataProviderCreateWithName   func(path unsafe.Pointer) uintptr
	cgImageCreateWithPNGDataSource func(provider uintptr, decode unsafe.Pointer, interpolate bool, intent int32) uintptr
)

// PNGToSRGB 读一张带色彩配置的 PNG，按它的配置换算到 sRGB。失败返回 nil。
func PNGToSRGB(path string) *image.RGBA {
	loadWinCapture()
	pngOnce.Do(func() {
		purego.RegisterLibFunc(&cgDataProviderCreateWithName, cg, "CGDataProviderCreateWithFilename")
		purego.RegisterLibFunc(&cgImageCreateWithPNGDataSource, cg, "CGImageCreateWithPNGDataProvider")
	})
	name := append([]byte(path), 0)
	src := cgDataProviderCreateWithName(unsafe.Pointer(&name[0]))
	if src == 0 {
		return nil
	}
	defer CFRelease(src)
	img := cgImageCreateWithPNGDataSource(src, nil, false, 0)
	if img == 0 {
		return nil
	}
	defer CFRelease(img)
	out := image.NewRGBA(image.Rect(0, 0, int(cgImageGetWidth(img)), int(cgImageGetHeight(img))))
	if !drawInto(img, out) {
		return nil
	}
	return out
}
