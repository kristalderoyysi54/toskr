package main

import (
	"encoding/json"
	"os"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/egoist/mygo"
	"github.com/egoist/mygo/ui"

	"github.com/toskr/native/internal/macos"
	"github.com/toskr/native/internal/store"
)

// fuseAddWin：屏上多一个别的应用的窗口（排在最上面），并把那个应用设成发送目标。
func fuseAddWin(a *app, h *fakeFuseHost, id uint32, pid int32, name string, fr macos.Rect) {
	bundle := "com.example." + strings.ToLower(name)
	h.add(macos.Win{ID: id, PID: pid, App: name, Bundle: bundle, Title: name + " 的窗口", Frame: fr})
	a.target = macos.FrontApp{PID: pid, BundleID: bundle, Name: name}
}

func fuseIDs(f *fusion) []uint32 {
	var ids []uint32
	for _, s := range f.slots {
		ids = append(ids, s.ID)
	}
	return ids
}

func fuseListed(t *testing.T) []uint32 {
	t.Helper()
	var ids []uint32
	for _, d := range loadFuseRestore(fuseRestorePath()) {
		ids = append(ids, d.ID)
	}
	slices.Sort(ids)
	return ids
}

var (
	fuseWinB = macos.Rect{X: 300, Y: 200, W: 700, H: 500}
	fuseWinC = macos.Rect{X: 40, Y: 400, W: 640, H: 420}
)

// 再摆进一个窗口：叠在舞台同一个位置，成为当前窗口；先记进恢复清单再挪；已经在里面的不重复；放满了不再收。
func TestFuseJoin(t *testing.T) {
	a, _, h, _ := fuseTestApp(t)
	a.fuseEnterTarget()
	f := a.fuse
	if cmdLabel(a, "fusion") != "退出融合" || cmdLabel(a, "fusion-add") != "融合：加入当前应用的窗口" || !cmdHas(a, "融合：移除当前窗口") {
		t.Fatalf("融合开着时的命令不对：%v", cmdLabels(a.commandItems("融合")))
	}
	fuseAddWin(a, h, 8, 43, "Ghostty", fuseWinB)
	var listedAtSet []uint32
	h.beforeSet = func() { listedAtSet = fuseListed(t) }
	a.fuseEnterTarget()
	if got := fuseIDs(f); !slices.Equal(got, []uint32{7, 8}) || f.cur.ID != 8 {
		t.Fatalf("应有两个窗口、当前是新加的：%v 当前 %d", got, f.cur.ID)
	}
	if !slices.Equal(listedAtSet, []uint32{7, 8}) {
		t.Fatalf("挪新窗口之前恢复清单里应已有它和原来的：%v", listedAtSet)
	}
	if h.wins[8].win.Frame != f.stage || f.cur.Origin != fuseWinB {
		t.Fatalf("新窗口应叠在舞台 %+v、原位记进融合前的：实际 %+v origin %+v", f.stage, h.wins[8].win.Frame, f.cur.Origin)
	}
	if h.order[0] != 8 || h.calls[len(h.calls)-1] != "raise" {
		t.Fatalf("新窗口应叫到最上面：顺序 %v 最后调用 %s", h.order, h.calls[len(h.calls)-1])
	}
	fuseTicks(a, 3)
	if f.cur.ID != 8 || a.fuse != f {
		t.Fatalf("几拍之后当前窗口应仍是新加的：%d", f.cur.ID)
	}
	// 同一个窗口再摆：只是换过去，不重复
	sets := len(h.calls)
	a.fuseEnterTarget()
	if len(f.slots) != 2 || a.hudKind != "info" || !strings.Contains(a.hudText, "已经在融合里") {
		t.Fatalf("已经在里面的窗口不应重复：%v hud=%s/%s", fuseIDs(f), a.hudKind, a.hudText)
	}
	if slices.Contains(h.calls[sets:], "set") {
		t.Fatalf("已经在里面的窗口不应再挪：%v", h.calls[sets:])
	}
	// 同一个应用的另一个窗口：摆进没在里面的那个
	h.add(macos.Win{ID: 9, PID: 43, App: "Ghostty", Bundle: "com.example.ghostty", Title: "第二个", Frame: fuseWinC})
	a.fuseEnterTarget()
	if got := fuseIDs(f); !slices.Equal(got, []uint32{7, 8, 9}) || f.cur.ID != 9 {
		t.Fatalf("应摆进同一个应用里还没在融合的那个窗口：%v 当前 %d", got, f.cur.ID)
	}
	// 放满
	for id := uint32(20); len(f.slots) < fuseMaxSlots; id++ {
		fuseAddWin(a, h, id, int32(id), "App"+string(rune('A'+id-20)), fuseWinC)
		a.fuseEnterTarget()
	}
	fuseAddWin(a, h, 60, 60, "Late", fuseWinC)
	a.fuseEnterTarget()
	if len(f.slots) != fuseMaxSlots || a.hudKind != "warn" || h.wins[60].win.Frame != fuseWinC {
		t.Fatalf("放满之后不应再收：%d 个 hud=%s 窗口=%+v", len(f.slots), a.hudKind, h.wins[60].win.Frame)
	}
	if got := fuseListed(t); len(got) != fuseMaxSlots || slices.Contains(got, 60) {
		t.Fatalf("没收进来的窗口不应留在恢复清单里：%v", got)
	}
}

