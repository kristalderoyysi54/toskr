package main

import (
	"encoding/json"
	"fmt"
	"maps"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"unicode"
	"unicode/utf8"

	"github.com/egoist/mygo/ui"

	"github.com/toskr/native/internal/diag"
	"github.com/toskr/native/internal/macos"
)

// 命名组合：用户给融合起名存下的多份组合，随时切换（用户 2026-12-17）。存在 fusion-sets.json，与上次融合、默认组合同目录，
// 同样只在本机、不加密。与那两份不同，这里记下各窗口存时的标题：同一应用开着几个窗口（几个终端）时，打开组合能按标题认出各是哪个。

type fuseNamedSet struct {
	Name   string
	Titles []string `json:",omitempty"` // 与 Set.Members 逐项对应；存时暂时不在的成员为空
	Roles  []string `json:",omitempty"` // 派给它的用途（fuseRole*），可以兼任：记在组合身上，改名、覆盖都不断。磁盘上以 fusion-roles.json 为准
	Set    fuseSet
}

// 组合的用途。一种用途只派给一份组合。
const (
	fuseRoleWork = "work" // 秒切工作台切到它
	fuseRoleFlow = "flow" // 开始专注时切到它

	fuseRoleDefault = "default" // 融合按钮先打开它
)

const fuseNameMax = 30 // 组合名最多几个字（菜单一行放得下）

func fuseSetsPath() string { return filepath.Join(filepath.Dir(fuseRestorePath()), "fusion-sets.json") }

// fuseReadSets：读命名组合；坏的一项只略过它，不丢整份。
func fuseReadSets(path string) []*fuseNamedSet {
	raw, err := os.ReadFile(path)
	var sets []*fuseNamedSet
	if err != nil || json.Unmarshal(raw, &sets) != nil {
		return nil
	}
	return slices.DeleteFunc(sets, func(s *fuseNamedSet) bool {
		return s == nil || strings.TrimSpace(s.Name) == "" || len(s.Set.Members) == 0 || len(s.Set.Members) > fuseMaxSlots ||
			slices.ContainsFunc(s.Set.Members, func(m fuseMember) bool { return m.Bundle == "" })
	})
}

func fuseWriteSets(path string, sets []*fuseNamedSet) error {
	if len(sets) == 0 {
		if err := os.Remove(path); !os.IsNotExist(err) {
			return err
		}
		return nil
	}
	raw, _ := json.Marshal(sets)
	if err := os.WriteFile(path+".tmp", raw, 0600); err != nil {
		return err
	}
	return os.Rename(path+".tmp", path)
}

// 用途另存一份在 fusion-roles.json：旧版应用不认识 Roles，它重写 fusion-sets.json 时会把这个字段丢掉（用途 → 组合名）。
type fuseRoleFile struct {
	Version int               `json:"version"`
	Roles   map[string]string `json:"roles"`
}

const fuseRoleVersion = 1

func fuseRolesPath() string {
	return filepath.Join(filepath.Dir(fuseRestorePath()), "fusion-roles.json")
}

// fuseReadRoles：按 fusion-roles.json 改写 sets 的用途。没有这份文件（或坏了）时沿用组合里记的，found = false。
// 文件里记着、却没有那个名字的组合：用途仍照组合里记的（改名改到一半崩溃时两份会差一个名字）。
func fuseReadRoles(path string, sets []*fuseNamedSet) (found bool) {
	raw, err := os.ReadFile(path)
	var file fuseRoleFile
	if err != nil || json.Unmarshal(raw, &file) != nil || file.Version < 1 {
		return false
	}
	named := func(name string) int {
		return slices.IndexFunc(sets, func(s *fuseNamedSet) bool { return strings.EqualFold(s.Name, name) })
	}
	for _, s := range sets {
		s.Roles = slices.DeleteFunc(s.Roles, func(r string) bool { name, ok := file.Roles[r]; return !ok || named(name) >= 0 })
	}
	for _, r := range slices.Sorted(maps.Keys(file.Roles)) {
		if i := named(file.Roles[r]); i >= 0 {
			sets[i].Roles = append(sets[i].Roles, r)
		}
	}
	return true
}

