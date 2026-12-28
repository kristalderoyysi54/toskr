package main

import (
	"cmp"

	"github.com/egoist/mygo/ui"

	"github.com/toskr/native/internal/macos"
	"github.com/toskr/native/internal/store"
)

var (
	// fuseSpineNum：侧脊（面板）窗口在窗口服务器里的编号，没有窗口时为 0。测试换掉它。
	fuseSpineNum = func(a *app) uint32 {
		if a.panel == nil {
			return 0
		}
		return macos.WindowNumber(a.panel.NativeHandle())
	}
	// fuseSpineLevel：侧脊置顶（low=false），或退回普通层、紧贴在外框上面（low=true）。测试换掉它。
	fuseSpineLevel = func(a *app, f *fusion, low bool) {
		if a.panel == nil {
			return
		}
		a.panel.SetAlwaysOnTop(!low)
		if low && f.frameID != 0 {
			macos.OrderWindow(a.panel.NativeHandle(), true, f.frameID)
		}
	}
)

// fuseSpineZ：侧脊跟着外框排前后（用户 2026-12-16：前台是别的软件时，侧脊盖到了它的窗口上面）。外框高一层时侧脊照旧置顶；
// 别的窗口压到外框边上、外框退回普通层时，侧脊也退回普通层、紧贴在外框上面：被那扇窗口盖住的部分看不见，没盖着的地方照旧能点
// （发送目标仍是前台那个应用，见 hidesSpine）。展开成面板时置顶。外框每次换层 / 重排、侧脊展开收回时调。
func (a *app) fuseSpineZ() {
	if f := a.fuse; f != nil {
		fuseSpineLevel(a, f, !f.open && f.z == fuseZAbove)
	}
}

// 侧脊窗口只有 46 点宽。悬停和键盘时机仍交给按钮，提示文字由旁边的融合外框绘制。
type fuseSpineTip struct {
	label string
	y     float32 // 距侧脊上沿的窗口点数
	more  string  // 第二行；空 = 只有一行
}

func (f *fusion) setSpineTip(tip fuseSpineTip) {
	if f.spineTip == tip {
		return
	}
	f.spineTip = tip
	if f.win != nil {
		f.win.Invalidate()
	}
}

// 完整面板下方固定一个当前窗口入口（待看建议数作为它的角标），再列出主面板的快捷页。
// 用窗口坐标算高度，让缩放后的图标与 fuseTick 看到的悬停区对齐。短窗先收起文字，保留每个入口。
const fuseSpinePad = 6

func fuseSpineCellH(h int) int { return fuseSpineCells(h, 7) }

// fuseSpineCells：n 格分 h 高时每格多高。
func fuseSpineCells(h, n int) int {
	room := h - 2*fuseSpinePad - 2*10 - 4*4 // 两条分隔带，四处按钮间距
	// 不够高时先缩到 45（放大到 125% 时图标和文字也都还在），给下面的笔记格腾地方；再矮才连文字一起收
	return min(48, room/n, max(45, (room-14-3*40)/n))
}

func fuseSpineHover(y, h int) bool {
	return y >= fuseSpinePad && y < fuseSpinePad+fuseSpineCellH(h)
}

// page 为 -1 时按上次停留的页签和子页打开。收件箱走现有笔记抽屉。
func (a *app) fuseShowMain(page int, inbox bool) {
	if a.fuse == nil {
		return
	}
	a.fuseGoPage(page, inbox, false)
	a.fuseSetOpen(true)
	if a.panel != nil {
		a.panel.Invalidate()
	}
}

