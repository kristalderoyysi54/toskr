package main

import (
	"fmt"
	"os"
	"path/filepath"
	"reflect"
	"slices"
	"strings"
	"testing"

	"github.com/egoist/mygo/ui"

	"github.com/toskr/native/internal/store"
)

func TestAccelFrom(t *testing.T) {
	for _, c := range []struct {
		mods ui.Modifiers
		key  ui.Key
		want string
		ok   bool
	}{
		{ui.Cmd | ui.Shift, ui.KeyN, "Shift+Cmd+N", true},
		{ui.Ctrl | ui.Alt, ui.KeySpace, "Ctrl+Alt+Space", true},
		{0, ui.KeyF5, "F5", true},
		{ui.Shift, ui.KeyA, "", false}, // 单 ⇧ 不算全局快捷键
		{ui.Cmd, ui.KeyEscape, "", false},
		{ui.Cmd | ui.Shift, ui.KeySemicolon, "Shift+Cmd+;", true}, // 符号键（用户 2026-11-12 录 ⇧⌘; 被静默忽略）
		{ui.Ctrl, ui.KeyBackslash, "Ctrl+\\", true},
	} {
		if got, ok := accelFrom(c.mods, c.key); got != c.want || ok != c.ok {
			t.Errorf("accelFrom(%v,%v) = %q %v，应为 %q %v", c.mods, c.key, got, ok, c.want, c.ok)
		}
	}
	if got := store.TauriAccel("Cmd+Shift+KeyN"); got != "Cmd+Shift+N" {
		t.Errorf("Tauri 写法转换 %q", got)
	}
	if keyLabel("Shift+Cmd+N") != "⇧⌘N" {
		t.Errorf("显示 %q", keyLabel("Shift+Cmd+N"))
	}
}

// 设置「快捷键」：点击录制、按组合生效、与其他快捷键冲突时拒绝、⌫ 清除；双击行为与捕获存入分组写回。
func TestHotkeyRecorderAndCaptureSettings(t *testing.T) {
	a, _ := testApp(t)
	a.openSettingsState()
	a.setPage = 1 // 快捷键
	st := ui.NewTester(a.settingsView, 1040, 720)
	st.Frame()
	if err := st.Click("开关面板快捷键：⇧⌘C，点击录制"); err != nil {
		t.Fatalf("%v %v", err, st.Texts())
	}
	st.Frame()
	if a.recordingKey != "panel" || !st.HasText("按下新的快捷键…") {
		t.Fatalf("应进入录制 %q", a.recordingKey)
	}
	st.Key(ui.Shift, ui.KeyA) // 缺 ⌘⌃⌥：继续等
	st.Key(ui.Cmd|ui.Shift, ui.KeyK)
	st.Frame()
	if got := a.store.Settings().PanelHotkey; got != "Shift+Cmd+K" || a.recordingKey != "" || a.shortcut != got {
		t.Fatalf("面板快捷键 %q recording=%q", got, a.recordingKey)
	}
	// 截图录成同一组合 → 冲突拒绝
	_ = st.Click("截图快捷键：⌃⌥A，点击录制")
	st.Frame()
	st.Key(ui.Cmd|ui.Shift, ui.KeyK)
	st.Frame()
	if a.store.Settings().ScreenshotKey != "Ctrl+Alt+A" || a.hudKind != "warn" {
		t.Fatalf("冲突应拒绝 %q hud=%s %s", a.store.Settings().ScreenshotKey, a.hudKind, a.hudText)
	}
	// 新建笔记：录制后 ⌫ 清除
	_ = st.Click("新建笔记快捷键：未设置，点击录制")
	st.Frame()
	st.Key(ui.Cmd|ui.Alt, ui.KeyN)
	st.Frame()
	if a.store.Settings().NewNoteKey != "Alt+Cmd+N" {
		t.Fatalf("新建笔记 %q", a.store.Settings().NewNoteKey)
	}
	_ = st.Click("新建笔记快捷键：⌥⌘N，点击录制")
	st.Frame()
	st.Key(0, ui.KeyBackspace)
	st.Frame()
	if a.store.Settings().NewNoteKey != "" {
		t.Fatal("⌫ 应清除")
	}

	a.setJump = "划词捕获" // 双击行为、捕获存入在「捕获 → 划词捕获」
	st.Frame()
	_ = st.Click("只划词")
	st.Frame()
	if !a.store.Settings().DoubleTapCaptureOnly {
		t.Fatal("双击行为应写回")
	}
	sec := a.store.AddSection("摘录")
	cur := a.store.Settings()
	cur.CaptureSection = sec
	_ = a.store.SetSettings(cur)
	if a.captureSection() != sec {
		t.Fatal("捕获应存入设定分组")
	}
	a.store.DeleteSection(sec)
	if a.captureSection() != store.SectionInbox {
		t.Fatal("分组删掉后回收件箱")
	}
}