func fuseWriteRoles(path string, sets []*fuseNamedSet) error {
	file := fuseRoleFile{Version: fuseRoleVersion, Roles: map[string]string{}}
	for _, s := range sets {
		for _, r := range s.Roles {
			file.Roles[r] = s.Name
		}
	}
	_, set := file.Roles[fuseRoleDefault]
	if _, err := os.Stat(fuseDefaultPath()); !set && err == nil {
		file.Roles[fuseRoleDefault] = "" // 旧的默认组合已经并进来过，用户又取消了「默认」：下次不再并一次
	}
	if len(file.Roles) == 0 {
		if err := os.Remove(path); !os.IsNotExist(err) {
			return err
		}
		return nil
	}
	raw, _ := json.Marshal(file)
	return fuseReplaceFile(path, raw)
}

func (a *app) fuseNamedSets() []*fuseNamedSet {
	if a.namedSets == nil {
		a.namedSets = fuseReadSets(fuseSetsPath())
		if a.namedSets == nil {
			a.namedSets = []*fuseNamedSet{}
		}
		read := fuseReadRoles(fuseRolesPath(), a.namedSets)
		a.fuseMergeDefault() // 要在补写用途文件之前：写过就算并过了
		if !read && slices.ContainsFunc(a.namedSets, func(s *fuseNamedSet) bool { return len(s.Roles) > 0 }) {
			if err := fuseWriteRoles(fuseRolesPath(), a.namedSets); err != nil { // 只记在组合里的：补上单独那份
				diag.Push("融合: 组合用途没写成: %v", err)
			}
		}
	}
	return a.namedSets
}

// fuseMergeDefault：1.1.x 及更早的默认组合单独存在 fusion-default.json、没有名字：并进组合列表一次，叫「默认」。旧文件留着。
func (a *app) fuseMergeDefault() {
	set := fuseReadSet(fuseDefaultPath())
	var file fuseRoleFile
	if raw, err := os.ReadFile(fuseRolesPath()); err == nil {
		_ = json.Unmarshal(raw, &file)
	}
	if _, done := file.Roles[fuseRoleDefault]; done || len(set.Members) == 0 || a.fuseRoleSet(fuseRoleDefault) != nil {
		return
	}
	name := trAs("默认", "Default")
	for i := 2; a.fuseNamedIndex(name) >= 0; i++ {
		name = trAs("默认", "Default") + " " + itoa(i)
	}
	if a.fuseCommitSets(append(slices.Clone(a.namedSets), &fuseNamedSet{Name: name, Roles: []string{fuseRoleDefault}, Set: *set}), "并入默认组合") {
		diag.Push("融合: 旧的默认组合并进了组合列表（%d 个窗口）", len(set.Members))
	}
}

// fuseNamedIndex：名为 name 的组合在第几个（不分大小写）；没有 -1。
func (a *app) fuseNamedIndex(name string) int {
	return slices.IndexFunc(a.fuseNamedSets(), func(s *fuseNamedSet) bool { return strings.EqualFold(s.Name, name) })
}

func (a *app) fuseCommitSets(sets []*fuseNamedSet, what string) bool {
	old := a.fuseNamedSets()
	err := fuseWriteRoles(fuseRolesPath(), sets)
	if err == nil {
		if err = fuseWriteSets(fuseSetsPath(), sets); err != nil {
			_ = fuseWriteRoles(fuseRolesPath(), old) // 组合没写成：用途也退回去
		}
	}
	if err != nil {
		diag.Push("融合: 命名组合没写成（%s）: %v", what, err)
		a.showHUD("warn", trAs("未能保存组合", "Could not save the set"))
		return false
	}
	a.namedSets = sets
	a.bossKeySync()
	a.fuseDigitsSync()
	return true
}

