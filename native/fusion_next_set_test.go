package main

import (
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/egoist/mygo/ui"

	"github.com/toskr/native/internal/store"
)

// 按一下换到下一份：按列表顺序轮，不开选窗和总览；气泡说换到了哪份、再按到哪份。
func TestFuseNextSet(t *testing.T) {
	a, _, h, _ := fuseTestApp(t)
	press := hotkeySlots[hotkeyNextSet].run
	press(a) // 没开融合：不做事
	if a.fuse != nil || a.batch != nil {
		t.Fatal("没开融合时不该有动作")
	}
	a.fuseEnterTarget()
	fuseAddWin(a, h, 8, 43, "Ghostty", fuseWinB)
	press(a)
	if !strings.Contains(a.hudText, "还没有存过组合") || a.fuse == nil {
		t.Fatal("没有组合时应说明", a.hudText)
	}
	set := testNamedSet
	a.namedSets = []*fuseNamedSet{set("终端", "Ghostty")}
	want := func(name, said string, ids ...uint32) {
		t.Helper()
		press(a)
		waitFor(t, func() bool { return a.fuse != nil && a.fuse.named == name })
		fuseTicks(a, fuseSettleTicks)
		if got := fuseIDs(a.fuse); !slices.Equal(got, ids) || a.hudText != said {
			t.Fatalf("%s：窗口 %v 气泡 %q", name, got, a.hudText)
		}
		if a.batch != nil || a.fuse.overview != nil || a.fuse.open || !a.fuse.enterOverview.IsZero() {
			t.Fatal(name, "：不该开选窗、总览或面板")
		}
	}
	want("终端", "已切到「终端」", 8) // 现在这份没有名字：从第一份开始
	a.hudText = ""
	if press(a); a.hudText != "只存了这一份组合" || a.fuse.named != "终端" {
		t.Fatal("只有一份：只提示", a.hudText)
	}
	a.namedSets = append(a.namedSets, set("写代码", "Cursor", "Ghostty"), set("看代码", "Cursor"))
	want("写代码", "已切到「写代码」 · 再按到「看代码」", 7, 8)
	want("看代码", "已切到「看代码」 · 再按到「终端」", 7)
	want("终端", "已切到「终端」 · 再按到「写代码」", 8)

	a.deliverBusy = true
	if press(a); a.fuse.named != "终端" {
		t.Fatal("发送中不换")
	}
	a.deliverBusy = false

	// 秒切工作台上、专注切到心流组合时：只说明，窗口不动
	f := a.fuse
	a.boss = &fuseBoss{}
	if press(a); a.fuse != f || !strings.Contains(a.hudText, "先切回原来的窗口") {
		t.Fatal("工作台上不换", a.hudText)
	}
	a.boss = nil
	a.flock = &focusLock{scene: &fuseScene{}}
	if press(a); a.fuse != f || !strings.Contains(a.hudText, "专注结束后") {
		t.Fatal("专注中不换", a.hudText)
	}
	a.flock = nil
}

// 录制：只在融合开着时占用，不和别的快捷键重复；老板键的默认让着它。
func TestFuseNextSetKey(t *testing.T) {
	s := hotkeySlots[hotkeyNextSet]
	if s.id != "fusenextset" || !s.fused() || s.get(store.Settings{}) != "" || trKeyEN(s.label) != "Fusion: next set" {
		t.Fatalf("位置、名字或默认不对 %q", s.id)
	}
	a, _, _, _ := fuseTestApp(t)
	if err := a.setHotkey(s, "Ctrl+Alt+S"); err != nil || a.store.Settings().FuseNextSetKey != "Ctrl+Alt+S" {
		t.Fatal("没存下来", err)
	}
	if err := a.setHotkey(hotkeySlots[hotkeyScene], "Ctrl+Alt+S"); err == nil || !strings.Contains(err.Error(), s.label) {
		t.Fatal("不应和别的快捷键重复", err)
	}
	if got := bossKeyOf(store.Settings{FuseNextSetKey: bossKeyDefault}); got != "" {
		t.Fatal("默认老板键应让给它", got)
	}
}

