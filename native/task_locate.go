package main

import (
	"slices"
	"strings"
	"time"

	"github.com/egoist/mygo/ui"

	"github.com/toskr/native/internal/store"
)

// focusTask：从 ⌘K、到期气泡、系统通知定位到一条任务——切到看得见它的子页，清掉挡住它的筛选，展开所在的段，滚过去并打开编辑。
func (a *app) focusTask(id string) {
	t, ok := a.taskByID(id)
	if !ok {
		a.showHUD("info", tr("任务已删除"))
		return
	}
	a.switchPage(pageTasks)
	a.endTriage()
	now := a.now()
	ag := agendaFor(a.tasks, now)
	here := func(ts []store.Task) bool {
		return slices.ContainsFunc(ts, func(x store.Task) bool { return x.ID == id })
	}
	if a.taskSub != 0 || !here(ag.timeline) && !here(ag.earlier) {
		a.taskSub = 1
		if a.taskFiltering() && !here(filterTasks(a.tasks, a.taskFilter, now)) {
			a.taskFilterOn, a.taskFilter = false, taskFilter{}
		}
		b := bucketTasks(a.tasks, a.store.TaskSections(), now)
		for key, ts := range map[string][]store.Task{"overdue": b.overdue, "stale": b.stale, "spark": b.sparks, "done": b.done} {
			if here(ts) {
				a.bandOpen[key] = true
			}
		}
		for _, g := range b.groups {
			if here(g.tasks) && g.sec.Collapsed {
				g.sec.Collapsed = false
				_ = a.store.UpdateTaskSection(g.sec)
			}
		}
	}
	if a.taskSub == 0 && here(ag.earlier) {
		a.earlierAll = true // 往日未完成只露出前两条
	}
	a.openTaskEdit(t)
	a.rowJump, a.rowJumpAt = "task-"+id, time.Time{}
}

// focusBill：定位到订阅页的一笔账单。
func (a *app) focusBill(id string) {
	bills := a.store.Bills()
	i := slices.IndexFunc(bills, func(b store.Bill) bool { return b.ID == id })
	if i < 0 {
		a.showHUD("info", tr("账单已删除"))
		return
	}
	a.switchPage(pageTasks)
	a.endTriage()
	a.taskSub, a.billAnalytics = 2, false
	near := false
	for _, g := range a.billUpcomingSegs(a.now()) {
		near = near || slices.ContainsFunc(g.items, func(b store.Bill) bool { return b.ID == id })
	}
	if !near {
		a.billFilter = "all"
	}
	a.rowJump, a.rowJumpAt = "bill-"+id, time.Time{}
}

// openNotified：点了系统通知。
func (a *app) openNotified(id string) {
	if bill, ok := strings.CutPrefix(id, "bill-"); ok {
		if a.store.Settings().SubscriptionsEnabled {
			if bill == "" { // 几笔合在一条里
				a.openBills()
			} else {
				a.focusBill(bill)
			}
		}
	} else if rest, ok := strings.CutPrefix(id, "task:"); ok {
		task, _, _ := strings.Cut(rest, ":")
		a.focusTask(task)
	} else if strings.HasPrefix(id, "task-batch:") {
		a.openDueTasks()
	}
}

// openDueTasks：几条一起到期时打开任务页（停在订阅页就换到任务列表）。
func (a *app) openDueTasks() {
	a.switchPage(pageTasks)
	if a.taskSub == 2 {
		a.taskSub = 1
	}
}

const (
	rowJumpScroll = 400 * time.Millisecond  // 展开、换页的动画走完前一直对准
	rowJumpRing   = 1400 * time.Millisecond // 外框亮多久
)

// jumpRow：正定位到这一行时滚进视口，外框亮一下。
func (a *app) jumpRow(c *ui.Context, row ui.Element, key string) {
	if a.rowJump != key || a.page != pageTasks {
		return
	}
	now := c.Now()
	if a.rowJumpAt.IsZero() {
		a.rowJumpAt = now
	}
	d := now.Sub(a.rowJumpAt)
	if d > rowJumpRing {
		a.rowJump = ""
		return
	}
	if d < rowJumpScroll {
		row.ScrollIntoView()
	}
	row.Border(2, stok(c).primary.Alpha(0.6))
	c.AnimationFrame()
}
