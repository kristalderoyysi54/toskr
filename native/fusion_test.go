package main

import (
	"os"
	"path/filepath"
	"reflect"
	"slices"
	"testing"
	"time"

	"github.com/egoist/mygo"
	"github.com/egoist/mygo/ui"

	"github.com/toskr/native/internal/macos"
	"github.com/toskr/native/internal/store"
)

var (
	fuseTestOrigin = macos.Rect{X: 100, Y: 80, W: 900, H: 600}
	fuseTestWork   = mygo.Rectangle{X: 0, Y: 25, Width: 1512, Height: 920}
	fuseTestScreen = mygo.Rectangle{X: 0, Y: 0, Width: 1728, Height: 982} // 比可用区域宽一截：测试里把融合往右拖 200pt 槽位仍在屏上
)

// fuseTestApp：一个应用（pid 42）开着一个窗口（号 7）的假环境；恢复清单写到临时目录，后台步骤同步跑。
func fuseTestApp(t *testing.T, texts ...string) (*app, *ui.Tester, *fakeFuseHost, *time.Time) {
	t.Helper()
	noFuseSleep(t)
	oldSnap := fuseSnapAreas
	fuseSnapAreas = func(int32, uint32, macos.Rect) []*macos.FusionPanel { return nil }
	t.Cleanup(func() { fuseSnapAreas = oldSnap })
	oEvents, evPath := agentEventsFile, filepath.Join(t.TempDir(), agentEventsName) // 不读真的事件文件
	agentEventsFile = func() string { return evPath }
	fuseTourOff = true // 走查卡只在它自己的测试里出
	oGroup, oIdle, oDrag := fuseStageGroupOn, fuseInputIdle, fuseDragPointer
	fuseStageGroupOn = false // 进入融合时的自动编组只在它自己的测试里开
	fuseInputIdle = func() bool { return true }
	fuseDragPointer = func(_, _, _ mygo.Point) {} // 不动这台机器上真的鼠标
	t.Cleanup(func() { fuseStageGroupOn, fuseInputIdle, fuseDragPointer = oGroup, oIdle, oDrag })
	oHooks := fuseHookStates
	fuseHookStates = func() map[string]int { return nil } // 不读这台机器上真的 Claude / Codex 配置
	t.Cleanup(func() { agentEventsFile, fuseHookStates = oEvents, oHooks })
	h := newFakeFuseHost(macos.Win{ID: 7, PID: 42, App: "Cursor", Bundle: "com.example.cursor", Title: "main.go", Frame: fuseTestOrigin})
	path := filepath.Join(t.TempDir(), fuseRestoreFile)
	now := time.Unix(1_800_000_000, 0)
	oSys, oPath, oAsync, oWork, oCursor, oNow, oDark := fuseSys, fuseRestorePath, fuseAsync, fuseWorkArea, fuseCursor, fuseNow, fuseSysDark
	oCan, oZ, oDown, oZone, oDisp, oNames := fuseCanCapture, fuseSetZ, fuseMouseDown, fuseDropZone, fuseDisplays, fuseAppNames
	fuseAppNames = func() map[int32]string { // 不问真的运行中应用
		out := map[int32]string{}
		for _, w := range h.wins {
			out[w.win.PID] = w.win.App
		}
		return out
	}
	fuseDisplays = func() []mygo.Rectangle { return []mygo.Rectangle{fuseTestScreen} } // 不问真屏幕（无头测试里会卡住）
	fuseMouseDown = func() bool { return false }                                       // 不看真鼠标
	fuseSysDark = func() bool { return false }
	fuseCanCapture = func() bool { return false } // 不看这台机器给没给测试进程授权
	oAllow := fuseAllowCapture
	fuseAllowCapture = func() {} // 不弹系统授权框、不开系统设置
	t.Cleanup(func() { fuseAllowCapture = oAllow })
	fuseZLog = nil
	fuseSetZ = func(_ *fusion, z int) { fuseZLog = append(fuseZLog, z) }
	fuseSys, fuseRestorePath, fuseAsync = h, func() string { return path }, func(f func()) { f() }
	fuseWorkArea = func(mygo.Point) mygo.Rectangle { return fuseTestWork }
	fuseCursor = func() mygo.Point { return mygo.Point{X: -5000, Y: -5000} }
	fuseNow = func() time.Time { return now }
	t.Cleanup(func() {
		fuseSys, fuseRestorePath, fuseAsync, fuseWorkArea, fuseCursor, fuseNow, fuseSysDark = oSys, oPath, oAsync, oWork, oCursor, oNow, oDark
		fuseCanCapture, fuseSetZ, fuseMouseDown, fuseDropZone, fuseDisplays, fuseAppNames = oCan, oZ, oDown, oZone, oDisp, oNames
	})
	oStart, oRegulars := fuseProcStart, fuseRegulars
	fuseProcStart = func(pid int32) int64 { return int64(pid) * 1000 } // 假进程号，不问系统
	fuseRegulars = func() (bundles []string) {                         // 同上，不问真的运行中应用
		for _, w := range h.wins {
			bundles = append(bundles, w.win.Bundle)
		}
		return bundles
	}
	t.Cleanup(func() { fuseProcStart, fuseRegulars = oStart, oRegulars })
	oAudio := fuseAudio
	fuseAudio = &fakeAudio{uid: "扬声器", can: true} // 不碰这台机器的声音
	t.Cleanup(func() { fuseAudio = oAudio })
	fakeShades(t)
	a, tt := testApp(t, texts...)
	a.target = macos.FrontApp{PID: 42, BundleID: "com.example.cursor", Name: "Cursor"}
	return a, tt, h, &now
}

// fuseZLog：测试里外框被排过的前后（fuseZ*），按先后。
var fuseZLog []int

func fuseTicks(a *app, n int) {
	for range n {
		a.fuseTick()
	}
}

func fuseStageOnScreen(t *testing.T) macos.Rect {
	t.Helper()
	fr, ok := fuseFrameRect(fuseTestWork)
	if !ok {
		t.Fatal("测试用的屏幕应放得下融合框")
	}
	return fuseRectOf(fuseOnScreen(fr, fuseStage(fr.Width, fr.Height)))
}

