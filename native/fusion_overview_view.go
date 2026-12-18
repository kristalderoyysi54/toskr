package main

import (
	"fmt"
	"slices"
	"time"

	"github.com/egoist/mygo/ui"

	"github.com/toskr/native/internal/diag"
)

// fuseOverviewSide：标题栏左右两边各占的宽度（标题居中）。右边放得下「并排 / 结束并排」、焦点开关和关闭；左边放没权限时的「开启预览」。
const fuseOverviewSide = 170

// 保持左栏的顺序。常用尺寸下尽量一屏容纳所有窗口，窄窗用纵向滚动。
func fuseOverviewGrid(w, h float32, n int) (cols int, width, height, gap float32) {
	gap = min(24, max(12, w*.02))
	cols = min(max(n, 1), max(1, min(3, int((w-gap)/254))))
	rows := max(1, (n+cols-1)/cols)
	aspect := min(2, max(1.25, w/h))
	width = min(474, (w-gap*float32(cols+1))/float32(cols))
	room := (h-56-gap*float32(rows+1))/float32(rows) - 52
	width = min(width, max(224, room*aspect))
	height = min(width/aspect, max(100, room))
	return
}

func (a *app) fuseOverviewView(c *ui.Context, k tokens, f *fusion, railPick *fuseSlot) (pick *fuseSlot, add, closeView, endSplit, focus bool, drop func()) {
	v := f.overviewShown()
	// 刚收起、还在淡出的那个（f.overviewGhost）：只画，不接点击和按键，淡完撤掉
	ghost := v != f.overview
	var fade float32
	if ghost {
		t := float32(c.Now().Sub(v.shut)) / float32(fuseOverviewFade)
		if t >= 1 {
			f.dropOverviewGhost()
			return
		}
		fade = v.shown * (1 - easeMInOut(t))
		c.AnimationFrame()
	}
	w, h := c.Size()
	r := fuseStage(int(w), int(h))
	sw, sh := float32(r.Width), float32(r.Height)
	n := len(f.slots)
	if n < fuseMaxSlots {
		n++
	}
	compact := sw < 530

	if f.resize == nil && !ghost {
		closeView = c.Shortcut(0, ui.KeyEscape)
		if closeView && v.selecting {
			v.selecting, v.picks, closeView = false, nil, false
		}
	}
	barHeight := v.arrangePreview(f.stage.W)
	cols, cw, ch, gap := fuseOverviewGrid(sw, sh-barHeight, n)
	opaque, done := true, false
	if !ghost {
		opaque, done = v.advance(c, f)
	}
	closeView = closeView || done
	previews := make([]fuseOverviewPreview, len(f.slots))
	for n, it := range f.railItems() {
		if !fuseHasNumber(n) {
			break
		}
		for _, slot := range it.slots {
			i := slices.Index(f.slots, slot)
			previews[i].number, previews[i].shared = n+1, it.page != nil
		}
	}
	panel := ui.Column(c).Absolute().Left(float32(r.X)).Top(float32(r.Y)).Size(sw, sh).Material(a.fuseOverviewGlass(k, v, opaque && !ghost)).
		Radius(fuseHoleRadius).Clip().Key("fusion-overview")
	switch {
	case ghost: // 系统玻璃已换成实色底（它不跟元素透明度）
		panel.Opacity(fade).IgnoreInput(true)
	case !opaque:
		panel.Opacity(0)
		v.shown = 0
	default:
		if v.out > 0 {
			panel.Opacity(1 - v.out)
		}
		v.shown = 1 - v.out
	}
	// 卡片之外的空白处按住拖动，整个融合跟着走（用户 2026-12-14）。面板先于卡片收到按下，
	// 落在卡片和按钮上（上一帧的位置）就不接，照常点开、拖去左栏。
	if f.resize != nil && f.resize.edge == fusePan {
		panel.Cursor(ui.CursorGrabbing)
	}
	var solid []ui.Rect
	pan := a.fuseResizeHandler(f, fusePan)
	panel.HandleInput(func(ev ui.InputEvent) bool {
		if ev.Kind == ui.InputPointerDown {
			x, y := float32(r.X)+ev.X, float32(r.Y)+ev.Y
			for _, b := range solid {
				if x >= b.X && x < b.X+b.W && y >= b.Y && y < b.Y+b.H {
					return false
				}
			}
		}
		return pan(ev)
	})
	panel.Children(func() {
		bar := ui.Row(c).Opacity(v.grid).FillWidth().Height(52).AlignItems(ui.Center).Padding(0, 14).Gap(8)
		bar.Children(func() {
			if !compact {
				// 左边平时空着（标题照旧居中）；没有屏幕录制权限时放一个开权限的入口（用户 2026-12-16：状态字、窗口数都不要）
				ui.Row(c).Width(fuseOverviewSide).AlignItems(ui.Center).Children(func() {
					if v.capture {
						return
					}
					label := trAs("开启预览", "Turn on previews")
					b := ui.Row(c).Key("overview-allow").Padding(2, 6).Radius(rr(6)).Role(ui.RoleButton).Focusable().Label(label)
					fg := stok(c).primary
					bg := ui.Transparent
					if b.Hovered() {
						bg = k.track
					}
					fadeColor(b, "bg", bg, tweenControl)
					b.Children(func() { text(c, label, 12, 17, 500, fg).SingleLine() })
					solid = append(solid, b.Bounds())
					if b.Clicked() {
						diag.Push("融合: 总览里点「开启预览」，请求屏幕录制授权")
						fuseAllowCapture()
					}
				})
				ui.Box(c).Grow(1)
			}
			title, step := trAs("窗口总览", "Overview"), ""
			if v.selecting {
				title, step = trAs("选横排窗口", "Choose windows"), itoa(len(v.picks))+"/"+itoa(fuseSplitMax)
			}
			// 换成「选横排窗口」时交叉淡化
			head := text(c, title, 15, 21, 600, k.fg).Key("title-" + title).Transition(fuseSwapTr(c)).
				SingleLine().Role(ui.RoleHeading).Level(1).Focusable().AutoFocus(ui.FocusOptions{PreventScroll: true})
			if !v.selecting && a.fuseXmas() {
				fuseXmasHolly(c, bar, head)
			}
			if step != "" && sw >= 320 { // 选横排时已选几扇
				text(c, step, 12, 17, 600, k.muted).Padding(1, 6).Radius(6).Background(k.track)
			}
			ui.Box(c).Grow(1)
			actions := ui.Row(c).AlignItems(ui.Center).Gap(6)
			if !compact {
				actions.Width(fuseOverviewSide)
			}
			actions.Children(func() {
				if !compact {
					ui.Box(c).Grow(1)
				}
				if v.selecting { // 选横排：次操作「取消」是文字链接，主操作「横排 N 扇」主色实底，选够 2 扇才能点；⌘⏎ 同主操作
					cancel := ui.Row(c).Key("overview-split").Padding(2, 6).Radius(rr(6)).Role(ui.RoleButton).Focusable().Label(trAs("取消", "Cancel"))
					ink := hoverLink(cancel, k)
					cancel.Children(func() { text(c, trAs("取消", "Cancel"), 12, 17, 500, ink).SingleLine() })
					solid = append(solid, cancel.Bounds())
					if cancel.Clicked() {
						v.selecting, v.picks = false, nil
						c.Invalidate()
					}
					n := len(v.picks)
					label := trAs("横排 ", "Split ") + itoa(max(n, 2)) + trAs(" 个", "")
					tip := trAs("横排（⌘⏎）", "Split (⌘⏎)")
					if n < 2 {
						tip = trAs("至少选 2 个", "Choose at least 2")
					}
					s := stok(c)
					b := tipOf(c, ui.Row(c).Key("overview-arrange").Height(27).Padding(0, 11).Radius(rr(8)).AlignItems(ui.Center).Shrink(0).
						Role(ui.RoleButton).Focusable().Label(label).Disabled(n < 2), tip)
					bg := s.primary
					if b.Hovered() && n >= 2 {
						bg = s.primary.Alpha(.88)
					}
					fadeColor(b, "bg", bg, tweenControl)
					b.AnimatePose(ui.Pose{Scale: pressScale(b.Pressed(), .97)}, tweenControl)
					b.Children(func() { text(c, label, 12, 17, 600, gray(1, 1)).SingleLine() })
					solid = append(solid, b.Bounds())
					if n >= 2 && f.resize == nil && (b.Clicked() || c.Shortcut(ui.Cmd, ui.KeyEnter)) {
						plan := v.plan.clone()
						drop = func() {
							if f.overview == v && !f.placing && f.split == nil {
								a.fusePlaceSplit(f, plan, plan.slots[0], func(bool) {})
							}
						}
					}
				} else if len(f.slots) > 1 {
					label := trAs("横排", "Split")
					if f.split != nil {
						label = trAs("结束横排", "End split")
					}
					b := ui.Row(c).Key("overview-split").Height(27).Padding(0, 9).Gap(5).Radius(rr(8)).AlignItems(ui.Center).Role(ui.RoleButton).Focusable().Label(label)
					bg := k.track
					if b.Hovered() {
						bg = k.fg.Alpha(.14)
					}
					fadeColor(b, "bg", bg, tweenControl)
					b.Children(func() {
						if !compact && f.split == nil {
							licon(c, "columns-3", 14, k.fg)
						}
						text(c, label, 12, 17, 500, k.fg).SingleLine()
					})
					solid = append(solid, b.Bounds())
					if b.Clicked() && f.resize == nil {
						if f.split != nil {
							endSplit = true
						} else {
							if v.zoom != nil {
								v.reverse()
							}
							v.selecting, v.picks = true, nil
							c.Invalidate()
						}
					}
				}
				// 焦点模式（fusion_focus.go）：总览收起，舞台让出一条缩略图侧栏。图标开关（同左栏那枚），不和「并排」排成一排同款按钮
				if !v.selecting {
					tip := trAs("焦点模式", "Focus mode")
					if f.focus != nil {
						tip = trAs("退出焦点模式", "Exit focus mode")
					}
					ink := fuseInk{fg: k.fg, muted: k.muted, track: k.track, sel: k.fg.Alpha(.14), tick: k.fg.Alpha(.3)}
					b := a.fuseFocusButton(c, k, f, ink, 27, "overview-focus", tip)
					solid = append(solid, b.Bounds())
					if b.Clicked() && f.resize == nil {
						focus = true
					}
				}
				closeBtn := a.iconButtonElement(c, k, "x", 28, 15, trAs("关闭总览", "Close overview")).Focusable()
				solid = append(solid, closeBtn.Bounds())
				if closeBtn.Clicked() {
					closeView = true
				}
			})
		})
		list := ui.Scroll(c).FillWidth().Grow(1).Basis(0).Scrollbars(false)
		list.Children(func() {
			ui.Column(c).FillWidth().Gap(gap).Padding(gap, 0).AlignItems(ui.Center).Children(func() {
				for start := 0; start < n; start += cols {
					ui.Row(c).AlignItems(ui.Start).Width(cw*float32(cols) + gap*float32(cols-1)).Gap(gap).Children(func() {
						for i := start; i < min(n, start+cols); i++ {
							if i == len(f.slots) {
								if v.selecting {
									break
								}
								label := trAs("添加窗口", "Add windows")
								// 进入「选并排」时这一格缩小淡出，退出时淡回来
								tile := ui.Box(c).Opacity(v.tileAlpha(i)).Size(cw-12, ch-12).Margin(6).Center().Key("overview-add").Role(ui.RoleButton).Focusable().Label(label).Radius(rr(10)).Border(1, k.floatBorder).
									Transition(fuseRailTr(c, false))
								bg := k.fg.Alpha(.035)
								if tile.Hovered() {
									bg = k.fg.Alpha(.08)
								}
								fadeColor(tile, "add", bg, tweenControl)
								if a.fuseXmas() {
									fuseXmasGift(c, tile, k)
								}
								tile.Children(func() { licon(c, "plus", 32, k.muted) })
								solid = append(solid, tile.Bounds())
								add = tile.Clicked()
							} else if a.fuseOverviewTile(c, k, f, i, cw, ch, compact, railPick == f.slots[i] && !v.selecting, &previews[i]) {
								pick = f.slots[i]
							}
						}
					})
				}
			})
		})
		if v.plan != nil && v.selecting {
			solid = append(solid, a.fuseArrangeBar(c, k, f, v, sw))
		}
		for _, item := range previews {
			a.fuseOverviewImageView(c, k, f, item)
			if item.button != (ui.Element{}) {
				solid = append(solid, item.button.Bounds())
			}
		}
		if !ghost {
			fuseOverviewNumbers(c, k, f, previews, float32(r.Y)+52, float32(r.Y)+sh)
		}
	})
	if ghost {
		return
	}
	d := v.drag
	v.drag = nil
	for _, item := range previews {
		if item.button.Dragging() {
			if d == nil || d.source != item.slot {
				d = a.fuseRailBegin(f, item.slot)
				// 记下拿起的位置：缩略图跟着指针时，指针压在卡片的同一处
				x, y, _ := c.Root().PointerPosition()
				d.from = item.box.Bounds()
				// 按在卡片标题上（预览框外）时收进框内：缩略图总在指针下面
				d.grab = ui.Point{X: min(max(12, x-d.from.X), d.from.W-12), Y: min(max(12, y-d.from.Y), d.from.H-12)}
			}
			v.drag = d
			a.fuseSplitDragHint(c, k, f, d)
			break
		}
		if pt, ok := item.button.DragMissed(); ok && d != nil && d.source == item.slot {
			drop = a.fuseSplitRelease(c, f, d, pt, previews)
			break
		}
	}
	return
}

