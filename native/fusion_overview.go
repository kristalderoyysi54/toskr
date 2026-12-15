package main

import (
	"image"
	"slices"
	"sync/atomic"
	"time"

	"github.com/egoist/mygo"
	"github.com/egoist/mygo/ui"

	"github.com/toskr/native/internal/diag"
	"github.com/toskr/native/internal/macos"
)

// 仅在总览可见时保留画面。图按窗口而非应用或轨道序号分配。
type fuseOverview struct {
	cards         map[*fuseSlot]fuseOverviewCard
	capture, busy bool
	next          time.Time
	closed        atomic.Bool
	selecting     bool
	keyboard      bool // 本次选择来自键盘
	reduced       bool
	lastFrame     time.Time
	grid          float32
	out           float32 // 点开窗口收尾时总览整体淡出的进度
	glassLogged   atomic.Bool
	left          *fuseSlot
	origin        ui.Rect          // 选中预览的实际位置，含滚动和按下时的变换
	enter         fuseOverviewZoom // 缩入时仍允许交回首张图，不能当作正在切换窗口
	zoom          *fuseOverviewZoom
	drag          *fuseRailDrag
}

type fuseOverviewCard struct {
	thumb *ui.Bitmap
	title string
}

var fuseOverviewImage = macos.WindowOverview

func (a *app) fuseToggleOverview(f *fusion) {
	if a.fuse != f {
		return
	}
	if f.overview != nil {
		if f.overview.zoom != nil {
			a.fuseYieldMoveKey(f)
		}
		f.closeOverview()
		return
	}
	if a.fuseOverviewBlocked(f) {
		return
	}
	a.fuseSetOpen(false)
	f.tools.revision.Add(1)
	f.cancelScope()
	f.closePreview()
	f.hoverN = 0
	f.overviewReturn, f.overviewFade = false, time.Time{}
	f.overview = &fuseOverview{cards: make(map[*fuseSlot]fuseOverviewCard)}
	f.overview.enter = fuseOverviewZoom{slot: f.cur, begin: 1, position: 1}
	f.previewRegion()
	if f.win != nil {
		f.win.Focus()
	}
	a.fuseOverviewTick(f)
	diag.Push("融合: 打开窗口总览，窗口 %d，录屏授权=%t", len(f.slots), f.overview.capture)
}

func (f *fusion) closeOverview() {
	if v := f.overview; v != nil {
		v.closed.Store(true)
		clear(v.cards)
		f.overview = nil
		f.overviewReturn = true
		if v.reduced {
			f.overviewFade = v.lastFrame
		}
		if f.done.Load() {
			return
		}
		f.previewRegion()
		f.yieldFrameKey()
		diag.Push("融合: 收起窗口总览")
	}
}

// 总览或分隔线使用过外框的键盘焦点，操作结束后还给真实应用（外框不藏，见 handBackKey）。
// Toskr 自己在前台时直接走原做法（外框、底板、侧栏一起藏一下再显示）。
// 150ms 后键盘若仍在外框，或落到了交还前没拿键盘的侧栏（又开了总览、介绍或按着鼠标的不算），
// 记一笔并退回原做法；交还成功也记一行，实机两行对照看做法是否生效。
func (f *fusion) yieldFrameKey() {
	if f.win == nil || !f.win.IsFocused() {
		return
	}
	panelWas := f.panelKey != nil && f.panelKey()
	if !handBackKey() {
		diag.Push("融合: Toskr 在前台，外框交还键盘改为藏一下再显示")
		f.hideBack()
		return
	}
	w := f.win
	time.AfterFunc(150*time.Millisecond, func() {
		mygo.RunOnMain(func() {
			if f.done.Load() || f.win != w || f.overview != nil || f.tourShown() || fuseMouseDown() {
				return
			}
			frame := w.IsFocused()
			panel := f.panelKey != nil && f.panelKey()
			if !frame && (panelWas || !panel) {
				if !panel {
					diag.Push("融合: 外框交还键盘，外框不藏")
				}
				return
			}
			diag.Push("融合: 外框交还键盘 150ms 后键盘仍在%s，改为藏一下再显示", map[bool]string{true: "外框", false: "侧栏"}[frame])
			f.hideBack()
		})
	})
}

// hideBack：原做法交还键盘（整圈会消失一帧），只在取消激活用不了或没生效时用。
func (f *fusion) hideBack() {
	if f.yieldAll != nil {
		f.yieldAll()
		return
	}
	f.win.Hide()
	f.win.ShowInactive()
	f.z = 0
}

// 开始采集和交回画面时都确认权限，撤权后不保留上一帧。
func (f *fusion) overviewAllowed() bool {
	v := f.overview
	if allowed := fuseCanCapture(); allowed != v.capture {
		v.capture = allowed
		if !allowed {
			clear(v.cards)
		}
		if f.win != nil {
			f.win.Invalidate()
		}
	}
	return v.capture
}

// 复用监督循环限频，整轮串行取图，上一轮没结束时不排队。
func (a *app) fuseOverviewTick(f *fusion) {
	v := f.overview
	now := fuseNow()
	if v.zoom != nil {
		if v.capture {
			f.overviewAllowed()
		}
		return
	}
	if v.busy || now.Before(v.next) || f.resize != nil {
		return
	}
	v.next = now.Add(time.Second)
	if !f.overviewAllowed() {
		return
	}
	type frame struct {
		slot  *fuseSlot
		id    uint32
		pid   int32
		img   *image.NRGBA
		title string
	}
	first := v.enter.slot
	frames := make([]frame, 0, len(f.slots))
	for _, s := range f.slots {
		if s.away {
			delete(v.cards, s)
			continue
		}
		frames = append(frames, frame{slot: s, id: s.ID, pid: s.PID})
		if s == first {
			i := len(frames) - 1
			frames[0], frames[i] = frames[i], frames[0]
		}
	}
	publish := func(batch []frame, last bool) {
		a.onMain(func() {
			if a.fuse != f || f.overview != v {
				return
			}
			v.busy = !last
			if !f.overviewAllowed() || v.zoom != nil {
				return
			}
			for _, w := range batch {
				s := w.slot
				if s.ID != w.id || s.PID != w.pid || s.away || !slices.Contains(f.slots, s) {
					continue
				}
				card := v.cards[s]
				card.title = w.title
				switch {
				case w.img == nil:
					card.thumb = nil
				case card.thumb == nil:
					card.thumb = ui.NewBitmap(w.img)
				default:
					card.thumb.Update(w.img)
				}
				v.cards[s] = card
			}
			if f.win != nil {
				f.win.Invalidate()
			}
		})
	}
	v.busy = true
	fuseAsync(func() {
		// 外框刚取得焦点时立刻向窗口服务器查图，连续打开曾阻塞约半秒。
		// 仅首轮在后台让出一帧，列表可同时布局。
		if first != nil {
			fuseSleep(time.Second / 60)
		}
		rest := frames
		for i, w := range frames {
			if v.closed.Load() {
				return
			}
			frames[i].img, frames[i].title = fuseOverviewImage(w.id, w.pid)
			// 当前窗口可以先开始缩入，不必等后台窗口逐个取完。
			if i == 0 && w.slot == first && len(frames) > 1 {
				publish(frames[:1], false)
				rest = frames[1:]
			}
		}
		publish(rest, true)
	})
}
