package main

import (
	"time"

	"github.com/egoist/mygo/ui"
)

func init() {
	// 焦点模式：一大块主窗口 + 一列小窗（侧栏在右 / 在左两种，按钮上的图跟着侧栏的边）。
	lucide["focus-right"] = `<rect x="3" y="3" width="12" height="18" rx="2"/><rect x="18" y="3" width="3" height="8" rx="1"/><rect x="18" y="13" width="3" height="8" rx="1"/>`
	lucide["focus-left"] = `<rect x="9" y="3" width="12" height="18" rx="2"/><rect x="3" y="3" width="3" height="8" rx="1"/><rect x="3" y="13" width="3" height="8" rx="1"/>`
	// 以下路径取自 lucide。
	lucide["arrow-left-right"] = `<path d="M8 3 4 7l4 4"/><path d="M4 7h16"/><path d="m16 21 4-4-4-4"/><path d="M20 17H4"/>`
}

// fuseFocusIcon：左栏按钮 / 总览标题栏上焦点模式的图标，跟着侧栏的边（没开时按上次的边）。
func (a *app) fuseFocusIcon(f *fusion) string {
	left := a.store.Settings().FuseFocusLeft
	if f.focus != nil {
		left = f.focus.left
	}
	if left {
		return "focus-left"
	}
	return "focus-right"
}

// fuseFocusTip：开关焦点模式的按钮文字。
func fuseFocusTip(f *fusion) string {
	if f.focus != nil {
		return trAs("退出焦点模式", "Exit focus mode")
	}
	return trAs("焦点模式", "Focus mode")
}

// fuseFocusButton：开关焦点模式的图标按钮（总览标题栏；左栏上的入口在视图按钮的分段条里，fusion_view_menu.go）。开着时铺一层选中底（同左栏当前应用那格），图标用前景色。
func (a *app) fuseFocusButton(c *ui.Context, k tokens, f *fusion, ink fuseInk, size float32, key, tip string) ui.Element {
	on := f.focus != nil
	b := tipOf(c, ui.Box(c).Size(size, size).Radius(rr(8)).Center(), tip).Role(ui.RoleButton).Focusable().Label(tip).Key(key)
	icon := a.fuseFocusIcon(f)
	if col, ok := k.th.IconFace(b, ink.muted, ink.fg, on); ok {
		b.Children(func() { licon(c, icon, 15, col) })
		return b
	}
	bg, fg := ui.Transparent, ink.muted
	switch {
	case on:
		bg, fg = ink.sel, ink.fg
	case b.Hovered():
		bg = ink.track
	}
	fadeColor(b, "bg", bg, tweenControl)
	if !reduceMotion(c) {
		b.AnimatePose(ui.Pose{Scale: pressScale(b.Pressed(), 0.94)}, tweenControl)
	}
	b.Children(func() { licon(c, icon, 15, fg) })
	return b
}

