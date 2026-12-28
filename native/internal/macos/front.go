//go:build darwin

package macos

import (
	"context"
	"fmt"
	"os/exec"
	"slices"
	"strings"
	"time"

	"github.com/ebitengine/purego/objc"
)

// FrontApp 是前台应用身份。
type FrontApp struct {
	PID      int32
	BundleID string
	Name     string
}

// Frontmost 返回当前前台应用（NSWorkspace.frontmostApplication）。
func Frontmost() (FrontApp, bool) {
	load()
	var out FrontApp
	ok := false
	withPool(func() {
		app := class("NSWorkspace").Send(sel("sharedWorkspace")).Send(sel("frontmostApplication"))
		if app == 0 {
			return
		}
		out.PID = objc.Send[int32](app, sel("processIdentifier"))
		out.BundleID = goString(uintptr(app.Send(sel("bundleIdentifier"))))
		out.Name = goString(uintptr(app.Send(sel("localizedName"))))
		ok = true
	})
	return out, ok
}

// HasKeyWindow：本应用当前有没有键盘窗口（含不激活应用的面板）；用户点去别的应用后为 false。须在主线程调用。
func HasKeyWindow() bool {
	load()
	ok := false
	withPool(func() {
		ok = class("NSApplication").Send(sel("sharedApplication")).Send(sel("keyWindow")) != 0
	})
	return ok
}

// KeyRepeating：正在处理的按键是不是按住不放时系统连着发的。须在主线程、在处理这次按键时调用。
func KeyRepeating() bool {
	load()
	on := false
	withPool(func() {
		const keyDown = 10
		ev := class("NSApplication").Send(sel("sharedApplication")).Send(sel("currentEvent"))
		on = ev != 0 && objc.Send[int](ev, sel("type")) == keyDown && objc.Send[bool](ev, sel("isARepeat"))
	})
	return on
}

// Deactivate 让本应用交出键盘：不激活应用的面板拿着键盘时，键盘回到前台应用，面板都留在屏上。须在主线程调用。
func Deactivate() {
	load()
	withPool(func() { class("NSApplication").Send(sel("sharedApplication")).Send(sel("deactivate")) })
}

// Activate 把 pid 对应应用切到前台（NSApplicationActivateIgnoringOtherApps 已弃用，
// macOS 14+ 用默认选项即可让出焦点）。
func Activate(pid int32) bool {
	load()
	ok := false
	withPool(func() {
		app := class("NSRunningApplication").Send(sel("runningApplicationWithProcessIdentifier:"), pid)
		if app == 0 {
			return
		}
		const allWindows = 1 << 0
		ok = objc.Send[bool](app, sel("activateWithOptions:"), uint(allWindows|1<<1))
	})
	return ok
}

// ReopenApp 像点程序坞图标一样请 pid 的应用重新打开：切到前台，窗口都收着的应用（微信）自己拿出一扇来。
// 按路径打开：电脑上有两份同标识的应用时，按标识可能另开一份。同一应用开着几份时系统只叫得到先开的那份，报错。
// 最多等 5 秒，不在界面线程调。
func ReopenApp(pid int32) error {
	load()
	var bundle, path string
	withPool(func() {
		if app := class("NSRunningApplication").Send(sel("runningApplicationWithProcessIdentifier:"), pid); app != 0 {
			bundle = goString(uintptr(app.Send(sel("bundleIdentifier"))))
			if u := app.Send(sel("bundleURL")); u != 0 {
				path = goString(uintptr(u.Send(sel("path"))))
			}
		}
	})
	if !strings.HasSuffix(path, ".app") {
		return fmt.Errorf("进程 %d 不是应用包", pid)
	}
	if n := len(RunningPIDs(bundle)); n != 1 {
		return fmt.Errorf("%s 开着 %d 份", bundle, n)
	}
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	return exec.CommandContext(ctx, "/usr/bin/open", path).Run()
}

// AppInfo 是运行中应用的身份：pid + bundle + 主可执行路径 + 进程启动时刻（内核记录）。
type AppInfo struct {
	PID       int32
	BundleID  string
	Name      string
	BinPath   string
	StartedMs int64
}

// RunningPIDs 返回 bundle id 对应的运行中进程。
func RunningPIDs(bundle string) []int32 {
	load()
	var out []int32
	withPool(func() {
		arr := class("NSRunningApplication").Send(sel("runningApplicationsWithBundleIdentifier:"), nsString(bundle))
		n := objc.Send[uint](arr, sel("count"))
		for i := range n {
			out = append(out, objc.Send[int32](arr.Send(sel("objectAtIndex:"), i), sel("processIdentifier")))
		}
	})
	return out
}

// Terminate 请求应用优雅退出（等同菜单「退出」）。
func Terminate(pid int32) bool {
	load()
	ok := false
	withPool(func() {
		app := class("NSRunningApplication").Send(sel("runningApplicationWithProcessIdentifier:"), pid)
		if app != 0 {
			ok = objc.Send[bool](app, sel("terminate"))
		}
	})
	return ok
}

// RegularApps 列出运行中的常规（有 Dock 图标）应用，按名称排序、同 bundle 去重（同 Tauri running_regular_apps）。
func RegularApps() []AppInfo {
	load()
	var out []AppInfo
	seen := map[string]bool{}
	withPool(func() {
		arr := class("NSWorkspace").Send(sel("sharedWorkspace")).Send(sel("runningApplications"))
		for i := range objc.Send[uint](arr, sel("count")) {
			app := arr.Send(sel("objectAtIndex:"), i)
			if objc.Send[int](app, sel("activationPolicy")) != 0 { // NSApplicationActivationPolicyRegular
				continue
			}
			info := AppInfo{PID: objc.Send[int32](app, sel("processIdentifier")), BundleID: goString(uintptr(app.Send(sel("bundleIdentifier")))),
				Name: goString(uintptr(app.Send(sel("localizedName"))))}
			if u := app.Send(sel("executableURL")); u != 0 {
				info.BinPath = goString(uintptr(u.Send(sel("path"))))
			}
			if info.BundleID == "" || info.BinPath == "" || seen[info.BundleID] || strings.HasPrefix(info.BundleID, "com.toskr.") {
				continue
			}
			seen[info.BundleID] = true
			if info.Name == "" {
				info.Name = info.BundleID
			}
			out = append(out, info)
		}
	})
	slices.SortFunc(out, func(a, b AppInfo) int { return strings.Compare(strings.ToLower(a.Name), strings.ToLower(b.Name)) })
	return out
}
