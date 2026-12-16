package main

import (
	"slices"

	"github.com/egoist/mygo/ui"

	"github.com/toskr/native/internal/diag"
)

// 笔记窗的把手与暂存（用户 2026-12-16，参照 Dia 分屏窗格左上角的把手）：
//   - 停在融合里的笔记窗左上角一枚 ⠿ 把手。按住拖：窗口不动，舞台上走并排的替身（同按标题栏拖，fusion_split_swap.go），
//     对着别的位置松手换过去，拖出外框移出并排；拖到右侧侧脊上松手 = 暂存
//   - 暂存：笔记窗从舞台拿下来、窗口藏起，其余各扇等分补上；侧脊上多一格（标题 + 图标），点它放回舞台、和当前窗口并排，
//     悬停出 ✕ 关掉。只有笔记能暂存，应用的窗口没有把手
//   - 最多暂存 fuseStashMax 条，再多关掉最早那条（内容随关窗保存）；退出融合时暂存的随之关掉

const fuseStashMax = 5

// fuseGripStart：按下了笔记窗 pane 的把手。
func (a *app) fuseGripStart(pane *detailPane) {
	f := a.fuse
	s := a.fuseOwnSlot(pane)
	if f == nil || s == nil || f.grip != nil || !slices.Contains(f.slots, s) || f.placing || f.resize != nil || f.shot || a.fuseDropBusy() {
		return
	}
	f.grip = s
	if p := f.split; p.has(s) && !p.live {
		i := p.index(s)
		pt, fr := fuseCursor(), p.frames[i]
		p.dragged = s
		p.grab = ui.Point{X: float32(float64(pt.X) - fr.X), Y: float32(float64(pt.Y) - fr.Y)}
		a.fuseSplitDragTrack(p, i)
	}
	a.fuseGripOver()
	diag.Push("融合: 按住笔记窗 %d 的把手", s.ID)
}

// fuseGripTick：按着把手的一拍（约 0.1 秒）；松手时按最后一拍的落点处理。
func (a *app) fuseGripTick() {
	f := a.fuse
	s := f.grip
	p := f.split
	in := p.has(s) && p.dragged == s
	if !slices.Contains(f.slots, s) { // 拖着的时候它没了（关掉、融合在收拾）
		a.fuseGripEnd(p, in)
		return
	}
	if fuseMouseDown() {
		if in {
			a.fuseSplitDragTrack(p, p.index(s))
		}
		a.fuseGripOver()
		return
	}
	stash := f.stashHot
	a.fuseGripEnd(p, false)
	switch {
	case stash:
		if in {
			a.fuseSplitDragReset(p)
		}
		a.fuseStash(s)
	case !in:
	case p.out:
		a.fuseSplitDragReset(p)
		a.fuseSplitDraggedOut(s)
	case p.to != p.index(s) || p.stood: // 画过替身：原位松手也由替身过渡回去
		a.fuseSplitSwap(p, s, p.frames[p.index(s)])
	default:
		a.fuseSplitDragReset(p)
	}
}

// fuseGripEnd：这次按把手结束，清掉状态（reset：顺带清掉并排的拖动状态）。
func (a *app) fuseGripEnd(p *fuseSplit, reset bool) {
	f := a.fuse
	f.grip, f.stashHot = nil, false
	if reset {
		a.fuseSplitDragReset(p)
	}
	a.fuseRepaint()
}

// fuseGripOver：光标在不在右侧侧脊上（暂存的落点）。融合里只剩这一扇时不能暂存（暂存了融合就空了）。
func (a *app) fuseGripOver() {
	f := a.fuse
	pt := fuseCursor()
	spine := fusePanelRect(f.frame, fuseSpineW, false)
	hot := len(f.slots) > 1 && !fuseOutside(pt, spine)
	if hot != f.stashHot {
		f.stashHot = hot
		a.fuseRepaint()
	}
}

// fuseStash：把笔记那扇从舞台拿下来暂存（窗口藏起，侧脊上多一格）。
func (a *app) fuseStash(s *fuseSlot) {
	f := a.fuse
	if s.own == nil || len(f.slots) < 2 || !slices.Contains(f.slots, s) {
		return
	}
	s.own.win.Hide()
	a.fuseDetach(s, "暂存", false)
	if a.fuse != f {
		return
	}
	f.stash = append(f.stash, s)
	if len(f.stash) > fuseStashMax {
		old := f.stash[0]
		f.stash = f.stash[1:]
		old.own.win.Close()
		a.showHUD("info", tr("暂存最多 5 条，已关掉最早的一条"))
	}
	diag.Push("融合: 暂存笔记窗 %d，暂存共 %d 条", s.ID, len(f.stash))
	a.fuseRepaint()
}

