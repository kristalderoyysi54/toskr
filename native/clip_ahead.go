package main

import (
	"image"
	"slices"
	"time"

	"github.com/egoist/mygo/ui"
	"golang.org/x/image/draw"

	"github.com/toskr/native/internal/store"
)

// 剪贴列表滚动前先备好下一屏（用户 2026-12-19）。行第一次画要排版文字，带图的还要解密、解码、缩小，
// 都挤在滚到的那一帧里就卡：无头实测跳一屏 9ms，碰到一张 1600×1000 的图多 17–20ms。
// 文字：视口外已有的 600 余量之外，上下各再备一屏，每帧原位多画两行，只画一帧，排版结果留在 mygo 的缓存里。
// 图片：行和方格用小缩略图，后台一张张解，没解好先画占位。
const (
	clipAheadRows   = 2                      // 每帧最多多画几行：约 1.5ms，120Hz 一帧 8.3ms 放得下
	clipAheadFrames = 120                    // mygo 的排版缓存 240 帧没用到就丢，各窗口共用计数，留一半
	clipAheadGap    = 100 * time.Millisecond // 隔了这么久才画的一帧先只画看得见的
)

type clipAhead struct {
	look  clipLook
	drawn map[string]aheadMark // 各行上次画的时候
	frame int
	at    time.Time // 上一帧
	y     float32
	moved time.Time // 最近一次滚动
	vis   visWindow // 本来就画的范围
	far   visWindow // 提前备的范围
	left  int       // 这一帧还能多画几行
	more  bool      // 还有没备好的：接着出下一帧
}

// clipLook：排版跟着这些变，变了就全部重备。
type clipLook struct {
	query, view, layout string
	scale, w            float32
}

type aheadMark struct {
	frame int
	at    time.Time
}

func (h *clipAhead) begin(now time.Time, look clipLook, y, vh float32, vis visWindow) {
	if h.drawn == nil || h.look != look {
		h.look, h.drawn = look, map[string]aheadMark{}
	}
	h.frame++
	h.left, h.more = clipAheadRows, false
	if now.Sub(h.at) > clipAheadGap {
		h.left = 0
	}
	if y != h.y {
		h.moved = now
	}
	h.at, h.y = now, y
	h.vis, h.far = vis, visWindow{top: vis.top - vh, bottom: vis.bottom + vh}
}

// build：这一行这一帧要不要真的画。范围外的行，没备过或备得太久（排版可能已经丢了）才画。
// 停着不滚时只按帧数算：指针移动之类引起的几帧不用为它重备。
func (h *clipAhead) build(id string, y, height float32) bool {
	if !h.vis.has(y, height) {
		if !h.far.has(y, height) {
			return false
		}
		if m, ok := h.drawn[id]; ok && h.frame-m.frame <= clipAheadFrames && h.moved.Sub(m.at) <= pageWarmKeep {
			return false
		}
		if h.left == 0 {
			h.more = true
			return false
		}
		h.left--
	}
	h.drawn[id] = aheadMark{h.frame, h.at}
	return true
}

// 剪贴行、图片方格用的小缩略图：长边 300 像素（方格最宽约 146 DIP，2 倍屏 292），细长的图短边至少留 130。
// 此前用 600 宽的那份，一张近 1MB、手机截屏 2.7MB，图片视图一屏几十张就超过缓存限额，互相挤掉，
// 停着不动每一帧也在重新解码（无头实测每帧 0.7 秒）。
const (
	rowThumbPx    = 300
	rowThumbMin   = 130
	rowThumbBytes = rowThumbPx * rowThumbPx * 4
)

