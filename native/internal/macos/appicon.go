//go:build darwin

package macos

import (
	"unsafe"

	"github.com/ebitengine/purego/objc"
)

// AppIconPx 是 AppIconPNG 取的那张图的边长（像素），调用方再缩到要用的大小。
// 与原先整套 TIFF 里的第一张（最大那张）同尺寸，缩到 80px 后与原先平均差 < 1.5/255，主色差几个色阶以内。
const AppIconPx = 1024

// AppIconPNG 返回 bundle 对应应用的图标 PNG（同 Tauri focus.rs app_icon_png_base64）：
// 优先运行中进程的图标，查不到回退 NSWorkspace 按安装路径取；都没有返回 nil。
// 只取 AppIconPx 那一张编 PNG——原先取整套尺寸的 TIFF 再编，转一个图标进程峰值涨 80–150MB。
func AppIconPNG(bundle string) []byte {
	if bundle == "" {
		return nil
	}
	load()
	var out []byte
	withPool(func() {
		var img objc.ID
		if apps := class("NSRunningApplication").Send(sel("runningApplicationsWithBundleIdentifier:"), nsString(bundle)); objc.Send[uint](apps, sel("count")) > 0 {
			img = apps.Send(sel("firstObject")).Send(sel("icon"))
		}
		if img == 0 {
			ws := class("NSWorkspace").Send(sel("sharedWorkspace"))
			url := ws.Send(sel("URLForApplicationWithBundleIdentifier:"), nsString(bundle))
			if url == 0 {
				return
			}
			img = ws.Send(sel("iconForFile:"), url.Send(sel("path")))
		}
		if img == 0 {
			return
		}
		out = iconPNG(img)
	})
	return out
}

// iconPNG 把 NSImage 里 AppIconPx 那张图编成 PNG（同一张图、同一条编码，缩到 80px 后与原先平均差 < 1.5/255）。
func iconPNG(img objc.ID) []byte {
	rect := [4]float64{0, 0, AppIconPx, AppIconPx} // NSRect
	cg := img.Send(sel("CGImageForProposedRect:context:hints:"), unsafe.Pointer(&rect), 0, 0)
	if cg == 0 {
		return nil
	}
	rep := class("NSBitmapImageRep").Send(sel("alloc")).Send(sel("initWithCGImage:"), cg).Send(sel("autorelease"))
	if rep == 0 {
		return nil
	}
	const pngFileType = 4 // NSBitmapImageFileTypePNG
	if png := rep.Send(sel("representationUsingType:properties:"), uint(pngFileType), class("NSDictionary").Send(sel("dictionary"))); png != 0 {
		return nsDataBytes(png)
	}
	return nil
}
