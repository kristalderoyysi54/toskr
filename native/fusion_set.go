package main

import (
	"context"
	"encoding/json"
	"fmt"
	"math"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"
	"time"

	"github.com/egoist/mygo"

	"github.com/toskr/native/internal/diag"
	"github.com/toskr/native/internal/macos"
)

// 上次组合与崩溃后归位清单分开。只记本机应用、用户指定的分类和布局，不记窗口号、标题或监听内容。
// 命名组合另外记各窗口存时的标题（fuseNamedSet.Titles，只在 fusion-sets.json 里），不放进成员本身：成员按值比较，标题常变。
type fuseMember struct{ Bundle, App, Group string }

// 各扇位置指向同一份 Members，即使同一个应用有多个窗口也按选窗顺序匹配。
// Panes 从左到右、Shares 各扇比例、Joined 加入先后（都是 Members 的下标）。1.1 及更早只有两扇：Left / Right / Ratio /
// OldestRight，读的时候换算（panes），写只写新格式。
type fuseSavedSplit struct {
	Panes       []int     `json:",omitempty"`
	Shares      []float64 `json:",omitempty"`
	Joined      []int     `json:",omitempty"`
	Last        int       `json:",omitempty"` // 收起的页最后使用的成员下标，当前页用组合的 Active
	Left, Right int       `json:",omitempty"`
	Ratio       float64   `json:",omitempty"`
	OldestRight bool      `json:",omitempty"`
}

// panes：各扇（Members 下标，从左到右）、比例、加入先后；旧格式换算过来。
func (p fuseSavedSplit) panes() (panes []int, shares []float64, joined []int) {
	if len(p.Panes) > 0 {
		return p.Panes, p.Shares, p.Joined
	}
	if p.Ratio == 0 {
		return nil, nil, nil
	}
	joined = []int{p.Left, p.Right}
	if p.OldestRight {
		joined = []int{p.Right, p.Left}
	}
	return []int{p.Left, p.Right}, []float64{p.Ratio, 1 - p.Ratio}, joined
}

func (p fuseSavedSplit) valid(n int) bool {
	panes, shares, _ := p.panes()
	if len(panes) < 2 || len(panes) > fuseSplitMax || len(shares) != len(panes) {
		return false
	}
	sum := 0.0
	for i, x := range panes {
		if x < 0 || x >= n || slices.Index(panes, x) != i || shares[i] <= 0 || shares[i] >= 1 {
			return false
		}
		sum += shares[i]
	}
	return math.Abs(sum-1) < .01
}

// equal：两份记的是同一个布局（新旧格式换算后比）。
func (p fuseSavedSplit) equal(q fuseSavedSplit) bool {
	pp, ps, pj := p.panes()
	qp, qs, qj := q.panes()
	return p.Last == q.Last && slices.Equal(pp, qp) && slices.Equal(ps, qs) && slices.Equal(pj, qj)
}

type fuseSet struct {
	Members []fuseMember
	Active  int
	Frame   mygo.Rectangle
	Split   fuseSavedSplit   `json:",omitzero"`
	Pages   []fuseSavedSplit `json:",omitempty"`
	Section string           `json:",omitempty"` // 绑定的笔记分组（fusion_bind.go）
	Unzoom  mygo.Rectangle   `json:",omitzero"`  // 外框最大化着时还原回去的位置和大小（restoreRect），下次打开融合照样还原得回去
}

func (s *fuseSet) sameLayout(other *fuseSet) bool {
	return s.Active == other.Active && slices.Equal(s.Members, other.Members) &&
		s.Split.equal(other.Split) && slices.EqualFunc(s.Pages, other.Pages, fuseSavedSplit.equal)
}

// sameWindows：窗口、顺序和各页横排都一样。当前选中哪一扇、停在哪一页不算；各扇的宽差一两个百分点也不算（摆进外框时会取整）。
func (s *fuseSet) sameWindows(o *fuseSet) bool {
	all := func(x *fuseSet) []fuseSavedSplit {
		ps := x.parkedSplits()
		if x.Split.valid(len(x.Members)) {
			ps = append(ps, x.Split)
		}
		return ps
	}
	a, b := all(s), all(o)
	return slices.Equal(s.Members, o.Members) && len(a) == len(b) && !slices.ContainsFunc(a, func(p fuseSavedSplit) bool {
		pp, ps, _ := p.panes()
		return !slices.ContainsFunc(b, func(q fuseSavedSplit) bool {
			qp, qs, _ := q.panes()
			return slices.Equal(pp, qp) && slices.EqualFunc(ps, qs, func(x, y float64) bool { return math.Abs(x-y) < .02 })
		})
	})
}

