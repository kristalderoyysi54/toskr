package main

import (
	"encoding/json"
	"errors"
	"fmt"
	"math"
	"os"
	"slices"
	"sync"
	"time"

	"github.com/toskr/native/internal/diag"
	"github.com/toskr/native/internal/macos"
)

// 融合框停靠的是别的应用的真实窗口：进融合时记下它原来的位置，退出时放回去。
// 这里是不碰界面的那部分——窗口调用的接口（测试替换）、放回原位、崩溃后的恢复清单。

// fuseHost 是融合用到的窗口调用。
type fuseHost interface {
	Locked() bool
	HasDisplay(macos.Rect) bool
	Trusted() bool
	Absence(id uint32) macos.Absence
	Folded(id uint32) bool                // 应用自己把窗口收起来了：编号还在，切哪个桌面都等不到它。没选中的标签页也算。要等应用答复，不在界面线程调
	ShownTab(id uint32) (macos.Win, bool) // id 是一扇窗口里没选中的标签页时，正露着的那一页（fusion_tabs.go）
	PreviewWindows(pid int32) []macos.Win
	Running(bundle string) []int32
	HideApp(pid int32) // 隐藏 / 显示整个应用：只发请求，结果问 AppHidden 或看 Stack（fusion_hide_ledger.go）
	UnhideApp(pid int32)
	AppHidden(pid int32) (hidden, ok bool) // ok = 进程还在
	RestartWindows(pid int32, since time.Time) []macos.Win
	Windows() []macos.Win
	Frame(id uint32) (macos.Rect, error)
	SetFrame(id uint32, r macos.Rect) (macos.Rect, error)
	Move(id uint32, x, y float64) // 只挪位置、不读回：其余窗口跟着当前窗口走时用。要等应用答复，不在界面线程调
	Raise(id uint32) error
	Reopen(pid int32) error // 像点程序坞图标一样请应用重新打开：切到前台，窗口都收着的应用自己拿出一扇。会等，不在界面线程调
	ExitFullScreen(id uint32) (bool, error)
	Stack() []macos.StackWin             // 屏上所有窗口自顶向下：只问窗口服务器，可以每拍都调
	Bounds(id uint32) (macos.Rect, bool) // 一个窗口现在在哪：只问窗口服务器，窗口拖动时一帧问一次
	Owner(id uint32) (pid int32, ok bool)
	OnScreen(id uint32) bool
	Forget(id uint32)
	Tint(id uint32, fr macos.Rect) (fuseTints, bool) // 窗口（位置 fr）的边缘色；没有屏幕录制授权或没取到时 false。会等出图，不在界面线程调
}

type sysFuseHost struct{}

// 窗口消失要连续观察几拍才能确认，允许应用在此期间已经重启。排除早就在运行的另一份实例。
func (sysFuseHost) RestartWindows(pid int32, since time.Time) []macos.Win {
	if macos.ProcessStartMs(pid) < since.Add(-2*time.Second).UnixMilli() {
		return nil
	}
	return macos.WindowsForPID(pid)
}

func (sysFuseHost) Absence(id uint32) macos.Absence      { return macos.WindowAbsence(id) }
func (sysFuseHost) Folded(id uint32) bool                { return macos.WindowFolded(id) }
func (sysFuseHost) ShownTab(id uint32) (macos.Win, bool) { return macos.ShownTab(id) }
func (sysFuseHost) PreviewWindows(pid int32) []macos.Win { return macos.PreviewWindows(pid) }
func (sysFuseHost) Running(bundle string) []int32        { return macos.RunningPIDs(bundle) }
func (sysFuseHost) HideApp(pid int32)                    { macos.HideApp(pid) }
func (sysFuseHost) UnhideApp(pid int32)                  { macos.UnhideApp(pid) }
func (sysFuseHost) AppHidden(pid int32) (bool, bool)     { return macos.AppHidden(pid) }
func (sysFuseHost) Stack() []macos.StackWin              { return macos.WindowStack() }
func (sysFuseHost) Bounds(id uint32) (macos.Rect, bool)  { return macos.WindowBounds(id) }
func (sysFuseHost) HasDisplay(r macos.Rect) bool         { return macos.HasDisplay(r) }
func (sysFuseHost) Locked() bool {
	if macos.ScreenLocked() {
		return true
	}
	front, ok := macos.Frontmost()
	return ok && front.BundleID == "com.apple.loginwindow"
}

