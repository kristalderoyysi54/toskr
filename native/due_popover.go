package main

import (
	"fmt"
	"slices"
	"strconv"
	"strings"
	"time"

	"github.com/egoist/mygo/ui"

	"github.com/toskr/native/internal/store"
)

// 任务到期弹层：直接写时间（回车确定，认出「每周」就连重复一起设）→ 快捷档 → 选日期 / 重复 / 提醒各收成一行、点开再选 → 清除到期。
// 重复与提醒档选即生效，日期时间走草稿。

var weekdayPicker = []int{1, 2, 3, 4, 5, 6, 0}

func weekdayChar(d int) string {
	if langEN.Load() {
		return []string{"S", "M", "T", "W", "T", "F", "S"}[d]
	}
	return []string{"日", "一", "二", "三", "四", "五", "六"}[d]
}

var reminderOffsetLabels = map[int]string{0: "到期时", 15: "提前 15 分钟", 60: "提前 1 小时", 1440: "提前 1 天", 4320: "提前 3 天"}

// dueTrigger：任务行上的到期入口——有到期时是带紧迫色的时间 chip，没有时悬停（或 always）露出「⏰ 到期」。
func (a *app) dueTrigger(c *ui.Context, k tokens, t store.Task, now time.Time, show bool) {
	open := a.dueOpenID == t.ID
	var anchor ui.Element
	if !t.DueAt.IsZero() {
		fg, bg := k.muted, k.laterChip
		switch dueTone(t.DueAt, now) {
		case "overdue":
			fg, bg = k.danger, k.danger.Alpha(0.15)
		case "today":
			fg, bg = k.amberText, k.amberBar.Alpha(0.15)
		}
		anchor = tipOf(c, ui.Box(c).Height(18).Padding(2, 6).Radius(rr(8)).Background(bg).Key("due-"+t.ID).Role(ui.RoleButton).
			Label(tr("修改到期时间")), tr("修改到期时间"))
		anchor.Children(func() { text(c, dueBadge(t.DueAt, now), 10, 14, 400, fg) })
	} else {
		if !show && !open {
			return
		}
		anchor = tipOf(c, ui.Row(c).Height(18).Padding(2, 4).Gap(2).Radius(rr(8)).AlignItems(ui.Center).Key("due-"+t.ID).Role(ui.RoleButton).
			Label(tr("设置到期提醒")), tr("设置到期提醒"))
		col := k.muted
		if anchor.Hovered() {
			col = k.fg
		}
		anchor.Children(func() {
			licon(c, "alarm-clock", 10, col)
			text(c, tr("到期"), 10, 14, 400, col)
		})
	}
	if anchor.Clicked() {
		if open {
			a.dueOpenID = ""
		} else {
			a.openDuePopover(t, now)
		}
		open = a.dueOpenID == t.ID
	}
	_, vh := c.Size()
	popoverOf(c, anchor, "due-"+t.ID, &open, func() { // 高度钳到窗口的一半多一点，超出内滚（同 Tauri max-h available-height）
		ui.Scroll(c).Width(280).MaxHeight(max(260, vh*0.62)).Scrollbars(false).Children(func() {
			ui.Column(c).Gap(4).Children(func() { a.duePopoverBody(c, k, t, now) })
		})
	})
	if !open && a.dueOpenID == t.ID {
		a.dueOpenID = ""
	}
}

// openDuePopover：装载现值（没有到期时间的先给今天的默认时间）。
func (a *app) openDuePopover(t store.Task, now time.Time) {
	a.dueOpenID = t.ID
	if t.DueAt.IsZero() {
		a.dueDraft = a.todayDue(now)
	} else {
		a.dueDraft = t.DueAt
	}
	a.dueCount, a.dueText, a.dueFold = "", "", ""
}

func (a *app) setTaskDue(t store.Task, at time.Time) {
	if cur, ok := a.taskByID(t.ID); ok {
		cur.DueAt, cur.PlannedAt = at, time.Time{} // 手动改日期 = 改整个系列
		_ = a.store.UpdateTask(cur)
	}
	a.dueOpenID = ""
}

func (a *app) mutateTask(id string, fn func(t *store.Task)) {
	if cur, ok := a.taskByID(id); ok {
		fn(&cur)
		_ = a.store.UpdateTask(cur)
	}
}

func optionChip(c *ui.Context, k tokens, key, label string, on bool) bool {
	s := stok(c)
	b := ui.Box(c).Height(20).Padding(0, 6).Radius(rr(6)).Center().Key(key).Role(ui.RoleButton).Label(label)
	k.th.OptionChip(b)
	fg := k.muted
	switch {
	case on:
		b.Background(s.primary.Alpha(0.12)).Border(1, s.primary.Alpha(0.4))
		fg = s.primary
	case b.Hovered():
		b.Background(k.track).Border(1, ui.Transparent)
	default:
		b.Border(1, k.inputBorder)
	}
	b.Children(func() { text(c, label, 10, 14, 500, fg) })
	return b.Clicked()
}

