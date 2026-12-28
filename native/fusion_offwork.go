package main

import (
	"fmt"
	"slices"
	"strings"
	"time"

	"github.com/egoist/mygo"
	"github.com/egoist/mygo/ui"

	"github.com/toskr/native/internal/diag"
)

// 下班倒计时和收工卡（用户 2026-12-22）。侧脊多一格圆环，停上去看还有多久下班、离放假几天；到点在格子旁边弹出收工卡：
// 哪些 AI 还没完、一个按钮把现场封存，下个工作日上班时提醒恢复。时间怎么算见 offwork.go。
// 午饭到点只出气泡：吃完还回来，不封存（用户 2026-12-23 把下班分成中午和晚上两次）。
//
// 卡片和「现场」浮层（fusion_scene_pop.go）一样画在外框上、落在舞台的洞里：露着的时候它的矩形加进外框接鼠标的区域，
// 藏起、关掉时立即撤回。自己点开的指针移开就收；到点弹出的一直留着，直到关掉、点了哪个按钮、或者换了一天。

// offworkIcon：侧脊那一格的身份。画的是圆环，没有对应的 lucide 图标。
const offworkIcon = "offwork"

const (
	offworkCellMin = 20               // 右栏每格比这还矮时不出这一格
	offworkSoon    = 15 * time.Minute // 最后这么久圆环换成琥珀色
	offworkLate    = 2 * time.Hour    // 过点超过这么久（睡眠、一直在共享屏幕）就不提醒了
	offworkLunch   = 30 * time.Minute // 午饭的提醒只管这么久：再晚就不弹了，弹着没点的也收掉

	offworkW    = 286
	offworkPad  = 14
	offworkHead = 38 // 标题两行
	offworkGap  = 10
	offworkRowH = 34 // 一个没完的 AI
	offworkSep  = 4
	offworkLink = 20                                                                   // 「先看日报草稿」
	offworkRest = 2 + 2*offworkPad + offworkHead + 3*offworkGap - 4 + 34 + offworkLink // 列表以外：边框、边距、标题、主按钮、链接和间隔
)

// offworkSpot：侧脊「下班」格的中心和半高，距侧脊上沿。
type offworkSpot struct{ y, half int }

type fuseOffwork struct {
	stay   bool      // 到点自动弹出的：指针移开不收
	hidden bool      // 外框此刻出不了浮层（面板展开、在拖动、前台是别的应用…）：先藏着，能出了再露出来
	day    time.Time // 哪一天弹出的
	leftAt time.Time
	rect   mygo.Rectangle // 外框局部坐标
}

func (m *fuseOffwork) shown() bool { return m != nil && !m.hidden }

// offworkState：到点提醒走到哪一步。只在界面线程读写。
type offworkState struct {
	armed   time.Time // 见过「还没到」的那个时刻（午饭或下班）。跨过它才提醒：启动时已经过点的不提醒
	held    string    // 到点了但正忙，推后着
	lunch   int       // 午饭气泡的代次（hudGen）；0 = 没弹过
	lunchAt time.Time // 它什么时候弹出的
}

// —— 到点 ——

// busyWhy：此刻不适合弹出提醒的原因；空 = 可以弹。提醒里有应用名和现场名，共享屏幕时不能露。
func (a *app) busyWhy() string {
	switch {
	case a.shade.shared || shadeWatched():
		return "有程序在看屏幕"
	case a.boss != nil:
		return "在工作台上"
	case a.focus != nil || a.fuseSwapped():
		return "专注中"
	case a.shot != nil || a.fuse != nil && a.fuse.shot:
		return "正在截图"
	case a.deliverBusy, a.shelf.busy, a.shelf.freeing:
		return "正在发送或换现场"
	}
	return ""
}

