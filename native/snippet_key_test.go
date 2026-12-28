package main

import (
	"os"
	"strings"
	"testing"

	"github.com/egoist/mygo/ui"

	"github.com/toskr/native/internal/macos"
	"github.com/toskr/native/internal/store"
)

// askSys：前台是 front，选中的文字是 text（空 = 没选中）。
type askSys struct {
	recSys
	at   macos.FrontApp
	text string
}

func (s *askSys) Frontmost() (macos.FrontApp, bool) {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.at, true
}
func (s *askSys) Activate(pid int32) bool { s.switchTo(macos.FrontApp{PID: pid}); return true }
func (s *askSys) switchTo(f macos.FrontApp) {
	s.mu.Lock()
	s.at = f
	s.mu.Unlock()
}
func (s *askSys) SelectedText() (macos.Selection, string) {
	if s.text == "" {
		return macos.SelEmpty, ""
	}
	return macos.SelText, s.text
}

// askTestApp：两个模板（解释、润色），Claude 和 Cursor 开着，前台是浏览器。
func askTestApp(t *testing.T) (*app, *askSys, *fakeHotkeys) {
	t.Helper()
	r := useFakeHotkeys(t)
	a, _ := testApp(t)
	sys := &askSys{at: macos.FrontApp{PID: 7, BundleID: "com.google.Chrome", Name: "Chrome"}, text: "undefined is not a function"}
	a.sys = sys
	old, mods := runningTargets, heldMods
	runningTargets = func() []macos.AppInfo {
		return []macos.AppInfo{{PID: 40, BundleID: "com.anthropic.claudefordesktop", Name: "Claude"}, {PID: 41, BundleID: "com.todesktop.230313mzl4w4u92", Name: "Cursor"},
			{PID: 42, BundleID: "com.tencent.qq", Name: "QQ"}}
	}
	heldMods = nil
	t.Cleanup(func() { runningTargets, heldMods = old, mods })
	a.patchSettings(func(s *store.Settings) {
		s.PromptSnippets = []store.PromptSnippet{
			{ID: "s1", Label: "解释这段报错", Text: "先说原因，再给最小改法：{内容}", GroupID: store.GeneralPromptGroup, IsCommon: true},
			{ID: "s2", Label: "润色", Text: "润色：{内容}", GroupID: store.GeneralPromptGroup, IsCommon: true},
		}
	})
	return a, sys, r
}

// snipPage：设置里的「提示词模板」页。
func snipPage(a *app) *ui.Tester {
	a.openSettingsAt(setPagePaste, 2)
	tt := ui.NewTester(a.settingsView, 1040, 2000)
	tt.Frame()
	return tt
}

func snipOf(a *app, id string) store.PromptSnippet { sn, _ := a.snippetByID(id); return sn }

