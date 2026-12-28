package main

import (
	_ "embed"
	"fmt"
	"slices"
	"time"

	"github.com/egoist/mygo"

	"github.com/toskr/native/internal/diag"
	"github.com/toskr/native/internal/store"
)

//go:embed resources/trayTemplate.png
var trayPNG []byte

var clipPauseMinutes = []int{15, 30, 60, 180, 480}

func (a *app) setUpTray() {
	var err error
	a.tray, err = mygo.NewTray(mygo.TrayOptions{Icon: trayPNG, IconIsTemplate: true, ToolTip: "Toskr"})
	if err != nil {
		diag.Push("托盘创建失败: %v", err)
		return
	}
	a.tray.OnAppearanceChange(func() { // 菜单栏深浅变了：带色点的图标要换底色
		if a.panel != nil {
			a.panel.Update(a.refreshTrayIcon)
		}
	})
	a.refreshTray()
}

func pauseLabel(m int) string {
	if m < 60 {
		return fmt.Sprintf(tr("暂停 %d 分钟"), m)
	}
	return fmt.Sprintf(tr("暂停 %d 小时"), m/60)
}

// pauseClipboard：暂停剪贴板收集 m 分钟（0 = 立即恢复）。
func (a *app) pauseClipboard(m int) {
	st := a.store.Settings()
	if m <= 0 {
		st.ClipPauseUntil = time.Time{}
	} else {
		st.ClipPauseUntil = a.now().Add(time.Duration(m) * time.Minute)
	}
	_ = a.store.SetSettings(st)
	a.refreshTray()
}

// trayKey：托盘菜单依赖的状态；不变就不重建菜单（菜单展开时重建会闪）。
func (a *app) trayKey() string {
	st := a.store.Settings()
	collecting, _, _ := a.collect.snapshot()
	late, list := a.trayOverdue()
	shown, stowed := a.pinCounts()
	return fmt.Sprint(a.shortcut, st.ClipboardWatch, a.clipResumeAt(), st.Stealth, st.ScreenshotOff, a.permState(), collecting, a.mini != nil, late, list, shown, stowed, a.pinsThru())
}

// clipResumeAt：剪贴板收集几点恢复（没在暂停为空），隔天的带上日子。
func (a *app) clipResumeAt() string {
	now, until := a.now(), a.store.Settings().ClipPauseUntil
	switch {
	case !now.Before(until):
		return ""
	case sameDay(now, until):
		return clockText(until, "15:04")
	}
	return dueBadge(until, now)
}

type trayTask struct{ id, label string }

// trayOverdue：托盘菜单顶部的逾期任务，最早的 3 条；隐身时只有数量。
func (a *app) trayOverdue() (n int, list []trayTask) {
	late := a.overdueTasks()
	n = len(late)
	if a.store.Settings().Stealth {
		return n, nil
	}
	slices.SortStableFunc(late, func(x, y store.Task) int { return x.DueAt.Compare(y.DueAt) })
	for _, t := range late[:min(3, n)] {
		ago := trAs("不到 1 小时", "under 1h") // 不写分钟：写了每分钟都要重建菜单
		if a.now().Sub(t.DueAt) >= time.Hour {
			ago = dueBadge(t.DueAt, a.now())
		}
		list = append(list, trayTask{t.ID, clipRunes(firstLine(t.Text), 14) + " · " + ago})
	}
	return n, list
}