// 录制冲突检测：系统快捷键（按用户配置，缺省按默认值）、写死的锁屏、只按 ⌘ 的应用通用命令都拒绝；配置里关掉的放行。
func TestHotkeyConflict(t *testing.T) {
	user := parseSymbolicHotkeys([]byte(`{"AppleSymbolicHotKeys":{
		"30":{"enabled":true,"value":{"type":"standard","parameters":[52,21,1179648]}},
		"64":{"enabled":false,"value":{"type":"standard","parameters":[65535,49,1048576]}},
		"61":{"enabled":1,"value":{"type":"standard","parameters":[32,49,786432]}},
		"32":{"enabled":true,"value":{"type":"standard","parameters":[65535,126,8650752]}},
		"500":{"enabled":true,"value":{"type":"standard","parameters":[106,38,1310720]}}}}`))
	for _, c := range []struct {
		mods ui.Modifiers
		key  ui.Key
		bad  bool
	}{
		{ui.Cmd | ui.Shift, ui.Key4, true},    // 截取所选区域（配置）
		{ui.Cmd | ui.Shift, ui.Key3, true},    // 截屏（配置里没有：按默认值）
		{ui.Cmd, ui.KeySpace, false},          // 聚焦搜索已在设置里关掉
		{ui.Ctrl | ui.Alt, ui.KeySpace, true}, // 下一个输入法（enabled 为数字 1）
		{ui.Ctrl, ui.KeyUp, true},             // 调度中心：配置带 fn 位也要认出
		{ui.Cmd | ui.Ctrl, ui.KeyJ, true},     // 不认识的编号：用户自定义系统快捷键
		{ui.Cmd | ui.Ctrl, ui.KeyQ, true},     // 锁定屏幕（写死）
		{ui.Cmd, ui.KeyC, true},               // 应用通用 ⌘C
		{ui.Cmd, ui.KeySemicolon, true},       // ⌘;
		{ui.Cmd | ui.Shift, ui.KeySemicolon, false},
		{ui.Cmd | ui.Shift, ui.KeyC, false},
		{ui.Cmd, ui.KeyF5, false},
	} {
		if got := hotkeyConflict(c.mods, c.key, user) != ""; got != c.bad {
			t.Errorf("%v+%v 冲突=%v，应为 %v", c.mods, c.key, got, c.bad)
		}
	}
}

// 录到冲突组合：不保存、留在录制态，换一个可用组合后照常生效。
func TestHotkeyRecorderRejectsConflict(t *testing.T) {
	orig := readSymbolicHotkeys
	t.Cleanup(func() { readSymbolicHotkeys = orig })
	readSymbolicHotkeys = func() map[int]symEntry { return nil } // 只按默认值，不读本机配置
	a, _ := testApp(t)
	a.openSettingsState()
	a.setPage = 1
	st := ui.NewTester(a.settingsView, 1040, 720)
	st.Frame()
	if err := st.Click("开关面板快捷键：⇧⌘C，点击录制"); err != nil {
		t.Fatalf("%v %v", err, st.Texts())
	}
	st.Frame()
	st.Key(ui.Cmd|ui.Shift, ui.Key4)
	st.Frame()
	if a.store.Settings().PanelHotkey != "Shift+Cmd+C" || a.recordingKey != "panel" || a.hudKind != "warn" {
		t.Fatalf("冲突应拒绝并继续录制 %q rec=%q hud=%s", a.store.Settings().PanelHotkey, a.recordingKey, a.hudKind)
	}
	st.Key(ui.Cmd|ui.Shift, ui.KeySemicolon)
	st.Frame()
	if got := a.store.Settings().PanelHotkey; got != "Shift+Cmd+;" || a.recordingKey != "" {
		t.Fatalf("换成可用组合应生效 %q", got)
	}
}

