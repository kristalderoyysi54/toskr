package main

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"time"

	"github.com/egoist/mygo/ui"

	"github.com/toskr/native/internal/diag"
	"github.com/toskr/native/internal/store"
)

// ⌘K 命令面板（同 Tauri CommandPalette / commandItems.ts）：无查询词只给动作；有查询词时动作按文字过滤，
// 再附笔记分组 / 卡片 / 任务命中（各最多 6 条）；查询词就是某个分组的名字时分组排最前，↵ 直接打开。↑↓ 移动、↵ 执行、Esc 或再按 ⌘K 关闭。

type cmdItem struct {
	id, group, label, hint, shortcut string
	run                              func()
	stay                             bool // 执行后命令面板不关

	alias  string   // 自带的别名；空 = 按编号查 cmdAlias
	marks  []string // 名字和下面那句里要标出来的几段
	sub    string   // 名字下面的一行：正文里命中的那句、开关在哪一页
	on     *bool    // 设置开关此刻开没开；nil = 不是开关
	enter  string   // 底部写的 ⏎ 做什么，空 = 执行
	altSay string   // 底部写的 ⌘⏎ 做什么，空 = 不写
	alt    func()   // ⌘⏎
}

const cmdMaxHits = 6

// cmdAlias：命令的别名，只参与 ⌘K 匹配、不显示（近义词、拼音、首字母、英文）。加新命令时在这里补一行；
// 编号带后缀的（clip-pause-30、theme-dark）先找全名，再找去掉最后一段的。
var cmdAlias = map[string]string{
	"send-checked":      "粘贴 fasong fs send",
	"send-focused":      "粘贴 fasong fs send",
	"preflight-checked": "预检 检查 jiancha preflight",
	"preflight-focused": "预检 检查 jiancha preflight",
	"search":            "查找 找 sousuo ss find search",
	"page-notes":        "笔记 内容 消息 秘文 biji bj neirong nr notes",
	"page-clipboard":    "剪贴板 剪切板 粘贴板 复制历史 jiantie jt clipboard",
	"page-tasks":        "任务 提醒 今天 待办 订阅 账单 renwu rw tixing tx jintian todo tasks",
	"sub-today":         "日程 时间轴 jintian jt today",
	"sub-tasks":         "待办 清单 renwu rw todo tasks",
	"sub-bills":         "账单 扣款 还款 dingyue dy zhangdan zd bills subscriptions",
	"join":              "会议 开会 入会 huiyi hy meeting join",
	"add-section":       "加分组 分类 文件夹 xinjian fenzu fz folder group",
	"trash":             "回收站 废纸篓 恢复 找回 误删 zuijin shanchu sc trash deleted",
	"recent":            "历史 发过 jilu fasong history",
	"settings":          "偏好 选项 shezhi sz preferences settings",
	"screenshot":        "截屏 抓图 jietu jt screenshot capture",
	"mini":              "小窗 置顶 画中画 xiaochuang xc pip",
	"collect-start":     "连续复制 批量 caiji cj collect",
	"collect-stop":      "连续复制 批量 caiji cj collect",
	"clip-pause":        "停止收集 不记录 zanting zt pause",
	"clip-resume":       "继续收集 huifu hf resume",
	"stealth-on":        "静音 勿扰 不打扰 yinshen ys stealth mute",
	"stealth-off":       "静音 勿扰 不打扰 yinshen ys stealth mute",
	"density":           "密度 行高 jincou jc density compact",
	"theme-system":      "外观 自动 zhuti zt theme auto",
	"theme-light":       "外观 白天 亮色 zhuti zt qianse theme light",
	"theme-dark":        "外观 夜间 暗色 黑色 zhuti zt shense theme dark",
	"fusion":            "工作台 侧脊 合并窗口 ronghe rh fusion",
	"boss":              "老板键 隐藏 藏起来 laoban lbj boss",
	"shade-all":         "防窥 遮住 模糊 fangkui fk mengshang blur",
	"scene-seal":        "快照 保存现场 fengcun fc scene",
	"scene-open":        "恢复现场 封存 xianchang xc kuaizhao scene",
	"offwork":           "下班 午饭 吃饭 倒计时 shougong xiaban xb wufan",
	"daily":             "日报 总结 ribao rb report",
	"progress":          "回复进度 汇报 jindu jd progress",
	"pin":               "图钉 钉住 固定 zhankai pin",
	"clear-done":        "删除已完成 清空 qingli ql clear",
	"check-update":      "升级 新版本 gengxin gx update",
	"shortcuts":         "热键 键盘 按键 kuaijiejian kjj hotkey shortcuts",
}