// fuseGoPage 换到要看的一页。card：给侧脊旁的单页卡片用——收件箱直接筛出来，不借笔记页底部的抽屉。
func (a *app) fuseGoPage(page int, inbox, card bool) {
	a.fuse.tools.stopSample()
	a.fuse.tools.visible = false
	a.fuseToolsRepaint()
	if inbox {
		page = pageNotes
		a.searchOpen, a.query, a.noteFilter = false, "", ""
		a.chosen.Clear()
		if !card && a.drawerMode() && a.counts[store.SectionInbox] > 0 {
			if !a.inboxDrawerOpen() {
				a.patchSettings(func(s *store.Settings) { s.InboxOpen = true })
			}
		} else {
			a.noteFilter = store.SectionInbox
			for _, s := range a.store.Sections() {
				if s.ID == store.SectionInbox && s.Collapsed {
					s.Collapsed = false
					_ = a.store.UpdateSection(s)
				}
			}
			a.scrollPageTop(pageNotes)
		}
		if a.page == pageNotes {
			a.reload() // 没有换页时，手动刷新抽屉和分组。
		}
	} else if page == pageNotes && a.noteFilter == store.SectionInbox {
		a.pickNoteGroup("")
	}
	if page == pageNotes {
		a.noteSub = subNotes
	} else if page == pageTasks && a.taskSub == 2 {
		a.taskSub = 0 // 离开订阅子页
	}
	if page >= 0 {
		a.switchPage(page)
	}
}

