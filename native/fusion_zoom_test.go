package main

import (
	"testing"
	"time"

	"github.com/egoist/mygo"
	"github.com/egoist/mygo/ui"
)

// 快捷键 / 菜单：按外框所在屏幕最大化，再按还原到原来的位置和大小；窗口跟着退进舞台。
func TestFuseZoomKey(t *testing.T) {
	a, h := splitTestApp(t)
	f := a.fuse
	start := f.frame
	if s := hotkeySlots[8]; s.id != "fusezoom" || !s.fused() {
		t.Fatal("最大化快捷键应只在融合开着时注册", s.id)
	}
	a.fuseZoomKey()
	if f.frame != fuseTestWork || f.resize != nil || h.wins[f.cur.ID].win.Frame != f.stage {
		t.Fatalf("快捷键未铺满外框所在屏幕 %+v", f.frame)
	}
	a.fuseZoomKey()
	if f.frame != start || h.wins[f.cur.ID].win.Frame != f.stage {
		t.Fatal("再按未还原", f.frame, start)
	}
	f.park = fuseParkSpace // 外框不在当前桌面
	a.fuseZoomKey()
	f.park = 0
	fuseMouseDown = func() bool { return true } // 正按着鼠标拖别的东西
	a.fuseZoomKey()
	fuseMouseDown = func() bool { return false }
	f.cur.away = true // 当前窗口暂时不在
	a.fuseZoomKey()
	if f.frame != start || f.resize != nil {
		t.Fatal("手势进行中、不在当前桌面、当前窗口不在时不应缩放", f.frame)
	}
}

// 应用自己把窗口最大化（⌥ 点绿灯 / 系统「填充」）：外框铺满，双击 / 快捷键回到它动之前的位置和大小，不是默认居中大小。
func TestFuseZoomRestoresAfterAppMaximize(t *testing.T) {
	a, _, h, now := fuseTestApp(t)
	a.fuseEnterTarget()
	f := a.fuse
	fuseTicks(a, fuseSettleTicks)
	start := f.frame
	start.X, start.Y = start.X+11, start.Y+9
	start.Width, start.Height = start.Width-120, start.Height-80
	a.fuseMoveTo(start)
	h.wins[7].win.Frame = f.stage
	fuseTicks(a, fuseStillTicks+2)
	if f.frame != start {
		t.Fatalf("准备阶段外框应停在 %+v，实际 %+v", start, f.frame)
	}
	*now = now.Add(5 * time.Second) // 离我们上次改它的大小已经很久：这次是用户弄的
	full := fuseRectOf(fuseTestWork)
	full.X, full.Y, full.W, full.H = full.X+8, full.Y+8, full.W-16, full.H-16 // 系统平铺留了边距
	h.wins[7].win.Frame = full
	fuseTicks(a, fuseStillTicks+2)
	if f.frame != fuseTestWork || h.wins[7].win.Frame != f.stage {
		t.Fatalf("应用最大化后外框应铺满可用区域 %+v", f.frame)
	}
	if got := f.zoomTarget(fuseTestWork); got != start {
		t.Fatalf("还原目标应是最大化之前的外框 %+v，实际 %+v", start, got)
	}
	a.fuseZoomKey()
	if f.frame != start || h.wins[7].win.Frame != f.stage {
		t.Fatal("未还原到最大化之前", f.frame, start)
	}
}

// 基本铺满也算已最大化（应用按字符格取整）；小屏上的默认外框（离边 2×fuseMargin）不算。
func TestFuseZoomTargetSlack(t *testing.T) {
	work := mygo.Rectangle{X: 0, Y: 25, Width: 1512, Height: 920}
	normal, _ := fuseFrameRect(work)
	unzoom := mygo.Rectangle{X: 100, Y: 100, Width: 900, Height: 600}
	f := &fusion{frame: mygo.Rectangle{X: 0, Y: 25, Width: 1512 - 9, Height: 920 - 17}, zoomed: work, unzoom: unzoom}
	if got := f.zoomTarget(work); got != unzoom {
		t.Fatalf("取整后略小于可用区域仍应还原：%+v", got)
	}
	f = &fusion{frame: work}
	if got := f.zoomTarget(work); got != normal {
		t.Fatalf("没有还原记录时回默认大小：%+v", got)
	}
	f = &fusion{frame: normal}
	if got := f.zoomTarget(work); got != work {
		t.Fatalf("默认外框不应被当成已最大化：%+v", got)
	}
	if !fuseFills(work, work) {
		t.Fatal("铺满可用区域应算铺满")
	}
}

