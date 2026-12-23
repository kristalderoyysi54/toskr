package main

import (
	"cmp"
	"encoding/json"
	"os"
	"path/filepath"
	"slices"
	"time"

	"github.com/egoist/mygo"
	"github.com/egoist/mygo/ui"

	"github.com/toskr/native/internal/diag"
	"github.com/toskr/native/internal/store"
)

// fusePageCard：侧脊点「剪贴 / 笔记 / 任务 / 收件 / 文件夹」弹出的单页卡片（用户 2026-12-22）：只有那一页，没有主面板的标题栏、
// 目标条和页签，侧脊留着。画在面板窗口里（要打字、拖动排序，外框窗口拿不到键盘）：窗口向左加宽，侧脊以外、卡片以外的地方
// 让鼠标穿过去（fuseCardRegion）。卡片开着时 f.open 仍是 false——舞台照样看得见，融合的各种判断按「没展开」走；
// 不该打断用户的地方用 f.busy()。预检、回车确认、命令面板这些铺满整窗的层不在卡片里画，触发时换成完整面板。
type fusePageCard struct {
	icon   string // 对着哪一格（侧脊格子的图标名）；"" = 没开
	mid    int    // 那一格的中心，距侧脊上沿
	pin    bool   // 钉住：点外面、发送后都不收
	fading bool   // 刚收起：窗口先留着宽度，残影淡完再收窄
	gen    int    // 每次开、收加一，作废排着的收窄
	top    int    // 拖过下沿后上缘定在这里；0 = 按格子对齐
	pop    bool   // 卡片里有弹出层，可能伸到卡片外：整窗都接鼠标
	drag   struct {
		on   bool
		y, h int // 按下时光标的纵坐标、卡片的高
	}
}

const (
	fuseCardW    = 340 // 内容点，随界面缩放
	fuseCardMinW = 280 // 左边放不下这么宽就照旧展开完整面板
	fuseCardMinH = 240
	fuseCardGap  = 14 // 卡片到侧脊（窗口点，下同）
	fuseCardEdge = 24 // 卡片左边留给投影
	fuseCardPad  = 8  // 上下边距
	fuseCardLead = 24 // 上缘比格子中心高这么多
	fuseCardFade = 130 * time.Millisecond
)

func (f *fusion) cardOn() bool   { return f != nil && f.card.icon != "" }
func (f *fusion) cardWide() bool { return !f.open && (f.card.icon != "" || f.card.fading) }

// busy：用户正在面板或卡片里做事，别打断。
func (f *fusion) busy() bool { return f.open || f.cardOn() }

// ---- 位置 ----

func (a *app) fuseCardWidth(f *fusion) int {
	slot := fusePanelRect(f.frame, fuseSpineW, false)
	work := fuseWorkArea(mygo.Point{X: slot.X + slot.Width/2, Y: slot.Y + slot.Height/2})
	return min(zoomed(fuseCardW, a.store.Settings().Zoom()), slot.X-fuseCardGap-work.X-fuseCardPad)
}

// fuseCardFits：外框太矮、或侧脊左边放不下时不出卡片。
func (a *app) fuseCardFits(f *fusion) bool {
	z := a.store.Settings().Zoom()
	return a.fuseCardWidth(f) >= zoomed(fuseCardMinW, z) && fusePanelRect(f.frame, fuseSpineW, false).Height-2*fuseCardPad >= zoomed(fuseCardMinH, z)
}

// fuseCardWindow：卡片开着时面板窗口的位置：侧脊的槽位向左加宽。
func (a *app) fuseCardWindow(f *fusion) mygo.Rectangle {
	r := fusePanelRect(f.frame, fuseSpineW, false)
	grow := a.fuseCardWidth(f) + fuseCardGap + fuseCardEdge
	r.X, r.Width = r.X-grow, r.Width+grow
	return r
}

// fuseCardBox：卡片在面板窗口里的位置。上缘对着点开它的格子，出不了窗口。
func (a *app) fuseCardBox(f *fusion) mygo.Rectangle {
	room := fusePanelRect(f.frame, fuseSpineW, false).Height - fuseCardPad
	h := min(zoomed(a.fuseCardHeight(a.page), a.store.Settings().Zoom()), room-fuseCardPad)
	top := f.card.top
	if top == 0 {
		top = f.card.mid - fuseCardLead
	}
	return mygo.Rectangle{X: fuseCardEdge, Y: min(max(top, fuseCardPad), room-h), Width: a.fuseCardWidth(f), Height: h}
}