// fuseNameIssue：name 不能用作组合名的原因；except 是正在改名的那份的原名（改成自己不算重名）。
func (a *app) fuseNameIssue(name, except string) string {
	switch {
	case name == "":
		return trAs("请输入组合名称", "Enter a name")
	case utf8.RuneCountInString(name) > fuseNameMax:
		return fmt.Sprintf(trAs("名称最多 %d 个字", "Use %d characters or fewer"), fuseNameMax)
	case except != "" && !strings.EqualFold(name, except) && a.fuseNamedIndex(name) >= 0:
		return trAs("名称已被使用，请换个名称", "This name is taken. Try another.")
	}
	return ""
}

// fuseSaveNamed：把现在这份融合存为名为 name 的组合；同名覆盖原位置，新名字排到最后。titles 是刚取的各窗口标题（窗口号 → 标题）。
func (a *app) fuseSaveNamed(name string, titles map[uint32]string) bool {
	f := a.fuse
	set, ts, ok := a.fuseCurrentSetTitled(titles)
	if !ok {
		return false
	}
	ns := &fuseNamedSet{Name: name, Set: set, Titles: ts}
	sets := slices.Clone(a.fuseNamedSets())
	verb := "存为"
	var old *fuseNamedSet
	if i := a.fuseNamedIndex(name); i >= 0 {
		old = sets[i]
		ns.Roles = sets[i].Roles
		sets[i], verb = ns, "覆盖"
	} else {
		sets = append(sets, ns)
	}
	if !a.fuseCommitSets(sets, verb) {
		return false
	}
	f.named = name
	diag.Push("融合: %s命名组合（%d 个窗口，共 %d 份）", verb, len(set.Members), len(sets)) // 名字、标题是用户内容：不进日志
	if old == nil {
		a.showHUD("ok", fmt.Sprintf(trAs("已存为组合「%s」", "Saved as “%s”"), name))
		return true
	}
	a.showHUDUndo("ok", fmt.Sprintf(trAs("已更新组合「%s」", "Updated “%s”"), name), func() {
		i := a.fuseNamedIndex(name)
		if i < 0 {
			return
		}
		back := slices.Clone(a.fuseNamedSets())
		cp := *old
		cp.Name, cp.Roles = back[i].Name, back[i].Roles
		back[i] = &cp
		if a.fuseCommitSets(back, "撤销更新") {
			diag.Push("融合: 撤销更新命名组合")
		}
	})
	return true
}

// fuseUpdateNamed：把现在的窗口存回 name。先取一遍各窗口现在的标题（要问各应用，不在界面线程）。
func (a *app) fuseUpdateNamed(name string) {
	f, h := a.fuse, a.fuseDragHost()
	fuseAsync(func() {
		titles := map[uint32]string{}
		for _, w := range h.Windows() {
			titles[w.ID] = w.Title
		}
		a.onMain(func() {
			if a.fuse == f && strings.EqualFold(f.named, name) {
				a.fuseSaveNamed(name, titles)
				if a.panel != nil {
					a.panel.Invalidate()
				}
			}
		})
	})
}

// fuseSetChanged：现在的窗口和 ns 存的不一样（加了、移走了、换了顺序或横排）。当前选中哪一扇、在看哪一页不算。
func (a *app) fuseSetChanged(ns *fuseNamedSet) bool {
	set, ok := a.fuseCurrentSet()
	return ok && !set.sameWindows(&ns.Set)
}

// fuseSetNow：ns 是打开着的那份组合；changed = 和存的不一样了。
func (a *app) fuseSetNow(ns *fuseNamedSet) (cur, changed bool) {
	cur = a.fuse != nil && a.fuse.named != "" && strings.EqualFold(a.fuse.named, ns.Name)
	return cur, cur && a.fuseSetChanged(ns)
}

