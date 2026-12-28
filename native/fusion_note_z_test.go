package main

import (
	"slices"
	"strings"
	"testing"

	"github.com/egoist/mygo/ui"
	"github.com/toskr/native/internal/diag"
	"github.com/toskr/native/internal/macos"
)

func noteZApp(t *testing.T) (*app, *fakeFuseHost, *fuseSlot, *fakeOwnWin, func(uint32) int32) {
	t.Helper()
	a, h := splitTestApp(t)
	w := ownTestWin(a, h, 60)
	p := &detailPane{st: &detailState{}}
	if !a.fuseDockOwn(w, 60, "笔记", p, ownTestOrigin, nil) {
		t.Fatal("应停得进去")
	}
	fuseTicks(a, fuseSettleTicks)
	return a, h, a.fuseOwnSlot(p), w, func(id uint32) int32 { return h.wins[id].layer }
}

// 横排里的笔记比应用高一层（用户 2026-12-27：点旁边的应用后它的影子落在笔记左缘）。高一层之后「当前窗口是谁」照旧按用户点的认，
// 底板、外框不拿它当锚点。
func TestFuseNoteHigh(t *testing.T) {
	a, h, note, w, layer := noteZApp(t)
	f := a.fuse
	app := f.split.slots[0]
	if layer(60) != 1 || f.cur != note {
		t.Fatalf("停进横排应高一层、是当前窗口：层级 %d 当前 %d", layer(60), f.cur.ID)
	}
	if st := f.host.Stack(); st[0].ID != 60 || st[0].Layer != 0 {
		t.Fatal("键盘在笔记上：窗口列表里它在最前、层级 0", st)
	}
	click := func(id uint32) { // 系统把点到的窗口提到同层最前；高一层的笔记真实位置仍在最上
		h.order = append([]uint32{id}, slices.DeleteFunc(h.order, func(v uint32) bool { return v == id })...)
		fuseTicks(a, 1)
	}
	lifts := w.lifts
	for range 3 {
		click(app.ID)
		if f.cur != app || layer(60) != 1 {
			t.Fatalf("点了旁边的应用：当前应是它，笔记仍高一层：当前 %d 层级 %d %v %v", f.cur.ID, layer(60), diag.Recent(4), f.host.Stack())
		}
		click(60)
		a.fuseNoteKey(note.own.pane)
		fuseTicks(a, 1)
		if f.cur != note || layer(60) != 1 {
			t.Fatalf("点了笔记：当前应是它：当前 %d 层级 %d", f.cur.ID, layer(60))
		}
	}
	if w.lifts != lifts {
		t.Fatal("来回点不该反复重排（每次都会闪）", w.lifts-lifts)
	}
	if id := f.matAnchor(); id != app.ID {
		t.Fatal("底板只能垫在普通层的应用下面，不能拿高一层的笔记当锚点", id)
	}
	h.wins[60].layer = 0 // 层级被系统或框架改回去了
	fuseTicks(a, 2)
	if layer(60) != 1 {
		t.Fatal("层级被改回去应补上")
	}
}

// 真实列表里笔记总在应用上面（真机就是这样）：报给融合的前后按键盘在哪排。
func TestFuseHighSettle(t *testing.T) {
	win := func(id uint32, layer int32) macos.StackWin { return macos.StackWin{ID: id, Layer: layer} }
	ids := func(st []macos.StackWin) (out []uint32) {
		for _, w := range st {
			out = append(out, w.ID)
		}
		return
	}
	raw := []macos.StackWin{win(1, 25), win(99, 1), win(60, 1), win(61, 1), win(5, 0), win(7, 0), win(8, 0), win(98, 0)}
	z := fuseHigh{ids: map[uint32]bool{60: true, 61: true}, peers: []uint32{7, 8}}
	for _, v := range []struct {
		top  uint32
		want []uint32
	}{
		{0, []uint32{1, 99, 5, 7, 60, 61, 8, 98}},  // 5 是压在上面的别的窗口：仍在笔记上面
		{61, []uint32{1, 99, 61, 5, 7, 60, 8, 98}}, // 键盘在 61 上
	} {
		z.top = v.top
		got := z.settle(raw)
		if !slices.Equal(ids(got), v.want) || !slices.Equal(ids(z.settle(got)), v.want) {
			t.Errorf("top=%d：%v，应是 %v，再放一次应不变", v.top, ids(got), v.want)
		}
		for _, w := range got {
			if (w.ID == 60 || w.ID == 61) && w.Layer != 0 {
				t.Error("报的层级应是 0", w)
			}
		}
	}
}