// 换当前窗口：轨道上点图标把它叫到最上面，洞里先盖一层再撤；用 ⌘Tab 换过去的也认；叫不上来时过了等待期按实际的叠放认，盖板照样撤。
func TestFuseSwitch(t *testing.T) {
	a, _, h, now := fuseTestApp(t)
	h.tintOK, h.tint = true, ui.RGB(0x19, 0x19, 0x19)
	a.fuseEnterTarget()
	f := a.fuse
	fuseTicks(a, fuseSettleTicks+2) // 等它摆好后的那次取色取完：没取完就被换下去的，下次轮到它还要取
	h.tint = ui.RGB(0x58, 0x9e, 0xe7)
	fuseAddWin(a, h, 8, 43, "Ghostty", fuseWinB)
	a.fuseEnterTarget()
	fuseTicks(a, fuseSettleTicks+2)
	tints := h.tints
	fr := ui.NewTester(a.fuseFrameView, 900, 560)
	settled(fr, false)
	if got := pxAt(fr, 900, 22, 300); !fuseColorNear(got, ui.RGB(0x58, 0x9e, 0xe7), 2) {
		t.Fatalf("外框应是当前窗口（Ghostty）的颜色：%v", got)
	}
	var jobs []func() // 置前在后台做：先看盖板画出来，再让它做完
	fuseAsync = func(fn func()) { jobs = append(jobs, fn) }
	if err := fr.Click("Cursor · 空闲"); err != nil {
		t.Fatal(err)
	}
	jobs[0]() // 点击本身
	fr.Frame()
	if f.cur.ID != 7 || len(jobs) != 2 || !f.cover {
		t.Fatalf("点轨道上的 Cursor 应换过去并盖上盖板：当前 %d cover=%v", f.cur.ID, f.cover)
	}
	fr.Advance(fuseVeilIn.Duration + 20*time.Millisecond)
	fr.Frame()
	if got := pxAt(fr, 900, 450, 280); got.A < 200 {
		t.Fatalf("换的那一下洞里应盖着外框的颜色：%v", got)
	}
	fuseAsync = func(fn func()) { fn() }
	jobs[1]()
	if h.order[0] != 7 || f.cover || f.want == nil {
		t.Fatalf("新窗口到了最上面：盖板当场撤，不等下一拍（want 留给下一拍清）：顺序 %v cover=%v", h.order, f.cover)
	}
	a.fuseTick()
	if f.cover || f.want != nil || f.cur.ID != 7 {
		t.Fatalf("新窗口到了最上面，盖板应撤：cover=%v want=%v 当前 %d", f.cover, f.want != nil, f.cur.ID)
	}
	settled(fr, false)
	if got := pxAt(fr, 900, 450, 280); got.A != 0 {
		t.Fatalf("盖板撤掉后舞台应仍是洞：%v", got)
	}
	if got := pxAt(fr, 900, 22, 300); !fuseColorNear(got, ui.RGB(0x19, 0x19, 0x19), 2) {
		t.Fatalf("外框应换成 Cursor 记着的颜色：%v", got)
	}
	fuseTicks(a, 30)
	if h.tints != tints {
		t.Fatalf("换应用不应为此取图（颜色按窗口记着）：多取了 %d 次", h.tints-tints)
	}
	// 用 ⌘Tab 换到 Ghostty：它到了最上面，认它；不盖盖板
	_ = h.Raise(8)
	a.fuseTick()
	if f.cur.ID != 8 || f.cover {
		t.Fatalf("另一个停靠的窗口到了最上面应认它：当前 %d cover=%v", f.cur.ID, f.cover)
	}
	// 叫不上来：等待期内不来回跳，过了等待期按实际的认，盖板撤掉
	h.noRaise = true
	a.fuseSwitch(f.slots[0])
	fuseTicks(a, 3)
	if f.cur.ID != 7 || !f.cover {
		t.Fatalf("等待期内应先按要换的算：当前 %d cover=%v", f.cur.ID, f.cover)
	}
	*now = now.Add(fuseWantGrace + 50*time.Millisecond)
	a.fuseTick()
	if f.cur.ID != 8 || f.cover || f.want != nil {
		t.Fatalf("叫不上来时应按实际的叠放认、盖板撤掉：当前 %d cover=%v", f.cur.ID, f.cover)
	}
	// 换了桌面时盖板也撤
	h.noRaise = false
	a.fuseSwitch(f.slots[0])
	f.frameID = 999 // 外框不在屏上
	a.fuseTick()
	if f.cover || f.want != nil {
		t.Fatalf("外框不在屏上时盖板应撤：cover=%v", f.cover)
	}
}

// 颜色按窗口记着：系统换了深浅色，当前窗口重取，其余的记成过期、轮到它们在最上面时才取。
func TestFuseTintPerSlot(t *testing.T) {
	a, _, h, _ := fuseTestApp(t)
	sysDark := false
	fuseSysDark = func() bool { return sysDark }
	h.tintOK, h.tint = true, ui.RGB(0xf2, 0xef, 0xe7)
	a.fuseEnterTarget()
	f := a.fuse
	fuseAddWin(a, h, 8, 43, "Ghostty", fuseWinB)
	a.fuseEnterTarget()
	fuseTicks(a, fuseSettleTicks+2)
	base := h.tints
	sysDark = true
	h.tint = ui.RGB(0x19, 0x19, 0x19)
	fuseTicks(a, fuseTintAfterTheme+1)
	if h.tints != base+1 || f.slots[1].tint != h.tint || !f.slots[0].stale || f.slots[0].tint == h.tint {
		t.Fatalf("系统换深浅色：当前窗口应重取、其余记成过期：取了 %d 次 stale=%v", h.tints-base, f.slots[0].stale)
	}
	a.fuseSwitch(f.slots[0])
	fuseTicks(a, fuseSwitchTicks+2)
	if h.tints != base+2 || f.slots[0].stale || f.slots[0].tint != h.tint {
		t.Fatalf("换到颜色过期的窗口应取一次：取了 %d 次 stale=%v", h.tints-base, f.slots[0].stale)
	}
	a.fuseSwitch(f.slots[1])
	fuseTicks(a, 30)
	if h.tints != base+2 {
		t.Fatalf("换到颜色没过期的窗口不应取：取了 %d 次", h.tints-base)
	}
}

