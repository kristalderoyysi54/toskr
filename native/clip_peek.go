package main

import (
	"fmt"
	"slices"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/egoist/mygo"
	"github.com/egoist/mygo/ui"

	"github.com/toskr/native/internal/diag"
	"github.com/toskr/native/internal/macos"
	"github.com/toskr/native/internal/store"
)

// 剪贴页侧边速览（样张 tasks/clip-mockups/object-rows.html；用户 2026-11-30 两次改定）：
//   - 剪贴页的物件行与紧凑行、笔记页展开分组里的行（含收件箱抽屉；用户 2026-11-30 加）：停留 0.4 秒，在面板外侧弹出这一条的完整内容（面板右侧停靠时在左边，
//     面板贴着屏幕左边时换到右边），顶边对齐这一行；开着时移到别的行 90ms 后切换；
//     合上文件夹的悬停弹框（分组速览）里的行同样弹（用户 2026-12-12），卡片接在弹框外侧，弹框收起时一起收；
//     光标在这一行、卡片或两者之间的走廊里都不收，离开 0.3 秒收起；收起后 1 秒内再停留立即弹出；
//   - 文字 / 代码内容超过 300pt 高时在卡片里滚动（鼠标停在卡片上用滚轮）；
//   - 列表滚动、换页、切到图片视图、面板收起或挪动、按下这一行（开始拖动）、这一条不在列表里了都立即收；
//   - 功能分工：这里只放要看着内容做的——展开编辑（主按钮，进详情窗）、模糊、恢复化名、打开页面、多图换张；
//     发送 / 置顶 / 复制 / 收下 / 提醒 / 删除在行上的操作行里，这里不重复；
//   - 窗口沿用分组速览的做法：与工作区等高的透明整条窗，卡片在窗内定位，卡片外鼠标穿透；ShowInactive 且只在点到
//     输入框时才成为键盘窗口（这里没有输入框）：点里面的按钮不抢面板的键盘焦点（mygo 浮窗接受首次点击）。

const (
	cpW      = 300
	cpPad    = 12 // 外圈留给投影
	cpSwitch = 90 * time.Millisecond
	cpWarm   = time.Second
)

type clipPeek struct {
	id, viewID         string        // 正在速览的剪贴（空 = 没开）；窗里画的是哪条（离场动画期间 id 已清空，内容仍要画完）
	arm                string        // 正在计时的行
	armAt              time.Time     // 计时起点（帧时钟）
	armWait            time.Duration // 这次要等多久：没开 0.4 秒、开着换行 90ms、刚收起 0
	rect               ui.Rect       // 速览所属的行在面板里的位置
	gen                int
	away               time.Duration
	win                *mygo.Window
	wa, panelB         mygo.Rectangle // 面板所在屏的工作区；弹出时面板的位置（挪动即收）
	frame              mygo.Rectangle // 卡片（含投影留白）在屏幕上的位置
	cardH              float32        // 上一帧量到的卡片高（0 = 还没量到，先按估计值放）
	scrollY            float32        // 弹出时列表的滚动位置：滚动即收
	closedAt           time.Time      // 最近一次收起（墙钟）：1 秒内再停留立即弹出
	imgIdx             int            // 多图：大图是第几张
	leaving, enterArm  bool
	placeJump, mouseOn bool
	blurred            bool    // 速览窗意外拿到键盘时面板失焦：收起裁决推迟到速览收起
	px, py             float32 // 上次在某一行上看到的指针位置（窗口坐标）：没变 = 是列表滚动把行送到了指针下
	page               int     // 速览开在哪一页（剪贴 / 笔记）：换页即收
	kb                 bool    // 这次速览是键盘选中弹出的：跟着选中行走，不按光标位置收
	kbArm, kbSeen      string  // 键盘选中的行：正在计时的 / 已经处理过的（收起后同一行不重复弹）
	kbAt               time.Time
	kbWait             time.Duration
	scroll             ui.ScrollState // 内容区的滚动位置（换一条回到顶）；上下还有内容时画渐隐
	inGP               bool           // 这一行在分组速览弹框里（合上文件夹的弹窗，用户 2026-12-12）：卡片接在弹框外侧
	origin             mygo.Point     // 这一行所在窗口的屏幕原点（rect 按它换算成屏幕位置）
	hostB              mygo.Rectangle // 卡片贴着的那块：面板，或分组速览弹框的卡片
	hostLeft           bool           // 优先弹在 hostB 左侧（面板总是；弹框在面板哪侧就接着往哪侧）
}

