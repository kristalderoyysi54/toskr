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
// 快捷键和融合选项菜单按外框所在的屏幕（fuseZoomFrame）。外框正在缩放 / 移动、当前窗口暂时不在、正在截图时不响应。界面线程。
func (a *app) fuseZoomBy(f *fusion, work mygo.Rectangle, via string) bool {
	if a.fuse != f || f.resize != nil || f.cur.away || f.moving() || f.shot {
		diag.Push("融合: %s最大化 / 还原没有执行（外框或当前窗口正忙）", via)
		return false
	}
	want := f.zoomTarget(work)
	r := &fuseResize{edge: fuseZoom, from: fuseCursor(), start: f.frame, work: work, want: want, up: true}
	f.resize = r
	f.mark.Store(nil)
	f.hoverN, f.awayAt = 0, time.Time{}
	a.fdrag = fuseDrag{}
	diag.Push("融合: %s%s", via, map[bool]string{true: "最大化", false: "还原"}[want == work])
	a.fuseResizeApply(f, r)
	return true
}

// frameWork：外框中心所在屏幕的可用区域。
func (f *fusion) frameWork() mygo.Rectangle {
	return fuseWorkArea(mygo.Point{X: f.frame.X + f.frame.Width/2, Y: f.frame.Y + f.frame.Height/2})
}

// fuseZoomFrame：快捷键、菜单——没有点下的位置，按外框所在的屏幕。
// 快捷键可能在别的手势中途按下：按着鼠标（拖窗口、拖左栏图标、拖外框）、窗口拖入中、走查 / 总览开着、
// 外框不在当前桌面或不在屏上时不动。
func (a *app) fuseZoomFrame(via string) {
	f := a.fuse
	if f == nil {
		return
	}
	if fuseMouseDown() || a.fuseDropBusy() || f.tourShown() || f.overview != nil || f.park&(fuseParkSpace|fuseParkOff|fuseParkDrag) != 0 {
		diag.Push("融合: %s最大化 / 还原没有执行（手势进行中或外框不在当前桌面）", via)
		return
	}
	a.fuseZoomBy(f, f.frameWork(), via)
}

// fuseZoomKey：「融合：最大化 / 还原」快捷键（只在融合开着时注册）。
func (a *app) fuseZoomKey() { a.fuseZoomFrame("快捷键") }
