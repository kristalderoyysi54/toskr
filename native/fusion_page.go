package main

import (
	"math"
	"slices"
	"strings"

	"github.com/egoist/mygo/ui"

	"github.com/toskr/native/internal/diag"
)

// 并排成「页」（用户 2026-12-16：所有并排都成页）：
//   - 切到并排外的窗口时并排不结束，收成一页（f.pages）：几扇照旧交给 fuseAlign 铺满舞台，左栏上它们合成一格叠放的图标
//   - 点那一格（或它的 ⌘ 序号、总览里点其中一扇）恢复整页：按收起时的比例重新摆，当时在用的那扇在前
//   - 只有拖出外框、点「结束并排」、右键「拆开并排」才拆开；其中一扇离开融合、被拉进别的并排，页里不到两扇就散了
//
// 当前的并排（f.split）在左栏上也是一格叠放图标（选中）；收起的页只记各扇、比例和当时在用的那扇，不记位置。

// fuseRailItem：左栏的一格——一个窗口、同一应用的几扇窗口（用户 2026-12-23），或一页并排（page 是 f.split 或 f.pages 里的一页）。
type fuseRailItem struct {
	slots []*fuseSlot // 一页按并排的左右顺序；同一应用的几扇按 f.slots 的顺序
	page  *fuseSplit
	at    *fuseSlot // 这一格占的位置：几扇里在 f.slots 最靠前的那扇（分类、排序按它）
}

// key：左栏这一格的标识（排序、过渡用）。用其中最小的窗口号，换序、换当前窗口都不变。
func (it fuseRailItem) key() string {
	low := it.slots[0].railID()
	for _, s := range it.slots {
		low = min(low, s.railID())
	}
	if it.page == nil {
		return itoa(int(low))
	}
	return "page-" + itoa(int(low))
}

// stacked：同一应用的几扇独立窗口合成的一格。
func (it fuseRailItem) stacked() bool { return it.page == nil && len(it.slots) > 1 }

// beside：把这一格拖到舞台时去横排的那扇。当前窗口在这一格里时，是其余几扇里最近用过的。
func (it fuseRailItem) beside(cur *fuseSlot) *fuseSlot {
	rest := slices.DeleteFunc(slices.Clone(it.slots), func(s *fuseSlot) bool { return s == cur || s.away })
	if !it.stacked() || len(rest) == 0 {
		return it.lead(cur)
	}
	return fuseRailItem{slots: rest}.lead(nil)
}

// lead：点这一格时换到的窗口：当前窗口在里面就是它，收起的页是收起时在用的那扇，同一应用的几扇是最近用过的那扇（在屏上的优先）。
func (it fuseRailItem) lead(cur *fuseSlot) *fuseSlot {
	if slices.Contains(it.slots, cur) {
		return cur
	}
	if p := it.page; p != nil && p.last != nil && slices.Contains(it.slots, p.last) {
		return p.last
	}
	best := it.slots[0]
	if it.page == nil {
		for _, s := range it.slots[1:] {
			if best.away && !s.away || best.away == s.away && s.used > best.used {
				best = s
			}
		}
	}
	return best
}

// railPick：点这一格换到哪一扇。同一应用的几扇里先去等你确认的，再去出错停下、做完了还没看的（用户 2026-12-23），正看着的这扇不算；没有就是 lead。
func (f *fusion) railPick(it fuseRailItem) *fuseSlot {
	if it.stacked() {
		for _, st := range []fuseState{fuseAsk, fuseFail, fuseDone} {
			hits := slices.DeleteFunc(slices.Clone(it.slots), func(s *fuseSlot) bool { return s == f.cur || f.stateOf(s) != st })
			if len(hits) > 0 {
				return fuseRailItem{slots: hits}.lead(nil)
			}
		}
	}
	return it.lead(f.cur)
}

