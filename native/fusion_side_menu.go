package main

import (
	"fmt"

	"github.com/egoist/mygo/ui"
)

// 融合两侧栏的右键菜单（用户 2026-12-24）：左栏图标、侧脊的格子和空白处都能「刷新颜色」。
// 空白处（和没有自己菜单的格子）给整个融合的常用动作；侧脊的格子先给这一格自己的动作。都是别处已有的动作，
// 切换现场、切换组合、绑定这些仍在左栏底部的「融合选项」里，这里不重复。
// 菜单的选择下一帧才送达挂菜单的元素：两条栏和侧脊的格子一直在；会换窗口、展开面板的动作等这一帧画完（sceneSoon）。

// fuseSideMenu：左栏、侧脊整条的右键菜单；格子有自己菜单的用自己的。
func (a *app) fuseSideMenu(m *ui.Menu) {
	f := a.fuse
	if f == nil {
		return
	}
	a.fuseSideMenuMark(f)
	a.fuseTintItem(m, f.slots...)
	m.Separator()
	overview := trAs("窗口总览", "Window overview")
	if f.overview != nil {
		overview = trAs("收起总览", "Close overview")
	}
	if m.Item(overview).Chosen() {
		a.sceneSoon(func() { a.fuseToggleOverview(f) })
	}
	if m.Item(fuseFocusTip(f)).Disabled(f.overview != nil).Chosen() { // 总览开着时这两项不会执行（fuseFrameFree）
		a.sceneSoon(a.fuseFocusCommand)
	}
	work := f.frameWork()
	zoom := trAs("最大化外框", "Maximize frame")
	if f.zoomTarget(work) != work {
		zoom = trAs("还原外框", "Restore frame")
	}
	it := m.Item(zoom).Disabled(f.overview != nil)
	if acc := a.store.Settings().FuseZoomKey; acc != "" {
		it.Subtitle(keyLabel(acc))
	}
	if it.Chosen() {
		a.sceneSoon(func() { a.fuseZoomFrame("右键菜单") })
	}
	m.Separator()
	// 开选窗页，同点「+」：直接列窗口要先预取，来不及取时没有窗口标题，同一应用的几扇分不清
	if m.Item(trAs("加入窗口…", "Add windows…")).Disabled(len(f.slots) >= fuseMaxSlots).Chosen() {
		a.sceneSoon(a.fuseOpenPicker)
	}
	a.sceneSealItem(m)
	m.Separator()
	if m.Item(trAs("融合设置…", "Fusion settings…")).Chosen() {
		a.sceneSoon(func() { a.openSettingsRow("融合", "", false) })
	}
	if m.Item(trAs("退出融合", "Exit Fusion")).Chosen() {
		a.sceneSoon(func() { a.fuseExitByUser("右键菜单") })
	}
}

// fuseSideMenuMark：菜单开着时侧脊不因悬停展开，关掉后把键盘还给停靠的应用（fuseRailMenuTick）。
func (a *app) fuseSideMenuMark(f *fusion) {
	a.fuseMenuHoldMark()
	f.railMenu = true
}

// fuseTintItem：「刷新颜色」。slots 是点的那一格里的窗口（空白处是全部）：外框现在的颜色当场重取，
// 其余的记成过期，换到它时再取。
func (a *app) fuseTintItem(m *ui.Menu, slots ...*fuseSlot) {
	if !m.Item(trAs("刷新颜色", "Refresh colors")).Chosen() {
		return
	}
	for _, s := range slots {
		s.stale = s.stale || s != a.fuse.cur
	}
	a.sceneSoon(a.fuseResample)
}

// fuseSpineCellMenu：侧脊一格的右键菜单。没有自己动作的（「Toskr」）返回 nil，用整条的。
func (a *app) fuseSpineCellMenu(f *fusion, icon, folder string) func(*ui.Menu) {
	var own func(m *ui.Menu)
	full := func(m *ui.Menu, open func()) { // 点格子出的是单页卡片，这里直接换成完整面板
		if m.Item(trAs("在完整面板里打开", "Open in full panel")).Chosen() {
			a.sceneSoon(func() {
				if a.fuse == f {
					open()
				}
			})
		}
	}
	switch icon {
	case "blend", "focus", "circle-pause":
		own = func(m *ui.Menu) {
			if m.Item(trAs("新建规则…", "New rule…")).Chosen() {
				a.sceneSoon(func() { a.fuseToolsOpen(true) })
			}
		}
	case "archive":
		own = a.sceneMenu
	case "clipboard-list":
		own = func(m *ui.Menu) {
			full(m, func() { a.fuseShowMain(pageClip, false) })
			a.clipPauseMenu(m)
		}
	case "notebook-pen":
		own = func(m *ui.Menu) {
			if m.Item(tr("新建笔记")).Chosen() {
				a.sceneSoon(a.newNoteHotkey)
			}
			full(m, func() { a.fuseShowMain(pageNotes, false) })
		}
	case "list-todo":
		own = func(m *ui.Menu) { full(m, func() { a.fuseShowMain(pageTasks, false) }) }
	case "inbox":
		own = func(m *ui.Menu) { full(m, func() { a.fuseShowMain(pageNotes, true) }) }
	case "folder":
		own = func(m *ui.Menu) { full(m, func() { a.fuseOpenFolder(folder) }) }
	case offworkIcon:
		own = func(m *ui.Menu) {
			if m.Item(trAs("写日报", "Write the daily report")).Chosen() {
				a.sceneSoon(a.openDaily)
			}
			if m.Item(trAs("下班时间设置…", "Workday settings…")).Chosen() {
				a.sceneSoon(func() { a.openSettingsRow("融合", trAs("下班倒计时", "Workday countdown"), false) })
			}
		}
	default:
		return nil
	}
	return func(m *ui.Menu) {
		a.fuseSideMenuMark(f)
		own(m)
		m.Separator()
		a.fuseTintItem(m, f.slots...)
	}
}

// clipPauseMenu：暂停 / 恢复记录剪贴板，档位同托盘菜单。
func (a *app) clipPauseMenu(m *ui.Menu) {
	st := a.store.Settings()
	switch {
	case !st.ClipboardWatch:
	case a.now().Before(st.ClipPauseUntil):
		if m.Item(tr("恢复记录剪贴板")).Subtitle(fmt.Sprintf(trAs("暂停到 %s", "Paused until %s"), a.clipResumeAt())).Chosen() {
			a.pauseClipboard(0)
			a.showHUD("ok", tr("已恢复记录剪贴板"))
		}
	default:
		m.Submenu(tr("暂停记录剪贴板"), func(m *ui.Menu) {
			for _, min := range clipPauseMinutes {
				if m.Item(pauseLabel(min)).ID("pause-" + itoa(min)).Chosen() {
					a.pauseClipboard(min)
					a.showHUDUndo("ok", tr("已暂停记录剪贴板")+" · "+pauseLabel(min), func() { a.pauseClipboard(0) })
				}
			}
		})
	}
}
