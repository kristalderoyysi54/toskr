package main

import (
	"fmt"
	"slices"
	"strconv"
	"strings"
	"time"

	"github.com/egoist/mygo/ui"

	"github.com/toskr/native/internal/diag"
	"github.com/toskr/native/internal/macos"
	"github.com/toskr/native/internal/store"
)

// panelView 与 Tauri 主面板同构：标题栏 → 目标条 → 页签 → 内容 → 快捷键提示 → 输入区。
// 面板底色是 Tauri 叠在模糊材质上的半透明色；材质本身换成原生模糊 / 液态玻璃。
// refreshPanelShadow：等面板把当前形状画出来之后，让系统重算阴影与外圈描边（改窗角、直角窗重新唤出时用）。
func (a *app) refreshPanelShadow() {
	if a.panel == nil {
		return
	}
	for _, d := range []time.Duration{120 * time.Millisecond, 600 * time.Millisecond} {
		time.AfterFunc(d, func() {
			a.panel.Update(func() { macos.InvalidateShadow(a.panel.NativeHandle()) })
		})
	}
}

func (a *app) panelView(c *ui.Context) {
	if undo := a.warm.undo; undo != nil {
		a.warm.undo = nil
		undo()
	}
	a.rowsSeen.next()
	a.pushBegin(c)
	clear(a.rowRects) // 本帧重新记（detail_grow.go）
	if !a.menuOpen {
		a.menuOpenAt = time.Time{} // 下次打开重新错开淡入（panelMenu）
		a.menuCur, a.menuHover = 0, hoverHold{}
	}
	a.applyZoom(c)
	registerFonts()
	a.drainUpdates()
	k := tok(c)
	if a.panel != nil { // 窗角随主题：自绘窗框的主题（Platinum）是直角窗
		want := float64(18)
		if theme().SquareWindows() {
			want = 0
		}
		if want != a.panelCorner {
			a.panelCorner = want
			time.AfterFunc(0, func() { // 换窗口样式会换掉窗框视图：等这一帧构建完再做
				a.panel.Update(func() {
					macos.SetSquarePanel(a.panel.NativeHandle(), want == 0, 18)
					diag.Push("窗角: 直角=%v", want == 0)
				})
			})
			a.refreshPanelShadow()
		}
	}
	if a.batch != nil && (len(a.pending) > 0 || len(a.enterAsk) > 0) {
		a.batch.collapse = false // 发送确认条仍然需要展开状态。
		a.fuseDismissBatch()
	}
	if a.fuse != nil && a.batch == nil {
		a.fusePanelNumbers(c)
	}
	if a.fuse == nil && a.fuseBye != nil { // 退出融合后面板还在侧脊的位置：照退出前的侧脊画着一起淡掉（fusion_bye.go）
		c.Root().Background(ui.Transparent)
		a.fuseCardNoGhost(c)
		a.fuseByeDraw(a.fuseBye, func() { a.fuseSpineView(c, k) })
		return
	}
	var dx float32
	if f := a.fuse; f != nil {
		dx = a.fusePanelGround(c, k)
		if !f.open || f.slide.opacity > 0 {
			a.fuseSpineView(c, k)
		}
		if !f.open && f.cardOn() {
			a.fuseCardView(c, k, f)
			a.warmDraw(c, k)
			return
		}
		a.fuseCardNoGhost(c) // 侧脊之后：点格子当场打开卡片时，这一帧画的是卡片
		if !f.open && f.slide.content == 0 {
			a.warmDraw(c, k)
			return
		}
	}
	if f := a.fuse; f != nil && f.open {
		f.editing = c.FocusTakesText() // 面板拿到键盘也可能只是点开浏览。
		if len(a.pending) > 0 || len(a.enterAsk) > 0 {
			if f.tools.sample != nil {
				f.tools.stopSample()
				a.fuseToolsRepaint()
			}
			f.tools.visible = false // 原面板的发送确认必须始终可见。
		}
	}
	tools := a.fuse != nil && (a.fuse.tools.visible || !a.fuse.open && a.fuse.slide.leavingTools)
	if !tools && a.batch == nil && a.fuseNaming == nil && a.shelf.view == nil && (a.fuse == nil || a.fuse.open) { // 选窗、组合页、快照抽屉自己处理按键
		a.panelKeys(c)
		if !a.menuOpen {
			a.notePanelKeys(c)
			a.warmKeys(c)
		}
	}
	a.gripFocus = "" // 按键已按上一帧的把手焦点处理完；本帧渲染出且聚焦的把手再写回（切页 / 搜索 / 滚出后不残留，否则空格被「拾起」吞掉）
	shell := ui.Column(c).Fill()
	if f := a.fuse; f != nil {
		a.presenceArm = false
		shell.Key("fuse-panel").Role(ui.RoleRegion).Label(trAs("Toskr 面板", "Toskr panel"))
		if f.panelFocus { // 主题自定义布局或窗口选择器没有通用标题时，焦点落在具名区域。
			defer func() {
				if f.panelFocus {
					shell.Focus(ui.FocusOptions{PreventScroll: true})
					f.panelFocus = false
				}
			}()
		}
		if f.slide.active {
			shell.Translate(dx, 0).Opacity(f.slide.content).Disabled(!f.open).DimDisabled(false).AccessHidden(!f.open)
		}
	} else {
		p := a.panelPresence(c, shell)
		// 底色是内容自绘的半透明膜（Tauri 同样画在 webview 里），随内容一起淡入淡出；系统材质本身不动
		tint := float32(1)
		if !k.th.Opaque() { // 内容底色浓度（Tauri panelOpacity，默认 0.62 = 方案自带浓度）；整窗不透明的主题不用
			tint = float32(a.store.Settings().PanelAlpha() / 0.62)
		}
		c.Root().Background(k.window.Alpha(min(p, 1) * tint)) // Alpha 是相乘
	}
	if a.batch != nil {
		shell.Children(func() { a.fusePickerView(c, k) })
		return
	}
	if a.fuseNaming != nil {
		shell.Children(func() { a.fuseNameView(c, k) })
		return
	}
	if len(a.pending) > 0 || len(a.enterAsk) > 0 {
		a.shelf.view = nil // 发送确认条画在面板里，抽屉不能盖住它
	}
	if a.shelf.view != nil {
		shell.Children(func() { a.sceneDrawer(c, k) })
		return
	}
	a.fuseDropHint(c, k)
	if tools {
		shell.Children(func() { a.fuseToolsView(c, k) })
		return
	}
	if a.hbar() {
		a.barView(c, k, shell)
		shell.Children(func() { a.trashPopover(c, k) })
		if a.menuOpen {
			a.panelMenu(c, k)
		}
		return
	}
	themed := false
	shell.Children(func() { // 主题接管竖栏布局时，压在最上的浮层仍在这里统一挂
		if themed = k.th.Panel(a, c, k); !themed {
			return
		}
		a.panelVHandles(c, k)
		a.verifySheet(c, k)
		a.recentDrawer(c, k)
		a.shortcutHelp(c, k)
		a.preflightDialog(c)
		a.commandPalette(c, k)
		a.updateDialog(c, k)
		a.welcomeTour(c, k)
		a.migrateWizard(c, k)
	})
	if themed {
		return
	}

	shell.Radius(rr(14)).Children(func() {
		a.mainHeader(c, k)
		if a.searchOpen {
			a.searchRow(c, k)
		}
		// 搜索行展开 / 收起时，下面的内容整体平移让位（搜索框从 🔍 所在的右上角长出，见 searchRow）。
		// 只在开关搜索、或顶部折叠条有增减后的一小段时间里平移（topPush）：专注胶囊这类直接出现的条不跟着平移——
		// 平移中的页面区会暂时压在新出现的条上，挡住它的点击
		if a.searchOpen != a.searchWas {
			a.searchWas, a.searchFlipAt = a.searchOpen, c.Now()
			if a.searchOpen {
				go func() { store.FoldAll(a.store.Notes()) }()
			}
		}
		ui.Column(c).Key("panel-top").Transition(a.searchPush(c, false)).Children(func() {
			a.topFlipMark(c)
			a.topBannersBegin()
			a.targetBar(c, k)
			a.permissionBanner(c, k)
			a.conflictBanner(c, k)
			a.topFlipMark(c)
			a.tabs(c, k)
			if len(a.enterAsk) > 0 {
				ui.Column(c).Margin(0, 12, 6, 12).Key("enter-ask-wrap").Transition(a.topFold(c, 0)).Children(func() { a.enterAskBar(c) })
			}
			a.focusCapsule(c, k)
		})
		a.pageSlide(c, func(p int) { a.pageBody(c, k, p) })
		a.warmDraw(c, k)
		a.hintsRow(c, k)
		if a.composerShown() { // 发送输入区只在笔记视图，与 Tauri 一致
			a.composerBar(c, k)
		}
		a.selectionBar(c, k) // 勾选时的批量条留在面板最下方
		a.panelVHandles(c, k)
		a.verifySheet(c, k)
		a.recentDrawer(c, k)
		a.shortcutHelp(c, k) // 长按 ⌥ 的快捷键速查层压在最上
		a.trashPopover(c, k)
		a.preflightDialog(c) // 发送预检：整面板对话框（同 Tauri PreflightComposer）
		a.commandPalette(c, k)
		a.updateDialog(c, k)
		a.welcomeTour(c, k)   // 首启导览盖住全部内容
		a.migrateWizard(c, k) // 旧版迁移向导先于导览（导入可能带来「已看过导览」）
	})
	if a.menuOpen {
		a.panelMenu(c, k)
	}
}