// fuseCardOnScreen：卡片在屏幕上的位置。
func (a *app) fuseCardOnScreen(f *fusion) mygo.Rectangle {
	r, w := a.fuseCardBox(f), a.fuseCardWindow(f)
	if a.panel != nil {
		w = a.panel.Bounds()
	}
	r.X, r.Y = r.X+w.X, r.Y+w.Y
	return r
}

// pageHost：速览、放大图贴着谁摆——卡片开着时是卡片，否则是面板窗口。
func (a *app) pageHost() mygo.Rectangle {
	if f := a.fuse; f.cardOn() && !f.open {
		return a.fuseCardOnScreen(f)
	}
	return a.panel.Bounds()
}

// pageBox：页面里自己铺遮罩、摆浮层的（提醒、收到分组、粘贴为）能用的范围，视图坐标。卡片开着时是卡片，否则是整窗。
func (a *app) pageBox(c *ui.Context) ui.Rect {
	w, h := c.Size()
	if f := a.fuse; f.cardOn() && !f.open {
		z, r := c.Zoom(), a.fuseCardBox(f)
		return ui.Rect{X: w - float32(fuseSpineW+fuseCardGap+r.Width)/z, Y: float32(r.Y) / z, W: float32(r.Width) / z, H: float32(r.Height) / z}
	}
	return ui.Rect{W: w, H: h}
}

// pageRadius：pageBox 的圆角；整窗的圆角由窗口裁。
func (a *app) pageRadius() float32 {
	if f := a.fuse; f.cardOn() && !f.open {
		return rr(14)
	}
	return 0
}

// fuseCardRegion：面板窗口接鼠标的部分。卡片开着时只有侧脊和卡片，其余穿透给下面的应用；没开时不限制。
func (a *app) fuseCardRegion(f *fusion) {
	var want []mygo.Rectangle
	if f.cardWide() {
		w := a.fuseCardWindow(f)
		want = []mygo.Rectangle{{X: w.Width - fuseSpineW, Width: fuseSpineW, Height: w.Height}}
		switch {
		case !f.cardOn():
		case f.card.pop:
			want = []mygo.Rectangle{{Width: w.Width, Height: w.Height}}
		default:
			want = append(want, a.fuseCardBox(f))
		}
	}
	if slices.Equal(want, f.cardHit) {
		return
	}
	f.cardHit = want
	if a.panel != nil {
		a.panel.SetInputRegion(want)
	}
}

// ---- 每页各记的高度 ----

// 另存一份小文件，不进设置：设置加字段要升 SchemaVersion，旧版应用读同一份数据就只能看不能存。
type fuseCardFile struct {
	Version int            `json:"version"`
	Heights map[string]int `json:"heights"` // 页名 → 高（内容点）；没有的用默认
}

var fuseCardPages = map[int]struct {
	id string
	h  int
}{pageClip: {"clipboard", 470}, pageNotes: {"notes", 520}, pageTasks: {"tasks", 440}}

func fuseCardPath() string {
	return filepath.Join(filepath.Dir(fuseRestorePath()), "fusion-cards.json")
}

func (a *app) fuseCardHeights() map[string]int {
	if a.cardHeights == nil {
		var file fuseCardFile
		if raw, err := os.ReadFile(fuseCardPath()); err == nil {
			_ = json.Unmarshal(raw, &file) // 坏了就当没记过
		}
		a.cardHeights = file.Heights
		if a.cardHeights == nil {
			a.cardHeights = map[string]int{}
		}
	}
	return a.cardHeights
}

func (a *app) fuseCardHeight(page int) int {
	p := fuseCardPages[page]
	if h := a.fuseCardHeights()[p.id]; h > 0 {
		return max(h, fuseCardMinH)
	}
	return p.h
}

func (a *app) fuseCardSaveHeights() {
	raw, _ := json.Marshal(fuseCardFile{Version: 1, Heights: a.fuseCardHeights()})
	if err := fuseReplaceFile(fuseCardPath(), raw); err != nil {
		diag.Push("融合: 卡片高度没存成: %v", err)
	}
}

// ---- 开、收 ----

