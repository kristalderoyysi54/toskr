package main

import (
	"fmt"
	"slices"
	"time"

	"github.com/egoist/mygo/ui"

	"github.com/toskr/native/internal/diag"
)

// 快照抽屉：面板里的一页，列出封存着的现场，点一张恢复（同「窗口组合」页的开关方式，fusion_named.go）。

type sceneView struct {
	editing      string // 正在改名的卡片 ID
	rename, nerr string
}

func init() { en["封存当前现场"] = "Set scene aside" } // 快捷键的名字经 tr 显示

// sceneViewOpen：在面板里打开快照抽屉。会展开面板：在画界面的途中要经 sceneSoon 调。
func (a *app) sceneViewOpen() {
	if a.batch != nil {
		return
	}
	a.fuseNaming, a.shelf.view = nil, &sceneView{}
	a.fuseSetOpen(true)
	diag.Push("现场: 打开抽屉（%d 张）", len(a.sceneCards()))
	if a.panel != nil {
		a.panel.Focus()
		a.panel.Invalidate()
	}
}

func (a *app) sceneDrawer(c *ui.Context, k tokens) {
	v, cards := a.shelf.view, a.sceneCards()
	closeView := false
	if c.Shortcut(0, ui.KeyEscape) {
		if v.editing != "" {
			v.editing = ""
		} else {
			closeView = true
		}
	}
	ui.Column(c).Fill().Padding(14).Gap(10).Key("scene-drawer").Children(func() {
		ui.Row(c).AlignItems(ui.Center).Height(22).Gap(6).DragWindow().Children(func() {
			licon(c, "archive", 16, k.fg)
			text(c, trAs("封存的现场", "Set-aside scenes"), 14, 20, 600, k.fg).Grow(1).Basis(0).SingleLine()
			if reviewLink(c, k, "scene-close", trAs("完成", "Done")) {
				closeView = true
			}
		})
		a.sceneSealButton(c, k)
		switch {
		case len(cards) > 0:
			text(c, fmt.Sprintf(trAs("点一张恢复 · 共 %d 张", "Click one to restore · %d"), len(cards)), 11, 16, 600, k.muted).SingleLine()
			ui.Scroll(c).FillWidth().Grow(1).Basis(0).Scrollbars(false).Children(func() {
				ui.Column(c).FillWidth().Gap(6).Children(func() {
					for _, x := range cards {
						a.sceneRow(c, k, v, x)
					}
				})
			})
		case a.shelf.err != nil || a.shelf.bad:
			sceneNote(c, k, "triangle-alert", trAs("快照读不出来", "Scenes can't be read"), trAs("原文件还留着。详情见「设置 › 诊断」。", "The original file was kept. See Settings › Diagnostics."))
		default:
			sceneNote(c, k, "archive", trAs("还没有封存过", "Nothing set aside yet"), trAs("封存会收起窗口、笔记和钉图，腾出桌面。", "Setting a scene aside puts away its windows, notes and pins."))
		}
	})
	if closeView && a.shelf.view == v {
		a.shelf.view = nil
	}
}

// sceneSealButton：全宽主按钮。没开融合时没有现场可封存：按钮变灰，下面写原因。
func (a *app) sceneSealButton(c *ui.Context, k tokens) {
	label, on := trAs("封存当前现场", "Set scene aside"), a.fuse != nil
	b := ui.Row(c).FillWidth().Height(34).Radius(rr(9)).Center().Gap(6).Shrink(0).Key("scene-seal").Role(ui.RoleButton).Label(label).Disabled(!on).DimDisabled(false)
	ink := k.muted
	if accent := stok(c).primary; on {
		ink = gray(1, 1)
		if b.Hovered() {
			accent = accent.Alpha(.86)
		}
		b.Background(accent)
	} else {
		b.Background(k.track)
	}
	b.Children(func() {
		licon(c, "archive", 13, ink)
		text(c, label, 12, 17, 600, ink).SingleLine()
	})
	if !on {
		text(c, trAs("融合开着时才能封存", "Available while Fusion is on"), 11, 16, 400, k.muted).SingleLine()
	} else if b.Clicked() {
		a.sceneSoon(a.sceneSeal)
	}
}