// railMates：和 s 合成一格的几扇窗口（含它自己），没有合在一起为 nil。
func (f *fusion) railMates(s *fuseSlot) []*fuseSlot {
	for _, it := range f.railItems() {
		if it.stacked() && slices.Contains(it.slots, s) {
			return it.slots
		}
	}
	return nil
}

// pageOf：s 所在的那页（当前并排或收起的页），不在任何一页为 nil。
func (f *fusion) pageOf(s *fuseSlot) *fuseSplit {
	if f.split.has(s) {
		return f.split
	}
	return f.parkedOf(s)
}

// parkedOf：s 所在的收起的那页。
func (f *fusion) parkedOf(s *fuseSlot) *fuseSplit {
	for _, p := range f.pages {
		if p.has(s) {
			return p
		}
	}
	return nil
}

// 单独看时当前窗口仍归原页。先置前再收页，否则 fuseSwitch 会立刻恢复整页。
func (a *app) fuseSolo(f *fusion, p *fuseSplit, s *fuseSlot) {
	if a.fuse != f || f.split != p || !p.has(s) || s.away || !f.splitLive(s) ||
		f.resize != nil || f.aligning || f.placing || f.moving() || f.shot || f.overview != nil || a.fuseDropBusy() {
		return
	}
	a.fuseEndSplit()
	a.fuseSwitch(s)
	f.shelvePage(p, s)
	a.fuseRepaint()
	a.showHUD("info", trAs("点左栏叠放图标返回横排", "Click the stacked icon to restore the split"))
}

func fuseShareLabel(shares []float64) string {
	parts := make([]string, len(shares))
	left := 100
	for i, share := range shares {
		n := int(math.Round(share * 100))
		if i == len(shares)-1 {
			n = left
		}
		left -= n
		parts[i] = itoa(n) + "%"
	}
	return strings.Join(parts, " · ")
}

// pageName：横排里第 i 扇在菜单里叫什么。笔记按标题；同名的几扇带上窗口标题才分得清。
func (a *app) pageName(slots []*fuseSlot, i int) string {
	if a.shadeHides(slots[i]) {
		return a.railTitle(slots[i], i)
	}
	name := func(s *fuseSlot) string {
		if s.own != nil {
			return s.Title
		}
		return a.slotName(s)
	}
	n := name(slots[i])
	for j, x := range slots {
		if j != i && name(x) == n {
			return n + " · " + a.railTitle(slots[i], i)
		}
	}
	return n
}

// railItems：左栏各格，按 f.slots 的顺序；一页的几扇合成一格，放在其中最靠前那扇的位置，格里按并排的左右顺序。
// 页以外，同一应用（同进程）、同一分类的几扇窗口也合成一格；想让某一扇单独占一格，给它换个分类。
func (f *fusion) railItems() []fuseRailItem {
	var out []fuseRailItem
	seen := map[*fuseSplit]bool{}
	for _, s := range f.slots {
		p := f.pageOf(s)
		if p == nil {
			if s.own != nil { // 笔记单独一扇不占左栏：Toskr 自己的内容列在右侧侧脊（用户 2026-12-16）
				continue
			}
			if i := slices.IndexFunc(out, func(it fuseRailItem) bool {
				return it.page == nil && it.at.PID == s.PID && it.at.Bundle == s.Bundle && it.at.fuseGroup() == s.fuseGroup()
			}); i >= 0 {
				out[i].slots = append(out[i].slots, s)
			} else {
				out = append(out, fuseRailItem{slots: []*fuseSlot{s}, at: s})
			}
			continue
		}
		if seen[p] {
			continue
		}
		seen[p] = true
		var members []*fuseSlot
		for _, x := range p.slots {
			if slices.Contains(f.slots, x) {
				members = append(members, x)
			}
		}
		// 只有笔记的一页通常只在侧脊，单独看时保留返回横排的入口。
		if p != f.split && p.has(f.cur) || slices.ContainsFunc(members, func(x *fuseSlot) bool { return x.own == nil }) {
			out = append(out, fuseRailItem{slots: members, page: p, at: s})
		}
	}
	return out
}

