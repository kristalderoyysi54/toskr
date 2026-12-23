package main

import (
	"errors"
	"fmt"
	"slices"
	"strings"

	"github.com/egoist/mygo"
	"github.com/egoist/mygo/ui"

	"github.com/toskr/native/internal/diag"
	"github.com/toskr/native/internal/macos"
	"github.com/toskr/native/internal/store"
)

// 全局快捷键录制（同 Tauri 设置「快捷键」：开关面板 / 截图 / 新建笔记可录制）：点输入框进入录制，
// 按下「修饰键 + 键」即生效；Esc 取消，⌫ 清除（不注册）。注册失败（被占用）时退回原值并提示。

type hotkeySlot struct {
	id    string // panel | shot | newnote
	get   func(store.Settings) string
	set   func(*store.Settings, string)
	run   func(a *app)
	label string
}

var hotkeySlots = []hotkeySlot{
	{"panel", func(s store.Settings) string { return s.PanelHotkey }, func(s *store.Settings, v string) { s.PanelHotkey = v }, (*app).toggleFromShortcut, "开关面板"},
	{"shot", func(s store.Settings) string { return s.ScreenshotKey }, func(s *store.Settings, v string) { s.ScreenshotKey = v }, (*app).screenshot, "截图"},
	{"newnote", func(s store.Settings) string { return s.NewNoteKey }, func(s *store.Settings, v string) { s.NewNoteKey = v }, (*app).newNoteHotkey, "新建笔记"},
	{"fusenext", func(s store.Settings) string { return fuseKeyOf(s, s.FuseNextKey, fuseNextDefault) }, func(s *store.Settings, v string) { s.FuseNextKey = &v }, (*app).fuseNextApp, "融合：下一个应用"},
	{"fuseprev", func(s store.Settings) string { return fuseKeyOf(s, s.FusePrevKey, fusePrevDefault) }, func(s *store.Settings, v string) { s.FusePrevKey = &v }, (*app).fusePrevApp, "融合：上一个应用"},
}

// 这几个的动作会走到 fuseBindKeys（它读 hotkeySlots），写进上面的声明里是初始化环，所以在 init 里追加。
func init() {
	hotkeySlots = append(hotkeySlots,
		hotkeySlot{"fusion", func(s store.Settings) string { return s.FuseToggleKey }, func(s *store.Settings, v string) { s.FuseToggleKey = v }, (*app).fuseToggleKey, "融合：进入 / 退出"},
		hotkeySlot{"fusionadd", func(s store.Settings) string { return s.FuseAddKey }, func(s *store.Settings, v string) { s.FuseAddKey = v }, (*app).fuseAddFrontKey, "融合：加入前台窗口"},
		hotkeySlot{"fusedetach", func(s store.Settings) string { return s.FuseDetachKey }, func(s *store.Settings, v string) { s.FuseDetachKey = v }, (*app).fuseDetachCur, "融合：移除当前窗口"},
		hotkeySlot{"fusezoom", func(s store.Settings) string { return s.FuseZoomKey }, func(s *store.Settings, v string) { s.FuseZoomKey = v }, (*app).fuseZoomKey, "融合：最大化 / 还原"},
		hotkeySlot{"boss", bossKeyOf, setBossKey, (*app).fuseBossKey, "秒切工作台"}, // 注册和换绑单走 fusion_boss_key.go：用得上时才占
		hotkeySlot{"scene", func(s store.Settings) string { return s.SceneSaveKey }, func(s *store.Settings, v string) { s.SceneSaveKey = v }, (*app).sceneSeal, "封存当前现场"},
		hotkeySlot{"fusenextset", func(s store.Settings) string { return s.FuseNextSetKey }, func(s *store.Settings, v string) { s.FuseNextSetKey = v }, (*app).fuseNextSet, "融合：下一份组合"},
		hotkeySlot{"fuseprevset", func(s store.Settings) string { return s.FusePrevSetKey }, func(s *store.Settings, v string) { s.FusePrevSetKey = v }, (*app).fusePrevSet, "融合：上一份组合"},
		hotkeySlot{id: fuseDigitsID, get: func(s store.Settings) string { return s.FuseSetDigits }, label: "融合：数字键直达组合"}, // 一项占九个键，注册和换绑单走 fusion_next_set.go
		hotkeySlot{"fuseshade", shadeKeyOf, func(s *store.Settings, v string) { s.ShadeKey = &v }, (*app).shadeAllKey, "融合：全部蒙上 / 放开"},
		hotkeySlot{"progress", func(s store.Settings) string { return s.ProgressKey }, func(s *store.Settings, v string) { s.ProgressKey = v }, (*app).progressKey, "回一句进度"},
		hotkeySlot{"mini", miniKeyOf, setMiniKey, (*app).miniToggle, "收成小窗"},
	)
}

