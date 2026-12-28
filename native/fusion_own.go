package main

import (
	"fmt"
	"math"
	"slices"
	"sync"

	"github.com/egoist/mygo"
	"github.com/egoist/mygo/ui"
	"github.com/toskr/native/internal/diag"
	"github.com/toskr/native/internal/macos"
	"github.com/toskr/native/internal/store"
)

// 融合里的 Toskr 自己的窗口（用户 2026-12-16：融合不排除 Toskr 自己的窗口，笔记详情页停进融合当一扇）。
//
// 别的应用的窗口靠辅助功能挪；对自己的进程发辅助功能请求要等主线程答复，界面线程上调会卡住。
// 所以融合的宿主外面包一层 fuseOwnHost：自己的窗口改位置、置前直接调窗口（mygo 的窗口方法在别的线程调会转到主线程等结果），
// 其余照旧。位置、归属、在不在屏上也直接问窗口：笔记窗刚露出来的那一下，窗口服务器还没登记它，问到的是「不在屏上」
// （实机 2026-12-16：打开笔记时摆并排判它不在当前桌面，笔记弹回独立浮窗）。窗口列表（前后顺序）仍问窗口服务器。
//
// 停进来的详情窗：普通层级、只在当前桌面、没有红绿灯（左上角是拖去暂存的把手）。不记进恢复清单和组合（Bundle 为空），
// 不参与 ⌘0–9 的发送对象、新窗口提示、区域工具和取色；退出融合时关掉（内容已存）。

// fuseOwnWin：停进融合的自己的窗口。
type fuseOwnWin interface {
	Bounds() mygo.Rectangle
	SetBounds(mygo.Rectangle)
	Raise()                         // 摆到最前，不取键盘（重新摆并排时每扇都要置前，不能把用户正在打字的应用的键盘抢过来）
	Focus()                         // 摆到最前并取键盘：用户切到它、刚打开它
	Close()                         // 关掉（内容随关窗保存）
	Hide()                          // 藏起（暂存）
	Shown() bool                    // 显示着且在当前桌面上
	Focused() bool                  // 键盘在它上面
	Lift(rim uint32)                // 比普通窗口高一层，排在外框 rim 的正下方（fusion_note_z.go）
	Lower(under uint32, front bool) // 回普通层：front 时排到窗口 under 上面，否则排到它下面
	Dock()                          // 停进融合的样子：普通层级、只在当前桌面、藏起窗口按钮
	Undock(at mygo.Rectangle)       // 回成独立窗口：置顶、所有桌面可见、露出窗口按钮，摆到 at
}

// fuseOwn：停在融合里的笔记窗。
type fuseOwn struct {
	pane  *detailPane
	win   fuseOwnWin
	thumb *ui.Bitmap // 收回侧脊时取的小图（半分辨率）：放回舞台时从侧脊飞出来的就是它（fusion_fly.go）
	tabY  float32    // 侧脊上它那一格的中线离侧脊上沿多远（侧脊画格子时记下）：收回 / 放回飞到 / 飞出的地方
}

// 详情窗的最小尺寸：独立窗口 detailMinW × detailMinH（建窗时）；停进融合时最窄 fuseOwnMinW（Dock 时改），
// 横排 5 扇笔记放得进 MacBook 的舞台（约 1576pt，用户 2026-12-16）——坞上的次操作收进「⋯」，发送钮缩成「发送」。
// 摆的时候当它是应用的最小宽度
const (
	detailMinW, detailMinH = 380, 300
	fuseOwnMinW            = 300
)

type fuseOwnHost struct {
	fuseHost
	self int32 // 本进程：自己的窗口都归它
	mu   sync.Mutex
	wins map[uint32]fuseOwnWin
	high fuseHigh // 高一层的笔记（fusion_note_z.go）
}

// fuseWithOwn：给宿主包上自己窗口的那层（已经包过的原样返回）。self 是本进程号。
func fuseWithOwn(h fuseHost, self int32) *fuseOwnHost {
	if o, ok := h.(*fuseOwnHost); ok {
		return o
	}
	return &fuseOwnHost{fuseHost: h, self: self, wins: map[uint32]fuseOwnWin{}}
}

