package main

import (
	"errors"
	"fmt"
	"reflect"
	"slices"
	"strings"

	"github.com/egoist/mygo/ui"
	"github.com/toskr/native/internal/store"
)

// 删除只按已保存的关联计算。草稿中的重排、新增和移出都不改变删除范围。
type fuseDeletion struct {
	steps []store.FusionRule
	owned int // 从第一个共用步骤起保留整段
	index int // 当前选中的可单独删除的步骤，-1 表示只能整条删除
	scope int
}

func fuseDeleteScope(saved []store.FusionRule, entry, selected string) *fuseDeletion {
	byID := make(map[string]store.FusionRule, len(saved))
	for _, r := range saved {
		byID[r.ID] = r
	}
	start, ok := byID[entry]
	if !ok || entry == "" {
		return nil
	}
	if start.Kind != fuseArea {
		return &fuseDeletion{steps: []store.FusionRule{start}, owned: 1}
	}
	parents := fuseParents(saved)
	// 从列表单独打开末步时，只有一个上游才能反推所属策略。
	seen := map[string]bool{}
	for len(parents[entry]) == 1 && !seen[entry] {
		seen[entry] = true
		entry = parents[entry][0]
	}
	if len(parents[entry]) > 1 {
		return &fuseDeletion{}
	}
	d := &fuseDeletion{index: -1}
	clear(seen)
	for id := entry; id != ""; {
		if seen[id] {
			d.index = -1
			break
		}
		r, ok := byID[id]
		if !ok || r.Bundle != start.Bundle || r.Kind != fuseArea {
			break
		}
		seen[id] = true
		if len(d.steps) == d.owned && len(parents[id]) <= 1 {
			if id == selected {
				d.index = d.owned
			}
			d.owned++
		}
		d.steps = append(d.steps, r)
		id = r.Next
	}
	if !seen[start.ID] {
		return nil
	}
	return d
}

func (a *app) fuseAskDelete() {
	t := &a.fuse.tools
	t.feedback = ""
	t.deleting = fuseDeleteScope(a.store.Settings().FusionRules, t.editID, t.edit.ID)
	if t.deleting == nil {
		a.showHUD("warn", trAs("规则已变化，请重新打开后确认", "Flow changed. Reopen it to confirm."))
	}
}

func (a *app) fuseDeleteRule(id string) error {
	st := a.store.Settings()
	t := &a.fuse.tools
	remove := map[string]bool{}
	prev, next := "", ""
	if d := t.deleting; d == nil {
		remove[id] = true
	} else {
		current := fuseDeleteScope(st.FusionRules, t.editID, id)
		if current == nil || d.owned == 0 || current.owned != d.owned || current.index != d.index || !reflect.DeepEqual(current.steps, d.steps) {
			return errors.New(trAs("规则已变化，请重新打开后确认", "Flow changed. Reopen it to confirm."))
		}
		if d.scope == 1 {
			remove[id] = true
			if d.index > 0 {
				prev = d.steps[d.index-1].ID
			}
			if d.index+1 < len(d.steps) {
				next = d.steps[d.index+1].ID
			}
		} else {
			for _, r := range d.steps[:d.owned] {
				remove[r.ID] = true
			}
		}
	}
	rules := slices.Clone(st.FusionRules)
	for i, r := range rules {
		if r.ID == prev && prev != "" {
			rules[i].Next = next
		} else if !remove[r.ID] && r.Next != "" && remove[r.Next] {
			return errors.New(trAs("请先解除其他规则对这一步的关联", "Unlink this step from other rules first"))
		}
	}
	st.FusionRules = slices.DeleteFunc(rules, func(r store.FusionRule) bool { return remove[r.ID] })
	if err := a.store.SetSettings(st); err != nil {
		return errors.New(tr("无法保存更改"))
	}
	// 前一步的暂停快照仍指向已删步骤，也要失效。保存失败时不打断监听。
	if prev != "" {
		remove[prev] = true
	}
	for key := range remove {
		t.stopRun(key)
		for _, s := range a.fuse.slots {
			delete(s.pausedRules, key)
		}
	}
	t.clearEditor()
	a.fuseToolsRepaint()
	return nil
}

func (d *fuseDeletion) summary() (string, string) {
	if len(d.steps) == 0 {
		return trAs("请从规则的第一步删除", "Open the first step"), trAs("多条规则共用此步骤，请返回列表选择对应的第一步。", "This step is shared. Return to the list and open the first step of the flow to delete.")
	}
	if len(d.steps) == 1 {
		return tr("删除这条规则？原笔记将保留。"), ""
	}
	label := func(i int) string { return clipRunes(fuseCondition(d.steps[i]), 12) }
	if d.scope == 1 {
		i := d.index
		hint := trAs("下一步将成为首步，保留原笔记。", "The next step becomes the first. Notes stay.")
		if i > 0 {
			hint = trAs("流程将在上一步结束，保留原笔记。", "The flow ends one step earlier. Notes stay.")
			if i+1 < len(d.steps) {
				hint = trAs("删除后连接 ", "New link ") + label(i-1) + " → " + label(i+1)
			}
		}
		return fmt.Sprintf(trAs("仅删除第 %d 步「%s」？", "Delete step %d “%s” only?"), i+1, label(i)), hint
	}
	var names []string
	for i := range d.owned {
		names = append(names, label(i))
	}
	hint := fmt.Sprintf(trAs("删除 %d 步，原笔记将保留。", "Delete %d steps. Notes stay."), d.owned)
	if d.owned < len(d.steps) {
		hint = fmt.Sprintf(trAs("删除 %d 步，共用步骤和笔记将保留。", "Delete %d steps. Shared steps and notes stay."), d.owned)
	}
	return strings.Join(names, " → "), hint
}

func (a *app) fuseDeleteConfirm(c *ui.Context, k tokens) {
	t := &a.fuse.tools
	d := t.deleting
	todayCard(c, k, "delete", func() {
		if len(d.steps) > 1 {
			ui.Row(c).FillWidth().Gap(6).AlignItems(ui.Center).Children(func() {
				licon(c, "trash-2", 14, k.danger)
				if d.owned > 1 && d.index >= 0 {
					text(c, trAs("删除范围", "Delete"), 12, 18, 600, k.fg).Grow(1).SingleLine()
					segmented(c, k, &d.scope, trAs("整条规则", "Entire flow"), trAs("仅此步骤", "This step"))
				} else {
					text(c, trAs("删除整条规则？", "Delete entire flow?"), 12, 18, 600, k.fg)
				}
			})
		}
		title, hint := d.summary()
		tipOf(c, text(c, title, 12, 18, 550, k.fg).SingleLine(), title)
		if hint != "" {
			text(c, hint, 11, 16, 400, k.muted).Wrap()
		}
		ui.Row(c).FillWidth().AlignItems(ui.Center).Gap(10).Children(func() {
			if button(c, stok(c), tr("取消")) {
				t.deleting = nil
			}
			ui.Box(c).Grow(1)
			if len(d.steps) == 0 {
				if button(c, stok(c), trAs("返回列表", "Back to list")) {
					t.clearEditor()
				}
			} else if button(c, stok(c), tr("确认删除")) {
				if err := a.fuseDeleteRule(t.edit.ID); err != nil {
					a.showHUD("warn", err.Error())
				}
			}
		})
	})
}