// fuseCardIcon：现在停的这一页对着哪一格（⌘←→ 换页、在卡片里换分组后，高亮和标题跟着走）。
func (a *app) fuseCardIcon(f *fusion) string {
	switch {
	case a.page == pageClip:
		return "clipboard-list"
	case a.page == pageTasks:
		return "list-todo"
	case a.noteSub != subNotes || a.noteFilter == "":
		return "notebook-pen"
	case a.noteFilter == store.SectionInbox:
		return "inbox"
	case f.cur != nil && a.noteFilter == a.fuseFolder(f.cur.Bundle):
		return "folder"
	}
	return "notebook-pen"
}

// fuseCardTap：点侧脊的一格。这一页已经开着就收起；放不下时照旧展开完整面板（full）。
func (a *app) fuseCardTap(icon string, full func()) {
	f := a.fuse
	folder := a.fuseFolder(f.cur.Bundle)
	if icon == "folder" && folder == store.SectionInbox {
		icon = "inbox"
	}
	if f.card.icon == icon {
		a.fuseCardClose("再点一次")
		return
	}
	if !a.fuseCardFits(f) {
		full()
		return
	}
	switch icon {
	case "clipboard-list":
		a.fuseGoPage(pageClip, false, true)
	case "list-todo":
		a.fuseGoPage(pageTasks, false, true)
	case "inbox":
		a.fuseGoPage(pageNotes, true, true)
	case "folder":
		a.searchOpen, a.query = false, ""
		a.fuseGoPage(pageNotes, false, true)
		a.pickNoteGroup(folder)
		a.scrollPageTop(pageNotes)
		a.reload()
	default:
		if folder != "" && a.noteFilter == folder {
			a.pickNoteGroup("")
		}
		a.fuseGoPage(pageNotes, false, true)
	}
	a.fuseCardOpen(icon)
}

func (a *app) fuseCardOpen(icon string) {
	f, was := a.fuse, a.fuse.card
	wide := f.cardWide()
	f.card = fusePageCard{icon: icon, mid: f.spineMid[icon], pin: was.pin, gen: was.gen + 1}
	f.spineFocus, f.slide.keyboard, f.panelFocus = "", false, true // 焦点放到卡片标题：留在格子上的话按回车会把它收起
	f.closeScenePop()
	f.asideOffwork()
	f.closePreview()
	f.closeViewMenu()
	f.closeOverview()
	f.cancelScope()
	f.setSpineTip(fuseSpineTip{})
	a.fuseResetSlide(f) // 完整面板还在收回途中就点了格子
	if wide {
		a.fuseCardRegion(f)
	} else {
		a.fuseApplyPanel()
	}
	if a.panel != nil {
		a.panel.Focus()
		a.panel.Invalidate()
	}
	diag.Push("融合: 打开卡片 %s", icon)
}

// fuseCardClose 收起卡片；面板拿着键盘时还给停靠的应用。
func (a *app) fuseCardClose(why string) {
	f := a.fuse
	if !f.cardOn() {
		return
	}
	icon := f.card.icon
	a.fuseCardDrop(f)
	a.cardCut = time.Time{} // 窗口先不变：残影照常淡掉
	f.spineFocus = icon     // 面板内的焦点还给那一格
	diag.Push("融合: 收起卡片（%s）", why)
	if a.panel == nil {
		a.fuseCardRegion(f)
		return
	}
	f.card.fading = true
	gen := f.card.gen
	time.AfterFunc(fuseCardFade, func() {
		mygo.RunOnMain(func() {
			if a.fuse != f || f.card.gen != gen || !f.card.fading {
				return
			}
			f.card.fading = false
			if !f.open && !f.slide.active {
				a.fuseApplyPanel()
				a.panel.Invalidate()
			}
		})
	})
	a.fuseCardRegion(f)
	a.fuseYieldKey()
	a.panel.Invalidate()
}

// fuseCardDrop：清掉卡片的状态，不动窗口（换成完整面板、退出融合时用）。
func (a *app) fuseCardDrop(f *fusion) {
	if !f.cardOn() {
		return
	}
	f.card = fusePageCard{gen: f.card.gen + 1}
	a.cardCut = time.Now().Add(fuseCardFade)
	f.editing = false
	f.waitLeave = fuseOverSpine(fuseCursor(), fusePanelRect(f.frame, fuseSpineW, false))
	a.closeGroupPeek("卡片收起", false)
	a.closeClipPeek("卡片收起", false)
	a.menuOpen, a.quickOpen, a.pickOpen, a.secMenuOpen = false, false, false, ""
	a.remindPick, a.clipPick, a.pasteAs = "", "", pasteAsState{}
	a.saveDraftState()
	a.remaskAll() // 秘文：收起即回遮罩
}

