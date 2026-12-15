package main

import (
	"cmp"
	"fmt"
	"math"
	"slices"

	"github.com/egoist/mygo"
	"github.com/egoist/mygo/ui"

	"github.com/toskr/native/internal/diag"
)

// 融合介绍：四步，每步把要说的那一块圈出来、其余压暗；卡片上只有标题和一排图示格。
// 第一次进融合时出，看完或点跳过才记为已看（中途退出融合，下次再出）；融合 ▾ 菜单和设置 › 上手课程里可以重看。
// 卡片出来时外框取键盘：→ / ⏎ 下一步，← 上一步，Esc 跳过。压暗那层不接鼠标，照样能点应用。

type fuseTour struct {
	step       int
	rect       mygo.Rectangle // 卡片在外框里的位置（量出来的）：这一块要接鼠标
	list, view ui.Rect        // 左栏图标列与它所在滚动区的位置（左栏自己量）
}

const (
	tourRail  = iota // 左栏：切换
	tourDrag         // 拖动：并排或移除
	tourSpine        // 右栏：Toskr 与监听
	tourExit         // 左下角：退出
	tourSteps
)

var fuseTourTitles = [tourSteps]string{"左栏切换窗口", "拖动：并排或移除", "右栏：Toskr 与监听", "退出：窗口回原位"}

func init() { // 介绍卡里用到、图标表里没有的 lucide 图标
	lucide["mouse-pointer-click"] = `<path d="M14 4.1 12 6"/><path d="m5.1 8-2.9-.8"/><path d="m6 12-1.9 2"/><path d="M7.2 2.2 8 5.1"/><path d="M9.037 9.69a.498.498 0 0 1 .653-.653l11 4.5a.5.5 0 0 1-.074.949l-4.349 1.041a1 1 0 0 0-.74.739l-1.04 4.35a.5.5 0 0 1-.95.074z"/>`
	lucide["columns-2"] = `<rect width="18" height="18" x="3" y="3" rx="2"/><path d="M12 3v18"/>`
	lucide["panel-right"] = `<rect width="18" height="18" x="3" y="3" rx="2"/><path d="M15 3v18"/>`
}

// fuseTourOff：融合的测试里关掉介绍（否则每个用例的外框上都多一张卡）。
var fuseTourOff bool

// tourBlocked：这些时候不出卡；已经出着的先藏起来，结束后接着出。
func (f *fusion) tourBlocked() bool {
	return f.overview != nil || f.shot || f.parked || f.moving() || f.resize != nil || f.open || f.railDrag != nil || f.tools.picking != nil
}

func (f *fusion) tourShown() bool { return f.tour != nil && !f.tourBlocked() }

// fuseTourTick：外框淡进来、手上没在拖之后看一次要不要出介绍。fuseTick 每拍调。
func (a *app) fuseTourTick(f *fusion) {
	if f.tour != nil || a.fuseTourFor == f || fuseTourOff || f.age < fuseFreshTicks || a.batch != nil || a.fdrag.id != 0 || f.tourBlocked() {
		return
	}
	a.fuseTourFor = f
	if a.store.Settings().FuseTourSeen {
		return
	}
	diag.Push("融合: 第一次进入，显示融合介绍")
	a.fuseTourStart(f)
}

// fuseTourReplay：融合 ▾ 菜单或设置里点「融合介绍」。
func (a *app) fuseTourReplay() {
	f := a.fuse
	if f == nil {
		return
	}
	if f.open {
		a.fuseSetOpen(false)
	}
	if f.overview != nil {
		f.closeOverview()
	}
	diag.Push("融合: 重看融合介绍")
	a.fuseTourStart(f)
}

func (a *app) fuseTourStart(f *fusion) {
	a.fuseTourFor = f
	f.tour = &fuseTour{}
	if f.win != nil {
		f.win.Focus() // 接 → / ← / Esc；点回应用就还给应用
	}
	f.previewRegion()
	a.fuseRepaint()
}

// fuseTourEnd：看完或跳过。这时才记为已看。
func (a *app) fuseTourEnd(f *fusion, how string) {
	f.tour = nil
	f.previewRegion()
	f.yieldFrameKey()
	a.fuseRepaint()
	if st := a.store.Settings(); !st.FuseTourSeen {
		st.FuseTourSeen = true
		if err := a.store.SetSettings(st); err != nil {
			diag.Push("融合: 记下融合介绍已看失败: %v", err)
		}
	}
	diag.Push("融合: 融合介绍%s", how)
}

// fuseTourTiles：每一步的图示格。右栏那一步照右栏眼下画的按钮来（没在监听时是「融合」），末格是快捷页里常驻的收件。
func (a *app) fuseTourTiles(f *fusion, step int) []vstep {
	switch step {
	case tourRail:
		return []vstep{vi("mouse-pointer-click", "点图标"), vk("⌘1–9", "直达"), vk("⌘0", "总览")}
	case tourDrag:
		first := vi("grip-vertical", "拖图标")
		if len(f.slots) < 2 {
			first = vi("plus", "加窗口")
		}
		return []vstep{first, vi("columns-2", "放上并排"), vi("arrow-up-right", "拖出移除")}
	case tourSpine:
		// 标签与右栏按钮同一套说法（英文「融合」在右栏叫 Tools）：先翻好，flowTiles 里的 tr 原样返回
		mid := vi("blend", trAs("融合", "Tools"))
		if watching, _ := a.fuseToolsBadge(); watching {
			mid = vi("focus", trAs("监听", "Live"))
		}
		return []vstep{vi("panel-right", trAs("完整", "Full")), mid, vi("inbox", trAs("收件", "Inbox"))}
	}
	return []vstep{vi("log-out", "退出"), vi("app-window", "回原位"), vi("undo-2", "可撤销")}
}

