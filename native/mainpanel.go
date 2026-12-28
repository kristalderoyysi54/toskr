package main

import (
	"fmt"
	"os/exec"
	"slices"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/egoist/mygo/ui"

	"github.com/toskr/native/internal/codehl"
	"github.com/toskr/native/internal/store"
)

// 主面板按 Tauri 版逐项复刻（坐标、字阶、颜色、阴影取自浏览器实测导出）。
// 面板宽 380；自上而下：标题栏 44 → 目标条 36 → 6 → 页签 30 → 6 → 列表 → 快捷键提示 20 → 输入区 60。

// noteGroup 是笔记页里的一个分组块。
type noteGroup struct {
	sec  store.Section
	open []store.Note
	done []store.Note
}

func (a *app) mainHeader(c *ui.Context, k tokens) {
	// 整个头部（含标题上方 14pt 留白与两侧空白）是拖动区，同 Tauri <header data-tauri-drag-region>；按钮照常点击。
	// 之前只有「Toskr」文字可拖，用户从面板顶部空白处拖不动
	ui.Row(c).Height(44).Padding(14, 16, 8, 16).Gap(8).AlignItems(ui.Start).DragWindow().Key("panel-header").Children(func() {
		title := tipOf(c, text(c, "Toskr", 13, 18, 600, k.fg).LetterSpacing(-0.325).Grow(1).Margin(2, 0, 0, 0).Cursor(ui.CursorGrab), tr("拖动此处可移动面板（未吸附时）")).DragWindow()
		a.fusePanelHeading(title)
		ui.Row(c).Gap(2).Children(func() {
			a.updatePill(c, k)
			if a.page != pageTasks && a.iconButton(c, k, "search", 22, 14, tr("搜索（⌘F）")) {
				a.searchOpen = !a.searchOpen
			}
			if a.iconButton(c, k, "menu", 22, 14, tr("列表与面板选项")) {
				a.menuOpen, a.placementOpen = !a.menuOpen, false
			}
			if a.iconButton(c, k, "settings-2", 22, 14, tr("设置（⌘,）")) {
				a.openSettings()
			}
		})
	})
}

// iconButton 是 Tauri 的 IconButton：透明底、圆角 8、悬停浅底。
func (a *app) iconButton(c *ui.Context, k tokens, icon string, box, size float32, tip string) bool {
	return a.iconButtonElement(c, k, icon, box, size, tip).Clicked()
}

func (a *app) iconButtonElement(c *ui.Context, k tokens, icon string, box, size float32, tip string) ui.Element {
	b := tipOf(c, ui.Box(c).Size(box, box).Radius(rr(8)).Center(), tip).Role(ui.RoleButton).Label(tip)
	if col, ok := k.th.IconFace(b, k.muted, k.fg, false); ok {
		b.Children(func() { licon(c, icon, size, col) })
		return b
	}
	bg := ui.Transparent
	if b.Hovered() {
		bg = k.track
	}
	fadeColor(b, "bg", bg, tweenControl) // IconButton：color / bg / transform 100ms，按下 scale 0.94
	if !reduceMotion(c) {
		b.AnimatePose(ui.Pose{Scale: pressScale(b.Pressed(), 0.94)}, tweenControl)
	}
	b.Children(func() { licon(c, icon, size, k.muted) })
	return b
}

// toggleIconButton：带按下态的 IconButton（aria-pressed 时图标染主色）。
func (a *app) toggleIconButton(c *ui.Context, k tokens, icon, tip string, on bool) bool {
	b := tipOf(c, ui.Box(c).Size(22, 22).Radius(rr(8)).Center(), tip).Role(ui.RoleButton).Label(tip)
	if col, ok := k.th.IconFace(b, k.muted, k.fg, on); ok {
		b.Children(func() { licon(c, icon, 14, col) })
		return b.Clicked()
	}
	bg := ui.Transparent
	if b.Hovered() {
		bg = k.track
	}
	fadeColor(b, "bg", bg, tweenControl)
	b.AnimatePose(ui.Pose{Scale: pressScale(b.Pressed(), 0.94)}, tweenControl)
	fg := k.muted
	if on {
		fg = stok(c).primary
	}
	b.Children(func() { licon(c, icon, 14, fg) })
	return b.Clicked()
}

func (a *app) targetBar(c *ui.Context, k tokens) {
	ui.Column(c).Margin(0, 12).Padding(4).Children(func() {
		ui.Row(c).Height(28).Gap(6).Grow(1).AlignItems(ui.Center).Children(func() {
			a.targetLens(c, k.track, k.muted, func() {
				el, switching := a.targetSwitchElapsed(c) // 换目标时「灵动胶囊」动效（target_switch.go）
				switch {
				case switching:
					a.targetSwitchWho(c, k, el)
				default:
					a.flyTargetIcon(c, a.targetIcon(c, k, a.target)) // 目标应用真实图标（同 Tauri TargetLensBar appIcon），没取到用通用图标
				}
				if a.target.PID == 0 {
					if !switching {
						text(c, trAs("选择应用", "Choose an app"), 11, 16, 600, k.fg)
					}
					return
				}
				if !switching {
					text(c, a.target.Name, 11, 16, 600, k.fg).SingleLine()
					a.manualTag(c, k)
				}
				text(c, "·", 10, 14, 400, k.muted)
				state, dot := a.lensState(k)
				ui.Row(c).Gap(4).Shrink(0).AlignItems(ui.Center).Children(func() { // 窄面板先截应用名，状态保持一行
					ui.Box(c).Size(6, 6).Radius(3).Background(dot)
					text(c, state, 10, 14, 500, k.muted).SingleLine()
				})
			})
			// 融合入口跟发送目标放一行。没识别到时点左侧整段选应用，已失效时重新识别（targetLens）；正常时刷新钮在展开区方案行末。
			ui.Row(c).Gap(2).AlignItems(ui.Center).Children(func() { a.fuseHeader(c, k) })
		})
		a.fuseEntryTip(c, k, a.hbar())
		if a.lensOpen {
			a.lensDetail(c, k)
		}
	})
}

var tabLabels = []string{"剪贴", "笔记", "任务"}

// pageLabel：页签现在叫什么（⌘K 的换页命令也用它）。
func pageLabel(st store.Settings, page int) string {
	switch {
	case page == pageNotes && (st.SecretEnabled || st.MessagesEnabled):
		return "内容" // 秘文 / 消息开启后笔记页升格为「内容」域（笔记 · 消息 · 秘文），与 Tauri 一致
	case page == pageTasks && st.SubscriptionsEnabled:
		return "提醒"
	}
	return tabLabels[page]
}

var pageIDs = map[string]int{"clipboard": pageClip, "notes": pageNotes, "tasks": pageTasks}

// visiblePages：按设置的页签顺序（同 Tauri pageOrder），秘文是「内容」下的子页不占一级；关闭剪贴历史时不出剪贴页。
func (a *app) visiblePages() []int {
	st := a.store.Settings()
	var out []int
	for _, id := range store.NormalizePageOrder(st.PageOrder) {
		p, ok := pageIDs[id]
		if ok && (p != pageClip || st.ClipboardWatch || a.page == pageClip) {
			out = append(out, p)
		}
	}
	return out
}

func pageID(p int) string {
	for k, v := range pageIDs {
		if v == p {
			return k
		}
	}
	return ""
}

type tabDrag struct{ page int }

// secDrag 是被拖动排序的笔记分组（区头组名 / 侧栏分组胶囊）。
type secDrag struct{ id string }

// pageStep：⌘←→ / ⌃Tab 按可见页签顺序移动（wrap 时循环）。
func (a *app) pageStep(d int, wrap bool) {
	pages := a.visiblePages()
	i := max(0, slices.Index(pages, a.page)) + d
	if wrap {
		i = (i + len(pages)) % len(pages)
	}
	if i >= 0 && i < len(pages) {
		a.switchPage(pages[i])
	}
}

// scrollPageTop：双击页签回到列表起点（滚到顶、焦点回第一张）。
func (a *app) scrollPageTop(p int) {
	switch p {
	case pageClip:
		a.clipScroll.ScrollTo(0, 0, springSnappy)
	case pageNotes:
		a.noteScroll.ScrollTo(0, 0, springSnappy)
	case pageTasks:
		a.taskScroll.ScrollTo(0, 0, springSnappy)
	}
	a.selected = 0
}

func (a *app) tabs(c *ui.Context, k tokens) {
	ui.Row(c).Height(30).Margin(6, 12, 6, 12).AlignItems(ui.Start).Key("tab-row").Transition(a.topPush(c, false)).Children(func() { a.tabStrip(c, k) })
}

// tabStrip 是页签轨道本体（竖栏单独一行；横栏并入标题行）。
func (a *app) tabStrip(c *ui.Context, k tokens) {
	{
		ui.Row(c).Padding(2).Radius(rr(10)).Background(k.track).Role(ui.RoleTabList).Children(func() {
			st := a.store.Settings()
			for _, i := range a.visiblePages() {
				label := pageLabel(st, i)
				sel := a.page == i
				badge := 0
				if i == pageTasks {
					badge = a.overdueCount()
				}
				if i == pageNotes {
					badge = a.newMessageCount()
				}
				w := max(44, textW(c, tr(label), 11, 500)+22) // 中文两字恒为 44；英文按字宽加长（按选中态的字重量，换页不跳）
				if badge > 0 {
					w += 22 // 间距 6 + 徽标 16
				}
				b := tipOf(c, ui.Box(c).Size(w, 26).Padding(1).Radius(rr(8)).Key("tab-"+label), fmt.Sprintf(tr("切换到%s；双击返回列表起点；拖动可调整顺序"), tr(label))).Role(ui.RoleTab).Label(tr(label)).AccessSelected(sel)
				b.Drag(tabDrag{i})
				if d, ok := ui.Drop[tabDrag](b); ok && d.page != i { // 拖到另一个页签上 = 移到它的位置（同 Tauri arrayMove）
					cur := a.store.Settings()
					cur.PageOrder = store.MovePage(cur.PageOrder, pageID(d.page), pageID(i))
					_ = a.store.SetSettings(cur)
				}
				hover := !sel && b.Hovered()
				if hover { // 悬停底色不在 Tauri 的过渡列表里：即时
					a.warmPage(c.Now(), i) // 点下去要画的那一页先排好
					b.Background(k.hoverBg)
				}
				b.AnimatePose(ui.Pose{Scale: pressScale(b.Pressed(), 0.97)}, tweenControl)
				b.Children(func() {
					if sel { // 选中胶囊：换页时从旧页签伸过来（stretchThumb）
						thumb := shade(a.stretchThumb(c, "page-tab", i, b, 1).Radius(rr(8)).Background(k.pill), k, shadePick)
						if !k.dark {
							thumb.InsetShadow(0, 1, 0, 0, k.pillHighlight)
						}
						k.th.SegThumb(thumb)
					}
					ui.Box(c).Absolute().Top(0).Left(0).Right(0).Bottom(0).Center().Children(func() { // 绝对定位且排在胶囊之后才画在胶囊上
						w, col := 400, k.muted
						if sel || hover {
							col = k.fg
						}
						if sel {
							w = 500
						}
						col = b.AnimateColor("fg", col, tweenControl)
						ui.Row(c).Gap(6).AlignItems(ui.Center).Children(func() {
							text(c, tr(label), 11, 16, w, col)
							if badge > 0 {
								ui.Box(c).Size(16, 16).Radius(8).Background(k.danger.Alpha(0.9)).Center().Children(func() {
									text(c, capCount(badge), 10, 14, 600, ui.RGB(255, 255, 255))
								})
							}
						})
					})
				})
				if b.Clicked() {
					a.switchPage(i)
				}
				if b.DoubleClicked() {
					a.scrollPageTop(i)
				}
			}
		})
	}
}

// groups 重建笔记页的分组块（剪贴板分组只在「剪贴」页出现）。
func (a *app) groups() []noteGroup { return a.groupsOf(a.store.Notes()) }

func (a *app) groupsOf(notes []store.Note) []noteGroup {
	all := make([]store.Note, 0, 128) // 剪贴历史不在这里列，先去掉：它占绝大多数，不用陪着搜一遍
	for i := range notes {
		if notes[i].Section != store.SectionClipboard {
			all = append(all, notes[i])
		}
	}
	named := a.namedSections()
	var rest []store.Note // 名字命中的分组里，内容没命中的那些
	hits, exact := store.SearchRanked(all, a.query, time.Now())
	if len(named) > 0 {
		hit := make(map[string]bool, len(hits))
		for i := range hits {
			hit[hits[i].ID] = true
		}
		for _, n := range store.SearchFilters(all, a.query) {
			if named[n.Section] && !hit[n.ID] {
				rest = append(rest, n)
			}
		}
	}
	a.blurBySection(hits) // 分组默认模糊：显示用副本按模糊画
	a.blurBySection(rest)
	fill := func(g *noteGroup, from []store.Note) {
		var open []store.Note
		for _, n := range from {
			switch {
			case n.Section != g.sec.ID:
			case n.Done:
				g.done = append(g.done, n)
			default:
				open = append(open, n)
			}
		}
		switch g.sec.Sort { // 同值保持手动顺序
		case store.SortSent:
			slices.SortStableFunc(open, func(x, y store.Note) int { return y.SendCount - x.SendCount })
		case store.SortRecent: // 没发过的（零值）自然排在最后
			slices.SortStableFunc(open, func(x, y store.Note) int { return y.SentAt.Compare(x.SentAt) })
		}
		g.open = append(g.open, open...)
	}
	var out []noteGroup
	for _, s := range a.store.Sections() {
		if s.ID == store.SectionClipboard || (a.noteFilter != "" && a.noteFilter != doneFilter && s.ID != a.noteFilter) {
			continue
		}
		g := noteGroup{sec: s}
		fill(&g, hits[:exact]) // 内容命中的在前，只按拼音对得上的接在后面，再是整组列出来的
		fill(&g, hits[exact:])
		fill(&g, rest)
		if a.query != "" && len(g.open)+len(g.done) == 0 {
			continue // 同 Tauri：搜索时隐藏没有命中的分组
		}
		out = append(out, g)
	}
	return out
}