func trKeyEN(s string) string { return en[s] }

func testNamedSet(name string, apps ...string) *fuseNamedSet {
	ns := &fuseNamedSet{Name: name}
	for _, b := range apps {
		ns.Set.Members = append(ns.Set.Members, fuseMember{Bundle: "com.example." + strings.ToLower(b), App: b})
	}
	return ns
}

// fuseSetsApp：融合开着（两扇窗口），存着三份组合：终端 / 写代码 / 看代码。
func fuseSetsApp(t *testing.T) (*app, *ui.Tester) {
	t.Helper()
	a, tt, h, _ := fuseTestApp(t)
	a.patchSettings(func(s *store.Settings) { s.FuseTourSeen, s.BossOff = true, true }) // 开过融合后老板键也占一个，另有用例
	a.namedSets = []*fuseNamedSet{testNamedSet("终端", "Ghostty"), testNamedSet("写代码", "Cursor", "Ghostty"), testNamedSet("看代码", "Cursor")}
	a.fuseEnterTarget()
	fuseAddWin(a, h, 8, 43, "Ghostty", fuseWinB)
	return a, tt
}

// 上一份：反着轮；现在这份没有名字时从最后一份开始。拦截和「下一份」是同一处。
func TestFusePrevSet(t *testing.T) {
	press := hotkeySlots[hotkeyPrevSet].run
	a, _ := fuseSetsApp(t)
	for _, want := range [][2]string{{"看代码", "写代码"}, {"写代码", "终端"}, {"终端", "看代码"}, {"看代码", "写代码"}} {
		press(a)
		waitFor(t, func() bool { return a.fuse != nil && a.fuse.named == want[0] })
		fuseTicks(a, fuseSettleTicks)
		if a.hudText != "已切到「"+want[0]+"」 · 再按到「"+want[1]+"」" {
			t.Fatal("顺序或气泡不对", want, a.hudText)
		}
	}
	f := a.fuse
	a.boss = &fuseBoss{}
	if press(a); a.fuse != f || !strings.Contains(a.hudText, "先切回原来的窗口") {
		t.Fatal("工作台上不换", a.hudText)
	}
	a.boss = nil

	s := hotkeySlots[hotkeyPrevSet]
	if s.id != "fuseprevset" || !s.fused() || s.get(store.Settings{}) != "" || trKeyEN(s.label) != "Fusion: previous set" {
		t.Fatalf("位置、名字或默认不对 %q", s.id)
	}
	if err := a.setHotkey(s, "Ctrl+Alt+P"); err != nil || a.store.Settings().FusePrevSetKey != "Ctrl+Alt+P" {
		t.Fatal("没存下来", err)
	}
	if got := bossKeyOf(store.Settings{FusePrevSetKey: bossKeyDefault}); got != "" {
		t.Fatal("默认老板键应让给它", got)
	}
}

