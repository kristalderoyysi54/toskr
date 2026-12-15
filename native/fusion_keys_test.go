package main

import (
	"slices"
	"testing"

	"github.com/toskr/native/internal/macos"
	"github.com/toskr/native/internal/store"
)

func hotkeySlotOf(t *testing.T, id string) hotkeySlot {
	t.Helper()
	for _, s := range hotkeySlots {
		if s.id == id {
			return s
		}
	}
	t.Fatalf("没有快捷键 %q", id)
	return hotkeySlot{}
}

// 进入 / 退出、加入前台窗口、分离当前窗口三个快捷键默认不绑定；前两个一直可用，分离只在融合开着时注册。
func TestFuseExtraKeySlots(t *testing.T) {
	st := store.Settings{PanelHotkey: "Shift+Cmd+C"}
	toggle, add, detach := hotkeySlotOf(t, "fusion"), hotkeySlotOf(t, "fusionadd"), hotkeySlotOf(t, "fusedetach")
	for _, s := range []hotkeySlot{toggle, add, detach} {
		if got := s.get(st); got != "" {
			t.Fatalf("%s 默认不该占键：%q", s.id, got)
		}
	}
	if toggle.fused() || add.fused() || !detach.fused() {
		t.Fatal("进入 / 退出和加入在没开融合时也要能用，分离只在融合开着时注册")
	}
	if hotkeySlots[3].id != "fusenext" || hotkeySlots[4].id != "fuseprev" {
		t.Fatal("原有快捷键的序号不能变：设置页和别的测试按序号取")
	}
}

// 新快捷键不能和别的全局快捷键重复（包括换应用的默认键），清掉后让出来。
func TestFuseExtraKeysNoDuplicates(t *testing.T) {
	a, _ := testApp(t)
	toggle, add := hotkeySlotOf(t, "fusion"), hotkeySlotOf(t, "fusionadd")
	if err := a.setHotkey(toggle, "Ctrl+Alt+]"); err == nil {
		t.Fatal("不应能设成「下一个应用」的默认键")
	}
	if err := a.setHotkey(toggle, "Ctrl+Alt+F"); err != nil {
		t.Fatal(err)
	}
	if got := a.store.Settings().FuseToggleKey; got != "Ctrl+Alt+F" {
		t.Fatalf("没存下来：%q", got)
	}
	if err := a.setHotkey(add, "Ctrl+Alt+F"); err == nil {
		t.Fatal("两个快捷键不应能设成同一个键")
	}
	if err := a.setHotkey(toggle, ""); err != nil {
		t.Fatal(err)
	}
	if err := a.setHotkey(add, "Ctrl+Alt+F"); err != nil {
		t.Fatalf("清掉之后别的快捷键可以用它：%v", err)
	}
}

// 进入 / 退出：没开融合、也没有上次融合时打开选窗；开着就退出。
func TestFuseToggleKey(t *testing.T) {
	a, _, _, _ := fuseTestApp(t)
	a.fuseToggleKey()
	if a.batch == nil || a.batch.restore != nil {
		t.Fatal("没有上次融合：应打开选窗")
	}
	a.fuseDismissBatch()
	a.fuseEnterTarget()
	if a.fuse == nil {
		t.Fatal("没进融合")
	}
	a.fuseToggleKey()
	if a.fuse != nil {
		t.Fatal("融合开着时按这个键应退出")
	}
}

// 加入前台窗口：按键时在哪个应用，就把那个应用的窗口摆进来，不用先唤出面板。
func TestFuseAddFrontKey(t *testing.T) {
	a, _, h, _ := fuseTestApp(t)
	a.fuseEnterTarget() // Cursor 的窗口 7
	h.add(macos.Win{ID: 8, PID: 43, App: "Chrome", Bundle: "com.example.chrome", Title: "标签页", Frame: fuseWinB})
	a.sys = &frontSys{front: macos.FrontApp{PID: 43, BundleID: "com.example.chrome", Name: "Chrome"}}
	a.fuseAddFrontKey()
	if got := fuseIDs(a.fuse); !slices.Equal(got, []uint32{7, 8}) {
		t.Fatalf("前台应用的窗口应加进来：%v", got)
	}
	if a.fuse.cur.ID != 8 {
		t.Fatalf("加进来的应成为当前窗口：%d", a.fuse.cur.ID)
	}
}
