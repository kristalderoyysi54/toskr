package main

import (
	"slices"
	"time"

	"github.com/egoist/mygo/ui"

	"github.com/toskr/native/internal/diag"
	"github.com/toskr/native/internal/macos"
)

// 融合现场：离开前把整份融合记下来，之后原样摆回（秒切工作台、现场封存共用）。比「上次组合」多记窗口号、停靠 / 暂存的笔记、
// 含笔记的横排比例、焦点模式和屏上的钉图。
//
// 顺序不能换：先记现场再隐藏应用——窗口一藏，两扇的横排就散了（fuseSplitLose）。摆回时先让应用显示出来、
// 等窗口回到屏上，再接入窗口，然后停靠笔记，最后摆横排比例和焦点。

// fuseSceneWin 是现场里的一扇：别的应用的窗口，或一条停靠着的笔记。
type fuseSceneWin struct {
	ID     uint32 `json:",omitempty"` // 窗口号：隐藏再显示不变，先按它认；应用重启过才退回按标题认。笔记、暂时不在的成员为 0
	PID    int32  `json:",omitempty"`
	Bundle string `json:",omitempty"`
	Title  string `json:",omitempty"`
	Note   string `json:",omitempty"` // 笔记 ID
	Away   bool   `json:",omitempty"` // 记的时候就不在本桌面 / 最小化着：摆回时不等它
}

type fuseScene struct {
	Set   fuseSet          // 应用成员、外框、还原位置、绑定分组
	Wins  []fuseSceneWin   // 前面与 Set.Members 逐项对应，后面接停靠的笔记
	Cur   int              // 当前窗口（Wins 下标）
	Split fuseSavedSplit   `json:",omitzero"`  // 当前横排，含笔记（Wins 下标）
	Pages []fuseSavedSplit `json:",omitempty"` // 收起的横排，同上
	Stash []string         `json:",omitempty"` // 暂存的笔记 ID
	Named string           `json:",omitempty"`

	Focus, FocusLeft bool `json:",omitempty"`

	Front fuseSceneWin `json:",omitzero"` // 记的时候最前面的窗口
	Pins  []*pinWin    `json:"-"`         // 屏上的钉图：只在本次运行内有效，存到磁盘要另存图片
}

// fused：记的时候融合开着。
func (sc *fuseScene) fused() bool { return len(sc.Wins) > 0 }

// fuseSceneTake：记下现在的现场（没开融合时只有最前面的窗口和钉图）。界面线程。
func (a *app) fuseSceneTake() *fuseScene {
	sc := &fuseScene{Pins: slices.Clone(a.pins)}
	if front, ok := a.sys.Frontmost(); ok {
		for _, w := range a.fuseDragHost().Stack() {
			if w.PID == int32(front.PID) && w.Layer == 0 && !w.Tiny() {
				sc.Front = fuseSceneWin{ID: w.ID, PID: w.PID, Bundle: front.BundleID}
				break
			}
		}
	}
	set, wins, ok := a.fuseCurrentSetWins()
	if !ok {
		return sc
	}
	f := a.fuse
	sc.Set, sc.Named = set, f.named
	pos := map[*fuseSlot]int{}
	for i, s := range wins {
		w := fuseSceneWin{Bundle: set.Members[i].Bundle, Away: true}
		if s != nil {
			w.ID, w.PID, w.Title, w.Away = s.ID, s.PID, s.Title, s.away
			pos[s] = i
		}
		sc.Wins = append(sc.Wins, w)
	}
	for _, s := range f.slots {
		if s.own != nil {
			pos[s] = len(sc.Wins)
			sc.Wins = append(sc.Wins, fuseSceneWin{Note: s.own.pane.st.id, Title: s.Title})
		}
	}
	sc.Cur = pos[f.cur]
	if f.split != nil {
		sc.Split = f.split.savedLayout(pos)
	}
	for _, p := range f.pages {
		sp := p.savedLayout(pos)
		sp.Last = pos[p.last]
		sc.Pages = append(sc.Pages, sp)
	}
	for _, s := range f.stash {
		sc.Stash = append(sc.Stash, s.own.pane.st.id)
	}
	if f.focus != nil {
		sc.Focus, sc.FocusLeft = true, f.focus.left
	}
	return sc
}