// 进入：先写恢复清单再挪窗口，窗口摆到舞台并置前；退出：窗口回原位、清单删掉、面板设置一字不变。
func TestFuseEnterExit(t *testing.T) {
	a, _, h, _ := fuseTestApp(t, "一张卡")
	before := a.store.Settings()
	listedAtFirstSet := -1
	h.beforeSet = func() {
		if listedAtFirstSet < 0 {
			listedAtFirstSet = len(loadFuseRestore(fuseRestorePath()))
		}
	}
	if cmdLabel(a, "fusion") != "融合：加入当前应用的窗口" || cmdHas(a, "退出融合") {
		t.Fatalf("没开融合时命令应是「加入」：%v", cmdLabels(a.commandItems("融合")))
	}
	for _, it := range a.commandItems("融合") { // 从命令面板进入：走的就是用户按回车时跑的那个函数
		if it.label == "融合：加入当前应用的窗口" {
			it.run()
		}
	}
	f := a.fuse
	if f == nil {
		t.Fatal("应进入融合")
	}
	if listedAtFirstSet != 1 {
		t.Fatalf("挪窗口之前恢复清单里应已有 1 条，实际 %d", listedAtFirstSet)
	}
	stage := fuseStageOnScreen(t)
	if h.wins[7].win.Frame != stage || f.stage != stage || f.cur.Origin != fuseTestOrigin {
		t.Fatalf("窗口应在舞台 %+v：实际 %+v 舞台 %+v origin %+v", stage, h.wins[7].win.Frame, f.stage, f.cur.Origin)
	}
	if got := h.calls[len(h.calls)-1]; got != "raise" {
		t.Fatalf("摆好后应置前，最后一次调用是 %s", got)
	}
	if f.open {
		t.Fatal("进入后面板应是收起的侧脊")
	}
	if cmdLabel(a, "fusion") != "退出融合" {
		t.Fatalf("融合开着时命令应是「退出」：%v", cmdLabels(a.commandItems("融合")))
	}
	a.fuseEnterTarget() // 已经开着：再进不重复
	if a.fuse != f {
		t.Fatal("融合开着时再次进入应无效")
	}

	for _, it := range a.commandItems("融合") {
		if it.label == "退出融合" {
			it.run()
		}
	}
	if a.fuse != nil || a.fuseGiving {
		t.Fatal("退出后状态应清空")
	}
	if h.wins[7].win.Frame != fuseTestOrigin {
		t.Fatalf("窗口应回原位：%+v", h.wins[7].win.Frame)
	}
	if _, err := os.Stat(fuseRestorePath()); !os.IsNotExist(err) {
		t.Fatal("放回后应删掉恢复清单")
	}
	if after := a.store.Settings(); !reflect.DeepEqual(before, after) {
		t.Fatalf("进出融合不应改动任何设置（面板宽高、位置都在里面）\n前 %+v\n后 %+v", before, after)
	}
}

// cmdLabel：命令面板里某个 id 的命令此刻叫什么（没有时空）。没开融合时进入、开着时加窗口用的是同一句话，按 id 才分得开。
func cmdLabel(a *app, id string) string {
	for _, it := range a.commandItems("融合") {
		if it.id == id {
			return it.label
		}
	}
	return ""
}

func cmdHas(a *app, label string) bool {
	for _, it := range a.commandItems("融合") {
		if it.label == label {
			return true
		}
	}
	return false
}

// 进不去的几种情况：都不留下融合状态、不留恢复清单、窗口不动。
func TestFuseEnterRefused(t *testing.T) {
	check := func(name string, prep func(a *app, h *fakeFuseHost)) {
		t.Run(name, func(t *testing.T) {
			a, _, h, _ := fuseTestApp(t)
			prep(a, h)
			a.fuseEnterTarget()
			if a.fuse != nil {
				t.Fatal("不应进入融合")
			}
			if w := h.wins[7]; w != nil && w.win.Frame != fuseTestOrigin {
				t.Fatalf("窗口不应被挪动：%+v", w.win.Frame)
			}
			if _, err := os.Stat(fuseRestorePath()); !os.IsNotExist(err) {
				t.Fatal("不应留下恢复清单")
			}
		})
	}
	check("没有目标应用", func(a *app, _ *fakeFuseHost) { a.target = macos.FrontApp{} })
	check("目标是自己", func(a *app, _ *fakeFuseHost) { a.target.PID = 1 })
	check("没有辅助功能授权", func(_ *app, h *fakeFuseHost) { h.untrusted = true })
	check("应用没有窗口", func(a *app, _ *fakeFuseHost) { a.target.PID = 77 })
	check("读位置时应用没答复", func(_ *app, h *fakeFuseHost) { h.wins[7].busy = 1 })
	check("屏幕太小", func(*app, *fakeFuseHost) {
		fuseWorkArea = func(mygo.Point) mygo.Rectangle { return mygo.Rectangle{Width: 700, Height: 500} }
	})
	check("摆上舞台时应用没答复", func(_ *app, h *fakeFuseHost) {
		n := 0
		h.beforeSet = func() {
			if n++; n == 1 {
				h.wins[7].busy = 1
			}
		}
	})
}

// 应用不肯缩到舞台那么小（最小宽度比舞台大）：外框围不住，也不反复催它——超出的部分压在外框的边下面，照样融合着。
func TestFuseAppMinSize(t *testing.T) {
	a, _, h, _ := fuseTestApp(t)
	h.wins[7].minW = 1600
	a.fuseEnterTarget()
	f := a.fuse
	if f == nil || h.wins[7].win.Frame.W != 1600 {
		t.Fatalf("应进入融合，窗口按应用给的最小宽度：%+v", h.wins[7].win.Frame)
	}
	fr, sets := f.frame, len(h.calls)
	fuseTicks(a, 20)
	if a.fuse == nil || f.frame != fr {
		t.Fatalf("应用不肯再小：外框不动，不退出：%+v", f.frame)
	}
	if len(h.calls) != sets {
		t.Fatalf("刚请过它改大小，不应再催：%v", h.calls[sets:])
	}
}

// 轮询：窗口被隐藏 → 留在融合里标已隐藏（不退出、不放回原位，回来照常）；被关闭 → 退出。
func TestFuseTickWindowGone(t *testing.T) {
	a, _, h, _ := fuseTestApp(t)
	a.fuseEnterTarget()
	fuseTicks(a, fuseSettleTicks)
	at := h.wins[7].win.Frame
	h.wins[7].hidden = true
	fuseTicks(a, fuseLostTicks+25)
	if a.fuse == nil || a.fuse.slots[0].absence != macos.HiddenWindow || h.wins[7].win.Frame != at {
		t.Fatalf("窗口被隐藏应留在融合里、不挪：%+v", h.wins[7].win.Frame)
	}
	h.wins[7].hidden = false
	fuseTicks(a, 3)
	if a.fuse == nil || a.fuse.slots[0].absence != macos.UnknownAbsence {
		t.Fatal("回来后照常")
	}
	a.fuseExit("测试")

	a.fuseEnterTarget()
	delete(h.wins, 7)
	fuseTicks(a, fuseLostTicks)
	if a.fuse != nil || a.fuseGiving {
		t.Fatal("窗口关了应退出融合")
	}
	if _, err := os.Stat(fuseRestorePath()); !os.IsNotExist(err) {
		t.Fatal("窗口关了应删掉恢复清单")
	}
}

