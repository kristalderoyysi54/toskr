package main

import (
	"fmt"
	"net/url"
	"os/exec"
	"slices"
	"strings"
	"time"

	"github.com/egoist/mygo/ui"

	"github.com/toskr/native/internal/store"
)

// queueKeys：笔记 / 剪贴页的卡片快捷键（同 Tauri）：⌘⏎ 发送勾选、⌘1-9 快发第 N 张、⌘C 复制为列表、⌘A 全选、
// ↑↓ 移动焦点、←→ 移动并单选、Space 预览（链接卡开网页）、x 勾选、d 完成、p 置顶 / 常用、Enter 编辑、⌘⌫ 删除焦点卡。
func (a *app) queueKeys(c *ui.Context) {
	if a.titleEditID != "" || a.tagEditID != "" || a.quickOpen || a.pickOpen {
		return // 输入框 / 方案快速切换浮层自己处理按键
	}
	if len(a.pending) == 0 { // 连按 / 按住 ⌘⏎：刚打开的预检不马上「全部替换并发送」
		a.pfKeyAt = c.Now()
	}
	if c.Shortcut(ui.Cmd, ui.KeyEnter) {
		if len(a.pending) > 0 { // 预检开着：⌘⏎ 提交预检（同 Tauri PreflightComposer），不重新发起
			e, ie := a.pfCombined(a.pfPolicy())
			if e.canSend && ie.canSend || c.Now().Sub(a.pfKeyAt) >= 400*time.Millisecond {
				a.pfSubmit()
			}
			a.pfKeyAt = c.Now()
		} else {
			a.sendFromList(a.keyNotes())
		}
	}
	if a.page == pageNotes && c.Shortcut(ui.Cmd|ui.Alt, ui.KeyEnter) { // 只给笔记队列：剪贴页会把整份历史放进预检
		a.sendQueue()
	}
	if a.page == pageClip && c.Shortcut(ui.Cmd|ui.Shift, ui.KeyEnter) { // 按内容推荐的模板发送（C2）
		a.sendRecommended()
	}
	if a.page == pageClip && c.Shortcut(ui.Alt, ui.KeyEnter) { // 粘贴为…（C1）
		if ns := a.actionNotes(); len(ns) == 1 {
			a.openPasteAs(ns[0])
		}
	}
	if a.fuse == nil {
		for i, key := range digitKeys {
			if c.Shortcut(ui.Cmd, key) && i < len(a.notes) {
				a.sendFromList([]store.Note{a.notes[i]})
			}
		}
	}
	if c.Shortcut(ui.Cmd, ui.KeyM) {
		a.mergeChosen(c)
	}
	if c.Shortcut(ui.Cmd, ui.KeyC) { // 搜索框有焦点时由它先处理
		a.copyAsList(a.keyNotes())
	}
	if c.Shortcut(ui.Cmd, ui.KeyA) {
		a.chooseRun(a.notes)
	}
	if a.page == pageNotes && c.Shortcut(ui.Cmd|ui.Alt, ui.KeyRight) {
		a.stepSection(1)
	}
	if a.page == pageNotes && c.Shortcut(ui.Cmd|ui.Alt, ui.KeyLeft) {
		a.stepSection(-1)
	}
	if c.Shortcut(0, ui.KeyDown) {
		a.moveFocus(c, 1)
		a.followDetail()
	}
	if c.Shortcut(0, ui.KeyUp) {
		a.moveFocus(c, -1)
		a.followDetail()
	}
	if id := a.headOn(); id != "" { // 停在组头上：→ / ⏎ 展开并选中第一张，← 收起；卡片的键都不生效
		if c.Shortcut(0, ui.KeyRight) || c.Shortcut(0, ui.KeyEnter) {
			a.openGroupByKey(id)
		}
		if c.Shortcut(0, ui.KeyLeft) {
			a.shutGroupByKey(id)
		}
		return
	}
	peeking := a.peekOn && len(a.peekFiles) > 1 // 悬停窥视多图时 ← / → 换张，不动列表选择
	for _, step := range []struct {
		key ui.Key
		d   int
	}{{ui.KeyLeft, -1}, {ui.KeyRight, 1}} {
		if peeking && c.Shortcut(0, step.key) {
			a.peekStep(step.d)
			continue
		}
		if c.Shortcut(0, step.key) && len(a.notes) > 0 {
			next := a.selected + step.d
			if !a.focusList {
				next = 0
			}
			a.focusAt(next)
			a.chosen.Clear() // 左右导航即单选（⌘⏎ 可直发）
			a.chosen.Add(a.notes[a.selected].ID)
		}
	}
	cur, ok := a.current()
	if !ok || !a.focusList {
		return
	}
	if c.Shortcut(0, ui.KeySpace) {
		a.closeClipPeek("空格", false)
		a.spaceOpen(cur)
	}
	if c.Shortcut(0, ui.KeyX) {
		if a.chosen.Has(cur.ID) {
			a.chosen.Remove(cur.ID)
		} else {
			a.chosen.Add(cur.ID)
		}
	}
	if a.page == pageNotes && c.Shortcut(0, ui.KeyD) { // 剪贴条目没有「已完成」
		a.toggleDone(a.actionNotes())
	}
	if c.Shortcut(0, ui.KeyP) {
		a.toggleKept(a.actionNotes())
	}
	if c.Shortcut(0, ui.KeyEnter) { // 输入框聚焦时由它先处理回车
		a.startEdit()
	}
	if c.Shortcut(ui.Cmd, ui.KeyBackspace) {
		if r, pos, ok := a.store.Delete(cur.ID); ok {
			a.chosen.Remove(cur.ID)
			a.store.Trash([]store.Note{r}, a.now())
			a.showHUDStep("ok", trn("已删除 %d 条", 1), func() { _ = a.store.Restore(r, pos) })
		}
	}
}

