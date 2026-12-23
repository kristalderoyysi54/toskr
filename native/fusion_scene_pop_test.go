package main

import (
	"testing"
	"time"

	"github.com/egoist/mygo"
	"github.com/egoist/mygo/ui"

	"github.com/toskr/native/internal/store"
)

// scenePopApp：融合开着、有三张卡片，指针停在侧脊「现场」格上。返回侧脊和外框两个窗口。
func scenePopApp(t *testing.T, cards bool) (a *app, spine, frame *ui.Tester, now *time.Time) {
	t.Helper()
	a, _ = sceneTestApp(t)
	sceneColors(a)
	if cards {
		sceneSample(t, a, false)
	}
	oldCursor, oldNow, oldDown := fuseCursor, fuseNow, fuseMouseDown
	t.Cleanup(func() { fuseCursor, fuseNow, fuseMouseDown = oldCursor, oldNow, oldDown })
	at := fuseNow()
	now = &at
	fuseNow = func() time.Time { return *now }
	fuseMouseDown = func() bool { return false }
	f := a.fuse
	spine = ui.NewTester(a.panelView, fuseSpineW, f.frame.Height-2*fusePad)
	frame = ui.NewTester(a.fuseFrameView, f.frame.Width, f.frame.Height)
	settled(spine, false)
	r, ok := spine.Find("打开封存的现场")
	if !ok {
		t.Fatal("侧脊应有「现场」格", spine.Texts())
	}
	scenePopPoint(f, fuseSpineSlot(f.frame.Width, f.frame.Height).X+int(r.X+r.W/2), fusePad+int(r.Y+r.H/2))
	return
}

// scenePopPoint：把指针放到外框里的 (x, y)。
func scenePopPoint(f *fusion, x, y int) {
	fr := f.frame
	fuseCursor = func() mygo.Point { return mygo.Point{X: fr.X + x, Y: fr.Y + y} }
}

// 点「现场」格：旁边弹出卡片，面板不展开；点一张换过去，刚才那份成为新卡片，接鼠标的区域撤干净。
func TestScenePopSwitch(t *testing.T) {
	a, h := sceneTestApp(t)
	a.sceneSeal()
	first := a.sceneCards()[0]
	fuseAddWin(a, h, 21, 61, "Linear", fuseWinB)
	a.fuseEnterTarget()
	f := a.fuse
	a.scenePopToggle(120, 24, false)
	if f.scenePop == nil || f.open || a.shelf.view != nil {
		t.Fatal("应只弹浮层，不展开面板")
	}
	rect := f.scenePop.rect
	if !slicesHasRect(f.inputRegions(), rect) {
		t.Fatal("浮层应接鼠标", f.inputRegions())
	}
	frame := ui.NewTester(a.fuseFrameView, f.frame.Width, f.frame.Height)
	settled(frame, false)
	mustClick(t, frame, "恢复「"+first.Name+"」")
	waitFor(t, func() bool { return a.fuse != nil && a.fuse != f && !a.shelf.busy })
	if cards := a.sceneCards(); len(cards) != 1 || cards[0].ID == first.ID {
		t.Fatal("原卡片用掉，刚才那份成为新卡片", len(cards), a.hudText)
	}
	if f.scenePop != nil || slicesHasRect(f.inputRegions(), rect) || a.fuse.scenePop != nil {
		t.Fatal("换过去后浮层和它接鼠标的区域都应撤掉")
	}
}

