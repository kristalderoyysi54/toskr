package main

import (
	"fmt"
	"slices"
	"strings"
	"time"

	"github.com/egoist/mygo/ui"

	"github.com/toskr/native/internal/macos"
)

// panelKey：面板里能用的一个键。设置「快捷键」页列全部（full），长按 ⌥ 的速查层只列眼下用得上的（brief，要短到不断行）。
type panelKey struct {
	key, full    string // full 为空：只在速查层出现（同一个键在这一页的意思不同）
	brief, short string // 速查层里的说法：中文、英文
	group        int
	on           int // 在哪些页有效；0 = 只列在设置里
}

const (
	keysPage = iota // 当前页
	keysSend
	keysGlobal
)

const (
	onNotes = 1 << iota
	onClip
	onTasks // 提醒页的三个子页：任务、今天、订阅
	onToday
	onBills
	onMsgs
	onSecrets
	onCards = onNotes | onClip
	onAll   = onCards | onTasks | onToday | onBills | onMsgs | onSecrets
)

// 面板内快捷键清单（单一来源）。每组里越常用的越靠前：速查层放不下时从组尾减。
var panelShortcuts = []panelKey{ // 第一行的键由 shortcutList 填
	{"", "捕获选中文本 / 呼出面板", "捕获 / 呼出面板", "Capture / show panel", keysGlobal, onAll},
	{"⌘K", "命令面板（动作 / 搜索卡片与任务）", "命令面板", "Commands", keysGlobal, onAll},
	{"⌘← →", "切换顶部页签（⌃Tab 循环）", "切换页签", "Switch tabs", keysGlobal, onAll},
	{"⌘Z", "撤销上一步操作", "撤销", "Undo", keysGlobal, onAll},
	{"Esc", "逐层退出（预览→搜索→选择→面板）", "逐层退出", "Back out", keysGlobal, onAll},
	{"↑ ↓", "移动焦点（停在分组名上时 → 展开、← 收起）", "移动焦点", "Move focus", keysPage, onCards | onTasks | onToday | onBills | onMsgs},
	{"Space", "全文预览（预览中 ↑↓ 切换）", "全文预览", "Preview", keysPage, onCards | onMsgs},
	{"x", "勾选 / 取消勾选", "勾选", "Check", keysPage, onCards},
	{"x", "", "完成 / 取消", "Done / undo", keysPage, onTasks | onToday},
	{"Space", "", "信用卡标记已还", "Mark card paid", keysPage, onBills},
	{"d", "标记完成 / 取消完成", "完成 / 取消", "Done / undo", keysPage, onNotes},
	{"Enter", "编辑（预览内 ⌘⏎ 保存）", "编辑", "Edit", keysPage, onCards | onTasks | onToday | onBills},
	{"⌘F", "搜索", "搜索", "Search", keysPage, onCards | onMsgs | onSecrets},
	{"t / m / w", "任务：到期改到今天 / 明天 / 下周一", "今天 / 明天 / 下周一", "Today / tomorrow / Mon", keysPage, onTasks | onToday},
	{"1-4", "任务：优先级 高 / 中 / 低 / 无", "优先级 高 / 中 / 低 / 无", "Priority high–none", keysPage, onTasks | onToday},
	{"g", "任务：移到下一个分组", "移到下一个分组", "Move to next group", keysPage, onTasks | onToday},
	{"⌘[ / ⌘]", "提醒：切换今天 / 任务 / 订阅", "切换子页", "Switch sub-page", keysPage, onTasks | onToday | onBills},
	{"⌘C", "复制勾选（多条转编号列表）；没勾选时复制选中的那条", "复制", "Copy", keysPage, onCards},
	{"⌘⌫", "删除焦点卡片", "删除", "Delete", keysPage, onCards | onTasks | onToday},
	{"p", "置顶剪贴卡 / 设笔记为常用", "设为常用", "Add to favorites", keysPage, onNotes},
	{"p", "", "置顶", "Pin", keysPage, onClip},
	{"⌘M", "合并勾选的卡片", "合并勾选", "Merge checked", keysPage, onCards},
	{"⌘A", "全选可见卡片", "全选", "Select all", keysPage, onCards | onTasks | onMsgs},
	{"⌥⌘← →", "笔记：打开上一组 / 下一组", "上一组 / 下一组", "Previous / next group", keysPage, onNotes},
	{"⇧⌘⌫", "清理当前页已完成（笔记/任务）", "清理已完成", "Clear done", keysPage, onNotes | onTasks | onToday | onBills},
	{"⌘⏎", "发送勾选；没勾选时发 ↑↓ 选中的那条", "发送", "Send", keysSend, onCards},
	{"⌥⌘⏎", "笔记：发送列表里全部文字卡，从上到下", "发送列表里全部", "Send whole list", keysSend, onNotes},
	{"⌘1-9", "快发第 N 张卡，融合时切换左栏窗口", "发第 N 张卡", "Send card N", keysSend, onCards},
	{"双击卡片", "直发该卡（详情窗开着时剪贴卡添加到它的光标处）", "直接发送", "Send right away", keysSend, onCards},
	{"⇧⌘⏎", "剪贴：按内容推荐的模板发送", "用推荐模板发送", "Send with template", keysSend, onClip},
	{"⌥⏎", "剪贴：粘贴为…（换格式再发）", "粘贴为…", "Paste as…", keysSend, onClip},
	{"W", "详情窗切换选词模式（词/段点选，可发送选中片段）", "", "", keysPage, 0},
	{"E", "详情窗编辑正文；双击正文下方的空白，在末尾接着写", "", "", keysPage, 0},
	{"Tab / ⇧Tab", "详情窗编辑时：列表往里 / 往外一级", "", "", keysPage, 0},
	{"⌘F", "详情窗编辑时：查找和替换", "", "", keysPage, 0},
}

