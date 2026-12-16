package main

import (
	"time"

	"github.com/egoist/mygo"
	"github.com/egoist/mygo/ui"
	"github.com/toskr/native/internal/store"
)

// 状态标签保持穿透。监督循环用最后一帧的标签位置判断悬停，只开放出现的按钮条。
type fuseMarkerHit struct {
	id          string
	x, y, width int
}

type fuseMarkerHover struct {
	fuseMarkerHit
	since time.Time
	bar   mygo.Rectangle
}

func (f *fusion) clearMarkerHover() {
	shown := f.tools.hover.bar.Width > 0
	f.tools.hover = fuseMarkerHover{}
	if shown {
		f.previewRegion()
	}
}

func (f *fusion) markerRule(id string) (store.FusionRule, *fuseRunState) {
	if r := f.tools.runs[id]; r != nil && r.source == f.cur {
		return r.rule, r
	}
	return f.cur.pausedRules[id].rule, nil
}

func (a *app) canUseMarker(f *fusion) bool {
	return f.canMark() && f.tools.picking == nil && f.tools.edit == nil && !f.tools.creating && f.preview == nil && !f.viewMenuShown() && f.tour == nil &&
		a.fdrag.id == 0 && !a.deliverBusy && len(a.pending) == 0 && len(a.enterAsk) == 0
}

func (a *app) fuseMarkerTick(f *fusion) {
	if !a.canUseMarker(f) {
		f.clearMarkerHover()
		return
	}
	h := &f.tools.hover
	pt := fuseCursor()
	cursor := mygo.Rectangle{X: pt.X - f.frame.X, Y: pt.Y - f.frame.Y, Width: 1, Height: 1}
	b := f.markFrame()
	for _, tag := range f.tools.markerHits {
		over := fuseInside(cursor, mygo.Rectangle{X: tag.x, Y: tag.y, Width: tag.width, Height: 21})
		if !over && h.id != tag.id {
			continue
		}
		rule, _ := f.markerRule(tag.id)
		if rule.ID == "" {
			continue
		}
		if h.bar.Width > 0 && h.id == tag.id && h.x == tag.x && h.y == tag.y && fuseInside(h.bar, b) && (fuseInside(cursor, h.bar) || fuseMouseDown()) {
			return
		}
		if !over || fuseMouseDown() {
			continue
		}
		if h.id != tag.id || h.x != tag.x || h.y != tag.y || h.bar.Width > 0 {
			f.clearMarkerHover()
			*h = fuseMarkerHover{fuseMarkerHit: tag, since: fuseNow()}
			return
		}
		if fuseNow().Sub(h.since) < 200*time.Millisecond {
			return
		}
		width := 120
		if canScope(rule.Kind) && !directTerminal(rule) {
			width = 180
		}
		width = min(width, b.Width)
		h.bar = mygo.Rectangle{X: max(b.X, min(tag.x, b.X+b.Width-width)), Y: max(b.Y, min(tag.y, b.Y+b.Height-24)), Width: width, Height: 24}
		f.previewRegion()
		return
	}
	f.clearMarkerHover()
}

func (a *app) fuseMarkerToolbar(c *ui.Context, k tokens, f *fusion) {
	h := f.tools.hover
	b := h.bar
	rule, run := f.markerRule(h.id)
	if rule.ID == "" || !a.canUseMarker(f) {
		return
	}
	var action string
	button := func(key, icon, title string) {
		el := ui.Row(c).Key(key).Grow(1).Basis(0).FillHeight().Center().Gap(4).Radius(rr(5)).Role(ui.RoleButton).Label(title)
		col := k.fg
		if el.Hovered() {
			col = fuseBlue(k)
			el.Background(col.Alpha(.12))
		}
		el.Children(func() {
			if b.Width >= 170 || !canScope(rule.Kind) && b.Width >= 112 {
				licon(c, icon, 12, col)
			}
			text(c, title, 11, 15, 550, col).SingleLine()
		})
		if el.Clicked() {
			action = key
		}
	}
	ui.Row(c).Absolute().Left(float32(b.X)).Top(float32(b.Y)).Size(float32(b.Width), float32(b.Height)).Key("watch-actions-"+h.id).Padding(2).Gap(1).Background(k.card).Border(1, fuseBlue(k).Alpha(.4)).Radius(rr(7)).Children(func() {
		if run == nil {
			button("resume", "play", trAs("恢复", "Resume"))
		} else {
			button("pause", "circle-pause", tr("暂停"))
		}
		if canScope(rule.Kind) && !directTerminal(rule) {
			button("scope", "focus", trAs("范围", "Area"))
		}
		button("edit", "pencil", trAs("编辑", "Edit"))
	})
	if action == "" {
		return
	}
	source := f.cur
	fuseAsync(func() {
		a.onMain(func() {
			if a.fuse != f || f.cur != source || !a.canUseMarker(f) {
				return
			}
			current, live := f.markerRule(h.id)
			if current.ID == "" || live != run {
				return
			}
			f.clearMarkerHover()
			f.yieldFrameKey()
			switch action {
			case "pause":
				a.fusePauseRule(live)
			case "resume":
				a.fuseResumeRule(current)
			case "scope":
				a.fuseStartPick(current, live)
			case "edit":
				a.fuseRuleEdit(current)
				a.fuseToolsOpen(false)
			}
		})
	})
}