// 在 hotkeySlots 里的下标
const (
	hotkeyBoss      = 9  // 秒切工作台
	hotkeyScene     = 10 // 封存当前现场
	hotkeyNextSet   = 11 // 融合：下一份组合
	hotkeyPrevSet   = 12 // 融合：上一份组合
	hotkeySetDigits = 13 // 融合：数字键直达组合
	hotkeyShade     = 14 // 融合：全部蒙上 / 放开
	hotkeyProgress  = 15 // 回一句进度
	hotkeyMini      = 16 // 收成小窗
)

// 融合布局里换应用的快捷键：默认 ⌃⌥] / ⌃⌥[。全局快捷键会先于前台应用拿到按键，所以只在融合开着时注册（fuseBindKeys），
// 平时不占这两个组合。
const (
	fuseNextDefault = "Ctrl+Alt+]"
	fusePrevDefault = "Ctrl+Alt+["
	shadeKeyDefault = "Ctrl+Alt+M" // 融合里的窗口全部蒙上 / 放开（fusion_shade.go）
)

// shadeKeyOf：没设过用默认，默认已经录给别的动作时就当没有；用户清掉的是空。
func shadeKeyOf(st store.Settings) string {
	if st.ShadeKey == nil && slices.Contains(recordedKeys(st), shadeKeyDefault) {
		return ""
	}
	return fuseKeyOf(st, st.ShadeKey, shadeKeyDefault)
}

// fused：这个快捷键只在融合开着时生效（换应用、分离）。进入 / 退出和加入前台窗口（fusion…）平时也注册。
func (s hotkeySlot) fused() bool { return strings.HasPrefix(s.id, "fuse") }

// off：这个快捷键管的功能关着，不占组合键。
func (s hotkeySlot) off(st store.Settings) bool {
	return s.id == "shot" && st.ScreenshotOff || s.id == "fuseshade" && st.ShadeOff
}

// fuseKeyOf：融合里换应用的快捷键现在是什么——没设过（nil）用默认，默认和别的全局快捷键撞了就当没有；用户清掉的是空。
func fuseKeyOf(st store.Settings, v *string, def string) string {
	if v != nil {
		return *v
	}
	if def == st.PanelHotkey || def == st.ScreenshotKey || def == st.NewNoteKey {
		return ""
	}
	return def
}

// fuseBindKeys：进融合时注册换应用的快捷键，退出时注销。
func (a *app) fuseBindKeys(on bool) {
	var failed []string
	if on {
		failed = a.fuseDigitsSync()
	} else {
		a.fuseDigitsHold(nil)
	}
	if a.panel == nil {
		return
	}
	st := a.store.Settings()
	for _, s := range hotkeySlots {
		acc := s.get(st)
		if !s.fused() || acc == "" || s.id == fuseDigitsID || s.off(st) {
			continue
		}
		if !on {
			mygo.GlobalShortcut.Unregister(acc)
			diag.Push("%s快捷键 %s 已注销", s.label, acc)
			continue
		}
		if err := a.bindHotkey(s, acc); err != nil {
			diag.Push("%s快捷键 %s 注册失败: %v", s.label, acc, err)
			failed = append(failed, keyLabel(acc))
		} else {
			diag.Push("%s快捷键 %s 已注册", s.label, acc)
		}
	}
	if len(failed) > 0 { // 只写日志的话，用户只会觉得「按了没反应」
		a.showHUD("warn", fmt.Sprintf(tr("%s 用不了，可能被别的应用占用"), strings.Join(failed, " ")))
	}
}

