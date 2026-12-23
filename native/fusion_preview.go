package main

import (
	"slices"
	"strings"
	"sync/atomic"
	"time"

	"github.com/egoist/mygo"
	"github.com/egoist/mygo/ui"

	"github.com/toskr/native/internal/diag"
	"github.com/toskr/native/internal/macos"
)

type fusePreview struct {
	slot                    *fuseSlot
	y                       int // 图标中心，外框局部坐标
	since, leftAt           time.Time
	started, ready, capture bool
	closed                  atomic.Bool
	rect                    mygo.Rectangle
	rows                    []fusePreviewRow
	words                   *fuseWords // 它最后说的话（fusion_words.go）；rect 为空时画在任务卡里
}

type fusePreviewRow struct {
	macos.Win
	away  macos.Absence
	thumb *ui.Bitmap
}

func (a *app) fuseCanPreview(f *fusion) bool {
	return a.fuseRailHoverFree(f) && !f.viewMenuShown()
}

// fuseRailHoverFree：左栏悬停能弹东西（窗口预览、视图分段条）的公共闸门。
func (a *app) fuseRailHoverFree(f *fusion) bool {
	return f.tools.picking == nil && f.overview == nil && !f.shot && !f.parked && !f.moving() && f.resize == nil && f.railSort.active == "" &&
		!f.showNumbers && !f.cover && a.fdrag.id == 0 && !a.fuseDropBusy()
}

// 正常时舞台内只让并排分隔线和预览浮层接收鼠标，总览打开时整窗接收。
func (f *fusion) inputRegions() []mygo.Rectangle {
	if f.overview != nil {
		return nil
	}
	regions := fuseAround(f.frame, f.frame, fuseStage(f.frame.Width, f.frame.Height))
	if f.tools.picking != nil && f.canMark() {
		regions = append(regions, f.markFrame())
	} else if r := f.tools.hover.bar; r.Width > 0 && f.canMark() {
		regions = append(regions, r)
	}
	if f.split != nil {
		regions = append(regions, f.dividerRects()...)
	}
	if p := f.preview; p != nil && p.rect.Width > 0 {
		regions = append(regions, p.rect)
	}
	if f.viewMenuShown() {
		regions = append(regions, f.viewMenu.rect)
	}
	if f.scenePop != nil {
		regions = append(regions, f.scenePop.rect)
	}
	if f.offwork.shown() {
		regions = append(regions, f.offwork.rect)
	}
	if f.tourShown() && f.tour.rect.Width > 0 {
		regions = append(regions, f.tour.rect)
	}
	return regions
}

func (f *fusion) previewRegion() {
	if f.win == nil {
		return
	}
	f.win.SetInputRegion(f.inputRegions())
	f.win.Invalidate()
}

func (f *fusion) closePreview() {
	if p := f.preview; p != nil {
		p.closed.Store(true)
		f.preview = nil
		if p.rect.Width > 0 {
			f.previewRegion()
		}
	}
}

func (p *fusePreview) contains(f *fusion) bool {
	pt := fuseCursor()
	x, y := pt.X-f.frame.X, pt.Y-f.frame.Y
	r := p.rect
	if r.Width > 0 && x >= r.X && x < r.X+r.Width && y >= r.Y && y < r.Y+r.Height {
		return true
	}
	return x >= fuseEdgeOut && x < fuseRailW+6 && y >= p.y-fuseRailCell/2 && y < p.y+fuseRailCell/2
}