// shortcutList：清单第一行的键跟着「触发键」设置走，写成「⇧⇧ Shift」。
func (a *app) shortcutList() []panelKey {
	keys := slices.Clone(panelShortcuts)
	sym, name, _ := strings.Cut(a.captureKeyLabel(), " ")
	keys[0].key = sym + sym + " " + name
	return keys
}

// settingsShortcuts：设置「快捷键」页列的那些。
func (a *app) settingsShortcuts() []panelKey {
	return slices.DeleteFunc(a.shortcutList(), func(p panelKey) bool { return p.full == "" })
}

// keyCaps：清单里的键拆成键帽，几种按法各一组：「⌘[ / ⌘]」是两组，「⇧⇧ Shift」是按两次「⇧ Shift」。
func keyCaps(key string) (ways [][]string) {
	sym, name, _ := strings.Cut(key, " ")
	if r := []rune(sym); len(r) == 2 && r[0] == r[1] {
		one := string(r[0]) + " " + name
		return [][]string{{one, one}}
	}
	for _, way := range strings.Fields(strings.ReplaceAll(key, " / ", " ")) {
		var caps []string
		rest := strings.TrimLeft(way, "⌃⌥⇧⌘")
		for _, mod := range strings.TrimSuffix(way, rest) {
			caps = append(caps, string(mod))
		}
		if name := keyNames[rest]; name != "" {
			rest = name
		} else if len(rest) == 1 {
			rest = strings.ToUpper(rest)
		}
		ways = append(ways, append(caps, tr(rest)))
	}
	return ways
}

// keyRow / keyGroup：速查层里的一行、一组。
type keyRow struct{ key, label string }

type keyGroup struct {
	title string
	rows  []keyRow
}

// keysHere：眼下在哪一页（panelKey.on）。
func (a *app) keysHere() int {
	switch {
	case a.page == pageClip:
		return onClip
	case a.page == pageTasks:
		return []int{onToday, onTasks, onBills}[a.taskSub]
	}
	return map[int]int{subNotes: onNotes, subMessages: onMsgs, subSecret: onSecrets}[a.noteSub]
}