// 分离：当前窗口放回原位，下一个顶上来；最后一个分走就退出融合。窗口自己关了 / 藏了只走它一个。
func TestFuseDetach(t *testing.T) {
	a, _, h, _ := fuseTestApp(t)
	a.fuseEnterTarget()
	f := a.fuse
	fuseAddWin(a, h, 8, 43, "Ghostty", fuseWinB)
	a.fuseEnterTarget()
	fuseAddWin(a, h, 9, 44, "Linear", fuseWinC)
	a.fuseEnterTarget()
	fuseTicks(a, 4)
	stage := f.stage
	a.fuseDetachCur()
	if got := fuseIDs(f); a.fuse != f || !slices.Equal(got, []uint32{7, 8}) || f.cur.ID != 8 {
		t.Fatalf("分离当前窗口后应剩两个、下一个顶上：%v 当前 %d", got, f.cur.ID)
	}
	if h.wins[9].win.Frame != fuseWinC || h.order[0] != 8 {
		t.Fatalf("分出去的窗口应回原位、下一个叫到最上面：%+v 顺序 %v", h.wins[9].win.Frame, h.order)
	}
	if got := fuseListed(t); !slices.Equal(got, []uint32{7, 8}) || a.fuseGiving || len(a.fuseOwed) != 0 {
		t.Fatalf("放回之后恢复清单里只剩还在融合的：%v giving=%v owed=%d", got, a.fuseGiving, len(a.fuseOwed))
	}
	if h.wins[7].win.Frame != stage || h.wins[8].win.Frame != stage {
		t.Fatalf("其余窗口应留在舞台：%+v %+v", h.wins[7].win.Frame, h.wins[8].win.Frame)
	}
	// 非当前的窗口被关掉：只走它一个，不替用户换前台
	raises := len(h.calls)
	delete(h.wins, 7)
	fuseTicks(a, fuseLostTicks+1)
	if got := fuseIDs(f); a.fuse != f || !slices.Equal(got, []uint32{8}) || slices.Contains(h.calls[raises:], "raise") {
		t.Fatalf("关掉的窗口应只从融合里走掉：%v 调用 %v", got, h.calls[raises:])
	}
	if got := fuseListed(t); !slices.Equal(got, []uint32{8}) {
		t.Fatalf("恢复清单应去掉关了的窗口：%v", got)
	}
	// 右键移除最后一个窗口也会退出融合。
	fr := ui.NewTester(a.fuseFrameView, 900, 560)
	fr.Frame()
	fr.Frame()
	if err := fr.RightClick("Ghostty · 空闲"); err != nil {
		t.Fatal(err)
	}
	if err := fr.ChooseMenuItem("移除"); err != nil {
		t.Fatal(err)
	}
	fr.Frame()
	if a.fuse != nil || h.wins[8].win.Frame != fuseWinB {
		t.Fatalf("最后一个窗口分走应退出融合并放回原位：fuse=%v 窗口=%+v", a.fuse != nil, h.wins[8].win.Frame)
	}
	if _, err := os.Stat(fuseRestorePath()); !os.IsNotExist(err) {
		t.Fatalf("都放回后恢复清单应删掉：%v", err)
	}
}

// 分出去的窗口没放回原位：留在恢复清单里；再把它摆进来时原位还是当初记的，不是它现在停着的地方。
func TestFuseDetachOwed(t *testing.T) {
	a, _, h, _ := fuseTestApp(t)
	a.fuseEnterTarget()
	f := a.fuse
	fuseAddWin(a, h, 8, 43, "Ghostty", fuseWinB)
	a.fuseEnterTarget()
	h.wins[8].busy = 2 * fuseGiveBackTries // 应用一直没答复
	a.fuseDetachCur()
	if len(a.fuseOwed) != 1 || a.fuseOwed[0].ID != 8 || a.hudKind != "warn" || a.fuseGiving {
		t.Fatalf("没放回的窗口应记着并告诉用户：owed=%v hud=%s giving=%v", a.fuseOwed, a.hudKind, a.fuseGiving)
	}
	if got := fuseListed(t); !slices.Equal(got, []uint32{7, 8}) {
		t.Fatalf("没放回的窗口应留在恢复清单里：%v", got)
	}
	h.wins[8].busy = 0
	a.fuseEnterTarget() // 目标还是 Ghostty：再摆进来
	if got := fuseIDs(f); !slices.Equal(got, []uint32{7, 8}) || f.cur.Origin != fuseWinB || len(a.fuseOwed) != 0 {
		t.Fatalf("再摆进来时原位应仍是当初记的 %+v：%v origin %+v owed=%d", fuseWinB, got, f.cur.Origin, len(a.fuseOwed))
	}
	a.fuseExit("测试")
	if h.wins[8].win.Frame != fuseWinB || h.wins[7].win.Frame != fuseTestOrigin {
		t.Fatalf("退出后都应回到各自的原位：%+v %+v", h.wins[7].win.Frame, h.wins[8].win.Frame)
	}
}

// 退出 / 退出应用：所有窗口各回各的原位；退出应用时没放回的留在清单里。
func TestFuseExitAll(t *testing.T) {
	a, _, h, _ := fuseTestApp(t)
	a.fuseEnterTarget()
	fuseAddWin(a, h, 8, 43, "Ghostty", fuseWinB)
	a.fuseEnterTarget()
	fuseAddWin(a, h, 9, 44, "Linear", fuseWinC)
	a.fuseEnterTarget()
	a.fuseExit("测试")
	if a.fuse != nil || h.wins[7].win.Frame != fuseTestOrigin || h.wins[8].win.Frame != fuseWinB || h.wins[9].win.Frame != fuseWinC {
		t.Fatalf("退出后三个窗口都应回原位：%+v %+v %+v", h.wins[7].win.Frame, h.wins[8].win.Frame, h.wins[9].win.Frame)
	}
	if _, err := os.Stat(fuseRestorePath()); !os.IsNotExist(err) || a.fuseGiving {
		t.Fatalf("都放回后清单应删掉：%v giving=%v", err, a.fuseGiving)
	}
	// 退出应用：只试一次；卡住的那个留在清单里
	a.target = macos.FrontApp{PID: 42, BundleID: "com.example.cursor", Name: "Cursor"}
	a.fuseEnterTarget()
	a.target = macos.FrontApp{PID: 43, BundleID: "com.example.ghostty", Name: "Ghostty"}
	a.fuseEnterTarget()
	h.wins[8].busy = 1
	a.fuseQuit()
	if h.wins[7].win.Frame != fuseTestOrigin {
		t.Fatalf("退出应用时答复的窗口应回原位：%+v", h.wins[7].win.Frame)
	}
	if got := fuseListed(t); !slices.Equal(got, []uint32{8}) {
		t.Fatalf("退出应用时没放回的应留在清单里：%v", got)
	}
}

// 每一次挪别人的窗口之前，恢复清单里都有融合里的全部窗口和正要挪的那个。
func TestFuseRestoreCoversEveryMove(t *testing.T) {
	a, _, h, _ := fuseTestApp(t)
	bad := ""
	h.beforeSet = func() {
		if a.fuse == nil {
			return
		}
		listed := fuseListed(t)
		for _, s := range a.fuse.slots {
			if !slices.Contains(listed, s.ID) && bad == "" {
				bad = "挪窗口时清单里缺 " + s.Bundle
			}
		}
	}
	a.fuseEnterTarget()
	fuseAddWin(a, h, 8, 43, "Ghostty", fuseWinB)
	a.fuseEnterTarget()
	fuseAddWin(a, h, 9, 44, "Linear", fuseWinC)
	a.fuseEnterTarget()
	h.wins[9].win.Frame.X += 120 // 拖着当前窗口走，停稳后其余的跟到新舞台
	fuseTicks(a, fuseStillTicks+3)
	a.fuseDetachCur()
	fuseTicks(a, 3)
	a.fuseExit("测试")
	if bad != "" {
		t.Fatal(bad)
	}
}