// toggleDone / toggleKept：菜单和 d / p 键共用，作用于 ns 全部。有一张没标就都标上，全都标了才一起取消；气泡可撤销。
func (a *app) toggleDone(ns []store.Note) {
	if a.flipNotes(ns, func(n store.Note) bool { return n.Done }, a.store.SetDone, tr("已标记完成"), tr("已取消完成")) && len(ns) > 1 {
		a.chosen.Clear() // 标完就收进「已完成」了，不留看不见的勾选
	}
}

func (a *app) toggleKept(ns []store.Note) {
	on, off := tr("已设为常用"), tr("已取消常用")
	if a.page == pageClip {
		on, off = tr("已置顶"), tr("已取消置顶")
	}
	a.flipNotes(ns, func(n store.Note) bool { return n.Kept }, a.store.SetKept, on, off)
}

func (a *app) flipNotes(ns []store.Note, is func(store.Note) bool, set func(string, bool) error, on, off string) (want bool) {
	want = slices.ContainsFunc(ns, func(n store.Note) bool { return !is(n) })
	var hit []string
	for _, n := range ns {
		if is(n) != want && set(n.ID, want) == nil {
			hit = append(hit, n.ID)
		}
	}
	if len(hit) == 0 {
		return want
	}
	msg := off
	if want {
		msg = on
	}
	if len(hit) > 1 {
		msg += trn(" · %d 张", len(hit))
	}
	a.showHUDStep("ok", msg, func() {
		for _, id := range hit {
			_ = set(id, !want)
		}
	})
	return want
}

// focusAt：键盘焦点移到第 i 张（夹在范围内）。
func (a *app) focusAt(i int) {
	if len(a.notes) == 0 {
		return
	}
	a.focusList, a.kbFocus, a.kbReveal = true, true, true
	a.selected = max(0, min(i, len(a.notes)-1))
	a.kbPick.id, a.kbPick.at = a.notes[a.selected].ID, a.selected
}

// keepPick：列表重排后让键盘选中跟着原来那张走（上面插进新剪贴时不滑到旁边一张）；那张没了就留在原位置。
func (a *app) keepPick() {
	if !a.kbFocus || !a.focusList || a.kbPick.id == "" || a.kbPick.at != a.selected || len(a.notes) == 0 {
		return
	}
	if i, ok := a.noteIdx[a.kbPick.id]; ok {
		a.selected = i
	}
	a.selected = min(a.selected, len(a.notes)-1)
	a.kbPick.id, a.kbPick.at = a.notes[a.selected].ID, a.selected
}

// keyNotes：⌘⏎ / ⌘C 作用的条目——有勾选只算勾选；没有时取键盘选中、正高亮着的那条。
func (a *app) keyNotes() []store.Note {
	if a.chosen.Len() > 0 {
		return a.chosenNotes()
	}
	if !a.kbFocus {
		return nil
	}
	return a.actionNotes()
}

