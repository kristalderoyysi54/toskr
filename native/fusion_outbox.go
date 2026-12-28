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
	id         string
	sum        [32]byte
	tmpl, mode string // 发送时转进来的：当时选的模板、输出格式
}

func outRef(n store.Note) fuseOutRef {
	return fuseOutRef{id: n.ID, sum: outSum(n)}
}

func outSum(n store.Note) [32]byte { return sha256.Sum256([]byte(n.Kind + "\x00" + sendSig(n))) }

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

func (a *app) fuseQueueFor(s *fuseSlot, notes []store.Note) { a.fuseQueueAs(s, notes, "", "") }

func (a *app) fuseQueueAs(s *fuseSlot, notes []store.Note, tmpl, mode string) {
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
		if cur, ok := a.outNote(n.ID); ok && outSum(cur) == outSum(n) {
			q.add(fuseOutRef{n.ID, outSum(n), tmpl, mode})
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

// 确认条打开期间仍可能换窗、删卡或修改内容。提交前再次核对当初的同一组引用：q 是待发里排在最前面的几条。
func (a *app) outboxNotes(q *fuseOutbox) []store.Note {
	f, s := a.fuse, q.slot
	if f == nil || s == nil || s != f.cur || s.away || !slices.Contains(f.slots, s) {
		return nil
	}
	current := f.tools.outboxFor(s)
	if n := len(q.refs); current == nil || n > len(current.refs) || !slices.Equal(current.refs[:n], q.refs) {
		return nil
	}
	if pid, ok := f.host.Owner(s.ID); !ok || pid != s.PID {
		return nil
	}
	var notes []store.Note
	for _, ref := range q.refs {
		n, ok := a.outNote(ref.id)
		if !ok || ref.sum != outSum(n) {
			return nil
		}
		notes = append(notes, n)
	}
	return notes
}

// outboxSent：发出去的那几条从待发里去掉，其余留着。
func (a *app) outboxSent(sent *fuseOutbox) {
	if a.fuse == nil || sent == nil {
		return
	}
	t := &a.fuse.tools
	if q := t.outboxFor(sent.slot); q != nil {
		q.refs = slices.DeleteFunc(q.refs, func(r fuseOutRef) bool { return slices.Contains(sent.refs, r) })
		if len(q.refs) == 0 {
			t.dropOutbox(q)
		}
		a.fuseToolsRepaint()
	}
}

// reviewOutbox：把 q 里最前面的 count 条拿去预检。不止一条时合成一段发。
func (a *app) reviewOutbox(q *fuseOutbox, count int) {
	f, s := a.fuse, q.slot
	if f == nil || s == nil || s.away || !slices.Contains(f.slots, s) || f.shot || f.resize != nil || f.railSort.active != "" || a.fuseDropBusy() || a.fanout != nil {
		a.showHUD("info", trAs("暂时无法核对待发，请稍后再试", "Cannot review this queue right now"))
		return
	}
	if f.cur != s {
		a.fuseSwitch(s)
		return // 收起的横排可能异步展开。必须在目标窗口重新点一次核对。
	}
	part := &fuseOutbox{slot: s, refs: slices.Clone(q.refs[:min(count, len(q.refs))])}
	notes := a.outboxNotes(part)
	if len(notes) == 0 || !a.adoptTarget(macos.AppInfo{PID: s.PID, BundleID: s.Bundle, Name: s.App}) || a.deliveryWindow() != s.ID {
		a.showHUD("warn", trAs("窗口或卡片已变化，请重新核对", "Window or card changed. Review again."))
		return
	}
	a.forceCheck, a.sendMode = true, part.refs[0].mode
	a.sendT(notes, part.refs[0].tmpl)
	a.forceCheck = false
	if len(a.pending) > 0 {
		a.draftTarget.outbox = part
	} else {
		a.sendMode = ""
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
			changed := ok && outSum(n) != ref.sum
			ready = ready && ok && !changed
			remove := false
			row := ui.Row(c).Key(key + ref.id).FillWidth().Height(24).AlignItems(ui.Center).Gap(4)
			row.Children(func() {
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
					q.refs[i].sum = outSum(n)
				}
				// 平时写轮到谁，指针移上来换成调整顺序的按钮；两样叠在一处，名字的宽度不变
				over, show := row.Hovered(), float32(0)
				if over {
					show = 1
				}
				ui.Box(c).Shrink(0).Children(func() {
					ui.Row(c).MinWidth(outChipW).Justify(ui.End).Gap(4).Opacity(show).Children(func() {
						if i > 0 && a.iconButton(c, k, "chevron-up", 22, 14, trAs("上移", "Move up")) {
							q.refs[i], q.refs[i-1] = q.refs[i-1], q.refs[i]
						}
						if i+1 < len(q.refs) && a.iconButton(c, k, "chevron-down", 22, 14, trAs("下移", "Move down")) {
							q.refs[i], q.refs[i+1] = q.refs[i+1], q.refs[i]
						}
						remove = a.iconButton(c, k, "x", 22, 14, trAs("移出待发", "Remove from queue"))
					})
					if !over {
						outTurn(c, k, i == 0)
					}
				})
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
				a.reviewOutbox(q, 1)
			}
		case len(q.refs) == 1:
			if fuseConfirm(c, k, trAs("检查后发送给 ", "Review before sending to ")+s.App) {
				a.reviewOutbox(q, 1)
			}
		default:
			if fuseConfirm(c, k, trAs("发第 1 条", "Send the first one")) {
				a.reviewOutbox(q, 1)
			}
			first := q.refs[0]
			if slices.ContainsFunc(q.refs, func(r fuseOutRef) bool { return r.tmpl != first.tmpl || r.mode != first.mode }) {
				return // 模板或格式不一样，合不到一起
			}
			ui.Row(c).FillWidth().Justify(ui.Center).Children(func() {
				if fuseRuleLink(c, k, key+"-all", trAs("合并成一条发", "Send all as one message")) {
					a.reviewOutbox(q, len(q.refs))
				}
			})
		}
	})
}

const outChipW = 62

// outTurn：这一条轮到了没有。一次发一条，后面的等这一轮做完再发。
func outTurn(c *ui.Context, k tokens, next bool) {
	label, fg, bg := trAs("等这轮做完", "After this turn"), k.muted, k.track
	if next {
		label, fg, bg = trAs("下一条", "Next"), fuseBlue(k), fuseBlue(k).Alpha(.12)
	}
	ui.Row(c).Absolute().Right(0).Top(2).Height(18).Padding(0, 6).Radius(rr(5)).AlignItems(ui.Center).Background(bg).PassThrough().
		Children(func() { text(c, label, 10, 14, 500, fg).SingleLine() })
}