func (sysFuseHost) Trusted() bool                       { return macos.AXTrusted(false) }
func (sysFuseHost) Windows() []macos.Win                { return macos.Windows() }
func (sysFuseHost) Frame(id uint32) (macos.Rect, error) { return macos.WindowFrame(id) }
func (sysFuseHost) SetFrame(id uint32, r macos.Rect) (macos.Rect, error) {
	return macos.SetWindowFrame(id, r)
}
func (sysFuseHost) ExitFullScreen(id uint32) (bool, error) {
	return macos.ExitWindowFullScreen(id)
}
func (sysFuseHost) Move(id uint32, x, y float64)  { macos.MoveWindow(id, x, y) }
func (sysFuseHost) Raise(id uint32) error         { return macos.RaiseWindow(id) }
func (sysFuseHost) Reopen(pid int32) error        { return macos.ReopenApp(pid) }
func (sysFuseHost) Owner(id uint32) (int32, bool) { return macos.WindowOwner(id) }
func (sysFuseHost) OnScreen(id uint32) bool       { return macos.WindowOnScreen(id) }
func (sysFuseHost) Forget(id uint32)              { macos.ForgetWindow(id) }
func (sysFuseHost) Tint(id uint32, fr macos.Rect) (fuseTints, bool) {
	return fuseSampleTint(id, fr)
}

// fuseDock 是停靠在融合框里的一个窗口。
type fuseDock struct {
	waitDesktop bool       // 仅本次运行，重启时按当前屏幕重新判断
	folded      bool       // 没放回是因为应用把它收起来了，不是在别的桌面
	late        bool       // 等到屏幕、桌面回来才放的：放回后说一声
	seen        macos.Rect // 等到之后头一眼看到的位置：切桌面的动画途中位置一路在变，停稳了才算数
	ID          uint32     `json:"id"`
	PID         int32      `json:"pid"`
	App         string     `json:"app"`
	Bundle      string     `json:"bundle"`
	Title       string     `json:"-"` // 窗口标题可能带用户内容：只留在内存里，不进恢复清单和日志
	Origin      macos.Rect `json:"origin"`
	Left        macos.Rect `json:"left,omitzero"` // 没放回时停在哪；之后不在那里 = 用户重新摆过（fusion_keep.go）
}

const (
	fuseGiveBackTries = 5
	fuseGiveBackWait  = 80 * time.Millisecond
)

var fuseSleep = time.Sleep // 测试改为不等

// fuseNear：两个位置大小各项相差不超过 1pt（应用会把窗口对齐到整像素）。
func fuseNear(a, b macos.Rect) bool { return fuseNearBy(a, b, 1) }

func fuseNearBy(a, b macos.Rect, d float64) bool {
	return math.Abs(a.X-b.X) <= d && math.Abs(a.Y-b.Y) <= d && math.Abs(a.W-b.W) <= d && math.Abs(a.H-b.H) <= d
}

// 退出登录界面、换桌面时 AX 可能暂时找不到仍在的窗口，归位状态以窗口服务器为准。
func fuseAtOriginOrGone(h fuseHost, d fuseDock) bool {
	if pid, ok := h.Owner(d.ID); !ok || pid != d.PID {
		return true
	}
	bounds, ok := h.Bounds(d.ID)
	return ok && fuseNear(bounds, d.Origin)
}

var (
	errFuseWaitDesktop = errors.New("等待原屏幕和窗口可见")
	errFuseFolded      = fmt.Errorf("应用把窗口收起来了，%w", errFuseWaitDesktop)
)

