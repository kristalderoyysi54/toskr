package main

import (
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"

	"github.com/toskr/native/internal/macos"
	"github.com/toskr/native/internal/store"
)

// sceneColors：应用图标的主色（测试不读真的图标）。
func sceneColors(a *app) {
	a.appIconColors = map[string]ui.Color{}
	for b, c := range map[string]ui.Color{bossCursor: ui.RGB(52, 120, 246), bossClaude: ui.RGB(200, 106, 73), bossChat: ui.RGB(38, 160, 105), bossGhostty: ui.RGB(120, 92, 214)} {
		a.appIcons[b], a.appIconColors[b] = nil, c
	}
}

// sceneSample：现成的几张卡片（不动窗口）。
func sceneSample(t *testing.T, a *app, en bool) {
	t.Helper()
	m := func(bs ...string) (out []fuseMember) {
		for _, b := range bs {
			_, name, _ := strings.Cut(b, "com.example.")
			out = append(out, fuseMember{Bundle: b, App: strings.ToUpper(name[:1]) + name[1:]})
		}
		return out
	}
	w := func(bs ...string) (out []fuseSceneWin) {
		for _, b := range bs {
			if b == "note" {
				out = append(out, fuseSceneWin{Note: "n"})
			} else {
				out = append(out, fuseSceneWin{Bundle: b})
			}
		}
		return out
	}
	names := []string{"支付回调超时", "接口改名评审与灰度发布计划的第二次讨论记录", "构建脚本"}
	if en {
		names = []string{"Payment callback timeout", "API rename review and staged rollout, second pass", "Build scripts"}
	}
	now := a.now()
	err := a.sceneCommit([]*sceneCard{
		{ID: "a", Name: names[0], At: now.Add(-18 * time.Minute).UnixMilli(), Pins: make([]scenePin, 2), Scene: &fuseScene{
			Set: fuseSet{Members: m(bossCursor, bossClaude, bossGhostty)}, Wins: w(bossCursor, bossClaude, bossGhostty, "note"), Stash: []string{"s"},
			Split: fuseSavedSplit{Panes: []int{0, 1, 3}, Shares: []float64{.45, .3, .25}}}},
		{ID: "b", Name: names[1], At: now.AddDate(0, 0, -1).UnixMilli(), Scene: &fuseScene{
			Set: fuseSet{Members: m(bossChat, bossClaude)}, Wins: w(bossChat, bossClaude), Split: fuseSavedSplit{Panes: []int{0, 1}, Shares: []float64{.6, .4}}}},
		{ID: "c", Name: names[2], At: now.AddDate(0, 0, -4).UnixMilli(), Scene: &fuseScene{Set: fuseSet{Members: m(bossGhostty)}, Wins: w(bossGhostty)}},
	})
	if err != nil {
		t.Fatal(err)
	}
}

