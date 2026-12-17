package main

import (
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/egoist/mygo"
	"github.com/egoist/mygo/ui"
	"github.com/toskr/native/internal/macos"
)

// fuseStageTwo：融合里两个窗口（7 Cursor、8 Alma，当前是 8），停稳。
func fuseStageTwo(t *testing.T) (*app, *fakeFuseHost, *time.Time) {
	t.Helper()
	a, _, h, now := fuseTestApp(t)
	a.fuseEnterTarget()
	fuseAddWin(a, h, 8, 43, "Alma", fuseWinB)
	a.fuseEnterTarget()
	fuseTicks(a, 10)
	if f := a.fuse; f == nil || f.cur.ID != 8 || f.adrift || len(f.slots) != 2 {
		t.Fatal("准备：融合里应有两个窗口、当前是 8、外框停稳")
	}
	return a, h, now
}

// 台前调度开着时点开融合外的应用：融合里的窗口被收到屏幕左侧成缩略图。外框不追缩略图、不挪其余窗口，
// 窗口回来后照常（用户 2026-12-15：外框跳到别的屏、窗口被压成最小尺寸）。
func TestFuseStageShelf(t *testing.T) {
	for _, tc := range []string{"没按鼠标", "点了左侧条"} {
		t.Run(tc, func(t *testing.T) {
			a, h, now := fuseStageTwo(t)
			*now = now.Add(fuseAskGrace) // 过了刚摆进来的那一小段
			f := a.fuse
			frame, stage := f.frame, f.stage
			sets, moves := len(h.calls), h.moves
			if tc == "点了左侧条" { // 按在台前调度左侧条上，不在当前窗口上
				fuseMouseDown = func() bool { return true }
				fuseCursor = func() mygo.Point { return mygo.Point{X: 30, Y: 500} }
			}
			// 收起动画的前一段还没有替身：窗口服务器里当前窗口在缩小
			h.wins[8].win.Frame = macos.Rect{X: stage.X + 120, Y: stage.Y + 80, W: stage.W * .6, H: stage.H * .6}
			fuseTicks(a, 1)
			if !f.adrift || f.grab.Load() {
				t.Fatalf("当前窗口被系统改了大小：外框淡出，但不能让其余窗口跟着走 adrift=%v grab=%v", f.adrift, f.grab.Load())
			}
			// 收到左侧：窗口服务器看到缩略图，应用自己的窗口大小没变
			h.wins[8].win.Frame = stage
			h.wins[8].shelf = &macos.Rect{X: 15, Y: 300, W: 143, H: 146}
			h.wins[7].shelf = &macos.Rect{X: 15, Y: 460, W: 120, H: 140}
			fuseMouseDown = func() bool { return false }
			fuseTicks(a, 20)
			if f.frame != frame || len(h.calls) != sets || h.moves != moves {
				t.Fatalf("外框不能追缩略图、不能挪窗口：外框 %+v → %+v，写位置 %d → %d 次，挪 %d → %d 次", frame, f.frame, sets, len(h.calls), moves, h.moves)
			}
			if !f.shelved() || f.slots[0].absence != macos.StageShelf || !f.acceptsDrop() {
				t.Fatalf("应记成收在台前调度、仍接拖入 shelved=%v absence=%v accepts=%v", f.shelved(), f.slots[0].absence, f.acceptsDrop())
			}
			// 点回融合里的应用：台前调度放回原处
			h.wins[8].shelf, h.wins[7].shelf = nil, nil
			fuseTicks(a, 20)
			if f.cur.ID != 8 || f.cur.away || f.adrift || f.frame != frame || len(h.calls) != sets {
				t.Fatalf("回来后应照常：cur=%d away=%v adrift=%v 外框 %+v 写位置 %d 次", f.cur.ID, f.cur.away, f.adrift, f.frame, len(h.calls)-sets)
			}
		})
	}
}

// 用户自己按着窗口边拖动缩放：其余窗口照旧跟着走。
func TestFuseStageGrabEdge(t *testing.T) {
	a, h, _ := fuseStageTwo(t)
	f := a.fuse
	stage := f.stage
	fuseMouseDown = func() bool { return true }
	fuseCursor = func() mygo.Point { return mygo.Point{X: int(stage.X + stage.W - 40 + 3), Y: int(stage.Y + stage.H/2)} }
	h.wins[8].win.Frame.W -= 40
	fuseTicks(a, 1)
	if !f.adrift || !f.grab.Load() {
		t.Fatalf("拖边缩放应淡出外框并让其余窗口跟着走 adrift=%v grab=%v", f.adrift, f.grab.Load())
	}
}

