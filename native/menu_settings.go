package main

import (
	"slices"

	"github.com/egoist/mygo/ui"

	"github.com/toskr/native/internal/store"
)

// menuSort：一个分区里拖动换位的状态（sortable.go）。
type menuSort struct {
	drag       sortDrag
	order      []string
	jump, seen bool
}

type menuDrag struct{ id string }

// menuSettings：卡片右键菜单自定义——左边按四个分区列出各项（开关、整行拖动换位，↑↓ 留给键盘和读屏），
// 右边是照现在的设置画的菜单，改一项立刻变；窄窗时预览落到列表下面。
func (a *app) menuSettings(c *ui.Context, k tokens, s settingsTokens) {
	cfg := store.NormalizeMenu(a.store.Settings().ContextMenu)
	save := func(next []store.MenuItem) { a.patchSettings(func(x *store.Settings) { x.ContextMenu = next }) }
	labels := map[string]string{}
	for _, r := range store.MenuRegistry {
		labels[r.ID] = r.Label
	}
	ui.Row(c).Wrap().GapX(24).GapY(16).AlignItems(ui.Start).Children(func() {
		ui.Column(c).Grow(1).Basis(280).Gap(2).Children(func() {
			for _, g := range store.MenuGroups {
				a.menuGroup(c, k, s, g.ID, tr(g.Label), cfg, labels, save)
			}
		})
		ui.Column(c).Width(224).Gap(8).Children(func() { a.menuPreview(c, k, s, cfg) })
	})
}

func (a *app) menuGroup(c *ui.Context, k tokens, s settingsTokens, group, title string, cfg []store.MenuItem, labels map[string]string, save func([]store.MenuItem)) {
	if a.menuSorts == nil {
		a.menuSorts = map[string]*menuSort{}
	}
	st := a.menuSorts[group]
	if st == nil {
		st = &menuSort{}
		a.menuSorts[group] = st
	}
	var items []store.MenuItem
	for _, x := range cfg {
		if store.MenuGroupOf(x.ID) == group {
			items = append(items, x)
		}
	}
	ui.Row(c).Height(20).Margin(6, 0, 0, 0).AlignItems(ui.Center).Children(func() {
		text(c, title, 11, 16, 500, k.muted).Grow(1)
		if def := store.ResetMenuGroup(cfg, group); !slices.Equal(def, cfg) && linkButton(c, k, "menu-reset-"+group, tr("恢复默认")) {
			save(def)
			a.showHUDUndo("ok", trAs("这一区已恢复默认", "Section restored to defaults"), func() { save(cfg) })
		}
	})
	list := ui.Column(c).Key("menu-list-" + group)
	sortListBegin[menuDrag](&st.drag, list, &st.jump, &st.seen, func(from, to string) {
		next := store.PlaceMenuItem(cfg, from, to)
		save(next)
		items = slices.DeleteFunc(slices.Clone(next), func(x store.MenuItem) bool { return store.MenuGroupOf(x.ID) != group })
	})
	st.order = st.order[:0]
	for _, x := range items {
		st.order = append(st.order, x.ID)
	}
	list.Children(func() {
		for pos, item := range items {
			slot := ui.Column(c).Key("mslot-" + item.ID)
			sortTrack(&st.drag, slot, item.ID)
			slot.Children(func() {
				row := ui.Row(c).Height(30).Padding(0, 4, 0, 6).Gap(10).Radius(rr(8)).AlignItems(ui.Center).Key("menu-" + item.ID)
				row.Drag(menuDrag{item.ID})
				sortShift(&st.drag, row, st.order, item.ID, 0, st.jump)
				switch {
				case row.Dragging():
					st.drag.begin(item.ID)
					st.seen = true
					liftHead(c, row)
				case row.Hovered():
					row.Background(k.hoverBg)
				}
				row.Children(func() {
					if st.drag.active == item.ID {
						slotMark(c)
					}
					on := item.On
					if toggle(c, s, &on) {
						next := slices.Clone(cfg)
						next[slices.Index(cfg, item)].On = on
						save(next)
					}
					col := k.fg
					if !item.On {
						col = k.muted
					}
					text(c, tr(labels[item.ID]), 13, 18, 400, col).SingleLine().Grow(1).Basis(0)
					if pos > 0 && a.iconButton(c, k, "arrow-up", 22, 12, tr("区内上移")) {
						save(store.MoveMenuItem(cfg, item.ID, -1))
					}
					if pos < len(items)-1 && a.iconButton(c, k, "arrow-down", 22, 12, tr("区内下移")) {
						save(store.MoveMenuItem(cfg, item.ID, 1))
					}
					licon(c, "grip-vertical", 12, k.muted.Alpha(0.6))
				})
			})
		}
	})
	sortListEnd(&st.drag, st.seen)
}

