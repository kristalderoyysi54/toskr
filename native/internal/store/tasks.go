package store

import (
	"slices"
	"strings"
	"time"
)

// Task 是待办 / 闪念。语义参照 Tauri 版 notesStore.Task。
type Task struct {
	ID          string          `json:"id"`
	Text        string          `json:"text"`
	Status      string          `json:"status"`   // todo | doing | done
	Priority    string          `json:"priority"` // none | low | mid | high
	DueAt       time.Time       `json:"dueAt,omitzero"`
	CreatedAt   time.Time       `json:"createdAt"`
	CompletedAt time.Time       `json:"completedAt,omitzero"`
	RemindedAt  time.Time       `json:"remindedAt,omitzero"`
	Note        string          `json:"note,omitempty"`
	Checklist   []ChecklistItem `json:"checklist,omitempty"`
	Spark       bool            `json:"spark,omitempty"`
	Section     string          `json:"section,omitempty"`
	DurationMin int             `json:"durationMin,omitempty"` // 预计时长（分钟，0 = 未设）：今天页时间块的长度；不同步到提醒事项
	Recurrence  string          `json:"recurrence,omitempty"`  // daily | weekdays | weekly | monthly | yearly
	// 重复的起算与结束（同 Tauri TaskRecurrence.basis / until / count）
	RecurBasis string    `json:"recurBasis,omitempty"` // "" = 按计划日期；completion = 从完成时算起
	RecurUntil time.Time `json:"recurUntil,omitzero"`  // 结束日（含当天）：下一期落在此日之后不再生成
	RecurCount int       `json:"recurCount,omitempty"` // 剩余期数（含本期）；0 = 不限
	// 按计划的每月 / 每年重复原定的日（同 Tauri monthDay / yearlyAnchor.day）：本期被小月钳到月末时由它让下一期
	// 回到原定日（1/31 → 2/28 → 3/31，闰日 2/29 → 2/28 → 下个闰年 2/29）；0 或与本期对不上时按到期日那天
	RecurDay int `json:"recurDay,omitempty"`
	// 每周重复的星期几（0 = 周日；空 = 按到期日那天，同 Tauri recurrence.weekdays）
	RecurWeekdays []int `json:"recurWeekdays,omitempty"`
	// 重复任务的这一期被推迟过：原定的时间，下一期从它推算（空 = 没推迟，就按 DueAt）
	PlannedAt time.Time `json:"plannedAt,omitzero"`
	// 提醒档（分钟，0 = 到期时；nil = 只在到期时，空切片 = 不提醒，同 Tauri reminderOffsets）与已发过的提前档
	ReminderOffsets *[]int `json:"reminderOffsets,omitempty"`
	EarlyReminded   []int  `json:"earlyReminded,omitempty"`
	// 苹果提醒事项同步（同 Tauri appleSyncedId / appleSyncOff / appleDone / appleImportItemId / appleTitle / appleNotes / appleDue）
	AppleSyncedID     string  `json:"appleSyncedId,omitempty"`     // 曾成功同步（= 任务 id）
	AppleSyncOff      bool    `json:"appleSyncOff,omitempty"`      // 对端删了：不再同步
	AppleDone         bool    `json:"appleDone,omitempty"`         // 上轮写下的对端完成态
	AppleImportItemID string  `json:"appleImportItemId,omitempty"` // 从对端导入、待补写 URL 的提醒 id
	AppleTitle        *string `json:"appleTitle,omitempty"`        // 三方比较基准（nil = 还没有）
	AppleNotes        *string `json:"appleNotes,omitempty"`
	AppleDue          *string `json:"appleDue,omitempty"`
	// 来源（笔记 / 剪贴卡转来时记下；消息转来的走 Message.LinkedTaskID 反查）
	SourceApp string `json:"sourceApp,omitempty"`
	SourceURL string `json:"sourceUrl,omitempty"`
}

