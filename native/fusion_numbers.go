package main

import (
	"slices"
	"time"

	"github.com/egoist/mygo/ui"

	"github.com/toskr/native/internal/diag"
	"github.com/toskr/native/internal/macos"
)

// fuseHasNumber：左栏第 index 项有没有 ⌘ 数字键。只有前 9 项（⌘1–9）；⌘0 是总览，第 10 项起靠点击或总览切换。
func fuseHasNumber(index int) bool { return index < len(digitKeys) }

func (f *fusion) bindNumbers(pids []int32) {
	for _, pid := range macos.SetNumberKeys(pids, f.numberKey) {
		diag.Push("融合: 不能为进程 %d 启用 ⌘0–9", pid)
	}
}

// 按键和点击使用同一组打开条件。已有总览时仍允许关闭。
func (a *app) fuseOverviewBlocked(f *fusion) bool {
	return f.overview == nil && (f.shot || f.moving() || f.resize != nil || f.park&fuseParkSpace != 0 || f.railSort.active != "" ||
		a.fdrag.id != 0 || a.fuseDropBusy() || f.busy() && (f.editing || a.menuOpen))
}

// 进程可能还有未加入融合的窗口。只在命中数字组合时查一次窗口顺序，不在按键回调里等待应用答复。
func (a *app) fuseMemberNumber(pid int32, idx int, repeat bool) bool {
	f := a.fuse
	if f == nil {
		return false
	}
	if idx == macos.NumberZero {
		if a.fuseOverviewBlocked(f) {
			return false
		}
	} else if f.shot || f.moving() || f.park&fuseParkSpace != 0 || idx < 0 || idx >= len(f.railItems()) {
		return false
	}
	if !f.numberTarget(pid, f.host.Stack()) {
		return false
	}
	if repeat {
		return true
	}
	if idx == macos.NumberZero {
		a.fuseOverviewKey()
	} else {
		a.fuseNumber(idx)
	}
	return true
}

func (f *fusion) numberTarget(pid int32, stack []macos.StackWin) bool {
	for _, w := range stack {
		if w.PID == pid && w.Layer == 0 && !w.Tiny() {
			return f.has(w.ID)
		}
	}
	return false
}

// 前台通常是融合里的其他进程。复用监督循环的窗口列表和修饰键状态，只在显隐变化时重绘。
func (f *fusion) numberHints(active bool) {
	show := false
	if active && heldMods != nil && macos.NumberModifiers(heldMods()) {
		now := fuseNow()
		if f.cmdSince.IsZero() {
			f.cmdSince = now
		}
		show = now.Sub(f.cmdSince) >= 250*time.Millisecond
	} else {
		f.cmdSince = time.Time{}
	}
	if show != f.showNumbers {
		f.showNumbers = show
		if f.win != nil {
			f.win.Invalidate()
		}
	}
}

// fuseNumber：⌘N 按左栏第 N 格（一页并排、同一应用的几扇都算一格，fusion_page.go）：收起的页恢复整页，
// 当前并排、同一应用的几扇在用时再按一次换到下一扇。
func (a *app) fuseNumber(idx int) {
	f := a.fuse
	if f == nil {
		return
	}
	items := f.railItems()
	if idx < 0 || idx >= len(items) {
		return
	}
	it := items[idx]
	next := f.railPick(it)
	if p := it.page; p != nil && p == f.split && p.has(f.cur) { // 当前并排那一格：再按一次换到右边那扇（到头回到最左），原来 ⌘1 / ⌘2 分别切左右扇
		for k := 1; k < len(p.slots); k++ {
			if s := p.slots[(p.index(f.cur)+k)%len(p.slots)]; !s.away && slices.Contains(f.slots, s) {
				next = s
				break
			}
		}
	}
	if i := slices.Index(it.slots, f.cur); it.stacked() && i >= 0 {
		next = it.slots[(i+1)%len(it.slots)] // 其余几扇都不在屏上时，照样换得过去
		for k := 1; k < len(it.slots); k++ {
			if s := it.slots[(i+k)%len(it.slots)]; !s.away {
				next = s
				break
			}
		}
	}
	a.fuseChooseSlot(slices.Index(f.slots, next), true)
}

func (a *app) fuseChooseSlot(idx int, keyboard bool) {
	f := a.fuse
	if f == nil || idx < 0 || idx >= len(f.slots) || f.shot || f.resize != nil || f.railSort.active != "" || a.fuseDropBusy() {
		return
	}
	if f.open {
		a.fuseSetOpen(false)
	} else {
		a.fuseYieldKey()
	}
	f.railKey = keyboard
	a.fusePick(f.slots[idx])
}

// 事件回调里不直接切键盘焦点。若总览在调度期间已变化，不再反向切换。
func (a *app) fuseOverviewKey() {
	f := a.fuse
	v := f.overview
	fuseAsync(func() {
		a.onMain(func() {
			if a.fuse == f && f.overview == v {
				a.fuseToggleOverview(f)
				if f.overview != nil {
					f.overview.enter.keyboard = true
				}
			}
		})
	})
}

// 面板和外框只在自己的窗口处理，空位也保留给融合，避免回落到卡片快发。
func (a *app) fusePanelNumbers(c *ui.Context) {
	// 先于面板缩放取得 ⌘0，文本输入不触发总览。
	if !c.FocusTakesText() && c.Shortcut(ui.Cmd, ui.Key0) && !c.ShortcutRepeated() {
		a.fuseOverviewKey()
	}
	for i, key := range digitKeys {
		if c.Shortcut(ui.Cmd, key) && !c.ShortcutRepeated() {
			f := a.fuse
			fuseAsync(func() {
				a.onMain(func() {
					if a.fuse == f {
						a.fuseNumber(i)
					}
				})
			})
		}
	}
}
