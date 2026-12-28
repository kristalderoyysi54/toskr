package main

import (
	"errors"
	"slices"
	"time"

	"github.com/egoist/mygo"

	"github.com/toskr/native/internal/diag"
	"github.com/toskr/native/internal/macos"
)

// 应用自己把一扇窗口收起来、换另一扇出来：微信登录后收起登录窗口、露出主窗口（用户 2026-12-25）。收起的那扇编号还在，
// 只按窗口号跟的话，那一格一直等着一扇不会回来的窗口，主窗口留在融合外面。这里让那一格改跟换出来的那扇。
// 换出来的那扇要是没了，再退回收起的那扇：会议应用开会时收起主界面，散会后关掉会议窗口、主界面再露出来。

const (
	fuseHeirFor    = 10 * time.Second       // 旧窗口不见以后这么久内露出来的，才当是来接替它的：登录完要载入一会儿
	fuseHeirEarly  = 3 * time.Second        // 新窗口先出来、旧的后收：最多差这么久
	fuseHeirSteady = 300 * time.Millisecond // 露出来这么久还在才算
	fuseOpenWait   = 600 * time.Millisecond // 点了图标、应用一扇窗都没露着：叫到前面后等它这么久
)

// fuseCame：一扇窗口什么时候露出来的，那时是不是已经占着融合里的一格。
type fuseCame struct {
	at time.Time
	in bool
}

// fuseGone：一个应用最近一扇从屏上不见的窗口。
type fuseGone struct {
	id    uint32
	at    time.Time
	asked bool // 早就收着了，at 是用户点图标请应用重新打开的时刻（fuseCalled）
}

// track：和上一拍比，记下谁刚露出来、谁刚不见。切桌面时整批进出，不算。
func (st *fuseNewWin) track(f *fusion, was, stack []macos.StackWin) {
	if f.park&fuseParkSpace != 0 {
		clear(st.came)
		clear(st.left)
		return
	}
	has := func(ws []macos.StackWin, id uint32) bool {
		return slices.ContainsFunc(ws, func(w macos.StackWin) bool { return w.ID == id })
	}
	now := fuseNow()
	for _, w := range stack {
		if !has(was, w.ID) {
			st.came[w.ID] = fuseCame{now, f.has(w.ID)}
		}
	}
	for _, w := range was {
		if has(stack, w.ID) {
			continue
		}
		delete(st.came, w.ID)
		if w.Layer == 0 && !w.Tiny() {
			st.left[w.PID] = fuseGone{id: w.ID, at: now}
		}
	}
}

// follows：窗口 id 是不是紧跟着 g 露出来的。
func (st *fuseNewWin) follows(id uint32, g fuseGone) bool {
	c, ok := st.came[id]
	if !ok || g.id == 0 {
		return false
	}
	after := c.at.Sub(g.at)
	return after <= fuseHeirFor && after >= -fuseHeirEarly && fuseNow().Sub(c.at) >= fuseHeirSteady
}

// fuseHeir：s 的窗口不在屏上了，同一应用前后脚露出来的是哪一扇。没有、不止一扇、这个应用还有别的格子也不在，认不准，是 0。
// 只凭窗口服务器的列表猜，s 是不是真的被应用收起来了要另问（fuseHost.Folded）。
func (a *app) fuseHeir(f *fusion, s *fuseSlot) (heir uint32) {
	st := &a.fuseNew
	if st.f != f || s.own != nil || slices.ContainsFunc(f.stack, func(w macos.StackWin) bool { return w.ID == s.ID }) {
		return 0
	}
	if w := a.fusePrior(f, s); w.ID != 0 && f.host.OnScreen(w.ID) { // 本来就是这一格的：又露出来了，不看隔了多久
		return w.ID
	}
	if slices.ContainsFunc(f.slots, func(o *fuseSlot) bool { return o != s && o.PID == s.PID && o.away }) {
		return 0
	}
	for _, w := range f.stack {
		if w.PID != s.PID || w.ID == s.ID || !st.follows(w.ID, st.left[w.PID]) {
			continue
		}
		if f.has(w.ID) {
			if !st.came[w.ID].in || st.left[w.PID].asked { // 露出来以后用户自己加进来的，点了那一格应用却拿出这扇的：两格都留着
				continue
			}
			// 本来就占着一格、刚回来：两格并成一格（fuseMerge）。外框可能正被收起的那扇压得很小，不看大小
		} else if !fuseBigEnough(w) || fuseFullDisplay(w.Frame) || a.miniHas(w.ID) {
			continue
		}
		if heir != 0 {
			return 0
		}
		heir = w.ID
	}
	return heir
}

