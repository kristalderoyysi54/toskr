package main

import (
	"fmt"
	"slices"
	"time"

	"github.com/egoist/mygo"
	"github.com/egoist/mygo/ui"

	"github.com/toskr/native/internal/diag"
	"github.com/toskr/native/internal/macos"
)

// 融合布局的两块画面：外框（左缘图标轨 + 围住舞台的边）与侧脊（主面板收起后的 46 宽细条）。

// 轨道上换应用时洞里那层盖板的淡入 / 淡出。
var (
	fuseVeilIn  = tw(70, easeStandard)
	fuseVeilOut = tw(120, easeStandard)
	// 当前窗口动起来时外框的淡出，和停稳后在新位置的淡入。
	fuseFormOut = tw(90, easeStandard)
	fuseFormIn  = tw(200, easeStandard)
)

// fuseFrameView 画外框。舞台那块是洞：不画，鼠标也穿过去（SetInputRegion）；洞的四角补成圆角，
// 应用窗口自己的圆角外面露出来的是外框的颜色，不是后面的桌面。
// 底色是当前窗口的边缘色，换色时渐变：四条边颜色一样时整个一个颜色（fuseTintOf）；不一样时四条带子各照着
// 挨着的那条窗口边画（fuseBands）。轨道上的东西按它所在那一处底色的明暗取前景色，不看 Toskr 自己的浅 / 深色。
// 轨道：停靠的窗口各一格（点了换到最上面），底部是「窗口总览」和「退出融合」。
func (a *app) fuseFrameView(c *ui.Context) {
	registerFonts()
	k := tok(c)
	c.Root().Background(ui.Transparent)
	f := a.fuse
	if f == nil {
		return
	}
	if !f.overviewShut.IsZero() { // 收起总览后外框第一帧：离收起很久 = 界面线程被别的事卡住，总览在屏上停了这么久
		diag.Push("融合: 收起总览后外框第一帧 %dms", fuseNow().Sub(f.overviewShut).Milliseconds())
		f.overviewShut = time.Time{}
	}
	a.fusePanelNumbers(c)
	row := ui.Row(c).Fill()
	// 当前窗口在改大小或被应用自己挪：整个外框淡出（fuseCastOff），停稳后在新位置淡回来。按着拖着走的不淡出（fuseTowStep）
	if f.bye != nil { // 退出融合：淡完再关窗（fusion_bye.go）
		row.AnimatePose(ui.Pose{Fade: 1}, fuseByeOut)
	} else if f.adrift || f.age < fuseFreshTicks { // 淡出着，或刚出现还没到淡进来的那一拍（fuseTick）
		row.AnimatePose(ui.Pose{Fade: 1}, fuseFormOut)
	} else {
		row.AnimatePose(ui.Pose{}, fuseFormIn)
	}
	from, to, gen := a.fuseMix(k)
	frac := fuseMixFrac(row, gen)
	tint := row.AnimateColor("tint", to.key, fuseTintFade)
	graded := !from.flat() || !to.flat() // 有哪条边的颜色和主色不一样：分边画
	_, fh := c.Size()
	// 轨道上离外框上沿 y 处的底色
	groundAt := func(y float32) ui.Color {
		if !graded {
			return tint
		}
		return fuseSideAt(to, fuseEdgeLeft, fh-2*fusePad, y-fusePad)
	}
	// 换应用的转场：洞里先盖上一层外框的颜色，新窗口到了最上面再淡掉。不取窗口的图——颜色用按窗口记着的
	veil, fade := ui.RGBA(0, 0, 0, 0), fuseVeilOut
	if f.cover && f.photo == nil { // 并排开场盖着截图时不再叠一层底色（fusion_photo.go）
		veil, fade = ui.RGB(0, 0, 0), fuseVeilIn
	}
	va := row.AnimateColor("veil", veil, fade).A
	if va > 0 && va < 255 {
		f.veilMeter.tick(c.Now())
	} else if f.veilMeter.frames > 0 {
		f.veilMeter.report("换窗口遮罩")
	}
	// 减弱动态时先交还命中和键盘，只让实色底板淡出，不保留窗口内容。
	if !f.overviewFade.IsZero() {
		t := float32(c.Now().Sub(f.overviewFade)) / float32(fuseOverviewFade)
		if t >= 1 {
			f.overviewFade = time.Time{}
		} else {
			va = max(va, uint8(255*(1-easeMInOut(t))))
			c.AnimationFrame()
		}
	}
	const top = fusePad + 4
	gap, btn := float32(6), float32(28)
	if fh < 320 {
		gap, btn = 4, 20
	} // 最矮外框为滚动区保留跨组拖动空间。
	var overviewKey bool
	// keys：左下角退出按钮的位置（融合介绍圈它）
	var keys ui.Rect
	button := func(icon, tip string, y float32) ui.Element { // 按钮按它那一处的底色配
		kk, ink := k, fuseInkOn(groundAt(y))
		kk.fg, kk.muted, kk.track = ink.fg, ink.muted, ink.track
		b := a.iconButtonElement(c.Key("rail-"+icon), kk, icon, btn, 15, tip)
		if icon == "log-out" {
			keys = b.Bounds()
		}
		return b
	}
	var pick, detach *fuseSlot
	var drop func()
	var exit, toggle, add, endSplit bool
	var focusToggle, focusFlip, stripAdd bool // 左栏 / 总览标题栏 / 侧栏 ✕ 开关焦点模式；侧栏 ⇄ 换边、「添加窗口」（fusion_focus.go）
	v := f.overview
	var selectWindow *fuseSlot
	// 拖窗口进来时两处落点的强调程度（0 平常、.5 指着、1 停够两拍）：描边颜色和粗细渐变过去，不是一帧变粗
	// 不拖时也照常给 0：下次拖起来从平常的样子开始，不从上次松手时的粗描边退回来
	var heat [2]float32
	for i, side := range [2]fuseDropSide{fuseDropRail, fuseDropPanel} {
		want := float32(0)
		if a.fdrag.id != 0 && a.fdrag.side == side {
			want = .5
			if a.fdrag.hot >= fuseDropTicks {
				want = 1
			}
		}
		if a.fdrag.id == 0 || reduceMotion(c) {
			row.Jump("drop-heat-"+itoa(i), want)
			heat[i] = want
		} else {
			heat[i] = row.AnimateTo("drop-heat-"+itoa(i), want, tweenOverlay)
		}
	}
	xmas := a.fuseXmas()
	meter := xmas || a.store.Settings().FuseHoliday != "" // 节日期间或手动开关过才记绘制耗时
	row.Draw(func(p *ui.Painter, r ui.Rect) {
		if meter { // 外框绘制耗时，装饰开 / 关对比（fusion_xmas.go）
			painted := xmasFrameBegin(xmas)
			defer func() { xmasFramePainted(time.Since(painted)) }()
		}
		s := fuseStage(int(r.W), int(r.H))
		hole := ui.Rect{X: float32(s.X), Y: float32(s.Y), W: float32(s.Width), H: float32(s.Height)}
		switch {
		case !graded:
			dimOutside(p, r, hole, fuseHoleRadius, tint)
		case frac >= 1:
			fuseBands(p, r, hole, fuseHoleRadius, to, 1)
		default: // 换色途中：旧的那套垫底，新的按进度叠上去
			fuseBands(p, r, hole, fuseHoleRadius, from, 1)
			fuseBands(p, r, hole, fuseHoleRadius, to, frac)
		}
		if xmas { // 顶边彩灯（fusion_xmas.go）
			ground := tint
			if graded {
				ground = fuseStopAt(to.stops(fuseEdgeTop), .5)
			}
			xmasTimed(func() { fuseXmasLights(p, hole, ground) })
		}
		if va > 0 {
			p.Fill(hole, tint.Alpha(float32(va)/255), 0) // 四角外面已经是外框的颜色：整块方的盖上去，圆角处不留细缝
		}
		if a.fdrag.id != 0 {
			// 提示跟外框一起排在被拖窗口的下方，避免置顶侧脊压住它。
			right := tint
			if graded {
				right = fuseSideAt(to, fuseEdgeRight, r.H-2*fusePad, 27)
			}
			a.fdrag.drawEdges(p, r, fuseInkOn(groundAt(top+fuseRailCell/2)), fuseInkOn(right), f.open, heat)
		}
	}).Children(func() {
		// 空白处和几个按钮的右键菜单；图标、「+」有自己的（fusion_side_menu.go）
		ui.Column(c).Width(fuseRailW).FillHeight().Padding(top, 0, top, 0).Gap(gap).AlignItems(ui.Center).ContextMenu(a.fuseSideMenu).Children(func() {
			// 总览在左栏顶上，不随图标列滚动；退出单独留在底部，两者分开不误点（用户 2026-12-14）
			// 总览和焦点合成一枚：点了开关总览，悬停右边展开「总览 | 焦点」和外框的大小、位置（fusion_view_menu.go）
			var railFocus bool
			toggle, railFocus, overviewKey = a.fuseViewButton(c, k, f, fuseInkOn(groundAt(top+btn/2)), btn, top+btn/2, gap)
			focusToggle = focusToggle || railFocus
			pick, detach, drop = a.fuseRailList(c, f, top+btn+gap, gap, groundAt)
			// 融合选项：不用先展开侧脊就能封存、切换现场和组合（用户 2026-12-22）。这一格一直在，不随悬停和总览显隐：
			// 菜单的选择下一帧才送达，那时它得还在。
			more := button("menu", trAs("融合选项 · 切换现场和组合", "Fusion options · Switch scenes and sets"), fh-top-btn-gap-btn/2)
			if more.Hovered() {
				a.fuseScout() // 菜单打开前先把窗口列好
			}
			more.Menu(func(m *ui.Menu) {
				f.railMenu = true
				a.fuseOptionsMenu(m)
			})
			exit = button("log-out", tr("退出融合，全部放回原位"), fh-top-btn/2).Clicked()
		})
		// 焦点侧栏：在洞外、外框这一层里（外框淡出时一起淡），总览之下。字和描边按侧栏那一边的外框底色配
		if ff := f.focus; ff != nil {
			ground := tint
			if graded {
				edge := fuseEdgeRight
				if ff.left {
					edge = fuseEdgeLeft
				}
				ground = fuseSideAt(to, edge, fh-2*fusePad, fh/2-fusePad)
			}
			focusPick, focusAdd, flip, out := a.fuseFocusView(c, k, f, ground)
			if pick == nil {
				pick = focusPick // 同点左栏：总览开着时从那张卡片放大
			}
			stripAdd, focusFlip, focusToggle = focusAdd, flip, focusToggle || out
		}
		a.fuseMarkView(c, k, f)
		a.fuseResizeHandles(c, f)
	})
	// 再点左栏从当前卡片还原。Esc、快捷键和自动关闭收起时整块淡出（f.overviewGhost）。
	restore := toggle && v != nil && !v.selecting && !reduceMotion(c)
	// 总览有自己的实色背景，不跟随透明外框的初始淡入。
	if v != nil {
		var closeView, focus bool
		var arrange func()
		selectWindow, add, closeView, endSplit, focus, arrange = a.fuseOverviewView(c, k, f, pick)
		focusToggle = focusToggle || focus
		if arrange != nil {
			drop = arrange
		}
		toggle = toggle || closeView
	} else if f.overviewGhost != nil {
		a.fuseOverviewView(c, k, f, nil) // 只画淡出，不接操作
	}
	add = add || stripAdd
	if act := a.fusePreviewView(c, k, f); act != nil {
		drop = act
	}
	if menuOverview, menuFocus, reframe := a.fuseViewMenuView(c, k, f); menuOverview || menuFocus || reframe != nil {
		toggle, focusToggle = toggle || menuOverview, focusToggle || menuFocus
		switch { // 按钮换成选的这项：之后直接点就是它。外框的大小和位置不算视图，不记
		case reframe != nil:
			drop = reframe
		case menuFocus:
			a.fuseViewPick = fuseViewFocus
		default:
			a.fuseViewPick = fuseViewOverview
		}
		f.closeViewMenu() // 点完就收：总览开着时整窗接鼠标，关总览后不能把分段条的矩形带回来
	}
	a.fuseScenePopView(c, k, f)
	a.fuseOffworkView(c, k, f)
	a.fuseTourView(c, k, f, keys)
	fuseSplitOutView(c, f)
	if tip := f.spineTip; tip.label != "" {
		anchor := ui.Box(c).Absolute().Right(fusePad+fuseSpineW).Top(fusePad+tip.y-.5).Size(1, 1).PassThrough()
		ui.Overlay(c, func() {
			// 在按钮之间换时滑过去，出现 / 消失时淡入淡出
			box := ui.Box(c).AttachTo(anchor, ui.AnchorLeft, ui.AnchorRight).MarginEnd(8).PassThrough().Role(ui.RoleTooltip).
				Key("spine-tip").Transition(fuseFadeTr(c, ui.Motion{Opacity: 0, X: 4}))
			fuseRailTip(c, box, k, tip.label, tip.more)
		})
	}
	if f.railDrag != nil {
		a.fuseSplitDragHint(c, k, f, f.railDrag)
	} else {
		a.fuseSplitSwapView(c, k, f) // 拖着并排里的一扇（真窗口）：左右落点
	}
	a.fusePhotoView(c, k, f)
	a.fuseFlyView(c, k, f) // 笔记收回侧脊 / 放回舞台（fusion_fly.go）
	// 这些操作会换窗口的前后、关掉按钮所在的窗口：等这一帧画完再做
	act := drop
	switch {
	case exit:
		act = func() { a.fuseExitByUser("轨道上的退出按钮") }
	case detach != nil:
		act = func() {
			if a.fuse == f {
				a.fuseDetachByUser(detach)
			}
		}
	case focusFlip:
		act = func() { a.fuseFocusFlip("侧栏换边按钮") }
	case focusToggle:
		act = func() { a.fuseFocusToggle("按钮") }
	case pick != nil && selectWindow == nil:
		act = func() { a.fusePick(pick) }
	case toggle || add || endSplit || selectWindow != nil:
		act = func() {
			if a.fuse != f || f.overview != v {
				return
			}
			switch {
			case endSplit && f.split != nil && f.resize == nil:
				a.fuseEndSplit()
				a.fuseSwitch(f.cur)
			case add:
				f.closeOverview()
				a.fuseOpenPicker()
			case selectWindow != nil:
				a.fuseOverviewPick(f, selectWindow)
			case restore && v.zoom != nil:
				v.reverse()
				v.enter.keyboard = overviewKey
				if f.win != nil {
					f.win.Focus()
				}
				a.fuseRepaint()
			case restore && v.enter.from.W > 0 && !f.cur.away && !a.fuseDropBusy():
				v.origin, v.keyboard = v.enter.from, overviewKey
				a.fuseOverviewPick(f, f.cur)
			default:
				a.fuseToggleOverview(f)
				if f.overview != nil {
					f.overview.enter.keyboard = overviewKey
				}
			}
		}
	}
	if act != nil {
		fuseAsync(func() { a.onMain(act) })
	}
}

