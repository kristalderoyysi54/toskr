package main

import (
	"crypto/sha256"
	"slices"

	"github.com/egoist/mygo/ui"
	"github.com/toskr/native/internal/macos"
	"github.com/toskr/native/internal/store"
)

// 仅在本次融合内保留引用。离开融合就断开窗口身份，不能按 PID、标题或复用的窗口号找回。
type fuseOutbox struct {
	slot *fuseSlot
	name string
	refs []fuseOutRef
}

type fuseOutRef struct {
	id  string
	sum [32]byte
}

func outRef(n store.Note) fuseOutRef {
	return fuseOutRef{n.ID, sha256.Sum256([]byte(n.Kind + "\x00" + sendSig(n)))}
}

func (a *app) outNote(id string) (store.Note, bool) {
	n, ok := a.store.Note(id)
	return n, ok && !n.Blur && !a.sectionBlurred(n.Section)
}

func (t *fuseTools) outboxFor(s *fuseSlot) *fuseOutbox {
	for _, q := range t.outbox {
		if s != nil && q.slot == s {
			return q
		}
	}
	return nil
}

func (t *fuseTools) dropOutbox(q *fuseOutbox) {
	t.outbox = slices.DeleteFunc(t.outbox, func(x *fuseOutbox) bool { return x == q })
}

func (q *fuseOutbox) add(ref fuseOutRef) {
	if !slices.ContainsFunc(q.refs, func(x fuseOutRef) bool { return x.id == ref.id }) {
		q.refs = append(q.refs, ref)
	}
}

func (a *app) fuseQueueFor(s *fuseSlot, notes []store.Note) {
	f := a.fuse
	if f == nil || !slices.Contains(f.slots, s) || s.own != nil || len(notes) == 0 {
		return
	}
	t := &f.tools
	q := t.outboxFor(s)
	if q == nil {
		q = &fuseOutbox{slot: s, name: s.App}
	}
	before := len(q.refs)
	for _, n := range notes {
		if cur, ok := a.outNote(n.ID); ok && outRef(cur) == outRef(n) {
			q.add(outRef(n))
		}
	}
	if len(q.refs) == before {
		a.showHUD("info", trAs("卡片已在待发中或不可用", "Already queued or unavailable"))
		return
	}
	if before == 0 {
		t.outbox = append(t.outbox, q)
	}
	a.showHUD("ok", s.App+trAs(" · 已放入待发，打开工具核对", " · Queued. Review in Tools"))
}

func (t *fuseTools) retargetOutbox(q *fuseOutbox, s *fuseSlot) {
	if dst := t.outboxFor(s); dst != nil {
		if dst == q {
			return
		}
		for _, ref := range q.refs {
			dst.add(ref)
		}
		t.dropOutbox(q)
	} else {
		q.slot, q.name = s, s.App
	}
}

// 确认条打开期间仍可能换窗、删卡或修改内容。提交前再次核对当初的同一组引用。
func (a *app) outboxNotes(q *fuseOutbox) []store.Note {
	f, s := a.fuse, q.slot
	if f == nil || s == nil || s != f.cur || s.away || !slices.Contains(f.slots, s) {
		return nil
	}
	current := f.tools.outboxFor(s)
	if current == nil || !slices.Equal(current.refs, q.refs) {
		return nil
	}
	if pid, ok := f.host.Owner(s.ID); !ok || pid != s.PID {
		return nil
	}
	var notes []store.Note
	for _, ref := range q.refs {
		n, ok := a.outNote(ref.id)
		if !ok || ref != outRef(n) {
			return nil
		}
		notes = append(notes, n)
	}
	return notes
}

func (a *app) reviewOutbox(q *fuseOutbox) {
	f, s := a.fuse, q.slot
	if f == nil || s == nil || s.away || !slices.Contains(f.slots, s) || f.shot || f.resize != nil || f.railSort.active != "" || a.fuseDropBusy() || a.fanout != nil {
		a.showHUD("info", trAs("暂时无法核对待发，请稍后再试", "Cannot review this queue right now"))
		return
	}
	if f.cur != s {
		a.fuseSwitch(s)
		return // 收起的横排可能异步展开。必须在目标窗口重新点一次核对。
	}
	notes := a.outboxNotes(q)
	if len(notes) == 0 || !a.adoptTarget(macos.AppInfo{PID: s.PID, BundleID: s.Bundle, Name: s.App}) || a.deliveryWindow() != s.ID {
		a.showHUD("warn", trAs("窗口或卡片已变化，请重新核对", "Window or card changed. Review again."))
		return
	}
	a.forceCheck = true
	a.send(notes)
	a.forceCheck = false
	if len(a.pending) > 0 {
		a.draftTarget.outbox = &fuseOutbox{slot: s, refs: slices.Clone(q.refs)}
	}
}