// recordedKey：录过、此刻真的占着的全局快捷键；没有为空。
func (a *app) recordedKey(s hotkeySlot) string {
	st := a.store.Settings()
	switch {
	case s.id == "boss":
		return keyLabel(a.bossKeyWant())
	case s.off(st) || s.fused() && a.fuse == nil:
		return ""
	}
	return s.show(s.get(st))
}

const fuseKeyRows = 6 // 速查里「融合」最多几行

// keyGroups：速查层此刻的内容。融合开着时「融合」排最前。
func (a *app) keyGroups() []keyGroup {
	var groups []keyGroup
	used := map[int]bool{}
	recorded := func(i int) (keyRow, bool) {
		s := hotkeySlots[i]
		key := a.recordedKey(s)
		if key == "" || used[i] {
			return keyRow{}, false
		}
		used[i] = true
		label := tr(s.label)
		for _, p := range []string{"融合：", "Fusion: "} {
			label = strings.TrimPrefix(label, p)
		}
		return keyRow{key, label}, true
	}
	if a.fuse != nil {
		g := keyGroup{title: tr("融合"), rows: []keyRow{{"⌘1-9", trAs("切换窗口", "Switch windows")}, {"⌘0", trAs("窗口总览", "All windows")}}}
		next, prev := a.recordedKey(hotkeySlots[3]), a.recordedKey(hotkeySlots[4])
		used[3], used[4] = true, true
		if both := strings.TrimSpace(next + "  " + prev); both != "" {
			g.rows = append(g.rows, keyRow{both, trAs("下 / 上一个应用", "Next / previous app")})
		}
		for _, i := range []int{hotkeyBoss, hotkeyShade, hotkeyScene, hotkeyProgress, 7, 8, hotkeySetDigits, hotkeyNextSet, hotkeyPrevSet} {
			if len(g.rows) == fuseKeyRows {
				break
			}
			if r, ok := recorded(i); ok {
				g.rows = append(g.rows, r)
			}
		}
		groups = append(groups, g)
	}
	by := []keyGroup{{title: trAs("当前页", "This page")}, {title: tr("发送")}, {title: trAs("全局", "Everywhere")}}
	here := a.keysHere()
	for _, p := range a.shortcutList() {
		if p.on&here == 0 || a.fuse != nil && p.key == "⌘1-9" {
			continue
		}
		by[p.group].rows = append(by[p.group].rows, keyRow{p.key, trAs(p.brief, p.short)})
	}
	at := min(2, len(by[keysGlobal].rows))
	for i := range hotkeySlots { // 录过的排在「命令面板」后面、其余后面：放不下时先减固定的几条
		if i >= 3 && hotkeySlots[i].fused() {
			continue
		}
		if r, ok := recorded(i); ok {
			by[keysGlobal].rows = slices.Insert(by[keysGlobal].rows, at, r)
			at++
		}
	}
	for _, sn := range a.store.Settings().PromptSnippets {
		if sn.Hotkey != "" {
			by[keysGlobal].rows = slices.Insert(by[keysGlobal].rows, at, keyRow{keyLabel(sn.Hotkey), snippetLabel(sn)})
			at++
		}
	}
	for _, g := range by {
		if len(g.rows) > 0 {
			groups = append(groups, g)
		}
	}
	return groups
}

// fitKeys：把几组排进 cols 列、每列 lines 行（组标题也占一行，不单独留在列尾）。放不下就从最长的一组末尾减，返回减了几项。
func fitKeys(groups []keyGroup, cols, lines int) (out [][]keyGroup, dropped int) {
	groups, lines = slices.Clone(groups), max(lines, 2)
	for {
		out = [][]keyGroup{nil}
		left, fits := lines, true
		for _, g := range groups {
			for rows, title := g.rows, g.title; len(rows) > 0; title = "" {
				need := 1 // 续到下一列的不重复标题
				if title != "" {
					need = 2
				}
				if left < need {
					if len(out) == cols {
						fits = false
						break
					}
					out, left = append(out, nil), lines
				}
				if title != "" {
					left--
				}
				n := min(left, len(rows))
				out[len(out)-1] = append(out[len(out)-1], keyGroup{title, rows[:n]})
				rows, left = rows[n:], left-n
			}
		}
		if fits {
			return out, dropped
		}
		long := 0
		for i, g := range groups {
			if len(g.rows) >= len(groups[long].rows) {
				long = i
			}
		}
		if len(groups[long].rows) <= 1 {
			return out, dropped // 矮到连每组一项都放不下：不会出现（面板最矮 260）
		}
		groups[long].rows = groups[long].rows[:len(groups[long].rows)-1]
		dropped++
	}
}

