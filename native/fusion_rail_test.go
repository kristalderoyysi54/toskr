package main

import (
	"image"
	"os"
	"path/filepath"
	"slices"
	"testing"

	"github.com/egoist/mygo/ui"
)

func TestFuseRailSort(t *testing.T) {
	a, _, h, _ := fuseTestApp(t)
	a.fuseEnterTarget()
	fuseAddWin(a, h, 8, 43, "Ghostty", fuseWinB)
	a.fuseEnterTarget()
	fuseAddWin(a, h, 9, 44, "Linear", fuseWinC)
	a.fuseEnterTarget()
	f := a.fuse
	tt := ui.NewTester(a.fuseFrameView, 900, 560)
	settled(tt, false)
	before := len(h.calls)
	drag(t, tt, "Cursor · 空闲", "Linear · 空闲", 0)
	if got := fuseIDs(f); !slices.Equal(got, []uint32{8, 9, 7}) || f.cur.ID != 9 || len(h.calls) != before {
		t.Fatalf("拖动只应改变图标顺序：%v 当前=%d 调用=%v", got, f.cur.ID, h.calls[before:])
	}
	a.fuseNextApp()
	if f.cur.ID != 7 {
		t.Fatalf("应按新顺序切到 Cursor，实际=%d", f.cur.ID)
	}
	a.fusePrevApp()
	if f.cur.ID != 9 {
		t.Fatalf("应按新顺序切回 Linear，实际=%d", f.cur.ID)
	}
	drag(t, tt, "Linear · 空闲", "Ghostty · 空闲", 0)
	if got := fuseIDs(f); !slices.Equal(got, []uint32{9, 8, 7}) || f.cur.ID != 9 {
		t.Fatalf("当前图标也应能向上拖：%v 当前=%d", got, f.cur.ID)
	}
	tt.Press(22, 27)
	tt.Move(22, 100)
	tt.Move(150, 100)
	tt.Release(150, 100)
	tt.Frame()
	if got := fuseIDs(f); !slices.Equal(got, []uint32{9, 8, 7}) || a.fuse != f {
		t.Fatalf("拖出轨道应取消排序并保留关联：%v", got)
	}
}

func TestFuseRailMenu(t *testing.T) {
	a, _, h, _ := fuseTestApp(t)
	a.fuseEnterTarget()
	fuseAddWin(a, h, 8, 42, "Cursor", fuseWinB)
	a.fuseEnterTarget()
	f := a.fuse
	tt := ui.NewTester(a.fuseFrameView, 900, 560)
	settled(tt, false)
	detach := func(label string, item ...string) {
		t.Helper()
		if err := tt.RightClick(label); err != nil {
			t.Fatal(err)
		}
		tt.Move(160, 50)
		if err := tt.ChooseMenuItem(item...); err != nil {
			t.Fatal(err)
		}
		settled(tt, false) // 移走后其余各格滑到新位置，停稳再点
	}
	before := len(h.calls)
	detach("Cursor · 2 个窗口 · 空闲", "移除", "main.go")
	if got := fuseIDs(f); !slices.Equal(got, []uint32{8}) || f.cur.ID != 8 || slices.Contains(h.calls[before:], "raise") {
		t.Fatalf("同应用仅分离菜单里选的窗口，保持原来的前台：%v 调用=%v", got, h.calls[before:])
	}
	if h.wins[7].win.Frame != fuseTestOrigin || h.wins[8].win.Frame != f.stage || !slices.Equal(fuseListed(t), []uint32{8}) {
		t.Fatal("应把所选窗口放回原位并从恢复清单移除，保留另一个窗口")
	}
	detach("Cursor · 空闲", "移除")
	if a.fuse != nil || h.wins[8].win.Frame != fuseWinB {
		t.Fatal("取消最后一个窗口的关联应退出融合并还原")
	}
}