// Postpone 把到期挪到 at，只影响这一期：重复任务记下原定时间，之后的各期不跟着变。
// 改整个系列（到期弹层里手动改日期、提醒事项那边改期）直接写 DueAt 并清掉 PlannedAt。
func (t *Task) Postpone(at time.Time) {
	switch {
	case t.Recurrence == "" || at.IsZero():
		t.PlannedAt = time.Time{}
	case t.PlannedAt.IsZero():
		t.PlannedAt = t.DueAt
	}
	t.DueAt, t.RemindedAt, t.EarlyReminded = at, time.Time{}, nil
}

// planned：这一期原定的时间。
func (t Task) planned() time.Time {
	if t.PlannedAt.IsZero() {
		return t.DueAt
	}
	return t.PlannedAt
}

// TaskReminderOffsetOptions 同 Tauri TASK_REMINDER_OFFSET_OPTIONS（分钟）。
var TaskReminderOffsetOptions = []int{0, 15, 60, 1440, 4320}

// Offsets：提醒档，缺省只在到期时。
func (t Task) Offsets() []int {
	if t.ReminderOffsets == nil {
		return []int{0}
	}
	return *t.ReminderOffsets
}

type ChecklistItem struct {
	ID   string `json:"id"`
	Text string `json:"text"`
	Done bool   `json:"done"`
}

func (s *Store) Tasks() []Task { s.mu.Lock(); defer s.mu.Unlock(); return slices.Clone(s.tasks) }
func (s *Store) TaskSections() []Section {
	s.mu.Lock()
	defer s.mu.Unlock()
	return slices.Clone(s.taskSections)
}
func (s *Store) taskIndex(id string) int {
	return slices.IndexFunc(s.tasks, func(t Task) bool { return t.ID == id })
}

func (s *Store) AddTask(t Task) Task {
	t.Text = strings.TrimSpace(t.Text)
	if t.Text == "" {
		return Task{}
	}
	t.ID, t.CreatedAt = newID(), time.Now()
	if t.Status == "" {
		t.Status = "todo"
	}
	if t.Priority == "" {
		t.Priority = "none"
	}
	if t.Section == "" {
		t.Section = TaskInbox
	}
	_ = s.mutate(func() bool { s.tasks = slices.Insert(s.tasks, 0, t); return true })
	return t
}

func (s *Store) UpdateTask(t Task) error {
	return s.mutate(func() bool {
		i := s.taskIndex(t.ID)
		if i < 0 {
			return false
		}
		if !s.tasks[i].DueAt.Equal(t.DueAt) {
			t.RemindedAt, t.EarlyReminded = time.Time{}, nil // 改了到期时间，允许对新时间重新提醒
		}
		s.tasks[i] = t
		return true
	})
}

// CompleteTask 完成 / 取消完成。带重复规则的任务完成时生成下一期（本期去掉规则）。
func (s *Store) CompleteTask(id string, done bool, now time.Time) (next Task, spawned bool) {
	_ = s.mutate(func() bool {
		i := s.taskIndex(id)
		if i < 0 {
			return false
		}
		t := &s.tasks[i]
		if done {
			t.Status, t.CompletedAt = "done", now
			if due, left, ok := nextDue(*t, now); ok {
				next = *t
				next.ID, next.Status, next.CompletedAt, next.RemindedAt, next.CreatedAt = newID(), "todo", time.Time{}, time.Time{}, now
				next.EarlyReminded = nil
				next.AppleSyncedID, next.AppleSyncOff, next.AppleDone, next.AppleImportItemID = "", false, false, "" // 新一期是新提醒
				next.AppleTitle, next.AppleNotes, next.AppleDue = nil, nil, nil
				next.toOccurrence(due, left, recurDay(*t))
				t.Recurrence, t.RecurBasis, t.RecurUntil, t.RecurCount, t.RecurDay, t.PlannedAt = "", "", time.Time{}, 0, 0, time.Time{}
				s.tasks = slices.Insert(s.tasks, i, next) // 同 Tauri withTaskStatus splice(index)：下一期占原位置，本期顺到其后
				spawned = true
			}
		} else {
			t.Status, t.CompletedAt = "todo", time.Time{}
		}
		return true
	})
	return
}

