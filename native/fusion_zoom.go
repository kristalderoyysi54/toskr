package main

import (
	"time"

	"github.com/egoist/mygo"

	"github.com/toskr/native/internal/diag"
)

// fuseFillSlack：外框离可用区域差这么多以内仍算铺满——应用按字符格取整、系统平铺留的边距。
// 要小于默认外框到屏幕边的两倍边距（2×fuseMargin），否则小屏上的默认外框也会被当成已最大化。
const fuseFillSlack = 24

// fuseFills：外框 r 基本铺满了可用区域 work。
func fuseFills(r, work mygo.Rectangle) bool {
	return fuseInside(r, work) && r.Width >= work.Width-fuseFillSlack && r.Height >= work.Height-fuseFillSlack
}

// fuseZoomBy：外框最大化 ⇄ 还原，各入口共用。双击外框的边 / 角或左栏、侧脊的留白时 work 按点下处的屏幕，
// 快捷键和融合选项菜单按外框所在的屏幕（fuseZoomFrame）。
func (a *app) fuseZoomBy(f *fusion, work mygo.Rectangle, via string) bool {
	want := f.zoomTarget(work)
	return a.fuseReframe(f, &fuseResize{work: work, want: want}, via+map[bool]string{true: "最大化", false: "还原"}[want == work])
}

// fuseReframe：外框整体换到 r.want——最大化 / 还原、铺到屏幕共用缩放那条路，窗口（并排时各扇）跟着摆进新舞台。
// 外框正在缩放 / 移动、当前窗口暂时不在、正在截图时不响应。界面线程。
func (a *app) fuseReframe(f *fusion, r *fuseResize, how string) bool {
	if a.fuse != f || f.resize != nil || f.cur.away || f.moving() || f.shot {
		diag.Push("融合: %s没有执行（外框或当前窗口正忙）", how)
		return false
	}
	r.edge, r.from, r.start, r.up = fuseZoom, fuseCursor(), f.frame, true
	f.resize = r
	f.mark.Store(nil)
	f.hoverN, f.awayAt = 0, time.Time{}
	a.fdrag = fuseDrag{}
	diag.Push("融合: %s", how)
	a.fuseResizeApply(f, r)
	return true
}

// frameWork：外框中心所在屏幕的可用区域。
func (f *fusion) frameWork() mygo.Rectangle {
	return fuseWorkArea(mygo.Point{X: f.frame.X + f.frame.Width/2, Y: f.frame.Y + f.frame.Height/2})
}

// fuseZoomFrame：快捷键、菜单——没有点下的位置，按外框所在的屏幕。
// fuseFrameFree：快捷键可能在别的手势中途按下：按着鼠标（拖窗口、拖左栏图标、拖外框）、窗口拖入中、走查 / 总览开着、
// 外框不在当前桌面或不在屏上时不动；菜单项同样过这一关。
func (a *app) fuseZoomFrame(via string) {
	if f := a.fuseFrameFree(via + "最大化 / 还原"); f != nil {
		a.fuseZoomBy(f, f.frameWork(), via)
	}
}

func (a *app) fuseFrameFree(how string) *fusion {
	f := a.fuse
	if f == nil {
		return nil
	}
	if fuseMouseDown() || a.fuseDropBusy() || f.tourShown() || f.overview != nil || f.park&(fuseParkSpace|fuseParkOff|fuseParkDrag) != 0 {
		diag.Push("融合: %s没有执行（手势进行中或外框不在当前桌面）", how)
		return nil
	}
	return f
}

// 铺到屏幕（融合选项菜单）：单个窗口时系统的贴半屏 / 填充会带着外框走（fuseSettle），并排时系统挪动的那扇会被放回原位，
// 外框只能靠这里或拖边铺到半边。
const (
	fuseTileLeft = iota
	fuseTileRight
	fuseTileCenter
)

var fuseTileNames = [...]string{"左半边", "右半边", "居中"}

// fuseTileRect：左半边、右半边（奇数宽多的一点给右边）、居中（可用区域的 80%，封顶同默认外框）。
func fuseTileRect(work mygo.Rectangle, tile int) mygo.Rectangle {
	half := work.Width / 2
	switch tile {
	case fuseTileLeft:
		return mygo.Rectangle{X: work.X, Y: work.Y, Width: half, Height: work.Height}
	case fuseTileRight:
		return mygo.Rectangle{X: work.X + half, Y: work.Y, Width: work.Width - half, Height: work.Height}
	}
	w, h := max(min(work.Width*4/5, fuseMaxW), fuseFloorW), max(min(work.Height*4/5, fuseMaxH), fuseFloorH)
	return mygo.Rectangle{X: work.X + (work.Width-w)/2, Y: work.Y + (work.Height-h)/2, Width: w, Height: h}
}

// fuseTiled：外框现在就在那一块（差 fuseFillSlack 以内：应用按字符格取整），菜单里给它打勾。
func fuseTiled(r, tile mygo.Rectangle) bool {
	near := func(a, b int) bool { return max(a-b, b-a) <= fuseFillSlack }
	return near(r.X, tile.X) && near(r.Y, tile.Y) && near(r.Width, tile.Width) && near(r.Height, tile.Height)
}

// fuseTileFrame：外框铺到它所在屏幕的那一块。铺右半边时应用不肯变窄就按右缘对齐（pinRight），不伸出屏幕。
func (a *app) fuseTileFrame(tile int) {
	how := "融合菜单铺到" + fuseTileNames[tile]
	if f := a.fuseFrameFree(how); f != nil {
		work := f.frameWork()
		a.fuseReframe(f, &fuseResize{work: work, want: fuseTileRect(work, tile), pinRight: tile == fuseTileRight}, how)
	}
}

// fuseZoomKey：「融合：最大化 / 还原」快捷键（只在融合开着时注册）。
func (a *app) fuseZoomKey() { a.fuseZoomFrame("快捷键") }

// restoreRect：外框算已最大化（就是最大化时的外框，或基本铺满）而且记着还原位置时，返回那个位置。
// 双击 / 快捷键 / 菜单的还原目标和存进上次组合的还原位置都按它，两边说法一致。
func (f *fusion) restoreRect(work mygo.Rectangle) (mygo.Rectangle, bool) {
	if (f.frame == f.zoomed || fuseFills(f.frame, work)) && f.unzoom.Width > 0 {
		return f.unzoom, true
	}
	return mygo.Rectangle{}, false
}

// fuseSavedUnzoom：上次组合记的还原位置 u 还能不能用——外框仍铺满它那块屏幕，u 不小于下限、不铺满、在同一块屏幕里。
// 换了显示器或分辨率后对不上就不用，双击按默认外框还原。
func fuseSavedUnzoom(frame, u mygo.Rectangle) mygo.Rectangle {
	work := fuseWorkArea(mygo.Point{X: frame.X + frame.Width/2, Y: frame.Y + frame.Height/2})
	if u.Width >= fuseFloorW && u.Height >= fuseFloorH && fuseFills(frame, work) && fuseInside(u, work) && !fuseFills(u, work) {
		return u
	}
	return mygo.Rectangle{}
}
