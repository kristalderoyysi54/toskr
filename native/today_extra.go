package main

import (
	"fmt"
	"slices"
	"strings"
	"time"

	"github.com/egoist/mygo/ui"

	"github.com/toskr/native/internal/macos"
	"github.com/toskr/native/internal/store"
)

// 今天页改版（tasks/reminder-redesign A1 / A4 / A5 / A6）：
// 顶部「下一个」卡给出下一件事与之前空档能做的事；20:00 后换成收尾卡；时间轴空档里推荐可放入的未排期任务；
// 全天日程可一键建「准备」任务，并列出之后几天的全天日程。

const (
	upcomingDays = 3  // 今天页附带列出之后几天的全天日程
	eveningHour  = 20 // 晚间收尾卡出现的时刻
	prepDays     = 3  // 「提前准备」任务比日程早几天到期
)

// nextItem：今天接下来的一件事（任务时间块或日程）。
type nextItem struct {
	title string
	at    time.Time
	task  *store.Task
	ev    *macos.CalendarEvent
}

// todayNext：现在之后最早开始的未完成任务 / 非全天日程；cur 为正占着现在的那件（没有则零值）。
func todayNext(ag todayAgenda, events []macos.CalendarEvent, now time.Time) (next, cur nextItem, ok bool) {
	consider := func(it nextItem, end time.Time) {
		switch {
		case it.at.After(now):
			if !ok || it.at.Before(next.at) {
				next, ok = it, true
			}
		case end.After(now) && cur.title == "":
			cur = nextItem{title: it.title, at: end, task: it.task, ev: it.ev}
		}
	}
	for i := range ag.timeline {
		t := ag.timeline[i]
		if t.Status == "done" {
			continue
		}
		d := t.DurationMin
		if d <= 0 {
			d = blockDefault
		}
		consider(nextItem{title: firstLine(t.Text), at: t.DueAt, task: &ag.timeline[i]}, t.DueAt.Add(time.Duration(d)*time.Minute))
	}
	for i := range events {
		e := &events[i]
		if e.AllDay {
			continue
		}
		consider(nextItem{title: eventTitle(*e), at: time.UnixMilli(e.StartMs), ev: e}, time.UnixMilli(e.EndMs))
	}
	return next, cur, ok
}

// priorityRank：高 3 · 中 2 · 低 1 · 无 0。
func priorityRank(p string) int { return slices.Index(priorityNames, p) }

// gapCandidates：放得进 minutes 分钟空档的未排期任务，高优先级在前（同级保持原序）。
func (a *app) gapCandidates(minutes int) []store.Task {
	var out []store.Task
	for _, t := range a.unscheduledTasks() {
		d := t.DurationMin
		if d <= 0 {
			d = blockDefault
		}
		if d <= minutes {
			out = append(out, t)
		}
	}
	slices.SortStableFunc(out, func(x, y store.Task) int { return priorityRank(y.Priority) - priorityRank(x.Priority) })
	return out
}

func minutesLabel(m int) string {
	if m < 60 {
		return fmt.Sprintf(tr("%d 分钟"), m)
	}
	if m%60 == 0 {
		return fmt.Sprintf(tr("%d 小时"), m/60)
	}
	return fmt.Sprintf(tr("%d 小时 %d 分"), m/60, m%60)
}

// primaryButton：卡片里的主操作（主色实底，次操作用 reviewLink 文字链接）。
func primaryButton(c *ui.Context, k tokens, key, label string) bool {
	s := stok(c)
	b := ui.Row(c).Height(24).Padding(0, 10).Radius(rr(8)).Background(s.primary).Justify(ui.Center).AlignItems(ui.Center).Shrink(0).Key(key).Role(ui.RoleButton).Label(label)
	if b.Hovered() {
		b.Background(s.primary.Alpha(0.88))
	}
	b.AnimatePose(ui.Pose{Scale: pressScale(b.Pressed(), 0.97)}, tweenControl)
	b.Children(func() { text(c, label, 11, 16, 600, gray(1, 1)).SingleLine() })
	return b.Clicked()
}

// todayCard：今天页顶部卡片的外框（与专注胶囊同款：卡片底 + 浮起）。
func todayCard(c *ui.Context, k tokens, key string, body func()) {
	box := ui.Column(c).Padding(9, 10).Gap(4).Radius(12).Background(k.card).Key(key)
	elevated(box, k, false)
	box.Children(body)
}

