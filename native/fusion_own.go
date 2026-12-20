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
	Raise()                   // 摆到最前，不取键盘（重新摆并排时每扇都要置前，不能把用户正在打字的应用的键盘抢过来）
	Focus()                   // 摆到最前并取键盘：用户切到它、刚打开它
	Close()                   // 关掉（内容随关窗保存）
	Hide()                    // 藏起（暂存）
	Shown() bool              // 显示着且在当前桌面上
	Dock()                    // 停进融合的样子：普通层级、只在当前桌面、藏起窗口按钮
	Undock(at mygo.Rectangle) // 回成独立窗口：置顶、所有桌面可见、露出窗口按钮，摆到 at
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
		return nil
	}
	return h.fuseHost.Raise(id)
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

func (h *fuseOwnHost) Tint(id uint32, fr macos.Rect) (fuseTints, bool) {
	if _, ok := h.own(id); ok {
		return fuseTints{}, false // 自己的窗口不取色：颜色是它自己画的（fuseOwnRim）
	}
	return h.fuseHost.Tint(id, fr)
}

// fuseOwnRim：笔记窗四边的颜色，停在融合里时外框照着画（fuseSlotTints）。窗口是自己画的，颜色直接算、不截屏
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

// noteRim：记下详情窗这一帧的底色和顶部晕光（没有时透明），每帧调一次。变了而它停在融合里时，外框跟着重画
// （分组换色、换深浅色、换主题都走这里，不用另排取色）。
func (a *app) noteRim(c *ui.Context, bg, glow ui.Color) {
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
func (w fuseDetailWin) Hide() { w.win.Hide() }

// Dock：停进融合时的样子——普通层级（在外框下面，和别的应用的窗口一样从舞台的洞里露出来）、只在当前桌面、
// 不要窗口按钮（缩小 / 全屏会让它离开舞台；关掉用 ⌘W 或左上角的 ✕）、拖不动。pane.docked 一直留到回成独立窗口：
// 融合先关掉时窗口的关闭回调仍要知道它是停着的（不缩回卡片、不把舞台那一栏的大小记成详情窗尺寸）。
func (w fuseDetailWin) Dock() {
	w.pane.docked = true
	w.win.SetMinimumSize(fuseOwnMinW, detailMinH)
	w.win.SetAlwaysOnTop(false)
	w.win.SetVisibleOnAllWorkspaces(false)
	macos.SetWindowButtonsHidden(w.win.NativeHandle(), true)
	w.win.SetMovable(false) // 只用左上角把手拖（窗口不动、舞台上走替身）：系统标题栏那条拖不动它，不会把真窗口拖出外框
}

func (w fuseDetailWin) Undock(at mygo.Rectangle) {
	w.pane.docked = false
	w.a.onMain(func() {
		w.win.SetMovable(true)
		w.win.SetMinimumSize(detailMinW, detailMinH)
		w.win.SetAlwaysOnTop(true)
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
		return trAs("融合正在调整窗口", "Fusion is busy")
	case f.split.count() >= fuseSplitMax+1:
		return fmt.Sprintf(trAs("最多横排 %d 个窗口", "At most %d windows side by side"), fuseSplitMax)
	}
	return ""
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
	title := n.Title
	if title == "" {
		title = preview(n.Text, 24)
	}
	if !a.fuseDockOwn(w, macos.WindowNumber(win.NativeHandle()), title, p, fuseRectOf(solo), func(ok bool, why string) {
		if ok {
			w.Focus()
		} else {
			w.Undock(solo)
			a.fuseOwnMiss(why, ownMissSolo())
		}
		then(ok)
	}) {
		w.Undock(solo)
		a.fuseOwnMiss(a.fuseOwnBlock(), ownMissSolo())
		then(false)
	}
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