// fuseRenameNamed：改名；返回不能改的原因（空 = 改好了）。
func (a *app) fuseRenameNamed(old, name string) string {
	name = strings.TrimSpace(name)
	if issue := a.fuseNameIssue(name, old); issue != "" {
		return issue
	}
	i := a.fuseNamedIndex(old)
	if i < 0 || name == a.fuseNamedSets()[i].Name {
		return ""
	}
	sets := slices.Clone(a.fuseNamedSets())
	cp := *sets[i]
	cp.Name = name
	sets[i] = &cp
	if !a.fuseCommitSets(sets, "改名") {
		return trAs("未能保存组合", "Could not save the set")
	}
	if f := a.fuse; f != nil && strings.EqualFold(f.named, old) {
		f.named = name
	}
	diag.Push("融合: 命名组合改名（第 %d 份）", i+1)
	return ""
}

// fuseDeleteNamed：删掉一份，气泡里可撤销（放回原来的位置）。
func (a *app) fuseDeleteNamed(name string) {
	i := a.fuseNamedIndex(name)
	if i < 0 {
		return
	}
	sets := slices.Clone(a.fuseNamedSets())
	gone := sets[i]
	if !a.fuseCommitSets(slices.Delete(sets, i, i+1), "删除") {
		return
	}
	if f := a.fuse; f != nil && strings.EqualFold(f.named, name) {
		f.named = ""
	}
	diag.Push("融合: 删除命名组合（第 %d 份）", i+1)
	a.showHUDUndo("info", fmt.Sprintf(trAs("已删除组合「%s」", "Deleted “%s”"), gone.Name), func() {
		if a.fuseNamedIndex(gone.Name) >= 0 {
			return
		}
		back := slices.Clone(a.fuseNamedSets())
		cp := *gone
		cp.Roles = slices.DeleteFunc(slices.Clone(gone.Roles), func(r string) bool { return a.fuseRoleSet(r) != nil }) // 这期间用途派给了别的组合
		if a.fuseCommitSets(slices.Insert(back, min(i, len(back)), &cp), "撤销删除") {
			diag.Push("融合: 撤销删除命名组合")
		}
	})
}

// fuseRoleSet：派了用途 role 的那份组合；没有为 nil。
func (a *app) fuseRoleSet(role string) *fuseNamedSet {
	if i := slices.IndexFunc(a.fuseNamedSets(), func(s *fuseNamedSet) bool { return slices.Contains(s.Roles, role) }); i >= 0 {
		return a.fuseNamedSets()[i]
	}
	return nil
}

// fuseAssignRole：把用途 role 派给名为 name 的组合，原来那份让出来；name 为空 = 谁都不派。
func (a *app) fuseAssignRole(role, name string) bool {
	sets := slices.Clone(a.fuseNamedSets())
	changed := false
	for i, s := range sets {
		want := name != "" && strings.EqualFold(s.Name, name)
		if want == slices.Contains(s.Roles, role) {
			continue
		}
		cp := *s
		cp.Roles = slices.DeleteFunc(slices.Clone(s.Roles), func(r string) bool { return r == role })
		if want {
			cp.Roles = append(cp.Roles, role)
		}
		sets[i], changed = &cp, true
	}
	return !changed || a.fuseCommitSets(sets, "派用途 "+role)
}