// 融合里的窗口都被收走时，把刚点开的应用拖进中央照常出提示、停稳松手加入（用户 2026-12-15：中央不出加入提示）。
func TestFuseStageShelfDrop(t *testing.T) {
	a, h, now := fuseStageTwo(t)
	f := a.fuse
	frame := f.frame
	h.wins[8].shelf = &macos.Rect{X: 15, Y: 300, W: 143, H: 146}
	h.wins[7].shelf = &macos.Rect{X: 15, Y: 460, W: 120, H: 140}
	fuseTicks(a, 3)
	fuseAddWin(a, h, 9, 44, "Dia", fuseWinC)
	pos, down := mygo.Point{X: int(fuseWinC.X) + 90, Y: int(fuseWinC.Y) + 15}, true
	fuseMouseDown = func() bool { return down }
	fuseCursor = func() mygo.Point { return pos }
	move := func(x, y int) {
		pos = mygo.Point{X: x, Y: y}
		h.Move(9, float64(x-90), float64(y-15))
	}
	a.fuseDragTick()
	z := fuseCenterBox(f, a.fusePanelHit())
	move(z.X+z.Width/2, z.Y+z.Height/2)
	a.fuseDragTick()
	if !a.fdrag.near || a.fdrag.side != fuseDropCenter {
		t.Fatalf("窗口都在台前调度左侧时中央落点也要出现 %+v", a.fdrag)
	}
	*now = now.Add(fuseCenterDwell)
	move(pos.X+2, pos.Y-3)
	a.fuseDragTick()
	if !a.fdrag.ready {
		t.Fatal("停稳后应可松开加入")
	}
	down = false
	a.fuseDragTick()
	if f.cur.ID != 9 || f.cur.Origin != fuseWinC || len(f.slots) != 3 {
		t.Fatalf("应加入并成为当前窗口，原位是开始拖的地方 cur=%d origin=%+v", f.cur.ID, f.cur.Origin)
	}
	fuseTicks(a, 20)
	if f.adrift || f.frame != frame || h.wins[9].win.Frame != f.stage {
		t.Fatalf("加入后外框应在原处显示、新窗口在舞台上 adrift=%v 外框 %+v → %+v 新窗口 %+v", f.adrift, frame, f.frame, h.wins[9].win.Frame)
	}
}

// 收在台前调度左侧的窗口加入融合：原位取应用自己的窗口大小，不记缩略图；问不到时不记原位，退出时不挪它。
// 1.1.0 记进恢复清单的缩略图原位不再照着放回。
func TestFuseStageOrigin(t *testing.T) {
	a, _, h, _ := fuseTestApp(t)
	real := macos.Rect{X: 1743, Y: 160, W: 1100, H: 760}
	thumb := macos.Rect{X: 1744, Y: 778, W: 133, H: 145}
	h.wins[7].win.Frame = real
	h.wins[7].shelf = &thumb
	if got := fuseOrigin(h, 7, thumb); got != real {
		t.Fatalf("应取应用自己的窗口大小 %+v，得到 %+v", real, got)
	}
	if got := fuseOrigin(h, 7, real); got != real {
		t.Fatal("没收起的窗口照旧用窗口服务器的位置")
	}
	h.wins[7].win.Frame = thumb // 辅助功能也只报缩略图
	if got := fuseOrigin(h, 7, thumb); fuseHasOrigin(got) {
		t.Fatalf("问不到真实大小时不记原位，得到 %+v", got)
	}
	h.wins[7].win.Frame, h.wins[7].shelf = real, nil

	if err := fuseGiveBack(h, fuseDock{ID: 7, PID: 42, Origin: thumb}, fuseGiveBackTries); err != nil || len(h.calls) != 0 || h.wins[7].win.Frame != real {
		t.Fatalf("缩略图原位不放回：err=%v 写位置 %d 次 停在 %+v", err, len(h.calls), h.wins[7].win.Frame)
	}

	h.wins[7].shelf = &thumb
	if !a.fuseAdmitChoice(h, h.wins[7].win) || a.fuse.cur.Origin != real {
		t.Fatalf("从台前调度左侧选进来的窗口原位应是 %+v", real)
	}
}

// 恢复清单里记的是台前调度缩略图的（1.1.0 留下的）：启动时不挪它、从清单里去掉，不再每次启动把窗口压成最小尺寸。
func TestFuseRecoverSkipsShelfOrigin(t *testing.T) {
	noFuseSleep(t)
	path := filepath.Join(t.TempDir(), "fusion-restore.json")
	now := macos.Rect{X: 200, Y: 120, W: 600, H: 400}
	h := newFakeFuseHost(macos.Win{ID: 532, PID: 42, App: "Claude", Frame: now})
	if err := saveFuseRestore(path, []fuseDock{{ID: 532, PID: 42, App: "Claude", Origin: macos.Rect{X: 1744, Y: 778, W: 133, H: 145}}}); err != nil {
		t.Fatal(err)
	}
	var logs []string
	restored, total := fuseRecover(h, path, func(s string) { logs = append(logs, s) })
	if restored != 0 || total != 1 || len(h.calls) != 0 || h.wins[532].win.Frame != now {
		t.Fatalf("不该挪：放回 %d / %d，写位置 %d 次，停在 %+v", restored, total, len(h.calls), h.wins[532].win.Frame)
	}
	if len(loadFuseRestore(path)) != 0 || len(logs) != 1 || !strings.Contains(logs[0], "不挪它") {
		t.Fatalf("应从清单去掉并记一行「不挪它」：清单 %d 条，日志 %v", len(loadFuseRestore(path)), logs)
	}
}