// 融合里有几个窗口时拖边缩放当前窗口（位置和大小都变）：途中外框淡出不追、其余窗口留在原处（底板盖着，不露出来；
// 真窗口里 fuseWatch 让它们跟着走，无头测试里没有那条线程）；
// 松手停稳后外框围住当前窗口，其余窗口摆到同一处，底板等它们到了才过去。
func TestFuseOthersFollow(t *testing.T) {
	a, _, h, _ := fuseTestApp(t)
	a.fuseEnterTarget()
	f := a.fuse
	fuseAddWin(a, h, 8, 43, "Ghostty", fuseWinB)
	a.fuseEnterTarget()
	fuseTicks(a, fuseStillTicks+2)
	stage := f.stage
	down := true
	fuseMouseDown = func() bool { return down }
	w := h.wins[8]
	w.win.Frame.X, w.win.Frame.Y = w.win.Frame.X+100, w.win.Frame.Y+60
	w.win.Frame.W, w.win.Frame.H = 800, 520
	fuseTicks(a, fuseStillTicks+2)
	if !f.adrift || f.stage != stage {
		t.Fatalf("还按着鼠标时外框淡出着、不追：adrift=%v 舞台 %+v", f.adrift, f.stage)
	}
	if h.wins[7].win.Frame != stage {
		t.Fatalf("还按着鼠标时其余窗口留在原处：%+v", h.wins[7].win.Frame)
	}
	down = false
	fuseTicks(a, 2)
	if f.adrift || f.matLag || f.stage != w.win.Frame || h.wins[7].win.Frame != f.stage {
		t.Fatalf("停稳后外框应围住当前窗口、其余窗口摆到同一处：adrift=%v matLag=%v 舞台 %+v 当前 %+v 其余 %+v",
			f.adrift, f.matLag, f.stage, w.win.Frame, h.wins[7].win.Frame)
	}
}

// 拖进来的新窗口摆上舞台后，应用又把它挪回松手的地方（自己处理标题栏拖动的应用，松手后补一次位置，日志 12-15 13:13 Codex）：
// 停稳后请它回舞台，外框和其余窗口不跟过去——整体位置以当前融合为准（用户 2026-12-15）。
func TestFuseJoinKeepsFramePosition(t *testing.T) {
	a, _, h, _ := fuseTestApp(t)
	a.fuseEnterTarget()
	f := a.fuse
	fuseTicks(a, fuseSettleTicks)
	frame, stage := f.frame, f.stage
	drop := macos.Rect{X: stage.X + 400, Y: stage.Y + 300, W: fuseWinB.W, H: fuseWinB.H}
	fuseAddWin(a, h, 8, 43, "Ghostty", drop)
	a.fuseEnterTarget()
	if f.cur == nil || f.cur.ID != 8 || h.wins[8].win.Frame != stage {
		t.Fatalf("新窗口应摆上舞台、成为当前窗口：cur=%v 窗口 %+v", f.cur, h.wins[8].win.Frame)
	}
	h.wins[8].win.Frame = macos.Rect{X: drop.X, Y: drop.Y, W: stage.W, H: stage.H} // 应用把它挪回松手处
	fuseTicks(a, fuseStillTicks+6)
	if f.frame != frame || f.stage != stage || h.wins[8].win.Frame != stage || h.wins[7].win.Frame != stage {
		t.Fatalf("外框留在原处、新窗口回到舞台：外框 %+v → %+v 新窗口 %+v 其余 %+v", frame, f.frame, h.wins[8].win.Frame, h.wins[7].win.Frame)
	}
}

// 几个窗口时按着标题栏拖当前窗口（大小没变）：外框跟着走、不淡出；松手停稳后其余窗口摆到新舞台。
func TestFuseTowWithOthers(t *testing.T) {
	a, _, h, _ := fuseTestApp(t)
	a.fuseEnterTarget()
	f := a.fuse
	fuseAddWin(a, h, 8, 43, "Ghostty", fuseWinB)
	a.fuseEnterTarget()
	fuseTicks(a, fuseStillTicks+2)
	down := true
	fuseMouseDown = func() bool { return down }
	w := h.wins[8]
	for i := 0; i < 3; i++ {
		w.win.Frame.X, w.win.Frame.Y = w.win.Frame.X+50, w.win.Frame.Y+20
		a.fuseTick()
		if f.adrift || f.parked || f.stage != w.win.Frame {
			t.Fatalf("第 %d 拍外框跟着走、不淡出：adrift=%v parked=%v 舞台 %+v 当前 %+v", i, f.adrift, f.parked, f.stage, w.win.Frame)
		}
	}
	down = false
	fuseTicks(a, fuseStillTicks+2)
	if f.tow.on || f.matLag || f.stage != w.win.Frame || h.wins[7].win.Frame != f.stage {
		t.Fatalf("停稳后其余窗口摆到新舞台：tow=%v matLag=%v 舞台 %+v 其余 %+v", f.tow.on, f.matLag, f.stage, h.wins[7].win.Frame)
	}
}