// panelPresence 复刻 Tauri 面板进出场：显示时从停靠边（右侧）外 16px 滑入并淡入（springSnappy），
// 收起时退回 16px 并淡出（tweenExit 140ms easeIn）。返回当前不透明度进度。
func (a *app) panelPresence(c *ui.Context, shell ui.Element) float32 {
	target, anim := float32(1), springSnappy
	if a.panelHiding {
		target, anim = 0, tweenExit
	}
	if a.presenceArm { // 本次显示从 0 起播（含首次显示、以及 hidePanelNow 直接藏窗后再显示）
		shell.Jump("presence", 0)
		a.presenceArm = false
	}
	p := shell.AnimateTo("presence", target, anim)
	dx := 16 * (1 - p)
	if reduceMotion(c) {
		dx = 0
	}
	switch barEdge(a.store.Settings()) { // 横栏从所在屏缘（底 / 顶）滑入
	case "bottom":
		shell.Opacity(min(max(p, 0), 1)).Translate(0, dx)
	case "top":
		shell.Opacity(min(max(p, 0), 1)).Translate(0, -dx)
	default:
		shell.Opacity(min(max(p, 0), 1)).Translate(dx, 0)
	}
	return max(p, 0)
}

// pageBody 是一页的内容（剪贴 / 笔记·消息·秘文 / 任务）。
func (a *app) pageBody(c *ui.Context, k tokens, p int) {
	if a.warm.at == nil {
		a.warm.at = map[int]time.Time{}
	}
	a.warm.at[p] = c.Now()
	a.syncChosenOrder()           // 画卡片之前：序号照这一刻的勾选
	a.thumbs.budget = thumbBudget // 剪贴页画完会按需要放宽
	switch p {
	case pageClip:
		a.clipPage(c, k)
	case pageTasks:
		ui.Column(c).Grow(1).Children(func() { a.tasksPage(c) })
	default:
		sub := a.contentTabs(c, k)
		a.swapView(ui.Column(c).Grow(1), "csub", sub).Children(func() {
			switch sub {
			case subSecret:
				a.secretsPage(c, k)
			case subMessages:
				a.messagesPage(c, k)
			default:
				a.notesPage(c, k)
			}
		})
	}
}

