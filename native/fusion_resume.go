package main

import (
	"fmt"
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
	app, title       string // 应用名和原窗口标题：重启后开了好几扇时按标题认（只在内存里）
	pid              int32
	index            int
	frame            mygo.Rectangle
	origin           macos.Rect
	since, next      time.Time
	seen             time.Time // 最后一次看到旧窗口：比它晚启动的进程才算重启
	checking, manual bool
	sat              bool // 窗口已经摆在舞台上了（从小窗回来）：不再从原位飞一块色块过来
	candidate        uint32
	why              string // 上次写进诊断日志的没接回原因，变了才再写
}

// note：没接回的原因变了才写一行日志，监督循环每秒查一次不刷屏。
func (p *fuseRejoin) note(why string) {
	if why != p.why {
		p.why = why
		diag.Push("融合: 等 %s 重启接回：%s", p.bundle, why)
	}
}

const fuseRestartWait = 5 * time.Minute

// fuseAwaits：还等不等 p。融合开着、它还记在「暂时不在」里就一直等（隔夜重新打开也接回，用户 2026-12-19），
// 从组合移出、退出融合时停；融合已经随最后一个窗口关掉的只等 5 分钟。
func (a *app) fuseAwaits(p *fuseRejoin) bool {
	if fuseNow().Sub(p.since) < fuseRestartWait {
		return true
	}
	return a.fuse != nil && slices.ContainsFunc(a.fuse.missing, func(m fuseMissingMember) bool { return m.member.Bundle == p.bundle })
}

// 旧进程关完窗口后最多等它退出这么久；一直不退出（应用常驻）才算普通关窗。
const fuseQuitWait = 30 * time.Second

func fuseHasWindow(stack []macos.StackWin, pid int32) bool {
	return slices.ContainsFunc(stack, func(w macos.StackWin) bool { return w.PID == pid && w.Layer == 0 && !w.Shelved })
}

func (a *app) fuseRemember(s *fuseSlot) {
	f := a.fuse
	if s.Bundle == "" {
		return
	}
	for _, p := range a.fusePending {
		if p.bundle == s.Bundle {
			// 同一应用有多个旧窗口，不能仅凭包标识认出哪个是原窗口。
			p.manual = true
			p.note("融合里这个应用不止一个窗口关了，认不出哪个是原窗口")
			return
		}
	}
	now, seen := fuseNow(), s.seen
	if seen.IsZero() {
		seen = now
	}
	a.fusePending = append(a.fusePending, &fuseRejoin{
		bundle: s.Bundle, app: s.App, title: s.Title, group: s.group, pid: s.PID, index: slices.Index(f.slots, s), frame: f.frame, origin: s.Origin, since: now, seen: seen,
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
		if a.fuseAwaits(p) {
			return false
		}
		diag.Push("融合: %s 关窗后 5 分钟没接回，不再等（最后原因：%s）", p.bundle, p.why)
		return true
	})
	if !a.fuseCanRejoin() {
		return
	}
	for i, p := range a.fusePending {
		if p.checking || p.manual || now.Before(p.next) {
			continue
		}
		p.next = now.Add(time.Second)
		if now.Sub(p.since) >= fuseRestartWait {
			p.next = now.Add(3 * time.Second) // 可能要等几个小时：查得稀一些
		}
		h := a.fuseDragHost()
		pids := h.Running(p.bundle)
		if slices.Contains(pids, p.pid) {
			// 旧进程还有窗口在屏上 = 只关了一个窗口；没有窗口则可能正在退出（应用更新时先关窗，
			// 等安装程序接手要几秒，实测 Claude 约 3 秒、Antigravity 约 8 秒），多等一会儿再算普通关窗。
			wait, why := 3*time.Second, "旧进程还开着别的窗口"
			if !fuseHasWindow(a.fuseStackNow(h), p.pid) {
				wait, why = fuseQuitWait, "旧进程关窗后一直没退出"
			}
			if now.Sub(p.since) >= wait {
				diag.Push("融合: %s 不再等重启接回：%s，按普通关窗处理", p.bundle, why)
				a.fusePending = slices.Delete(a.fusePending, i, i+1)
				return
			}
			continue
		}
		if len(pids) == 0 || !h.Trusted() {
			continue
		}
		if len(pids) > 1 {
			p.note(fmt.Sprintf("同时有 %d 个进程", len(pids)))
			a.fuseChooseRestart(p)
			return
		}
		p.checking = true
		f := a.fuse
		fuseAsync(func() {
			ws := h.RestartWindows(pids[0], p.seen)
			a.onMain(func() {
				p.checking = false
				if a.fuse != f || !slices.Contains(a.fusePending, p) || p.manual || !a.fuseAwaits(p) {
					return
				}
				if len(ws) > 1 {
					p.note(fmt.Sprintf("新进程有 %d 个窗口，改为手动选", len(ws)))
					a.fuseChooseRestart(p)
					return
				}
				if len(ws) == 0 || ws[0].Bundle != p.bundle {
					p.note("新进程还没有可接的窗口（或启动早于关窗）")
					p.candidate = 0
					return
				}
				w := ws[0]
				if w.ID != p.candidate {
					p.candidate = w.ID
					return
				}
				if !a.fuseCanRejoin() || (f != nil && f.has(w.ID)) {
					return
				}
				if fuseFullDisplay(w.Frame) {
					p.note("新窗口占满整块屏幕（全屏）")
					return
				}
				if pid, ok := h.Owner(w.ID); !ok || pid != w.PID || !h.OnScreen(w.ID) {
					p.note("新窗口不在当前桌面")
					return
				}
				where := mygo.Point{X: int(w.Frame.X + w.Frame.W/2), Y: int(w.Frame.Y + w.Frame.H/2)}
				diag.Push("融合: %s 重启，接回窗口 %d", p.bundle, w.ID)
				// 只在摆好后按正常流程取色，等待期间不截图。
				a.fuseAdmitBack(h, w, p.origin, where)
			})
		})
		return
	}
}

