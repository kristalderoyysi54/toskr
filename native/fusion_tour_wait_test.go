package main

import (
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/egoist/mygo"
	"github.com/egoist/mygo/ui"
	"github.com/toskr/native/internal/macos"
)

// 台前调度把融合的窗口收到左侧时点「融合介绍」：先把融合换回前面；还是出不来就用气泡说原因
// （用户 2026-12-15：有时融合介绍不显示，不知道是挡住了还是没出来）。
func TestFuseTourReplayShelved(t *testing.T) {
	a, h, now := fuseStageTwo(t)
	f := a.fuse
	h.wins[8].shelf = &macos.Rect{X: 15, Y: 300, W: 143, H: 146}
	h.wins[7].shelf = &macos.Rect{X: 15, Y: 460, W: 120, H: 140}
	fuseTicks(a, 3)
	if !f.shelved() {
		t.Fatal("准备：当前窗口应收在台前调度左侧")
	}
	h.order = append(h.order[1:], h.order[0]) // 换个顺序，好看出有没有置前
	n := len(h.calls)
	a.hudText = ""
	a.fuseTourReplay()
	if f.tour == nil || !strings.Contains(strings.Join(h.calls[n:], ","), "raise") || h.order[0] != 8 {
		t.Fatalf("应先把当前窗口换回前面：调用 %v 顺序 %v", h.calls[n:], h.order)
	}
	fuseTicks(a, 1)
	if a.hudText != "" {
		t.Fatalf("还没到时间不说：%q", a.hudText)
	}
	*now = now.Add(fuseTourCheck)
	fuseTicks(a, 1) // 台前调度没放它回来
	if !strings.Contains(a.hudText, "台前调度") {
		t.Fatalf("出不来要说原因：%q", a.hudText)
	}
	a.hudText = ""
	*now = now.Add(fuseTourCheck)
	fuseTicks(a, 1)
	if a.hudText != "" {
		t.Fatal("一次介绍只说一次")
	}
}

// 外框在另一个桌面上：气泡说切过去再看。
func TestFuseTourReplayOtherSpace(t *testing.T) {
	a, _, now := fuseStageTwo(t)
	f := a.fuse
	a.fuseTourReplay()
	f.park |= fuseParkSpace
	f.parked = true
	*now = now.Add(fuseTourCheck)
	a.hudText = ""
	a.fuseTourChecked(f)
	if !strings.Contains(a.hudText, "另一个桌面") {
		t.Fatalf("应说明融合在另一个桌面：%q", a.hudText)
	}
}

// 介绍出来了，但卡片被融合外的应用的窗口盖着（叠放在外框之上）：把融合换到前面；没盖着什么都不做。
func TestFuseTourCovered(t *testing.T) {
	for _, covered := range []bool{false, true} {
		a, h, now := fuseStageTwo(t)
		f := a.fuse
		a.fuseTourReplay()
		fr := f.frame
		f.frameID = 99
		h.add(macos.Win{ID: 99, PID: int32(a.sys.SelfPID()), Frame: macos.Rect{X: float64(fr.X), Y: float64(fr.Y), W: float64(fr.Width), H: float64(fr.Height)}})
		f.tour.rect = mygo.Rectangle{X: 300, Y: 200, Width: 400, Height: 220}
		if covered {
			h.add(macos.Win{ID: 9, PID: 44, App: "WeChat", Frame: macos.Rect{X: float64(fr.X + 250), Y: float64(fr.Y + 150), W: 700, H: 500}})
		} else {
			h.add(macos.Win{ID: 9, PID: 44, App: "WeChat", Frame: macos.Rect{X: float64(fr.X + 50), Y: float64(fr.Y + 500), W: 200, H: 100}})
		}
		n := len(h.calls)
		*now = now.Add(fuseTourCheck)
		a.fuseTourChecked(f)
		raised := strings.Contains(strings.Join(h.calls[n:], ","), "raise")
		if raised != covered || covered && h.order[0] != 8 {
			t.Fatalf("盖着=%v：置前=%v 顺序 %v", covered, raised, h.order)
		}
	}
}