// fusePrior：这一格换成现在的窗口之前跟的那扇，还在、没进融合就能退回去；没有是零值。登录窗口那么小的不退。
func (a *app) fusePrior(f *fusion, s *fuseSlot) (w macos.Win) {
	d := s.prior
	if pid, ok := f.host.Owner(d.ID); !ok || pid != d.PID || !fuseRoomy(d.Origin) || f.has(d.ID) || a.miniHas(d.ID) {
		return w
	}
	return macos.Win{ID: d.ID, PID: d.PID, Title: d.Title}
}

// fuseSwapTo：s 的窗口被应用收起来了（或者关掉了，w 是 s.prior），这一格改跟 w。
// false = 现在换不了（正在摆窗口、w 又不见了，后台在放回窗口、可能就是 w）。界面线程。
func (a *app) fuseSwapTo(s *fuseSlot, w macos.Win) bool {
	f, h, old := a.fuse, a.fuse.host, s.fuseDock
	r, ok := h.Bounds(w.ID)
	if a.fuseGiving || f.placing || f.resize != nil || f.tow.on || w.PID != s.PID || !ok || w.ID != s.prior.ID && !h.OnScreen(w.ID) {
		return false
	}
	why := "关掉了"
	if pid, alive := h.Owner(old.ID); alive && pid == old.PID { // 收起的那扇以后可能再露出来（又退出登录）：记着，到时放回它自己的原位
		why, old.waitDesktop, old.folded = "收起了", true, true
		old.leftAt(h)
		a.fuseOwed = append(a.fuseOwed, old)
	}
	f.agents.release(old.ID)
	if a.fuseMerge(s, w.ID, "应用换成了这扇", "应用收起来了，换成了窗口 "+itoa(int(w.ID))) {
		a.fuseRoomBack(s)
		return true
	}
	next := &fuseSlot{fuseDock: fuseDock{ID: w.ID, PID: w.PID}}
	a.fuseClaim(h, next, r) // 原位是它自己现在的位置，不是收起的那扇的
	if next.Origin == r && fuseTabSpot(r, old.Left) {
		next.Origin = old.Origin // 就露在收起的那扇的位置上（没认出来的标签页，或者照着它开的）：原位也是那扇的
	}
	if s.seat != nil {
		s.seat.folded = true
	}
	// away：当它刚回到屏上，停稳了由监督循环摆上舞台，在最前面就成为当前窗口（fuseTick）
	s.prior, s.Origin, s.lost, s.tabWait, s.heir, s.away = old, next.Origin, 0, 0, 0, true
	a.fuseRenumber(s, w)
	a.fuseRoomBack(s)
	if st := &a.fuseNew; st.said == w.ID && st.saidHUD == a.hudGen { // 问要不要加入的气泡还在：已经进来了
		a.hudAct, a.hudActLabel, a.hudActIcon = nil, "", ""
		a.closeHUD()
	}
	diag.Push("融合: %s %s窗口 %d，这一格改跟 %d", s.Bundle, why, old.ID, w.ID)
	return true
}

// keepRoom：外框要按当前窗口的大小缩成 to 了，记下缩之前的，换掉这扇窗口时撑回去。用户自己拖小的不记，以前记的也不算了。
func (f *fusion) keepRoom(to mygo.Rectangle) {
	switch {
	case f.grab.Load():
		f.dropRooms()
	case f.cur.room.Width == 0 && (to.Width < f.frame.Width || to.Height < f.frame.Height):
		f.cur.room = f.frame
	}
}

func (f *fusion) dropRooms() {
	for _, s := range f.slots {
		s.room = mygo.Rectangle{}
	}
}