// viewMenuPick：悬停左栏视图按钮，在小卡里点标签是 label 的那格。
func viewMenuPick(t *testing.T, a *app, label string) {
	t.Helper()
	f := a.fuse
	tt := ui.NewTester(a.fuseFrameView, f.frame.Width, f.frame.Height)
	settled(tt, false)
	hoverViewMenu(t, a, tt)
	rect := f.viewMenu.rect
	if !viewMenuInRegion(f, rect) || rect.Y+rect.Height > f.frame.Height || rect.X+rect.Width > f.frame.Width {
		t.Fatalf("小卡应整张在外框里、接鼠标 %+v 外框 %+v", rect, f.frame)
	}
	if err := tt.Click(label); err != nil {
		t.Fatal(err, tt.Texts())
	}
	if f.viewMenu != nil || viewMenuInRegion(f, rect) {
		t.Fatal("点完应收起小卡、撤掉接鼠标的区域")
	}
}

// 左栏视图按钮的小卡：「最大化」铺满，那一格随之变成「还原」，再点回到原来大小。不改按钮记住的视图，也不展开侧脊。
func TestFuseZoomMenu(t *testing.T) {
	a, _, h, _ := fuseTestApp(t)
	fuseAddWin(a, h, 8, 43, "Ghostty", fuseWinB)
	a.fuseEnterTarget()
	f := a.fuse
	start := f.frame
	viewMenuPick(t, a, "最大化融合外框")
	if f.frame != fuseTestWork {
		t.Fatalf("最大化未铺满 %+v", f.frame)
	}
	viewMenuPick(t, a, "还原融合外框")
	if f.frame != start {
		t.Fatal("还原未回到原来大小", f.frame, start)
	}
	if a.fuseViewPick != fuseViewNone || f.open || f.overview != nil || f.focus != nil {
		t.Fatal("改外框大小不该动视图和侧脊", a.fuseViewPick)
	}
}

// 最矮最窄的外框：小卡缩进外框里，四格都点得到。
func TestFuseViewMenuSmallFrame(t *testing.T) {
	a, _, _, _ := fuseTestApp(t)
	a.fuseEnterTarget()
	f := a.fuse
	a.fuseReframe(f, &fuseResize{work: fuseTestWork, want: mygo.Rectangle{X: 100, Y: 100, Width: fuseFloorW, Height: fuseFloorH}}, "测试")
	if f.frame.Width != fuseFloorW || f.frame.Height != fuseFloorH {
		t.Fatal("准备：外框应缩到最小", f.frame)
	}
	viewMenuPick(t, a, "在屏幕上居中")
	if f.frame != fuseTileRect(fuseTestWork, fuseTileCenter) {
		t.Fatal("未居中", f.frame)
	}
}

// 按着标题栏把窗口拖到屏幕顶部、系统铺满（macOS 平铺）：外框铺满，还原回拖之前的位置，不是松手时外框被带到的地方。
func TestFuseZoomRestoresAfterDragToTop(t *testing.T) {
	a, _, h, now := fuseTestApp(t)
	a.fuseEnterTarget()
	f := a.fuse
	fuseTicks(a, fuseSettleTicks)
	start := f.frame
	*now = now.Add(5 * time.Second)
	down := true
	fuseMouseDown = func() bool { return down }
	w := h.wins[7].win.Frame
	w.X, w.Y = w.X+60, fuseRectOf(fuseTestWork).Y // 拖到菜单栏下沿
	h.wins[7].win.Frame = w
	fuseTicks(a, 2)
	if !f.tow.on || f.frame == start {
		t.Fatalf("拖着窗口时外框应跟着走：tow=%v %+v", f.tow.on, f.frame)
	}
	down = false
	h.wins[7].win.Frame = fuseRectOf(fuseTestWork) // 松手，系统把它铺满
	fuseTicks(a, 12)                               // 正好占满可用区域时多等几拍（防进全屏的过渡）
	if f.frame != fuseTestWork || f.tow.on {
		t.Fatalf("系统铺满后外框应铺满可用区域 %+v", f.frame)
	}
	if got := f.zoomTarget(fuseTestWork); got != start {
		t.Fatalf("还原目标应是拖之前的外框 %+v，实际 %+v", start, got)
	}
	a.fuseZoomKey()
	if f.frame != start || h.wins[7].win.Frame != f.stage {
		t.Fatal("未还原到拖之前", f.frame, start)
	}
}

