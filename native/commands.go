package main

import (
	"fmt"
	"slices"
	"strings"
	"time"

	"github.com/egoist/mygo/ui"

	"github.com/toskr/native/internal/store"
)

// ⌘K 命令面板（同 Tauri CommandPalette / commandItems.ts）：无查询词只给动作；有查询词时动作按文字过滤，
// 再附笔记分组 / 卡片 / 任务命中（各最多 6 条）；查询词就是某个分组的名字时分组排最前，↵ 直接打开。↑↓ 移动、↵ 执行、Esc 或再按 ⌘K 关闭。

type cmdItem struct {
	id, group, label, hint, shortcut string
	run                              func()
}

const cmdMaxHits = 6

func (a *app) commandItems(raw string) []cmdItem {
	q := strings.ToLower(strings.TrimSpace(raw))
	onList := a.page == pageClip || a.page == pageNotes && a.noteSub == 0
	var acts []cmdItem
	if cur, ok := a.current(); onList && a.chosen.Len() > 0 {
		n := a.chosen.Len()
		acts = append(acts,
			cmdItem{id: "send-checked", group: "动作", label: trn("发送勾选的 %d 张卡到对话", n), shortcut: "⌘⏎", run: a.sendSelected},
			cmdItem{id: "preflight-checked", group: "动作", label: tr("检查后发送勾选的卡…"), run: func() { a.checkSend(a.chosenNotes()) }})
	} else if onList && ok && a.focusList {
		acts = append(acts,
			cmdItem{id: "send-focused", group: "动作", label: tr("发送焦点卡片到对话"), shortcut: "⌘⏎", run: func() { a.sendFromList([]store.Note{cur}) }},
			cmdItem{id: "preflight-focused", group: "动作", label: tr("检查后发送焦点卡片…"), run: func() { a.checkSend([]store.Note{cur}) }})
	}
	acts = append(acts,
		cmdItem{id: "search", group: "动作", label: tr("搜索当前页"), shortcut: "⌘F", run: func() {
			if a.page != pageTasks {
				a.searchOpen = true
				a.search.Focus()
			}
		}},
		cmdItem{id: "page-notes", group: "动作", label: tr("切到内容页"), shortcut: "⌘←→", run: func() { a.switchPage(pageNotes) }},
		cmdItem{id: "page-clipboard", group: "动作", label: tr("切到剪贴页"), run: func() { a.switchPage(pageClip) }},
		cmdItem{id: "page-tasks", group: "动作", label: tr("切到提醒页"), run: func() { a.switchPage(pageTasks) }},
		cmdItem{id: "add-section", group: "动作", label: tr("新建分组"), run: func() {
			a.switchPage(pageNotes)
			a.noteSub, a.newSecOn, a.newSec = 0, true, ""
		}},
		cmdItem{id: "recent", group: "动作", label: tr("最近发送记录"), run: func() { a.drawerOpen = true }},
		cmdItem{id: "settings", group: "动作", label: tr("打开设置"), shortcut: "⌘,", run: a.openSettings},
	)
	acts = append(acts, a.sharedActions()...)
	if q == "" {
		return acts
	}
	var out []cmdItem
	for _, it := range acts {
		if strings.Contains(strings.ToLower(it.label), q) {
			out = append(out, it)
		}
	}
	for _, it := range a.settingsJumps() { // 设置页 / 子页签：只在有查询词时出现，免得默认列表过长
		if strings.Contains(strings.ToLower(it.label), q) {
			out = append(out, it)
		}
	}
	var secs []cmdItem
	exact := false
	for _, s := range filterSections(a.noteSections(), q) {
		cnt := a.sectionCount(s.ID)
		if s.ID == store.SectionInbox && cnt == 0 {
			continue // 空收件箱在内容页里不出现，跳过去什么也看不到
		}
		if len(secs) == cmdMaxHits {
			break
		}
		exact = exact || strings.EqualFold(sectionName(s), q)
		secs = append(secs, cmdItem{id: "sec:" + s.ID, group: "笔记分组", label: sectionName(s), hint: fmt.Sprintf(tr("%d 条"), cnt), run: func() { a.focusSection(s) }})
	}
	if exact {
		out = append(secs, out...)
	} else {
		out = append(out, secs...)
	}
	hits := 0
	for _, n := range a.store.Notes() {
		if hits >= cmdMaxHits {
			break
		}
		if n.Kind == "secret" || n.Section == "secret" {
			continue
		}
		label := cmdNoteLabel(n)
		if !strings.Contains(strings.ToLower(label), q) && !strings.Contains(strings.ToLower(n.Text), q) {
			continue
		}
		hits++
		if n = a.withBlur(n); n.Blur { // 正文里的词命中了也不露正文
			label = shownTitle(n)
		}
		hint := tr("笔记")
		if n.Section == store.SectionClipboard {
			hint = tr("剪贴")
		}
		out = append(out, cmdItem{id: "note:" + n.ID, group: "卡片", label: label, hint: hint, run: func() { a.focusNote(n) }})
	}
	hits = 0
	for _, t := range a.store.Tasks() {
		if hits >= cmdMaxHits {
			break
		}
		if !strings.Contains(strings.ToLower(t.Text), q) {
			continue
		}
		hits++
		hint := tr("任务")
		if t.Status == "done" {
			hint = tr("已完成")
		}
		out = append(out, cmdItem{id: "task:" + t.ID, group: "任务", label: firstLine(t.Text), hint: hint, run: func() {
			a.switchPage(pageTasks)
			a.openTaskEdit(t)
		}})
	}
	// 兜底：把查询词带进设置窗搜索（设置搜索覆盖每一行设置项）
	query := strings.TrimSpace(raw)
	out = append(out, cmdItem{id: "settings-search", group: "设置", label: fmt.Sprintf(tr("在设置里搜索「%s」"), query), run: func() {
		a.openSettings()
		a.setQuery = query
	}})
	return out
}

