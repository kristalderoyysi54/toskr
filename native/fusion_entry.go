package main

import (
	"fmt"
	"slices"

	"github.com/egoist/mygo/ui"

	"github.com/toskr/native/internal/diag"
	"github.com/toskr/native/internal/macos"
)

// fuseHeader：横竖栏常驻的选窗入口。主按钮恢复上次组合，没有组合时直接多选。
func (a *app) fuseHeader(c *ui.Context, k tokens) {
	if f := a.fuse; f != nil && f.open && !f.tools.visible {
		tip := trAs("当前窗口的融合工具", "Fusion tools for this window")
		if f.tools.edit != nil {
			tip = trAs("返回规则草稿", "Return to rule draft")
		}
		if a.iconButton(c, k, "focus", 22, 14, tip) {
			a.fuseToolsOpen(false)
		}
	}
	// 目标行空间紧：只放图标，名称在悬停提示与无障碍标签里；升级后第一次出新功能卡（fusion_entry_tip.go）时描一圈主色。
	label := tr("融合")
	b := ui.Box(c).Key("fuse-entry").Size(22, 22).Radius(rr(8)).Center().Role(ui.RoleButton).Label(label)
	tip := trAs("融合 · 选择窗口", "Fusion · Choose windows")
	if b.Hovered() && a.fuse == nil {
		if set := a.fuseOpenSet(); set == a.defaultSet && set != nil {
			tip = fmt.Sprintf(trAs("打开默认组合 · %d 个窗口", "Open default set · %d windows"), len(set.Members))
		} else if set != nil {
			tip = fmt.Sprintf(trAs("恢复上次融合 · %d 个窗口", "Restore last Fusion · %d windows"), len(set.Members))
		}
	}
	tipOf(c, b, tip)
	fg, themed := k.th.IconFace(b, k.muted, k.fg, a.fuse != nil)
	if !themed {
		fg = k.muted
		bg := ui.Transparent
		if b.Hovered() {
			bg, fg = k.track, k.fg
		}
		if a.fuse != nil {
			fg = stok(c).primary
		}
		fadeColor(b, "bg", bg, tweenControl)
	}
	if a.fuseEntryTipOn() {
		b.Border(1, stok(c).primary.Alpha(0.55))
	}
	b.Children(func() { licon(c, "blend", 14, fg) })
	a.fuseEntryMenu(b)
	more := tipOf(c, ui.Box(c).Size(18, 22).Radius(rr(6)).Center().Label(trAs("融合选项", "Fusion options")), trAs("融合选项", "Fusion options"))
	if more.Hovered() {
		more.Background(k.track)
		a.fuseScout()
	}
	more.Children(func() { licon(c, "chevron-down", 11, k.muted) })
	more.Menu(a.fuseOptionsMenu)
}

func (a *app) fuseEntryMenu(b ui.Element) {
	if b.Hovered() {
		a.fuseScout()
	}
	if b.Clicked() {
		a.fuseEntryTipDone("点融合按钮")
		a.fuseEntryOpen()
	}
	b.ContextMenu(a.fuseOptionsMenu)
}