func (a *app) fuseChooseRestart(p *fuseRejoin) {
	p.manual = true
	a.fuseOfferBack(p.bundle, p.app, p.title)
}

// fuseOfferBack：应用的窗口又开着了、认不准是哪扇：问要不要放回融合。
func (a *app) fuseOfferBack(bundle, app, title string) {
	diag.Push("融合: %s 重新打开了，提示放回", bundle)
	if a.shadePrivate(bundle) {
		app = shadeTitle()
	}
	a.showHUD("info", fmt.Sprintf(trAs("%s 重新打开了", "%s reopened"), app))
	a.hudOfferAction(trAs("放回融合", "Return to Fusion"), "plus", func() { a.fuseTakeBack(bundle, title) })
}

// fuseTakeBack：把应用现在开着的窗口放回融合：标题最像原来那扇的，都不像就最前面那扇。位置和分组按「暂时不在」的记录（fuseJoin）。
func (a *app) fuseTakeBack(bundle, title string) {
	var in []uint32
	if f := a.fuse; f != nil {
		for _, s := range f.slots {
			in = append(in, s.ID)
		}
	}
	a.fuseFetch(a.fuseDragHost(), func(ws []macos.Win) macos.Win {
		return fuseLikeliest(ws, title, func(w macos.Win) bool { return w.Bundle == bundle && !slices.Contains(in, w.ID) })
	}, nil)
}

// fuseReopened：这个暂时不在的应用现在有没有一扇能放回来的窗口。
func (a *app) fuseReopened(bundle string) bool {
	f := a.fuse
	pids := f.host.Running(bundle)
	return slices.ContainsFunc(f.stack, func(w macos.StackWin) bool {
		return slices.Contains(pids, w.PID) && fuseBigEnough(w) && !f.has(w.ID)
	})
}

// fuseBigEnough：普通层上够大的窗口（菜单、提示条、小面板不算）。
func fuseBigEnough(w macos.StackWin) bool {
	return w.Layer == 0 && !w.Shelved && fuseRoomy(w.Frame)
}

func fuseRoomy(r macos.Rect) bool { return r.W >= 320 && r.H >= 200 }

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
		if s.tabNext != 0 { // 关掉的可能只是一页：先核对露出来的那扇，不是的话下一拍再当窗口已关闭
			if !s.checking {
				a.fuseAskAway(s)
			}
			return
		}
		w := a.fusePrior(f, s)
		if (w.ID == 0 || !f.host.OnScreen(w.ID)) && a.fuseSwapBack(s) { // 收起的那扇没露着，才轮到预览里顶替的那扇
			return
		}
		if w.ID != 0 { // 换出来的那扇关了：退回收起的那扇，正在摆窗口就下一拍再试
			a.fuseSwapTo(s, w)
			return
		}
		a.fuseRemember(s)
		f.agents.release(s.ID)
		a.fuseDetach(s, "窗口已关闭", false)
		return
	}
	s.seen = fuseNow()
	heir := a.fuseHeir(f, s)
	if s.checking || (s.lost-fuseLostTicks)%20 != 0 && (heir == 0 || heir == s.heir) {
		return
	}
	s.heir = heir
	a.fuseAskAway(s)
}

// fuseAskAway：到后台问 s 为什么不在屏上。是一扇窗口里没选中的标签页就改跟露着的那页（fusion_tabs.go），
// 是应用收起了它、换出另一扇（s.heir）就改跟那扇（fusion_heir.go），其余记下原因。
func (a *app) fuseAskAway(s *fuseSlot) {
	f, id, next, heir, pid := a.fuse, s.ID, s.tabNext, s.heir, s.PID
	ask := heir != 0 || s.seat != nil && !s.seat.folded // 有别的窗口来接替，或者要知道横排是不是因为应用收起它才散的
	s.checking = true
	fuseAsync(func() {
		_, alive := f.host.Owner(id)
		tab, isTab := f.host.ShownTab(id)
		if !alive {
			tab, isTab = fuseTabLeft(f.host, next, pid)
		}
		reason := macos.UnknownAbsence
		if !isTab {
			reason = f.host.Absence(id)
		}
		folded := ask && !isTab && alive && f.host.Folded(id)
		var to macos.Win
		if folded && heir != 0 {
			to, _ = fuseTabLeft(f.host, heir, pid)
		}
		a.onMain(func() {
			s.checking = false
			if t := s.seat; t != nil && folded { // 答复到的时候它可能已经又露出来了，照样记
				t.folded = true
			} else if t != nil && !t.folded && (reason == macos.HiddenWindow || reason == macos.FullScreen) {
				s.seat = nil // 用户自己藏起来的：回来不拼
			}
			if a.fuse != f || !slices.Contains(f.slots, s) || s.ID != id || f.host.OnScreen(s.ID) {
				return
			}
			if isTab {
				a.fuseToTab(s, tab)
				return
			}
			if to.ID != 0 {
				if !a.fuseSwapTo(s, to) {
					s.heir = 0 // 正在摆窗口：下一拍再问
				}
				return
			}
			if !alive || reason == macos.HiddenWindow || reason == macos.FullScreen {
				s.tabNext = 0 // 整扇窗口关了，或者只是收起来了：露出来的那扇与它无关
			}
			if s.lost < fuseLostTicks {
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