const pageSlideTime = 400 * time.Millisecond // 换页动画期间旧页还留着

// pageSlide 复刻 Tauri PageSlide：新页从换页方向 ±24 滑入并淡入，旧页向反方向滑出并淡出（springSnappy）；
// 旧页在动画期间继续构建、不接收指针，约 0.4s 后释放。
func (a *app) pageSlide(c *ui.Context, build func(p int)) {
	if a.prevPage >= 0 && a.pageAt.IsZero() {
		a.pageAt = c.Now()
	}
	if a.prevPage >= 0 && c.Now().Sub(a.pageAt) > pageSlideTime {
		a.prevPage = -1
	}
	order := a.visiblePages() // 方向按页签的显示顺序（可拖动重排）
	pos := func(p int) int { return slices.Index(order, p) }
	// 上面插入 / 收起搜索行时页面区平移并同步改高（与 panel-top 同一弹簧），底边贴着下方的提示行不露缝
	ui.Box(c).Grow(1).Clip().Key("page-area").Transition(a.searchPush(c, true)).Children(func() {
		for _, p := range []int{a.prevPage, a.page} {
			if p < 0 || (p == a.page && p == a.prevPage) {
				continue
			}
			pg := ui.Column(c).Absolute().Top(0).Left(0).Right(0).Bottom(0).Key(pageKey(p))
			pose := ui.Pose{}
			if p != a.page {
				pose = ui.Pose{X: 24 * sign(pos(p)-pos(a.page)), Fade: 1}
				pg.PassThrough()
			} else {
				pg.Transition(ui.ElementTransition{Animation: &springSnappy, Position: true, Enter: &ui.Motion{X: 24 * sign(pos(a.page)-pos(max(a.prevPage, 0)))}})
			}
			pg.AnimatePose(pose, springSnappy).Children(func() { build(p) })
		}
	})
}

// searchPush：开关搜索后 400ms 内顶部条与页面区随搜索行平移（resize 连高度一起）；其余时候只跟踪位置、不做动画
// （过渡记录要逐帧存在，变化那一帧才有起点可补间）。
func (a *app) searchPush(c *ui.Context, resize bool) ui.ElementTransition {
	if c.Now().Sub(a.searchFlipAt) > 400*time.Millisecond {
		return a.topPush(c, resize)
	}
	return ui.ElementTransition{Animation: &springSnappy, Position: true, Size: resize}
}

// 顶部的折叠条：目标条展开区、横幅、回车确认条。它们展开 / 收起时只改自己的框，下面的元素要各自平移才跟得上；
// topFlip 在它们有增减时记下时刻，之后 400ms 里 topPush / topFold 给下面的页签、页面区、其后的条加上与折叠
// 同一节奏（200ms ease-standard）的平移，不先跳到终点再等条长出来，也不在半路压住刚出现的条。
const (
	topLens = 1 << iota
	topEnterAsk
	topPerm
	topNewer
	topDirMissing
	topConflict
	topAdopt
)

// topFlipMark：在建顶部条之前调一次（展开区、回车确认条的开关已知，横幅按上一帧），建完横幅后再调一次（按本帧）。
func (a *app) topFlipMark(c *ui.Context) {
	bits := a.topBanners
	if a.lensOpen {
		bits |= topLens
	}
	if len(a.enterAsk) > 0 {
		bits |= topEnterAsk
	}
	if bits != a.topWas {
		a.topWas, a.topFlipAt = bits, c.Now()
	}
}

// topBannersBegin：横幅开建前清零，各横幅经 topFold 报到。
func (a *app) topBannersBegin() { a.topBanners = 0 }