func TestAccelKeycode(t *testing.T) {
	for acc, want := range map[string][2]uint64{
		"Ctrl+Shift+Q": {12, symCtrl | symShift},
		"Alt+Cmd+F5":   {96, symAlt | symCmd},
		"Cmd+;":        {41, symCmd},
	} {
		code, flags, ok := accelKeycode(acc)
		if !ok || uint64(code) != want[0] || flags != want[1] {
			t.Errorf("%s → %d %#x %v，应为 %d %#x", acc, code, flags, ok, want[0], want[1])
		}
	}
	if _, _, ok := accelKeycode(""); ok {
		t.Error("空加速键不应解析成功")
	}
}

// 键帽：全局快捷键一键一格；清单里几种按法各一组。
func TestKeyCaps(t *testing.T) {
	for _, c := range []struct {
		slot int
		acc  string
		want []string
	}{
		{0, "Shift+Cmd+C", []string{"⇧", "⌘", "C"}},
		{0, "Ctrl+Shift+Space", []string{"⌃", "⇧", "空格"}},
		{0, "Alt+Up", []string{"⌥", "↑"}},
		{0, "F5", []string{"F5"}},
		{hotkeySetDigits, "Ctrl+Alt+1", []string{"⌃", "⌥", "1–9"}},
	} {
		if got := hotkeySlots[c.slot].caps(c.acc); !reflect.DeepEqual(got, c.want) {
			t.Errorf("%s → %q，应为 %q", c.acc, got, c.want)
		}
	}
	for key, want := range map[string][][]string{
		"⇧⇧ Shift":  {{"⇧ Shift", "⇧ Shift"}},
		"⌘K":        {{"⌘", "K"}},
		"⌥⌘← →":     {{"⌥", "⌘", "←"}, {"→"}},
		"⌘[ / ⌘]":   {{"⌘", "["}, {"⌘", "]"}},
		"t / m / w": {{"T"}, {"M"}, {"W"}},
		"⇧⌘⌫":       {{"⇧", "⌘", "⌫"}},
		"Space":     {{"空格"}},
		"双击卡片":      {{"双击卡片"}},
	} {
		if got := keyCaps(key); !reflect.DeepEqual(got, want) {
			t.Errorf("%s → %q，应为 %q", key, got, want)
		}
	}
}