// 录、换、清、冲突；默认键让位；删掉模板就注销，撤销删除再注册，键已经给了别的动作就不抢。
func TestSnippetHotkeyLifecycle(t *testing.T) {
	a, _, r := askTestApp(t)
	set := func(id, acc string) error { return a.setHotkey(snipSlot(snipOf(a, id)), acc) }
	if err := set("s1", "Ctrl+Alt+E"); err != nil || r.held() != "Ctrl+Alt+E" || snipOf(a, "s1").Hotkey != "Ctrl+Alt+E" {
		t.Fatalf("录上：%v %q", err, r.held())
	}
	if err := set("s2", "Ctrl+Alt+E"); err == nil || !strings.Contains(err.Error(), "解释这段报错") {
		t.Fatalf("和别的模板撞了要说是哪个：%v", err)
	}
	if err := a.setHotkey(hotkeySlots[2], "Ctrl+Alt+E"); err == nil || !strings.Contains(err.Error(), "解释这段报错") {
		t.Fatalf("固定的动作也不能抢模板的键：%v", err)
	}
	a.patchSettings(func(s *store.Settings) { s.NewNoteKey = "Ctrl+Alt+N" })
	if err := set("s2", "Ctrl+Alt+N"); err == nil || !strings.Contains(err.Error(), "新建笔记") {
		t.Fatalf("和固定的撞了：%v", err)
	}
	if err := set("s1", "Ctrl+Alt+R"); err != nil || r.held() != "Ctrl+Alt+R" {
		t.Fatalf("换绑要放掉旧的：%v %q", err, r.held())
	}
	r.bad = "Ctrl+Alt+T"
	if err := set("s1", "Ctrl+Alt+T"); err == nil || r.held() != "Ctrl+Alt+R" || snipOf(a, "s1").Hotkey != "Ctrl+Alt+R" {
		t.Fatalf("注册不上退回原来的：%v %q", err, r.held())
	}
	r.bad = ""

	st := snipPage(a)
	del := func() {
		t.Helper()
		a.editSnippets(func(ss []store.PromptSnippet) []store.PromptSnippet { return ss[1:] })
	}
	prev := a.store.Settings().PromptSnippets
	if err := st.Click("删除模板"); err != nil { // 第一个
		t.Fatal(err)
	}
	if r.held() != "" || len(a.store.Settings().PromptSnippets) != 1 {
		t.Fatalf("删掉模板应注销：%q", r.held())
	}
	a.hudUndo()
	if r.held() != "Ctrl+Alt+R" || snipOf(a, "s1").Hotkey != "Ctrl+Alt+R" {
		t.Fatalf("撤销删除应再注册：%q", r.held())
	}
	del()
	if err := a.setHotkey(snipSlot(snipOf(a, "s2")), "Ctrl+Alt+R"); err != nil {
		t.Fatal(err)
	}
	a.editSnippets(func(ss []store.PromptSnippet) []store.PromptSnippet { return append(prev[:1:1], ss...) })
	if snipOf(a, "s1").Hotkey != "" || snipOf(a, "s2").Hotkey != "Ctrl+Alt+R" || r.held() != "Ctrl+Alt+R" {
		t.Fatalf("键已经给了别的模板：%+v %q", a.store.Settings().PromptSnippets, r.held())
	}

	if err := set("s2", "Alt+Shift+D"); err == nil {
		t.Fatal("老板键的默认还占着，不能录")
	}
	a.patchSettings(func(s *store.Settings) { s.PromptSnippets[0].Hotkey = "Alt+Shift+D" })
	if got := bossKeyOf(a.store.Settings()); got != "" {
		t.Fatalf("模板录了老板键的默认，默认就让出来：%q", got)
	}
}

// 启动时注册；没注册上的标出来，让出来后重试。
func TestSnippetHotkeyRegister(t *testing.T) {
	a, _, r := askTestApp(t)
	taken := hotkeyTaken
	t.Cleanup(func() { hotkeyTaken = taken })
	hotkeyTaken = func(acc string) bool { return acc == r.bad }
	a.patchSettings(func(s *store.Settings) { s.PromptSnippets[0].Hotkey, s.PromptSnippets[1].Hotkey = "Ctrl+Alt+E", "Ctrl+Alt+R" })
	r.bad = "Ctrl+Alt+E"
	a.registerHotkeys()
	slot := snipSlot(snipOf(a, "s1"))
	if r.on["Ctrl+Alt+R"] == nil || a.keyTrouble(slot) == "" {
		t.Fatalf("应注册、标出没注册上的：%q", r.held())
	}
	if tt := snipPage(a); !tt.HasText("被别的应用占用了，请换一个") {
		t.Fatal(tt.Texts())
	}
	r.bad = ""
	if a.retryKeys(); r.on["Ctrl+Alt+E"] == nil || a.keyTrouble(slot) != "" {
		t.Fatalf("让出来了应补上：%q", r.held())
	}
}