// punctKeys：可做全局快捷键的符号键（mygo darwin 后端 keyCodes 认的 ANSI 键位）。
var punctKeys = map[ui.Key]string{
	ui.KeySemicolon: ";", ui.KeyQuote: "'", ui.KeyComma: ",", ui.KeyPeriod: ".", ui.KeySlash: "/",
	ui.KeyBackslash: "\\", ui.KeyBracketLeft: "[", ui.KeyBracketRight: "]", ui.KeyMinus: "-", ui.KeyEqual: "=",
	ui.KeyBackquote: "`",
}

// accelFrom 把按键组合写成 GlobalShortcut 认的加速键（Cmd+Shift+N）；必须带 ⌘ / ⌃ / ⌥ 之一，单 ⇧ 不算。
func accelFrom(mods ui.Modifiers, key ui.Key) (string, bool) {
	var name string
	switch {
	case key >= ui.KeyA && key <= ui.KeyZ:
		name = string(rune('A' + key - ui.KeyA))
	case key >= ui.Key0 && key <= ui.Key9:
		name = string(rune('0' + key - ui.Key0))
	case key >= ui.KeyF1 && key <= ui.KeyF12:
		name = fmt.Sprintf("F%d", int(key-ui.KeyF1)+1)
	case key == ui.KeySpace:
		name = "Space"
	case key == ui.KeyUp:
		name = "Up"
	case key == ui.KeyDown:
		name = "Down"
	case key == ui.KeyLeft:
		name = "Left"
	case key == ui.KeyRight:
		name = "Right"
	default:
		if name = punctKeys[key]; name == "" {
			return "", false
		}
	}
	isF := strings.HasPrefix(name, "F") && len(name) > 1
	if mods&(ui.Cmd|ui.Ctrl|ui.Alt) == 0 && !isF {
		return "", false
	}
	var parts []string
	for _, m := range []struct {
		mod  ui.Modifiers
		name string
	}{{ui.Ctrl, "Ctrl"}, {ui.Alt, "Alt"}, {ui.Shift, "Shift"}, {ui.Cmd, "Cmd"}} {
		if mods&m.mod != 0 {
			parts = append(parts, m.name)
		}
	}
	return strings.Join(append(parts, name), "+"), true
}

// registerHotkeys 启动时按设置注册全部全局快捷键。
func (a *app) registerHotkeys() {
	st := a.store.Settings()
	for _, s := range hotkeySlots {
		acc := s.get(st)
		if acc == "" || s.fused() || s.off(st) || s.id == "boss" {
			continue
		}
		if err := a.bindHotkey(s, acc); err != nil {
			diag.Push("%s快捷键 %s 注册失败: %v", s.label, acc, err)
		} else {
			diag.Push("%s快捷键 %s 已注册", s.label, acc)
		}
	}
	a.shortcut = st.PanelHotkey
	a.bossKeySync()
}

// bindHotkey 注册一个全局快捷键；按下时写诊断日志再执行（排查「录下了但按了不生效」：日志里有没有「触发」即可分清是系统没送达还是动作没生效）。
func (a *app) bindHotkey(slot hotkeySlot, acc string) error {
	run := slot.run
	err := hotkeyOn(acc, func() {
		diag.Push("%s快捷键 %s 触发", slot.label, acc)
		run(a)
	})
	a.keyMark(slot.id, acc, err != nil)
	return err
}

