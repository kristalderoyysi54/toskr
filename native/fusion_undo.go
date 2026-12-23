package main

import (
	"fmt"
	"slices"
	"time"

	"github.com/toskr/native/internal/diag"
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

// fuseDetachByUser：用户把 s 分出去。撤销 = 放回融合里原来的位置；分掉的是最后一个时融合已经关了，恢复整份。
func (a *app) fuseDetachByUser(s *fuseSlot) {
	f := a.fuse
	if f == nil {
		return
	}
	at := slices.Index(f.slots, s)
	if at < 0 {
		return
	}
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
	a.fuseDetach(s, "用户分离", true)
	if a.fuseStuck(owed) {
		return
	}
	when := fuseNow()
	a.showHUDUndo("info", fmt.Sprintf(tr("已从融合移除 %s"), a.slotName(s)), func() {
		if a.fuseUndoStale(when) {
			return
		}
		if a.fuse == nil {
			a.fuseKeepBack(k, a.fuseKeptSay(""))
			return
		}
		a.fuseAfterGiving(func() {
			if a.fuse != f || f.has(s.ID) {
				return
			}
			diag.Push("融合: 撤销分离，%s 的窗口 %d 加回第 %d 格", s.Bundle, s.ID, at+1)
			back := &fuseSlot{fuseDock: s.fuseDock, tint: s.tint, edge: s.edge, tinted: s.tinted, group: s.group}
			a.fuseJoin(back, &fuseRejoin{index: at})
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