// fuseOpenNamed：打开一份命名组合。融合开着时先把现在的窗口放回原位，放完再打开它（同撤销退出）。
// 打开不了的情况（有发送在进行、窗口还在放回、没授权）先拦下：不能把现在的融合拆了却什么也没打开。
func (a *app) fuseOpenNamed(ns *fuseNamedSet) {
	if a.fuseBatchRefused() {
		return
	}
	if !a.fuseDragHost().Trusted() {
		a.showHUD("warn", tr("融合需要辅助功能授权"))
		return
	}
	cp := *ns
	cp.Set.Members = slices.Clone(ns.Set.Members)
	f := a.fuse
	if f == nil {
		diag.Push("融合: 打开命名组合（%d 个窗口）", len(cp.Set.Members))
		a.fuseStartBatchWith(&cp.Set, true, &cp)
		return
	}
	cur, changed := a.fuseSetNow(ns)
	if cur && !changed {
		a.showHUD("info", trAs("已经是这个组合", "Already in this set"))
		return
	}
	diag.Push("融合: 切换到命名组合（%d 个窗口），先放回现在的 %d 个", len(cp.Set.Members), len(f.slots))
	k := a.fuseKeepNow()
	k.same = cur
	a.fuseExit("切换组合")
	a.fuseAfterGiving(func() {
		if a.fuse == nil {
			a.fuseBack = k
			a.fuseStartBatchWith(&cp.Set, true, &cp)
			a.fuseBack = nil
		}
	})
}

// fuseTitleMatch：同一应用的成员 idx 按存时的标题认窗口 ws，认出的写进 matched，返回没被认走的窗口。
// 每个成员只在「最像的窗口唯一、且这个窗口最像的成员也是它」时才认，拿不准的留给用户勾选。
func fuseTitleMatch(idx []int, titles []string, ws []macos.Win, matched []macos.Win) []macos.Win {
	left := slices.Clone(ws)
	for _, i := range idx {
		best, bestN, tie := -1, 0, false
		for j, w := range left {
			switch n := fuseTitleScore(titles[i], w.Title); {
			case n > bestN:
				best, bestN, tie = j, n, false
			case n == bestN && n > 0:
				tie = true
			}
		}
		if best < 0 || tie {
			continue
		}
		rival := slices.ContainsFunc(idx, func(o int) bool { // 另一个还没认的成员和这个窗口一样像：让用户选
			return o != i && matched[o].ID == 0 && fuseTitleScore(titles[o], left[best].Title) >= bestN
		})
		if rival {
			continue
		}
		matched[i] = left[best]
		left = slices.Delete(left, best, best+1)
	}
	return left
}

// fuseTitleScore：存时的标题与现在的窗口标题有多像。一字不差最高；否则数共有的词（按空格和常见分隔符切开、
// 不分大小写、两个字以上才算）——编辑器、终端的标题会随打开的文件变，项目名那一段通常不变。
func fuseTitleScore(saved, now string) int {
	if saved == "" || now == "" {
		return 0
	}
	if saved == now {
		return 1000
	}
	words := func(s string) map[string]bool {
		out := map[string]bool{}
		for _, w := range strings.FieldsFunc(strings.ToLower(s), func(r rune) bool {
			return unicode.IsSpace(r) || strings.ContainsRune("—–-·•|/\\:()[]", r)
		}) {
			if utf8.RuneCountInString(w) >= 2 {
				out[w] = true
			}
		}
		return out
	}
	have, n := words(now), 0
	for w := range words(saved) {
		if have[w] {
			n++
		}
	}
	return n
}

// fuseNamedMenu：「切换到组合」「打开组合」子菜单：各组合（当前那份打勾）+ 管理。
func (a *app) fuseNamedMenu(m *ui.Menu) {
	for i, ns := range a.fuseNamedSets() {
		cur, changed := a.fuseSetNow(ns)
		line := a.fuseSetLine(i, ns)
		if changed {
			line = trAs("有改动，再选一次就还原", "Changed. Choose again to restore.")
		}
		it := m.Item(ns.Name).ID("set-" + itoa(i)).Subtitle(line).Checked(cur)
		if it.Chosen() { // 会退出融合、挪窗口：等这一帧画完
			fuseAsync(func() { a.onMain(func() { a.fuseOpenNamed(ns) }) })
		}
	}
	m.Separator()
	if m.Item(trAs("管理组合…", "Manage sets…")).Chosen() {
		fuseAsync(func() { a.onMain(func() { a.fuseNameOpen(false) }) }) // 会展开面板：等这一帧画完
	}
}

