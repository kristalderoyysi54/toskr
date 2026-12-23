package main

import (
	"strings"
	"time"

	"github.com/egoist/mygo/transfer"
	"github.com/egoist/mygo/ui"

	"github.com/toskr/native/internal/diag"
	"github.com/toskr/native/internal/store"
)

// 从别的应用把选中的文字拖到侧脊的「笔记」「任务」格：直接存，不用先打开卡片（用户 2026-12-22）。

var fuseDropFormats = transfer.DropOptions{Formats: []transfer.Format{transfer.Text}}

// fuseSpineDrop 让一格接收拖来的文字；over = 正拖在它上面，tip 是这时的提示。
func (a *app) fuseSpineDrop(b ui.Element, icon string) (over bool, tip string) {
	if icon != "notebook-pen" && icon != "list-todo" {
		return false, ""
	}
	if d, ok := ui.DropData(b, fuseDropFormats); ok {
		for _, it := range d.Data.Items() {
			if raw, err := it.Read(transfer.Text); err == nil && a.fuseDropText(icon, string(raw)) {
				break
			}
		}
	}
	_, over = ui.DataDragOver(b, fuseDropFormats)
	if icon == "list-todo" {
		return over, trAs("松开建成任务", "Drop to add a task")
	}
	return over, trAs("松开存成笔记", "Drop to save a note")
}

// fuseDropText 把拖来的文字存成笔记（进捕获分组，同划词捕获）或任务（第一行当标题，认得出时间；整段放进备注）。
func (a *app) fuseDropText(icon, raw string) bool {
	body := strings.TrimSpace(a.captureRestoreAliases(raw))
	if body == "" {
		return false
	}
	if icon == "list-todo" {
		first, _, more := strings.Cut(body, "\n")
		title := preview(strings.TrimSpace(first), 80)
		off := a.taskQuickOff
		a.taskQuickOff = nil // 速记框里点掉的识别片不管这条
		t := a.quickTask(title)
		a.taskQuickOff = off
		if more || title != strings.TrimSpace(first) {
			t.Note = body
		}
		t = a.store.AddTask(t)
		if t.ID == "" {
			a.showHUD("warn", tr("无法保存更改"))
			return false
		}
		msg := preview(t.Text, 40)
		if !t.DueAt.IsZero() {
			msg += " · " + dueBadge(t.DueAt, a.now())
		}
		diag.Push("融合: 拖文字到侧脊建任务 %d 字符", len([]rune(body)))
		a.showHUDUndo("added", msg, func() { a.store.DeleteTask(t.ID) })
		return true
	}
	n := store.Note{Section: a.captureSection(), Text: body}
	if from, ok := a.sys.Frontmost(); ok && from.PID != a.sys.SelfPID() {
		n.SourceApp, n.BundleID = from.Name, from.BundleID
	}
	note, dup, err := a.store.Add(n)
	if err != nil {
		a.showHUD("warn", tr("保存失败：")+errText(err))
		return false
	}
	diag.Push("融合: 拖文字到侧脊存笔记 %d 字符 dup=%v", len([]rune(body)), dup)
	if dup {
		a.showHUD("duplicate", preview(note.Text, 40))
	} else {
		a.flashID, a.flashAt = note.ID, time.Time{}
		a.showHUDUndo("added", preview(note.Text, 40), func() {
			a.store.Delete(note.ID)
			a.reload()
		})
	}
	a.hudTarget = note.ID
	a.hudSrc, a.hudTag = n.BundleID, captureTag(note)
	return true
}
