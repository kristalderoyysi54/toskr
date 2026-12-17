package main

import (
	"os"
	"path/filepath"
	"slices"
	"testing"
	"time"

	"github.com/egoist/mygo"
	"github.com/egoist/mygo/ui"
	"github.com/toskr/native/internal/macos"
	"github.com/toskr/native/internal/store"
)

func fuseSetBundles(set *fuseSet) []string {
	var out []string
	for _, m := range set.Members {
		out = append(out, m.Bundle)
	}
	return out
}

// 窗口自己走了（关了、藏了、应用退出）留在组合里，下次打开补上；只有用户移除才删（用户 2026-12-15：重新打开总漏软件）。
func TestFuseKeepsAwayMembers(t *testing.T) {
	a, _, h, _ := fuseTestApp(t)
	a.fuseEnterTarget()
	fuseAddWin(a, h, 8, 43, "Claude", fuseWinB)
	a.fuseEnterTarget()
	fuseAddWin(a, h, 9, 44, "Alma", fuseWinB)
	a.fuseEnterTarget()
	f := a.fuse
	fuseTicks(a, fuseSettleTicks)
	want := []string{"com.example.cursor", "com.example.claude", "com.example.alma"}
	if got := fuseSetBundles(a.fuseLastSet()); !slices.Equal(got, want) {
		t.Fatalf("三个窗口都在组合里：%v", got)
	}

	delete(h.wins, 8) // Claude 关了窗
	fuseTicks(a, fuseLostTicks+2)
	if len(f.slots) != 2 || len(f.missing) != 1 {
		t.Fatalf("关了的窗口离开融合，但记成暂时不在：slots=%d missing=%d", len(f.slots), len(f.missing))
	}
	if got := fuseSetBundles(a.fuseLastSet()); !slices.Equal(got, want) {
		t.Fatalf("关了窗也留在上次融合里、位置不变：%v", got)
	}

	a.fuseDetachCur() // 用户移除当前窗口：才从组合删
	if got := fuseSetBundles(a.fuseLastSet()); slices.Contains(got, f.cur.Bundle) && len(got) != 2 {
		t.Fatalf("用户移除的应从组合删：%v", got)
	}
	fuseAddWin(a, h, 18, 43, "Claude", fuseWinB) // Claude 重新开了窗，加回来回到原位
	a.fuseEnterTarget()
	if len(f.missing) != 0 || !slices.Contains(fuseSetBundles(a.fuseLastSet()), "com.example.claude") {
		t.Fatal("同一应用的窗口加回来就不再算不在")
	}

	delete(h.wins, 18)
	fuseTicks(a, fuseLostTicks+2)
	if len(f.missing) != 1 {
		t.Fatal("又关了：暂时不在")
	}
	a.fuseDropMissing(f.missing[0]) // 菜单「暂时不在的应用 › 从组合移出」
	if len(f.missing) != 0 || slices.Contains(fuseSetBundles(a.fuseLastSet()), "com.example.claude") {
		t.Fatalf("移出后组合里不再有它：%v", fuseSetBundles(a.fuseLastSet()))
	}
}

