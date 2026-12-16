package main

import "github.com/egoist/mygo"

// 融合框的几何。外框是一个透明窗口：左缘一条图标轨，中间的舞台开洞让鼠标落到停靠的应用窗口上，
// 右缘留一条槽位给收成侧脊的主面板（主面板是另一个置顶窗口，压在槽位上）。
// 这里的矩形都是纯计算：舞台 / 槽位在外框内容区的坐标里（DIP，原点左上），其余是屏幕坐标。
const (
	fuseRailW   = 44   // 左缘图标轨
	fusePad     = 7    // 外框到舞台、侧脊的边距
	fuseSpineW  = 46   // 侧脊：主面板收起后的宽度
	fuseGap     = 7    // 舞台与侧脊之间
	fuseMargin  = 20   // 外框到屏幕可用区域的边距
	fuseMaxW    = 1680 // 外框封顶：超宽屏上不把应用拉到整屏宽
	fuseMaxH    = 1120
	fuseMinW    = 720 // 可用区域比这还小就不进融合
	fuseMinH    = 480
	fuseEdgeOut = 6 // 窗口外缘的缩放热区也算外框的（同系统的窗口缩放范围）
	fuseGrip    = 5 // 舞台左右留给内部应用的缩放热区
	fuseGripY   = 2 // 上下边距共 7 点，靠内 2 点穿透，靠外 5 点调整外框

	fuseFloorW = fuseRailW + fuseGap + fuseSpineW + fusePad + 240 // 外框跟着窗口缩小时的下限：轨道上的图标和按钮还放得下
	fuseFloorH = 2*fusePad + 220

	fuseCorner     = 16 // 外框窗口的圆角
	fuseHoleRadius = 26 // 舞台开洞的圆角：取系统窗口圆角里最大的一档，洞的四角都落在应用窗口的圆角之内，不透出后面的桌面
)

// fuseFrameRect：外框在屏幕上的位置——可用区域内缩一圈并封顶后居中。ok=false 表示屏幕放不下。
func fuseFrameRect(work mygo.Rectangle) (r mygo.Rectangle, ok bool) {
	w, h := min(work.Width-2*fuseMargin, fuseMaxW), min(work.Height-2*fuseMargin, fuseMaxH)
	if w < fuseMinW || h < fuseMinH {
		return mygo.Rectangle{}, false
	}
	return mygo.Rectangle{X: work.X + (work.Width-w)/2, Y: work.Y + (work.Height-h)/2, Width: w, Height: h}, true
}

// fuseStage：舞台（停靠窗口占的那块）在外框内容区里的位置，w×h 是内容区大小。焦点模式开着时让出侧栏那一条（fusion_focus.go）。
func fuseStage(w, h int) mygo.Rectangle {
	inset, left := fuseFocusInset()
	r := mygo.Rectangle{
		X: fuseRailW, Y: fusePad,
		Width:  max(w-fuseRailW-fuseGap-fuseSpineW-fusePad-inset, 0),
		Height: max(h-2*fusePad, 0),
	}
	if left {
		r.X += inset
	}
	return r
}

// fuseFocusSlot：焦点侧栏在外框内容区里的位置（没开焦点模式时为空）。在右：舞台与侧脊之间；在左：紧挨左栏。
func fuseFocusSlot(w, h int) mygo.Rectangle {
	inset, left := fuseFocusInset()
	if inset == 0 {
		return mygo.Rectangle{}
	}
	r := mygo.Rectangle{X: fuseRailW, Y: fusePad, Width: inset - fuseGap, Height: max(h-2*fusePad, 0)}
	if !left {
		r.X = max(w-fusePad-fuseSpineW-inset, 0)
	}
	return r
}

// fuseMinFrameW：外框宽度的下限，焦点侧栏另算（拖窄外框时舞台仍留得下 fuseFloorW 那么宽）。
func fuseMinFrameW() int {
	inset, _ := fuseFocusInset()
	return fuseFloorW + inset
}

// fuseSpineSlot：侧脊槽位在外框内容区里的位置。
func fuseSpineSlot(w, h int) mygo.Rectangle {
	return mygo.Rectangle{X: max(w-fusePad-fuseSpineW, 0), Y: fusePad, Width: fuseSpineW, Height: max(h-2*fusePad, 0)}
}

// fuseOnScreen：内容区里的矩形 r 换成屏幕坐标（content 是外框内容区在屏幕上的位置）。
func fuseOnScreen(content, r mygo.Rectangle) mygo.Rectangle {
	return mygo.Rectangle{X: content.X + r.X, Y: content.Y + r.Y, Width: r.Width, Height: r.Height}
}