// fuseSetSummary：「3 个窗口 · Ghostty、Codex」。
func fuseSetSummary(set *fuseSet) string {
	var names []string
	for _, m := range set.Members {
		if !slices.Contains(names, m.App) {
			names = append(names, m.App)
		}
	}
	return fmt.Sprintf(trAs("%d 个窗口", "%d windows"), len(set.Members)) + " · " + joinNames(names)
}

type fuseNameDraft struct {
	save         bool              // 顶上有「存当前融合」一栏（从「存为组合…」进来）
	name, issue  string            // 存为的名字与问题
	titles       map[uint32]string // 打开时现取的各窗口标题（加入时记的标题可能早变了）
	editing      string            // 正在改名的那份（原名）
	rename, nerr string            // 改名输入框里的字与问题
}

// fuseNameOpen：在面板里打开「窗口组合」页。save：顶上带「存当前融合」（只在融合开着时）。
func (a *app) fuseNameOpen(save bool) {
	if a.batch != nil {
		return
	}
	d := &fuseNameDraft{save: save && a.fuse != nil}
	if f := a.fuse; f != nil {
		d.name = f.named
		a.fuseSetOpen(true)
	}
	a.fuseNaming, a.shelf.view = d, nil
	diag.Push("融合: 打开组合页（存为=%v，已有 %d 份）", d.save, len(a.fuseNamedSets()))
	if d.save {
		h := a.fuseDragHost()
		fuseAsync(func() { // 要问各应用：不在界面线程
			ws := h.Windows()
			a.onMain(func() {
				if a.fuseNaming != d {
					return
				}
				d.titles = map[uint32]string{}
				for _, w := range ws {
					d.titles[w.ID] = w.Title
				}
			})
		})
	}
	if a.panel != nil {
		a.panel.Focus()
		a.panel.Invalidate()
	}
}

func (a *app) fuseNameView(c *ui.Context, k tokens) {
	d := a.fuseNaming
	if d.save && a.fuse == nil { // 融合在这期间关了：只剩管理
		d.save = false
	}
	sets := a.fuseNamedSets()
	closeView := false
	if c.Shortcut(0, ui.KeyEscape) {
		if d.editing != "" {
			d.editing = ""
		} else {
			closeView = true
		}
	}
	title := trAs("窗口组合", "Window sets")
	if d.save {
		title = trAs("存为组合", "Save as set")
	}
	ui.Column(c).Fill().Padding(14).Gap(10).Key("fuse-sets").Children(func() {
		ui.Row(c).AlignItems(ui.Center).Height(22).Gap(6).DragWindow().Children(func() {
			licon(c, "layers", 16, k.fg)
			text(c, title, 14, 20, 600, k.fg).Grow(1).Basis(0).SingleLine()
			label := tr("取消")
			if !d.save {
				label = trAs("完成", "Done")
			}
			if reviewLink(c, k, "fuse-sets-close", label) {
				closeView = true
			}
		})
		if d.save {
			a.fuseNameSaveForm(c, k, d)
		}
		if len(sets) == 0 {
			if !d.save {
				text(c, trAs("还没有存过组合。融合时在融合选项里选「存为组合…」。", "No saved sets yet. While in Fusion, choose “Save as set…” in Fusion options."), 11, 16, 400, k.muted).Wrap()
			}
			return
		}
		text(c, fmt.Sprintf(trAs("已存的组合 · %d", "Saved sets · %d"), len(sets)), 11, 16, 600, k.muted).SingleLine()
		ui.Scroll(c).FillWidth().Grow(1).Basis(0).Scrollbars(false).Children(func() {
			ui.Column(c).FillWidth().Gap(3).Children(func() {
				for i, ns := range sets {
					if a.fuseNameRow(c, k, d, i, ns) {
						closeView = true
					}
				}
			})
		})
	})
	if closeView && a.fuseNaming == d {
		a.fuseNaming = nil
	}
}

