package main

import (
	"fmt"
	"slices"
	"time"

	"github.com/egoist/mygo/ui"

	"github.com/toskr/native/internal/store"
)

// 任务页键盘（同 Tauri App.tsx onKeyDown 的 tasks 分支）：↑↓ 在可见任务间移动焦点；Space / x 切完成（二态，
// 与点状态圈的三态循环是刻意差异）；Enter 展开编辑；⌘⌫ 删除（可撤销）并把焦点挪到相邻任务。

// taskNavIDs：与列表同序的可见任务（折叠的分组 / 智能区不算）。
func (a *app) taskNavIDs(now time.Time) []string {
	var ids []string
	add := func(ts []store.Task) {
		for _, t := range ts {
			ids = append(ids, t.ID)
		}
	}
	if a.taskFiltering() {
		add(filterTasks(a.tasks, a.taskFilter, now))
		return ids
	}
	b := bucketTasks(a.listTasks(), a.store.TaskSections(), now)
	if a.bandOpen["overdue"] {
		add(b.overdue)
	}
	if a.bandOpen["stale"] {
		add(b.stale)
	}
	if a.bandOpen["spark"] {
		add(b.sparks)
	}
	if a.taskViewMode() != "" {
		add(a.taskViewOrder(b, now))
	} else {
		for _, g := range b.groups {
			if !g.sec.Collapsed {
				add(g.tasks)
			}
		}
	}
	if a.bandOpen["done"] {
		add(b.done)
	}
	return ids
}

func (a *app) taskKeys(c *ui.Context) {
	if a.triage != nil { // 逐条处理中：数字键 / S / Esc 归它
		a.triageKeys(c)
		return
	}
	if !a.hbar() { // 横栏只有一条卡串，没有子页
		if c.Shortcut(ui.Cmd, ui.KeyBracketLeft) {
			a.taskSubStep(-1)
			return
		}
		if c.Shortcut(ui.Cmd, ui.KeyBracketRight) {
			a.taskSubStep(1)
			return
		}
	}
	if a.taskSub == 2 {
		a.billKeys(c)
		return
	}
	if a.taskSub == 0 && a.hbar() || a.taskOpen != "" || a.taskSecRename != "" || a.taskAIDraft != nil || a.taskQuickFocused {
		return
	}
	ids := a.taskNavIDs(a.now())
	if a.taskSub == 0 {
		ids = a.todayNavIDs(a.now())
	}
	idx := -1
	for i, id := range ids {
		if id == a.taskFocus {
			idx = i
		}
	}
	if len(ids) == 0 {
		return
	}
	if a.taskSub == 1 && c.Shortcut(ui.Cmd, ui.KeyA) { // 全选可见任务（B4）
		for _, id := range ids {
			a.taskChosen[id] = true
		}
	}
	if c.Shortcut(0, ui.KeyDown) {
		a.taskFocus = ids[min(idx+1, len(ids)-1)]
		a.navTo = a.taskFocus
	}
	if c.Shortcut(0, ui.KeyUp) {
		a.taskFocus = ids[max(idx-1, 0)]
		a.navTo = a.taskFocus
	}
	t, ok := a.taskByID(a.taskFocus) // 刚完成的任务可能已收进折叠的「已完成」，焦点仍在它上（同 Tauri focusedId）
	if !ok {
		return
	}
	if c.Shortcut(0, ui.KeySpace) || c.Shortcut(0, ui.KeyX) {
		if t.Status == "done" {
			a.setTaskStatus(t, "todo")
		} else {
			a.setTaskStatus(t, "done")
		}
	}
	if c.Shortcut(0, ui.KeyEnter) {
		a.openTaskEdit(t)
	}
	a.taskQuickKeys(c, t)
	if c.Shortcut(ui.Cmd, ui.KeyBackspace) {
		next := ""
		if idx+1 < len(ids) {
			next = ids[idx+1]
		} else if idx > 0 {
			next = ids[idx-1]
		}
		if removed, pos, ok := a.store.DeleteTask(t.ID); ok {
			a.showHUDStep("ok", tr("已删除 1 个任务"), func() { _ = a.store.RestoreTask(removed, pos) })
		}
		a.taskFocus = next
	}
}

// taskQuickKeys（D5）：焦点任务上 t / m / w 改到期（可撤销），1–4 设优先级，g 移到下一个分组。
func (a *app) taskQuickKeys(c *ui.Context, t store.Task) {
	now := a.now()
	base := dayStart(now).Add(9 * time.Hour)
	for _, o := range []struct {
		key   ui.Key
		label string
		at    time.Time
	}{{ui.KeyT, "今天", todayDefaultDue(now)}, {ui.KeyM, "明天", base.AddDate(0, 0, 1)}, {ui.KeyW, "下周一", nextMonday(base)}} {
		if c.Shortcut(0, o.key) {
			a.moveTasksTo([]store.Task{t}, o.at, fmt.Sprintf(tr("已改到%s %s"), tr(o.label), clockText(o.at, "15:04")))
		}
	}
	for i, key := range []ui.Key{ui.Key1, ui.Key2, ui.Key3, ui.Key4} {
		if c.Shortcut(0, key) {
			t.Priority = []string{"high", "mid", "low", "none"}[i]
			_ = a.store.UpdateTask(t)
		}
	}
	if c.Shortcut(0, ui.KeyG) {
		secs := a.store.TaskSections()
		if len(secs) < 2 {
			return
		}
		cur := slices.IndexFunc(secs, func(s store.Section) bool { return s.ID == cmpOr(t.Section, store.TaskInbox) })
		next := secs[(cur+1)%len(secs)]
		before := t
		t.Section = next.ID
		_ = a.store.UpdateTask(t)
		a.showHUDStep("ok", fmt.Sprintf(tr("已移到「%s」"), sectionTitle(next)), func() { _ = a.store.UpdateTask(before) })
	}
}

func init() {
	for k, v := range map[string]string{
		"已改到%s %s": "Moved to %s %s", "已移到「%s」": "Moved to “%s”",
		"任务：到期改到今天 / 明天 / 下周一": "Tasks: due today / tomorrow / next Monday", "任务：优先级 高 / 中 / 低 / 无": "Tasks: priority high / medium / low / none",
		"任务：移到下一个分组": "Tasks: move to next group",
	} {
		if _, ok := en[k]; !ok {
			en[k] = v
		}
	}
}