func (h *fuseOwnHost) own(id uint32) (fuseOwnWin, bool) {
	h.mu.Lock()
	defer h.mu.Unlock()
	w, ok := h.wins[id]
	return w, ok
}

func (h *fuseOwnHost) add(id uint32, w fuseOwnWin) {
	h.mu.Lock()
	h.wins[id] = w
	h.mu.Unlock()
}

func (h *fuseOwnHost) Bounds(id uint32) (macos.Rect, bool) {
	if w, ok := h.own(id); ok {
		return fuseRectOf(w.Bounds()), true
	}
	return h.fuseHost.Bounds(id)
}

func (h *fuseOwnHost) Owner(id uint32) (int32, bool) {
	if _, ok := h.own(id); ok {
		return h.self, true
	}
	return h.fuseHost.Owner(id)
}

func (h *fuseOwnHost) OnScreen(id uint32) bool {
	if w, ok := h.own(id); ok {
		return w.Shown()
	}
	return h.fuseHost.OnScreen(id)
}

func (h *fuseOwnHost) Frame(id uint32) (macos.Rect, error) {
	if w, ok := h.own(id); ok {
		return fuseRectOf(w.Bounds()), nil
	}
	return h.fuseHost.Frame(id)
}

func (h *fuseOwnHost) SetFrame(id uint32, r macos.Rect) (macos.Rect, error) {
	if w, ok := h.own(id); ok {
		x, y := int(math.Round(r.X)), int(math.Round(r.Y))
		w.SetBounds(mygo.Rectangle{X: x, Y: y, Width: max(int(math.Round(r.X+r.W))-x, fuseOwnMinW), Height: int(math.Round(r.Y+r.H)) - y})
		return fuseRectOf(w.Bounds()), nil
	}
	return h.fuseHost.SetFrame(id, r)
}

func (h *fuseOwnHost) Move(id uint32, x, y float64) {
	if w, ok := h.own(id); ok {
		b := w.Bounds()
		b.X, b.Y = int(math.Round(x)), int(math.Round(y))
		w.SetBounds(b)
		return
	}
	h.fuseHost.Move(id, x, y)
}

func (h *fuseOwnHost) Raise(id uint32) error {
	if w, ok := h.own(id); ok {
		w.Raise()
		h.setTop(id)
		return nil
	}
	err := h.fuseHost.Raise(id)
	if err == nil {
		h.setTop(0)
	}
	return err
}

func (h *fuseOwnHost) ExitFullScreen(id uint32) (bool, error) {
	if _, ok := h.own(id); ok {
		return false, nil
	}
	return h.fuseHost.ExitFullScreen(id)
}

func (h *fuseOwnHost) Absence(id uint32) macos.Absence {
	if _, ok := h.own(id); ok {
		return macos.UnknownAbsence
	}
	return h.fuseHost.Absence(id)
}

func (h *fuseOwnHost) Folded(id uint32) bool {
	_, ok := h.own(id)
	return !ok && h.fuseHost.Folded(id)
}

func (h *fuseOwnHost) Tint(id uint32, fr macos.Rect) (fuseTints, bool) {
	if _, ok := h.own(id); ok {
		return fuseTints{}, false // 自己的窗口不取色：颜色是它自己画的（fuseOwnRim）
	}
	return h.fuseHost.Tint(id, fr)
}