// fuseNameSaveForm：「存当前融合」一栏：当前窗口的图标 + 名称框 + 全宽主按钮；存好了关掉组合页。
// 回车在事件回调里（不在这一帧的绘制里）：直接关页，不靠返回值。
func (a *app) fuseNameSaveForm(c *ui.Context, k tokens, d *fuseNameDraft) {
	set, ok := a.fuseCurrentSet()
	if !ok {
		return
	}
	save := func(name string) {
		name = strings.TrimSpace(name)
		if d.issue = a.fuseNameIssue(name, ""); d.issue != "" {
			return
		}
		if a.fuseSaveNamed(name, d.titles) && a.fuseNaming == d {
			a.fuseNaming = nil
			if a.panel != nil {
				a.panel.Invalidate()
			}
		}
	}
	ui.Row(c).FillWidth().Gap(8).AlignItems(ui.Center).Children(func() {
		fuseSetIcons(c, a, k, &set, 20)
		text(c, fuseSetSummary(&set), 11, 16, 400, k.muted).SingleLine().Grow(1).Basis(0)
	})
	label := trAs("组合名称", "Set name")
	input := formInput(c, k, &d.name, trAs("例如：写代码", "Coding")).Label(label).Focus()
	if input.Changed() {
		d.issue = ""
	}
	input.OnTextKey(func(key ui.TextKey) bool {
		if key.Key == ui.KeyEnter {
			save(key.Text())
			return true
		}
		return false
	})
	over := strings.TrimSpace(d.name) != "" && a.fuseNamedIndex(strings.TrimSpace(d.name)) >= 0
	switch {
	case d.issue != "":
		text(c, d.issue, 11, 16, 400, k.danger).Wrap()
	case over:
		text(c, trAs("同名组合会被现在的窗口覆盖", "This replaces the set with the same name"), 11, 16, 400, k.muted).SingleLine()
	}
	action := trAs("保存组合", "Save set")
	if over {
		action = trAs("覆盖组合", "Replace set")
	}
	accent := stok(c).primary
	b := ui.Row(c).FillWidth().Height(34).Radius(rr(9)).Center().Key("fuse-set-save").Role(ui.RoleButton).Label(action).Background(accent)
	if b.Hovered() {
		b.Background(accent.Alpha(.86))
	}
	b.Children(func() { text(c, action, 12, 17, 600, gray(1, 1)).SingleLine() })
	if b.Clicked() {
		save(d.name)
	}
}

// fuseSetIcons：组合里各应用的图标（同一应用只画一次，最多 4 个）。
func fuseSetIcons(c *ui.Context, a *app, k tokens, set *fuseSet, size float32) {
	var seen []string
	ui.Row(c).Gap(3).Shrink(0).AlignItems(ui.Center).Children(func() {
		for _, m := range set.Members {
			if slices.Contains(seen, m.Bundle) || len(seen) == 4 {
				continue
			}
			seen = append(seen, m.Bundle)
			if img := a.appIcon(m.Bundle); img != nil {
				ui.Image(c, img).Size(size, size)
			} else {
				licon(c, "app-window", size-2, k.muted)
			}
		}
	})
}