// fuseOrigin：窗口 id 进融合前的位置，窗口服务器看到它在 r。台前调度收在左侧的窗口 r 是缩略图，
// 记它的话退出时会把窗口压成应用允许的最小尺寸、拉到屏幕左缘（用户 2026-12-15）——改问辅助功能（应用自己的窗口大小）；
// 也只问到缩略图时不记原位，放回时不挪它。
func fuseOrigin(h fuseHost, id uint32, r macos.Rect) macos.Rect {
	if !slices.ContainsFunc(h.Stack(), func(w macos.StackWin) bool { return w.ID == id && w.Shelved }) {
		return r
	}
	real, err := h.Frame(id)
	if err == nil && fuseHasOrigin(real) {
		diag.Push("融合: 窗口 %d 收在台前调度左侧（%.0f×%.0f），原位取应用报的 %.0f,%.0f %.0f×%.0f", id, r.W, r.H, real.X, real.Y, real.W, real.H)
		return real
	}
	diag.Push("融合: 窗口 %d 收在台前调度左侧（%.0f×%.0f），问不到真实大小（%.0f×%.0f %v），不记原位", id, r.W, r.H, real.W, real.H, err)
	return macos.Rect{}
}

// fuseHasOrigin：o 能当原位。两边都比台前调度缩略图小的不算——1.1.0 及之前的迭代版把左侧缩略图当原位记进了恢复清单，
// 照着放回只会把窗口压成最小尺寸，而且每次启动都再压一次。
func fuseHasOrigin(o macos.Rect) bool { return o.W >= macos.ShelfMax || o.H >= macos.ShelfMax }

// fuseGiveBack 把窗口放回进融合前的位置，最多试 tries 次：应用暂时没答复、或第一次没放准时重试。
// 窗口已经关掉算放回成功（没有东西可放）。返回 nil 表示窗口已在原位或已不存在。
// 应用退出时只试一次（tries=1）：目标应用卡住时不能把退出拖住，没放回的留在恢复清单里下次启动再放。
func fuseGiveBack(h fuseHost, d fuseDock, tries int) error {
	if !fuseHasOrigin(d.Origin) {
		h.Forget(d.ID)
		return nil
	}
	var err error
	for i := range tries {
		if i > 0 {
			fuseSleep(fuseGiveBackWait)
		}
		// 重试时窗口号可能已经被复用。先查窗口服务器，已到位无需等待应用。
		if h.Locked() {
			return errFuseWaitDesktop
		}
		if fuseAtOriginOrGone(h, d) {
			h.Forget(d.ID)
			return nil
		}
		// 已确认隐藏的窗口仍能归位；其他桌面上的窗口等切回后再操作。
		if !h.HasDisplay(d.Origin) || !h.OnScreen(d.ID) && h.Absence(d.ID) != macos.HiddenWindow {
			if h.Folded(d.ID) {
				return errFuseFolded
			}
			return errFuseWaitDesktop
		}
		var got macos.Rect
		got, err = h.SetFrame(d.ID, d.Origin)
		switch {
		case err == nil && fuseNear(got, d.Origin):
			h.Forget(d.ID)
			return nil
		case errors.Is(err, macos.ErrNoWindow) || errors.Is(err, macos.ErrWindowBusy):
			if !h.Locked() && fuseAtOriginOrGone(h, d) {
				h.Forget(d.ID)
				return nil
			}
			err = macos.ErrWindowBusy
		case errors.Is(err, macos.ErrNotTrusted):
			return err
		case err == nil:
			err = fmt.Errorf("停在 %.0f,%.0f %.0f×%.0f，原位是 %.0f,%.0f %.0f×%.0f", got.X, got.Y, got.W, got.H, d.Origin.X, d.Origin.Y, d.Origin.W, d.Origin.H)
		}
	}
	return err
}

// fuseGiveBackAll：退出应用时把 docks 放回原位，每个只试一次，逐个给出结果。不同应用同时放，一个卡住不耽误别的；
// 同一应用的几扇挨个来——同时改只会在它那里排队，排在后面的等过时限，就被当成没答复。
// 界面线程停在这里等，docks 里不能有自己的窗口（它们要回界面线程才能摆）。
func fuseGiveBackAll(h fuseHost, docks []fuseDock) []error {
	errs := make([]error, len(docks))
	byApp := map[int32][]int{}
	for i, d := range docks {
		byApp[d.PID] = append(byApp[d.PID], i)
	}
	var wg sync.WaitGroup
	for _, idx := range byApp {
		wg.Add(1)
		fuseAsync(func() {
			defer wg.Done()
			for _, i := range idx {
				errs[i] = fuseGiveBack(h, docks[i], 1)
			}
		})
	}
	wg.Wait()
	return errs
}

