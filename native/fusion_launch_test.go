package main

import (
	"os"
	"path/filepath"
	"slices"
	"testing"

	"github.com/egoist/mygo/ui"
)

// 「启动时恢复上次融合」：默认关；开着且存着一份时启动后恢复；没存着时不打开选窗。
func TestFuseRestoreAtLaunch(t *testing.T) {
	a, _, h, _ := fuseTestApp(t)
	if a.store.Settings().FuseRestoreOnLaunch {
		t.Fatal("默认应关")
	}
	a.fuseEnterTarget()
	fuseAddWin(a, h, 8, 43, "Ghostty", fuseWinB)
	a.fuseEnterTarget()
	want := fuseIDs(a.fuse)
	a.fuseExit("测试")
	a.lastSet = nil // 像重新启动：从文件读
	a.fuseRecoverAtStart()
	if a.fuse != nil || a.batch != nil {
		t.Fatal("没开设置时启动不恢复")
	}
	st := a.store.Settings()
	st.FuseRestoreOnLaunch = true
	if err := a.store.SetSettings(st); err != nil {
		t.Fatal(err)
	}
	a.fuseRecoverAtStart()
	if a.fuse == nil || !slices.Equal(fuseIDs(a.fuse), want) {
		t.Fatal("开了设置：启动后应恢复上次融合")
	}
	a.fuseExit("测试")
	a.fuseSaveSet(fuseSet{})
	a.fuseRecoverAtStart()
	if a.fuse != nil || a.batch != nil {
		t.Fatal("没存着上次融合时不应打开选窗")
	}
}

// 设置页：窗口与外观 › 融合 里有这一行，浅深色各渲染一张。
func TestFuseLaunchSettingRow(t *testing.T) {
	agentTestHome(t) // 这一页还画「应用状态」：不读这台机器上真的 Claude / Codex 配置
	a, _, _, _ := fuseTestApp(t)
	for _, dark := range []bool{false, true} {
		a.setJump = "融合"
		set := ui.NewTester(a.settingsView, 1040, 760)
		settled(set, dark)
		for _, want := range []string{"启动时恢复上次融合", "应用状态"} {
			if _, ok := set.Find(want); !ok {
				t.Fatalf("设置页应有 %q：%v", want, set.Texts())
			}
		}
		if dir := os.Getenv("TOSKR_SHOT_DIR"); dir != "" {
			save(t, filepath.Join(dir, "set-fuse-launch-"+map[bool]string{false: "light", true: "dark"}[dark]+".png"), set.Image())
		}
	}
}
