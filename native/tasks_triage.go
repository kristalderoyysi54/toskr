package main

import (
	"fmt"
	"slices"
	"time"

	"github.com/egoist/mygo/ui"

	"github.com/toskr/native/internal/store"
)

// 逐条处理（tasks/reminder-redesign B1）：积压的任务一次只看一条，按 1–5 决定去向，Esc 结束；
// 每一步立即生效，结束时一个 HUD 撤销整批。入口：已到期 / 往日未完成区头「逐条处理」、晚间收尾卡「逐条决定」。

type triageState struct {
	ids  []string
	i    int
	done int
	undo []func()
}

// triageThreshold：积压到几条时区头出「逐条处理」。
const triageThreshold = 3

var triageChoices = []struct{ key, label, icon string }{{"today", "今天", "clock-3"}, {"tomorrow", "明天", "arrow-right"}, {"week", "下周一", "calendar-days"},
	{"none", "不设期限", "calendar-off"}, {"delete", "删除", "trash-2"}, {"done", "已完成", "circle-check"}}

func (a *app) startTriage(ids []string) {
	if len(ids) == 0 {
		return
	}
	a.triage = &triageState{ids: slices.Clone(ids)}
	a.triageSkipGone()
}

// triageSkipGone：跳过已删除 / 已完成的（列表在处理期间可能被别处改过）。
func (a *app) triageSkipGone() {
	st := a.triage
	for st != nil && st.i < len(st.ids) {
		if t, ok := a.taskByID(st.ids[st.i]); ok && t.Status != "done" {
			return
		}
		st.i++
	}
	a.endTriage()
}

func (a *app) endTriage() {
	st := a.triage
	if st == nil {
		return
	}
	a.triage = nil
	if st.done == 0 {
		return
	}
	undo := st.undo
	a.showHUDUndo("ok", trn("已处理 %d 个任务", st.done), func() {
		for i := len(undo) - 1; i >= 0; i-- {
			undo[i]()
		}
	})
}

// triageApply：对当前任务执行一种去向并前进；skip 只前进。
func (a *app) triageApply(choice string) {
	st := a.triage
	if st == nil || st.i >= len(st.ids) {
		return
	}
	t, ok := a.taskByID(st.ids[st.i])
	if ok && choice != "skip" {
		now := a.now()
		base := dayStart(now).Add(9 * time.Hour)
		before := t
		switch choice {
		case "delete":
			if removed, pos, ok := a.store.DeleteTask(t.ID); ok {
				st.undo = append(st.undo, func() { _ = a.store.RestoreTask(removed, pos) })
			}
		case "done": // 已经做了 / 灵感归档
			next, spawned := a.store.CompleteTask(t.ID, true, now)
			st.undo = append(st.undo, func() {
				if spawned {
					a.store.DeleteTask(next.ID)
				}
				_ = a.store.UpdateTask(before)
			})
		default:
			switch choice {
			case "today":
				t.DueAt = todayDefaultDue(now)
			case "tomorrow":
				t.DueAt = base.AddDate(0, 0, 1)
			case "week":
				t.DueAt = nextMonday(base)
			case "none":
				t.DueAt = time.Time{}
			}
			t.RemindedAt, t.EarlyReminded, t.Spark = time.Time{}, nil, false // 灵感定了日子（或不设期限）就转为待办
			_ = a.store.UpdateTask(t)
			st.undo = append(st.undo, func() { _ = a.store.UpdateTask(before) })
		}
		st.done++
	}
	st.i++
	a.triageSkipGone()
}

func (a *app) triageKeys(c *ui.Context) {
	for i, k := range []ui.Key{ui.Key1, ui.Key2, ui.Key3, ui.Key4, ui.Key5, ui.Key6} {
		if c.Shortcut(0, k) {
			a.triageApply(triageChoices[i].key)
			return
		}
	}
	if c.Shortcut(0, ui.KeyS) {
		a.triageApply("skip")
	}
}

// triageView：一张卡——进度 → 任务 → 五个去向（数字键帽）→ 跳过 / 结束。
func (a *app) triageView(c *ui.Context, k tokens, now time.Time) {
	st := a.triage
	t, ok := a.taskByID(st.ids[min(st.i, len(st.ids)-1)])
	if !ok {
		return
	}
	s := stok(c)
	todayCard(c, k, "triage", func() {
		ui.Row(c).Gap(6).AlignItems(ui.Center).Children(func() {
			text(c, tr("逐条处理"), 10, 14, 600, k.muted)
			text(c, fmt.Sprintf("%d / %d", st.i+1, len(st.ids)), 10, 14, 400, k.muted).FontFeatures("tnum")
			ui.Spacer(c)
			if reviewLink(c, k, "triage-end", tr("结束")) {
				a.endTriage()
			}
		})
		ui.Box(c).Height(2).Radius(1).Background(k.fg.Alpha(0.08)).Children(func() {
			ui.Box(c).Absolute().Left(0).Top(0).Bottom(0).WidthPercent(float32(st.i) / float32(len(st.ids)) * 100).Radius(1).Background(s.primary)
		})
		text(c, t.Text, 14, 20, 600, k.fg).Wrap().Margin(4, 0, 0, 0)
		meta := tr("无到期")
		if !t.DueAt.IsZero() {
			meta = dueBadge(t.DueAt, now)
			if !t.DueAt.After(now) {
				meta = tr("逾期 ") + meta
			}
		}
		text(c, meta, 10, 14, 400, k.muted)
		ui.Column(c).Margin(6, 0, 0, 0).Gap(6).Children(func() { // 2 × 3：图标 + 去向，右上角是数字键
			for row := range 2 {
				ui.Row(c).Gap(6).Children(func() {
					for i := row * 3; i < row*3+3; i++ {
						if a.triageCell(c, k, i) {
							a.triageApply(triageChoices[i].key)
						}
					}
				})
			}
		})
		ui.Row(c).Gap(6).AlignItems(ui.Center).Children(func() {
			text(c, tr("按 1–6 选择 · S 跳过 · Esc 结束"), 10, 14, 400, k.muted.Alpha(0.8)).Grow(1)
			if reviewLink(c, k, "triage-skip", tr("跳过")) {
				a.triageApply("skip")
			}
		})
	})
}