func (a *app) fusePreviewTick(f *fusion) {
	p := f.preview
	if !a.fuseCanPreview(f) || !slices.Contains(f.slots, p.slot) {
		f.closePreview()
		return
	}
	now := fuseNow()
	if !p.contains(f) {
		// 从图标斜向移至远端的预览行，中间可能短暂经过相邻图标。
		if p.rect.Width > 0 && p.leftAt.IsZero() {
			p.leftAt = now
			return
		}
		if p.rect.Width == 0 || now.Sub(p.leftAt) >= 150*time.Millisecond {
			f.closePreview()
		}
		return
	}
	p.leftAt = time.Time{}
	if p.started || fuseMouseDown() || now.Sub(p.since) < 320*time.Millisecond {
		return
	}
	p.started = true
	h, slot := f.host, p.slot
	var from fuseWordsFrom
	ask := false
	if a.store.Settings().FuseLastWords {
		from, ask = f.wordsFrom(slot)
	}
	tasks := slot.claudeTasks > 0 // 有任务卡：不列窗口，只把话读来放进那张卡
	if tasks && !ask {
		p.ready = true
		return
	}
	fuseAsync(func() {
		var rows []fusePreviewRow
		windows := 0
		for _, w := range h.PreviewWindows(slot.PID) {
			if p.closed.Load() {
				return
			}
			if w.ID == 0 || w.Bundle != slot.Bundle || w.PID != slot.PID {
				continue
			}
			windows++
			row := fusePreviewRow{Win: w}
			if w.FullScreen {
				row.away = macos.FullScreen
			} else if !h.OnScreen(w.ID) {
				row.away = h.Absence(w.ID)
				if row.away == macos.HiddenWindow || row.away == macos.UnknownAbsence {
					continue
				}
			}
			rows = append(rows, row)
		}
		var words *fuseWords
		if ask && windows < 2 && !p.closed.Load() {
			words = fuseLoadWords(from, now)
		}
		a.onMain(func() {
			if a.fuse != f || f.preview != p {
				return
			}
			if !p.contains(f) || !a.fuseCanPreview(f) {
				f.closePreview()
				return
			}
			p.ready = true
			switch {
			case tasks:
				p.words = words
			case words != nil && slot != f.cur:
				f.openWords(p, words)
			}
			if tasks || len(rows) < 2 {
				a.fuseRepaint()
				return
			}
			for i := range rows {
				if rows[i].away == macos.UnknownAbsence && fuseFullDisplay(rows[i].Frame) {
					rows[i].away = macos.FullScreen
				}
				if rows[i].ID == slot.ID {
					rows[0], rows[i] = rows[i], rows[0]
				}
			}
			p.rows, p.capture = rows, fuseCanCapture()
			stage := fuseStage(f.frame.Width, f.frame.Height)
			height := min(46+min(5, len(rows))*68, stage.Height-12)
			p.rect = mygo.Rectangle{X: fuseRailW + 5, Y: max(12, min(p.y-78, f.frame.Height-height-12)), Width: min(316, stage.Width-10), Height: height}
			f.previewRegion()
			if p.capture {
				fuseAsync(func() { a.fusePreviewImages(f, p) })
			}
		})
	})
}

// 先显示标题，再逐张补图。离开预览即停止，不保留跨次缓存。
func (a *app) fusePreviewImages(f *fusion, p *fusePreview) {
	for i := range p.rows {
		if p.closed.Load() {
			return
		}
		w := p.rows[i].Win
		if pid, ok := f.host.Owner(w.ID); !ok || pid != w.PID {
			continue
		}
		if img := macos.WindowThumbnail(w.ID, w.Frame); img != nil {
			a.onMain(func() {
				if a.fuse == f && f.preview == p {
					p.rows[i].thumb = ui.NewBitmap(img)
					if f.win != nil {
						f.win.Invalidate()
					}
				}
			})
		}
	}
}

// 选到其他槽里的窗口只切换。新窗口先按原流程写恢复清单、摆上舞台，成功后再替换；不继承私密监听。
func (a *app) fuseChoosePreview(f *fusion, p *fusePreview, row fusePreviewRow) {
	if a.fuse != f || f.preview != p {
		return
	}
	f.closePreview()
	old, h := p.slot, f.host
	idx := slices.Index(f.slots, old)
	if idx < 0 || !a.fuseCanPreview(f) {
		return
	}
	pid, ok := h.Owner(row.ID)
	if !ok || pid != old.PID || row.PID != pid || row.Bundle != old.Bundle {
		a.showHUD("warn", trAs("窗口已变化，请重新选择", "Window changed. Choose again."))
		return
	}
	for i, s := range f.slots {
		if s.ID == row.ID && s.PID == pid {
			a.fuseChooseSlot(i, false)
			return
		}
	}
	if row.away != macos.UnknownAbsence {
		// 其他桌面的非成员只前往查看，不能在这里改写其全屏状态或位置。
		if err := h.Raise(row.ID); err != nil {
			a.showHUD("warn", trAs("无法前往这个窗口", "Cannot switch to that window"))
		}
		return
	}
	r, found := h.Bounds(row.ID)
	if owner, exists := h.Owner(old.ID); !exists || owner != old.PID || !found || !h.OnScreen(row.ID) || fuseFullDisplay(r) {
		a.showHUD("warn", trAs("窗口已变化，请重新选择", "Window changed. Choose again."))
		return
	}
	next := &fuseSlot{fuseDock: fuseDock{ID: row.ID, PID: pid, App: row.App, Bundle: row.Bundle, Title: row.Title, Origin: fuseOrigin(h, row.ID, r)}, group: old.group}
	if i := slices.IndexFunc(a.fuseOwed, func(d fuseDock) bool { return d.ID == row.ID && d.PID == pid }); i >= 0 {
		next.Origin = a.fuseOwed[i].Origin
		a.fuseOwed = slices.Delete(a.fuseOwed, i, i+1)
	}
	if o, ok := a.miniYield(row.ID); ok { // 正收成小窗：原位是收之前的，不是角外
		next.Origin = o
	}
	if _, ok := a.fusePlace(h, next, f.stage); !ok {
		return
	}
	f.tools.removeWindow(old)
	f.slots[idx] = next
	f.askedAt = fuseNow()
	a.fuseChooseSlot(idx, false)
	a.fuseSnapshot()
	diag.Push("融合: 预览换窗 %d → %d，位置 %d", old.ID, next.ID, idx+1)
	if old.away || !h.OnScreen(old.ID) {
		h.Forget(old.ID)
		a.fuseGiveBackAsync(h, nil)
		return
	}
	a.fuseGiveBackAsync(h, []fuseDock{old.fuseDock})
}