// fuseThumbDrag：按在台前调度左侧的缩略图 thumb 上，拖到融合中央停稳再松手。拖动中缩略图不动（窗口服务器里没有窗口跟着光标）。
func fuseThumbDrag(t *testing.T, a *app, now *time.Time, thumb macos.Rect) {
	t.Helper()
	f := a.fuse
	pos, down := mygo.Point{X: int(thumb.X + thumb.W/2), Y: int(thumb.Y + thumb.H/2)}, true
	fuseMouseDown = func() bool { return down }
	fuseCursor = func() mygo.Point { return pos }
	a.fuseDragTick()
	z := fuseCenterBox(f, a.fusePanelHit())
	pos = mygo.Point{X: z.X + z.Width/2, Y: z.Y + z.Height/2}
	a.fuseDragTick()
	if !a.fdrag.thumb || !a.fdrag.near || a.fdrag.side != fuseDropCenter {
		t.Fatalf("拖着缩略图到中央应出加入提示 %+v", a.fdrag)
	}
	*now = now.Add(fuseCenterDwell)
	pos.X += 2
	a.fuseDragTick()
	if !a.fdrag.ready {
		t.Fatal("停稳后应可松开加入")
	}
	down = false
	a.fuseDragTick()
}

// 台前调度开着：从左侧条拖一个缩略图到融合中央 → 出「拖入融合」，松手加入；原位是应用报的窗口大小，不是缩略图
// （用户 2026-12-15：从左侧拖进去不出融合提示）。窗口宽不到 120 的缩略图也能加入。
func TestFuseStageThumbJoin(t *testing.T) {
	a, h, now := fuseStageTwo(t)
	f := a.fuse
	thumb := macos.Rect{X: 15, Y: 460, W: 109, H: 132}
	fuseAddWin(a, h, 9, 44, "Dia", fuseWinC)
	h.wins[9].shelf = &thumb
	fuseTicks(a, 2)
	fuseThumbDrag(t, a, now, thumb)
	if f.cur.ID != 9 || f.cur.Origin != fuseWinC || len(f.slots) != 3 {
		t.Fatalf("应加入并成为当前窗口，原位是应用报的大小 cur=%d origin=%+v", f.cur.ID, f.cur.Origin)
	}
}

// 融合里的窗口被台前调度收在左侧，把它的缩略图拖到中央：切到它（台前调度把它和当前窗口编进同一组），不重复加入。
func TestFuseStageThumbMember(t *testing.T) {
	a, h, now := fuseStageTwo(t)
	f := a.fuse
	thumb := macos.Rect{X: 15, Y: 460, W: 120, H: 140}
	h.wins[7].shelf = &thumb
	fuseTicks(a, 3)
	if !f.slots[0].away || f.slots[0].absence != macos.StageShelf {
		t.Fatal("准备：窗口 7 应记成收在台前调度")
	}
	// 缩略图压在舞台窗口下面（左侧条被盖着）：按上去不算拖它
	fuseMouseDown = func() bool { return true }
	fuseCursor = func() mygo.Point { return mygo.Point{X: int(thumb.X + thumb.W/2), Y: int(thumb.Y + thumb.H/2)} }
	a.fuseDragTick()
	if a.fdrag.shelf.ID != 0 {
		t.Fatal("被窗口盖着的缩略图不能当成按在它上面")
	}
	fuseMouseDown = func() bool { return false }
	a.fuseDragTick()
	h.order = append([]uint32{7}, slices.DeleteFunc(h.order, func(id uint32) bool { return id == 7 })...) // 左侧条露出来
	fuseThumbDrag(t, a, now, thumb)
	if f.cur.ID != 7 || len(f.slots) != 2 {
		t.Fatalf("应切到窗口 7、不重复加入 cur=%d 共 %d 个", f.cur.ID, len(f.slots))
	}
}

// 拖走一个缩略图时左侧条重排，别的缩略图大小不变地挪了位置：不当成被拖着的窗口。
func TestFuseStageShelfReflow(t *testing.T) {
	a, h, _ := fuseStageTwo(t)
	other := macos.Rect{X: 15, Y: 620, W: 120, H: 140}
	fuseAddWin(a, h, 9, 44, "Dia", fuseWinC)
	h.wins[9].shelf = &other
	fuseTicks(a, 2)
	pos := mygo.Point{X: 900, Y: 30} // 按在别处（不在缩略图上）
	fuseMouseDown = func() bool { return true }
	fuseCursor = func() mygo.Point { return pos }
	a.fuseDragTick()
	moved := other
	moved.Y -= 160
	h.wins[9].shelf = &moved
	pos.X += 40
	a.fuseDragTick()
	a.fuseDragTick()
	if a.fdrag.id != 0 {
		t.Fatalf("左侧条重排不是拖动 %+v", a.fdrag)
	}
}

