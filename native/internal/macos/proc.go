//go:build darwin

package macos

import (
	"sync"
	"unsafe"

	"github.com/ebitengine/purego"
)

var (
	procOnce      sync.Once
	procPidinfo   func(pid int32, flavor int32, arg uint64, buf unsafe.Pointer, size int32) int32
	procPidfdinfo func(pid, fd, flavor int32, buf unsafe.Pointer, size int32) int32
	procRusage    func(pid int32, flavor int32, buf unsafe.Pointer) int32
)

func loadProc() {
	procOnce.Do(func() {
		lib, err := purego.Dlopen("/usr/lib/libproc.dylib", purego.RTLD_NOW)
		if err == nil {
			purego.RegisterLibFunc(&procPidinfo, lib, "proc_pidinfo")
			purego.RegisterLibFunc(&procPidfdinfo, lib, "proc_pidfdinfo")
			purego.RegisterLibFunc(&procRusage, lib, "proc_pid_rusage")
		}
	})
}

// PhysFootprint 是进程的实际内存占用（rusage_info_v0.ri_phys_footprint，偏移 72；活动监视器「内存」列同口径），字节；取不到返回 0。
func PhysFootprint(pid int32) uint64 {
	loadProc()
	if procRusage == nil {
		return 0
	}
	var buf [96]byte // rusage_info_v0
	if procRusage(pid, 0, unsafe.Pointer(&buf[0])) != 0 {
		return 0
	}
	var v uint64
	for i := 7; i >= 0; i-- {
		v = v<<8 | uint64(buf[72+i])
	}
	return v
}

// PeakFootprint 是进程启动以来实际内存占用的最高值（rusage_info_v4.ri_lifetime_max_phys_footprint，偏移 240），字节；取不到返回 0。
func PeakFootprint(pid int32) uint64 {
	loadProc()
	if procRusage == nil {
		return 0
	}
	var buf [296]byte // rusage_info_v4
	if procRusage(pid, 4, unsafe.Pointer(&buf[0])) != 0 {
		return 0
	}
	var v uint64
	for i := 7; i >= 0; i-- {
		v = v<<8 | uint64(buf[240+i])
	}
	return v
}

// ProcessStartMs 是内核记录的进程启动时刻（proc_bsdinfo.pbi_start_tvsec/usec，偏移 120/128）。
// pid 被复用时该值必然不同，用于目标身份锁定。取不到返回 0。
func ProcessStartMs(pid int32) int64 {
	loadProc()
	if procPidinfo == nil {
		return 0
	}
	var buf [136]byte
	if procPidinfo(pid, 3, 0, unsafe.Pointer(&buf[0]), int32(len(buf))) != int32(len(buf)) {
		return 0
	}
	le := func(b []byte) int64 {
		var v int64
		for i := 7; i >= 0; i-- {
			v = v<<8 | int64(b[i])
		}
		return v
	}
	return le(buf[120:128])*1000 + le(buf[128:136])/1000
}

var (
	reliefOnce sync.Once
	relief     func(zone uintptr, goal uintptr) uintptr
)

// ReleaseFreeMemory 让系统 malloc 把已释放但还留着的页还给系统（malloc_zone_pressure_relief，全部 zone）。
// 截图遮罩这类整屏大块用完后调一次（实测关掉三屏遮罩后 MALLOC_LARGE 由 35MB 回到 16KB；返回值统计不全，不作依据）。
func ReleaseFreeMemory() {
	reliefOnce.Do(func() {
		if lib, err := purego.Dlopen("/usr/lib/libSystem.B.dylib", purego.RTLD_NOW); err == nil {
			purego.RegisterLibFunc(&relief, lib, "malloc_zone_pressure_relief")
		}
	})
	if relief != nil {
		relief(0, 0)
	}
}
