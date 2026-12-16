package main

import (
	"os"
	"path/filepath"
	"slices"
	"testing"

	"github.com/egoist/mygo/ui"
)

func TestFuseRailRemove(t *testing.T) {
	a, _, h, _ := fuseTestApp(t)
	a.fuseEnterTarget()
	fuseAddWin(a, h, 8, 42, "Cursor", fuseWinB)
	a.fuseEnterTarget()
	f := a.fuse
	tt := ui.NewTester(a.fuseFrameView, 900, 560)
	settled(tt, false)
	dragRailTo(t, tt, "Cursor · main.go · 空闲", -16, 88)
	if !slices.Equal(fuseIDs(f), []uint32{7, 8}) || h.wins[7].win.Frame != f.stage {
		t.Fatal("拖出未松手时不能分离")
	}
	tt.Release(-16, 88)
	tt.Frame()
	if !slices.Equal(fuseIDs(f), []uint32{8}) || h.wins[7].win.Frame != fuseTestOrigin || h.wins[8].win.Frame != f.stage || a.hudUndo == nil || f.railDrag != nil {
		t.Fatal("应仅还原拖出的窗口并允许撤销", fuseIDs(f))
	}
	a.hudUndo()
	if !slices.Equal(fuseIDs(f), []uint32{7, 8}) || h.wins[7].win.Frame != f.stage {
		t.Fatal("撤销应恢复原顺序和位置")
	}
}

func TestFuseRailRemoveReleasePoint(t *testing.T) {
	a, _ := splitTestApp(t)
	f := a.fuse
	tt := ui.NewTester(a.fuseFrameView, 900, 560)
	settled(tt, false)
	dragRailTo(t, tt, "Cursor · 空闲", -20, 80)
	tt.Move(170, 80)
	tt.Frame()
	if !tt.HasText("松开放在左侧") {
		t.Fatal("从框外回到舞台，应恢复并排提示")
	}
	// 最后一帧仍在提示并排，松手时已越过右边界。
	tt.Release(912, 80)
	tt.Frame()
	if f.split != nil || !slices.Equal(fuseIDs(f), []uint32{8}) {
		t.Fatal("应按松手位置移除，不能按上一帧并排")
	}
}

func TestFuseRailRemoveHint(t *testing.T) {
	a, _ := splitTestApp(t)
	f := a.fuse
	wasEN := langEN.Load()
	defer langEN.Store(wasEN)
	for _, en := range []bool{false, true} {
		langEN.Store(en)
		box := fuseRailRemoveBox(f, ui.Point{X: -12, Y: 43})
		if !fuseInside(box, fuseTestWork) {
			t.Fatal("默认边距下图标和文字应完整可见", box)
		}
		for _, dark := range []bool{false, true} {
			s := f.slots[0]
			if en {
				a.appIcons[s.Bundle] = nil
			} else {
				a.appIcons[s.Bundle] = brandIcon("cursor")
			}
			tt := ui.NewTester(func(c *ui.Context) { a.fuseRailRemoveView(c, s) }, box.Width, box.Height)
			settled(tt, dark)
			label := trAs("移除", "Remove")
			r, ok := tt.Find(label)
			if !ok || r.X < 0 || r.X+r.W > float32(box.Width) || r.Y+r.H > 34 || en && !tt.HasText("C") {
				t.Fatal("提示或无图标时的首字有误", tt.Texts(), r)
			}
			if dir := os.Getenv("TOSKR_SHOT_DIR"); dir != "" {
				save(t, filepath.Join(dir, "remove-"+label+map[bool]string{true: "-dark", false: "-light"}[dark]+".png"), tt.Image())
			}
		}
	}
}

func TestFuseRailRemoveLast(t *testing.T) {
	a, _, h, _ := fuseTestApp(t)
	a.fuseEnterTarget()
	tt := ui.NewTester(a.fuseFrameView, 900, 560)
	settled(tt, false)
	dragRailTo(t, tt, "Cursor · 空闲", 22, -30)
	tt.Release(22, -30)
	tt.Frame()
	if a.fuse != nil || h.wins[7].win.Frame != fuseTestOrigin || a.hudUndo == nil {
		t.Fatal("拖出最后一窗应退出融合并还原窗口")
	}
}

func TestFuseRailRemoveSplit(t *testing.T) {
	a, h := splitTestApp(t)
	f := a.fuse
	a.fuseStartSplit(f, f.slots[0], f.slots[1])
	fuseTicks(a, 6)
	tt := ui.NewTester(a.fuseFrameView, 900, 560)
	settled(tt, false)
	// 并排在左栏上是一格叠放图标（fusion_page.go）：从它的右键菜单逐扇移除
	if err := tt.RightClick("并排 · Cursor、Claude"); err != nil {
		t.Fatal(err, tt.Texts())
	}
	if err := tt.ChooseMenuItem("移除 Cursor"); err != nil {
		t.Fatal(err, tt.Menu())
	}
	tt.Frame()
	fuseTicks(a, 6)
	if f.split != nil || f.cur.ID != 8 || h.wins[7].win.Frame != fuseTestOrigin || h.wins[8].win.Frame != f.stage {
		t.Fatal("移除并排中的当前窗口后，另一窗应铺满", f.split, f.cur.ID, h.wins[7].win.Frame, h.wins[8].win.Frame, f.stage)
	}
}

func TestFuseRailRemoveCancel(t *testing.T) {
	for _, how := range []string{"拖回", "Esc", "外部 Esc", "系统取消", "发送中", "切换窗口"} {
		t.Run(how, func(t *testing.T) {
			a, h := splitTestApp(t)
			f := a.fuse
			tt := ui.NewTester(a.fuseFrameView, 900, 560)
			settled(tt, false)
			x := float32(-40)
			dragRailTo(t, tt, "Cursor · 空闲", x, 43)
			switch how {
			case "拖回":
				x = 22
			case "Esc":
				tt.Key(0, ui.KeyEscape)
			case "外部 Esc":
				a.dropEsc.Add(1)
			case "系统取消":
				tt.CancelPress()
			case "发送中":
				a.deliverBusy = true
			case "切换窗口":
				a.fuseSwitch(f.slots[0])
			}
			tt.Release(x, 43)
			tt.Frame()
			if f.railDrag != nil || f.railSort.active != "" || !slices.Equal(fuseIDs(f), []uint32{7, 8}) || h.wins[7].win.Frame != f.stage {
				t.Fatal("未取消移除或未清理拖动")
			}
		})
	}
}
