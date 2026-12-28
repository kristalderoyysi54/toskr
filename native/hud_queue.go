package main

import (
	"fmt"
	"slices"
	"strings"
	"time"

	"github.com/toskr/native/internal/diag"
	"github.com/toskr/native/internal/store"
)

// ---- ⌘Z：最近几步都能撤 ----

const (
	undoMax = 10
	undoFor = 10 * time.Minute
)

// undoStep 是一步可撤销的操作。
type undoStep struct {
	id    int
	text  string // 气泡上写的那句
	fn    func()
	at    time.Time
	queue bool          // 按条恢复的（删除、清理、标完成、移动、归组）：后面又有别的操作也还能撤
	stale func() bool   // 自带时限的（退出融合 30 秒）
	keep  func() string // 做完之后又有了别的改动，撤了会连着丢掉：返回非空就不撤，把这句话告诉用户
}

// showHUDStep 同 showHUDUndo，但这一步可以排队：后面又弹了别的可撤销气泡，⌘Z 也能一直撤到它。
// 只给按条恢复的操作用——整份写回的，撤得晚了会盖掉之后的修改。
func (a *app) showHUDStep(kind, text string, undo func()) {
	a.showHUDUndo(kind, text, undo)
	if n := len(a.undoLog); n > 0 {
		a.undoLog[n-1].queue = true
	}
}

// pushUndo 记一步（undo 为空 = 气泡没有撤销，之前的几步不动）。不能排队的只有在最后一步时才能撤，所以这里先去掉它们。
func (a *app) pushUndo(kind, text string, undo func()) {
	a.hudUndo, a.hudStep = undo, 0
	if undo == nil {
		return
	}
	a.undoLog = slices.DeleteFunc(a.undoLog, func(s undoStep) bool { return !s.queue })
	a.undoLog = append(a.undoLog[max(0, len(a.undoLog)-undoMax+1):], undoStep{text: hudTitle(kind, text, 1), fn: undo, at: a.now()})
	a.undoSeq++
	a.hudStep = a.undoSeq
	a.undoLog[len(a.undoLog)-1].id = a.hudStep
}

// undoExpires：给刚记下的那一步加自己的时限。
func (a *app) undoExpires(stale func() bool) {
	if n := len(a.undoLog); n > 0 {
		a.undoLog[n-1].stale = stale
	}
}

// showAddedNote：收进一张卡的气泡（kind added），连着收几张能一张一张往回撤。
// 收进来之后改过正文、或者已经合并走的不删，免得连改动一起丢掉。
func (a *app) showAddedNote(n store.Note, msg string) {
	a.showHUDStep("added", msg, func() {
		a.store.Delete(n.ID)
		a.reload()
	})
	a.undoKeeps(a.addedText(n), a.sinceAdded(n))
	a.hudCatch(hudCaught{kind: "note", id: n.ID, text: msg, state: a.sinceAdded(n), file: n.Section == store.SectionInbox && len(a.allFileTargets()) > 0})
}

// sinceAdded：收进来之后，那张卡还在不在、改过没有。
func (a *app) sinceAdded(n store.Note) func() (gone, edited bool) {
	return func() (gone, edited bool) {
		cur, ok := a.store.Note(n.ID)
		return !ok, cur.Text != n.Text || cur.ImageFile != n.ImageFile || !slices.Equal(cur.Blocks, n.Blocks)
	}
}

// showAddedTask：同 showAddedNote，收进来的是任务。改过内容、时间或已经完成的不删。
func (a *app) showAddedTask(t store.Task, msg string) {
	a.showHUDStep("added", msg, func() { a.store.DeleteTask(t.ID) })
	state := func() (gone, edited bool) {
		cur, ok := a.taskByID(t.ID)
		return !ok, cur.Text != t.Text || cur.Note != t.Note || cur.Status != t.Status || !cur.DueAt.Equal(t.DueAt) || len(cur.Checklist) != len(t.Checklist)
	}
	a.undoKeeps(t.Text, state)
	a.hudCatch(hudCaught{kind: "task", id: t.ID, text: msg, state: state})
}

// undoKeeps：刚记下的那一步收进了 what。提示里写得出是哪条；撤之前先看它还在不在、改过没有。
func (a *app) undoKeeps(what string, state func() (gone, edited bool)) {
	n := len(a.undoLog)
	if n == 0 {
		return
	}
	s, name := &a.undoLog[n-1], preview(what, 8)
	s.text += " · " + name
	s.keep = func() string {
		gone, edited := state()
		switch {
		case gone:
			return fmt.Sprintf(tr("「%s」已经不在了"), name)
		case edited:
			return fmt.Sprintf(tr("「%s」改过了，留着没删"), name)
		}
		return ""
	}
}

// hudUndoNow：点了气泡上的「撤销」。
func (a *app) hudUndoNow() {
	fn, why := a.hudUndo, ""
	if i := slices.IndexFunc(a.undoLog, func(s undoStep) bool { return s.id == a.hudStep }); i >= 0 && a.undoLog[i].keep != nil {
		why = a.undoLog[i].keep()
	}
	a.dropHUDUndo()
	if why != "" {
		a.showHUDForce("info", why)
		return
	}
	a.showHUDForce("undone", tr("已撤销"))
	fn()
}

