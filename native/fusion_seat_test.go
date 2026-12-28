package main

import (
	"math"
	"slices"
	"testing"

	"github.com/toskr/native/internal/macos"
)

// topSys：前台应用就是屏上最前面那扇窗口的应用。
type topSys struct {
	nopSys
	h *fakeFuseHost
}

func (s topSys) Frontmost() (macos.FrontApp, bool) {
	if st := s.h.Stack(); len(st) > 0 {
		return macos.FrontApp{PID: st[0].PID}, true
	}
	return macos.FrontApp{}, false
}

// chatTestApp：融合里有 7 Cursor、8 Claude、60 微信主窗口，微信是当前窗口。
func chatTestApp(t *testing.T) *heirDesk {
	t.Helper()
	a, _, h, now := fuseTestApp(t)
	a.sys = topSys{h: h}
	d := &heirDesk{app: a, t: t, h: h, now: now}
	a.fuseEnterTarget()
	fuseAddWin(a, h, 8, 43, "Claude", fuseWinB)
	a.fuseEnterTarget()
	h.add(heirWin(60, "微信", fuseMainFrame))
	a.target = macos.FrontApp{PID: 50, BundleID: "com.example.wechat", Name: "WeChat"}
	a.fuseEnterTarget()
	d.f = a.fuse
	d.s, d.frame = d.f.slotOf(60), d.f.frame
	d.pass(20)
	d.quiet()
	return d
}

func (d *heirDesk) quiet() { d.hudText, d.hudAct, d.hudActLabel = "", nil, "" }

// seatTestApp：同 chatTestApp，其中 ids 从左到右横排，cur 是当前窗口。
func seatTestApp(t *testing.T, ids []uint32, shares []float64, cur uint32) *heirDesk {
	t.Helper()
	d := chatTestApp(t)
	var slots []*fuseSlot
	for _, id := range ids {
		slots = append(slots, d.f.slotOf(id))
	}
	p := fuseSplitOf(slots...)
	p.shares = shares
	d.fusePlaceSplit(d.f, p, d.f.slotOf(cur), nil)
	d.pass(20)
	d.row(ids, shares, cur)
	d.quiet()
	return d
}

// row：ids 从左到右横排着，按 shares 的比例，cur 是当前窗口、在最前面；没有多出来的页，也没出气泡。
func (d *heirDesk) row(ids []uint32, shares []float64, cur uint32) {
	d.t.Helper()
	f := d.f
	if d.fuse != f || f.split == nil || !slices.Equal(fuseSplitIDs(f.split), ids) || f.cur.ID != cur || len(f.pages) != 0 {
		var got []uint32
		if f.split != nil {
			got = fuseSplitIDs(f.split)
		}
		d.t.Fatalf("应横排 %v、当前 %d：横排 %v 当前 %d 页 %d 成员 %v", ids, cur, got, f.cur.ID, len(f.pages), fuseIDs(f))
	}
	x := f.stage.X
	usable := f.stage.W - float64(len(ids)-1)*fuseSplitGap
	for i, id := range ids {
		r := d.h.wins[id].win.Frame
		if math.Abs(r.X-x) > 2 || math.Abs(r.W-usable*shares[i]) > 2 || r.H != f.stage.H {
			d.t.Fatalf("窗口 %d 应占左起第 %d 份（%.0f%%）：%+v 舞台 %+v", id, i+1, shares[i]*100, r, f.stage)
		}
		x += r.W + fuseSplitGap
	}
	if top := d.h.Stack()[0].ID; top != cur {
		d.t.Fatalf("最前面应是 %d，得到 %d", cur, top)
	}
	if d.hudText != "" || d.hudActLabel != "" {
		d.t.Fatalf("不用出气泡：%q %q", d.hudText, d.hudActLabel)
	}
}