func fuseRailTip(c *ui.Context, t ui.Element, k tokens, desc string, more ...string) {
	w, _ := c.Size()
	t.MaxWidth(min(270, w-fuseRailW-fuseSpineW-fusePad-16)).Padding(5, 9).Radius(rr(6)).Background(k.fg.Alpha(.95))
	textColor := ui.RGB(255, 255, 255)
	if k.dark {
		textColor = ui.RGB(22, 23, 25)
	}
	t.Children(func() {
		text(c, desc, 12, 16, 500, textColor).Wrap()
		for _, m := range more {
			if m != "" {
				text(c, m, 11, 15, 400, textColor.Alpha(.72)).Wrap()
			}
		}
	})
}

// fuseMatView：底板——垫在当前窗口正下方、和外框同一个颜色的一块。
// 并排时两窗之间的缝和里侧的圆角露着它：缝两侧各一个圆角宽的一段，左边按左窗右边的颜色、右边按右窗左边的颜色画；
// 其余部分照旧（盖在窗口下面，只有窗口外角和较矮的窗口下面露出来）。
func (a *app) fuseMatView(c *ui.Context) {
	k := tok(c)
	box := ui.Box(c).Fill()
	box.Background(box.AnimateColor("tint", a.fuseTintOf(k), fuseTintFade))
	f := a.fuse
	if f == nil || f.split == nil || f.adrift { // 改大小途中底板跟着当前窗口走，不是舞台
		return
	}
	p := f.split
	l, r := fuseSlotTints(p.slots[0], k), fuseSlotTints(p.slots[1], k)
	mid := float32((p.frames[0].X+p.frames[0].W+p.frames[1].X)/2 - f.stage.X)
	box.Draw(func(pt *ui.Painter, b ui.Rect) {
		cut := min(max(mid, 0), b.W)
		x0, x1 := max(cut-fuseHoleRadius, 0), min(cut+fuseHoleRadius, b.W)
		pt.FillGradient(ui.Rect{X: b.X + x0, Y: b.Y, W: cut - x0, H: b.H}, ui.LinearGradient{Angle: 180, Stops: fuseSideStops(l, fuseEdgeRight, b.H, 1)}, 0)
		pt.FillGradient(ui.Rect{X: b.X + cut, Y: b.Y, W: x1 - cut, H: b.H}, ui.LinearGradient{Angle: 180, Stops: fuseSideStops(r, fuseEdgeLeft, b.H, 1)}, 0)
	})
}

