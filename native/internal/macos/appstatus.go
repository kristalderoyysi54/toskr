//go:build darwin

package macos

import (
	"hash/fnv"
	"net/url"
	"strings"
	"sync"
	"unsafe"

	"github.com/ebitengine/purego"
	"github.com/ebitengine/purego/objc"
)

// 融合左栏用进程树定位任务、用 Dock 角标显示新提醒。CPU 时间、标题和界面树只供开发诊断。
// 标题的文字不出这个包，只给一个摘要值用来比较变没变；左栏用的角标也一样。只有 DockBadgeTexts 返回角标文字（专注结束时数漏了
// 几条消息），调用方不记日志、不落盘。

var (
	procTreeOnce     sync.Once
	procListChild    func(ppid int32, buf unsafe.Pointer, size int32) int32
	machTimebaseInfo func(info *[2]uint32) int32
	tbNumer, tbDenom uint64
)

func loadProcTree() {
	loadProc()
	procTreeOnce.Do(func() {
		if lib, err := purego.Dlopen("/usr/lib/libproc.dylib", purego.RTLD_NOW); err == nil {
			purego.RegisterLibFunc(&procListChild, lib, "proc_listchildpids")
		}
		tbNumer, tbDenom = 1, 1
		if lib, err := purego.Dlopen("/usr/lib/libSystem.B.dylib", purego.RTLD_NOW); err == nil {
			purego.RegisterLibFunc(&machTimebaseInfo, lib, "mach_timebase_info")
			var tb [2]uint32
			if machTimebaseInfo(&tb) == 0 && tb[0] != 0 && tb[1] != 0 {
				tbNumer, tbDenom = uint64(tb[0]), uint64(tb[1])
			}
		}
	})
}

// ProcTree：pid 和它的所有后代进程（应用的辅助进程、终端里正在跑的命令都在里面），最多 limit 个。
func ProcTree(pid int32, limit int) []int32 {
	loadProcTree()
	out := []int32{pid}
	if procListChild == nil {
		return out
	}
	buf := make([]int32, 512)
	for i := 0; i < len(out) && len(out) < limit; i++ {
		clear(buf)
		n := int(procListChild(out[i], unsafe.Pointer(&buf[0]), int32(len(buf)*4)))
		for _, c := range buf[:max(0, min(n, len(buf)))] { // 有的系统版本返回字节数：多出来的是 0，遇到就停
			if c <= 0 || len(out) >= limit {
				break
			}
			out = append(out, c)
		}
	}
	return out
}

// ProcCPUNanos：进程从启动到现在用掉的 CPU 时间（用户态 + 内核态），纳秒。取不到（进程没了、不是本用户的）时 ok=false。
func ProcCPUNanos(pid int32) (ns uint64, ok bool) {
	loadProcTree()
	if procRusage == nil {
		return 0, false
	}
	var buf [96]byte // rusage_info_v0：ri_user_time 偏移 16，ri_system_time 偏移 24，单位是 mach 时间
	if procRusage(pid, 0, unsafe.Pointer(&buf[0])) != 0 {
		return 0, false
	}
	le := func(b []byte) (v uint64) {
		for i := 7; i >= 0; i-- {
			v = v<<8 | uint64(b[i])
		}
		return v
	}
	return (le(buf[16:24]) + le(buf[24:32])) * tbNumer / tbDenom, true
}

// WindowTitleSum：窗口标题的摘要值（标题本身不返回——可能带用户内容）。两次的值不同 = 标题变了。读不到时 ok=false。
// 会等应用答复，不在界面线程调。
func WindowTitleSum(id uint32) (sum uint64, ok bool) {
	el, err := windowElement(id)
	if err != nil {
		return 0, false
	}
	defer CFRelease(el)
	v := copyAttr(el, "AXTitle")
	if v == 0 {
		return 0, false
	}
	defer CFRelease(v)
	if CFGetTypeID(v) != CFStringGetTypeID() {
		return 0, false
	}
	h := fnv.New64a()
	_, _ = h.Write([]byte(goString(v)))
	return h.Sum64(), true
}