// namedSections：名字含搜索词的分组——整组列出（用户 2026-12-22：按文件夹名搜索）。没有普通文字（只写了过滤词）时为空。
func (a *app) namedSections() map[string]bool {
	q := store.SearchFreeText(a.query)
	if q == "" {
		return nil
	}
	out := map[string]bool{}
	for _, s := range filterSections(a.noteSections(), q) {
		out[s.ID] = true
	}
	return out
}

// autoSorted：分组是否自动排序（分组菜单「排序」不是手动）。这样的组里卡片间拖放不改顺序，拖到分组头 / 侧栏换组照常。
func (a *app) autoSorted(secID string) bool {
	for _, s := range a.store.Sections() {
		if s.ID == secID {
			return s.Sort != ""
		}
	}
	return false
}

// sectionSorts：分组「排序」的三个选项（值 → 菜单文字 → 分组头图标）。
var sectionSorts = []struct{ id, label, icon string }{
	{"", "手动", ""}, {store.SortSent, "发送最多", "list-ordered"}, {store.SortRecent, "最近发送", "clock"},
}

func (a *app) notesPage(c *ui.Context, k tokens) {
	defer a.triagePanel(c, k)
	ui.Column(c).Grow(1).Basis(0).Children(func() {
		ui.Row(c).Grow(1).Basis(0).AlignItems(ui.Stretch).Children(func() { // Row 默认垂直居中：不拉伸的话列表短于视口时会整块浮到中间
			a.notesList(c, k) // 左侧分组侧栏已移除（用户 2026-11-17）：筛选在分组头菜单、新建分组在标题栏 ☰ 菜单，换组靠拖动分组坞
		})
		a.inboxDrawerView(c, k) // 收件箱：底部抽屉（用户 2026-11-18）
		if a.page == pageNotes && !c.Now().Before(a.foldUntil) {
			a.kbReveal = false // 选中的不在列表里（已完成、常用方块）：不留到以后某一帧突然滚动
		}
	})
}

func (a *app) notesList(c *ui.Context, k tokens) {
	// 侧栏点选分组 = 换一批内容：按侧栏顺序定方向淡入（swapView）
	at := 0
	if a.noteFilter != "" {
		at = 1 + slices.IndexFunc(a.noteSections(), func(s store.Section) bool { return s.ID == a.noteFilter })
	}
	a.swapView(ui.Column(c).Grow(1).Basis(0), "note-filter", at).Children(func() {
		pad := float32(10)
		if k.th.ClassicScroll() {
			pad = 4 // 右侧让给经典滚动条（井内左 10 / 右 4）
		}
		if a.rowDragID == "" && a.rowDragLast != "" { // 刚松手：放下的行高弹回去的这段仍走动画
			a.rowSettle, a.rowSettleUntil = a.rowDragLast, dragNow().Add(700*time.Millisecond)
		}
		a.rowDragLast, a.rowDragID = a.rowDragID, ""
		a.quickDragLast, a.quickDragID = a.quickDragID, ""
		if a.rowDragLast == "" && len(a.dockNaming) == 0 { // 坞收起：翻页 / 翻页计时 / 指针在坞上 复位
			a.dockFor, a.dockPage, a.dockEdge, a.dockUnder, a.dockOver = "", 0, dockEdge{}, false, ""
		}
		// 分组坞钉在列表最上方：视口让出一条，滚动量同步补上，列表内容原地不动
		if on := a.dockOn(); on != a.dockWas {
			if on {
				a.dockComp = dockSlotH
				if a.quickStripShown() && a.noteScroll.Y < a.quickStripHeight()+8 {
					a.dockComp = 0 // 常用区还露着：不补滚动量，列表整体下移一条，常用区留在坞下面接拖进来的卡
				}
				a.noteScroll.Y += a.dockComp
			} else {
				a.noteScroll.Y = max(a.noteScroll.Y-a.dockComp, 0)
			}
			a.dockWas = on
		}
		if a.dockWas { // 坞在列表之后建、绝对定位到让出的那一条里（构建顺序在后：同名文字先命中列表里的分组）
			defer a.noteDock(c, k, 10, pad)
		}
		if a.cp.id != "" { // 侧边速览：滚动、这一条没了等立即收（同剪贴页）
			if why := a.cpStale(); why != "" {
				a.closeClipPeek(why, true)
			}
		}
		sc := ui.Scroll(c).Grow(1).Basis(0).FillWidth().Scrollbars(false).TrackScroll(&a.noteScroll)
		if a.dockWas {
			sc.Margin(dockSlotH, 0, 0, 0)
		}
		// 分组吸顶用：上一帧的视口位置与当时的滚动量（Bounds 是上一帧布局），换算分组在内容里的纵坐标
		a.stick = stickCtx{view: sc.Bounds(), builtY: a.stick.nextY, nextY: a.noteScroll.Y, top: map[string]float32{}}
		sc.Children(func() {
			list := ui.Column(c).Padding(4, pad, 8, 10).Gap(8)
			a.push.origin = list.LayoutBounds()
			sortListBegin[secDrag](&a.secSort, list, &a.secJump, &a.secSeen, func(from, to string) { // 松手：落进让出的空位（同 dnd-kit arrayMove）
				_ = a.store.ReorderSection(from, to)
				a.reload()
			})
			if a.secSort.active != "" || (a.rowDragLast != "" && !a.dockUnder) || a.quickDragLast != "" { // 拖分组 / 拖行到列表上下缘自动滚（指针在分组坞上时不滚）
				sortAutoScroll(c, sc, &a.noteScroll)
			}
			drawer := a.drawerMode() // 收件箱在底部抽屉里：不进列表、不参与分组排序
			a.secOrder = a.secOrder[:0]
			for _, g := range a.noteGroups {
				if drawer && g.sec.ID == store.SectionInbox {
					continue
				}
				a.secOrder = append(a.secOrder, g.sec.ID)
			}
			defer func() { sortListEnd(&a.secSort, a.secSeen) }()
			list.Children(func() {
				a.noteFilterBar(c, k)
				if a.newSecOn {
					ui.TextInputBase(c, &a.newSec).Height(28).Padding(0, 10).Radius(rr(10)).Background(k.track).Font(fontSans).FontSize(12).
						Focus().Placeholder(tr("分组名，↵ 创建")).OnTextKey(func(key ui.TextKey) bool {
						switch key.Key {
						case ui.KeyEnter:
							if id := a.store.AddSection(key.Text()); id != "" {
								a.section = id
							}
							a.newSecOn, a.newSec = false, ""
							return true
						case ui.KeyEscape:
							a.newSecOn, a.newSec = false, ""
							return true
						}
						return false
					})
				}
				// 行高固定（舒适 52 / 紧凑 40），按滚动位置只构建视口附近的卡，其余用等高占位（长列表换页不卡）
				_, vh := c.Size()
				margin := 600 + a.foldSpanNow(c)
				a.vis = visWindow{top: a.noteScroll.Y - margin, bottom: a.noteScroll.Y + vh + margin}
				a.visView = visWindow{top: a.noteScroll.Y, bottom: a.noteScroll.Y + vh}
				if a.secReveal != "" && a.secRevealAt.IsZero() { // 这一帧就要滚到别处：那里的行也先建好，不空一帧
					a.vis = visWindow{top: -1e9, bottom: 1e9}
				}
				y := float32(4)
				if a.noteFilterOn() {
					y += 26 + 8 // 筛选条
				}
				total := 0
				for _, g := range a.noteGroups {
					total += len(g.open) + len(g.done)
				}
				coach := a.coachVisible()
				if coach { // 演练 / 进阶课卡在列表顶部（同 Tauri）
					a.coachCards(c, k)
				}
				switch { // 同 Tauri 笔记页空态 / 搜索无结果
				case total == 0 && coach:
					return
				case total == 0 && a.query != "":
					a.noteNoMatch(c, k)
					return
				case total == 0 && a.noteFilter == "":
					a.emptyQueue(c, k)
					return
				}
				if a.quickStripShown() { // 常用区：定高，计进后面分组的纵坐标（窗口化按它算可见）
					a.quickStrip(c, k)
					y += a.quickStripHeight() + 8
				}
				a.glideHov, a.glideNext = a.glideNext, rowGlideAt{} // 上一帧量到的悬停行，本帧画滑动浅底
				foldPending, foldJump := a.foldOnly, a.foldJump     // 帧开始前就挂着的手风琴（本帧里点的要等下一帧量完上方再提交）
				for _, g := range a.noteGroups {
					if drawer && g.sec.ID == store.SectionInbox {
						continue
					}
					y += a.sectionBlock(c, k, g, y) + 8
				}
				if foldPending != "" && a.foldOnly == foldPending { // 手风琴目标不在列表里（刚被筛掉）：照样提交
					a.commitFoldOnly()
				}
				if foldJump {
					a.foldJump = false
				}
			})
		})
	})
}

// noteFilterOn：列表顶上要不要出筛选条。单页卡片的标题已经是这个分组时不出。
func (a *app) noteFilterOn() bool {
	if f := a.fuse; f.cardOn() && (f.card.icon == "inbox" || f.card.icon == "folder") {
		return false
	}
	return a.noteFilter != "" && a.noteFilter != doneFilter
}

// noteFilterBar：「只看此组」时列表顶上的筛选条：分组色点 + 名 + 「显示全部」。
func (a *app) noteFilterBar(c *ui.Context, k tokens) {
	if !a.noteFilterOn() {
		return
	}
	var sec store.Section
	for _, s := range a.store.Sections() {
		if s.ID == a.noteFilter {
			sec = s
		}
	}
	bar := ui.Row(c).Height(26).Padding(0, 4, 0, 10).Gap(6).Radius(rr(8)).Background(k.track).AlignItems(ui.Center).Key("note-filter-bar").
		Transition(foldTransition)
	for _, g := range a.noteGroups { // 右键筛选条 = 该分组头的菜单
		if g.sec.ID == sec.ID {
			bar.ContextMenu(func(m *ui.Menu) { a.sectionHeadMenu(c, m, g) })
		}
	}
	bar.Children(func() {
		licon(c, "list-filter", 11, k.muted)
		text(c, tr("只看"), 11, 16, 400, k.muted)
		if tint, ok := sectionTint(sec); ok {
			ui.Box(c).Size(7, 7).Radius(4).Background(tint)
		}
		text(c, sectionName(sec), 11, 16, 600, k.fg).SingleLine().Shrink(1)
		ui.Box(c).Grow(1)
		b := ui.Row(c).Height(20).Padding(0, 8).Radius(rr(6)).AlignItems(ui.Center).Role(ui.RoleButton).Label(tr("显示全部分组")).Key("filter-all")
		if b.Hovered() {
			b.Background(k.hoverBg)
		}
		b.Children(func() { text(c, tr("显示全部"), 11, 16, 500, stok(c).primary) })
		if b.Clicked() {
			a.pickNoteGroup("")
		}
	})
}

// visWindow：笔记列表内容坐标下需要真实构建的纵向范围。
type visWindow struct{ top, bottom float32 }

// has：纵坐标 y、高 h 的条目是否与范围相交。
func (v visWindow) has(y, h float32) bool { return y+h >= v.top && y <= v.bottom }

const secPad = 4 // 分组大边框的内边距

const emptySecH = 32 // 空分组提示高（上下各 8 + 一行 16；sectionBlock 的占位高度与之一致）

// emptyQueue：笔记页空态——用键帽把动作画出来，再给一个当下就能点的操作（把剪贴板现有文字收成第一张卡）。
// 键帽读设置里的实际触发键，不写死 ⇧。
func (a *app) emptyQueue(c *ui.Context, k tokens) {
	label := a.captureKeyLabel() // 如「⇧ Shift」
	glyph, name, _ := strings.Cut(label, " ")
	ui.Column(c).Padding(36, 20, 20, 20).AlignItems(ui.Center).FillWidth().Key("empty-queue").Children(func() {
		ui.Row(c).Gap(8).Label(fmt.Sprintf(tr("连按两次 %s"), label)).Children(func() {
			for i := range 2 {
				ui.Box(c).Size(40, 40).Radius(rr(10)).Background(k.card).Border(1, k.fg.Alpha(0.12)).Shadow(0, 1, 0, 0, k.fg.Alpha(0.12)).Center().Key("empty-key-" + itoa(i)).
					Children(func() { text(c, glyph, 17, 24, 500, k.fg) })
			}
		})
		text(c, fmt.Sprintf(tr("选中文字，连按两次 %s"), name), 13, 18, 600, k.fg).Margin(14, 0, 0, 0)
		text(c, tr("在任何应用里都可以"), 11, 16, 400, k.muted).Margin(2, 0, 0, 0)
		ui.Row(c).FillWidth().Margin(16, 0, 0, 0).Children(func() {
			if btnOf(c, tr("把剪贴板内容收成第一张卡")).Grow(1).Basis(0).Clicked() {
				a.clipboardToFirstCard()
			}
		})
	})
}