// 抽屉：空态、没开融合、多张卡片；中英文、深浅色、矮面板都不越界。
func TestSceneDrawerRender(t *testing.T) {
	defer setLanguage("zh", nil)
	a, _ := sceneTestApp(t)
	sceneColors(a)
	for _, lang := range []string{"zh", "en"} {
		setLanguage(lang, nil)
		for _, state := range []string{"empty", "cards"} {
			if err := a.sceneCommit(nil); err != nil {
				t.Fatal(err)
			}
			if state == "cards" {
				sceneSample(t, a, lang == "en")
			}
			for _, h := range []int{560, 720} {
				a.fuseSetOpen(false)
				a.sceneViewOpen()
				tt := ui.NewTester(a.panelView, 312, h)
				settled(tt, false)
				want := []string{"封存的现场", "封存当前现场", "还没有封存过"}
				if state == "cards" {
					want = []string{"封存的现场", "点一张恢复 · 共 3 张", "支付回调超时", "14:15 · Cursor、Claude、Ghostty", "昨天 14:33 · Chat、Claude", "周四 14:33 · Ghostty"}
				}
				if lang == "en" {
					want = []string{"Set-aside scenes", "Set scene aside", "Nothing set aside yet"}
					if state == "cards" {
						want = []string{"Click one to restore · 3", "14:15 · Cursor, Claude, Ghostty", "Yesterday 14:33 · Chat, Claude", "Thu 14:33 · Ghostty"}
					}
					checkEnglish(t, "快照抽屉", tt.Texts())
				}
				for _, s := range want {
					if r, ok := tt.Find(s); !ok || r.X < 0 || r.X+r.W > 312 || r.Y+r.H > float32(h) {
						t.Errorf("%s %s 高 %d：%q 没画出来或越界 %+v %v", lang, state, h, s, r, tt.Texts())
					}
				}
				flowShot(t, tt, fmt.Sprintf("scene-drawer-%s-%s-%d", state, lang, h))
			}
		}
	}
	setLanguage("zh", nil)
	sceneSample(t, a, false)

	tt := ui.NewTester(a.panelView, 312, 560)
	settled(tt, false)
	r, ok := tt.Find("恢复「接口改名评审与灰度发布计划的第二次讨论记录」")
	if !ok {
		t.Fatal("找不到第二张卡片", tt.Texts())
	}
	tt.Move(r.X+r.W/2, r.Y+r.H/2)
	settled(tt, false)
	for _, s := range []string{"改名", "删除现场"} {
		if b, ok := tt.Find(s); !ok || b.X+b.W > 312-14 {
			t.Error("悬停应露出", s, b)
		}
	}
	flowShot(t, tt, "scene-drawer-hover")
	shown := func(name string) (n int) {
		for _, s := range tt.Texts() {
			if s == name {
				n++
			}
		}
		return n
	}
	if n := shown("接口改名评审与灰度发布计划的第二次讨论记录"); n != 2 {
		t.Error("截断的名称悬停应给全文", n)
	}
	r, _ = tt.Find("恢复「构建脚本」")
	tt.Move(r.X+r.W/2, r.Y+r.H/2)
	settled(tt, false)
	if n := shown("构建脚本"); n != 1 {
		t.Error("放得下的名称不该出提示", n)
	}

	a.fuseExit("测试") // 没开融合：按钮变灰、说明原因
	a.sceneViewOpen()
	tt = ui.NewTester(a.panelView, 312, 560)
	settled(tt, false)
	if !tt.HasText("融合开着时才能封存") || !tt.HasText("支付回调超时") {
		t.Fatal("没开融合时应说明，卡片照样列着", tt.Texts())
	}
	_ = tt.Click("封存当前现场")
	if tt.Frame(); len(a.sceneCards()) != 3 || a.shelf.busy {
		t.Fatal("灰着的按钮不该有反应")
	}
	flowShot(t, tt, "scene-drawer-off")
}

// 抽屉里走一遍：封存、改名（空名不收）、恢复、删除、Esc 一级级退。
func TestSceneDrawerFlow(t *testing.T) {
	a, h := sceneTestApp(t)
	tt := ui.NewTester(a.panelView, 312, 720)
	a.sceneViewOpen()
	settled(tt, false)
	mustClick(t, tt, "封存当前现场")
	if a.fuse != nil || len(a.sceneCards()) != 1 || !h.hiddenApps[43] {
		t.Fatal("应封存", a.hudText)
	}
	a.sceneViewOpen()
	settled(tt, false)
	name := a.sceneCards()[0].Name
	hover := func() {
		t.Helper()
		r, ok := tt.Find("恢复「" + a.sceneCards()[0].Name + "」")
		if !ok {
			t.Fatal("找不到卡片", tt.Texts())
		}
		tt.Move(r.X+r.W/2, r.Y+r.H/2)
		settled(tt, false)
	}
	hover()
	mustClick(t, tt, "改名")
	settled(tt, false)
	v := a.shelf.view
	if v.editing == "" || v.rename != name {
		t.Fatal("改名框应带着原名", v)
	}
	tt.Key(0, ui.KeyEscape)
	settled(tt, false)
	if a.shelf.view == nil || v.editing != "" {
		t.Fatal("Esc 应先退出改名")
	}
	id := a.sceneCards()[0].ID
	if why := a.sceneRename(id, "  "); why == "" || a.sceneCards()[0].Name != name {
		t.Fatal("空名不收")
	}
	if why := a.sceneRename(id, strings.Repeat("长", fuseNameMax+1)); why == "" {
		t.Fatal("太长的名字不收")
	}
	if why := a.sceneRename(id, " 排查现场 "); why != "" || a.sceneCards()[0].Name != "排查现场" {
		t.Fatal("没改成", why)
	}
	a.shelf.loaded, a.shelf.cards = false, nil
	if a.sceneCards()[0].Name != "排查现场" {
		t.Fatal("改名应落盘")
	}
	settled(tt, false)
	mustClick(t, tt, "恢复「排查现场」")
	if a.fuse == nil || a.shelf.view != nil || len(a.sceneCards()) != 0 {
		t.Fatal("点卡片应恢复并关掉抽屉", a.hudText)
	}

	a.sceneSeal()
	a.sceneViewOpen()
	tt = ui.NewTester(a.panelView, 312, 720)
	settled(tt, false)
	hover()
	mustClick(t, tt, "删除现场")
	settled(tt, false)
	if len(a.sceneCards()) != 0 || !tt.HasText("还没有封存过") || h.hiddenApps[43] {
		t.Fatal("应删掉并放出应用", tt.Texts())
	}
	tt.Key(0, ui.KeyEscape)
	if tt.Frame(); a.shelf.view != nil {
		t.Fatal("Esc 应关掉抽屉")
	}
}