func TestFuseRailShortFrame(t *testing.T) {
	a, _, h, _ := fuseTestApp(t)
	a.fuseEnterTarget()
	for i, name := range []string{"Ghostty", "Linear", "Notes", "Safari", "Xcode", "Mail", "Finder"} {
		fuseAddWin(a, h, uint32(i+8), int32(i+43), name, fuseWinB)
		a.fuseEnterTarget()
	}
	for _, dark := range []bool{false, true} {
		tt := ui.NewTester(a.fuseFrameView, 720, fuseFloorH)
		settled(tt, dark)
		tt.Scroll(22, 90, 0, 500)
		tt.Move(300, 90)
		settled(tt, dark)
		last, ok := tt.Find("Safari · 空闲")
		target, _ := tt.Find("Finder · 空闲")
		overview, hasOverview := tt.Find("窗口总览")
		exit, hasExit := tt.Find("退出融合，全部放回原位")
		if _, duplicate := tt.Find("分离当前应用，窗口放回原位"); duplicate || !hasOverview || !hasExit || overview.Y+overview.H > fuseFloorH/4 || exit.Y < fuseFloorH*3/4 {
			t.Fatalf("短窗口：总览固定在左栏顶上，退出单独在底部：总览=%v 退出=%v", overview, exit)
		}
		if !ok || last.H != 32 || last.Y < overview.Y+overview.H || last.Y+last.H > exit.Y || exit.Y+exit.H > fuseFloorH {
			t.Fatalf("短窗口应能滚到最后一格，总览和退出始终可见：末格=%v 总览=%v 退出=%v", last, overview, exit)
		}
		shot := func(name string) {
			if dir := os.Getenv("TOSKR_SHOT_DIR"); dir != "" {
				suffix := map[bool]string{false: "light", true: "dark"}[dark]
				save(t, filepath.Join(dir, "fuse-rail-"+name+"-"+suffix+".png"), tt.Image())
			}
		}
		shot("scroll")
		tt.Press(22, last.Y+16)
		tt.Move(22, last.Y+8)
		tt.Move(31, target.Y+28)
		settled(tt, dark)
		if st := a.fuse.railSort; st.active != "11" || st.over != "14" {
			t.Fatalf("滚动后应从浏览组的 Safari 拖到其他组的 Finder，实际=%s → %s", st.active, st.over)
		}
		shot("drag")
		tt.Key(0, ui.KeyEscape)
		tt.Release(31, target.Y+28)
		if f := a.fuse; f.railSort.active != "" || f.slots[len(f.slots)-1].ID != 11 {
			t.Fatal("Esc 应取消排序")
		}
	}
}

func TestFuseRailFirstHeader(t *testing.T) {
	a, _, _, _ := fuseTestApp(t)
	a.fuseEnterTarget()
	a.fuse.cur.group = "AI"
	for _, scale := range []int{1, 2} {
		for _, dark := range []bool{false, true} {
			tt := ui.NewTester(a.fuseFrameView, 480, fuseFloorH)
			tt.SetScale(float32(scale))
			settled(tt, dark)
			icon, ok := tt.Find("Cursor · 空闲")
			if !ok {
				t.Fatal("缺少首个应用图标")
			}
			tt.Move(icon.X+16, icon.Y+16)
			settled(tt, dark)
			if dir := os.Getenv("TOSKR_SHOT_DIR"); dir != "" {
				name := map[bool]string{true: "dark", false: "light"}[dark]
				save(t, filepath.Join(dir, "first-"+name+"-"+itoa(scale)+".png"), tt.Image().SubImage(image.Rect(0, 0, 72*scale, 92*scale)))
			}
			title, ok := tt.Find("AI")
			after, _ := tt.Find("Cursor · 空闲")
			if !ok || title.H != 12 || title.Y < fusePad+4+2 || title.Y+title.H > icon.Y-2 || icon != after {
				t.Errorf("%d 倍深色=%v，标题在可见区和图标之间应保留上下间距，标题=%v 图标=%v → %v", scale, dark, title, icon, after)
			}
		}
	}
}