// 轨道上的「+」：菜单列出还没在融合里的窗口，选一个就加进来；都在里面时只有一条不可选的说明；放满时没有「+」。
func TestFuseRailAdd(t *testing.T) {
	a, _, h, now := fuseTestApp(t)
	a.fuseEnterTarget()
	f := a.fuse
	fuseAddWin(a, h, 8, 43, "Ghostty", fuseWinB)
	fuseAddWin(a, h, 9, 44, "Notes", fuseWinB)
	tt := ui.NewTester(a.fuseFrameView, 900, 560)
	tt.Frame()
	open := func() []string {
		t.Helper()
		if err := tt.RightClick("加入窗口"); err != nil {
			t.Fatal(err)
		}
		tt.Frame()
		return tt.Menu()
	}
	// 没提前列过：按窗口服务器的叠放现凑，只有应用名
	if got := open(); !slices.Equal(got, []string{"Notes", "Ghostty"}) {
		t.Fatalf("菜单应列出两个还没加入的窗口（自顶向下）：%v", got)
	}
	if err := tt.ChooseMenuItem("Ghostty"); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	if !slices.Equal(fuseIDs(f), []uint32{7, 8}) || f.cur.ID != 8 {
		t.Fatalf("选了 Ghostty 应加进融合并成为当前窗口：%v 当前=%d", fuseIDs(f), f.cur.ID)
	}
	// 提前列过（光标到了「+」上）：用列好的那份，已经加进来的不再出现
	*now = now.Add(time.Minute)
	a.fuseScout()
	if len(f.cands) != 1 || f.cands[0].id != 9 || f.cands[0].title == "" {
		t.Fatalf("提前列到的应只有还没加入的 Notes，带标题：%+v", f.cands)
	}
	if got := open(); !slices.Equal(got, []string{"Notes"}) {
		t.Fatalf("菜单里只剩 Notes：%v", got)
	}
	if err := tt.ChooseMenuItem("Notes"); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	if !slices.Equal(fuseIDs(f), []uint32{7, 8, 9}) {
		t.Fatalf("选了 Notes 应加进融合：%v", fuseIDs(f))
	}
	*now = now.Add(time.Minute)
	if got := open(); !slices.Equal(got, []string{"没有可以加入的窗口"}) {
		t.Fatalf("都在融合里了：菜单只有一条说明：%v", got)
	}
	tt.CloseMenu()
	for i := range fuseMaxSlots - 3 {
		fuseAddWin(a, h, uint32(20+i), int32(60+i), "App"+strconv.Itoa(i), fuseWinB)
		a.fuseEnterTarget()
	}
	tt.Frame()
	if len(f.slots) != fuseMaxSlots {
		t.Fatalf("测试前提：应放满 %d 个，现有 %d", fuseMaxSlots, len(f.slots))
	}
	if tt.Click("加入窗口") == nil {
		t.Fatal("放满时不应有「+」")
	}
}

// 拖进来（没开融合）：别的应用的窗口拖到面板上停一下再松手 = 开融合，原位是按下时的位置；路过、没到面板、只是缩放都不算。
func TestFuseDragIn(t *testing.T) {
	a, _, h, _ := fuseTestApp(t)
	zone := mygo.Rectangle{X: 1100, Y: 100, Width: 380, Height: 700}
	fuseDropZone = func(*app) (mygo.Rectangle, bool) { return zone, true }
	down := false
	fuseMouseDown = func() bool { return down }
	at := func(x, y int) { fuseCursor = func() mygo.Point { return mygo.Point{X: x, Y: y} } }
	w := h.wins[7]
	drag := func(dx, dy float64) { w.win.Frame.X, w.win.Frame.Y = w.win.Frame.X+dx, w.win.Frame.Y+dy }
	reset := func() {
		down = false
		a.fuseDragTick()
		w.win.Frame = fuseTestOrigin
		at(-5000, -5000)
	}

	// 没到面板就松手
	down = true
	a.fuseDragTick()
	drag(80, 20)
	a.fuseDragTick()
	if a.fdrag.id != 7 || a.fdrag.over() {
		t.Fatalf("应认出被拖着的窗口、还没到落点：id=%d over=%v", a.fdrag.id, a.fdrag.over())
	}
	reset()
	if a.fuse != nil {
		t.Fatal("没拖到面板上不应开融合")
	}
	// 路过面板（只停了一拍）
	down = true
	a.fuseDragTick()
	drag(300, 0)
	at(zone.X+50, zone.Y+50)
	a.fuseDragTick()
	if !a.fdrag.over() {
		t.Fatal("光标到了面板上应出提示")
	}
	reset()
	if a.fuse != nil {
		t.Fatal("在面板上没停够不应开融合")
	}
	// 缩放窗口（大小变了）不算拖动
	down = true
	a.fuseDragTick()
	w.win.Frame.X, w.win.Frame.W = w.win.Frame.X-60, w.win.Frame.W+60
	at(zone.X+50, zone.Y+50)
	fuseTicks0 := func(n int) {
		for range n {
			a.fuseDragTick()
		}
	}
	fuseTicks0(4)
	if a.fdrag.id != 0 {
		t.Fatal("缩放窗口不应当成拖动")
	}
	reset()
	// 拖到面板上停够再松手
	down = true
	a.fuseDragTick()
	drag(400, 30)
	a.fuseDragTick()
	at(zone.X+50, zone.Y+50)
	fuseTicks0(fuseDropTicks)
	drag(60, 10)
	down = false
	a.fuseDragTick()
	f := a.fuse
	if f == nil || f.cur.ID != 7 {
		t.Fatal("拖到面板上松手应开融合")
	}
	if f.cur.Origin != fuseTestOrigin || h.wins[7].win.Frame != f.stage {
		t.Fatalf("原位应是按下时的位置 %+v：origin %+v 窗口 %+v", fuseTestOrigin, f.cur.Origin, h.wins[7].win.Frame)
	}
	if a.fdrag.id != 0 || a.fdrag.down {
		t.Fatalf("松手后拖动状态应清掉：%+v", a.fdrag)
	}
	a.fuseExit("测试")
	if h.wins[7].win.Frame != fuseTestOrigin {
		t.Fatalf("退出后应回到开始拖的地方：%+v", h.wins[7].win.Frame)
	}
	// 没有落点（面板不在屏上）时按下：这次不管
	fuseDropZone = func(*app) (mygo.Rectangle, bool) { return mygo.Rectangle{}, false }
	down = true
	a.fuseDragTick()
	drag(400, 30)
	fuseTicks0(3)
	if a.fdrag.snap != nil || a.fdrag.id != 0 {
		t.Fatal("没有落点时不应查窗口")
	}
	reset()
}