// fuseCardSent：发送时让位。钉住的留着，接着粘下一条；键盘由调用方交还。
func (a *app) fuseCardSent() {
	if !a.fuse.card.pin {
		a.fuseCardClose("发送")
	}
}

// fuseCardBlur：面板失去键盘。钉住、有要确认的事、原生菜单开着时不收。
func (a *app) fuseCardBlur() {
	f := a.fuse
	if f.card.pin || a.fuseHoldPanel() || fuseMenuTracking() || fuseNow().Sub(fuseMenuEnded()) < fuseMenuGrace {
		return
	}
	a.fuseCardClose("点了别处")
}

// fuseCardFull：卡片里放不下、要换成完整面板的事。
func (a *app) fuseCardFull() string {
	switch {
	case len(a.pending) > 0:
		return "发送预检"
	case len(a.enterAsk) > 0:
		return "回车确认"
	case a.cmdOpen:
		return "命令面板"
	case a.verify.noteID != "":
		return "回复检查"
	case a.billForm.open || a.billAnalytics:
		return "账单"
	case a.tagPop.open || a.tagPop.edit != "":
		return "标签"
	case a.triageOn:
		return "逐条整理"
	case a.drawerOpen:
		return "最近发送"
	}
	return ""
}

// fuseCardTick：fuseTick 每拍调（卡片开着时）。
func (a *app) fuseCardTick(f *fusion) {
	switch {
	case f.shot || f.overview != nil || f.tour != nil || !a.fuseCardFits(f):
		a.fuseCardClose("让开")
		return
	case !f.card.pin && (f.hidesSpine() || f.resize != nil):
		a.fuseCardClose("外框在动")
		return
	}
	if a.panel == nil || !fuseMouseDown() {
		return
	}
	pt, w := fuseCursor(), a.panel.Bounds()
	if slices.ContainsFunc(f.cardHit, func(r mygo.Rectangle) bool {
		return pt.X >= w.X+r.X && pt.X < w.X+r.X+r.Width && pt.Y >= w.Y+r.Y && pt.Y < w.Y+r.Y+r.Height
	}) {
		// 按着鼠标从别的应用拖文字进来：输入区域按下期间不切换，窗口还在穿透，侧脊的格子收不到，这里手动打开
		a.panel.SetIgnoreMouseEvents(false)
		return
	}
	// 面板没拿着键盘时（取消钉住后、发送后）点外面没有失焦事件，按鼠标判断。拿着键盘的走失焦：这时按住是从卡片里拖出来的。
	if who, _ := a.toskrKeyWindow(); who == "" && time.Now().After(a.yieldUntil) && !a.deliverBusy {
		a.fuseCardBlur()
	}
}

// ---- 视图 ----

// popShown：这一遍构建里开着的锚定弹层数（popoverOf 加一）。
var popShown int