// stopWords：按钮名字里带这些词，说明有件事正在进行、可以叫停（对话应用的「停止生成」、浏览器加载中的「停止」）。
var stopWords = []string{"stop", "停止", "中止", "中断", "interrupt", "abort"}

// WindowScan 在窗口的界面树里找「正在进行」的迹象，最多看 maxNodes 个节点：
// stop = 有名字带「停止」的按钮；busy = 有进度指示，或网页区域标着正在加载。nodes 是实际看了几个节点。
// 只读角色和按钮的名字，不读正文。界面树没展开的应用（多数 Electron 应用默认如此）只看得到几个节点，两项都是 false。
// 会等应用答复（每个节点一到三次），不在界面线程调。
func WindowScan(id uint32, maxNodes int) (nodes int, stop, busy bool) {
	loadLocate()
	el, err := windowElement(id)
	if err != nil {
		return 0, false, false
	}
	defer CFRelease(el)
	walk(el, maxNodes, 40, func(e uintptr) bool {
		nodes++
		switch elString(e, "AXRole") {
		case "AXButton":
			name := strings.ToLower(elString(e, "AXTitle") + " " + elString(e, "AXDescription"))
			for _, w := range stopWords {
				if strings.Contains(name, w) {
					stop = true
					break
				}
			}
		case "AXBusyIndicator", "AXProgressIndicator":
			busy = true
		case "AXWebArea":
			busy = busy || elBool(e, "AXElementBusy")
		}
		return stop
	})
	return nodes, stop, busy
}

// DockBadges：Dock 上带角标的应用，应用名 → 角标文字的摘要值（文字本身不返回）。没有角标的应用不在里面。
// 需要辅助功能授权；读不到 Dock 时返回 nil。会等 Dock 答复，不在界面线程调。
func DockBadges() map[string]uint64 {
	out := map[string]uint64{}
	if !dockBadged(func(it uintptr, label string) {
		if name := elString(it, "AXTitle"); name != "" {
			h := fnv.New64a()
			_, _ = h.Write([]byte(label))
			out[name] = h.Sum64()
		}
	}) {
		return nil
	}
	return out
}

// DockBadgeTexts：Dock 上带角标的应用，包标识 → 角标文字（「3」「99+」「•」）。没有角标的应用不在里面。
// 需要辅助功能授权；读不到 Dock 时返回 nil。会等 Dock 答复，不在界面线程调。
func DockBadgeTexts() map[string]string {
	loadFusionWeb()
	out := map[string]string{}
	if !dockBadged(func(it uintptr, label string) {
		u, err := url.Parse(webAddress(it, "AXURL"))
		if err != nil || u.Scheme != "file" {
			return
		}
		if b := BundleIDOfApp(strings.TrimSuffix(u.Path, "/")); b != "" {
			out[b] = label
		}
	}) {
		return nil
	}
	return out
}

// dockBadged：对 Dock 上每个带角标的图标调 each（元素只在回调里有效）；没授权、读不到 Dock 时返回 false。
func dockBadged(each func(it uintptr, label string)) bool {
	loadLocate()
	if !AXIsProcessTrustedWithOptions(0) {
		return false
	}
	var pid int32
	withPool(func() {
		arr := class("NSRunningApplication").Send(sel("runningApplicationsWithBundleIdentifier:"), nsString("com.apple.dock"))
		if arr != 0 && objc.Send[uint](arr, sel("count")) > 0 {
			pid = objc.Send[int32](arr.Send(sel("objectAtIndex:"), 0), sel("processIdentifier"))
		}
	})
	if pid == 0 {
		return false
	}
	dock := axUIElementCreateApplication(pid)
	if dock == 0 {
		return false
	}
	defer CFRelease(dock)
	axUIElementSetMessagingTimeout(dock, axMessagingTimeout)
	lists, kids := children(dock)
	if lists == 0 {
		return false
	}
	defer CFRelease(lists)
	for _, list := range kids {
		arr, items := children(list)
		if arr == 0 {
			continue
		}
		for _, it := range items {
			if label := elString(it, "AXStatusLabel"); label != "" {
				each(it, label)
			}
		}
		CFRelease(arr)
	}
	return true
}
