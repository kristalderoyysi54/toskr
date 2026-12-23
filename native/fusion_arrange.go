package main

import (
	"math"
	"slices"

	"github.com/egoist/mygo/ui"

	"github.com/toskr/native/internal/macos"
)

const fuseArrangeHeight = 84

type fuseArrangeDrag struct{ slot *fuseSlot }

// 总览只改草稿。预留窗口下限，窄外框按横排能放下的最小宽度估算；实际能否拉宽以摆放时应用的答复为准。
func (v *fuseOverview) arrangePreview(stage float64) float32 {
	n := len(v.picks)
	if !v.selecting || n < 2 {
		v.plan = nil
		return 0
	}
	if v.plan != nil && v.planStage == stage && slices.Equal(v.plan.slots, v.picks) {
		return fuseArrangeHeight
	}
	p := fuseSplitOf(slices.Clone(v.picks)...)
	v.plan, v.planStage = p, stage
	var need float64
	for _, s := range v.picks {
		need += fuseSplitPaneNeed(s, macos.Rect{})
	}
	usable := stage - float64(n-1)*fuseSplitGap
	if usable < need {
		usable = need + fuseSplitSlack
	}
	v.planWidth = usable
	// 先给不能等分的应用留足空间，其余各扇（笔记）平分余量。
	free, count := usable, n
	for i, s := range v.picks {
		if least := fuseSplitPaneNeed(s, macos.Rect{}); least > usable/float64(n) {
			p.shares[i] = least / usable
			free -= least
			count--
		} else {
			p.shares[i] = 0
		}
	}
	for i, share := range p.shares {
		if share == 0 {
			p.shares[i] = free / float64(count) / usable
		}
	}
	return fuseArrangeHeight
}

func (a *app) fuseArrangeBar(c *ui.Context, k tokens, f *fusion, v *fuseOverview, sw float32) ui.Rect {
	p := v.plan
	const gap = 14
	w := sw - 32 - float32(len(p.slots)-1)*gap
	accent := stok(c).primary
	bar := ui.Column(c).FillWidth().Height(fuseArrangeHeight).Shrink(0).Padding(4, 16, 12, 16).Gap(6).Opacity(v.grid).IgnoreInput(f.placing)
	bar.Children(func() {
		ui.Row(c).FillWidth().Height(20).AlignItems(ui.Center).Gap(10).Children(func() {
			text(c, trAs("横排预览", "Split preview"), 12, 17, 600, k.fg).SingleLine()
			if sw > 460 {
				text(c, trAs("拖动窗口调顺序，拖动分隔线调宽度", "Drag windows to reorder and dividers to resize"), 11, 16, 400, k.muted).SingleLine()
			}
			ui.Box(c).Grow(1)
			label := trAs("等分", "Equal widths")
			reset := ui.Row(c).Padding(2, 6).Radius(rr(6)).Role(ui.RoleButton).Focusable().Label(label)
			ink := hoverLink(reset, k)
			reset.Children(func() { text(c, label, 12, 16, 500, ink).SingleLine() })
			if reset.Clicked() {
				v.plan = nil
				v.arrangePreview(f.stage.W)
				p = v.plan
				c.Invalidate()
			}
		})
		from, to := -1, -1
		ui.Row(c).FillWidth().AlignItems(ui.Center).Children(func() {
			for i, s := range p.slots {
				width := w * float32(p.shares[i])
				label := a.fuseSplitName(f, s)
				pane := ui.Row(c).Key("pick-" + itoa(int(s.ID))).Width(width).Height(42).Radius(rr(8)).AlignItems(ui.Center).Gap(5).Center().Clip().
					Role(ui.RoleButton).Label(trAs("移动 ", "Move ") + label).Cursor(ui.CursorGrab).Drag(fuseArrangeDrag{s})
				bg := k.track
				if d, ok := ui.DragOver[fuseArrangeDrag](pane); ok && d.slot != s {
					pane.Border(1, accent)
					bg = accent.Alpha(.15)
				} else if pane.Hovered() {
					bg = k.fg.Alpha(.12)
				}
				if d, ok := ui.Drop[fuseArrangeDrag](pane); ok && d.slot != s {
					from, to = p.index(d.slot), i
				}
				pane.Background(bg).Children(func() {
					if img := a.appIcon(s.Bundle); img != nil && width > 90 {
						ui.Image(c, img).Size(18, 18).Shrink(0)
					}
					if width > 110 {
						text(c, label, 12, 16, 550, k.fg).SingleLine().MaxWidth(width - 92)
					} else {
						text(c, itoa(i+1), 12, 16, 600, k.fg).SingleLine()
					}
					if width > 68 {
						text(c, itoa(int(math.Round(v.planWidth*p.shares[i])))+" pt", 11, 16, 500, k.muted).FontFeatures("tnum").SingleLine().Shrink(0)
					}
				})
				if i+1 < len(p.slots) {
					grip := ui.Box(c).Size(gap, 42).Cursor(ui.CursorResizeEW).Center().Role(ui.RoleSeparator).Label(trAs("调宽 ", "Resize ") + label).Key("arrange-gap-" + itoa(i))
					color := k.muted
					if grip.Hovered() || grip.Pressed() {
						color = accent
					}
					grip.Children(func() { ui.Box(c).Size(3, 21).Radius(2).Background(color).PassThrough() })
					fuseArrangeDivider(grip, p, i, v.planWidth, float64(w))
				}
			}
		})
		if from >= 0 {
			v.plan = p.moved(from, to)
			v.picks = slices.Clone(v.plan.slots)
			c.Invalidate()
		}
	})
	return bar.Bounds()
}

// 只在相邻两扇之间分配宽度；以按下时的值为准，撤销拖动原样退回。
func fuseArrangeDivider(grip ui.Element, p *fuseSplit, i int, usable, w float64) {
	type drag struct {
		x, left, pair float64
		active        bool
	}
	d := ui.Local(grip, "resize", func() drag { return drag{} })
	shown := p.shares[i] // ev.X 相对本帧分隔线，连续移动事件也只累加本帧位移
	grip.HandleInput(func(ev ui.InputEvent) bool {
		switch ev.Kind {
		case ui.InputPointerDown:
			if ev.Button != 0 {
				return false
			}
			*d = drag{float64(ev.X), p.shares[i], p.shares[i] + p.shares[i+1], true}
			return true
		case ui.InputPointerMove, ui.InputPointerUp:
			if !d.active {
				return false
			}
			d.active = ev.Kind != ui.InputPointerUp
			left := d.left
			if !ev.Canceled {
				lo := fuseSplitPaneNeed(p.slots[i], macos.Rect{}) / usable
				hi := d.pair - fuseSplitPaneNeed(p.slots[i+1], macos.Rect{})/usable
				left = max(lo, min(hi, shown+(float64(ev.X)-d.x)/w))
			}
			p.shares[i], p.shares[i+1] = left, d.pair-left
			return true
		}
		return false
	})
}
