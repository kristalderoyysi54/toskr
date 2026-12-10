package main

import (
	"slices"
	"time"

	"github.com/egoist/mygo/ui"

	"github.com/toskr/native/internal/store"
)

// 任务页列表视图（tasks/reminder-redesign B3）：按分组（默认）/ 按时间 / 按优先级。
// 已到期、积压、灵感、已完成三种视图都一样；只换中间这段的分法。拖动排序只在分组视图生效。

var taskViewOpts = [][2]string{{"", "按分组"}, {"time", "按时间"}, {"priority", "按优先级"}}

func (a *app) taskViewMode() string { return a.store.Settings().TaskView }

func (a *app) setTaskViewMode(v string) {
	cur := a.store.Settings()
	cur.TaskView = v
	_ = a.store.SetSettings(cur)
}

// taskViewButton：子页签右侧的视图菜单（当前视图打勾）。
func (a *app) taskViewButton(c *ui.Context, k tokens) {
	cur := a.taskViewMode()
	tip := tr("列表视图")
	for _, o := range taskViewOpts {
		if o[0] == cur {
			tip = tr("列表视图：") + tr(o[1])
		}
	}
	b := ghostIconButton(c, k, "task-view", "rows-3", tip, 22, 14, false, true)
	b.Menu(func(m *ui.Menu) {
		for _, o := range taskViewOpts {
			if m.Item(tr(o[1])).Radio(cur == o[0]).Chosen() {
				a.setTaskViewMode(o[0])
			}
		}
	})
}

type taskBucket struct {
	title string
	tasks []store.Task
}

// timeBuckets：今天 · 明天 · 7 天内 · 以后 · 无期限（各段按到期排）。
func timeBuckets(tasks []store.Task, now time.Time) []taskBucket {
	day := dayStart(now)
	out := []taskBucket{{title: "今天"}, {title: "明天"}, {title: "7 天内"}, {title: "以后"}, {title: "无期限"}}
	for _, t := range tasks {
		i := 4
		if !t.DueAt.IsZero() {
			switch d := int(dayStart(t.DueAt).Sub(day).Hours()/24 + 0.5); {
			case d <= 0:
				i = 0
			case d == 1:
				i = 1
			case d < 7:
				i = 2
			default:
				i = 3
			}
		}
		out[i].tasks = append(out[i].tasks, t)
	}
	for i := range out {
		slices.SortStableFunc(out[i].tasks, func(x, y store.Task) int { return x.DueAt.Compare(y.DueAt) })
	}
	return out
}

// priorityBuckets：高 · 中 · 低 · 无（各段有到期的在前、按到期排）。
func priorityBuckets(tasks []store.Task) []taskBucket {
	out := []taskBucket{{title: "高优先级"}, {title: "中优先级"}, {title: "低优先级"}, {title: "无优先级"}}
	for _, t := range tasks {
		out[3-max(0, priorityRank(t.Priority))].tasks = append(out[3-max(0, priorityRank(t.Priority))].tasks, t)
	}
	for i := range out {
		slices.SortStableFunc(out[i].tasks, func(x, y store.Task) int {
			switch {
			case x.DueAt.IsZero() != y.DueAt.IsZero():
				if x.DueAt.IsZero() {
					return 1
				}
				return -1
			}
			return x.DueAt.Compare(y.DueAt)
		})
	}
	return out
}

// taskBucketsView：按时间 / 优先级分段画（空段不画）。
func (a *app) taskBucketsView(c *ui.Context, k tokens, b taskBuckets, now time.Time) {
	var rest []store.Task
	for _, g := range b.groups {
		rest = append(rest, g.tasks...)
	}
	segs := timeBuckets(rest, now)
	if a.taskViewMode() == "priority" {
		segs = priorityBuckets(rest)
	}
	ui.Column(c).Gap(12).Key("tview-" + a.taskViewMode()).Children(func() {
		for _, sg := range segs {
			if len(sg.tasks) == 0 {
				continue
			}
			ui.Column(c).Gap(6).Key("tseg-" + sg.title).Children(func() {
				ui.Row(c).Height(20).Padding(0, 4, 0, 2).Gap(4).AlignItems(ui.Center).Children(func() {
					text(c, tr(sg.title), 11, 16, 600, k.muted).LetterSpacing(0.88)
					countBadge(c, len(sg.tasks), k.muted, k.track)
				})
				ui.Column(c).Gap(4).Children(func() {
					for _, t := range sg.tasks {
						a.taskRow(c, k, t, now)
					}
				})
			})
		}
	})
}

// taskViewOrder：按时间 / 优先级视图里中间那段的任务顺序（键盘上下移动用）。
func (a *app) taskViewOrder(b taskBuckets, now time.Time) []store.Task {
	var rest []store.Task
	for _, g := range b.groups {
		rest = append(rest, g.tasks...)
	}
	segs := timeBuckets(rest, now)
	if a.taskViewMode() == "priority" {
		segs = priorityBuckets(rest)
	}
	var out []store.Task
	for _, sg := range segs {
		out = append(out, sg.tasks...)
	}
	return out
}

func init() {
	for k, v := range map[string]string{
		"按分组": "By group", "按时间": "By date", "按优先级": "By priority", "列表视图": "List view", "列表视图：": "List view: ",
		"7 天内": "Next 7 days", "以后": "Later", "无期限": "No date", "高优先级": "High", "中优先级": "Medium", "低优先级": "Low",
		"积压 · 超过 %d 天": "Backlog · over %d {day|days}", "查看%s": "Show %s",
	} {
		if _, ok := en[k]; !ok {
			en[k] = v
		}
	}
}