// 同一入口保留逐个添加，不必为单次操作清除上次组合。
func (a *app) fuseOptionsMenu(m *ui.Menu) {
	a.fuseMenuHoldMark()
	if f := a.fuse; f != nil { // 融合中：加窗收进子菜单
		m.Submenu(tr("加入窗口"), a.fuseAddMenu)
		if set, ok := a.fuseCurrentSet(); ok {
			if m.Item(trAs("存为组合…", "Save as set…")).Subtitle(fmt.Sprintf(trAs("当前 %d 个窗口", "%d windows now"), len(set.Members))).Chosen() {
				fuseAsync(func() { a.onMain(func() { a.fuseNameOpen(true) }) }) // 会展开面板：等这一帧画完
			}
			if len(a.fuseNamedSets()) > 0 {
				m.Submenu(trAs("切换到组合", "Switch to set"), a.fuseNamedMenu)
			}
			if m.Item(trAs("存为默认组合", "Save as default set")).Subtitle(fmt.Sprintf(trAs("当前 %d 个窗口", "%d windows now"), len(set.Members))).Chosen() {
				a.fuseSaveDefault(set)
			}
		}
		if len(f.missing) > 0 { // 关了 / 藏了 / 应用退出的成员留在组合里；不想要了在这里移出
			m.Submenu(trAs("暂时不在的应用", "Away apps"), func(m *ui.Menu) {
				for _, x := range slices.Clone(f.missing) {
					if m.Item(fmt.Sprintf(trAs("从组合移出 %s", "Remove %s from the set"), x.member.App)).Chosen() {
						a.fuseDropMissing(x)
					}
				}
			})
		}
		m.Separator()
		a.sceneMenu(m)
		a.bossMenu(m)
		m.Separator()
		// 最大化、移除和退出会挪面板、换窗口前后，等这一帧画完再做。
		label := trAs("最大化", "Maximize")
		if work := f.frameWork(); f.zoomTarget(work) != work {
			label = trAs("还原", "Restore")
		}
		zoom := m.Item(label)
		if acc := a.store.Settings().FuseZoomKey; acc != "" { // 原生菜单不画 Trailing，快捷键写在副标题
			zoom.Subtitle(keyLabel(acc))
		}
		if zoom.Chosen() {
			fuseAsync(func() { a.onMain(func() { a.fuseZoomFrame("融合菜单") }) })
		}
		m.Submenu(trAs("铺到屏幕", "Tile on Screen"), func(m *ui.Menu) {
			work := f.frameWork()
			for tile, label := range [...]string{trAs("左半边", "Left Half"), trAs("右半边", "Right Half"), trAs("居中", "Center")} {
				it := m.Item(label).Checked(fuseTiled(f.frame, fuseTileRect(work, tile)))
				if tile == fuseTileCenter {
					it.Subtitle(trAs("屏幕的 80%", "80% of the screen"))
				}
				if it.Chosen() {
					fuseAsync(func() { a.onMain(func() { a.fuseTileFrame(tile) }) })
				}
			}
		})
		if m.Item(tr("移除当前窗口")).Chosen() {
			fuseAsync(func() { a.onMain(a.fuseDetachCur) })
		}
		if m.Item(trAs("刷新外框颜色", "Refresh Frame Color")).Chosen() {
			a.fuseResample()
		}
		a.fuseBindMenu(m)
		if m.Item(tr("融合介绍")).Chosen() { // 收起面板、换外框焦点：等这一帧画完
			fuseAsync(func() { a.onMain(a.fuseTourReplay) })
		}
		m.Separator()
		if m.Item(trAs("退出融合", "Exit Fusion")).Chosen() {
			fuseAsync(func() { a.onMain(func() { a.fuseExitByUser("融合菜单") }) })
		}
		return
	}
	set, last := a.fuseOpenSet(), a.fuseLastSet()
	if len(a.sceneCards()) > 0 {
		a.sceneMenu(m)
		m.Separator()
	}
	if len(a.fuseNamedSets()) > 0 { // 没开融合时打开某份组合是主要用法：放最上面
		m.Submenu(trAs("打开组合", "Open set"), a.fuseNamedMenu)
		m.Separator()
	}
	boss := func() {
		if a.bossAction() != "" {
			m.Separator()
			a.bossMenu(m)
		}
	}
	if set == nil {
		a.fuseAddMenu(m)
		boss()
		return
	}
	def := set == a.defaultSet
	if def {
		m.Item(fmt.Sprintf(trAs("默认组合 · %d 个窗口", "Default set · %d windows"), len(set.Members))).Disabled(true)
	} else {
		m.Item(fmt.Sprintf(trAs("上次融合 · %d 个窗口", "Last Fusion · %d windows"), len(set.Members))).Disabled(true)
	}
	pages := set.parkedSplits()
	if set.Split.valid(len(set.Members)) {
		pages = slices.Insert(pages, 0, set.Split)
	}
	for i, page := range pages {
		idx, shares, _ := page.panes()
		var names []string
		for _, x := range idx {
			names = append(names, set.Members[x].App)
		}
		m.Item(fmt.Sprintf(trAs("横排 %d · %s", "Split %d · %s"), i+1, joinNames(names))).Subtitle(fuseShareLabel(shares)).Disabled(true)
	}
	for i, s := range set.Members {
		status := trAs("已打开", "Open")
		if len(fuseSys.Running(s.Bundle)) == 0 {
			status = trAs("将自动打开", "Will launch")
		}
		if i == set.Active {
			status = trAs("上次选中", "Last active") + " · " + status
		}
		m.Item(s.App).ID("member-" + itoa(i)).Subtitle(status).Disabled(true)
	}
	m.Separator()
	if def && len(last.Members) > 0 && !last.sameLayout(set) {
		if m.Item(fmt.Sprintf(trAs("恢复上次融合 · %d 个窗口", "Restore last Fusion · %d windows"), len(last.Members))).Chosen() {
			a.fuseStartBatchFrom(last, true)
		}
	}
	if m.Item(trAs("重新选择窗口…", "Choose windows…")).Chosen() {
		a.fuseOpenPicker()
	}
	m.Submenu(trAs("单独选择一个窗口", "Choose one window"), a.fuseAddMenu)
	m.Separator()
	if def && m.Item(trAs("清除默认组合", "Clear default set")).Chosen() {
		a.fuseSaveDefault(fuseSet{})
	}
	if len(last.Members) > 0 && m.Item(trAs("清除上次融合", "Clear last Fusion")).Chosen() {
		a.fuseSaveSet(fuseSet{})
	}
	boss()
}