// setHotkey 换绑：先注销旧键，注册新键失败则恢复旧键。
func (a *app) setHotkey(slot hotkeySlot, acc string) error {
	st := a.store.Settings()
	old := slot.get(st)
	if slot.id == "boss" && acc == "" { // 清除 = 恢复默认
		acc = bossKeyDefault
	}
	if acc == old && !a.keyDead(slot, acc) { // 用不了的键重录一次 = 再试一次
		return nil
	}
	for _, o := range hotkeySlots {
		if held := o.keys(o.get(st)); o.id != slot.id && acc != "" && slices.ContainsFunc(slot.keys(acc), func(key string) bool { return slices.Contains(held, key) }) {
			return fmt.Errorf(tr("已被「%s」使用"), tr(o.label))
		}
	}
	if slot.id == fuseDigitsID {
		return a.fuseDigitsRebind(acc)
	}
	if slot.id == "boss" {
		return a.bossKeyRebind(acc)
	}
	if a.panel != nil { // 无 App 运行（视图测试）时只写设置
		live := !slot.fused() || a.fuse != nil && !slot.off(st) // 融合里换应用的快捷键只在融合开着时注册
		if old != "" && live {
			mygo.GlobalShortcut.Unregister(old)
		}
		if acc != "" {
			if err := a.bindHotkey(slot, acc); err != nil {
				diag.Push("%s快捷键改绑 %s → %s 失败: %v", slot.label, old, acc, err)
				if old != "" && live {
					_ = a.bindHotkey(slot, old)
				}
				return errors.New(tr("可能已被其他应用占用"))
			}
			if !live { // 只是试一下注册得上：融合没开着，不占这个组合键
				mygo.GlobalShortcut.Unregister(acc)
			}
		}
		diag.Push("%s快捷键改绑 %s → %s", slot.label, old, acc)
	}
	slot.set(&st, acc)
	if err := a.store.SetSettings(st); err != nil {
		return err
	}
	if slot.id == "panel" {
		a.shortcut = acc
	}
	a.bossKeySync() // 别的动作让出了 ⌥⇧D：老板键的默认又能用了
	return nil
}

// newNoteHotkey：全局「新建笔记」——唤出面板，切到笔记页并聚焦输入区。
func (a *app) newNoteHotkey() {
	if a.page != pageNotes {
		a.switchPage(pageNotes)
	}
	a.noteSub = 0
	a.showPanel()
	a.draftShow = true
	a.draftIn.Focus()
}

const (
	capBig   = 24  // 设置里键帽、录制按钮的高度
	capSmall = 18  // 速查层、命令面板、录制中的键帽
	recordW  = 134 // 录制按钮的宽度：没录、录制中一样宽
)

// keyNames：加速键里的键名在键帽上怎么写，其余照原样。
var keyNames = map[string]string{"Space": "空格", "Up": "↑", "Down": "↓", "Left": "←", "Right": "→"}

// caps：acc 拆成一个个键帽上的字（Ctrl+Shift+Space → ⌃ ⇧ 空格）。
func (s hotkeySlot) caps(acc string) []string {
	parts := strings.Split(acc, "+")
	last := len(parts) - 1
	for i := range parts[:last] {
		parts[i] = keyLabel(parts[i] + "+")
	}
	if name := keyNames[parts[last]]; name != "" {
		parts[last] = tr(name)
	}
	if s.id == fuseDigitsID {
		parts[last] += "–9"
	}
	return parts
}

// heldCaps：录制时此刻按住的修饰键。
func heldCaps(mods ui.Modifiers) (caps []string) {
	for _, m := range []struct {
		mod  ui.Modifiers
		flag uint64
		sym  string
	}{{ui.Ctrl, macos.FlagControl, "⌃"}, {ui.Alt, macos.FlagOption, "⌥"}, {ui.Shift, macos.FlagShift, "⇧"}, {ui.Cmd, macos.FlagCommand, "⌘"}} {
		if mods&m.mod != 0 && held(m.flag) {
			caps = append(caps, m.sym)
		}
	}
	return caps
}

