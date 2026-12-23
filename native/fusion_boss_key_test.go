package main

import (
	"errors"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/egoist/mygo/ui"

	"github.com/toskr/native/internal/store"
)

// fakeHotkeys：假的系统快捷键注册表。bad 里的组合键注册不上。
type fakeHotkeys struct {
	on  map[string]func()
	bad string
}

func useFakeHotkeys(t *testing.T) *fakeHotkeys {
	t.Helper()
	r := &fakeHotkeys{on: map[string]func(){}}
	on, off := hotkeyOn, hotkeyOff
	hotkeyOn = func(acc string, fn func()) error {
		if acc == r.bad || r.on[acc] != nil {
			return errors.New("注册不上")
		}
		r.on[acc] = fn
		return nil
	}
	hotkeyOff = func(acc string) { delete(r.on, acc) }
	t.Cleanup(func() { hotkeyOn, hotkeyOff = on, off })
	return r
}

func (r *fakeHotkeys) held() string {
	var keys []string
	for k := range r.on {
		keys = append(keys, k)
	}
	slices.Sort(keys)
	return strings.Join(keys, " ")
}

// 只在用得上时占着组合键：一次融合都没开过、什么也没指定，或总开关关着时让给别的应用；人在工作台上时一直占着。
func TestBossKeyHeld(t *testing.T) {
	r := useFakeHotkeys(t)
	a, _, _, _ := bossTestApp(t)
	check := func(what, want string) {
		t.Helper()
		if got := r.held(); got != want || a.bossHeld != want {
			t.Fatalf("%s：占着 %q（记的是 %q），想要 %q", what, got, a.bossHeld, want)
		}
	}
	a.openSettingsState()
	a.setPrivate = ""
	a.saveSettings()
	check("有工作组合", bossKeyDefault)
	a.fuseAssignRole(fuseRoleWork, "")
	check("都没指定，融合开着", bossKeyDefault)
	set, _ := a.fuseCurrentSet()
	a.fuseExit("测试")
	check("记着上一次的融合", bossKeyDefault)
	a.fuseSaveSet(fuseSet{})
	check("没有融合可留", "")
	a.fuseSaveSet(set)
	check("第一次开融合之后", bossKeyDefault)
	a.fuseSaveSet(fuseSet{})
	a.setPrivate = bossChat
	a.saveSettings()
	check("有要隐藏的应用", bossKeyDefault)
	a.setBossEnabled(false)
	check("总开关关着", "")
	a.setBossEnabled(true)
	check("总开关打开", bossKeyDefault)

	r.on[bossKeyDefault]() // 按下
	if a.boss == nil || !a.boss.away {
		t.Fatal("按下应切到工作台")
	}
	a.patchSettings(func(s *store.Settings) { s.BossOff, s.PrivateApps = true, nil })
	a.bossKeySync()
	check("在工作台上", bossKeyDefault)
	r.on[bossKeyDefault]()
	if a.boss != nil {
		t.Fatal("再按应切回")
	}
	check("切回之后", "")

	a.patchSettings(func(s *store.Settings) { s.BossOff = false })
	a.fuseSaveSet(fuseSet{})
	if err := a.setHotkey(hotkeySlots[hotkeyBoss], "Ctrl+Alt+J"); err != nil || a.store.Settings().BossKey != "Ctrl+Alt+J" {
		t.Fatal("还用不上时也能录好存着", err)
	}
	check("录好但用不上", "")
	a.fuseAssignRole(fuseRoleWork, "上班")
	check("指定工作组合之后", "Ctrl+Alt+J")
}

// 启动时按设置注册；换绑先注销旧的；新键注册不上时不改、旧键照用。
func TestBossKeyRebind(t *testing.T) {
	r := useFakeHotkeys(t)
	a, _, _, _ := bossTestApp(t)
	boss := hotkeySlots[hotkeyBoss]
	a.bossKeySync()
	if err := a.setHotkey(boss, "Ctrl+Alt+J"); err != nil || r.held() != "Ctrl+Alt+J" {
		t.Fatal("应换成新键", err, r.held())
	}
	r.bad = "Ctrl+Alt+K"
	if err := a.setHotkey(boss, "Ctrl+Alt+K"); err == nil || r.held() != "Ctrl+Alt+J" || a.store.Settings().BossKey != "Ctrl+Alt+J" {
		t.Fatal("注册不上应保留旧键", err, r.held())
	}
	if err := a.setHotkey(boss, ""); err != nil || r.held() != bossKeyDefault || a.store.Settings().BossKey != "" {
		t.Fatal("清除应恢复默认并注册上", err, r.held())
	}
	a.setBossEnabled(false)
	r.bad, a.hudText = bossKeyDefault, ""
	a.setBossEnabled(true)
	if r.held() != "" || a.bossHeld != "" || !strings.Contains(a.hudText, "占用") {
		t.Fatalf("注册不上应提示：%q %q", r.held(), a.hudText)
	}
	a.hudText = ""
	a.openSettingsState()
	a.saveSettings()
	a.saveSettings()
	if a.hudText != "" {
		t.Fatalf("改别的设置时不该反复提示：%q", a.hudText)
	}
	if !strings.Contains(a.bossKeyHint(), "占用") {
		t.Fatal("设置里应说明这个键被占用", a.bossKeyHint())
	}
	r.bad = ""
	a.setBossEnabled(false)
	a.setBossEnabled(true)
	if r.held() != bossKeyDefault {
		t.Fatal("别的应用让出来之后，关开一次总开关应注册上", r.held())
	}
}