// fuseUnstash：把暂存的笔记放回舞台，和当前窗口并排。融合正忙时留在暂存里。
func (a *app) fuseUnstash(s *fuseSlot) {
	f := a.fuse
	i := slices.Index(f.stash, s)
	if i < 0 {
		return
	}
	f.stash = slices.Delete(f.stash, i, i+1)
	w := s.own.win
	if !a.fuseDockOwn(w, s.ID, s.Title, s.own.pane, s.Origin, func(ok bool) {
		if ok {
			w.Focus()
		} else if a.fuse == f { // 没摆成：回到暂存
			f.stash = slices.Insert(f.stash, min(i, len(f.stash)), s)
			w.Hide()
			a.fuseRepaint()
		}
	}) {
		f.stash = slices.Insert(f.stash, i, s)
		a.showHUD("info", tr("融合正在调整，稍后再放回来"))
		return
	}
	diag.Push("融合: 暂存的笔记窗 %d 放回舞台", s.ID)
	a.fuseRepaint()
}

// fuseShowOwn：用户又打开了停在融合里 / 暂存着的那条笔记：暂存的放回舞台，停着的换过去。
func (a *app) fuseShowOwn(s *fuseSlot) {
	if f := a.fuse; f != nil && slices.Contains(f.stash, s) {
		a.fuseUnstash(s)
		return
	}
	a.fuseSwitch(s)
}

// fuseOwnGone：笔记窗自己关了（⌘W、暂存格上的 ✕、融合收拾时关掉）。
func (a *app) fuseOwnGone(s *fuseSlot) {
	f := a.fuse
	if i := slices.Index(f.stash, s); i >= 0 {
		f.stash = slices.Delete(f.stash, i, i+1)
		a.fuseRepaint()
		return
	}
	a.fuseDetach(s, "笔记窗已关闭", false)
}

// fuseStashTabs：侧脊上的笔记格（在常驻按钮下面，y 是从哪儿开始，返回画完之后的 y）。Toskr 自己的内容都列在这里、不占左栏
// （用户 2026-12-16）：先是停在融合里的（在舞台上的标成主色），再是暂存着的（淡一些）。拖着把手时多一格虚线落点。
func (a *app) fuseStashTabs(c *ui.Context, y, height int, groundAt func(float32) ui.Color) int {
	f := a.fuse
	var docked []*fuseSlot
	for _, s := range f.slots {
		if s.own != nil {
			docked = append(docked, s)
		}
	}
	if len(docked)+len(f.stash) == 0 && f.grip == nil {
		return y
	}
	z := c.Zoom()
	w := fuseSpineW / z
	tabH := 40
	y += 6
	mid := float32(y+2) / z
	ui.Box(c).Absolute().Top(mid).Left(w/4).Size(w/2, 1/z).Background(fuseInkOn(groundAt(mid)).sel).Key("spine-div-stash").Transition(fuseMoveTr(c))
	y += 8
	room := (height - fuseSpinePad - y) / tabH
	if f.grip != nil {
		room-- // 给落点留一格
	}
	room = max(room, 0)
	docked = docked[:min(len(docked), room)] // 放不下时停着的优先，剩下的位置给最近暂存的
	tabs := slices.Concat(docked, f.stash[max(0, len(f.stash)-(room-len(docked))):])
	for _, s := range tabs {
		top, ch := float32(y)/z, float32(tabH-4)/z
		ground := groundAt(top + ch/2)
		ink := fuseInkOn(ground)
		held := slices.Contains(f.stash, s)
		on := !held && (s == f.cur || f.split.has(s))
		fg, bg := ink.fg.Alpha(.8), ui.Transparent
		tip := s.Title + trAs(" · 点按切换过去", " · Click to switch")
		switch {
		case held:
			fg, tip = ink.fg.Alpha(.55), s.Title+trAs(" · 暂存着，点按放回舞台", " · Held, click to put back")
		case on: // 在舞台上：同侧脊「当前窗口」格的成对前景 / 底色
			if fuseLuma(ground) < .18 {
				fg, bg = ui.RGB(148, 201, 255), ui.RGB(25, 55, 92)
			} else {
				fg, bg = ui.RGB(20, 87, 202), ui.RGB(224, 237, 255)
			}
			tip = s.Title + trAs(" · 在舞台上", " · On stage")
		}
		b := ui.Column(c).Absolute().Top(top).Left(3).Size(w-6, ch).Center().Gap(2).Radius(rr(8)).Key("stash-" + itoa(int(s.ID))).
			Transition(fuseMoveTr(c)).Role(ui.RoleButton).Label(tip).Focusable()
		tipOf(c, b, tip)
		hot := b.Hovered()
		if hot {
			if on {
				bg = fuseMixColor(bg, fg, .10)
			} else {
				bg = ink.track
			}
		}
		fadeColor(b, "bg", bg, tweenControl)
		fg = b.AnimateColor("fg", fg, tweenControl)
		if !reduceMotion(c) {
			b.AnimatePose(ui.Pose{Scale: pressScale(b.Pressed(), .93)}, tweenControl)
		}
		closed := false
		b.Children(func() {
			ui.Column(c).Center().Gap(2).Key("face").Transition(fusePopTr(c)).Children(func() {
				licon(c, "file-text", 14, fg)
				text(c, s.Title, 9, 12, 500, fg).MaxWidth(w - 10).SingleLine()
			})
			if hot {
				x := ui.Box(c).Absolute().Top(-3).Right(-3).Size(14, 14).Radius(7).Background(ground).Border(1, ink.sel).Center().
					Key("x").Transition(fusePopTr(c)).Role(ui.RoleButton).Label(trAs("关闭这条笔记", "Close this note"))
				x.Children(func() { licon(c, "x", 9, ink.fg) })
				closed = x.Clicked()
			}
		})
		switch {
		case closed:
			win := s.own.win
			a.onMain(win.Close)
		case b.Clicked():
			a.onMain(func() {
				switch {
				case a.fuse != f:
				case slices.Contains(f.stash, s):
					a.fuseUnstash(s)
				case slices.Contains(f.slots, s):
					a.fuseSwitch(s)
					s.own.win.Focus()
				}
			})
		}
		y += tabH
	}
	if f.grip != nil { // 拖着把手：落点一格，光标到了侧脊上变实
		top, ch := float32(y)/z, float32(tabH-4)/z
		ground := groundAt(top + ch/2)
		ink := fuseInkOn(ground)
		accent := ui.RGB(20, 87, 202)
		if fuseLuma(ground) < .18 {
			accent = ui.RGB(148, 201, 255)
		}
		fg, label := ink.fg.Alpha(.55), trAs("暂存", "Hold")
		slot := ui.Column(c).Absolute().Top(top).Left(3).Size(w-6, ch).Center().Gap(2).Radius(rr(8)).Border(1/z, ink.tick).
			BorderStyle(ui.BorderDashed).IgnoreInput(true).Key("stash-drop").Transition(fusePopTr(c))
		if f.stashHot {
			fg, label = accent, trAs("松开", "Drop")
			slot.Border(1.5/z, accent).Background(accent.Alpha(.14))
			if !reduceMotion(c) {
				slot.AnimatePose(ui.Pose{Scale: 1.06}, tweenControl)
			}
		}
		slot.Children(func() {
			licon(c, "archive", 14, fg)
			text(c, label, 9, 12, 600, fg).SingleLine()
		})
		y += tabH
	}
	return y
}

