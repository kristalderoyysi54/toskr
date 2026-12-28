package main

import (
	"fmt"
	"slices"
	"strings"
	"time"

	"github.com/egoist/mygo/ui"

	"github.com/toskr/native/internal/core"
	"github.com/toskr/native/internal/diag"
	"github.com/toskr/native/internal/macos"
	"github.com/toskr/native/internal/store"
)

// 模板自己的全局快捷键：在任何应用里选中文字按它，直接进预检，模板已经套好。选中的文字不进列表。

const snipSlotPrefix = "snip:"

func snipSlot(sn store.PromptSnippet) hotkeySlot {
	id := sn.ID
	at := func(st store.Settings) int {
		return slices.IndexFunc(st.PromptSnippets, func(x store.PromptSnippet) bool { return x.ID == id })
	}
	return hotkeySlot{id: snipSlotPrefix + id, label: snippetLabel(sn), run: func(a *app) { a.askWithTemplate(id) },
		get: func(st store.Settings) string {
			if i := at(st); i >= 0 {
				return st.PromptSnippets[i].Hotkey
			}
			return ""
		},
		set: func(st *store.Settings, v string) {
			if i := at(*st); i >= 0 {
				st.PromptSnippets = slices.Clone(st.PromptSnippets)
				st.PromptSnippets[i].Hotkey = v
			}
		}}
}

func (s hotkeySlot) snip() bool { return strings.HasPrefix(s.id, snipSlotPrefix) }

// logName：日志里怎么称呼。模板名是用户写的，不进日志。
func (s hotkeySlot) logName() string {
	if s.snip() {
		return "模板"
	}
	return s.label
}

// slotsOf：固定的几个，加上录过快捷键的模板。
func slotsOf(st store.Settings) []hotkeySlot {
	out := slices.Clip(hotkeySlots)
	for _, sn := range st.PromptSnippets {
		if sn.Hotkey != "" {
			out = append(out, snipSlot(sn))
		}
	}
	return out
}

// keyOwner：acc 已经是哪个动作的，没人用为空；slot 自己不算。
func keyOwner(st store.Settings, slot hotkeySlot, acc string) string {
	if acc == "" {
		return ""
	}
	want := slot.keys(acc)
	for _, o := range slotsOf(st) {
		if held := o.keys(o.get(st)); o.id != slot.id && slices.ContainsFunc(want, func(key string) bool { return slices.Contains(held, key) }) {
			return o.label
		}
	}
	return ""
}

// snipKeysSync：模板增删之后，快捷键跟着注销、注册；old 是改之前的列表。
// 撤销删除时那个组合键可能已经给了别的动作：留给现在用着的。
func (a *app) snipKeysSync(old []store.PromptSnippet) {
	st := a.store.Settings()
	keyIn := func(ss []store.PromptSnippet, id string) string {
		if i := slices.IndexFunc(ss, func(x store.PromptSnippet) bool { return x.ID == id }); i >= 0 {
			return ss[i].Hotkey
		}
		return ""
	}
	for _, sn := range old {
		if sn.Hotkey != "" && keyIn(st.PromptSnippets, sn.ID) != sn.Hotkey {
			hotkeyOff(sn.Hotkey)
			a.keyMark(snipSlotPrefix+sn.ID, sn.Hotkey, false)
		}
	}
	for _, sn := range st.PromptSnippets {
		if sn.Hotkey == "" || keyIn(old, sn.ID) == sn.Hotkey {
			continue
		}
		slot := snipSlot(sn)
		if keyOwner(st, slot, sn.Hotkey) != "" {
			a.patchSettings(func(x *store.Settings) { slot.set(x, "") })
			continue
		}
		_ = a.bindHotkey(slot, sn.Hotkey) // 没注册上的记在 keyFailed 里，行上会写原因
	}
}

const askModsWait = 600 * time.Millisecond

// askWithTemplate：按了模板的快捷键。键盘在 Toskr 自己的窗口里时用勾选的卡片，否则读前台应用里选中的文字。
func (a *app) askWithTemplate(id string) {
	sn, ok := a.snippetByID(id)
	front, frontOK := a.sys.Frontmost()
	if !ok || !frontOK {
		return
	}
	if front.PID == a.sys.SelfPID() || a.panel != nil && a.panel.IsVisible() && a.panel.IsFocused() {
		notes := a.keyNotes()
		if len(notes) == 0 {
			a.showHUD("info", trAs("先勾选卡片，或在别的应用里选中文字", "Check some cards, or select text in another app"))
			return
		}
		a.askSend(notes, sn, front)
		return
	}
	if slices.Contains(a.store.Settings().ExcludedApps, front.BundleID) {
		a.showHUD("info", trAs("这个应用在排除名单里，没有读取", "This app is excluded, so nothing was read"))
		return
	}
	go func() {
		for t := time.Now(); heldMods != nil && time.Since(t) < askModsWait; time.Sleep(10 * time.Millisecond) { // 读选区要替用户按 ⌘C：等快捷键的修饰键松开
			if heldMods()&(macos.FlagControl|macos.FlagOption|macos.FlagShift|macos.FlagCommand) == 0 {
				break
			}
		}
		at := time.Now()
		got, ok := core.Capture(a.sys, front)
		diag.Push("模板快捷键: 来自 %s，%d 字 (%dms)", front.BundleID, len([]rune(got.Text)), time.Since(at).Milliseconds())
		if !ok || strings.TrimSpace(got.Text) == "" {
			a.onMain(func() { a.showHUD("info", trAs("没读到选中的文字", "No selected text found")) })
			return
		}
		if a.captureSecret(got.Text, front.Name) {
			return // 秘文信封：解密进秘文页，不套模板发出去
		}
		a.onMain(func() {
			a.askSend([]store.Note{{FromShot: true, Section: store.SectionClipboard, Text: got.Text, SourceApp: front.Name, BundleID: front.BundleID}}, sn, front)
		})
	}()
}