// todayNowCard（A1）：下一件事 + 倒计时；之前有空档且有放得下的未排期任务时给出建议与「开始专注」。
func (a *app) todayNowCard(c *ui.Context, k tokens, ag todayAgenda, events []macos.CalendarEvent, now time.Time) {
	if a.focus != nil { // 专注中顶部已有专注胶囊
		return
	}
	next, cur, ok := todayNext(ag, events, now)
	free := 0
	switch {
	case cur.title != "":
	case ok:
		free = int(next.at.Sub(now).Minutes())
	case now.Hour() < eveningHour:
		free = int(time.Date(now.Year(), now.Month(), now.Day(), eveningHour, 0, 0, 0, now.Location()).Sub(now).Minutes())
	}
	cands := a.gapCandidates(free)
	if !ok && cur.title == "" && len(cands) == 0 {
		return
	}
	line := func(tag, title, rest string) { // 第一行：标题让出宽度，时间总写全
		ui.Row(c).Gap(4).AlignItems(ui.Center).Children(func() {
			if tag != "" {
				text(c, tag, 11, 18, 500, stok(c).primary).SingleLine().Shrink(0)
			}
			text(c, title, 13, 18, 600, k.fg).SingleLine().Shrink(1)
			text(c, "· "+rest, 11, 18, 400, k.muted).SingleLine().Shrink(0)
		})
	}
	var join *macos.CalendarEvent
	for _, it := range []nextItem{cur, next} {
		if join == nil && it.ev != nil && joinable(*it.ev, now) {
			join = it.ev
		}
	}
	todayCard(c, k, "today-next", func() {
		ui.Row(c).Gap(8).AlignItems(ui.Center).Children(func() {
			ui.Column(c).Grow(1).Basis(0).Gap(2).Children(func() {
				switch {
				case cur.title != "":
					line(tr("进行中"), cur.title, fmt.Sprintf(tr("还剩 %s"), minutesLabel(max(1, int(cur.at.Sub(now).Minutes())))))
					if ok {
						text(c, fmt.Sprintf(tr("接着 %s %s"), clockText(next.at, "15:04"), next.title), 11, 16, 400, k.muted).SingleLine()
					}
				case ok:
					line("", clockText(next.at, "15:04")+" "+next.title, fmt.Sprintf(tr("%s后"), minutesLabel(max(1, free))))
				default:
					text(c, tr("今天接下来没有安排"), 11, 18, 400, k.muted).SingleLine()
				}
				if len(cands) > 0 {
					hint := tr("空档可做「%s」")
					if !ok {
						hint = tr("可以做「%s」")
					}
					text(c, fmt.Sprintf(hint, firstLine(cands[a.todayNextSkip%len(cands)].Text)), 11, 16, 400, k.fg.Alpha(0.85)).SingleLine()
				}
			})
			if join != nil { // 会快开了：先进会
				if primaryButton(c, k, "next-join", tr("加入会议")) {
					openLink(join.Meeting)
				}
				return
			}
			if len(cands) == 0 {
				return
			}
			if len(cands) > 1 && ghostIconButton(c, k, "next-skip", "refresh-cw", tr("换一个"), 22, 12, false, true).Clicked() {
				a.todayNextSkip++
			}
			t := cands[a.todayNextSkip%len(cands)]
			d := t.DurationMin
			if d <= 0 {
				d = focusDefault
			}
			if primaryButton(c, k, "next-focus", fmt.Sprintf(tr("专注 %d 分"), d)) {
				a.startFocus(t)
			}
		})
	})
}

// eveningLeft：晚间收尾要处理的——往日未完成 + 今天还没做完的。
func eveningLeft(ag todayAgenda) []store.Task {
	out := slices.Clone(ag.earlier)
	for _, t := range ag.timeline {
		if t.Status != "done" {
			out = append(out, t)
		}
	}
	return out
}

// eveningCardOn：20:00 后、还有没做完的、今晚没关过。
func (a *app) eveningCardOn(ag todayAgenda, now time.Time) bool {
	return now.Hour() >= eveningHour && len(eveningLeft(ag)) > 0 && !a.eveningOffDay.Equal(dayStart(now))
}

