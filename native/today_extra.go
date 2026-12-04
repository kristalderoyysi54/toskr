package main

import (
	"slices"
	"time"

	"github.com/egoist/mygo/ui"

	"github.com/toskr/native/internal/store"
)

// priorityRank：高 3 · 中 2 · 低 1 · 无 0。
func priorityRank(p string) int { return slices.Index(priorityNames, p) }

// todayCard：今天页顶部卡片的外框（与专注胶囊同款：卡片底 + 浮起）。
func todayCard(c *ui.Context, k tokens, key string, body func()) {
	box := ui.Column(c).Padding(9, 10).Gap(4).Radius(12).Background(k.card).Key(key)
	elevated(box, k, false)
	box.Children(body)
}

// moveTasksTo：批量改到期（清掉已提醒标记），一个 HUD 撤销全部。
func (a *app) moveTasksTo(tasks []store.Task, at time.Time, msg string) {
	before := slices.Clone(tasks)
	for _, t := range tasks {
		if cur, ok := a.taskByID(t.ID); ok {
			cur.DueAt, cur.RemindedAt, cur.EarlyReminded = at, time.Time{}, nil
			_ = a.store.UpdateTask(cur)
		}
	}
	a.showHUDUndo("ok", msg, func() {
		for _, t := range before {
			_ = a.store.UpdateTask(t)
		}
	})
}