// 设置里的快捷键：没录的是「录制快捷键」按钮；录过的带 ×，点 × 直接清除、不进录制；老板键的是恢复默认，已是默认时不显示。
func TestHotkeyClearButton(t *testing.T) {
	a, _ := testApp(t)
	a.patchSettings(func(s *store.Settings) { s.NewNoteKey, s.FuseSetDigits = "Ctrl+Alt+N", "Ctrl+Alt+1" })
	st := settingsAt(t, a, "快捷键")
	if _, ok := st.Find("清除「收成小窗」快捷键"); ok || !st.HasText("录制快捷键") {
		t.Fatalf("没录过的应是录制按钮、没有 × %v", st.Texts())
	}
	before := map[string]string{"新建笔记": "Ctrl+Alt+N", "融合：下一个应用": fuseNextDefault, "融合：数字键直达组合": "Ctrl+Alt+1"}
	for label, get := range map[string]func(store.Settings) string{
		"新建笔记":       func(s store.Settings) string { return s.NewNoteKey },
		"融合：下一个应用":   hotkeySlots[3].get,
		"融合：数字键直达组合": hotkeySlots[hotkeySetDigits].get,
	} {
		mustClick(t, st, "清除「"+label+"」快捷键")
		st.Frame()
		if got := get(a.store.Settings()); got != "" || a.recordingKey != "" {
			t.Fatalf("%s 点 × 应清除且不进录制：%q %q", label, got, a.recordingKey)
		}
		if a.hudText != "已清除「"+label+"」快捷键" || a.hudUndo == nil {
			t.Fatalf("%s 清除后应有能撤销的气泡：%q", label, a.hudText)
		}
		a.hudUndo()
		if got := get(a.store.Settings()); got != before[label] {
			t.Fatalf("%s 撤销应恢复 %q：%q", label, before[label], got)
		}
		st.Frame()
		mustClick(t, st, "清除「"+label+"」快捷键")
		st.Frame()
		mustClick(t, st, label+"快捷键：未设置，点击录制")
		if a.recordingKey == "" {
			t.Fatalf("%s 清除后点按钮应进入录制", label)
		}
		a.recordingKey = ""
		st.Frame()
	}

	const reset = "「秒切工作台」快捷键恢复默认"
	if _, ok := st.Find(reset); ok {
		t.Fatal("老板键已是默认：不该有恢复默认")
	}
	a.patchSettings(func(s *store.Settings) { s.BossKey = "Ctrl+Alt+J" })
	st.Frame()
	mustClick(t, st, reset)
	st.Frame()
	if got := bossKeyOf(a.store.Settings()); got != bossKeyDefault {
		t.Fatalf("应恢复默认 %q", got)
	}
	a.hudUndo()
	if got := bossKeyOf(a.store.Settings()); got != "Ctrl+Alt+J" {
		t.Fatalf("撤销应换回录过的 %q", got)
	}
}

// 清除之后：原来的组合键被别的动作录走了，撤销不抢，说明原因（⌘Z 也一样）；本来就没录的按 ⌫ 不出气泡。
func TestHotkeyClearUndoTaken(t *testing.T) {
	a, _ := testApp(t)
	a.patchSettings(func(s *store.Settings) { s.NewNoteKey = "Ctrl+Alt+N" })
	a.clearHotkey(hotkeySlots[2])
	if err := a.setHotkey(hotkeySlots[hotkeyProgress], "Ctrl+Alt+N"); err != nil {
		t.Fatal(err)
	}
	a.hudUndo()
	if st := a.store.Settings(); st.NewNoteKey != "" || st.ProgressKey != "Ctrl+Alt+N" || a.hudKind != "warn" {
		t.Fatalf("不该抢走别的动作的键：%q %q %s", st.NewNoteKey, st.ProgressKey, a.hudKind)
	}
	a.hudKind, a.hudText, a.hudUndo = "", "", nil
	a.clearHotkey(hotkeySlots[2])
	if a.hudText != "" || a.hudUndo != nil {
		t.Fatalf("没有可清除的不该出气泡：%q", a.hudText)
	}
}

// 录制中：按住的修饰键当场显示成键帽，松开就回到提示；录制框和「录制快捷键」按钮一样宽。
func TestHotkeyRecordingShowsHeld(t *testing.T) {
	defer setLanguage("zh", nil)
	for _, lang := range []string{"zh", "en"} {
		setLanguage(lang, nil)
		a, _ := testApp(t)
		st := settingsAt(t, a, "快捷键")
		name := func(state string) string {
			return fmt.Sprintf(tr("%s快捷键：%s，点击录制"), tr("回一句进度"), state)
		}
		idle, ok := st.Find(name(tr("未设置")))
		if !ok {
			t.Fatal(st.Texts())
		}
		a.recordingKey = "progress"
		st.Frame()
		rec, ok := st.Find(name(tr("按下新的快捷键…")))
		if !ok || rec.W != idle.W || max(rec.X-idle.X, idle.X-rec.X) > 0.5 {
			t.Fatalf("%s 录制框应和按钮同宽同位：%+v %+v", lang, idle, rec)
		}
		if hint, ok := st.Find(tr("按下新的快捷键…")); !ok || hint.X < rec.X || hint.X+hint.W > rec.X+rec.W {
			t.Fatalf("%s 提示应放得下：%+v %+v", lang, hint, rec)
		}
		shown := func() []string { // 录制框里的字：排在它的 Label 后面，到下一行的标题为止
			texts := st.Texts()
			i := slices.Index(texts, name(tr("按下新的快捷键…")))
			return texts[i+1 : i+1+slices.Index(texts[i+1:], tr("收成小窗"))]
		}
		st.HoldModifiers(ui.Ctrl | ui.Shift)
		st.Frame()
		if got := shown(); !slices.Equal(got, []string{"⌃", "⇧", "…"}) {
			t.Fatalf("%s 应显示按住的 ⌃ ⇧：%q", lang, got)
		}
		st.HoldModifiers(0)
		st.Frame()
		if got := shown(); !slices.Equal(got, []string{tr("按下新的快捷键…")}) {
			t.Fatalf("%s 松开后应回到提示：%q", lang, got)
		}
	}
}