// 什么都没设过的人：默认键注册不上时不弹提示，只在设置里说。
func TestBossKeySilentWhenUnset(t *testing.T) {
	r := useFakeHotkeys(t)
	a, _, _, _ := bossTestApp(t)
	bossUnset(a)
	_ = a.bossKeyHold("")
	r.bad, a.hudText = bossKeyDefault, ""
	a.bossKeySync()
	if a.hudText != "" || a.bossFailed != bossKeyDefault || !strings.Contains(a.bossKeyHint(), "占用") {
		t.Fatalf("不该弹提示：%q %q", a.hudText, a.bossKeyHint())
	}
}

// 默认的 ⌥⇧D 早就录给别的动作了：不抢，老板键当没设；那边让出来之后默认又能用。
func TestBossKeyDefaultTaken(t *testing.T) {
	r := useFakeHotkeys(t)
	next := bossKeyDefault
	for name, st := range map[string]store.Settings{
		"面板": {PanelHotkey: bossKeyDefault}, "封存": {SceneSaveKey: bossKeyDefault}, "下一个应用": {FuseNextKey: &next},
	} {
		if got := bossKeyOf(st); got != "" {
			t.Errorf("%s 在用 ⌥⇧D：老板键 %q，应当没有", name, got)
		}
	}
	a, _, _, _ := bossTestApp(t)
	a.patchSettings(func(s *store.Settings) { s.SceneSaveKey = bossKeyDefault })
	a.bossKeySync()
	if r.held() != "" {
		t.Fatal("不该抢别的动作的键", r.held())
	}
	if err := a.setHotkey(hotkeySlots[hotkeyBoss], ""); err == nil || !strings.Contains(err.Error(), "封存当前现场") || r.held() != "" {
		t.Fatal("恢复不了默认，应说明被谁用着", err, r.held())
	}
	if err := a.setHotkey(hotkeySlots[hotkeyScene], "Ctrl+Alt+S"); err != nil || r.held() != bossKeyDefault {
		t.Fatal("那边让出来之后应注册上默认键", err, r.held())
	}
	if err := a.setHotkey(hotkeySlots[hotkeyScene], bossKeyDefault); err == nil {
		t.Fatal("老板键在用的不能录给别的动作")
	}
}

// 设置 › 快捷键 › 秒切工作台：一直显示录制框，默认 ⌥⇧D；⌫ 恢复默认；还用不上时说明要先指定什么；总开关关着时不显示。
func TestBossKeySettings(t *testing.T) {
	agentTestHome(t)
	orig := readSymbolicHotkeys
	t.Cleanup(func() { readSymbolicHotkeys = orig })
	readSymbolicHotkeys = func() map[int]symEntry { return nil }
	a, _, _, _ := bossTestApp(t)
	a.bark.loaded = true
	const field, idle = "秒切工作台快捷键：", "打开过一次融合后生效"
	set := settingsAt(t, a, "快捷键")
	if set.HasText(idle) {
		t.Fatal("已经指定了工作组合")
	}
	mustClick(t, set, field+"⌥⇧D，点击录制")
	if a.recordingKey != "boss" || !set.HasText("Esc 取消 · ⌫ 恢复默认") {
		t.Fatalf("应进入录制：%q %v", a.recordingKey, set.Texts())
	}
	set.Key(ui.Ctrl|ui.Alt, ui.KeyJ)
	set.Frame()
	if got := a.store.Settings().BossKey; got != "Ctrl+Alt+J" {
		t.Fatalf("应录成 ⌃⌥J：%q", got)
	}
	mustClick(t, set, field+"⌃⌥J，点击录制")
	set.Key(ui.Alt|ui.Shift, ui.KeyD) // 录回默认键：不能被冲突检查拦下
	set.Frame()
	if got := a.store.Settings().BossKey; got != "" || a.recordingKey != "" {
		t.Fatalf("录回默认键应存空：%q %q", got, a.hudText)
	}
	if err := a.setHotkey(hotkeySlots[hotkeyBoss], "Ctrl+Alt+J"); err != nil {
		t.Fatal(err)
	}
	set.Frame()
	mustClick(t, set, field+"⌃⌥J，点击录制")
	set.Key(0, ui.KeyBackspace)
	set.Frame()
	if _, ok := set.Find(field + "⌥⇧D，点击录制"); !ok || a.store.Settings().BossKey != "" {
		t.Fatalf("⌫ 应恢复默认：%v", set.Texts())
	}
	bossUnset(a)
	a.fuseExit("测试")
	a.fuseSaveSet(fuseSet{})
	if set.Frame(); !set.HasText(idle) {
		t.Fatalf("还用不上时应说明：%v", set.Texts())
	}
	a.patchSettings(func(s *store.Settings) { s.BossOff = true })
	if set = settingsAt(t, a, "快捷键"); set.HasText("秒切工作台") {
		t.Fatal("总开关关着时不显示这一行")
	}
}