// shelvePage：当前并排收成一页（切到并排外的窗口时）。last = 收起时在用的那扇。
func (f *fusion) shelvePage(p *fuseSplit, last *fuseSlot) {
	if p == nil || slices.Contains(f.pages, p) {
		return
	}
	p.last = last
	p.dragged, p.live, p.shots = nil, false, nil
	f.pages = append(f.pages, p)
	f.prunePages()
	diag.Push("融合: 横排 %v 收成一页（共 %d 页）", fuseSplitIDs(p), len(f.pages))
}

// prunePages：收起的页里去掉已经离开融合、已经在当前并排里的窗口，不到两扇的页散掉。
func (f *fusion) prunePages() {
	f.pages = slices.DeleteFunc(f.pages, func(p *fuseSplit) bool {
		for _, s := range slices.Clone(p.slots) {
			if !slices.Contains(f.slots, s) || f.split.has(s) {
				*p = *p.without(s)
			}
		}
		return len(p.slots) < 2
	})
	for _, p := range f.pages {
		if !p.has(p.last) {
			p.last = nil
		}
	}
}

// fuseOpenPage：恢复收起的那页，active 在前（停着的笔记窗拿键盘）。
// raised：active 是用户用 ⌘Tab / 点 Dock 自己换到最上面的——恢复不成时它照样是当前窗口，从这页里拿出来（当前窗口不能留在收起的页里）；
// 用户点的左栏那一格恢复不成就留着这一页，可以再点。页里有暂时离开（最小化、在别的桌面）的窗口时先把它拿出来。
func (a *app) fuseOpenPage(pg *fuseSplit, active *fuseSlot, raised bool) {
	f := a.fuse
	if !slices.Contains(f.pages, pg) || !pg.has(active) {
		return
	}
	f.keepSeats(pg)
	for _, s := range slices.Clone(pg.slots) {
		if s != active && (s.away || !f.splitLive(s)) {
			*pg = *pg.without(s)
		}
	}
	single := func(why string) { // 不再成页：按一个窗口换过去
		f.pages = slices.DeleteFunc(f.pages, func(p *fuseSplit) bool { return p == pg })
		diag.Push("融合: 收起的横排 %v 散了（%s）", fuseSplitIDs(pg), why)
		if raised {
			a.fuseSetCur(active, "到了最上面")
		} else {
			a.fuseSwitch(active)
		}
	}
	if len(pg.slots) < 2 || active.away || !f.splitLive(active) {
		single("只剩一扇或它不在当前桌面")
		return
	}
	// 摆好以后由 prunePages 去掉旧页。等待窗口答复时退出或定时保存，仍能记住这页。
	np := &fuseSplit{slots: slices.Clone(pg.slots), shares: slices.Clone(pg.shares), joined: slices.Clone(pg.joined)}
	diag.Push("融合: 恢复一页横排 %v", fuseSplitIDs(np))
	a.fuseVeilHold(f)
	a.fusePlaceSplit(f, np, active, func(ok bool) {
		if a.fuse != f {
			return
		}
		a.fuseVeilDrop(f)
		switch {
		case ok && active.own != nil:
			active.own.win.Focus()
		case ok:
		case raised && f.cur != active:
			if pg.has(active) {
				*pg = *pg.without(active)
				f.prunePages()
			}
			a.fuseSetCur(active, "到了最上面")
		default:
			a.fuseRepaint()
		}
	})
}

// fuseUrgent：几扇里最要紧的状态（等确认 > 出错停下 > 已完成 > 运行中 > Dock 有更新 > 久无事件 > 常驻服务），叠放格右上角标它。
func (f *fusion) fuseUrgent(slots []*fuseSlot) (fuseState, *fuseSlot) {
	rank := map[fuseState]int{fuseAsk: 7, fuseFail: 6, fuseDone: 5, fuseRun: 4, fuseNews: 3, fuseStale: 2, fuseService: 1}
	best, who := fuseQuiet, (*fuseSlot)(nil)
	for _, s := range slices.Backward(slots) {
		if st := f.stateOf(s); rank[st] >= rank[best] && st != fuseQuiet {
			best, who = st, s
		}
	}
	return best, who
}

