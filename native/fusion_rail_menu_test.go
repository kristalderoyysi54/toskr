package main

import (
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
)

const railMenuLabel = "融合选项 · 切换现场和组合"

// 左栏的融合选项：不展开侧脊就能封存、换到别的现场和组合；换之前先封存当前现场。
func TestFuseRailOptions(t *testing.T) {
	a, h := sceneTestApp(t)
	open := func() (*ui.Tester, []string) {
		t.Helper()
		tt := ui.NewTester(a.fuseFrameView, 900, 560)
		settled(tt, false)
		mustClick(t, tt, railMenuLabel)
		return tt, tt.Menu()
	}
	tt, m := open()
	if len(m) < 2 || m[0] != "封存当前现场" || m[1] != "管理现场…" || slices.Contains(m, "切换到现场") || slices.Contains(m, "切换到组合") {
		t.Fatal("没有卡片和组合时只有封存和抽屉入口", m)
	}
	if a.fuse.open {
		t.Fatal("打开菜单不该展开侧脊")
	}
	var later []func() // 正式版等这一帧画完才换窗口
	async := fuseAsync
	fuseAsync = func(fn func()) { later = append(later, fn) }
	err := tt.ChooseMenuItem("封存当前现场")
	fuseAsync = async
	if err != nil || a.fuse == nil || len(later) == 0 {
		t.Fatal("应等这一帧画完再封存", err)
	}
	for _, fn := range later {
		fn()
	}
	if a.fuse != nil || len(a.sceneCards()) != 1 {
		t.Fatal("菜单应封存", a.hudText)
	}
	first := a.sceneCards()[0]

	// 另开一份融合，再从左栏换回封存的那份
	fuseAddWin(a, h, 21, 61, "Linear", fuseWinB)
	a.fuseEnterTarget()
	a.namedSets = []*fuseNamedSet{{Name: "看任务", Set: fuseSet{Members: []fuseMember{{"com.example.linear", "Linear", ""}}}}}
	tt, m = open()
	if i := slices.Index(m, "切换到现场"); i != 1 || !slices.Contains(m, "切换到组合") {
		t.Fatal("有卡片和组合时直接列出来", m)
	}
	if err := tt.ChooseMenuItem("切换到现场", first.Name); err != nil {
		t.Fatal(err, m)
	}
	waitFor(t, func() bool {
		return a.fuse != nil && !a.shelf.busy && !slices.Contains(fuseIDs(a.fuse), uint32(21))
	})
	if cards := a.sceneCards(); len(cards) != 1 || cards[0].ID == first.ID {
		t.Fatal("换过去：原卡片用掉，刚才那份成为新卡片", len(cards), a.hudText)
	}
}

// 这一格一直在：菜单的选择下一帧才送达。最矮的外框也放得下，且不压住图标列和退出。
func TestFuseRailOptionsStays(t *testing.T) {
	a, _ := sceneTestApp(t)
	for _, height := range []int{fuseFloorH, 560} {
		tt := ui.NewTester(a.fuseFrameView, 900, height)
		settled(tt, false)
		check := func(when string) {
			t.Helper()
			more, ok := tt.Find(railMenuLabel)
			exit, _ := tt.Find("退出融合，全部放回原位")
			if !ok || more.Y+more.H > exit.Y || exit.Y+exit.H > float32(height) || more.X != exit.X {
				t.Fatalf("%s 高 %v：融合选项 %+v 应在退出 %+v 的正上方", when, height, more, exit)
			}
		}
		check("平时")
		a.fuseToggleOverview(a.fuse)
		settled(tt, false)
		check("总览开着")
		a.fuse.closeOverview()
		a.fuseSetOpen(true)
		settled(tt, false)
		check("侧脊展开着")
		a.fuseSetOpen(false)
	}
}

// 菜单开着和刚关掉时等选择送达，过了宽限才交还键盘。
func TestFuseRailOptionsKey(t *testing.T) {
	a, tt, now, tracking, ended := fuseMenuTestApp(t)
	a.fuseSetOpen(false)
	f := a.fuse
	tt = ui.NewTester(a.fuseFrameView, 900, 560)
	settled(tt, false)
	*tracking = true
	mustClick(t, tt, railMenuLabel)
	*now = now.Add(5 * time.Second)
	if a.fuseRailMenuTick(f); !f.railMenu {
		t.Fatal("菜单还开着，不该交还")
	}
	*tracking, *ended = false, *now
	if a.fuseRailMenuTick(f); !f.railMenu {
		t.Fatal("刚关掉：选择还在路上")
	}
	*now = now.Add(2 * fuseMenuGrace)
	if a.fuseRailMenuTick(f); f.railMenu || !f.menuAt.IsZero() {
		t.Fatal("过了宽限应交还并放开")
	}
}

// 英文菜单没有漏翻；左栏按钮浅深色截图目检。
func TestFuseRailOptionsEnglish(t *testing.T) {
	a, h := sceneTestApp(t)
	a.sceneSeal()
	fuseAddWin(a, h, 21, 61, "Linear", fuseWinB)
	a.fuseEnterTarget()
	card := a.sceneCards()[0]
	card.Name = "Checkout callback"
	a.namedSets = []*fuseNamedSet{{Name: "Tasks", Set: fuseSet{Members: []fuseMember{{"com.example.linear", "Linear", ""}}}}}
	tt := ui.NewTester(a.fuseFrameView, 900, 560)
	settled(tt, false)
	r, _ := tt.Find(railMenuLabel)
	tt.Move(r.X+r.W/2, r.Y+r.H/2)
	flowShot(t, tt, "fuse-rail-menu")
	setLanguage("en", nil)
	t.Cleanup(func() { setLanguage("zh", nil) })
	settled(tt, false)
	mustClick(t, tt, "Fusion options · Switch scenes and sets")
	l := menuLabels(tt)
	checkEnglish(t, "左栏融合选项", l)
	if s := strings.Join(l, "|"); !strings.Contains(s, "Switch to scene|Checkout callback") {
		t.Fatal(s)
	}
}