// clipPeekHover 在剪贴页的物件行 / 紧凑行、笔记页展开分组的行、分组速览弹框的行渲染时调用。
// over：这一行是否悬停（紧凑行传 compactHover 的认领结果）；inGP：行在分组速览弹框里。
func (a *app) clipPeekHover(c *ui.Context, row ui.Element, n store.Note, over, inGP bool) {
	p := &a.cp
	now := c.Now()
	pressed := row.Pressed()
	if pressed && p.id == n.ID {
		a.closeClipPeek("按下", false)
	}
	if !over || pressed {
		if p.arm == n.ID {
			p.arm = ""
		}
		return
	}
	px, py, _ := c.Root().PointerPosition()
	moved := px != p.px || py != p.py
	p.px, p.py = px, py
	if p.id == n.ID && !p.leaving {
		p.rect = winRect(c, row.Bounds()) // 速览按屏幕几何摆放：换回窗口坐标
		return
	}
	if p.arm != n.ID {
		if !moved {
			return // 指针没动：是列表滚动把行送到了指针下，或刚因按下 / 滚动收起
		}
		p.arm, p.armAt = n.ID, now
		switch {
		case p.id != "" && !p.leaving:
			p.armWait = cpSwitch
		case time.Since(p.closedAt) < cpWarm:
			p.armWait = 0
		default:
			p.armWait = gpDelay
		}
		a.cpEnsureWin()     // 建窗放在等待里做，弹出那一帧不再卡一下
		if a.panel != nil { // 指针停着不动也要再出一帧，计时才能走到；弹框里的行画在弹框窗里，要让那个窗出帧
			time.AfterFunc(p.armWait+20*time.Millisecond, func() {
				a.panel.Update(func() {
					a.panel.Invalidate()
					if inGP && a.gp.win != nil {
						a.gp.win.Invalidate()
					}
				})
			})
		}
	}
	if now.Sub(p.armAt) >= p.armWait {
		p.arm = ""
		a.openClipPeek(n, winRect(c, row.Bounds()), inGP)
	}
}

// clipPeekFocus：键盘（↑↓）选中的行也弹速览，停 0.4 秒弹出、开着时换行 90ms；之后跟着这一行走（列表滚动时一起挪），
// 选中移走 / 改用鼠标点选 / 这一行滚出面板即收。看全文按空格开详情窗。
func (a *app) clipPeekFocus(c *ui.Context, row ui.Element, n store.Note, focused bool) {
	p := &a.cp
	if !focused {
		if p.kbArm == n.ID {
			p.kbArm = ""
		}
		if p.kbSeen == n.ID {
			p.kbSeen = ""
		}
		return
	}
	now := c.Now()
	if p.id == n.ID && !p.leaving {
		if p.kb {
			r := winRect(c, row.Bounds())
			if a.panel != nil && (r.Y+r.H < 0 || r.Y > float32(a.panel.Bounds().Height)) {
				a.closeClipPeek("选中行滚出面板", false)
				return
			}
			if r != p.rect {
				p.rect = r
				if p.win != nil {
					p.win.Invalidate()
				}
			}
		}
		return
	}
	if p.kbSeen != n.ID {
		p.kbSeen, p.kbArm, p.kbAt = n.ID, n.ID, now
		switch {
		case p.id != "" && !p.leaving:
			p.kbWait = cpSwitch
		default:
			p.kbWait = gpDelay
		}
		a.cpEnsureWin()
		if a.panel != nil {
			time.AfterFunc(p.kbWait+20*time.Millisecond, func() { a.panel.Update(a.panel.Invalidate) })
		}
	}
	if p.kbArm == n.ID && now.Sub(p.kbAt) >= p.kbWait {
		p.kbArm = ""
		a.openClipPeek(n, winRect(c, row.Bounds()), false)
		p.kb = true
	}
}

// cpKbHold：键盘弹出的速览还该留着——选中仍在这一行，或正等着换到新选中的行。
func (a *app) cpKbHold() bool {
	p := &a.cp
	if !p.kb || !a.kbFocus || !a.focusList {
		return false
	}
	cur, ok := a.current()
	return p.kbArm != "" || ok && cur.ID == p.id
}

func (a *app) openClipPeek(n store.Note, rect ui.Rect, inGP bool) {
	p := &a.cp
	p.kb = false
	switching := p.id != "" && !p.leaving
	p.gen++
	if p.viewID != n.ID {
		p.imgIdx = 0
		p.scroll.X, p.scroll.Y = 0, 0
	}
	if !switching {
		p.cardH = 0
		diag.Push("剪贴速览: 打开 %s", n.ID)
	}
	p.id, p.viewID, p.rect, p.away, p.leaving, p.inGP = n.ID, n.ID, rect, 0, false, inGP
	p.scrollY, p.page = a.cpListScroll(), a.page
	if a.panel == nil {
		return
	}
	pb := a.panel.Bounds()
	d, ok := displayNear(mygo.Screen.Displays(), pb.X+pb.Width/2, pb.Y+pb.Height/2)
	if !ok {
		p.id = ""
		return
	}
	a.cpEnsureWin()
	p.enterArm = !p.win.IsVisible() // 已显示（含离场中、换行）不重播进场
	p.wa, p.panelB = d.WorkArea, pb
	p.origin, p.hostB, p.hostLeft = mygo.Point{X: pb.X, Y: pb.Y}, a.pageHost(), true
	if inGP && a.gp.win != nil { // 弹框里的行：卡片接在弹框外侧（弹框在面板左边就再往左），不压住弹框
		wb, f := a.gp.win.Bounds(), a.gp.frame
		p.origin = mygo.Point{X: wb.X, Y: wb.Y}
		p.hostB = mygo.Rectangle{X: f.X + gpPad, Y: f.Y + gpPad, Width: f.Width - 2*gpPad, Height: f.Height - 2*gpPad}
		p.hostLeft = f.X < pb.X
	}
	// 窗口是贴着面板的一整条（工作区等高），卡片在窗内定位：换行时窗口不动、只有卡片过渡（同分组速览，边动画边改窗口尺寸会叠影）
	if wr := cpStrip(p.hostB, d.WorkArea, p.hostLeft); p.win.Bounds() != wr {
		p.placeJump = true
		p.win.SetBounds(wr)
	}
	p.frame = a.cpFrame()
	a.cpMouse(mygo.Screen.CursorScreenPoint(), true)
	p.win.Invalidate()
	p.win.ShowInactive()
	a.cpWatch(p.gen)
}