// offworkTick：每 30 秒看一次到没到午饭、下班时间；到了但正忙时等忙完。
func (a *app) offworkTick() {
	w := &a.work
	if w.lunch > 0 && w.lunch == a.hudGen && a.now().Sub(w.lunchAt) >= offworkLunch {
		a.dismissHUD() // 吃完回来不该还挂着
	}
	o, ok := a.offworkToday()
	late, name := offworkLate, ""
	if ok && w.armed.Equal(o.start) { // 跨过了午饭，倒计时已经换成下班
		if o.left > 0 {
			o, late, name = offwork{end: o.start, left: o.start.Sub(a.now()), lunch: true}, offworkLunch, "午饭"
		} else {
			w.armed = o.end // 一觉睡到下班以后：只提醒下班
		}
	}
	switch {
	case !ok:
		w.armed = time.Time{}
	case o.left > 0:
		w.armed, w.held = o.end, ""
	case w.armed.IsZero():
	case !w.armed.Equal(o.end) || -o.left > late: // 过点后才改的时间，或者太晚了
		w.armed = time.Time{}
	default:
		why := a.busyWhy()
		if why != w.held && why != "" {
			diag.Push("下班: %s到点了，%s，先不弹", name, why)
		}
		if w.held = why; why == "" {
			w.armed = time.Time{}
			a.offworkDue(o)
		}
	}
}

// offworkDue：到点了。午饭出气泡；下班时融合开着、出得了浮层就弹收工卡，不然也出气泡。
func (a *app) offworkDue(o offwork) {
	if o.lunch {
		diag.Push("下班: 午饭到点，出气泡")
		a.showHUDForce("due", offworkTitle(o))
		a.work.lunch, a.work.lunchAt = a.hudGen, a.now()
		return
	}
	f := a.fuse
	if f != nil && a.offworkOpen(f, true) {
		diag.Push("下班: 到点，弹出收工卡，没完的 AI %d 个", len(f.unfinished()))
		return
	}
	diag.Push("下班: 到点，出气泡（融合开着=%v）", f != nil)
	a.showHUDForce("due", offworkTitle(o))
	if f != nil {
		a.hudOfferAction(a.offworkSealLabel(), "archive", a.offworkSeal)
	} else {
		a.hudOfferAction(trAs("看日报草稿", "Daily report"), "notebook-pen", a.openDaily)
	}
}

// offworkTitle：「12:00，该吃饭了」「18:30，该下班了」；还没到点时写还有多久。
func offworkTitle(o offwork) string {
	at := clockText(o.end, "15:04")
	switch {
	case o.left > 0:
		return o.leftText()
	case o.lunch: // 12 小时制写成「下午12:00」，午饭不用分上下午
		return fmt.Sprintf(trAs("%s，该吃饭了", "%s. Time for lunch"), strings.TrimLeft(at, "上下午"))
	}
	return fmt.Sprintf(trAs("%s，该下班了", "%s. Time to go home"), at)
}

// offworkMore：悬停提示的第二行。上午写离下班还有多久，过了午饭写今天周几、离放假几天。
func (a *app) offworkMore(o offwork) string {
	now := a.now()
	if !o.lunch {
		return offworkDayText(now)
	}
	_, _, end := workHours(a.store.Settings(), now)
	return offwork{end: end, left: end.Sub(now)}.leftText()
}

// offworkWake：下个工作日的上班时间。
func (a *app) offworkWake() time.Time {
	start, _, _ := workHours(a.store.Settings(), nextWorkday(a.now()))
	return start
}

func (a *app) offworkSealLabel() string {
	return fmt.Sprintf(trAs("封存，%s 叫我", "Set aside until %s"), wakeText(a.offworkWake(), a.now()))
}

func (a *app) offworkSeal() { a.sceneSealWake(a.offworkWake()) }

// —— 没完的 AI ——

// offworkAI 是一扇还有 AI 没完的窗口。
type offworkAI struct {
	slot  *fuseSlot
	state fuseState
	since time.Time // 从什么时候开始的；零 = 不知道
}

