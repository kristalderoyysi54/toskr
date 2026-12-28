package main

import (
	"cmp"
	"math"
	"slices"

	"github.com/toskr/native/internal/diag"
	"github.com/toskr/native/internal/macos"
)

// 系统标签页（访达、终端、文本编辑这类）：每一页各是一扇窗口，只有选中的那页在屏上，切一下窗口号就换了。
// 一扇窗口在融合里只占一格（用户 2026-12-23）：切了标签页、关掉当前这页，这一格都改跟露着的那页；露着的那页已经另占一格，两格并成一格。
// 同一应用的几扇独立窗口在左栏也合成一格，但各是各的窗口，在那边合（fusion_page.go 的 railItems）。

// fuseTabHold：s 刚从屏上消失、原处露着同一进程的另一扇窗口，多半是切了标签页，或者 ⌘W 关掉了当前这页（was 是上一拍的窗口列表：
// 露出来的那页上一拍还不在屏上，原来就叠在那里的独立窗口在）。先到后台问清楚，这几拍（最多 fuseLostTicks）不当它离开，
// 返回 true：不然当前窗口会跳到下面那个应用、并排会散。
func (a *app) fuseTabHold(f *fusion, s *fuseSlot, was, stack []macos.StackWin) bool {
	if s.own != nil || s.checking && s.tabWait == 0 || s.lost >= fuseLostTicks || s.tabWait >= fuseLostTicks {
		return false
	}
	near := false
	for _, w := range stack {
		if w.ID == s.ID || w.PID != s.PID || w.Layer != 0 || w.Shelved || !fuseTabSpot(w.Frame, f.spotOf(s)) {
			continue
		}
		near = true
		if s.tabNext == 0 && len(was) > 0 && !f.has(w.ID) && !slices.ContainsFunc(was, func(o macos.StackWin) bool { return o.ID == w.ID }) {
			s.tabNext = w.ID
		}
	}
	_, alive := f.host.Owner(s.ID)
	first := s.tabWait == 0 && !s.away
	switch {
	case s.checking: // 还没答复
	case s.tabNext != 0 && (s.tabWait == 0 || !alive), first && near:
		a.fuseAskAway(s)
	case s.tabNext != 0: // 那一页还没销毁，认不准：等它销毁
	case first && !alive: // 列表可能恰好取在旧页已没、新页未出的那一刻：这一拍先不当它离开
		s.lost++
	default:
		return false
	}
	s.tabWait++
	return true
}

// fuseTabSpot：r 还在原处。标签栏随页数出现、消失时，终端会保持行数、让窗口高矮变一截。
func fuseTabSpot(r, spot macos.Rect) bool {
	if math.Abs(r.H-spot.H) <= fuseTabBarH {
		r.H = spot.H
	}
	return fuseNear(r, spot)
}

const fuseTabBarH = 40

// fuseTabLeft：一扇窗口没了，同一拍在原处露出来的 next 是同一应用的标准窗口，就是关掉标签页以后剩下的那页。会问应用，不在界面线程调。
// 只剩一页时标签栏也没了，不能像 ShownTab 那样核对。
func fuseTabLeft(h fuseHost, next uint32, pid int32) (macos.Win, bool) {
	if next == 0 {
		return macos.Win{}, false
	}
	wins := h.PreviewWindows(pid)
	i := slices.IndexFunc(wins, func(w macos.Win) bool { return w.ID == next })
	if i < 0 {
		return macos.Win{}, false
	}
	return wins[i], true
}

// fuseToTab：s 那扇窗口现在露着的是 tab 这一页，改跟它。界面线程。
func (a *app) fuseToTab(s *fuseSlot, tab macos.Win) {
	f, old := a.fuse, s.ID
	if on := f.host.OnScreen(tab.ID); f.placing || f.resize != nil || f.tow.on || tab.PID != s.PID || !on {
		s.tabWait = 0 // 后台正按窗口号摆位置，或者又切走了：下一拍重新问
		if !on {
			s.tabNext = 0
		}
		return
	}
	if tab.ID == s.prior.ID { // 不是标签页：换出来的那扇关了，收起的那扇在原处露了出来
		a.fuseSwapTo(s, tab)
		return
	}
	if a.fuseMerge(s, tab.ID, "切到了它的另一个标签页", "和窗口 "+itoa(int(tab.ID))+" 是同一扇窗口的标签页") {
		return
	}
	for _, x := range f.agents.sess { // 这一格的任务状态跟着走
		if x.bound && x.window == old {
			x.window = tab.ID
		}
	}
	if w := a.shade.wins[old]; w != nil && !w.on && a.shade.wins[tab.ID] == nil { // 私密应用揭开着：换一页不重新蒙上
		a.shade.wins[tab.ID] = &shadeWin{id: tab.ID, pid: s.PID, bundle: s.Bundle, rect: f.spotOf(s)}
	}
	a.fuseOwed = slices.DeleteFunc(a.fuseOwed, func(d fuseDock) bool { return d.ID == tab.ID && d.PID == tab.PID }) // 上次没放回原位的那页：归这一格管了
	a.fuseRenumber(s, tab)
	f.host.Forget(old)
	diag.Push("融合: %s 换了标签页，窗口 %d → %d", s.Bundle, old, tab.ID)
}

// fuseMerge：s 要改跟的窗口 id 已经另占一格：两格并成一格，留那一格。没占着是 false。
func (a *app) fuseMerge(s *fuseSlot, id uint32, cur, why string) bool {
	f := a.fuse
	i := slices.IndexFunc(f.slots, func(o *fuseSlot) bool { return o.ID == id })
	if i < 0 {
		return false
	}
	if f.cur == s {
		a.fuseSetCur(f.slots[i], cur)
	}
	a.fuseDetach(s, why, false)
	return true
}

// fuseRenumber：s 这一格改跟窗口 w，图标不重新进场，颜色按新窗口重取。
func (a *app) fuseRenumber(s *fuseSlot, w macos.Win) {
	f, old := a.fuse, s.ID
	s.face = cmp.Or(s.face, old)
	s.ID, s.Title, s.stale, s.tabNext = w.ID, w.Title, true, 0
	f.pickID.CompareAndSwap(old, 0)
	f.sync()
	if err := a.fuseSaveRestore(); err != nil {
		diag.Push("融合: 恢复清单没写成: %v", err)
	}
	if f.cur == s {
		f.tintWait = fuseSwitchTicks
	}
	a.shadeStage()
	a.fuseRepaint()
}

// railID：左栏这一格的标识。切标签页换了窗口号仍用原来的，图标不重新进场。
func (s *fuseSlot) railID() uint32 { return cmp.Or(s.face, s.ID) }
