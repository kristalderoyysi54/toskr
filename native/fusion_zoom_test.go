package main

import (
	"slices"
	"testing"
	"time"

	"github.com/egoist/mygo"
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

// 融合选项菜单：「最大化」铺满，菜单随之变成「还原」，再选回到原来大小。
func TestFuseZoomMenu(t *testing.T) {
	a, tt, h, _ := fuseTestApp(t)
	fuseAddWin(a, h, 8, 43, "Ghostty", fuseWinB)
	a.fuseEnterTarget()
	f := a.fuse
	start := f.frame
	a.fuseSetOpen(true)
	openFuseEntry(t, tt, fuseOpenMenu...)
	if err := tt.ChooseMenuItem("最大化"); err != nil {
		t.Fatal(err)
	}
	if f.frame != fuseTestWork {
		t.Fatalf("菜单最大化未铺满 %+v", f.frame)
	}
	restore := slices.Clone(fuseOpenMenu)
	restore[slices.Index(restore, "最大化")] = "还原"
	a.fuseSetOpen(true)
	openFuseEntry(t, tt, restore...)
	if err := tt.ChooseMenuItem("还原"); err != nil {
		t.Fatal(err)
	}
	if f.frame != start {
		t.Fatal("菜单还原未回到原来大小", f.frame, start)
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