// sharedActions：托盘菜单与 ☰ 面板菜单里已有的动作，登记为命令（与菜单调用同一批函数：pauseClipboard / setStealth /
// toggleDensity / setTheme / clearAllDone / screenshot / checkUpdate）。按当前状态出「开 / 关」对应的那一条。
func (a *app) sharedActions() []cmdItem {
	st := a.store.Settings()
	var out []cmdItem
	add := func(id, label, shortcut string, run func()) {
		out = append(out, cmdItem{id: id, group: "动作", label: label, shortcut: shortcut, run: run})
	}
	if !st.ScreenshotOff {
		add("screenshot", tr("区域截图"), "", a.screenshot)
	}
	add("mini", a.miniAction(), keyLabel(miniPref().Key), func() { a.sceneSoon(a.miniToggle) })
	if st.ClipboardWatch {
		if on, _, _ := a.collect.snapshot(); on {
			add("collect-stop", tr("结束采集"), "", a.stopCollect)
		} else {
			add("collect-start", tr("开始采集"), "", a.startCollect)
		}
		if a.now().Before(st.ClipPauseUntil) {
			add("clip-resume", tr("恢复剪贴板收集"), "", func() { a.pauseClipboard(0); a.showHUD("ok", tr("已恢复剪贴板收集")) })
		} else {
			for _, m := range clipPauseMinutes {
				add("clip-pause-"+itoa(m), tr("暂停剪贴板收集")+" · "+pauseLabel(m), "", func() {
					a.pauseClipboard(m)
					a.showHUD("ok", tr("已暂停剪贴板收集")+" · "+pauseLabel(m))
				})
			}
		}
	}
	if st.Stealth {
		add("stealth-off", tr("关闭隐身模式"), "", func() { a.setStealth(false) })
	} else {
		add("stealth-on", tr("开启隐身模式（不弹捕获提示）"), "", func() { a.setStealth(true) })
	}
	if st.CardDensity == "compact" {
		add("density", tr("切换为舒适列表"), "", a.toggleDensity)
	} else {
		add("density", tr("切换为紧凑列表"), "", a.toggleDensity)
	}
	if !fixedLight(st.ColorScheme) {
		for i, l := range []string{"主题：跟随系统", "主题：浅色", "主题：深色"} {
			if themeNames[i] != st.Theme && !(st.Theme == "" && i == 0) {
				add("theme-"+themeNames[i], tr(l), "", func() { a.setTheme(themeNames[i]) })
			}
		}
	}
	if a.fuse != nil {
		add("fusion", tr("退出融合"), "", func() { a.fuseExitByUser("命令") })
		if a.target.PID != 0 && !a.fuseGiving {
			add("fusion-add", tr("融合：加入当前应用的窗口"), "", a.fuseEnterTarget)
		}
		add("fusion-detach", tr("融合：移除当前窗口"), "", a.fuseDetachCur)
		add("fusion-tint", tr("融合：刷新外框颜色"), "", a.fuseResample)
		if a.fuse.focus != nil {
			add("fusion-focus", tr("融合：退出焦点模式"), "", a.fuseFocusCommand)
		} else {
			add("fusion-focus", tr("融合：焦点模式"), "", a.fuseFocusCommand)
		}
	} else if a.target.PID != 0 && !a.fuseGiving {
		add("fusion", tr("融合：加入当前应用的窗口"), "", a.fuseEnterTarget)
	}
	if label := a.bossAction(); label != "" {
		add("boss", label, keyLabel(a.bossKeyWant()), func() { a.sceneSoon(a.fuseBossKey) })
	}
	if label := a.shadeAllLabel(); label != "" {
		add("shade-all", label, keyLabel(shadeKeyOf(st)), func() { a.sceneSoon(a.shadeAllKey) })
	}
	if a.fuse != nil {
		add("scene-seal", tr("封存当前现场"), keyLabel(st.SceneSaveKey), func() { a.sceneSoon(a.sceneSeal) })
	}
	add("scene-open", trAs("打开现场快照", "Open scenes"), "", func() { a.sceneSoon(a.sceneViewOpen) })
	if f := a.fuse; f != nil && f.offworkAt.half > 0 {
		add("offwork", trAs("收工卡", "Wrap-up card"), "", func() { a.sceneSoon(a.offworkToggle) })
	} else if !st.WorkOn {
		add("offwork", trAs("下班倒计时…", "Workday countdown…"), "", func() {
			a.setJump = "融合"
			a.openSettings()
		})
	}
	add("daily", trAs("写日报", "Write the daily report"), "", func() { a.sceneSoon(a.openDaily) })
	add("progress", tr("回一句进度"), keyLabel(st.ProgressKey), func() { a.sceneSoon(a.progressCommand) })
	switch {
	case a.fuse != nil: // 融合时侧脊点去别处就收回，没有保持展开
	case a.pinned:
		add("pin", tr("取消保持面板展开"), "⌘P", func() { a.pinned = false })
	default:
		add("pin", tr("保持面板展开"), "⌘P", func() { a.pinned = true })
	}
	add("clear-done", tr("清理已完成"), "⇧⌘⌫", func() { a.clearAllDone(nil) })
	add("check-update", tr("检查更新"), "", func() {
		a.setJump = "关于"
		a.openSettings()
		a.checkUpdate()
	})
	add("shortcuts", tr("快捷键速查表"), "", func() {
		a.setJump = "快捷键"
		a.openSettings()
	})
	return out
}