// 前台是别的应用时，右侧落点仍可用，但置顶侧脊要一直让开，按着鼠标不展开；
// 拖着融合里的当前窗口走不算拖进来。
func TestFuseDragInWhileFused(t *testing.T) {
	a, _, h, _ := fuseTestApp(t)
	sys := &frontSys{front: macos.FrontApp{PID: 42}}
	a.sys = sys
	a.fuseEnterTarget()
	f := a.fuse
	h.add(macos.Win{ID: 8, PID: 43, App: "Ghostty", Bundle: "com.example.ghostty", Title: "终端", Frame: fuseWinB})
	sys.front.PID = 43
	fuseTicks(a, fuseApartTicks+1)
	if !f.parked {
		t.Fatal("前台是别的应用时侧脊应让开")
	}
	down := true
	fuseMouseDown = func() bool { return down }
	tick := func() { a.fuseDragTick(); a.fuseTick() }
	tick()
	h.wins[8].win.Frame.X += 200
	tick()
	if a.fdrag.id != 8 || !f.parked {
		t.Fatalf("认出有窗口被拖着，置顶侧脊应继续让开：id=%d parked=%v", a.fdrag.id, f.parked)
	}
	slot := a.fusePanelBounds()
	fuseCursor = func() mygo.Point { return mygo.Point{X: slot.X + 20, Y: slot.Y + 200} }
	for range fuseDropTicks + 2 {
		tick()
	}
	if f.open || !f.parked || !a.fdrag.over() {
		t.Fatal("右侧命中落点，置顶侧脊仍应让开")
	}
	down = false
	tick()
	if got := fuseIDs(f); !slices.Equal(got, []uint32{7, 8}) || f.cur.ID != 8 || f.cur.Origin != fuseWinB {
		t.Fatalf("拖到侧脊上松手应加进融合、原位是按下时的位置：%v origin %+v", got, f.cur.Origin)
	}
	if f.parked {
		t.Fatal("拖入成功后应恢复侧脊")
	}
	// 拖着融合里的当前窗口：不是拖进来
	fuseCursor = func() mygo.Point { return mygo.Point{X: -5000, Y: -5000} }
	down = true
	tick()
	h.wins[8].win.Frame.X -= 90
	tick()
	if a.fdrag.id != 0 {
		t.Fatalf("拖融合里的窗口不应当成拖进来：%d", a.fdrag.id)
	}
	down = false
	tick()
}

// 同一应用的另一个窗口也不能被侧脊盖住。左右落点独立计时，不能跨桌面或拖进不可见的槽位。
func TestFuseDragEdges(t *testing.T) {
	for _, tc := range []struct {
		name                         string
		open, offScreen, changeSpace bool
		cross, releaseRight, leave   bool
		join                         bool
	}{
		{name: "左轨", join: true},
		{name: "展开面板", open: true, join: true},
		{name: "横跨两侧", cross: true},
		{name: "松手换边", releaseRight: true},
		{name: "移开取消", leave: true},
		{name: "换桌面", changeSpace: true},
		{name: "右侧出屏", offScreen: true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			a, _, h, _ := fuseTestApp(t)
			a.sys = &frontSys{front: macos.FrontApp{PID: 42}}
			a.fuseEnterTarget()
			f := a.fuse
			h.add(macos.Win{ID: 8, PID: 42, App: "Cursor", Bundle: "com.example.cursor", Frame: fuseWinB})
			a.fuseSetOpen(tc.open)
			z := a.fusePanelBounds()
			left := mygo.Point{X: f.frame.X + fuseRailW/2, Y: z.Y + 50}
			right := mygo.Point{X: z.X + z.Width/2, Y: left.Y}
			down, pos := true, left
			fuseMouseDown = func() bool { return down }
			fuseCursor = func() mygo.Point { return pos }
			tick := func() { a.fuseDragTick(); a.fuseTick() }
			if tc.open {
				pos = right
			}
			if tc.offScreen {
				screen := fuseTestScreen
				screen.Width = z.X + 4
				fuseDisplays = func() []mygo.Rectangle { return []mygo.Rectangle{screen} }
				pos = mygo.Point{X: z.X + 1, Y: right.Y}
			}
			tick()
			h.wins[8].win.Frame.X += 50
			tick()
			if !f.open && !f.parked {
				t.Fatal("拖同一应用的另一个窗口，置顶侧脊也应让开")
			}
			if tc.cross {
				pos = right
			}
			tick()
			switch {
			case tc.releaseRight:
				pos = right
			case tc.leave:
				pos.X = f.frame.X + f.frame.Width/2
			case tc.changeSpace:
				f.frameID = 99 // 松开的一拍外框消失，监督循环尚未更新
			}
			down = false
			tick()
			if got := f.has(8); got != tc.join {
				t.Fatalf("加入窗口=%v，预期=%v", got, tc.join)
			}
			if tc.leave && f.parked {
				t.Fatal("取消后应恢复侧脊")
			}
		})
	}
}

// 落点提示：没开融合时盖在面板上；融合开着、面板展开时文案换成「加入」。
func TestFuseDropHint(t *testing.T) {
	a, tt, _, _ := fuseTestApp(t, "一张卡")
	tt.Frame()
	if _, ok := tt.Find("松开融合"); ok {
		t.Fatal("没有窗口被拖着时不应有提示")
	}
	a.fdrag = fuseDrag{down: true, id: 9, hot: 1}
	tt.Frame()
	if !tt.HasText("稍停一下") || tt.HasText("松开融合") {
		t.Fatal("停留未满时不能提前提示松开")
	}
	a.fdrag.hot = fuseDropTicks
	tt.Frame()
	if _, ok := tt.Find("松开融合"); !ok {
		t.Fatal("窗口拖到面板上应出提示")
	}
	a.fdrag = fuseDrag{}
	a.fuseEnterTarget()
	a.fuseSetOpen(true)
	a.fdrag = fuseDrag{down: true, id: 9, hot: fuseDropTicks}
	op := ui.NewTester(a.panelView, 360, 880)
	op.Frame()
	op.Frame()
	if _, ok := op.Find("松开加入"); !ok {
		t.Fatal("融合开着时提示应是「加入」")
	}
}

