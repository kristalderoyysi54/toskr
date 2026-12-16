package main

import (
	"image"
	"time"

	"github.com/egoist/mygo/ui"

	"github.com/toskr/native/internal/diag"
	"github.com/toskr/native/internal/macos"
)

// 总览缩放动画两端（打开时的第一帧、点开窗口的最后一帧）画面铺满窗口原位，卡片大小的图在那里要放大四倍多。
// 缩放的那扇窗口另取一张原生分辨率的图和它的一半（用户 2026-12-15：总览画面模糊），
// 动画每帧按显示的像素挑最小的一张够用的，不放大，也不在界面线程缩图。
var fuseOverviewZoomShot = macos.WindowZoom

type fuseZoomShot struct {
	levels  []*ui.Bitmap // 从大到小
	perPt   float32      // 最大那张每 pt 几个像素（窗口所在屏的倍率）
	pending bool         // 正在取：打开动画最多等它到首卡的同一个 100ms 上限
}

// zoomShotWanted：要不要给 s 取放大用图（还没有、没在取）。打开总览时由 fuseOverviewTick 在首张卡片之后取，
// 点开窗口时由缩放图层第一帧发起。
func (v *fuseOverview) zoomShotWanted(s *fuseSlot) bool {
	if !v.capture || v.reduced || reduceMotionPref || s == nil || s.away { // 没有缩放动画就不用
		return false
	}
	_, have := v.shots[s]
	return !have
}

// zoomShotPending：记下正在取，免得每帧重复发起。
func (v *fuseOverview) zoomShotPending(s *fuseSlot) {
	if v.shots == nil {
		v.shots = make(map[*fuseSlot]fuseZoomShot)
	}
	v.shots[s] = fuseZoomShot{pending: true}
}

// fuseZoomShotGrab：在后台取 s（窗口 id）的放大用图，回到界面线程换上；没取到也落下记录，不再重取。
func (a *app) fuseZoomShotGrab(f *fusion, v *fuseOverview, s *fuseSlot, id uint32, pid int32) (levels []*image.RGBA, ms int64) {
	start := time.Now()
	levels, perPt := fuseOverviewZoomShot(id, pid)
	ms = time.Since(start).Milliseconds()
	a.onMain(func() {
		if _, ok := v.shots[s]; !ok || a.fuse != f || f.overview != v || s.ID != id {
			return // 已经用完清掉了，或换了窗口
		}
		shot := fuseZoomShot{perPt: float32(perPt)}
		for _, im := range levels {
			shot.levels = append(shot.levels, ui.NewBitmap(im))
		}
		v.shots[s] = shot
		if f.win != nil {
			f.win.Invalidate()
		}
	})
	return levels, ms
}

// fuseZoomShotAsync：点开窗口、缩放开始时给 s 取放大用图，到了就换上（之前先用卡片的图）。
func (a *app) fuseZoomShotAsync(f *fusion, v *fuseOverview, s *fuseSlot) {
	if f.overview != v || !v.zoomShotWanted(s) {
		return
	}
	v.zoomShotPending(s)
	id, pid := s.ID, s.PID
	fuseAsync(func() {
		levels, ms := a.fuseZoomShotGrab(f, v, s, id, pid)
		diag.Push("融合: 总览放大用图 %s %dms", zoomShotSize(levels), ms)
	})
}

// zoomBitmap：缩放途中画面显示 shown pt 宽时用哪张——卡片的图够用就用它，
// 否则从小到大挑第一张不少于显示像素的（都不够用最大的）。
func (v *fuseOverview) zoomBitmap(s *fuseSlot, tile *ui.Bitmap, shown float32) *ui.Bitmap {
	z := v.shots[s]
	need := shown * z.perPt * .95 // 差几个像素不值得换大图
	if w, _ := tile.Size(); len(z.levels) == 0 || float32(w) >= need {
		return tile
	}
	for i := len(z.levels) - 1; i > 0; i-- {
		if w, _ := z.levels[i].Size(); float32(w) >= need {
			return z.levels[i]
		}
	}
	return z.levels[0]
}

func zoomShotSize(levels []*image.RGBA) string {
	if len(levels) == 0 {
		return "无图"
	}
	return itoa(levels[0].Rect.Dx()) + "×" + itoa(levels[0].Rect.Dy()) + "px"
}