// 快捷键页截图：录过 / 没录 / 录制中 / 清单展开，中英文、深浅色、宽窄、两套外观。
func TestHotkeyPageShots(t *testing.T) {
	dir := os.Getenv("TOSKR_SHOT_DIR")
	if dir == "" {
		t.Skip("只在要截图时跑")
	}
	base := curScheme
	defer func() { curScheme = base; setLanguage("zh", nil) }()
	for _, scheme := range []string{base, "platinum"} {
		for _, lang := range []string{"zh", "en"} {
			setLanguage(lang, nil)
			a, _ := testApp(t)
			a.patchSettings(func(s *store.Settings) {
				s.NewNoteKey, s.BossKey, s.FuseSetDigits = "Ctrl+Shift+Space", "Ctrl+Alt+J", "Ctrl+Alt+1"
			})
			a.keyMark("newnote", "Ctrl+Shift+Space", true)
			a.keySys = map[string]string{"Ctrl+Alt+1": defaultSysHotkeys[0].name}
			b, tt := testApp(t, "甲", "乙")
			curScheme = scheme
			b.cmdOpen = true
			shotLD(t, b, tt, "palette-"+scheme+"-"+lang)
			a.openSettingsState()
			a.setShortcutsOpen = true
			for _, w := range []int{1040, 560} {
				for _, dark := range []bool{false, true} {
					curScheme = scheme
					a.setJump, a.recordingKey = "快捷键", "progress"
					st := ui.NewTester(a.settingsView, w, 2200)
					settled(st, dark)
					if dark {
						st.HoldModifiers(ui.Ctrl | ui.Shift)
						st.Frame()
					}
					save(t, filepath.Join(dir, "hotkeys-"+scheme+"-"+lang+"-"+itoa(w)+map[bool]string{false: "-light", true: "-dark"}[dark]+".png"), st.Image())
					a.setQuery = "⌃⌥" // 按组合键搜
					st = ui.NewTester(a.settingsView, w, 900)
					settled(st, dark)
					save(t, filepath.Join(dir, "combo-"+scheme+"-"+lang+"-"+itoa(w)+map[bool]string{false: "-light", true: "-dark"}[dark]+".png"), st.Image())
					a.setQuery = ""
				}
			}
		}
	}
}