// 数字键：只在融合开着时占用，存了几份占几个；按下直接到那一份。
func TestFuseSetDigits(t *testing.T) {
	r := useFakeHotkeys(t)
	a, _ := fuseSetsApp(t)
	digits := hotkeySlots[hotkeySetDigits]
	if digits.id != fuseDigitsID || !digits.fused() || digits.get(store.Settings{}) != "" || trKeyEN(digits.label) != "Fusion: jump to set by number" {
		t.Fatalf("位置、名字或默认不对 %q", digits.id)
	}
	if err := a.setHotkey(digits, "Ctrl+Alt+1"); err != nil || a.store.Settings().FuseSetDigits != "Ctrl+Alt+1" {
		t.Fatal("没存下来", err)
	}
	three := "Ctrl+Alt+1 Ctrl+Alt+2 Ctrl+Alt+3"
	if r.held() != three {
		t.Fatal("三份组合占三个", r.held())
	}
	go1 := func(key, name, said string) {
		t.Helper()
		a.hudText = ""
		r.on[key]()
		waitFor(t, func() bool { return a.fuse != nil && a.fuse.named == name })
		fuseTicks(a, fuseSettleTicks)
		if a.hudText != said || a.batch != nil || a.fuse.overview != nil || a.fuse.open {
			t.Fatal("没直接到，或开了别的界面", name, a.hudText)
		}
		if r.held() != three {
			t.Fatal("换完要重新占上", r.held())
		}
	}
	go1("Ctrl+Alt+3", "看代码", "已切到「看代码」")
	go1("Ctrl+Alt+1", "终端", "已切到「终端」")
	f := a.fuse
	go1("Ctrl+Alt+1", "终端", "已经是这个组合")
	a.boss = &fuseBoss{}
	if r.on["Ctrl+Alt+2"](); a.fuse != f || !strings.Contains(a.hudText, "先切回原来的窗口") {
		t.Fatal("工作台上不换", a.hudText)
	}
	a.boss = nil
	a.flock = &focusLock{scene: &fuseScene{}}
	if r.on["Ctrl+Alt+2"](); a.fuse != f || !strings.Contains(a.hudText, "专注结束后") {
		t.Fatal("专注中不换", a.hudText)
	}
	a.flock = nil

	// 存删组合跟着变；第十份起没有数字键
	a.fuseDeleteNamed("写代码")
	if r.held() != "Ctrl+Alt+1 Ctrl+Alt+2" {
		t.Fatal("删掉一份应让出一个", r.held())
	}
	sets := slices.Clone(a.fuseNamedSets())
	for i := range 10 {
		sets = append(sets, testNamedSet("组合"+itoa(i), "Cursor"))
	}
	if a.fuseCommitSets(sets, "测试"); len(r.on) != 9 || a.fuseSetLine(9, sets[9]) != fuseSetSummary(&sets[9].Set) || !strings.HasPrefix(a.fuseSetLine(8, sets[8]), "⌃⌥9 · ") {
		t.Fatal("最多九个，列表里写着各自的键", r.held())
	}
	a.fuseExit("测试")
	if len(r.on) != 0 || strings.Contains(a.fuseSetLine(0, sets[0]), "⌃⌥") {
		t.Fatal("退出融合应全部让出", r.held())
	}
}

// 换绑：没开融合时只试一下就让出来；有一个注册不上就整套不改；和别的快捷键互不重复。
func TestFuseSetDigitsRebind(t *testing.T) {
	r := useFakeHotkeys(t)
	a, _ := fuseSetsApp(t)
	digits := hotkeySlots[hotkeySetDigits]
	r.bad = "Ctrl+Alt+7"
	if err := a.setHotkey(digits, "Ctrl+Alt+1"); err == nil || !strings.Contains(err.Error(), "⌃⌥7") || a.store.Settings().FuseSetDigits != "" || len(r.on) != 0 {
		t.Fatal("注册不上应说出是哪个键，并且不改", err, r.held())
	}
	r.bad = ""
	if err := a.setHotkey(digits, "Ctrl+Alt+1"); err != nil {
		t.Fatal(err)
	}
	r.bad = "Ctrl+Shift+2"
	if err := a.setHotkey(digits, "Ctrl+Shift+1"); err == nil || r.held() != "Ctrl+Alt+1 Ctrl+Alt+2 Ctrl+Alt+3" {
		t.Fatal("换不成应保留原来的", err, r.held())
	}
	if err := a.setHotkey(hotkeySlots[hotkeyPrevSet], "Ctrl+Alt+5"); err == nil || !strings.Contains(err.Error(), digits.label) {
		t.Fatal("别的快捷键不能录成其中一个", err)
	}
	a.fuseExit("测试")
	if err := a.setHotkey(digits, "Alt+Shift+1"); err != nil || len(r.on) != 0 {
		t.Fatal("没开融合：存好但不占", err, r.held())
	}
	if err := a.setHotkey(hotkeySlots[hotkeyPrevSet], "Ctrl+Alt+5"); err != nil {
		t.Fatal("让出来之后别的快捷键可以用", err)
	}
	if err := a.setHotkey(digits, "Ctrl+Alt+1"); err == nil || !strings.Contains(err.Error(), "上一份组合") {
		t.Fatal("九个里有一个被别的动作用着就不能录", err)
	}
	if err := a.setHotkey(digits, ""); err != nil || a.store.Settings().FuseSetDigits != "" {
		t.Fatal("清除", err)
	}
}