// 开关：再点一次收起；移出过了宽限收起、斜着划过去不收；在外面按下立即收；Esc 收。每次都撤掉接鼠标的区域。
func TestScenePopClose(t *testing.T) {
	a, spine, frame, now := scenePopApp(t, true)
	f := a.fuse
	open := func(why string) mygo.Rectangle {
		t.Helper()
		mustClick(t, spine, "打开封存的现场")
		settled(frame, false)
		if f.scenePop == nil || f.open {
			t.Fatal(why, "：点格子应弹出浮层", f.open)
		}
		return f.scenePop.rect
	}
	gone := func(why string, rect mygo.Rectangle) {
		t.Helper()
		settled(frame, false)
		if f.scenePop != nil || slicesHasRect(f.inputRegions(), rect) {
			t.Fatal(why, "：浮层应收起并撤掉接鼠标的区域")
		}
	}
	rect := open("第一次")
	a.fuseScenePopTick(f)
	if f.scenePop == nil {
		t.Fatal("指针还在格子上，不该收")
	}
	mustClick(t, spine, "打开封存的现场")
	gone("再点一次", rect)

	cell := fuseCursor
	rect = open("第三次") // 点过几次之后仍出浮层，不当成键盘操作
	scenePopPoint(f, rect.X+rect.Width+4, rect.Y+rect.Height-10)
	a.fuseScenePopTick(f)
	*now = now.Add(scenePopGrace / 2)
	a.fuseScenePopTick(f)
	scenePopPoint(f, rect.X+20, rect.Y+rect.Height-10)
	a.fuseScenePopTick(f)
	*now = now.Add(2 * scenePopGrace)
	a.fuseScenePopTick(f)
	if f.scenePop == nil {
		t.Fatal("斜着划到卡片上不该收")
	}
	scenePopPoint(f, 200, 200)
	a.fuseScenePopTick(f)
	*now = now.Add(scenePopGrace)
	a.fuseScenePopTick(f)
	gone("移出", rect)

	fuseCursor = cell
	rect = open("外面按下")
	scenePopPoint(f, 200, 200)
	fuseMouseDown = func() bool { return true }
	a.fuseScenePopTick(f)
	fuseMouseDown = func() bool { return false }
	gone("外面按下", rect)

	fuseCursor = cell
	rect = open("侧脊 Esc")
	spine.Key(0, ui.KeyEscape)
	gone("侧脊 Esc", rect)
	rect = open("外框 Esc")
	frame.Key(0, ui.KeyEscape)
	gone("外框 Esc", rect)

	rect = open("总览")
	a.fuseToggleOverview(f)
	a.fuseScenePopTick(f)
	if f.scenePop != nil {
		t.Fatal("开总览应收起浮层")
	}
	f.closeOverview()
	gone("总览关掉之后", rect)
}

// 出不来的时候照旧打开抽屉：键盘按的、外框被别的窗口压着、舞台太矮。「管理」也进抽屉。
func TestScenePopFallback(t *testing.T) {
	for name, set := range map[string]func(f *fusion){
		"键盘":      nil,
		"被压着":     func(f *fusion) { f.z = fuseZAbove },
		"前台是别的应用": func(f *fusion) { f.parked = true },
		"太矮":      func(f *fusion) { f.frame.Height = 150 },
	} {
		a, _, _, _ := scenePopApp(t, true)
		if set != nil {
			set(a.fuse)
		}
		a.scenePopToggle(120, 24, set == nil)
		if a.fuse.scenePop != nil || !a.fuse.open || a.shelf.view == nil {
			t.Fatal(name, "：应打开抽屉")
		}
	}
	a, spine, frame, _ := scenePopApp(t, true)
	mustClick(t, spine, "打开封存的现场")
	settled(frame, false)
	mustClick(t, frame, "管理")
	if a.fuse.scenePop != nil || !a.fuse.open || a.shelf.view == nil {
		t.Fatal("「管理」应收起浮层、打开抽屉")
	}
}

// 没有卡片：说明 + 封存主按钮。最矮的外框里卡片可以滚，浮层不出舞台。中英文、浅深色截图目检。
func TestScenePopRender(t *testing.T) {
	defer setLanguage("zh", nil)
	a, spine, frame, _ := scenePopApp(t, false)
	mustClick(t, spine, "打开封存的现场")
	settled(frame, false)
	flowShot(t, frame, "scene-pop-empty")
	if frame.HasText("管理") {
		t.Fatal("没有卡片时没什么可管理的")
	}
	mustClick(t, frame, "封存当前现场")
	if a.fuse != nil || len(a.sceneCards()) != 1 {
		t.Fatal("应封存", a.hudText)
	}

	for _, lang := range []string{"zh", "en"} {
		setLanguage("zh", nil)
		a, _, _, _ := scenePopApp(t, false)
		setLanguage(lang, nil)
		sceneSample(t, a, lang == "en")
		a.patchSettings(func(s *store.Settings) { s.SceneSaveKey = "Ctrl+Alt+S" })
		f := a.fuse
		for _, height := range []int{f.frame.Height, fuseFloorH} {
			f.frame.Height = height
			f.closeScenePop()
			a.scenePopToggle(110, 24, false)
			if f.scenePop == nil {
				t.Fatal(lang, height, "应弹出浮层")
			}
			s, r := fuseStage(f.frame.Width, f.frame.Height), f.scenePop.rect
			if r.X < s.X || r.Y < s.Y || r.X+r.Width > s.X+s.Width || r.Y+r.Height > s.Y+s.Height {
				t.Fatalf("%s 高 %d：浮层 %+v 出了舞台 %+v", lang, height, r, s)
			}
			tt := ui.NewTester(a.fuseFrameView, f.frame.Width, height)
			settled(tt, false)
			if lang == "en" {
				checkEnglish(t, "现场浮层", tt.Texts())
			}
			flowShot(t, tt, "scene-pop-"+lang+"-"+itoa(height))
		}
	}
}