// parseDue：弹层输入框里写的时间；认出「每周五」这类时带上重复，只写了重复的沿用原来的到期。
func (a *app) parseDue(raw string, t store.Task, now time.Time) (p quickParse, ok bool) {
	p = parseQuickTask(raw, now, nil)
	if p.due.IsZero() && p.recurrence != "" {
		if p.due = t.DueAt; !p.due.After(now) {
			p.due = a.todayDue(now)
		}
	}
	return p, p.due.After(now)
}

func (a *app) setTaskWhen(t store.Task, p quickParse) {
	a.mutateTask(t.ID, func(x *store.Task) {
		x.DueAt, x.PlannedAt = p.due, time.Time{}
		if p.recurrence != "" {
			x.Recurrence, x.RecurWeekdays, x.RecurDay = p.recurrence, p.weekdays, 0
		}
	})
	a.dueOpenID = ""
}

func (a *app) duePopoverBody(c *ui.Context, k tokens, t store.Task, now time.Time) {
	s := stok(c)
	label := func(l string) { text(c, l, 10, 14, 500, k.muted).Padding(2, 4, 0, 4) }
	sep := func() { ui.Box(c).Height(1).Margin(2, 0).Background(k.inputBorder) }
	fold := func(id, icon, title, sum string) bool { // 收成一行摘要，一次只展开一段
		open := a.dueFold == id
		b := ui.Row(c).Height(26).Padding(0, 6).Gap(6).Radius(rr(6)).AlignItems(ui.Center).Key("due-fold-" + id).Role(ui.RoleButton).Label(title)
		if b.Hovered() {
			b.Background(k.track)
		}
		b.Children(func() {
			licon(c, icon, 12, k.muted)
			text(c, title, 12, 17, 500, k.fg).SingleLine().Shrink(0)
			text(c, sum, 11, 16, 400, k.muted).SingleLine().Grow(1).Basis(0).TextAlign(ui.End)
			licon(c, map[bool]string{true: "chevron-up", false: "chevron-down"}[open], 11, k.muted)
		})
		if b.Clicked() {
			if open = !open; open {
				a.dueFold = id
			} else {
				a.dueFold = ""
			}
		}
		return open
	}
	parsed, valid := a.parseDue(a.dueText, t, now)
	in := ui.Row(c).Height(32).FillWidth().Gap(6).Padding(0, 4, 0, 10).Radius(rr(9)).AlignItems(ui.Center).Background(k.track).Border(1, k.inputBorder)
	if valid {
		in.Border(1, s.primary)
	}
	in.Children(func() {
		ui.TextInputBase(c, &a.dueText).Grow(1).Font(fontSans).FontSize(12).TextColor(k.fg).PlaceholderColor(k.muted).AutoFocus().Label(tr("到期时间")).
			Placeholder(tr("周五 10:30、3 小时后")).OnTextKey(func(key ui.TextKey) bool {
			switch key.Key {
			case ui.KeyEnter:
				if p, ok := a.parseDue(key.Text(), t, a.now()); ok {
					a.setTaskWhen(t, p)
				}
				return true
			case ui.KeyEscape:
				a.dueOpenID = ""
				return true
			}
			return false
		})
		ok := ui.Row(c).Height(24).Padding(0, 8).Radius(rr(7)).AlignItems(ui.Center).Shrink(0).Key("due-ok").Role(ui.RoleButton).Label(tr("设定该时间"))
		bg, fg := k.fg.Alpha(0.08), k.muted
		if valid {
			bg, fg = s.primary, gray(1, 1)
		}
		ok.Background(bg).Children(func() { text(c, "⏎", 11, 14, 600, fg) })
		if ok.Clicked() && valid {
			a.setTaskWhen(t, parsed)
		}
	})
	ui.Row(c).Height(16).Gap(4).Padding(0, 2).AlignItems(ui.Center).Key("due-preview").Children(func() {
		icon, say, col := "", tr("输入时间，或点下面的快捷档"), k.muted
		switch {
		case strings.TrimSpace(a.dueText) == "":
		case valid:
			icon, say, col = "check", dueLabel(parsed.due, now), s.primary
			if parsed.recurrence != "" {
				say += " · " + recurText(parsed.recurrence, parsed.weekdays)
			}
		case parsed.due.IsZero():
			icon, say, col = "circle-question-mark", tr("认不出时间，换个说法试试"), k.amberText
		default:
			icon, say, col = "circle-alert", tr("这个时间已经过了"), k.amberText
		}
		if icon != "" {
			licon(c, icon, 11, col)
		}
		text(c, say, 10.5, 15, 400, col).SingleLine()
	})
	presetGrid(c, k, a.upcomingPresets(now), now, func(at time.Time) { a.setTaskDue(t, at) })
	sep()
	sum := ""
	if !t.DueAt.IsZero() {
		sum = dueLabel(t.DueAt, now)
	}
	if fold("date", "calendar-days", tr("选日期"), sum) {
		ui.Row(c).Gap(4).AlignItems(ui.Center).Children(func() {
			di := ui.DateInput(c, &a.dueDraft).Grow(1).FontSize(12).Label(tr("到期日期"))
			ti := ui.TimeInput(c, &a.dueDraft).FontSize(12).Label(tr("到期时间"))
			k.th.Well(di)
			k.th.Well(ti)
			set := ui.Row(c).Height(26).Padding(0, 10).Radius(rr(6)).Justify(ui.Center).AlignItems(ui.Center).Shrink(0).Background(s.primary).Key("due-set").Role(ui.RoleButton).Label(tr("设定该时间"))
			set.Children(func() { text(c, tr("确定"), 12, 17, 500, gray(1, 1)) })
			if set.Clicked() {
				a.setTaskDue(t, a.dueDraft.Truncate(time.Minute))
			}
		})
	}
	if fold("recur", "repeat", tr("重复"), recurSummary(t)) {
		a.recurrenceEditor(c, k, t, now, label)
	}
	if t.DueAt.IsZero() {
		return
	}
	cur := t.Offsets()
	var on []string
	for _, off := range store.TaskReminderOffsetOptions {
		if slices.Contains(cur, off) {
			on = append(on, tr(reminderOffsetLabels[off]))
		}
	}
	sum = strings.Join(on, tr("、"))
	if len(on) == 0 {
		sum = tr("不提醒")
	}
	if fold("remind", "alarm-clock", tr("提醒"), sum) {
		ui.Row(c).Wrap().Gap(4).Padding(0, 2, 4, 2).Children(func() {
			for _, off := range store.TaskReminderOffsetOptions {
				on := slices.Contains(cur, off)
				if optionChip(c, k, "ro-"+strconv.Itoa(off), tr(reminderOffsetLabels[off]), on) {
					a.mutateTask(t.ID, func(x *store.Task) {
						next := slices.Clone(x.Offsets())
						if on {
							next = slices.DeleteFunc(next, func(o int) bool { return o == off })
						} else {
							next = append(next, off)
							slices.Sort(next)
						}
						x.ReminderOffsets = &next
					})
				}
			}
		})
	}
	sep()
	ui.Row(c).Children(func() {
		if reviewLink(c, k, "due-clear", tr("清除到期")) {
			a.setTaskDue(t, time.Time{})
		}
	})
}