// setStealth：隐身模式开关（托盘勾选项与命令面板共用）。
func (a *app) setStealth(on bool) {
	a.patchSettings(func(x *store.Settings) { x.Stealth = on })
	a.refreshTray()
	if !on {
		a.showHUD("ok", tr("已关闭隐身模式"))
	}
}

// setTheme：切主题并立即生效（设置页与命令面板共用）。
func (a *app) setTheme(name string) {
	cur := a.store.Settings()
	cur.Theme = name
	_ = a.store.SetSettings(cur)
	applyAppearance(cur)
	a.invalidateAll()
}

// settingsJumps：每个设置页与子页签一条「跳到这项设置」。
func (a *app) settingsJumps() []cmdItem {
	st := a.store.Settings()
	pages := []struct {
		label string
		subs  []string
	}{
		{"窗口与外观", []string{"通用", "伴随停靠", "融合", "右键菜单"}}, {"快捷键", nil}, {"捕获", captureSubs(st)}, {"粘贴与隐私", pasteSubs},
		{"更多功能", featureSubs(st)}, {"数据与备份", nil}, {"权限", nil}, {"帮助与更新", []string{"使用概览", "关于", "诊断"}},
	}
	var out []cmdItem
	jump := func(label, target string) {
		out = append(out, cmdItem{id: "set:" + target, group: "设置", label: label, hint: tr("设置"), run: func() {
			a.setJump = target
			a.openSettings()
		}})
	}
	for _, p := range pages {
		jump(tr(p.label), p.label)
		for _, sub := range p.subs {
			if sub != "通用" {
				jump(tr(p.label)+" · "+tr(sub), sub)
			}
		}
	}
	return out
}

func cmdNoteLabel(n store.Note) string {
	if l := firstLine(n.Title); l != "" {
		return l
	}
	if l := firstLine(n.Text); l != "" {
		return l
	}
	if n.URL != "" {
		return n.URL
	}
	return tr("（无文字）")
}