// 截图目检：默认键、正在录、还用不上，中英文 × 浅深色 × 1040 / 560 宽。
func TestBossKeyShots(t *testing.T) {
	dir := os.Getenv("TOSKR_SHOT_DIR")
	if dir == "" {
		t.Skip("只在要截图时跑")
	}
	agentTestHome(t)
	defer setLanguage("zh", nil)
	for _, lang := range []string{"zh", "en"} {
		setLanguage(lang, nil)
		for _, mode := range []string{"ready", "record", "idle"} {
			a, _, _, _ := bossTestApp(t)
			a.bark.loaded = true
			if mode == "idle" {
				bossUnset(a)
				a.fuseExit("测试")
				a.fuseSaveSet(fuseSet{})
			}
			a.openSettingsState()
			for _, w := range []int{1040, 560} {
				for _, dark := range []bool{false, true} {
					a.setJump, a.recordingKey = "快捷键", ""
					set := ui.NewTester(a.settingsView, w, 900)
					settled(set, dark)
					if mode == "record" {
						a.recordingKey = "boss"
						settled(set, dark)
					}
					save(t, filepath.Join(dir, "boss-key-"+mode+"-"+lang+"-"+itoa(w)+map[bool]string{false: "-light", true: "-dark"}[dark]+".png"), set.Image())
				}
			}
		}
	}
}

// 命令面板和融合选项菜单里都有这一项：在工作台上变成「切回原来的窗口」，总开关关着时不出（人还在工作台上除外）。
func TestBossEntries(t *testing.T) {
	a, _, _, _ := bossTestApp(t)
	tt := ui.NewTester(a.panelView, 360, 720)
	cmd := func() *cmdItem {
		items := a.commandItems("")
		if i := slices.IndexFunc(items, func(it cmdItem) bool { return it.id == "boss" }); i >= 0 {
			return &items[i]
		}
		return nil
	}
	menu := func() []string {
		t.Helper()
		a.fuseSetOpen(true)
		tt.Frame()
		mustClick(t, tt, "融合选项")
		return tt.Menu()
	}
	if it := cmd(); it == nil || it.label != "秒切工作台" || it.shortcut != "⌥⇧D" {
		t.Fatalf("命令面板里应有「秒切工作台」：%+v", it)
	}
	if m := menu(); !slices.Contains(m, "秒切工作台") || slices.Contains(m, "切回原来的窗口") {
		t.Fatalf("融合菜单：%v", m)
	}
	if err := tt.ChooseMenuItem("秒切工作台"); err != nil {
		t.Fatal(err)
	}
	if a.boss == nil || !a.boss.away {
		t.Fatal("菜单里应能切过去")
	}
	if it := cmd(); it == nil || it.label != "切回原来的窗口" {
		t.Fatalf("在工作台上命令应变成切回：%+v", it)
	}
	a.patchSettings(func(s *store.Settings) { s.BossOff = true })
	if m := menu(); !slices.Contains(m, "切回原来的窗口") || slices.Contains(m, "秒切工作台") {
		t.Fatalf("在工作台上菜单应变成切回：%v", m)
	}
	tt.CloseMenu()
	cmd().run()
	if a.boss != nil {
		t.Fatal("命令应能切回")
	}
	if cmd() != nil {
		t.Fatal("总开关关着时命令面板不出这一项")
	}
	if m := menu(); slices.Contains(m, "秒切工作台") || slices.Contains(m, "切回原来的窗口") {
		t.Fatalf("总开关关着时菜单不出这一项：%v", m)
	}
	tt.CloseMenu()
	a.patchSettings(func(s *store.Settings) { s.BossOff = false })
	bossUnset(a)
	a.fuseExit("测试")
	a.fuseSaveSet(fuseSet{})
	if it := cmd(); it == nil || it.shortcut != "" {
		t.Fatalf("还用不上时没占着键，不写快捷键：%+v", it)
	}
}
