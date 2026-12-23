package main

import (
	"fmt"
	"time"

	"github.com/egoist/mygo"
	"github.com/egoist/mygo/ui"

	"github.com/toskr/native/internal/diag"
)

// 侧脊「现场」格点开的卡片浮层（用户 2026-12-22）：缩样卡片直接列在格子旁边，点一张就换，不展开面板。
// 侧脊窗口只有 46 点宽，浮层画在外框上、落在舞台的洞里：开着时它的矩形加进外框接鼠标的区域，关掉时立即撤回——
// 漏撤会在用户窗口上留一块点不动的地方。开关按 fuseCursor 轮询（fuseTick），指针在洞里时外框收不到新一帧。
// 改名、删除仍在面板的抽屉里（「管理」进去）。
type fuseScenePop struct {
	y, half int // 「现场」格的中心和半高，距侧脊上沿
	leftAt  time.Time
	rect    mygo.Rectangle // 外框局部坐标
}

const (
	scenePopGrace = 400 * time.Millisecond // 移出这么久才收：从格子斜着划向下面的卡片，中途出界不收
	scenePopW     = 288
	scenePopCard  = 64
	scenePopGap   = 4
	scenePopEmpty = 84                      // 没有卡片时说明占的高
	scenePopRest  = 8 + 24 + 6 + 6 + 32 + 8 // 列表以外：上下边距、标题、封存按钮和两处间隔
)

// scenePopRect：浮层的位置，和格子对齐、不出舞台。舞台太小放不下一张卡片时 ok 为 false。
func (a *app) scenePopRect(f *fusion, y int) (r mygo.Rectangle, ok bool) {
	s, slot := fuseStage(f.frame.Width, f.frame.Height), fuseSpineSlot(f.frame.Width, f.frame.Height)
	w, room := min(scenePopW, s.Width-16), s.Height-16-scenePopRest
	if w < 220 || room < scenePopEmpty {
		return r, false
	}
	list := scenePopEmpty
	if n := len(a.sceneCards()); n > 0 {
		list = n*(scenePopCard+scenePopGap) - scenePopGap
	}
	h := scenePopRest + min(list, room)
	top := min(max(slot.Y+y-24, s.Y+8), s.Y+s.Height-8-h)
	return mygo.Rectangle{X: slot.X - 14 - w, Y: top, Width: w, Height: h}, true
}

// fuseCanScenePop：能不能出浮层。外框退回普通层时（别的窗口压在它边上）浮层会被盖住，不出。
func (a *app) fuseCanScenePop(f *fusion) bool {
	return !f.open && a.fuseRailHoverFree(f) && f.railDrag == nil && !f.tourShown() && f.z != fuseZAbove
}

// scenePopToggle：点「现场」格。浮层出不来、或是键盘按的（浮层在另一个窗口，Tab 走不过去），照旧展开面板里的抽屉。
func (a *app) scenePopToggle(y, half int, keyboard bool) {
	f := a.fuse
	if f.scenePop != nil {
		a.scenePopDismiss(f)
		return
	}
	r, ok := a.scenePopRect(f, y)
	if keyboard || !ok || !a.fuseCanScenePop(f) {
		a.sceneViewOpen()
		return
	}
	a.fuseCardClose("打开现场")
	f.spineFocus = "" // 没有展开面板，不用把焦点还给这一格
	f.closePreview()
	f.closeViewMenu()
	f.asideOffwork()
	f.setSpineTip(fuseSpineTip{})
	f.scenePop = &fuseScenePop{y: y, half: half, rect: r}
	f.previewRegion()
	a.fuseRepaint()
	diag.Push("现场: 打开卡片浮层（%d 张）", len(a.sceneCards()))
}

func (f *fusion) closeScenePop() {
	if f.scenePop != nil {
		f.scenePop = nil
		f.previewRegion()
	}
}

// scenePopDismiss：收起浮层，把点按时拿走的键盘还给停靠的应用。总览、介绍和展开的面板自己要用键盘，不还。
func (a *app) scenePopDismiss(f *fusion) {
	f.closeScenePop()
	a.fuseRepaint()
	if f.overview == nil && f.tour == nil && !f.open {
		a.fuseYieldMoveKey(f)
	}
}

func (m *fuseScenePop) contains(f *fusion) bool { return f.popHolds(m.rect, m.y, m.half) }

// popHolds：指针在浮层 r 上，或者在它和侧脊那一格（中心 y、半高 half，距侧脊上沿）之间。
func (f *fusion) popHolds(r mygo.Rectangle, y, half int) bool {
	pt := fuseCursor()
	px, py := pt.X-f.frame.X, pt.Y-f.frame.Y
	if px >= r.X && px < r.X+r.Width && py >= r.Y && py < r.Y+r.Height {
		return true
	}
	mid := fuseSpineSlot(f.frame.Width, f.frame.Height).Y + y
	return px >= r.X+r.Width && px < f.frame.Width && py >= mid-half && py < mid+half
}