// 一个成员只属于一页。坏记录只略过这一页，当前页和先出现的页优先。
func (s *fuseSet) parkedSplits() []fuseSavedSplit {
	if len(s.Pages) == 0 {
		return nil
	}
	var pages []fuseSavedSplit
	used := make([]bool, len(s.Members))
	if s.Split.valid(len(s.Members)) {
		idx, _, _ := s.Split.panes()
		for _, x := range idx {
			used[x] = true
		}
	}
	for _, p := range s.Pages {
		idx, _, _ := p.panes()
		if !p.valid(len(s.Members)) || slices.ContainsFunc(idx, func(x int) bool { return used[x] }) {
			continue
		}
		for _, x := range idx {
			used[x] = true
		}
		pages = append(pages, p)
	}
	return pages
}

func fuseSetPath() string { return filepath.Join(filepath.Dir(fuseRestorePath()), "fusion-last.json") }

// 旧版的默认组合。现在「默认」是组合身上的用途（fuseRoleDefault），这份只在第一次读进列表时用（fuseMergeDefault）。
func fuseDefaultPath() string {
	return filepath.Join(filepath.Dir(fuseRestorePath()), "fusion-default.json")
}

func fuseReadSet(path string) *fuseSet {
	raw, err := os.ReadFile(path)
	var set fuseSet
	if err == nil && json.Unmarshal(raw, &set) == nil && len(set.Members) <= fuseMaxSlots &&
		!slices.ContainsFunc(set.Members, func(m fuseMember) bool { return m.Bundle == "" }) {
		return &set
	}
	return &fuseSet{}
}

func fuseWriteSet(path string, set fuseSet) error {
	if len(set.Members) == 0 {
		if err := os.Remove(path); !os.IsNotExist(err) {
			return err
		}
		return nil
	}
	raw, _ := json.Marshal(set)
	if err := os.WriteFile(path+".tmp", raw, 0600); err != nil {
		return err
	}
	return os.Rename(path+".tmp", path)
}

func (a *app) fuseLastSet() *fuseSet {
	if a.lastSet == nil {
		a.lastSet = fuseReadSet(fuseSetPath())
	}
	return a.lastSet
}

// fuseOpenSet：融合按钮和进入快捷键要打开的那一份——标着「默认」的组合优先（ns），其次上次融合；都没有时 set 为 nil（打开选窗）。
func (a *app) fuseOpenSet() (set *fuseSet, ns *fuseNamedSet) {
	if ns = a.fuseRoleSet(fuseRoleDefault); ns != nil {
		return &ns.Set, ns
	}
	if set = a.fuseLastSet(); len(set.Members) > 0 {
		return set, nil
	}
	return nil, nil
}

func (a *app) fuseOpenFirst(overview bool) {
	set, ns := a.fuseOpenSet()
	if ns != nil {
		cp := *ns
		cp.Set.Members = slices.Clone(ns.Set.Members)
		set, ns = &cp.Set, &cp
	}
	a.fuseStartBatchWith(set, overview, ns)
}

// fuseOpenLabel：融合按钮这时会做什么。
func (a *app) fuseOpenLabel() string {
	switch set, ns := a.fuseOpenSet(); {
	case ns != nil:
		return fmt.Sprintf(trAs("打开「%s」", "Open “%s”"), ns.Name)
	case set != nil:
		return trAs("恢复上次融合", "Restore last Fusion")
	}
	return trAs("选择窗口", "Choose windows")
}

