package main

import (
	"fmt"
	"slices"
	"time"

	"github.com/toskr/native/internal/diag"
)

// 点了左栏图标，应用的窗口却都收着（微信关掉主窗口、退出登录都这样）：像点程序坞图标一样请应用重新打开，
// 窗口出来后回到原来那一格（用户 2026-12-25）。只在用户直接点选时这么做（fusePick），依次切换、撤销、发送路过时不替用户打开应用。

const (
	fuseCallSlow = time.Second     // 过了这么久还没出来：说一声正在打开
	fuseCallFor  = 5 * time.Second // 最多等这么久
)

// fuseCall：请应用重新打开了，等它把窗口拿出来。
type fuseCall struct {
	slot *fuseSlot
	at   time.Time // 点的那一下（fusion.wantAt）：变了就是用户又点了别的
	up   bool      // 应用已经到过前台
	said bool      // 过了 fuseCallSlow，已经看过一眼
}

// fusePick：用户点选了 s：左栏图标、⌘数字、总览、预览列表这些。它的窗口都收着时替用户打开应用。
func (a *app) fusePick(s *fuseSlot) {
	if f := a.fuse; f != nil {
		f.byHand = true
		defer func() { f.byHand = false }()
	}
	a.fuseSwitch(s)
}

// fuseCalled：应用收到了「重新打开」，开始等窗口。id 是那一格收着的窗口，at 是点的那一下。界面线程。
func (a *app) fuseCalled(f *fusion, s *fuseSlot, id uint32, at time.Time) {
	if a.fuse != f || !slices.Contains(f.slots, s) || s.ID != id || !f.wantAt.Equal(at) {
		return
	}
	diag.Push("融合: %s 的窗口 %d 收着，请应用重新打开", s.Bundle, id)
	if st := &a.fuseNew; st.f == f { // 应用要是另外拿一扇出来，就是来接替这一格的（fuseHeir）
		st.left[s.PID] = fuseGone{id: id, at: fuseNow(), asked: true}
	}
	if s.seat != nil {
		s.seat.folded = true
	}
	f.call = &fuseCall{slot: s, at: at}
}

// fuseCallTick：窗口出来没有。放回那一格走原来的路（又露出来的是同一扇，或者 fuseHeir 认出来接替的那扇），
// 这里只管叫到最前面、认不准是哪扇时照又点一次处理、迟迟没出来时说一声。
func (a *app) fuseCallTick(f *fusion, top *fuseSlot) {
	c := f.call
	if c == nil {
		return
	}
	s, wait := c.slot, fuseNow().Sub(c.at)
	front, _ := a.sys.Frontmost()
	c.up = c.up || front.PID == s.PID
	switch {
	case !slices.Contains(f.slots, s) || !f.wantAt.Equal(c.at) || c.up && front.PID != s.PID && front.PID != a.sys.SelfPID():
		f.call = nil // 那一格没了，或者用户又去了别处：不抢
		return
	case !s.away:
		f.call = nil
		if top != s {
			a.fuseSwitch(s)
		}
		return
	case wait < fuseCallSlow || c.said && wait < fuseCallFor:
		return
	case wait > fuseCallFor+fuseCallSlow: // 截图、拖外框那阵子没在看，隔了这么久不再补说
		f.call = nil
		return
	}
	c.said = true
	if f.want == s { // 盖板不一直盖着，舞台先回到原来那扇
		f.want = nil
		f.pickID.Store(0)
	}
	if wait >= fuseCallFor {
		f.call = nil
	}
	for _, w := range f.stack {
		if w.PID != s.PID || w.Layer != 0 || w.Tiny() {
			continue
		}
		if f.has(w.ID) {
			if a.fuseNew.came[w.ID].at.After(c.at) { // 拿出来的是融合里它的另一扇
				return
			}
			continue
		}
		if fuseBigEnough(w) && !fuseFullDisplay(w.Frame) { // 一次露出好几扇，认不准是哪扇来接替
			f.call = nil
			a.fuseSwitch(s)
		}
		return // 小的多半是登录窗口：等用户登录
	}
	if wait >= fuseCallFor {
		diag.Push("融合: %s 收到了重新打开，%v 内没拿出窗口", s.Bundle, fuseCallFor)
		a.showHUD("warn", fmt.Sprintf(trAs("没能打开 %s 的窗口", "Couldn't open a window in %s"), a.slotName(s)))
		return
	}
	a.showHUD("info", fmt.Sprintf(trAs("正在打开 %s…", "Opening %s…"), a.slotName(s)))
}
