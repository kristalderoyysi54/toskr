package main

import (
	"fmt"
	"os/exec"
	"slices"
	"strings"
	"time"

	"github.com/egoist/mygo/ui"

	"github.com/toskr/native/internal/store"
)

// 任务多选与批量操作（tasks/reminder-redesign B4）：任务页里 ⌘ / ⇧ 点击多选（有选中时单击也是勾选），⌘A 全选可见任务，Esc 清空；
// 选中时批量条整行接管速记框：改到期 · 移到 · 完成 · 删除，每次一个 HUD 撤销整批。

// taskChooseClick：任务行的点击是否被多选吃掉（任务子页、带 ⌘ / ⇧ 或已有选中）。
func (a *app) taskChooseClick(id string, mods ui.Modifiers) bool {
	if a.taskSub != 1 {
		return false
	}
	switch {
	case mods&ui.Shift != 0 && a.taskAnchor != "":
		ids := a.taskNavIDs(a.now())
		i, j := slices.Index(ids, a.taskAnchor), slices.Index(ids, id)
		if i < 0 || j < 0 {
			a.toggleTaskChosen(id)
			return true
		}
		for _, x := range ids[min(i, j) : max(i, j)+1] {
			a.taskChosen[x] = true
		}
		return true
	case mods&(ui.Cmd|ui.Shift) != 0 || len(a.taskChosen) > 0:
		a.toggleTaskChosen(id)
		return true
	}
	return false
}

func (a *app) toggleTaskChosen(id string) {
	if a.taskChosen[id] {
		delete(a.taskChosen, id)
	} else {
		a.taskChosen[id] = true
	}
	a.taskAnchor = id
}

func (a *app) clearTaskChosen() {
	clear(a.taskChosen)
	a.taskAnchor = ""
}

// chosenTasks：仍存在的选中任务（按列表顺序）。
func (a *app) chosenTasks() []store.Task {
	var out []store.Task
	for _, t := range a.tasks {
		if a.taskChosen[t.ID] {
			out = append(out, t)
		}
	}
	return out
}

// taskBulkBar：速记框位置的批量条——已选数 → 改到期 / 移到（菜单）· 完成 · 删除 · 清空。
// taskBarSwap：任务页多选时批量条与速记框占同一位置，一个淡出、一个淡入（120ms）。
var taskBarSwap = ui.ElementTransition{Animation: &tweenMenu, Enter: &ui.Motion{}, Exit: &ui.Motion{}}

func (a *app) taskBulkBar(c *ui.Context, k tokens) {
	s := stok(c)
	sel := a.chosenTasks()
	if len(sel) == 0 {
		a.clearTaskChosen()
		return
	}
	bar := ui.Row(c).Height(36).Margin(0, 12).Padding(0, 6, 0, 10).Gap(2).Radius(rr(14)).Background(s.primary.Alpha(0.1)).Border(1, s.primary.Alpha(0.35)).
		AlignItems(ui.Center).Key("task-bulk").Transition(taskBarSwap)
	bar.Children(func() {
		text(c, fmt.Sprintf(tr("已选 %d 个"), len(sel)), 12, 17, 600, s.primary).Grow(1).SingleLine()
		menuLink := func(key, label string, build func(m *ui.Menu)) {
			b := ui.Row(c).Height(22).Padding(0, 6).Gap(2).Radius(rr(6)).AlignItems(ui.Center).Key(key).Role(ui.RoleButton).Label(label)
			col := hoverLink(b, k)
			b.Children(func() {
				text(c, label, 11, 16, 500, col)
				licon(c, "chevron-down", 10, col)
			})
			b.Menu(build)
		}
		menuLink("bulk-due", tr("改到期"), func(m *ui.Menu) {
			now := a.now()
			base := dayStart(now).Add(9 * time.Hour)
			for _, o := range []struct {
				label string
				at    time.Time
			}{{"今天", todayDefaultDue(now)}, {"明天 9:00", base.AddDate(0, 0, 1)}, {"下周一 9:00", nextMonday(base)}} {
				if m.Item(tr(o.label)).Chosen() {
					a.moveTasksTo(sel, o.at, trn("已把 %d 个任务改到%s", len(sel), tr(o.label)))
					a.clearTaskChosen()
				}
			}
			m.Separator()
			if m.Item(tr("清除到期时间")).Chosen() {
				a.moveTasksTo(sel, time.Time{}, trn("已清除 %d 个任务的到期时间", len(sel)))
				a.clearTaskChosen()
			}
		})
		if secs := a.store.TaskSections(); len(secs) > 1 {
			menuLink("bulk-move", tr("移到"), func(m *ui.Menu) {
				for _, sec := range secs {
					if m.Item(sectionTitle(sec)).Chosen() {
						a.bulkUpdate(sel, trn("已把 %d 个任务移到「%s」", len(sel), sectionTitle(sec)), func(t *store.Task) { t.Section = sec.ID })
						a.clearTaskChosen()
					}
				}
			})
		}
		if reviewLink(c, k, "bulk-done", tr("完成")) {
			a.bulkComplete(sel)
			a.clearTaskChosen()
		}
		if reviewLink(c, k, "bulk-del", tr("删除")) {
			a.bulkDelete(sel)
			a.clearTaskChosen()
		}
		if ghostIconButton(c, k, "bulk-clear", "x", tr("取消选择（Esc）"), 20, 12, false, true).Clicked() {
			a.clearTaskChosen()
		}
	})
}