// heldMods：真实按住的修饰键（测试替换为 nil，即信任界面上下文的修饰键状态）。
var heldMods = macos.HeldModifiers

// held 判断修饰键是否真的按着：界面上下文在窗口失焦期间收不到松键，会残留 ⌘ / ⌥，再核对一次键盘实况。
func held(flag uint64) bool { return heldMods == nil || heldMods()&flag != 0 }

const altHoldDelay = 650 * time.Millisecond // 同 Tauri：按住 ⌥ 650ms 才弹，避免 ⌥ 组合键误触

func capLine(k tokens) ui.Color { return k.fg.Alpha(0.25) }

// capStyle：h 高的键帽里的字号、左右留白（用户 2026-12-23 给的样式：描边、不铺底）。单个符号、字母不留白，一律正方。
func capStyle(label string, h float32) (size, pad float32) {
	size, pad = 11, 5
	if h == capBig {
		size, pad = 13, 6
	}
	if len([]rune(label)) == 1 {
		pad = 0
	}
	return size, pad
}

// keycap 画一格键帽，h 是 capBig 或 capSmall。
func keycap(c *ui.Context, k tokens, label string, h float32, line ui.Color) {
	size, pad := capStyle(label, h)
	ui.Box(c).MinWidth(h).Height(h).Padding(0, pad).Radius(rr(h/4)).Border(1, line).Center().Shrink(0).
		Children(func() { text(c, label, size, size+4, 500, k.fg).SingleLine() })
}

const keyGap, keyOr = 3, 2 // 键帽之间；「/」两边各再多留的

// keycaps 画一个快捷键：一键一格，几种按法之间画「/」。
func keycaps(c *ui.Context, k tokens, key string, h float32) {
	ui.Row(c).Gap(keyGap).AlignItems(ui.Center).Shrink(0).Children(func() {
		for i, way := range keyCaps(key) {
			if i > 0 {
				text(c, "/", 11, 16, 400, k.muted).Margin(0, keyOr)
			}
			for _, label := range way {
				keycap(c, k, label, h, capLine(k))
			}
		}
	})
}

// keycapsW：keycaps 画出来有多宽。
func keycapsW(c *ui.Context, key string, h float32) float32 {
	w := float32(-keyGap)
	for i, way := range keyCaps(key) {
		if i > 0 {
			w += textW(c, "/", 11, 400) + 2*keyOr + keyGap
		}
		for _, label := range way {
			size, pad := capStyle(label, h)
			w += max(h, textW(c, label, size, 500)+2*pad+2) + keyGap // 2：左右描边
		}
	}
	return w
}