// clearHotkey：清除一个快捷键（老板键是恢复默认），气泡里能撤销。
func (a *app) clearHotkey(slot hotkeySlot) {
	a.recordingKey = ""
	old := slot.get(a.store.Settings())
	if err := a.setHotkey(slot, ""); err != nil {
		a.showHUD("warn", errText(err))
		return
	}
	if slot.get(a.store.Settings()) == old { // 本来就没录，或本来就是默认
		return
	}
	msg := trAs("已清除「%s」快捷键", "Cleared the “%s” shortcut")
	if slot.id == "boss" {
		msg = trAs("「%s」快捷键已恢复默认", "Restored the default “%s” shortcut")
	}
	a.showHUDUndo("ok", fmt.Sprintf(msg, tr(slot.label)), func() {
		if err := a.setHotkey(slot, old); err != nil { // 这期间被别的动作或应用占了。⌘Z 撤销后会再出「已撤销」，排在它后面说
			a.onMain(func() { a.showHUD("warn", fmt.Sprintf(tr("%s 设置失败：%s"), slot.show(old), errText(err))) })
		}
		a.invalidateAll() // 气泡在另一扇窗口里
	})
}

// hotkeyField：设置里的一个快捷键——录过的是「× + 键帽」，没录的是「录制快捷键」按钮；点键帽或按钮进入录制。
func (a *app) hotkeyField(c *ui.Context, k tokens, slot hotkeySlot) {
	ui.Row(c).Gap(8).AlignItems(ui.Center).Shrink(0).Children(func() {
		cur := slot.get(a.store.Settings())
		if a.recordingKey == slot.id {
			tip := tr("Esc 取消 · ⌫ 清除")
			if slot.id == "boss" {
				tip = trAs("Esc 取消 · ⌫ 恢复默认", "Esc cancel · ⌫ default")
			}
			if w, _ := c.Size(); w >= 660 { // 再窄就放不下，录制框会被挤到标题下面一行
				text(c, tip, 11, 16, 400, k.muted).SingleLine()
			}
		} else if cur != "" && !(slot.id == "boss" && cur == bossKeyDefault) {
			icon, tip, label := "x", tr("清除"), trAs("清除「%s」快捷键", "Clear “%s” shortcut")
			if slot.id == "boss" {
				icon, tip, label = "rotate-ccw", trAs("恢复默认", "Restore default"), trAs("「%s」快捷键恢复默认", "Restore default “%s” shortcut")
			}
			if ghostIconButton(c, k, "hotkey-clear", icon, tip, 22, 14, false, true).Label(fmt.Sprintf(label, tr(slot.label))).Clicked() {
				a.clearHotkey(slot)
			}
		}
		a.hotkeyRecorder(c, k, slot, cur)
	})
}

