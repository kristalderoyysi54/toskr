package main

import (
	"slices"
	"time"

	"github.com/egoist/mygo"

	"github.com/toskr/native/internal/diag"
	"github.com/toskr/native/internal/macos"
)

// 重启只在本次会话内等待。恢复清单始终只负责还原仍然存在的窗口。
type fuseRejoin struct {
	group            string
	bundle           string
	pid              int32
	index            int
	frame            mygo.Rectangle
	origin           macos.Rect
	since, next      time.Time
	checking, manual bool
	candidate        uint32
}

const fuseRestartWait = 5 * time.Minute

func (a *app) fuseRemember(s *fuseSlot) {
	f := a.fuse
	if s.Bundle == "" {
		return
	}
	for _, p := range a.fusePending {
		if p.bundle == s.Bundle {
			// 同一应用有多个旧窗口，不能仅凭包标识认出哪个是原窗口。
			p.manual = true
			return
		}
	}
	a.fusePending = append(a.fusePending, &fuseRejoin{
		bundle: s.Bundle, group: s.group, pid: s.PID, index: slices.Index(f.slots, s), frame: f.frame, origin: s.Origin, since: fuseNow(),
	})
}

func (a *app) fuseCanRejoin() bool {
	f := a.fuse
	return !a.fuseGiving && !fuseMouseDown() &&
		(f == nil || (!f.shot && !f.moving() && f.park&fuseParkSpace == 0 && len(f.slots) < fuseMaxSlots))
}

// 即使最后一个窗口退出，监督循环也会继续检查。旧进程若一直在，视为普通关窗。
// 先看进程，只有新进程出现后才在后台枚举它的标准窗口；连续两次唯一才接回，避开启动画面。
func (a *app) fuseCheckRestart() {
	now := fuseNow()
	a.fusePending = slices.DeleteFunc(a.fusePending, func(p *fuseRejoin) bool {
		return now.Sub(p.since) >= fuseRestartWait
	})
	if !a.fuseCanRejoin() {
		return
	}
	for i, p := range a.fusePending {
		if p.checking || p.manual || now.Before(p.next) {
			continue
		}
		p.next = now.Add(time.Second)
		h := a.fuseDragHost()
		pids := h.Running(p.bundle)
		if slices.Contains(pids, p.pid) {
			if now.Sub(p.since) >= 3*time.Second {
				a.fusePending = slices.Delete(a.fusePending, i, i+1)
				return
			}
			continue
		}
		if len(pids) == 0 || !h.Trusted() {
			continue
		}
		if len(pids) > 1 {
			a.fuseChooseRestart(p)
			return
		}
		p.checking = true
		f := a.fuse
		fuseAsync(func() {
			ws := h.RestartWindows(pids[0], p.since)
			a.onMain(func() {
				p.checking = false
				if a.fuse != f || !slices.Contains(a.fusePending, p) || p.manual || fuseNow().Sub(p.since) >= fuseRestartWait {
					return
				}
				if len(ws) > 1 {
					a.fuseChooseRestart(p)
					return
				}
				if len(ws) == 0 || ws[0].Bundle != p.bundle {
					p.candidate = 0
					return
				}
				w := ws[0]
				if w.ID != p.candidate {
					p.candidate = w.ID
					return
				}
				if !a.fuseCanRejoin() || (f != nil && f.has(w.ID)) || fuseFullDisplay(w.Frame) {
					return
				}
				if pid, ok := h.Owner(w.ID); !ok || pid != w.PID || !h.OnScreen(w.ID) {
					return
				}
				where := mygo.Point{X: int(w.Frame.X + w.Frame.W/2), Y: int(w.Frame.Y + w.Frame.H/2)}
				diag.Push("融合: %s 重启，接回窗口 %d", p.bundle, w.ID)
				// 只在摆好后按正常流程取色，等待期间不截图。
				a.fuseAdmit(h, w, p.origin, where, nil, fuseTints{}, false)
			})
		})
		return
	}
}

func (a *app) fuseChooseRestart(p *fuseRejoin) {
	p.manual = true
	a.showHUD("info", tr("有多个匹配窗口，请从「融合」菜单选择"))
}

// 全屏占用整块屏幕。普通最大化只占可用区域，仍按用户调整大小处理。
func fuseFullDisplay(r macos.Rect) bool {
	for _, d := range fuseDisplays() {
		if fuseNear(r, fuseRectOf(d)) {
			return true
		}
	}
	return false
}

// 窗口还在但当前桌面看不到它：核实原因记在槽位上，窗口留在融合里（隐藏 / 最小化、其他桌面、全屏都一样），回来就照常显示。
// 原来隐藏 / 最小化会直接移出并放回原位：用快捷键切换显示的应用（Alma）一按就脱离融合（用户 2026-12-15）。
// AX 查询可能阻塞，返回时必须复核原槽位、进程和可见性。
func (a *app) fuseMissing(s *fuseSlot) {
	f := a.fuse
	if pid, ok := f.host.Owner(s.ID); !ok || pid != s.PID {
		a.fuseRemember(s)
		f.agents.release(s.ID)
		a.fuseDetach(s, "窗口已关闭", false)
		return
	}
	if s.checking || (s.lost-fuseLostTicks)%20 != 0 {
		return
	}
	s.checking = true
	fuseAsync(func() {
		reason := f.host.Absence(s.ID)
		a.onMain(func() {
			s.checking = false
			if a.fuse != f || !slices.Contains(f.slots, s) || s.lost < fuseLostTicks || f.host.OnScreen(s.ID) {
				return
			}
			if pid, ok := f.host.Owner(s.ID); ok && pid == s.PID {
				a.fuseAbsence(s, reason)
			}
		})
	})
}

func (a *app) fuseAbsence(s *fuseSlot, reason macos.Absence) {
	if s.absence != reason {
		s.absence = reason
		a.fuseRepaint()
	}
}