func (a *app) fusePreviewView(c *ui.Context, k tokens, f *fusion) {
	// 浮层层每帧都在：关掉时浮层淡出、换应用时旧的淡出新的从图标旁滑出来（Exit 要父层还在才画）
	ui.Overlay(c, func() {
		p := f.preview
		if p == nil || p.rect.Width == 0 {
			return
		}
		if p.words != nil {
			a.fuseWordsCard(c, k, f, p)
			return
		}
		r, accent := p.rect, stok(c).primary
		ui.Column(c).Absolute().Left(float32(r.X)).Top(float32(r.Y)).Size(float32(r.Width), float32(r.Height)).
			Background(k.card).Radius(rr(13)).Padding(6).Border(1, k.floatBorder).Shadow(0, 8, 24, -4, k.floatShadowB).Shadow(0, 2, 6, 0, k.floatShadowA).
			Key("fuse-preview-" + itoa(int(p.slot.ID))).Transition(fuseFadeTr(c, ui.Motion{Opacity: 0, X: -8})).Children(func() {
			ui.Row(c).FillWidth().Height(34).Padding(0, 8).AlignItems(ui.Center).Gap(6).Children(func() {
				text(c, p.slot.App, 13, 18, 600, k.fg)
				text(c, itoa(len(p.rows))+trAs(" 个窗口", " windows"), 11, 15, 500, k.muted)
				ui.Box(c).Grow(1)
				if !p.capture {
					text(c, trAs("未开启屏幕录制", "Screen Recording off"), 10, 14, 400, k.muted).SingleLine()
				}
			})
			ui.Scroll(c).Grow(1).Basis(0).FillWidth().Scrollbars(false).Children(func() {
				ui.Column(c).FillWidth().Children(func() {
					for i, row := range p.rows {
						title := strings.TrimSuffix(row.Title, " - Google Chrome")
						if title == "" {
							title = trAs("窗口 ", "Window ") + itoa(i+1)
						}
						current, member := f.cur.ID == row.ID, f.has(row.ID)
						hint := trAs("换入此位置", "Replace in this slot")
						if member {
							hint = trAs("已融合", "In Fusion")
							if current {
								hint = trAs("当前窗口", "Current window")
							}
						}
						if name := fuseAwayName(row.away); name != "" {
							hint = name + " · " + trAs("前往", "Go to window")
							if member {
								hint = name + " · " + trAs("已融合", "In Fusion")
							}
						}
						btn := ui.Row(c).Height(68).FillWidth().Gap(11).Padding(7, 8).AlignItems(ui.Center).Radius(rr(9)).
							Key("preview-window-" + itoa(int(row.ID))).Role(ui.RoleButton).Label(title + " · " + hint)
						bg := ui.Transparent
						if btn.Hovered() {
							bg = k.track
						} else if current {
							bg = accent.Alpha(.10)
						}
						fadeColor(btn, "bg", bg, tweenControl)
						btn.Children(func() {
							box := ui.Box(c).Size(92, 54).Center().Background(k.chip).Radius(rr(6)).Border(1, k.floatBorder).Clip()
							box.Children(func() { // 缩略图到了：图标淡出、缩略图淡入
								if row.thumb != nil {
									ui.Image(c, row.thumb).Fill().Fit(ui.Contain).Key("thumb").Transition(fuseSwapTr(c))
								} else {
									licon(c, "app-window", 19, k.muted).Key("icon").Transition(fuseSwapTr(c))
								}
							})
							ui.Column(c).Grow(1).Basis(0).Gap(4).Children(func() {
								text(c, title, 12, 17, 550, k.fg).SingleLine()
								text(c, hint, 11, 15, 400, k.muted).SingleLine()
							})
							ui.Box(c).Size(14, 14).Center().Children(func() {
								if current {
									licon(c, "check", 14, accent).Key("check")
								} else if btn.Hovered() {
									licon(c, "arrow-up-right", 14, k.muted).Key("go").Transition(fuseSwapTr(c))
								}
							})
						})
						if btn.Clicked() {
							fuseAsync(func() { a.onMain(func() { a.fuseChoosePreview(f, p, row) }) })
						}
					}
				})
			})
		})
	})
}