// alone：没有横排，窗口 id 单独铺满舞台。
func (d *heirDesk) alone(id uint32) {
	d.t.Helper()
	s := d.f.slotOf(id)
	if s == nil || d.f.pageOf(s) != nil || d.h.wins[id].win.Frame != d.f.stage {
		d.t.Fatalf("窗口 %d 应单独铺满舞台：在融合=%v 横排 %v 位置 %+v", id, s != nil, d.f.split, d.h.wins[id].win.Frame)
	}
}

// logout：微信退出登录，主窗口收起，出来一扇登录窗口（没进融合）。横排散开，同伴铺满。
func (d *heirDesk) logout() {
	d.t.Helper()
	d.h.wins[60].folded = true
	d.h.add(heirWin(12, "登录", fuseLoginFrame))
	d.h.wins[12].fixed = true
	d.pass(40)
	if !d.s.away || d.f.pageOf(d.s) == d.f.split && d.f.split != nil {
		d.t.Fatalf("前提：微信不在横排里了：away=%v 横排 %v", d.s.away, d.f.split)
	}
}

// back：窗口 id 露出来，在最前面，或者在融合的窗口后面。
func (d *heirDesk) back(id uint32, front bool) {
	if d.h.wins[id] == nil {
		d.h.add(heirWin(id, "微信", fuseMainFrame))
	}
	d.h.wins[id].folded = false
	d.focusWin(id)
	if !front {
		d.h.order = append(d.h.order[1:], id)
	}
}

// 微信和 Claude 左右横排，微信退出登录再登录：回到原来那一侧、原来的比例（用户 2026-12-25）。主窗口怎么回来的都一样。
func TestFuseSeatBack(t *testing.T) {
	ways := []struct {
		name string
		do   func(d *heirDesk, front bool)
		id   uint32
	}{
		{"同一扇又露出来", func(d *heirDesk, front bool) { d.logout(); d.h.wins[12].folded = true; d.back(60, front) }, 60},
		{"换了一扇主窗口", func(d *heirDesk, front bool) { d.logout(); d.h.wins[12].folded = true; d.back(61, front) }, 61},
		{"退出登录后又隐藏了微信", func(d *heirDesk, front bool) {
			d.logout()
			d.h.setHidden(50, true)
			d.pass(60)
			d.h.setHidden(50, false)
			d.h.wins[12].folded = true
			d.back(60, front)
		}, 60},
		{"过了很久才登录", func(d *heirDesk, front bool) { d.logout(); d.pass(3000); d.h.wins[12].folded = true; d.back(60, front) }, 60},
		{"退出登录时销毁、登录后新建", func(d *heirDesk, front bool) {
			delete(d.h.wins, 60)
			d.h.add(heirWin(12, "登录", fuseLoginFrame))
			d.pass(40)
			if d.f.has(60) || len(d.f.missing) != 1 {
				d.t.Fatal("前提：微信记成暂时不在")
			}
			d.h.wins[12].folded = true
			d.back(61, front)
		}, 61},
		{"应用重启", func(d *heirDesk, _ bool) {
			delete(d.h.wins, 60)
			d.pass(40)
			w := heirWin(61, "微信", fuseMainFrame)
			w.PID = 51
			d.h.add(w)
		}, 61},
	}
	for _, way := range ways {
		for _, left := range []bool{true, false} {
			for _, front := range []bool{true, false} {
				name := way.name + map[bool]string{true: "/微信在左", false: "/微信在右"}[left] + map[bool]string{true: "/在最前面", false: "/在同伴后面"}[front]
				t.Run(name, func(t *testing.T) {
					ids, cur := []uint32{60, 8}, uint32(60)
					if !left {
						ids = []uint32{8, 60}
					}
					if !front {
						cur = 8
					}
					d := seatTestApp(t, ids, []float64{.62, .38}, cur)
					way.do(d, front)
					d.pass(60)
					ids[slices.Index(ids, 60)] = way.id
					if d.f.has(way.id) && !d.f.has(60) && len(d.f.missing) == 0 && d.f.cur.ID == way.id {
						cur = way.id // 新开的窗口放回融合时本来就叫到最前面
					}
					if front {
						cur = way.id
					}
					d.row(ids, []float64{.62, .38}, cur)
					if d.f.slotOf(way.id).seat != nil {
						t.Error("拼好了就不用再记")
					}
				})
			}
		}
	}
}