// 抽屉不盖住发送确认条；收回侧脊、打开组合页时关掉。
func TestSceneDrawerYields(t *testing.T) {
	a, _ := sceneTestApp(t)
	tt := ui.NewTester(a.panelView, 312, 720)
	a.sceneViewOpen()
	settled(tt, false)
	a.pending = []store.Note{{ID: "x", Text: "等确认"}}
	if tt.Frame(); a.shelf.view != nil {
		t.Fatal("有等确认的发送时应让开")
	}
	a.pending = nil
	a.sceneViewOpen()
	a.fuseSetOpen(false)
	if a.shelf.view != nil {
		t.Fatal("收回侧脊应关掉抽屉")
	}
	a.sceneViewOpen()
	a.fuseNameOpen(false)
	if a.shelf.view != nil || a.fuseNaming == nil {
		t.Fatal("两页不同时开着")
	}
	a.sceneViewOpen()
	if a.fuseNaming != nil {
		t.Fatal("两页不同时开着")
	}
}

// 侧脊「现场」格：带张数，点开抽屉；常见高度下笔记格仍有位置。
func TestSceneSpine(t *testing.T) {
	defer setLanguage("zh", nil)
	a, _ := sceneTestApp(t)
	sceneColors(a)
	sceneSample(t, a, false)
	a.patchSettings(func(s *store.Settings) { s.ClipboardWatch = true })
	for i := range 3 {
		n, _, err := a.store.Add(store.Note{Section: store.SectionInbox, Text: fmt.Sprintf("侧脊笔记 %d", i)})
		if err != nil {
			t.Fatal(err)
		}
		a.patchSettings(func(s *store.Settings) { s.FusePinnedNotes = append(slices.Clone(s.FusePinnedNotes), n.ID) })
	}
	for _, lang := range []string{"zh", "en"} {
		setLanguage(lang, nil)
		for _, h := range []int{220, 480, 560, 675} {
			tt := ui.NewTester(a.panelView, fuseSpineW, h)
			settled(tt, false)
			tabs := 0
			for i := range 3 {
				if _, ok := tt.Find(fmt.Sprintf("侧脊笔记 %d%s", i, trAs(" · 已钉住", " · Pinned"))); ok {
					tabs++
				}
			}
			if want := map[int]int{220: 0, 480: 2, 560: 3, 675: 3}[h]; tabs < want {
				t.Errorf("%s 高 %d：笔记格只剩 %d 个", lang, h, tabs)
			}
			if !tt.HasText("3") {
				t.Errorf("%s 高 %d：缺张数角标", lang, h)
			}
			if lang == "en" {
				r, ok := tt.Find("Scenes")
				if h >= 480 && (!ok || r.X < 0 || r.X+r.W > fuseSpineW) {
					t.Errorf("高 %d：英文标签放不下 %+v", h, r)
				}
			}
			flowShot(t, tt, fmt.Sprintf("scene-spine-%s-%d", lang, h))
		}
	}
	setLanguage("zh", nil)
	tt := ui.NewTester(a.panelView, fuseSpineW, 560)
	settled(tt, false)
	mustClick(t, tt, "打开封存的现场")
	if a.fuse.open || a.fuse.scenePop == nil {
		t.Fatal("应弹出卡片浮层，不展开面板")
	}
}

