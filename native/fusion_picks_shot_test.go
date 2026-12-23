package main

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/egoist/mygo/ui"
)

// 本轮新增界面的浅深色渲染：设置页的三个融合快捷键、左栏的「久无动静」与退出图标、带操作钮的气泡。
// 平时只核对关键文字在；设了 TOSKR_SHOT_DIR 时落盘截图供目检。
func TestFusePicksShots(t *testing.T) {
	home := agentTestHome(t)
	for _, dir := range []string{".claude", ".gemini"} { // 装了 Claude Code 和 Gemini CLI，没装 Codex
		if err := os.MkdirAll(filepath.Join(home, dir), 0o755); err != nil {
			t.Fatal(err)
		}
	}
	if err := os.WriteFile(filepath.Join(home, ".gemini", "settings.json"), []byte("{}\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	a, _, h, now := fuseTestApp(t)
	if err := agentKindOf("claude").install(); err != nil { // 夹具换过事件文件的位置：在它之后装，命令才对得上
		t.Fatal(err)
	}
	agentStateCache.v = nil
	dir := os.Getenv("TOSKR_SHOT_DIR")
	shot := func(name string, dark bool, tt *ui.Tester) {
		if dir != "" {
			save(t, filepath.Join(dir, name+"-"+map[bool]string{false: "light", true: "dark"}[dark]+".png"), tt.Image())
		}
	}
	for _, dark := range []bool{false, true} {
		a.setJump = "快捷键"
		set := ui.NewTester(a.settingsView, 1040, 900)
		settled(set, dark)
		for _, want := range []string{"进入 / 退出", "加入前台窗口", "移除当前窗口", "上一个应用", "下一个应用", "最大化 / 还原"} {
			if _, ok := set.Find(want); !ok {
				t.Fatalf("快捷键页应有 %q：%v", want, set.Texts())
			}
		}
		shot("set-fuse-keys", dark, set)

		a.setJump = "融合"
		a.bark.loaded = true // 无头测试不读钥匙串：按「没设置过 Bark」画
		set = ui.NewTester(a.settingsView, 1040, 760)
		settled(set, dark)
		for _, want := range []string{"Claude Code", "Codex", "Gemini CLI", "等第一次上报", "未安装", "接入", "手机推送（Bark）", "离线文字识别", "启动时恢复上次融合"} {
			if _, ok := set.Find(want); !ok {
				t.Fatalf("融合页应有 %q：%v", want, set.Texts())
			}
		}
		shot("set-fuse-agents", dark, set)
	}

	a.fuseEnterTarget()
	fuseAddWin(a, h, 8, 43, "Ghostty", fuseWinB)
	a.fuseEnterTarget()
	f := a.fuse
	a.fuseSwitch(f.slots[0])
	f.agents.sess = map[string]*fuseSess{"claude:s1": {agent: "claude", pid: 500, state: fuseRun, at: *now, window: 8, bound: true}}
	a.fuseOwned(map[int32]int32{500: 43}, nil)
	*now = now.Add(fuseStaleAfter + 1)
	fuseTicks(a, 1)
	for _, dark := range []bool{false, true} {
		tt := ui.NewTester(a.fuseFrameView, 520, 360)
		settled(tt, dark)
		if _, ok := tt.Find("Ghostty · 久无动静"); !ok {
			t.Fatalf("左栏应标久无动静：%v", tt.Texts())
		}
		shot("fuse-rail-stale", dark, tt)
	}

	a.showHUD("info", "Ghostty 开了新窗口")
	a.hudOfferAction("加入融合", "plus", func() {})
	for _, dark := range []bool{false, true} {
		hv := ui.NewTester(a.hudView, hudW, hudH+28)
		settled(hv, dark)
		if _, ok := hv.Find("加入融合"); !ok {
			t.Fatalf("气泡应带操作钮：%v", hv.Texts())
		}
		shot("hud-action", dark, hv)
	}
	a.showHUDUndo("info", "已从融合移除 Ghostty", func() {})
	for _, dark := range []bool{false, true} {
		hv := ui.NewTester(a.hudView, hudW, hudH)
		settled(hv, dark)
		shot("hud-detach-undo", dark, hv)
	}
}

// 快捷键页融合各行去掉说明后，搜「融合」仍能搜到各行；改名后的「手机推送（Bark）」「离线文字识别」能搜到。
func TestFuseSettingsSearch(t *testing.T) {
	agentTestHome(t)
	a, _, _, _ := fuseTestApp(t)
	set := ui.NewTester(a.settingsView, 1040, 1400)
	for q, want := range map[string][]string{
		"融合":   {"进入 / 退出", "加入前台窗口", "移除当前窗口", "上一个应用", "下一个应用", "最大化 / 还原", "启动时恢复上次融合"},
		"Bark": {"手机推送（Bark）"},
		"文字识别": {"离线文字识别"},
	} {
		a.setQuery = q
		set.Frame()
		for _, w := range want {
			if _, ok := set.Find(w); !ok {
				t.Fatalf("搜 %q 应有 %q：%v", q, w, set.Texts())
			}
		}
	}
	a.setQuery = "融合"
	set.Frame()
	if _, ok := set.Find("融合：进入 / 退出"); ok {
		t.Fatal("搜索用的 tip 不应显示在行上")
	}
}
