package main

import (
	"fmt"
	"slices"

	"github.com/toskr/native/internal/diag"
	"github.com/toskr/native/internal/macos"
)

// 成员应用开了新窗口：出气泡「<应用> 开了新窗口」，带一颗「加入融合」。
// 每拍只看窗口服务器的叠放（不走辅助功能）；新窗口稳住之后才去问一次它是不是标准窗口（对话框、面板不算）。

const fuseNewWinTicks = 6 // 新窗口连续见到这么多拍才算数（约 0.6 秒）：菜单、提示条一闪而过

// fuseNewWin：盯新窗口的状态。窗口号由系统递增分配——比之前见过的都大才是新开的，
// 切换桌面时露出来的旧窗口不算。
type fuseNewWin struct {
	f    *fusion
	max  uint32         // 上一拍为止屏上见过的最大窗口号
	cand map[uint32]int // 新窗口 → 连续见到几拍
}

func (a *app) fuseNewWinTick(f *fusion, stack []macos.StackWin) {
	st := &a.fuseNew
	top := st.max
	for _, w := range stack {
		top = max(top, w.ID)
	}
	if st.f != f { // 刚进融合：现有的窗口都不算新
		*st = fuseNewWin{f: f, max: top, cand: map[uint32]int{}}
		return
	}
	quiet := f.shot || f.moving() || f.resize != nil || f.park&fuseParkSpace != 0 || len(f.slots) >= fuseMaxSlots ||
		a.batch != nil || a.fuseGiving || a.fdrag.id != 0 || a.store.Settings().Stealth
	live := map[uint32]bool{}
	for _, w := range stack {
		if w.ID <= st.max && st.cand[w.ID] == 0 {
			continue
		}
		member := false
		for _, s := range f.slots {
			member = member || (s.own == nil && s.PID == w.PID) // 自己的笔记窗不算：Toskr 别的窗口出现不是「这个应用开了新窗口」
		}
		member = member || slices.ContainsFunc(f.missing, func(m fuseMissingMember) bool { return m.pid == w.PID }) // 关掉的那扇又开了
		if quiet || !member || !fuseBigEnough(w) || f.has(w.ID) {
			continue
		}
		live[w.ID] = true
		st.cand[w.ID]++
		if st.cand[w.ID] == fuseNewWinTicks {
			a.fuseNewWinOffer(f, w.ID)
		}
	}
	for id := range st.cand {
		if !live[id] {
			delete(st.cand, id)
		}
	}
	st.max = top
}

// fuseNewWinOffer：窗口 id 稳住了。后台确认它是标准窗口，再出气泡。
func (a *app) fuseNewWinOffer(f *fusion, id uint32) {
	h := f.host
	fuseAsync(func() {
		var win macos.Win
		for _, w := range h.Windows() {
			if w.ID == id {
				win = w
			}
		}
		a.onMain(func() {
			if win.ID == 0 || a.fuse != f || f.has(id) || len(f.slots) >= fuseMaxSlots || fuseFullDisplay(win.Frame) {
				return
			}
			if i := slices.IndexFunc(f.missing, func(m fuseMissingMember) bool { return m.member.Bundle == win.Bundle }); i >= 0 {
				a.fuseOfferBack(win.Bundle, win.App, f.missing[i].title)
				return
			}
			diag.Push("融合: %s 开了新窗口 %d，提示加入", win.Bundle, id)
			name := win.App
			if a.shadePrivate(win.Bundle) {
				name = shadeTitle()
			}
			a.showHUD("info", fmt.Sprintf(tr("%s 开了新窗口"), name))
			a.hudOfferAction(tr("加入融合"), "plus", func() {
				if a.fuse != f {
					return
				}
				a.fuseFetch(h, func(ws []macos.Win) macos.Win {
					for _, w := range ws {
						if w.ID == id {
							return w
						}
					}
					return macos.Win{}
				}, nil)
			})
		})
	})
}