// cpEnsureWin 建速览窗（只建一次）。投影由卡片自己画（cpPad 留白），系统窗口阴影关掉：它按窗口 alpha 生成且不随卡片
// 缩放 / 改高重算，新系统上会沿整窗外缘多描一圈错位的框（用户 2026-12-02 截图）；同类透明自绘浮窗一律如此。
func (a *app) cpEnsureWin() {
	p := &a.cp
	if p.win != nil || a.panel == nil {
		return
	}
	p.win = mygo.NewWindow(mygo.WindowOptions{
		Title: "Toskr Clip Peek", Panel: true, Hidden: true, Frameless: true, Transparent: true, DisableShadow: true,
		Width: cpW + 2*cpPad, Height: 400, DisableResize: true, AlwaysOnTop: true,
		Content: ui.View(a.clipPeekView),
	})
	p.win.SetVisibleOnAllWorkspaces(true)
	macos.KeyOnlyIfNeeded(p.win.NativeHandle())
	// 面板不在前台时速览卡里的按钮也有悬停态（同面板）
	macos.HoverAlways(p.win.NativeHandle())
	p.win.OnBlur(func() { // 万一拿过键盘又失焦：焦点回了面板就不动，去了别的应用按面板失焦处理
		time.AfterFunc(120*time.Millisecond, func() {
			a.panel.Update(func() {
				if a.cp.id != "" && !a.cp.win.IsFocused() && !a.panel.IsFocused() && !(a.gp.win != nil && a.gp.win.IsFocused()) {
					a.closeClipPeek("失焦", false)
					a.blurHide()
				}
			})
		})
	})
}

// closeClipPeek 收起速览（先播离场再藏窗）。refocus：速览窗拿过键盘时还给面板（展开编辑时不还：详情窗自己会取焦点）。
func (a *app) closeClipPeek(why string, refocus bool) {
	p := &a.cp
	p.arm = ""
	if p.id == "" {
		return
	}
	diag.Push("剪贴速览: 收起（%s）", why)
	p.gen++
	if strings.HasPrefix(a.rowHov.id, cpHoverPrefix) {
		a.releaseRow() // 速览卡里悬停出的原图放大一起收
	}
	p.id, p.away, p.closedAt = "", 0, time.Now()
	was, blurred := p.win != nil && p.win.IsFocused(), p.blurred
	p.blurred = false
	if p.win != nil {
		p.leaving = true
		a.cpMouse(mygo.Point{}, true) // 离场期间整窗穿透
		p.win.Invalidate()
		gen := p.gen
		time.AfterFunc(gpExit+30*time.Millisecond, func() {
			a.panel.Update(func() {
				if a.cp.gen == gen && a.cp.leaving {
					a.cp.leaving = false
					a.cp.win.Hide()
				}
			})
		})
	}
	if a.panel == nil || !a.panel.IsVisible() {
		return
	}
	switch {
	case !refocus:
	case was:
		a.panel.Focus()
	case blurred && !a.panel.IsFocused(): // 速览开着时用户点去了别的应用：补上被推迟的失焦收起
		a.blurHide()
	}
	a.panel.Invalidate()
}

// clipPeekBlur：速览开着时面板失焦，稍等再裁决——焦点进了速览窗就推迟到速览收起，否则照常按失焦处理。
func (a *app) clipPeekBlur() {
	p := &a.cp
	switch {
	case a.panel.IsFocused():
	case p.id != "" && p.win != nil && p.win.IsFocused():
		p.blurred = true
	case time.Now().Before(a.yieldUntil) || a.cmpWin != nil:
	default:
		a.blurHide()
	}
}

// cpListScroll：速览所在列表的滚动量。笔记页把分组列表与收件箱抽屉加在一起（哪个滚了都算滚动）；弹框里的行看弹框列表。
func (a *app) cpListScroll() float32 {
	if a.cp.inGP {
		return a.gp.listScroll.Y
	}
	if a.page == pageNotes {
		return a.noteScroll.Y + a.inboxScroll.Y
	}
	return a.clipScroll.Y
}

// cpStale：速览该收的原因；空 = 照常。剪贴页 / 笔记页每帧与看门狗都查。
func (a *app) cpStale() string {
	p := &a.cp
	switch {
	case a.page != p.page || a.page != pageClip && a.page != pageNotes || a.panel != nil && !a.panel.IsVisible():
		return "面板已变"
	case a.page == pageClip && a.clipView == "image":
		return "切到图片视图"
	case a.panel != nil && a.panel.Bounds() != p.panelB:
		return "面板挪动"
	}
	if p.inGP { // 合上的分组里的卡不在 noteIdx（键盘列表）里：按弹框里列出的核对
		if a.gp.sec == "" || a.gp.leaving {
			return "分组速览已收起"
		}
		if _, items := a.gpNotes(); !slices.ContainsFunc(items, func(x store.Note) bool { return x.ID == p.id }) {
			return "这一条不在列表里了"
		}
	} else if _, ok := a.noteIdx[p.id]; !ok {
		return "这一条不在列表里了"
	}
	if d := a.cpListScroll() - p.scrollY; !p.kb && (d > 2 || d < -2) { // 键盘弹出的跟着选中行走（clipPeekFocus）
		return "列表滚动"
	}
	return ""
}