// unfinished：等你确认的在前，然后是在跑的、出错停下还没看的、久无动静的。
func (f *fusion) unfinished() (out []offworkAI) {
	for _, s := range f.slots {
		if st := f.stateOf(s); st == fuseAsk || st == fuseRun || st == fuseFail || st == fuseStale {
			out = append(out, offworkAI{s, st, f.agents.since(s, st)})
		}
	}
	slices.SortStableFunc(out, func(x, y offworkAI) int { return fuseRank(y.state) - fuseRank(x.state) })
	return out
}

func offworkAIText(st fuseState) string {
	switch st {
	case fuseAsk:
		return tr("等你确认")
	case fuseRun:
		return trAs("还在跑", "Still running")
	}
	return tr(fuseStateNames[st])
}

// —— 卡片的开关 ——

// offworkRect：卡片的位置：下沿和格子对齐、往上长，不出舞台。放不下时 ok 为 false。
func (f *fusion) offworkRect(rows int) (r mygo.Rectangle, ok bool) {
	s, slot := fuseStage(f.frame.Width, f.frame.Height), fuseSpineSlot(f.frame.Width, f.frame.Height)
	w, room := min(offworkW, s.Width-16), s.Height-16-offworkRest
	if w < 220 || room < offworkRowH || f.offworkAt.half == 0 {
		return r, false
	}
	h := offworkRest + min(max(rows, 1)*(offworkRowH+offworkSep)-offworkSep, room)
	top := min(max(slot.Y+f.offworkAt.y+f.offworkAt.half+8-h, s.Y+8), s.Y+s.Height-8-h)
	return mygo.Rectangle{X: slot.X - 14 - w, Y: top, Width: w, Height: h}, true
}

func (a *app) offworkToggle() {
	f := a.fuse
	if f.offwork.shown() {
		a.offworkDismiss(f)
	} else if !a.offworkOpen(f, false) {
		a.showHUD("info", trAs("窗口太小，放不下收工卡", "The window is too small for the wrap-up card"))
	}
}

// offworkOpen：打开卡片；出不来时返回 false。
func (a *app) offworkOpen(f *fusion, stay bool) bool {
	r, ok := f.offworkRect(len(f.unfinished()))
	if !ok || !a.fuseCanScenePop(f) || stay && f.cardOn() { // 正在页面卡片里做事：不打断
		return false
	}
	a.fuseCardClose("打开收工卡")
	f.spineFocus = ""
	f.closePreview()
	f.closeViewMenu()
	f.closeScenePop()
	f.setSpineTip(fuseSpineTip{})
	f.offwork = &fuseOffwork{stay: stay, day: a.now(), rect: r}
	f.previewRegion()
	a.fuseRepaint()
	return true
}

func (f *fusion) closeOffwork() {
	if f.offwork != nil {
		f.offwork = nil
		f.previewRegion()
	}
}

// asideOffwork：旁边要弹别的浮层：自己点开的收掉，到点弹出的先藏着，等那个收了再露出来。
func (f *fusion) asideOffwork() {
	if m := f.offwork; m != nil && m.stay {
		m.hidden = true
		f.previewRegion()
	} else {
		f.closeOffwork()
	}
}

// offworkDismiss：收起卡片，把点按时拿走的键盘还给停靠的应用。
func (a *app) offworkDismiss(f *fusion) {
	f.closeOffwork()
	a.fuseRepaint()
	if f.overview == nil && f.tour == nil && !f.open {
		a.fuseYieldMoveKey(f)
	}
}

