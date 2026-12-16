package main

import (
	"math"

	"github.com/egoist/mygo"

	"github.com/toskr/native/internal/diag"
	"github.com/toskr/native/internal/macos"
)

// 放满（fuseMaxSlots 个）之后落点全关了，拖窗口过来松手没有任何反应。
// 这里只认「拖着别的应用的窗口、在没放满时会收下它的落点上停住后松手」这一种，说明原因；不画落点，也不加入。
// 落点判定和没放满时是同一套（左栏 / 右侧 / 中央停稳）：外框差不多和屏幕一样大，
// 只看「光标在外框里」的话，放满之后随手挪一下别的窗口都会出这条提示。

type fuseFullDrag struct {
	down  bool
	snap  map[uint32]macos.Rect // 按下时别的窗口各在哪
	start mygo.Point            // 按下时的光标
	d     fuseDrag              // 被拖着的窗口和它停着的落点（只用判定用的那几项）
}

// dropFull：别的条件都能接拖入，只差放满了。
func (f *fusion) dropFull() bool {
	return len(f.slots) >= fuseMaxSlots && !f.shot && !f.moving() && f.resize == nil && f.park&fuseParkSpace == 0
}

// fuseDragged：按下之后哪个窗口被拖走了——大小没变、位置挪了 fuseDragMin 以上。自上而下，叠着的取上面那个。
func fuseDragged(stack []macos.StackWin, snap map[uint32]macos.Rect) (macos.StackWin, macos.Rect, bool) {
	for _, w := range stack {
		o, known := snap[w.ID]
		if known && math.Abs(w.Frame.W-o.W) <= 1 && math.Abs(w.Frame.H-o.H) <= 1 &&
			max(math.Abs(w.Frame.X-o.X), math.Abs(w.Frame.Y-o.Y)) >= fuseDragMin {
			return w, o, true
		}
	}
	return macos.StackWin{}, macos.Rect{}, false
}

// fuseFullTick：监督循环一拍（界面线程），在 fuseDragTick 里先于别的判断跑。
func (a *app) fuseFullTick() {
	t, f := &a.fullDrag, a.fuse
	if f == nil || !f.dropFull() || a.fuseDropBusy() {
		*t = fuseFullDrag{}
		return
	}
	d, pos, zone := &t.d, fuseCursor(), a.fusePanelHit()
	if !fuseMouseDown() {
		landed := d.id != 0 && d.side != fuseDropNone && a.fuseDropAt(zone, pos) == d.side
		if d.side == fuseDropCenter {
			landed = landed && d.ready && d.canDropCenter(pos)
		} else {
			landed = landed && d.hot >= fuseDropTicks
		}
		if landed {
			diag.Push("融合: 窗口 %d 拖到落点上松手，已经放满", d.id)
			a.showHUD("info", tr("融合里的窗口已经放满了"))
		}
		*t = fuseFullDrag{}
		return
	}
	if !t.down {
		*t = fuseFullDrag{down: true, snap: a.fuseDragSnap(a.fuseDragHost().Stack()), start: pos}
		return
	}
	if d.id == 0 {
		w, origin, ok := fuseDragged(f.host.Stack(), t.snap)
		if !ok {
			return
		}
		*d = fuseDrag{group: f, id: w.ID, pid: w.PID, origin: origin, start: t.start}
	}
	side := a.fuseDropAt(zone, pos)
	if side == fuseDropCenter && !d.canDropCenter(pos) {
		side = fuseDropNone
	}
	if side != d.side {
		d.side, d.hot, d.ready = side, 0, false
	}
	if side == fuseDropCenter {
		d.holdCenter(pos)
	}
	if side != fuseDropNone {
		d.hot++
	}
}