// sceneNote：没有卡片时的说明。
func sceneNote(c *ui.Context, k tokens, icon, title, hint string) {
	ui.Column(c).FillWidth().Grow(1).Basis(0).Center().Gap(6).Padding(0, 20, 40, 20).Children(func() {
		licon(c, icon, 24, k.muted.Alpha(.7))
		text(c, title, 12, 17, 600, k.fg).SingleLine()
		text(c, hint, 11, 16, 400, k.muted).Wrap().TextAlign(ui.Center)
	})
}

// sceneRow：一张卡片。点色条和名字那块恢复；悬停出改名、删除；改名时名字换成输入框。
func (a *app) sceneRow(c *ui.Context, k tokens, v *sceneView, x *sceneCard) {
	row := ui.Row(c).FillWidth().Height(68).Padding(0, 8).Gap(6).Radius(rr(10)).AlignItems(ui.Center).Key("scene-" + x.ID)
	hot := row.Hovered()
	row.Background(k.track)
	if hot && v.editing != x.ID {
		row.Border(1.5, stok(c).primary)
	} else {
		row.Border(1.5, ui.Transparent)
	}
	if v.editing == x.ID {
		row.Children(func() {
			a.sceneBars(c, x)
			ui.Column(c).Grow(1).Basis(0).Gap(2).Margin(0, 0, 0, 4).Children(func() {
				in := formInput(c, k, &v.rename, x.Name).Label(trAs("现场名称", "Scene name")).Focus()
				if in.Changed() {
					v.nerr = ""
				}
				in.OnTextKey(func(key ui.TextKey) bool {
					if key.Key != ui.KeyEnter {
						return false
					}
					if v.nerr = a.sceneRename(x.ID, key.Text()); v.nerr == "" {
						v.editing = ""
					}
					return true
				})
				if v.nerr != "" {
					tipOf(c, text(c, v.nerr, 10.5, 14, 400, k.danger).SingleLine(), v.nerr)
				}
			})
		})
		return
	}
	row.Children(func() {
		room, _ := c.Size()
		room -= 2*14 + 2*8 + 92 + 10 // 名称能占多宽：去掉抽屉和卡片的内边距、色条、间距
		if hot {
			room -= 2 * (24 + 6)
		}
		hit := ui.Row(c).Grow(1).Basis(0).Height(68).Gap(10).AlignItems(ui.Center).Role(ui.RoleButton).
			Label(fmt.Sprintf(trAs("恢复「%s」", "Restore “%s”"), x.Name)).Focusable()
		hit.Children(func() { a.sceneFace(c, k, x, room) })
		if hit.Clicked() {
			a.sceneSoon(func() { a.sceneOpen(x.ID) })
		}
		if hot {
			if a.iconButton(c, k, "pencil", 24, 13, trAs("改名", "Rename")) {
				v.editing, v.rename, v.nerr = x.ID, x.Name, ""
			}
			if a.iconButton(c, k, "trash-2", 24, 13, trAs("删除现场", "Delete scene")) {
				a.sceneSoon(func() { a.sceneDelete(x.ID) })
			}
		}
	})
}

// sceneFace：卡片的内容——缩样、名称、时间和窗口数、笔记 / 钉图数。抽屉和侧脊浮层共用；room 是名称能占的宽。
func (a *app) sceneFace(c *ui.Context, k tokens, x *sceneCard, room float32) {
	a.sceneBars(c, x)
	ui.Column(c).Grow(1).Basis(0).Gap(1).Children(func() {
		name := text(c, x.Name, 12, 17, 600, k.fg).SingleLine()
		if textW(c, x.Name, 12, 600) > room { // 放得下就不出提示：它会盖住上一张卡片
			tipOf(c, name, x.Name)
		}
		text(c, x.line(a.now()), 11, 15, 400, k.muted).SingleLine()
		if notes, pins := x.notes(), len(x.Pins); notes+pins > 0 {
			ui.Row(c).Gap(8).AlignItems(ui.Center).Margin(1, 0, 0, 0).Children(func() {
				sceneMark(c, k, "notebook-pen", notes)
				sceneMark(c, k, "pin", pins)
			})
		}
	})
}