// toOccurrence：换到 due 那一期。left 是剩余期数，day 是每月 / 每年原定的日。
func (t *Task) toOccurrence(due time.Time, left, day int) {
	t.DueAt, t.PlannedAt, t.RecurCount, t.RecurDay = due, time.Time{}, left, 0
	if day > due.Day() {
		t.RecurDay = day
	}
	t.RemindedAt, t.EarlyReminded = time.Time{}, nil
	t.Checklist = slices.Clone(t.Checklist) // 不能与上一期共享底层数组
	for k := range t.Checklist {
		t.Checklist[k].Done = false
	}
}

// NextOccurrenceOf：现在跳过这一期会到哪一期；没有下一期时 ok 为 false。
func NextOccurrenceOf(t Task, now time.Time) (time.Time, bool) {
	due, _, ok := nextDue(t, now)
	return due, ok
}

// SkipOccurrence 跳过这一期：不算完成，任务直接换到下一期。
func (s *Store) SkipOccurrence(id string, now time.Time) (due time.Time, ok bool) {
	_ = s.mutate(func() bool {
		i := s.taskIndex(id)
		if i < 0 || s.tasks[i].Status == "done" {
			return false
		}
		t := &s.tasks[i]
		var left int
		if due, left, ok = nextDue(*t, now); !ok {
			return false
		}
		t.toOccurrence(due, left, recurDay(*t))
		t.Status = "todo"
		return true
	})
	return due, ok
}

func (s *Store) DeleteTask(id string) (Task, int, bool) {
	var removed Task
	pos, ok := -1, false
	_ = s.mutate(func() bool {
		if pos = s.taskIndex(id); pos < 0 {
			return false
		}
		removed, ok = s.tasks[pos], true
		s.tasks = slices.Delete(s.tasks, pos, pos+1)
		return true
	})
	return removed, pos, ok
}

func (s *Store) RestoreTask(t Task, pos int) error {
	return s.mutate(func() bool {
		if s.taskIndex(t.ID) >= 0 {
			return false
		}
		s.tasks = slices.Insert(s.tasks, min(max(pos, 0), len(s.tasks)), t)
		return true
	})
}

func (s *Store) AddTaskSection(name string) string {
	if name = strings.TrimSpace(name); name == "" {
		return ""
	}
	id := "tsec-" + newID()
	_ = s.mutate(func() bool { s.taskSections = append(s.taskSections, Section{ID: id, Name: name}); return true })
	return id
}

// DueForReminder 返回已到期、未完成、尚未提醒过的任务，并标记已提醒。
func (s *Store) DueForReminder(now time.Time) []Task {
	var due []Task
	_ = s.mutate(func() bool {
		for i := range s.tasks {
			t := &s.tasks[i]
			if t.Status == "done" || t.DueAt.IsZero() {
				continue
			}
			// 同 Tauri taskRemindersDue：到期档用 RemindedAt；提前档只在到期前有效（已逾期不补发「还有 15 分钟」）
			hit := false
			for _, off := range t.Offsets() {
				switch {
				case off == 0:
					if !t.DueAt.After(now) && t.RemindedAt.IsZero() {
						t.RemindedAt, hit = now, true
					}
				case t.DueAt.After(now) && !t.DueAt.Add(-time.Duration(off)*time.Minute).After(now) && !slices.Contains(t.EarlyReminded, off):
					t.EarlyReminded, hit = append(t.EarlyReminded, off), true
				}
			}
			if hit {
				due = append(due, *t)
			}
		}
		return len(due) > 0
	})
	return due
}

// NextOccurrence 按重复规则推进一期；月/年按月末钳制（1/31 → 2/28）。
func NextOccurrence(t time.Time, rule string) time.Time {
	switch rule {
	case "daily":
		return t.AddDate(0, 0, 1)
	case "weekdays":
		n := t.AddDate(0, 0, 1)
		for n.Weekday() == time.Saturday || n.Weekday() == time.Sunday {
			n = n.AddDate(0, 0, 1)
		}
		return n
	case "weekly":
		return t.AddDate(0, 0, 7)
	case "monthly":
		return AddMonthsClamped(t, 1)
	case "yearly":
		return AddMonthsClamped(t, 12)
	}
	return t
}