func (a *app) fuseSaveSet(set fuseSet) {
	if old := a.lastSet; old != nil && old.Frame == set.Frame && old.Unzoom == set.Unzoom && old.Section == set.Section && old.sameLayout(&set) {
		return
	}
	// 在工作台上、专注时切到了心流组合：磁盘上留着切过来之前的那份，切回时换回去（fusion_boss.go、fusion_focus_lock.go）
	if a.fuseSwapped() {
		a.lastSet = &set
		return
	}
	first := a.lastSet == nil || (len(a.lastSet.Members) == 0) != (len(set.Members) == 0)
	err := fuseWriteSet(fuseSetPath(), set)
	a.lastSet = &set
	if first { // 有没有融合可留变了：老板键跟着占用或让出
		a.bossKeySync()
	}
	if err != nil {
		diag.Push("融合: 上次融合写入失败: %v", err)
		a.showHUD("warn", trAs("未能保存上次融合", "Could not save the last Fusion"))
	}
}

// 暂未恢复的成员保留原位置。补选同一应用后，用加入的真实窗口取代它。
type fuseMissingMember struct {
	member fuseMember
	index  int
	pid    int32 // 走之前是哪个进程、什么标题：窗口重新打开时用来认它（只在内存里）
	title  string
	slow   *fuseSlow // 恢复时应用没答复：等它答复就补回（fusion_slow.go）

	seen   time.Time  // 最后一次见到走掉的那扇
	origin macos.Rect // 和它进融合前的位置
	seat   *miniSeat  // 走之前在横排里的位置：应用自己重新开出来的拼回去（fuseAdmitBack），nil = 不在横排里
}

func (a *app) fuseSnapshot() {
	if set, ok := a.fuseCurrentSet(); ok {
		a.fuseSaveSet(set)
	}
}

// fuseCurrentSet：现在这份融合（含暂时不在的成员）作为一份组合；没开融合或一个窗口都没有时 false。
func (a *app) fuseCurrentSet() (fuseSet, bool) {
	set, _, ok := a.fuseCurrentSetTitled(nil)
	return set, ok
}

// fuseCurrentSetTitled：同 fuseCurrentSet，另给出与 Members 逐项对应的窗口标题（fresh 里有的用它，暂时不在的成员为空）。
func (a *app) fuseCurrentSetTitled(fresh map[uint32]string) (fuseSet, []string, bool) {
	set, wins, ok := a.fuseCurrentSetWins()
	var titles []string
	for _, s := range wins {
		t := ""
		if s != nil {
			t = s.Title
			if now, has := fresh[s.ID]; has {
				t = now
			}
		}
		titles = append(titles, strings.TrimSpace(t))
	}
	return set, titles, ok
}

// fuseCurrentSetWins：同 fuseCurrentSet，另给出与 Members 逐项对应的窗口（暂时不在的成员为 nil）。
func (a *app) fuseCurrentSetWins() (fuseSet, []*fuseSlot, bool) {
	f := a.fuse
	if f == nil || len(f.slots) == 0 {
		return fuseSet{}, nil, false
	}
	var wins []*fuseSlot
	set := fuseSet{Frame: f.frame, Section: f.bind, Members: make([]fuseMember, 0, len(f.slots)+len(f.missing))}
	if f.unzoom.Width > 0 { // 每拍都会存一次：没记着还原位置时不问屏幕
		set.Unzoom, _ = f.restoreRect(f.frameWork())
	}
	pos := map[*fuseSlot]int{} // 并排各扇在 Members 里的下标
	for _, s := range f.slots {
		if s.Bundle == "" {
			continue
		}
		if s == f.cur {
			set.Active = len(set.Members)
		}
		pos[s] = len(set.Members)
		set.Members = append(set.Members, fuseMember{s.Bundle, s.App, s.group})
		wins = append(wins, s)
	}
	for _, m := range f.missing {
		if len(set.Members) == fuseMaxSlots {
			break
		}
		idx := min(m.index, len(set.Members))
		set.Members = slices.Insert(set.Members, idx, m.member)
		wins = slices.Insert(wins, idx, nil)
		for s, x := range pos {
			if idx <= x {
				pos[s] = x + 1
			}
		}
		if idx <= set.Active {
			set.Active++
		}
	}
	// 单独看是临时状态，下次仍打开原横排。
	current := f.pageOf(f.cur)
	if current != nil {
		sp := current.savedLayout(pos)
		if f.cur.own != nil && len(sp.Panes) > 0 { // 当前是笔记窗：下次打开时当前窗口是并排里的一扇应用
			set.Active = sp.Panes[0]
		}
		if len(sp.Panes) >= 2 {
			set.Split = sp
		}
	}
	for _, pg := range f.pages {
		if pg == current {
			continue
		}
		if sp := pg.savedLayout(pos); len(sp.Panes) >= 2 {
			sp.Last = sp.Panes[0]
			if x, ok := pos[pg.last]; ok && pg.has(pg.last) {
				sp.Last = x
			}
			set.Pages = append(set.Pages, sp)
		}
	}
	if src := f.retrySet; src != nil && (f.retrySplit || len(f.missing) > 0) && slices.Equal(set.Members, src.Members) {
		if f.retrySplit && len(set.Split.Panes) == 0 {
			set.Split = src.Split
		}
		if len(f.missing) > 0 {
			for _, sp := range src.Pages {
				idx, _, _ := sp.panes()
				if slices.ContainsFunc(f.missing, func(m fuseMissingMember) bool { return slices.Contains(idx, m.index) }) {
					set.Pages = append(set.Pages, sp)
				}
			}
			set.Pages = set.parkedSplits()
		}
	}
	return set, wins, true
}