// 「最近用过」：只记命令编号，不记卡片和任务的内容；存在数据目录的小文件里。用过 cmdRecentMin 条才显示这一组。
const (
	cmdRecentMax = 5
	cmdRecentMin = 3
)

func (a *app) cmdRecentPath() string { return filepath.Join(a.store.Dir(), "toskr-cmd-recent.json") }

func (a *app) cmdRecents() []string {
	if a.cmdRecent == nil {
		a.cmdRecent = []string{}
		if b, err := os.ReadFile(a.cmdRecentPath()); err == nil {
			_ = json.Unmarshal(b, &a.cmdRecent)
		}
	}
	return a.cmdRecent
}

func (a *app) cmdUsed(it cmdItem) {
	id := strings.TrimPrefix(it.id, "recent:")
	if it.stay || it.group != "动作" && it.group != "最近用过" && !a.cmdPause {
		return
	}
	list := append([]string{id}, slices.DeleteFunc(slices.Clone(a.cmdRecents()), func(x string) bool { return x == id })...)
	a.cmdRecent = list[:min(len(list), cmdRecentMax)]
	b, _ := json.Marshal(a.cmdRecent)
	if err := os.WriteFile(a.cmdRecentPath(), b, 0o600); err != nil {
		diag.Push("命令面板: 没能记下最近用过的命令：%v", err)
	}
}

// openCommands 打开命令面板（⌘K、☰ 菜单）。
func (a *app) openCommands() {
	a.cmdOpen, a.cmdPause, a.cmdQuery, a.cmdCursor = true, false, "", 0
	a.cmdScroll.Y = 0
}

func (a *app) pauseItems() []cmdItem {
	var out []cmdItem
	for _, m := range clipPauseMinutes {
		out = append(out, cmdItem{id: "clip-pause-" + itoa(m), group: "动作", label: tr("暂停记录剪贴板") + " · " + pauseLabel(m), run: func() {
			a.pauseClipboard(m)
			a.showHUD("ok", tr("已暂停记录剪贴板")+" · "+pauseLabel(m))
		}})
	}
	return out
}