// 按着拖融合里的窗口（大小没变）：外框、侧脊跟着窗口平移，不淡出、不藏，也不退出（用户 2026-12-15）；
// 松手停稳后拖完，外框整体平移到窗口的新位置。拖的途中改了大小（拖边缩放）才淡出，见 TestFuseResizeWhileTowFades。
func TestFuseDragTowsWhole(t *testing.T) {
	a, _, h, _ := fuseTestApp(t)
	a.fuseEnterTarget()
	f := a.fuse
	fuseTicks(a, fuseSettleTicks)
	stage, fr := f.stage, f.frame
	down := true
	fuseMouseDown = func() bool { return down }
	for i := 1; i <= 5; i++ { // 拖着走：每拍都在动
		h.wins[7].win.Frame = macos.Rect{X: stage.X + float64(i)*40, Y: stage.Y + float64(i)*12, W: stage.W, H: stage.H}
		a.fuseTick()
		if a.fuse == nil {
			t.Fatal("拖动途中不应退出融合")
		}
		if f.adrift || f.park&fuseParkAdrift != 0 || f.parked || !f.tow.on {
			t.Fatalf("第 %d 拍：外框不淡出、侧脊不藏：adrift=%v park=%b tow=%v", i, f.adrift, f.park, f.tow.on)
		}
		if f.stage != h.wins[7].win.Frame || f.frame.X != fr.X+i*40 || f.frame.Y != fr.Y+i*12 || f.frame.Width != fr.Width {
			t.Fatalf("第 %d 拍：外框应跟着窗口走：舞台 %+v 窗口 %+v 外框 %+v", i, f.stage, h.wins[7].win.Frame, f.frame)
		}
	}
	fuseTicks(a, fuseStillTicks+2) // 按着不动：还没松手，还算拖着
	if !f.tow.on || f.adrift {
		t.Fatalf("还按着鼠标键时仍在拖：tow=%v adrift=%v", f.tow.on, f.adrift)
	}
	down = false
	fuseTicks(a, 2)
	if a.fuse == nil || f.adrift || f.tow.on || f.parked || f.stage != h.wins[7].win.Frame {
		t.Fatalf("松手停稳后应拖完：adrift=%v tow=%v park=%b 舞台 %+v 窗口 %+v", f.adrift, f.tow.on, f.park, f.stage, h.wins[7].win.Frame)
	}
	if f.frame.X != fr.X+200 || f.frame.Y != fr.Y+60 || f.frame.Width != fr.Width || f.frame.Height != fr.Height {
		t.Fatalf("外框应整体平移 200,60、大小不变：%+v → %+v", fr, f.frame)
	}
	if got := fusePanelRect(f.frame, 380, false); got.X != fusePanelRect(fr, 380, false).X+200 {
		t.Fatalf("侧脊的槽位应跟着外框走：%+v", got)
	}
	if f.cur.Origin != fuseTestOrigin {
		t.Fatalf("原位仍是进融合前的位置：%+v", f.cur.Origin)
	}
	a.fuseExit("测试")
	if h.wins[7].win.Frame != fuseTestOrigin {
		t.Fatalf("退出时放回进融合前的原位，不是拖到的地方：%+v", h.wins[7].win.Frame)
	}
}

// 拖着走的途中改了大小（拖边缩放）：外框改为淡出；松手停稳后拖完、合拢，外框围住窗口的新大小。
// 松手那一拍窗口还挪了一点（大小没变）：仍算拖着走，不淡出。
func TestFuseResizeWhileTowFades(t *testing.T) {
	a, _, h, _ := fuseTestApp(t)
	a.fuseEnterTarget()
	f := a.fuse
	fuseTicks(a, fuseSettleTicks)
	down := true
	fuseMouseDown = func() bool { return down }
	h.wins[7].win.Frame.X += 30
	a.fuseTick()
	down = false
	h.wins[7].win.Frame.X += 4 // 松手那一下还在滑
	a.fuseTick()
	if !f.tow.on || f.adrift || f.stage != h.wins[7].win.Frame {
		t.Fatalf("松手那一下还在动：仍跟着走、不淡出 tow=%v adrift=%v 舞台 %+v", f.tow.on, f.adrift, f.stage)
	}
	fuseTicks(a, fuseStillTicks+1)
	if f.tow.on || f.adrift || f.stage != h.wins[7].win.Frame {
		t.Fatalf("停稳后拖完：tow=%v adrift=%v", f.tow.on, f.adrift)
	}
	down = true
	h.wins[7].win.Frame.X += 20
	a.fuseTick()
	h.wins[7].win.Frame.W -= 120
	a.fuseTick()
	if !f.adrift {
		t.Fatal("拖着走的途中改了大小：外框应淡出")
	}
	down = false
	fuseTicks(a, fuseStillTicks+1)
	if f.tow.on || f.adrift || f.stage != h.wins[7].win.Frame {
		t.Fatalf("停稳后合拢、围住新大小：tow=%v adrift=%v 舞台 %+v 窗口 %+v", f.tow.on, f.adrift, f.stage, h.wins[7].win.Frame)
	}
}

// 后台跟了一步之后、下一拍之前窗口又回到了原处：那一拍看着「没动」，停稳后外框仍要对回窗口的位置，不能偏着。
func TestFuseTowJiggleRealigns(t *testing.T) {
	a, _, h, _ := fuseTestApp(t)
	a.fuseEnterTarget()
	f := a.fuse
	fuseTicks(a, fuseSettleTicks)
	orig := h.wins[7].win.Frame
	fuseMouseDown = func() bool { return true }
	moved := orig
	moved.X += 30
	a.fuseTowStep(moved) // fuseWatch 那一步
	fuseMouseDown = func() bool { return false }
	fuseTicks(a, fuseStillTicks+1)
	if f.tow.on || f.adrift || f.stage != orig {
		t.Fatalf("停稳后外框应对回窗口：tow=%v 舞台 %+v 窗口 %+v", f.tow.on, f.stage, orig)
	}
}