// 三扇横排走掉中间一扇：剩下两扇接着横排，回来时三扇照原样。剩下的被用户拆开了，就单独一扇。
func TestFuseSeatThree(t *testing.T) {
	shares := []float64{.3, .34, .36}
	d := seatTestApp(t, []uint32{7, 60, 8}, shares, 60)
	d.logout()
	if got := d.f.split.count(); got != 2 {
		t.Fatalf("前提：剩下两扇还横排着：%d", got)
	}
	d.h.wins[12].folded = true
	d.back(60, true)
	d.pass(60)
	d.row([]uint32{7, 60, 8}, shares, 60)

	d = seatTestApp(t, []uint32{7, 60, 8}, shares, 60)
	d.logout()
	d.fuseEndSplit()
	d.pass(20)
	d.h.wins[12].folded = true
	d.back(60, true)
	d.pass(60)
	d.alone(60)
	d.alone(7)
	d.alone(8)
}

// 用户自己藏起来、挪走的，同伴走了或去了别的横排的，都不拼：微信单独一扇，别人不动。
func TestFuseSeatRefuses(t *testing.T) {
	show := func(d *heirDesk) {
		w := d.h.wins[60]
		if w.hidden && d.s.seat != nil {
			d.t.Error("用户自己藏起来的，当场就不记了")
		}
		w.hidden, w.otherSpace, w.gone = false, false, false
		d.focusWin(60)
	}
	in := func(d *heirDesk) { d.h.wins[12].folded = true; d.back(60, true) }
	for name, do := range map[string]func(d *heirDesk){
		"最小化":    func(d *heirDesk) { d.h.wins[60].hidden = true; d.pass(60); show(d) },
		"⌘H 隐藏":  func(d *heirDesk) { d.h.setHidden(50, true); d.pass(60); d.h.setHidden(50, false); show(d) },
		"挪到别的桌面": func(d *heirDesk) { d.h.wins[60].otherSpace = true; d.pass(60); show(d) },
		"挪到别的桌面、应用说没有这扇": func(d *heirDesk) {
			d.h.wins[60].otherSpace, d.h.wins[60].gone = true, true
			d.pass(60)
			show(d)
		},
		"进了全屏": func(d *heirDesk) {
			w := d.h.wins[60]
			w.fullScreen, w.otherSpace = true, true
			d.pass(60)
			w.fullScreen, w.otherSpace, w.win.Frame = false, false, fuseMainFrame
			d.focusWin(60)
		},
		"同伴移出了融合": func(d *heirDesk) { d.logout(); d.fuseDetachByUser(d.f.slotOf(8)); d.hudText = ""; in(d) },
		"同伴收起了":   func(d *heirDesk) { d.logout(); d.h.wins[8].hidden = true; d.pass(10); in(d) },
		"同伴去了别的横排": func(d *heirDesk) {
			d.logout()
			d.fusePlaceSplit(d.f, fuseSplitOf(d.f.slotOf(7), d.f.slotOf(8)), d.f.slotOf(8), nil)
			d.pass(20)
			in(d)
		},
		"等的时候用户拼过又拆开": func(d *heirDesk) {
			d.logout()
			d.pass(20)
			in(d)
			d.pass(60)
			d.row([]uint32{60, 8}, []float64{.5, .5}, 60) // 先自动拼回去
			d.fuseUnpage(d.f.split)
		},
	} {
		t.Run(name, func(t *testing.T) {
			d := seatTestApp(t, []uint32{60, 8}, []float64{.5, .5}, 60)
			do(d)
			d.pass(60)
			d.alone(60)
			if d.s.seat != nil {
				t.Error("不拼了就不用再记")
			}
			if name == "同伴去了别的横排" && (len(d.f.pages) != 1 || !slices.Equal(fuseSplitIDs(d.f.pages[0]), []uint32{7, 8})) {
				t.Errorf("同伴的横排应收成一页，不散：%v", d.f.pages)
			}
		})
	}
}