// 双击留白 / 外框边时手抖 2 点：第一下不挪外框、不请应用改位置（不占着 f.resize 等它答复），第二下照常最大化。
// 应用答复慢时（异步调用排着队没跑）原来第一下就会挪外框、占住 f.resize，第二下按下落空。
func TestFuseZoomJitterDoubleClick(t *testing.T) {
	for _, where := range []string{"左栏留白", "上边"} {
		t.Run(where, func(t *testing.T) {
			a, _ := splitTestApp(t)
			f := a.fuse
			start := f.frame
			x, y := float32(22), float32(start.Height/2)
			if where == "上边" {
				x, y = float32(start.Width/2), 3
			}
			cur := mygo.Point{X: start.X + int(x), Y: start.Y + int(y)}
			fuseCursor = func() mygo.Point { return cur }
			var queued []func()
			fuseAsync = func(fn func()) { queued = append(queued, fn) } // 应用迟迟不答复
			tt := ui.NewTester(a.fuseFrameView, start.Width, start.Height)
			settled(tt, false)
			tt.Press(x, y)
			cur.X, cur.Y = cur.X+2, cur.Y+1
			tt.Move(x+2, y+1)
			tt.Release(x+2, y+1)
			if f.resize != nil || f.frame != start || len(queued) != 0 {
				t.Fatalf("手抖不应算拖：resize=%v frame=%+v 排队 %d", f.resize != nil, f.frame, len(queued))
			}
			cur.X, cur.Y = cur.X-2, cur.Y-1
			tt.ClickAt(x, y)
			for len(queued) > 0 {
				fn := queued[0]
				queued = queued[1:]
				fn()
			}
			if f.frame != fuseTestWork || f.resize != nil {
				t.Fatalf("第二下应最大化 %+v", f.frame)
			}
		})
	}
}

// 最大化着退出融合，下次从上次融合打开：外框照样铺满，双击 / 快捷键还原到最大化之前的位置，不是默认居中的大小。
// 没最大化时不记；记的还原位置对不上现在的屏幕（换了显示器）就不用，按默认外框还原。
func TestFuseZoomRestoreSurvivesExit(t *testing.T) {
	a, tt, _, _ := fuseTestApp(t)
	a.fuseEnterTarget()
	f := a.fuse
	fuseTicks(a, fuseSettleTicks)
	start := mygo.Rectangle{X: 60, Y: 70, Width: 1100, Height: 640}
	a.fuseMoveTo(start)
	a.fuseZoomKey()
	if f.frame != fuseTestWork {
		t.Fatalf("未最大化 %+v", f.frame)
	}
	reopen := func() *fusion {
		t.Helper()
		a.fuseExit("测试")
		a.lastSet = nil
		tt.Frame()
		mustClick(t, tt, "融合")
		if a.fuse == nil {
			t.Fatal("没从上次融合打开")
		}
		return a.fuse
	}
	f = reopen()
	if f.frame != fuseTestWork || f.zoomTarget(fuseTestWork) != start {
		t.Fatalf("重新打开后外框 %+v，还原目标 %+v，应为 %+v", f.frame, f.zoomTarget(fuseTestWork), start)
	}
	a.fuseZoomKey()
	if f.frame != start {
		t.Fatalf("没还原到最大化之前 %+v", f.frame)
	}
	if set, _ := a.fuseCurrentSet(); set.Unzoom != (mygo.Rectangle{}) {
		t.Fatal("没最大化时不该记还原位置", set.Unzoom)
	}
	// 记的还原位置不在现在的屏幕里：不用它，还原按默认外框
	a.fuseExit("测试")
	a.fuseSaveSet(fuseSet{Members: a.lastSet.Members, Frame: fuseTestWork, Unzoom: mygo.Rectangle{X: 4000, Y: 70, Width: 1100, Height: 640}})
	a.lastSet = nil
	tt.Frame()
	mustClick(t, tt, "融合")
	normal, _ := fuseFrameRect(fuseTestWork)
	if f = a.fuse; f == nil || f.frame != fuseTestWork || f.zoomTarget(fuseTestWork) != normal {
		t.Fatalf("对不上屏幕的还原位置不该用：还原目标 %+v", f.zoomTarget(fuseTestWork))
	}
}

