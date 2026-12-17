package main

import (
	"slices"
	"testing"

	"github.com/egoist/mygo"
	"github.com/egoist/mygo/ui"
)

func dragRailTo(t *testing.T, tt *ui.Tester, label string, x, y float32) {
	t.Helper()
	r, ok := tt.Find(label)
	if !ok {
		t.Fatal(label, tt.Texts())
	}
	tt.Press(r.X+r.W/2, r.Y+r.H/2)
	tt.Move(x, y)
	tt.Frame()
}

func TestFuseRailSplitDrop(t *testing.T) {
	for _, right := range []bool{false, true} {
		a, h := splitTestApp(t)
		f := a.fuse
		source, cur := f.slots[0], f.cur
		tt := ui.NewTester(a.fuseFrameView, 900, 560)
		settled(tt, false)
		x := float32(200)
		want := [2]*fuseSlot{source, cur}
		if right {
			x = 690
			want = [2]*fuseSlot{cur, source}
		}
		n := len(h.calls)
		dragRailTo(t, tt, "Cursor · 空闲", x, 180)
		if !tt.HasText(map[bool]string{false: "松开放在左侧", true: "松开放在右侧"}[right]) {
			t.Fatal("缺少选边提示", tt.Texts())
		}
		if len(h.calls) != n || f.cur != cur || f.split != nil {
			t.Fatal("未松手不能改动窗口")
		}
		tt.Release(x, 180)
		tt.Frame()
		if f.split == nil || !slices.Equal(f.split.slots, want[:]) || f.cur != source || h.order[0] != source.ID || f.matAnchor() != cur.ID {
			t.Fatalf("左右落位或焦点错误 right=%v 位置=%v 置前=%v", right, f.split, h.order)
		}
		if f.railDrag != nil || f.split.oldestRight() == right || !slices.Equal(fuseIDs(f), []uint32{7, 8}) || f.railSort.active != "" {
			t.Fatal("横拖影响了左栏顺序")
		}
	}
}

func TestFuseRailSplitReplace(t *testing.T) {
	a, h := splitTestApp(t)
	f := a.fuse
	fuseAddWin(a, h, 9, 44, "Alma", fuseWinC)
	a.fuseEnterTarget()
	fuseAddWin(a, h, 10, 45, "Notes", fuseWinB)
	a.fuseEnterTarget()
	fuseTicks(a, fuseSettleTicks)
	// 舞台放不下第三扇（每扇至少 fuseSplitPaneMin）：拖进来的替换最早加入的那扇
	a.fuseMoveTo(mygo.Rectangle{X: f.frame.X, Y: f.frame.Y, Width: 1100, Height: f.frame.Height})
	fuseTicks(a, fuseSettleTicks)
	ids := fuseIDs(f)
	tt := ui.NewTester(a.fuseFrameView, f.frame.Width, f.frame.Height)
	settled(tt, false)
	drop := func(name, hint string, x float32, l, r, active uint32) {
		t.Helper()
		dragRailTo(t, tt, name+" · 空闲", x, 170)
		if !tt.HasText(hint) {
			t.Fatal("替换提示不符", hint, tt.Texts())
		}
		tt.Release(x, 170)
		tt.Frame()
		fuseTicks(a, 8)
		if f.split == nil || f.split.slots[0].ID != l || f.split.slots[1].ID != r || f.cur.ID != active || !slices.Equal(ids, fuseIDs(f)) {
			t.Fatal("左右顺序、焦点或成员变动", f.split, f.cur.ID, fuseIDs(f))
		}
		a.lastSet = nil
		if panes, _, joined := a.fuseLastSet().Split.panes(); (joined[0] == panes[1]) != f.split.oldestRight() {
			t.Fatal("顺序未保存")
		}
	}
	drop("Cursor", "松开放在左侧", 210, 7, 10, 7)
	f.split.shares = []float64{.58, .42}
	a.fuseSwitch(f.split.slots[1])
	fuseTicks(a, 6)
	drop("Claude", "松开替换 Notes", 125, 7, 8, 8)
	drop("Alma", "松开替换 Cursor", float32(f.frame.Width-80), 9, 8, 9)
	if f.split.ratio() != .58 || h.wins[10].win.Frame != f.stage || h.wins[7].win.Frame != f.stage {
		t.Fatal("比例丢失或被替换的窗口没有回到后台")
	}
}