// NextOccurrenceDays：每周重复且选了星期几时，推进到下一个选中的星期几（同 Tauri weekly weekdays）。
func NextOccurrenceDays(t time.Time, rule string, weekdays []int) time.Time {
	if rule != "weekly" || len(weekdays) == 0 {
		return NextOccurrence(t, rule)
	}
	for i := 1; i <= 7; i++ {
		n := t.AddDate(0, 0, i)
		if slices.Contains(weekdays, int(n.Weekday())) {
			return n
		}
	}
	return t.AddDate(0, 0, 7)
}

// AddMonthsClamped 加月并把日钳制到目标月最后一天。
func AddMonthsClamped(t time.Time, months int) time.Time {
	return addMonthsOnDay(t, months, t.Day())
}

// addMonthsOnDay 加月后落在第 day 日（超出目标月取月末），保留 t 的时刻。
func addMonthsOnDay(t time.Time, months, day int) time.Time {
	y, m, _ := t.Date()
	first := time.Date(y, m+time.Month(months), 1, t.Hour(), t.Minute(), t.Second(), 0, t.Location())
	last := first.AddDate(0, 1, -1).Day()
	return first.AddDate(0, 0, min(day, last)-1)
}

// recurDay：按计划的每月 / 每年重复下一期要落的日，其他规则为 0。RecurDay 只在本期正是它被钳到的月末时有效；
// 用户把本期改到别的日子，就按新的日子算（同没有 RecurDay 时改日期即改整个系列）。
func recurDay(t Task) int {
	if t.RecurBasis != "" || t.Recurrence != "monthly" && t.Recurrence != "yearly" {
		return 0
	}
	return plannedDay(t.planned(), t.RecurDay)
}

// plannedDay：due 停在月末、原定日 day 比它大，就是被小月钳过来的，返回 day；否则就是 due 那天（任务与账单共用）。
func plannedDay(due time.Time, day int) int {
	y, m, d := due.Date()
	if last := time.Date(y, m+1, 0, 0, 0, 0, 0, due.Location()).Day(); day > d && d == last {
		return day
	}
	return d
}

// UpdateTaskSection 改任务分组（名称 / 折叠）。
func (s *Store) UpdateTaskSection(sec Section) error {
	return s.mutate(func() bool {
		i := slices.IndexFunc(s.taskSections, func(x Section) bool { return x.ID == sec.ID })
		if i < 0 || strings.TrimSpace(sec.Name) == "" {
			return false
		}
		s.taskSections[i] = sec
		return true
	})
}

// MoveTaskSection 上移 / 下移任务分组。
func (s *Store) MoveTaskSection(id string, delta int) error {
	return s.mutate(func() bool {
		i := slices.IndexFunc(s.taskSections, func(x Section) bool { return x.ID == id })
		j := i + delta
		if i < 0 || j < 0 || j >= len(s.taskSections) {
			return false
		}
		s.taskSections[i], s.taskSections[j] = s.taskSections[j], s.taskSections[i]
		return true
	})
}

// ReorderTaskSection 把 activeID 移到 overID 的位置（拖动排序，同 ReorderSection）。
func (s *Store) ReorderTaskSection(activeID, overID string) error {
	return s.mutate(func() bool {
		i := slices.IndexFunc(s.taskSections, func(x Section) bool { return x.ID == activeID })
		j := slices.IndexFunc(s.taskSections, func(x Section) bool { return x.ID == overID })
		if i < 0 || j < 0 || i == j {
			return false
		}
		sec := s.taskSections[i]
		s.taskSections = slices.Insert(slices.Delete(s.taskSections, i, i+1), j, sec)
		return true
	})
}

