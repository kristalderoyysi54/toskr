package main

import (
	"github.com/toskr/native/internal/store"
	"image"
	"image/color"
	"image/draw"
	"math"
	"slices"
	"testing"
	"time"

	"github.com/egoist/mygo"
	"github.com/egoist/mygo/ui"
	"github.com/toskr/native/internal/macos"
)

// fakeOwnWin：测试里停进融合的 Toskr 自己的窗口。窗口服务器那一面（Stack / Bounds / Owner）由 fakeFuseHost 里同号的窗口答。
type fakeOwnWin struct {
	h                       *fakeFuseHost
	id                      uint32
	raised, focused, closed int
	hidden, docked          int
	undock                  *mygo.Rectangle
	off                     bool // 窗口自己藏着（Hide 之后、再露出来之前）
	lag                     bool // 窗口服务器还没登记它刚露出来（实机：刚 ShowInactive 的窗口列表里还是不在屏上）
	onRaise                 func()
	lifts                   int // 排到高一层几次
}

func (w *fakeOwnWin) Bounds() mygo.Rectangle {
	r := w.h.wins[w.id].win.Frame
	return mygo.Rectangle{X: int(r.X), Y: int(r.Y), Width: int(r.W), Height: int(r.H)}
}

func (w *fakeOwnWin) SetBounds(r mygo.Rectangle) {
	w.h.wins[w.id].win.Frame = fuseRectOf(r)
}

func (w *fakeOwnWin) front() {
	w.off = false
	if !w.lag {
		w.h.wins[w.id].hidden = false
	}
	w.h.order = append([]uint32{w.id}, slices.DeleteFunc(w.h.order, func(v uint32) bool { return v == w.id })...)
}

func (w *fakeOwnWin) Raise() {
	w.raised++
	w.front()
	if w.onRaise != nil {
		w.onRaise()
	}
}
func (w *fakeOwnWin) Focus()      { w.focused++; w.front() }
func (w *fakeOwnWin) Close()      { w.closed++ }
func (w *fakeOwnWin) Hide()       { w.hidden++; w.off = true; w.h.wins[w.id].hidden = true }
func (w *fakeOwnWin) Shown() bool { return !w.off }

// Focused：真窗口里是键盘在它上面；这里按没有高一层时的前后，排在最前就算。
func (w *fakeOwnWin) Focused() bool      { return len(w.h.order) > 0 && w.h.order[0] == w.id }
func (w *fakeOwnWin) Lift(uint32)        { w.lifts++; w.h.wins[w.id].layer = 1 }
func (w *fakeOwnWin) Lower(uint32, bool) { w.h.wins[w.id].layer = 0 }
func (w *fakeOwnWin) Dock() { // 真窗口的 SetAlwaysOnTop(false) 把层级设回 0
	w.docked++
	w.h.wins[w.id].layer = 0
}
func (w *fakeOwnWin) Undock(at mygo.Rectangle) {
	w.undock = &at
}

// ownTestOrigin：笔记窗没停进来之前独立窗口该在的地方（真窗口是直接开在舞台那一栏上的，见 ownTestWin）
var ownTestOrigin = macos.Rect{X: 300, Y: 200, W: 560, H: 600}