func fuseAwayName(reason macos.Absence) string {
	switch reason {
	case macos.FullScreen:
		return trAs("全屏", "Full screen")
	case macos.OtherSpace:
		return trAs("其他桌面", "Other desktop")
	case macos.HiddenWindow:
		return trAs("已隐藏", "Hidden")
	case macos.StageShelf:
		return trAs("在台前调度", "In Stage Manager")
	}
	return ""
}

// 悬停时才刷新计时。先列正在执行的任务，常驻服务排在后面。
func fuseClaudeTooltip(c *ui.Context, t ui.Element, k tokens, s *fuseSlot, tip string, words *fuseWords) {
	w, h := c.Size()
	if words != nil {
		h -= 150
	}
	limit := max(1, int((h-72)/68))
	shade(t.Width(min(304, w-58)).Padding(10, 12).Gap(7).Radius(rr(12)).Background(k.card.Alpha(1)).
		Border(1, k.floatBorder), k, shadePop).Children(func() {
		if words == nil {
			text(c, tip, 12, 17, 600, k.fg).SingleLine().FillWidth()
		} else {
			ui.Row(c).FillWidth().AlignItems(ui.Center).Gap(8).Children(func() {
				text(c, tip, 12, 17, 600, k.fg).SingleLine().Grow(1).Basis(0)
				text(c, ago(words.at, fuseNow()), 11, 15, 400, k.muted).SingleLine().Shrink(0)
			})
			fuseWordsText(c, k, words)
		}
		shown := 0
		now := fuseNow()
		for _, service := range []bool{false, true} {
			for _, task := range s.claudeDetails {
				if task.Service != service || shown >= limit {
					continue
				}
				shown++
				ui.Box(c).FillWidth().Height(1).Background(k.floatBorder)
				ui.Column(c).FillWidth().Gap(2).Children(func() {
					ui.Row(c).FillWidth().AlignItems(ui.Center).Gap(5).Children(func() {
						label, fg := tr("运行中"), stok(c).primary
						if service {
							label, fg = tr("常驻服务"), k.muted
						}
						ui.Box(c).Size(6, 6).Radius(3).Background(fg)
						text(c, label, 11, 15, 550, fg).Grow(1)
						elapsed := trAs("时长未知", "Time unknown")
						if !task.Started.IsZero() {
							sec := max(0, int(now.Sub(task.Started)/time.Second))
							elapsed = fmt.Sprintf("%02d:%02d:%02d", sec/3600, sec/60%60, sec%60)
							c.After(time.Second)
						}
						text(c, elapsed, 12, 16, 550, k.fg).FontFeatures("tnum").Shrink(0)
					})
					text(c, task.Name, 12, 17, 450, k.fg).Wrap().MaxLines(2).FillWidth()
				})
			}
		}
		if more := s.claudeTasks - shown; more > 0 {
			hint := trn("另有 %d 个后台任务", more)
			if shown == 0 {
				hint = trAs("在 Claude 打开「后台任务」可查看详情", "Open Background tasks in Claude for details")
			}
			text(c, hint, 11, 16, 450, k.muted).Wrap()
		}
	})
}