// topPush：顶部条刚有增减时，下面的元素按折叠的节奏平移（size：同时改高，页面区底边贴住提示行）。
func (a *app) topPush(c *ui.Context, size bool) ui.ElementTransition {
	if c.Now().Sub(a.topFlipAt) > 400*time.Millisecond {
		return ui.ElementTransition{Colors: true}
	}
	return ui.ElementTransition{Duration: foldTransition.Duration, Ease: foldTransition.Ease, Position: true, Size: size}
}

// topFold：顶部折叠条自己的过渡：沿纵向展开 / 收起；上面的条有增减时也跟着平移。bit 是横幅的报到位（其余传 0）。
func (a *app) topFold(c *ui.Context, bit int) ui.ElementTransition {
	a.topBanners |= bit
	t := foldTransition
	if c.Now().Sub(a.topFlipAt) <= 400*time.Millisecond {
		t.Position = true
	}
	return t
}

func pageKey(p int) string { return "page-" + itoa(p) }

func sign(n int) float32 {
	switch {
	case n > 0:
		return 1
	case n < 0:
		return -1
	}
	return 0
}

// textTabs 是 Tauri 的二级文字页签（今天 · 任务 · 订阅 / 笔记 · 秘文）：选中加粗 + 22×2 短下划线。
func (a *app) textTabs(c *ui.Context, k tokens, labels []string, sel int, right func()) (int, bool) {
	return a.textTabsBadged(c, k, labels, nil, sel, right)
}

// textTabsBadged：badges[i] > 0 时在该页签文字后挂计数（同 Tauri ContentTabs 的消息未处理数）。
func (a *app) textTabsBadged(c *ui.Context, k tokens, labels []string, badges []int, sel int, right func()) (int, bool) {
	picked, changed := sel, false
	ui.Row(c).Height(34).Padding(4, 14, 8, 16).AlignItems(ui.Start).Children(func() {
		ui.Row(c).Gap(2).Grow(1).AlignItems(ui.Center).Children(func() {
			for i, label := range labels {
				if i > 0 {
					text(c, "·", 10, 14, 400, k.muted.Alpha(0.45)).Padding(0, 2)
				}
				on := sel == i
				b := ui.Column(c).Height(22).Padding(2, 8, 4, 8).Radius(rr(8)).AlignItems(ui.Center).Key("sub-" + label)
				bg := ui.Transparent
				if !on && b.Hovered() {
					bg = k.track
				}
				fadeColor(b, "bg", bg, tweenControl)
				b.Children(func() {
					w, col := 400, k.muted
					if on {
						w, col = 600, k.fg
					}
					ui.Row(c).Gap(4).AlignItems(ui.Center).Children(func() {
						text(c, tr(label), 11, 16, w, b.AnimateColor("fg", col, tweenControl))
						if i < len(badges) && badges[i] > 0 {
							text(c, capCount(badges[i]), 10, 14, 600, k.danger).FontFeatures("tnum")
						}
					})
					if on { // 共享下划线：换页签时从旧页签伸过来（stretchThumb，下划线只取它的左右缘）
						l, r, _ := a.thumbEdges(c, "subtab-line-"+labels[0], i, b)
						ui.Box(c).Absolute().Bottom(0).Left(8 + l).Right(8 + r).Height(2).Radius(1).Background(k.fg.Alpha(0.85)).PassThrough()
					}
				})
				if b.Clicked() && !on {
					picked, changed = i, true
				}
			}
		})
		if right != nil {
			ui.Row(c).Children(right)
		}
	})
	return picked, changed
}

func (a *app) searchRow(c *ui.Context, k tokens) {
	row := ui.Row(c).Height(30).Margin(0, 12, 6, 12).Padding(0, 10).Gap(6).Radius(rr(10)).Background(k.track).AlignItems(ui.Center)
	k.th.SearchRow(row)
	// 连续性规范模式 d：搜索框从标题栏 🔍 所在的右上角长出（缩放 + 下落），关闭时缩回去；下面的内容同一弹簧让位
	row.Key("search-row").TransformOrigin(1, 0).Transition(ui.ElementTransition{Animation: &springSnappy, Position: true,
		Enter: &ui.Motion{Y: -8, Scale: 0.9}, Exit: &ui.Motion{Y: -8, Scale: 0.9}})
	row.Children(func() {
		licon(c, "search", 12, k.muted)
		ph := tr("搜索卡片…")
		if a.page == pageNotes && a.noteSub == 0 {
			ph = tr("搜索卡片、分组…")
		}
		if ui.TextInputBase(c, &a.query).Bind(&a.search).Grow(1).Font(fontSans).FontSize(12).Placeholder(ph).Focus().Changed() {
			a.selected, a.kbPick.id = 0, ""
			a.focusList, a.kbFocus = false, false // 结果换了：要再按 ↑↓ 选一条，⌘⏎ 才发
			a.reload()
		}
		if strings.TrimSpace(a.query) != "" { // 命中计数（同 Tauri matchCount）
			text(c, strconv.Itoa(a.searchMatchCount()), 10, 14, 400, k.muted).Key("search-count")
		}
		if ghostIconButton(c, k, "search-close", "x", tr("关闭搜索"), 18, 12, false, true).Clicked() {
			a.searchOpen, a.query = false, ""
			a.reload()
		}
	})
	a.searchHints(c, k) // 过滤词 / 标签联想
	a.tagPopover(c, k)
}