// fuseOwnRim：笔记窗四边的颜色，停在融合里时外框照着画（fuseSlotTints）；停着的没有晕光，四边都是底色（detailView）。窗口是自己画的，颜色直接算、不截屏
// （截屏会让菜单栏亮紫点）：顶部晕光 glow（没有时透明）从上沿起 glowH 内线性淡到 0，叠在不透明的底色 bg 上
// （停着时不用毛玻璃，detailView）。上沿整条是晕光最浓处（主色）；左右两边按取样段（两端各让开 fuseTintSkip，
// 同截屏取色）给停靠点——晕光线性淡出，按渐变插值两三个点就准；下沿是底色。h、glowH 是窗口坐标的 pt。
func fuseOwnRim(bg, glow ui.Color, h, glowH float32) fuseTints {
	if glow.A == 0 || glowH <= 0 {
		return fuseTints{key: bg}
	}
	at := func(y float32) ui.Color {
		if y >= glowH {
			return bg
		}
		return glow.Alpha(1 - y/glowH).Over(bg)
	}
	skip := min(float32(fuseTintSkip), h/2)
	side := []fuseStop{{0, at(skip)}}
	if span := h - 2*skip; glowH > skip && glowH < h-skip {
		side = append(side, fuseStop{(glowH - skip) / span, bg})
	}
	side = append(side, fuseStop{1, at(h - skip)})
	t := fuseTints{key: at(0)}
	t.edge[fuseEdgeLeft], t.edge[fuseEdgeRight], t.edge[fuseEdgeBottom] = side, side, []fuseStop{{0, at(h)}}
	return t
}

// fuseNoteGround：停在融合里的笔记用什么底色、配哪套文字（用户 2026-12-27：旁边是深色或彩色应用时，整个融合也是一个颜色）。
// 跟横排里挨着的应用走，左边优先；没有应用在旁边、应用还没取到色、主题自绘窗框时 ok 为假，用配色方案的底色。
// 深色底配深色那套文字，浅色底配浅色那套；中间色上字看不清，往那套方案的底色靠，直到正文对比度够 7。
func (a *app) fuseNoteGround(s *fuseSlot) (bg ui.Color, dark, ok bool) {
	f := a.fuse
	if f == nil || f.cur == nil || theme().SquareWindows() {
		return
	}
	near := []*fuseSlot{f.cur} // 正在停进来、还没摆好：会摆在当前窗口旁边（ownPlan）
	if f.split != nil {
		near = append(near, f.split.slots...)
	}
	for _, p := range append([]*fuseSplit{f.split}, f.pages...) {
		if i := p.index(s); i >= 0 {
			near = slices.Clone(p.slots[:i])
			slices.Reverse(near)
			near = append(near, p.slots[i+1:]...)
			break
		}
	}
	i := slices.IndexFunc(near, func(x *fuseSlot) bool { return x.own == nil && x.tinted })
	if i < 0 {
		return
	}
	key := near[i].tint
	dark = fuseInkOn(key).fg.R == 255
	base, fg := setSchemed(lightSet, false).bg, schemed(lightTokens).fg
	if dark {
		base, fg = setSchemed(darkSet, true).bg, schemed(darkTokens).fg
	}
	bg = key
	for t := float32(.1); t < 1 && contrast(fg, bg) < 7; t += .1 {
		bg = mixColor(key, base, t)
	}
	return bg, dark, true
}

// detailGround：定下这一帧笔记窗的底色；和系统的深浅不一样时，整扇换成那一套（正文、编辑框、弹层都从主题取色）。
func (a *app) detailGround(c *ui.Context) {
	a.detail.ground = ui.Color{}
	if a.curPane == nil || !a.curPane.docked { // 正在停进来的也算：窗口露出来的第一帧就是对的颜色
		return
	}
	bg, dark, ok := a.fuseNoteGround(a.fuseOwnSlot(a.curPane))
	if !ok {
		return
	}
	a.detail.ground = bg
	if dark == c.Theme().Dark {
		return
	}
	th := ui.LightTheme()
	if dark {
		th = ui.DarkTheme()
	}
	c.SetTheme(th.WithPreferences(c.Preferences()))
}

// inkOn：文字色 ink 在底色 bg 上对比度不到 4.5 时往正文色 fg 靠，直到够。
func inkOn(ink, fg, bg ui.Color) ui.Color {
	out := ink
	for t := float32(.1); t < 1 && contrast(out, bg) < 4.5; t += .1 {
		out = mixColor(ink, fg, t)
	}
	return out
}

// onGround：详情窗里直接写在底色上的彩色字（链接、「编辑中」）用什么颜色；底色没跟着应用变时原样。
func (a *app) onGround(k tokens, ink ui.Color) ui.Color {
	if g := a.detail.ground; g.A != 0 {
		return inkOn(ink, k.fg, g)
	}
	return ink
}