// resolveLeft：把下标换成这一轮的窗口，没回来的那几扇去掉、其余按原来的相对宽度分；不到两扇为 nil。
func (sp fuseSavedSplit) resolveLeft(slots []*fuseSlot) *fuseSplit {
	at := func(x int) *fuseSlot {
		if x < 0 || x >= len(slots) {
			return nil
		}
		return slots[x]
	}
	idx, shares, joined := sp.panes()
	p, sum := &fuseSplit{}, 0.0
	for i, x := range idx {
		if s := at(x); s != nil && i < len(shares) && !p.has(s) {
			p.slots, p.shares = append(p.slots, s), append(p.shares, shares[i])
			sum += shares[i]
		}
	}
	if len(p.slots) < 2 || sum <= 0 {
		return nil
	}
	for i := range p.shares {
		p.shares[i] /= sum
	}
	for _, x := range joined {
		if s := at(x); p.has(s) {
			p.joined = append(p.joined, s)
		}
	}
	if len(p.joined) != len(p.slots) {
		p.joined = slices.Clone(p.slots)
	}
	if p.last = at(sp.Last); !p.has(p.last) {
		p.last = p.slots[0]
	}
	return p
}

// fuseQuiet：不问用户、不展开面板地打开一份组合要的东西。
type fuseQuietOpen struct {
	set    fuseSet
	titles []string
	wins   []fuseSceneWin           // 与 Members 逐项对应（可以没有）：记着窗口号的先按窗口号认
	named  string                   // 对应的命名组合
	guess  func(bundle string) bool // 标题认不准时，能不能按叠放顺序直接取这个应用的窗口；nil = 都不取，当它暂缺
}

const (
	fuseSceneWait  = 50 * time.Millisecond
	fuseSceneTries = 30 // 应用显示出来后等窗口回到屏上：最多 1.5 秒
	fuseSceneIdleN = 60 // 等上一步摆完：最多 3 秒
)

// await：等记着窗口号的那些窗口回到屏上（应用刚取消隐藏时窗口晚一点才出现）。后台调。
func (q *fuseQuietOpen) await(h fuseHost) {
	for range fuseSceneTries {
		if !slices.ContainsFunc(q.wins, func(w fuseSceneWin) bool {
			pid, ok := h.Owner(w.ID)
			return w.ID != 0 && !w.Away && ok && pid == w.PID && !h.OnScreen(w.ID)
		}) {
			return
		}
		fuseSleep(fuseSceneWait)
	}
}

// match：各成员对上窗口，对不上的留空。窗口号都还在时不用去问各应用的标题。后台调。
func (q *fuseQuietOpen) match(h fuseHost) []macos.Win {
	out := make([]macos.Win, len(q.set.Members))
	var rest []int
	for i, m := range q.set.Members {
		if i < len(q.wins) && q.wins[i].ID != 0 {
			w := q.wins[i]
			// 应用已经收起来的（微信登录后的登录窗口）编号也还在，摆不出来：按标题找它现在露着的
			if pid, ok := h.Owner(w.ID); ok && pid == w.PID && slices.Contains(h.Running(m.Bundle), pid) && (h.OnScreen(w.ID) || !h.Folded(w.ID)) {
				out[i] = macos.Win{ID: w.ID, PID: w.PID, App: m.App, Bundle: m.Bundle, Title: w.Title}
				continue
			}
		}
		rest = append(rest, i)
	}
	if len(rest) == 0 {
		return out
	}
	p := &fuseBatch{restore: &fuseSet{}, named: &fuseNamedSet{}}
	for _, i := range rest {
		p.restore.Members = append(p.restore.Members, q.set.Members[i])
		t := ""
		if i < len(q.titles) {
			t = q.titles[i]
		}
		p.named.Titles = append(p.named.Titles, t)
	}
	for _, w := range h.Windows() {
		if !fuseFullDisplay(w.Frame) && !slices.ContainsFunc(out, func(o macos.Win) bool { return o.ID == w.ID }) {
			p.choices = append(p.choices, w)
		}
	}
	p.resolve()
	for j, i := range rest {
		out[i] = p.matched[j]
		b := q.set.Members[i].Bundle
		if out[i].ID != 0 || q.guess == nil || !q.guess(b) {
			continue
		}
		if k := slices.IndexFunc(p.choices, func(w macos.Win) bool { return w.Bundle == b }); k >= 0 {
			out[i] = p.choices[k]
			p.choices = slices.Delete(p.choices, k, k+1)
		}
	}
	return out
}