func (a *app) fuseOverviewTile(c *ui.Context, k tokens, f *fusion, i int, w, h float32, compact, fromRail bool, item *fuseOverviewPreview) bool {
	s := f.slots[i]
	v := f.overviewShown()

	card, loaded := v.cards[s]
	title := card.title
	if title == "" {
		title = s.Title
	}
	away := fuseAwayName(s.absence)

	state := f.stateOf(s)
	status := tr(fuseStateNames[state])
	if state == fuseAsk {
		status = trAs("需要你处理", "Needs attention")
	}
	// 读屏带 ⌘N（第 10 个起没有 ⌘ 数字键）；卡上的序号按住 ⌘ 才浮出（fuseOverviewNumbers）
	desc := s.App + " · " + status
	if item.number > 0 {
		desc += " · ⌘" + itoa(item.number)
	}
	no := slices.Index(v.picks, s) + 1 // 选横排时它是第几扇（0 = 没选）
	item.slot, item.alpha = s, v.tileAlpha(i)
	if v.selecting && no == 0 && len(v.picks) >= fuseSplitMax { // 选满了：其余卡片变淡
		item.alpha *= .4
	}
	tile := ui.Column(c).Opacity(item.alpha).Width(w).Gap(6).Key("overview-slot-" + itoa(int(s.ID)))
	accent := stok(c).primary
	line := ui.Transparent
	selected := !v.selecting && s == f.cur
	if !selected && no == 0 && tile.Hovered() {
		line = k.muted.Alpha(.46)
	}
	var preview ui.Element
	tile.Children(func() {
		// 悬停描边渐变；选中框是另一层（见下），换选中时从上一张卡片滑过来
		ui.Box(c).Size(w, h).Padding(4).Border(2, line).Radius(rr(15)).Key("frame").Transition(fuseColorTr(c)).Children(func() {
			preview = ui.Box(c).Fill().Radius(rr(10)).Clip().Center().Background(k.card).Padding(1)
			item.box = preview
			if s == f.cur && v.zoom == nil {
				if v.enter.slot == s && v.enter.from.W == 0 {
					preview.ScrollIntoView()
				}
				v.enter.from = preview.Bounds()
			}
			if card.thumb != nil && !s.away {
				return
			}
			preview.Children(func() {
				ui.Column(c).AlignItems(ui.Center).Gap(8).Children(func() {
					size := float32(30)
					if a.appIcon(s.Bundle) != nil {
						size = 38
					}
					item.icon = ui.Box(c).Size(size, size)
					switch {
					case away != "":
						text(c, away, 12, 17, 500, k.muted)
					case !v.capture && compact:
						text(c, trAs("未开启屏幕录制", "Screen Recording off"), 11, 16, 450, k.muted)
					case loaded:
						text(c, trAs("预览不可用", "Preview unavailable"), 11, 16, 450, k.muted)
					}
				})
			})
		})
		ui.Column(c).FillWidth().Padding(0, 6).Gap(2).Children(func() {
			ui.Row(c).FillWidth().AlignItems(ui.Center).Gap(6).Children(func() {
				if img := a.appIcon(s.Bundle); img != nil {
					ui.Image(c, img).Size(18, 18).Shrink(0)
				}
				text(c, s.App, 13, 19, 600, k.fg).Grow(1).Basis(0).SingleLine()
				side := ""
				switch i, n := f.split.index(s), f.split.count(); {
				case v.selecting: // 选横排时序号在卡片角上
				case n == 2 && i == 0:
					side = trAs("左侧", "Left")
				case n == 2 && i == 1:
					side = trAs("右侧", "Right")
				case i >= 0:
					side = trAs("横排 ", "Split ") + itoa(i+1) + "/" + itoa(n)
				}
				if side != "" {
					text(c, side, 11, 16, 500, k.muted).Padding(1, 5).Background(k.track).Radius(5).Shrink(0).SingleLine().
						Key("side-" + side).Transition(fusePopTr(c))
				}
				if state != fuseQuiet {
					fg, bg := k.muted, k.track
					switch state {
					case fuseAsk:
						fg, bg = ui.RGB(52, 39, 0), ui.RGB(255, 220, 72)
					case fuseRun:
						fg, bg = accent, accent.Alpha(.12)
					case fuseNews:
						fg = fuseNewsColor(k.window, fuseInkOn(k.window))
						bg = fg.Alpha(.12)
					case fuseDone:
						fg = fuseDoneColor(k.window, fuseInkOn(k.window))
						bg = fg.Alpha(.12)
					}
					text(c, status, 11, 16, 600, fg).Padding(1, 6).Background(bg).Radius(5).Shrink(0).SingleLine()
				}
			})
			if title != "" && title != s.App {
				text(c, title, 11, 16, 400, k.muted).FillWidth().SingleLine()
			} else {
				ui.Box(c).Height(16)
			}
		})
		// 用空的命中层拖动，避免 mygo 复制整张卡片。窗口号不会被左栏排序接收。
		description := title
		if item.shared {
			description += trAs(" · 再按同一快捷键在横排内轮换", " · Press again to cycle through the split")
		}
		item.button = ui.Box(c).Absolute().Left(0).Top(0).Right(0).Bottom(0).
			Role(ui.RoleButton).Focusable().Label(desc).Description(description).Drag(s.ID)
		if selected { // 选中框：换选中时从上一张卡片滑过来（同一个 Match）
			ring := ui.Box(c).Absolute().Left(0).Top(0).Size(w, h).Border(2, accent).Radius(rr(15)).PassThrough().Key("ring")
			if !reduceMotion(c) {
				ring.Transition(ui.ElementTransition{Animation: &springSnappy, Position: true, Size: true, Match: layoutID{"overview-ring"},
					Enter: &ui.Motion{Opacity: 0, Scale: .98}, Exit: &ui.Motion{Opacity: 0, Scale: .98}, ExitDuration: 120 * time.Millisecond})
			}
		}
		if no > 0 { // 选横排：主色框 + 左上角序号（按横排预览顺序）
			ui.Box(c).Absolute().Left(0).Top(0).Size(w, h).Border(2, accent).Radius(rr(15)).PassThrough().Key("pick-ring").Transition(fusePopTr(c))
			ui.Box(c).Absolute().Left(12).Top(12).Size(22, 22).Radius(11).Background(accent).Center().PassThrough().
				Shadow(0, 1, 3, 0, gray(0, .25)).Key("pick-no").Transition(fusePopTr(c)).
				Children(func() { text(c, itoa(no), 12, 16, 700, gray(1, 1)).FontFeatures("tnum") })
		}
	})
	if !v.reduced && v.zoom == nil && v.enter.slot != s {
		tile.AnimatePose(ui.Pose{Scale: pressScale(item.button.Pressed() && !item.button.Dragging(), .985)}, tweenControl)
	}
	// 左栏点击也在对应卡片上取起点，包含当前滚动偏移。
	if !item.button.Clicked() && !fromRail {
		return false
	}
	v.keyboard = !fromRail && item.button.FocusVisible()
	v.origin = ui.Rect{}
	if !reduceMotion(c) && !v.selecting && !s.away {
		v.origin = preview.Bounds()
	}
	return true
}