// fuseNotesFollow：旁边的应用换了颜色、横排换了邻居：底色该变的笔记窗重画。
func (a *app) fuseNotesFollow() {
	for _, s := range a.fuse.slots {
		if s.own == nil || s.own.pane == nil || s.own.pane.st == nil {
			continue
		}
		if bg, _, _ := a.fuseNoteGround(s); bg != s.own.pane.st.ground {
			if w, ok := s.own.win.(fuseDetailWin); ok {
				w.win.Invalidate()
			}
		}
	}
}

// noteRim：记下详情窗这一帧的底色和顶部晕光（没有时透明），每帧调一次。变了而它停在融合里时，外框跟着重画
// （分组换色、换深浅色、换主题都走这里，不用另排取色）。
func (a *app) noteRim(c *ui.Context, bg, glow ui.Color) {
	if g := a.detail.ground; g.A != 0 { // bg 可能还在渐变过去的路上：外框直接给要去的颜色，它自己有同样长的渐变
		bg = g
	}
	z := c.Zoom()
	_, h := c.Size()
	t := fuseOwnRim(bg, glow, h*z, detailGlowH*z)
	if d := a.detail; d.rim.key.A == 0 || !t.near(d.rim, 1) {
		d.rim = t
		p := a.curPane
		a.onMain(func() { // 别在这扇窗的帧里去碰别的窗口
			if a.fuse != nil && a.fuseOwnSlot(p) != nil {
				a.fuseRepaint()
			}
		})
	}
}

func (h *fuseOwnHost) Forget(id uint32) {
	h.mu.Lock()
	delete(h.wins, id)
	delete(h.high.ids, id)
	if h.high.top == id {
		h.high.top = 0
	}
	h.mu.Unlock()
	h.fuseHost.Forget(id)
}

// fuseDetailWin：详情窗当融合里的一扇。
type fuseDetailWin struct {
	a    *app
	win  *mygo.Window
	pane *detailPane
}

func (w fuseDetailWin) Bounds() mygo.Rectangle     { return w.win.Bounds() }
func (w fuseDetailWin) SetBounds(r mygo.Rectangle) { w.win.SetBounds(r) }
func (w fuseDetailWin) Raise()                     { w.win.ShowInactive() }
func (w fuseDetailWin) Focus() {
	w.win.Show()
	w.win.Focus()
}
func (w fuseDetailWin) Close() { w.a.onMain(w.win.Close) }
func (w fuseDetailWin) Shown() bool {
	on := false // 摆并排的后台也会问：AppKit 的查询转到主线程（RunOnMain 在主线程上直接跑，别处转过去等结果）
	mygo.RunOnMain(func() { on = w.win.IsVisible() && macos.WindowOnActiveSpace(w.win.NativeHandle()) })
	return on
}
func (w fuseDetailWin) Hide()         { w.win.Hide() }
func (w fuseDetailWin) Focused() bool { return w.win.IsFocused() }
func (w fuseDetailWin) Lift(rim uint32) {
	macos.SetWindowLevel(w.win.NativeHandle(), 1)
	macos.OrderWindow(w.win.NativeHandle(), false, rim)
}
func (w fuseDetailWin) Lower(under uint32, front bool) {
	macos.SetWindowLevel(w.win.NativeHandle(), 0)
	macos.OrderWindow(w.win.NativeHandle(), front, under)
}

// Dock：停进融合时的样子——普通层级（在外框下面，和别的应用的窗口一样从舞台的洞里露出来）、只在当前桌面、
// 不要窗口按钮（缩小 / 全屏会让它离开舞台；关掉用 ⌘W 或左上角的 ✕）、拖不动、没有阴影（不落在旁边的窗口上）。pane.docked 一直留到回成独立窗口：
// 融合先关掉时窗口的关闭回调仍要知道它是停着的（不缩回卡片、不把舞台那一栏的大小记成详情窗尺寸）。
func (w fuseDetailWin) Dock() {
	w.pane.docked = true
	w.win.SetMinimumSize(fuseOwnMinW, detailMinH)
	w.win.SetAlwaysOnTop(false) // 层级回到 0：暂存之前可能正高一层（Lift）
	w.win.SetVisibleOnAllWorkspaces(false)
	macos.SetWindowManaged(w.win.NativeHandle(), true) // 高一层时（Lift）调度中心里也列得出来
	macos.SetWindowButtonsHidden(w.win.NativeHandle(), true)
	w.win.SetHasShadow(false)
	w.win.SetMovable(false) // 只用左上角把手拖（窗口不动、舞台上走替身）：系统标题栏那条拖不动它，不会把真窗口拖出外框
}