// listMenuInfo：当前页的列表操作——能否切紧凑、有几条已完成可清、是不是笔记分组列表。
func (a *app) listMenuInfo() (density bool, done int, groups bool) {
	groups = a.page == pageNotes && a.noteSub == 0
	switch {
	case groups:
		done = len(a.done)
	case a.page == pageTasks:
		for _, t := range a.tasks {
			if t.Status == "done" {
				done++
			}
		}
	}
	return a.page == pageClip || groups, done, groups
}

// panelMenu 是标题栏 ☰ 菜单（用户 2026-11-18：一个图标，按作用范围分节）：先是当前页的列表操作（视图 / 分组 / 整理），
// 末尾「面板」放面板自身的设置（Tauri PanelOptionsMenu），位置与停靠为二级页。
func (a *app) panelMenu(c *ui.Context, k tokens) {
	st := a.store.Settings()
	if ui.Box(c).Absolute().Top(0).Left(0).Right(0).Bottom(0).Clicked() { // 点菜单外关闭
		a.menuOpen, a.placementOpen = false, false
		return
	}
	if a.menuOpenAt.IsZero() {
		a.menuOpenAt = c.Now()
	}
	// 连续性规范模式 f：菜单从 ☰ 按钮所在的右上角长出来（右缘与按钮右缘对齐），面板不透明；条目等面板展开过半后
	// 每条错开 25ms 淡入（staggerIn）。关闭时缩回那一角并淡出。菜单项悬停底色即时
	menu := ui.Column(c).Absolute().Top(40).Right(40).Width(224).Padding(4).Radius(rr(10)).
		Key("panel-menu").Role(ui.RoleMenu).Label(tr("列表与面板选项")).Focusable().FocusRing(false).AutoFocus().TransformOrigin(1, 0).Transition(ui.ElementTransition{Animation: &tweenExpand,
		Enter: &ui.Motion{Scale: 0.3, Opacity: 1}, Exit: &ui.Motion{Scale: 0.3}})
	if !floatEdge(menu, k) {
		menu.Background(k.floatBtn.Alpha(0.95)).Border(1, k.floatBorder).
			Shadow(0, 1, 2, 0, k.floatShadowA).Shadow(0, 6, 16, -4, k.floatShadowB).InsetShadow(0, 1, 0, 0, k.floatInset)
	}
	k.th.PanelMenu(menu)
	nth := 0
	label := func(s string) { // 分节标题与条目一起错开淡入（不先于面板露出来）
		l := text(c, s, 10, 14, 500, k.muted).Padding(4, 8)
		if v := staggerIn(c, a.menuOpenAt, nth, tweenExpand.Duration); v < 1 {
			l.Opacity(v)
		}
		nth++
	}
	sep := func() {
		if k.th.MenuSeparator(c) {
			return
		}
		ui.Box(c).Height(1).Margin(4, 0).Background(stok(c).inputBorder)
	}
	var acts []func()
	place, hovering := -1, false // 「位置与停靠」是第几项；鼠标在不在某一项上
	freeMouse := a.menuHover.free(c)
	item := func(icon, s string, checked, radio bool, trail string, fn func()) {
		if trail == ">" {
			place = len(acts)
		}
		acts = append(acts, fn)
		row := ui.Row(c).Height(29).Padding(6, 8).Gap(8).Radius(rr(6)).AlignItems(ui.Center).Key("pm-" + s).Role(ui.RoleMenuItem).Label(s)
		if radio {
			row.Role(ui.RoleMenuItemRadio).Checked(checked)
		} else if checked {
			row.Role(ui.RoleMenuItemCheckBox).Checked(true)
		}
		if v := staggerIn(c, a.menuOpenAt, nth, tweenExpand.Duration); v < 1 {
			row.Opacity(v)
		}
		nth++
		fg, dim := k.fg, k.muted
		if freeMouse && row.Hovered() {
			a.menuCur, hovering = len(acts), true
		}
		if a.menuCur == len(acts) {
			menu.ActiveDescendant(row)
			row.Background(k.track)
			if hl, ok := k.th.MenuItem(row, "menu", true); ok {
				fg, dim = hl, hl
			}
		}
		row.Children(func() {
			if icon != "" {
				licon(c, icon, 14, fg)
			}
			text(c, s, 12, 17, 400, fg).Grow(1).SingleLine()
			if trail != "" && trail != ">" {
				text(c, trail, 10, 14, 400, dim)
			}
			switch {
			case trail == ">":
				licon(c, "chevron-right", 14, fg)
			case checked && radio:
				ui.Box(c).Size(14, 14).Center().Children(func() { ui.Box(c).Size(6, 6).Radius(3).Background(fg) })
			case checked:
				licon(c, "check", 14, fg)
			case trail == "":
				ui.Box(c).Size(14, 14)
			}
		})
		if row.Clicked() {
			fn()
		}
	}
	closeMenu := func() { a.menuOpen, a.placementOpen = false, false }
	menu.Children(func() {
		if a.placementOpen {
			item("arrow-left", tr("返回面板选项"), false, false, "", func() { a.placementOpen = false })
			sep()
			side := tr("右侧")
			if st.SidebarEdge == "left" {
				side = tr("左侧")
			}
			edgeLabel := map[string]string{"top": "屏幕顶部", "bottom": "屏幕底部"}[st.SidebarEdge]
			if edgeLabel == "" {
				edgeLabel = "屏幕右侧"
			}
			place := tr(edgeLabel)
			if !st.CompanionOff && len(st.Companion) > 0 {
				place = tr("跟随应用 · ") + side
			} else if st.FreeMove {
				place = tr("自由移动")
			}
			label(fmt.Sprintf(tr("当前位置：%s"), place))
			item("magnet", tr("跟随应用"), !st.CompanionOff, false, "", func() {
				st.CompanionOff = !st.CompanionOff
				_ = a.store.SetSettings(st)
				diag.Push("伴随: 跟随应用=%v", !st.CompanionOff)
				if st.CompanionOff {
					a.stopCompanionTracking()
				}
				a.repositionPanel()
				a.syncCompanionTracking()
			})
			if !st.CompanionOff { // 同 Tauri PanelOptionsMenu：跟随应用时给「跟随位置」，关掉才给「屏幕位置」
				label(tr("跟随位置"))
				for _, e := range [][2]string{{"left", "应用左侧"}, {"right", "应用右侧"}} {
					on := (st.SidebarEdge == "left") == (e[0] == "left")
					item("", tr(e[1]), on, true, "", func() {
						st.SidebarEdge = e[0]
						_ = a.store.SetSettings(st)
						closeMenu()
						a.repositionPanel()
					})
				}
				return
			}
			label(tr("屏幕位置"))
			item("move", tr("自由移动"), st.FreeMove, true, "", func() {
				closeMenu()
				a.applyScreenPlacement(true, st.SidebarEdge)
			})
			cur := barEdge(st)
			if cur == "" {
				cur = "right"
			}
			for _, e := range [][2]string{{"right", "屏幕右侧"}, {"bottom", "屏幕底部"}} {
				item("", tr(e[1]), !st.FreeMove && cur == e[0], true, "", func() {
					closeMenu()
					a.applyScreenPlacement(false, e[0])
				})
			}
			return
		}
		item("search", trAs("搜索命令…", "Search Commands…"), false, false, "⌘K", func() { closeMenu(); a.openCommands() })
		sep()
		if density, done, groups := a.listMenuInfo(); density || done > 0 {
			if density { // 卡片密度开关（Tauri：Rows3「紧凑列表」，勾选 = 紧凑）
				label(tr("视图"))
				compact := st.CardDensity == "compact"
				item("rows-3", tr("紧凑列表"), compact, false, "", func() {
					st.CardDensity = "comfortable"
					if !compact {
						st.CardDensity = "compact"
					}
					_ = a.store.SetSettings(st)
					closeMenu()
				})
			}
			if groups {
				sep()
				label(tr("分组"))
				item("folder-plus", tr("新建分组"), false, false, "", func() {
					closeMenu()
					a.newSecOn, a.newSec, a.noteScroll.Y = true, "", 0
				})
				open, shut := a.sectionFoldCounts()
				if shut > 0 {
					item("folder-open", tr("全部展开"), false, false, "", func() { closeMenu(); a.foldAllSections(false) })
				}
				if open > 0 {
					item("folder", tr("全部折叠"), false, false, "", func() { closeMenu(); a.foldAllSections(true) })
				}
			}
			if done > 0 || groups {
				if density {
					sep()
				}
				label(tr("整理"))
			}
			if groups {
				item("trash-2", trAs("最近删除", "Recently Deleted"), false, false, "", func() { closeMenu(); a.trashOpen = true })
			}
			if done > 0 {
				item("eraser", fmt.Sprintf(tr("清理已完成（%d）"), done), false, false, "⇧⌘⌫", func() {
					closeMenu()
					a.clearAllDone(c)
				})
			}
			sep()
		}
		label(tr("面板"))
		if a.fuse == nil { // 融合时侧脊点去别处就收回，没有保持展开
			item("pin", tr("保持面板展开"), a.pinned, false, "⌘P", func() { closeMenu(); a.togglePinned() })
		}
		item("move", tr("位置与停靠"), false, false, ">", func() { a.placementOpen = true })
		sep()
		label(trAs("别的应用的窗口", "Other Apps"))
		item("picture-in-picture-2", a.miniAction(), false, false, keyLabel(miniPref().Key), func() { closeMenu(); a.sceneSoon(a.miniToggle) })
	})
	if freeMouse && !hovering { // 鼠标移开就不高亮
		a.menuCur = 0
	}
	a.menuCur = min(a.menuCur, len(acts))
	back := func() { a.placementOpen, a.menuCur = false, a.menuBack }
	switch {
	case c.Shortcut(0, ui.KeyDown):
		a.menuHover.hold()
		a.menuCur = a.menuCur%len(acts) + 1
	case c.Shortcut(0, ui.KeyUp):
		a.menuHover.hold()
		a.menuCur = (max(a.menuCur, 1)+len(acts)-2)%len(acts) + 1
	case c.Shortcut(0, ui.KeyEnter), c.Shortcut(0, ui.KeySpace), a.menuCur == place+1 && c.Shortcut(0, ui.KeyRight):
		if a.menuCur == 0 {
			break
		}
		in := a.placementOpen
		acts[a.menuCur-1]()
		if !in && a.placementOpen { // 进二级页：高亮停在「返回」下面的第一项
			a.menuHover.hold()
			a.menuBack, a.menuCur = place+1, 2
		} else if in && !a.placementOpen && a.menuOpen {
			back()
		}
	case a.placementOpen && c.Shortcut(0, ui.KeyLeft), a.placementOpen && c.Shortcut(0, ui.KeyEscape):
		back()
	case c.Shortcut(0, ui.KeyLeft), c.Shortcut(0, ui.KeyEscape):
		closeMenu()
	}
}