// clipboardToFirstCard：把系统剪贴板里现有的文字存成收件箱的一张卡（可撤销）；没有文字时只提示。
func (a *app) clipboardToFirstCard() {
	txt, _ := a.sys.ReadString()
	if strings.TrimSpace(txt) == "" {
		a.showHUD("info", tr("剪贴板里没有文字"))
		return
	}
	n, dup, err := a.store.Add(store.Note{Section: a.captureSection(), Text: txt})
	if err != nil {
		a.showHUD("warn", tr("保存失败：")+errText(err))
		return
	}
	a.reload()
	if dup {
		a.hudDuplicate(n)
		return
	}
	a.showAddedNote(n, a.addedText(n))
}

// emptySection：空分组——一行「此分组为空」（同 Tauri EmptyState inline）。拖入仍由分组块接收；
// 「设为捕获目标」在分组右键菜单里（同 Tauri SectionGroup）。
func (a *app) emptySection(c *ui.Context, k tokens, sec store.Section, fold ui.ElementTransition) {
	ui.Column(c).Height(emptySecH).Center().Key("secempty-" + sec.ID).Transition(fold).Children(func() {
		text(c, tr("此分组为空"), 11, 16, 400, k.muted)
	})
}

func (a *app) cardHeight() float32 {
	if a.compactCards() {
		return 40
	}
	return listRowH
}

// compactCards / listScale：列表每行都要取的两项设置，经 View 读、不整份复制 Settings。
func (a *app) compactCards() (on bool) {
	a.store.View(func(s *store.Settings) { on = s.CardDensity == "compact" })
	return
}

func (a *app) listScale() (r float32) {
	a.store.View(func(s *store.Settings) { r = s.ListScale() })
	return
}

// sectionHeadMenu：分组头右键 / 「…」共用菜单（用户 2026-11-17：区头「+」并入这里）——
// 新建内容 · 只看此组 · 清理已完成，之后是分组管理（sectionMenu），只放针对本组的操作；新建分组 · 全部展开 / 全部折叠在标题栏 ☰ 菜单（用户 2026-11-18）。
func (a *app) sectionHeadMenu(c *ui.Context, m *ui.Menu, g noteGroup) {
	if g.sec.ID != store.SectionClipboard && m.Item(tr("新建内容")).Chosen() {
		a.newNoteIn(g.sec)
	}
	m.Separator()
	if a.noteFilter == g.sec.ID {
		if m.Item(tr("显示全部分组")).Chosen() {
			a.pickNoteGroup("")
		}
	} else if m.Item(tr("只看此组")).Chosen() {
		a.pickNoteGroup(g.sec.ID)
	}
	if len(g.done) > 0 && m.Item(tr("清理已完成")).Chosen() {
		a.clearDone(g.sec.ID)
	}
	if g.sec.ID == store.SectionInbox && len(g.open) > 0 {
		m.Separator()
		a.inboxBulkMenu(m)
	}
	m.Separator()
	secs := a.noteSections()
	i := slices.IndexFunc(secs, func(x store.Section) bool { return x.ID == g.sec.ID })
	a.secMenuSrc = "head"
	a.sectionMenu(m, g.sec, i, len(secs))
}

// foldSpanNow：折叠 / 展开动画还在走时，窗口化要多放宽的高度（见 sectionBlock）。
func (a *app) foldSpanNow(c *ui.Context) float32 {
	if c.Now().Before(a.foldUntil) {
		c.Invalidate() // 动画走完再出一帧，把放宽的窗口收回去
		return a.foldSpan
	}
	return 0
}

// searching：笔记页正按搜索词过滤。
func (a *app) searching() bool { return strings.TrimSpace(a.query) != "" }

// secShut：分组现在是否按折叠显示。搜索时有命中的分组一律展开，直接列出笔记，不用再点开文件夹（用户 2026-12-22）；
// 只影响显示：存下的折叠状态不动，清空搜索就恢复原样。搜索期间点组头只临时收起这一组。
func (a *app) secShut(s store.Section) bool {
	if a.searching() {
		return a.searchFold[s.ID]
	}
	return s.Collapsed
}

// setSecShut：折叠 / 展开一个分组；搜索期间只记在 searchFold 里，不存盘。
func (a *app) setSecShut(s store.Section, shut bool) {
	if a.searching() {
		a.setSearchFold(shut, s.ID)
		return
	}
	s.Collapsed = shut
	_ = a.store.UpdateSection(s)
}

func (a *app) setSearchFold(shut bool, keys ...string) {
	if a.searchFold == nil {
		a.searchFold = map[string]bool{}
	}
	for _, k := range keys {
		a.searchFold[k] = shut
	}
	a.reload()
}

// clickSectionHead：点文件夹图标 / 组名。平时点开一个、其余收起；搜索时各组互不影响。
func (a *app) clickSectionHead(s store.Section) {
	if shut := a.secShut(s); shut && !a.searching() {
		a.openOnlySection(s.ID)
	} else {
		a.setSecShut(s, !shut)
	}
}

const searchDoneMax = 20 // 搜索时「已完成」命中不超过这么多条就直接列出；更多的仍收着（展开后不做窗口化，太多会卡）

func doneFoldKey(sec string) string { return "done-" + sec }

// doneShown：组底「已完成」是否展开。
func (a *app) doneShown(g noteGroup) bool {
	if a.searching() {
		if shut, ok := a.searchFold[doneFoldKey(g.sec.ID)]; ok {
			return !shut
		}
		if len(g.done) <= searchDoneMax {
			return true
		}
	}
	return a.doneOpen[g.sec.ID]
}

// sectionFoldCounts：笔记页当前列出的分组里展开 / 折叠的各有几个。
func (a *app) sectionFoldCounts() (open, shut int) {
	for _, g := range a.noteGroups {
		if a.secShut(g.sec) {
			shut++
		} else {
			open++
		}
	}
	return
}

// foldAllSections：笔记页列出的分组一起折叠 / 展开（状态逐组存，与单独点区头同一字段）。
func (a *app) foldAllSections(fold bool) {
	if a.searching() {
		a.setSearchFold(fold, a.secOrder...)
		return
	}
	ids := map[string]bool{}
	for _, g := range a.noteGroups {
		ids[g.sec.ID] = true
	}
	for _, s := range a.store.Sections() {
		if ids[s.ID] && s.Collapsed != fold {
			s.Collapsed = fold
			_ = a.store.UpdateSection(s)
		}
	}
	a.reload()
}

// openOnlySection：点开一个分组时其余分组一起折叠，同一时间只开一个（手风琴，用户 2026-12-12）。只用于点文件夹图标 / 组名；
// 拖卡悬停、定位到卡、组内新笔记等程序展开只开目标组（用户选定）。
// 分两帧做：这一帧只记下目标，下一帧构建时把它上方要收起的组改成瞬时退场并量出它们的内容高度（sectionBlock），
// 构建到目标组时提交——折叠写回、滚动量减去这段高度，被点的组头留在原位不跳。
func (a *app) openOnlySection(id string) {
	a.foldOnly, a.foldShift = id, 0
	if a.panel != nil {
		a.panel.Invalidate()
	}
}

// foldOnlyCut：手风琴待提交时，这个组是否在目标组上方、且要被收起（这一帧瞬时退场、计入滚动补偿）。
func (a *app) foldOnlyCut(id string, collapsed bool) bool {
	if a.foldOnly == "" || id == a.foldOnly || collapsed {
		return false
	}
	for _, g := range a.noteGroups {
		switch g.sec.ID {
		case a.foldOnly:
			return false
		case id:
			return true
		}
	}
	return false
}

// commitFoldOnly：手风琴提交（下一帧前执行：折叠与滚动补偿同一帧生效）。收件箱在底部抽屉里时不算列表里的分组，不动它。
func (a *app) commitFoldOnly() {
	id, shift := a.foldOnly, a.foldShift
	a.foldOnly, a.foldShift = "", 0
	a.onMain(func() {
		drawer := a.drawerMode()
		listed := map[string]bool{}
		for _, g := range a.noteGroups {
			if !(drawer && g.sec.ID == store.SectionInbox) {
				listed[g.sec.ID] = true
			}
		}
		for _, s := range a.store.Sections() {
			if fold := s.ID != id; (listed[s.ID] || s.ID == id) && s.Collapsed != fold {
				s.Collapsed = fold
				_ = a.store.UpdateSection(s)
			}
		}
		a.noteScroll.Y = max(a.noteScroll.Y-shift, 0)
		a.foldJump = true // 下一帧各组直接到新位置：上方的组瞬时收起，跟随平移会让被点的组从原位滑上来
		a.reload()
		a.kbEntered(id)
	})
}