func (w fuseDetailWin) Undock(at mygo.Rectangle) {
	w.pane.docked = false
	w.a.onMain(func() {
		w.win.SetHasShadow(true)
		w.win.SetMovable(true)
		w.win.SetMinimumSize(detailMinW, detailMinH)
		w.win.SetAlwaysOnTop(true)
		macos.SetWindowManaged(w.win.NativeHandle(), false)
		w.win.SetVisibleOnAllWorkspaces(true)
		macos.SetWindowButtonsHidden(w.win.NativeHandle(), theme().SquareWindows())
		w.win.SetBounds(at)
		w.win.Show()
		w.win.Focus()
		w.win.Invalidate()
	})
}

// fuseOwnSlot：停着 / 暂存着详情窗 p 的那扇（都不是为 nil）。
func (a *app) fuseOwnSlot(p *detailPane) *fuseSlot {
	if f := a.fuse; f != nil && p != nil {
		for _, s := range slices.Concat(f.slots, f.stash) {
			if s.own != nil && s.own.pane == p {
				return s
			}
		}
	}
	return nil
}

// fuseOwnReady：现在能不能停一扇笔记进来（融合正在摆、在拖、放满了时不行，调用方照常开独立窗口）。
func (a *app) fuseOwnReady() bool { return a.fuseOwnBlock() == "" }

// fuseOwnBlock：笔记现在停不进融合的原因（给用户看），"" = 停得进。
func (a *app) fuseOwnBlock() string {
	switch f := a.fuse; {
	case f == nil:
		return trAs("融合没开着", "Fusion is off")
	case f.cur == nil || f.cur.away:
		return trAs("当前窗口不在本桌面", "Current window is on another desktop")
	case len(f.slots) >= fuseMaxSlots:
		return trAs("融合里窗口已满", "Fusion is full")
	case f.placing || f.aligning || f.resize != nil || f.moving() || f.shot || a.fuseDropBusy():
		return fuseBusyWhy()
	case f.split.count() >= fuseSplitMax+1:
		return fmt.Sprintf(trAs("最多横排 %d 个窗口", "At most %d windows side by side"), fuseSplitMax)
	}
	return ""
}

// 过一会儿就好的两种原因：等融合停下再停一次，不把笔记弹成独立窗口（用户 2026-12-27）。
func fuseBusyWhy() string    { return trAs("融合正在调整窗口", "Fusion is busy") }
func fuseChangedWhy() string { return trAs("融合刚有变化", "Fusion just changed") }

const fuseOwnWaitN = 30 // 等融合停下：每拍 fuseSceneWait，最多约 1.5 秒

// fuseOwnSoon：融合正忙时等它停下再做 do；不忙、等也没用（放满了、当前窗口不在本桌面）或等够了就马上做。
func (a *app) fuseOwnSoon(do func()) { a.fuseOwnSoonIn(fuseOwnWaitN, do) }

func (a *app) fuseOwnSoonIn(tries int, do func()) {
	if tries == 0 || a.fuse == nil || a.fuseOwnBlock() != fuseBusyWhy() {
		do()
		return
	}
	fuseAsync(func() {
		fuseSleep(fuseSceneWait)
		a.onMain(func() { a.fuseOwnSoonIn(tries-1, do) })
	})
}