// recurSummary：重复规则的一行读法，如「每周五 · 共 10 次」。
func recurSummary(t store.Task) string {
	if t.Recurrence == "" {
		return tr("不重复")
	}
	out := recurText(t.Recurrence, t.RecurWeekdays)
	if t.RecurBasis == "completion" {
		out += " · " + tr("从完成时算起")
	}
	switch {
	case !t.RecurUntil.IsZero():
		out += " · " + fmt.Sprintf(tr("到 %s"), monthDay(t.RecurUntil))
	case t.RecurCount > 0:
		out += " · " + trn("还剩 %d 次", t.RecurCount)
	}
	return out
}

// recurrenceEditor 同 Tauri RecurrenceEditor：选档即生效；换频率保留起算方式与结束条件；每周至少保留一天；
// 没有到期时从今天起算下一期 9:00 补首期。
func (a *app) recurrenceEditor(c *ui.Context, k tokens, t store.Task, now time.Time, label func(string)) {
	anchor := t.DueAt
	if anchor.IsZero() {
		anchor = now
	}
	ui.Row(c).Wrap().Gap(4).Padding(0, 2).Children(func() {
		for i, freq := range recurNames {
			if optionChip(c, k, "rf-"+itoa(i), tr(recurLabels[i]), t.Recurrence == freq) {
				a.mutateTask(t.ID, func(x *store.Task) {
					if freq == "" {
						x.Recurrence, x.RecurWeekdays, x.RecurBasis, x.RecurUntil, x.RecurCount, x.RecurDay, x.PlannedAt = "", nil, "", time.Time{}, 0, 0, time.Time{}
						return
					}
					if x.Recurrence != freq {
						x.RecurDay, x.PlannedAt = 0, time.Time{} // 换了频率，原定日从当前到期日重新算
					}
					x.Recurrence = freq
					if freq != "weekly" {
						x.RecurWeekdays = nil
					}
					if x.DueAt.IsZero() {
						seed := time.Date(now.Year(), now.Month(), now.Day(), 9, 0, 0, 0, now.Location())
						if !seed.After(now) || !recurMatchesDay(*x, seed) {
							seed = store.NextOccurrenceDays(seed, freq, x.RecurWeekdays)
						}
						x.DueAt = seed
					}
				})
			}
		}
	})
	if t.Recurrence == "" {
		return
	}
	if t.Recurrence == "weekly" {
		days := t.RecurWeekdays
		if len(days) == 0 {
			days = []int{int(anchor.Weekday())}
		}
		ui.Row(c).Gap(2).Padding(0, 2).Children(func() {
			for _, d := range weekdayPicker {
				on := slices.Contains(days, d)
				if optionChip(c, k, "wd-"+itoa(d), weekdayChar(d), on) {
					next := slices.Clone(days)
					if on {
						next = slices.DeleteFunc(next, func(x int) bool { return x == d })
					} else {
						next = append(next, d)
					}
					if len(next) > 0 { // 至少保留一天
						slices.Sort(next)
						a.mutateTask(t.ID, func(x *store.Task) { x.RecurWeekdays, x.PlannedAt = next, time.Time{} })
					}
				}
			}
		})
	}
	ui.Row(c).Gap(4).Padding(0, 2).Children(func() {
		if optionChip(c, k, "rb-plan", tr("按计划日期"), t.RecurBasis == "") {
			a.mutateTask(t.ID, func(x *store.Task) { x.RecurBasis = "" })
		}
		if optionChip(c, k, "rb-done", tr("从完成时算起"), t.RecurBasis == "completion") {
			a.mutateTask(t.ID, func(x *store.Task) { x.RecurBasis = "completion" })
		}
	})
	label(tr("结束"))
	mode := "never"
	switch {
	case !t.RecurUntil.IsZero():
		mode = "until"
	case t.RecurCount > 0:
		mode = "count"
	}
	ui.Row(c).Gap(4).Padding(0, 2).Children(func() {
		if optionChip(c, k, "re-never", tr("永不"), mode == "never") {
			a.mutateTask(t.ID, func(x *store.Task) { x.RecurUntil, x.RecurCount = time.Time{}, 0 })
		}
		if optionChip(c, k, "re-until", tr("到某天"), mode == "until") && mode != "until" {
			a.mutateTask(t.ID, func(x *store.Task) {
				x.RecurUntil, x.RecurCount = time.Date(anchor.Year(), anchor.Month()+1, anchor.Day(), 0, 0, 0, 0, anchor.Location()), 0
			})
		}
		if optionChip(c, k, "re-count", tr("共几次"), mode == "count") && mode != "count" {
			a.mutateTask(t.ID, func(x *store.Task) { x.RecurUntil, x.RecurCount = time.Time{}, 10 })
			a.dueCount = "10"
		}
	})
	switch mode {
	case "until":
		until := t.RecurUntil
		if ui.DateInput(c, &until).FontSize(12).Label(tr("重复结束日期")).Changed() {
			a.mutateTask(t.ID, func(x *store.Task) { x.RecurUntil = until })
		}
	case "count":
		if a.dueCount == "" {
			a.dueCount = strconv.Itoa(t.RecurCount)
		}
		ui.Row(c).Gap(6).Padding(0, 2).AlignItems(ui.Center).Children(func() {
			text(c, tr("还剩"), 11, 16, 400, k.muted)
			in := ui.TextInputBase(c, &a.dueCount).Width(48).Height(22).Padding(0, 6).Radius(rr(6)).Border(1, k.inputBorder).
				Font(fontSans).FontSize(11).TextColor(k.fg).Label(tr("剩余重复次数（含本期）"))
			if in.Changed() {
				if n, err := strconv.Atoi(strings.TrimSpace(a.dueCount)); err == nil && n >= 1 && n <= 999 {
					a.mutateTask(t.ID, func(x *store.Task) { x.RecurCount = n })
				}
			}
			text(c, tr("次（含本期）"), 11, 16, 400, k.muted)
		})
	}
}

// recurMatchesDay：seed 那天是否落在重复规则上（工作日 / 每周选中的星期几）。
func recurMatchesDay(t store.Task, d time.Time) bool {
	switch t.Recurrence {
	case "weekdays":
		return d.Weekday() != time.Saturday && d.Weekday() != time.Sunday
	case "weekly":
		return len(t.RecurWeekdays) == 0 || slices.Contains(t.RecurWeekdays, int(d.Weekday()))
	}
	return true
}

func init() {
	for k, v := range map[string]string{"周五 10:30、3 小时后": "Fri 10:30, in 3 hours", "选日期": "Pick a date", "提醒": "Remind", "不提醒": "Off", "确定": "Set", "推迟到 %s": "Snooze until %s", "到 %s": "until %s", "还剩 %d 次": "%d left"} {
		if _, ok := en[k]; !ok {
			en[k] = v
		}
	}
}