func rowThumbOf(src image.Image) *ui.Bitmap {
	b := src.Bounds()
	if b.Dx() == 0 || b.Dy() == 0 {
		return ui.NewBitmap(src)
	}
	src = scaledTo(src, thumbWidth(b)) // 先缩到 600 宽那一档：直接从大图缩到 300 会有锯齿
	b = src.Bounds()
	long, short := float64(max(b.Dx(), b.Dy())), float64(min(b.Dx(), b.Dy()))
	s := max(rowThumbPx/long, rowThumbMin/short)
	if s >= 1 {
		return ui.NewBitmap(src)
	}
	dst := image.NewRGBA(image.Rect(0, 0, max(1, int(float64(b.Dx())*s+0.5)), max(1, int(float64(b.Dy())*s+0.5))))
	draw.BiLinear.Scale(dst, dst.Bounds(), src, b, draw.Src, nil)
	return ui.NewBitmap(dst)
}

// thumbJob：要在后台解的一张缩略图。row = 小的那份；view = 看得见的地方在等它。
type thumbJob struct {
	name      string
	row, view bool
}

func (j thumbJob) key() string {
	if j.row {
		return j.name + "#row"
	}
	return j.name
}

const thumbJobsMax = 200 // 快速滚过一大段时，太早要的不解了；滚回去会重新要

// thumbAsync：后台解图。测试里换成当场跑（无头时没有界面线程可回）。
var thumbAsync = func(f func()) { go f() }

// rowThumb：小缩略图。还没有时排进后台并返回 nil（画占位），解好后重画。
func (a *app) rowThumb(name string) ui.ImageSource {
	a.thumbDrawn++
	j := thumbJob{name: name, row: true, view: a.rowInView}
	img, ok := a.thumbs.get(j.key())
	if !ok {
		a.queueThumb(j)
		img, _ = a.thumbs.get(j.key())
	}
	return img
}

// peekThumb：速览窗里的图。600 宽的那份还没有时先用行里的小图，后台解好再换上；两份都没有就当场解。
func (a *app) peekThumb(name string) ui.ImageSource {
	if _, ok := a.thumbs.get(name); !ok {
		if img, ok := a.thumbs.get(thumbJob{name: name, row: true}.key()); ok && img != nil {
			a.queueThumb(thumbJob{name: name, view: true})
			if big, ok := a.thumbs.get(name); ok {
				return big
			}
			return img
		}
	}
	return a.thumb(name)
}

func (a *app) queueThumb(j thumbJob) {
	if a.thumbNow == j.key() {
		return
	}
	a.thumbJobs = append(slices.DeleteFunc(a.thumbJobs, func(x thumbJob) bool { return x.key() == j.key() }), j)
	if n := len(a.thumbJobs) - thumbJobsMax; n > 0 {
		a.thumbJobs = slices.Delete(a.thumbJobs, 0, n)
	}
	a.nextThumb()
}

// nextThumb：一次解一张，看得见的先，其余后要的先。
func (a *app) nextThumb() {
	if a.thumbNow != "" || len(a.thumbJobs) == 0 {
		return
	}
	at := len(a.thumbJobs) - 1
	for i := at; i >= 0; i-- {
		if a.thumbJobs[i].view {
			at = i
			break
		}
	}
	j := a.thumbJobs[at]
	a.thumbJobs = slices.Delete(a.thumbJobs, at, at+1)
	a.thumbNow = j.key()
	st, scale := a.store, scaledThumb
	if j.row {
		scale = rowThumbOf
	}
	thumbAsync(func() {
		img := loadThumb(st, j.name, scale)
		a.onMain(func() {
			a.thumbNow = ""
			if _, ok := a.thumbs.get(j.key()); !ok {
				a.thumbs.put(j.key(), img)
			}
			if a.cp.win != nil && a.cp.id != "" { // 速览窗是另一扇窗，onMain 只重画面板
				a.cp.win.Invalidate()
			}
			a.nextThumb()
		})
	})
}

// loadThumb 读出一张图并缩小；读不出或解不开返回 nil。不碰界面状态，可在后台调。
func loadThumb(st *store.Store, name string, scale func(image.Image) *ui.Bitmap) ui.ImageSource {
	raw, err := st.LoadImage(name)
	if err != nil {
		return nil
	}
	src, err := decodePNG(raw)
	if err != nil {
		return nil
	}
	return scale(src)
}