// 截图目检：多个应用的轨道、换应用时的盖板、侧脊上的落点、面板上的落点提示，浅色 + 深色（TOSKR_SHOT_DIR）。
func TestFuseMultiShots(t *testing.T) {
	dir := os.Getenv("TOSKR_SHOT_DIR")
	if dir == "" {
		t.Skip("set TOSKR_SHOT_DIR")
	}
	shot := func(tt *ui.Tester, dark bool, name string) {
		settled(tt, dark)
		save(t, filepath.Join(dir, name+"-"+map[bool]string{false: "light", true: "dark"}[dark]+".png"), tt.Image())
	}
	for _, dark := range []bool{false, true} {
		a, panel, h, _ := fuseTestApp(t, "卡片 A", "卡片 B", "卡片 C")
		a.fdrag = fuseDrag{down: true, id: 9, hot: fuseDropTicks}
		shot(panel, dark, "fuse-drop-panel")
		a.fdrag = fuseDrag{}
		a.fuseEnterTarget()
		fuseAddWin(a, h, 8, 43, "Ghostty", fuseWinB)
		a.fuseEnterTarget()
		fuseAddWin(a, h, 9, 44, "Linear", fuseWinC)
		a.fuseEnterTarget()
		f := a.fuse
		for name, tint := range map[string]ui.Color{"appdark": ui.RGB(0x19, 0x19, 0x19), "applight": ui.RGB(0xf2, 0xef, 0xe7), "appblue": ui.RGB(0x58, 0x9e, 0xe7)} {
			f.cur.tint, f.cur.tinted = tint, true
			shot(ui.NewTester(a.fuseFrameView, 900, 560), dark, "fuse-rail-"+name)
			for state, side := range map[string]fuseDropSide{"drag": fuseDropNone, "left": fuseDropRail, "right": fuseDropPanel} {
				a.fdrag = fuseDrag{down: true, id: 20, side: side, hot: fuseDropTicks}
				shot(ui.NewTester(a.fuseFrameView, 900, 560), dark, "fuse-drop-"+state+"-"+name)
			}
			a.fdrag = fuseDrag{}
		}
		// 状态标记：第一个运行中、第二个有更新、第三个（当前）空闲
		f.agents = fuseAgents{sess: map[string]*fuseSess{"claude:s": {pid: 500, state: fuseRun}}, owner: map[int32]int32{500: 42}}
		f.agents.bind(f.slots)
		f.badges = map[int32]fuseBadge{43: {news: true}}
		for name, tint := range map[string]ui.Color{"appdark": ui.RGB(0x19, 0x19, 0x19), "applight": ui.RGB(0xf2, 0xef, 0xe7), "appblue": ui.RGB(0x58, 0x9e, 0xe7)} {
			f.cur.tint, f.cur.tinted = tint, true
			shot(ui.NewTester(a.fuseFrameView, 900, 560), dark, "fuse-status-"+name)
		}
		// 四条边颜色不一样的窗口：浏览器那种（上沿深色标签栏、工具栏下面是白页面）、编辑器那种（左侧栏深、右边浅、底部蓝色状态栏）、
		// 上沿是图片的
		dk, wh, bar, blue := ui.RGB(0x20, 0x21, 0x24), ui.RGB(0xff, 0xff, 0xff), ui.RGB(0x35, 0x36, 0x3a), ui.RGB(0x1f, 0x6f, 0xeb)
		var photo []fuseStop
		for i := range 12 {
			photo = append(photo, fuseStop{(float32(i) + 0.5) / 12, ui.RGB(uint8(40+i*17), uint8(90+(i%4)*30), uint8(200-i*12))})
		}
		for name, set := range map[string]fuseTints{
			"browser": {key: dk, edge: [4][]fuseStop{fuseEdgeLeft: {{0, bar}, {0.08, bar}, {0.14, wh}, {1, wh}}, fuseEdgeRight: {{0, bar}, {0.08, bar}, {0.14, wh}, {1, wh}}, fuseEdgeBottom: {{0, wh}}}},
			"editor":  {key: dk, edge: [4][]fuseStop{fuseEdgeRight: {{0, ui.RGB(0xf6, 0xf8, 0xfa)}}, fuseEdgeBottom: {{0, blue}}}},
			"photo":   {key: ui.RGB(0x60, 0x80, 0xa0), edge: [4][]fuseStop{fuseEdgeTop: photo, fuseEdgeLeft: {{0, dk}}, fuseEdgeRight: {{0, wh}}, fuseEdgeBottom: {{0, dk}, {0.4, dk}, {0.6, wh}, {1, wh}}}},
		} {
			f.cur.tint, f.cur.edge, f.cur.tinted = set.key, set.edge, true
			shot(ui.NewTester(a.fuseFrameView, 900, 560), dark, "fuse-graded-"+name)
			shot(ui.NewTester(a.panelView, fuseSpineW, 560-2*fusePad), dark, "fuse-graded-spine-"+name)
		}
		f.cur.edge, f.badges, f.agents = [4][]fuseStop{}, nil, fuseAgents{}
		f.cover = true
		shot(ui.NewTester(a.fuseFrameView, 900, 560), dark, "fuse-veil")
		f.cover = false
		a.fuseSetOpen(true)
		a.fdrag = fuseDrag{down: true, id: 20, app: "Alma", hot: fuseDropTicks}
		shot(ui.NewTester(a.panelView, 380, 700), dark, "fuse-drop-open")
		a.fdrag = fuseDrag{}
	}
}

// 换应用的快捷键：按轨道上的顺序换到下一个 / 上一个，到头绕回去；只有一个窗口时什么都不做。
func TestFuseStep(t *testing.T) {
	a, _, h, _ := fuseTestApp(t)
	a.fuseEnterTarget()
	f := a.fuse
	a.fuseNextApp()
	if f.cur.ID != 7 || f.cover {
		t.Fatalf("只有一个窗口：不换、不盖板 cur=%d cover=%v", f.cur.ID, f.cover)
	}
	fuseAddWin(a, h, 8, 43, "Ghostty", fuseWinB)
	a.fuseEnterTarget()
	fuseAddWin(a, h, 9, 44, "Notes", fuseWinB)
	a.fuseEnterTarget()
	fuseTicks(a, fuseStillTicks+2)
	var got []uint32
	for _, step := range []func(){a.fuseNextApp, a.fuseNextApp, a.fuseNextApp, a.fusePrevApp, a.fusePrevApp} {
		step()
		got = append(got, f.cur.ID)
		if h.order[0] != f.cur.ID {
			t.Fatalf("换过去的窗口应被叫到最上面：最上面是 %d，当前是 %d", h.order[0], f.cur.ID)
		}
		fuseTicks(a, 2)
	}
	if !slices.Equal(got, []uint32{7, 8, 9, 8, 7}) { // 从 9（最后加入的）开始：下一个绕回 7
		t.Fatalf("换的顺序不对：%v", got)
	}
}

// 换应用的快捷键没设过时用默认（⌃⌥] / ⌃⌥[）；默认和别的全局快捷键撞了就当没有；用户清掉的保持为空，存盘后也不回到默认。
func TestFuseKeyDefaults(t *testing.T) {
	st := store.Settings{PanelHotkey: "Shift+Cmd+C", ScreenshotKey: "Ctrl+Alt+A"}
	next, prev := hotkeySlots[3], hotkeySlots[4]
	if !next.fused() || !prev.fused() || hotkeySlots[0].fused() {
		t.Fatal("后两项是融合里才生效的快捷键，开关面板不是")
	}
	if next.get(st) != "Ctrl+Alt+]" || prev.get(st) != "Ctrl+Alt+[" {
		t.Fatalf("默认值：%q %q", next.get(st), prev.get(st))
	}
	clash := st
	clash.NewNoteKey = "Ctrl+Alt+]"
	if next.get(clash) != "" || prev.get(clash) != "Ctrl+Alt+[" {
		t.Fatalf("默认和「新建笔记」撞了：下一个应当作没有，上一个不受影响：%q %q", next.get(clash), prev.get(clash))
	}
	next.set(&st, "")
	prev.set(&st, "Ctrl+Alt+P")
	raw, err := json.Marshal(st)
	if err != nil {
		t.Fatal(err)
	}
	var back store.Settings
	if err := json.Unmarshal(raw, &back); err != nil {
		t.Fatal(err)
	}
	if next.get(back) != "" || prev.get(back) != "Ctrl+Alt+P" {
		t.Fatalf("清掉的应保持为空、改过的保持改后的值：%q %q", next.get(back), prev.get(back))
	}
}