func (f *fusion) multiWindow(s *fuseSlot) bool {
	return s.Title != "" && slices.ContainsFunc(f.slots, func(o *fuseSlot) bool { return o != s && o.Bundle == s.Bundle })
}

// railTitle：同一应用的几扇列在一起时，第 i 扇叫什么。
func (a *app) railTitle(s *fuseSlot, i int) string {
	switch {
	case a.shadeHides(s):
		return shadeTitle() + " " + itoa(i+1)
	case s.Title == "":
		return trAs("窗口 ", "Window ") + itoa(i+1)
	}
	return clipRunes(s.Title, 40)
}

// fuseRailApp：轨道上的一格——应用图标，当前窗口的那格带底，右上角是它的状态（任务事件或 Dock 更新，空闲不画）。
// 同一应用的几扇合成一格时左下角记扇数，状态取最要紧的那扇，悬停列出各扇（fusion_preview.go）。
// 取不到图标时用应用名首字。ground 是这一格所在那一处的底色。
func (a *app) fuseRailApp(c *ui.Context, ground ui.Color, f *fusion, it fuseRailItem, index int) ui.Element {
	ink, s, stacked := fuseInkOn(ground), it.lead(f.cur), it.stacked()
	cur, name, hides := s == f.cur, a.slotName(s), a.shadeHides(s)
	st, who := f.fuseUrgent(it.slots)
	tasks := 0
	for _, x := range it.slots {
		tasks += x.claudeTasks
	}
	multi := f.multiWindow(s) && !hides
	if s.own != nil { // 停进来的笔记窗：按笔记标题认（fusion_own.go）
		name, multi = s.Title+trAs(" · 笔记", " · Note"), false
	}
	if stacked {
		name += " · " + trn("%d 个窗口", len(it.slots))
	} else if multi {
		name += " · " + clipRunes(s.Title, 28) // 同一个应用的两个窗口：带上标题才分得清
	}
	status := tr(fuseStateNames[st])
	if tasks > 0 {
		status += " · " + trn("%d 个后台命令", tasks)
	}
	away := fuseAwayName(s.absence)
	ungrouped := f.ungrouped(s) // 和当前窗口不在台前调度同一组：切过去会把当前组收走，也没法并排
	if ungrouped {
		away = trAs("不在当前组", "Not in this set")
	}
	tip := name + " · " + status
	// 悬停只说名字和状态（用户 2026-12-16）：「全屏」「不在当前组」这类本身就是状态，空闲时不再叠「空闲」；不在当前组时多一句怎么办
	shown := tip
	if stacked && who != nil && who.Title != "" && !a.shadeHides(who) { // 说清是哪一扇
		shown = name + " · " + clipRunes(who.Title, 28) + " " + status
	}
	if away != "" {
		tip += " · " + away
		shown = tip
		if st == fuseQuiet && tasks == 0 {
			shown = name + " · " + away
		}
	}
	// 读屏的说明多带分类、⌘N 和右键能做的事
	desc := tip + "  ·  " + tr(s.fuseGroup())
	if fuseHasNumber(index) {
		desc += "  ⌘" + itoa(index+1)
	}
	filled := slices.ContainsFunc(it.slots, func(x *fuseSlot) bool { return x.filled })
	if filled {
		note := " · " + trAs("填了字，还没发", "Text inserted, not sent")
		shown, desc = shown+note, desc+note
	}
	if ungrouped {
		shown += " · " + trAs("右键加入", "Right-click to add")
		desc += "  ·  " + trAs("右键加入当前组", "Right-click to add to this set")
	}
	if _, own := fuseHookOffers(s); own {
		desc += "  ·  " + tr("右键显示任务状态")
	}
	cell := ui.Box(c).Size(fuseRailCell, fuseRailCell).Radius(rr(9)).Center().Key("fuse-slot-" + it.key()).Role(ui.RoleButton).Label(tip).Description(desc)
	if ungrouped && s.late && a.fuseGroupHintOn(f, s) && !cell.Hovered() {
		fuseGroupHintView(c, cell)
	}
	// 提示放在轨道右侧，避免挡住分类标题和上一格图标。
	// 任何应用都查：有两个以上窗口才出预览，否则出它最后说的话（要先在设置里打开）或照旧出文字提示。有后台任务时那张任务卡优先。
	// 几扇合成一格时一定要列出来（换到哪一扇就靠它），私密窗口的标题和画面在列表里遮住。
	if hides && !stacked && f.preview != nil && f.preview.slot == s {
		f.closePreview()
	}
	if stacked || !hides && (tasks == 0 || a.store.Settings().FuseLastWords) {
		a.fuseHoverPreview(f, cell, s, nil)
	}
	peek := a.shadePeek(c, "rail-", s, cell.Hovered())
	if peek {
		shown = s.App + shown[len(a.slotName(s)):]
	}
	if p := f.preview; p != nil && p.slot == s {
		p.peek = peek
	}
	// 文字提示一直在，直到浮层真的出来才让给它：现在每个应用都查，查的那一小会儿不该压住状态提示。
	if p := f.preview; f.fill.over == "" && (p == nil || p.slot != s || p.rect.Width == 0) {
		ui.TooltipBase(c, cell, func(t ui.Element) {
			k := tok(c)
			t.AttachTo(cell, ui.AnchorEnd, ui.AnchorStart).MarginStart(10)
			if tasks > 0 && !hides && !stacked {
				header := shown
				if away == "" && !multi && (st == fuseService || st == fuseRun && s.claudeTasks > s.claudeServices) {
					header = s.App + " · " + trn("%d 个后台命令", s.claudeTasks)
				}
				var words *fuseWords
				if p != nil && p.slot == s {
					words = p.words
				}
				fuseClaudeTooltip(c, t, k, s, header, words)
				return
			}
			fuseRailTip(c, t, k, shown)
		})
	}
	bg := ui.Transparent
	switch {
	case cur && f.railSort.active != "":
		bg = ink.sel
	case !cur && cell.Hovered():
		bg = ink.track
	}
	fadeColor(cell, "bg", bg, tweenControl)
	cell.Children(func() {
		a.fuseStateMark(c, st, ground, ink)
		a.fuseRailFace(c, s, 22, ink)
		if away != "" {
			icon := "layers"
			if s.absence == macos.FullScreen {
				icon = "maximize-2"
			}
			badge := ink.fg
			if ungrouped { // 小面积的主色：要处理一下，和「全屏 / 其他桌面」这类只是告知的区分开
				badge = stok(c).primary
			}
			ui.Box(c).Absolute().Right(-1).Bottom(-1).Size(14, 14).Radius(rr(5)).Center().Background(badge).Border(1, ground).PassThrough().
				Key("away-" + icon).Transition(fusePopTr(c)).Children(func() {
				licon(c, icon, 10, fuseInkOn(badge).fg).PassThrough()
			})
		}
		if filled {
			fuseFilledMark(c, ground, ink)
		}
		numbers := f.showNumbers && f.railSort.active == "" && f.resize == nil && fuseHasNumber(index)
		if stacked && !numbers { // 有几扇：浅底描边，和 ⌘ 编号的实底分得开；按住 ⌘ 出编号时让给编号
			ui.Box(c).Absolute().Left(-2).Bottom(-1).Size(15, 15).Radius(rr(5)).Center().Background(ground).Border(1, ink.tick).PassThrough().
				Key("count").Transition(fusePopTr(c)).Children(func() {
				text(c, itoa(len(it.slots)), 10, 13, 650, ink.fg).FontFeatures("tnum").SingleLine().PassThrough()
			})
		}
		if numbers {
			// 按住 ⌘ 时编号自上而下依次弹出
			pop := fusePopTr(c)
			if pop.Animation != nil {
				stagger := *pop.Animation
				stagger.Delay = time.Duration(min(index, 8)) * 18 * time.Millisecond
				pop.Animation, pop.ExitDelay = &stagger, -1
			}
			ui.Box(c).Absolute().Left(-2).Bottom(-1).Size(15, 15).Radius(5).Center().Background(ink.fg).PassThrough().
				Key("num").Transition(pop).Children(func() {
				text(c, itoa(index+1), 11, 14, 650, fuseInkOn(ink.fg).fg).FontFeatures("tnum").PassThrough()
			})
		}
	})
	return cell
}