// 收在台前调度左侧的成员从左栏拖到舞台上：没法并排时说明怎么做，不静默。
func TestFuseStageRailSplitHint(t *testing.T) {
	a, h := splitTestApp(t)
	f := a.fuse
	h.wins[7].shelf = &macos.Rect{X: 15, Y: 460, W: 120, H: 140}
	fuseTicks(a, 3)
	if !f.slots[0].away || f.cur.ID != 8 {
		t.Fatal("准备：窗口 7 收在台前调度，当前是 8")
	}
	tt := ui.NewTester(a.fuseFrameView, 900, 560)
	settled(tt, false)
	label := ""
	for _, s := range tt.Texts() {
		if strings.HasPrefix(s, "Cursor") {
			label = s
		}
	}
	if !strings.Contains(label, "不在当前组") {
		t.Fatalf("左栏应标出不在当前组：%q", label)
	}
	grouped := false
	fuseDragPointer = func(_, _, _ mygo.Point) { grouped, h.wins[7].shelf = true, nil }
	a.hudText = ""
	dragRailTo(t, tt, label, 200, 180) // 左侧条被盖住：拖不了，说明
	tt.Release(200, 180)
	tt.Frame()
	if grouped || !strings.Contains(a.hudText, "拖到中央") {
		t.Fatalf("缩略图被盖住时不拖并说明：拖了=%v 气泡 %q", grouped, a.hudText)
	}
	h.order = append([]uint32{7}, slices.DeleteFunc(h.order, func(id uint32) bool { return id == 7 })...) // 左侧条露出来
	settled(tt, false)
	a.hudText = ""
	dragRailTo(t, tt, label, 200, 180)
	tt.Release(200, 180)
	tt.Frame()
	if f.split != nil || !grouped || !strings.Contains(a.hudText, "再拖一次") {
		t.Fatalf("先替用户编进当前组，再拖一次并排：split=%v 拖了=%v 气泡 %q", f.split != nil, grouped, a.hudText)
	}
}

// 整个融合都被台前调度收在左侧（前台是融合外的应用）时从左栏拖成员去并排：先把融合换回前面，气泡说再拖一次。
func TestFuseStageRailSplitAllShelved(t *testing.T) {
	a, h := splitTestApp(t)
	f := a.fuse
	h.wins[7].shelf = &macos.Rect{X: 15, Y: 460, W: 120, H: 140}
	h.wins[8].shelf = &macos.Rect{X: 15, Y: 300, W: 143, H: 146}
	fuseTicks(a, 3)
	if !f.shelved() || !f.slots[0].away {
		t.Fatal("准备：两个窗口都收在台前调度左侧")
	}
	tt := ui.NewTester(a.fuseFrameView, 900, 560)
	settled(tt, false)
	label := ""
	for _, s := range tt.Texts() {
		if strings.HasPrefix(s, "Cursor") {
			label = s
		}
	}
	a.hudText = ""
	n := len(h.calls)
	dragRailTo(t, tt, label, 200, 180)
	tt.Release(200, 180)
	tt.Frame()
	if f.split != nil || !strings.Contains(a.hudText, "再拖一次") || !strings.Contains(strings.Join(h.calls[n:], ","), "raise") {
		t.Fatalf("应把融合换回前面并提示：split=%v 气泡 %q 调用 %v", f.split != nil, a.hudText, h.calls[n:])
	}
}

// 拖着融合里成员的缩略图时，台前调度在途中把它放回台上（光标就在它上面、它在变大）：不是用户拖边，其余窗口不跟着走。
func TestFuseStageThumbMemberGrows(t *testing.T) {
	a, h, now := fuseStageTwo(t)
	f := a.fuse
	*now = now.Add(fuseAskGrace)
	stage := f.stage
	thumb := macos.Rect{X: 15, Y: 460, W: 120, H: 140}
	h.wins[7].shelf = &thumb
	fuseTicks(a, 3)
	h.order = append([]uint32{7}, slices.DeleteFunc(h.order, func(id uint32) bool { return id == 7 })...) // 左侧条露出来
	pos, down := mygo.Point{X: int(thumb.X + thumb.W/2), Y: int(thumb.Y + thumb.H/2)}, true
	fuseMouseDown = func() bool { return down }
	fuseCursor = func() mygo.Point { return pos }
	a.fuseDragTick()
	pos = mygo.Point{X: int(stage.X + stage.W/2), Y: int(stage.Y + stage.H/2)}
	a.fuseDragTick()
	// 台前调度把它放回台上：先是半大，光标在它上面
	h.wins[7].shelf = nil
	h.wins[7].win.Frame = macos.Rect{X: stage.X + 200, Y: stage.Y + 150, W: stage.W * .6, H: stage.H * .6}
	sets := len(h.calls)
	fuseTicks(a, 1)
	a.fuseDragTick()
	h.wins[7].win.Frame = macos.Rect{X: stage.X + 100, Y: stage.Y + 70, W: stage.W * .8, H: stage.H * .8} // 还在变大
	fuseTicks(a, 1)
	a.fuseDragTick()
	if f.cur.ID != 7 || !f.adrift || f.grab.Load() {
		t.Fatalf("台前调度放它回台上不是用户拖边：外框淡出，但其余窗口不跟着走 cur=%d adrift=%v grab=%v", f.cur.ID, f.adrift, f.grab.Load())
	}
	h.wins[7].win.Frame = stage
	fuseTicks(a, 2)
	a.fuseDragTick()
	if !a.fdrag.thumb {
		t.Fatalf("拖动不应因外框淡出而作废 %+v", a.fdrag)
	}
	down = false
	a.fuseDragTick()
	fuseTicks(a, 10)
	for _, c := range h.calls[sets:] {
		if c == "set" && h.wins[8].win.Frame != stage {
			t.Fatalf("其余窗口不该被挪：%+v", h.wins[8].win.Frame)
		}
	}
	if f.cur.ID != 7 || len(f.slots) != 2 {
		t.Fatalf("应切到窗口 7：cur=%d", f.cur.ID)
	}
}