// togglePinned：切换「保持面板展开」（⌘P、☰ 菜单、⌘K 共用），用气泡说明现在点别处会不会收起。
func (a *app) togglePinned() {
	a.pinned = !a.pinned
	switch {
	case a.pinned:
		a.showHUD("info", trAs("面板会一直留着", "The panel stays open"))
	case a.store.Settings().KeepOnBlur:
		a.hudGoSettings("info", trAs("「失焦自动隐藏」关着，面板仍会留着", "“Hide on blur” is off, so the panel still stays"), trAs("去设置", "Settings"), "通用", tr("失焦自动隐藏"), false)
	default:
		a.showHUD("info", trAs("点别处面板会收起", "The panel hides when you click elsewhere"))
	}
}

// panelKeys：面板级快捷键（同 Tauri App.tsx 键盘处理）：⌃Tab / ⌘←→ 切页、Esc 逐层退出、⌘F 搜索、⌘Z 撤销、⇧⌘⌫ 清理已完成。
func (a *app) panelKeys(c *ui.Context) {
	if a.kbd.id != "" && a.kbd.at != a.kbView() { // 换了页或打开了搜索，拾起的卡已经看不见
		a.kbDrop()
	}
	if a.menuOpen { // ☰ 菜单自己处理按键（panelMenu），背后的列表不动
		if c.Shortcut(ui.Cmd, ui.KeyK) {
			a.menuOpen, a.placementOpen = false, false
			a.openCommands()
		}
		if c.Shortcut(ui.Cmd, ui.KeyP) && a.fuse == nil {
			a.menuOpen, a.placementOpen = false, false
			a.togglePinned()
		}
		c.OnShortcut(ui.Cmd, ui.KeyQ, func() { a.quitKey(c.ShortcutRepeated()) })
		return
	}
	typing := a.titleEditID != "" || a.tagEditID != "" || a.taskOpen != "" || a.taskSecRename != ""
	if c.Shortcut(ui.Ctrl, ui.KeyTab) { // 按页签顺序循环（页签可拖动重排，剪贴历史关闭时跳过剪贴页）
		a.pageStep(1, true)
	}
	if !typing && c.Shortcut(ui.Cmd, ui.KeyLeft) {
		a.pageStep(-1, false)
	}
	if !typing && c.Shortcut(ui.Cmd, ui.KeyRight) {
		a.pageStep(1, false)
	}
	if !typing && c.Shortcut(ui.Cmd, ui.KeyK) {
		if a.cmdOpen {
			a.cmdOpen = false
		} else {
			a.openCommands()
		}
	}
	if a.cmdOpen { // 命令面板打开时独占键盘（输入框处理 ↑↓↵ Esc）
		return
	}
	if !typing && a.kbDragKeys(c) { // 键盘拖拽排序：拾起后独占方向键 / Space / Esc
		return
	}
	if c.Shortcut(0, ui.KeyEscape) {
		switch {
		case a.verify.noteID != "": // 回复检查浮层先关
			a.closeVerify()
		case a.clipPick != "": // 长按弹出的分组选择先关
			a.clipPick = ""
		case a.remindPick != "": // 剪贴卡「提醒我」浮层
			a.remindPick = ""
		case a.trashOpen:
			a.trashOpen = false
		case a.tagPop.open || a.tagPop.edit != "":
			a.tagPopBack()
		case a.triageOn && a.tri.more: // 逐条整理里的分组搜索先退
			a.tri.more, a.tri.q = false, ""
		case a.triageOn: // 逐条整理浮层
			a.triageOn = false
		case a.triage != nil && a.page == pageTasks: // 任务逐条处理
			a.endTriage()
		case len(a.taskChosen) > 0 && a.page == pageTasks: // 任务多选
			a.clearTaskChosen()
		case a.dueOpenID != "": // 到期弹层里的输入框
			a.dueOpenID = ""
		case a.paying != "" || a.periodEdit != "": // 账单行下的金额框
			a.paying, a.periodEdit = "", ""
		case a.billHist.adding || a.billHist.id != "" && a.billHist.edit >= 0:
			a.billHist.adding, a.billHist.edit = false, -1
		case a.billForm.open: // 盖住面板的对话框先退（同 Tauri Dialog Esc）
			a.billForm = billForm{}
		case a.billAnalytics:
			a.billAnalytics = false
		case a.titleEditID != "" || a.tagEditID != "":
			a.titleEditID, a.tagEditID = "", ""
		case a.taskSecRename != "":
			a.taskSecRename = ""
		case a.taskOpen != "":
			a.commitTaskEdit()
			a.taskOpen = ""
		case a.pickOpen:
			a.pickOpen = false
		case a.quickOpen && a.quickPick:
			a.quickPick = false
		case a.quickOpen:
			a.quickOpen = false
		case len(a.pending) > 0: // 同 Tauri PreflightComposer：预检开着时 Esc 取消预检
			a.dismissPending()
		case len(a.enterAsk) > 0:
			a.cancelEnterAsk()
		case a.drawerOpen:
			a.drawerOpen = false
		case a.page == pageTasks && a.taskSub == 1 && a.taskFilterOn:
			a.taskFilterEsc()
		case a.picked.open: // 批量条的清单：先收清单，勾选还在
			a.picked.open = false
		case a.searchOpen:
			a.searchOpen = false
			a.query = ""
			a.reload()
		case a.chosen.Len() > 0:
			a.chosen.Clear()
		case a.page == pageNotes && a.noteSub == subMessages && len(a.msgChosen) > 0:
			a.clearMsgChosen()
		default:
			if !a.edgeHideNow(true) { // 已入坞：Esc 沿屏缘滑出并把焦点还给目标（同 Tauri）
				if a.fuse != nil {
					a.fuse.slide.keyboard = true
				}
				a.hidePanel()
			}
		}
	}
	if c.Shortcut(ui.Cmd, ui.KeyF) && a.page != pageTasks {
		a.searchOpen = true
		a.search.Focus()
	}
	if !typing && c.Shortcut(ui.Cmd, ui.KeyZ) { // HUD「撤销」的键盘入口
		a.undoLast()
	}
	if c.Shortcut(ui.Cmd|ui.Shift, ui.KeyBackspace) && (a.page == pageTasks || (a.page == pageNotes && a.noteSub == 0)) {
		a.clearAllDone(c)
	}
	if c.Shortcut(ui.Cmd, ui.KeyP) && a.fuse == nil {
		a.togglePinned()
	}
	if c.Shortcut(ui.Cmd, ui.KeyComma) {
		a.openSettings()
	}
	a.zoomKeys(c)
	c.OnShortcut(ui.Cmd, ui.KeyQ, func() { a.quitKey(c.ShortcutRepeated()) })
	if a.page == pageClip || (a.page == pageNotes && a.noteSub == 0) {
		a.queueKeys(c)
	}
	if !typing && a.page == pageTasks {
		a.taskKeys(c)
	}
	if !typing && a.page == pageNotes && a.noteSub == subMessages {
		a.msgKeys(c)
	}
	if !typing && a.page == pageNotes && a.noteSub == subMessages && c.Shortcut(ui.Cmd, ui.KeyA) { // ⌘A 全选当前栏（同 Tauri messageSelectAllIds）
		a.clearMsgChosen()
		for _, m := range a.visibleMessages() {
			a.msgChosen[m.ID] = true
		}
	}
}