// fuseOverviewNumbers：按住 ⌘ 时每张卡的预览左上角浮出左栏序号（和左栏同一个状态源 f.showNumbers、同一套编号：
// 一页并排算一格，笔记不占左栏不编号）。画在预览图那几层之后，不然被图盖住。只给序号整个露在列表里的卡画：
// 顶上滚到标题栏底下、底下滚出面板的不画（AttachTo 会把挂件挪回窗口里，滚出去的几张的序号会叠在最后一排上）。
func fuseOverviewNumbers(c *ui.Context, k tokens, f *fusion, previews []fuseOverviewPreview, top, bottom float32) {
	v := f.overview
	if !f.showNumbers || v == nil || v.selecting || v.zoom != nil || f.railSort.active != "" || f.resize != nil {
		return
	}
	for _, item := range previews {
		n := item.number - 1
		if n < 0 || item.box == (ui.Element{}) {
			continue
		}
		if y := item.box.Bounds().Y; y < top || y+6+20 > bottom {
			continue
		}
		pop := fusePopTr(c) // 同左栏：自上而下依次弹出
		if pop.Animation != nil {
			stagger := *pop.Animation
			stagger.Delay = time.Duration(min(n, 8)) * 18 * time.Millisecond
			pop.Animation, pop.ExitDelay = &stagger, -1
		}
		ui.Row(c).AttachTo(item.box, ui.AnchorTopLeft, ui.AnchorTopLeft).Top(6).Left(6).Padding(0, 6).Gap(5).Height(20).Radius(rr(6)).AlignItems(ui.Center).
			Background(k.fg).Opacity(item.alpha).PassThrough().AccessHidden(true).Key("overview-num-" + itoa(int(item.slot.ID))).Transition(pop).
			Children(func() {
				ink := fuseInkOn(k.fg).fg
				text(c, itoa(item.number), 12, 16, 650, ink).FontFeatures("tnum").PassThrough()
				if item.shared {
					text(c, trAs("再按轮换", "Press again to cycle"), 11, 16, 500, ink).SingleLine().PassThrough()
				}
			})
	}
}