// 仅保存组合里的应用成员。去掉笔记后，按剩余各扇的相对宽度换算。
func (p *fuseSplit) savedLayout(pos map[*fuseSlot]int) fuseSavedSplit {
	var sp fuseSavedSplit
	total := 0.0
	for i, s := range p.slots {
		if x, ok := pos[s]; ok {
			sp.Panes, sp.Shares = append(sp.Panes, x), append(sp.Shares, p.shares[i])
			total += p.shares[i]
		}
	}
	for i := range sp.Shares {
		sp.Shares[i] /= total
	}
	for _, s := range p.joined {
		if x, ok := pos[s]; ok {
			sp.Joined = append(sp.Joined, x)
		}
	}
	return sp
}

// 只把组合下标换成这一轮选到的真实窗口。收起的页等用户点开时再摆。
func (sp fuseSavedSplit) resolvePage(panes map[int]*fuseSlot) *fuseSplit {
	idx, shares, joined := sp.panes()
	p := &fuseSplit{shares: slices.Clone(shares)}
	for _, x := range idx {
		if panes[x] == nil {
			return nil
		}
		p.slots = append(p.slots, panes[x])
	}
	for _, x := range joined {
		if s := panes[x]; p.has(s) && !slices.Contains(p.joined, s) {
			p.joined = append(p.joined, s)
		}
	}
	if len(p.joined) != len(p.slots) {
		p.joined = slices.Clone(p.slots)
	}
	p.last = panes[sp.Last]
	if !p.has(p.last) {
		p.last = p.slots[0]
	}
	return p
}

type fuseBatch struct {
	parent            *fusion
	collapse          bool
	cancel            context.CancelFunc
	restore           *fuseSet
	choices, selected []macos.Win
	matched           []macos.Win // 与上次组合逐项对应，不能唯一确定的留空
	loading, applying bool
	overview          bool          // 点融合按钮新进融合：接入后先开窗口总览（fusion_entry_tip.go）
	named             *fuseNamedSet // 打开的是命名组合（fusion_named.go）：按标题认窗口，接入后记为当前组合
	back              *fuseKeep     // 换组合前的那份：一扇都没摆上、或用户取消了选窗，就摆回它（fusion_keep.go）
	slow              []fuseDock    // 恢复时应用没答复、没摆进来的（fusion_slow.go）
	quiet             bool          // 不经选窗直接接入（fuseOpenQuiet）：缺了几个不提示，等确认的发送不挡它
}

func (a *app) fuseDismissBatch() {
	if p := a.batch; p != nil {
		p.cancel()
		a.batch = nil
		if p.collapse && p.parent == a.fuse {
			a.fuseSetOpen(false)
		}
	}
}

// fuseBatchDone：换组合的选窗结束了（接入了或取消了）。没换成就回到原来那份，换成了给「退回」。
func (a *app) fuseBatchDone(p *fuseBatch) {
	switch {
	case p == nil || p.back == nil || a.batch != nil:
	case a.fuse == nil:
		a.fuseSwitchFailed(p.back, p.named.Name)
	default:
		a.fuseSwitched(p.back, p.named.Name, len(a.fuse.missing), "")
	}
}