func (a *app) fuseCardView(c *ui.Context, k tokens, f *fusion) {
	f.editing = c.FocusTakesText()
	a.panelKeys(c)
	a.notePanelKeys(c)
	a.warmKeys(c)
	if c.Shortcut(ui.Cmd, ui.KeyP) {
		f.card.pin = !f.card.pin
	}
	a.gripFocus = ""
	if !f.cardOn() { // 按了 Esc
		c.Invalidate()
		return
	}
	if icon := a.fuseCardIcon(f); icon != f.card.icon {
		f.card.icon, f.card.top = icon, 0
		c.Invalidate() // 侧脊的高亮这一帧已经画过了
	}
	if mid, ok := f.spineMid[f.card.icon]; ok {
		f.card.mid = mid
	}

	z, box := c.Zoom(), a.fuseCardBox(f)
	w, top, h := float32(box.Width)/z, float32(box.Y)/z, float32(box.Height)/z
	name := a.fuseCardTitle(f)
	card := ui.Box(c).Absolute().Right((fuseSpineW + fuseCardGap) / z).Width(w).Key("page-card").Radius(rr(14)).
		Role(ui.RoleRegion).Label(name)
	if f.card.drag.on || reduceMotion(c) { // 拖下沿时紧跟光标
		card.Jump("top", top)
		card.Jump("h", h)
	} else { // 换页时滑到另一格旁边
		top, h = card.AnimateTo("top", top, springSnappy), card.AnimateTo("h", h, springSnappy)
	}
	card.Top(top).Height(h).Shadow(0, 8, 24, -4, k.floatShadowB).Shadow(0, 2, 6, 0, k.floatShadowA).
		TransformOrigin(1, min(max((float32(f.card.mid)/z-top)/h, 0), 1))
	if reduceMotion(c) {
		card.Transition(ui.ElementTransition{Duration: -1})
	} else { // 不带 Position：上缘和高度已经逐帧算好
		card.Transition(ui.ElementTransition{Animation: &springSnappy, Shadows: true,
			Enter: &ui.Motion{Opacity: 0, X: 8, Scale: .97}, Exit: &ui.Motion{Opacity: 0, X: 6}, ExitDuration: 120 * time.Millisecond})
	}
	if f.hidesSpine() && !f.shot { // 钉着时跟侧脊一起淡（fuseSpineView）
		card.AnimatePose(ui.Pose{Fade: 1}, fuseFormOut)
	} else {
		card.AnimatePose(ui.Pose{}, fuseFormIn)
	}
	popShown = 0
	card.Children(func() {
		// 实底用浮层色：主面板的底色深色下接近纯黑，压在深色应用上分不出来。不透明主题的面板底本来就是实色，照用
		fill := k.floatFill
		if k.th.Opaque() {
			fill = ui.RGB(k.window.R, k.window.G, k.window.B)
		}
		ui.Box(c).Absolute().Left(0).Top(0).Size(w, h).Radius(rr(14)).Background(fill).Border(1, k.floatBorder).Key("card-fill").ZIndex(-1).PassThrough()
		ui.Column(c).Absolute().Left(0).Top(0).Size(w, h).Radius(rr(14)).Clip().Children(func() {
			a.fuseCardHead(c, k, f, name)
			if a.searchOpen {
				a.searchRow(c, k)
			}
			a.pageSlide(c, func(p int) { a.pageBody(c, k, p) })
			if a.composerShown() {
				a.composerBar(c, k)
			}
			a.selectionBar(c, k)
		})
		a.fuseCardEdgeDrag(c, k, f, box)
	})
	f.card.pop = popShown > 0 || a.remindPick != "" || a.clipPick != "" || a.pasteAs.id != ""
	a.fuseCardRegion(f)
	if why := a.fuseCardFull(); why != "" {
		a.sceneSoon(func() { // 换窗口大小：等这一帧画完
			if a.fuse == f && f.cardOn() && a.fuseCardFull() != "" {
				diag.Push("融合: 卡片换成完整面板（%s）", why)
				a.fuseSetOpen(true)
			}
		})
	}
}

// fuseCardNoGhost：卡片不是正常收起的（fuseCardDrop），窗口跟着换了大小：用同名的空元素顶掉它，mygo 就不留残影。
func (a *app) fuseCardNoGhost(c *ui.Context) {
	if time.Now().Before(a.cardCut) {
		ui.Box(c).Absolute().Size(0, 0).Key("page-card").Transition(ui.ElementTransition{Duration: -1})
	}
}

func (a *app) fuseCardTitle(f *fusion) string {
	switch f.card.icon {
	case "clipboard-list":
		return trAs("剪贴", "Clips")
	case "list-todo":
		return trAs("任务", "Tasks")
	case "inbox":
		return trAs("收件箱", "Inbox")
	case "folder":
		return a.sectionName(a.noteFilter)
	}
	return trAs("笔记", "Notes")
}

// fuseCardCount：标题后面的条数；0 = 不显示。任务页自己有分段计数，收件箱和文件夹的分组头上已经有。
func (a *app) fuseCardCount(f *fusion) (n int) {
	switch f.card.icon {
	case "clipboard-list":
		return len(a.clipList)
	case "notebook-pen":
		for id, x := range a.counts {
			if id != store.SectionClipboard {
				n += x
			}
		}
	}
	return n
}