// fuseTourHoles：这一步圈出的地方（外框坐标）。keys 是量到的左下角退出按钮；dashed 是拖放目标，只描虚线不挖开。
func (f *fusion) fuseTourHoles(step int, w, h float32, keys ui.Rect) (holes []ui.Rect, dashed ui.Rect) {
	s := fuseStage(int(w), int(h))
	stage := ui.Rect{X: float32(s.X), Y: float32(s.Y), W: float32(s.Width), H: float32(s.Height)}
	rail := ui.Rect{X: 3, Y: stage.Y, W: fuseRailW - 6, H: keys.Y - 5 - stage.Y}
	if t := f.tour; t.list.H > 0 && t.view.H > 0 { // 收到图标那一截：图标列滚出去的部分按滚动区截掉
		bottom := min(t.list.Y+t.list.H, t.view.Y+t.view.H) + 4
		rail.H = max(min(bottom, rail.Y+rail.H)-rail.Y, fuseRailCell)
	}
	switch step {
	case tourRail:
		return []ui.Rect{rail}, ui.Rect{}
	case tourDrag:
		return []ui.Rect{rail}, ui.Rect{X: stage.X + 10, Y: stage.Y + 10, W: stage.W - 20, H: stage.H - 20}
	case tourSpine: // 整条右栏：右栏是压在槽位上的另一个窗口，圈框放在它外面 3 点才看得见
		slot := fuseSpineSlot(int(w), int(h))
		return []ui.Rect{{X: float32(slot.X) - 3, Y: float32(slot.Y) - 3, W: float32(slot.Width) + 6, H: float32(slot.Height) + 6}}, ui.Rect{}
	}
	return []ui.Rect{{X: keys.X - 3, Y: keys.Y - 3, W: keys.W + 6, H: keys.H + 6}}, ui.Rect{}
}

// fuseTourDim：压暗用的颜色（外框和右栏一起用）。
func fuseTourDim(k tokens) ui.Color {
	if k.dark {
		return ui.RGBA(0, 0, 0, .55)
	}
	return ui.RGBA(0, 0, 0, .4)
}

// fuseTourView：介绍卡和压暗（在外框的视图里调，画在最上面）。keys 是左下角退出按钮的位置。
func (a *app) fuseTourView(c *ui.Context, k tokens, f *fusion, keys ui.Rect) {
	t := f.tour
	if !f.tourShown() {
		return
	}
	if keys.W == 0 { // 按钮这一帧才第一次排出来，下一帧再画
		c.Invalidate()
		return
	}
	w, h := c.Size()
	holes, dashed := f.fuseTourHoles(t.step, w, h, keys)
	stage := fuseStage(int(w), int(h))
	accent := stok(c).primary
	last := t.step == tourSteps-1
	var next, back, skip bool
	ui.Overlay(c, func() {
		ui.Box(c).Absolute().Left(0).Top(0).Size(w, h).PassThrough().Draw(func(p *ui.Painter, r ui.Rect) {
			p.Clip(r, fuseCorner, func() {
				dimHoles(p, r, holes, 10, fuseTourDim(k))
			})
			for _, hole := range holes {
				p.Stroke(hole, accent, 10, 2)
			}
			if dashed.W > 0 {
				p.StrokeDashed(dashed, accent, fuseHoleRadius-10, 2)
			}
		})
		cw := min(float32(268), max(220, float32(stage.Width)-20))
		card := ui.Column(c).Absolute().Width(cw).Padding(12).Gap(10).Radius(rr(13)).
			Background(k.card).Border(1, k.floatBorder).Shadow(0, 8, 24, -4, k.floatShadowB).Shadow(0, 2, 6, 0, k.floatShadowA).
			Key("fuse-tour-" + itoa(t.step)).Label(tr(fuseTourTitles[t.step]))
		switch t.step { // 挨着它圈的那一处
		case tourRail, tourDrag:
			card.Left(fuseRailW + 10).Top(float32(stage.Y) + 10)
		case tourSpine:
			card.Right(w - float32(fuseSpineSlot(int(w), int(h)).X) + 12).Top(float32(stage.Y) + 10)
		default:
			card.Left(fuseRailW + 10).Bottom(h - keys.Y - keys.H)
		}
		card.Children(func() {
			ui.Row(c).FillWidth().Gap(8).AlignItems(ui.Center).Children(func() {
				text(c, tr(fuseTourTitles[t.step]), 13, 18, 600, k.fg).Grow(1).Basis(0).Wrap().MaxLines(2)
				text(c, fmt.Sprintf("%d / %d", t.step+1, tourSteps), 11, 16, 500, k.muted).FontFeatures("tnum").Shrink(0)
			})
			flowTiles(c, k, "fuse-tour", -1, a.fuseTourTiles(f, t.step)...)
			ui.Row(c).FillWidth().AlignItems(ui.Center).Children(func() {
				if !last {
					skip = linkButton(c, k, "fuse-tour-skip", tr("跳过"))
				}
				ui.Box(c).Grow(1)
				label := tr("下一步")
				if last {
					label = tr("开始用")
				}
				next = primaryButton(c, k, "fuse-tour-next", label)
			})
		})
		if r := card.Bounds(); r.W > 0 { // 外框只在登记过的区域接鼠标：把卡片这一块登记上
			at := mygo.Rectangle{X: int(r.X), Y: int(r.Y), Width: int(r.W) + 1, Height: int(r.H) + 1}
			if at != t.rect {
				t.rect = at
				f.previewRegion()
			}
		}
	})
	if !c.ShortcutRepeated() {
		next = next || c.Shortcut(0, ui.KeyRight) || c.Shortcut(0, ui.KeyEnter)
		back = c.Shortcut(0, ui.KeyLeft) && t.step > 0
		skip = skip || c.Shortcut(0, ui.KeyEscape)
	}
	switch {
	case skip:
		a.fuseTourEnd(f, "跳过")
	case next && last:
		a.fuseTourEnd(f, "看完")
	case next || back:
		if next {
			t.step++
		} else {
			t.step--
		}
		t.rect = mygo.Rectangle{}
		a.fuseRepaint()
	}
}