// 刚进融合、我们才请它挪过位置的那一小段里窗口又动了（应用自己摆的，没按鼠标键）：外框不淡出，停稳后对到它的位置。
// 这一小段里用户按着鼠标键拖它：外框跟着走。
func TestFuseMovesRightAfterEnter(t *testing.T) {
	a, _, h, _ := fuseTestApp(t)
	a.fuseEnterTarget()
	f := a.fuse
	a.fuseTick()
	stage := f.stage
	h.wins[7].win.Frame = macos.Rect{X: stage.X + 140, Y: stage.Y + 90, W: stage.W, H: stage.H}
	a.fuseTick()
	if f.adrift {
		t.Fatal("我们刚请它挪过位置：它自己再动一下不该让外框淡出")
	}
	fuseTicks(a, 5)
	if a.fuse == nil || f.stage != h.wins[7].win.Frame {
		t.Fatalf("停稳后外框应对到窗口的位置：fuse=%v 舞台=%+v", a.fuse != nil, f.stage)
	}
	fuseMouseDown = func() bool { return true }
	h.wins[7].win.Frame.X += 30
	a.fuseTick()
	if f.adrift || !f.tow.on || f.stage != h.wins[7].win.Frame {
		t.Fatalf("按着鼠标键拖它：刚进融合外框也跟着走 adrift=%v tow=%v", f.adrift, f.tow.on)
	}
}

// 应用自己挪了窗口（没按鼠标键，过了我们请它挪的那一小段）：外框淡出，停稳后合拢。
func TestFuseAppMovesWindow(t *testing.T) {
	a, _, h, now := fuseTestApp(t)
	a.fuseEnterTarget()
	f := a.fuse
	fuseTicks(a, fuseSettleTicks)
	*now = now.Add(2 * fuseAskGrace)
	h.wins[7].win.Frame.X -= 50
	fuseTicks(a, fuseStillTicks+1)
	if f.adrift || f.stage == h.wins[7].win.Frame {
		t.Fatal("刚偏开：外框先留着等它回来，也不跟过去")
	}
	*now = now.Add(fuseDriftWait)
	a.fuseTick()
	if !f.adrift {
		t.Fatal("一直没回来：外框应淡出")
	}
	fuseTicks(a, fuseStillTicks+1)
	if f.adrift || f.parked || f.stage != h.wins[7].win.Frame {
		t.Fatalf("停稳后应合拢：adrift=%v park=%b 舞台 %+v", f.adrift, f.park, f.stage)
	}
}

// 没人碰、窗口自己偏开一下又回到原处：外框留着不动，左栏一直能点。
func TestFuseDriftBack(t *testing.T) {
	a, _, h, now := fuseTestApp(t)
	a.fuseEnterTarget()
	f := a.fuse
	fuseTicks(a, fuseSettleTicks)
	*now = now.Add(2 * fuseAskGrace)
	frame, stage := f.frame, f.stage
	h.wins[7].win.Frame.X += 80
	a.fuseTick()
	h.wins[7].win.Frame.X += 40 // 动画途中位置一路在变
	a.fuseTick()
	*now = now.Add(fuseDriftWait / 2)
	h.wins[7].win.Frame = stage
	for range fuseSettleTicks {
		a.fuseTick()
		if f.adrift || f.parked {
			t.Fatal("回到原处不该淡出")
		}
	}
	*now = now.Add(2 * fuseDriftWait)
	fuseTicks(a, fuseSettleTicks)
	if f.adrift || f.frame != frame || f.stage != stage || !f.drift.at.IsZero() {
		t.Fatal("外框应一直在原处", f.frame, frame)
	}

	h.wins[7].win.Frame.X += 80
	a.fuseTick()
	fuseMouseDown = func() bool { return true } // 等的时候用户按下了：不再等
	a.fuseTick()
	if !f.adrift {
		t.Fatal("用户动手了应照旧淡出")
	}
}

// 下一个 / 上一个：跳过全屏和别的桌面的，隐藏的照旧叫回来；都不在时只提示。
func TestFuseStepSkipsAway(t *testing.T) {
	a, _, h, _ := fuseTestApp(t)
	a.fuseEnterTarget()
	for id, name := range map[uint32]string{8: "Ghostty", 9: "Claude", 10: "Alma"} {
		fuseAddWin(a, h, id, int32(id)+40, name, fuseWinB)
		a.fuseEnterTarget()
	}
	f := a.fuse
	slot := func(id uint32) *fuseSlot {
		return f.slots[slices.IndexFunc(f.slots, func(s *fuseSlot) bool { return s.ID == id })]
	}
	slices.SortFunc(f.slots, func(x, y *fuseSlot) int { return int(x.ID) - int(y.ID) })
	a.fuseSwitch(slot(7))
	slot(8).away, slot(8).absence = true, macos.FullScreen
	slot(9).away, slot(9).absence = true, macos.OtherSpace
	a.fuseNextApp()
	if f.cur.ID != 10 {
		t.Fatal("应跳过全屏和别的桌面的", f.cur.ID)
	}
	a.fusePrevApp()
	if f.cur.ID != 7 {
		t.Fatal("往回也跳过", f.cur.ID)
	}
	slot(9).absence = macos.HiddenWindow
	a.fuseNextApp()
	if f.cur.ID != 9 {
		t.Fatal("隐藏的照旧叫回来", f.cur.ID)
	}
	a.fuseSwitch(slot(7))
	for _, id := range []uint32{8, 9, 10} {
		slot(id).away, slot(id).absence = true, macos.OtherSpace
	}
	a.hudText = ""
	a.fuseNextApp()
	if f.cur.ID != 7 || a.hudText != "其他窗口不在这个桌面，点左栏图标可以叫回" {
		t.Fatal("都不在时只提示", f.cur.ID, a.hudText)
	}
}

// 侧脊藏起有几个原因时，都没了才回来：前台是别的应用期间拖边缩放完窗口，侧脊仍藏着；回到停靠的应用才出现。
func TestFuseParkReasons(t *testing.T) {
	a, _, h, _ := fuseTestApp(t)
	a.fuseEnterTarget()
	f := a.fuse
	fuseTicks(a, fuseSettleTicks)
	sys := &frontSys{front: macos.FrontApp{PID: 99}}
	a.sys = sys
	fuseTicks(a, fuseApartTicks)
	if f.park != fuseParkAway {
		t.Fatalf("前台是第三个应用：park=%b", f.park)
	}
	down := true
	fuseMouseDown = func() bool { return down }
	h.wins[7].win.Frame.W -= 80 // 拖边缩放（只挪位置的拖动不藏侧脊）
	a.fuseTick()
	if f.park != fuseParkAway|fuseParkAdrift {
		t.Fatalf("又在缩放：两个原因都记着 park=%b", f.park)
	}
	down = false
	fuseTicks(a, fuseStillTicks+1)
	if f.adrift || f.park != fuseParkAway || !f.parked {
		t.Fatalf("拖完了，前台仍是第三个应用：侧脊应仍藏着 adrift=%v park=%b", f.adrift, f.park)
	}
	sys.front.PID = 42
	a.fuseTick()
	if f.parked {
		t.Fatalf("回到停靠的应用：侧脊应回来 park=%b", f.park)
	}
}

