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
	cards                map[*fuseSlot]fuseOverviewCard
	capture, busy        bool
	shown                float32   // 上一帧面板的不透明度：收起时从这里淡出
	shut                 time.Time // 收起后淡出的起点（画第一帧淡出时记）
	next                 time.Time
	closed               atomic.Bool
	selecting            bool
	keyboard             bool // 本次选择来自键盘
	reduced              bool
	lastFrame            time.Time
	grid                 float32
	out                  float32 // 点开窗口收尾时总览整体淡出的进度
	glassLogged          atomic.Bool
	picks                []*fuseSlot      // 选横排的窗口，从左到右（最多 fuseSplitMax 扇）
	plan                 *fuseSplit       // 待确认的横排顺序与比例
	planStage, planWidth float64          // 外框内舞台宽和预计可分配宽度
	origin               ui.Rect          // 选中预览的实际位置，含滚动和按下时的变换
	enter                fuseOverviewZoom // 缩入时仍允许交回首张图，不能当作正在切换窗口
	zoom                 *fuseOverviewZoom
	drag                 *fuseRailDrag
	shots                map[*fuseSlot]fuseZoomShot // 缩放动画用的大图（fusion_overview_sharp.go），打开动画走完就放掉
}

type fuseOverviewCard struct {
	thumb *ui.Bitmap
	title string
}

// fuseOverviewShot：按画面在卡片里显示的大小（pt）取图，像素按窗口所在屏的倍率算。
var fuseOverviewShot = macos.WindowOverview

// fuseOverviewImage：测试用来换掉画面来源（不看尺寸），nil 时走 fuseOverviewShot。
var fuseOverviewImage func(id uint32, pid int32) (*image.NRGBA, string)

// overviewGrab：按总览卡片的大小取一扇窗口的画面（测试里换成 fuseOverviewImage）。
func (f *fusion) overviewGrab() func(id uint32, pid int32) (*image.NRGBA, string) {
	if fuseOverviewImage != nil {
		return fuseOverviewImage
	}
	pw, ph := f.overviewPicture()
	return func(id uint32, pid int32) (*image.NRGBA, string) { return fuseOverviewShot(id, pid, pw, ph) }
}

// overviewPicture：总览卡片里画面的大小（pt），与 fuseOverviewView 同一套网格：
// 卡片四周留白 4 + 描边 2，画面再内缩 1（fuseOverviewImageView 的 inner）。
func (f *fusion) overviewPicture() (w, h float64) {
	r := fuseStage(f.frame.Width, f.frame.Height)
	n := len(f.slots)
	if n < fuseMaxSlots {
		n++
	}
	_, cw, ch, _ := fuseOverviewGrid(float32(r.Width), float32(r.Height), n)
	return float64(cw - 14), float64(ch - 14)
}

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
	a.fuseCardClose("打开总览")
	a.fuseSetOpen(false)
	f.tools.revision.Add(1)
	f.cancelScope()
	f.closePreview()
	f.hoverN = 0
	f.overviewReturn, f.overviewFade = false, time.Time{}
	f.dropOverviewGhost()
	f.overview = &fuseOverview{cards: make(map[*fuseSlot]fuseOverviewCard)}
	f.overview.enter = fuseOverviewZoom{slot: f.cur, begin: 1, position: 1}
	f.previewRegion()
	if f.win != nil {
		f.win.Focus()
	}
	a.watchStalls(time.Second)
	a.fuseOverviewTick(f)
	diag.Push("融合: 打开窗口总览，窗口 %d，录屏授权=%t", len(f.slots), f.overview.capture)
}

// fuseArrangeFrom：左栏右键「横排…」——打开总览直接进入选横排，右键的那扇先选作第 1 扇（不在本桌面的不预选）。
func (a *app) fuseArrangeFrom(f *fusion, s *fuseSlot) {
	if a.fuse != f || f.split != nil || len(f.slots) < 2 || !slices.Contains(f.slots, s) {
		return
	}
	if f.overview == nil {
		a.fuseToggleOverview(f)
	}
	v := f.overview
	if v == nil { // 这时打不开总览（拖动中、外框在动……）
		return
	}
	v.selecting, v.picks = true, nil
	if !s.away && f.host.OnScreen(s.ID) {
		v.picks = []*fuseSlot{s}
	}
	diag.Push("融合: 左栏右键横排，从窗口 %d 开始选（预选=%t）", s.ID, len(v.picks) == 1)
	a.fuseRepaint()
}