// revealY：内容里 y 起、高 h 的一行不在可视区时，滚到刚好露出整行；top 是上面要让出的高度，下面留 8。
func revealY(c *ui.Context, s *ui.ScrollState, y, h, view, top float32) {
	switch {
	case view <= 0:
		return
	case y-top < s.Y:
		s.Y = max(0, y-top)
	case y+h+8 > s.Y+view:
		s.Y = y + h + 8 - view
	default:
		return
	}
	c.Invalidate()
}

// navStop 是笔记页 ↑↓ 的一站：组头（i = -1）或 a.notes 里的第 i 张。
type navStop struct {
	sec string
	i   int
}

func (a *app) navStops() []navStop {
	var out []navStop
	i := 0
	add := func(g noteGroup, open bool) {
		out = append(out, navStop{g.sec.ID, -1})
		if open {
			for range g.open {
				out = append(out, navStop{g.sec.ID, i})
				i++
			}
		}
	}
	drawer := a.drawerMode() // 顺序同 reload 里的 a.notes：收件箱在底部抽屉里时排最后
	for _, g := range a.noteGroups {
		if !(drawer && g.sec.ID == store.SectionInbox) {
			add(g, !a.secShut(g.sec))
		}
	}
	if g, ok := a.inboxGroup(); ok && drawer && len(g.open)+len(g.done) > 0 {
		add(g, a.inboxDrawerOpen())
	}
	return out
}

// headOn：键盘正停在哪个组头上（没有返回空）。
func (a *app) headOn() string {
	if a.focusList || a.page != pageNotes || a.hbar() {
		return ""
	}
	return a.headFocus
}

func (a *app) focusHead(id string) {
	a.headFocus, a.focusList, a.kbFocus, a.kbReveal = id, false, false, true
}

// moveFocus：↑↓。笔记页组头也停；剪贴图片墙换排。
func (a *app) moveFocus(c *ui.Context, d int) {
	if a.page == pageNotes && !a.hbar() {
		stops := a.navStops()
		head := a.headOn()
		at := slices.IndexFunc(stops, func(s navStop) bool {
			if head != "" {
				return s.i < 0 && s.sec == head
			}
			return a.focusList && s.i == a.selected
		})
		if at < 0 && len(a.notes) == 0 && len(stops) > 0 { // 分组全收着：先停到第一个组头
			a.focusHead(stops[0].sec)
			return
		}
		if at >= 0 {
			if s := stops[max(0, min(at+d, len(stops)-1))]; s.i < 0 {
				a.focusHead(s.sec)
			} else {
				a.focusAt(s.i)
			}
			return
		}
	}
	switch {
	case !a.focusList: // 尚无焦点：落到第一张（同 Tauri idx=-1 → navIds[0]）
		a.focusAt(0)
	case a.page == pageClip && a.clipView == "image" && !a.hbar():
		cols, _ := a.clipWall(c)
		a.focusAt(wallStep(a.clipBandSizes(), cols, a.selected, d))
	default:
		a.focusAt(a.selected + d)
	}
}

// clipBandSizes：a.notes 按分段各有几条。
func (a *app) clipBandSizes() []int {
	var out []int
	last, bc := "", newBandClock(a.now())
	for i, n := range a.notes {
		if b := a.clipBandAt(n, bc); i == 0 || b != last {
			out, last = append(out, 0), b
		}
		out[len(out)-1]++
	}
	return out
}

// wallStep：图片墙里从第 sel 张上移 / 下移一排（d = ±1），同一列；那一排没这么多张就落到最后一张，到头不动。
func wallStep(bands []int, cols, sel, d int) int {
	var rows [][2]int // 每排的起点与张数
	start, cur := 0, 0
	for _, n := range bands {
		for i := 0; i < n; i += cols {
			if sel >= start+i {
				cur = len(rows)
			}
			rows = append(rows, [2]int{start + i, min(cols, n-i)})
		}
		start += n
	}
	next := cur + d
	if next < 0 || next >= len(rows) {
		return sel
	}
	return rows[next][0] + min(sel-rows[cur][0], rows[next][1]-1)
}