// cpWatch：每 150ms 核对光标是否还在这一行、卡片或两者之间的走廊里；离开约 0.3 秒收起。
func (a *app) cpWatch(gen int) {
	time.AfterFunc(gpTick, func() {
		a.panel.Update(func() {
			p := &a.cp
			if p.gen != gen || p.id == "" {
				return
			}
			if why := a.cpStale(); why != "" {
				a.closeClipPeek(why, true)
				return
			}
			cur := mygo.Screen.CursorScreenPoint()
			a.cpMouse(cur, false)
			if p.arm == "" && !a.cpKbHold() && !a.cpCursorNear(cur) { // 正在等另一行的计时：先不收，等它到点直接换
				if p.away += gpTick; p.away >= gpLeave {
					a.closeClipPeek("光标离开", true)
					return
				}
			} else {
				p.away = 0
			}
			a.cpWatch(gen)
		})
	})
}

// cpMouse：整条透明窗只在光标落进卡片范围（含投影留白）时接鼠标，其余位置穿透给下面的窗口。
func (a *app) cpMouse(cur mygo.Point, force bool) {
	p, f := &a.cp, a.cp.frame
	if p.win == nil {
		return
	}
	in := !p.leaving && cur.X >= f.X && cur.X < f.X+f.Width && cur.Y >= f.Y && cur.Y < f.Y+f.Height
	if in != p.mouseOn || force {
		p.mouseOn = in
		p.win.SetIgnoreMouseEvents(!in)
	}
}

// cpCursorNear：光标在这一行（四周放宽 6pt）、卡片上，或两者之间的走廊里（卡片高度范围内，斜着移过去不收）。
func (a *app) cpCursorNear(cur mygo.Point) bool {
	p := &a.cp
	f, r := p.frame, p.rect
	in := func(x0, y0, x1, y1 int) bool { return cur.X >= x0 && cur.X < x1 && cur.Y >= y0 && cur.Y < y1 }
	const m = 6
	rx0, ry0 := p.origin.X+int(r.X), p.origin.Y+int(r.Y)
	rx1, ry1 := rx0+int(r.W), ry0+int(r.H)
	if in(rx0-m, ry0-m, rx1+m, ry1+m) || in(f.X, f.Y, f.X+f.Width, f.Y+f.Height) {
		return true
	}
	if f.X < p.hostB.X { // 卡片在左
		return in(f.X+f.Width-cpPad, f.Y, rx0, f.Y+f.Height)
	}
	return in(rx1, f.Y, f.X+cpPad, f.Y+f.Height)
}

// cpStrip：速览窗——贴着 hb（面板，或分组速览弹框）、与工作区等高的一整条。left：优先放左侧（放不下，如面板贴着
// 屏幕左边，改到右侧）；否则优先放右侧，放不下改到左侧。
func cpStrip(hb, wa mygo.Rectangle, left bool) mygo.Rectangle {
	const w = cpW + 2*cpPad
	lx, rx := hb.X-w+cpPad-4, hb.X+hb.Width-cpPad+4
	x := lx
	if left && lx+cpPad < wa.X || !left && rx+w-cpPad <= wa.X+wa.Width {
		x = rx
	}
	return mygo.Rectangle{X: x, Y: wa.Y, Width: w, Height: wa.Height}
}

// cpFrame：卡片（含投影留白）在屏幕上的位置——顶边比这一行高一点，上下收进工作区。高度用上一帧量到的。
func (a *app) cpFrame() mygo.Rectangle {
	p := &a.cp
	h := 340 + 2*cpPad
	if p.cardH > 0 {
		h = int(p.cardH) + 2*cpPad
	}
	y := p.origin.Y + int(p.rect.Y) - cpPad - 14
	y = max(min(y, p.wa.Y+p.wa.Height-h), p.wa.Y)
	return mygo.Rectangle{X: cpStrip(p.hostB, p.wa, p.hostLeft).X, Y: y, Width: cpW + 2*cpPad, Height: h}
}

// clipPeekView：速览卡——内容区（按类型）+ 来源与标题 + 一行功能。
func (a *app) clipPeekView(c *ui.Context) {
	k := tok(c)
	p := &a.cp
	c.Root().Background(ui.Transparent) // 窗口默认会铺一层底色：卡片缩放 / 不占满窗口时露出来
	if p.id == "" && !p.leaving {       // 已收起：隐藏后可能还会出一帧，不画
		return
	}
	n, ok := a.store.Note(p.viewID)
	if !ok {
		return
	}
	shell := ui.Box(c).Absolute().Padding(cpPad).Key("cp-shell")
	a.cpPlace(c, shell)
	pose := a.cpPresence(c, shell)
	shell.Children(func() {
		card := ui.Column(c).Width(cpW).Radius(rr(12)).Clip().Key("cp-card")
		if p.wa.Height > 0 {
			card.MaxHeight(float32(p.wa.Height - 2*cpPad))
		}
		if !floatEdge(card, k) {
			card.Background(k.card).Border(1, k.inputBorder).Shadow(0, 1, 2, 0, k.floatShadowA).Shadow(0, 8, 24, -6, ui.RGBA(0, 0, 0, 0.3)) // token-exception: 浮窗投影
		}
		pose(card)
		if h := card.Bounds().H; h > 0 {
			p.cardH = h
		}
		card.Children(func() {
			// 换行时内容交叉淡入（同分组速览换分组），卡片高度与位置跟着过渡
			ui.Column(c).Key("cp-body-" + n.ID).Transition(gpListSwap).Children(func() {
				a.cpPreview(c, k, n)
				a.cpInfo(c, k, n)
			})
			ui.Box(c).Height(12) // 功能图标并进了信息行（用户 2026-11-30 选定，图标同 Dia：一色灰、悬停浅灰圆角底），不再单占一行
		})
	})
}