// 融合被拖到屏幕边缘之外、侧脊的槽位不在任何一块屏上：侧脊藏起（否则系统会把它挪到别处，和外框错开）；
// 这时用快捷键叫出面板，面板收进屏内；拖回屏内侧脊再出现。
func TestFuseSpineOffScreen(t *testing.T) {
	a, _, h, _ := fuseTestApp(t)
	a.fuseEnterTarget()
	f := a.fuse
	fuseTicks(a, fuseSettleTicks)
	home := h.wins[7].win.Frame
	down := true
	fuseMouseDown = func() bool { return down }
	h.wins[7].win.Frame.X += 400 // 舞台右缘到了屏幕右缘之外，槽位整个出屏
	a.fuseTick()
	down = false
	fuseTicks(a, fuseStillTicks+1)
	slot := fusePanelRect(f.frame, fuseSpineW, false)
	if slot.X < fuseTestScreen.X+fuseTestScreen.Width {
		t.Fatalf("测试前提：槽位应整个在屏幕右缘之外 %+v", slot)
	}
	if f.adrift || f.park != fuseParkOff {
		t.Fatalf("槽位不在屏上：侧脊应藏起 adrift=%v park=%b", f.adrift, f.park)
	}
	a.fuseSetOpen(true)
	if got := a.fusePanelBounds(); !fuseInside(got, fuseTestWork) {
		t.Fatalf("叫出来的面板应收进屏内：%+v", got)
	}
	a.fuseTick()
	if f.parked {
		t.Fatalf("面板展开着（已收进屏内）不算藏起 park=%b", f.park)
	}
	a.fuseSetOpen(false)
	a.fuseTick()
	if f.park != fuseParkOff {
		t.Fatalf("收回后槽位仍不在屏上：应接着藏 park=%b", f.park)
	}
	down = true
	h.wins[7].win.Frame = home
	a.fuseTick()
	down = false
	fuseTicks(a, fuseStillTicks+1)
	if f.parked {
		t.Fatalf("拖回屏内：侧脊应回来 park=%b", f.park)
	}
}

// 窗口的大小和舞台对不上、停稳之后：外框围得住就改成正好围住它（应用按字符格对齐、用户缩放了窗口）；
// 拖着缩放的途中不改，松手才改。
func TestFuseRewrapsAfterResize(t *testing.T) {
	a, _, h, _ := fuseTestApp(t)
	a.fuseEnterTarget()
	f := a.fuse
	stage := f.stage
	h.wins[7].win.Frame = macos.Rect{X: stage.X, Y: stage.Y, W: stage.W - 6, H: stage.H - 11} // 终端按字符格对齐：比舞台小一点
	fuseTicks(a, fuseStillTicks+2)
	if f.stage != h.wins[7].win.Frame {
		t.Fatalf("应用自己调小了一点：外框应改成正好围住它：舞台 %+v 窗口 %+v", f.stage, h.wins[7].win.Frame)
	}
	down := true
	fuseMouseDown = func() bool { return down }
	want := macos.Rect{X: f.stage.X, Y: f.stage.Y, W: 700, H: 500}
	h.wins[7].win.Frame = want
	before := f.frame
	fuseTicks(a, 8)
	if f.frame != before {
		t.Fatalf("还按着鼠标（正在缩放）：外框先不改大小：%+v", f.frame)
	}
	down = false
	fuseTicks(a, 2)
	if f.stage != want || a.fuse == nil {
		t.Fatalf("松手后外框应围住新的大小：舞台 %+v", f.stage)
	}
	if got := fuseHug(int(want.X), int(want.Y), 700, 500); f.frame != got {
		t.Fatalf("外框应是 %+v：%+v", got, f.frame)
	}
}

// 用户把窗口最大化 / 贴到屏幕半边（外框围不住了）：外框占窗口想要的那块，窗口退进舞台；只请它一次。
func TestFuseRefitsWhenTooBig(t *testing.T) {
	a, _, h, now := fuseTestApp(t)
	a.fuseEnterTarget()
	f := a.fuse
	fuseTicks(a, fuseSettleTicks)
	*now = now.Add(5 * time.Second) // 离我们上次改它的大小已经很久：这次是用户弄的
	half := macos.Rect{X: 0, Y: 25, W: 756, H: 920}
	h.wins[7].win.Frame = half // 贴到左半屏
	fuseTicks(a, fuseStillTicks+2)
	if f.frame != (mygo.Rectangle{X: 0, Y: 25, Width: 756, Height: 920}) {
		t.Fatalf("外框应占左半屏：%+v", f.frame)
	}
	if h.wins[7].win.Frame != f.stage {
		t.Fatalf("窗口应退进舞台：窗口 %+v 舞台 %+v", h.wins[7].win.Frame, f.stage)
	}
	// 应用不肯（最小宽度比舞台大）：再最大化一次，只请一次，之后不催
	*now = now.Add(5 * time.Second)
	h.wins[7].minW = 1500
	h.wins[7].win.Frame = fuseRectOf(fuseTestWork)
	sets := len(h.calls)
	fuseTicks(a, 30)
	if n := len(h.calls) - sets; n != 1 {
		t.Fatalf("应用不肯时只请一次：请了 %d 次", n)
	}
	if a.fuse == nil || f.frame != fuseTestWork {
		t.Fatalf("外框占整个可用区域，不退出：%+v", f.frame)
	}
}