// detailGrip：停在融合里的详情窗左上角——⠿ 把手（按住拖：换位置 / 拖到右侧暂存）和 ✕（关掉这一扇）。
// 系统按钮已经藏起，这里占它们的位置；常驻，不跟标题栏一起收起（拖它是这扇窗格的主要操作）。
func (a *app) detailGrip(c *ui.Context, k tokens, p *detailPane, closeAlways bool) {
	ui.Row(c).Absolute().Top(9).Left(10).Height(22).Gap(2).AlignItems(ui.Center).Key("detail-grip-row").Children(func() {
		g := tipOf(c, ui.Box(c).Size(18, 22).Center().Radius(6).Key("detail-grip").Role(ui.RoleButton).
			Label(tr("拖动换位置，拖到右侧侧脊暂存")).Cursor(ui.CursorGrab), tr("拖动换位置，拖到右侧侧脊暂存"))
		bg, fg := ui.Transparent, k.muted
		if g.Hovered() || g.Pressed() {
			bg, fg = k.track, k.fg
		}
		fadeColor(g, "bg", bg, tweenControl)
		g.Children(func() { licon(c, "grip-vertical", 14, fg) })
		down := g.Pressed()
		if down && !p.st.gripDown {
			a.onMain(func() { a.fuseGripStart(p) })
		}
		p.st.gripDown = down
		if closeAlways || a.detailChromeVisible() {
			if ghostIconButton(c, k, "detail-docked-close", "x", tr("关闭（⌘W）"), 22, 13, false, true).Transition(fusePopTr(c)).Clicked() {
				a.closeDetailWin()
			}
			// 收纳到右侧：同拖到侧脊暂存（融合里只剩这一扇时不能暂存，不显示）
			if f := a.fuse; f != nil && len(f.slots) > 1 {
				if ghostIconButton(c, k, "detail-docked-stash", "arrow-right-to-line", tr("收纳到右侧"), 22, 13, false, true).Transition(fusePopTr(c)).Clicked() {
					a.onMain(func() {
						if f := a.fuse; f != nil && f.grip == nil && !f.placing && f.resize == nil && !f.shot && len(f.slots) > 1 {
							if s := a.fuseOwnSlot(p); s != nil && slices.Contains(f.slots, s) {
								a.fuseStash(s)
							}
						}
					})
				}
			}
		}
	})
}