// fuseOffworkTick：fuseTick 每拍调。倒计时过一分钟重画一次；卡片开着时看该不该藏、该不该收。
func (a *app) fuseOffworkTick(f *fusion) {
	now := a.now()
	if m := now.Hour()*60 + now.Minute(); m != f.offworkMin {
		f.offworkMin = m
		if a.panel != nil && a.store.Settings().WorkOn {
			a.panel.Invalidate()
		}
		if f.offwork.shown() {
			a.fuseRepaint()
		}
	}
	m := f.offwork
	if m == nil {
		return
	}
	r, ok := f.offworkRect(len(f.unfinished()))
	can := ok && a.fuseCanScenePop(f) && f.scenePop == nil && !f.cardOn()
	switch {
	case !m.stay && !can, !sameDay(m.day, now):
		a.offworkDismiss(f)
		return
	case can == m.hidden:
		m.hidden = !can
		f.previewRegion()
		a.fuseRepaint()
	}
	if !can {
		return
	}
	if r != m.rect { // 外框大小或没完的 AI 个数变了
		m.rect = r
		f.previewRegion()
	}
	if m.stay || f.popHolds(m.rect, f.offworkAt.y, f.offworkAt.half) {
		m.leftAt = time.Time{}
		return
	}
	at := fuseNow()
	if m.leftAt.IsZero() {
		m.leftAt = at
	}
	if fuseMouseDown() || at.Sub(m.leftAt) >= scenePopGrace {
		a.offworkDismiss(f)
	}
}

// —— 画 ——

// offworkRing：剩下的时间占一天的多少；满圈是刚上班，空圈是到点了。
func offworkRing(c *ui.Context, size, frac float32, soon bool, ground ui.Color, ink fuseInk) {
	col := ink.fg.Alpha(.8)
	if soon {
		col = fuseNewsColor(ground, ink)
	}
	ui.Box(c).Size(size, size).Shrink(0).Draw(func(p *ui.Painter, r ui.Rect) { strokeRing(p, r, size/6, frac, ink.fg.Alpha(.2), col) })
}

// fuseOffworkView：收工卡（外框的视图里调）。
func (a *app) fuseOffworkView(c *ui.Context, k tokens, f *fusion) {
	var act func()
	if f.offwork.shown() && c.Shortcut(0, ui.KeyEscape) {
		act = func() {}
	}
	o, today := a.offworkToday()
	ui.Overlay(c, func() {
		m := f.offwork
		if !m.shown() || f.bye != nil || !today {
			return
		}
		r, left := m.rect, f.unfinished()
		shade(ui.Column(c).Absolute().Left(float32(r.X)).Top(float32(r.Y)).Size(float32(r.Width), float32(r.Height)).Padding(offworkPad).Gap(offworkGap).
			Background(k.card).Radius(rr(13)).Border(1, k.floatBorder), k, shadePop).
			Key("offwork").Transition(fuseFadeTr(c, ui.Motion{Opacity: 0, X: 6})).Children(func() {
			ui.Row(c).Height(offworkHead).Gap(8).Shrink(0).AlignItems(ui.Start).Children(func() {
				ui.Column(c).Grow(1).Basis(0).Gap(2).Children(func() {
					text(c, offworkTitle(o), 14, 20, 600, k.fg).SingleLine()
					text(c, offworkDayText(a.now()), 11, 16, 400, k.muted).SingleLine()
				})
				if offworkClose(c, k) {
					act = func() {}
				}
			})
			ui.Scroll(c).FillWidth().Grow(1).Basis(0).Scrollbars(false).Children(func() {
				ui.Column(c).FillWidth().Gap(offworkSep).Children(func() {
					if len(left) == 0 {
						ui.Row(c).FillWidth().Height(offworkRowH).Padding(0, 10).Gap(8).Radius(rr(8)).Background(k.track.Alpha(.6)).AlignItems(ui.Center).Children(func() {
							licon(c, "check", 14, fuseDoneColor(k.card, fuseInkOn(k.card)))
							text(c, trAs("没有还在跑的 AI", "No AI is still running"), 12, 17, 450, k.fg).SingleLine()
						})
					}
					for _, x := range left {
						if a.offworkRow(c, k, x) {
							act = func() { a.fuseChooseSlot(slices.Index(f.slots, x.slot), false) }
						}
					}
				})
			})
			if offworkMain(c, a.offworkSealLabel()) {
				act = a.offworkSeal
			}
			link := ui.Row(c).Height(offworkLink).Margin(-4, 0, 0, 0).Padding(0, 8).Radius(rr(6)).Center().AlignSelf(ui.Center).Shrink(0).
				Key("offwork-daily").Role(ui.RoleButton).Label(trAs("先看日报草稿", "Daily report first"))
			ink := hoverLink(link, k)
			link.Children(func() { text(c, trAs("先看日报草稿", "Daily report first"), 11, 16, 450, ink).SingleLine() })
			if link.Clicked() { // 看完还要回来封存：卡片不收
				a.sceneSoon(a.openDaily)
			}
		})
	})
	if act != nil { // 会换窗口、收卡片：等这一帧画完
		a.sceneSoon(func() {
			if a.fuse == f && f.offwork != nil {
				a.offworkDismiss(f)
				act()
			}
		})
	}
}