// fuseOpenQuiet：静默打开一份组合：不开选窗、不开总览、不启动没在运行的应用，缺的成员当暂缺。融合必须已经关掉、窗口已放回
// （fuseAfterGiving）。live 变成 false 就停手（then 不再调）。then 得到各成员对应的格子（没接入的为 nil；
// 一个都没接入时融合没开）。界面线程。
func (a *app) fuseOpenQuiet(q fuseQuietOpen, live func() bool, then func(slots []*fuseSlot)) {
	h := a.fuseDragHost()
	fuseAsync(func() {
		q.await(h)
		ws := q.match(h)
		fuseAwaitAnswers(h, ws)
		a.onMain(func() {
			if !live() {
				return
			}
			slots := make([]*fuseSlot, len(ws))
			if a.fuse == nil && !a.fuseGiving && slices.ContainsFunc(ws, func(w macos.Win) bool { return w.ID != 0 }) {
				a.fuseDismissBatch()
				p := &fuseBatch{restore: &q.set, matched: slices.Clone(ws), cancel: func() {}, quiet: true}
				if q.named != "" {
					p.named = &fuseNamedSet{Name: q.named}
				}
				a.batch = p
				a.fuseBatchApply(p)
			}
			if f := a.fuse; f != nil {
				for i, w := range ws {
					if k := slices.IndexFunc(f.slots, func(s *fuseSlot) bool { return w.ID != 0 && s.ID == w.ID }); k >= 0 {
						slots[i] = f.slots[k]
					}
				}
			}
			then(slots)
		})
	})
}

// fuseSceneNote：把笔记 id 开进融合当一扇，完了告诉 then（测试替换）。在 init 里赋值：它一路引用回这里，写在声明里是初始化环。
var fuseSceneNote func(a *app, id string, then func(docked bool))

func init() {
	fuseSceneNote = func(a *app, id string, then func(bool)) {
		n, ok := a.store.Note(id)
		if !ok { // 这期间删掉了（空白草稿关窗时会丢掉）
			then(false)
			return
		}
		a.openDetailThen(n, a.fuse != nil, then)
	}
}

// fuseSceneRestore：把现场摆回来。应用要先显示出来（fuseShowApps）；融合必须已经关掉、窗口已放回（fuseAfterGiving）。
// live 变成 false 就停手，不再往下摆、不调 then；其余情况 then 一定会调一次，得到窗口是不是都回来了。界面线程。
func (a *app) fuseSceneRestore(sc *fuseScene, live func() bool, then func(complete bool)) {
	n := len(sc.Set.Members)
	q := fuseQuietOpen{set: sc.Set, wins: sc.Wins[:n], named: sc.Named}
	q.set.Split, q.set.Pages = fuseSavedSplit{}, nil // 横排等笔记停进来以后一次摆好
	for _, w := range q.wins {
		q.titles = append(q.titles, w.Title)
	}
	a.fuseOpenQuiet(q, live, func(slots []*fuseSlot) {
		f := a.fuse
		complete := true
		for i, s := range slots {
			complete = complete && (s != nil || sc.Wins[i].Away || f.waits(i)) // 记的时候就不在的、等着补回的，不算缺
		}
		diag.Push("融合: 恢复现场，窗口 %d 个（都在=%v），停靠笔记 %d 条，暂存 %d 条", n, complete, len(sc.Wins)-n, len(sc.Stash))
		slots = append(slots, make([]*fuseSlot, len(sc.Wins)-n)...)
		over := false
		on := func() bool {
			if !live() || over {
				return false
			}
			if a.fuse != f { // 摆到一半用户自己退出或另开了融合：到此为止，也要告诉调用方
				over = true
				then(complete)
			}
			return !over
		}
		// 先暂存的、再停靠的：收进暂存会拆动横排
		a.fuseSceneNotes(sc.Stash, on, func(_ int, s *fuseSlot) {
			if s != nil {
				a.fuseStashNow(s, nil, ui.Rect{})
			}
		}, func() {
			var ids []string
			for _, w := range sc.Wins[n:] {
				ids = append(ids, w.Note)
			}
			a.fuseSceneNotes(ids, on, func(i int, s *fuseSlot) { slots[n+i] = s }, func() {
				if f == nil { // 一个应用窗口都没回来：笔记已经各自开成独立窗口
					then(complete)
					return
				}
				a.fuseSceneLayout(sc, slots, on, func() { then(complete) })
			})
		})
	})
}