// fuseNameRow：一份已存的组合。点名字那块 = 打开（融合开着时切换过去）；悬停出改名、删除；改名时名字换成输入框。
// 打开了返回 true（关掉组合页）。
func (a *app) fuseNameRow(c *ui.Context, k tokens, d *fuseNameDraft, i int, ns *fuseNamedSet) bool {
	cur, changed := a.fuseSetNow(ns)
	isDefault := slices.Contains(ns.Roles, fuseRoleDefault)
	accent := stok(c).primary
	opened := false
	row := ui.Row(c).FillWidth().Height(46).Padding(0, 6, 0, 10).Gap(6).Radius(rr(9)).AlignItems(ui.Center).Key("fuse-set-" + itoa(i))
	if cur {
		row.Background(accent.Alpha(.11))
	} else if row.Hovered() {
		row.Background(k.track)
	}
	if d.editing != "" && strings.EqualFold(d.editing, ns.Name) {
		row.Children(func() {
			fuseSetIcons(c, a, k, &ns.Set, 20)
			ui.Column(c).Grow(1).Basis(0).Gap(2).Children(func() {
				in := formInput(c, k, &d.rename, ns.Name).Label(trAs("组合名称", "Set name")).Focus()
				if in.Changed() {
					d.nerr = ""
				}
				in.OnTextKey(func(key ui.TextKey) bool {
					if key.Key != ui.KeyEnter {
						return false
					}
					if d.nerr = a.fuseRenameNamed(ns.Name, key.Text()); d.nerr == "" {
						d.editing = ""
					}
					return true
				})
				if d.nerr != "" {
					tipOf(c, text(c, d.nerr, 10.5, 14, 400, k.danger).SingleLine(), d.nerr)
				}
			})
		})
		return false
	}
	row.Children(func() {
		hit := ui.Row(c).Grow(1).Basis(0).Height(46).Gap(9).AlignItems(ui.Center).Role(ui.RoleButton).Label(ns.Name)
		hit.Children(func() {
			fuseSetIcons(c, a, k, &ns.Set, 20)
			ui.Column(c).Grow(1).Basis(0).Gap(1).Children(func() {
				text(c, ns.Name, 12, 17, 600, k.fg).SingleLine()
				line := a.fuseSetLine(i, ns)
				if changed {
					set, _ := a.fuseCurrentSet()
					if was, now := len(ns.Set.Members), len(set.Members); was != now {
						line = fmt.Sprintf(trAs("存了 %d 个窗口，现在 %d 个", "Saved with %d windows, now %d"), was, now)
					} else {
						line = trAs("和存的不一样了", "Different from the saved set")
					}
				}
				tipOf(c, text(c, line, 11, 15, 400, k.muted).SingleLine(), line)
			})
		})
		if hit.Clicked() {
			opened = true
			fuseAsync(func() { a.onMain(func() { a.fuseOpenNamed(ns) }) })
		}
		if !row.Hovered() { // 停上去时让给按钮
			tag := func(label string, ink ui.Color) {
				ui.Row(c).Height(18).Padding(0, 6).Radius(rr(9)).Background(ink.Alpha(.16)).AlignItems(ui.Center).Shrink(0).Children(func() {
					text(c, label, 10.5, 14, 600, ink).SingleLine()
				})
			}
			if isDefault {
				tag(trAs("默认", "Default"), k.muted)
			}
			if changed {
				tag(trAs("当前 · 有改动", "Current · Changed"), k.amberText)
			} else if cur {
				tag(trAs("当前", "Current"), accent)
			}
			return
		}
		ui.Row(c).Gap(2).Shrink(0).AlignItems(ui.Center).Children(func() {
			if changed {
				if a.iconButton(c, k, "save", 24, 13, trAs("更新成现在的窗口", "Update to current windows")) {
					a.fuseUpdateNamed(ns.Name)
				}
				if a.iconButton(c, k, "rotate-ccw", 24, 13, trAs("还原成存的样子", "Restore saved windows")) {
					opened = true
					fuseAsync(func() { a.onMain(func() { a.fuseOpenNamed(ns) }) })
				}
			}
			star, to := trAs("设为默认，融合按钮先打开它", "Make default. The Fusion button opens it first."), ns.Name
			if isDefault {
				star, to = trAs("取消默认", "Remove default"), ""
			}
			if a.toggleIconButton(c, k, "star", star, isDefault) {
				a.fuseAssignRole(fuseRoleDefault, to)
			}
			if a.iconButton(c, k, "pencil", 24, 13, trAs("改名", "Rename")) {
				d.editing, d.rename, d.nerr = ns.Name, ns.Name, ""
			}
			if a.iconButton(c, k, "trash-2", 24, 13, trAs("删除组合", "Delete set")) {
				a.fuseDeleteNamed(ns.Name)
			}
		})
	})
	return opened
}