func TestFuseRailSplitCancel(t *testing.T) {
	a, h := splitTestApp(t)
	f := a.fuse
	tt := ui.NewTester(a.fuseFrameView, f.frame.Width, f.frame.Height)
	settled(tt, false)
	n := len(h.calls)
	for _, tc := range []string{"右栏", "越界", "取消", "Esc", "当前", "发送中", "展开面板"} {
		label, x := "Cursor · 空闲", float32(240)
		if tc == "当前" {
			label = "Claude · 空闲"
		}
		dragRailTo(t, tt, label, x, 120)
		switch tc {
		case "右栏":
			x = float32(f.frame.Width - 20)
		case "越界":
			x = -10
		case "取消":
			a.dropEsc.Add(1)
		case "Esc":
			tt.Key(0, ui.KeyEscape)
		case "发送中":
			a.deliverBusy = true
		case "展开面板":
			f.open = true
			x = float32(f.frame.Width - 120)
		}
		tt.Move(x, 120)
		tt.Frame()
		if tt.HasText("松开放在左侧") || tt.HasText("松开放在右侧") {
			t.Fatal(tc, "不应提示放置")
		}
		tt.Release(x, 120)
		tt.Frame()
		a.deliverBusy, f.open = false, false
		if f.split != nil || f.railDrag != nil || f.cur.ID != 8 || len(h.calls) != n {
			t.Fatal(tc, "不应移动窗口或遗留拖动")
		}
	}
}

func TestFuseRailSplitRollback(t *testing.T) {
	a, h := splitTestApp(t)
	f := a.fuse
	fuseAddWin(a, h, 9, 44, "Alma", fuseWinC)
	a.fuseEnterTarget()
	fuseTicks(a, fuseSettleTicks)
	a.fuseStartSplit(f, f.slots[0], f.slots[1])
	fuseTicks(a, 6)
	old := f.split
	h.wins[9].minW = f.stage.W
	tt := ui.NewTester(a.fuseFrameView, f.frame.Width, f.frame.Height)
	settled(tt, false)
	dragRailTo(t, tt, "Alma · 空闲", 210, 120)
	tt.Release(210, 120)
	tt.Frame()
	if f.split != old || f.cur != old.slots[0] || h.wins[7].win.Frame != old.frames[0] || h.wins[8].win.Frame != old.frames[1] || h.wins[9].win.Frame != f.stage {
		t.Fatal("替换失败应保留原组合及尺寸")
	}
}

func TestFuseRailSplitShortAndMulti(t *testing.T) {
	a, _ := splitTestApp(t)
	f := a.fuse
	l, r := f.slots[0], f.slots[1]
	r.App, r.Bundle, r.Title = l.App, l.Bundle, "go.mod"
	tt := ui.NewTester(a.fuseFrameView, 550, fuseFloorH)
	settled(tt, true)
	dragRailTo(t, tt, "Cursor · main.go · 空闲", 110, 112)
	if !tt.HasText("Cursor · main.go") || !tt.HasText("Cursor · go.mod") || !tt.HasText("松开放在左侧") {
		t.Fatal("应显示可区分的窗口标题", tt.Texts())
	}
	tt.Move(420, 112)
	tt.Frame()
	if !tt.HasText("松开放在右侧") || tt.HasText("松开放在左侧") {
		t.Fatal("落点提示未切换")
	}
	tt.Release(420, 112)
	tt.Frame()
	if f.split == nil || !slices.Equal(f.split.slots, []*fuseSlot{r, l}) {
		t.Fatal("同应用应按窗口区分")
	}
}

func TestFuseRailSplitCovered(t *testing.T) {
	a, h := splitTestApp(t)
	f := a.fuse
	fuseAddWin(a, h, 9, 44, "Alma", fuseWinC)
	a.fuseEnterTarget()
	fuseTicks(a, fuseSettleTicks)
	a.fuseStartSplit(f, f.slots[0], f.slots[1])
	fuseTicks(a, 6)
	old := f.split
	old.joined = []*fuseSlot{old.slots[1], old.slots[0]}
	f.open = true
	// 面板覆盖了分隔线，提示应在看得到的区域展示。
	panelW := a.fusePanelHit().Width
	f.frame.Width = fuseRailW + 360 + panelW + fusePad
	tt := ui.NewTester(a.fuseFrameView, f.frame.Width, f.frame.Height)
	settled(tt, false)
	dragRailTo(t, tt, "Alma · 空闲", 140, 150)
	r, ok := tt.Find("松开替换 Cursor")
	if !ok || r.X+r.W > fuseRailW+360 {
		t.Fatal("提示被面板遮住", r, tt.Texts())
	}
	f.frame.Width -= 200
	tt.Frame()
	if tt.HasText("松开替换 Cursor") {
		t.Fatal("过窄时不应提示替换")
	}
	tt.Release(140, 150)
	tt.Frame()
	if f.split != old {
		t.Fatal("没有提示时不应执行替换")
	}
}

