package main

import (
	"fmt"
	"slices"
	"strings"
	"time"

	"github.com/egoist/mygo"
	"github.com/egoist/mygo/ui"

	"github.com/toskr/native/internal/diag"
	"github.com/toskr/native/internal/store"
)

// 私密窗口的入口：设置 › 窗口与外观 › 融合 里的一节、左栏（右键、悬停列表、⌥ 点图标）、小窗、融合选项菜单和 ⌘K。怎么蒙、什么时候蒙见 fusion_shade.go。

func init() { en["融合：全部蒙上 / 放开"] = "Fusion: cover / show all" } // 快捷键的名字经 tr 显示

// shadeSection：总开关和四种会蒙上的情形、名单（秒切工作台也用它，关掉总开关仍然留着）、全部蒙上的快捷键。
func (a *app) shadeSection(c *ui.Context, k tokens, s settingsTokens, st store.Settings, changed *bool) setSection {
	auto := setRow{title: trAs("自动蒙上", "Cover automatically"), icon: "eye-off",
		hint: trAs("盖一层磨砂，鼠标停上去就揭开", "Frosted until you hover over it"),
		tip:  trAs("融合里外的窗口都管。只在屏幕上盖一层，不读取画面", "Works in and out of Fusion. Nothing on screen is captured"),
		control: func() {
			on := !st.ShadeOff
			if toggle(c, s, &on) {
				a.setShadeEnabled(on)
			}
		}}
	if !st.ShadeOff {
		auto.below = func() { shadeWhenTiles(c, k) }
	}
	return setSection{title: trAs("私密窗口", "Private windows"), rows: []setRow{
		auto,
		{title: trAs("私密应用", "Private apps"), icon: "lock",
			hint: trAs("秒切工作台时也会隐藏它们", "Quick switch hides these too"),
			tip:  trAs("工作组合里的除外。按住 ⌥ 点左栏图标也能加、能取消", "Except apps in the work set. You can also ⌥-click a sidebar icon"),
			below: func() {
				*changed = a.appListEditor(c, k, s, "private-apps", &a.setPrivate, tr("加入当前应用")) || *changed
			}},
		{title: trAs("全部蒙上", "Cover all"), icon: "keyboard", hidden: st.ShadeOff,
			hint: trAs("只管融合里的窗口，再按一次放开", "Windows in Fusion only. Press again to show"),
			control: func() {
				label := trAs("去设置", "Set up")
				if key := shadeKeyOf(st); key != "" {
					label = keyLabel(key)
				}
				if disclosure(c, k, "jump-shade-key", label, false) {
					a.setJump = "快捷键"
				}
			}},
	}}
}

// shadeWhenTiles：什么时候会蒙上，四个小格。
func shadeWhenTiles(c *ui.Context, k tokens) {
	ui.Row(c).Wrap().Gap(8).Margin(4, 0, 2, 0).Children(func() {
		for _, t := range [...][3]string{
			{"mouse-pointer-2", trAs("鼠标移开", "Pointer leaves"), trAs("3 秒后", "After 3 seconds")},
			{"clock", trAs("离开座位", "You step away"), trAs("1 分钟没操作", "1 minute idle")},
			{"screen-share", trAs("共享屏幕", "Screen sharing"), trAs("结束后才揭开", "Until it ends")},
			{"monitor", trAs("接上新屏幕", "New display"), trAs("信任后才揭开", "Until you trust it")},
		} {
			ui.Row(c).Grow(1).Basis(128).Gap(8).Padding(8, 10).Radius(rr(8)).Background(k.track.Alpha(.6)).Children(func() {
				ui.Box(c).Padding(1.5, 0, 0, 0).Children(func() { licon(c, t[0], 14, k.fg.Alpha(.75)) })
				ui.Column(c).Grow(1).Basis(0).Gap(1).Children(func() {
					text(c, t[1], 12, 17, 500, k.fg).SingleLine()
					text(c, t[2], 11, 16, 400, k.muted).SingleLine()
				})
			})
		}
	})
}

// setShadeEnabled：总开关。关掉时已经蒙着的下一拍撤掉；融合开着时快捷键当场占上 / 让出来。
func (a *app) setShadeEnabled(on bool) {
	a.patchSettings(func(s *store.Settings) { s.ShadeOff = !on })
	if !on {
		a.shadeAllEnd()
	}
	a.shadeSync()
	slot := hotkeySlots[hotkeyShade]
	key := slot.get(a.store.Settings())
	if a.panel == nil || a.fuse == nil || key == "" {
		return
	}
	if !on {
		mygo.GlobalShortcut.Unregister(key)
		diag.Push("%s快捷键 %s 已注销", slot.label, key)
	} else if err := a.bindHotkey(slot, key); err != nil {
		diag.Push("%s快捷键 %s 注册失败: %v", slot.label, key, err)
		a.showHUD("warn", fmt.Sprintf(tr("%s 用不了，可能被别的应用占用"), keyLabel(key)))
	} else {
		diag.Push("%s快捷键 %s 已注册", slot.label, key)
	}
}