func (a *app) fuseOutboxView(c *ui.Context, k tokens, q *fuseOutbox, num int) {
	f := a.fuse
	t := &f.tools
	key := "outbox-" + itoa(num)
	todayCard(c, k, key, func() {
		s := q.slot
		valid := s != nil && slices.Contains(f.slots, s)
		ui.Row(c).FillWidth().Gap(6).AlignItems(ui.Center).Children(func() {
			licon(c, "send", 15, fuseBlue(k))
			title := q.name + trAs(" · 窗口已离开", " · Window closed")
			ink := k.amberText
			if valid {
				title = "· " + s.App + " #" + itoa(slices.Index(f.slots, s)+1)
				if s.Title != "" && s.Title != s.App {
					title += " · " + s.Title
				}
				ink = k.fg
			}
			text(c, trAs("待发 ", "Queue ")+itoa(len(q.refs))+trAs(" 条", ""), 12, 17, 600, k.fg)
			tipOf(c, text(c, clipRunes(title, 42), 12, 17, 500, ink).Grow(1).Basis(0).SingleLine(), title)
			more := ghostIconButton(c, k, key+"-target", "ellipsis", trAs("更换待发窗口", "Change destination"), 22, 14, false, true)
			more.PopoverMenuButton(func(m *ui.Menu) {
				for i, dest := range f.slots {
					if dest.own != nil {
						continue
					}
					opt := m.Item(itoa(i+1) + " · " + dest.App).ID(key + "-" + itoa(i)).Checked(dest == s)
					if dest.Title != "" {
						opt.Subtitle(clipRunes(dest.Title, 42))
					}
					if opt.Chosen() {
						t.retargetOutbox(q, dest)
						a.fuseToolsRepaint()
					}
				}
			}, ui.PopoverMenuButtonOptions{At: ui.AnchorBottomEnd, Self: ui.AnchorTopEnd})
		})
		ready := true
		for i, ref := range slices.Clone(q.refs) {
			n, ok := a.outNote(ref.id)
			changed := ok && outRef(n) != ref
			ready = ready && ok && !changed
			remove := false
			ui.Row(c).Key(key + ref.id).FillWidth().AlignItems(ui.Center).Gap(4).Children(func() {
				text(c, itoa(i+1), 11, 16, 500, k.muted)
				name, ink := trAs("卡片已移除或隐藏", "Removed or hidden"), k.amberText
				if ok {
					name, ink = fuseNoteName(n), k.fg
					if name == "" {
						name = trAs("图片", "Image")
					}
					if changed {
						name = trAs("已修改 · ", "Changed · ") + name
						ink = k.amberText
					}
				}
				text(c, name, 12, 17, 450, ink).Grow(1).Basis(0).SingleLine()
				if changed && fuseRuleLink(c, k, key+"-update-"+ref.id, trAs("采用新版", "Use latest")) {
					q.refs[i] = outRef(n)
				}
				if i > 0 && a.iconButton(c, k, "chevron-up", 22, 14, trAs("上移", "Move up")) {
					q.refs[i], q.refs[i-1] = q.refs[i-1], q.refs[i]
				}
				if i+1 < len(q.refs) && a.iconButton(c, k, "chevron-down", 22, 14, trAs("下移", "Move down")) {
					q.refs[i], q.refs[i+1] = q.refs[i+1], q.refs[i]
				}
				remove = a.iconButton(c, k, "x", 22, 14, trAs("移出待发", "Remove from queue"))
			})
			if remove {
				q.refs = slices.Delete(q.refs, i, i+1)
				if len(q.refs) == 0 {
					t.dropOutbox(q)
				}
				a.fuseToolsRepaint()
				return
			}
		}
		switch {
		case !valid:
			fuseTip(c, k, trAs("请从右上角菜单重新指定窗口。", "Choose a new destination from the menu."))
		case s.away:
			fuseTip(c, k, trAs("请先把目标窗口移回当前桌面。", "Bring the window to this desktop."))
		case !ready:
			fuseTip(c, k, trAs("更新或移除有变化的卡片后再核对。", "Update or remove changed cards to continue."))
		case s != f.cur:
			if fuseAreaLink(c, k, key+"-switch", "arrow-up-right", trAs("切到目标窗口核对", "Switch to review")) {
				a.reviewOutbox(q)
			}
		default:
			if fuseConfirm(c, k, trAs("检查后发送给 ", "Review before sending to ")+s.App) {
				a.reviewOutbox(q)
			}
		}
	})
}
