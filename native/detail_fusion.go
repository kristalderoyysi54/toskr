package main

import (
	"slices"
	"strings"

	"github.com/egoist/mygo/ui"
	"github.com/toskr/native/internal/store"
)

// 按已保存的规则计数，重复插入同一篇仅计一次。未启用和其他应用的规则也会随正文更新。
func (a *app) detailRules(n store.Note) []store.FusionRule {
	if a.detail.virt != nil || n.ID == "" || !fuseVariableNoteOK(n) || a.sectionBlurred(n.Section) {
		return nil
	}
	var rules []store.FusionRule
	for _, r := range a.store.Settings().FusionRules {
		switch {
		case fuseUsesNote(r):
			if r.Note != n.ID {
				continue
			}
		case (r.Kind == fuseArea || r.Kind == fuseTerm) && fuseTakesText(r.Action):
			if r.Digest != "" || len(r.Rows) != 0 {
				continue
			}
			if r.Note == n.ID && strings.Contains(r.Param, fuseNoteToken) {
				break
			}
			i := slices.Index(r.NoteIDs, n.ID)
			if i < 0 || !strings.Contains(r.Param, fuseNoteKey(i)) {
				continue
			}
		default:
			continue
		}
		rules = append(rules, r)
	}
	return rules
}

func detailRuleWidth(c *ui.Context, count int) float32 {
	return 30 + textW(c, itoa(count), 11, 550)
}

func (a *app) detailRuleChip(c *ui.Context, k tokens, n store.Note, rules []store.FusionRule) {
	d := a.detail
	if len(rules) == 0 {
		d.refsOpen = false
		return
	}
	label := trAs("引用此笔记的规则", "Rules using this note")
	b := ui.Row(c).Width(detailRuleWidth(c, len(rules))).Height(20).Gap(3).Radius(rr(9)).Justify(ui.Center).AlignItems(ui.Center).Shrink(0).Key("detail-refs").Role(ui.RoleButton).Label(label)
	tipOf(c, b, label)
	col := fuseBlue(k)
	b.Background(col.Alpha(.09))
	if d.refsOpen || b.Hovered() {
		b.Background(col.Alpha(.16))
	}
	b.Children(func() {
		licon(c, "link-2", 13, col)
		text(c, itoa(len(rules)), 11, 16, 550, col).NoWrap()
	})
	if b.Clicked() {
		d.refsOpen = !d.refsOpen
	}
	popoverOf(c, b, "detail-refs-"+n.ID, &d.refsOpen, func() {
		w, h := c.Size()
		ui.Column(c).Width(min(w-48, 282)).Gap(7).Padding(3).Children(func() {
			text(c, label, 13, 18, 600, k.fg)
			ui.Scroll(c).MaxHeight(min(274, h*0.58)).FillWidth().Scrollbars(false).Children(func() {
				for _, r := range rules {
					ui.Column(c).FillWidth().Gap(3).Padding(7, 0).BorderWidth(1, 0, 0, 0).BorderColor(k.fg.Alpha(.09)).Children(func() {
						ui.Row(c).Gap(6).AlignItems(ui.Center).Children(func() {
							if img := a.appIcon(r.Bundle); img != nil {
								ui.Image(c, img).Size(16, 16)
							} else {
								licon(c, "app-window", 14, k.muted)
							}
							text(c, a.appName(r.Bundle), 12, 17, 550, k.fg).SingleLine().Shrink(1)
							if num := a.fuseAreaNumber(r); num != "" {
								text(c, "#"+num, 11, 16, 450, k.muted).NoWrap()
							}
							ui.Box(c).Grow(1)
							action := fuseEventLabel(r.Action)
							if fuseUsesNote(r) {
								action = trAs("指定行", "Selected lines")
							}
							text(c, action, 11, 16, 500, col).NoWrap()
						})
						condition := fuseCondition(r)
						tipOf(c, text(c, condition, 12, 17, 400, k.muted).SingleLine(), condition)
					})
				}
			})
		})
	})
}