func TestFuseRailSplitPendingRaise(t *testing.T) {
	a, h := splitTestApp(t)
	f := a.fuse
	h.noRaise = true // 模拟系统已收到请求，前后次序还未更新
	f.matID = 15
	old := fuseSetMat
	defer func() { fuseSetMat = old }()
	var anchor uint32
	fuseSetMat = func(_ *fusion, id uint32) { anchor = id }
	tt := ui.NewTester(a.fuseFrameView, 900, 560)
	settled(tt, false)
	dragRailTo(t, tt, "Cursor · 空闲", 200, 120)
	tt.Release(200, 120)
	tt.Frame()
	a.fuseTick()
	if anchor != 0 {
		t.Fatal("置前未完成时不应把底板带到保留窗前面", anchor)
	}
	h.noRaise = false
	_ = h.Raise(7)
	a.fuseTick()
	if anchor != 8 {
		t.Fatal("置前后底板应随真实层级变化", anchor)
	}
}

func TestFuseRailSplitAfterHover(t *testing.T) {
	a, _ := splitTestApp(t)
	f := a.fuse
	tt := ui.NewTester(a.fuseFrameView, 900, 560)
	settled(tt, false)
	for _, s := range f.slots {
		r, ok := tt.Find(s.App + " · 空闲")
		if !ok {
			t.Fatal(s.App)
		}
		tt.Move(r.X+r.W/2, r.Y+r.H/2)
		tt.Frame()
		if f.preview == nil || f.preview.slot != s {
			t.Fatal("旧图标不能占用新图标的悬停", s.App)
		}
	}
	dragRailTo(t, tt, "Cursor · 空闲", 220, 120)
	if f.preview != nil || !tt.HasText("松开放在左侧") {
		t.Fatal("开始拖动应收起悬停预览并显示落点")
	}
	tt.Release(220, 120)
	tt.Frame()
	if f.split == nil {
		t.Fatal("快速滑过图标后仍应能拖入")
	}
}

func TestFuseRailSplitTargetPane(t *testing.T) {
	a, h := splitTestApp(t)
	fuseAddWin(a, h, 9, 44, "Alma", fuseWinC)
	a.fuseEnterTarget()
	fuseTicks(a, fuseSettleTicks)
	f := a.fuse
	l, r, src := f.slots[0], f.slots[1], f.slots[2]
	a.fusePlaceSplit(f, fuseSplitAt(l, r, .60, false), l, nil)
	fuseTicks(a, fuseSettleTicks)
	old := f.split
	if !fuseSplitFits(f.stage.W, f.slots) || old.oldest() != l {
		t.Fatal("测试前提：舞台能容纳三扇，左窗最早加入")
	}
	tt := ui.NewTester(a.fuseFrameView, f.frame.Width, f.frame.Height)
	settled(tt, false)
	x := float32(old.frames[1].X+old.frames[1].W/2) - float32(f.frame.X)
	drop := func() {
		t.Helper()
		dragRailTo(t, tt, "Alma · 空闲", x, 240)
		settleHint(tt)
		if !tt.HasText("松开替换 Claude") {
			t.Fatal("应按实际指向提示右窗", tt.Texts())
		}
		tourShot(t, tt, "fuse-replace-target")
		tt.Release(x, 240)
		tt.Frame()
		fuseTicks(a, 8)
		settled(tt, false)
	}
	h.wins[9].minW = old.frames[1].W + 40
	drop()
	if f.split != old || h.wins[7].win.Frame != old.frames[0] || h.wins[8].win.Frame != old.frames[1] || h.wins[9].win.Frame != f.stage || a.hudKind != "warn" {
		t.Fatal("新窗口不接受原宽度，不得挤动其他窗口", f.split, a.hudText)
	}
	h.wins[9].minW = 0
	drop()
	if !slices.Equal(f.split.slots, []*fuseSlot{l, src}) || !slices.Equal(f.split.frames, old.frames) || !slices.Equal(f.split.shares, old.shares) || !slices.Contains(f.slots, r) || h.wins[8].win.Frame != f.stage {
		t.Fatal("替换只换右窗，旧窗仍在左栏", f.split)
	}
}