// 换了桌面（或别的应用进了全屏）：外框和停靠的窗口一起不在屏上——不是窗口没了，不退出，侧脊让开，回来再出现。
func TestFuseSpaceSwitchParks(t *testing.T) {
	a, _, h, _ := fuseTestApp(t)
	h.wins[900] = &fakeWin{win: macos.Win{ID: 900, PID: 1}} // 充当外框窗口
	h.order = append(h.order, 900)
	a.fuseEnterTarget()
	f := a.fuse
	f.frameID = 900
	fuseTicks(a, fuseSettleTicks)
	h.wins[7].hidden, h.wins[900].hidden = true, true
	fuseTicks(a, fuseLostTicks*3)
	if a.fuse == nil || !f.parked {
		t.Fatalf("换桌面不应退出融合，侧脊应让开：fuse=%v parked=%v", a.fuse != nil, f.parked)
	}
	a.fuseSetOpen(true) // 在别的桌面用快捷键叫出面板，再收回：不该留一条孤零零的侧脊，下次回来照常
	a.fuseSetOpen(false)
	h.wins[7].hidden, h.wins[900].hidden = false, false
	a.fuseTick()
	if a.fuse == nil || f.parked {
		t.Fatal("回到原桌面侧脊应再出现")
	}
	h.wins[7].hidden = true // 外框还在屏上、只有应用窗口不见了：是被隐藏 / 最小化，留在融合里标「已隐藏」（用户 2026-12-15）
	fuseTicks(a, fuseLostTicks+25)
	if a.fuse == nil || len(f.slots) != 1 || f.slots[0].absence != macos.HiddenWindow {
		t.Fatal("只有应用窗口藏起来：留在融合里并标已隐藏")
	}
}

// 「截图时隐藏 Toskr」：截图期间外框和侧脊藏起，轮询不把它们叫回来、不误判；截完回到侧脊。
func TestFuseShotHide(t *testing.T) {
	a, _, h, _ := fuseTestApp(t)
	a.fuseEnterTarget()
	f := a.fuse
	a.fuseSetOpen(true)
	a.fuseShotHide()
	if !f.shot || f.open {
		t.Fatal("截图时应收回并标记藏起")
	}
	h.wins[7].hidden = true // 截图遮罩盖着时不判断窗口在不在
	fuseTicks(a, fuseLostTicks*2)
	if a.fuse == nil {
		t.Fatal("截图期间不应退出融合")
	}
	h.wins[7].hidden = false
	a.fuseShotShow()
	if f.shot {
		t.Fatal("截完应解除")
	}
	a.fuseShotShow() // 没在截图时调用无效
	a.fuse = nil
	a.fuseShotHide()
	a.fuseShotShow()
}

// 横栏布局下进融合：展开的面板按竖栏画；退出后回到横栏。
func TestFuseOverridesBarLayout(t *testing.T) {
	a, _, _, _ := fuseTestApp(t)
	a.patchSettings(func(s *store.Settings) { s.SidebarEdge = "bottom" })
	if !a.hbar() {
		t.Fatal("前提：横栏布局")
	}
	a.fuseEnterTarget()
	if a.hbar() {
		t.Fatal("融合时应按竖栏画")
	}
	a.fuseExit("测试")
	if !a.hbar() {
		t.Fatal("退出后应回到横栏")
	}
}

// 轨道上的退出按钮：点了退出融合，窗口放回原位。
func TestFuseRailExitButton(t *testing.T) {
	a, _, h, _ := fuseTestApp(t)
	a.fuseEnterTarget()
	tt := ui.NewTester(a.fuseFrameView, 900, 560)
	tt.Frame()
	tt.Frame()
	if err := tt.Click("退出融合，全部放回原位"); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	if a.fuse != nil || h.wins[7].win.Frame != fuseTestOrigin {
		t.Fatalf("点退出按钮应退出并放回原位：fuse=%v 窗口=%+v", a.fuse != nil, h.wins[7].win.Frame)
	}
}

// 悬停：光标在侧脊上停满两拍展开；移开满 0.3 秒收回；等确认 / 菜单开着不收；程序展开的要光标进过一次才按移开收回。
func TestFuseHover(t *testing.T) {
	a, _, _, now := fuseTestApp(t)
	a.fuseEnterTarget()
	f := a.fuse
	slot := fusePanelRect(f.frame, 380, false)
	at := func(x, y int) { fuseCursor = func() mygo.Point { return mygo.Point{X: x, Y: y} } }
	onSpine := func() { at(slot.X+slot.Width/2, slot.Y+20) }
	away := func() { at(f.frame.X+400, f.frame.Y+400) }
	at(slot.X+slot.Width/2, slot.Y+slot.Height-22)
	fuseTicks(a, fuseHoverTicks+1)
	if f.open {
		t.Fatal("在融合工具上悬停不应覆盖按钮")
	}

	// 靠舞台的那一侧不算悬停：去够停靠窗口右边缘时手偏进侧脊几个点，不该把面板叫出来盖住那条边
	for _, x := range []int{slot.X - 3, slot.X, slot.X + fuseHoverInset - 1} {
		at(x, slot.Y+20)
		for range 5 {
			a.fuseTick()
		}
		if f.open {
			t.Fatalf("光标在侧脊靠舞台一侧（x=%d，槽位从 %d 起）不应展开", x, slot.X)
		}
	}
	onSpine()
	a.fuseTick()
	if f.open {
		t.Fatal("路过一拍不应展开")
	}
	away()
	a.fuseTick()
	onSpine()
	a.fuseTick()
	if f.open {
		t.Fatal("中途离开过，计数应重来")
	}
	a.fuseTick()
	if !f.open {
		t.Fatal("停满两拍应展开")
	}
	open := fusePanelRect(f.frame, 380, true)
	at(open.X+10, open.Y+200) // 展开后面板向左长出去的部分也算在面板里
	*now = now.Add(time.Second)
	fuseTicks(a, 3)
	if !f.open {
		t.Fatal("光标在展开的面板上不应收回")
	}
	away()
	a.fuseTick()
	*now = now.Add(fuseLeaveGrace - time.Millisecond)
	a.fuseTick()
	if !f.open {
		t.Fatal("离开不满 0.3 秒不应收回")
	}
	*now = now.Add(2 * time.Millisecond)
	a.fuseTick()
	if f.open {
		t.Fatal("离开满 0.3 秒应收回")
	}

	// 等用户确认 / 菜单开着：移开不收
	confirm := func(on bool) {
		a.pending = nil
		if on {
			a.pending = []store.Note{{ID: "等确认"}}
		}
	}
	for _, hold := range []func(on bool){confirm, func(on bool) { a.menuOpen = on }} {
		onSpine()
		fuseTicks(a, fuseHoverTicks)
		hold(true)
		away()
		a.fuseTick()
		*now = now.Add(time.Second)
		a.fuseTick()
		if !f.open {
			t.Fatal("等确认 / 菜单开着时不应收回")
		}
		hold(false)
		a.fuseTick()
		*now = now.Add(time.Second)
		a.fuseTick()
		if f.open {
			t.Fatal("解除后应收回")
		}
	}

	// 程序展开（快捷键、发送确认）：光标没进过面板，不按移开收回
	away()
	a.fuseSetOpen(true)
	*now = now.Add(time.Minute)
	fuseTicks(a, 5)
	if !f.open {
		t.Fatal("程序展开后光标没进过面板，不应收回")
	}
	at(open.X+10, open.Y+200)
	a.fuseTick()
	away()
	a.fuseTick()
	*now = now.Add(time.Second)
	a.fuseTick()
	if f.open {
		t.Fatal("光标进过再离开应收回")
	}
}