// DeleteTaskSection 删除任务分组（收集箱不可删），其中任务移回收集箱。返回撤销用的函数。
func (s *Store) DeleteTaskSection(id string) (undo func(), ok bool) {
	var sec Section
	var pos int
	var moved []string
	_ = s.mutate(func() bool {
		pos = slices.IndexFunc(s.taskSections, func(x Section) bool { return x.ID == id })
		if pos < 0 || id == TaskInbox {
			return false
		}
		sec = s.taskSections[pos]
		s.taskSections = slices.Delete(s.taskSections, pos, pos+1)
		for i := range s.tasks {
			if s.tasks[i].Section == id {
				s.tasks[i].Section = TaskInbox
				moved = append(moved, s.tasks[i].ID)
			}
		}
		ok = true
		return true
	})
	if !ok {
		return nil, false
	}
	return func() {
		_ = s.mutate(func() bool {
			s.taskSections = slices.Insert(s.taskSections, min(pos, len(s.taskSections)), sec)
			for i := range s.tasks {
				if slices.Contains(moved, s.tasks[i].ID) {
					s.tasks[i].Section = id
				}
			}
			return true
		})
	}, true
}

// NewChecklistItem 生成检查项。
func NewChecklistItem(text string) ChecklistItem {
	return ChecklistItem{ID: "ck-" + newID(), Text: strings.TrimSpace(text)}
}

// MoveTask 把任务移到 beforeID 之前（beforeID 为空则放到 section 末尾），并归入对应分组。
func (s *Store) MoveTask(id, section, beforeID string) error {
	return s.mutate(func() bool {
		i := s.taskIndex(id)
		if i < 0 || id == beforeID {
			return false
		}
		t := s.tasks[i]
		s.tasks = slices.Delete(s.tasks, i, i+1)
		at := len(s.tasks)
		if j := s.taskIndex(beforeID); beforeID != "" && j >= 0 {
			at, section = j, s.tasks[j].Section
		} else {
			for k := len(s.tasks) - 1; k >= 0; k-- {
				if s.tasks[k].Section == section {
					at = k + 1
					break
				}
			}
		}
		t.Section = section
		s.tasks = slices.Insert(s.tasks, at, t)
		return true
	})
}

// nextDue：完成（或跳过）本期后下一期的到期时间与剩余期数。从本期原定的时间推，已经过去的各期不再补、也算用掉的期数；
// 从完成时算起的保留原定的时刻；超过结束日或期数用完时不再生成。
func nextDue(t Task, completed time.Time) (due time.Time, left int, ok bool) {
	if t.Recurrence == "" || t.DueAt.IsZero() {
		return time.Time{}, 0, false
	}
	base, day := t.planned(), recurDay(t)
	if t.RecurBasis == "completion" {
		base = time.Date(completed.Year(), completed.Month(), completed.Day(), base.Hour(), base.Minute(), 0, 0, base.Location())
	}
	months := 1
	if t.Recurrence == "yearly" {
		months = 12
	}
	for left = t.RecurCount; left != 1; {
		if left > 0 {
			left--
		}
		if due = NextOccurrenceDays(base, t.Recurrence, t.RecurWeekdays); day > 0 { // 回到原定日，不沿用上期被小月钳过的日
			due = addMonthsOnDay(base, months, day)
		}
		if !t.RecurUntil.IsZero() {
			y, m, d := t.RecurUntil.Date()
			if due.After(time.Date(y, m, d, 23, 59, 59, 0, due.Location())) {
				return time.Time{}, 0, false
			}
		}
		if due.After(completed) || !due.After(base) { // 后一半：不认得的规则推不动，不能一直转
			return due, left, true
		}
		base = due
	}
	return time.Time{}, 0, false
}

// SnoozeTasks 稍后提醒（同 Tauri snoozeTasks）：到期改到 now+minutes，清掉已提醒标记，返回新的到期时刻。
func (s *Store) SnoozeTasks(ids []string, minutes int, now time.Time) time.Time {
	at := now.Add(time.Duration(max(1, minutes)) * time.Minute)
	_ = s.mutate(func() bool {
		changed := false
		for i := range s.tasks {
			if slices.Contains(ids, s.tasks[i].ID) {
				s.tasks[i].Postpone(at)
				changed = true
			}
		}
		return changed
	})
	return at
}