// sectionBlock 构建一个分组块，top 为它在列表内容里的纵坐标，返回块高（与布局一致：区头 20 + 间距 6 + 卡片列 + 底 4）。
func (a *app) sectionBlock(c *ui.Context, k tokens, g noteGroup, top float32) float32 {
	collapsed := a.secShut(g.sec)
	bodyH := func() float32 { // 展开时区头以下的高度；-1 = 不固定
		if len(g.open) == 0 && len(g.done) == 0 {
			return 6 + emptySecH
		}
		h := float32(6 + 2*secPad) // 分组大边框：内边距 secPad，行间不留缝
		for _, n := range g.open {
			h += a.noteRowH(c, n) // 卡片样式行高随内容变
		}
		if len(g.done) > 0 {
			h += 18
			if a.doneShown(g) {
				return -1 // 已完成展开：高度不固定，不做窗口化
			}
		}
		return h
	}
	height := float32(20 + 4)
	body := float32(0)
	if !collapsed {
		body = bodyH()
	}
	// 手风琴待提交（openOnlySection）：目标组上方要收起的组，这一帧把退场改成瞬时、内容高度计入滚动补偿；构建到目标组时提交
	foldTr, slideTr := foldTransition, foldSlide
	cut := a.foldOnlyCut(g.sec.ID, collapsed)
	switch {
	case cut:
		foldTr.Exit, slideTr.Exit = nil, nil // 不留退场副本：立即消失
	case a.foldOnly == g.sec.ID:
		a.commitFoldOnly()
	}
	// 刚折叠 / 展开：高度动画期间下面的内容还没走到按最终高度算出的位置，窗口化要放宽这一段，否则大分组展开时下方先空白一下
	if was, ok := a.foldSeen[g.sec.ID]; ok && was != collapsed {
		span := body
		if collapsed {
			span = bodyH()
		}
		if span < 0 || span > 4000 {
			span = 4000
		}
		a.foldSpan, a.foldUntil = max(span, a.foldSpanNow(c)), c.Now().Add(300*time.Millisecond)
		a.vis.top, a.vis.bottom = a.vis.top-span, a.vis.bottom+span
	}
	if a.foldSeen == nil {
		a.foldSeen = map[string]bool{}
	}
	a.foldSeen[g.sec.ID] = collapsed
	if body < 0 {
		height = -1
	} else {
		height += body
	}
	// 分组拖动排序（同 Tauri SectionGroup useSortable）：槽位不动、按它判断落点，内层平移让位
	slot := ui.Column(c).Key("secslot-" + g.sec.ID)
	if a.secSort.active == "" && !a.secJump && !a.foldJump { // 上面的分组增删行时整组跟着平移；分组拖动排序有自己的让位平移，那时不叠加
		slot.Transition(rowFollow)
	} else {
		slot.Transition(ui.ElementTransition{Colors: true})
	}
	sortTrack(&a.secSort, slot, g.sec.ID)
	if a.secReveal == g.sec.ID { // 从 ⌘K 跳来：组头滚到列表顶；展开动画走完前内容还没长够，要跟着再对齐
		if a.secRevealAt.IsZero() {
			a.secRevealAt = c.Now()
		}
		slot.ScrollIntoView(ui.ScrollIntoViewOptions{Block: ui.ScrollStart})
		if c.Now().Sub(a.secRevealAt) > foldTransition.Duration+60*time.Millisecond {
			a.secReveal = ""
		} else {
			c.Invalidate()
		}
	}
	shift := a.secSort.offset(a.secOrder, g.sec.ID, 8) // 让位目标：窗口化时连平移后的位置一起算可见
	slot.Children(func() {
		col := ui.Column(c).Gap(6).Padding(0, 0, 4, 0).Radius(rr(8)).Key("sec-" + g.sec.ID)
		sortShift(&a.secSort, col, a.secOrder, g.sec.ID, 8, a.secJump)
		off := a.stickOffset(g.sec.ID, col.Bounds())
		if cut { // 收起后少掉的高度：按上一帧量到的块高（区头 20 + 底 4 之外的部分）；还没量到时按估算
			if h := col.Bounds().H; h > 0 {
				a.foldShift += max(h-24, 0)
			} else if body > 0 {
				a.foldShift += body
			}
		}
		col.Children(func() {
			if a.secSort.active == g.sec.ID { // 落点：虚线框标出松手后分组落在哪（内容已淡化）
				slotMark(c)
			}
			head := ui.Row(c).Height(20).Padding(0, 4, 0, 2).Gap(4).Radius(rr(6)).AlignItems(ui.Center).Key("sechead-" + g.sec.ID) // 稳定身份：落点虚线框插在前面时拖动源不能换人
			if a.headRename != g.sec.ID {
				head.Drag(secDrag{g.sec.ID}) // 同 Tauri：按住区头拖动 = 拿起整个分组
			}
			if head.Dragging() {
				a.secSort.begin(g.sec.ID)
				a.secSeen = true
				liftHead(c, head)
			}
			if off > 0 { // 同 Tauri SectionGroup sticky top-0：滚过组首后区头钉在视口顶，直到本组底部把它推走
				head.Translate(0, off)
			}
			_, over := ui.DragOver[noteDrag](head)
			kb := a.headOn() == g.sec.ID // 键盘停在这个组头上
			if over || kb {
				head.Background(stok(c).primary.Alpha(0.12))
			}
			if kb && a.kbReveal {
				a.kbReveal = false
				revealY(c, &a.noteScroll, top, 20, a.stick.view.H, 8)
			}
			if collapsed && !a.searching() && a.groupPeekHover(c, head, g, over || head.Dragging() || a.secSort.active != "" || a.headRename == g.sec.ID || a.secMenuOpen == g.sec.ID) && !over {
				head.Background(stok(c).primary.Alpha(0.1)) // 悬停 / 速览开着：分组头选中浅底
			}
			if a.dragHover(c, g.sec.ID, over, collapsed) {
				a.setSecShut(g.sec, false)
			}
			if d, ok := ui.Drop[noteDrag](head); ok {
				if d.quick {
					a.quickMoveOut(d.id, g.sec.ID, "")
				} else {
					a.moveNotesTo(a.dragNotes(d.id), g.sec.ID)
				}
			}
			head.ContextMenu(func(m *ui.Menu) { a.sectionHeadMenu(c, m, g) })
			a.sectionColorPopover(c, k, g.sec, head, "head")
			head.Children(func() {
				// 小文件夹 = 折叠开关（用户 2026-11-18：代替折叠箭头 + 分组色点）：分组色画在文件夹上，展开时文件夹打开
				b := ui.Box(c).Size(16, 16).Radius(rr(6)).Center().Role(ui.RoleButton).Label(map[bool]string{true: tr("展开分组"), false: tr("折叠分组")}[collapsed])
				folderCol := k.muted
				if g.sec.Color != "" {
					folderCol = hexColor(g.sec.Color)
				}
				b.Children(func() { foldFolder(c, collapsed && a.gp.sec != g.sec.ID, over, 14, folderCol) }) // 速览开着：文件夹打开、不放大，同点击展开（用户 2026-11-19）；拖卡片悬停仍放大提示可放入
				if b.Clicked() {
					a.clickSectionHead(g.sec)
				}
				a.sectionHeadName(c, k, g.sec)
				if g.sec.KeepAfterSend { // 文字小胶囊（原灰星与卡上「常用」的星撞了意思）
					tipOf(c, ui.Row(c).Height(15).Padding(0, 5).Radius(4).Background(k.track).AlignItems(ui.Center).Shrink(0).Children(func() {
						text(c, tr("发后保留"), 9.5, 13, 500, k.muted).SingleLine()
					}), tr("发送后不标完成，留在组里反复用"))
				}
				if g.sec.Blur {
					tipOf(c, licon(c, "eye-off", 10, k.muted), tr("默认模糊"))
				}
				for _, o := range sectionSorts {
					if o.icon != "" && g.sec.Sort == o.id {
						tipOf(c, licon(c, o.icon, 10, k.muted), tr("排序：")+tr(o.label))
					}
				}
				if g.sec.ID != store.SectionInbox && a.store.Settings().CaptureSection == g.sec.ID {
					tipOf(c, licon(c, "arrow-down-to-line", 10, k.muted), tr("捕获目标"))
				}
				ui.Box(c).Grow(1)
				if head.Hovered() || a.secMenuOpen == g.sec.ID { // 同 Tauri：悬停出「…」分组操作
					mb := ghostIconButton(c, k, "secmore-"+g.sec.ID, "ellipsis", tr("分组操作"), 18, 12, false, true)
					mb.Menu(func(m *ui.Menu) {
						a.secMenuOpen = g.sec.ID
						a.sectionHeadMenu(c, m, g)
					})
					if !mb.Hovered() && a.secMenuOpen == g.sec.ID {
						a.secMenuOpen = ""
					}
				}
				if g.sec.ID == store.SectionInbox && !collapsed { // 收件箱操作排在悬停按钮之后
					a.inboxHeadActions(c, k, g)
				}
				// 条数贴最右对齐（用户 2026-11-17）：各组数字一列对齐；等宽数字、最小宽度保证个位 / 两位数右缘齐
				// 只数没完成的（已完成在组底「已完成 N」里）；全做完了画 ✓
				if len(g.open) == 0 && len(g.done) > 0 {
					tipOf(c, ui.Row(c).MinWidth(18).Height(14).Justify(ui.End).AlignItems(ui.Center).Shrink(0).Key("sec-count").Children(func() { licon(c, "check", 11, k.muted) }), tr("都已完成"))
				} else {
					text(c, capCount(len(g.open)), 10.5, 14, 500, k.muted).Font(fontMono).TextAlign(ui.End).MinWidth(18).Shrink(0).Key("sec-count")
				}
			})
			if collapsed {
				return
			}
			if len(g.open) == 0 && len(g.done) == 0 {
				a.emptySection(c, k, g.sec, foldTr)
				return
			}
			// 吸顶时卡片滚到区头下沿即被裁掉（同 Tauri 卡片在吸顶栏下沿渐隐，不与标题叠印）：
			// 外层裁切窗随区头下移，内层反向平移保持卡片原位
			clip := ui.Box(c).Key("secclip-" + g.sec.ID).Transition(foldTr) // 展开 / 折叠：裁切窗放开 / 收起高度，里面的框跟着滑（foldSlide）
			if shift := off - 4; shift > 0 {
				clip.Translate(0, shift).ClipY()
			}
			clip.Children(func() {
				// 分组大边框（用户 2026-11-17 定）：一个分组一个框，行在框里；收件箱是唯一抬起（带阴影）的框
				// 分组颜色（用户 2026-11-17：融进框里）：框描边带一层分组色、悬停滑块用分组色（框顶渐变已去：操作条遮罩对不上色）；
				// 选中仍是主色（选中的含义全局统一）。无颜色的分组保持中性
				tint, tinted := sectionTint(g.sec)
				border := k.inputBorder
				if tinted {
					border = tint.Alpha(map[bool]float32{true: 0.42, false: 0.34}[k.dark])
				}
				body := ui.Column(c).Padding(secPad).Radius(rr(14)).Background(k.card).Border(1, border).Key("secbody-" + g.sec.ID).Transition(slideTr)
				if g.sec.ID == store.SectionInbox {
					elevated(body, k, true)
				}
				if shift := off - 4; shift > 0 {
					body.Translate(0, -shift)
				}
				body.Children(func() {
					if bw := body.Bounds().W; bw > 0 {
						a.listBodyW = bw // 卡片样式按它量正文折行
					}
					a.rowGlide(c, k, g.sec.ID, tint, tinted)
					y := top + 26 + secPad
					skip := float32(0)
					flush := func() {
						if skip > 0 {
							ui.Box(c).Height(skip).Key("gap-" + itoa(int(y))) // 占位：跳过的行（行间无缝）
							skip = 0
						}
					}
					rowY := float32(secPad)
					for i, n := range g.open {
						rh := a.noteRowH(c, n)
						if a.kbReveal && n.ID == a.focusID() {
							a.kbReveal = c.Now().Before(a.foldUntil)             // 分组还在展开：长够高之前每帧再对一次
							revealY(c, &a.noteScroll, y, rh, a.stick.view.H, 32) // 上面让出吸顶的组头
						}
						a.rowFirst, a.rowSec, a.rowY = i == 0, g.sec.ID, rowY
						a.rowInView = height < 0 || a.visView.has(y, rh) || a.visView.has(y+shift, rh)
						if height >= 0 && !a.vis.has(y, rh) && !a.vis.has(y+shift, rh) && !a.chosen.Has(n.ID) && n.ID != a.rowDragLast {
							skip += rh
							a.rowPrevLit = false
						} else {
							flush()
							a.noteCard(c, k, n)
						}
						y += rh
						rowY += rh
					}
					flush()
					if len(g.done) > 0 {
						a.doneRow(c, k, g)
					}
				})
			})
		})
	})
	if height < 0 { // 高度不可预知：之后的分组全部真实构建，避免占位算错漏卡
		a.vis = visWindow{top: -1e9, bottom: 1e9}
		return 0
	}
	return height
}

func (a *app) doneRow(c *ui.Context, k tokens, g noteGroup) {
	open := a.doneShown(g)
	r := ui.Row(c).Height(18).Padding(2, 4).Gap(4).AlignItems(ui.Center).Key("done-" + g.sec.ID).Transition(rowFollow) // 上面的行增删时跟着平移
	r.Children(func() {
		foldChevronSized(c, !open, 10, k.muted)
		text(c, tr("已完成 ")+capCount(len(g.done)), 10, 14, 400, k.muted)
	})
	if r.Clicked() {
		if a.searching() {
			a.setSearchFold(open, doneFoldKey(g.sec.ID))
		} else {
			a.doneOpen[g.sec.ID] = !open
		}
	}
	if open {
		ui.Column(c).Gap(4).Key("done-body-" + g.sec.ID).Transition(foldTransition).Children(func() {
			for _, n := range g.done {
				a.rowInView = true
				a.noteCard(c, k, n)
			}
		})
	}
}

// cardTitle 同 Tauri NoteCard typeLabel：图片 ×n / 图文 ×n / 链接 / 代码语言 / 文本。
func cardTitle(n store.Note) string {
	imgs := len(n.MediaFiles())
	switch {
	case n.Kind == "image" && imgs > 1:
		return fmt.Sprintf(tr("图片 ×%d"), imgs)
	case n.Kind == "image":
		return tr("图片")
	case imgs > 0:
		return fmt.Sprintf(tr("图文 ×%d"), imgs+1)
	case n.Kind == "link":
		return trAs("链接", "Link")
	case isCode(n):
		return tr(codehl.Label(n.CodeLang))
	}
	return tr("文本")
}

// isCode：代码卡（同 Tauri 以 codeLang 判定；旧数据 kind=code 也算）。
func isCode(n store.Note) bool { return n.CodeLang != "" || n.Kind == "code" }