// offworkClose：右上角的关闭。
func offworkClose(c *ui.Context, k tokens) bool {
	b := tipOf(c, ui.Box(c).Size(22, 22).Margin(-1, -5, 0, 0).Radius(rr(7)).Center().Shrink(0).Key("offwork-close").Role(ui.RoleButton).Label(tr("关闭")), tr("关闭"))
	ink := k.muted
	if b.Hovered() {
		b.Background(k.track)
		ink = k.fg
	}
	b.Children(func() { licon(c, "x", 13, ink) })
	return b.Clicked()
}

// offworkRow：一扇还有 AI 没完的窗口，整行都能点（切过去）。
func (a *app) offworkRow(c *ui.Context, k tokens, x offworkAI) bool {
	name, say := a.slotName(x.slot), offworkAIText(x.state)
	row := ui.Row(c).FillWidth().Height(offworkRowH).Padding(0, 10, 0, 8).Gap(8).Radius(rr(8)).AlignItems(ui.Center).Shrink(0).
		Key("offwork-" + itoa(int(x.slot.ID))).Role(ui.RoleButton).Label(fmt.Sprintf(trAs("切到 %s，%s", "Switch to %s, %s"), name, say))
	bg := k.track.Alpha(.6)
	if row.Hovered() {
		bg = k.track
	}
	fadeColor(row, "bg", bg, tweenControl)
	row.Children(func() {
		a.fuseRailFace(c, x.slot, 20, fuseInkOn(k.card))
		text(c, name, 12, 17, 500, k.fg).SingleLine().Grow(1).Basis(0)
		dot := stok(c).primary
		switch x.state {
		case fuseAsk:
			dot = fuseNewsColor(k.card, fuseInkOn(k.card))
		case fuseFail:
			dot = fuseFailColor(k.card, fuseInkOn(k.card))
		case fuseStale:
			dot = k.muted
		}
		ui.Box(c).Size(6, 6).Radius(3).Background(dot).Shrink(0)
		text(c, say, 12, 17, 400, k.fg).SingleLine().Shrink(0)
		if !x.since.IsZero() {
			text(c, fuseTook(fuseNow().Sub(x.since)), 11, 16, 400, k.muted).SingleLine().Shrink(0)
		}
	})
	return row.Clicked()
}

// offworkMain：整宽主按钮。
func offworkMain(c *ui.Context, label string) bool {
	b := ui.Row(c).FillWidth().Height(34).Radius(rr(9)).Center().Gap(6).Shrink(0).Key("offwork-seal").Role(ui.RoleButton).Label(label)
	bg := stok(c).primary
	if b.Hovered() {
		bg = fuseMixColor(bg, gray(1, 1), .08)
	}
	fadeColor(b, "bg", bg, tweenControl)
	if !reduceMotion(c) {
		b.AnimatePose(ui.Pose{Scale: pressScale(b.Pressed(), .98)}, tweenControl)
	}
	b.Children(func() {
		licon(c, "archive", 13, gray(1, 1))
		text(c, label, 12, 17, 600, gray(1, 1)).SingleLine()
	})
	return b.Clicked()
}