// fuseFocusView：焦点侧栏（外框里 fuseFocusSlot 那一条，在舞台的洞外）。ground 是那一处外框的底色：字、描边按它配深浅。
// 返回点中的那扇（换上舞台）、点了「添加窗口」、⇄ 换边、✕ 退出焦点模式。
// 顶上不写标题和计数（侧栏本身就是「其余窗口」）；⇄、✕ 只在指针停在侧栏上（ff.hover，fuseFocusTick 轮询）或键盘焦点在侧栏里时出现，
// 那一行高度照留，按钮出没时卡片不跳。两枚按钮不挂菜单（菜单的选择下一帧才送达，按钮那时可能已经藏了）。
func (a *app) fuseFocusView(c *ui.Context, k tokens, f *fusion, ground ui.Color) (pick *fuseSlot, add, flip, exit bool) {
	ff := f.focus
	w, h := c.Size()
	r := fuseFocusSlot(int(w), int(h))
	if ff == nil || r.Width <= 0 || r.Height <= 0 {
		return
	}
	ink := fuseInkOn(ground)
	kk := k
	kk.fg, kk.muted, kk.track = ink.fg, ink.muted, ink.track
	list := f.focusList()
	keyIn := false // 这一帧键盘焦点在不在侧栏里
	sw := float32(r.Width)
	th := sw * float32(f.focusAspect())
	from := float32(10)
	if ff.left {
		from = -10
	}
	// 两边各一个 key：换边时旧的一侧淡出、新的一侧淡入，不横穿舞台滑过去
	strip := ui.Column(c).Absolute().Left(float32(r.X)).Top(float32(r.Y)).Size(sw, float32(r.Height)).Key("fusion-focus-" + map[bool]string{true: "left", false: "right"}[ff.left]).
		Transition(fuseFadeTr(c, ui.Motion{Opacity: 0, X: from}))
	strip.Children(func() {
		ui.Row(c).FillWidth().Height(30).AlignItems(ui.Center).Gap(2).Shrink(0).Children(func() {
			if !ff.hover && !ff.keyIn {
				return
			}
			ui.Box(c).Grow(1)
			side := trAs("侧栏换到左边", "Move strip to the left")
			if ff.left {
				side = trAs("侧栏换到右边", "Move strip to the right")
			}
			fade := fuseFadeTr(c, ui.Motion{Opacity: 0})
			fb := a.iconButtonElement(c.Key("focus-flip"), kk, "arrow-left-right", 24, 14, side).Focusable().Transition(fade)
			xb := a.iconButtonElement(c.Key("focus-exit"), kk, "x", 24, 14, trAs("退出焦点模式", "Exit focus mode")).Focusable().Transition(fade)
			flip, exit = fb.Clicked(), xb.Clicked()
			keyIn = keyIn || fb.FocusVisible() || xb.FocusVisible()
		})
		sc := ui.Scroll(c).FillWidth().Grow(1).Basis(0).Scrollbars(false)
		sc.Children(func() {
			ui.Column(c).FillWidth().Gap(12).Padding(4, 0, 10, 0).Children(func() {
				for _, s := range list {
					clicked, keyed := a.fuseFocusCard(c, k, f, s, sw, th, ground, ink)
					if clicked {
						pick = s
					}
					keyIn = keyIn || keyed
				}
				if len(list) == 0 {
					text(c, trAs("其他窗口会排在这里", "Other windows appear here"), 11, 16, 450, ink.muted).FillWidth().TextAlign(ui.Center).Padding(18, 6, 4, 6)
				}
				if len(f.slots) < fuseMaxSlots {
					var keyed bool
					add, keyed = a.fuseFocusAdd(c, sw, ink)
					keyIn = keyIn || keyed
				}
			})
		})
	})
	if keyIn != ff.keyIn { // 键盘焦点进出侧栏：下一帧按它显隐 ⇄、✕
		ff.keyIn = keyIn
		c.Invalidate()
	}
	return
}