// 面板的收起入口在融合时都改成收回侧脊：Esc / 开关（hidePanel）、点去别处（blurHide）、发送（hidePanelNow / yieldPanelFocus）。
func TestFuseHideMeansCollapse(t *testing.T) {
	a, _, _, _ := fuseTestApp(t)
	a.fuseEnterTarget()
	f := a.fuse
	for name, hide := range map[string]func(){"hidePanel": a.hidePanel, "blurHide": a.blurHide, "hidePanelNow": a.hidePanelNow, "yieldPanelFocus": a.yieldPanelFocus} {
		a.fuseSetOpen(true)
		hide()
		if a.fuse != f || f.open {
			t.Fatalf("%s 应收回侧脊且不退出融合", name)
		}
	}
	a.fuseSetOpen(true)
	a.pending = []store.Note{{ID: "等确认"}}
	a.blurHide()
	if !f.open {
		t.Fatal("等用户确认时点去别处不应收回")
	}
	a.pending = nil

	// 快捷键 / 双击唤出挂的「保持展开」（holdOpen）：融合里拖不动面板、解除不了，点去别处照样收回（用户 2026-12-15 报主面板关不掉）。
	// 无头测试没有面板窗口，showPanel 走不了，这里直接挂上标记。
	a.fuseSetOpen(true)
	a.holdOpen = true
	a.blurHide()
	if f.open {
		t.Fatal("融合里保持展开不应挡住点去别处收回")
	}

	// 钉住（默认保持面板展开）在融合里也不算：双击照常收回，命令面板里不出图钉
	a.pinned = true
	a.fuseSetOpen(true)
	a.toggleFromDoubleTap()
	if f.open {
		t.Fatal("钉住时双击也应收回侧脊")
	}
	if slices.ContainsFunc(a.commandItems(""), func(c cmdItem) bool { return c.id == "pin" }) {
		t.Fatal("融合时命令面板不出保持面板展开")
	}
}

// 前台换成第三个应用：侧脊让开，期间不响应悬停；回到停靠的应用再出现。
func TestFuseParksForOtherApp(t *testing.T) {
	a, _, _, _ := fuseTestApp(t)
	sys := &frontSys{front: macos.FrontApp{PID: 42}}
	a.sys = sys
	a.fuseEnterTarget()
	f := a.fuse
	sys.front.PID = 99
	fuseTicks(a, fuseApartTicks-1)
	if f.parked {
		t.Fatal("前台刚换不应立刻让开")
	}
	a.fuseTick()
	if !f.parked {
		t.Fatal("前台是别的应用满三拍应让开")
	}
	slot := fusePanelRect(f.frame, 380, false)
	fuseCursor = func() mygo.Point { return mygo.Point{X: slot.X + 20, Y: slot.Y + 100} }
	fuseTicks(a, 5)
	if f.open {
		t.Fatal("让开期间不应响应悬停")
	}
	sys.front.PID = 42
	a.fuseTick()
	if f.parked {
		t.Fatal("回到停靠的应用应再出现")
	}
	sys.front.PID = 1 // Toskr 自己在前台（设置窗、详情窗）也算
	fuseTicks(a, 6)
	if f.parked {
		t.Fatal("Toskr 自己在前台时不应让开")
	}
}

// 退出应用：只试一次放回；放不回时清单留着，下次启动按清单放回。
// 外框与停靠窗口的前后：平时高一层（窗口的影子被外框的边盖住）；有别的窗口压在外框的边上时退回普通层、紧贴停靠窗口上面；
// 窗口被拖走时到它下面。被别的东西打乱了要重排，没变不反复排。
func TestFuseFrameOrder(t *testing.T) {
	a, _, h, _ := fuseTestApp(t)
	a.fuseEnterTarget()
	f := a.fuse
	last := func() int {
		if len(fuseZLog) == 0 {
			return 0
		}
		return fuseZLog[len(fuseZLog)-1]
	}
	fuseTicks(a, 3)
	if last() != fuseZLift || len(fuseZLog) != 1 {
		t.Fatalf("平时外框高一层，且只排一次：%v", fuseZLog)
	}
	// 完全落在舞台里的窗口（应用自己的对话框）：外框在那里是洞，不用让
	in := macos.Rect{X: f.stage.X + 200, Y: f.stage.Y + 150, W: 400, H: 300}
	h.wins[8] = &fakeWin{win: macos.Win{ID: 8, PID: 42, Frame: in}}
	h.order = []uint32{8, 7}
	fuseTicks(a, 2)
	if len(fuseZLog) != 1 {
		t.Fatalf("舞台里的窗口不该让外框换层：%v", fuseZLog)
	}
	// 另一个应用的窗口压到了外框的边上：外框退到普通层，紧贴停靠窗口上面
	h.wins[9] = &fakeWin{win: macos.Win{ID: 9, PID: 99, Frame: macos.Rect{X: f.stage.X - 30, Y: f.stage.Y + 100, W: 500, H: 400}}}
	h.order = []uint32{9, 8, 7}
	a.fuseTick()
	if last() != fuseZAbove || len(fuseZLog) != 2 {
		t.Fatalf("有窗口压在外框的边上时应退到普通层：%v", fuseZLog)
	}
	fuseTicks(a, 3)
	if len(fuseZLog) != 2 {
		t.Fatalf("前后没变不该反复排：%v", fuseZLog)
	}
	// 浮动层的窗口（Toskr 的侧脊）不算
	h.wins[10] = &fakeWin{layer: 3, win: macos.Win{ID: 10, PID: 1, Frame: macos.Rect{X: f.stage.X + f.stage.W - 10, Y: f.stage.Y, W: 60, H: 300}}}
	// 用户点回停靠的应用：那个窗口到了停靠窗口后面，外框回到高一层
	h.order = []uint32{10, 8, 7, 9}
	a.fuseTick()
	if last() != fuseZLift || len(fuseZLog) != 3 {
		t.Fatalf("压边的窗口到了后面，外框应回到高一层：%v", fuseZLog)
	}
	// 外框在屏上、前后被打乱（外框本该紧贴停靠窗口上面，却排到了压边窗口的上面）：重排一次
	f.frameID = 20
	h.wins[20] = &fakeWin{win: macos.Win{ID: 20, PID: 1, Frame: fuseRectOf(f.frame)}}
	h.order = []uint32{10, 9, 20, 7}
	a.fuseTick() // 该在普通层、且位置对：排一次（换层）
	n := len(fuseZLog)
	if last() != fuseZAbove {
		t.Fatalf("应退到普通层：%v", fuseZLog)
	}
	h.order = []uint32{10, 20, 9, 7}
	a.fuseTick()
	if len(fuseZLog) != n+1 || last() != fuseZAbove {
		t.Fatalf("外框盖住了压边的窗口，应重排：%v", fuseZLog)
	}
	h.order = []uint32{10, 9, 20, 7}
	fuseTicks(a, 2)
	if len(fuseZLog) != n+1 {
		t.Fatalf("位置对了不该再排：%v", fuseZLog)
	}
	// 当前窗口被拖着走：外框跟过去，仍在它上面（不换层）
	h.order = []uint32{10, 20, 7}
	delete(h.wins, 9)
	a.fuseTick()
	n = len(fuseZLog)
	if last() != fuseZLift {
		t.Fatalf("没有压边的窗口了，外框应回到高一层：%v", fuseZLog)
	}
	h.wins[7].win.Frame.X += 300
	fuseTicks(a, 4)
	if len(fuseZLog) != n {
		t.Fatalf("窗口被拖着走时外框不换层：%v", fuseZLog)
	}
}