// 按了没反应的键：设置行说明原因，占着它的应用退出后自己恢复。
func TestHotkeyTaken(t *testing.T) {
	r := useFakeHotkeys(t)
	taken := hotkeyTaken
	t.Cleanup(func() { hotkeyTaken = taken; setLanguage("zh", nil) })
	hotkeyTaken = func(acc string) bool { return acc == r.bad }
	a, _ := testApp(t)
	a.patchSettings(func(s *store.Settings) { s.NewNoteKey, s.FuseToggleKey = "Ctrl+Alt+N", "Ctrl+Alt+G" })
	note, fuse := hotkeySlots[2], hotkeySlots[5]
	const why = "被别的应用占用了，请换一个"
	st := settingsAt(t, a, "快捷键")
	if st.HasText(why) {
		t.Fatal("没试过不该说占用")
	}
	r.bad = "Ctrl+Alt+N"
	a.registerHotkeys()
	st.Frame()
	if !a.keyDead(note, "Ctrl+Alt+N") || !st.HasText(why) || a.keyTrouble(fuse) != "" {
		t.Fatal("应只标注册不上的那个", a.keyFailed, st.Texts())
	}
	setLanguage("en", nil)
	if st.Frame(); !st.HasText("Taken by another app") {
		t.Fatal(st.Texts())
	}
	setLanguage("zh", nil)
	if a.retryKeys(); r.on[r.bad] != nil || !a.keyDead(note, r.bad) {
		t.Fatal("还占着，不该恢复", r.held())
	}
	r.bad = ""
	if a.retryKeys(); r.on["Ctrl+Alt+N"] == nil || a.keyTrouble(note) != "" {
		t.Fatal("让出来了应重新注册", r.held(), a.keyFailed)
	}
	st.Frame()
	if st.HasText(why) {
		t.Fatal("恢复后不该还标着")
	}
	// 只在融合里用的：融合没开，去掉标记但不占
	next := hotkeySlots[3]
	acc := next.get(a.store.Settings())
	a.keyMark(next.id, acc, true)
	if a.retryKeys(); a.keyTrouble(next) != "" || r.on[acc] != nil {
		t.Fatal("融合没开不该占", r.held())
	}
}

// 数字键直达：九个里一个被占，其余自己占着；让出来后补上那一个。
func TestHotkeyTakenDigits(t *testing.T) {
	r := useFakeHotkeys(t)
	taken := hotkeyTaken
	t.Cleanup(func() { hotkeyTaken = taken })
	hotkeyTaken = func(acc string) bool { return acc == r.bad || r.on[acc] != nil } // 自己占着的也答「占着」
	a, _ := fuseSetsApp(t)
	digits := hotkeySlots[hotkeySetDigits]
	a.patchSettings(func(s *store.Settings) { s.FuseSetDigits = "Ctrl+Alt+1" })
	r.bad = "Ctrl+Alt+2"
	a.fuseDigitsSync()
	if a.keyTrouble(digits) == "" || r.held() != "Ctrl+Alt+1 Ctrl+Alt+3" {
		t.Fatal("应标出来", r.held(), a.keyFailed)
	}
	if a.retryKeys(); a.keyTrouble(digits) == "" {
		t.Fatal("还占着")
	}
	r.bad = ""
	if a.retryKeys(); a.keyTrouble(digits) != "" || r.held() != "Ctrl+Alt+1 Ctrl+Alt+2 Ctrl+Alt+3" {
		t.Fatal("应补上", r.held(), a.keyFailed)
	}
}

// 老板键注册不上也是同一套标法和恢复。
func TestHotkeyTakenBoss(t *testing.T) {
	r := useFakeHotkeys(t)
	a, _, _, _ := bossTestApp(t)
	boss := hotkeySlots[hotkeyBoss]
	acc := a.bossHeld
	_ = a.bossKeyHold("")
	r.bad = acc
	a.bossKeySync()
	if acc == "" || a.keyTrouble(boss) == "" {
		t.Fatalf("应标出来 %q %q", acc, a.bossFailed)
	}
	r.bad = ""
	if a.retryKeys(); a.keyTrouble(boss) != "" || a.bossHeld != acc {
		t.Fatalf("应恢复 %q %q", a.bossFailed, a.bossHeld)
	}
}

