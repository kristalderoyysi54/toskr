package main

import (
	"fmt"
	"slices"
	"strings"

	"github.com/egoist/mygo/ui"

	"github.com/toskr/native/internal/store"
)

// 标签改名、合并、移除：搜索框下标签胶囊的右键菜单，和「全部 N 个」列表。

// tagPop：open = 全部标签列表；edit = 正在改名的标签。从列表里进改名的，改完回到列表。
type tagPop struct {
	open bool
	edit string
	text string
	pick func(string)
}

func (a *app) tagPopBack() {
	if a.tagPop.edit != "" {
		a.tagPop.edit, a.tagPop.text = "", ""
		return
	}
	a.tagPop = tagPop{}
}

// tagUse：每个标签在几张卡上（含剪贴），改名、移除就动这么多张。
func tagUse(ns []store.Note) map[string]int {
	out := map[string]int{}
	for _, n := range ns {
		for _, t := range n.Tags {
			out[t]++
		}
	}
	return out
}

func (a *app) tagMenu(m *ui.Menu, t string) {
	if m.Item(trAs("改名…", "Rename…")).Chosen() {
		a.tagPop.edit, a.tagPop.text = t, t
	}
	m.Separator()
	if m.Item(trn("从 %d 张卡移除", tagUse(a.store.Notes())[t])).Chosen() {
		n, undo := a.store.ReplaceTag(t, "")
		a.reload()
		a.showHUDStep("ok", fmt.Sprintf(trAs("已移除「#%s」 · ", "Removed “#%s” · "), t)+trn("%d 张卡", n), func() { undo(); a.reload() })
	}
}

// mergeInto：改成的名字已经有了（不分大小写），返回那个标签和合并后共几张；只是改大小写不算合并。
func (a *app) mergeInto(old, to string) (string, int) {
	if to == "" || strings.EqualFold(old, to) {
		return "", 0
	}
	ns := a.store.Notes()
	for t := range tagUse(ns) {
		if strings.EqualFold(t, to) {
			n := 0
			for _, x := range ns {
				if slices.Contains(x.Tags, old) || slices.Contains(x.Tags, t) {
					n++
				}
			}
			return t, n
		}
	}
	return "", 0
}

func (a *app) renameTag() {
	old, to := a.tagPop.edit, store.CleanTag(a.tagPop.text)
	if to == "" {
		return
	}
	msg := trAs("已改名为「#%s」 · ", "Renamed to “#%s” · ")
	if t, _ := a.mergeInto(old, to); t != "" {
		to, msg = t, trAs("已合并到「#%s」 · ", "Merged into “#%s” · ")
	}
	a.tagPopBack()
	n, undo := a.store.ReplaceTag(old, to)
	if n == 0 {
		return
	}
	a.reload()
	a.showHUDStep("ok", fmt.Sprintf(msg, to)+trn("%d 张卡", n), func() { undo(); a.reload() })
}

func (a *app) tagPopover(c *ui.Context, k tokens) {
	if !a.tagPop.open && a.tagPop.edit == "" {
		return
	}
	page := a.pageBox(c)
	ui.Overlay(c, func() {
		if ui.Box(c).Absolute().Left(0).Top(0).Right(0).Bottom(0).Key("tag-dim").Clicked() {
			a.tagPop = tagPop{}
			return
		}
		pw := min(float32(280), page.W-24)
		pop := floatSurface(ui.Column(c).Absolute().Left(page.X+(page.W-pw)/2).Top(page.Y+106).Width(pw).Padding(12).Gap(8).Radius(rr(12)).Key("tag-pop"), k)
		if a.tagPop.edit != "" {
			pop.Children(func() { a.tagRename(c, k) })
			return
		}
		use := tagUse(a.store.Notes())
		tags := a.store.AllTags()
		slices.SortStableFunc(tags, func(x, y string) int { return use[y] - use[x] })
		if len(tags) == 0 {
			a.tagPop = tagPop{}
			return
		}
		pop.Children(func() {
			ui.Row(c).Gap(6).AlignItems(ui.Center).Children(func() {
				text(c, trAs("全部标签", "All tags"), 12, 16, 600, k.fg)
				text(c, itoa(len(tags)), 10.5, 15, 400, k.muted).Font(fontMono)
				ui.Box(c).Grow(1)
				kbdHint(c, "Esc", k.muted)
			})
			ui.Scroll(c).MaxHeight(page.H * 0.5).FillWidth().Scrollbars(false).Key("tag-list").Children(func() {
				for _, t := range tags {
					row := ui.Row(c).Height(28).Padding(0, 4, 0, 8).Gap(6).Radius(rr(7)).AlignItems(ui.Center).Key("tag-row-" + t).Role(ui.RoleButton).Label(trAs("只看 #", "Show #") + t)
					if row.Hovered() {
						row.Background(k.track)
					}
					row.ContextMenu(func(m *ui.Menu) { a.tagMenu(m, t) })
					row.Children(func() {
						text(c, "#"+t, 12, 16, 500, k.fg).SingleLine().Grow(1).Basis(0)
						text(c, itoa(use[t]), 10.5, 15, 400, k.muted).Font(fontMono)
						ghostIconButton(c, k, "more", "ellipsis", trAs("改名或移除", "Rename or remove"), 20, 12, false, true).Menu(func(m *ui.Menu) { a.tagMenu(m, t) })
					})
					if row.Clicked() {
						pick := a.tagPop.pick
						a.tagPop = tagPop{}
						if pick != nil {
							pick(t)
						}
					}
				}
			})
		})
	})
}

// tagRename：改名框。写了已有的名字就先说明会合并、共几张。
func (a *app) tagRename(c *ui.Context, k tokens) {
	old := a.tagPop.edit
	ui.Row(c).Gap(6).AlignItems(ui.Center).Children(func() {
		text(c, fmt.Sprintf(trAs("给「#%s」改名", "Rename “#%s”"), old), 12, 16, 600, k.fg).SingleLine().Shrink(1)
		ui.Box(c).Grow(1)
		kbdHint(c, "Esc", k.muted)
	})
	ui.Row(c).Height(30).Padding(0, 10).Gap(4).Radius(rr(8)).AlignItems(ui.Center).Background(k.fg.Alpha(0.05)).Children(func() {
		text(c, "#", 12, 16, 500, k.muted)
		in := ui.TextInputBase(c, &a.tagPop.text).Grow(1).Font(fontSans).FontSize(12).FixedLineHeight(16).TextColor(k.fg).Focus()
		in.OnTextKey(func(key ui.TextKey) bool {
			switch key.Key {
			case ui.KeyEnter:
				a.renameTag()
			case ui.KeyEscape:
				a.tagPopBack()
			default:
				return false
			}
			return true
		})
	})
	to := store.CleanTag(a.tagPop.text)
	label, note := trAs("改名", "Rename"), trn("%d 张卡", tagUse(a.store.Notes())[old])
	if t, n := a.mergeInto(old, to); t != "" {
		label, note = trAs("合并", "Merge"), fmt.Sprintf(trAs("合并到「#%s」，共 ", "Merges into “#%s”, "), t)+trn("%d 张卡", n)
	}
	text(c, note, 11, 16, 400, k.muted).SingleLine()
	ui.Column(c).FillWidth().Children(func() {
		if primaryButton(c, k, "tag-ok", label) {
			a.renameTag()
		}
	})
}