// 按下：选中的文字套好模板进预检，发往指定的应用；没指定发往上次发到的 AI 应用，聊天软件不算；都没有就请人选。
func TestSnippetHotkeyAsk(t *testing.T) {
	a, sys, r := askTestApp(t)
	if err := a.setHotkey(snipSlot(snipOf(a, "s1")), "Ctrl+Alt+E"); err != nil {
		t.Fatal(err)
	}
	press, chrome := r.on["Ctrl+Alt+E"], sys.at
	press()
	waitFor(t, func() bool { return a.hudText != "" })
	if !strings.Contains(a.hudText, "解释这段报错") || a.hudActLabel != "去选" || len(a.pending) != 0 {
		t.Fatalf("没发过 AI 应用：请人选 %q %q", a.hudText, a.hudActLabel)
	}
	a.hudActNow()
	if a.snipEditID != "s1" || a.setPage != setPagePaste || a.setSub != 2 {
		t.Fatalf("应打开这个模板的编辑 %q %d %d", a.snipEditID, a.setPage, a.setSub)
	}

	a.store.AddDelivery(store.Delivery{TargetName: "Cursor", TargetBundle: "com.todesktop.230313mzl4w4u92", Status: "sent"})
	a.store.AddDelivery(store.Delivery{TargetName: "Claude", TargetBundle: "com.anthropic.claudefordesktop", Status: "failed"})
	a.store.AddDelivery(store.Delivery{TargetName: "QQ", TargetBundle: "com.tencent.qq", Status: "sent"})
	notes := len(a.store.Notes())
	a.hudText = ""
	press()
	waitFor(t, func() bool { return len(a.pending) == 1 || a.hudText != "" })
	if len(a.pending) != 1 || a.target.PID != 41 || a.pendingTmpl != "先说原因，再给最小改法：{内容}" || a.pending[0].Text != "undefined is not a function" {
		t.Fatalf("应发往上次的 AI 应用：%+v %q %+v 提示=%q", a.target, a.pendingTmpl, a.pending, a.hudText)
	}
	a.lastFront = macos.FrontApp{PID: 7}
	if a.observeFront(); a.target.PID != 41 {
		t.Fatal("前台没换，不该把目标改掉")
	}
	if len(a.store.Notes()) != notes {
		t.Fatal("选中的文字不进列表")
	}
	tt := ui.NewTester(a.panelView, 360, 720)
	tt.Frame()
	flowShot(t, tt, "ask-preflight")
	submitPending(a)
	waitFor(t, func() bool { return len(sys.sent()) > 0 })
	if got := sys.sent()[0]; got != "先说原因，再给最小改法：undefined is not a function" {
		t.Fatalf("%q", got)
	}
	deliverSettled(t, a)
	sys.switchTo(chrome)

	a.editSnippets(func(ss []store.PromptSnippet) []store.PromptSnippet { ss[0].App = "com.anthropic.claudefordesktop"; return ss })
	press()
	waitFor(t, func() bool { return len(a.pending) == 1 })
	if a.target.PID != 40 {
		t.Fatalf("指定了 Claude：%+v", a.target)
	}
	a.pending = nil
	a.editSnippets(func(ss []store.PromptSnippet) []store.PromptSnippet { ss[0].App = "com.openai.codex"; return ss })
	a.hudText = ""
	press()
	waitFor(t, func() bool { return a.hudText != "" })
	if !strings.Contains(a.hudText, "没在运行") || len(a.pending) != 0 {
		t.Fatalf("指定的应用没开：%q", a.hudText)
	}

	sys.text, a.hudText = "", ""
	press()
	waitFor(t, func() bool { return a.hudText != "" })
	if a.hudText != "没读到选中的文字" {
		t.Fatalf("%q", a.hudText)
	}
	a.patchSettings(func(s *store.Settings) { s.ExcludedApps = []string{"com.google.Chrome"} })
	sys.text = "别读我"
	if press(); !strings.Contains(a.hudText, "排除名单") || len(a.pending) != 0 {
		t.Fatalf("排除的应用不读：%q", a.hudText)
	}
}

// 融合开着：目标在融合里就切到它那一格。键盘在 Toskr 里时用勾选的卡片。
func TestSnippetHotkeyFusedAndPanel(t *testing.T) {
	a, _, _, _ := sameAppTest(t) // Cursor 7、8，Claude 9
	f := a.fuse
	claude := f.slotOf(9)
	run := runningTargets
	runningTargets = func() []macos.AppInfo { return []macos.AppInfo{{PID: claude.PID, BundleID: claude.Bundle, Name: claude.App}} }
	t.Cleanup(func() { runningTargets = run })
	sn := store.PromptSnippet{ID: "s1", Label: "解释", Text: "解释：{内容}", App: claude.Bundle}
	a.patchSettings(func(s *store.Settings) { s.PromptSnippets = []store.PromptSnippet{sn} })
	if a.fuseSwitch(f.slotOf(7)); f.cur == claude {
		t.Fatal("前提：当前不是 Claude 那一格")
	}
	a.askSend([]store.Note{{FromShot: true, Section: store.SectionClipboard, Text: "选中的"}}, sn, macos.FrontApp{PID: f.cur.PID})
	if f.cur != claude || a.target.PID != claude.PID || len(a.pending) != 1 {
		t.Fatalf("应切到 Claude 那一格：%v %+v", f.cur.ID, a.target)
	}
}