// fuseFocusCard：侧栏里一扇窗口——缩略图（没图时应用图标），下面应用名和状态。状态只用胶囊表达，颜色只落在胶囊上；
// 缩略图的描边只在悬停、键盘焦点时出现（侧栏里没有「当前」那扇，它在舞台上）。返回点了没有、键盘焦点在不在它上面。
func (a *app) fuseFocusCard(c *ui.Context, k tokens, f *fusion, s *fuseSlot, w, th float32, ground ui.Color, ink fuseInk) (clicked, keyed bool) {
	thumb, name, hides := a.slotShot(s, f.focus.thumbs[s]), a.slotName(s), a.shadeHides(s)
	icon, glyph := a.slotFace(s)
	if s.away {
		thumb = nil
	}
	state := f.stateOf(s)
	status := tr(fuseStateNames[state])
	if state == fuseAsk { // 同总览卡片
		status = trAs("需要你处理", "Needs attention")
	}
	accent := stok(c).primary
	pillFg, pillBg := ink.muted, ink.track
	switch state {
	case fuseAsk:
		pillFg, pillBg = ui.RGB(52, 39, 0), ui.RGB(255, 220, 72)
	case fuseRun:
		pillFg, pillBg = accent, accent.Alpha(.16)
	case fuseNews:
		pillFg = fuseNewsColor(ground, ink)
		pillBg = pillFg.Alpha(.16)
	case fuseDone:
		pillFg = fuseDoneColor(ground, ink)
		pillBg = pillFg.Alpha(.16)
	case fuseFail:
		pillFg = fuseFailColor(ground, ink)
		pillBg = pillFg.Alpha(.16)
	}
	card := ui.Column(c).Width(w).Gap(5).Key("focus-card-" + itoa(int(s.ID)))
	label := name + " · " + status
	if a.shadePeek(c, "focus-", s, card.Hovered()) {
		name = s.App
	}
	if b := card.Bounds(); b.W > 0 {
		if f.focus.cards == nil {
			f.focus.cards = map[*fuseSlot]ui.Rect{}
		}
		f.focus.cards[s] = ui.Rect{X: b.X, Y: b.Y, W: b.W, H: th}
	}
	if !reduceMotion(c) { // 换主窗口后各张滑到新位置，刚换下来的那张淡入
		card.Transition(ui.ElementTransition{Animation: &springSnappy, Position: true,
			Enter: &ui.Motion{Opacity: 0, Scale: .94}, Exit: &ui.Motion{Opacity: 0, Scale: .94}, ExitDuration: 120 * time.Millisecond})
	}
	var btn, frame ui.Element
	card.Children(func() {
		frame = ui.Box(c).Size(w, th).Padding(3).Radius(rr(12)).Key("frame").Transition(fuseColorTr(c))
		frame.Children(func() {
			ui.Box(c).Fill().Radius(rr(9)).Clip().Center().Background(ink.track).Children(func() {
				if thumb != nil {
					ui.Image(c, thumb).Fill().Fit(ui.Cover)
					if hides {
						shadeBadge(c, k, 28)
					}
					return
				}
				ui.Column(c).AlignItems(ui.Center).Gap(6).Children(func() {
					if icon != nil {
						ui.Image(c, icon).Size(32, 32)
					} else {
						licon(c, glyph, 22, ink.muted)
					}
					if away := fuseAwayName(s.absence); away != "" {
						text(c, away, 11, 15, 500, ink.muted)
					}
				})
			})
		})
		ui.Row(c).FillWidth().AlignItems(ui.Center).Gap(5).Padding(0, 2).Children(func() {
			if icon != nil {
				ui.Image(c, icon).Size(14, 14).Shrink(0)
			} else if hides {
				licon(c, glyph, 13, ink.muted)
			}
			text(c, name, 12, 16, 600, ink.fg).Grow(1).Basis(0).SingleLine()
			if state != fuseQuiet {
				text(c, status, 10, 14, 600, pillFg).Padding(0, 5).Radius(5).Background(pillBg).Shrink(0).SingleLine()
			}
		})
		btn = ui.Box(c).Absolute().Left(0).Top(0).Right(0).Bottom(0).Role(ui.RoleButton).Focusable().
			Label(label).Description(trAs("换到主窗口", "Make main window"))
	})
	keyed = btn.FocusVisible()
	ring := ui.Transparent
	if card.Hovered() || keyed {
		ring = ink.muted.Alpha(.55)
	}
	frame.Border(2, ring)
	if !reduceMotion(c) {
		card.AnimatePose(ui.Pose{Scale: pressScale(btn.Pressed(), .97)}, tweenControl)
	}
	return btn.Clicked(), keyed
}

// fuseFocusAdd：侧栏最下面的「添加窗口」（同总览最后一格），打开选窗。返回点了没有、键盘焦点在不在它上面。
func (a *app) fuseFocusAdd(c *ui.Context, w float32, ink fuseInk) (clicked, keyed bool) {
	label := trAs("添加窗口", "Add windows")
	tile := ui.Row(c).Width(w).Height(40).Radius(rr(10)).Border(1, ink.tick).AlignItems(ui.Center).Justify(ui.Center).Gap(6).
		Key("focus-add").Role(ui.RoleButton).Focusable().Label(label)
	bg := ui.Transparent
	if tile.Hovered() {
		bg = ink.track
	}
	fadeColor(tile, "bg", bg, tweenControl)
	tile.Children(func() {
		licon(c, "plus", 14, ink.muted)
		text(c, label, 12, 16, 500, ink.muted).SingleLine()
	})
	return tile.Clicked(), tile.FocusVisible()
}