// fuseHoverPreview：指针停在左栏的 cell 上，排一个悬停列表（fusePreviewTick 停够了才出）。page 不为 nil = 横排那一格。
func (a *app) fuseHoverPreview(f *fusion, cell ui.Element, s *fuseSlot, page *fuseSplit) {
	if !cell.Hovered() || cell.Pressed() || !a.fuseCanPreview(f) {
		return
	}
	// 滑过其他图标时立即让出尚未显示的预览，已经展开的浮层保留原有移出宽限。
	if p := f.preview; p != nil && p.slot != s && p.rect.Width == 0 {
		f.closePreview()
	}
	if r := cell.Bounds(); f.preview == nil && r.H > 0 {
		f.preview = &fusePreview{slot: s, page: page, y: int(r.Y + r.H/2), since: fuseNow()}
	}
}

// fuseRailAdd：轨道上的「+」——点开批量选择，右键保留原来的单选菜单。
// 这一格一直在（放满时除外），不随悬停显隐：菜单的选择下一帧才送达，那时它得还在。
func (a *app) fuseRailAdd(c *ui.Context, ink fuseInk) {
	tip := tr("加入窗口")
	cell := tipOf(c, ui.Box(c).Size(32, 32).Radius(rr(9)).Center().Key("fuse-add"), tip).Role(ui.RoleButton).Label(tip)
	bg := ui.Transparent
	if cell.Hovered() {
		bg = ink.track
		a.fuseScout() // 菜单打开前先把窗口列好
	}
	fadeColor(cell, "bg", bg, tweenControl)
	if !reduceMotion(c) {
		cell.AnimatePose(ui.Pose{Scale: pressScale(cell.Pressed(), 0.94)}, tweenControl)
	}
	cell.Children(func() { licon(c, "plus", 15, ink.muted) })
	cell.ContextMenu(a.fuseAddMenu)
	if cell.Clicked() {
		fuseAsync(func() { a.onMain(a.fuseOpenPicker) })
	}
}

