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
	page                    *fuseSplit // 横排那一格的：列的是这一页的各扇
	y                       int        // 图标中心，外框局部坐标
	since, leftAt           time.Time
	started, ready, capture bool
	closed                  atomic.Bool
	rect                    mygo.Rectangle
	rows                    []fusePreviewRow
	peek                    bool       // 私密应用：悬停够久，标题露出应用名
	words                   *fuseWords // 它最后说的话（fusion_words.go）；rect 为空时画在任务卡里
}

type fusePreviewRow struct {
	macos.Win
	away  macos.Absence
	thumb *ui.Bitmap
	cover bool // 私密窗口、现在遮着：不取图
	shelf bool // 收在台前调度左侧：和当前窗口不在一组，没法直接横排
}

// slot：这一行的窗口要进融合时用的格子，原位还没记（fuseClaim）。
func (r fusePreviewRow) slot() *fuseSlot {
	return &fuseSlot{fuseDock: fuseDock{ID: r.ID, PID: r.PID, App: r.App, Bundle: r.Bundle, Title: r.Title}}
}

func (a *app) fuseCanPreview(f *fusion) bool {
	return a.fuseRailHoverFree(f) && !f.viewMenuShown()
}

// fuseRailHoverFree：左栏悬停能弹东西（窗口预览、视图分段条）的公共闸门。
func (a *app) fuseRailHoverFree(f *fusion) bool {
	return f.tools.picking == nil && f.overview == nil && !f.shot && !f.parked && !f.moving() && f.resize == nil && f.railSort.active == "" &&
		!f.showNumbers && !f.cover && a.fdrag.id == 0 && f.fill.over == "" && !a.fuseDropBusy()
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
		if f.railDrag != nil && f.railDrag.list { // 正从列表里拖着一行：跟着取消
			f.railDrag = nil
		}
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
	if !a.fuseCanPreview(f) || !slices.Contains(f.slots, p.slot) || p.page != nil && f.pageOf(p.slot) != p.page {
		f.closePreview()
		return
	}
	if f.railDrag != nil && f.railDrag.list { // 正拖着一行去舞台：指针本来就不在列表上
		p.leftAt = time.Time{}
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
	// 和它合成一格的几扇：一扇不漏地列（最小化的、应用没报的也在），排在前面。
	var mates []fusePreviewRow
	page, cell := p.page != nil, f.railMates(slot)
	if page {
		cell = slices.Clone(p.page.slots)
	}
	for _, s := range cell {
		mates = append(mates, fusePreviewRow{Win: macos.Win{ID: s.ID, PID: s.PID, App: s.App, Bundle: s.Bundle, Title: s.Title}, away: s.absence})
	}
	tasks := slot.claudeTasks > 0 && mates == nil // 有任务卡：不列窗口，只把话读来放进那张卡
	if tasks && !ask {
		p.ready = true
		return
	}
	fuseAsync(func() {
		var rows []fusePreviewRow
		windows := 0
		stack := h.Stack()
		var wins []macos.Win
		if !page {
			wins = h.PreviewWindows(slot.PID)
		} else { // 横排的几扇各是各的应用：只列它们，不带出同一应用的别的窗口
			for i := range mates {
				mates[i].Frame, _ = h.Bounds(mates[i].ID)
			}
		}
		for _, w := range wins {
			if p.closed.Load() {
				return
			}
			if w.ID == 0 || w.Bundle != slot.Bundle || w.PID != slot.PID {
				continue
			}
			windows++
			row := fusePreviewRow{Win: w, shelf: slices.ContainsFunc(stack, func(o macos.StackWin) bool { return o.ID == w.ID && o.Shelved })}
			if w.FullScreen {
				row.away = macos.FullScreen
			} else if !h.OnScreen(w.ID) {
				if _, tab := h.ShownTab(w.ID); tab { // 没选中的标签页不是另一扇窗口
					continue
				}
				row.away = h.Absence(w.ID)
				if row.away == macos.HiddenWindow || row.away == macos.UnknownAbsence {
					continue
				}
			}
			rows = append(rows, row)
		}
		if mates != nil {
			for i, m := range mates {
				if j := slices.IndexFunc(rows, func(r fusePreviewRow) bool { return r.ID == m.ID }); j >= 0 {
					mates[i] = rows[j]
					rows = slices.Delete(rows, j, j+1)
				}
			}
			rows = append(mates, rows...)
			windows = len(rows)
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
				rows[i].cover = a.shadePrivate(rows[i].Bundle)
				if s := f.slotOf(rows[i].ID); s != nil {
					rows[i].cover = a.shadeHides(s)
				}
				if rows[i].ID == slot.ID && !page { // 横排的照左右顺序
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
		if pid, ok := f.host.Owner(w.ID); p.rows[i].cover || !ok || pid != w.PID {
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
	for i, s := range f.slots {
		if ok && s.ID == row.ID && s.PID == pid {
			a.fuseChooseSlot(i, false)
			return
		}
	}
	if !ok || pid != old.PID || row.PID != pid || row.Bundle != old.Bundle {
		a.showHUD("warn", trAs("窗口已变化，请重新选择", "Window changed. Choose again."))
		return
	}
	if row.away == macos.UnknownAbsence && f.railMates(old) != nil { // 这一格里有好几扇：加进来，不顶掉其中一扇
		a.fuseFetch(h, func(ws []macos.Win) macos.Win {
			for _, w := range ws {
				if w.ID == row.ID {
					return w
				}
			}
			return macos.Win{}
		}, nil)
		return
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
	next := row.slot()
	next.group, next.swapped = old.group, old.fuseDock
	a.fuseClaim(h, next, r)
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

// fuseSwapBack：换进来的 s 关掉了，被它顶替的那扇还在屏上就回到这一格——图片查看这类临时窗口关掉后，应用不该离开融合
// （用户 2026-12-25）。不置前：窗口是自己没的，不替用户换前台。true = 换回了，或者现在不能挪、下一拍再看。
func (a *app) fuseSwapBack(s *fuseSlot) bool {
	f, d := a.fuse, s.swapped
	if d.ID == 0 || f.has(d.ID) {
		return false
	}
	h := f.host
	pid, ok := h.Owner(d.ID)
	r, found := h.Bounds(d.ID)
	if !ok || pid != d.PID || !found || !h.OnScreen(d.ID) || fuseFullDisplay(r) {
		return false
	}
	if a.fuseGiving || f.placing || f.resize != nil || f.tow.on { // 后台可能正把它放回原位，或者舞台在动
		return true
	}
	back := &fuseSlot{fuseDock: fuseDock{ID: d.ID, PID: d.PID, App: d.App, Bundle: d.Bundle, Title: d.Title}, group: s.group}
	a.fuseClaim(h, back, r)
	a.fuseRoomBack(s)
	if _, ok := a.fusePlace(h, back, f.stage); !ok {
		return false
	}
	f.slots = slices.Insert(f.slots, slices.Index(f.slots, s)+1, back)
	f.agents.release(s.ID)
	a.fuseDetach(s, "换回窗口 "+itoa(int(d.ID)), false)
	return true
}

// 返回的函数（松手后去横排）等这一帧画完再做。
func (a *app) fusePreviewView(c *ui.Context, k tokens, f *fusion) (drop func()) {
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
		r, accent, grouped := p.rect, stok(c).primary, f.railMates(p.slot) != nil
		// 在屏上、不是当前的那几扇可以拖到舞台去横排（用户 2026-12-23），融合外的松手时先加进来。收起的横排页里的不行，同左栏那一格：点它恢复整页
		canSplit := func(row fusePreviewRow) bool {
			s := f.slotOf(row.ID)
			switch {
			case f.cur.away || p.page != nil: // 横排那一格的：点它恢复整页，不从这里拆
				return false
			case s == nil:
				return row.away == macos.UnknownAbsence && !row.shelf && len(f.slots) < fuseMaxSlots
			}
			return s != f.cur && !s.away && f.parkedOf(s) == nil
		}
		anySplit := slices.ContainsFunc(p.rows, canSplit)
		d := f.railDrag
		if d != nil && !d.list {
			d = nil
		}
		dragging := false
		list := shade(ui.Column(c).Absolute().Left(float32(r.X)).Top(float32(r.Y)).Size(float32(r.Width), float32(r.Height)).
			Background(k.card).Radius(rr(13)).Padding(6).Border(1, k.floatBorder), k, shadePop).
			Key("fuse-preview-" + itoa(int(p.slot.ID))).Transition(fuseFadeTr(c, ui.Motion{Opacity: 0, X: -8}))
		if d != nil && d.out { // 拖出去了：让出舞台。元素留着，拖动才不断
			list.Opacity(0)
		}
		list.Children(func() {
			ui.Row(c).FillWidth().Height(34).Padding(0, 8).AlignItems(ui.Center).Gap(6).Children(func() {
				name := a.slotName(p.slot)
				if p.peek {
					name = p.slot.App
				}
				if p.page != nil {
					if name = trAs("横排", "Split"); p.page != f.split && p.page.has(f.cur) {
						name = trAs("返回横排", "Restore split")
					}
				}
				text(c, name, 13, 18, 600, k.fg)
				text(c, itoa(len(p.rows))+trAs(" 个窗口", " windows"), 11, 15, 500, k.muted)
				ui.Box(c).Grow(1)
				if p.page != nil {
					text(c, fuseShareLabel(p.page.shares), 11, 15, 500, k.muted).FontFeatures("tnum").SingleLine()
				} else if !p.capture {
					text(c, trAs("未开启屏幕录制", "Screen Recording off"), 10, 14, 400, k.muted).SingleLine()
				} else if anySplit {
					text(c, trAs("可拖到舞台横排", "Drag to stage to split"), 10, 14, 400, k.muted).SingleLine()
				}
			})
			ui.Scroll(c).Grow(1).Basis(0).FillWidth().Scrollbars(false).Children(func() {
				ui.Column(c).FillWidth().Children(func() {
					for i, row := range p.rows {
						title := strings.TrimSuffix(row.Title, " - Google Chrome")
						slot := f.slotOf(row.ID) // 已在融合里的那扇
						thumb := row.thumb
						if a.shadeHides(slot) || slot == nil && a.shadePrivate(row.Bundle) {
							title = shadeTitle() + " " + itoa(i+1)
							if thumb = nil; slot != nil {
								thumb = slot.frost
							}
						} else if title == "" {
							title = trAs("窗口 ", "Window ") + itoa(i+1)
						}
						current, member := f.cur.ID == row.ID, slot != nil
						hint := trAs("换入此位置", "Replace in this slot")
						if grouped {
							hint = tr("加入融合")
						}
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
						if st := fuseQuiet; member {
							if st = f.stateOf(slot); st != fuseQuiet {
								hint += " · " + tr(fuseStateNames[st])
							}
							if slot.claudeTasks > 0 {
								hint += " · " + trn("%d 个后台命令", slot.claudeTasks)
							}
						}
						if p.page != nil && member && !a.shadeHides(slot) { // 各是各的应用：第二行先说是谁，「已融合」不用说
							who := a.slotName(slot)
							if slot.own != nil {
								who = trAs("笔记", "Note")
							}
							hint = who + strings.TrimPrefix(" · "+hint, " · "+trAs("已融合", "In Fusion"))
						}
						line := ui.Row(c).Height(68).FillWidth().Gap(11).Padding(7, 8).AlignItems(ui.Center).Radius(rr(9)).
							Key("preview-window-" + itoa(int(row.ID)))
						line.Children(func() {
							// 点和拖都在这层空的命中层上：mygo 拖动时会复制整个元素，复制空的才能只让小图跟手
							btn := ui.Box(c).Absolute().Left(0).Top(0).Right(0).Bottom(0).Radius(rr(9)).Role(ui.RoleButton).Label(title + " · " + hint).Key("hit")
							if canSplit(row) {
								btn.Drag(row.ID).Description(trAs("拖到舞台去横排", "Drag to the stage to split"))
							}
							hot := line.Hovered() && d == nil // 指针在行里的按钮上时也算
							bg := ui.Transparent
							if hot {
								bg = k.track
							} else if current {
								bg = accent.Alpha(.10)
							}
							fadeColor(line, "bg", bg, tweenControl)
							box := ui.Box(c).Size(92, 54).Center().Background(k.chip).Radius(rr(6)).Border(1, k.floatBorder).Clip()
							box.Children(func() { // 缩略图到了：图标淡出、缩略图淡入
								if thumb != nil {
									ui.Image(c, thumb).Fill().Fit(ui.Contain).Key("thumb").Transition(fuseSwapTr(c))
								} else if p.page != nil && member {
									a.fuseRailFace(c, slot, 24, fuseInkOn(k.chip)).Key("face").Transition(fuseSwapTr(c))
								} else {
									licon(c, "app-window", 19, k.muted).Key("icon").Transition(fuseSwapTr(c))
								}
							})
							ui.Column(c).Grow(1).Basis(0).Gap(4).Children(func() {
								text(c, title, 12, 17, 550, k.fg).SingleLine()
								text(c, hint, 11, 15, 400, k.muted).SingleLine()
							})
							acts := hot && slot != nil // 融合里的：停在行上时右边换成「私密」「收成小窗」「移除」（用户 2026-12-23）
							var veil, eye string
							var flip func()
							side := float32(14)
							if acts {
								side = 54
								if veil, eye, flip = a.shadeFlip(slot); flip != nil {
									side = 82
								}
							}
							ui.Box(c).Size(side, 14).Center().Children(func() {
								switch {
								case acts:
								case current:
									licon(c, "check", 14, accent).Key("check")
								case hot:
									licon(c, "arrow-up-right", 14, k.muted).Key("go").Transition(fuseSwapTr(c))
								}
							})
							if acts {
								ui.Row(c).Absolute().Right(6).Top(0).Bottom(0).Gap(2).AlignItems(ui.Center).Key("acts").Transition(fuseSwapTr(c)).Children(func() {
									if flip != nil && ghostIconButton(c, k, "veil", eye, veil, 26, 14, false, true).Clicked() {
										flip()
									}
									if !slot.away && slot.own == nil && ghostIconButton(c, k, "mini", "picture-in-picture-2", tr("收成小窗"), 26, 14, false, true).Clicked() {
										drop = func() {
											if a.fuse == f {
												f.closePreview()
												a.miniOpenID(slot.ID)
											}
										}
									}
									// 图标同「退出融合」：✕ 会被当成关窗口
									if ghostIconButton(c, k, "out", "log-out", trAs("从融合移除", "Remove from Fusion"), 26, 14, false, true).Clicked() {
										drop = func() {
											if a.fuse == f {
												a.fuseDetachByUser(slot)
											}
										}
									}
								})
							}
							if btn.Clicked() {
								fuseAsync(func() { a.onMain(func() { a.fuseChoosePreview(f, p, row) }) })
							}
							in := ui.Rect{X: float32(r.X), Y: float32(r.Y), W: float32(r.Width), H: float32(r.Height)}
							x, y, _ := c.Root().PointerPosition()
							begin := func() *fuseRailDrag {
								s := slot
								if s == nil {
									s = row.slot()
								}
								d := a.fuseRailBegin(f, s)
								d.list, d.join = true, slot == nil
								return d
							}
							if btn.Dragging() {
								if d == nil {
									d = begin()
									d.from = box.Bounds()
									// 按在标题上时收进小图里：小图总在指针下面
									d.grab = ui.Point{X: min(max(8, x-d.from.X), d.from.W-8), Y: min(max(8, y-d.from.Y), d.from.H-8)}
									f.railDrag = d
								}
								dragging, d.thumb = true, thumb
								d.out = d.out || !in.Contains(x, y)
							}
							if pt, ok := btn.DragMissed(); ok && (d != nil && d.out || !in.Contains(pt.X, pt.Y)) {
								if d == nil { // 甩得快，一帧里就拖完了
									d = begin()
								}
								d.out = true
								drop = a.fuseSplitRelease(c, f, d, pt, nil)
							}
						})
					}
				})
			})
		})
		if d != nil && !dragging { // 松手了，或按 Esc 取消了
			f.railDrag = nil
			if d.out {
				f.closePreview()
			}
		}
	})
	return drop
}

// slotOf：窗口 id 在融合里的那一扇，不在为 nil。
func (f *fusion) slotOf(id uint32) *fuseSlot {
	if i := slices.IndexFunc(f.slots, func(s *fuseSlot) bool { return s.ID == id }); i >= 0 {
		return f.slots[i]
	}
	return nil
}
