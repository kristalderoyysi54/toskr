package main

import (
	"slices"
	"time"

	"github.com/egoist/mygo"

	"github.com/toskr/native/internal/diag"
	"github.com/toskr/native/internal/macos"
)

// 横排里的应用自己把窗口收起、关掉又拿出来（微信退出登录再登录，应用重启）：按原来的左右位置和比例拼回横排（用户 2026-12-25）。
// 用户自己藏起来的不拼：最小化、⌘H、全屏、挪到别的桌面，回来仍是单独一扇。

// 刚登录完的应用正忙着载入，可能一时不答复：隔一会儿再试，最多这么多次。
const (
	fuseSeatAgain = 2 * time.Second
	fuseSeatTries = 5
)

// keepSeats：横排 p 要散了或者去掉不在的那几扇，先记下它们原来的位置。
func (f *fusion) keepSeats(p *fuseSplit) {
	for _, s := range p.slots {
		if s.away {
			s.seat = f.seatOf(s)
		}
	}
}

// fuseAdmitBack：应用关掉窗口又新开的那扇 w，放回融合里原来那一格；关掉之前在横排里的，停稳后拼回去。
func (a *app) fuseAdmitBack(h fuseHost, w macos.Win, origin macos.Rect, where mygo.Point) {
	var t *miniSeat
	if f := a.fuse; f != nil {
		if i := slices.IndexFunc(f.missing, func(m fuseMissingMember) bool { return m.slow == nil && m.member.Bundle == w.Bundle }); i >= 0 {
			t = f.missing[i].seat
		}
	}
	a.fuseAdmit(h, w, origin, where, nil, fuseTints{}, false)
	if f := a.fuse; f != nil && t != nil && t.f == f {
		if s := f.slotOf(w.ID); s != nil {
			s.seat, t.folded = t, true
		}
	}
}

// fuseSeatTick：回来了的窗口拼回原来的横排。返回真 = 这一拍到此为止：窗口还没停稳先别摆上舞台，或者已经动手、读到的位置过时了。
func (a *app) fuseSeatTick(f *fusion) bool {
	for _, s := range f.slots {
		t := s.seat
		if t == nil || s.away {
			continue
		}
		if t.f != f || !t.folded || f.pageOf(s) != nil || t.split(s) == nil { // 用户自己藏的、已经在横排里了、同伴走了或者用户另外摆过
			s.seat = nil
			continue
		}
		if t.tried == s.ID || fuseNow().Before(t.next) || f.placing || f.aligning || f.moving() || f.want != nil || f.overview != nil || f.tools.picking != nil ||
			a.fuseDropBusy() || fuseMouseDown() {
			continue
		}
		if app, ok := a.sys.Frontmost(); ok && a.fuseOutside(f, app.PID) { // 用户在融合外面：拼的时候要置前，等他回来
			continue
		}
		if c, ok := a.fuseNew.came[s.ID]; ok && fuseNow().Sub(c.at) < fuseHeirSteady {
			return true
		}
		front := s == f.cur
		if !front && !fuseInputIdle() { // 用户正在别的窗口里打字：键盘会来回一下，等他停手
			continue
		}
		t.tried = s.ID
		diag.Push("融合: %s 的窗口 %d 回来了，拼回原来的横排", s.Bundle, s.ID)
		a.fuseReseat(t, s, front, false, true, func(busy bool) {
			if busy && t.busy < fuseSeatTries {
				t.busy, t.tried, t.next = t.busy+1, 0, fuseNow().Add(fuseSeatAgain)
			}
			s.returning, f.strays = true, true
			a.fuseSnapshot()
			a.fuseRepaint()
		})
		return true
	}
	return false
}

// fuseReseat：s 坐回原来的横排 t。front = 它在最前面，摆好后仍是当前窗口；否则不换当前窗口，横排不在眼前（或 page）就收成一页，点那一格再摆开。
// quiet：摆不成不提示。拼不了、没摆成都调 alone：s 单独一扇；busy = 只是应用没答复，过一会儿可以再试。
func (a *app) fuseReseat(t *miniSeat, s *fuseSlot, front, page, quiet bool, alone func(busy bool)) {
	f, p := a.fuse, t.split(s)
	switch {
	case p == nil:
		alone(false)
		return
	case !front && (page || !p.has(f.cur)):
		if old := f.pageOf(p.slots[(p.index(s)+1)%len(p.slots)]); old == nil || old != f.split {
			f.pages = append(slices.DeleteFunc(f.pages, func(x *fuseSplit) bool { return x == old }), p)
		}
		alone(false)
		return
	}
	a.fuseSceneIdle(func() bool { return a.fuse == f && slices.Contains(f.slots, s) }, func() {
		active := s
		if !front {
			active = f.cur
		}
		if p = t.split(s); p == nil || !p.has(active) { // 等的时候融合变了
			alone(false)
			return
		}
		a.fusePlaceSplitAs(f, p, active, quiet, func(ok bool, why string) {
			switch {
			case a.fuse != f:
			case !ok && slices.Contains(f.slots, s):
				alone(why == "")
			default:
				a.fuseSnapshot()
			}
		})
	})
}