// focusNote 切到卡片所在页并把键盘焦点放上去（清搜索；所在分组折叠则展开）。
func (a *app) focusNote(n store.Note) {
	page := pageNotes
	if n.Section == store.SectionClipboard {
		page = pageClip
	}
	a.switchPage(page)
	a.noteSub, a.searchOpen, a.query = 0, false, ""
	if n.Section == store.SectionInbox && !a.store.Settings().InboxOpen {
		a.patchSettings(func(s *store.Settings) { s.InboxOpen = true }) // 收件箱在底部抽屉里：定位到里面的卡先展开
	}
	a.reload()
	if _, ok := a.noteIdx[n.ID]; !ok {
		for _, s := range a.store.Sections() {
			if s.ID == n.Section && s.Collapsed {
				s.Collapsed = false
				_ = a.store.UpdateSection(s)
			}
		}
		if page == pageClip { // 在折叠的分段里：先展开那一段
			delete(a.clipSrcCollapsed, a.clipCollapseKey(a.clipBandAt(n, newBandClock(a.now()))))
		}
		a.reload()
	}
	if i, ok := a.noteIdx[n.ID]; ok {
		a.focusAt(i)
	} else if n.Done && page == pageNotes { // 在折叠的「已完成」里：展开它，滚到那一组，卡片闪一下
		a.doneOpen[n.Section] = true
		a.secReveal, a.secRevealAt = n.Section, time.Time{}
		a.flashID, a.flashAt = n.ID, time.Time{}
	}
}

// focusSection 切到笔记页打开一个分组：清搜索、展开它、组头滚到列表顶，焦点放在第一张卡（别的分组不动）。
func (a *app) focusSection(s store.Section) {
	a.switchPage(pageNotes)
	a.noteSub, a.searchOpen, a.query = 0, false, ""
	if a.hbar() { // 横栏不分组：用它自己的分组胶囊筛出来
		a.pickNoteGroup(s.ID)
		a.reload()
		return
	}
	a.pickNoteGroup("")
	if s.ID == store.SectionInbox && a.drawerMode() {
		a.setDrawerOpen(true)
	} else {
		if s.Collapsed {
			s.Collapsed = false
			_ = a.store.UpdateSection(s)
		}
		a.secReveal, a.secRevealAt = s.ID, time.Time{}
	}
	a.reload()
	if i := slices.IndexFunc(a.notes, func(n store.Note) bool { return n.Section == s.ID }); i >= 0 {
		a.focusAt(i)
	}
}

// hoverHold：键盘在用列表时，停着不动的鼠标不改选中；鼠标真的动了才放开。
type hoverHold struct {
	seen, on bool
	noted    bool // 已记下鼠标停在哪（按键回调里读不到位置，下一次画行时再记）
	reveal   bool // 刚用键盘改过选中：滚进可视区
	x, y     float32
}

func (h *hoverHold) hold() { h.seen, h.on, h.noted = true, true, false }

func (h *hoverHold) free(c *ui.Context) bool {
	x, y, _ := c.Root().PointerPosition()
	switch {
	case !h.on:
	case !h.noted:
		h.x, h.y, h.noted = x, y, true
	case x != h.x || y != h.y:
		h.on = false
	}
	return !h.on
}