// 微信回来时用户正看着第三扇窗口：不换当前窗口，横排收成一页，点微信再摆开。
func TestFuseSeatShelved(t *testing.T) {
	d := seatTestApp(t, []uint32{60, 8}, []float64{.62, .38}, 60)
	d.logout()
	d.fuseSwitch(d.f.slotOf(7))
	d.pass(20)
	d.h.wins[12].folded = true
	d.back(60, false)
	d.h.calls = nil
	d.pass(60)
	if d.f.cur.ID != 7 || d.f.split != nil || len(d.f.pages) != 1 || !slices.Equal(fuseSplitIDs(d.f.pages[0]), []uint32{60, 8}) || slices.Contains(d.h.calls, "raise") {
		t.Fatalf("应收成一页、不抢前台：当前 %d 横排 %v 页 %d %v", d.f.cur.ID, d.f.split, len(d.f.pages), d.h.calls)
	}
	d.fuseSwitch(d.s)
	d.pass(20)
	d.row([]uint32{60, 8}, []float64{.62, .38}, 60)
}

// 微信回来时用户在融合外面的应用里，或者正在同伴里打字：先不动，等他回来、停手再拼。
func TestFuseSeatWaits(t *testing.T) {
	d := seatTestApp(t, []uint32{60, 8}, []float64{.62, .38}, 60)
	d.logout()
	d.h.add(macos.Win{ID: 90, PID: 90, App: "Safari", Bundle: "com.apple.Safari", Title: "网页", Frame: fuseWinB})
	d.pass(10)
	d.h.wins[12].folded = true
	d.back(60, true)
	d.focusWin(90)
	d.h.calls = nil
	d.pass(100)
	if d.f.split != nil || slices.Contains(d.h.calls, "raise") || d.h.Stack()[0].ID != 90 {
		t.Fatalf("用户在 Safari 里：不能抢前台：横排 %v %v", d.f.split, d.h.calls)
	}
	d.focusWin(60)
	d.pass(20)
	d.row([]uint32{60, 8}, []float64{.62, .38}, 60)

	d = seatTestApp(t, []uint32{60, 8}, []float64{.62, .38}, 8)
	d.logout()
	d.focusWin(8)
	idle := false
	fuseInputIdle = func() bool { return idle }
	d.h.wins[12].folded = true
	d.back(60, false)
	d.h.calls = nil
	d.pass(100)
	if d.f.split != nil || slices.Contains(d.h.calls, "raise") {
		t.Fatalf("用户正在 Claude 里打字：先不拼：横排 %v %v", d.f.split, d.h.calls)
	}
	idle = true
	d.pass(20)
	d.row([]uint32{60, 8}, []float64{.62, .38}, 8)
}

// 横排收成了一页，微信在里面退出登录：主窗口销毁的，登录后新开的那扇拼回去；还收着的时候点开这一页，只剩同伴，微信回来再拼上。
func TestFuseSeatFromPage(t *testing.T) {
	park := func(d *heirDesk) {
		d.fuseSwitch(d.f.slotOf(7))
		d.pass(20)
		if len(d.f.pages) != 1 {
			t.Fatal("前提：横排收成一页")
		}
	}
	d := seatTestApp(t, []uint32{60, 8}, []float64{.62, .38}, 60)
	park(d)
	delete(d.h.wins, 60)
	d.h.add(heirWin(12, "登录", fuseLoginFrame))
	d.pass(40)
	if d.f.has(60) || len(d.f.pages) != 0 {
		t.Fatal("前提：微信记成暂时不在，那一页散了")
	}
	d.h.wins[12].folded = true
	d.back(61, true)
	d.pass(60)
	d.row([]uint32{61, 8}, []float64{.62, .38}, 61)

	for _, open := range []uint32{8, 60} {
		d = seatTestApp(t, []uint32{60, 8}, []float64{.62, .38}, open)
		park(d)
		d.h.wins[60].folded = true
		d.pass(40)
		d.fuseSwitch(d.f.slotOf(open))
		d.pass(40)
		d.hudText = ""
		d.back(60, true)
		d.pass(60)
		d.row([]uint32{60, 8}, []float64{.62, .38}, 60)
	}
}