// fuseDropMissing：把一个暂时不在的成员从这次融合的组合里移出，不再等它的窗口回来。
func (a *app) fuseDropMissing(x fuseMissingMember) {
	f := a.fuse
	if f == nil {
		return
	}
	i := slices.Index(f.missing, x)
	if i < 0 {
		return
	}
	f.missing = slices.Delete(f.missing, i, i+1)
	if !slices.ContainsFunc(f.missing, func(m fuseMissingMember) bool { return m.member.Bundle == x.member.Bundle }) {
		a.fusePending = slices.DeleteFunc(a.fusePending, func(p *fuseRejoin) bool { return p.bundle == x.member.Bundle })
	}
	a.fuseSnapshot()
	diag.Push("融合: 从组合移出不在的 %s", x.member.Bundle)
	a.showHUD("ok", fmt.Sprintf(trAs("已从组合移出 %s", "Removed %s from the set"), x.member.App))
}

func (a *app) fusePickerView(c *ui.Context, k tokens) {
	p := a.batch
	accent := stok(c).primary
	title := trAs("选择融合窗口", "Choose windows")
	var hint string
	action := trAs("开始融合", "Start Fusion")
	n := len(p.selected)
	if p.parent != nil {
		action = trAs("加入融合", "Add to Fusion")
	}
	if p.restore != nil {
		title = trAs("恢复上次融合", "Restore Fusion")
		if p.restore == a.defaultSet {
			title = trAs("打开默认组合", "Open default set")
		}
		if p.named != nil {
			title = fmt.Sprintf(trAs("打开组合「%s」", "Open “%s”"), p.named.Name)
		}
		hint = trAs("请选择要恢复的窗口", "Choose the windows to restore")
		action = trAs("恢复", "Restore")
		for _, w := range p.matched {
			if w.ID != 0 {
				n++
			}
		}
		if n > 0 {
			hint = fmt.Sprintf(trAs("已认出 %d 个，请选择其余窗口", "%d found. Choose the rest."), n)
		}
	} else {
		limit := fuseMaxSlots
		if p.parent != nil {
			limit -= len(p.parent.slots)
		}
		hint = fmt.Sprintf(trAs("最多 %d 个", "Up to %d"), limit)
	}
	cancel, ok := c.Shortcut(0, ui.KeyEscape), false
	ui.Column(c).Fill().Padding(14).Gap(9).Key("fuse-pick").Children(func() {
		ui.Row(c).AlignItems(ui.Center).Height(22).Gap(6).DragWindow().Children(func() {
			licon(c, "blend", 16, k.fg)
			text(c, title, 14, 20, 600, k.fg).Grow(1).Basis(0).SingleLine()
			if reviewLink(c, k, "fuse-cancel", tr("取消")) {
				cancel = true
			}
		})
		if p.loading {
			hint = trAs("正在查找窗口…", "Finding windows…")
			if p.restore != nil {
				hint = trAs("正在打开…", "Opening…")
			}
		} else if len(p.choices) == 0 {
			hint = tr("没有可以加入的窗口")
		}
		text(c, hint, 11, 16, 400, k.muted).SingleLine()
		ui.Scroll(c).FillWidth().Grow(1).Basis(0).Scrollbars(false).Children(func() {
			ui.Column(c).FillWidth().Gap(3).Children(func() {
				for _, w := range p.choices {
					idx := slices.IndexFunc(p.selected, func(s macos.Win) bool { return w.ID == s.ID })
					pickable := idx >= 0 || p.canAdd(w)
					label := w.App
					if w.Title != "" && w.Title != w.App {
						label += " · " + w.Title
					}
					row := ui.Row(c).FillWidth().Height(46).Padding(0, 10).Gap(9).Radius(rr(9)).AlignItems(ui.Center).Key("fuse-choice-" + itoa(int(w.ID))).Role(ui.RoleButton).Label(label)
					if idx >= 0 {
						row.Background(accent.Alpha(.11))
					} else if !pickable {
						row.Opacity(.5)
					} else if row.Hovered() {
						row.Background(k.track)
					}
					row.Children(func() {
						if idx >= 0 {
							licon(c, "square-check-big", 16, accent)
						} else {
							licon(c, "square", 16, k.muted)
						}
						if img := a.appIcon(w.Bundle); img != nil {
							ui.Image(c, img).Size(23, 23)
						} else {
							licon(c, "app-window", 21, k.muted)
						}
						ui.Column(c).Grow(1).Basis(0).Gap(1).Children(func() {
							text(c, w.App, 12, 17, 600, k.fg).SingleLine()
							if label != w.App {
								tipOf(c, text(c, w.Title, 11, 15, 400, k.muted).SingleLine(), w.Title)
							}
						})
						if idx >= 0 {
							text(c, itoa(idx+1), 11, 16, 600, accent)
						}
					})
					if row.Clicked() && pickable {
						if idx >= 0 {
							p.selected = slices.Delete(p.selected, idx, idx+1)
						} else {
							p.selected = append(p.selected, w)
						}
					}
				}
			})
		})
		if n > 0 {
			action += fmt.Sprintf(trAs(" · %d 个窗口", " · %d windows"), n)
		}
		b := ui.Row(c).FillWidth().Height(34).Radius(rr(9)).Center().Key("fuse-apply").Role(ui.RoleButton).Label(action).Background(accent)
		if n == 0 {
			b.Opacity(.44)
		} else if b.Hovered() {
			b.Background(accent.Alpha(.86))
		}
		b.Children(func() { text(c, action, 12, 17, 600, gray(1, 1)).SingleLine() })
		ok = n > 0 && (b.Clicked() || c.Shortcut(0, ui.KeyEnter) && !c.ShortcutRepeated())
	})
	if cancel {
		a.fuseDismissBatch()
	} else if ok {
		fuseAsync(func() { a.onMain(func() { a.fuseBatchApply(p) }) })
	}
}