// cpPlace：卡片在窗内的位置；换行时上缘过渡（200ms），刚弹出 / 还没量到高度时直接到位。无窗口（视图测试）时贴左上。
func (a *app) cpPlace(c *ui.Context, shell ui.Element) {
	p := &a.cp
	if p.win == nil {
		shell.Top(0).Left(0).Width(cpW + 2*cpPad)
		return
	}
	f, wb := a.cpFrame(), p.win.Bounds()
	p.frame = f
	if p.enterArm || p.placeJump || p.cardH <= 0 || reduceMotion(c) {
		shell.Jump("y", float32(f.Y))
		p.placeJump = false
	}
	y := shell.AnimateTo("y", float32(f.Y), tw(200, easeStandard))
	shell.Left(float32(f.X - wb.X)).Width(float32(f.Width)).Top(y - float32(wb.Y))
}

// cpPresence：进出场同分组速览——淡入 + 从 0.95 放大（无回弹），离场淡出 + 缩到 0.96；缩放原点在贴着面板的那条边、这一行的高度。
func (a *app) cpPresence(c *ui.Context, shell ui.Element) func(card ui.Element) {
	p := &a.cp
	target, sTarget := float32(1), float32(1)
	fade, grow := tw(150, easeMOut), ui.Animation{Spring: ui.SpringOptions{Stiffness: 400, Damping: 40}}
	if p.leaving {
		out := tw(int(gpExit/time.Millisecond), easeMIn)
		target, sTarget, fade, grow = 0, 0.96, out, out
		shell.PassThrough()
	}
	if p.enterArm {
		shell.Jump("presence", 0)
		shell.Jump("scale", 0.95)
		p.enterArm = false
	}
	v := min(max(shell.AnimateTo("presence", target, fade), 0), 1)
	sc := shell.AnimateTo("scale", sTarget, grow)
	if reduceMotion(c) {
		sc = 1
	}
	ox, oy := float32(0.5), float32(0.5)
	if p.win != nil {
		f := p.frame
		ox = map[bool]float32{true: 1, false: 0}[f.X < p.hostB.X] // 卡片在面板（弹框）左侧：原点在右缘
		if h := f.Height - 2*cpPad; h > 0 {
			oy = min(max((float32(p.origin.Y-f.Y-cpPad)+p.rect.Y+p.rect.H/2)/float32(h), 0.05), 0.95)
		}
	}
	if !p.leaving {
		v = max(v, 0.002) // 透明度 ≤ 0.001 时不画：进场首帧也要把位图画出来
	}
	shell.Opacity(v)
	return func(card ui.Element) {
		card.Scale(sc, sc).TransformOrigin(ox, oy)
		if p.leaving || sc < 0.999 { // 只在进出场缩放时缓存成位图：常驻缓存在卡片变矮后（多图换到矮图）会留下旧高度的残影
			card.Cache()
		}
	}
}

// cpPreview：内容区，按类型——图片看大图（多图下面排其余几张）、链接是站点图标大图 + 地址、代码着色、其余文字（搜索词高亮）；
// 模糊的不显示内容。
func (a *app) cpPreview(c *ui.Context, k tokens, n store.Note) {
	pv := ui.Column(c).Margin(10, 10, 0, 10).Radius(rr(9)).Clip().Background(k.card).Border(1, k.inputBorder).Key("cp-pv")
	n, _ = a.shownNote(n, pv.Pressed()) // 含凭据：同行上一样打码，按住内容区显示原文（D1）
	pv.Children(func() {
		files := n.MediaFiles()
		switch {
		case n.Blur:
			ui.Column(c).Height(108).FillWidth().Gap(4).AlignItems(ui.Center).Justify(ui.Center).Children(func() {
				licon(c, "eye-off", 18, k.muted)
				text(c, tr("已模糊"), 12.5, 18, 600, k.fg)
			})
		case n.Kind == "image" && len(files) > 0:
			a.cpImages(c, k, n, files)
			a.cpOCRText(c, k, n)
		case n.Kind == "link":
			a.cpLink(c, k, n)
		case isCode(n):
			src := cpClip(n.Text)
			a.cpScroll(c, k, n, cpTextMaxH, mixColor(k.card, k.fg, 0.03), func() {
				body := ui.Column(c).Padding(10, 12).Background(k.fg.Alpha(0.03))
				body.Children(func() {
					if a.query != "" {
						highlightText(c, k, src, a.marksFor(n), 11, 16.5, k.fg).Font(fontMono).Wrap()
						return
					}
					ui.RichText(c, codeSpans(k, src, n.CodeLang, 0)...).Font(fontMono).FontSize(11).FixedLineHeight(16.5).Wrap()
				})
			})
		default:
			a.cpScroll(c, k, n, map[bool]float32{true: 150, false: cpTextMaxH}[len(files) > 0], k.card, func() {
				ui.Column(c).Padding(12, 14).Children(func() {
					t := highlightText(c, k, cpClip(n.Text), a.marksFor(n), 12.5, 19, k.fg).Wrap()
					if n.Done {
						t.TextColor(k.muted).Strikethrough()
					}
				})
			})
			if len(files) > 0 { // 图文：正文下面一排图
				ui.Row(c).Padding(0, 12, 12, 12).Gap(6).Children(func() {
					for i, f := range files {
						if i == 4 {
							break
						}
						t := ui.Box(c).Height(56).Grow(1).Basis(0).Radius(rr(5)).Clip().Background(k.fg.Alpha(0.05)).Key("cp-mi-" + itoa(i))
						a.cpImageHover(c, t, "m"+itoa(i), files, i)
						t.Children(func() {
							if img := a.peekThumb(f); img != nil {
								ui.Image(c, img).Fill().Fit(ui.Cover)
							}
						})
					}
				})
			}
		}
	})
}