func (a *app) switchPage(p int) {
	if a.page != p {
		a.closeGroupPeek("换页", true)
		a.closeClipPeek("换页", true)
		a.prevPage, a.pageAt = a.page, time.Time{}
		a.page, a.selected = p, 0
		a.headFocus, a.kbPick.id = "", ""
		a.focusList, a.kbFocus = false, false
		a.chosen.Clear()
		a.clearMsgChosen()
		a.reload()
	}
}

func targetName(name string) string {
	if name == "" {
		return tr("（未知应用）")
	}
	return name
}

func itoa(n int) string { return strconv.Itoa(n) }

// capCount：计数标签，超过 999 显示「999+」。只给人看；元素的 key、行号、编号一律用 itoa（封顶后会重复）。
func capCount(n int) string {
	if n > 999 {
		return "999+"
	}
	return itoa(n)
}

// applyScreenPlacement：切换「自由移动 / 屏幕右侧 / 屏幕底部」（同 Tauri applySidebar + set_sidebar_mode）：
// 模式没变不动；变了就清掉记住的自由位置与贴边锚点（隐藏中先滑回），按新模式重新摆放并重建锚点——
// 屏幕边栏是贴边隐藏候选；自由移动回到默认位置、不建锚点，只有真的拖到屏缘才自动收起。
func (a *app) applyScreenPlacement(free bool, edge string) {
	st := a.store.Settings()
	if st.FreeMove == free && (free || st.SidebarEdge == edge) {
		return
	}
	st.FreeMove, st.SidebarEdge, st.PanelX, st.PanelY = free, edge, 0, 0
	_ = a.store.SetSettings(st)
	diag.Push("屏幕位置: 自由移动=%v %s", free, edge)
	if a.panel == nil {
		return
	}
	if a.edgeHidden {
		a.edgeSlideTo(false)
	}
	a.edge, a.edgeAway = nil, 0
	a.placePanel()
	a.edgeOnShow()
}