// 融合外的入口：有卡片时融合选项菜单最上面能找回来；命令面板里两条都能用。
func TestSceneEntries(t *testing.T) {
	a, tt, h, _ := fuseTestApp(t)
	fuseAddWin(a, h, 8, 43, "Claude", fuseWinB)
	a.fuseEnterTarget()
	run := func(id string) {
		t.Helper()
		acts := a.sharedActions()
		i := slices.IndexFunc(acts, func(it cmdItem) bool { return it.id == id })
		if i < 0 {
			t.Fatal("命令面板里没有", id)
		}
		acts[i].run()
	}
	run("scene-seal")
	if a.fuse != nil || len(a.sceneCards()) != 1 {
		t.Fatal("命令应封存", a.hudText)
	}
	if slices.ContainsFunc(a.sharedActions(), func(it cmdItem) bool { return it.id == "scene-seal" }) {
		t.Fatal("没开融合时不列「封存当前现场」")
	}
	tt.Frame()
	if err := tt.Click("融合选项"); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	if m := tt.Menu(); len(m) < 2 || m[0] != "管理现场…" || slices.Contains(m, "封存当前现场") {
		t.Fatal("没开融合时应从菜单找回来", m)
	}
	if err := tt.ChooseMenuItem("管理现场…"); err != nil {
		t.Fatal(err)
	}
	if tt.Frame(); a.shelf.view == nil || !tt.HasText("封存的现场") {
		t.Fatal("应打开抽屉", tt.Texts())
	}
	a.shelf.view = nil
	run("scene-open")
	if a.shelf.view == nil {
		t.Fatal("命令应打开抽屉")
	}
	a.sceneOpen(a.sceneCards()[0].ID)
	a.fuseSetOpen(true)
	tt.Frame()
	if err := tt.Click("融合选项"); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	var later []func() // 正式版等这一帧画完才做；当场做会在菜单画到一半时退出融合
	async := fuseAsync
	fuseAsync = func(fn func()) { later = append(later, fn) }
	err := tt.ChooseMenuItem("封存当前现场")
	fuseAsync = async
	if err != nil || a.fuse == nil {
		t.Fatal("应等这一帧画完再封存", err)
	}
	for _, fn := range later {
		fn()
	}
	if tt.Frame(); a.fuse != nil || len(a.sceneCards()) != 1 {
		t.Fatal("菜单应封存", a.hudText)
	}
}

// 快捷键排在最后（设置页按下标取），不以 fuse 开头（没开融合也注册，按了说明原因），默认不占键。
func TestSceneHotkey(t *testing.T) {
	s := hotkeySlots[hotkeyScene]
	if s.id != "scene" || s.fused() || hotkeySlots[hotkeyBoss].id != "boss" || s.get(store.Settings{}) != "" {
		t.Fatalf("位置或名字不对 %q", s.id)
	}
	a, _ := sceneTestApp(t)
	if err := a.setHotkey(s, "Ctrl+Alt+S"); err != nil || a.store.Settings().SceneSaveKey != "Ctrl+Alt+S" {
		t.Fatal("没存下来", err)
	}
	if err := a.setHotkey(hotkeySlots[hotkeyBoss], "Ctrl+Alt+S"); err == nil || !strings.Contains(err.Error(), "封存当前现场") {
		t.Fatal("不应和别的快捷键重复", err)
	}
	s.run(a)
	if a.fuse != nil || len(a.sceneCards()) != 1 {
		t.Fatal("按下应封存")
	}
}

// 设置 › 快捷键：录制行，中英文、深浅色、560 宽的窄窗。
func TestSceneSettings(t *testing.T) {
	defer setLanguage("zh", nil)
	agentTestHome(t)
	a, _ := sceneTestApp(t)
	a.bark.loaded = true
	a.target = macos.FrontApp{PID: 42, BundleID: bossCursor, Name: "Cursor"}
	a.patchSettings(func(s *store.Settings) { s.SceneSaveKey = "Ctrl+Alt+S" })
	a.openSettingsState()
	dir := os.Getenv("TOSKR_SHOT_DIR")
	for _, lang := range []string{"zh", "en"} {
		setLanguage(lang, nil)
		for _, w := range []int{560, 1040} {
			for _, dark := range []bool{false, true} {
				a.setJump = "快捷键"
				set := ui.NewTester(a.settingsView, w, 900)
				settled(set, dark)
				field := fmt.Sprintf(tr("%s快捷键：%s，点击录制"), tr("封存当前现场"), "⌃⌥S")
				for _, want := range []string{trAs("封存当前现场", "Set scene aside"), field} {
					if r, ok := set.Find(want); !ok || r.X < 0 || r.X+r.W > float32(w) {
						t.Errorf("%s 宽 %d 应有 %q：%+v %v", lang, w, want, r, set.Texts())
					}
				}
				if dir != "" {
					save(t, filepath.Join(dir, fmt.Sprintf("scene-settings-%s-%d-%s.png", lang, w, map[bool]string{false: "light", true: "dark"}[dark])), set.Image())
				}
			}
		}
	}
}