// fuseGroupTwo：融合里两个窗口，当前是 8；7 收在台前调度左侧、左侧条露在最上面（和当前窗口不在同一组）。
func fuseGroupTwo(t *testing.T) (*app, *fakeFuseHost, macos.Rect) {
	t.Helper()
	a, h, now := fuseStageTwo(t)
	*now = now.Add(fuseAskGrace)
	thumb := macos.Rect{X: 15, Y: 460, W: 120, H: 140}
	h.wins[7].shelf = &thumb
	h.order = append([]uint32{7}, slices.DeleteFunc(h.order, func(id uint32) bool { return id == 7 })...)
	fuseTicks(a, 3)
	if f := a.fuse; !f.ungrouped(f.slots[0]) || f.cur.ID != 8 {
		t.Fatal("准备：窗口 7 不在当前组，当前是 8")
	}
	return a, h, thumb
}

// 进入融合约 1.5 秒后：替用户把不在当前组的成员的缩略图拖到台上，编进同一组；只做一次，当前窗口不变（用户 2026-12-15 选项 1）。
func TestFuseStageGroupEntry(t *testing.T) {
	a, h, thumb := fuseGroupTwo(t)
	f := a.fuse
	stage := f.stage
	var drags []mygo.Point
	fuseDragPointer = func(from, to, _ mygo.Point) {
		drags = append(drags, from, to)
		h.wins[7].shelf = nil // 台前调度收下了
	}
	fuseStageGroupOn = true
	fuseTicks(a, fuseGroupWait-2)
	if len(drags) != 0 {
		t.Fatal("进入后先等台前调度收完窗口")
	}
	a.hudText = ""
	fuseTicks(a, 4+fuseGroupSteady) // 名单连着约 0.8 秒不变才动手
	want := []mygo.Point{{X: int(thumb.X + thumb.W/2), Y: int(thumb.Y + thumb.H*0.3)}, {X: int(stage.X + stage.W/2), Y: int(stage.Y + stage.H/2)}}
	if !slices.Equal(drags, want) {
		t.Fatalf("应从缩略图上部拖到舞台中央（避开左下角那排应用图标）：%v，想要 %v", drags, want)
	}
	fuseTicks(a, 2)
	if f.slots[0].away || f.cur.ID != 8 || a.hudText != "" {
		t.Fatalf("编进来后当前窗口不变，成功不弹气泡：away=%v cur=%d 气泡 %q", f.slots[0].away, f.cur.ID, a.hudText)
	}
	h.wins[7].shelf = &thumb
	fuseTicks(a, fuseGroupWait+2)
	if len(drags) != 2 {
		t.Fatal("每个融合只自动编一次")
	}
}

// 台前调度不认合成的拖动：停下、说明，不再接着动用户的鼠标；用户一直在动鼠标时不拖。
func TestFuseStageGroupDeclined(t *testing.T) {
	for _, tc := range []string{"没收下", "鼠标在动"} { // 没收下：请用户自己拖；鼠标在动：说没加入
		t.Run(tc, func(t *testing.T) {
			a, _, _ := fuseGroupTwo(t)
			n := 0
			fuseDragPointer = func(_, _, _ mygo.Point) { n++ }
			if tc == "鼠标在动" {
				fuseInputIdle = func() bool { return false }
			}
			a.hudText = ""
			a.fuseStageGroup(a.fuse, "测试", a.fuse.fuseUngrouped(), nil)
			want, hud := 1, "请把左侧缩略图拖到中央"
			if tc == "鼠标在动" {
				want, hud = 0, "未加入当前组"
			}
			if n != want || !strings.Contains(a.hudText, hud) || fuseGrouping.Load() {
				t.Fatalf("拖了 %d 次，气泡 %q", n, a.hudText)
			}
		})
	}
}

// 左栏给不在当前组的成员换主色角标，提示里写怎么编进来（用户 2026-12-15 选项 2）。
func TestFuseStageRailUngrouped(t *testing.T) {
	a, _, _ := fuseGroupTwo(t)
	tt := ui.NewTester(tourView(a), 900, 560)
	tourShot(t, tt, "fuse-rail-ungrouped")
	label := ""
	for _, s := range tt.Texts() {
		if strings.HasPrefix(s, "Cursor") && strings.Contains(s, "不在当前组") {
			label = s
		}
	}
	if label == "" {
		t.Fatalf("左栏应标出不在当前组：%v", tt.Texts())
	}
	// 悬停提示只有「名字 · 状态」，不在当前组时多一句「右键加入」；分类、⌘N、拖动说明都不写（用户 2026-12-16）
	r, _ := tt.Find(label)
	tt.Move(r.X+r.W/2, r.Y+r.H/2)
	tt.Frame()
	tt.Advance(time.Second)
	tt.Frame()
	if !slices.Contains(tt.Texts(), "Cursor · 不在当前组 · 右键加入") {
		t.Fatalf("悬停应提示「Cursor · 不在当前组 · 右键加入」：%v", tt.Texts())
	}
	for _, s := range tt.Texts() {
		if strings.Contains(s, "拖到台上") || strings.Contains(s, "编进") || s != label && strings.Contains(s, "⌘") {
			t.Fatalf("悬停提示不写拖动说明、⌘N：%q", s)
		}
	}
	if info, _ := tt.Access(label); !strings.Contains(info.Description, "⌘1") || !strings.Contains(info.Description, "右键加入当前组") {
		t.Fatalf("读屏仍带 ⌘N 和右键能做的事：%q", info.Description)
	}
	tourShot(t, tt, "fuse-rail-ungrouped-tip")
}