// shortcutHelp：只按住 ⌥ 达 650ms 时，在面板底部浮出这一页用得上的快捷键；松开即收。
func (a *app) shortcutHelp(c *ui.Context, k tokens) {
	if c.Modifiers() != ui.Alt || !held(macos.FlagOption) {
		a.altSince = time.Time{}
		return
	}
	now := c.Now()
	if a.altSince.IsZero() {
		a.altSince = now
	}
	if now.Sub(a.altSince) < altHoldDelay {
		c.AnimationFrame() // 计时期间继续出帧，到点才能弹出
		return
	}
	const pad, gap, line, foot = 12, 20, 20, 20
	w, h := c.Size()
	cols := 1
	if w >= 640 {
		cols = min(int((w-24-2*pad+gap)/(210+gap)), 5)
	}
	lines := int((h - 24 - 2*pad) / line)
	groups := a.keyGroups()
	columns, dropped := fitKeys(groups, cols, lines)
	for cols > 1 && dropped == 0 && lines > 4 { // 横着放得开：排得越矮越好，几列高低相近
		less, d := fitKeys(groups, cols, lines-1)
		if d > 0 {
			break
		}
		columns, lines = less, lines-1
	}
	if dropped > 0 { // 给底下那句留一行
		columns, dropped = fitKeys(groups, cols, int((h-24-2*pad-foot)/line))
	}
	fade := ui.ElementTransition{Duration: 120 * time.Millisecond, Ease: easeTw, Enter: &ui.Motion{Y: 4}, Exit: &ui.Motion{Y: 4}}
	floatSurface(ui.Column(c).Absolute().Left(12).Right(12).Bottom(12).Padding(pad).Radius(12), k).
		Key("shortcut-help").ZIndex(1).Transition(fade).Label(tr("快捷键")).Children(func() { // ZIndex：退场副本压在页面上淡出，不沉到内容底下
		ui.Row(c).Gap(gap).AlignItems(ui.Start).Children(func() {
			for _, col := range columns {
				capW := float32(40) // 这一列键帽占同样宽，说明才对得齐
				for _, g := range col {
					for _, r := range g.rows {
						capW = max(capW, keycapsW(c, r.key, capSmall))
					}
				}
				ui.Column(c).Grow(1).Basis(0).Children(func() {
					for _, g := range col {
						if g.title != "" {
							ui.Row(c).Height(line).AlignItems(ui.Center).Children(func() { text(c, g.title, 11, 16, 600, k.fg).SingleLine() })
						}
						for _, r := range g.rows {
							ui.Row(c).Height(line).Gap(8).AlignItems(ui.Center).Children(func() {
								ui.Row(c).Width(capW).Shrink(0).Children(func() { keycaps(c, k, r.key, capSmall) })
								text(c, r.label, 11, 16, 400, k.muted).SingleLine().Grow(1).Basis(0)
							})
						}
					}
				})
			}
		})
		if dropped > 0 {
			ui.Row(c).Height(foot).AlignItems(ui.End).Children(func() {
				text(c, fmt.Sprintf(trAs("其余 %d 项在 设置 › 快捷键", "%d more in Settings › Shortcuts"), dropped), 10, 14, 400, k.muted).SingleLine()
			})
		}
	})
}

// quickBadge：按住 ⌘ 时前 9 张卡左上角显示 ⌘N 快发角标（同 Tauri quickSlot）；top 为距顶偏移（紧凑行取垂直居中）。
func (a *app) quickBadge(c *ui.Context, k tokens, idx int, top float32) {
	if a.fuse != nil || idx < 0 || idx >= 9 || c.Modifiers()&ui.Cmd == 0 || !held(macos.FlagCommand) {
		return
	}
	// 浮起的浅色小键帽（用户 2026-12-03：原来的近黑底太重）：浮层底 + 细描边 + 轻投影，⌘ 用次要色、数字用正文色；
	// 按下 ⌘ 时从 0.9 放大淡入，松开反向
	b := surfaceAt(ui.Row(c).Absolute().Left(4).Top(top).Height(16).MinWidth(16).Padding(0, 4).Gap(1).Radius(rr(5)).AlignItems(ui.Center).PassThrough(), k, shadeLift).
		Key("quick-badge").Label("⌘" + itoa(idx+1)).Transition(ui.ElementTransition{Duration: 120 * time.Millisecond, Ease: easeStandard,
		Enter: &ui.Motion{Scale: 0.9}, Exit: &ui.Motion{Scale: 0.9}})
	b.Children(func() {
		text(c, "⌘", 9.5, 12, 500, k.muted)
		text(c, itoa(idx+1), 10, 12, 600, k.fg).FontFeatures("tnum")
	})
}