// eveningCard（A5）：今天剩下的一键移到明天 9:00 / 逐条决定 / 今晚不再提示。
func (a *app) eveningCard(c *ui.Context, k tokens, ag todayAgenda, now time.Time) {
	left := eveningLeft(ag)
	todayCard(c, k, "today-evening", func() {
		text(c, tr("今天收尾"), 10, 14, 400, k.muted)
		say := trn("往日还有 %d 件没做完", len(ag.earlier))
		if ag.pending > 0 {
			say = trn("今天还剩 %d 件", ag.pending)
			if n := len(ag.earlier); n > 0 {
				say += fmt.Sprintf(tr("，往日 %d 件"), n)
			}
		}
		text(c, say, 13, 18, 600, k.fg)
		ui.Row(c).Margin(3, 0, 0, 0).Gap(6).AlignItems(ui.Center).Children(func() {
			if primaryButton(c, k, "eve-move", tr("全部移到明天 9:00")) {
				at := dayStart(now).AddDate(0, 0, 1).Add(9 * time.Hour)
				a.moveTasksTo(left, at, trn("已把 %d 个任务移到明天 9:00", len(left)))
			}
			if reviewLink(c, k, "eve-triage", tr("逐条决定")) {
				ids := make([]string, len(left))
				for i, t := range left {
					ids[i] = t.ID
				}
				a.startTriage(ids)
			}
			if reviewLink(c, k, "eve-off", tr("今晚不再提示")) {
				a.eveningOffDay = dayStart(now)
			}
		})
	})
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

// upcomingAllDay（A6）：明天起 upcomingDays 天内开始的全天日程。
func (a *app) upcomingAllDay(now time.Time) []macos.CalendarEvent {
	st := a.store.Settings()
	if !st.CalendarOn {
		return nil
	}
	from := dayStart(now).AddDate(0, 0, 1)
	to := from.AddDate(0, 0, upcomingDays)
	var out []macos.CalendarEvent
	for _, e := range a.calEvents {
		s := time.UnixMilli(e.StartMs)
		if e.AllDay && !slices.Contains(st.CalendarHidden, e.CalendarID) && !s.Before(from) && s.Before(to) {
			out = append(out, e)
		}
	}
	slices.SortStableFunc(out, func(x, y macos.CalendarEvent) int { return int(x.StartMs - y.StartMs) })
	return out
}

// prepTaskFor：「准备：<日程>」，比日程早 prepDays 天的 20:00 到期；那天已过就排今天默认时刻。
func prepTaskFor(e macos.CalendarEvent, now time.Time) store.Task {
	due := dayStart(time.UnixMilli(e.StartMs)).AddDate(0, 0, -prepDays).Add(eveningHour * time.Hour)
	if !due.After(now) {
		due = todayDefaultDue(now)
	}
	return store.Task{Text: tr("准备：") + eventTitle(e), DueAt: due}
}

func (a *app) addPrepTask(e macos.CalendarEvent) {
	now := a.now()
	t := a.store.AddTask(prepTaskFor(e, now))
	a.showHUDUndo("added", fmt.Sprintf(tr("已建「%s」· %s"), clipRunes(t.Text, 12), dueBadge(t.DueAt, now)), func() { a.store.DeleteTask(t.ID) })
}

const earlierMax = 2 // 往日未完成先露出几条，免得把时间轴挤出第一屏

func (a *app) earlierShown(ts []store.Task) []store.Task {
	if a.earlierAll || len(ts) <= earlierMax {
		return ts
	}
	return ts[:earlierMax]
}

// earlierFold：区头的「还有 N 条」/「收起」，原地展开。
func (a *app) earlierFold(c *ui.Context, k tokens, n int) {
	if n <= earlierMax {
		return
	}
	label, icon := trn("还有 %d 条", n-earlierMax), "chevron-down"
	if a.earlierAll {
		label, icon = tr("收起"), "chevron-up"
	}
	b := ui.Row(c).Height(16).Padding(0, 4).Gap(2).Radius(rr(6)).AlignItems(ui.Center).Shrink(0).Key("earlier-fold").Role(ui.RoleButton).Label(label)
	col := hoverLink(b, k)
	b.Children(func() {
		text(c, label, 10, 14, 400, col).SingleLine()
		licon(c, icon, 10, col)
	})
	if b.Clicked() {
		a.earlierAll = !a.earlierAll
	}
}

func eventTitle(e macos.CalendarEvent) string { return cmpOr(e.Title, tr("（无标题）")) }

// allDayChip：全天日程小片——日历色点 + 日期（今天的不写）+ 标题，点开「日历」；悬停时右端出「＋」建准备任务。
func (a *app) allDayChip(c *ui.Context, k tokens, e macos.CalendarEvent, now time.Time) {
	title, day := eventTitle(e), allDayLabel(e, now)
	tip := []string{title, day}
	if e.CalendarTitle != "" {
		tip[1] += " · " + e.CalendarTitle
	}
	b := tipOf(c, ui.Row(c).Height(22).MaxWidth(180).Padding(0, 8, 0, 7).Gap(5).Radius(11).AlignItems(ui.Center).Shrink(0).Key("ad-"+e.ID).Role(ui.RoleButton).Label(title),
		strings.Join(append(tip, tr("点击在「日历」中打开")), "\n"))
	hov := b.Hovered()
	bg := k.fg.Alpha(0.04)
	if hov {
		bg = k.fg.Alpha(0.07)
	}
	b.Background(bg).Children(func() {
		ui.Box(c).Size(6, 6).Radius(3).Shrink(0).Background(s2color(e.CalendarColor, k)) // token-exception: 用户日历的系统颜色（运行时数据）
		if !sameDay(time.UnixMilli(e.StartMs), now) && e.StartMs > now.UnixMilli() {
			text(c, day, 10, 14, 400, k.muted).SingleLine().Shrink(0)
		}
		text(c, title, 11, 16, 400, k.fg.Alpha(0.85)).SingleLine().Shrink(1)
		ui.Box(c).Absolute().Right(2).Top(2).Radius(9).Background(k.card).Opacity(map[bool]float32{true: 1, false: 0}[hov]).Children(func() {
			if ghostIconButton(c, k, "adp-"+e.ID, "plus", trn("建「准备」任务，提前 %d 天到期", prepDays), 18, 12, false, hov).Clicked() {
				a.addPrepTask(e)
			}
		})
	})
	if b.Clicked() {
		openCalendarEvent(e)
	}
}

// allDayLabel：今天「全天」；之后用「明天」/ 周几。
func allDayLabel(e macos.CalendarEvent, now time.Time) string {
	s := time.UnixMilli(e.StartMs)
	switch int(dayStart(s).Sub(dayStart(now)).Hours()/24 + 0.5) {
	case 0:
		return tr("全天")
	case 1:
		return tr("明天")
	}
	return tr([]string{"周日", "周一", "周二", "周三", "周四", "周五", "周六"}[s.Weekday()])
}

// jumpTarget：今天页统计里点过的区——第一次构建到它时滚进视口。
func (a *app) jumpTarget(el ui.Element, key string) {
	if a.todayJump == key {
		el.ScrollIntoView()
		a.todayJump = ""
	}
}

func init() {
	for k, v := range map[string]string{
		"还剩 %s": "%s left", "接着 %s %s": "Then %s %s", "%s后": "in %s",
		"今天接下来没有安排": "Nothing else scheduled today", "空档可做「%s」": "Time for “%s”", "可以做「%s」": "Try “%s”",
		"专注 %d 分": "Focus %dm", "换一个": "Another", "今天收尾": "Wrap up", "今天还剩 %d 件": "%d left today", "，往日 %d 件": ", %d from earlier",
		"往日还有 %d 件没做完": "%d left from earlier", "还有 %d 条": "%d more",
		"全部移到明天 9:00": "Move all to 9:00 tomorrow", "逐条决定": "One by one", "今晚不再提示": "Not tonight",
		"已把 %d 个任务移到明天 9:00": "Moved %d {task|tasks} to 9:00 tomorrow", "准备：": "Prep: ", "已建「%s」· %s": "Added “%s” · %s",
		"建「准备」任务，提前 %d 天到期": "Add a prep task due %d {day|days} before", "%d 小时 %d 分": "%dh %dm",
		"空闲 %s": "Free %s", "放入「%s」": "Add “%s”",
	} {
		if _, ok := en[k]; !ok {
			en[k] = v
		}
	}
}