func (a *app) fuseOverviewPick(f *fusion, s *fuseSlot) {
	idx := slices.Index(f.slots, s)
	if idx < 0 || a.fuse != f || f.overview == nil || f.resize != nil || a.fuseDropBusy() {
		return
	}
	if owner, ok := f.host.Owner(s.ID); !ok || owner != s.PID {
		a.showHUD("warn", trAs("窗口已变化，请重新选择", "Window changed. Choose again."))
		return
	}
	if v := f.overview; v.selecting {
		next := append(slices.Clone(v.picks), s)
		switch at := slices.Index(v.picks, s); {
		case at >= 0: // 再点一次：取消，后面的序号往前补
			v.picks = slices.Delete(v.picks, at, at+1)
		case s.away || !f.host.OnScreen(s.ID):
			a.showHUD("warn", trAs("请选择当前桌面上的窗口", "Choose windows on this desktop"))
		case len(v.picks) >= fuseSplitMax:
			a.showHUD("warn", fmt.Sprintf(trAs("最多横排 %d 个窗口", "At most %d windows"), fuseSplitMax))
		case !fuseSplitFits(f.splitRoom(), next): // 外框拉到整屏宽也放不下
			diag.Push("融合: 选横排第 %d 扇放不下（最宽舞台 %.0f）", len(next), f.splitRoom())
			if len(v.picks) < 2 {
				a.showHUD("warn", trAs("屏幕太窄，放不下横排", "Screen too narrow to split"))
			} else {
				a.showHUD("warn", fmt.Sprintf(trAs("这块屏幕最多横排 %d 个窗口", "This screen fits %d windows"), len(v.picks)))
			}
		default:
			v.picks = next
		}
		a.fuseRepaint()
		return
	}
	v := f.overview
	if f.shot || f.railSort.active != "" {
		return
	}
	if v.origin.W > 0 && v.origin.H > 0 && !s.away {
		if v.expanding(s) {
			v.reverse()
			a.fuseRepaint()
			return
		}
		begin := float32(0)
		if v.enter.slot == s {
			begin = v.enter.position
		}
		// 改选时，上一张已离开列表的卡片从原位置收回。
		if v.zoom != nil {
			v.enter = *v.zoom
		} else if v.enter.slot == s {
			v.enter.slot = nil
		}
		v.enter.begin = v.enter.position
		v.zoom = &fuseOverviewZoom{slot: s, from: v.origin, begin: begin, position: begin, gridFrom: v.grid, keyboard: v.keyboard}
	}
	a.fuseChooseSlot(idx, v.keyboard)
}