// fuseDropHint：有窗口被拖到面板上时盖在面板上的提示（没开融合，或融合时面板展开着）。松手就摆进融合。
func (a *app) fuseDropHint(c *ui.Context, k tokens) {
	if !a.fdrag.over() || a.fdrag.side == fuseDropRail || a.fdrag.side == fuseDropCenter {
		return
	}
	w, h := c.Size()
	ready := a.fdrag.hot >= fuseDropTicks
	title := trAs("稍停一下", "Hold here")
	if ready {
		title = tr("松开融合")
		if a.fuse != nil {
			title = tr("松开加入")
		}
	}
	accent := fuseDropColor(k, ready, false)
	ground := k.window
	ground.A = 198
	ui.Overlay(c, func() {
		veil := ui.Box(c).Absolute().Left(0).Top(0).Size(w, h).Center().
			Background(ground).Border(1.5, accent).Radius(rr(14)).Key("fuse-drop").PassThrough()
		veil.Children(func() {
			if h < 100 || w < 196 {
				ui.Row(c).Gap(8).AlignItems(ui.Center).Children(func() {
					licon(c, "blend", 16, accent)
					text(c, title, 13, 18, 600, k.fg).SingleLine()
				})
				return
			}
			a.fuseDropCard(c, k, w, title, accent, ready, false, 0)
		})
	})
}

