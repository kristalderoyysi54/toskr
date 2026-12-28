package main

import (
	"fmt"
	"slices"
	"time"

	"github.com/toskr/native/internal/diag"
	"github.com/toskr/native/internal/macos"
)

// 退出和分离都是点了就生效、窗口各回各位。这里给用户自己触发的那几处（左栏按钮、菜单、命令、快捷键）
// 补一个带「撤销」的气泡；窗口自己关了、被隐藏这类不是用户点的，不给。

// fuseExitByUser：用户退出融合。撤销 = 按退出前的样子摆回来（fusion_keep.go）。
func (a *app) fuseExitByUser(why string) {
	if a.fuse == nil {
		return
	}
	k, owed := a.fuseKeepNow(), a.fuseOwedBad()
	a.fuseExit(why)
	if a.fuseStuck(owed) {
		return
	}
	at := fuseNow()
	said := tr("已退出融合")
	if n := k.queued(); n > 0 {
		said += trn(" · %d 条待发没发出", n)
	}
	a.showHUDUndo("info", said, func() {
		if !a.fuseUndoStale(at) && a.fuse == nil && a.batch == nil {
			a.fuseKeepBack(k, a.fuseKeptSay(""))
		}
	})
	a.hudSub, a.exitHUD = a.fuseWaitNote(), a.hudGen
	a.undoExpires(func() bool { return fuseNow().Sub(at) > fuseUndoFor })
}

// fuseDetachByUser：用户把 slots 分出去（笔记窗一次只有一扇）。撤销 = 放回融合里原来的位置；分掉的是最后一个时融合已经关了，恢复整份。
func (a *app) fuseDetachByUser(slots ...*fuseSlot) {
	f := a.fuse
	if f == nil {
		return
	}
	at := map[*fuseSlot]int{}
	for i, s := range f.slots {
		if slices.Contains(slots, s) {
			at[s] = i
		}
	}
	if slots = slices.DeleteFunc(slices.Clone(f.slots), func(s *fuseSlot) bool { _, ok := at[s]; return !ok }); len(slots) == 0 {
		return
	}
	s := slots[0]
	k := a.fuseKeepNow() // 分掉最后一个时保存的那份会被清掉：先留一份
	if s.own != nil {    // 笔记窗：回成独立窗口；撤销 = 重新停进来（不走恢复组合、不对自己的进程发辅助功能请求）
		a.fuseDetach(s, "用户分离", true)
		when, o := fuseNow(), s.own
		a.showHUDUndo("info", fmt.Sprintf(tr("已从融合移除 %s"), s.Title), func() {
			if a.fuseUndoStale(when) || a.fuse != f || !slices.Contains(a.panes, o.pane) { // 窗口已经关了
				return
			}
			if !a.fuseDockOwn(o.win, s.ID, s.Title, o.pane, s.Origin, func(ok bool, why string) {
				if ok {
					o.win.Focus()
				} else {
					a.fuseOwnMiss(why, ownMissFloat())
				}
			}) {
				a.fuseOwnMiss(a.fuseOwnBlock(), ownMissFloat())
			}
		})
		a.undoExpires(func() bool { return fuseNow().Sub(when) > fuseUndoFor })
		return
	}
	owed := a.fuseOwedBad()
	cur, name := f.cur, a.slotName(s)
	if len(slots) > 1 {
		name = fmt.Sprintf(trAs("%s 的 %d 个窗口", "%s (%d windows)"), name, len(slots))
	}
	if slices.Contains(slots, cur) { // 当前窗口最后分：前面几扇走时不来回换前台
		slots = append(slices.DeleteFunc(slices.Clone(slots), func(x *fuseSlot) bool { return x == cur }), cur)
	}
	for _, x := range slots {
		a.fuseDetach(x, "用户分离", true)
	}
	if a.fuseStuck(owed) {
		return
	}
	when := fuseNow()
	a.showHUDUndo("info", fmt.Sprintf(tr("已从融合移除 %s"), name), func() {
		if a.fuseUndoStale(when) {
			return
		}
		if a.fuse == nil {
			a.fuseKeepBack(k, a.fuseKeptSay(""))
			return
		}
		a.fuseAfterGiving(func() {
			if a.fuse != f {
				return
			}
			slices.SortFunc(slots, func(x, y *fuseSlot) int { return at[x] - at[y] }) // 从前往后放回，位置才对得上
			a.fuseUndoWins(slots, func(to map[*fuseSlot]macos.Win) {
				for _, s := range slots {
					if a.fuse != f || f.has(s.ID) {
						continue
					}
					back := &fuseSlot{fuseDock: s.fuseDock, tint: s.tint, edge: s.edge, tinted: s.tinted, group: s.group}
					if w, gone := to[s]; gone {
						r, ok := f.host.Bounds(w.ID)
						if w.ID == 0 || !ok {
							a.fuseRefuse(fuseClosed(), "撤销分离时窗口已经关了")
							continue
						}
						diag.Push("融合: %s 收起了窗口 %d，撤销分离改放 %d", s.Bundle, s.ID, w.ID)
						back = &fuseSlot{fuseDock: fuseDock{ID: w.ID, PID: w.PID, App: s.App, Bundle: s.Bundle, Title: w.Title}, group: s.group}
						a.fuseClaim(f.host, back, r)
					}
					diag.Push("融合: 撤销分离，%s 的窗口 %d 加回第 %d 格", back.Bundle, back.ID, at[s]+1)
					a.fuseJoin(back, &fuseRejoin{index: at[s]})
				}
				if i := slices.IndexFunc(f.slots, func(x *fuseSlot) bool { return x.ID == cur.ID }); len(slots) > 1 && a.fuse == f && i >= 0 {
					a.fuseSwitch(f.slots[i])
				}
			})
		})
	})
	a.undoExpires(func() bool { return fuseNow().Sub(when) > fuseUndoFor })
}