func (a *app) noteCard(c *ui.Context, k tokens, n store.Note) {
	idx, ok := a.noteIdx[n.ID]
	if !ok {
		idx = -1
	}
	focused := idx >= 0 && idx == a.selected && a.focusList && a.kbFocus // 只有键盘移来的焦点才常显操作钮；鼠标点选后移走即隐藏
	checked := a.chosen.Has(n.ID)
	compact := a.store.Settings().CardDensity == "compact"
	// 竖版笔记页（用户 2026-11-17 定）：分组是一个大边框，里面一行一条，不再是带彩色通栏的独立卡片；
	// 通栏样式只留在横版（hbar.go）。点一行 = 在框里选中（主色浅底），悬停浅底 + 操作钮，键盘焦点同悬停。
	first := a.rowFirst
	a.rowFirst = false
	sec, rowY := a.rowSec, a.rowY
	a.rowSec = ""
	var lay cardLayout
	rowH := a.cardHeight()
	if !compact {
		lay = a.cardLayoutOf(c, n)
		rowH = lay.h
	}
	if a.rowDragLast == n.ID {
		rowH = dragRowH
	}
	box := ui.Row(c).Radius(rr(9)).AlignItems(ui.Center).Key(n.ID).Transition(a.rowTransition("notes", n.ID))
	a.noteRowRect(c, n.ID, box)
	if box.Dragging() || a.rowDragLast == n.ID || (a.rowSettle == n.ID && dragNow().Before(a.rowSettleUntil)) {
		box.Height(box.AnimateTo("h", rowH, springControl)) // 拖起 / 放下时行高弹簧收放，下面的行跟着平滑让位
	} else {
		box.Height(rowH) // 平时不挂动画（常驻的高度动画会让行一直处在动画态）
	}
	hovered := box.Hovered()
	a.bandHover(n.ID, hovered)
	p := stok(c).primary
	// 行底：平常透明（分组的滑动浅底从下面透上来），选中为主色浅底。遮罩色按「卡片底 + 浅底」合成，与看到的颜色一致
	base := k.card
	if checked {
		base = p.Mix(k.card, 0.88)
	}
	base = box.AnimateColor("row-bg", base, tweenTw)
	if checked {
		box.Background(base)
	}
	box.AnimatePose(ui.Pose{Scale: pressScale(box.Pressed(), 0.985)}, tweenControl)
	dragging := box.Dragging()
	if dragging { // 拖起：原位淡出；跟手副本（框架按本元素画）带卡片底 + 细边 + 浮起阴影（同原型 .ghost / .lifting）
		if a.dockFor != n.ID {
			a.dockFor, a.dockPage = n.ID, 0
		}
		a.rowDragID = n.ID
		box.Background(ui.RGBA(0, 0, 0, 0)).Opacity(0.4).Cursor(ui.CursorGrabbing) // 行本身透明（选中底也去掉）：跟手副本只剩一行小卡（dragMini）
	} else if hovered && !n.Done && a.page == pageNotes {
		box.Cursor(ui.CursorGrab)
	}
	box.ContextMenu(func(m *ui.Menu) {
		if idx >= 0 {
			a.selected = idx
		}
		a.cardMenu(c, m, idx, n)
	})
	// 拖拽排序（同 Tauri dnd-kit）：拖起一行，放到另一行上 = 插到它前面（可跨分组）；放到分组头 / 侧栏分组 = 移入该组
	// 整行是一个拖动源（用户 2026-11-18：正文 / 缩略图不再是另一种「拖到其他应用」的拖动，免得和排序、换组、设常用互相干扰）：
	// 在面板里松手 = 排序 / 移到分组 / 设为常用，拖出窗口到别的应用松手 = 放下原文或原图（rowDragOut）。
	unified := a.titleEditID != n.ID && a.tagEditID != n.ID && !n.Done // 同 Tauri useSortable({disabled: note.done})
	if unified {
		a.rowDragOut(box, k, n)
		box.Drag(noteDrag{id: n.ID})
	}
	if a.page == pageNotes && !dragging && a.titleEditID != n.ID && a.tagEditID != n.ID { // 停留 / 键盘选中弹侧边速览（同剪贴页，clip_peek.go）
		a.clipPeekHover(c, box, n, hovered && a.gp.sec == "", false)
		a.clipPeekFocus(c, box, n, focused)
	}
	dropOver := false
	sortable := !a.autoSorted(n.Section)
	if d, ok := ui.DragOver[noteDrag](box); ok && sortable && d.id != n.ID {
		dropOver = true
	}
	if d, ok := ui.Drop[noteDrag](box); ok {
		switch {
		case d.quick: // 常用方块拖回列表：取消常用，落到这一行前面（自动排序的组 / 落在自己那一行上只取消常用）
			before := n.ID
			if !sortable || d.id == n.ID {
				before = ""
			}
			a.quickMoveOut(d.id, n.Section, before)
		case sortable && d.id != n.ID:
			for _, x := range a.dragNotes(d.id) { // 多选整组按顺序插到它前面
				if x.ID != n.ID {
					_ = a.store.MoveNoteBefore(x.ID, n.ID)
				}
			}
		}
	}
	box.Children(func() {
		rowUnified, rowUnifiedHover = unified, hovered
		defer func() { rowUnified = false }()
		if dragging { // 拖动中：整行内容换成一行小卡（用户 2026-11-17：整张卡跟手会挡住分组坞）
			a.dragMini(c, k, n, box.Bounds().W)
			return
		}
		if dropOver {
			ui.Box(c).Absolute().Top(-1).Left(6).Right(6).Height(2).Radius(1).Background(p).PassThrough()
		}
		if compact {
			a.compactCard(c, k, n, hovered || focused, a.compactHover(c, box, n))
			a.cardOverlays(c, k, n, false, true)
			if a.pickNo(n.ID) == 0 { // 多选时这一格是序号：按着 ⌘ 点选正要看它
				a.quickBadge(c, k, idx, 12)
			}
			a.cardGrip(c, k, n, 9)
			a.rowShield(c, box, n.ID)
			return
		}
		active := hovered || focused
		if active && sec != "" && !checked {
			a.glideNext = rowGlideAt{sec: sec, y: rowY, h: rowH}
		}
		if first {
			a.rowPrevLit = false
		}
		sepOn := !first && !a.rowPrevLit && !active && !checked
		a.rowPrevLit = active || checked
		if !first { // 行间细分隔线：对齐内容左缘到右边距（同剪贴物件行），上下有底色的行淡出
			sep := ui.Box(c).Absolute().Top(0).Left(listPadX).Right(listPadX).Height(1).Background(k.fg.Alpha(0.06)).PassThrough().Key("row-sep")
			sep.Opacity(sep.AnimateTo("op", map[bool]float32{true: 1}[sepOn], tweenTw))
		}
		a.cardRow(c, k, n, lay, active)
		firstMid := cardPadY + lay.firstLineH()/2 // 首行中线：快捷键角标、拖动把手对齐它
		if active && !dragging {
			a.rowToolbar(c, k, n, cardPadY-3+a.bandLift(n.ID, false)) // 挂在行底元数据行右端（同剪贴物件行 objectActs）；状态带出现时上移让位
		}
		if hovered && !dragging && !n.Done && a.page == pageNotes && a.query == "" { // 悬停露出拖动把手：这一行可以拖
			ui.Box(c).Absolute().Left(1).Top(firstMid-8).Size(10, 16).Center().PassThrough().Key("row-grip").
				Transition(ui.ElementTransition{Animation: &tweenTw, Enter: &ui.Motion{X: 3}, Exit: &ui.Motion{X: 3}}).
				Children(func() { licon(c, "grip-vertical", 10.5, k.muted.Alpha(0.55)) })
		}
		a.cardOverlays(c, k, n, false, false) // 舒适行：投递状态带带文字胶囊（发送中… / 回执 + 撤销）
		a.quickBadge(c, k, idx, firstMid-8)
		a.cardGrip(c, k, n, firstMid-11)
		a.rowShield(c, box, n.ID)
	})
	clk, dbl, mods := cardPressed(box, n.ID) // 已完成行的正文仍是拖出源，点在正文上也算点卡片
	if clk && !(mods&ui.Shift != 0 && a.rangeSelect(n.ID)) {
		a.cardClick(n.ID, idx, mods)
	}
	if dbl && idx >= 0 {
		a.cardDoubleClick(n, idx, false)
	}
}

type rowGlideAt struct {
	sec  string
	y, h float32
}

// rowGlide：分组里唯一的一块悬停浅底，跟着指针在行间弹簧滑动（不是每行各自闪现）；移出分组时原地淡出。
// sectionTint：分组颜色（未设色返回 false）。
func sectionTint(s store.Section) (ui.Color, bool) {
	if s.Color == "" {
		return ui.Color{}, false
	}
	return hexColor(s.Color), true
}

func (a *app) rowGlide(c *ui.Context, k tokens, sec string, tint ui.Color, tinted bool) {
	on := a.glideHov.sec == sec
	bg := k.fg.Alpha(0.05)
	if tinted {
		bg = tint.Alpha(map[bool]float32{true: 0.16, false: 0.09}[k.dark])
	}
	a.glideBg = bg
	b := ui.Box(c).Absolute().Left(secPad).Right(secPad).Radius(rr(9)).Background(bg).PassThrough().Key("glide-" + sec)
	if on {
		a.rowGlideLast[sec] = a.glideHov
	}
	last := a.rowGlideLast[sec]
	b.Top(b.AnimateTo("y", last.y, springControl)).Height(b.AnimateTo("h", max(last.h, 1), springControl)) // 卡片行高不一：高度也跟着弹
	b.Opacity(b.AnimateTo("op", map[bool]float32{true: 1}[on], tweenTw))
}

const (
	listRowH = 52 // 竖版舒适密度行高：8 + 标题行 18 + 次行 18 + 8
	listPadX = 12
	listIcon = 14 // 行首来源图标，与剪贴物件行行底的图标同尺寸（用户 2026-12-01：两页统一，原 18 偏大）
	listGap  = 10
)

// rowToolbar：悬停 / 键盘焦点时挂在底部元数据行右端的操作条（与剪贴页 objectActs 一致）：
// 浮起的胶囊，从右侧 6pt 处滑入淡显。
func (a *app) rowToolbar(c *ui.Context, k tokens, n store.Note, bottom float32) {
	in := ui.ElementTransition{Animation: &springControl, Enter: &ui.Motion{X: 6}, Exit: &ui.Motion{X: 4}}
	bar := ui.Row(c).Absolute().Right(8).Bottom(bottom).Height(24).Padding(0, 2).Radius(rr(8)).AlignItems(ui.Center).Key("row-tools").Transition(in)
	if !floatEdge(bar, k) {
		bar.Background(k.card).Border(1, k.inputBorder).Shadow(0, 1, 2, 0, k.floatShadowA).Shadow(0, 6, 14, -6, k.floatShadowB)
	}
	bar.Children(func() {
		a.noteActions(c, k, n, func(key, icon, tip string, danger bool) ui.Element {
			return ghostIconButton(c, k, key, icon, tip, 22, 12, danger, true)
		})
	})
}

// cardClick 同 Tauri NoteCard onClick：⌘ 累加 / 移出多选；单击唯一已选的那张取消；其余单选（卡面出选中柔光）。
// 双击发送的第一击会把多选塌成单选，先留档给 cardDoubleClick 找回整组。
func (a *app) cardClick(id string, idx int, mods ui.Modifiers) {
	a.anchorID = id
	if a.chosen.Len() >= 2 && a.chosen.Has(id) {
		a.multiStash = a.multiStash[:0]
		for _, note := range a.chosenNotes() {
			a.multiStash = append(a.multiStash, note.ID)
		}
		a.multiStashAt = time.Now()
	}
	switch {
	case mods&ui.Cmd != 0:
		if a.chosen.Has(id) {
			a.chosen.Remove(id)
		} else {
			a.chosen.Add(id)
		}
	case a.chosen.Len() == 1 && a.chosen.Has(id):
		a.chosen.Clear()
	default:
		a.chosen.Clear()
		a.chosen.Add(id)
	}
	if idx >= 0 {
		a.selected, a.focusList, a.kbFocus = idx, true, false
	}
}

// cardDoubleClick 同 Tauri：双击直发该卡；双击落在刚才的多选集合里则整组发送。
// 剪贴卡在详情窗开着时追加进那张卡（编辑中进草稿，光标落末尾；含图片），见 sendFromList。
func (a *app) cardDoubleClick(n store.Note, idx int, clip bool) {
	a.selected = idx
	stash := a.multiStash
	a.multiStash = nil
	if len(stash) >= 2 && time.Since(a.multiStashAt) < 600*time.Millisecond && slices.Contains(stash, n.ID) {
		// 第一击快照与批量发送用同一顺序（点选的先后，清单里排过就按排好的）
		group := make([]store.Note, 0, len(stash))
		for _, id := range stash {
			n, ok := a.store.Note(id)
			if !ok {
				a.showHUD("warn", tr("预检期间卡片被改过，未发送，请重新发送"))
				return
			}
			group = append(group, n)
		}
		a.chosen.Clear()
		a.sendFromList(group)
		return
	}
	a.chosen.Clear()
	a.sendFromList([]store.Note{n})
}

// elevated 按 on 在 150ms 内淡入 / 淡出 elevation-2（贴身影 + 环境影 + 顶缘高光）。
func elevated(e ui.Element, k tokens, on bool) {
	pick := func(key string, col ui.Color) ui.Color {
		if !on {
			col = col.Alpha(0)
		}
		return e.AnimateColor(key, col, tweenTw)
	}
	if k.th.Elevation(e, pick) { // 主题自己的抬升画法
		return
	}
	shadeVia(e, k, shadeLift, pick).InsetShadow(0, 1, 0, 0, pick("e2i", k.floatInset))
}

// cardOverlays 画卡面之上的选中柔光（.list-selection-glow）与捕获闪烁（flash-highlight：琥珀 30% → 透明，1800ms ease-out）。
func (a *app) cardOverlays(c *ui.Context, k tokens, n store.Note, checked, compact bool) {
	a.deliveryBandOverlay(c, k, n.ID, compact)
	r := k.th.CardRadius(10)
	if checked {
		glow := float32(24)
		if compact {
			glow = 8
		}
		selectionGlow(c, k, r, glow)
	}
	if n.ID != a.flashID {
		return
	}
	if a.flashAt.IsZero() {
		a.flashAt = c.Now()
	}
	t := float32(c.Now().Sub(a.flashAt)) / float32(flashDur)
	if t >= 1 {
		a.flashID = ""
		return
	}
	amber := oklch(0.72, 0.15, 60, 0.3)
	op := 1 - easeMOut(t)
	if reduceMotion(c) { // 减弱动效：静态 22% 琥珀底，同样 1.8s 后撤掉
		amber, op = oklch(0.72, 0.15, 60, 0.22), 1
	}
	c.AnimationFrame()
	ui.Box(c).Absolute().Top(0).Left(0).Right(0).Bottom(0).Radius(r).Background(amber).Opacity(op).PassThrough()
}

const flashDur = 1800 * time.Millisecond