// 侧脊与外框的右边缘共用底色，各按钮按所在位置的底色配前景色。
func (a *app) fuseSpineView(c *ui.Context, k tokens) {
	// 开合时窄栏固定在最右侧。
	col := ui.Column(c).Absolute().Right(0).Top(0).Bottom(0).Width(fuseSpineW / c.Zoom())
	if slide := a.fuse.slide; slide.active {
		col.Opacity(slide.opacity).Disabled(a.fuse.open).DimDisabled(false).AccessHidden(a.fuse.open)
	}
	// 跟外框一起淡：外框淡出（当前窗口在动、拖窗口进来、退出融合）时侧脊也淡，淡完再藏窗口（fuseFadeSpine / fusion_bye.go）
	switch f := a.fuse; {
	case f.bye != nil:
		col.AnimatePose(ui.Pose{Fade: 1}, fuseByeOut)
	case f.hidesSpine() && !f.shot:
		col.AnimatePose(ui.Pose{Fade: 1}, fuseFormOut)
	default:
		col.AnimatePose(ui.Pose{}, fuseFormIn)
	}
	from, to, gen := a.fuseMix(k)
	frac := fuseMixFrac(col, gen)
	tint := col.AnimateColor("tint", to.key, fuseTintFade)
	_, sh := c.Size()
	groundAt := func(y float32) ui.Color { return tint } // 离侧脊上沿 y 处的底色
	if !from.flat() || !to.flat() {
		groundAt = func(y float32) ui.Color { return fuseSideAt(to, fuseEdgeRight, sh, y) }
		col.Draw(func(p *ui.Painter, r ui.Rect) {
			side := func(t fuseTints, alpha float32) {
				p.FillGradient(r, ui.LinearGradient{Angle: 180, Stops: fuseSideStops(t, fuseEdgeRight, r.H, alpha)}, 0)
			}
			if frac < 1 {
				side(from, 1)
			}
			side(to, frac)
		})
	} else {
		col.Background(tint)
	}
	col.ContextMenu(a.fuseSideMenu) // 空白处的右键菜单；格子有自己的（fusion_side_menu.go）
	col.Children(func() { a.fuseSpineItems(c, groundAt) })
}

