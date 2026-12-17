package main

import (
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"

	"github.com/toskr/native/internal/macos"
	"github.com/toskr/native/internal/store"
)

const fuseTipTitle = "新功能：融合"

// 新功能卡：新装（还没看过首启导览）不出；升级用户出一次，点「知道了」后收起并记住，重开面板也不再出。
func TestFuseEntryTip(t *testing.T) {
	base := curScheme
	t.Cleanup(func() { curScheme = base })
	for _, layout := range []string{"panel", "bar", "platinum"} {
		t.Run(layout, func(t *testing.T) {
			curScheme = base
			a, tt, _, _ := fuseTestApp(t)
			w, h := 380, 720
			switch layout {
			case "bar":
				a.patchSettings(func(s *store.Settings) { s.SidebarEdge = "bottom" })
				w, h = 1100, 320
			case "platinum":
				a.setStyleTheme("platinum")
				w = 320
			}
			tt.SetSize(w, h)
			settled(tt, false)
			if tt.HasText(fuseTipTitle) {
				t.Fatal("还没看过首启导览（新装）时不应出新功能卡")
			}
			a.patchSettings(func(s *store.Settings) { s.WelcomeTourSeen = true })
			settled(tt, false)
			if !tt.HasText(fuseTipTitle) || !tt.HasText("选择窗口") {
				t.Fatalf("升级用户第一次应看到新功能卡：%v", tt.Texts())
			}
			if !tt.HasText("把几个窗口收进一个框") || tt.HasText("并排切换") || tt.HasText("入口在本行右侧") {
				t.Fatalf("卡里只有标题、一句话和主按钮，不放步骤格和入口说明：%v", tt.Texts())
			}
			card, ok := tt.Find(fuseTipTitle)
			lens, _ := tt.Find("展开发送详情")
			if !ok || card.Y < lens.Y+lens.H {
				t.Fatalf("新功能卡应在目标行下面：卡 %+v 目标行 %+v", card, lens)
			}
			if dir := os.Getenv("TOSKR_SHOT_DIR"); dir != "" {
				for _, dark := range []bool{false, true} {
					settled(tt, dark)
					save(t, filepath.Join(dir, "fuse-entry-tip-"+layout+"-"+map[bool]string{false: "light", true: "dark"}[dark]+".png"), tt.Image())
				}
				settled(tt, false)
			}
			mustClick(t, tt, "知道了")
			settled(tt, false)
			if tt.HasText(fuseTipTitle) || !a.store.Settings().FuseEntryTipSeen {
				t.Fatal("点「知道了」后应收起并记住")
			}
			again := ui.NewTester(a.panelView, w, h)
			settled(again, false)
			if again.HasText(fuseTipTitle) {
				t.Fatal("看过后重开面板不应再出")
			}
		})
	}
}

// 点卡上的主按钮或直接点融合按钮都算看过；看完首启导览的新装用户也直接记为看过。
func TestFuseEntryTipSeenBy(t *testing.T) {
	t.Run("primary", func(t *testing.T) {
		a, tt, _, _ := fuseTestApp(t)
		a.patchSettings(func(s *store.Settings) { s.WelcomeTourSeen = true })
		settled(tt, false)
		mustClick(t, tt, "选择窗口")
		if !a.store.Settings().FuseEntryTipSeen || a.batch == nil {
			t.Fatal("主按钮应打开多选窗口并记为看过")
		}
	})
	t.Run("button", func(t *testing.T) {
		a, tt, _, _ := fuseTestApp(t)
		a.patchSettings(func(s *store.Settings) { s.WelcomeTourSeen = true })
		settled(tt, false)
		mustClick(t, tt, "融合")
		if !a.store.Settings().FuseEntryTipSeen || a.batch == nil {
			t.Fatal("直接点融合按钮也应记为看过")
		}
	})
	t.Run("tour", func(t *testing.T) {
		a, _, _, _ := fuseTestApp(t)
		a.tourOpen = true
		a.leaveTour(false)
		if st := a.store.Settings(); !st.WelcomeTourSeen || !st.FuseEntryTipSeen {
			t.Fatal("新装用户看完首启导览后不应再出新功能卡")
		}
	})
}

// 点融合按钮新进融合：外框淡进来后先开窗口总览，只开一次；已在融合中点它仍是加窗口；别的入口（快捷键、启动恢复）不开；挡太久就不开了。
func TestFuseEntryOpensOverview(t *testing.T) {
	a, tt, h, _ := fuseTestApp(t)
	a.sys = &frontSys{front: macos.FrontApp{PID: 44}} // 接入的窗口在前台，外框不藏
	for i, name := range []string{"Codex", "Claude"} {
		fuseAddWin(a, h, uint32(9+i), int32(44+i), name, fuseWinB)
	}
	mustClick(t, tt, "融合")
	mustClick(t, tt, "Codex · Codex 的窗口")
	mustClick(t, tt, "Claude · Claude 的窗口")
	mustClick(t, tt, "开始融合 · 2 个窗口")
	f := a.fuse
	if f == nil || f.overview != nil {
		t.Fatal("接入当拍不开总览：外框还没淡进来")
	}
	fuseTicks(a, fuseFreshTicks+1)
	if f.overview == nil {
		t.Fatal("外框淡进来后应先开窗口总览")
	}
	f.closeOverview()
	fuseTicks(a, 3)
	if f.overview != nil {
		t.Fatal("只开一次，收起后不再自动打开")
	}
	a.fuseEntryOpen()
	if a.batch == nil || a.batch.overview {
		t.Fatal("已在融合中点融合按钮仍是加窗口，不带总览")
	}
	a.fuseDismissBatch()

	a.fuseExit("测试")
	a.fuseEntryOpen() // 有上次组合：按钮直接恢复
	if f = a.fuse; f == nil {
		t.Fatal("按钮应恢复上次融合")
	}
	fuseTicks(a, fuseFreshTicks+2)
	if f.overview == nil {
		t.Fatal("按钮恢复上次融合后也先开总览")
	}
	f.closeOverview()
	a.fuseExit("测试")

	a.fuseStartBatch(a.fuseLastSet()) // 快捷键、启动恢复走的入口
	fuseTicks(a, fuseFreshTicks+2)
	if a.fuse == nil || a.fuse.overview != nil {
		t.Fatal("别的入口恢复不自动开总览")
	}
	a.fuseExit("测试")

	a.fuseEntryOpen()
	f = a.fuse
	f.enterOverview = fuseNow().Add(-fuseEntryOverviewMax - time.Second)
	fuseTicks(a, fuseFreshTicks+1)
	if f.overview != nil || !f.enterOverview.IsZero() {
		t.Fatal("挡太久就不再自动开")
	}
}