// fuseSceneIdle：上一步摆完了再做 next（摆并排、铺满、改外框都在后台做，期间不接新的）。
func (a *app) fuseSceneIdle(on func() bool, next func()) { a.fuseSceneIdleIn(fuseSceneIdleN, on, next) }

func (a *app) fuseSceneIdleIn(tries int, on func() bool, next func()) {
	if !on() {
		return
	}
	if f := a.fuse; tries == 0 || f == nil || !f.placing && !f.aligning && f.resize == nil && !f.moving() {
		next()
		return
	}
	fuseAsync(func() {
		fuseSleep(fuseSceneWait)
		a.onMain(func() { a.fuseSceneIdleIn(tries-1, on, next) })
	})
}

// fuseSceneNotes：逐条把笔记开进融合，each 得到第几条和它的格子（没停进来为 nil），都完了调 done。
func (a *app) fuseSceneNotes(ids []string, on func() bool, each func(i int, s *fuseSlot), done func()) {
	var step func(i int)
	step = func(i int) {
		a.fuseSceneIdle(on, func() {
			if i == len(ids) {
				done()
				return
			}
			fuseSceneNote(a, ids[i], func(bool) {
				if !on() {
					return
				}
				each(i, a.fuseNoteSlot(ids[i]))
				step(i + 1)
			})
		})
	}
	step(0)
}

// fuseNoteSlot：停在舞台上的笔记 id 的那一格。
func (a *app) fuseNoteSlot(id string) *fuseSlot {
	if f := a.fuse; f != nil {
		for _, s := range f.slots {
			if s.own != nil && s.own.pane.st.id == id {
				return s
			}
		}
	}
	return nil
}

// fuseSceneLayout：窗口、笔记都在了，摆横排比例、当前窗口、收起的页和焦点模式。
func (a *app) fuseSceneLayout(sc *fuseScene, slots []*fuseSlot, on func() bool, done func()) {
	f := a.fuse
	cur := slots[sc.Cur]
	finish := func() {
		a.fuseSceneIdle(on, func() {
			if cur != nil && f.cur != cur {
				a.fuseSwitch(cur)
			}
			f.pages = nil // 换到当前窗口之后再放回收起的页：它单独看时也在某一页里，先放会把整页打开
			for _, sp := range sc.Pages {
				if p := sp.resolveLeft(slots); p != nil {
					f.pages = append(f.pages, p)
				}
			}
			f.prunePages()
			if sc.Focus && f.focus == nil {
				a.fuseFocusSet(f, true, sc.FocusLeft, "恢复现场")
			}
			a.fuseSceneIdle(on, func() {
				if f.cur.own != nil {
					f.cur.own.win.Focus() // 笔记要自己拿键盘；别的应用置前时自己会拿
				}
				a.fuseSnapshot()
				a.fuseRepaint()
				done()
			})
		})
	}
	sp := sc.Split.resolveLeft(slots)
	if sp == nil {
		if f.split != nil {
			a.fuseEndSplit()
		}
		finish()
		return
	}
	if !sp.has(cur) {
		cur = sp.slots[0]
	}
	a.fusePlaceSplitAs(f, sp, cur, true, func(ok bool, why string) {
		if !ok {
			diag.Push("融合: 恢复现场时横排没摆成: %s", why)
		}
		finish()
	})
}