// 录制时不能和融合里换应用的快捷键重复（包括它的默认值），反过来也一样。
func TestFuseKeyNoDuplicates(t *testing.T) {
	a, _ := testApp(t)
	if err := a.setHotkey(hotkeySlots[2], "Ctrl+Alt+]"); err == nil {
		t.Fatal("「新建笔记」不应能设成融合「下一个应用」的默认键")
	}
	if err := a.setHotkey(hotkeySlots[3], a.store.Settings().PanelHotkey); err == nil {
		t.Fatal("融合「下一个应用」不应能设成「开关面板」的键")
	}
	if err := a.setHotkey(hotkeySlots[3], "Ctrl+Alt+N"); err != nil {
		t.Fatal(err)
	}
	if got := hotkeySlots[3].get(a.store.Settings()); got != "Ctrl+Alt+N" {
		t.Fatalf("改后的值没存下来：%q", got)
	}
	if err := a.setHotkey(hotkeySlots[2], "Ctrl+Alt+]"); err != nil {
		t.Fatalf("默认键让出来之后别的快捷键可以用它：%v", err)
	}
}

func TestFuseSwitchChrome(t *testing.T) {
	a, _, h, now := fuseTestApp(t)
	a.fuseEnterTarget()
	fuseAddWin(a, h, 8, 43, "Chrome", fuseWinB)
	a.fuseEnterTarget()
	f := a.fuse
	fuseTicks(a, fuseSettleTicks)
	frame, stage, chrome := f.frame, f.stage, h.wins[8]
	*now = now.Add(5 * time.Second)
	a.fuseSwitch(f.slots[0])
	fuseTicks(a, fuseStillTicks+2)

	// 先对齐，置前约 350ms 后应用才恢复到另一块屏幕的位置。
	a.fuseSwitch(f.slots[1])
	a.fuseTick()
	*now = now.Add(350 * time.Millisecond)
	chrome.win.Frame.Y = -1333
	a.fuseTick()
	if f.adrift {
		t.Error("置前后的自动移位不应导致融合框消失")
	}
	fuseTicks(a, 12)
	if chrome.win.Frame != stage || f.frame != frame || h.wins[7].win.Frame != stage {
		t.Error("点选后应让 Chrome 归位，不能挪走整组")
	}

	// 选中项仍能重新唤回被同进程的其他窗口盖住的 Chrome。
	h.add(macos.Win{ID: 90, PID: 43, App: "Chrome", Frame: fuseWinC})
	tt := ui.NewTester(a.fuseFrameView, 900, 560)
	settled(tt, false)
	if err := tt.Click("Chrome · 空闲"); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	if h.order[0] != 8 || f.cover || h.wins[90].win.Frame != fuseWinC {
		t.Fatal("再次点选须置前原窗口，不能遮挡或调整同进程其他窗口")
	}
}

func TestFuseSwitchFullScreen(t *testing.T) {
	a, _, h, now := fuseTestApp(t)
	a.fuseEnterTarget()
	fuseAddWin(a, h, 8, 43, "Chrome", fuseWinB)
	a.fuseEnterTarget()
	fuseTicks(a, fuseSettleTicks)
	f, chrome := a.fuse, h.wins[8]
	frame, stage := f.frame, f.stage
	*now = now.Add(5 * time.Second)
	chrome.win.Frame, chrome.fullScreen, chrome.otherSpace = fuseRectOf(fuseTestScreen), true, true
	fuseTicks(a, 20)
	if !chrome.fullScreen || f.cur.ID != 7 || !f.has(8) {
		t.Fatal("主动全屏期间不干预，不移除融合成员")
	}
	a.fuseNumber(1)
	fuseTicks(a, 15)
	if chrome.fullScreen || f.cur.ID != 8 || f.cover || f.adrift || f.frame != frame || chrome.win.Frame != stage {
		t.Fatalf("主动选择全屏成员时应在原舞台接回，当前 %d，全屏 %v，位置 %+v", f.cur.ID, chrome.fullScreen, chrome.win.Frame)
	}
}

func TestFuseSwitchYieldsToDrag(t *testing.T) {
	a, _, h, now := fuseTestApp(t)
	a.fuseEnterTarget()
	f := a.fuse
	fuseTicks(a, fuseSettleTicks)
	*now = now.Add(5 * time.Second)
	a.fuseSwitch(f.cur)
	a.fuseTick()
	down := true
	fuseMouseDown = func() bool { return down }
	moved := f.stage
	moved.X += 60
	h.wins[7].win.Frame = moved
	a.fuseTick()
	down = false
	fuseTicks(a, 8)
	if f.stage != moved || f.adrift || h.wins[7].win.Frame != moved {
		t.Fatal("用户接着主动拖动窗口时不应拉回旧位置")
	}
}

func TestFuseSwitchPending(t *testing.T) {
	a, _, h, _ := fuseTestApp(t)
	a.fuseEnterTarget()
	fuseAddWin(a, h, 8, 43, "Chrome", fuseWinB)
	a.fuseEnterTarget()
	chrome := h.wins[8]
	chrome.otherSpace, chrome.fullScreen = true, true
	fuseTicks(a, 6)
	f := a.fuse
	var pending []func()
	fuseAsync = func(fn func()) { pending = append(pending, fn) }
	a.fuseSwitch(f.slots[1])
	a.fuseSwitch(f.slots[0])
	for _, fn := range pending {
		fn()
	}
	if !chrome.fullScreen || h.order[0] != 7 {
		t.Fatal("过期的点击不应退出全屏或抢焦点")
	}
	a.fuseSwitch(f.slots[1])
	chrome.win.PID = 54
	pending[len(pending)-1]()
	if !chrome.fullScreen || h.order[0] != 7 {
		t.Fatal("窗口号换了进程不应再操作")
	}
}