// ownTestWin：一扇开在舞台中间的笔记窗（同真的：融合开着时详情窗直接开在它要去的那一栏）。
func ownTestWin(a *app, h *fakeFuseHost, id uint32) *fakeOwnWin {
	st := a.fuse.stage
	h.add(macos.Win{ID: id, PID: int32(a.sys.SelfPID()), App: "Toskr", Title: "笔记", Frame: macos.Rect{X: st.X + st.W/2, Y: st.Y, W: st.W / 2, H: st.H}})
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
	if !a.fuseDockOwn(w1, 60, "第一条笔记", p1, ownTestOrigin, func(ok bool, _ string) {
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
	if !a.fuseDockOwn(w2, 61, "第二条笔记", p2, ownTestOrigin, nil) {
		t.Fatal("第二条应停得进去")
	}
	fuseTicks(a, fuseSettleTicks)
	note2 := a.fuseOwnSlot(p2)
	if p = f.split; p == nil || !slices.Equal(p.slots, []*fuseSlot{cur, note, note2}) || math.Abs(p.shares[2]-1.0/3) > .01 {
		t.Fatal("第二条应加在右边、三扇等分", p)
	}
	if a.fuseDockOwn(w2, 61, "第二条笔记", p2, ownTestOrigin, nil) {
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

	// 用户把第二条分出去：回成独立窗口、摆回停进来之前的地方（不是舞台上那一栏），不走辅助功能、不进欠还清单
	a.panes = []*detailPane{p2}
	a.fuseDetachByUser(note2)
	fuseTicks(a, 3)
	if w2.undock == nil || *w2.undock != (mygo.Rectangle{X: 300, Y: 200, Width: 560, Height: 600}) || len(a.fuseOwed) != 0 {
		t.Fatal("分离的笔记应回成独立窗口、摆回原处", w2.undock, a.fuseOwed)
	}
	if f.split != nil {
		t.Fatal("只剩一扇时并排应结束", f.split)
	}
	if docks := loadFuseRestore(fuseRestorePath()); slices.ContainsFunc(docks, func(d fuseDock) bool { return d.ID == 61 }) {
		t.Fatal("分离的笔记不该进恢复清单", docks)
	}
	// 撤销：重新停进来（不走辅助功能、不进恢复清单）
	if a.hudUndo == nil {
		t.Fatal("分离笔记应能撤销")
	}
	a.hudUndo()
	fuseTicks(a, fuseSettleTicks)
	if back := a.fuseOwnSlot(p2); back == nil || !f.split.has(back) || back.Origin != ownTestOrigin {
		t.Fatal("撤销应把笔记重新停进并排、原处不变", f.split)
	}
	if docks := loadFuseRestore(fuseRestorePath()); slices.ContainsFunc(docks, func(d fuseDock) bool { return d.ID == 61 }) {
		t.Fatal("撤销后笔记仍不该进恢复清单", docks)
	}
	a.fuseDetach(a.fuseOwnSlot(p2), "笔记窗已关闭", false)
	a.panes = nil

	// 退出融合：停着的笔记窗随融合关掉
	w3 := ownTestWin(a, h, 62)
	if !a.fuseDockOwn(w3, 62, "第三条笔记", &detailPane{st: &detailState{}}, ownTestOrigin, nil) {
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
	if a.fuseDockOwn(ownTestWin(a, h, 60), 60, "笔记", &detailPane{st: &detailState{}}, ownTestOrigin, nil) {
		t.Fatal("正在摆并排时不该停进去")
	}
}

// 笔记窗左上角的把手：按住拖到右侧侧脊上，替身缩成小块、侧脊出现「松开」落点；松手暂存——窗口藏起、其余铺满、
// 侧脊多一格；点那一格放回舞台并排。拖着时在原位松手什么都不变。
func TestFuseOwnStash(t *testing.T) {
	a, h := splitTestApp(t)
	f := a.fuse
	cur := f.cur
	oLive, oCan, oGrab, oDown, oCur := fusePhotoLive, fuseCanCapture, fusePhotoGrab, fuseMouseDown, fuseCursor
	t.Cleanup(func() {
		fusePhotoLive, fuseCanCapture, fusePhotoGrab, fuseMouseDown, fuseCursor = oLive, oCan, oGrab, oDown, oCur
	})
	fusePhotoLive = func(*fusion) bool { return true }
	fuseCanCapture = func() bool { return true }
	fusePhotoGrab = func(_ uint32, _ int32, w, h float64) *image.NRGBA {
		img := image.NewNRGBA(image.Rect(0, 0, int(w), int(h)))
		draw.Draw(img, img.Rect, image.NewUniform(color.NRGBA{R: 90, G: 120, B: 200, A: 255}), image.Point{}, draw.Src)
		return img
	}
	down, pt := false, mygo.Point{}
	fuseMouseDown = func() bool { return down }
	fuseCursor = func() mygo.Point { return pt }

	w1 := ownTestWin(a, h, 60)
	p1 := &detailPane{st: &detailState{}}
	if !a.fuseDockOwn(w1, 60, "周会纪要", p1, ownTestOrigin, nil) {
		t.Fatal("应停得进去")
	}
	fuseTicks(a, fuseSettleTicks)
	note := a.fuseOwnSlot(p1)
	p := f.split
	fr := p.frames[1]
	grip := mygo.Point{X: int(fr.X) + 20, Y: int(fr.Y) + 20}

	// 原位按下又松开：什么都不变
	down, pt = true, grip
	a.fuseGripStart(p1)
	if f.grip != note || !p.live || p.dragged != note {
		t.Fatal("按下把手应开始拖这一扇", f.grip, p.live)
	}
	down = false
	fuseTicks(a, 1)
	if f.grip != nil || p.live || !slices.Equal(f.split.slots, []*fuseSlot{cur, note}) || h.wins[60].win.Frame != fr {
		t.Fatal("原位松手不该改并排", f.split)
	}
	fuseTicks(a, 8)

	// 拖到侧脊上
	tt := ui.NewTester(a.fuseFrameView, f.frame.Width, f.frame.Height)
	spineT := ui.NewTester(a.panelView, fuseSpineW, f.frame.Height)
	settled(tt, false)
	p = f.split
	down, pt = true, grip
	a.fuseGripStart(p1)
	spine := fusePanelRect(f.frame, fuseSpineW, false)
	for _, x := range []int{grip.X + 200, spine.X - 80, spine.X + spine.Width/2} {
		pt = mygo.Point{X: x, Y: spine.Y + spine.Height - 120}
		fuseTicks(a, 1)
		tt.Advance(16 * time.Millisecond)
		tt.Frame()
	}
	for range 30 {
		tt.Advance(16 * time.Millisecond)
		tt.Frame()
	}
	spineT.Advance(time.Second)
	spineT.Frame()
	if !f.stashHot || !tt.HasText("松开暂存到右栏") || !spineT.HasText("松开") {
		t.Fatal("光标到了侧脊上应提示松开暂存", f.stashHot, tt.Texts(), spineT.Texts())
	}
	if p.stashT < .9 || p.float.W > float32(fr.W)*fuseStashScale+4 {
		t.Fatal("替身应缩成一小块", p.stashT, p.float)
	}
	tourShot(t, tt, "fuse-stash-drag")
	tourShot(t, spineT, "fuse-stash-drop-spine")

	// 松手：暂存
	down = false
	fuseTicks(a, 1)
	fuseTicks(a, fuseSettleTicks)
	if slices.Contains(f.slots, note) || !slices.Equal(f.stash, []*fuseSlot{note}) || w1.hidden != 1 || f.split != nil || f.cur != cur {
		t.Fatal("松手应暂存：窗口藏起、并排结束、留下的成为当前窗口", f.stash, w1.hidden, f.split)
	}
	if a.fuseOwnSlot(p1) != note {
		t.Fatal("暂存着的笔记仍认得出（再打开同一条时放回舞台）")
	}
	spineT.Advance(time.Second)
	spineT.Frame()
	if !spineT.HasText("周会纪要") {
		t.Fatal("侧脊上应多一格暂存的笔记", spineT.Texts())
	}
	tourShot(t, spineT, "fuse-stash-spine")

	// 点那一格：放回舞台并排
	if err := spineT.Click("周会纪要 · 已暂存"); err != nil {
		t.Fatal(err, spineT.Texts())
	}
	spineT.Frame()
	fuseTicks(a, fuseSettleTicks)
	back := a.fuseOwnSlot(p1)
	if len(f.stash) != 0 || back == nil || !f.split.has(back) || w1.focused == 0 || h.wins[60].hidden {
		t.Fatal("点暂存格应放回舞台并排、取键盘", f.stash, f.split, w1.focused)
	}
	if back.Origin != note.Origin {
		t.Fatal("放回后分离时仍回到最初的地方", back.Origin, note.Origin)
	}
}

// 停在融合里的详情窗：左上角 ⠿ 把手常驻（系统按钮藏起，标题栏唤出时旁边出 ✕）；按下把手就开始拖这一扇。
func TestFuseOwnGripView(t *testing.T) {
	a, _, h, _ := fuseTestApp(t, "周会纪要：下周一前交方案，评审放到周三")
	a.fuseEnterTarget()
	fuseAddWin(a, h, 8, 43, "Claude", fuseWinB)
	a.fuseEnterTarget()
	fuseTicks(a, fuseSettleTicks)
	f := a.fuse
	n := a.store.Notes()[0]
	p := &detailPane{st: &detailState{id: n.ID, pickAnchor: -1, pickEnd: -1, editSel: [2]int{-1, -1}, text: n.Text}}
	a.panes = []*detailPane{p}
	w := ownTestWin(a, h, 60)
	if !a.fuseDockOwn(w, 60, "周会纪要", p, ownTestOrigin, nil) {
		t.Fatal("应停得进去")
	}
	fuseTicks(a, fuseSettleTicks)
	dt := ui.NewTester(a.paneView(p), 560, 540)
	dt.Frame()
	if _, ok := dt.Find("拖动换位置"); !ok {
		t.Fatal("停在融合里的详情窗左上角应有把手", dt.Texts())
	}
	tourShot(t, dt, "fuse-own-grip")
	dt.Move(280, 12) // 唤出标题栏：把手旁出 ✕
	dt.Advance(time.Second)
	dt.Frame()
	if _, ok := dt.Find("关闭（⌘W）"); !ok {
		t.Fatal("标题栏唤出时把手旁应有关闭钮")
	}
	tourShot(t, dt, "fuse-own-grip-chrome")
	oDown, oCur := fuseMouseDown, fuseCursor
	t.Cleanup(func() { fuseMouseDown, fuseCursor = oDown, oCur })
	fuseMouseDown = func() bool { return true }
	fuseCursor = func() mygo.Point {
		return mygo.Point{X: int(f.split.frames[1].X) + 19, Y: int(f.split.frames[1].Y) + 20}
	}
	r, _ := dt.Find("拖动换位置")
	dt.Press(r.X+r.W/2, r.Y+r.H/2)
	dt.Frame()
	if f.grip == nil || f.grip.own == nil || f.grip.own.pane != p || !f.split.live {
		t.Fatal("按下把手应开始拖这一扇", f.grip)
	}
	// 独立窗口（没停在融合里）没有把手
	a.fuseDetach(a.fuseOwnSlot(p), "测试", false)
	dt.Frame()
	if _, ok := dt.Find("拖动换位置"); ok {
		t.Fatal("没停在融合里时不该有把手")
	}
}

// 实机 2026-12-16：详情窗刚露出来的那一下窗口服务器还没登记它（窗口列表里问到不在屏上）。摆并排不能因此判它
// 「不在当前桌面」、弹提示、把笔记撤回成独立浮窗；之后窗口服务器登记好了也照常停着。
func TestFuseOwnDockFreshWindow(t *testing.T) {
	a, h := splitTestApp(t)
	f := a.fuse
	w := ownTestWin(a, h, 60)
	h.wins[60].hidden = true // 窗口列表里还没有它
	w.lag = true
	p := &detailPane{st: &detailState{}}
	got := -1
	if !a.fuseDockOwn(w, 60, "刚打开的笔记", p, ownTestOrigin, func(ok bool, _ string) {
		got = 0
		if ok {
			got = 1
		}
	}) {
		t.Fatal("融合空闲时应停得进去")
	}
	s := a.fuseOwnSlot(p)
	if got != 1 || w.undock != nil || s == nil || f.split.index(s) < 0 {
		t.Fatalf("刚露出来的笔记窗应停进并排：结果=%d 撤回=%v 并排=%v", got, w.undock, f.split)
	}
	w.lag, h.wins[60].hidden = false, false // 下一轮事件循环窗口服务器就登记好了，早于第一次定时检查
	fuseTicks(a, fuseSettleTicks)
	if a.fuseOwnSlot(p) != s || f.split.index(s) < 0 || s.away || w.undock != nil {
		t.Fatalf("窗口服务器登记好之后应照常停着：并排=%v 不在=%v 撤回=%v", f.split, s.away, w.undock)
	}
}

// 用户 2026-12-27：打开笔记有时弹成独立窗口。笔记窗刚露出来、窗口服务器还没登记它，监督循环的一拍正好落在摆放期间，
// 把它记成「不在当前桌面」，摆好后判成「融合刚有变化」撤了回去。摆好之后那几拍还没登记也一样。
func TestFuseOwnDockTickWhilePlacing(t *testing.T) {
	a, h := splitTestApp(t)
	f := a.fuse
	w := ownTestWin(a, h, 60)
	w.lag, h.wins[60].hidden = true, true
	p := &detailPane{st: &detailState{}}
	old := fuseAsync
	t.Cleanup(func() { fuseAsync = old })
	var jobs []func()
	fuseAsync = func(job func()) { jobs = append(jobs, job) }
	ok, why := false, "还没摆完"
	if !a.fuseDockOwn(w, 60, "刚打开的笔记", p, ownTestOrigin, func(o bool, y string) { ok, why = o, y }) {
		t.Fatal("融合空闲时应停得进去")
	}
	a.fuseTick() // 后台还在摆
	fuseAsync = old
	for _, job := range jobs {
		job()
	}
	s := a.fuseOwnSlot(p)
	if !ok || s == nil || !f.split.has(s) {
		t.Fatalf("摆放期间来了一拍定时检查，笔记仍应停进来：%q 横排=%v", why, f.split)
	}
	fuseTicks(a, 3)
	if s.away || !f.split.has(s) {
		t.Fatal("还没登记的几拍里不该被判成离开", s.away, s.lost, f.split)
	}
	w.lag, h.wins[60].hidden = false, false
	fuseTicks(a, fuseSettleTicks)
	if a.fuseOwnSlot(p) != s || !f.split.has(s) || w.undock != nil {
		t.Fatal("登记好之后照常停着", f.split, w.undock)
	}
	w.off, h.wins[60].hidden = true, true // 真的不在本桌面（窗口自己也说没显示）：照旧算离开
	a.fuseTick()
	if !s.away {
		t.Fatal("窗口自己说没显示时应算离开")
	}
}

// 融合正忙时打开笔记：等它停下再停进去，不弹成独立窗口；放不下、不在本桌面这类等也没用的照旧马上说。
// 摆的途中融合变了，停下后再试一次，仍不行才算没停成。
func TestFuseOwnDockWaits(t *testing.T) {
	a, h := splitTestApp(t)
	f := a.fuse
	oldSleep := fuseSleep
	t.Cleanup(func() { fuseSleep = oldSleep })
	naps := 0
	fuseSleep = func(time.Duration) {
		if naps++; naps == 3 {
			f.aligning = false
		}
	}
	f.aligning = true
	opened := 0
	a.fuseOwnSoon(func() { opened++ })
	if opened != 1 || naps != 3 {
		t.Fatalf("应等融合停下再打开：打开 %d 次，等了 %d 拍", opened, naps)
	}
	f.cur.away, naps = true, 0
	a.fuseOwnSoon(func() { opened++ })
	if opened != 2 || naps != 0 {
		t.Fatal("当前窗口不在本桌面：等也没用，马上打开", opened, naps)
	}
	f.cur.away = false

	fuseSleep = func(time.Duration) {}
	other := f.slots[slices.IndexFunc(f.slots, func(s *fuseSlot) bool { return s != f.cur })]
	raises := 0
	w := ownTestWin(a, h, 60)
	w.onRaise = func() { // 第一次摆的途中，横排被别的操作换掉
		if raises++; raises == 1 {
			f.split = fuseSplitOf(f.cur, other)
			f.split.frames = []macos.Rect{f.stage, f.stage}
		}
	}
	p := &detailPane{st: &detailState{}}
	got := []bool{}
	a.fuseDockOwnSure(w, 60, "笔记", p, ownTestOrigin, func() bool { return true }, func(ok bool, _ string) { got = append(got, ok) })
	w.onRaise = nil
	if !slices.Equal(got, []bool{true}) || !f.split.has(a.fuseOwnSlot(p)) {
		t.Fatal("融合停下后应再试一次并停进来", got, f.split)
	}
}

// 用户 2026-12-16：Toskr 自己的内容都列在右侧侧脊、不占左栏（含笔记的并排页照旧在左栏叠放）；停着的笔记左上角多一个
// 「收纳到右侧」，一点就暂存。看图的详情窗（图片卡）也有把手、✕ 和收纳。
func TestFuseOwnSpineList(t *testing.T) {
	a, _, h, _ := fuseTestApp(t, "周会纪要：下周一前交方案，评审放到周三")
	a.fuseEnterTarget()
	fuseAddWin(a, h, 8, 43, "Claude", fuseWinB)
	a.fuseEnterTarget()
	fuseTicks(a, fuseSettleTicks)
	f := a.fuse
	n := a.store.Notes()[0]
	p := &detailPane{st: &detailState{id: n.ID, pickAnchor: -1, pickEnd: -1, editSel: [2]int{-1, -1}, text: n.Text}}
	a.panes = []*detailPane{p}
	w := ownTestWin(a, h, 60)
	if !a.fuseDockOwn(w, 60, "周会纪要", p, ownTestOrigin, nil) {
		t.Fatal("应停得进去")
	}
	fuseTicks(a, fuseSettleTicks)
	note := a.fuseOwnSlot(p)
	if items := f.railItems(); !slices.ContainsFunc(items, func(it fuseRailItem) bool { return it.page != nil && slices.Contains(it.slots, note) }) {
		t.Fatal("含笔记的并排照旧在左栏占一格（叠放）")
	}
	spineT := ui.NewTester(a.panelView, fuseSpineW, f.frame.Height)
	spineT.Advance(time.Second)
	spineT.Frame()
	if _, ok := spineT.Find("周会纪要 · 在外框里"); !ok {
		t.Fatal("侧脊应列出停着的笔记，在舞台上的标出来", spineT.Texts())
	}
	tourShot(t, spineT, "fuse-own-spine-docked")
	// 悬停：提示交给外框画在侧脊左边，不在 46 点宽的侧脊里挤成竖条、盖住上一格；提示只写标题（在外框里那格本身铺了底色）
	const onStage = "周会纪要 · 在外框里"
	r, _ := spineT.Find(onStage)
	spineT.Move(r.X+r.W/2, r.Y+r.H/2)
	spineT.Advance(2 * time.Second)
	spineT.Frame()
	if tip := f.spineTip; tip.label != "周会纪要" || tip.y < r.Y || tip.y > r.Y+r.H {
		t.Fatal("侧脊笔记格的提示应交给外框画", tip, r)
	}
	frameT := ui.NewTester(a.fuseFrameView, f.frame.Width, f.frame.Height)
	frameT.Advance(time.Second)
	frameT.Frame()
	tourShot(t, frameT, "fuse-own-spine-tip")
	spineT.Move(-20, -20)
	spineT.Advance(time.Second)
	spineT.Frame()

	a.fuseEndSplit() // 并排散了：笔记单独一扇
	fuseTicks(a, fuseSettleTicks)
	a.fuseSwitch(f.slots[0])
	fuseTicks(a, fuseSettleTicks)
	if slices.ContainsFunc(f.railItems(), func(it fuseRailItem) bool { return slices.Contains(it.slots, note) }) {
		t.Fatal("单独一扇的笔记不该在左栏")
	}
	spineT.Advance(time.Second)
	spineT.Frame()
	focused := w.focused
	if err := spineT.Click("周会纪要"); err != nil {
		t.Fatal(err, spineT.Texts())
	}
	spineT.Frame()
	fuseTicks(a, fuseSettleTicks)
	if f.cur != note || w.focused == focused {
		t.Fatal("点侧脊上的笔记应切过去并取键盘", f.cur, w.focused)
	}
	// 在舞台上的再点一次：收回侧脊；再点放回舞台
	spineT.Advance(time.Second)
	spineT.Frame()
	if err := spineT.Click("周会纪要 · 在外框里"); err != nil {
		t.Fatal(err, spineT.Texts())
	}
	spineT.Frame()
	fuseTicks(a, fuseSettleTicks)
	if !slices.Equal(f.stash, []*fuseSlot{note}) || slices.Contains(f.slots, note) {
		t.Fatal("在舞台上的再点一次应收回侧脊", f.stash)
	}
	spineT.Advance(time.Second)
	spineT.Frame()
	if err := spineT.Click("周会纪要 · 已暂存"); err != nil {
		t.Fatal(err, spineT.Texts())
	}
	spineT.Frame()
	fuseTicks(a, fuseSettleTicks)
	note = a.fuseOwnSlot(p)
	if len(f.stash) != 0 || note == nil || !slices.Contains(f.slots, note) {
		t.Fatal("再点应放回舞台", f.stash)
	}

	// 收纳到右侧
	hidden := w.hidden
	dt := ui.NewTester(a.paneView(p), 560, 540)
	dt.Move(280, 12)
	dt.Advance(time.Second)
	dt.Frame()
	if err := dt.Click("暂存"); err != nil {
		t.Fatal(err, dt.Texts())
	}
	dt.Frame()
	fuseTicks(a, fuseSettleTicks)
	if !slices.Equal(f.stash, []*fuseSlot{note}) || slices.Contains(f.slots, note) || w.hidden != hidden+1 {
		t.Fatal("点收纳应暂存到右侧", f.stash, w.hidden)
	}
}

// 看图的详情窗停在融合里：标题栏左边是把手，右边是收纳和 ✕；按标题行拖不动窗口（只用把手拖，窗口不动、舞台上走替身）。
func TestFuseOwnImageGrip(t *testing.T) {
	a, _, h, _ := fuseTestApp(t)
	a.fuseEnterTarget()
	fuseAddWin(a, h, 8, 43, "Claude", fuseWinB)
	a.fuseEnterTarget()
	fuseTicks(a, fuseSettleTicks)
	file, _ := a.store.SaveImage(whitePNG(t, 400, 300))
	n, _, _ := a.store.Add(store.Note{Section: store.SectionInbox, Kind: "image", Text: "图片 400×300", ImageFile: file, ImageW: 400, ImageH: 300})
	p := &detailPane{st: &detailState{id: n.ID, pickAnchor: -1, pickEnd: -1, editSel: [2]int{-1, -1}}}
	a.panes = []*detailPane{p}
	a.usePane(p)
	a.detailImageAt(n, 0)
	w := ownTestWin(a, h, 60)
	if !a.fuseDockOwn(w, 60, "图片", p, ownTestOrigin, nil) {
		t.Fatal("应停得进去")
	}
	fuseTicks(a, fuseSettleTicks)
	dt := ui.NewTester(a.paneView(p), 560, 540)
	dt.Frame()
	for _, label := range []string{"拖动换位置", "关闭（⌘W）", "暂存"} {
		if _, ok := dt.Find(label); !ok {
			t.Fatal("看图窗停在融合里应有", label, dt.Texts())
		}
	}
	tourShot(t, dt, "fuse-own-image-grip")
	clear := func(label string) { // 把手在标题左边，暂存、✕ 在最右边
		t.Helper()
		g, _ := dt.Find("拖动换位置")
		h, _ := dt.Find("暂存")
		x, _ := dt.Find("关闭（⌘W）")
		r, ok := dt.Find(label)
		if !ok || g.X+g.W > r.X || r.X+r.W > h.X || h.X+h.W > x.X {
			t.Fatalf("%s 和标题栏上的按钮叠在一起：把手 %v 标题 %v 暂存 %v 关闭 %v", label, g, r, h, x)
		}
	}
	clear("图片")
	a.patchSettings(func(s *store.Settings) { s.UIZoom = 125 }) // 内容放大：系统按钮位置不变，把手那一排跟着放大
	dt.Advance(time.Second)
	dt.Frame()
	clear("图片")
	tourShot(t, dt, "fuse-own-image-grip-zoom")
}

// 只有笔记的一页（两条笔记并排）不占左栏；收起后点侧脊上其中一条按原比例恢复整页。
func TestFuseOwnNotesPage(t *testing.T) {
	a, _, h, _ := fuseTestApp(t)
	a.fuseEnterTarget()
	fuseTicks(a, fuseSettleTicks)
	f := a.fuse
	app := f.cur
	dock := func(id uint32, title string) (*detailPane, *fakeOwnWin) {
		p := &detailPane{st: &detailState{pickAnchor: -1, pickEnd: -1, editSel: [2]int{-1, -1}}}
		a.panes = append(a.panes, p)
		w := ownTestWin(a, h, id)
		if !a.fuseDockOwn(w, id, title, p, ownTestOrigin, nil) {
			t.Fatal("应停得进去", title)
		}
		fuseTicks(a, fuseSettleTicks)
		return p, w
	}
	p1, _ := dock(60, "周会纪要")
	a.fuseEndSplit()
	fuseTicks(a, fuseSettleTicks)
	a.fuseSwitch(a.fuseOwnSlot(p1))
	fuseTicks(a, fuseSettleTicks)
	p2, _ := dock(61, "评审清单")
	n1, n2 := a.fuseOwnSlot(p1), a.fuseOwnSlot(p2)
	if f.split == nil || !f.split.has(n1) || !f.split.has(n2) {
		t.Fatal("两条笔记应并排", f.split)
	}
	if items := f.railItems(); len(items) != 1 || items[0].at != app {
		t.Fatal("只有笔记的一页不该在左栏", items)
	}
	a.fuseSwitch(app) // 切去应用窗口：这一页收起
	fuseTicks(a, fuseSettleTicks)
	if f.split != nil || f.parkedOf(n1) == nil {
		t.Fatal("切走应收成一页", f.split)
	}
	spineT := ui.NewTester(a.panelView, fuseSpineW, f.frame.Height)
	spineT.Advance(time.Second)
	spineT.Frame()
	if err := spineT.Click("评审清单"); err != nil {
		t.Fatal(err, spineT.Texts())
	}
	spineT.Frame()
	fuseTicks(a, fuseSettleTicks)
	if f.split == nil || !f.split.has(n1) || !f.split.has(n2) || f.cur != n2 {
		t.Fatal("点侧脊上的笔记应恢复整页、它在前", f.split, f.cur)
	}
}

// 用户 2026-12-16：侧脊上的笔记格右键「钉在侧脊」——钉住的常驻在最上面，窗口关了、退出再进融合都还在（淡一些，
// 点它在融合里打开）；右键「取消钉住」拿掉。
func TestFuseSpinePin(t *testing.T) {
	a, _, h, _ := fuseTestApp(t, "周会纪要：下周一前交方案，评审放到周三")
	a.fuseEnterTarget()
	fuseAddWin(a, h, 8, 43, "Claude", fuseWinB)
	a.fuseEnterTarget()
	fuseTicks(a, fuseSettleTicks)
	f := a.fuse
	n := a.store.Notes()[0]
	p := &detailPane{st: &detailState{id: n.ID, pickAnchor: -1, pickEnd: -1, editSel: [2]int{-1, -1}, text: n.Text}}
	a.panes = []*detailPane{p}
	w := ownTestWin(a, h, 60)
	if !a.fuseDockOwn(w, 60, "周会纪要", p, ownTestOrigin, nil) {
		t.Fatal("应停得进去")
	}
	fuseTicks(a, fuseSettleTicks)
	spineT := ui.NewTester(a.panelView, fuseSpineW, f.frame.Height)
	frame := func() {
		spineT.Advance(time.Second)
		spineT.Frame()
	}
	frame()
	if err := spineT.RightClick("周会纪要 · 在外框里"); err != nil {
		t.Fatal(err, spineT.Texts())
	}
	if err := spineT.ChooseMenuItem("钉住"); err != nil {
		t.Fatal(err, spineT.Menu())
	}
	frame()
	frame()
	if !slices.Equal(a.store.Settings().FusePinnedNotes, []string{n.ID}) {
		t.Fatal("应记下钉住的笔记", a.store.Settings().FusePinnedNotes)
	}
	tourShot(t, spineT, "fuse-spine-pinned")

	closedTip := preview(n.Text, 24) + " · 已钉住" // 窗口没开着：标题同打开时（标题或正文开头）
	// 关掉笔记窗：钉住的那格留着
	a.fuseOwnGone(a.fuseOwnSlot(p))
	fuseTicks(a, fuseSettleTicks)
	frame()
	if _, ok := spineT.Find(closedTip); !ok {
		t.Fatal("窗口关了钉住的那格应留着", spineT.Texts())
	}
	a.fuseExit("测试")
	fuseTicks(a, fuseSettleTicks)
	a.fuseEnterTarget()
	fuseTicks(a, fuseSettleTicks)
	spineT = ui.NewTester(a.panelView, fuseSpineW, a.fuse.frame.Height)
	frame()
	if _, ok := spineT.Find(closedTip); !ok {
		t.Fatal("退出再进融合，钉住的仍在侧脊", spineT.Texts())
	}
	tourShot(t, spineT, "fuse-spine-pinned-closed")
	if err := spineT.RightClick(closedTip); err != nil {
		t.Fatal(err)
	}
	if err := spineT.ChooseMenuItem("取消钉住"); err != nil {
		t.Fatal(err, spineT.Menu())
	}
	frame()
	frame()
	if len(a.store.Settings().FusePinnedNotes) != 0 || spineT.HasText(preview(n.Text, 24)) {
		t.Fatal("取消钉住后侧脊上不再有它", a.store.Settings().FusePinnedNotes, spineT.Texts())
	}
}

// 用户 2026-12-16 选项 2：笔记停不进融合时说清原因和笔记去了哪，不再一律「请选择当前桌面上的窗口」。
func TestFuseOwnMissReason(t *testing.T) {
	a, _, h, _ := fuseTestApp(t)
	a.fuseEnterTarget()
	fuseTicks(a, fuseSettleTicks)
	f := a.fuse
	app := f.cur.App

	f.shot = true // 融合正忙
	if got := a.fuseOwnBlock(); got != "融合正在调整窗口" {
		t.Fatalf("忙时的原因：%q", got)
	}
	a.fuseOwnMiss(a.fuseOwnBlock(), ownMissSolo())
	if a.hudText != "融合正在调整窗口，已单独打开" {
		t.Fatalf("气泡：%q", a.hudText)
	}
	f.shot = false

	// 当前窗口其实已去了别的桌面（这一拍还没发现）：摆并排时才知道，原因指名是哪个应用
	h.wins[7].otherSpace = true
	a.hudText = ""
	p := &detailPane{st: &detailState{}}
	why := "-"
	if !a.fuseDockOwn(ownTestWin(a, h, 60), 60, "笔记", p, ownTestOrigin, func(ok bool, w string) {
		if !ok {
			why = w
		}
	}) {
		t.Fatal("这时还看不出停不进去")
	}
	if why != app+" 不在本桌面" {
		t.Fatalf("原因应指名应用：%q", why)
	}
	if a.hudText != "" {
		t.Fatalf("摆并排不该自己弹「请选择当前桌面上的窗口」，由调用方说：%q", a.hudText)
	}
	if a.fuseOwnSlot(p) != nil {
		t.Fatal("没停成应撤掉这一扇")
	}

	// 放回暂存时融合正忙：留在暂存，气泡说原因
	h.wins[7].otherSpace = false
	fuseTicks(a, fuseSettleTicks)
	p2 := &detailPane{st: &detailState{}}
	if !a.fuseDockOwn(ownTestWin(a, h, 61), 61, "笔记二", p2, ownTestOrigin, nil) {
		t.Fatal("应停得进去")
	}
	fuseTicks(a, fuseSettleTicks)
	s := a.fuseOwnSlot(p2)
	a.fuseStash(s)
	f.shot = true
	a.fuseUnstash(s)
	f.shot = false
	if !slices.Equal(f.stash, []*fuseSlot{s}) || a.hudText != "融合正在调整窗口，留在暂存" {
		t.Fatalf("忙时放不回：应留在暂存并说明，暂存 %v 气泡 %q", f.stash, a.hudText)
	}
}

// 钉住的笔记删掉了（剪贴按保留天数清理）：不占钉住的名额，下次钉别的时顺手拿掉。
func TestFuseSpinePinPrunesGone(t *testing.T) {
	a, _, _, _ := fuseTestApp(t, "活着的一条")
	a.fuseEnterTarget()
	live := a.store.Notes()[0].ID
	dead := []string{"gone-1", "gone-2", "gone-3", "gone-4", "gone-5", "gone-6"}
	a.patchSettings(func(s *store.Settings) { s.FusePinnedNotes = dead })
	a.fuseTogglePin(live)
	if got := a.store.Settings().FusePinnedNotes; !slices.Equal(got, []string{live}) {
		t.Fatal("删掉的笔记不该占名额", got)
	}
}

// 详情窗标题栏的图钉：停在融合里时就是侧脊的「钉在侧脊」（用户 2026-12-16：两处的钉住要一致），回成独立窗口照旧是「固定窗口」。
func TestFuseDetailPin(t *testing.T) {
	a, _, h, _ := fuseTestApp(t, "周会纪要：下周一前交方案，评审放到周三")
	a.fuseEnterTarget()
	fuseAddWin(a, h, 8, 43, "Claude", fuseWinB)
	a.fuseEnterTarget()
	fuseTicks(a, fuseSettleTicks)
	n := a.store.Notes()[0]
	p := &detailPane{st: &detailState{id: n.ID, pickAnchor: -1, pickEnd: -1, editSel: [2]int{-1, -1}, text: n.Text}}
	a.panes = []*detailPane{p}
	w := ownTestWin(a, h, 60)
	if !a.fuseDockOwn(w, 60, "周会纪要", p, ownTestOrigin, nil) {
		t.Fatal("应停得进去")
	}
	fuseTicks(a, fuseSettleTicks)
	dt := ui.NewTester(a.paneView(p), 560, 540)
	frame := func() {
		dt.Advance(time.Second)
		dt.Frame()
	}
	frame()
	if err := dt.Click("钉住"); err != nil {
		t.Fatal(err, dt.Texts())
	}
	frame()
	if !slices.Equal(a.store.Settings().FusePinnedNotes, []string{n.ID}) || a.detail.pinned {
		t.Fatal("停着时点图钉应钉在侧脊，不动「固定窗口」", a.store.Settings().FusePinnedNotes, a.detail.pinned)
	}
	if _, ok := dt.Find("取消钉住"); !ok {
		t.Fatal("钉住后图钉应是实心、提示取消", dt.Texts())
	}
	tourShot(t, dt, "fuse-own-detail-pin")
	a.fuseDetachByUser(a.fuseOwnSlot(p)) // 回成独立窗口
	frame()
	if err := dt.Click("固定窗口：发送后保持打开，新开的卡另开一扇窗"); err != nil {
		t.Fatal(err, dt.Texts())
	}
	frame()
	if !a.detail.pinned || !slices.Equal(a.store.Settings().FusePinnedNotes, []string{n.ID}) {
		t.Fatal("独立窗口的图钉照旧是固定窗口", a.detail.pinned, a.store.Settings().FusePinnedNotes)
	}
}