// compactText：紧凑行的文字——标题（命名过的卡；没起标题的长文第一句当标题，只显示）与摊平成一行的正文。
// 模糊的不给正文；图片是真实备注，否则「图片 ×N」（同 Tauri imageListLabel）；网页有标题时用网页标题。紧凑行与分组速览弹框的行共用。
func compactText(n store.Note) (title, line string) {
	if n.Blur {
		return shownTitle(n), ""
	}
	line = strings.Join(strings.Fields(previewCap(n.Text)), " ")
	title = strings.TrimSpace(n.Title)
	if t, rest, ok := autoTitle(n); ok {
		title, line = t, strings.Join(strings.Fields(rest), " ")
	}
	switch {
	case n.Kind == "image":
		line = cardTitle(n)
		if s := strings.TrimSpace(imageNoteText(n)); s != "" && !store.IsImagePlaceholder(s) {
			line = s
		}
	case n.Kind == "link" && n.LinkTitle != "":
		line = n.LinkTitle
	}
	return title, line
}

// compactCard 是紧凑密度的单行卡（Tauri cardDensity=compact：40 高，左侧拖拽把手，单行省略，悬停操作钮垂直居中）。
func (a *app) compactCard(c *ui.Context, k tokens, n store.Note, hovered, active bool) {
	// 行首：平时是来源 / 类型小图标，悬停可拖时换成拖动把手（用户 2026-12-04 G3：一列把手连成竖纹比内容还显眼）。
	// 只是画法，拖动源是整行（不另设命中区）
	grip := hovered && !n.Done && a.page == pageNotes && a.query == "" && a.pickNo(n.ID) == 0 // 多选时这一格是序号
	ui.Box(c).Size(18, 18).Margin(0, 0, 0, 4).Center().Shrink(0).PassThrough().Children(func() {
		if grip {
			licon(c, "grip-vertical", 14, k.muted.Alpha(0.7))
			return
		}
		a.rankOrIcon(c, k, n, listIcon) // 来源图标与其他列表同尺寸（用户 2026-12-01 统一）
	})
	ui.Row(c).Grow(1).Basis(0).Padding(0, 8).Gap(6).AlignItems(ui.Center).Children(func() {
		title, line := compactText(n)
		q := a.marksFor(n)
		if a.searching() && !n.Blur && !hasHit(title, q) && !hasHit(runesPrefix(line, 24), q) { // 一行放不下命中处
			line = cmpOr(searchSnippet(n.Text, q, 6, 60), line)
		}
		log := a.isLog(n)
		files := n.MediaFiles()
		if len(files) > 0 && !n.Blur { // 带图行：首图 24pt 缩略
			if img := a.thumb(files[0]); img != nil {
				iw, ih := ui.ImageSize(img)
				ui.Image(c, img).Size(min(24*iw/max(ih, 1), 40), 24).Radius(4)
			}
		}
		if n.Blur {
			licon(c, "eye-closed", 13, k.muted).Shrink(0)
		}
		if n.Kind == "link" && !n.Blur && a.appIcon(n.BundleID) != nil { // 没有来源图标时站标已在行首
			a.linkFavicon(c, n, 16)
		}
		if a.rowInlineInput(c, k, n, 11) { // 改名 / 新标签：输入框占住整行，不出操作钮
			hovered = false
			return
		}
		r := a.store.Settings().ListScale()                // 列表字号：主文字放大（行高 40 放得下 16 号）
		a.marqueeLine(c, n.ID, active, func() ui.Element { // 悬停行文字溢出时跑马灯（同 Tauri MarqueeLine）
			switch {
			case n.Blur:
				return doneText(text(c, title, lsz(r, 11), lsz(r, 16), 500, k.muted), k, n)
			case title != "": // 同 Tauri CompactRow：命名过的卡「标题 — 摘要」，摘要淡色
				spans := hitSpans(k, splitHighlight(title, q), k.fg)
				for i := range spans {
					spans[i].Weight = 500
				}
				if line != "" {
					spans = append(append(spans, ui.Span{Text: " — ", Color: k.muted}), hitSpans(k, splitHighlight(line, q), k.muted)...)
				}
				return doneText(ui.RichText(c, spans...).Font(fontSans).FontSize(lsz(r, 11)).FixedLineHeight(lsz(r, 16)), k, n)
			case isCode(n) || log:
				return doneText(highlightText(c, k, line, q, lsz(r, 10.5), lsz(r, 15), k.fg).Font(fontMono), k, n)
			}
			return doneText(highlightText(c, k, line, q, lsz(r, 11), lsz(r, 16), k.fg), k, n)
		})
		if !hovered { // 尾部元数据，悬停让位给操作钮
			a.inboxSugChip(c, k, n) // 收件箱：建议分组
			switch {
			case log:
				logChip(c, k)
			case isCode(n) && !n.Blur:
				text(c, trn("%d 行", codeLines(n)), 10, 14, 400, k.muted).Shrink(0)
			}
			if n.Kept {
				a.keptMark(c, k, n)
			}
			if n.Provenance != nil {
				tipOf(c, licon(c, "link-2", 12, stok(c).primary).Shrink(0), tr("来自发送结果"))
			}
			if n.Kind != "image" && len(files) > 0 { // 同 Tauri CompactRow「N图」
				text(c, trn("%d图", len(files)), 10, 14, 400, k.muted).Shrink(0)
			}
		}
	})
	if hovered {
		a.cardActionsAt(c, k, n, 9)
	}
}

// cardActions 是悬停时出现在卡片右下角的浮动操作钮组（22×22，间距 2）。
func (a *app) cardActions(c *ui.Context, k tokens, n store.Note) {
	a.cardActionsAt(c, k, n, 4+a.bandLift(n.ID, false))
}

func (a *app) cardActionsAt(c *ui.Context, k tokens, n store.Note, bottom float32) {
	right := float32(8)
	if bottom == 9 { // 紧凑行：垂直居中
		right = 4
	}
	fade := ui.ElementTransition{Duration: 100 * time.Millisecond, Ease: easeTw, Enter: &ui.Motion{}, Exit: &ui.Motion{}} // reveal="hover-focus"：opacity 100ms
	ui.Row(c).Absolute().Right(right).Bottom(bottom).Gap(2).Key("acts").Transition(fade).Children(func() {
		a.noteActions(c, k, n, func(key, icon, tip string, danger bool) ui.Element {
			return floatIconButton(c, k, key, icon, tip, danger, false)
		})
	})
}

// noteActions：卡片 / 行的操作钮（同 Tauri 顺序：发送 · 复制 · [恢复化名] · 预览 / 打开页面 · 编辑 · 模糊 · 删除），mk 决定按钮外观。
func (a *app) noteActions(c *ui.Context, k tokens, n store.Note, mk func(key, icon, tip string, danger bool) ui.Element) {
	{
		link := noteLink(n)
		alias := a.aliasCount(n) > 0
		// 同 Tauri 顺序：发送 · 复制 · [恢复化名] · 预览 / 打开页面 · 编辑 · 模糊 · 删除（复制同剪贴页工具条，用户 2026-12-12 加）
		for _, act := range []struct{ icon, tip string }{
			{"send", "发送到对话（双击卡片同效）"}, {"copy", "复制原文（不脱敏）"}, {"venetian-mask", "恢复化名"}, {"blend", "在融合里打开（Space）"}, {"expand", "预览（Space）"}, {"pencil", "编辑"}, {"eye-off", "模糊内容"}, {"trash-2", "删除"},
		} {
			if act.icon == "venetian-mask" && !alias || act.icon == "copy" && a.hbar() { // 横栏卡片窄（162）：再多一钮会溢出卡片，复制只放竖版列表
				continue
			}
			// 融合开着：预览那一格换成「在融合里打开」（预览本来也停进融合，换个图标说清楚）；链接卡的「打开页面」留着，另加一格
			if act.icon == "blend" && (a.fuse == nil || link != "" && a.hbar()) || act.icon == "expand" && a.fuse != nil && link == "" {
				continue
			}
			if act.icon == "blend" && link != "" {
				act.tip = "在融合里打开"
			}
			if act.icon == "expand" && link != "" { // 同 Tauri openPreview：链接卡打开网页
				act.icon, act.tip = "external-link", "打开页面（Space）"
			}
			if act.icon == "pencil" && n.Kind == "image" {
				act.tip = "添加文字备注"
				if imageNoteText(n) != "" {
					act.tip = "编辑文字备注"
				}
			}
			if act.icon == "eye-off" && n.Blur {
				act.icon, act.tip = "eye", "取消模糊"
			}
			glyph, tip := act.icon, tr(act.tip)
			if act.icon == "copy" {
				glyph, tip = copyIcon(c, copyKey(n.ID), glyph), copyLabel(c, copyKey(n.ID), tip)
			}
			b := mk("na-"+act.icon, glyph, tip, act.icon == "trash-2")
			if b.Clicked() {
				switch act.icon {
				case "send": // 同 Tauri sendSelfOrChecked：在多选里就发整组
					a.sendFromList(a.clipMoveTargets(n))
				case "copy":
					copyBy(c, copyKey(n.ID), func() { a.copyNote(n) })
				case "venetian-mask":
					a.restoreCardAliases(n)
				case "blend":
					a.onMain(func() { a.openInFusion(n) })
				case "expand":
					a.openDetail(n)
				case "external-link":
					_ = exec.Command("/usr/bin/open", link).Start()
				case "pencil":
					a.editInDetail(n)
				case "eye-off", "eye":
					a.toggleBlur(n)
				case "trash-2":
					a.deleteSelfOrChosen(n)
				}
			}
		}
	}
}

// codeText：卡面代码着色（同 Tauri 卡面 highlightCode，只算可见头部 600 字节）。
// codeText：代码卡卡面着色；搜索时让位给命中高亮（同 Tauri note.codeLang && !query），完成态弱化。
func (a *app) codeText(c *ui.Context, k tokens, n store.Note, l cardLayout) {
	if a.query != "" || n.CodeLang == "" { // 报错卡（不是代码）同样等宽、不着色
		body := n.Text
		if l.found {
			body = l.body
		}
		doneText(highlightText(c, k, body, a.marksFor(n), lsz(l.r, 11), l.lineH, k.fg).Font(fontMono).Wrap().MaxLines(l.lines), k, n)
		return
	}
	doneText(ui.RichText(c, codeSpans(k, n.Text, n.CodeLang, 600)...).Font(fontMono).FontSize(lsz(l.r, 11)).FixedLineHeight(l.lineH).Wrap().MaxLines(l.lines), k, n)
}

func codeSpans(k tokens, src, lang string, limit int) []ui.Span {
	if limit > 0 && len(src) > limit {
		cut := limit
		for cut > 0 && !utf8.RuneStart(src[cut]) {
			cut--
		}
		src = src[:cut]
	}
	toks := codehl.Highlight(src, lang)
	spans := make([]ui.Span, len(toks))
	for i, t := range toks {
		spans[i] = ui.Span{Text: t.Text, Color: k.codeColor(t.Kind)}
	}
	return spans
}

func (k tokens) codeColor(kind codehl.Kind) ui.Color {
	switch kind {
	case codehl.Keyword:
		return k.codeKeyword
	case codehl.String:
		return k.codeString
	case codehl.Number:
		return k.codeNumber
	case codehl.Comment:
		return k.muted
	}
	return k.fg
}

func (a *app) hintsRow(c *ui.Context, k tokens) {
	ui.Row(c).Height(20).Margin(0, 12).Gap(10).AlignItems(ui.Center).Children(func() { a.hintItems(c, k) })
}

func (a *app) hintItems(c *ui.Context, k tokens) {
	ui.Row(c).Grow(1).Basis(0).Height(14).GapX(10).Wrap().Clip().AlignItems(ui.Center).Children(func() { // 放不下的提示整条换到第二行裁掉，不折行、不露半截
		for _, h := range a.keyHints() {
			ui.Row(c).Shrink(0).Height(14).Gap(4).AlignItems(ui.Center).Children(func() {
				text(c, h[0], 10, 14, 400, k.muted).SingleLine().Opacity(0.7)
				text(c, h[1], 10, 14, 400, k.muted).SingleLine()
			})
		}
	})
}

// composerShown：笔记页才有输入区；勾选着卡、又没在写东西时收起，把位置让给批量条。
func (a *app) composerShown() bool {
	if a.page != pageNotes || a.noteSub != subNotes {
		a.draftFocused = false
		return false
	}
	if a.draftFocused || a.chosen.Len() == 0 {
		a.draftShow = false
	}
	hide := a.chosen.Len() > 0 && strings.TrimSpace(a.draft) == "" && len(a.draftImgs) == 0 && !a.draftFocused && !a.draftShow
	if hide != a.composerWas {
		a.composerWas, a.composerFlip = hide, true
	}
	return !hide
}

// composerMotion：为勾选让位 / 回来时上下滑动，时长同批量条；换页时照旧直接出现。
func (a *app) composerMotion(c *ui.Context) ui.ElementTransition {
	t := ui.ElementTransition{Duration: 160 * time.Millisecond, Ease: easeStandard, Exit: &ui.Motion{Y: 8}}
	if a.composerFlip {
		a.composerFlip = false
		t.Enter = &ui.Motion{Y: 8}
	}
	return t
}