// fuseUnpage：右键「拆开并排」——当前并排结束（几扇铺满），收起的页直接散掉。
func (a *app) fuseUnpage(pg *fuseSplit) {
	f := a.fuse
	if pg == f.split {
		if f.resize == nil {
			a.fuseEndSplit()
			a.fuseSwitch(f.cur)
		}
		return
	}
	f.pages = slices.DeleteFunc(f.pages, func(p *fuseSplit) bool { return p == pg })
	diag.Push("融合: 拆开收起的横排 %v", fuseSplitIDs(pg))
	a.fuseRepaint()
}

// fuseRailFace：一个窗口在左栏上的图标（size 见方）：应用图标；笔记窗是一张纸的样子；都没有时首字。
func (a *app) fuseRailFace(c *ui.Context, s *fuseSlot, size float32, ink fuseInk) ui.Element {
	if s.own != nil {
		return ui.Box(c).Size(size, size).Radius(size*.24).Background(ui.RGB(255, 248, 230)).Border(1, ui.RGBA(166, 98, 0, 60)).Center().
			Children(func() { licon(c, "file-text", size*.62, ui.RGB(166, 98, 0)) })
	}
	if a.shadeHides(s) {
		return ui.Box(c).Size(size, size).Center().Key("shade").Transition(fuseSwapTr(c)).Children(func() { licon(c, "eye-off", size*.78, ink.muted) })
	}
	if img := a.appIcon(s.Bundle); img != nil {
		if a.shadePrivate(s.Bundle) { // 遮着和揭开之间淡入淡出
			return ui.Image(c, img).Size(size, size).Key("face").Transition(fuseSwapTr(c))
		}
		return ui.Image(c, img).Size(size, size)
	}
	first := "·"
	if r := []rune(s.App); len(r) > 0 {
		first = string(r[0])
	}
	return ui.Box(c).Size(size, size).Center().Children(func() { text(c, first, size*.6, size*.72, 600, ink.muted) })
}