// 进入后从总览点了一个收在左侧的窗口：台前调度换组要一会儿，等新的当前窗口上台再看要不要编组，
// 不在换组途中把这次机会用掉（12-15 日志：重新进入两次都没自动编，用户只好在左栏一个个点）。
func TestFuseStageGroupWaitsForCur(t *testing.T) {
	a, h, _ := fuseGroupTwo(t)
	f := a.fuse
	var from []mygo.Point
	fuseDragPointer = func(p, _, _ mygo.Point) { from = append(from, p); h.wins[8].shelf = nil }
	fuseStageGroupOn = true
	fuseTicks(a, fuseGroupWait-2)
	a.fuseSwitch(f.slots[0]) // 换到收着的 7
	fuseTicks(a, 4)
	if len(from) != 0 || f.groupDone || f.cur.ID != 7 {
		t.Fatalf("换组途中先不编、也不作废：拖了 %v done=%v cur=%d", from, f.groupDone, f.cur.ID)
	}
	// 台前调度先把 7 放上台，过一会儿才把 8 收到左侧（12-15 日志里隔了 0.4 秒）
	h.wins[7].shelf = nil
	h.order = append([]uint32{7}, slices.DeleteFunc(h.order, func(id uint32) bool { return id == 7 })...)
	fuseTicks(a, 4)
	if len(from) != 0 || f.groupDone {
		t.Fatalf("旧的那组还没收走时先别下结论：拖了 %v done=%v", from, f.groupDone)
	}
	thumb := macos.Rect{X: float64(f.frame.X) - 50, Y: float64(f.frame.Y) + 100, W: 40, H: 60} // 外框左边，不和台上的 7 重叠
	h.wins[8].shelf = &thumb
	fuseTicks(a, 6+fuseGroupSteady)
	if want := fuseGroupGrab(thumb); len(from) != 1 || from[0] != want || f.groupPass != 1 {
		t.Fatalf("新的当前窗口上台后应把 8 编进来：拖了 %v", from)
	}
}

// 当前窗口一直不在台上（用户在融合外的应用里）：等约 3 秒就放弃，不在之后随便哪个时候抢鼠标。
func TestFuseStageGroupGivesUp(t *testing.T) {
	a, h, _ := fuseGroupTwo(t)
	f := a.fuse
	n := 0
	fuseDragPointer = func(_, _, _ mygo.Point) { n++ }
	fuseStageGroupOn = true
	shelved := macos.Rect{X: 15, Y: 620, W: 120, H: 140}
	h.wins[8].shelf = &shelved
	fuseTicks(a, fuseGroupWait+fuseGroupLook+2)
	if !f.groupDone {
		t.Fatal("等够了应放弃这次自动编组")
	}
	h.wins[8].shelf = nil
	fuseTicks(a, 5)
	if n != 0 {
		t.Fatalf("放弃后不应再拖：拖了 %d 次", n)
	}
}

// 已在当前组的成员不拖（不用另记「编过的应用」：在组里的不收在左侧，自然跳过）；设置里关了自动编组也不拖。
func TestFuseStageGroupSkips(t *testing.T) {
	for _, tc := range []string{"都在当前组", "设置关了"} {
		t.Run(tc, func(t *testing.T) {
			var a *app
			if tc == "都在当前组" {
				a, _, _ = fuseStageTwo(t)
			} else {
				a, _, _ = fuseGroupTwo(t)
				st := a.store.Settings()
				st.FuseStageGroupOff = true
				if err := a.store.SetSettings(st); err != nil {
					t.Fatal(err)
				}
			}
			n := 0
			fuseDragPointer = func(_, _, _ mygo.Point) { n++ }
			fuseStageGroupOn = true
			fuseTicks(a, fuseGroupWait+fuseGroupLook+2)
			if n != 0 || !a.fuse.groupDone {
				t.Fatalf("不该拖：拖了 %d 次 done=%v", n, a.fuse.groupDone)
			}
		})
	}
}