// fuseTourSpineScrim：右栏是另一个置顶窗口，外框的压暗盖不到它；介绍出着、不在讲右栏时右栏自己压暗。w、h 是右栏的视图尺寸。
func (a *app) fuseTourSpineScrim(c *ui.Context, k tokens, f *fusion, w, h float32) {
	if f.tourShown() && f.tour.step != tourSpine {
		ui.Box(c).Absolute().Left(0).Top(0).Size(w, h).Background(fuseTourDim(k)).PassThrough().Key("fuse-tour-scrim")
	}
}

// dimHoles：bounds 里除 holes 之外铺上 col（holes 互不重叠，四角按 radius 留圆角）。
// 同 dimOutside 不用整块路径挖洞：按各洞的上下沿切成横条，每条里跳过跨着它的洞，洞对齐设备像素。
func dimHoles(p *ui.Painter, bounds ui.Rect, holes []ui.Rect, radius float32, col ui.Color) {
	s := p.Scale()
	snap := func(v float32) float32 { return float32(math.Round(float64(v*s))) / s }
	snapped := make([]ui.Rect, 0, len(holes))
	ys := []float32{bounds.Y, bounds.Y + bounds.H}
	for _, hole := range holes {
		x0, y0, x1, y1 := snap(hole.X), snap(hole.Y), snap(hole.X+hole.W), snap(hole.Y+hole.H)
		if x1 <= x0 || y1 <= y0 {
			continue
		}
		snapped = append(snapped, ui.Rect{X: x0, Y: y0, W: x1 - x0, H: y1 - y0})
		ys = append(ys, y0, y1)
	}
	slices.Sort(ys)
	ys = slices.Compact(ys)
	right := bounds.X + bounds.W
	for i := 0; i+1 < len(ys); i++ {
		y0, y1 := max(ys[i], bounds.Y), min(ys[i+1], bounds.Y+bounds.H)
		if y1 <= y0 {
			continue
		}
		var cuts []ui.Rect
		for _, hole := range snapped {
			if hole.Y < y1 && hole.Y+hole.H > y0 {
				cuts = append(cuts, hole)
			}
		}
		slices.SortFunc(cuts, func(a, b ui.Rect) int { return cmp.Compare(a.X, b.X) })
		x := bounds.X
		for _, cut := range cuts {
			if cut.X > x {
				p.Fill(ui.Rect{X: x, Y: y0, W: cut.X - x, H: y1 - y0}, col, 0)
			}
			x = max(x, cut.X+cut.W)
		}
		if right > x {
			p.Fill(ui.Rect{X: x, Y: y0, W: right - x, H: y1 - y0}, col, 0)
		}
	}
	const k = 0.5523 // 与 dimOutside 同一条圆角曲线
	for _, hole := range snapped {
		r := min(radius, hole.W/2, hole.H/2)
		x0, y0, x1, y1 := hole.X, hole.Y, hole.X+hole.W, hole.Y+hole.H
		for _, q := range [4][4]float32{{x0, y0, 1, 1}, {x1, y0, -1, 1}, {x1, y1, -1, -1}, {x0, y1, 1, -1}} {
			cx, cy, dx, dy := q[0], q[1], q[2]*r, q[3]*r
			var corner ui.Path
			corner.MoveTo(cx, cy).LineTo(cx+dx, cy).CubeTo(cx+dx*(1-k), cy, cx, cy+dy*(1-k), cx, cy+dy).Close()
			p.FillPath(&corner, col)
		}
	}
}
