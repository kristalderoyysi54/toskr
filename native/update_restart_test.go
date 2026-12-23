package main

import (
	"os"
	"slices"
	"testing"

	"github.com/egoist/mygo"

	"github.com/toskr/native/internal/store"
)

// idleRestartAgain：封存着现场时空闲自动重启，再像新进程那样起来。between 在两个进程之间执行。
func idleRestartAgain(t *testing.T, a *app, between func()) {
	t.Helper()
	stubUpdater(t, &mygo.Update{Version: "9.9.9"})
	oi, args := updateIdle, os.Args
	t.Cleanup(func() { updateIdle, os.Args = oi, args })
	updateIdle = func() float64 { return 600 }
	restarted := false
	relaunch = func(args ...string) {
		os.Args = append([]string{"toskr"}, args...)
		a.fuseQuit()
		a.fuseHideQuit()
		restarted = true
	}
	a.patchSettings(func(x *store.Settings) { x.AutoInstallUpdate, x.AutoRestartUpdate = true, true })
	a.silentUpdate()
	if a.autoRestart(); !restarted {
		t.Fatal("封存着现场也应自动重启", a.upd.waitWhy)
	}
	if between != nil {
		between()
	}
	a.hides, a.shelf, a.upd, a.lastSet = fuseHides{}, sceneShelf{}, updateState{}, nil // 新进程：内存里什么都没有
	currentVersion = func() string { return "9.9.9" }
	r := takeIdleRestart()
	if !r.on {
		t.Fatal("缺启动参数", os.Args)
	}
	a.afterIdleRestart(r)
	a.fuseHideRecover(a.fuseRecoverAtStart)
}

// 封存着现场时空闲自动重启：藏着的应用一直藏着，卡片照样恢复得了；之后用户自己退出，照旧全部放回桌面。
func TestIdleRestartKeepsScene(t *testing.T) {
	a, h := sceneTestApp(t)
	a.sceneSeal()
	shown := false
	idleRestartAgain(t, a, func() { shown = !h.hiddenApps[42] || !h.hiddenApps[43] })
	if shown || !h.hiddenApps[42] || !h.hiddenApps[43] || len(sceneLedger()) != 2 || a.hides.stay {
		t.Fatal("重启前后都应藏着", shown, h.hiddenApps, sceneLedger())
	}
	a.sceneOpen(a.sceneCards()[0].ID)
	if a.fuse == nil || !slices.Equal(fuseIDs(a.fuse), []uint32{7, 8}) || h.hiddenApps[42] || h.hiddenApps[43] || fileThere(fuseHidePath()) {
		t.Fatal("点卡片应放出应用、摆回窗口", h.hiddenApps, a.hudText)
	}
	a.sceneSeal()
	a.fuseQuit()
	a.fuseHideQuit()
	if h.hiddenApps[42] || h.hiddenApps[43] || fileThere(fuseHidePath()) {
		t.Fatal("用户自己退出时应全部放出来", h.hiddenApps)
	}
}

// 重启后卡片没了（文件读不出来）：再没有人会去放那些应用，启动时就放出来。
func TestIdleRestartLostCards(t *testing.T) {
	a, h := sceneTestApp(t)
	a.sceneSeal()
	idleRestartAgain(t, a, func() { _ = os.Remove(scenePath()) })
	if h.hiddenApps[42] || h.hiddenApps[43] || fileThere(fuseHidePath()) || len(a.hides.scopes) != 0 {
		t.Fatal("没有卡片引用的应显示回来", h.hiddenApps, a.hides.scopes)
	}
}

// 账本写不下去：新进程认不出藏着的应用，退出时照旧放出来。
func TestIdleRestartLedgerUnwritable(t *testing.T) {
	a, h := sceneTestApp(t)
	a.sceneSeal()
	if err := os.Mkdir(fuseHidePath()+".tmp", 0o700); err != nil {
		t.Fatal(err)
	}
	a.hides.stay = true
	a.fuseHideQuit()
	if h.hiddenApps[42] || h.hiddenApps[43] {
		t.Fatal("账本没写成时应显示回来", h.hiddenApps)
	}
}

// 开着「启动时恢复上次融合」：空闲自动重启前融合没开着，重启后也不替用户打开；平常启动照旧恢复。
func TestIdleRestartKeepsFusionClosed(t *testing.T) {
	a, _ := sceneTestApp(t)
	a.patchSettings(func(s *store.Settings) { s.FuseRestoreOnLaunch = true })
	fuseTicks(a, fuseSettleTicks)
	a.fuseExit("测试")
	if len(a.fuseLastSet().Members) == 0 {
		t.Fatal("应留着上次融合")
	}
	idleRestartAgain(t, a, nil)
	if a.fuse != nil || a.batch != nil {
		t.Fatal("用户不在，不该打开融合")
	}
	a.upd.idleBoot = false
	if a.fuseRecoverAtStart(); a.fuse == nil && a.batch == nil {
		t.Fatal("平常启动应恢复上次融合")
	}
}