// cpTextMaxH：文字 / 代码内容区最高多少，超出在里面滚动（鼠标停在速览卡上滚轮即可）。
const cpTextMaxH = 300

// cpScroll：内容不超过 maxH 时按内容高，超过就限高、可滚动。每条各自记滚动位置（换一条回到顶）。
// 上 / 下还有内容时那一侧画 20pt 渐隐（渐到 bg），提示还能滚；渐隐不接输入。
func (a *app) cpScroll(c *ui.Context, k tokens, n store.Note, maxH float32, bg ui.Color, inner func()) {
	st := &a.cp.scroll
	ui.Box(c).FillWidth().Key("cp-scrollbox-" + n.ID).Children(func() {
		sc := ui.Scroll(c).MaxHeight(maxH).Scrollbars(false).Key("cp-scroll-" + n.ID).TrackScroll(st).Children(inner)
		fade := func(key string, on bool, angle float32) ui.Element {
			e := ui.Box(c).Absolute().Left(0).Right(0).Height(20).IgnoreInput(true).Key(key).
				LinearGradient(ui.LinearGradient{From: bg.Alpha(0), To: bg, Angle: angle})
			e.Opacity(e.AnimateTo("on", map[bool]float32{true: 1}[on], tw(150, easeStandard)))
			return e
		}
		fade("cp-fade-top", st.Y > 1, 0).Top(0)
		fade("cp-fade-bottom", st.Y < st.MaxY-1, 180).Bottom(0)
		// 细滚动指示：能滚时常显一条 3pt 的细条，长短与位置按可视比例——截断处正好是空行、渐隐看不出时也知道还能滚
		if vh := sc.Bounds().H; st.MaxY > 1 && vh > 0 {
			th := max(vh*vh/(vh+st.MaxY), 24)
			y := 3 + (vh-6-th)*min(max(st.Y/st.MaxY, 0), 1)
			ui.Box(c).Absolute().Right(3).Top(y).Width(3).Height(th - 6).Radius(1.5).Background(k.fg.Alpha(0.22)).IgnoreInput(true).Key("cp-thumb")
		}
	})
}

// cpClip：速览里最多排 2 万字节的正文（每帧都要排版，整段大文本排不起），截断处补省略号；看全文用「展开编辑」。
func cpClip(s string) string {
	const limit = 20000
	if len(s) <= limit {
		return s
	}
	cut := limit
	for cut > 0 && !utf8.RuneStart(s[cut]) {
		cut--
	}
	return s[:cut] + "…"
}

// cpImages：大图（等比放进 280 宽、最高 260）+ 多图时右上角张序、下面一排缩略点着换张。缩略图本身就是 600px 宽，够 2 倍屏铺满。
func (a *app) cpImages(c *ui.Context, k tokens, n store.Note, files []string) {
	p := &a.cp
	p.imgIdx = min(max(p.imgIdx, 0), len(files)-1)
	img := a.peekThumb(files[p.imgIdx])
	// 大图区的高度按这一条里最高的那张定：换张时卡片高度不变，缩略图不会在指针下挪位，也不会因为卡片变矮留下旧高度的残影
	h := float32(0)
	for i, f := range files {
		if i == 6 {
			break
		}
		if th := a.peekThumb(f); th != nil {
			iw, ih := ui.ImageSize(th)
			h = max(h, min(max((cpW-20)*ih/max(iw, 1), 80), 260))
		}
	}
	if h == 0 {
		h = 180
	}
	big := ui.Box(c).Height(h).FillWidth().Background(k.fg.Alpha(0.04)).Key("cp-big")
	a.cpImageHover(c, big, "big", files, p.imgIdx)
	big.Children(func() {
		if img != nil {
			ui.Image(c, img).Fill().Fit(ui.Contain)
			if files[p.imgIdx] == n.ImageFile { // 搜索命中图里的字：框出那几行（识别结果只对应主图）
				iw, ih := ui.ImageSize(img)
				bw := big.Bounds().W // 上一帧量到的格子宽（第一帧按卡宽估）
				if bw <= 0 {
					bw = cpW - 22
				}
				ocrBoxes(c, k, n, a.query, bw, h, iw, ih)
			}
		}
		if len(files) > 1 {
			ui.Row(c).Absolute().Top(8).Right(8).Height(20).Padding(0, 8).Radius(10).AlignItems(ui.Center).PassThrough().
				Background(ui.RGBA(0, 0, 0, 0.55)). // token-exception: 叠在图片上的暗底胶囊
				Children(func() {
					text(c, fmt.Sprintf("%d / %d", p.imgIdx+1, len(files)), 10, 14, 600, colWhite).FontFeatures("tnum")
				})
		}
	})
	if len(files) < 2 {
		return
	}
	ui.Row(c).Padding(8).Gap(6).Children(func() {
		for i, f := range files {
			if i == 6 {
				break
			}
			t := ui.Box(c).Size(40, 40).Radius(rr(5)).Clip().Key("cp-pi-" + itoa(i)).Role(ui.RoleButton).Label(fmt.Sprintf(tr("第 %d 张"), i+1))
			if i == p.imgIdx {
				t.Border(2, stok(c).primary)
			} else if !t.Hovered() {
				t.Opacity(0.6)
			}
			t.Children(func() {
				if th := a.peekThumb(f); th != nil {
					ui.Image(c, th).Fill().Fit(ui.Cover)
				}
			})
			a.cpImageHover(c, t, "t"+itoa(i), files, i)
			if t.Clicked() {
				p.imgIdx = i
				c.Invalidate()
			}
		}
	})
}