// 替用户拖时，舞台中间偏上的提示框写着在编哪个应用和进度、请勿移动鼠标，拖完收起；编进来了不弹气泡
// （用户 2026-12-15：「先别动鼠标」要在中间一个明显的框里）。浅深色各渲染一张。
func TestFuseStageGroupGuide(t *testing.T) {
	a, h, _ := fuseGroupTwo(t)
	var steps []fuseGroupStep
	fuseDragPointer = func(_, _, _ mygo.Point) { steps = append(steps, fuseGroupUI.step); h.wins[7].shelf = nil }
	a.hudText = ""
	a.fuseStageGroup(a.fuse, "测试", a.fuse.fuseUngrouped(), nil)
	if len(steps) != 1 || steps[0].at != 1 || steps[0].of != 1 || steps[0].app != "Cursor" {
		t.Fatalf("拖的时候提示框应写应用名和进度：%+v", steps)
	}
	if fuseGroupUI.shown || a.hudText != "" {
		t.Fatalf("拖完提示框收起、编进来了不弹气泡：shown=%v 气泡 %q", fuseGroupUI.shown, a.hudText)
	}
	stage := mygo.Rectangle{X: 100, Y: 50, Width: 1500, Height: 1100}
	if b := fuseGroupBox(stage); b.Width != 340+2*fuseGroupMargin || b.X+b.Width/2 != stage.X+stage.Width/2 || b.Y+b.Height >= stage.Y+stage.Height/2 {
		t.Fatalf("提示框应水平居中、下沿在舞台正中（缩略图落点）上面：%v", b)
	}
	defer func() { fuseGroupUI.step = fuseGroupStep{} }()
	for _, dark := range []bool{false, true} {
		for _, st := range []fuseGroupStep{{of: 3}, {at: 2, of: 3, app: "Codex", bundle: "com.openai.codex"}} {
			fuseGroupUI.step = st
			tt := ui.NewTester(a.fuseGroupView, 340+2*fuseGroupMargin, 132+2*fuseGroupMargin)
			tt.SetDark(dark)
			tt.Frame()
			want := []string{"正在加入当前组", "请勿移动鼠标", "3 个窗口"}
			if st.at > 0 {
				want = []string{"正在加入当前组", "请勿移动鼠标", "Codex", "2 / 3"}
			}
			for _, w := range want {
				if _, ok := tt.Find(w); !ok {
					t.Fatalf("提示框应有 %q：%v", w, tt.Texts())
				}
			}
			if dir := os.Getenv("TOSKR_SHOT_DIR"); dir != "" {
				name := fmt.Sprintf("fuse-group-guide-%d-%s.png", st.at, map[bool]string{false: "light", true: "dark"}[dark])
				save(t, filepath.Join(dir, name), tt.Image())
			}
		}
	}
}

// 设置 › 窗口与外观 › 融合 › 台前调度：默认开，点开关写回；浅深色各渲染一张。
func TestFuseStageGroupSettingRow(t *testing.T) {
	agentTestHome(t)
	a, _, _, _ := fuseTestApp(t)
	const row = "进入融合时自动加入当前组"
	for _, dark := range []bool{false, true} {
		a.setJump = "融合"
		set := ui.NewTester(a.settingsView, 1040, 2400) // 这一节在页底：窗口加高到能看到它
		settled(set, dark)
		r, ok := set.Find(row)
		if !ok {
			t.Fatalf("设置页应有 %q：%v", row, set.Texts())
		}
		if dir := os.Getenv("TOSKR_SHOT_DIR"); dir != "" {
			save(t, filepath.Join(dir, "set-fuse-stage-"+map[bool]string{false: "light", true: "dark"}[dark]+".png"), set.Image())
		}
		if dark {
			if a.store.Settings().FuseStageGroupOff {
				t.Fatal("默认应开着")
			}
			set.ClickAt(935, r.Y+18)
			set.Frame()
			if !a.store.Settings().FuseStageGroupOff {
				t.Fatal("点开关应写回关")
			}
		}
	}
}

// 几个成员同在另一组：左侧缩略图叠成一摞，后面那张的按下点被前面那张压着。从最前面那张拖起，拖走后再拖下一张
// （12-15 日志：被同一摞的缩略图压着时报「被窗口 0 盖住」，一个都没拖）。
func TestFuseStageGroupPile(t *testing.T) {
	a, h, _ := fuseStageTwo(t)
	fuseAddWin(a, h, 9, 44, "Codex", fuseWinB)
	a.fuseEnterTarget()
	fuseTicks(a, 10)
	f := a.fuse
	if f.cur.ID != 9 || len(f.slots) != 3 {
		t.Fatal("准备：三个窗口、当前是 9")
	}
	fx, fy := float64(f.frame.X), float64(f.frame.Y)
	thumbs := map[uint32]*macos.Rect{
		7: {X: fx - 150, Y: fy + 100, W: 112, H: 132},
		8: {X: fx - 140, Y: fy + 80, W: 112, H: 132}, // 压在 7 上面，盖住 7 的按下点
	}
	h.wins[7].shelf, h.wins[8].shelf = thumbs[7], thumbs[8]
	h.order = append([]uint32{8, 7}, slices.DeleteFunc(h.order, func(id uint32) bool { return id == 7 || id == 8 })...)
	fuseTicks(a, 3)
	if len(f.fuseUngrouped()) != 2 {
		t.Fatal("准备：7、8 都不在当前组")
	}
	var order []uint32
	fuseDragPointer = func(p, _, _ mygo.Point) {
		for id, r := range thumbs {
			if p == fuseGroupGrab(*r) && h.wins[id].shelf != nil {
				order = append(order, id)
				h.wins[id].shelf = nil
				return
			}
		}
		t.Fatalf("按在了不是缩略图按下点的地方 %v", p)
	}
	var got []uint32
	a.fuseStageGroup(f, "测试", f.fuseUngrouped(), func(ok []uint32, _ bool) { got = ok })
	if !slices.Equal(order, []uint32{8, 7}) || len(got) != 2 || f.cur.ID != 9 {
		t.Fatalf("应先拖前面的 8 再拖 7：拖了 %v 编进 %v 当前 %d", order, got, f.cur.ID)
	}
}