// 不该盖住别人的时候回普通层：有别的窗口压在笔记上、压在外框边上、台前调度、全部蒙上、窗口在动；结束横排、切到横排外、暂存、分离时马上回，不等下一拍。
func TestFuseNoteLowers(t *testing.T) {
	over := func(r macos.Rect) macos.Win { return macos.Win{ID: 90, PID: 900, App: "别的", Frame: r} }
	for _, v := range []struct {
		name string
		do   func(a *app, h *fakeFuseHost, s *fuseSlot)
		back func(a *app, h *fakeFuseHost, s *fuseSlot)
	}{
		{"别的窗口整个落在笔记里", func(a *app, h *fakeFuseHost, s *fuseSlot) {
			r := a.fuse.spotOf(s)
			h.add(over(macos.Rect{X: r.X + 60, Y: r.Y + 60, W: 200, H: 160}))
		}, func(a *app, h *fakeFuseHost, s *fuseSlot) { h.wins[90].hidden = true }},
		{"别的窗口压在外框边上", func(a *app, h *fakeFuseHost, s *fuseSlot) {
			r := a.fuse.stage
			h.add(over(macos.Rect{X: r.X - 100, Y: r.Y + 60, W: 200, H: 160}))
		}, func(a *app, h *fakeFuseHost, s *fuseSlot) { h.wins[90].hidden = true }},
		{"台前调度", func(a *app, h *fakeFuseHost, s *fuseSlot) { a.fuse.stageMgr = true }, func(a *app, h *fakeFuseHost, s *fuseSlot) { a.fuse.stageMgr = false }},
		{"全部蒙上", func(a *app, h *fakeFuseHost, s *fuseSlot) { a.shade.all = true }, func(a *app, h *fakeFuseHost, s *fuseSlot) { a.shade.all = false }},
	} {
		t.Run(v.name, func(t *testing.T) {
			a, h, note, _, layer := noteZApp(t)
			v.do(a, h, note)
			fuseTicks(a, 2)
			if layer(60) != 0 {
				t.Fatal("应回普通层")
			}
			v.back(a, h, note)
			fuseTicks(a, 3)
			if layer(60) != 1 {
				t.Fatal("过去之后应再高一层", diag.Recent(3), a.fuse.host.Stack(), a.fuse.z)
			}
		})
	}
	for _, v := range []struct {
		name string
		do   func(a *app, h *fakeFuseHost, s *fuseSlot)
	}{
		{"结束横排", func(a *app, h *fakeFuseHost, s *fuseSlot) { a.fuseEndSplit() }},
		{"切到横排外", func(a *app, h *fakeFuseHost, s *fuseSlot) {
			f := a.fuse
			i := slices.IndexFunc(f.slots, func(x *fuseSlot) bool { return !f.split.has(x) })
			if i < 0 {
				t.Fatal("应有横排外的窗口")
			}
			a.fuseSetCur(f.slots[i], "测试")
		}},
	} {
		t.Run(v.name, func(t *testing.T) {
			a, h, note, _, layer := noteZApp(t)
			v.do(a, h, note)
			if layer(60) != 0 {
				t.Fatal("应马上回普通层，不等下一拍")
			}
		})
	}
	t.Run("暂存后再放回", func(t *testing.T) {
		a, _, note, _, layer := noteZApp(t)
		f := a.fuse
		a.fuseStash(note)
		fuseTicks(a, fuseSettleTicks)
		if f.highID(60) {
			t.Fatal("暂存着的不算高一层")
		}
		f.stageMgr = true // 放回时不能高一层：不能带着暂存前的层级回来，记录里又说它不高
		a.fuseUnstash(note)
		fuseTicks(a, fuseSettleTicks)
		if s := a.fuseOwnSlot(note.own.pane); s == nil || !f.split.has(s) || layer(60) != 0 || f.highID(60) {
			t.Fatal("放回后应在普通层", s, layer(60))
		}
		f.stageMgr = false
		fuseTicks(a, 2)
		if layer(60) != 1 {
			t.Fatal("条件满足后应再高一层")
		}
	})
	if !slices.ContainsFunc(diag.Recent(200), func(e diag.Entry) bool { return strings.Contains(e.Msg, "回普通层") }) {
		t.Error("每次升降应写诊断日志")
	}
}

// 笔记高一层时，它和旁边应用之间的缝由外框画满：影子落在底板上，缝里不剩一道黑。没有高一层时缝照旧露出底板。
func TestFuseNoteSeam(t *testing.T) {
	a, _, note, _, _ := noteZApp(t)
	f := a.fuse
	f.split.slots[0].tint, f.split.slots[0].tinted = ui.RGB(29, 43, 38), true
	f.split.slots[1].tint, f.split.slots[1].tinted = ui.RGB(29, 43, 38), true
	note.own.pane.st.rim = fuseTints{key: ui.RGB(29, 43, 38)}
	i := f.split.index(note) - 1
	r := f.dividerRects()[i]
	dt := ui.NewTester(func(c *ui.Context) { a.fuseFrameOf(c, f) }, f.frame.Width, f.frame.Height)
	settled(dt, false)
	at := func(x, y int) uint8 {
		img := dt.Image()
		z := img.Bounds().Dx() / f.frame.Width
		return img.RGBAAt(x*z, y*z).A
	}
	if at(r.X+1, r.Y+r.Height/3) != 255 || at(r.X-1, r.Y+1) != 255 {
		t.Fatal("高一层时缝和靠缝的圆角应画满", at(r.X+1, r.Y+r.Height/3), at(r.X-1, r.Y+1))
	}
	if at(r.X-60, r.Y+r.Height/3) != 0 {
		t.Fatal("旁边的应用不该被盖住")
	}
	f.stageMgr = true
	fuseTicks(a, 2)
	settled(dt, false)
	if at(r.X+1, r.Y+r.Height/3) == 255 {
		t.Fatal("回普通层后缝照旧露出底板")
	}
}