// 恢复清单：进融合时写、正常退出时删。应用崩溃或被强杀后它还在，下次启动按它把窗口放回原位。

func saveFuseRestore(path string, docks []fuseDock) error {
	if len(docks) == 0 {
		err := os.Remove(path)
		if errors.Is(err, os.ErrNotExist) {
			return nil
		}
		return err
	}
	raw, err := json.Marshal(docks)
	if err != nil {
		return err
	}
	tmp := path + ".tmp"
	if err := os.WriteFile(tmp, raw, 0o600); err != nil {
		return err
	}
	return os.Rename(tmp, path)
}

func loadFuseRestore(path string) []fuseDock {
	raw, err := os.ReadFile(path)
	if err != nil {
		return nil
	}
	var docks []fuseDock
	if json.Unmarshal(raw, &docks) != nil {
		return nil
	}
	return docks
}

// fuseRecover：上次没来得及放回的窗口，按恢复清单放回原位。放回了的和窗口已不在的从清单里去掉；
// 这次仍没放回的（应用没答复、没有辅助功能授权）留在清单里，下次启动再试。
// 只放回「窗口号还属于清单里那个进程」的窗口：重启电脑后窗口号会重新分配，不能按旧号去挪别人的窗口。
// 返回放回了几个、清单里一共几个。
func fuseRecover(h fuseHost, path string, logf func(string)) (restored, total int) {
	restored, total, _ = fuseRecoverPending(h, path, logf)
	return
}

func fuseRecoverPending(h fuseHost, path string, logf func(string)) (restored, total int, left []fuseDock) {
	docks := loadFuseRestore(path)
	if len(docks) == 0 {
		return 0, 0, nil
	}
	trusted := h.Trusted()
	for i, d := range docks {
		if h.Locked() {
			left = append(left, docks[i:]...)
			break
		}
		pid, ok := h.Owner(d.ID)
		if !ok || pid != d.PID {
			logf(fmt.Sprintf("融合: 上次停靠的 %s 窗口 %d 已不存在，跳过", d.App, d.ID))
			continue
		}
		if !trusted {
			left = append(left, d)
			continue
		}
		if !fuseHasOrigin(d.Origin) {
			h.Forget(d.ID)
			logf(fmt.Sprintf("融合: 上次停靠的 %s 窗口 %d 记的原位是台前调度缩略图（%.0f×%.0f），不挪它", d.App, d.ID, d.Origin.W, d.Origin.H))
			continue
		}
		if h.HasDisplay(d.Origin) && h.OnScreen(d.ID) && d.moved(h) {
			logf(fmt.Sprintf("融合: 上次停靠的 %s 窗口 %d 已经被重新摆过，不动它", d.App, d.ID))
			continue
		}
		if err := fuseGiveBack(h, d, fuseGiveBackTries); err != nil {
			d.waitDesktop, d.folded = errors.Is(err, errFuseWaitDesktop), err == errFuseFolded
			if d.waitDesktop {
				if d.Left.W == 0 {
					d.leftAt(h)
				}
				logf(fmt.Sprintf("融合: %s 窗口 %d 等待原屏幕和窗口可见", d.App, d.ID))
			} else {
				logf(fmt.Sprintf("融合: 放回 %s 窗口 %d 失败，下次启动再试: %v", d.App, d.ID, err))
			}
			left = append(left, d)
			continue
		}
		restored++
		logf(fmt.Sprintf("融合: 已把上次停靠的 %s 窗口 %d 放回原位", d.App, d.ID))
	}
	if !trusted && len(left) > 0 {
		logf(fmt.Sprintf("融合: 上次有 %d 个窗口没放回原位，现在没有辅助功能授权，授权后下次启动再放", len(left)))
	}
	if err := saveFuseRestore(path, left); err != nil {
		logf(fmt.Sprintf("融合: 恢复清单没写成: %v", err))
	}
	return restored, len(docks), left
}