func TestFuseQuitAndRecover(t *testing.T) {
	a, _, h, _ := fuseTestApp(t)
	a.fuseEnterTarget()
	a.fuseQuit()
	if a.fuse != nil || h.wins[7].win.Frame != fuseTestOrigin {
		t.Fatalf("退出应用应把窗口放回原位：%+v", h.wins[7].win.Frame)
	}
	if _, err := os.Stat(fuseRestorePath()); !os.IsNotExist(err) {
		t.Fatal("放回后应删掉恢复清单")
	}

	a.fuseEnterTarget()
	stage := h.wins[7].win.Frame
	h.wins[7].busy = 1
	n := len(h.calls)
	a.fuseQuit()
	if len(h.calls) != n+1 || h.wins[7].win.Frame != stage {
		t.Fatalf("应用没答复时只试一次：调了 %d 次，窗口 %+v", len(h.calls)-n, h.wins[7].win.Frame)
	}
	if left := loadFuseRestore(fuseRestorePath()); len(left) != 1 || left[0].Origin != fuseTestOrigin {
		t.Fatalf("没放回的应留在恢复清单里：%+v", left)
	}
	_ = os.Remove(fuseResumePath()) // 像隔了很久才再打开
	a.fuseRecoverAtStart()
	if h.wins[7].win.Frame != fuseTestOrigin {
		t.Fatalf("下次启动应放回原位：%+v", h.wins[7].win.Frame)
	}
}

// 侧脊：显示收件箱待发送条数；125% 缩放下 46 宽的窗口也画得下。
func TestFuseSpineView(t *testing.T) {
	a, _, _, _ := fuseTestApp(t, "一", "二", "三")
	a.fuseEnterTarget()
	for _, zoom := range append([]int{0}, store.ZoomLevels...) {
		a.patchSettings(func(s *store.Settings) { s.UIZoom = zoom })
		tt := ui.NewTester(a.panelView, fuseSpineW, 880)
		tt.Frame()
		tt.Frame()
		r, ok := tt.Find("3")
		if !ok {
			t.Fatalf("缩放 %d：侧脊应显示条数 3", zoom)
		}
		// Tester.Find 返回缩放后的窗口坐标，直接与侧脊窗口宽度比较。
		if lim := float32(fuseSpineW); r.X < 0 || r.X+r.W > lim {
			t.Fatalf("缩放 %d：条数画出了侧脊 x=%v w=%v 可用宽 %v", zoom, r.X, r.W, lim)
		}
		if _, ok := tt.Find("一"); ok {
			t.Fatalf("缩放 %d：收起时不应画面板内容", zoom)
		}
	}
	a.fuseSetOpen(true)
	tt := ui.NewTester(a.panelView, 360, 880)
	tt.Frame()
	tt.Frame()
	if _, ok := tt.Find("一"); !ok {
		t.Fatal("展开后应画面板内容")
	}
}

// 截图目检：侧脊与外框，浅色 + 深色（TOSKR_SHOT_DIR）。
func TestFuseShots(t *testing.T) {
	dir := os.Getenv("TOSKR_SHOT_DIR")
	if dir == "" {
		t.Skip("set TOSKR_SHOT_DIR")
	}
	texts := make([]string, 9)
	for i := range texts {
		texts[i] = "卡片 " + string(rune('A'+i))
	}
	for _, dark := range []bool{false, true} {
		mode := map[bool]string{false: "light", true: "dark"}[dark]
		a, _, _, _ := fuseTestApp(t, texts...)
		a.fuseEnterTarget()
		for _, zoom := range []int{0, 125} {
			a.patchSettings(func(s *store.Settings) { s.UIZoom = zoom })
			sp := ui.NewTester(a.panelView, fuseSpineW, 560)
			sp.SetDark(dark)
			sp.Frame()
			sp.Advance(time.Second)
			sp.Frame()
			save(t, filepath.Join(dir, "fuse-spine-"+mode+"-"+map[int]string{0: "100", 125: "125"}[zoom]+".png"), sp.Image())
		}
		a.patchSettings(func(s *store.Settings) { s.UIZoom = 0 })
		fr := ui.NewTester(a.fuseFrameView, 900, 560)
		fr.SetDark(dark)
		fr.Frame()
		fr.Advance(time.Second)
		fr.Frame()
		save(t, filepath.Join(dir, "fuse-frame-"+mode+".png"), fr.Image())
		// 取到色之后：应用的深浅与 Toskr 的深浅无关，各种搭配都要看
		for name, tint := range map[string]ui.Color{"appdark": ui.RGB(0x19, 0x19, 0x19), "applight": ui.RGB(0xf2, 0xef, 0xe7), "appblue": ui.RGB(0x58, 0x9e, 0xe7)} {
			a.fuse.cur.tint, a.fuse.cur.tinted = tint, true
			for view, tt := range map[string]*ui.Tester{"frame": ui.NewTester(a.fuseFrameView, 900, 560), "spine": ui.NewTester(a.panelView, fuseSpineW, 560)} {
				tt.SetDark(dark)
				tt.Frame()
				tt.Advance(time.Second)
				tt.Frame()
				save(t, filepath.Join(dir, "fuse-"+view+"-"+mode+"-"+name+".png"), tt.Image())
			}
		}
	}
}