func (a *app) composerBar(c *ui.Context, k tokens) {
	// 同 Tauri PillInput multiline：输入框随行数长高（最少 42，正文最多 6 行再内部滚动），两侧控件贴底对齐。
	// 之前外层定死 60、框定死 42，第 3 行起文字溢出到面板外。
	ui.Column(c).Shrink(0).Padding(6, 12, 12, 12).Key("composer").Transition(a.composerMotion(c)).Children(func() {
		box := ui.Row(c).MinHeight(42).Padding(8, 10).Gap(6).Radius(rr(14)).Background(k.track).Border(1, k.inputBorder).
			InsetShadow(0, 1, 2, 0, k.insetShadow).AlignItems(ui.End)
		box.Children(func() { a.composerRow(c, k) })
		if files := box.DroppedFiles(); len(files) > 0 { // 拖入图片文件：暂存为草稿图（同 Tauri 输入框拖入）
			a.addDraftImages(a.importImagePaths(files), tr("没有可导入的图片"))
		}
		if box.FileDragOver() {
			box.Border(1, c.Theme().Accent)
		}
	})
}

// composerRow 是输入区内容：分组选择 · 多行输入 · 处理草稿 · 转大窗编辑。
func (a *app) composerRow(c *ui.Context, k tokens) {
	ui.Row(c).Grow(1).Gap(6).AlignItems(ui.End).Children(func() {
		pick := ui.Row(c).Height(24).Padding(0, 6).Gap(4).Radius(rr(8)).AlignItems(ui.Center)
		pc := hoverLink(pick, k)
		pick.Children(func() {
			licon(c, "folder-input", 12, pc)
			text(c, sectionName(a.composerSection()), 11, 16, 400, pc)
			licon(c, "chevron-up", 10, pc)
		})
		pick.Menu(func(m *ui.Menu) {
			for _, s := range a.store.Sections() {
				if s.ID != store.SectionClipboard && m.Item(sectionName(s)).Radio(s.ID == a.section).Chosen() {
					a.section = s.ID
					a.saveDraftState()
				}
			}
		})
		a.draftImageChips(c, k)
		in := ui.TextAreaBase(c, &a.draft).Bind(&a.draftIn).Grow(1).Basis(0).Margin(2, 0).Lines(1, 6).Font(fontSans).FontSize(13).FixedLineHeight(19.5).
			TextColor(k.fg).PlaceholderColor(k.muted).Placeholder(tr("添加笔记或提示词…")).
			OnPaste(a.pasteIntoDraft).
			OnTextKey(func(key ui.TextKey) bool {
				if key.Key == ui.KeyEnter && key.Mods == 0 {
					a.draft = key.Text()
					a.addDraft()
					key.SetText(a.draft)
					return true
				}
				return false
			})
		a.draftFocused = in.Focused()
		if strings.TrimSpace(a.draft) != "" { // 处理当前草稿（同 Tauri DraftInput 魔棒菜单）
			w := tipOf(c, ui.Box(c).Size(22, 22).Radius(rr(8)).Center(), tr("处理新增草稿")).Role(ui.RoleButton).Label(tr("处理新增草稿"))
			if w.Hovered() {
				w.Background(k.track)
			}
			w.Children(func() { licon(c, "wand-sparkles", 14, k.muted) })
			w.Menu(func(m *ui.Menu) {
				m.Item(tr("处理当前草稿")).Disabled(true)
				for i, op := range textOps {
					if m.Item(tr(op.label)).Chosen() {
						a.applyDraftOp(i)
					}
				}
			})
		}
		if a.iconButton(c, k, "arrow-up-right", 22, 14, tr("转大窗编辑")) { // 同 Tauri：↵ 入队，↗ 把草稿带去详情窗写
			a.expandDraft()
		}
	})
}

func (a *app) composerSection() store.Section {
	for _, s := range a.store.Sections() {
		if s.ID == a.section && s.ID != store.SectionClipboard {
			return s
		}
	}
	return store.Section{ID: store.SectionInbox}
}

// keyHints 按 Tauri keyHintsFor（src/lib/commandItems.ts）的优先级挑提示：编辑 → 搜索 → 任务页 → 秘文 → 多选 → 键盘焦点 → 默认。
func (a *app) keyHints() [][2]string {
	_, focused := a.current()
	switch {
	case a.titleEditID != "" || a.tagEditID != "" || a.taskSecRename != "": // 行内改名 / 标签输入
		return [][2]string{{"⏎", tr("保存")}, {"Esc", tr("取消")}}
	case a.page == pageTasks && a.taskOpen != "":
		return [][2]string{{"Esc", tr("收起")}, {"⌘⌫", tr("删除")}, {"⌘K", tr("命令")}}
	case a.searchOpen && a.page != pageTasks && (a.page == pageClip || a.noteSub == subNotes):
		return [][2]string{{"Esc", tr("关闭搜索")}, {"↑↓", tr("选一条")}, {"⌘⏎", tr("发送")}}
	case a.searchOpen:
		return [][2]string{{"Esc", tr("关闭搜索")}}
	case a.page == pageTasks:
		if h := a.taskHints(); h != nil {
			return h
		}
		return [][2]string{{tr("长按 ⌥ Option"), tr("快捷键")}}
	case a.page == pageNotes && a.noteSub != subNotes:
		return [][2]string{{tr("长按 ⌥ Option"), tr("快捷键")}}
	case a.chosen.Len() > 1: // 多选：合并只对 ≥ 2 张有意义
		hints := [][2]string{{"⌘⏎", fmt.Sprintf(tr("发送 %d 张"), a.chosen.Len())}, {"⌘M", tr("合并")}, {"⌘C", tr("复制为列表")}, {"Esc", tr("取消勾选")}}
		if a.page == pageNotes && a.focusList && focused { // d 作用于全部勾选的；合并在批量条上有按钮，让它的位置
			hints[1] = [2]string{"d", fmt.Sprintf(tr("完成 %d 张"), a.chosen.Len())}
		}
		return hints
	case a.chosen.Len() > 0:
		return [][2]string{{"⌘⏎", fmt.Sprintf(tr("发送 %d 张"), a.chosen.Len())}, {"⌘C", tr("复制为列表")}, {"Esc", tr("取消勾选")}, {"⌘K", tr("命令")}}
	case a.headOn() != "":
		return [][2]string{{"→", tr("展开")}, {"←", tr("收起")}, {"↑↓", tr("移动焦点")}}
	case focused && a.focusList:
		hints := [][2]string{{"⌘⏎", tr("发送")}, {"Space", tr("预览")}, {"⏎", tr("编辑")}, {"x", tr("勾选")}, {"d", tr("完成")}}
		if a.page == pageClip { // 剪贴条目没有「已完成」
			hints[4] = [2]string{"⌥⏎", tr("粘贴为…")}
		}
		if !a.kbFocus { // 鼠标点过的那条移开后没有高亮，⌘⏎ 不发它
			hints = hints[1:]
		}
		return hints
	}
	return [][2]string{{tr("长按 ⌥ Option"), tr("快捷键")}} // 空闲时只留这一项：长按 ⌥ 能看到这一页的快捷键
}

// chosenHiddenNote：勾选里有没显示的几张时，在「已选 N」后面写明（动作对它们同样生效），悬停列出是哪几张；
// 是搜索、筛选或视图滤掉的，点一下全部露出来。
func (a *app) chosenHiddenNote(c *ui.Context, k tokens, chosen []store.Note) {
	hid := a.chosenHidden(chosen)
	if len(hid) == 0 {
		return
	}
	names := make([]string, 0, 6)
	for i, n := range hid {
		if i == 5 {
			names = append(names, "…")
			break
		}
		names = append(names, preview(shownTitle(a.withBlur(n)), 24))
	}
	label := "· " + trn("%d 条没显示", len(hid))
	b := ui.Row(c).Height(18).AlignItems(ui.Center).Shrink(1).Key("sel-hidden")
	col := k.amberText
	if a.query != "" || a.noteFilter != "" || a.page == pageClip && a.clipView != "time" {
		b.Role(ui.RoleButton).Label(label)
		names = append(names, tr("点一下全部显示"))
		if b.Hovered() {
			col = k.fg
		}
		if b.Clicked() {
			a.showAllChosen()
		}
	}
	tipOf(c, b, strings.Join(names, "\n"))
	b.Children(func() { text(c, label, 11, 16, 400, col).FontFeatures("tnum").SingleLine() })
}

// selectionBar 是勾选 ≥1 条时出现在面板最下方的批量操作条（Tauri SelectionBar，停靠形态）：
// 已选 N（点开是清单，chosen_list.go）· 清除选择 · 合并 · 删除 · 发送 ⌘⏎ 分体钮。
func (a *app) selectionBar(c *ui.Context, k tokens) {
	n := a.chosen.Len()
	if n < 2 { // 清单只在选了两张以上时有
		a.picked.open, a.picked.sorted = false, false
	}
	if n == 0 || a.page == pageTasks || (a.page == pageNotes && a.noteSub != subNotes) {
		return
	}
	if len(a.pending) > 0 && !a.hbar() { // 预检对话框盖住整个面板：底下的批量条不画（也免得同名的「发送」钮被误点）
		return
	}
	if a.picked.open {
		a.chosenListView(c, k)
	}
	s := stok(c)
	bar, themed := k.th.SelectionBar(c)
	if !themed {
		bar = ui.Row(c).Margin(0, 8, 8, 8).Padding(6, 8).Gap(2).Radius(12).AlignItems(ui.Center)
		if !floatEdge(bar, k) {
			bar.Background(k.floatBtn.Alpha(0.95)).Border(1, k.fg.Alpha(0.1)).
				Shadow(0, 1, 2, 0, k.floatShadowA).Shadow(0, 6, 16, -4, k.floatShadowB).InsetShadow(0, 1, 0, 0, k.floatInset)
		}
		// ZIndex 1：取消勾选时输入框回到原位，批量条的退场副本要压在它上面下滑淡出，不沉到它底下
		bar.Key("selection-bar").ZIndex(1).Transition(ui.ElementTransition{Duration: 160 * time.Millisecond, Ease: easeStandard, Enter: &ui.Motion{Y: 8}, Exit: &ui.Motion{Y: 8}})
	}
	bar.Children(func() {
		chosen := a.chosenNotes()
		if a.page == pageClip && a.clipLayout() == clipObject && len(a.chosenHidden(chosen)) == 0 { // 要写「没显示」时让给它，一行放不下两样
			a.chosenStack(c, k)
		}
		// 数字和清除在最左，离删除远一点。一张时整颗是清除；两张起数字是展开清单，× 单独一块
		pill := func(key, tip string, padL float32, build func()) bool {
			b := tipOf(c, ui.Row(c).Height(22).Padding(0, 7, 0, padL).Gap(4).Radius(11).AlignItems(ui.Center).Shrink(0), tip).
				Key(key).Role(ui.RoleButton).Label(tip)
			if !k.th.Opaque() {
				bg := k.track
				if b.Hovered() || key == "sel-list" && a.picked.open {
					bg = k.pressed
				}
				fadeColor(b, "bg", bg, tweenControl)
			}
			k.th.LensButton(b)
			b.Children(build)
			return b.Clicked()
		}
		count := func() {
			text(c, fmt.Sprintf(tr("已选 %d"), n), 11, 16, 500, k.fg).FontFeatures("tnum").SingleLine()
		}
		if n < 2 {
			if pill("sel-clear", tr("清除选择"), 9, func() { count(); licon(c, "x", 12, k.muted) }) {
				a.chosen.Clear()
			}
		} else {
			if pill("sel-list", tr("看清单、排顺序"), 9, func() {
				count()
				v := licon(c, "chevron-down", 11, k.muted)
				v.Rotate(v.AnimateTo("r", map[bool]float32{true: 180}[a.picked.open], tweenControl))
			}) {
				a.picked.open = !a.picked.open
			}
			if ghostIconButton(c, k, "sel-clear", "x", tr("清除选择"), 22, 12, false, true).Clicked() {
				a.chosen.Clear()
			}
		}
		a.chosenHiddenNote(c, k, chosen)
		ui.Spacer(c)
		act := func(icon, tip string, enabled bool) bool {
			b := tipOf(c, ui.Box(c).Size(22, 22).Radius(rr(8)).Center(), tip).Key("sel-" + icon).Role(ui.RoleButton).Label(tip)
			if enabled {
				if col, ok := k.th.IconFace(b, k.muted, k.fg, false); ok {
					b.Children(func() { licon(c, icon, 14, col) })
					return b.Clicked()
				}
			}
			col := k.muted
			bg := ui.Transparent
			if enabled && b.Hovered() {
				bg, col = k.hoverBg, k.fg
			}
			fadeColor(b, "bg", bg, tweenControl)
			if !enabled {
				b.Opacity(0.45)
			}
			b.AnimatePose(ui.Pose{Scale: pressScale(enabled && b.Pressed(), 0.94)}, tweenControl)
			b.Children(func() { licon(c, icon, 14, b.AnimateColor("fg", col, tweenControl)) })
			return enabled && b.Clicked()
		}
		mergeTip, mixed := tr("合并笔记"), store.MergeDomainsMixed(chosen)
		switch {
		case mixed:
			mergeTip = tr("剪贴卡与笔记不能混合合并")
		case len(chosen) > 0 && chosen[0].Section == store.SectionClipboard:
			mergeTip = tr("合并为新卡（原剪贴卡保留）")
		}
		if act("merge", mergeTip, n >= 2 && !mixed) {
			a.mergeChosen(c)
		}
		if act("trash-2", tr("删除"), true) {
			a.deleteSelected(c)
		}
		ui.Row(c).Margin(0, 0, 0, 4).Height(24).Children(func() {
			send := ui.Row(c).Height(24).Padding(0, 8).Gap(4).Radius(rr(10), 0, 0, rr(10)).Border(1, s.btnBorder).AlignItems(ui.Center).Key("sel-send")
			fg, weight := s.btnFg, 500
			pfg, pw, pushed := k.th.PushButton(send)
			if pushed { // 主题的默认动作推钮
				fg, weight = pfg, pw
			} else {
				bg := s.btn
				if send.Hovered() {
					bg = s.btnHover
				}
				ctl := tw(100, easeStandard)
				shadePress(fadeColor(send, "bg", bg, ctl), k, ctl)
				send.AnimatePose(ui.Pose{Y: pressY(send.Pressed())}, ctl)
			}
			label := tr("发送")
			insert := a.insertsIntoOpenCard(chosen)
			blocked := ""
			if !insert {
				blocked = a.targetBlockedReason()
			}
			switch {
			case insert: // 目的地如实：编辑器开着时内容进卡片而非外发
				label = tr("添加到卡片")
				tipOf(c, send, tr("添加到打开的卡片光标处（有选中文字则替换）"))
			case blocked != "": // 同 Tauri disabled={!targetReady}：置灰并说明原因
				tipOf(c, send.Opacity(0.45), fmt.Sprintf(tr("发送不可用：%s"), blocked)).Label(fmt.Sprintf(tr("发送不可用：%s"), blocked))
			default:
				r, _ := a.resolution()
				send.Label(fmt.Sprintf(tr("发送到当前目标，发送方案 %s，粘贴后动作 %s"), profileName(r.Profile), enterPolicyLabel(r.Profile.EnterPolicy)))
			}
			send.Children(func() {
				k.th.DefaultRing(c)
				licon(c, "send", 12, fg)
				text(c, label, 11, 16, weight, fg)
				if pushed {
					text(c, "⌘⏎", 9, 16, 600, fg).Opacity(0.7)
				} else {
					text(c, "⌘⏎", 9, 12, 400, fg).Opacity(0.7)
				}
			})
			if send.Clicked() && blocked == "" {
				a.sendSelected()
			}
			more := ui.Box(c).Height(24).Padding(0, 4).Radius(0, rr(10), rr(10), 0).BorderWidth(1, 1, 1, 0).BorderColor(s.btnBorder).Center()
			if !k.th.PopupButton(c, more) {
				if more.Hovered() {
					more.Background(s.btnHover)
				} else {
					more.Background(s.btn)
				}
				more.Children(func() {
					ui.Box(c).Absolute().Left(0).Top(0).Bottom(0).Width(1).Background(s.inputBorder)
					licon(c, "chevron-down", 12, s.btnFg)
				})
			}
			more.Menu(func(m *ui.Menu) {
				if m.Item(tr("发送")).Chosen() {
					a.sendSelected()
				}
				if m.Item(tr("复制为列表")).Chosen() {
					a.copyChosenAsList()
				}
				if m.Item(tr("检查后发送…")).Chosen() {
					a.checkSend(a.chosenNotes())
				}
				if a.page == pageNotes && m.Item(tr("存进笔记库")).Chosen() {
					a.saveToVault(a.chosenNotes())
				}
				if a.page == pageNotes && m.Item(tr("导出笔记包…")).Chosen() {
					a.exportNotes(a.chosenNotes())
				}
				m.Separator()
				a.outputModeItems(m, a.chosenNotes)
				m.Separator()
				a.profileMenuItems(m)
				m.Separator()
				a.templateMenu(m, tr("用模板发送 · 常用"), a.chosenNotes)
			})
		})
	})
}