func (a *app) commandItems(raw string) []cmdItem {
	q := strings.ToLower(strings.TrimSpace(raw))
	if a.cmdPause { // 二级：选暂停多久
		var out []cmdItem
		for i, it := range a.pauseItems() {
			it.group, it.label = "暂停记录剪贴板", pauseLabel(clipPauseMinutes[i])
			if strings.Contains(strings.ToLower(it.label), q) {
				out = append(out, it)
			}
		}
		return out
	}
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
	if a.page != pageTasks {
		acts = append(acts, cmdItem{id: "search", group: "动作", label: tr("搜索当前页"), shortcut: "⌘F", run: func() {
			a.searchOpen = true
			a.search.Focus()
		}})
	}
	st := a.store.Settings()
	acts = append(a.joinCommands(), acts...)                                                                   // 会快开了：排最前
	goPage := func(page int) string { return fmt.Sprintf(trAs("切到%s页", "Go to %s"), tr(pageLabel(st, page))) } // 名字跟着页签
	acts = append(acts,
		cmdItem{id: "page-notes", group: "动作", label: goPage(pageNotes), shortcut: "⌘← →", run: func() { a.switchPage(pageNotes) }},
		cmdItem{id: "page-clipboard", group: "动作", label: goPage(pageClip), run: func() { a.switchPage(pageClip) }},
		cmdItem{id: "page-tasks", group: "动作", label: goPage(pageTasks), run: func() { a.switchPage(pageTasks) }},
		cmdItem{id: "sub-today", group: "动作", label: trAs("打开今天", "Open Today"), run: func() { a.openTaskSub(0) }},
		cmdItem{id: "sub-tasks", group: "动作", label: trAs("打开任务", "Open Tasks"), run: func() { a.openTaskSub(1) }},
		cmdItem{id: "add-section", group: "动作", label: tr("新建分组"), run: func() {
			a.switchPage(pageNotes)
			a.noteSub, a.newSecOn, a.newSec = 0, true, ""
		}},
		cmdItem{id: "trash", group: "动作", label: trAs("最近删除", "Recently Deleted"), run: func() {
			a.switchPage(pageNotes)
			a.noteSub, a.trashOpen = 0, true
		}},
		cmdItem{id: "recent", group: "动作", label: tr("最近发送记录"), run: func() { a.drawerOpen = true }},
		cmdItem{id: "settings", group: "动作", label: tr("打开设置"), shortcut: "⌘,", run: a.openSettings},
	)
	if st.SubscriptionsEnabled {
		i := slices.IndexFunc(acts, func(it cmdItem) bool { return it.id == "sub-tasks" })
		acts = slices.Insert(acts, i+1, cmdItem{id: "sub-bills", group: "动作", label: trAs("打开订阅", "Open Subscriptions"), run: func() { a.openTaskSub(2) }})
	}
	acts = append(acts, a.sharedActions()...)
	if q == "" {
		if ids := a.cmdRecents(); len(ids) >= cmdRecentMin {
			var recent []cmdItem
			pool := append(slices.Clone(acts), a.pauseItems()...)
			for _, id := range ids {
				if i := slices.IndexFunc(pool, func(it cmdItem) bool { return it.id == id }); i >= 0 && a.cmdOffers(id) {
					it := pool[i]
					it.id, it.group = "recent:"+id, "最近用过"
					recent = append(recent, it)
					acts = slices.DeleteFunc(acts, func(it cmdItem) bool { return it.id == id })
				}
			}
			return append(recent, acts...)
		}
		return acts
	}
	if strings.ContainsAny(q, "0123456789") && a.cmdOffers("clip-pause-") { // 「暂停 30」直接命中那一档
		acts = append(acts, a.pauseItems()...)
	}
	words := strings.Fields(q)
	acts = append(acts, a.settingsJumps()...) // 设置页、设置开关只在有查询词时出现，免得默认列表过长
	if len([]rune(q)) > 1 {                   // 一个字母（r → Toskr）别把开关摆到要找的卡片前面
		acts = append(acts, a.switchItems()...)
	}
	out := cmdFilter(acts, q)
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
		secs = append(secs, cmdItem{id: "sec:" + s.ID, group: "笔记分组", label: sectionName(s), hint: fmt.Sprintf(tr("%d 条"), cnt), marks: words, enter: tr("打开"), run: func() { a.focusSection(s) }})
	}
	if exact {
		out = append(secs, out...)
	} else {
		out = append(out, secs...)
	}
	var cards, spelt []store.Note
	for _, n := range a.store.Notes() {
		if len(cards) >= cmdMaxHits {
			break
		}
		if n.Kind == "secret" || n.Section == "secret" {
			continue
		}
		if ok, bySound := cmdFinds(words, cmdNoteLabel(n), n.Text); ok && !bySound {
			cards = append(cards, n)
		} else if ok && len(spelt) < cmdMaxHits {
			spelt = append(spelt, n)
		}
	}
	cards = append(cards, spelt...) // 按拼音对上的排在文字命中后面
	for _, n := range cards[:min(len(cards), cmdMaxHits)] {
		n = a.withBlur(n)
		shown, _ := a.shownNote(n, false) // 同列表：密钥打码
		it := cmdItem{id: "note:" + n.ID, group: "卡片", label: cmdNoteLabel(shown), hint: tr("笔记"),
			enter: trAs("定位", "Locate"), run: func() { a.focusNote(n) }, alt: func() { a.sendFromList([]store.Note{n}) }}
		it.marks = store.SearchMarks(store.WithSpelled(q, it.label))
		if n.Blur { // 正文里的词命中了也不露正文
			it.label = shownTitle(n)
		} else {
			it.sub = cmdSnippet(it.label, shown.Text, words)
		}
		if n.Section == store.SectionClipboard {
			it.hint = tr("剪贴")
		}
		if a.insertsIntoOpenCard([]store.Note{n}) { // 详情窗正编辑着：剪贴卡进那张卡，不外发
			it.altSay = trAs("放进打开的卡片", "Add to the open card")
		} else if a.target.PID != 0 && a.target.Name != "" {
			it.altSay = fmt.Sprintf(trAs("发到 %s", "Send to %s"), a.target.Name)
		}
		out = append(out, it)
	}
	hits := 0
	for _, t := range a.store.Tasks() {
		if hits >= cmdMaxHits {
			break
		}
		if ok, bySound := cmdFinds(words, "", t.Text); !ok || bySound {
			continue
		}
		hits++
		hint := tr("任务")
		if t.Status == "done" {
			hint = tr("已完成")
		}
		label := firstLine(t.Text)
		out = append(out, cmdItem{id: "task:" + t.ID, group: "任务", label: label, hint: hint, marks: words, sub: cmdSnippet(label, t.Text, words),
			enter: trAs("定位", "Locate"), run: func() { a.focusTask(t.ID) }})
	}
	// 兜底：把查询词带进设置窗搜索（设置搜索覆盖每一行设置项）
	query := strings.TrimSpace(raw)
	out = append(out, cmdItem{id: "settings-search", group: "设置", label: fmt.Sprintf(tr("在设置里搜索「%s」"), query), enter: tr("打开"), run: func() {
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
		add("screenshot", tr("区域截图"), "", a.screenshotFromMenu)
	}
	add("mini", a.miniAction(), keyLabel(miniPref().Key), func() { a.sceneSoon(a.miniToggle) })
	for i, it := range a.pinStowItems() {
		add("pins-"+itoa(i), it.label, "", it.run)
	}
	if st.ClipboardWatch {
		if on, _, _ := a.collect.snapshot(); on {
			add("collect-stop", tr("结束采集"), "", a.stopCollect)
		} else {
			add("collect-start", tr("开始采集"), "", a.startCollect)
		}
		if a.now().Before(st.ClipPauseUntil) {
			add("clip-resume", tr("恢复记录剪贴板"), "", func() { a.pauseClipboard(0); a.showHUD("ok", tr("已恢复记录剪贴板")) })
		} else {
			add("clip-pause", tr("暂停记录剪贴板")+"…", "", func() { a.cmdPause, a.cmdQuery, a.cmdCursor = true, "", 0 })
			out[len(out)-1].stay = true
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
	if label, _, run := a.shadeFlipApp(a.target.BundleID); run != nil {
		add("shade-app", label+trAs(" ", ": ")+a.target.Name, "", run)
	}
	if a.fuse != nil {
		add("scene-seal", tr("封存当前现场"), keyLabel(st.SceneSaveKey), func() { a.sceneSoon(a.sceneSeal) })
	}
	add("scene-open", trAs("打开封存的现场", "Open scenes"), "", func() { a.sceneSoon(a.sceneViewOpen) })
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
		add("pin", tr("取消保持面板展开"), "⌘P", a.togglePinned)
	default:
		add("pin", tr("保持面板展开"), "⌘P", a.togglePinned)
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

// cmdOffers：选时长的几条平时不在列表里，正在收集剪贴板时才能用；别的命令在列表里就能用。
func (a *app) cmdOffers(id string) bool {
	st := a.store.Settings()
	return !strings.HasPrefix(id, "clip-pause-") || st.ClipboardWatch && !a.now().Before(st.ClipPauseUntil)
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
		out = append(out, cmdItem{id: "set:" + target, group: "设置", label: label, hint: tr("设置"), alias: setPageAlias[target], enter: tr("打开"), run: func() {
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
			a.clipPinAll = a.clipPinAll || n.Kept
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
			a.cmdOpen = items[i].stay
			a.cmdUsed(items[i])
			items[i].run()
		}
	}
	runAlt := func(i int) { // ⌘⏎：没有第二个动作的照回车算
		if i >= 0 && i < len(items) && items[i].alt != nil {
			a.cmdOpen = false
			items[i].alt()
			return
		}
		runAt(i)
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
			prev, hint := a.cmdQuery, tr("输入命令，或搜索分组、卡片、任务…")
			if a.cmdPause {
				hint = trAs("暂停多久？", "Pause for how long?")
			}
			ui.TextInputBase(c, &a.cmdQuery).Grow(1).Font(fontSans).FontSize(13).FixedLineHeight(18).TextColor(k.fg).
				Placeholder(hint).Focus().OnTextKey(func(key ui.TextKey) bool {
				switch key.Key {
				case ui.KeyEscape:
					if a.cmdPause {
						a.cmdPause, a.cmdQuery, a.cmdCursor = false, "", 0
						if i := slices.IndexFunc(a.commandItems(""), func(it cmdItem) bool { return it.id == "clip-pause" }); i >= 0 {
							a.cmdCursor = i // 退回到刚才那一条
						}
						a.cmdHover.hold()
						a.cmdHover.reveal = true
						return true
					}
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
					if key.Mods == ui.Cmd {
						runAlt(a.cmdCursor)
					} else {
						runAt(a.cmdCursor)
					}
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
				keycaps(c, k, "Esc", capSmall)
			}
		})
		sc := ui.Scroll(c).Grow(1).Shrink(1).Scrollbars(false).TrackScroll(&a.cmdScroll).Children(func() {
			ui.Column(c).Padding(4, 0).Children(func() {
				if len(items) == 0 {
					text(c, tr("没有匹配的命令或卡片"), 11, 16, 400, k.muted).Padding(12, 8).TextAlign(ui.Center)
				}
				last := ""
				y, curY, curH, themed := float32(4), float32(-1), float32(0), false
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
					h := float32(cmdRowH)
					if it.sub != "" {
						h += cmdSubH
					}
					row := ui.Row(c).Height(h).Padding(0, 8).Gap(8).Radius(rr(6)).AlignItems(ui.Center).Key("cmd-" + it.id).Role(ui.RoleButton).Label(it.label).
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
						curY, curH = y, h
					}
					marks := it.marks
					if hl, ok := k.th.MenuItem(row, "command", i == a.cmdCursor); ok {
						fg, dim, themed = hl, hl, true
						if i == a.cmdCursor { // 主题自绘的深色高亮上，琥珀底反而看不清字
							marks = nil
						}
					}
					y += h
					if it.on != nil {
						row.Role(ui.RoleSwitch).Checked(*it.on)
					}
					row.Children(func() {
						ui.Column(c).Grow(1).Basis(0).Children(func() {
							markedText(c, k, it.label, marks, 12, 18, fg)
							if it.sub != "" {
								markedText(c, k, it.sub, marks, 11, cmdSubH, dim)
							}
						})
						if it.on != nil { // 只画样子：点整行都是切换
							v := *it.on
							ui.Box(c).PassThrough().Shrink(0).Padding(3, 0, 0, 0).Children(func() { toggle(c, stok(c), &v) })
						}
						if it.hint != "" {
							text(c, it.hint, 10, 14, 400, dim)
						}
						if it.shortcut != "" {
							if !k.th.KeyHint(c, it.shortcut, fg) {
								keycaps(c, k, it.shortcut, capSmall)
							}
						}
					})
					if row.Clicked() {
						runAt(i)
					}
				}
				if !themed && curY >= 0 { // 选中高亮块：一块，跟着选中行滑（主题自绘高亮时不画）
					g := ui.Box(c).Absolute().Left(0).Right(0).Radius(rr(6)).Background(k.pressed).PassThrough().Key("cmd-glide")
					g.Top(g.AnimateTo("y", curY, springControl)).Height(g.AnimateTo("h", curH, springControl))
				}
			})
		})
		foot := float32(0)
		if vh >= 320 { // 横栏很矮，留给结果
			foot = cmdFootH
			a.cmdFoot(c, k, items, line)
		}
		if a.cmdScroll.Y < a.cmdScroll.MaxY-1 && sc.Bounds().H > 0 { // 下面还有：底边渐隐
			bg := k.floatBtn.Alpha(1)
			ui.Box(c).Absolute().Left(1).Right(1).Bottom(1 + foot).Height(34).IgnoreInput(true).Key("cmd-fade").
				LinearGradient(ui.LinearGradient{From: bg.Alpha(0), To: bg, Angle: 180})
		}
	})
}

const (
	cmdRowH  = 26
	cmdSubH  = 15 // 名字下面那一行
	cmdFootH = 30
)

// markedText：一行字，命中的几段加琥珀底。
func markedText(c *ui.Context, k tokens, s string, marks []string, size, lh float32, col ui.Color) ui.Element {
	segs := splitWords(s, marks)
	if len(segs) == 1 && !segs[0].hit {
		return text(c, s, size, lh, 400, col).SingleLine()
	}
	return ui.RichText(c, hitSpans(k, segs, col)...).Font(fontSans).FontSize(size).FixedLineHeight(lh).SingleLine()
}

// cmdFoot：底部写着此刻能按什么，跟着选中的那一条变。
func (a *app) cmdFoot(c *ui.Context, k tokens, items []cmdItem, line ui.Color) {
	ui.Row(c).Height(cmdFootH).Shrink(0).Padding(6, 8, 0, 8).Gap(12).AlignItems(ui.Center).BorderWidth(1, 0, 0, 0).BorderColor(line).Key("cmd-foot").Children(func() {
		say := func(key, what string) ui.Element {
			return ui.Row(c).Gap(5).AlignItems(ui.Center).Children(func() {
				if !k.th.KeyHint(c, key, k.fg) {
					keycaps(c, k, key, capSmall)
				}
				text(c, what, 11, 16, 400, k.muted).SingleLine()
			})
		}
		if len(items) > 0 {
			it := items[a.cmdCursor]
			say("⏎", cmpOr(it.enter, trAs("执行", "Run"))).Shrink(0)
			if it.altSay != "" {
				say("⌘⏎", it.altSay).Shrink(1)
			}
		}
		esc := tr("关闭")
		if a.cmdPause {
			esc = trAs("返回", "Back")
		}
		say("Esc", esc).Shrink(0)
	})
}
