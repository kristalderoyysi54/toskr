package main

import (
	"slices"
	"time"

	"github.com/egoist/mygo"
	"github.com/egoist/mygo/ui"

	"github.com/toskr/native/internal/macos"
	"github.com/toskr/native/internal/store"
)

// 页面预热：一页第一次画，或隔一阵没画（mygo 的排版缓存 240 帧没用到就丢，60Hz 约 4 秒、120Hz 约 2 秒），首帧要重新排版，
// 正好落在侧脊展开、换页动画的第一帧上，看着就是卡一下（无头实测第一次 21–36ms、隔一阵再开 7–10ms，缓存还在时不到 1ms）。
// 所以提前排：没人操作时各页排一次，光标移到入口上、快捷键的修饰键刚按下时再补排。
type pageWarm struct {
	want []int             // 等着排的页，一帧排一页
	at   map[int]time.Time // 各页上次画过或排过的时刻
	full bool              // 接着要开的是完整面板，不是侧脊旁的单页卡片：两种宽度不一样
	undo func()            // 还原排之前的滚动位置：藏着排的视口高度和真页面差一点，滚到底时会被夹走几点
}

const pageWarmKeep = 1500 * time.Millisecond // 这么久之内画过的不用补排（120Hz 屏约 2 秒就丢）

// warmPage：下一帧在看不见的地方把第 p 页排一遍；刚画过的不排。
func (a *app) warmPage(now time.Time, p int) {
	if slices.Contains(a.warm.want, p) || now.Sub(a.warm.at[p]) < pageWarmKeep {
		return
	}
	a.warm.want = append(a.warm.want, p)
	if a.panel != nil {
		a.panel.Invalidate()
	}
}

// warmIdle：没人操作时把还没画过的页各排一次，一拍一页。
func (a *app) warmIdle() {
	for _, p := range a.visiblePages() {
		if _, ok := a.warm.at[p]; !ok {
			if fuseInputIdle() {
				a.warmPage(time.Now(), p)
			}
			return
		}
	}
}

// warmKeys：面板开着、⌘ / ⌃ 按下了，接着多半是 ⌘←→ / ⌃Tab 换页。键盘没有悬停这一步，趁后一个键还没按，把别的页排好；
// 换页动画播着时不排。
func (a *app) warmKeys(c *ui.Context) {
	m, now := c.Modifiers(), c.Now()
	if !(m&ui.Cmd != 0 && held(macos.FlagCommand) || m&ui.Ctrl != 0 && held(macos.FlagControl)) ||
		a.prevPage >= 0 && (a.pageAt.IsZero() || now.Sub(a.pageAt) <= pageSlideTime) {
		return
	}
	for _, p := range a.visiblePages() {
		if p != a.page {
			a.warmPage(now, p)
		}
	}
}

// warmHotkey（键盘监听线程上调）：全局快捷键的修饰键按齐了，或双击的第一击刚松开，接着多半要展开侧脊。
func (a *app) warmHotkey(st store.Settings, mods uint64, tapped bool) {
	holds := func(acc string) bool {
		_, f, ok := accelKeycode(acc)
		return ok && mods != 0 && f == mods
	}
	panel, note := tapped || holds(st.PanelHotkey), holds(st.NewNoteKey)
	if panel || note {
		go mygo.RunOnMain(func() { a.warmSpine(time.Now(), panel, note) }) // RunOnMain 会等界面线程做完：在监听线程上等，界面一忙第二击就记晚了，双击不认
	}
}

// warmSpine：侧脊收着时，先排好展开后要画的页：开关面板画停留的那一页，新建笔记画笔记页。
func (a *app) warmSpine(now time.Time, panel, note bool) {
	if f := a.fuse; f == nil || f.open || f.slide.active {
		return
	}
	a.warm.full = true
	if panel {
		a.warmPage(now, a.page)
	}
	if note {
		a.warmPage(now, pageNotes)
	}
}

// warmDraw：把排着队的一页按面板展开后的宽度排一遍，只排版、不显示、不接输入。
func (a *app) warmDraw(c *ui.Context, k tokens) {
	p := -1
	for p < 0 && len(a.warm.want) > 0 {
		if q := a.warm.want[0]; c.Now().Sub(a.warm.at[q]) >= pageWarmKeep { // 排队之后已经画过（这一帧刚展开）就不用排了
			p = q
		}
		a.warm.want = a.warm.want[1:]
	}
	if p < 0 {
		return
	}
	if p != a.page { // 没停在这一页时它的列表是上次的，先换成现在的（reload 只更新当前页）
		if p == pageClip {
			a.clipList = a.clipsOf(a.store.Notes())
		} else if a.page == pageClip {
			a.noteGroups = a.groups()
		}
	}
	scroll := &a.noteScroll
	switch p {
	case pageClip:
		scroll = &a.clipScroll
	case pageTasks:
		scroll = &a.taskScroll
	}
	y := scroll.Y
	a.warm.undo = func() { scroll.Y = y }
	w, _ := panelSize(a.store.Settings())
	if f := a.fuse; f != nil && !f.open && !a.warm.full && a.fuseCardFits(f) {
		w = a.fuseCardWidth(f)
	}
	_, h := c.Size()
	ui.Column(c).Absolute().Left(0).Top(0).Size(float32(w)/c.Zoom(), h).Opacity(0).Disabled(true).DimDisabled(false).
		IgnoreInput(true).AccessHidden(true).Key("page-warm").Children(func() {
		if a.fuse != nil && !a.fuse.open && !a.hbar() && !k.th.Opaque() { // 侧脊收着：标题栏、页签也还没排过
			a.mainHeader(c, k)
			a.tabs(c, k)
		}
		a.pageBody(c, k, p)
	})
	c.AnimationFrame() // 紧接着画一帧没有它的：不然点开时上一帧还是这一层，首帧之后要多跑一串过渡帧（无头实测 20 帧，补了这一帧是 1 帧）
}