// copyChosenAsList：勾选项按点选的先后复制为编号列表（Tauri copyNotesAsList；单条复制原文）。
func (a *app) copyChosenAsList() { a.copyAsList(a.chosenNotes()) }

func (a *app) copyAsList(notes []store.Note) {
	if len(notes) == 0 {
		return
	}
	if a.copyNotesRich(notes) { // 含图片：文字与图片一起复制
		return
	}
	texts := make([]string, len(notes))
	for i, n := range notes {
		texts[i] = n.Text
	}
	a.copyPrivate(sendText(texts))
	if len(texts) == 1 {
		a.showHUD("ok", tr("已复制原文（未脱敏）"))
	} else {
		a.showHUD("ok", trn("已复制 %d 条原文为列表（未脱敏）", len(texts)))
	}
}

// sendText 同 Tauri buildSendText：单条保持原文，多条转编号列表。
func sendText(texts []string) string {
	if len(texts) == 1 {
		return texts[0]
	}
	var b strings.Builder
	for i, t := range texts {
		if i > 0 {
			b.WriteByte('\n')
		}
		fmt.Fprintf(&b, "%d. %s", i+1, t)
	}
	return b.String()
}

// blurOverlay：卡面模糊（同 Tauri data-card-privacy）：不透明底遮住原文，中间闭眼图标；详情窗不受影响。
func blurOverlay(c *ui.Context, k tokens, icon float32) ui.Element {
	return ui.Box(c).Absolute().Top(0).Left(0).Right(0).Bottom(0).Radius(rr(10)).Background(k.card).Center().PassThrough().Key("privacy").Children(func() {
		ui.Box(c).Absolute().Top(0).Left(0).Right(0).Bottom(0).Radius(rr(10)).LinearGradient(ui.LinearGradient{From: k.track.Alpha(0.7), To: k.track.Alpha(0.4), Angle: 135})
		licon(c, "eye-closed", icon, k.muted.Alpha(0.6))
	})
}

// cardInlineInput：卡片标题栏里的就地输入（右键「重命名…」/「新标签…」），返回是否占用了标题栏。
// cardInlineInput 用通栏白字；物件行没有通栏，用 cardInlineInputOn 传正文色。
func (a *app) cardInlineInput(c *ui.Context, k tokens, n store.Note) bool {
	return a.cardInlineInputOn(c, k, n, k.cardHeadText)
}

// rowInlineInput：一行高的卡片（紧凑行、分组速览）里的改名 / 新标签输入框。改名顶替标题；加标签时标题留在前面，看得出给谁加。
func (a *app) rowInlineInput(c *ui.Context, k tokens, n store.Note, size float32) bool {
	if a.titleEditID != n.ID && a.tagEditID != n.ID {
		return false
	}
	ui.Row(c).Grow(1).Basis(0).Gap(6).AlignItems(ui.Center).Key("inline-edit").Children(func() {
		if a.tagEditID == n.ID {
			text(c, shownTitle(a.withBlur(n)), size, 16, 500, k.fg).SingleLine().Shrink(1).MaxWidth(110)
			licon(c, "hash", 11, k.muted).Shrink(0).Margin(0, -4, 0, 0)
		}
		a.cardInlineInputOn(c, k, n, k.fg)
	})
	return true
}

func (a *app) cardInlineInputOn(c *ui.Context, k tokens, n store.Note, fg ui.Color) bool {
	switch {
	case a.titleEditID == n.ID:
		ui.TextInputBase(c, &a.titleText).Grow(1).Font(fontSans).FontSize(11).TextColor(fg).Placeholder(tr("卡片标题，↵ 保存，留空清除")).
			Label(tr("卡片标题")).Focus().OnTextKey(func(key ui.TextKey) bool {
			switch key.Key {
			case ui.KeyEnter:
				_ = a.store.SetTitle(n.ID, key.Text())
				a.titleEditID = ""
				return true
			case ui.KeyEscape:
				a.titleEditID = ""
				return true
			}
			return false
		})
		return true
	case a.tagEditID == n.ID:
		ui.TextInputBase(c, &a.tagText).Grow(1).Font(fontSans).FontSize(11).TextColor(fg).Placeholder(tr("新标签，↵ 添加")).
			Label(tr("新标签")).Focus().OnTextKey(func(key ui.TextKey) bool {
			switch key.Key {
			case ui.KeyEnter:
				if t := strings.TrimSpace(key.Text()); t != "" && !slices.Contains(n.Tags, t) && len(n.Tags) < 8 {
					_ = a.store.SetTags(n.ID, append(slices.Clone(n.Tags), t))
				}
				a.tagEditID = ""
				return true
			case ui.KeyEscape:
				a.tagEditID = ""
				return true
			}
			return false
		})
		return true
	}
	return false
}

// newNoteIn：组内「新笔记」（同 Tauri SectionGroup addContent）——折叠则展开，落一张「新笔记」草稿卡并直接在详情窗编辑。
func (a *app) newNoteIn(sec store.Section) {
	a.section = sec.ID // 同 Tauri addContent：底部输入框的分组跟着切过去
	a.saveDraftState()
	if sec.Collapsed {
		sec.Collapsed = false
		_ = a.store.UpdateSection(sec)
	}
	n, dup, err := a.store.Add(store.Note{Section: sec.ID, Text: tr("新笔记")})
	if err != nil {
		return
	}
	a.reload()
	a.editInDetail(n)
	a.detail.editSel = [2]int{0, len([]rune(n.Text))} // 同 Tauri openNoteDetail(id, true, true)：全选占位文字，直接打字替换
	a.detail.blank = !dup                             // 关窗时一字未改就回收（已有的同名卡不动）
}

var openDetailFn func(*app, store.Note) // 测试替换（真窗口需要运行中的应用）；在 init 里赋值，避免与 runAI → startAIReview 形成初始化环

var openDetailSoloFn func(*app, store.Note) // 同上：右键「在独立窗口打开」

func init() { openDetailFn, openDetailSoloFn = (*app).openDetail, (*app).openDetailSolo }

// sectionHeadName：分组头组名（同 Tauri SectionGroup h3）——单击 220ms 后折叠 / 展开（与双击区分），双击就地改名；
// 改名框 ↵ 提交、Esc 放弃、失焦提交。
func (a *app) sectionHeadName(c *ui.Context, k tokens, s store.Section) {
	if a.headRename == s.ID {
		in := ui.TextInputBase(c, &a.headRenameText).Height(20).Width(128).Font(fontSans).FontSize(11).TextColor(k.fg).
			Label(tr("分组名称")).Focus().OnTextKey(func(key ui.TextKey) bool {
			switch key.Key {
			case ui.KeyEnter:
				a.headRenameText = key.Text()
				a.commitHeadRename()
				return true
			case ui.KeyEscape:
				a.headRename, a.headRenameFocused = "", false
				return true
			}
			return false
		})
		switch f := in.Focused(); {
		case f:
			a.headRenameFocused = true
		case a.headRenameFocused: // 上一帧还聚焦、这一帧失焦 = 点到别处
			a.commitHeadRename()
		}
		return
	}
	name := ui.Row(c).Key("secname-" + s.ID).Role(ui.RoleButton).Label(sectionName(s))
	if a.gp.sec != s.ID && a.gp.arm != s.ID { // 合上的分组悬停出速览：不再叠一个提示气泡
		tipOf(c, name, fmt.Sprintf(tr("%s · 拖动调整分组顺序 · 点击折叠/展开（吸顶时回到组首） · 双击重命名"), sectionName(s)))
	}
	name.Children(func() { // 名字命中搜索词时加琥珀底：看得出整组是因为名字列出来的
		col := k.muted
		if a.namedSections()[s.ID] {
			col = k.fg // 灰字压在琥珀底上看不清
		}
		highlightText(c, k, sectionName(s), store.WithSpelled(a.query, sectionName(s)), 11, 16, col).FontWeight(600).LetterSpacing(0.88).SingleLine()
	})
	switch {
	case name.DoubleClicked():
		a.secClickSeq++
		a.headRename, a.headRenameText, a.headRenameFocused = s.ID, sectionName(s), false
	case name.Clicked():
		a.secClickSeq++
		seq, id := a.secClickSeq, s.ID
		lpAfter(220*time.Millisecond, func() {
			a.onMain(func() {
				if a.secClickSeq != seq {
					return
				}
				if top, ok := a.stick.top[id]; ok { // 同 Tauri scrollToStartIfStuck：吸顶中点标题先回到组首
					a.noteScroll.Y = top
					return
				}
				for _, x := range a.store.Sections() {
					if x.ID == id {
						a.clickSectionHead(x)
					}
				}
			})
		})
	}
}

func (a *app) commitHeadRename() {
	id, name := a.headRename, strings.TrimSpace(a.headRenameText)
	a.headRename, a.headRenameFocused = "", false
	for _, s := range a.store.Sections() {
		if s.ID == id && name != "" && name != s.Name && name != sectionName(s) {
			s.Name = name
			_ = a.store.UpdateSection(s)
		}
	}
}