func TestSnippetHotkeyChosen(t *testing.T) {
	a, sys, _ := askTestApp(t)
	n, _, _ := a.store.Add(store.Note{Section: store.SectionInbox, Text: "勾选的卡片"})
	a.reload()
	sys.at = macos.FrontApp{PID: sys.SelfPID()}
	a.target = macos.FrontApp{PID: 41, Name: "Cursor"}
	a.askWithTemplate("s1")
	if len(a.pending) != 0 || !strings.Contains(a.hudText, "先勾选卡片") {
		t.Fatalf("没勾选：%q", a.hudText)
	}
	a.chosen.Add(n.ID)
	a.askWithTemplate("s1")
	if len(a.pending) != 1 || a.pending[0].Text != "勾选的卡片" || a.target.PID != 41 {
		t.Fatalf("应发勾选的，目标照面板上的：%+v %+v", a.pending, a.target)
	}
}

// 设置里：编辑时能录、能选发到哪；收着时显示键帽；速查里列出；导入、合并备份不带键。
func TestSnippetHotkeySettings(t *testing.T) {
	a, _, r := askTestApp(t)
	tt := snipPage(a)
	if err := tt.Click("编辑"); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	if !tt.HasText("录制快捷键") || tt.HasText("发到") {
		t.Fatalf("没录键时不出「发到」：%v", tt.Texts())
	}
	mustClick(t, tt, "录制快捷键")
	tt.Frame()
	tt.Key(ui.Ctrl|ui.Alt, ui.KeyE)
	tt.Frame()
	if r.held() != "Ctrl+Alt+E" || !tt.HasText("发到") || !tt.HasText("上次发到的 AI 应用") {
		t.Fatalf("录上后应能选发到哪：%q %v", r.held(), tt.Texts())
	}
	mustClick(t, tt, "上次发到的 AI 应用")
	if err := tt.ChooseMenuItem("Claude"); err != nil {
		t.Fatalf("%v %v", err, tt.Menu())
	}
	tt.Frame()
	if snipOf(a, "s1").App != "com.anthropic.claudefordesktop" || r.held() != "Ctrl+Alt+E" {
		t.Fatalf("%+v %q", snipOf(a, "s1"), r.held())
	}
	flowShot(t, tt, "snip-key-edit")
	mustClick(t, tt, "取消")
	tt.Frame()
	if !tt.HasText("⌥") {
		t.Fatalf("收着时应显示键帽：%v", tt.Texts())
	}
	flowShot(t, tt, "snip-key-row")
	found := false
	for _, g := range a.keyGroups() {
		for _, x := range g.rows {
			found = found || x.label == "解释这段报错" && x.key == "⌃⌥E"
		}
	}
	if !found {
		t.Fatalf("速查里应列出：%+v", a.keyGroups())
	}
	a.setQuery = "⌃⌥E"
	if tt.Frame(); !tt.HasText("解释这段报错") || tt.HasText("润色") {
		t.Fatalf("按组合键能搜到这一行：%v", tt.Texts())
	}
	st := a.store.Settings()
	ids := st.ImportSnippets(st.PromptSnippets[:1], nil, a.now())
	for _, sn := range st.PromptSnippets {
		if sn.ID == ids[0] && (sn.Hotkey != "" || sn.App != "") {
			t.Fatalf("导入的不带键：%+v", sn)
		}
	}
}

func TestShotSnippetKeyEnglish(t *testing.T) {
	if os.Getenv("TOSKR_SHOT_DIR") == "" {
		t.Skip("只在要看图时跑")
	}
	a, _, _ := askTestApp(t)
	setLanguage("en", nil)
	t.Cleanup(func() { setLanguage("zh", nil) })
	_ = a.setHotkey(snipSlot(snipOf(a, "s1")), "Ctrl+Alt+E")
	a.openSnippet(snipOf(a, "s1"), false)
	tt := ui.NewTester(a.settingsView, 760, 700)
	tt.Frame()
	flowShot(t, tt, "snip-key-en")
}