// fuseOverviewGlass：总览底和主面板一样，是液态玻璃加一层半透明面板色（用户 2026-12-14：原来的实色底发黑不好看）。
// 系统玻璃模糊的是外框后面的真实窗口。以下情况用不透明的主题色：没有系统玻璃（macOS 26 以前、减少透明度）、
// 玻璃设为「无」、不透明主题；以及点开窗口放大到位之后——预览已盖满舞台，接着要淡出露出真窗口，
// 而系统玻璃不跟元素透明度，留着它淡出到最后会一下消失。面板透明度为 0（等首图、减弱动态收起）时
// 也关掉：透明度 0 在 mygo 里不算不可见，系统玻璃照样放上去。
type fuseOverviewGlass struct {
	on           bool
	style        int
	tint, opaque ui.Color
	v            *fuseOverview // 每次打开总览记一次系统玻璃是否生效
}

func (a *app) fuseOverviewGlass(k tokens, v *fuseOverview, shown bool) fuseOverviewGlass {
	g := fuseOverviewGlass{opaque: ui.RGB(k.window.R, k.window.G, k.window.B), tint: k.window, v: v}
	glass := a.store.Settings().Glass
	if !shown || k.th.Opaque() || glass == "none" || v.zoom != nil && v.zoom.position >= 1 {
		return g
	}
	g.on = true
	if glass == "clear" {
		g.style = 1
	}
	g.tint = k.window.Alpha(float32(a.store.Settings().PanelAlpha() / 0.62)) // 与主面板同一浓度（Alpha 是相乘）
	return g
}

func (g fuseOverviewGlass) NativeGlass() (ui.NativeGlassSpec, bool) {
	return ui.NativeGlassSpec{Style: g.style}, g.on
}

func (g fuseOverviewGlass) PaintMaterial(p *ui.Painter, box ui.Rect, radii [4]float32) {
	native := p.NativeGlassSupported() && !p.Preferences().ReduceTransparency
	if g.on && g.v != nil && g.v.glassLogged.CompareAndSwap(false, true) {
		diag.Push("融合: 总览底 系统玻璃=%t（支持=%t 减少透明度=%t）", native, p.NativeGlassSupported(), p.Preferences().ReduceTransparency)
	}
	if g.on && native {
		p.Hole(box, radii) // 系统玻璃从这里透上来
		p.Fill(box, g.tint, radii[0])
		return
	}
	p.Fill(box, g.opaque, radii[0])
}
