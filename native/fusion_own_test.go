package main

import (
	"math"
	"slices"
	"testing"

	"github.com/egoist/mygo"
	"github.com/toskr/native/internal/macos"
)

// fakeOwnWin：测试里停进融合的 Toskr 自己的窗口。窗口服务器那一面（Stack / Bounds / Owner）由 fakeFuseHost 里同号的窗口答。
type fakeOwnWin struct {
	h                       *fakeFuseHost
	id                      uint32
	raised, focused, closed int
	undock                  *mygo.Rectangle
}

func (w *fakeOwnWin) Bounds() mygo.Rectangle {
	r := w.h.wins[w.id].win.Frame
	return mygo.Rectangle{X: int(r.X), Y: int(r.Y), Width: int(r.W), Height: int(r.H)}
}

func (w *fakeOwnWin) SetBounds(r mygo.Rectangle) {
	w.h.wins[w.id].win.Frame = fuseRectOf(r)
}

func (w *fakeOwnWin) front() {
	w.h.order = append([]uint32{w.id}, slices.DeleteFunc(w.h.order, func(v uint32) bool { return v == w.id })...)
}

func (w *fakeOwnWin) Raise() { w.raised++; w.front() }
func (w *fakeOwnWin) Focus() { w.focused++; w.front() }
func (w *fakeOwnWin) Close() { w.closed++ }
func (w *fakeOwnWin) Undock(at mygo.Rectangle) {
	w.undock = &at
}

func ownTestWin(a *app, h *fakeFuseHost, id uint32) *fakeOwnWin {
	h.add(macos.Win{ID: id, PID: int32(a.sys.SelfPID()), App: "Toskr", Title: "笔记", Frame: macos.Rect{X: 300, Y: 200, W: 560, H: 600}})
	return &fakeOwnWin{h: h, id: id}
}

// 融合开着时打开笔记：详情窗停进舞台当并排的一扇（用户 2026-12-16）。和当前窗口等分；再开一条加在它右边、三扇等分；
// 关掉一条其余等分补上；不进恢复清单、组合和 ⌘0–9 的应用清单；用户分离时回成独立窗口，不走辅助功能；退出融合时关掉。
func TestFuseOwnDock(t *testing.T) {
	a, h := splitTestApp(t)
	f := a.fuse
	cur := f.cur
	if _, ok := f.host.(*fuseOwnHost); !ok {
		t.Fatal("融合的宿主应包上自己窗口那一层")
	}
	w1 := ownTestWin(a, h, 60)
	p1 := &detailPane{st: &detailState{}}
	done := 0
	if !a.fuseDockOwn(w1, 60, "第一条笔记", p1, func(ok bool) {
		if ok {
			done++
		}
	}) {
		t.Fatal("融合空闲时应停得进去")
	}
	fuseTicks(a, fuseSettleTicks)
	note := a.fuseOwnSlot(p1)
	p := f.split
	if done != 1 || note == nil || p == nil || !slices.Equal(p.slots, []*fuseSlot{cur, note}) || f.cur != note || p.shares[0] != .5 {
		t.Fatal("笔记应和当前窗口并排、各占一半，成为当前窗口", done, p, f.cur)
	}
	if got := h.wins[60].win.Frame; got != p.frames[1] {
		t.Fatal("笔记窗应摆在右边那一栏", got, p.frames)
	}
	self := int32(a.sys.SelfPID())
	if pids := *f.pids.Load(); slices.Contains(pids, self) {
		t.Fatal("笔记窗不该进 ⌘0–9 的应用清单", pids)
	}
	docks := loadFuseRestore(fuseRestorePath())
	if slices.ContainsFunc(docks, func(d fuseDock) bool { return d.ID == 60 }) {
		t.Fatal("笔记窗不该记进恢复清单", docks)
	}
	a.fuseSnapshot()
	a.lastSet = nil
	set := a.fuseLastSet()
	if slices.ContainsFunc(set.Members, func(m fuseMember) bool { return m.Bundle == "" }) || set.Split.Panes != nil || set.Members[set.Active].Bundle != cur.Bundle {
		t.Fatal("组合里不记笔记、只剩一扇应用时不记并排，当前窗口记成那扇应用", set)
	}

	// pickPane 不复用停在融合里的那扇：复用要重建窗口，融合里记的窗口号就失效了
	a.panes = []*detailPane{p1}
	if got, _ := a.pickPane("另一条"); got == p1 {
		t.Fatal("停在融合里的详情窗不该被换成别的笔记")
	}
	a.panes = nil

	// 再开一条：加在当前窗口（第一条笔记）右边，三扇等分
	w2 := ownTestWin(a, h, 61)
	p2 := &detailPane{st: &detailState{}}
	if !a.fuseDockOwn(w2, 61, "第二条笔记", p2, nil) {
		t.Fatal("第二条应停得进去")
	}
	fuseTicks(a, fuseSettleTicks)
	note2 := a.fuseOwnSlot(p2)
	if p = f.split; p == nil || !slices.Equal(p.slots, []*fuseSlot{cur, note, note2}) || math.Abs(p.shares[2]-1.0/3) > .01 {
		t.Fatal("第二条应加在右边、三扇等分", p)
	}
	if a.fuseDockOwn(w2, 61, "第二条笔记", p2, nil) {
		t.Fatal("已经停着的不该再停一次")
	}

	// 第一条关了：其余两扇等分补上
	a.fuseDetach(note, "笔记窗已关闭", false)
	fuseTicks(a, fuseSettleTicks)
	if p = f.split; p == nil || !slices.Equal(p.slots, []*fuseSlot{cur, note2}) || p.shares[0] != .5 || a.fuseOwnSlot(p1) != nil {
		t.Fatal("关掉一条后其余应等分", p)
	}
	if w1.undock != nil || w1.closed != 0 {
		t.Fatal("窗口自己关了：不该再去还原或关它")
	}

	// 用户把第二条分出去：回成独立窗口、摆回停进来之前的地方，不走辅助功能、不进欠还清单
	h.calls = nil
	a.fuseDetachByUser(note2)
	fuseTicks(a, 3)
	if w2.undock == nil || *w2.undock != (mygo.Rectangle{X: 300, Y: 200, Width: 560, Height: 600}) || len(a.fuseOwed) != 0 {
		t.Fatal("分离的笔记应回成独立窗口、摆回原处", w2.undock, a.fuseOwed)
	}
	if f.split != nil {
		t.Fatal("只剩一扇时并排应结束", f.split)
	}

	// 退出融合：停着的笔记窗随融合关掉
	w3 := ownTestWin(a, h, 62)
	if !a.fuseDockOwn(w3, 62, "第三条笔记", &detailPane{st: &detailState{}}, nil) {
		t.Fatal("第三条应停得进去")
	}
	fuseTicks(a, fuseSettleTicks)
	a.fuseExit("测试")
	if w3.closed != 1 || w3.undock != nil {
		t.Fatal("退出融合时笔记窗应关掉", w3.closed)
	}
}

// 融合正忙（正在摆并排）时停不进去，调用方照常开独立窗口。
func TestFuseOwnDockBusy(t *testing.T) {
	a, h := splitTestApp(t)
	a.fuse.placing = true
	if _, ok := a.fuseOwnTarget(); ok {
		t.Fatal("正在摆并排时不该给出停靠的位置")
	}
	if a.fuseDockOwn(ownTestWin(a, h, 60), 60, "笔记", &detailPane{st: &detailState{}}, nil) {
		t.Fatal("正在摆并排时不该停进去")
	}
}