// fuseDockOwnSure：同 fuseDockOwn，因为过一会儿就好的原因没停成时，等融合停下再试一次。on 为假（窗口已经关了、换了）就不再试，
// 也不调 then。
func (a *app) fuseDockOwnSure(w fuseOwnWin, id uint32, title string, pane *detailPane, origin macos.Rect, on func() bool, then func(ok bool, why string)) {
	var try func(again bool)
	try = func(again bool) {
		done := func(ok bool, why string) {
			if ok || !again || a.fuse == nil || why != fuseBusyWhy() && why != fuseChangedWhy() {
				then(ok, why)
				return
			}
			diag.Push("融合: 笔记窗 %d 这次没停进来（%s），停下后再试一次", id, why)
			a.fuseOwnSoon(func() {
				if on() {
					try(false)
				}
			})
		}
		if !a.fuseDockOwn(w, id, title, pane, origin, done) {
			done(false, a.fuseOwnBlock())
		}
	}
	try(true)
}

// fuseOwnMiss：笔记没停进融合时说为什么、结果如何（用户 2026-12-16：原来一律提示「请选择当前桌面上的窗口」，
// 看不出笔记去了哪）。why 为空时说不出具体原因。
func (a *app) fuseOwnMiss(why, result string) {
	if why == "" {
		why = trAs("窗口暂时无法横排", "Could not arrange windows")
	}
	diag.Push("融合: 笔记没停进来（%s）", why)
	a.showHUD("info", why+result)
}

// 笔记没停进融合之后它在哪（接在原因后面）
func ownMissSolo() string  { return trAs("，已单独打开", ", opened on its own") }
func ownMissHeld() string  { return trAs("，留在暂存", ", kept on hold") }
func ownMissFloat() string { return trAs("，留在独立窗口", ", left on its own") }

// fuseOwnPlan：笔记 s 停进来后的并排——和当前窗口并排；已有并排、舞台放得下就加在当前窗口右边、各扇等分，
// 放不下替换最早加入、又不是正在用的那扇（替下的照旧留在融合里，左栏点它回来，和替换应用的窗口一样）。
func (f *fusion) ownPlan(s *fuseSlot) (np *fuseSplit, gone *fuseSlot) {
	switch p := f.split; {
	case p == nil:
		return fuseSplitOf(f.cur, s), nil
	case fuseSplitFits(f.stage.W, append(slices.Clone(p.slots), s)):
		at := len(p.slots)
		if i := p.index(f.cur); i >= 0 {
			at = i + 1
		}
		return p.with(s, at), nil
	default:
		gone = p.oldestBut(f.cur)
		return p.replaced(gone, s), gone
	}
}

// ownColumn：np 里 s 那一栏在屏上的位置。
func (f *fusion) ownColumn(np *fuseSplit, s *fuseSlot) mygo.Rectangle {
	stage := ui.Rect{X: float32(f.stage.X), Y: float32(f.stage.Y), W: float32(f.stage.W), H: float32(f.stage.H)}
	cols := fuseSplitPlan(stage, np.shares)
	i := np.index(s)
	if i < 0 || i >= len(cols) {
		return mygo.Rectangle{X: int(f.stage.X), Y: int(f.stage.Y), Width: int(f.stage.W), Height: int(f.stage.H)}
	}
	c := cols[i]
	return mygo.Rectangle{X: int(math.Round(float64(c.X))), Y: int(math.Round(float64(c.Y))), Width: max(int(math.Round(float64(c.W))), fuseOwnMinW), Height: int(math.Round(float64(c.H)))}
}

// fuseOwnTarget：笔记停进融合时开在哪一栏。false = 现在停不进去。
func (a *app) fuseOwnTarget() (mygo.Rectangle, bool) {
	if !a.fuseOwnReady() {
		return mygo.Rectangle{}, false
	}
	s := &fuseSlot{}
	np, _ := a.fuse.ownPlan(s)
	return a.fuse.ownColumn(np, s), true
}