// 左栏视图按钮的小卡：左半边、右半边、居中（80%）。铺过之后最大化再还原回到铺的那块（铺到屏幕会清掉之前最大化记的还原位置）。
// 铺右半边时应用不肯变窄：按右缘对齐，外框不伸出屏幕。按着鼠标时不动。
func TestFuseTileMenu(t *testing.T) {
	a, _, h, _ := fuseTestApp(t)
	fuseAddWin(a, h, 8, 43, "Ghostty", fuseWinB)
	a.fuseEnterTarget()
	f := a.fuse
	choose := func(label string) { t.Helper(); viewMenuPick(t, a, label) }
	left := mygo.Rectangle{X: 0, Y: 25, Width: 756, Height: 920}
	center := mygo.Rectangle{X: 151, Y: 117, Width: 1209, Height: 736}
	if fuseTileRect(fuseTestWork, fuseTileLeft) != left || fuseTileRect(fuseTestWork, fuseTileCenter) != center ||
		fuseTileRect(fuseTestWork, fuseTileRight) != (mygo.Rectangle{X: 756, Y: 25, Width: 756, Height: 920}) {
		t.Fatal("铺到屏幕的三块算错了")
	}
	a.fuseZoomKey() // 先最大化：铺到屏幕后还原不再回到最大化之前
	choose("铺到屏幕左半边")
	if f.frame != left || h.wins[f.cur.ID].win.Frame != f.stage || !fuseTiled(f.frame, left) {
		t.Fatalf("未铺到左半边 %+v", f.frame)
	}
	a.fuseZoomKey()
	a.fuseZoomKey()
	if f.frame != left {
		t.Fatalf("最大化再还原应回到左半边 %+v", f.frame)
	}
	choose("在屏幕上居中")
	if f.frame != center {
		t.Fatalf("未居中 %+v", f.frame)
	}
	h.wins[f.cur.ID].minW = 700 // 右半边的舞台只有 652 宽
	choose("铺到屏幕右半边")
	if right := f.frame.X + f.frame.Width; right != fuseTestWork.X+fuseTestWork.Width || f.frame.Width != 700+fuseRailW+fuseGap+fuseSpineW+fusePad {
		t.Fatalf("应用不肯变窄时应按右缘对齐：外框 %+v", f.frame)
	}
	h.wins[f.cur.ID].minW = 0
	was := f.frame
	fuseMouseDown = func() bool { return true }
	a.fuseTileFrame(fuseTileLeft)
	fuseMouseDown = func() bool { return false }
	if f.frame != was || f.resize != nil {
		t.Fatal("按着鼠标时不该铺", f.frame)
	}
}

// 并排时系统挪动的那扇会被放回原位，外框跟不过去；铺到屏幕照样能把外框铺到左半边，各扇按原比例摆进新舞台。
func TestFuseTileSplit(t *testing.T) {
	a, h := splitTestApp(t)
	f := a.fuse
	a.fuseStartSplit(f, f.slots[0], f.slots[1])
	fuseTicks(a, 8)
	if f.split == nil {
		t.Fatal("应已并排")
	}
	a.fuseTileFrame(fuseTileLeft)
	if f.frame != fuseTileRect(fuseTestWork, fuseTileLeft) || f.split == nil {
		t.Fatalf("并排时未铺到左半边 %+v", f.frame)
	}
	for _, s := range f.split.slots {
		if r := h.wins[s.ID].win.Frame; r.X < f.stage.X-1 || r.X+r.W > f.stage.X+f.stage.W+1 || r.Y < f.stage.Y-1 || r.Y+r.H > f.stage.Y+f.stage.H+1 {
			t.Fatalf("窗口 %d 没摆进新舞台：%+v 舞台 %+v", s.ID, r, f.stage)
		}
	}
}