// commandPalette 画命令面板浮层（遮罩点一下关闭）。
func (a *app) commandPalette(c *ui.Context, k tokens) {
	if !a.cmdOpen {
		a.cmdHover = hoverHold{}
		return
	}
	if !a.cmdHover.seen { // 列表常常正好弹在鼠标下面：没动鼠标之前不算悬停
		a.cmdHover.hold()
	}
	items := a.commandItems(a.cmdQuery)
	a.cmdCursor = max(0, min(a.cmdCursor, len(items)-1))
	runAt := func(i int) {
		if i >= 0 && i < len(items) {
			a.cmdOpen = false
			items[i].run()
		}
	}
	scrim := ui.Box(c).Absolute().Top(0).Left(0).Right(0).Bottom(0).Background(ui.RGBA(0, 0, 0, 0.15)).Key("cmd-scrim").
		Transition(ui.ElementTransition{Duration: 180 * time.Millisecond, Ease: easeMInOut, Enter: &ui.Motion{}, Exit: &ui.Motion{}})
	if k.dark {
		scrim.Background(ui.RGBA(0, 0, 0, 0.35))
	}
	if scrim.Clicked() {
		a.cmdOpen = false
	}
	_, vh := c.Size()
	// 连续性规范模式 d（桌面命令面板）：⌘K 键盘触发，面板自输入框所在的上缘落下并展开（180ms 快起慢收），Esc 原路收回；
	// 输入时结果行从原位置平移到新位置，滤掉的淡出、新匹配的淡入，选中高亮块随 ↑↓ / 指针在行间滑动
	fade := ui.ElementTransition{Duration: 180 * time.Millisecond, Ease: easeExpand, Enter: &ui.Motion{Y: -8, Scale: 0.98}, Exit: &ui.Motion{Y: -8, Scale: 0.98}}
	rowMove := ui.ElementTransition{Duration: 180 * time.Millisecond, Ease: easeMInOut, Position: true, Enter: &ui.Motion{}, Exit: &ui.Motion{}}
	floatSurface(ui.Column(c).Absolute().Left(12).Right(12).Top(56).MaxHeight(vh*0.7).Padding(6).Radius(12), k).
		Key("cmd-palette").Transition(fade).Label(tr("命令面板")).Children(func() {
		line := k.bandLine
		if l, ok := k.th.Line(); ok {
			line = l
		}
		ui.Row(c).Height(30).Padding(0, 8).Gap(8).AlignItems(ui.Center).BorderWidth(0, 0, 1, 0).BorderColor(line).Children(func() {
			licon(c, "command", 14, k.muted)
			prev := a.cmdQuery
			ui.TextInputBase(c, &a.cmdQuery).Grow(1).Font(fontSans).FontSize(13).FixedLineHeight(18).TextColor(k.fg).
				Placeholder(tr("输入命令，或搜索分组、卡片、任务…")).Focus().OnTextKey(func(key ui.TextKey) bool {
				switch key.Key {
				case ui.KeyEscape:
					a.cmdOpen = false
				case ui.KeyDown, ui.KeyUp:
					a.cmdHover.hold()
					a.cmdHover.reveal = true
					if n := len(items); n > 0 {
						d := 1
						if key.Key == ui.KeyUp {
							d = -1
						}
						a.cmdCursor = (a.cmdCursor + d + n) % n
					}
				case ui.KeyEnter:
					runAt(a.cmdCursor)
				case ui.KeyK:
					if key.Mods == ui.Cmd {
						a.cmdOpen = false
						return true
					}
					return false
				default:
					return false
				}
				return true
			})
			if a.cmdQuery != prev {
				a.cmdCursor = 0
				a.cmdHover.hold()
				a.cmdHover.reveal = true
			}
			if !k.th.KeyHint(c, "Esc", k.fg) {
				keycap(c, k, "Esc", 0)
			}
		})
		ui.Scroll(c).Grow(1).Shrink(1).Scrollbars(false).Children(func() {
			ui.Column(c).Padding(4, 0).Children(func() {
				if len(items) == 0 {
					text(c, tr("没有匹配的命令或卡片"), 11, 16, 400, k.muted).Padding(12, 8).TextAlign(ui.Center)
				}
				last := ""
				y, curY, themed := float32(4), float32(-1), false
				groups := map[string]bool{}
				for i, it := range items {
					if it.group != last {
						last = it.group
						gk := "cmdg-" + it.group
						if groups[gk] { // 同一组被隔开出现第二次：换个身份，免得重键
							gk += "-" + itoa(i)
						}
						groups[gk] = true
						text(c, tr(it.group), 10, 14, 500, k.muted).Padding(6, 8, 2, 8).Key(gk).Transition(rowMove)
						y += 22
					}
					row := ui.Row(c).Height(26).Padding(0, 8).Gap(8).Radius(rr(6)).AlignItems(ui.Center).Key("cmd-" + it.id).Role(ui.RoleButton).Label(it.label).
						Transition(rowMove)
					if a.cmdHover.free(c) && row.Hovered() {
						a.cmdCursor = i
					}
					if a.cmdHover.reveal && i == a.cmdCursor {
						a.cmdHover.reveal = false
						row.ScrollIntoView()
					}
					fg, dim := k.fg, k.muted
					if i == a.cmdCursor {
						curY = y
					}
					if hl, ok := k.th.MenuItem(row, "command", i == a.cmdCursor); ok {
						fg, dim, themed = hl, hl, true
					}
					y += 26
					row.Children(func() {
						text(c, it.label, 12, 18, 400, fg).SingleLine().Grow(1).Basis(0)
						if it.hint != "" {
							text(c, it.hint, 10, 14, 400, dim)
						}
						if it.shortcut != "" {
							if !k.th.KeyHint(c, it.shortcut, fg) {
								keycap(c, k, it.shortcut, 0)
							}
						}
					})
					if row.Clicked() {
						runAt(i)
					}
				}
				if !themed && curY >= 0 { // 选中高亮块：一块，跟着选中行滑（主题自绘高亮时不画）
					g := ui.Box(c).Absolute().Left(0).Right(0).Height(26).Radius(rr(6)).Background(k.pressed).PassThrough().Key("cmd-glide")
					g.Top(g.AnimateTo("y", curY, springControl))
				}
			})
		})
	})
}