// refreshTray 按当前状态重建托盘菜单（同 Tauri tray.rs：显示面板、截图、暂停 / 恢复剪贴板收集、隐身模式、设置、开机启动、退出）。
func (a *app) refreshTray() {
	if a.tray == nil {
		return
	}
	a.refreshTrayIcon()
	key := a.trayKey()
	if key == a.trayBuilt {
		return
	}
	a.trayBuilt = key
	st := a.store.Settings()
	var items []*mygo.MenuItem
	switch a.permState() { // 权限没到位时托盘顶部给警告项（同 Tauri tray.rs fix-permission）
	case "ax":
		items = append(items, &mygo.MenuItem{Label: tr("⚠️ 需要辅助功能权限（点击设置）"), Click: func(*mygo.MenuItem, *mygo.Window) { a.fixPermission() }}, mygo.Separator())
	case "stuck":
		items = append(items, &mygo.MenuItem{Label: tr("⚠️ 需要输入监控权限（点击设置）"), Click: func(*mygo.MenuItem, *mygo.Window) { a.fixPermission() }}, mygo.Separator())
	}
	if n, list := a.trayOverdue(); n > 0 {
		open := func(fn func()) func(*mygo.MenuItem, *mygo.Window) {
			return func(*mygo.MenuItem, *mygo.Window) {
				a.panelUpdate(func() {
					a.showPanel()
					fn()
				})
			}
		}
		count := fmt.Sprintf(trAs("逾期 %d 项", "%d overdue"), n)
		if list == nil {
			items = append(items, &mygo.MenuItem{Label: count, Click: open(a.openDueTasks)})
		} else {
			items = append(items, &mygo.MenuItem{Label: count, Disabled: true})
		}
		for _, t := range list {
			items = append(items, &mygo.MenuItem{Label: t.label, Click: open(func() { a.focusTask(t.id) })})
		}
		if len(list) > 0 && n > len(list) {
			items = append(items, &mygo.MenuItem{Label: trAs("查看全部", "Show all"), Click: open(a.openDueTasks)})
		}
		items = append(items, mygo.Separator())
	}
	items = append(items, &mygo.MenuItem{Label: tr("显示 / 隐藏面板"), Accelerator: a.shortcut, Click: func(*mygo.MenuItem, *mygo.Window) { a.togglePanel() }})
	if !st.ScreenshotOff { // 区域截图关闭时托盘不显示入口（同 Tauri tray.rs）
		items = append(items, &mygo.MenuItem{Label: tr("区域截图"), Click: func(*mygo.MenuItem, *mygo.Window) { a.screenshotFromMenu() }})
	}
	items = append(items, &mygo.MenuItem{Label: a.miniAction(), Click: func(*mygo.MenuItem, *mygo.Window) { a.panelUpdate(a.miniToggle) }})
	for _, it := range a.pinStowItems() {
		items = append(items, &mygo.MenuItem{Label: it.label, Click: func(*mygo.MenuItem, *mygo.Window) { a.panelUpdate(it.run) }})
	}
	items = append(items, mygo.Separator())
	if st.ClipboardWatch { // 采集模式（A3）
		if on, _, _ := a.collect.snapshot(); on {
			items = append(items, &mygo.MenuItem{Label: tr("结束采集"), Click: func(*mygo.MenuItem, *mygo.Window) { a.panelUpdate(a.stopCollect) }})
		} else {
			items = append(items, &mygo.MenuItem{Label: tr("开始采集"), Click: func(*mygo.MenuItem, *mygo.Window) { a.panelUpdate(a.startCollect) }})
		}
	}
	if st.ClipboardWatch {
		if at := a.clipResumeAt(); at != "" {
			items = append(items, &mygo.MenuItem{Label: fmt.Sprintf(trAs("恢复记录剪贴板 · %s 自动恢复", "Resume clipboard recording · auto at %s"), at),
				Click: func(*mygo.MenuItem, *mygo.Window) { a.pauseClipboard(0) }})
		} else {
			var sub []*mygo.MenuItem
			for _, m := range clipPauseMinutes {
				m := m
				sub = append(sub, &mygo.MenuItem{Label: pauseLabel(m), Click: func(*mygo.MenuItem, *mygo.Window) { a.pauseClipboard(m) }})
			}
			items = append(items, &mygo.MenuItem{Label: tr("暂停记录剪贴板"), Submenu: sub})
		}
	}
	items = append(items,
		&mygo.MenuItem{Label: tr("隐身模式（不弹捕获提示）"), Type: mygo.MenuItemCheckbox, Checked: st.Stealth, Click: func(it *mygo.MenuItem, _ *mygo.Window) {
			a.patchSettings(func(x *store.Settings) { x.Stealth = it.Checked })
		}},
		&mygo.MenuItem{Label: tr("设置…"), Click: func(*mygo.MenuItem, *mygo.Window) { a.openSettings() }},
		mygo.Separator(),
		&mygo.MenuItem{Label: tr("开机启动"), Type: mygo.MenuItemCheckbox, Checked: mygo.App.OpenAtLogin(),
			Click: func(it *mygo.MenuItem, _ *mygo.Window) {
				if err := mygo.App.SetOpenAtLogin(it.Checked); err != nil {
					diag.Push("开机启动设置失败: %v", err)
				}
			}},
		mygo.Separator(),
		&mygo.MenuItem{Label: tr("退出 Toskr Native"), Role: mygo.RoleQuit},
	)
	a.tray.SetMenu(mygo.NewMenu(items))
}