// openGroupByKey：展开这一组（其余收起，同点组头）并选中第一张。
func (a *app) openGroupByKey(id string) {
	a.kbEnter = id
	i := slices.IndexFunc(a.noteGroups, func(g noteGroup) bool { return g.sec.ID == id })
	switch {
	case i < 0:
	case id == store.SectionInbox && a.drawerMode():
		a.setDrawerOpen(true)
	case !a.secShut(a.noteGroups[i].sec):
	case a.searching():
		a.setSecShut(a.noteGroups[i].sec, false)
	default:
		a.openOnlySection(id) // 下一帧才展开，展开后由 commitFoldOnly 接着选中
		return
	}
	a.kbEntered(id)
}

// kbEntered：键盘展开的分组已经打开，选中它的第一张；空分组停在组头上。
func (a *app) kbEntered(id string) {
	if a.kbEnter != id {
		return
	}
	a.kbEnter = ""
	if i := slices.IndexFunc(a.notes, func(n store.Note) bool { return n.Section == id }); i >= 0 {
		a.focusAt(i)
	} else {
		a.focusHead(id)
	}
}

func (a *app) shutGroupByKey(id string) {
	if id == store.SectionInbox && a.drawerMode() {
		a.setDrawerOpen(false)
		return
	}
	if i := slices.IndexFunc(a.noteGroups, func(g noteGroup) bool { return g.sec.ID == id }); i >= 0 && !a.secShut(a.noteGroups[i].sec) {
		a.setSecShut(a.noteGroups[i].sec, true)
	}
}

func (a *app) switchSection(id string) {
	if a.section != id {
		a.section, a.selected = id, 0
		a.chosen.Clear()
		a.reload()
	}
}

// stepSection：⌥⌘← / →——打开上一组 / 下一组，输入框的目标分组跟着换。「剪贴板」不在笔记页，跳过。
func (a *app) stepSection(d int) {
	secs := a.noteSections()
	i := slices.IndexFunc(secs, func(s store.Section) bool { return s.ID == a.section })
	id := secs[(max(i, 0)+d+len(secs))%len(secs)].ID
	if a.noteFilter != "" && a.noteFilter != doneFilter { // 正「只看此组」：换成只看那一组
		a.pickNoteGroup(id)
	}
	a.switchSection(id)
	if !a.hbar() {
		a.openGroupByKey(id)
	}
}

func sectionName(s store.Section) string {
	switch s.ID {
	case store.SectionInbox:
		return tr("收件箱")
	case store.SectionClipboard:
		return tr("剪贴板")
	}
	return s.Name
}

// enterAskBar：方案为「每次发送前确认」时，粘贴前问一次是否按回车。
func (a *app) enterAskBar(c *ui.Context) {
	t := c.Theme()
	ui.Column(c).Padding(10, 12).Gap(8).Radius(12).Background(t.Accent.Alpha(0.08)).Border(1, t.Accent.Alpha(0.3)).Key("enter-ask").Children(func() {
		ui.Text(c, fmt.Sprintf(tr("粘贴到 %s 后按回车发送？"), a.target.Name)).FontSize(12).Wrap()
		ui.Row(c).Gap(6).Children(func() {
			notes, tmpl := a.enterAsk, a.enterTmpl
			if btnOf(c, tr("粘贴并回车")).Clicked() {
				a.enterAsk = nil
				a.deliver(notes, true, tmpl)
			}
			if btnOf(c, tr("仅粘贴")).Clicked() {
				a.enterAsk = nil
				a.deliver(notes, false, tmpl)
			}
			if btnOf(c, tr("取消")).Clicked() {
				a.cancelEnterAsk()
			}
		})
	})
}

