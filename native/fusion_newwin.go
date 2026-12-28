package main

import (
	"fmt"
	"slices"
	"time"

	"github.com/egoist/mygo"

	"github.com/toskr/native/internal/diag"
	"github.com/toskr/native/internal/macos"
)

// 成员应用开了新窗口：出气泡「<应用> 开了新窗口」，带一颗「加入融合」。
// 每拍只看窗口服务器的叠放（不走辅助功能）；新窗口稳住之后才去问一次它是不是标准窗口（对话框、面板不算）。

const (
	fuseNewWinTicks = 6 // 新窗口连续见到这么多拍才算数（约 0.6 秒）：菜单、提示条一闪而过

	fuseAskMax = 3               // 同一个应用连着问过这么多次、都没点「加入融合」：这次融合里不再问（用户 2026-12-25：Alma 每开一张图片都弹）
	fuseAskGap = 2 * time.Second // 隔得比这还近的算一次：一下开好几扇，前一条气泡来不及看
)

// fuseNewWin：盯新窗口的状态。窗口号由系统递增分配——比之前见过的都大才是新开的，
// 切换桌面时露出来的旧窗口不算。
type fuseNewWin struct {
	f    *fusion
	max  uint32         // 上一拍为止屏上见过的最大窗口号
	cand map[uint32]int // 新窗口 → 连续见到几拍

	came    map[uint32]fuseCame // 屏上的窗口 → 什么时候露出来的（进融合时就在的不记，fusion_heir.go）
	left    map[int32]fuseGone  // 各应用最近一扇不见的窗口
	said    uint32              // 上次问要不要加入的是哪扇、是哪条气泡
	saidHUD int
	asked   map[string]fuseAsked // 各应用（包标识）连着问了几次都没点「加入融合」
}

type fuseAsked struct {
	n  int
	at time.Time // 最近算数的那次
}

// was 是上一拍的窗口列表。
func (a *app) fuseNewWinTick(f *fusion, was, stack []macos.StackWin) {
	st := &a.fuseNew
	top := st.max
	for _, w := range stack {
		top = max(top, w.ID)
	}
	if st.f != f { // 刚进融合：现有的窗口都不算新
		*st = fuseNewWin{f: f, max: top, cand: map[uint32]int{}, came: map[uint32]fuseCame{}, left: map[int32]fuseGone{}, asked: map[string]fuseAsked{}}
		return
	}
	st.track(f, was, stack)
	quiet := f.shot || f.moving() || f.resize != nil || f.park&fuseParkSpace != 0 || len(f.slots) >= fuseMaxSlots ||
		a.batch != nil || a.fuseGiving || a.fdrag.id != 0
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
		if st.cand[w.ID] != fuseNewWinTicks {
			continue
		}
		if slices.ContainsFunc(f.slots, func(s *fuseSlot) bool { return a.fuseHeir(f, s) == w.ID && (s.heir != w.ID || s.checking) }) {
			st.cand[w.ID]-- // 像是来接替那一格的：等问清楚（fuseMissing），不是才提示
			continue
		}
		login := a.fuseRelogin(f, w)
		if login != 0 || !a.store.Settings().Stealth {
			a.fuseNewWinOffer(f, w.ID, login)
		}
	}
	for id := range st.cand {
		if !live[id] {
			delete(st.cand, id)
		}
	}
	st.max = top
}

// fuseNewWinOffer：窗口 id 稳住了。后台确认它是标准窗口，再出气泡。login 不为 0：像是重新登录（fuseRelogin），登录窗口确实收掉了就直接放回原来那一格。
func (a *app) fuseNewWinOffer(f *fusion, id, login uint32) {
	h := f.host
	fuseAsync(func() {
		var win macos.Win
		for _, w := range h.Windows() {
			if w.ID == id {
				win = w
			}
		}
		if login != 0 {
			if _, alive := h.Owner(login); alive && !h.Folded(login) {
				login = 0
			}
		}
		a.onMain(func() {
			if win.ID == 0 || a.fuse != f || f.has(id) || len(f.slots) >= fuseMaxSlots || fuseFullDisplay(win.Frame) {
				return
			}
			i := slices.IndexFunc(f.missing, func(m fuseMissingMember) bool { return m.member.Bundle == win.Bundle })
			if login != 0 && i >= 0 && !a.fuseGiving { // 放回途中不收窗口：改成问一下
				diag.Push("融合: %s 重新登录了，新窗口 %d 放回原来那一格", win.Bundle, id)
				a.fuseAdmitBack(h, win, f.missing[i].origin, mygo.Point{})
				return
			}
			if a.store.Settings().Stealth {
				return
			}
			if i >= 0 {
				a.fuseOfferBack(win.Bundle, win.App, f.missing[i].title)
				return
			}
			t, now := a.fuseNew.asked[win.Bundle], fuseNow()
			if t.n >= fuseAskMax {
				diag.Push("融合: %s 开了新窗口 %d，问过 %d 次都没点加入，不再问", win.Bundle, id, t.n)
				return
			}
			if now.Sub(t.at) >= fuseAskGap {
				a.fuseNew.asked[win.Bundle] = fuseAsked{t.n + 1, now}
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
				delete(a.fuseNew.asked, win.Bundle)
				a.fuseFetch(h, func(ws []macos.Win) macos.Win {
					for _, w := range ws {
						if w.ID == id {
							return w
						}
					}
					return macos.Win{}
				}, nil)
			})
			a.fuseNew.said, a.fuseNew.saidHUD = id, a.hudGen
		})
	})
}