// 窗口被藏起来（快捷键切换显示的应用、最小化，或应用重启时新窗口短暂不可见）：留在融合里标「已隐藏」，
// 不移出、不挪窗口；再出现时仍在原位（用户 2026-12-15：快捷键唤起 Alma 就脱离融合）。
func TestFuseHiddenWindowStays(t *testing.T) {
	a, _, h, _ := fuseTestApp(t)
	a.fuseEnterTarget()
	fuseAddWin(a, h, 8, 43, "Alma", fuseWinB)
	a.fuseEnterTarget()
	fuseAddWin(a, h, 9, 44, "Claude", fuseWinB)
	a.fuseEnterTarget()
	f := a.fuse
	fuseTicks(a, fuseSettleTicks)
	a.fuseSwitch(f.slots[1]) // Alma 在最上面
	h.order = append([]uint32{8}, slices.DeleteFunc(h.order, func(id uint32) bool { return id == 8 })...)
	fuseTicks(a, fuseSettleTicks)
	at := h.wins[8].win.Frame
	h.wins[8].hidden = true // 再按一次 Alma 的快捷键：整个应用藏起来
	fuseTicks(a, fuseLostTicks+25)
	i := slices.IndexFunc(f.slots, func(s *fuseSlot) bool { return s.ID == 8 })
	if i != 1 || f.slots[i].absence != macos.HiddenWindow {
		t.Fatalf("藏起来的窗口应留在原位并标已隐藏：位置 %d", i+1)
	}
	if h.wins[8].win.Frame != at {
		t.Fatalf("藏起来时不挪窗口（不放回原位）：%+v → %+v", at, h.wins[8].win.Frame)
	}
	if f.cur.ID == 8 {
		t.Fatal("当前窗口藏起来了：换到屏上最上面的那个")
	}
	h.wins[8].hidden = false // 再按快捷键：回来
	h.order = append([]uint32{8}, slices.DeleteFunc(h.order, func(id uint32) bool { return id == 8 })...)
	fuseTicks(a, 3)
	if f.cur.ID != 8 || f.slots[1].absence != macos.UnknownAbsence || len(f.missing) != 0 {
		t.Fatal("回来后仍在融合原位、成为当前窗口")
	}
	h.wins[8].hidden = true // 藏着的时候应用退出了：按「窗口已关闭」移出，留在组合里等它回来
	fuseTicks(a, fuseLostTicks+25)
	delete(h.wins, 8)
	h.order = slices.DeleteFunc(h.order, func(id uint32) bool { return id == 8 })
	fuseTicks(a, fuseLostTicks+25)
	if f.has(8) || len(f.missing) != 1 || f.missing[0].member.Bundle != "com.example.alma" {
		t.Fatalf("藏着时退出应移出并记为暂时不在：在融合=%v 不在=%d", f.has(8), len(f.missing))
	}
}

// 默认组合：融合菜单里手动存一份，融合按钮优先打开它；之后融合怎么变都不改它；清除后按钮回到上次融合。
func TestFuseDefaultSet(t *testing.T) {
	a, _, h, _ := fuseTestApp(t)
	a.patchSettings(func(s *store.Settings) { s.FuseTourSeen = true })
	a.fuseEnterTarget()
	fuseAddWin(a, h, 8, 43, "Claude", fuseWinB)
	a.fuseEnterTarget()
	set, ok := a.fuseCurrentSet()
	if !ok {
		t.Fatal("融合中应能取到当前组合")
	}
	a.fuseSaveDefault(set)
	if _, err := os.Stat(fuseDefaultPath()); err != nil {
		t.Fatalf("默认组合应写到文件：%v", err)
	}
	a.fuseDetachCur() // 之后的变化只进上次融合
	if got := fuseSetBundles(a.fuseDefaultSet()); len(got) != 2 {
		t.Fatalf("默认组合不跟着融合变：%v", got)
	}
	a.fuseExit("测试")
	a.defaultSet = nil // 像重新启动：从文件读
	if a.fuseOpenSet() != a.fuseDefaultSet() {
		t.Fatal("有默认组合时按钮打开它")
	}
	a.hudText = ""
	a.fuseEntryOpen()
	if a.fuse == nil || len(a.fuse.slots) != 2 || a.hudText != "" {
		t.Fatalf("应打开默认组合的两个窗口，窗口已在屏上、不弹气泡：%v %q", a.fuse != nil, a.hudText)
	}
	a.fuseExit("测试")
	a.fuseSaveDefault(fuseSet{})
	if _, err := os.Stat(fuseDefaultPath()); !os.IsNotExist(err) {
		t.Fatal("清除后删掉文件")
	}
	if a.fuseOpenSet() != a.fuseLastSet() {
		t.Fatal("没有默认组合时按钮恢复上次融合")
	}
}