// fuseGroupHintFor：新加进来、不在台前调度当前组的窗口，左栏图标旁的提示停这么久（悬停时让给文字提示）。
const fuseGroupHintFor = 6 * time.Second

// fuseGroupHintOn：这扇的「不在当前组 · 右键加入」提示此刻该不该露出（用户 2026-12-16：新加进来、要编进组的，
// 左栏图标上只有 14pt 的角标，看不出该右键）。每扇第一次不在当前组时出一次，停 fuseGroupHintFor；拖动、排序时不出。
func (a *app) fuseGroupHintOn(f *fusion, s *fuseSlot) bool {
	if f.railSort.active != "" || f.railDrag != nil || f.overview != nil || f.shot {
		return false
	}
	now := fuseNow()
	if s.groupHint.IsZero() {
		s.groupHint = now
		diag.Push("融合: 窗口 %d 加进来后不在台前调度当前组，左栏提示右键编进来", s.ID)
		if a.panel != nil { // 到点收起要重画一次（外框不是每拍都重画）
			time.AfterFunc(fuseGroupHintFor+50*time.Millisecond, func() {
				mygo.RunOnMain(func() {
					if a.fuse == f {
						a.fuseRepaint()
					}
				})
			})
		}
	}
	return now.Sub(s.groupHint) < fuseGroupHintFor
}

// fuseGroupHintView：贴在左栏图标右边的提示气泡（同左栏文字提示的样子），前面一枚主色角标对上图标右下角那枚。
func fuseGroupHintView(c *ui.Context, cell ui.Element) {
	k := tok(c)
	ink := ui.RGB(255, 255, 255)
	if k.dark {
		ink = ui.RGB(22, 23, 25)
	}
	accent := stok(c).primary
	ui.Overlay(c, func() {
		b := ui.Box(c).AttachTo(cell, ui.AnchorEnd, ui.AnchorStart).MarginStart(10).PassThrough().Role(ui.RoleTooltip).
			Key("group-hint").Transition(fuseFadeTr(c, ui.Motion{Opacity: 0, X: -6}))
		b.Padding(5, 9).Radius(rr(6)).Background(k.fg.Alpha(.95)).Border(1, ink.Alpha(.14)) // 细边：深色时浅底气泡压在浅色窗口上也分得清
		b.Children(func() {
			ui.Row(c).Gap(7).AlignItems(ui.Center).Children(func() {
				ui.Box(c).Size(16, 16).Radius(rr(5)).Center().Background(accent).Children(func() {
					licon(c, "layers", 11, fuseInkOn(accent).fg)
				})
				text(c, trAs("不在当前组 · 右键加入", "Not in this set · Right-click to add"), 12, 16, 500, ink).SingleLine()
			})
		})
	})
}