// fuseRoomBack：s 原来的窗口走了，外框为它缩小过的话撑回去。
func (a *app) fuseRoomBack(s *fuseSlot) {
	f, was := a.fuse, s.room
	s.room = mygo.Rectangle{}
	if was.Width == 0 || f.split != nil {
		return
	}
	to := fuseClamp(mygo.Rectangle{X: f.frame.X, Y: f.frame.Y, Width: max(f.frame.Width, was.Width), Height: max(f.frame.Height, was.Height)}, f.frameWork())
	if to != f.frame {
		a.fuseMoveTo(to)
		f.cur.returning = true // 当前窗口还是小的：请它跟过来，不是外框再缩回去
	}
}

// fuseRelogin：新窗口 w 是不是重新登录后新建的主窗口：原来那扇退出登录时销毁了、记在「暂时不在」里，中间隔着一扇没进融合的登录窗口，
// 它刚不见。返回那扇登录窗口，0 = 不是。只是关掉一扇又开了一扇的，照旧先问（fuseOfferBack）。
func (a *app) fuseRelogin(f *fusion, w macos.StackWin) uint32 {
	g, n := a.fuseNew.left[w.PID], 0
	for _, m := range f.missing {
		if m.pid == w.PID {
			n++
			if g.at.Sub(m.seen) < time.Second { // 就是原来那扇，或者跟它一起没的附属窗口
				return 0
			}
		}
	}
	if n != 1 || !a.fuseNew.follows(w.ID, g) || slices.ContainsFunc(f.slots, func(s *fuseSlot) bool { return s.own == nil && s.PID == w.PID }) {
		return 0
	}
	return g.id
}

// fuseLikeliest：ws（自前向后）里 ok 的那些，标题最像 title 的一扇；一样像取前面的。没有是零值。
func fuseLikeliest(ws []macos.Win, title string, ok func(macos.Win) bool) (best macos.Win) {
	score := -1
	for _, w := range ws {
		if n := fuseTitleScore(title, w.Title); n > score && ok(w) {
			best, score = w, n
		}
	}
	return best
}

// fuseStandIn：d 的窗口被应用收起来了，用这个应用现在露着的哪一扇顶上（不要 skip 里的）。要等各应用答复，不在界面线程调。
func fuseStandIn(h fuseHost, d fuseDock, skip []uint32) macos.Win {
	return fuseLikeliest(h.Windows(), d.Title, func(w macos.Win) bool {
		return w.PID == d.PID && !slices.Contains(skip, w.ID) && fuseRoomy(w.Frame) && !fuseFullDisplay(w.Frame)
	})
}

// fuseUndoWins：撤销分离时，slots 里窗口已经不在屏上的那些换成什么。to 里没有的照原来的窗口放回；零值 = 关掉了，没有可放的。
// 只是切了标签页就换成露着的那页；分出去之前就被应用收起来的才找别的窗口顶上，那以后才关的是用户自己关的。都在屏上时当场就调 then。
func (a *app) fuseUndoWins(slots []*fuseSlot, then func(to map[*fuseSlot]macos.Win)) {
	h := a.fuse.host
	var skip []uint32
	for _, s := range a.fuse.slots {
		skip = append(skip, s.ID)
	}
	if !slices.ContainsFunc(slots, func(s *fuseSlot) bool { return !h.OnScreen(s.ID) }) {
		then(nil)
		return
	}
	fuseAsync(func() {
		to := map[*fuseSlot]macos.Win{}
		for _, s := range slots {
			skip = append(skip, s.ID)
			pid, alive := h.Owner(s.ID)
			alive = alive && pid == s.PID
			if alive && !h.Folded(s.ID) {
				continue
			}
			w, tab := h.ShownTab(s.ID)
			if !tab && alive && s.away {
				w = fuseStandIn(h, s.fuseDock, skip)
			}
			to[s], skip = w, append(skip, w.ID)
		}
		a.onMain(func() { then(to) })
	})
}

// fuseMissed：窗口没摆上时怎么说。应用忙才说它没有响应；窗口找不到，是关掉了或在别的桌面。
func fuseMissed(h fuseHost, id uint32, err error) string {
	if !errors.Is(err, macos.ErrNoWindow) {
		return tr("这个应用暂时没有响应，稍后再试")
	}
	if _, alive := h.Owner(id); alive {
		return trAs("这扇窗口不在当前桌面", "That window isn't on this desktop")
	}
	return fuseClosed()
}

func fuseClosed() string { return trAs("这扇窗口已经关闭", "That window is closed") }