// 同一应用开着融合外的窗口、用户在那扇里发送：不定向到融合里那扇（否则等不到它聚焦、什么都没粘贴），和不融合时一样发给前台窗口。
func TestFuseDeliveryWindowOutsideMember(t *testing.T) {
	a, _, h, _ := fuseTestApp(t)
	a.fuseEnterTarget()
	f := a.fuse
	fuseTicks(a, fuseSettleTicks)
	a.target.PID = f.cur.PID
	if got := a.deliveryWindow(); got != f.cur.ID {
		t.Fatalf("目标就是融合里的那扇：应定向到它，得到 %d", got)
	}
	h.add(macos.Win{ID: 30, PID: f.cur.PID, App: "Cursor", Bundle: "com.example.cursor", Title: "融合外的窗口", Frame: fuseWinB})
	h.order = append([]uint32{30}, slices.DeleteFunc(h.order, func(id uint32) bool { return id == 30 })...)
	fuseTicks(a, 2)
	if f.has(30) {
		t.Fatal("新开的窗口不该自动并入融合")
	}
	if got := a.deliveryWindow(); got != 0 {
		t.Fatalf("同应用融合外的窗口在最上面：不定向，得到 %d", got)
	}
}

// 前台换成融合外的应用（推推）：融合暂停（不执行区域提醒的动作），侧脊不藏、悬停照常展开，发送目标仍是那个应用；
// 外框不在当前桌面这类原因照旧藏（用户 2026-12-15：点融合外的软件侧脊就消失，点不到也划不出）。
func TestFuseAwayKeepsSpine(t *testing.T) {
	a, _, _, now := fuseTestApp(t)
	sys := &frontSys{front: macos.FrontApp{PID: 42}}
	a.sys = sys
	a.fuseEnterTarget()
	f := a.fuse
	fuseTicks(a, fuseSettleTicks)
	sys.front = macos.FrontApp{PID: 1865, BundleID: "mac.im.qihoo.net", Name: "推推"}
	fuseTicks(a, fuseApartTicks+2)
	if !f.parked || f.park&fuseParkAway == 0 || f.hidesSpine() {
		t.Fatalf("前台是别的应用：应暂停但侧脊不藏 parked=%v park=%b", f.parked, f.park)
	}
	a.target = sys.front // 发送目标跟随前台
	sp := ui.NewTester(a.panelView, fuseSpineW, 560)
	sp.Frame()
	sp.Frame()
	if _, ok := sp.Find("打开 Toskr · 发送到 推推"); !ok {
		t.Fatal("侧脊「Toskr」应标出发送对象是推推")
	}
	if dir := os.Getenv("TOSKR_SHOT_DIR"); dir != "" {
		for _, dark := range []bool{false, true} {
			sp.SetDark(dark)
			sp.Frame()
			sp.Advance(time.Second)
			sp.Frame()
			save(t, filepath.Join(dir, "fuse-spine-away-"+map[bool]string{false: "light", true: "dark"}[dark]+".png"), sp.Image())
		}
	}
	pb := a.fusePanelBounds()
	pt := mygo.Point{X: pb.X + pb.Width/2, Y: pb.Y + 20}
	fuseCursor = func() mygo.Point { return pt }
	fuseTicks(a, fuseHoverTicks+2)
	if !f.open || f.park&fuseParkAway == 0 {
		t.Fatalf("前台是别的应用时悬停侧脊应照常展开，且规则动作仍暂停 open=%v park=%b", f.open, f.park)
	}
	pt = mygo.Point{X: pb.X - 400, Y: pb.Y + 20}
	a.fuseTick()
	*now = now.Add(fuseLeaveGrace)
	fuseTicks(a, fuseApartTicks+2)
	if f.open || !f.parked || f.hidesSpine() {
		t.Fatalf("移开后收回，仍暂停、侧脊仍不藏 open=%v parked=%v", f.open, f.parked)
	}
	f.park |= fuseParkSpace
	if !f.hidesSpine() {
		t.Fatal("外框不在当前桌面时照旧藏侧脊")
	}
}