func (a *app) hotkeyRecorder(c *ui.Context, k tokens, slot hotkeySlot, cur string) {
	recording := a.recordingKey == slot.id
	label := slot.show(cur)
	switch {
	case recording && slot.id == fuseDigitsID:
		label = trAs("修饰键 + 任一数字…", "Modifiers + a digit…")
	case recording:
		label = tr("按下新的快捷键…")
	case cur == "":
		label = tr("未设置")
	}
	box := ui.Row(c).Height(capBig).Radius(rr(6)).AlignItems(ui.Center).Justify(ui.Center).Shrink(0).Key("hotkey-rec").
		Role(ui.RoleButton).Label(fmt.Sprintf(tr("%s快捷键：%s，点击录制"), tr(slot.label), label)).Focusable()
	if recording || cur == "" {
		bg := k.track
		if box.Hovered() && !recording {
			bg = mixColor(k.track, k.fg, 0.08)
		}
		fadeColor(box.Width(recordW).Gap(3), "bg", bg, tweenControl)
	} else {
		tipOf(c, box.Gap(3), trAs("点一下重新录制", "Click to record again"))
	}
	if recording {
		box.Border(1, stok(c).primary).Focus()
		box.HandleInput(func(ev ui.InputEvent) bool {
			if ev.Kind != ui.InputKeyDown {
				return false
			}
			switch ev.Key {
			case ui.KeyEscape:
				a.recordingKey = ""
				return true
			case ui.KeyBackspace, ui.KeyDelete:
				a.clearHotkey(slot)
				return true
			}
			acc, keys, ok := slot.recordable(ev.Mods, ev.Key)
			if !ok {
				if ev.Mods&(ui.Cmd|ui.Ctrl|ui.Alt) != 0 { // 带了 ⌘⌃⌥ 仍不认：是这个键不支持，明说而不是静默干等
					msg := tr("这个键不能用作全局快捷键，请换一个")
					if slot.id == fuseDigitsID {
						msg = trAs("请按修饰键加一个数字（1–9）", "Press modifiers plus a digit (1–9)")
					}
					a.showHUD("info", msg)
				}
				return true // 只按了修饰键或缺 ⌘⌃⌥：继续等
			}
			sys := readSymbolicHotkeys()
			for _, key := range keys {
				if msg := hotkeyConflict(ev.Mods, key, sys); msg != "" && (acc != slot.get(a.store.Settings()) || a.keySys[acc] != "") {
					a.showHUD("warn", msg) // 撞上系统快捷键 / 应用通用命令：不保存，留在录制态等下一个组合
					return true
				}
			}
			a.recordingKey = ""
			if err := a.setHotkey(slot, acc); err != nil {
				a.showHUD("warn", fmt.Sprintf(tr("%s 设置失败：%s"), slot.show(acc), errText(err)))
			} else {
				a.showHUD("ok", fmt.Sprintf(tr("%s快捷键已改为 %s"), tr(slot.label), slot.show(acc)))
			}
			return true
		})
	}
	box.Children(func() {
		switch {
		case recording:
			caps := heldCaps(c.Modifiers())
			if len(caps) == 0 {
				text(c, label, 12, 17, 500, k.fg).SingleLine()
				return
			}
			for _, key := range caps {
				keycap(c, k, key, capSmall, capLine(k))
			}
			text(c, "…", 12, 17, 500, k.muted)
		case cur == "":
			text(c, trAs("录制快捷键", "Record shortcut"), 12, 17, 500, k.fg).SingleLine()
		default:
			line := capLine(k)
			if a.keyTrouble(slot) != "" {
				line = k.amberText
			} else if box.Hovered() {
				line = k.fg.Alpha(0.5)
			}
			for _, key := range slot.caps(cur) {
				keycap(c, k, key, capBig, line)
			}
		}
	})
	if box.Clicked() {
		if recording {
			a.recordingKey = ""
		} else {
			a.recordingKey = slot.id
		}
	}
}

// setScreenshotEnabled：区域截图总开关（同 Tauri）。关闭时注销截图快捷键，把组合键让给其他应用；开启时重新注册。
func (a *app) setScreenshotEnabled(on bool) {
	st := a.store.Settings()
	if st.ScreenshotOff == !on {
		return
	}
	st.ScreenshotOff = !on
	if err := a.store.SetSettings(st); err != nil {
		a.showHUD("warn", errText(err))
		return
	}
	if a.panel == nil || st.ScreenshotKey == "" {
		return
	}
	if on {
		if err := a.bindHotkey(hotkeySlots[1], st.ScreenshotKey); err != nil {
			diag.Push("截图快捷键 %s 注册失败: %v", st.ScreenshotKey, err)
		}
	} else {
		mygo.GlobalShortcut.Unregister(st.ScreenshotKey)
	}
}