// 登录窗口够大、大小固定，那一格先跟了它：横排摆不成，不提示，照样单独一扇；登录完换出主窗口再拼回去。
func TestFuseSeatLoginInSlot(t *testing.T) {
	d := seatTestApp(t, []uint32{60, 8}, []float64{.62, .38}, 60)
	d.h.wins[60].folded = true
	d.h.add(heirWin(12, "登录", macos.Rect{X: 500, Y: 200, W: 420, H: 300}))
	d.h.wins[12].fixed = true
	d.pass(60)
	if d.s.ID != 12 || d.f.split != nil || d.f.cur != d.s || d.hudText != "" {
		t.Fatalf("前提：那一格跟了登录窗口，单独一扇，不提示：%d 横排 %v %q", d.s.ID, d.f.split, d.hudText)
	}
	d.h.calls = nil
	d.pass(50)
	if slices.Contains(d.h.calls, "set") || slices.Contains(d.h.calls, "raise") {
		t.Fatalf("拼过一次没成，不反复试：%v", d.h.calls)
	}
	d.h.wins[12].folded = true
	d.back(60, true)
	d.pass(60)
	d.row([]uint32{60, 8}, []float64{.62, .38}, 60)
}

// 微信刚登录完忙着载入、一时不答复：过一会儿再拼。一直不答复的试几次就算了，不提示。
func TestFuseSeatBusy(t *testing.T) {
	d := seatTestApp(t, []uint32{60, 8}, []float64{.62, .38}, 60)
	d.logout()
	d.h.wins[12].folded = true
	d.back(60, true)
	d.h.wins[60].busy = 6
	d.pass(15)
	if d.f.split != nil {
		t.Fatal("前提：头一次没拼成")
	}
	d.pass(60)
	d.row([]uint32{60, 8}, []float64{.62, .38}, 60)

	d = seatTestApp(t, []uint32{60, 8}, []float64{.62, .38}, 60)
	d.logout()
	d.h.wins[12].folded = true
	d.back(60, true)
	d.h.wins[60].busy = 1 << 30
	d.pass(300)
	if d.f.split != nil || d.hudText != "" || d.s.seat == nil || d.s.seat.busy != fuseSeatTries {
		t.Fatalf("试几次就算了，不提示：横排 %v %q %+v", d.f.split, d.hudText, d.s.seat)
	}
	d.h.calls = nil
	d.pass(100)
	if slices.Contains(d.h.calls, "raise") || slices.Contains(d.h.calls, "set") {
		t.Fatalf("不再试了：%v", d.h.calls)
	}
}

// 会议应用在横排里：开会时收起主界面、换出会议窗口，散会后会议窗口关掉、主界面再露出来。两次都留在原来那一侧。
func TestFuseSeatMeeting(t *testing.T) {
	for _, later := range []int{0, 2, 20} { // 主界面当场回来、差一点、过两秒才回来
		d := seatTestApp(t, []uint32{60, 8}, []float64{.62, .38}, 60)
		d.h.wins[60].folded = true
		d.h.add(heirWin(70, "会议", macos.Rect{X: 300, Y: 120, W: 900, H: 600}))
		d.pass(60)
		d.row([]uint32{70, 8}, []float64{.62, .38}, 70)
		delete(d.h.wins, 70)
		d.pass(later)
		d.back(60, true)
		d.pass(60)
		d.row([]uint32{60, 8}, []float64{.62, .38}, 60)
	}
}