const cpHoverPrefix = "cp:"

// cpImageHover：速览卡里的图（大图、多图缩略、图文的图）悬停约 0.36 秒，在光标旁弹出原图放大看（同列表紧凑行与分组速览的原图窥视：
// 按原始像素显示、超出屏幕等比缩小，窥视窗鼠标穿透，离开这张图 / 按下即收；用户 2026-12-01）。模糊的条目不画图，不会走到这里。
// 多图时放大的是悬停的那一张，← / → 在同一条的几张之间换（peekStep），卡上的大图与选中缩略跟着换。
func (a *app) cpImageHover(c *ui.Context, el ui.Element, key string, files []string, idx int) {
	h, id := &a.rowHov, cpHoverPrefix+a.cp.viewID+":"+key
	if !el.Hovered() || el.Pressed() || a.cp.leaving {
		if h.id == id {
			a.releaseRow()
		}
		return
	}
	px, py, _ := c.Root().PointerPosition()
	if h.id != id {
		a.releaseRow()
		h.id, h.at = id, c.Now()
		a.armPeekAt(files, idx)
	}
	h.px, h.py, h.rect, h.win = px, py, el.Bounds(), a.cp.win
}

// cpLink：站点图标放大摆在主色的浅底上，下面一行地址。
func (a *app) cpLink(c *ui.Context, k tokens, n store.Note) {
	tint := a.linkTint(n)
	ui.Box(c).Height(96).FillWidth().Background(k.card.Mix(tint, 0.16)).Center().Children(func() {
		if img := a.favicon(n.LinkIcon); img != nil {
			ui.Box(c).Size(44, 44).Radius(11).Clip().Background(colWhite).Shadow(0, 8, 18, -6, tint.Alpha(0.6)).Children(func() { // token-exception: 站点图标下的同色光晕
				ui.Image(c, img).Fill()
			})
			return
		}
		licon(c, "link-2", 24, tint)
	})
	text(c, cmpOr(n.URL, n.Text), 10.5, 15, 400, k.muted).Font(fontMono).SingleLine().Padding(8, 10)
}

// cpInfo：来源图标 + 标题 + 应用 · 时间 · 类型信息 + 右侧一排功能图标（cpActs）；下面一排已收下 / 标签。
func (a *app) cpInfo(c *ui.Context, k tokens, n store.Note) {
	ui.Row(c).Padding(10, 8, 0, 12).Gap(9).AlignItems(ui.Center).Children(func() {
		ui.Box(c).Size(22, 22).Center().Shrink(0).Children(func() { a.cpLead(c, k, n) })
		title, sub := cpTitle(n), a.cpSub(n, true)
		if title == "" { // 没起标题的文字 / 代码：内容区已经是正文，这里不再重复首行，改写来源应用
			title, sub = cmpOr(n.SourceApp, cardTitle(n)), a.cpSub(n, false)
		}
		ui.Column(c).Grow(1).Basis(0).Gap(1).Children(func() {
			text(c, title, 13, 18, 600, k.fg).SingleLine()
			text(c, sub, 11, 15, 400, k.muted).SingleLine()
		})
		a.cpActs(c, k, n)
	})
	a.cpSource(c, k, n)
	sec := a.store.SavedSection(n)
	if sec == "" && len(n.Tags) == 0 {
		return
	}
	ui.Row(c).Padding(6, 12, 0, 43).Gap(5).AlignItems(ui.Center).Children(func() {
		if sec != "" {
			ui.Row(c).Height(18).Padding(0, 7, 0, 5).Gap(3).Radius(999).AlignItems(ui.Center).Background(k.ok.Alpha(0.14)).Shrink(0).Children(func() {
				licon(c, "check", 10, k.ok)
				text(c, a.sectionLabel(sec), 10.5, 14, 500, k.ok).SingleLine()
			})
		}
		for i, t := range n.Tags {
			if i == 4 {
				break
			}
			text(c, "#"+t, 11, 16, 500, stok(c).primary).SingleLine().Shrink(0)
		}
	})
}