func (a *app) fuseSpineItems(c *ui.Context, groundAt func(float32) ui.Color) {
	_, h := c.Size()
	z := c.Zoom()
	w := fuseSpineW / z
	height := int(h*z + 0.5)
	cell := fuseSpineCellH(height)
	f := a.fuse
	folder := a.fuseFolder(f.cur.Bundle)
	xmas := a.fuseXmas() // 节日装饰（fusion_xmas.go）
	var hover fuseSpineTip
	if f.spineMid == nil {
		f.spineMid = map[string]int{}
	}
	watching, pending := a.fuseToolsBadge()
	away, awayName := a.fuseAwayTarget()
	day, clock := a.offworkToday() // 下班倒计时（fusion_offwork.go）
	var action func()
	var trigger string
	var keyboard bool
	y := fuseSpinePad
	dividers := 0
	divider := func(gap int) {
		mid := float32(y+gap/2) / z
		dividers++
		ui.Box(c).Absolute().Top(mid).Left(w/4).Size(w/2, 1/z).Background(fuseInkOn(groundAt(mid)).sel).
			Key("spine-div-" + itoa(dividers)).Transition(fuseMoveTr(c))
		y += gap
	}
	button := func(icon, label, tip string, count int, run func()) {
		ch := float32(cell) / z
		top := float32(y) / z
		ground := groundAt(top + ch/2)
		ink := fuseInkOn(ground)
		fg, badge := ink.fg.Alpha(0.8), ink.fg.Alpha(0.72)
		active := icon == "focus"
		bg := ui.Transparent
		if active {
			// 侧栏跟随窗口取色。状态用成对的前景与底色，避免在彩色网页上失去辨识度。
			if fuseLuma(ground) < .18 {
				fg, bg = ui.RGB(148, 201, 255), ui.RGB(25, 55, 92)
			} else {
				fg, bg = ui.RGB(20, 87, 202), ui.RGB(224, 237, 255)
			}
			badge = fg
		} else if icon == "blend" {
			fg = ink.fg
			dark, light := ui.RGB(36, 96, 211), ui.RGB(148, 196, 255)
			if contrast(dark, ground) >= 4.5 {
				fg = dark
			} else if contrast(light, ground) >= 4.5 {
				fg = light
			}
		}
		if count > 0 && (icon == "blend" || icon == "focus") {
			// 待看建议数用琥珀色角标，与收件、任务的灰色计数区分。
			badge = ui.RGB(153, 66, 0)
			if fuseLuma(ground) < .18 {
				badge = ui.RGB(255, 198, 111)
			}
		}
		// 「融合 / 监听 / 暂停」是同一格换图标：按格认身份，图标在格里交叉淡化（fuseSwapTr）；多出文件夹时各格滑到新位置
		key := "spine-" + icon
		if icon == "blend" || icon == "focus" || icon == "circle-pause" {
			key = "spine-tools"
		}
		b := ui.Column(c).Absolute().Top(top).Left(3).Size(w-6, ch).Center().Radius(rr(8)).Key(key).Transition(fuseMoveTr(c)).
			Role(ui.RoleButton).Label(tip).Focusable()
		f.spineMid[icon] = y + cell/2
		on := icon == "archive" && f.scenePop != nil || icon == offworkIcon && f.offwork.shown() || f.card.icon == icon || icon == "folder" && f.card.icon == "inbox" && folder == store.SectionInbox
		if !f.open && !f.hidesSpine() && !f.shot && !f.slide.active && !on && !f.cardOn() { // 卡片浮层开着：提示会和它叠在一起，不出
			ui.TooltipBase(c, b, func(t ui.Element) {
				t.AccessHidden(true)
				hover = fuseSpineTip{label: tip, y: float32(y) + float32(cell)/2}
				if icon == offworkIcon {
					hover.more = a.offworkMore(day)
				}
			})
		}
		if menu := a.fuseSpineCellMenu(f, icon, folder); menu != nil {
			b.ContextMenu(menu)
		}
		if !f.open && f.spineFocus == icon {
			b.Focus(ui.FocusOptions{PreventScroll: true})
			f.spineFocus = ""
		}
		gap := float32(2)
		if active {
			b.Border(1/z, fg.Alpha(.32))
			if count > 0 {
				// 给右上角的计数留白，各种位数共用同一图标位置。
				b.Padding(5/z, 0, 0, 0)
				gap = 1 / z
			}
			if b.Hovered() {
				bg = fuseMixColor(bg, fg, .10)
			}
		} else if b.Hovered() || on {
			bg = ink.track
		}
		if !f.open && f.bye == nil {
			if over, say := a.fuseSpineDrop(b, icon); over {
				bg = ink.track
				b.Border(1.5/z, fuseInkOn(ground).fg.Alpha(.8))
				hover = fuseSpineTip{label: say, y: float32(y) + float32(cell)/2}
			}
		}
		fadeColor(b, "bg", bg, tweenControl)
		if !reduceMotion(c) {
			b.AnimatePose(ui.Pose{Scale: pressScale(b.Pressed(), .93)}, tweenControl)
		}
		b.Children(func() {
			// 图标和文字一起换：旧的模糊淡出、新的模糊淡入
			ui.Column(c).Center().Gap(gap).Key("face-" + icon).Transition(fuseSwapTr(c)).Children(func() {
				if icon == "toskr" {
					hudLogoOnce.Do(loadHUDLogo)
					if hudLogo != nil {
						size := min(ch-2, float32(20))
						logo := ui.Image(c, hudLogo).Size(size, size)
						if xmas {
							fuseXmasLogoHat(c, logo, b.Hovered())
						}
					}
				} else {
					// 最短窗口加上文件夹后每格只有 20 点，图标仍保留至少 12 点。
					size := min(15, max(12/z, ch-12/z))
					if active {
						size = min(18, 20/z, max(12/z, ch-12/z))
						if count > 0 && ch >= 36 {
							size = min(size, ch-min(15, 16/z)-7/z)
						}
					}
					if icon == offworkIcon {
						offworkRing(c, size, day.frac(), day.left > 0 && day.left <= offworkSoon, ground, ink)
					} else {
						licon(c, icon, size, fg)
					}
				}
				if ch >= 36 {
					if active {
						text(c, label, min(11, 12/z), min(15, 16/z), 600, fg).SingleLine()
					} else {
						text(c, label, 9, 13, 500, fg).MaxWidth(w - 8).SingleLine()
					}
				}
			})
			if icon == "toskr" && away {
				// 前台是融合外的应用：右上角叠它的图标，表示发送对象是它（同计数角标的位置）。
				size, ring := 15/z, 1.5/z
				offset := max(-4/z, ch/2-22)
				ui.Box(c).Absolute().Top(offset).Right(1.5/z-3).Size(size+2*ring, size+2*ring).Radius(5 / z).Background(ground).Center().
					PassThrough().Key("spine-away-target").Transition(fusePopTr(c)).Children(func() {
					if img := a.appIcon(a.target.BundleID); img != nil {
						ui.Image(c, img).Size(size, size).Radius(4 / z)
					} else {
						ui.Box(c).Size(size, size).Radius(4 / z).Background(ink.track).Center().Children(func() { licon(c, "app-window", 9/z, ink.fg) })
					}
				})
			}
			if count > 0 {
				// 角标独立贴在窄栏右上方，按窗口点计量，不参与图标和文字的居中。
				num, size, bh := itoa(count), 8/z, 11/z
				if active && count < 10 {
					size, bh = 9/z, 12/z
				}
				if count > 99 {
					num, size, bh = "99+", 7/z, 10/z
				}
				bw := max(bh, textW(c, num, size, 600)+3/z)
				// 短窗允许借用上方 4 点按钮间隔，避免 99+ 压到图标。
				offset, right := max(-4/z, ch/2-22), 1.5/z-3
				if active {
					offset, right = -3/z, -3
				}
				ui.Box(c).Absolute().Top(offset).Right(right).Size(bw, bh).Radius(bh / 2).Background(badge).Center().PassThrough().
					Key("count").Transition(fusePopTr(c)).Children(func() {
					text(c, num, size, bh, 600, fuseInkOn(badge).fg).SingleLine()
				})
			}
		})
		if b.Hovered() && !f.open && !f.slide.active { // 光标到了入口上：点下去要画的那一页先排好
			a.warm.full = icon == "toskr"
			switch icon {
			case "toskr":
				a.warmPage(c.Now(), a.page)
			case "clipboard-list":
				a.warmPage(c.Now(), pageClip)
			case "notebook-pen", "inbox", "folder":
				a.warmPage(c.Now(), pageNotes)
			case "list-todo":
				a.warmPage(c.Now(), pageTasks)
			}
		}
		if b.Clicked() {
			action, trigger, keyboard = run, icon, b.FocusVisible()
		}
		y += cell
	}
	full := trAs("打开 Toskr", "Open Toskr")
	if away {
		full += trAs(" · 发送到 ", " · Sends to ") + awayName
	}
	button("toskr", "Toskr", full, 0, func() { a.fuseShowMain(-1, false) })
	// 不改「Toskr」的命中范围和 HUD 锚点。多出文件夹时，剩下七格等分可用高度。
	const folderGap = 8
	left := height - cell
	if folder != "" {
		left -= folderGap
		cell = fuseSpineCellH(left)
	}
	// 下班倒计时那一格：太矮、放不下时不出，不挤掉别的格
	if clock {
		n := 7
		if folder != "" {
			n = 8
		}
		if h := fuseSpineCells(left-4, n); h >= offworkCellMin {
			cell = h
		} else {
			clock = false
		}
	}
	divider(10)
	// 新建入口在面板里：没有规则时首页就是新建，有规则时列表标题旁有「新建区域提醒」。
	icon, label, tip := "blend", trAs("工具", "Tools"), trAs("当前窗口的融合工具", "Fusion tools for this window")
	if watching {
		icon, label, tip = "focus", trAs("监听", "Live"), trAs("查看规则", "View rules")
		if away {
			icon, label, tip = "circle-pause", trAs("暂停", "Paused"), trAs("监听已暂停", "Monitoring paused")
		}
	}
	if pending > 0 {
		tip = trAs("查看待处理建议", "View suggestions")
	}
	button(icon, label, tip, pending, func() { a.fuseToolsOpen(false) })
	y += 4
	mid, half := y+cell/2, cell/2
	button("archive", trAs("现场", "Scenes"), trAs("打开封存的现场", "Open scenes"), len(a.sceneCards()), func() { a.scenePopToggle(mid, half, f.slide.keyboard) })
	divider(10)
	for _, p := range a.visiblePages() {
		open := func(icon string) func() {
			return func() { a.fuseCardTap(icon, func() { a.fuseShowMain(p, false) }) }
		}
		switch p {
		case pageClip:
			button("clipboard-list", trAs("剪贴", "Clips"), trAs("打开剪贴板", "Open clipboard"), 0, open("clipboard-list"))
		case pageNotes:
			button("notebook-pen", trAs("笔记", "Notes"), trAs("打开笔记", "Open notes"), 0, open("notebook-pen"))
		case pageTasks:
			button("list-todo", trAs("任务", "Tasks"), trAs("打开任务", "Open tasks"), a.overdueCount(), open("list-todo"))
		}
		y += 4
	}
	button("inbox", trAs("收件", "Inbox"), trAs("打开收件箱", "Open inbox"), a.counts[store.SectionInbox], func() {
		a.fuseCardTap("inbox", func() { a.fuseShowMain(pageNotes, true) })
	})
	f.offworkAt = offworkSpot{}
	if clock {
		y += 4
		f.offworkAt = offworkSpot{y + cell/2, cell / 2}
		label := trAs("下班", "Wrap up")
		if day.lunch {
			label = trAs("午饭", "Lunch")
		}
		button(offworkIcon, label, day.leftText(), 0, a.offworkToggle)
	}
	if folder != "" {
		divider(folderGap)
		name := a.sectionName(folder)
		button("folder", name, trAs("打开笔记文件夹 · ", "Open folder · ")+name, 0, func() { a.fuseCardTap("folder", func() { a.fuseOpenFolder(folder) }) })
	}
	y = a.fuseStashTabs(c, y, height, groundAt, &hover)
	if f.bye != nil {
		return // 退出后淡出期间只画样子（fusion_bye.go）
	}
	f.setSpineTip(hover)
	a.fuseTourSpineScrim(c, tok(c), f, w, float32(height)/z)
	if blank := height - fuseSpinePad - y; blank > 0 && !f.open {
		a.fuseSidebarPan(ui.Box(c).Absolute().Top(float32(y)/z).Left(0).Size(w, float32(blank)/z), f)
		if xmas {
			fuseXmasSpineCalendar(c, float32(y)/z, float32(height-fuseSpinePad)/z, w, z)
		}
	}
	if f.scenePop != nil && c.Shortcut(0, ui.KeyEscape) { // 点「现场」格后键盘在侧脊这扇窗里
		a.sceneSoon(func() {
			if a.fuse == f && f.scenePop != nil {
				a.scenePopDismiss(f)
			}
		})
	}
	if f.offwork.shown() && c.Shortcut(0, ui.KeyEscape) {
		a.sceneSoon(func() {
			if a.fuse == f && f.offwork != nil {
				a.offworkDismiss(f)
			}
		})
	}
	// 收起的侧栏是另一个窗口，拖动时由它接收 Esc。
	if r := f.resize; r != nil && r.edge == fusePan && !r.up && c.Shortcut(0, ui.KeyEscape) {
		a.fuseResizeTo(fuseCursor(), true, true)
	}
	// 窗口宽度要在本帧结束后再改。等待期间退出或切换窗口时不把动作带到另一格。
	if action != nil && !f.open && !a.deliverBusy {
		slot := f.cur
		fuseAsync(func() {
			a.onMain(func() {
				if a.fuse == f && f.cur == slot && !f.open && !a.deliverBusy {
					f.spineFocus, f.slide.keyboard = trigger, keyboard
					action()
					f.armed = true // 点击时已经进过侧脊，下一拍光标可能已经移开。
				}
			})
		})
	}
}

// fuseAwayTarget：前台是融合外的应用、侧脊仍留着时，返回 true 和发送目标的名字（侧脊角标与提示用）。
func (a *app) fuseAwayTarget() (bool, string) {
	f := a.fuse
	if f == nil || f.park&fuseParkAway == 0 || f.hidesSpine() || a.target.BundleID == "" {
		return false, ""
	}
	return true, cmp.Or(a.target.Name, a.target.BundleID)
}