// dropHUDUndo：当前气泡的撤销用掉了（点了「撤销」，或换成了别的做法）。
func (a *app) dropHUDUndo() {
	a.forgetUndo(a.hudStep)
	a.hudUndo, a.hudStep = nil, 0
}

func (a *app) forgetUndo(id int) {
	a.undoLog = slices.DeleteFunc(a.undoLog, func(s undoStep) bool { return s.id == id })
}

// undoLast：⌘Z。撤最近一步；过时的跳过不执行。
func (a *app) undoLast() {
	now := a.now()
	a.undoLog = slices.DeleteFunc(a.undoLog, func(s undoStep) bool {
		return now.Sub(s.at) > undoFor || s.stale != nil && s.stale()
	})
	n := len(a.undoLog)
	if n == 0 {
		return
	}
	s := a.undoLog[n-1]
	a.undoLog = a.undoLog[:n-1]
	a.hudUndo, a.hudStep = nil, 0
	why := ""
	if s.keep != nil {
		why = s.keep()
	}
	if why != "" {
		a.showHUD("info", why)
	} else {
		s.fn()
		a.showHUD("undone", tr("已撤销：")+s.text)
	}
	if len(a.undoLog) > 0 && !a.store.Settings().Stealth {
		a.hudSub = tr("再按 ⌘Z 撤销上一步")
	}
}

// ---- 到期任务：处理完之前一直在 ----

type dueItem struct {
	id, text string
	at       time.Time // 提醒时的到期时间：改过期就不算这一次的了
}

// showDueHUD：任务到期气泡（隐身模式下也显示：这是用户自己设的提醒）。新到期的并进还没处理的里面。
func (a *app) showDueHUD(text string, ids []string) {
	for _, id := range ids {
		t, ok := a.taskByID(id)
		if !ok {
			continue
		}
		it := dueItem{id, preview(t.Text, 24), t.DueAt}
		if len(ids) == 1 {
			it.text = text
		}
		a.duePend = append(slices.DeleteFunc(a.duePend, func(x dueItem) bool { return x.id == id }), it)
	}
	if a.hud != nil && a.hud.IsVisible() && a.hudHover && a.hudKind != "due" {
		return // 鼠标正停在别的气泡上（要点「撤销」）：等它收起再出来
	}
	a.raiseDue()
}

// raiseDue：按还没处理的到期任务出气泡；任务都处理完了再轮到账单。
func (a *app) raiseDue() {
	a.pruneDue()
	if a.shot != nil || a.raiseDrops() { // 正在截图：截完再出（endShot）；命令行放进来的攒着没说，先说它
		return
	}
	if len(a.duePend) == 0 {
		a.raiseBills()
		return
	}
	a.showHUDForce("due", "")
	a.fillDue()
	if a.hud != nil {
		a.hud.SetSize(hudW, hudH+28)
	}
}

// fillDue：气泡的字和任务跟着 duePend 走。
func (a *app) fillDue() {
	a.hudDue, a.hudSub, a.hudText = nil, "", a.duePend[0].text
	var names []string
	for _, x := range a.duePend {
		a.hudDue, names = append(a.hudDue, x.id), append(names, x.text)
	}
	if len(names) > 1 {
		a.hudText, a.hudSub = trn("%d 个任务到期", len(names)), strings.Join(names, tr("、"))
		if slices.ContainsFunc(a.duePend, func(x dueItem) bool { return x.at.After(a.now()) }) { // 有提前提醒的：还没到期
			a.hudText = trn("%d 个任务提醒", len(names))
		}
	}
}

// pruneDue：做完、改期、删掉的去掉；返回有没有变。
func (a *app) pruneDue() bool {
	n := len(a.duePend)
	a.duePend = slices.DeleteFunc(a.duePend, func(x dueItem) bool {
		t, ok := a.taskByID(x.id)
		return !ok || t.Status == "done" || !t.DueAt.Equal(x.at)
	})
	return len(a.duePend) != n
}

// syncDue：任务、账单变了（reload）——正挂着的到期气泡跟着减，全处理完就收起。
func (a *app) syncDue() {
	a.syncBills()
	if len(a.duePend) == 0 || !a.pruneDue() || a.hudKind != "due" || len(a.hudDue) == 0 {
		return
	}
	if len(a.duePend) == 0 {
		diag.Push("到期气泡: 任务都处理了，收起")
		a.dismissHUD()
		return
	}
	a.fillDue()
	if a.hud != nil {
		a.hud.Invalidate()
	}
}

// hudGone：气泡收起之后——还有没处理的到期任务就再出来。
func (a *app) hudGone() {
	a.hudKind = ""
	a.raiseDue()
}

// closeHUD：用户自己关掉（或点开看了）气泡：里面挂着的提醒算处理过了。
func (a *app) closeHUD() {
	if len(a.hudDue) > 0 {
		a.duePend = nil
	}
	if len(a.hudBills) > 0 {
		a.billPend = nil
	}
	a.fusePingClosed()
	a.dismissHUD()
}