// 和系统快捷键相同：说出是系统的哪一项；重录同一个键不放行；系统那边关掉后不再标。
func TestHotkeySystemClash(t *testing.T) {
	orig := readSymbolicHotkeys
	t.Cleanup(func() { readSymbolicHotkeys = orig })
	a, _ := testApp(t)
	a.patchSettings(func(s *store.Settings) { s.NewNoteKey, s.FuseSetDigits = "Ctrl+Alt+N", "Ctrl+Alt+1" })
	sys := map[int]symEntry{}
	for id, acc := range map[int]string{60: "Ctrl+Alt+N", 9001: "Ctrl+Alt+5"} {
		code, mods, _ := accelKeycode(acc)
		sys[id] = symEntry{enabled: true, code: code, mods: mods}
	}
	readSymbolicHotkeys = func() map[int]symEntry { return sys }
	st := settingsAt(t, a, "快捷键")
	a.checkSysKeys()
	waitFor(t, func() bool { return len(a.keySys) == 2 })
	st.Frame()
	name := tr(sysKeyOwner(sys[60].code, sys[60].mods, sys))
	if !st.HasText("系统「"+name+"」在用，请换一个") || a.keyTrouble(hotkeySlots[hotkeySetDigits]) == "" || a.keyTrouble(hotkeySlots[0]) != "" {
		t.Fatal(a.keySys, st.Texts())
	}
	a.recordingKey = "newnote"
	st.Frame()
	st.Key(ui.Ctrl|ui.Alt, ui.KeyN)
	st.Frame()
	if a.recordingKey == "" || a.hudKind != "warn" {
		t.Fatalf("撞着系统的键不该再录上 %q %s", a.recordingKey, a.hudText)
	}
	a.recordingKey = ""
	sys = map[int]symEntry{60: {enabled: false}}
	a.checkSysKeys()
	waitFor(t, func() bool { return len(a.keySys) == 0 })
}

// 恢复默认：只动这一组，能撤销；都是默认时没有这个链接；关着的功能不算。
func TestHotkeyReset(t *testing.T) {
	a, _ := testApp(t)
	note, def := hotkeySlots[2], store.DefaultSettings()
	st := settingsAt(t, a, "快捷键")
	if st.HasText("恢复默认") {
		t.Fatal("都是默认，不该有")
	}
	// 全局组：开关面板和截图的默认键互换，再加一个默认没有的
	a.patchSettings(func(s *store.Settings) {
		s.PanelHotkey, s.ScreenshotKey, s.NewNoteKey, s.FuseToggleKey = def.ScreenshotKey, def.PanelHotkey, "Ctrl+Alt+N", "Ctrl+Alt+G"
	})
	st.Frame()
	mustClick(t, st, "恢复默认") // 第一个是全局组的
	got := a.store.Settings()
	if got.PanelHotkey != def.PanelHotkey || got.ScreenshotKey != def.ScreenshotKey || got.NewNoteKey != "" || got.FuseToggleKey != "Ctrl+Alt+G" {
		t.Fatalf("%q %q %q %q", got.PanelHotkey, got.ScreenshotKey, got.NewNoteKey, got.FuseToggleKey)
	}
	if a.hudText != "已恢复 3 个默认快捷键" || a.hudUndo == nil {
		t.Fatal(a.hudText)
	}
	a.hudUndo()
	if got = a.store.Settings(); got.PanelHotkey != def.ScreenshotKey || got.ScreenshotKey != def.PanelHotkey || got.NewNoteKey != "Ctrl+Alt+N" {
		t.Fatalf("撤销 %q %q %q", got.PanelHotkey, got.ScreenshotKey, got.NewNoteKey)
	}
	// 截图关着：它那行不显示，也不替用户改
	a.patchSettings(func(s *store.Settings) { *s = def; s.ScreenshotOff, s.ScreenshotKey = true, "Ctrl+Alt+S" })
	if st.Frame(); st.HasText("恢复默认") {
		t.Fatal("隐藏的行不算")
	}
	// 默认键让给了另一组的动作：空着就是默认；录过别的才恢复，恢复不成说明原因并留着原来的
	next := hotkeySlots[3]
	acc := next.def()
	a.patchSettings(func(s *store.Settings) { *s = def; s.NewNoteKey = acc })
	a.setHotkeys(map[string]string{next.id: ""})
	if a.keysReset(nil, tokens{}, "fusion", 3) != nil {
		t.Fatal("默认键给了别的动作，不算改过")
	}
	if err := a.setHotkey(next, "Ctrl+Alt+J"); err != nil {
		t.Fatal(err)
	}
	a.resetHotkeys(map[string]string{next.id: acc})
	if next.get(a.store.Settings()) != "Ctrl+Alt+J" || note.get(a.store.Settings()) != acc || a.hudKind != "warn" || !strings.Contains(a.hudText, "已被「"+tr(note.label)+"」使用") {
		t.Fatal(a.hudKind, a.hudText, next.get(a.store.Settings()))
	}
}