// fuseBatchCancel：用户取消选窗。
func (a *app) fuseBatchCancel() {
	p := a.batch
	a.fuseDismissBatch()
	if p != nil && p.back != nil && a.fuse == nil {
		a.fuseKeepBack(p.back, a.fuseKeptSay(""))
	}
}

func (a *app) fuseOpenPicker() { a.fuseStartBatch(nil) }

func (a *app) fuseStartBatch(set *fuseSet) { a.fuseStartBatchFrom(set, false) }

// fuseStartBatchFrom：overview 为真时接入后先开窗口总览（融合按钮新进融合，fusion_entry_tip.go）。
func (a *app) fuseStartBatchFrom(set *fuseSet, overview bool) {
	a.fuseStartBatchWith(set, overview, nil)
}

// fuseBatchRefused：现在开不了选窗（已有一个、窗口还在放回、有发送在进行）；开不了时说明原因，不能点了没反应。
func (a *app) fuseBatchRefused() bool {
	switch {
	case a.batch != nil:
		return true
	case a.fuseGiving:
		diag.Push("融合: 没开选窗：窗口还在放回原位")
		a.showHUD("info", trAs("请稍后再试", "Try again in a moment"))
		return true
	case a.deliverBusy || len(a.pending) > 0 || len(a.enterAsk) > 0:
		diag.Push("融合: 没开选窗：有发送在进行或等确认")
		a.showHUD("info", trAs("请先完成当前发送", "Finish the current send first"))
		return true
	}
	return false
}

func (a *app) fuseStartBatchWith(set *fuseSet, overview bool, named *fuseNamedSet) {
	if a.fuseBatchRefused() {
		return
	}
	h, f := a.fuseDragHost(), a.fuse
	if !h.Trusted() {
		a.showHUD("warn", tr("融合需要辅助功能授权"))
		return
	}
	if f != nil && len(f.slots) >= fuseMaxSlots {
		a.showHUD("info", tr("融合里的窗口已经放满了"))
		return
	}
	ctx, cancel := context.WithCancel(context.Background())
	p := &fuseBatch{parent: f, collapse: f != nil && !f.open, restore: set, cancel: cancel, loading: true, overview: overview && f == nil, named: named, back: a.fuseBack}
	a.batch = p
	a.fuseSetOpen(true)
	if a.panel != nil {
		a.panel.Focus()
		a.panel.Invalidate()
	}
	// 仅点「融合」走启动路径，打开选择器、悬停均不会打开别的应用；启动 Toskr 也不会，
	// 除非用户开了「启动时恢复上次融合」（fusion_launch.go，那一行的说明里写了会打开应用）。
	fuseAsync(func() {
		var ws []macos.Win
		if set == nil {
			ws = h.Windows()
		} else {
			ws = fuseLaunchSet(ctx, h, set)
		}
		if ctx.Err() != nil {
			return
		}
		a.onMain(func() {
			if a.batch != p {
				return
			}
			if a.fuse != f || a.fuseGiving {
				a.fuseDismissBatch()
				return
			}
			p.loading = false
			for _, w := range ws {
				if (f == nil || !f.has(w.ID)) && !fuseFullDisplay(w.Frame) {
					p.choices = append(p.choices, w)
				}
			}
			if set == nil {
				return
			}
			p.resolve()
			if len(p.choices) == 0 {
				a.fuseBatchApply(p)
			}
		})
	})
}

var fuseLaunchApp = func(ctx context.Context, bundle string) error {
	return exec.CommandContext(ctx, "/usr/bin/open", "-g", "-b", bundle).Run()
}