func (a *app) cardMenu(c *ui.Context, m *ui.Menu, i int, n store.Note) {
	// 同 Tauri NoteCard：被右键的卡本身在勾选集合里（≥2）才走批量；否则只作用于这一张，勾选集合保持不动
	multi := a.chosen.Len() > 1 && a.chosen.Has(n.ID)
	if !multi {
		if i >= 0 { // 折叠的「已完成」、收起分组的速览里那张不在可见列表里（-1）：不动键盘焦点
			a.selected = i
		}
		a.menuTarget = &n
		defer func() { a.menuTarget = nil }()
	}
	isClip := n.Section == store.SectionClipboard
	isImage := n.Kind == "image" || len(n.MediaFiles()) > 0
	// 骨架同 Tauri（方案 A）：多选先给合并与移动 → 发送区 → 常用区 → 整理 / 转换与导出二级菜单 → 回复关联 → 删除；
	// 发送、常用、整理、转换各区的显隐与顺序来自设置「卡片右键菜单」。
	parts := store.PartitionMenu(a.store.Settings().ContextMenu, isClip)
	if multi { // 同 Tauri：多选菜单顶部标「已选 N 项」
		m.Item(fmt.Sprintf(tr("已选 %d 项"), a.chosen.Len())).Disabled(true)
	}
	mergeN := a.chosen.Len()
	if !a.chosen.Has(n.ID) {
		mergeN++
	}
	if mergeN >= 2 {
		// 合并用「勾选 ∪ 当前卡」（同 Tauri NoteCard mergeIds）
		if m.Item(trn("合并笔记 ×%d", mergeN)).Chosen() {
			a.withChosenPlus(n, func() { a.mergeChosen(c) })
		}
	}
	if multi {
		if slices.Contains(parts["main"], "move") || slices.Contains(parts["organize"], "move") {
			a.menuEntry(c, m, "move", n, multi, isClip, isImage)
		}
		m.Separator()
	}
	section := func(m *ui.Menu, ids []string) {
		for _, id := range ids {
			if !(multi && id == "move") { // 多选时已提到合并之后
				a.menuEntry(c, m, id, n, multi, isClip, isImage)
			}
		}
	}
	section(m, parts["send"])
	a.fuseSendMenu(m, a.chosenNotes) // 融合里：发到 ▸ 各格（fusion_sendto.go）
	m.Separator()
	section(m, parts["main"])
	if f := a.fuse; f != nil && f.open && isFuseAI(f.cur.Bundle) && !multi && !isClip && !n.Blur && !a.sectionBlurred(n.Section) && strings.TrimSpace(n.Text) != "" {
		if m.Item(trAs("关联提问补全…", "Link to question completion…")).Chosen() {
			a.fuseToolsOpen(false)
			if f.tools.visible {
				a.fuseRuleEdit(store.FusionRule{Kind: fuseAnswer, Note: n.ID})
			}
		}
	}
	if files := n.MediaFiles(); len(files) > 0 && !multi { // 原生版图片工具（Tauri 在预览窗里）：一张直接作用，多张（多图 / 图文卡）选哪一张
		m.Separator()
		tool := func(label string, do func(string)) {
			if len(files) == 1 {
				if m.Item(label).Chosen() {
					do(files[0])
				}
				return
			}
			m.Submenu(label, func(sm *ui.Menu) {
				for i, f := range files {
					label := fmt.Sprintf(tr("图片 %d"), i+1)
					if alt := n.AltOf(f); alt != "" {
						label += " · " + clipRunes(alt, 16)
					}
					if sm.Item(label).Chosen() {
						do(f)
					}
				}
			})
		}
		tool(tr("钉到屏幕"), a.pinImageFile)
		tool(tr("编辑图片…"), func(f string) { annotateFileFn(a, n, f) }) // 标注 / 裁剪 / 打码（打码窗已并进来）
	}
	m.Separator()
	if len(parts["organize"]) > 0 {
		m.Submenu(tr("整理"), func(sm *ui.Menu) { section(sm, parts["organize"]) })
	}
	aiPolish := n.Kind != "image" && !multi
	if len(parts["convert"]) > 0 || aiPolish {
		m.Submenu(tr("转换与导出"), func(sm *ui.Menu) {
			section(sm, parts["convert"])
			if aiPolish {
				sm.Submenu("AI", func(am *ui.Menu) {
					for _, act := range a.allAIActions() {
						if am.Item(tr(act.label)).Chosen() {
							a.runAI(n, act)
						}
					}
				})
			}
		})
	}
	if !multi {
		a.replyMenu(m, n)
	}
	if !multi && n.SendCount > 0 { // 一阵子集中用过的卡在「发送最多」里一直靠前：手动降下去
		if m.Item(fmt.Sprintf(tr("清零发送次数（%d）"), n.SendCount)).Chosen() {
			id := n.ID
			if prev, err := a.store.SetSendCount(id, 0); err == nil {
				a.showHUDUndo("ok", tr("已清零发送次数"), func() { _, _ = a.store.SetSendCount(id, prev) })
			}
		}
	}
	if isClip && !multi { // 剪贴行：粘贴为…（C1）；就地「不再记录这个应用」/ 暂停记录（A5）
		if len(pasteOptions(n)) > 0 && m.Item(tr("粘贴为…")).Shortcut(ui.Alt, ui.KeyEnter).Chosen() {
			a.openPasteAs(n)
		}
		m.Separator()
		a.clipRecordMenu(m, n)
	}
	m.Separator()
	del := tr("删除")
	if multi {
		del += fmt.Sprintf(tr(" %d 项"), a.chosen.Len())
	}
	if m.Item(del).Chosen() {
		a.deleteSelected(c)
	}
	if !multi { // 就地定制：从菜单本身进入它的设置（设置 → 窗口与外观 → 右键菜单）
		m.Separator()
		if m.Item(tr("自定义此菜单…")).Chosen() {
			a.setJump = "右键菜单"
			a.openSettings()
		}
	}
}