func (a *app) bulkUpdate(sel []store.Task, msg string, fn func(t *store.Task)) {
	before := slices.Clone(sel)
	for _, t := range sel {
		if cur, ok := a.taskByID(t.ID); ok {
			fn(&cur)
			_ = a.store.UpdateTask(cur)
		}
	}
	a.showHUDUndo("ok", msg, func() {
		for _, t := range before {
			_ = a.store.UpdateTask(t)
		}
	})
}

// bulkComplete：逐个完成（重复任务照常生成下一期）；撤销恢复原状并删掉新生成的下一期。
func (a *app) bulkComplete(sel []store.Task) {
	var before []store.Task
	var spawned []string
	for _, t := range sel {
		if t.Status == "done" {
			continue
		}
		before = append(before, t)
		if next, ok := a.store.CompleteTask(t.ID, true, a.now()); ok {
			spawned = append(spawned, next.ID)
		}
	}
	if len(before) == 0 {
		return
	}
	a.showHUDStep("ok", trn("已完成 %d 个任务", len(before)), func() {
		for _, id := range spawned {
			a.store.DeleteTask(id)
		}
		for _, t := range before {
			_ = a.store.UpdateTask(t)
		}
	})
}

func (a *app) bulkDelete(sel []store.Task) {
	type gone struct {
		t   store.Task
		pos int
	}
	var removed []gone
	for _, t := range sel {
		if r, pos, ok := a.store.DeleteTask(t.ID); ok {
			removed = append(removed, gone{r, pos})
		}
	}
	a.showHUDStep("ok", trn("已删除 %d 个任务", len(removed)), func() {
		for i := len(removed) - 1; i >= 0; i-- {
			_ = a.store.RestoreTask(removed[i].t, removed[i].pos)
		}
	})
}

func init() {
	for k, v := range map[string]string{
		"已选 %d 个": "%d selected", "改到期": "Due", "移到": "Move", "已把 %d 个任务改到%s": "Moved %d {task|tasks} to %s",
		"已把 %d 个任务移到「%s」": "Moved %d {task|tasks} to “%s”", "来自 %s": "From %s", "来自 %s · 点击定位原会话": "From %s · click to locate the chat",
		"来自 %s · 点击打开原网页": "From %s · click to open the page", "取消选择（Esc）": "Clear selection (Esc)", "已删除 %d 个任务": "Deleted %d {task|tasks}",
	} {
		if _, ok := en[k]; !ok {
			en[k] = v
		}
	}
}

// ---- 任务来源（B6） ----

// taskSource：任务从哪来——消息转来的（Message.LinkedTaskID 反查）或笔记 / 剪贴卡转来的（Task.SourceApp / SourceURL）。
func (a *app) taskSource(t store.Task) (msg store.Message, fromMsg bool, label string) {
	for _, m := range a.messages {
		if m.LinkedTaskID == t.ID {
			return m, true, cmpOr(strings.TrimSpace(m.ConversationName), cmpOr(m.SourceApp, "IM"))
		}
	}
	return store.Message{}, false, t.SourceApp
}

// taskSourceChip：任务行里的来源小标；点了定位原会话（消息）或打开原网页（有链接时）。
func (a *app) taskSourceChip(c *ui.Context, k tokens, t store.Task) {
	m, fromMsg, label := a.taskSource(t)
	if label == "" {
		return
	}
	icon, tip := "app-window", fmt.Sprintf(tr("来自 %s"), label)
	switch {
	case fromMsg:
		icon, tip = "messages-square", fmt.Sprintf(tr("来自 %s · 点击定位原会话"), label)
	case t.SourceURL != "":
		icon, tip = "link-2", fmt.Sprintf(tr("来自 %s · 点击打开原网页"), label)
	}
	b := tipOf(c, ui.Row(c).Height(16).Padding(0, 5, 0, 4).Gap(3).Radius(5).Background(k.track).AlignItems(ui.Center).Shrink(0).Key("tsrc-"+t.ID).Role(ui.RoleButton).Label(tip), tip)
	col := k.muted
	if b.Hovered() {
		col = k.fg
	}
	b.Children(func() {
		licon(c, icon, 10, col)
		text(c, clipRunes(label, 6), 10, 14, 400, col).SingleLine()
	})
	if b.Clicked() {
		switch {
		case fromMsg:
			a.locateMessage(m)
		case strings.HasPrefix(t.SourceURL, "http://") || strings.HasPrefix(t.SourceURL, "https://"):
			_ = exec.Command("/usr/bin/open", t.SourceURL).Start()
		}
	}
}