// fuseRailPage：一页并排在左栏上的格——几扇的图标斜着叠在一起（最多叠 3 个，多的在右下角记个数），
// 当前在用 / 收起时在用的那扇在最上面。点它恢复这一页；右键可拆开。
func (a *app) fuseRailPage(c *ui.Context, ground ui.Color, f *fusion, it fuseRailItem, index int) ui.Element {
	ink := fuseInkOn(ground)
	names := make([]string, len(it.slots))
	for i, s := range it.slots {
		names[i] = a.slotName(s)
		if s.own != nil {
			names[i] = s.Title
		}
	}
	active := it.page == f.split
	solo := !active && it.page.has(f.cur)
	tip := trAs("横排 · ", "Split · ") + joinNames(names)
	if solo {
		tip = trAs("返回横排 · ", "Restore split · ") + fuseShareLabel(it.page.shares) + " · " + joinNames(names)
	}
	urgent, who := f.fuseUrgent(it.slots)
	hint := tip // 列表出来之前先说是哪几扇、谁要处理（同单个窗口那格）；分类、⌘N、怎么操作留给读屏
	if who != nil {
		hint += " · " + names[slices.Index(it.slots, who)] + " " + tr(fuseStateNames[urgent])
	}
	desc := hint + "  ·  " + tr(it.at.fuseGroup())
	if fuseHasNumber(index) {
		desc += "  ⌘" + itoa(index+1)
	}
	if !active {
		desc += "  ·  " + trAs("点按恢复这一页", "Click to restore this page")
	}
	cell := ui.Box(c).Size(fuseRailCell, fuseRailCell).Radius(rr(9)).Center().Key("fuse-page-" + it.key()).Role(ui.RoleButton).Label(tip).Description(desc)
	a.fuseHoverPreview(f, cell, it.lead(f.cur), it.page)                                           // 列出各扇（用户 2026-12-23）
	if p := f.preview; f.fill.over == "" && (p == nil || p.page != it.page || p.rect.Width == 0) { // 列表出来了，文字提示让给它
		ui.TooltipBase(c, cell, func(t ui.Element) {
			t.AttachTo(cell, ui.AnchorEnd, ui.AnchorStart).MarginStart(10)
			fuseRailTip(c, t, tok(c), hint)
		})
	}
	bg := ui.Transparent
	if !active && cell.Hovered() {
		bg = ink.track
	}
	fadeColor(cell, "bg", bg, tweenControl)
	lead := it.lead(f.cur)
	order := slices.DeleteFunc(slices.Clone(it.slots), func(s *fuseSlot) bool { return s == lead })
	order = append(order, lead) // 在用的那扇最后画、在最上面
	shown := order[max(0, len(order)-3):]
	// 两扇：17 点的图标错开 9 点；三扇：15 点错开 6 点——叠起来都在 28 点见方里
	size, step := float32(17), float32(9)
	if len(shown) == 3 {
		size, step = 15, 6
	}
	hovered := cell.Hovered() && !reduceMotion(c)
	span := size + 2 + step*float32(len(shown)-1)
	cell.Children(func() {
		ui.Box(c).Size(span+2, span+2).PassThrough().Children(func() {
			for j, s := range shown {
				off := step * float32(j)
				if hovered { // 悬停时扇开一点，看得出是几扇
					off += float32(j) * 1.5
				}
				// 每扇一张小卡：底色同外框、细边 + 一点阴影，叠在上面的压住下面的
				face := shade(ui.Box(c).Absolute().Left(off).Top(off).Size(size+2, size+2).Radius(rr(5)).Background(ground).
					Border(1, ink.tick), tok(c), shadeRest).Center().PassThrough().
					Key("face-" + itoa(int(s.railID()))).Transition(fuseRailTr(c, true))
				face.Children(func() { a.fuseRailFace(c, s, size-2, ink).PassThrough() })
			}
		})
		if slices.ContainsFunc(it.slots, func(x *fuseSlot) bool { return x.filled }) {
			fuseFilledMark(c, ground, ink)
		}
		a.fuseStateMark(c, urgent, ground, ink) // 几扇里最要紧的那个状态，同单个窗口那格的右上角
		numbers := f.showNumbers && f.railSort.active == "" && f.resize == nil && fuseHasNumber(index)
		if extra := len(it.slots) - len(shown); (extra > 0 || solo) && !numbers { // 左下角：斜着叠的几扇空出来的那一角，不压住在用的那扇；按住 ⌘ 出编号时让给编号
			ui.Box(c).Absolute().Left(-1).Bottom(-1).Size(15, 15).Radius(rr(5)).Center().Background(ink.fg).Border(1, ground).PassThrough().
				Key("more").Transition(fusePopTr(c)).Children(func() {
				if solo {
					licon(c, "undo-2", 11, fuseInkOn(ink.fg).fg).PassThrough()
				} else {
					text(c, "+"+itoa(extra), 8, 11, 700, fuseInkOn(ink.fg).fg).SingleLine()
				}
			})
		}
		if numbers { // 同单个窗口那格的编号
			ui.Box(c).Absolute().Left(-2).Bottom(-1).Size(15, 15).Radius(5).Center().Background(ink.fg).PassThrough().
				Key("num").Transition(fusePopTr(c)).Children(func() {
				text(c, itoa(index+1), 11, 14, 650, fuseInkOn(ink.fg).fg).FontFeatures("tnum").PassThrough()
			})
		}
	})
	return cell
}

// joinNames：几个名字用顿号连起来（英文界面用逗号）。
func joinNames(names []string) string {
	sep := "、"
	if langEN.Load() {
		sep = ", "
	}
	out := ""
	for i, n := range names {
		if i > 0 {
			out += sep
		}
		out += n
	}
	return out
}
