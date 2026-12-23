//go:build darwin

package macos

import (
	"strings"
	"sync"

	"github.com/ebitengine/purego"
)

// 时间条（worklog.go）要问系统的两件事：最前面的应用是不是在放视频或通话，它自己声明算哪一类应用。都不要授权，不看画面。

var (
	awakeOnce       sync.Once
	assertionsByPID func(out *uintptr) int32
)

// AwakeFor：pid 有没有因为在放视频、在通话而让屏幕别熄。看的是它向系统登记的「防休眠」（同 pmset -g assertions）。
func AwakeFor(pid int32) (video, call bool) {
	loadScreen()
	awakeOnce.Do(func() {
		if lib, err := purego.Dlopen("/System/Library/Frameworks/IOKit.framework/IOKit", purego.RTLD_NOW|purego.RTLD_GLOBAL); err == nil {
			if p, err := purego.Dlsym(lib, "IOPMCopyAssertionsByProcess"); err == nil {
				purego.RegisterFunc(&assertionsByPID, p)
			}
		}
	})
	var all uintptr
	if assertionsByPID == nil || assertionsByPID(&all) != 0 || all == 0 {
		return false, false
	}
	defer CFRelease(all)
	withPool(func() {
		list := cfDictionaryGetValue(all, uintptr(class("NSNumber").Send(sel("numberWithInt:"), pid)))
		if list == 0 {
			return
		}
		kind, name := uintptr(nsString("AssertType")), uintptr(nsString("AssertName"))
		for i := range cfArrayGetCount(list) {
			d := cfArrayGetValueAtIndex(list, i)
			switch why := goString(cfDictionaryGetValue(d, name)); goString(cfDictionaryGetValue(d, kind)) {
			case "PreventUserIdleDisplaySleep", "NoDisplaySleepAssertion":
				video = video || why != "Capturing" // Chromium 被截图、录制时也登记一条，不是在放视频
			case "PreventUserIdleSystemSleep", "NoIdleSleepAssertion":
				call = call || strings.HasPrefix(why, "WebRTC") // Chromium：WebRTC has active PeerConnections
			}
		}
	})
	return video, call
}

// AppCategory：应用自己声明的类别（public.app-category. 后面那段），没声明或没装时为空。
func AppCategory(bundle string) (out string) {
	load()
	withPool(func() {
		url := class("NSWorkspace").Send(sel("sharedWorkspace")).Send(sel("URLForApplicationWithBundleIdentifier:"), nsString(bundle))
		if url == 0 {
			return
		}
		if b := class("NSBundle").Send(sel("bundleWithURL:"), url); b != 0 {
			out = strings.TrimPrefix(goString(uintptr(b.Send(sel("objectForInfoDictionaryKey:"), nsString("LSApplicationCategoryType")))), "public.app-category.")
		}
	})
	return out
}