// 启动时可能先出现启动画面，连续两次看到同一个候选窗口再接入。超时只跳过缺的成员。
func fuseLaunchSet(ctx context.Context, h fuseHost, set *fuseSet) []macos.Win {
	ctx, cancel := context.WithTimeout(ctx, 10*time.Second)
	defer cancel()
	wait := map[string]uint32{}
	seen := map[string]bool{}
	for _, m := range set.Members {
		if ctx.Err() != nil {
			break
		}
		if seen[m.Bundle] {
			continue
		}
		seen[m.Bundle] = true
		if len(h.Running(m.Bundle)) == 0 {
			if err := fuseLaunchApp(ctx, m.Bundle); err != nil {
				diag.Push("融合: %s 未能启动: %v", m.Bundle, err)
				continue
			}
			wait[m.Bundle] = 0
		}
	}
	// 等待启动期间只读屏幕窗口列表，避免反复向所有应用查询标题。
	for len(wait) > 0 && ctx.Err() == nil {
		stack := h.Stack()
		for bundle, last := range wait {
			pids := h.Running(bundle)
			i := slices.IndexFunc(stack, func(w macos.StackWin) bool {
				return w.Layer == 0 && w.Frame.W >= 120 && w.Frame.H >= 80 && slices.Contains(pids, w.PID)
			})
			if i < 0 {
				wait[bundle] = 0
				continue
			}
			if stack[i].ID == last {
				delete(wait, bundle)
			} else {
				wait[bundle] = stack[i].ID
			}
		}
		if len(wait) == 0 {
			break
		}
		select {
		case <-ctx.Done():
		case <-time.After(350 * time.Millisecond):
		}
	}
	if ctx.Err() == context.Canceled {
		return nil
	}
	return slices.DeleteFunc(h.Windows(), func(w macos.Win) bool { _, pending := wait[w.Bundle]; return pending })
}

// resolve：能确定的成员直接对上窗口，其余窗口留给用户勾选。同一应用里：命名组合先按存时的标题认
// （fuseTitleMatch），认完只剩一个成员和一个窗口时就是它；仍有没对上的成员时，该应用没被认走的窗口都列出来。
func (p *fuseBatch) resolve() {
	byApp := map[string][]macos.Win{}
	for _, w := range p.choices {
		byApp[w.Bundle] = append(byApp[w.Bundle], w)
	}
	var titles []string
	if p.named != nil && len(p.named.Titles) == len(p.restore.Members) {
		titles = p.named.Titles
	}
	p.matched = make([]macos.Win, len(p.restore.Members))
	p.choices = nil
	done := map[string]bool{}
	for _, m := range p.restore.Members {
		if done[m.Bundle] {
			continue
		}
		done[m.Bundle] = true
		var idx []int
		for i, o := range p.restore.Members {
			if o.Bundle == m.Bundle {
				idx = append(idx, i)
			}
		}
		left := byApp[m.Bundle]
		if titles != nil {
			left = fuseTitleMatch(idx, titles, left, p.matched)
		}
		open := slices.DeleteFunc(idx, func(i int) bool { return p.matched[i].ID != 0 })
		if len(open) == 1 && len(left) == 1 {
			p.matched[open[0]], left, open = left[0], nil, nil
		}
		if len(open) > 0 {
			p.choices = append(p.choices, left...)
		}
	}
}

func (p *fuseBatch) canAdd(w macos.Win) bool {
	if p.restore != nil {
		n := 0 // 还没对上窗口的同应用成员
		for i, m := range p.restore.Members {
			if m.Bundle == w.Bundle && (i >= len(p.matched) || p.matched[i].ID == 0) {
				n++
			}
		}
		for _, s := range p.selected {
			if s.Bundle == w.Bundle {
				n--
			}
		}
		return n > 0
	}
	return p.parent == nil && len(p.selected) < fuseMaxSlots || p.parent != nil && len(p.selected)+len(p.parent.slots) < fuseMaxSlots
}