func (a *app) fuseCardHead(c *ui.Context, k tokens, f *fusion, name string) {
	full := false
	ui.Row(c).Height(42).Padding(6, 8, 0, 16).Gap(8).Shrink(0).AlignItems(ui.Center).Children(func() {
		a.fusePanelHeading(text(c, name, 13, 18, 600, k.fg).SingleLine().Shrink(1))
		if n := a.fuseCardCount(f); n > 0 {
			text(c, capCount(n), 11, 16, 500, k.muted).FontFeatures("tnum").SingleLine().Shrink(0)
		}
		ui.Spacer(c)
		to := cmp.Or(a.target.Name, tr("未识别目标"))
		tip := trAs("双击一条发到 ", "Double-click to send to ") + to
		tipOf(c, ui.Row(c).Height(22).MaxWidth(128).Padding(0, 8, 0, 5).Gap(5).Radius(rr(8)).Background(k.track).AlignItems(ui.Center).Label(tip), tip).Children(func() {
			if img := a.appIcon(a.target.BundleID); img != nil {
				ui.Image(c, img).Size(14, 14).Radius(3).Shrink(0)
			} else {
				licon(c, "send", 11, k.muted)
			}
			text(c, trAs("发到 ", "To ")+to, 10.5, 15, 500, k.muted).SingleLine().Shrink(1)
		})
		ui.Row(c).Gap(2).Shrink(0).Children(func() {
			if a.page != pageTasks && a.iconButton(c, k, "search", 22, 14, tr("搜索")) {
				a.searchOpen = true
				a.search.Focus()
			}
			a.fuseCardPin(c, k, f)
			full = a.iconButton(c, k, "maximize-2", 22, 13, trAs("展开完整面板", "Open full panel"))
		})
	})
	if full {
		a.sceneSoon(func() {
			if a.fuse == f && f.cardOn() {
				a.fuseSetOpen(true)
			}
		})
	}
}

func (a *app) fuseCardPin(c *ui.Context, k tokens, f *fusion) {
	tip := trAs("钉住，点外面不收起", "Keep open")
	if f.card.pin {
		tip = trAs("取消钉住", "Unpin")
	}
	b := tipOf(c, ui.Box(c).Size(22, 22).Radius(rr(8)).Center(), tip).Key("card-pin").Role(ui.RoleButton).Label(tip).Selected(f.card.pin)
	bg, ink := ui.Transparent, k.muted
	switch p := stok(c).primary; {
	case f.card.pin:
		bg, ink = p.Alpha(.14), p
	case b.Hovered():
		bg, ink = k.track, k.fg
	}
	fadeColor(b, "bg", bg, tweenControl)
	b.Children(func() { licon(c, "pin", 13, ink) })
	if b.Clicked() {
		f.card.pin = !f.card.pin
		diag.Push("融合: 卡片钉住=%v", f.card.pin)
	}
}

// fuseCardEdgeDrag：拖下沿调高矮，每页各记；双击回到默认。
func (a *app) fuseCardEdgeDrag(c *ui.Context, k tokens, f *fusion, box mygo.Rectangle) {
	d, z, id := &f.card.drag, a.store.Settings().Zoom(), fuseCardPages[a.page].id
	tip := trAs("拖动调高矮 · 双击复位", "Drag to resize · Double-click to reset")
	b := ui.Box(c).Absolute().Left(16).Right(16).Bottom(0).Height(7).Center().Key("card-edge").Cursor(ui.CursorResizeRow).Label(tip)
	if b.Hovered() || d.on {
		b.Children(func() { ui.Box(c).Size(36, 3).Radius(1.5).Background(k.fg.Alpha(.35)).PassThrough() })
	}
	button, down := b.PressedButton() // 不用 Pressed：光标快过下沿时它会断开
	down = down && button == 0
	switch {
	case b.DoubleClicked():
		d.on, f.card.top = false, 0
		delete(a.fuseCardHeights(), id)
		a.fuseCardSaveHeights()
	case down && !d.on:
		d.on, d.y, d.h, f.card.top = true, fuseCursor().Y, box.Height, box.Y // 上缘定住：往上拖时缩的是下沿
	case down:
		room := fusePanelRect(f.frame, fuseSpineW, false).Height - 2*fuseCardPad
		if h := min(max(d.h+fuseCursor().Y-d.y, zoomed(fuseCardMinH, z)), room); h != box.Height {
			a.fuseCardHeights()[id] = int(float32(h)/z + .5)
		}
		c.Invalidate()
	case d.on:
		d.on = false
		a.fuseCardSaveHeights()
	}
}
