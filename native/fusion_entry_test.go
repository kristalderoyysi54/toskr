package main

import (
	"os"
	"path/filepath"
	"slices"
	"testing"

	"github.com/egoist/mygo/ui"

	"github.com/toskr/native/internal/store"
)

func openFuseEntry(t *testing.T, tt *ui.Tester, want ...string) {
	t.Helper()
	tt.Frame()
	if err := tt.Click("融合选项"); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	if got := tt.Menu(); !slices.Equal(got, want) {
		t.Fatalf("融合菜单 %v，想要 %v", got, want)
	}
}

// 融合中「融合选项」菜单的各项。
var fuseOpenMenu = []string{"加入窗口", "存为组合…", "存为默认组合", "-", "封存当前现场", "现场快照…", "秒切工作台", "-", "最大化", "铺到屏幕", "移除当前窗口", "刷新外框颜色", "绑定笔记分组", "融合介绍", "-", "退出融合"}

func TestFuseEntry(t *testing.T) {
	base := curScheme
	t.Cleanup(func() { curScheme = base })
	for _, layout := range []string{"panel", "bar", "platinum"} {
		t.Run(layout, func(t *testing.T) {
			curScheme = base
			a, tt, h, _ := fuseTestApp(t)
			switch layout {
			case "bar":
				a.patchSettings(func(s *store.Settings) { s.SidebarEdge = "bottom" })
				tt.SetSize(1100, 320)
			case "platinum":
				a.setStyleTheme("platinum")
				tt.SetSize(320, 720)
			}
			fuseAddWin(a, h, 8, 43, "Ghostty", fuseWinB)
			tt.Frame()
			r, ok := tt.Find("融合")
			lens, found := tt.Find("展开发送详情")
			if !ok || !found {
				t.Fatal("目标行缺少融合按钮或发送详情入口")
			}
			if mid, row := r.Y+r.H/2, lens.Y+lens.H/2; mid < row-3 || mid > row+3 || r.X < lens.X+lens.W {
				t.Fatalf("融合应在目标行右侧：融合 %+v，目标 %+v", r, lens)
			}
			tt.Move(r.X+r.W/2, r.Y+r.H/2)
			tt.Frame()
			if cands := a.fuseStartPicker.cands; len(cands) != 2 || cands[0].title == "" {
				t.Fatalf("悬停时应预取带标题的窗口列表：%+v", cands)
			}
			for _, page := range []int{pageClip, pageNotes, pageTasks} {
				a.switchPage(page)
				openFuseEntry(t, tt, "Ghostty", "Cursor", "-", "秒切工作台")
				tt.CloseMenu()
			}
			if dir := os.Getenv("TOSKR_SHOT_DIR"); dir != "" {
				for _, dark := range []bool{false, true} {
					settled(tt, dark)
					mode := map[bool]string{false: "light", true: "dark"}[dark]
					save(t, filepath.Join(dir, "fuse-entry-"+layout+"-"+mode+".png"), tt.Image())
				}
			}

			// 当前发送目标是 Ghostty，仍可选另一个窗口开始融合。
			openFuseEntry(t, tt, "Ghostty", "Cursor", "-", "秒切工作台")
			if err := tt.ChooseMenuItem("Cursor"); err != nil {
				t.Fatal(err)
			}
			if a.fuse == nil || a.fuse.cur.ID != 7 || a.fuse.cur.Origin != fuseTestOrigin {
				t.Fatal("应选中指定窗口并记住原位")
			}
			a.fuseSetOpen(true)
			openFuseEntry(t, tt, fuseOpenMenu...)
			if err := tt.ChooseMenuItem("加入窗口", "Ghostty"); err != nil {
				t.Fatal(err)
			}
			if got := fuseIDs(a.fuse); !slices.Equal(got, []uint32{7, 8}) {
				t.Fatalf("展开面板应能继续加入新窗口，得到 %v", got)
			}
			// 融合中的菜单还能移除当前窗口、退出融合。
			openFuseEntry(t, tt, fuseOpenMenu...)
			if err := tt.ChooseMenuItem("移除当前窗口"); err != nil {
				t.Fatal(err)
			}
			if got := fuseIDs(a.fuse); !slices.Equal(got, []uint32{7}) {
				t.Fatalf("分离的应是当前窗口 8，得到 %v", got)
			}
			a.fuseSetOpen(true)
			openFuseEntry(t, tt, fuseOpenMenu...)
			if err := tt.ChooseMenuItem("退出融合"); err != nil {
				t.Fatal(err)
			}
			if a.fuse != nil {
				t.Fatal("菜单里的「退出融合」应退出")
			}
		})
	}
}

func TestFuseEntryUnavailable(t *testing.T) {
	a, tt, h, _ := fuseTestApp(t)
	h.untrusted = true
	openFuseEntry(t, tt, "融合需要辅助功能授权", "-", "秒切工作台")
	tt.CloseMenu()
	h.untrusted = false
	a.fuseEnterTarget()
	for i := range fuseMaxSlots - 1 {
		fuseAddWin(a, h, uint32(20+i), int32(50+i), "App", fuseWinB)
		a.fuseEnterTarget()
	}
	a.fuseSetOpen(true)
	openFuseEntry(t, tt, fuseOpenMenu...) // 放满了仍能分离、退出；原因写在「加入窗口」子菜单里
	if err := tt.ChooseMenuItem("加入窗口", "融合里的窗口已经放满了"); err == nil {
		t.Fatal("放满时子菜单里只有一条不可选的说明")
	}
}
