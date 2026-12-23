package main

import (
	"fmt"
	"time"

	"github.com/egoist/mygo/ui"

	"github.com/toskr/native/internal/store"
)

// 最近删除：☰ 菜单和 ⌘K 打开的浮层。每行写标题、原分组和还剩几天，能恢复或立即清除。

func trashDays(n store.Note, now time.Time) int {
	left := n.DeletedAt.Add(store.TrashKeep).Sub(now)
	return max(1, int((left+24*time.Hour-1)/(24*time.Hour)))
}

func (a *app) untrash(id string) {
	n, ok := a.store.Untrash(id)
	if !ok {
		return
	}
	a.reload()
	a.showHUDStep("ok", fmt.Sprintf(trAs("已恢复到「%s」", "Restored to “%s”"), a.sectionName(n.Section)), func() {
		if r, _, ok := a.store.Delete(id); ok {
			a.store.Trash([]store.Note{r}, a.now())
		}
		a.reload()
	})
}

func (a *app) purgeTrash(ids []string) {
	pfGo(func() {
		if !trashAsk(len(ids)) {
			return
		}
		a.onMain(func() {
			n := a.store.PurgeTrash(ids, a.now())
			a.showHUD("ok", trn("已清除 %d 张", n))
		})
	})
}

var trashAsk = func(n int) bool { // 测试替换
	return confirmAsk(confirmSpec{icon: "trash-2", danger: true, title: trn("立即清除 %d 张卡片？", n),
		body: trAs("清除后不能恢复。", "This can't be undone."),
		note: trAs("之前自动存的恢复点里可能还有，会随旧恢复点一起删掉。", "Earlier recovery points may still contain them until those are removed."), ok: trAs("立即清除", "Delete Now")})
}

func (a *app) trashPopover(c *ui.Context, k tokens) {
	if !a.trashOpen {
		return
	}
	if a.page != pageNotes {
		a.trashOpen = false
		return
	}
	page, notes := a.pageBox(c), a.store.Trashed()
	ui.Overlay(c, func() {
		if ui.Box(c).Absolute().Left(0).Top(0).Right(0).Bottom(0).Key("trash-dim").Clicked() {
			a.trashOpen = false
			return
		}
		pw := min(float32(340), page.W-24)
		pop := floatSurface(ui.Column(c).Absolute().Left(page.X+(page.W-pw)/2).Top(page.Y+50).Width(pw).Padding(12).Gap(8).Radius(rr(12)).Key("trash-pop"), k)
		pop.Children(func() {
			ui.Row(c).Gap(6).AlignItems(ui.Center).Children(func() {
				text(c, trAs("最近删除", "Recently Deleted"), 12, 16, 600, k.fg)
				text(c, itoa(len(notes)), 10.5, 15, 400, k.muted).Font(fontMono)
				ui.Box(c).Grow(1)
				kbdHint(c, "Esc", k.muted)
			})
			if len(notes) == 0 {
				ui.Column(c).FillWidth().Padding(18, 0).Gap(6).AlignItems(ui.Center).Children(func() {
					licon(c, "trash-2", 20, k.muted)
					text(c, trAs("删掉的笔记会在这里留 7 天", "Deleted notes stay here for 7 days"), 11.5, 16, 400, k.muted)
				})
				return
			}
			ui.Scroll(c).MaxHeight(page.H * 0.55).FillWidth().Scrollbars(false).Key("trash-list").Children(func() {
				for _, n := range notes {
					row := ui.Row(c).Padding(6, 4, 6, 8).Gap(6).Radius(rr(7)).AlignItems(ui.Center).Key("trash-row-" + n.ID)
					if row.Hovered() {
						row.Background(k.track)
					}
					row.Children(func() {
						ui.Column(c).Grow(1).Basis(0).Children(func() {
							text(c, shownTitle(a.withBlur(n)), 12, 16, 500, k.fg).SingleLine()
							text(c, a.trashGroup(n)+" · "+trn("剩 %d 天", trashDays(n, a.now())), 10.5, 15, 400, k.muted).SingleLine()
						})
						if reviewBtn(c, k, "back", trAs("恢复", "Restore")) {
							a.untrash(n.ID)
						}
						if ghostIconButton(c, k, "purge", "trash-2", trAs("立即清除", "Delete now"), 24, 13, true, true).Clicked() {
							a.purgeTrash([]string{n.ID})
						}
					})
				}
			})
			ui.Row(c).FillWidth().AlignItems(ui.Center).Children(func() {
				text(c, trAs("不含剪贴记录和秘文", "Clips and secrets aren't kept"), 10.5, 15, 400, k.muted).SingleLine()
				ui.Box(c).Grow(1)
				if reviewLink(c, k, "trash-all", trAs("全部清除", "Delete All Now")) {
					ids := make([]string, len(notes))
					for i, n := range notes {
						ids[i] = n.ID
					}
					a.purgeTrash(ids)
				}
			})
		})
	})
}

// trashGroup：原分组的名字；分组已经删了就写会恢复到的收件箱。
func (a *app) trashGroup(n store.Note) string {
	for _, s := range a.store.Sections() {
		if s.ID == n.Section {
			return sectionName(s)
		}
	}
	return a.sectionName(store.SectionInbox)
}

func init() {
	for k, v := range map[string]string{
		"剩 %d 天":       "%d {day|days} left",
		"已清除 %d 张":     "Deleted %d {card|cards} for good",
		"立即清除 %d 张卡片？": "Delete %d {card|cards} now?",
	} {
		if _, ok := en[k]; !ok {
			en[k] = v
		}
	}
}
