package main

import (
	"slices"

	"github.com/egoist/mygo"

	"github.com/toskr/native/internal/diag"
	"github.com/toskr/native/internal/macos"
)

// 从融合里收走的小窗，回来时回到融合里原来的那一格，原来在横排里的按原来的左右位置和比例拼回去（用户 2026-12-23）。
// 半屏、全屏、弹出、「放到融合外」是用户另选了去处，不回融合。

// miniSeat：收走之前在融合里的位置。
type miniSeat struct {
	f    *fusion
	slot *fuseSlot  // 当时的那一格，已经不在融合里：颜色、分类照抄，横排里的位置也按它认
	at   int        // 第几个
	page *fuseSplit // 当时所在的横排（副本）；nil = 单独一扇
	last bool       // 融合里只剩它：收走时融合跟着关了，回来时重新打开（用户 2026-12-23）
}

func (f *fusion) seatOf(s *fuseSlot) *miniSeat {
	t := &miniSeat{f: f, slot: s, at: slices.Index(f.slots, s), last: len(f.slots) == 1}
	if p := f.pageOf(s); p != nil {
		t.page = p.clone()
	}
	return t
}

// split：s 坐回来以后的横排，按原来的顺序和比例；中间走掉的不算。同伴都走了、去了别的横排、用户自己拆开了，就不拼（nil）。
func (t *miniSeat) split(s *fuseSlot) *fuseSplit {
	if t.page == nil {
		return nil
	}
	p := t.page.replaced(t.slot, s)
	var rest []*fuseSlot
	for _, x := range t.page.slots {
		switch {
		case x == t.slot:
		case x.away || !slices.Contains(t.f.slots, x):
			p = p.without(x)
		default:
			rest = append(rest, x)
		}
	}
	if len(rest) == 0 {
		return nil
	}
	now, want := t.f.pageOf(rest[0]), 0
	if len(rest) > 1 { // 三扇以上收走一扇：剩下的应该还横排着，里面没有别人
		want = len(rest)
	}
	if now.count() != want || slices.ContainsFunc(rest, func(x *fuseSlot) bool { return t.f.pageOf(x) != now }) {
		return nil
	}
	return p
}

// back：收走的那一格，换成现在的窗口 d。
func (t *miniSeat) back(d fuseDock) *fuseSlot {
	return &fuseSlot{fuseDock: d, tint: t.slot.tint, edge: t.slot.edge, tinted: t.slot.tinted, group: t.slot.group}
}

// rect：坐回来时窗口该在哪：横排里它那一扇，或者整个舞台。
func (t *miniSeat) rect() macos.Rect {
	if fr := t.f.frame; t.last {
		return fuseRectOf(fuseOnScreen(fr, fuseStage(fr.Width, fr.Height)))
	}
	r := t.f.stage
	if p := t.split(t.slot); p != nil {
		widths, i := fuseSplitWidths(r.W, p.shares), p.index(t.slot)
		for _, w := range widths[:i] {
			r.X += w + fuseSplitGap
		}
		r.W = widths[i]
	}
	return r
}

// miniSeated：这扇小窗回得去融合。没从融合里来、那份融合退出了、放满了，都回不去。
func (a *app) miniSeated(m *miniWin) bool {
	return m.seat != nil && a.fuse == m.seat.f && len(a.fuse.slots) < fuseMaxSlots
}

// miniReopens：融合因为收走这最后一扇关掉了，之后没另开过，外框那块地方也还在：回得去，要重新打开。
func (a *app) miniReopens(m *miniWin) bool {
	return m.seat != nil && m.seat.last && a.fuse == nil && slices.ContainsFunc(m.screens, func(d mygo.Rectangle) bool { return fuseInside(m.seat.f.frame, d) })
}

// miniHome：「回去」是回哪：融合里来的回融合，其余回原来的位置。
func (a *app) miniHome(m *miniWin) miniTo {
	if a.miniSeated(m) || a.miniReopens(m) {
		return miniFuse
	}
	return miniMain
}

// miniArrive：真窗口已经摆到融合里它该在的地方、在最前面。飞过来的这一会儿里回不去了（融合退出了、另开了一份），就回原位。
func (a *app) miniArrive(m *miniWin) {
	if a.miniSeated(m) {
		a.miniSit(m, true, false)
		return
	}
	a.fuseWhenFree(fuseBossTries, func() bool { return a.mini == m }, func() {
		if a.miniReopens(m) {
			a.miniReopen(m)
			return
		}
		m.busy = false
		a.miniGo(miniMain)
	})
}

// miniReopen：照原来的外框重新打开融合，它在舞台上；暂时不在的成员、绑定的分组、组合的名字、还原大小都接着用。
func (a *app) miniReopen(m *miniWin) {
	old, d := m.seat.f, m.dock
	diag.Push("小窗: 窗口 %d 回到融合，重新打开", d.ID)
	a.miniEnd(m)
	a.fuseBegin(m.host, m.seat.back(d), mygo.Point{X: old.frame.X + old.frame.Width/2, Y: old.frame.Y + old.frame.Height/2}, &fuseRejoin{frame: old.frame, sat: true})
	f := a.fuse
	if f == nil { // 没开成（已经提示过）：不留在舞台那块地方
		a.fuseGiveBackAsync(m.host, []fuseDock{d})
		return
	}
	f.missing, f.named, f.zoomed, f.unzoom = old.missing, old.named, old.zoomed, old.unzoom
	f.retrySet, f.retrySplit = old.retrySet, old.retrySplit
	a.fuseBindRestore(f, old.bind)
	a.fuseSnapshot()
}

// miniSit：坐回融合，小窗收掉。front = 真窗口已经摆好、在最前面，它成为当前窗口；否则它还停在角外，悄悄回去，不抢前台、不换当前窗口。
// next = 接着要收另一扇：横排先收成一页，不当场摆开（那一扇可能正是同伴）。
func (a *app) miniSit(m *miniWin, front, next bool) {
	t, f := m.seat, a.fuse
	s := t.back(m.dock)
	p := t.split(s)
	diag.Push("小窗: 窗口 %d 回到融合第 %d 格，恢复横排=%v 换到它=%v", s.ID, t.at+1, p != nil, front)
	f.insert(s, t.at)
	s.returning, f.strays = true, true
	f.sync()
	a.miniEnd(m) // 恢复清单跟着重写：它现在记在融合的名单里
	alone := func() {
		if front {
			a.fuseSetCur(s, "小窗回来")
			f.want, f.wantAt = s, fuseNow()
		} else if !f.adrift && !f.moving() {
			a.fuseAlign()
		}
		a.fuseSnapshot()
		a.fuseRepaint()
	}
	switch {
	case p == nil:
		alone()
		return
	case !front && (next || f.parked || !p.has(f.cur)): // 横排不在眼前：收成一页，点那一格再摆开
		if old := f.pageOf(p.slots[(p.index(s)+1)%len(p.slots)]); old == nil || old != f.split {
			f.pages = append(slices.DeleteFunc(f.pages, func(x *fuseSplit) bool { return x == old }), p)
		}
		alone()
		return
	}
	a.fuseSceneIdle(func() bool { return a.fuse == f && slices.Contains(f.slots, s) }, func() {
		active := s
		if !front {
			active = f.cur
		}
		if p = t.split(s); p == nil || !p.has(active) { // 等的时候融合变了
			alone()
			return
		}
		a.fusePlaceSplitAs(f, p, active, !front, func(ok bool, _ string) {
			switch {
			case a.fuse != f:
			case !ok && slices.Contains(f.slots, s):
				alone()
			default:
				a.fuseSnapshot()
			}
		})
	})
}