// line：「14:15 · 3 个窗口」。
func (x *sceneCard) line(now time.Time) string {
	return sceneTime(time.UnixMilli(x.At), now) + " · " + trn("%d 个窗口", len(x.Scene.Set.Members))
}

func sceneMark(c *ui.Context, k tokens, icon string, n int) {
	if n == 0 {
		return
	}
	ui.Row(c).Gap(3).AlignItems(ui.Center).Children(func() {
		licon(c, icon, 10, k.muted)
		text(c, itoa(n), 10.5, 14, 500, k.muted).SingleLine()
	})
}

// sceneBars：现场的缩样。横排里的各扇按比例一条，其余窗口各一窄条；颜色取应用图标，笔记用纸色。
func (a *app) sceneBars(c *ui.Context, x *sceneCard) {
	sc := x.Scene
	idx, shares, _ := sc.Split.panes()
	if len(idx) < 2 || len(shares) != len(idx) || idx[0] == idx[1] {
		idx, shares = []int{sc.Cur}, []float64{1}
	}
	for i := range sc.Wins {
		if !slices.Contains(idx, i) {
			idx, shares = append(idx, i), append(shares, .12)
		}
	}
	ui.Row(c).Size(92, 52).Padding(4).Gap(3).Radius(rr(6)).Background(ui.RGB(34, 38, 47)).Shrink(0).Children(func() {
		for i, w := range idx {
			if w < 0 || w >= len(sc.Wins) {
				continue
			}
			col := ui.RGB(138, 122, 60)
			if sc.Wins[w].Note == "" {
				var ok bool
				if col, ok = a.appIconColor(sc.Wins[w].Bundle); !ok {
					col = ui.RGB(91, 91, 96)
				}
			}
			ui.Box(c).Grow(float32(shares[i])).Basis(0).FillHeight().Radius(2.5).Background(col)
		}
	})
}

// sceneTime：今天只写时刻，昨天、一周内带上哪天，更早写日期。
func sceneTime(t, now time.Time) string {
	clock := clockText(t, "15:04")
	switch {
	case sameDay(t, now):
		return clock
	case sameDay(t, now.AddDate(0, 0, -1)):
		return trAs("昨天 ", "Yesterday ") + clock
	case t.After(now.AddDate(0, 0, -6)):
		return weekdayLabel(int(t.Weekday())) + " " + clock
	}
	return msgTime(t.UnixMilli(), now)
}

// sceneMenu：融合选项菜单里的现场入口。融合中能封存；没开融合时只在有卡片时出现——封存后侧脊不在了，从这里找回来。
func (a *app) sceneMenu(m *ui.Menu) {
	n := len(a.sceneCards())
	if a.fuse != nil {
		it := m.Item(trAs("封存当前现场", "Set scene aside"))
		if acc := a.store.Settings().SceneSaveKey; acc != "" {
			it.Subtitle(keyLabel(acc))
		}
		if it.Chosen() {
			a.sceneSoon(a.sceneSeal)
		}
		if n > 0 { // 直接点一张就换过去，不用先展开面板再开抽屉
			m.Submenu(trAs("切换到现场", "Switch to scene"), a.sceneSwitchMenu).
				Subtitle(trAs("当前现场会先封存", "Sets this scene aside first"))
		}
	}
	it := m.Item(trAs("现场快照…", "Scenes…"))
	if n > 0 {
		it.Subtitle(fmt.Sprintf(trAs("封存着 %d 张", "%d set aside"), n))
	}
	if it.Chosen() {
		a.sceneSoon(a.sceneViewOpen)
	}
}

// sceneSwitchMenu：「切换到现场」子菜单，顺序同抽屉。
func (a *app) sceneSwitchMenu(m *ui.Menu) {
	for _, x := range a.sceneCards() {
		if m.Item(x.Name).ID("scene-" + x.ID).Subtitle(x.line(a.now())).Chosen() {
			a.sceneSoon(func() { a.sceneOpen(x.ID) })
		}
	}
}