// menuPreviewLabel：预览里的一项，文字同真菜单（menuEntry）；more = 带二级菜单，only = 只有某种卡片才出现。空 = 这种卡没有这一项。
func menuPreviewLabel(id string, clip bool) (label string, more bool, only string) {
	switch id {
	case "preview":
		label = tr("预览")
	case "send":
		label = tr("发送到对话")
		if clip {
			label = tr("发送 / 添加")
		}
	case "send-preflight":
		label = tr("检查后发送…")
	case "send-template":
		label, more = tr("用模板发送"), true
	case "copy":
		label = tr("复制原文（不脱敏）")
	case "copy-list":
		label = tr("复制原文为列表（不脱敏）")
	case "vault":
		if !clip {
			label = tr("存进笔记库")
		}
	case "export":
		if !clip {
			label = tr("导出笔记包…")
		}
	case "edit":
		label = tr("编辑")
	case "ocr":
		label, only = tr("识别文字 (OCR)"), tr("图片")
	case "done":
		label = tr("标记完成")
	case "keep":
		label = tr("设为常用 · 发送后保留")
		if clip {
			label = tr("置顶 · 不被清理")
		}
	case "blur":
		label = tr("模糊内容")
	case "rename":
		label = tr("重命名…")
	case "tags":
		label, more = tr("标签"), true
	case "to-task":
		label = tr("转为任务")
	case "ai-to-task":
		label = tr("AI 转任务")
	case "ai-title":
		label = tr("AI 起标题")
	case "move":
		label, more = tr("移动到"), true
		if clip {
			label = tr("移入笔记分组")
		}
	}
	return label, more, only
}

// menuPreview：一张文字卡片（笔记 / 剪贴）右键会看到什么。固定出现、不能改的项颜色淡一些。
func (a *app) menuPreview(c *ui.Context, k tokens, s settingsTokens, cfg []store.MenuItem) {
	ui.Row(c).AlignItems(ui.Center).Children(func() {
		text(c, trAs("预览", "Preview"), 11, 16, 500, k.muted).Grow(1)
		if v, ok := miniSegmented(c, k, cmpOr(a.menuCard, "note"), [][2]string{{"note", tr("笔记")}, {"clip", tr("剪贴")}}); ok {
			a.menuCard = v
		}
	})
	clip := a.menuCard == "clip"
	parts := store.PartitionMenu(cfg, clip)
	row := func(label string, more bool, only string, fixed bool) {
		col := k.fg
		if fixed {
			col = k.muted
		}
		ui.Row(c).Height(22).Padding(0, 8).Gap(6).AlignItems(ui.Center).Children(func() {
			text(c, label, 12, 16, 400, col).SingleLine().Grow(1).Basis(0)
			if only != "" {
				text(c, only, 10, 14, 400, k.muted).SingleLine()
			}
			if more {
				licon(c, "chevron-right", 11, k.muted)
			}
		})
	}
	sep := func() { ui.Box(c).Height(1).Margin(4, 8).Background(k.fg.Alpha(0.1)) }
	section := func(ids []string) (n int) {
		for _, id := range ids {
			if label, more, only := menuPreviewLabel(id, clip); label != "" {
				row(label, more, only, false)
				n++
			}
		}
		return n
	}
	box := func(key string, fn func()) {
		b := ui.Column(c).Padding(5, 0).Radius(rr(8)).Key(key)
		if !k.th.Etched(b) {
			shade(b.Background(k.window).Border(1, s.cardBorder), k, shadeLift)
		}
		b.Children(fn)
	}
	box("menu-prev", func() {
		if section(parts["send"]) > 0 {
			sep()
		}
		if section(parts["main"]) > 0 {
			sep()
		}
		if len(parts["organize"]) > 0 {
			row(tr("整理"), true, "", true)
		}
		row(tr("转换与导出"), true, "", true)
		if clip {
			row(tr("粘贴为…"), false, "", true)
		}
		sep()
		row(tr("删除"), false, "", true)
		sep()
		row(tr("自定义此菜单…"), false, "", true)
	})
	sub := func(key, title string, ids []string, tail func()) {
		text(c, title, 11, 16, 500, k.muted).Margin(4, 0, 0, 0)
		box(key, func() {
			section(ids)
			if tail != nil {
				tail()
			}
		})
	}
	if len(parts["organize"]) > 0 {
		sub("menu-prev-organize", tr("整理")+" ›", parts["organize"], nil)
	}
	sub("menu-prev-convert", tr("转换与导出")+" ›", parts["convert"], func() { row("AI", true, "", true) })
}