func (f *fusion) closeOverview() {
	if v := f.overview; v != nil {
		v.closed.Store(true)
		f.overview = nil
		f.overviewReturn, f.overviewShut = true, fuseNow()
		f.dropOverviewGhost()
		if v.reduced {
			f.overviewFade = v.lastFrame
		}
		// 不再一下子消失（用户 2026-12-15）：先关系统玻璃换实色底，整块淡出后撤掉（fuseOverviewView）。
		// 系统玻璃不跟元素透明度，突然撤掉时偶尔会留在屏上；减弱动态走实色底板淡出；已经淡没了（点开窗口收尾）不再画
		if f.done.Load() || v.reduced || v.shown <= 0 {
			clear(v.cards)
		} else {
			v.shut, f.overviewGhost = v.lastFrame, v // 从最后画的那一帧算起：收起后外框一直没画（藏着、截图中），再画时已淡完，不会冒出旧总览
		}
		if f.done.Load() {
			return
		}
		f.previewRegion()
		f.yieldFrameKey()
		diag.Push("融合: 收起窗口总览")
	}
}

// dropOverviewGhost：撤掉还在淡出的总览（淡完了，或又打开了一个）。
func (f *fusion) dropOverviewGhost() {
	if g := f.overviewGhost; g != nil {
		clear(g.cards)
		f.overviewGhost = nil
	}
}

// overviewShown：画面上的总览——开着的那个，或刚收起、还在淡出的那个。
func (f *fusion) overviewShown() *fuseOverview {
	if f.overview != nil {
		return f.overview
	}
	return f.overviewGhost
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

// fuseAllowCapture：总览左上「开启预览」——请求屏幕录制授权，系统没弹框（之前拒过）就打开设置的屏幕录制页（同设置 › 权限）。测试里换掉。
var fuseAllowCapture = func() {
	if !macos.RequestScreenCapture() {
		openPrivacy("Privacy_ScreenCapture")
	}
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
	if v.enter.slot == nil {
		v.shots = nil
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
		img   *image.RGBA // 在后台换成预乘：界面线程直接引用，不再逐像素转换（6 张约 5.6ms，正赶上展开动画）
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
				if w.img != nil {
					a.shadeFrost(s, w.img)
				}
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
	pw, ph := f.overviewPicture()
	grab := f.overviewGrab()
	zoomFirst := v.zoomShotWanted(first) // 打开动画从铺满舞台开始：首张卡片之后取放大用图，动画开始前最多等它 100ms
	if zoomFirst {
		v.zoomShotPending(first)
	}
	v.busy = true
	fuseAsync(func() {
		// 外框刚取得焦点时立刻向窗口服务器查图，连续打开曾阻塞约半秒。
		// 仅首轮在后台让出一帧，列表可同时布局。
		if first != nil {
			fuseSleep(time.Second / 60)
		}
		start := time.Now()
		var firstMs, zoomMs int64
		zoomPx := "未取"
		rest := frames
		for i, w := range frames {
			if v.closed.Load() {
				return
			}
			var img *image.NRGBA
			img, frames[i].title = grab(w.id, w.pid)
			frames[i].img = fusePremul(img)
			if i == 0 {
				firstMs = time.Since(start).Milliseconds()
			}
			// 当前窗口可以先开始缩入，不必等后台窗口逐个取完。
			if i == 0 && w.slot == first {
				publish(frames[:1], false)
				rest = frames[1:]
			}
			// 放大用图在首卡之后：取得慢只少些清晰，打开仍从窗口画面起步（不退成应用图标）
			if i == 0 && zoomFirst {
				var levels []*image.RGBA
				levels, zoomMs = a.fuseZoomShotGrab(f, v, w.slot, w.id, w.pid)
				zoomPx = zoomShotSize(levels)
			}
		}
		publish(rest, true)
		// 打开时记一行取图尺寸与耗时（只记尺寸，不记标题和画面），对照展开是否被取图拖慢
		if first != nil && len(frames) > 0 {
			px := "无图"
			if im := frames[0].img; im != nil {
				px = itoa(im.Rect.Dx()) + "×" + itoa(im.Rect.Dy()) + "px"
			}
			diag.Push("融合: 总览取图 %d 张 首张 %dms，放大用图 %s %dms，合计 %dms，画面 %.0f×%.0fpt，首张 %s",
				len(frames), firstMs, zoomPx, zoomMs, time.Since(start).Milliseconds(), pw, ph, px)
		}
	})
}