// 融合 ▾ 菜单是原生菜单：打开期间面板失焦。侧脊这时收回就不画菜单按钮，选中的那一项静默丢失
// （用户 2026-12-15：「还是不显示」，日志里一行介绍都没有）。
func fuseMenuTestApp(t *testing.T) (*app, *ui.Tester, *time.Time, *bool, *time.Time) {
	t.Helper()
	a, tt, h, now := fuseTestApp(t)
	fuseAddWin(a, h, 8, 43, "Ghostty", fuseWinB)
	openFuseEntry(t, tt, "Ghostty", "Cursor", "-", "秒切工作台")
	if err := tt.ChooseMenuItem("Cursor"); err != nil {
		t.Fatal(err)
	}
	if a.fuse == nil {
		t.Fatal("准备：应进入融合")
	}
	tracking, ended := new(bool), new(time.Time)
	oldT, oldE := fuseMenuTracking, fuseMenuEnded
	fuseMenuTracking = func() bool { return *tracking }
	fuseMenuEnded = func() time.Time { return *ended }
	t.Cleanup(func() { fuseMenuTracking, fuseMenuEnded = oldT, oldE })
	*now = now.Add(time.Minute)
	a.fuseSetOpen(true)
	return a, tt, now, tracking, ended
}

func TestFuseMenuSurvivesBlur(t *testing.T) {
	a, tt, now, tracking, ended := fuseMenuTestApp(t)
	f := a.fuse
	*tracking = true // 原生菜单是模态的：开着期间主线程停在菜单追踪里
	openFuseEntry(t, tt, fuseOpenMenu...)
	*now = now.Add(5 * time.Second) // 看了一会儿菜单
	a.blurHide()
	if !f.open {
		t.Fatal("菜单开着时失焦不该收回侧脊")
	}
	*tracking, *ended = false, *now
	if err := tt.ChooseMenuItem("存为默认组合"); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	if a.fuseDefaultSet() == nil || len(a.fuseDefaultSet().Members) == 0 {
		t.Fatal("选中的「存为默认组合」应送达")
	}
}

// 菜单没选就关了、面板也没再重画：过了宽限，失焦照常收回侧脊（不能像「主面板关不掉」那样卡住）。
func TestFuseMenuDismissReleases(t *testing.T) {
	a, tt, now, tracking, ended := fuseMenuTestApp(t)
	f := a.fuse
	*tracking = true
	openFuseEntry(t, tt, fuseOpenMenu...)
	*now = now.Add(2 * time.Second)
	*tracking, *ended = false, *now
	*now = now.Add(fuseMenuGrace / 2)
	a.blurHide()
	if !f.open {
		t.Fatal("刚关掉菜单时失焦先不收回：选择还在路上")
	}
	*now = now.Add(fuseMenuGrace)
	a.blurHide()
	if f.open || !f.menuAt.IsZero() {
		t.Fatalf("过了宽限应收回侧脊并放开：open=%v", f.open)
	}
}

// 台前调度开着时，「拖动」那一步多一行：融合外的应用从左侧缩略图拖到中央即加入（用户 2026-12-15 选项 3）。
func TestFuseTourStageHint(t *testing.T) {
	a, h := fuseTourApp(t)
	fuseAddWin(a, h, 8, 43, "Alma", fuseWinB)
	a.fuseEnterTarget()
	fuseTicks(a, fuseSettleTicks)
	f := a.fuse
	tt := ui.NewTester(tourView(a), 900, 560)
	f.tour.step = tourDrag
	settled(tt, false)
	hint := "台前调度：缩略图拖到中央即加入"
	if slices.Contains(tt.Texts(), hint) {
		t.Fatal("台前调度没开时不说")
	}
	f.stageMgr = true
	tourShot(t, tt, "fuse-tour-stage")
	if !slices.Contains(tt.Texts(), hint) {
		t.Fatalf("台前调度开着时应提示：%v", tt.Texts())
	}
}