func (a *app) triageCell(c *ui.Context, k tokens, i int) bool {
	ch := triageChoices[i]
	b := ui.Column(c).Grow(1).Basis(0).Height(50).Gap(4).Radius(rr(8)).Border(1, k.inputBorder).Justify(ui.Center).AlignItems(ui.Center).
		Key("tri-" + ch.key).Role(ui.RoleButton).Label(tr(ch.label))
	k.th.OptionChip(b)
	if b.Hovered() {
		b.Background(k.track)
	}
	b.AnimatePose(ui.Pose{Scale: pressScale(b.Pressed(), 0.96)}, tweenControl)
	col := k.muted
	switch ch.key {
	case "delete":
		col = k.danger
	case "done":
		col = k.ok
	}
	b.Children(func() {
		text(c, itoa(i+1), 9, 12, 500, k.muted.Alpha(0.8)).Absolute().Top(3).Right(6).PassThrough()
		licon(c, ch.icon, 16, col)
		text(c, tr(ch.label), 11, 15, 500, k.fg).SingleLine()
	})
	return b.Clicked()
}

// triageLink：区头「逐条处理」入口（≥ atLeast 条才出）。
func (a *app) triageLink(c *ui.Context, k tokens, key string, tasks []store.Task, atLeast int) {
	if len(tasks) < atLeast || len(tasks) == 0 {
		return
	}
	b := ui.Row(c).Height(14).Padding(0, 4).Radius(rr(6)).AlignItems(ui.Center).Key("tri-open-" + key).Role(ui.RoleButton).Label(tr("逐条处理"))
	col := hoverLink(b, k)
	b.Children(func() { text(c, tr("逐条处理"), 10, 14, 400, col) })
	if b.Clicked() {
		ids := make([]string, len(tasks))
		for i, t := range tasks {
			ids[i] = t.ID
		}
		a.startTriage(ids)
	}
}

func init() {
	lucide["calendar-off"] = `<path d="M4.2 4.2A2 2 0 0 0 3 6v14a2 2 0 0 0 2 2h14a2 2 0 0 0 1.82-1.18"/><path d="M21 15.5V6a2 2 0 0 0-2-2H9.5"/><path d="M16 2v4"/><path d="M3 10h7"/><path d="M21 10h-5.5"/><path d="m2 2 20 20"/>`
	for k, v := range map[string]string{
		"逐条处理": "One by one", "已处理 %d 个任务": "Handled %d {task|tasks}", "不设期限": "No date", "下周一": "Next Mon",
		"无到期": "No due date", "逾期 ": "Overdue ", "按 1–6 选择 · S 跳过 · Esc 结束": "Press 1–6 · S skip · Esc end", "已完成": "Done",
		"%d 条已放 %d 天以上 · 回顾": "%d idle %d+ days · Review", "放了 %d 天": "Idle %d {day|days}", "跳过": "Skip", "结束": "End",
		"%d 分钟": "%d min", "%d 小时": "%d h",
	} {
		if _, ok := en[k]; !ok {
			en[k] = v
		}
	}
}

// ---- 灵感回顾（B8） ----

// sparkStaleDays：灵感放多久没动算「该回顾了」。
const sparkStaleDays = 14

func sparkAge(t store.Task, now time.Time) int { return int(now.Sub(t.CreatedAt).Hours() / 24) }

func oldSparks(tasks []store.Task, now time.Time) []store.Task {
	var out []store.Task
	for _, t := range tasks {
		if t.Spark && t.Status != "done" && sparkAge(t, now) >= sparkStaleDays {
			out = append(out, t)
		}
	}
	return out
}

// sparkReviewLink：灵感区头「N 条已放 14 天以上 · 回顾」→ 逐条处理（定日子即转待办，6 归档）。
func (a *app) sparkReviewLink(c *ui.Context, k tokens, tasks []store.Task, now time.Time) {
	old := oldSparks(tasks, now)
	if len(old) == 0 {
		return
	}
	label := fmt.Sprintf(tr("%d 条已放 %d 天以上 · 回顾"), len(old), sparkStaleDays)
	b := ui.Row(c).Height(14).Padding(0, 4).Radius(rr(6)).AlignItems(ui.Center).Key("spark-review").Role(ui.RoleButton).Label(label)
	col := hoverLink(b, k)
	b.Children(func() { text(c, label, 10, 14, 400, col).SingleLine() })
	if b.Clicked() {
		ids := make([]string, len(old))
		for i, t := range old {
			ids[i] = t.ID
		}
		a.startTriage(ids)
	}
}