// fuseScenePopTick：fuseTick 每拍调（有 f.scenePop 时）。
func (a *app) fuseScenePopTick(f *fusion) {
	m := f.scenePop
	r, ok := a.scenePopRect(f, m.y)
	if !ok || !a.fuseCanScenePop(f) {
		a.scenePopDismiss(f)
		return
	}
	if r != m.rect { // 外框大小或卡片张数变了
		m.rect = r
		f.previewRegion()
	}
	if m.contains(f) {
		m.leftAt = time.Time{}
		return
	}
	now := fuseNow()
	if m.leftAt.IsZero() {
		m.leftAt = now
	}
	if fuseMouseDown() || now.Sub(m.leftAt) >= scenePopGrace {
		a.scenePopDismiss(f)
	}
}

// fuseScenePopView：浮层本身（外框的视图里调）。
func (a *app) fuseScenePopView(c *ui.Context, k tokens, f *fusion) {
	var act func()
	if f.scenePop != nil && c.Shortcut(0, ui.KeyEscape) {
		act = func() { a.scenePopDismiss(f) }
	}
	ui.Overlay(c, func() {
		m := f.scenePop
		if m == nil || f.bye != nil {
			return
		}
		r, cards := m.rect, a.sceneCards()
		ui.Column(c).Absolute().Left(float32(r.X)).Top(float32(r.Y)).Size(float32(r.Width), float32(r.Height)).Padding(8).Gap(6).
			Background(k.card).Radius(rr(12)).Border(1, k.floatBorder).Shadow(0, 8, 24, -4, k.floatShadowB).Shadow(0, 2, 6, 0, k.floatShadowA).
			Key("scene-pop").Transition(fuseFadeTr(c, ui.Motion{Opacity: 0, X: 6})).Children(func() {
			ui.Row(c).Height(24).Padding(0, 2, 0, 6).Gap(6).Shrink(0).AlignItems(ui.Center).Children(func() {
				text(c, trAs("封存的现场", "Set-aside scenes"), 12, 17, 600, k.fg).Grow(1).Basis(0).SingleLine()
				if len(cards) > 0 && reviewLink(c, k, "scene-pop-manage", trAs("管理", "Manage")) {
					act = func() {
						f.closeScenePop()
						a.sceneViewOpen()
					}
				}
			})
			if len(cards) == 0 {
				ui.Column(c).FillWidth().Grow(1).Basis(0).Center().Gap(4).Padding(0, 12).Children(func() {
					licon(c, "archive", 20, k.muted.Alpha(.7))
					text(c, trAs("封存会收起窗口、笔记和钉图，腾出桌面。", "Setting a scene aside puts away its windows, notes and pins."), 11, 16, 400, k.muted).Wrap().TextAlign(ui.Center)
				})
			} else {
				ui.Scroll(c).FillWidth().Grow(1).Basis(0).Scrollbars(false).Children(func() {
					ui.Column(c).FillWidth().Gap(scenePopGap).Children(func() {
						for _, x := range cards {
							if a.scenePopCard(c, k, x, float32(r.Width)) {
								act = func() {
									a.scenePopDismiss(f)
									a.sceneOpen(x.ID)
								}
							}
						}
					})
				})
			}
			if a.scenePopSeal(c, k, len(cards) == 0) {
				act = func() {
					a.scenePopDismiss(f)
					a.sceneSeal()
				}
			}
		})
	})
	if act != nil { // 会换窗口、收浮层：等这一帧画完
		a.sceneSoon(func() {
			if a.fuse == f && f.scenePop != nil {
				act()
			}
		})
	}
}

// scenePopCard：一张卡片，整张都能点。
func (a *app) scenePopCard(c *ui.Context, k tokens, x *sceneCard, w float32) bool {
	row := ui.Row(c).FillWidth().Height(scenePopCard).Padding(0, 6).Gap(10).Radius(rr(9)).AlignItems(ui.Center).Shrink(0).
		Key("scene-pop-" + x.ID).Role(ui.RoleButton).Label(fmt.Sprintf(trAs("恢复「%s」", "Restore “%s”"), x.Name))
	bg, line := ui.Transparent, ui.Transparent
	if row.Hovered() {
		bg, line = k.track, stok(c).primary
	}
	fadeColor(row, "bg", bg, tweenControl)
	row.Border(1.5, line)
	row.Children(func() { a.sceneFace(c, k, x, w-2*8-2*6-92-10) })
	return row.Clicked()
}

// scenePopSeal：封存当前现场。有卡片时主角是卡片，它用淡底；还没有卡片时它就是主按钮。
func (a *app) scenePopSeal(c *ui.Context, k tokens, main bool) bool {
	label := trAs("封存当前现场", "Set scene aside")
	b := ui.Row(c).FillWidth().Height(32).Radius(rr(8)).Center().Gap(6).Shrink(0).Key("scene-pop-seal").Role(ui.RoleButton).Label(label)
	bg, ink := k.track, k.fg
	if main {
		bg, ink = stok(c).primary, gray(1, 1)
	}
	if b.Hovered() {
		bg = fuseMixColor(bg, ink, .08)
	}
	fadeColor(b, "bg", bg, tweenControl)
	b.Children(func() {
		licon(c, "archive", 13, ink)
		text(c, label, 12, 17, 600, ink).SingleLine()
		if acc := a.store.Settings().SceneSaveKey; acc != "" {
			text(c, keyLabel(acc), 11, 16, 400, ink.Alpha(.65)).SingleLine()
		}
	})
	return b.Clicked()
}