// askSend：选好发到哪，套上模板进预检。勾选的卡片发给面板上写着的目标，模板指定了应用的照指定的。
func (a *app) askSend(notes []store.Note, sn store.PromptSnippet, front macos.FrontApp) {
	if sn.App == "" && !notes[0].FromShot {
		a.sendWithTemplate(notes, sn)
		return
	}
	app, ok := a.askApp(sn)
	switch {
	case !ok && sn.App != "":
		a.showHUD("warn", fmt.Sprintf(trAs("%s 没在运行，打开后再按一次", "%s isn't running. Open it, then press again"), a.appName(sn.App)))
		return
	case !ok:
		a.showHUD("warn", fmt.Sprintf(trAs("还不知道「%s」发到哪个应用", "Choose where “%s” should go"), snippetLabel(sn)))
		a.hudOfferAction(trAs("去选", "Choose"), "settings-2", func() { a.openSnippet(sn, false) })
		return
	}
	if f := a.fuse; f != nil { // 目标在融合里：切到它那一格
		s := f.cur
		if s == nil || s.PID != app.PID || s.own != nil {
			i := slices.IndexFunc(f.slots, func(s *fuseSlot) bool { return s.own == nil && s.PID == app.PID })
			if s = nil; i >= 0 {
				s = f.slots[i]
			}
		}
		if s != nil && !a.fuseAimAt(s) {
			return
		}
	}
	a.lastFront = front // 目标跟随前台：已经看过现在的前台，别把刚定的目标换掉
	a.pickTarget(app)
	a.sendWithTemplate(notes, sn)
}

// askApp：这个模板发到哪。没指定就是最近发到的 AI 应用，得还开着。
func (a *app) askApp(sn store.PromptSnippet) (macos.AppInfo, bool) {
	apps := runningTargets()
	find := func(bundle string) (macos.AppInfo, bool) {
		if i := slices.IndexFunc(apps, func(x macos.AppInfo) bool { return x.BundleID == bundle }); i >= 0 {
			return apps[i], true
		}
		return macos.AppInfo{}, false
	}
	if sn.App != "" {
		return find(sn.App)
	}
	for _, d := range a.store.Deliveries() {
		if (d.Status == "sent" || d.Status == "unconfirmed") && askable(d.TargetBundle, d.TargetName) {
			if app, ok := find(d.TargetBundle); ok {
				return app, true
			}
		}
	}
	return macos.AppInfo{}, false
}

// askable：这个应用里能问 AI。终端、编辑器里跑着 AI 工具，浏览器里开着网页版，都算。
func askable(bundle, name string) bool {
	return slices.Contains([]string{"AI", "开发", "终端", "浏览"}, appGroup(bundle, name)) || workApps[bundle] == workCode
}

// openSnippet：打开设置，展开这个模板的编辑；record 时直接开始录快捷键。
func (a *app) openSnippet(sn store.PromptSnippet, record bool) {
	a.openSettingsAt(setPagePaste, 2)
	a.startSnippetEdit(sn)
	if record {
		a.recordingKey = snipSlotPrefix + sn.ID
	}
}

// snipKeyRows：编辑一个模板时最上面的「快捷键」「发到」，选完当场生效，不等「保存」。
func (a *app) snipKeyRows(c *ui.Context, k tokens, sn store.PromptSnippet) {
	slot := snipSlot(sn)
	ui.Row(c).Gap(12).AlignItems(ui.Center).Children(func() {
		text(c, trAs("快捷键", "Shortcut"), 12, 17, 400, k.muted).Width(56)
		a.hotkeyField(c, k, slot)
		hint, col := trAs("在任何应用里选中文字，按它就进预检", "Select text in any app, then press it to review and send"), k.muted
		if why := a.keyTrouble(slot); why != "" {
			hint, col = why, k.amberText
		}
		text(c, hint, 11, 16, 400, col).Wrap().Grow(1).Basis(0)
	})
	if sn.Hotkey == "" {
		return
	}
	last := trAs("上次发到的 AI 应用", "Last AI app you sent to")
	name := last
	if sn.App != "" {
		name = a.appName(sn.App)
	}
	ui.Row(c).Gap(12).AlignItems(ui.Center).Children(func() {
		text(c, trAs("发到", "Send to"), 12, 17, 400, k.muted).Width(56)
		ui.PopoverMenuButton(c, name, func(m *ui.Menu) {
			pick := func(bundle string) {
				a.editSnippets(func(ss []store.PromptSnippet) []store.PromptSnippet {
					for i := range ss {
						if ss[i].ID == sn.ID {
							ss[i].App = bundle
						}
					}
					return ss
				})
			}
			if m.Item(last).Checked(sn.App == "").Chosen() {
				pick("")
			}
			m.Separator()
			apps := runningTargets()
			if sn.App != "" && !slices.ContainsFunc(apps, func(x macos.AppInfo) bool { return x.BundleID == sn.App }) {
				apps = slices.Insert(slices.Clone(apps), 0, macos.AppInfo{BundleID: sn.App, Name: name}) // 指定的应用没开着也列出来
			}
			for _, app := range apps {
				if m.Item(app.Name).Checked(app.BundleID == sn.App).Chosen() {
					pick(app.BundleID)
				}
			}
		})
	})
}