// 松手后当前窗口被收到左侧：台前调度把拖上来的那一组整个换上了台（按到了那一摞的应用图标）。
// 不算编进来，停下、把当前窗口换回来并说明（12-15 日志：误报「编进了当前组」，结果当前窗口单成一组）。
func TestFuseStageGroupSwapped(t *testing.T) {
	a, h, thumb := fuseGroupTwo(t)
	f := a.fuse
	n := 0
	fuseDragPointer = func(_, _, _ mygo.Point) {
		n++
		h.wins[7].shelf = nil
		h.wins[8].shelf = &macos.Rect{X: thumb.X, Y: thumb.Y + 200, W: thumb.W, H: thumb.H}
	}
	got := []uint32{0}
	a.hudText = ""
	a.fuseStageGroup(f, "测试", f.fuseUngrouped(), func(ok []uint32, _ bool) { got = ok })
	if n != 1 || len(got) != 0 || !strings.Contains(a.hudText, "拖到中央") || f.want != f.cur || f.cur.ID != 8 {
		t.Fatalf("应停下、不算编进、换回当前窗口：拖 %d 次 编进 %v 气泡 %q want=%v", n, got, a.hudText, f.want)
	}
}

// 进入融合默认是上次的窗口，用户在总览里改选了另一个：台前调度把新的放上台后，过一会儿才把原来那个收到左侧。
// 名单连着约 0.8 秒不变再动手，晚收进去的那个也一起编（12-16 日志：Antigravity 晚 25ms 收进左侧，被漏掉）。
func TestFuseStageGroupLateShelf(t *testing.T) {
	a, h, _ := fuseStageTwo(t)
	fuseAddWin(a, h, 9, 44, "Codex", fuseWinB)
	a.fuseEnterTarget()
	fuseTicks(a, 10)
	f := a.fuse
	fx, fy := float64(f.frame.X), float64(f.frame.Y)
	thumbs := map[uint32]*macos.Rect{
		7: {X: fx - 150, Y: fy + 100, W: 112, H: 132},
		8: {X: fx - 150, Y: fy + 300, W: 112, H: 132},
	}
	h.wins[7].shelf = thumbs[7]
	var got []uint32
	fuseDragPointer = func(p, _, _ mygo.Point) {
		for id, r := range thumbs {
			if p == fuseGroupGrab(*r) && h.wins[id].shelf != nil {
				got = append(got, id)
				h.wins[id].shelf = nil
			}
		}
	}
	fuseStageGroupOn = true
	fuseTicks(a, fuseGroupWait+3)
	if len(got) != 0 {
		t.Fatalf("名单刚出现时先别动手：拖了 %v", got)
	}
	h.wins[8].shelf = thumbs[8] // 原来那个这时才收进左侧
	fuseTicks(a, fuseGroupSteady+4)
	slices.Sort(got)
	if !slices.Equal(got, []uint32{7, 8}) || f.cur.ID != 9 {
		t.Fatalf("晚收进左侧的也要一起编：拖了 %v 当前 %d", got, f.cur.ID)
	}
}

// 台前调度左侧条放得下的组有限：挤出去的成员不在屏上，第一轮编不到。第一轮编完、条上空出位置，它回到条上，
// 再看一轮把它也编进来；最多两轮（12-16 日志：sand 被挤出，编完 4 个后它才回到条上，被漏掉）。
func TestFuseStageGroupOffStrip(t *testing.T) {
	a, h, _ := fuseStageTwo(t)
	fuseAddWin(a, h, 9, 44, "Codex", fuseWinB)
	a.fuseEnterTarget()
	fuseTicks(a, 10)
	f := a.fuse
	fx, fy := float64(f.frame.X), float64(f.frame.Y)
	thumbs := map[uint32]*macos.Rect{
		7: {X: fx - 150, Y: fy + 100, W: 112, H: 132},
		8: {X: fx - 150, Y: fy + 300, W: 112, H: 132},
	}
	h.wins[7].shelf = thumbs[7]
	h.wins[8].hidden = true // 挤出了左侧条：不在屏上
	var got []uint32
	fuseDragPointer = func(p, _, _ mygo.Point) {
		for id, r := range thumbs {
			if p == fuseGroupGrab(*r) && h.wins[id].shelf != nil {
				got = append(got, id)
				h.wins[id].shelf = nil
				if id == 7 { // 条上空出位置，8 回到条上
					h.wins[8].hidden, h.wins[8].shelf = false, thumbs[8]
				}
			}
		}
	}
	fuseStageGroupOn = true
	fuseTicks(a, fuseGroupWait+fuseGroupSteady+4)
	if !slices.Equal(got, []uint32{7}) {
		t.Fatalf("第一轮只编得到条上的 7：拖了 %v", got)
	}
	fuseTicks(a, fuseGroupSteady+6)
	if !slices.Equal(got, []uint32{7, 8}) || f.groupPass != 2 || !f.groupDone {
		t.Fatalf("第二轮应把回到条上的 8 编进来：拖了 %v 轮数 %d", got, f.groupPass)
	}
	h.wins[9].shelf = &macos.Rect{X: fx - 150, Y: fy + 500, W: 112, H: 132} // 之后再有变化也不再自动拖
	fuseTicks(a, fuseGroupWait+fuseGroupLook+fuseGroupSteady)
	if len(got) != 2 {
		t.Fatalf("最多两轮：拖了 %v", got)
	}
}