// fusePanelRect：主面板窗口在屏幕上的位置。收起时正好盖住槽位；展开时右缘不动、向左长到 panelW，
// 浮在应用窗口上面（不挤占舞台），最宽不超出舞台左缘。
func fusePanelRect(content mygo.Rectangle, panelW int, expanded bool) mygo.Rectangle {
	slot := fuseOnScreen(content, fuseSpineSlot(content.Width, content.Height))
	if !expanded {
		return slot
	}
	stage := fuseOnScreen(content, fuseStage(content.Width, content.Height))
	w := max(min(panelW, slot.X+slot.Width-stage.X), slot.Width)
	return mygo.Rectangle{X: slot.X + slot.Width - w, Y: slot.Y, Width: w, Height: slot.Height}
}

// 侧脊槽位至少要有这么大一块落在某块屏上才显示。
const (
	fuseSpineMinW = 24
	fuseSpineMinH = 60
)

// fuseSpineShown：侧脊槽位 slot 有没有足够一块落在某块屏上。整个落在屏幕之外的窗口，系统会把它挪到最近的一块屏上
// （2026-12-12 实测：融合被拖出内建屏右缘后，侧脊被拉到上方那块屏上，和外框错开 192pt）——这时藏起，回到屏内再出现。
func fuseSpineShown(slot mygo.Rectangle, displays []mygo.Rectangle) bool {
	for _, d := range displays {
		w := min(slot.X+slot.Width, d.X+d.Width) - max(slot.X, d.X)
		h := min(slot.Y+slot.Height, d.Y+d.Height) - max(slot.Y, d.Y)
		if w >= fuseSpineMinW && h >= fuseSpineMinH {
			return true
		}
	}
	return false
}

// fuseClamp：把 r 平移进 in 里（大小不变；比 in 还大时对齐左上角）。
func fuseClamp(r, in mygo.Rectangle) mygo.Rectangle {
	r.X = max(min(r.X, in.X+in.Width-r.Width), in.X)
	r.Y = max(min(r.Y, in.Y+in.Height-r.Height), in.Y)
	return r
}

// fuseAround：外框窗口自己接鼠标的区域——舞台和它外面一圈以外的全部，从内容区左上角算起。
// bounds 是窗口在屏幕上的位置，content 是内容区的。舞台那块鼠标穿过去落到停靠的应用窗口上；外面那一圈也穿过去：
// 系统给窗口的缩放热区有一半在窗口边缘之外，外框接走的话只剩里面三四个点能拉（用户 2026-12-12 报右边缘拉不动）。
func fuseAround(bounds, content, stage mygo.Rectangle) []mygo.Rectangle {
	left, top := bounds.X-content.X-fuseEdgeOut, bounds.Y-content.Y-fuseEdgeOut
	right, bottom := left+bounds.Width+2*fuseEdgeOut, top+bounds.Height+2*fuseEdgeOut
	sx, sy := stage.X-fuseGrip, stage.Y-fuseGripY
	sr, sb := stage.X+stage.Width+fuseGrip, stage.Y+stage.Height+fuseGripY
	return []mygo.Rectangle{
		{X: left, Y: top, Width: right - left, Height: sy - top},
		{X: left, Y: sy, Width: sx - left, Height: sb - sy},
		{X: sr, Y: sy, Width: right - sr, Height: sb - sy},
		{X: left, Y: sb, Width: right - left, Height: bottom - sb},
	}
}

// fuseHug：正好围住窗口的外框——舞台就是窗口占的那块（x, y, w, h 是窗口在屏幕上的位置大小）。窗口比下限还小时外框停在下限。
// 与 fuseStage 互为逆运算：焦点侧栏的宽度两边都要算上。
func fuseHug(x, y, w, h int) mygo.Rectangle {
	inset, left := fuseFocusInset()
	r := mygo.Rectangle{
		X: x - fuseRailW, Y: y - fusePad,
		Width:  max(w+fuseRailW+fuseGap+fuseSpineW+fusePad+inset, fuseMinFrameW()),
		Height: max(h+2*fusePad, fuseFloorH),
	}
	if left {
		r.X -= inset
	}
	return r
}

// fuseInside：r 整个在 in 里面。
func fuseInside(r, in mygo.Rectangle) bool {
	return r.X >= in.X && r.Y >= in.Y && r.X+r.Width <= in.X+in.Width && r.Y+r.Height <= in.Y+in.Height
}

// fuseFit：窗口大到外框围不住（用户把它最大化、贴到屏幕半边、拉过了头）时外框占的地方——
// 窗口落在可用区域里的那部分，窗口自己退进舞台。那部分太小时按默认的外框给；屏幕放不下融合框时 ok=false。
func fuseFit(x, y, w, h int, work mygo.Rectangle) (mygo.Rectangle, bool) {
	x0, y0 := max(x, work.X), max(y, work.Y)
	x1, y1 := min(x+w, work.X+work.Width), min(y+h, work.Y+work.Height)
	if x1-x0 < fuseMinW || y1-y0 < fuseMinH {
		return fuseFrameRect(work)
	}
	return mygo.Rectangle{X: x0, Y: y0, Width: x1 - x0, Height: y1 - y0}, true
}