// cpLead：信息行行首的图标，与列表行用同一套（用户 2026-12-01 选做）：网页是站点图标（没有时链接图标）、色值是色块、
// 路径是文件夹、代码是 {}、含密钥是盾牌；其余（文字、图片）是来源应用图标，没有时按类型画。
func (a *app) cpLead(c *ui.Context, k tokens, n store.Note) {
	switch {
	case n.Kind == "link":
		if img := a.favicon(n.LinkIcon); img != nil {
			ui.Image(c, img).Size(20, 20).Radius(4)
		} else {
			licon(c, "link-2", 15, k.muted)
		}
		return
	case n.Blur:
	case len(a.secretFinds(n)) > 0:
		licon(c, "shield", 15, k.muted)
		return
	default:
		if col, ok := noteColor(n); ok {
			ui.Box(c).Size(16, 16).Radius(4).Background(ui.RGBA(col.r, col.g, col.b, float32(col.a))).Shadow(0, 0, 0, 0.5, k.fg.Alpha(0.25))
			return
		}
		if ic := objTypeIcon(n); ic != "" {
			licon(c, ic, 15, k.muted)
			return
		}
	}
	if img := a.appIcon(n.BundleID); img != nil {
		ui.Image(c, img).Size(22, 22)
		return
	}
	if n.MergedFrom > 0 {
		licon(c, "layers", 15, k.muted)
		return
	}
	licon(c, cpTypeIcon(n), 15, k.muted)
}

func cpTypeIcon(n store.Note) string {
	switch {
	case n.Kind == "link":
		return "link-2"
	case n.Kind == "image":
		return "image"
	case isCode(n):
		return "braces"
	}
	return "file-text"
}

// cpTitle：速览信息行的标题；没起标题的文字 / 代码返回空（由 cpInfo 改写来源应用）。
func cpTitle(n store.Note) string {
	switch {
	case n.Blur:
		return cmpOr(strings.TrimSpace(n.Title), tr("已模糊的内容"))
	case n.Kind == "link":
		return cmpOr(n.LinkTitle, linkHost(cmpOr(n.URL, n.Text)))
	case n.Kind == "image": // 同物件行：标题 → 真实文字备注 → 「图片 / 图片 ×N」
		head := strings.TrimSpace(n.Title)
		if s := strings.TrimSpace(imageNoteText(n)); head == "" && s != "" && !store.IsImagePlaceholder(s) {
			head = s
		}
		return cmpOr(head, cmpOr(ocrTitle(n), cardTitle(n)))
	}
	return strings.TrimSpace(n.Title)
}

func (a *app) cpSub(n store.Note, withApp bool) string {
	parts := []string{}
	if n.SourceApp != "" && withApp {
		parts = append(parts, n.SourceApp)
	}
	parts = append(parts, ago(n.CreatedAt, a.now()))
	if n.Kind != "link" {
		if m := clipFootMeta(n); m != "" {
			parts = append(parts, m)
		}
	}
	if msg, _, timed := a.secretMeta(n); timed || len(a.secretFinds(n)) > 0 {
		parts = append(parts, msg)
	}
	return strings.Join(parts, " · ")
}

// cpActs：要看着内容做的功能，排在信息行右侧，一色灰图标：模糊 / 取消模糊 · [恢复化名] · [打开页面] · 展开编辑（图片是展开查看）。
// 发送、置顶、复制、收下、提醒、删除在行上，这里不重复。
func (a *app) cpActs(c *ui.Context, k tokens, n store.Note) {
	ui.Row(c).Gap(2).AlignItems(ui.Center).Shrink(0).Children(func() {
		blur, blurTip := "eye-off", "模糊内容"
		if n.Blur {
			blur, blurTip = "eye", "取消模糊"
		}
		acts := []struct{ key, icon, act, tip string }{{blur, blur, blur, blurTip}}
		if a.aliasCount(n) > 0 {
			acts = append(acts, struct{ key, icon, act, tip string }{"venetian-mask", "venetian-mask", "venetian-mask", "恢复化名"})
		}
		if n.Kind == "link" {
			acts = append(acts, struct{ key, icon, act, tip string }{"external-link", "external-link", "external-link", "打开页面"})
		}
		if len(pasteOptions(n)) > 0 {
			acts = append(acts, struct{ key, icon, act, tip string }{"pasteas", "wand-sparkles", "pasteas", "粘贴为…"})
		}
		if n.Kind == "image" {
			acts = append(acts, struct{ key, icon, act, tip string }{"open", "maximize-2", "expand", "展开查看"})
		} else {
			acts = append(acts, struct{ key, icon, act, tip string }{"open", "maximize-2", "pencil", "展开编辑"})
		}
		for _, x := range acts {
			b := ghostIconButton(c, k, "cp-"+x.key, x.icon, tr(x.tip), 26, 14, false, true)
			if b.Clicked() {
				a.cpAct(n, x.act)
			}
		}
	})
}

// cpAct：速览里的动作。展开 / 打开页面先收起速览（焦点要交给详情窗或浏览器）；其余原地生效、速览跟着刷新。
func (a *app) cpAct(n store.Note, icon string) {
	switch icon {
	case "pencil", "expand", "external-link":
		a.closeClipPeek(icon, false)
	case "pasteas": // 弹层在主面板上：收起速览、焦点回面板
		a.openPasteAs(n)
		return
	}
	a.clipDo(n, icon)
	if a.cp.win != nil {
		a.cp.win.Invalidate()
	}
}

func init() {
	for k, v := range map[string]string{
		"已模糊": "Blurred", "第 %d 张": "Image %d", "展开编辑": "Open to edit", "展开查看": "Open to view", "打开页面": "Open page",
		"恢复化名": "Restore aliases", "模糊内容": "Blur content", "取消模糊": "Unblur",
	} {
		if _, ok := en[k]; !ok {
			en[k] = v
		}
	}
}