// shadeSync：名单或总开关变了，下一拍就按新的来。
func (a *app) shadeSync() { a.shade.askedAt, a.shade.lookAt = time.Time{}, time.Time{} }

// shadeMark：把一个应用加进 / 移出私密名单，说一声，能撤销。
func (a *app) shadeMark(bundle string, on bool) {
	a.shadeList(bundle, on)
	said := trAs("已取消私密，不再自动蒙上", "No longer private. It won't be covered")
	if on && a.store.Settings().BossOff {
		said = trAs("已设为私密，不看它时自动蒙上", "Private. Covered whenever you look away")
	} else if on {
		said = trAs("已设为私密，不看它时自动蒙上，秒切工作台时一起隐藏", "Private. Covered when you look away, hidden on quick switch")
	}
	a.showHUDUndo("ok", said, func() { a.shadeList(bundle, !on) })
}

func (a *app) shadeList(bundle string, on bool) {
	a.patchSettings(func(s *store.Settings) {
		s.PrivateApps = slices.DeleteFunc(slices.Clone(s.PrivateApps), func(b string) bool { return b == bundle })
		if on {
			s.PrivateApps = append(s.PrivateApps, bundle)
		}
	})
	a.setPrivate = strings.Join(a.store.Settings().PrivateApps, "\n") // 设置窗开着时，别让它把旧名单写回来
	a.bossKeySync()
	a.shadeSync()
	a.shadeChanged()
}

// shadeFlip：左栏里一扇窗口「设为 / 取消私密」（用户 2026-12-23：要能快速设、快速取消）：右键菜单、悬停列表的按钮、按住 ⌥ 点图标共用；小窗和 ⌘K 直接用 shadeFlipApp。
// 笔记、认不出应用的、总开关关着时没有，返回空的 run。
func (a *app) shadeFlip(s *fuseSlot) (label, icon string, run func()) {
	if s.own != nil {
		return "", "", nil
	}
	return a.shadeFlipApp(s.Bundle)
}

func (a *app) shadeFlipApp(bundle string) (label, icon string, run func()) {
	if bundle == "" || a.store.Settings().ShadeOff {
		return "", "", nil
	}
	on := a.shadePrivate(bundle)
	label, icon = trAs("设为私密窗口", "Mark as private"), "eye-off"
	if on {
		label, icon = trAs("取消私密窗口", "Unmark as private"), "eye"
	}
	return label, icon, func() { a.sceneSoon(func() { a.shadeMark(bundle, !on) }) } // 这一帧画完再改：左栏的图标和名字会跟着换
}

// shadeMarkMenu：左栏图标右键的「设为 / 取消私密窗口」。
func (a *app) shadeMarkMenu(m *ui.Menu, s *fuseSlot) {
	if label, _, run := a.shadeFlip(s); run != nil && m.Item(label).ID("shade-mark").Subtitle(trAs("也可以按住 ⌥ 点图标", "Or ⌥-click the icon")).Chosen() {
		run()
	}
}

// shadeMarkMenus：一页横排的，逐个应用给（记的是应用，同一应用的几扇只列一次）。
func (a *app) shadeMarkMenus(m *ui.Menu, slots []*fuseSlot) {
	seen := map[string]bool{}
	for i, s := range slots {
		label, _, run := a.shadeFlip(s)
		if run == nil || seen[s.Bundle] {
			continue
		}
		if len(seen) == 0 {
			m.Separator()
		}
		seen[s.Bundle] = true
		name := s.App
		if a.shadeHides(s) { // 正遮着：菜单里也不写真名
			name = a.railTitle(s, i)
		}
		if m.Item(label + trAs(" ", ": ") + name).ID("shade-" + s.Bundle).Chosen() {
			run()
		}
	}
}

// shadeAllLabel：融合选项菜单和 ⌘K 里这一项叫什么；空 = 不出。
func (a *app) shadeAllLabel() string {
	switch {
	case a.fuse == nil || a.store.Settings().ShadeOff:
		return ""
	case a.shade.all:
		return trAs("放开全部窗口", "Show all windows")
	}
	return trAs("全部蒙上", "Cover all windows")
}

func (a *app) shadeAllMenu(m *ui.Menu) {
	label := a.shadeAllLabel()
	if label == "" {
		return
	}
	it := m.Item(label).ID("shade-all")
	if key := shadeKeyOf(a.store.Settings()); key != "" { // 原生菜单不画 Trailing，快捷键写在副标题
		it.Subtitle(keyLabel(key))
	}
	if it.Chosen() {
		a.sceneSoon(a.shadeAllKey)
	}
}