// fuseDockOwn：把自己的窗口 w（窗口号 id，详情窗 pane）停进融合（ownPlan）。origin：用户分离时它回到哪
// （没停进来之前独立窗口该在的地方，不是舞台上那一栏）。返回 false = 这时停不进去；
// 摆的结果由 then 告知（摆不成时这一扇已经撤掉，窗口交还调用方）。
func (a *app) fuseDockOwn(w fuseOwnWin, id uint32, title string, pane *detailPane, origin macos.Rect, then func(ok bool, why string)) bool {
	f := a.fuse
	if !a.fuseOwnReady() || id == 0 || f.has(id) || a.fuseOwnSlot(pane) != nil {
		return false
	}
	host, ok := f.host.(*fuseOwnHost)
	if !ok {
		return false
	}
	host.add(id, w)
	w.Dock()
	s := &fuseSlot{fuseDock: fuseDock{ID: id, PID: int32(a.sys.SelfPID()), App: "Toskr", Title: title, Origin: origin}, own: &fuseOwn{pane: pane, win: w}}
	np, gone := f.ownPlan(s)
	w.SetBounds(f.ownColumn(np, s)) // 先摆到它那一栏再露出来：别的几扇等应用答复的期间它不在别处闪一下
	w.Raise()                       // 暂存着（藏起）的要先露出来，摆并排时才看得到它在哪
	f.slots = slices.Insert(f.slots, slices.Index(f.slots, f.cur)+1, s)
	f.fuseGroupSlots()
	f.askedAt = fuseNow()
	diag.Push("融合: 停进笔记窗 %d（%d 扇横排%s）", id, len(np.slots), map[bool]string{true: "，替换最早那扇", false: ""}[gone != nil])
	a.fusePlaceSplitAs(f, np, s, true, func(ok bool, why string) {
		if !ok {
			a.fuseDetach(s, "笔记没停进融合", false)
		} else {
			a.fuseSnapshot()
		}
		if then != nil {
			then(ok, why)
		}
	})
	return true
}

// dockDetail：刚建好的详情窗停进融合；停不进去就照常当独立窗口。结果告诉 then。
func (a *app) dockDetail(p *detailPane, win *mygo.Window, n store.Note, then func(docked bool)) {
	w := fuseDetailWin{a, win, p}
	ww, hh, x, y := a.detailFrame()
	solo := mygo.Rectangle{X: x, Y: y, Width: ww, Height: hh}
	w.Dock()
	win.ShowInactive() // 先出现才有窗口号
	title := preview(shownTitle(a.withBlur(n)), 24)
	on := func() bool { // 等的时候窗口可能关了，或这一扇换成了别的内容（旧窗口已销毁）
		return slices.Contains(a.panes, p) && (p.win == win || a.curPane == p && a.detailWin == win)
	}
	a.fuseDockOwnSure(w, macos.WindowNumber(win.NativeHandle()), title, p, fuseRectOf(solo), on, func(ok bool, why string) {
		if ok {
			w.Focus()
		} else {
			w.Undock(solo)
			a.fuseOwnMiss(why, ownMissSolo())
		}
		then(ok)
	})
}

// openInFusion：面板卡片上的「在融合里打开」——收起侧脊展开的面板，笔记停进舞台（停不进照旧开成独立窗口）。
func (a *app) openInFusion(n store.Note) {
	if f := a.fuse; f != nil && f.open {
		a.fuseSetOpen(false)
	}
	a.openDetailIn(n, true)
}

// fuseOwnDocks：恢复清单 / 退出时放回原位的窗口——自己的窗口不算（没有要还的「原位」，退出时关掉）。
func fuseOwnDocks(slots []*fuseSlot) (docks []fuseDock, own []*fuseOwn) {
	for _, s := range slots {
		if s.own != nil {
			own = append(own, s.own)
			continue
		}
		docks = append(docks, s.fuseDock)
	}
	return docks, own
}

// fuseOwnLeave：笔记那扇离开融合（fuseDetach 的收尾）。back = 用户分离：回成独立窗口，摆回停进来之前的地方；
// 否则是窗口自己关了，只把它从宿主上摘掉。不进恢复清单、不进欠还清单、不记进组合。
func (a *app) fuseOwnLeave(f *fusion, s *fuseSlot, back bool) {
	f.host.Forget(s.ID)
	if back {
		o := s.Origin
		s.own.win.Undock(mygo.Rectangle{X: int(o.X), Y: int(o.Y), Width: int(o.W), Height: int(o.H)})
	}
}