// withChosenPlus：临时把 n 并进勾选集合执行 fn（合并、复制列表用「勾选 ∪ 当前卡」）。
func (a *app) withChosenPlus(n store.Note, fn func()) {
	saved := a.menuTarget
	a.menuTarget = nil
	added := !a.chosen.Has(n.ID)
	if added {
		a.chosen.Add(n.ID)
	}
	fn()
	if added {
		a.chosen.Remove(n.ID)
	}
	a.menuTarget = saved
}

// menuEntry 渲染一项可配置的右键菜单（同 Tauri NoteCard renderMenuItem）；卡片类型不适用时不出。
func (a *app) menuEntry(c *ui.Context, m *ui.Menu, id string, n store.Note, multi, isClip, isImage bool) {
	count := ""
	if multi {
		count = fmt.Sprintf(tr(" %d 项"), a.chosen.Len())
	}
	single := !multi
	switch id {
	case "preview":
		if !single {
			return
		}
		if link := noteLink(n); link != "" {
			if m.Item(tr("打开链接")).Chosen() {
				_ = exec.Command("/usr/bin/open", link).Start()
			}
			if n.Kind == "link" && n.URL != "" && m.Item(tr("确认获取链接预览…")).Chosen() {
				a.confirmFetchLink(n)
			}
			return
		}
		if n.Kind == "image" && n.ImageFile != "" {
			return // 图片卡不出预览（Space / 双击是主入口，同 Tauri）
		}
		if m.Item(tr("预览")).Chosen() {
			a.openDetail(n)
		}
		if a.fuse != nil && m.Item(tr("在独立窗口打开")).Chosen() { // 融合开着时「预览」停进融合；这里照旧开浮在上面的独立窗口
			openDetailSoloFn(a, n)
		}
	case "send":
		label := tr("发送到对话")
		if isClip {
			label = tr("发送 / 添加")
		}
		if m.Item(label + count).Chosen() {
			a.sendSelected()
		}
	case "send-preflight":
		if m.Item(tr("检查后发送…") + count).Chosen() {
			a.checkSend(a.chosenNotes())
		}
	case "send-template":
		a.templateMenu(m, tr("用模板发送"), a.chosenNotes)
	case "copy": // 同 Tauri：多选时仍在，作用于被右键的这张
		if m.Item(tr("复制原文（不脱敏）")).Chosen() {
			a.copyNote(n)
		}
	case "copy-list":
		plus := a.chosen.Len()
		if !a.chosen.Has(n.ID) {
			plus++
		}
		lc := ""
		if plus > 1 {
			lc = fmt.Sprintf(tr(" %d 项"), plus)
		}
		if m.Item(tr("复制原文为列表（不脱敏）") + lc).Chosen() {
			a.withChosenPlus(n, a.copyChosenAsList)
		}
	case "vault":
		if !isClip && n.Kind != "secret" && m.Item(tr("存进笔记库")+count).Chosen() {
			a.saveToVault(a.chosenNotes())
		}
	case "export":
		if !isClip && n.Kind != "secret" && m.Item(tr("导出笔记包…")+count).Chosen() {
			a.exportNotes(a.chosenNotes())
		}
	case "edit":
		if single && n.Kind != "image" && m.Item(tr("编辑")).Chosen() { // 同 Tauri：纯图片卡右键不给「编辑」（2026-08-27）；图文组合卡照常可编辑
			a.editInDetail(n)
		}
	case "ocr":
		if single && n.Kind == "image" && n.ImageFile != "" && m.Item(tr("识别文字 (OCR)")).Chosen() {
			a.ocrNote(n)
		}
	case "done":
		label := tr("标记完成")
		if !slices.ContainsFunc(a.chosenNotes(), func(x store.Note) bool { return !x.Done }) {
			label = tr("取消完成")
		}
		if m.Item(label + count).Chosen() {
			a.toggleDone(a.chosenNotes())
		}
	case "keep":
		label := tr("设为常用 · 发送后保留")
		kept := !slices.ContainsFunc(a.chosenNotes(), func(x store.Note) bool { return !x.Kept })
		switch {
		case isClip && kept:
			label = tr("取消置顶")
		case isClip:
			label = tr("置顶 · 不被清理")
		case kept:
			label = tr("取消常用")
		}
		if m.Item(label + count).Chosen() {
			a.toggleKept(a.chosenNotes())
		}
	case "blur":
		label := tr("模糊内容")
		if n.Blur {
			label = tr("取消模糊")
		}
		if m.Item(label).Chosen() {
			a.toggleBlur(n)
		}
	case "rename":
		if single && m.Item(tr("重命名…")).Chosen() {
			a.titleEditID, a.titleText = n.ID, n.Title
		}
	case "tags":
		full := len(n.Tags) >= 8 // 同 Tauri：满 8 个后未选的标签与「新标签…」置灰
		m.Submenu(tr("标签"), func(sm *ui.Menu) {
			for _, t := range a.store.AllTags() {
				on := slices.Contains(n.Tags, t)
				if sm.Item(t).Checked(on).Disabled(full && !on).Chosen() {
					tags := slices.Clone(n.Tags)
					if slices.Contains(tags, t) {
						tags = slices.DeleteFunc(tags, func(x string) bool { return x == t })
					} else if len(tags) < 8 {
						tags = append(tags, t)
					}
					_ = a.store.SetTags(n.ID, tags)
				}
			}
			sm.Separator()
			if sm.Item(tr("新标签…")).Disabled(full).Chosen() {
				a.tagEditID, a.tagText = n.ID, ""
			}
		})
	case "to-task":
		if !isImage && m.Item(tr("转为任务")).Chosen() {
			a.convertToTask(n, "", nil, tr("已转为任务"))
		}
	case "ai-to-task":
		if !isImage && m.Item(tr("AI 转任务")).Chosen() {
			a.noteToTaskAI(n)
		}
	case "ai-title":
		if single && n.Kind != "image" && m.Item(tr("AI 起标题")).Chosen() {
			a.suggestTitle(n)
		}
	case "move":
		label := tr("移动到")
		if isClip {
			label = tr("移入笔记分组")
		}
		m.Submenu(label, func(sm *ui.Menu) {
			for _, s := range a.store.Sections() {
				if isClip && s.ID != store.SectionClipboard && sm.Item(sectionName(s)).Chosen() {
					a.moveClipsTo(a.clipMoveTargets(n), s.ID)
					continue
				}
				if !isClip && s.ID != n.Section && s.ID != store.SectionClipboard && sm.Item(sectionName(s)).Chosen() {
					a.moveNotesTo(a.dragNotes(n.ID), s.ID)
					a.chosen.Clear()
				}
			}
		})
	}
}

// spaceOpen 是 Space 的动作（物件行点物件同效）：链接卡打开网页；其余开关详情窗（同 Tauri toggleNoteDetail：同一张卡再按收起）。
func (a *app) spaceOpen(n store.Note) {
	if link := noteLink(n); n.Kind == "link" && link != "" {
		_ = exec.Command("/usr/bin/open", link).Start()
	} else if a.detailWin != nil && a.detailWin.IsVisible() && a.detail.id == n.ID {
		a.detailWin.Hide()
	} else {
		a.openDetail(n)
	}
}

// noteLink：链接卡的 URL，或正文本身就是一个 http(s) 链接。
func noteLink(n store.Note) string {
	raw := n.URL
	if raw == "" {
		raw = strings.TrimSpace(n.Text)
	}
	if strings.ContainsAny(raw, " \n") {
		return ""
	}
	if u, err := url.Parse(raw); err == nil && (u.Scheme == "http" || u.Scheme == "https") && u.Host != "" {
		return u.String()
	}
	return ""
}