// 勾选顺序决定同一应用的窗口分别放到哪个槽位，归位仍按每个窗口加入时的真实位置。
func (a *app) fuseBatchApply(p *fuseBatch) {
	if a.batch != p {
		return
	}
	defer a.fuseBatchDone(p)
	defer a.fuseDismissBatch()
	if a.fuse != p.parent || a.fuseGiving || a.deliverBusy || !p.quiet && (len(a.pending) > 0 || len(a.enterAsk) > 0) {
		return
	}
	p.applying = true
	ws := p.selected
	if p.restore != nil {
		ws = p.matched
		for _, w := range p.selected {
			for i, m := range p.restore.Members {
				if m.Bundle == w.Bundle && ws[i].ID == 0 {
					ws[i] = w
					break
				}
			}
		}
	}
	h := a.fuseDragHost()
	var active *fuseSlot
	panes := map[int]*fuseSlot{} // 上次并排的各扇：Members 下标 → 这次选到的窗口
	var missing []fuseMissingMember
	added := 0
	for i, w := range ws {
		if !a.fuseAdmitChoice(h, w) {
			if p.restore != nil {
				m := fuseMissingMember{member: p.restore.Members[i], index: i}
				if k := slices.IndexFunc(p.slow, func(d fuseDock) bool { return d.ID == w.ID }); k >= 0 {
					m.slow = &fuseSlow{dock: p.slow[k], next: fuseNow().Add(fuseSlowEvery)}
				}
				missing = append(missing, m)
			}
			continue
		}
		added++
		if p.restore != nil {
			a.fuse.cur.group = p.restore.Members[i].Group
			panes[i] = a.fuse.cur
			if i == p.restore.Active {
				active = a.fuse.cur
			}
		}
	}
	if added == 0 && p.quiet {
		return // 由调用方说
	}
	if added == 0 {
		a.showHUD("warn", trAs("未找到可用窗口，请重新选择", "No matching windows. Choose again."))
		return
	}
	f := a.fuse
	if p.restore != nil {
		f.missing = missing
		order := map[uint32]int{}
		for i, w := range ws {
			order[w.ID] = i
		}
		slices.SortStableFunc(f.slots, func(a, b *fuseSlot) int { return order[a.ID] - order[b.ID] })
		f.fuseGroupSlots()
		f.retrySet = &fuseSet{Members: p.restore.Members, Split: p.restore.Split}
		for _, saved := range p.restore.parkedSplits() {
			if pg := saved.resolvePage(panes); pg != nil {
				f.pages = append(f.pages, pg)
			} else {
				f.retrySet.Pages = append(f.retrySet.Pages, saved)
			}
		}
		if active == nil && p.restore.Split.valid(len(ws)) {
			idx, _, _ := p.restore.Split.panes()
			for _, x := range idx {
				if panes[x] != nil {
					active = panes[x]
					break
				}
			}
		}
		if active != nil {
			a.fuseSetCur(active, "恢复上次融合")
		}
		a.fuseBindRestore(f, p.restore.Section)
		if p.named != nil {
			f.named = p.named.Name
		}
		a.fuseRepaint()
	}
	// 批量选窗时禁止切换布局。成员全部核对后再恢复，仅将并排各扇按最终焦点顺序置前。
	tried := false // 试过恢复并排：摆不成时留着它自己的提示
	if p.restore != nil && p.restore.Split.valid(len(ws)) {
		f.retrySplit = true
		if sp := p.restore.Split.resolvePage(panes); sp != nil {
			a.fuseDismissBatch()
			tried = true
			if !sp.has(active) {
				active = sp.slots[0]
			}
			a.fusePlaceSplit(f, sp, active, nil)
		}
	}
	if f.split == nil {
		f.want, f.wantAt = f.cur, fuseNow()
		a.fuseRaiseJoined()
	}
	if p.overview && p.parent == nil {
		f.enterOverview = fuseNow()
	}
	a.fuseSnapshot()
	if f.retrySplit && tried {
		return // 保留布局失败的具体提示
	}
	// 全部加进来了不弹气泡（窗口已经在屏上，用户 2026-12-16）；有没加进来的才说
	if p.quiet {
		return
	}
	if lost := len(ws) - added - len(p.slow); lost > 0 {
		a.showHUD("warn", fmt.Sprintf(trAs("已加入 %d 个，%d 个窗口不可用", "Added %d, %d unavailable"), added, lost))
		a.fuseSlowNote()
	} else if len(p.slow) > 0 {
		a.showHUD("info", trn("%d 扇窗还没响应，响应后自动放回", len(p.slow)))
	}
}

// 选窗期间可能已经关窗或切换桌面，执行前再核对进程和实际位置。
func (a *app) fuseAdmitChoice(h fuseHost, w macos.Win) bool {
	if w.ID == 0 || a.fuse != nil && a.fuse.has(w.ID) {
		return false
	}
	pid, ok := h.Owner(w.ID)
	r, on := h.Bounds(w.ID)
	if !ok || !on || pid != w.PID || !h.OnScreen(w.ID) || fuseFullDisplay(r) {
		return false
	}
	at := mygo.Point{X: int(r.X + r.W/2), Y: int(r.Y + r.H/2)}
	a.fuseAdmit(h, w, fuseOrigin(h, w.ID, r), at, nil, fuseTints{}, false)
	return a.fuse != nil && a.fuse.cur.ID == w.ID
}