// 设置里录制：按哪个数字都录成整套；字母和系统占着的（⇧⌘3 截屏）不收，留在录制态。
func TestFuseSetDigitsRecord(t *testing.T) {
	useFakeHotkeys(t)
	agentTestHome(t)
	orig := readSymbolicHotkeys
	t.Cleanup(func() { readSymbolicHotkeys = orig })
	readSymbolicHotkeys = func() map[int]symEntry { return nil }
	a, _ := fuseSetsApp(t)
	a.bark.loaded = true
	const field = "融合：数字键直达组合快捷键："
	set := settingsAt(t, a, "快捷键")
	mustClick(t, set, field+"未设置，点击录制")
	if !set.HasText("修饰键 + 任一数字…") {
		t.Fatal("应提示按数字", set.Texts())
	}
	press := func(mods ui.Modifiers, key ui.Key, hud string) {
		t.Helper()
		a.hudText = ""
		set.Key(mods, key)
		set.Frame()
		if !strings.Contains(a.hudText, hud) || a.recordingKey != fuseDigitsID || a.store.Settings().FuseSetDigits != "" {
			t.Fatalf("不该收：%q %q", a.hudText, a.recordingKey)
		}
	}
	press(ui.Ctrl|ui.Alt, ui.KeyJ, "加一个数字")
	press(ui.Ctrl|ui.Alt, ui.Key0, "加一个数字")
	press(ui.Cmd|ui.Shift, ui.Key1, "⇧⌘3")
	press(ui.Cmd, ui.Key2, "通用的快捷键")
	set.Key(ui.Ctrl|ui.Alt, ui.Key4)
	set.Frame()
	if a.store.Settings().FuseSetDigits != "Ctrl+Alt+1" || !strings.Contains(a.hudText, "⌃⌥1–9") {
		t.Fatalf("按任一数字都录成整套：%q %q", a.store.Settings().FuseSetDigits, a.hudText)
	}
	if _, ok := set.Find(field + "⌃⌥1–9，点击录制"); !ok {
		t.Fatal("应写成 ⌃⌥1–9", set.Texts())
	}
	mustClick(t, set, field+"⌃⌥1–9，点击录制")
	set.Key(0, ui.KeyBackspace)
	if set.Frame(); a.store.Settings().FuseSetDigits != "" {
		t.Fatal("⌫ 应清除")
	}
}

// 截图目检：设置里两行（没录 / 正在录 / 录好），组合页的数字键。
func TestFuseSetKeyShots(t *testing.T) {
	dir := os.Getenv("TOSKR_SHOT_DIR")
	if dir == "" {
		t.Skip("只在要截图时跑")
	}
	agentTestHome(t)
	defer setLanguage("zh", nil)
	for _, lang := range []string{"zh", "en"} {
		setLanguage(lang, nil)
		useFakeHotkeys(t)
		a, tt := fuseSetsApp(t)
		a.bark.loaded = true
		a.openSettingsState()
		for _, mode := range []string{"empty", "record", "set"} {
			if mode == "set" {
				if err := a.setHotkey(hotkeySlots[hotkeySetDigits], "Ctrl+Alt+1"); err != nil {
					t.Fatal(err)
				}
			}
			for _, w := range []int{1040, 560} {
				for _, dark := range []bool{false, true} {
					a.setJump, a.recordingKey = "快捷键", ""
					set := ui.NewTester(a.settingsView, w, 900)
					settled(set, dark)
					if mode == "record" {
						a.recordingKey = fuseDigitsID
						settled(set, dark)
					}
					save(t, filepath.Join(dir, "set-keys-"+mode+"-"+lang+"-"+itoa(w)+map[bool]string{false: "-light", true: "-dark"}[dark]+".png"), set.Image())
				}
			}
		}
		a.fuseNameOpen(false)
		for _, dark := range []bool{false, true} {
			settled(tt, dark)
			save(t, filepath.Join(dir, "set-list-"+lang+map[bool]string{false: "-light", true: "-dark"}[dark]+".png"), tt.Image())
		}
	}
}