// fuseUndoFor：退出 / 分离之后这么久以内还能撤销。气泡收起后撤销动作还留着（⌘Z 的入口），
// 过了很久再按一下 ⌘Z 就把窗口重新摆回来、把应用重新打开，比不撤销更让人意外。
const fuseUndoFor = 30 * time.Second

func (a *app) fuseUndoStale(at time.Time) bool {
	if fuseNow().Sub(at) <= fuseUndoFor {
		return false
	}
	diag.Push("融合: 撤销已过期，不动窗口")
	a.showHUD("info", tr("已过了可以撤销的时间"))
	return true
}

// fuseStuck：刚才那次放回当场就失败了（已经出了「窗口没能放回原位」）——不拿撤销气泡盖掉它。
// 还在放回途中的不算：之后失败的话那条提示会顶掉这一条。
func (a *app) fuseStuck(owedBefore int) bool {
	return !a.fuseGiving && a.fuseOwedBad() > owedBefore
}

// fuseOwedBad：没放回去、又不是在等屏幕或桌面的有几扇。
func (a *app) fuseOwedBad() (n int) {
	for _, d := range a.fuseOwed {
		if !d.waitDesktop {
			n++
		}
	}
	return n
}

// fuseSetCopy：现在保存着的那份融合的副本（fuseSaveSet 会换掉 / 清掉原件）。
func (a *app) fuseSetCopy() *fuseSet {
	set := *a.fuseLastSet()
	set.Members = slices.Clone(set.Members)
	return &set
}

// fuseAfterGiving：窗口还在放回原位的途中时不接受再摆窗口进来（fuseGiving）——等放完再做 fn，否则撤销会没反应。
// 只留最后一个等着的。
func (a *app) fuseAfterGiving(fn func()) {
	if a.fuseGiving {
		a.fuseGiven = fn
		return
	}
	fn()
}

// fuseGivenDone：一批窗口放完了（fuseGiveBackAsync 回到界面线程时调）。
func (a *app) fuseGivenDone() {
	if fn := a.fuseGiven; fn != nil && !a.fuseGiving {
		a.fuseGiven = nil
		fn()
	}
}
