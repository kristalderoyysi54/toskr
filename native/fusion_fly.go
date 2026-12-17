package main

import (
	"image"
	"time"

	"github.com/egoist/mygo/ui"
)

// 笔记收回侧脊 / 放回舞台的动画（用户 2026-12-16）：
//   - 收回：笔记那一栏的图从舞台（拖着把手时从替身所在处）缩小、加速飞向侧脊上它那一格，钻进侧脊时淡掉；
//   - 放回：收回时留的小图从侧脊那一格长出来，减速落到舞台上它那一栏；真窗口摆好后图淡掉。
//
// 图画在外框视图里（外框比停靠的窗口高一层，盖得住）。侧脊是盖在外框上面的另一个窗口：飞行在侧脊那一端一半钻到侧脊下面，
// 对准侧脊上那一格（侧脊画格子时把它的纵向位置记进 fly.tabY）。没有图（没取到）时飞的是卡片色块加笔记图标。
// 无头测试、减弱动态时不飞（照旧同步藏窗、放回）。
const (
	fuseFlyOut  = 300 * time.Millisecond // 收回：飞进侧脊用的时间
	fuseFlyIn   = 320 * time.Millisecond // 放回：长到舞台上用的时间
	fuseFlyFade = 160 * time.Millisecond // 放回后真窗口摆好，图淡掉用的时间
	fuseFlyMax  = 3 * time.Second        // 放回迟迟没摆好也撤掉，不一直盖着
	fuseFlyTabH = 34                     // 侧脊那一端的高（pt）
)

type fuseFly struct {
	slot   *fuseSlot
	bmp    *ui.Bitmap
	stage  ui.Rect   // 舞台那一端（外框视图坐标）：收回的起点、放回的终点
	in     bool      // 放回舞台
	from   ui.Rect   // 原位松手：替身从这里落回舞台（back）
	back   bool      // 单独一扇的把手原位松手：替身落回去、淡掉
	tabY   float32   // 放回：开始时侧脊上那一格的中线离侧脊上沿多远（收回时按 slot.own.tabY 实时跟着，那一格会挪到暂存那一组）
	placed bool      // 放回：真窗口摆好了
	at     time.Time // 第一帧画出的时刻（视图的时钟）
	doneAt time.Time // 放回：摆好后第一帧的时刻
	until  time.Time // 放回：最晚撤掉的时刻（fuseNow 的时钟）
}

// fuseFlies：这次收回 / 放回要不要飞（无头测试没有外框窗口、减弱动态时不飞）。
func fuseFlies(f *fusion) bool { return fusePhotoLive(f) && !reduceMotionPref }

// fuseHalf：图缩一半（2×2 取平均），收回时留着给放回用：暂存最多 5 条，不留舞台大小的整张。
func fuseHalf(img *image.RGBA) *image.RGBA {
	b := img.Bounds()
	w, h := b.Dx()/2, b.Dy()/2
	if w < 1 || h < 1 {
		return img
	}
	out := image.NewRGBA(image.Rect(0, 0, w, h))
	for y := range h {
		for x := range w {
			i := img.PixOffset(b.Min.X+2*x, b.Min.Y+2*y)
			j := i + img.Stride
			o := out.PixOffset(x, y)
			for c := range 4 {
				sum := int(img.Pix[i+c]) + int(img.Pix[i+4+c]) + int(img.Pix[j+c]) + int(img.Pix[j+4+c])
				out.Pix[o+c] = uint8(sum / 4)
			}
		}
	}
	return out
}

func fuseLerpRect(a, b ui.Rect, t float32) ui.Rect {
	return ui.Rect{X: a.X + (b.X-a.X)*t, Y: a.Y + (b.Y-a.Y)*t, W: a.W + (b.W-a.W)*t, H: a.H + (b.H-a.H)*t}
}

// fuseFlyView：画飞着的那张图（外框视图，截图过渡之后）。
func (a *app) fuseFlyView(c *ui.Context, k tokens, f *fusion) {
	fl := f.fly
	if fl == nil {
		return
	}
	if reduceMotion(c) || fl.in && !fl.until.IsZero() && fuseNow().After(fl.until) {
		f.fly = nil
		return
	}
	now := c.Now()
	if fl.at.IsZero() {
		fl.at = now
	}
	dur := fuseFlyOut
	if fl.in || fl.back {
		dur = fuseFlyIn
	}
	t := min(float32(now.Sub(fl.at).Seconds()/dur.Seconds()), 1)
	// 侧脊那一端：高 fuseFlyTabH、宽按这一栏的比例，一半多钻到侧脊下面（侧脊在外框上面一层，钻进去的部分被它盖住）
	tabY := fl.tabY
	if !fl.in && fl.slot.own != nil {
		tabY = fl.slot.own.tabY
	}
	ty := float32(fusePad) + tabY
	if tabY <= 0 {
		ty = fl.stage.Y + fl.stage.H/2
	}
	h := float32(fuseFlyTabH)
	w := h * fl.stage.W / max(fl.stage.H, 1)
	tab := ui.Rect{X: float32(fuseSpineSlot(f.frame.Width, f.frame.Height).X) - w*.45, Y: ty - h/2, W: w, H: h}
	var r ui.Rect
	alpha, pa, plate := float32(1), float32(1), fl.in // plate（不透明度 pa）：放回时先在它那一栏铺一层底色，盖住正在让位的窗口和先到的真窗口，小图到位后一起淡掉（用户 2026-12-16 选 3）
	if fl.in || fl.back {
		e := 1 - (1-t)*(1-t)*(1-t) // 减速落下
		start := tab
		if fl.back {
			start = fl.from
		} else {
			alpha = min(1, .4+t*2)
		}
		r = fuseLerpRect(start, fl.stage, e)
		if t >= 1 && (fl.placed || fl.back) {
			if fl.doneAt.IsZero() {
				fl.doneAt = now
			}
			d := float32(now.Sub(fl.doneAt).Seconds() / fuseFlyFade.Seconds())
			if d >= 1 {
				f.fly = nil
				return
			}
			alpha, pa = 1-d, 1-d
		}
	} else {
		if t >= 1 {
			f.fly = nil
			if a.panel != nil { // 侧脊上那一格等着它到了再弹出来（fusion_stash.go）
				a.panel.Invalidate()
			}
			return
		}
		r = fuseLerpRect(fl.stage, tab, t*t) // 加速钻进去
		alpha = 1 - max(0, t-.55)/.45
	}
	radius := max(6, rr(12)*r.H/max(fl.stage.H, 1))
	bg, fill, bmp := ui.RGB(k.card.R, k.card.G, k.card.B), fuseShotFill(fl.slot, k), fl.bmp
	if plate {
		ui.Box(c).Absolute().Left(fl.stage.X).Top(fl.stage.Y).Size(fl.stage.W, fl.stage.H).Radius(fuseHoleRadius).
			Background(fill).Opacity(pa).IgnoreInput(true).AccessHidden(true).Key("fuse-fly-plate")
	}
	card := ui.Box(c).Absolute().Left(r.X).Top(r.Y).Size(r.W, r.H).Radius(radius).Opacity(alpha).
		Shadow(0, 14, 32, -10, k.floatShadowB).IgnoreInput(true).AccessHidden(true).Key("fuse-fly")
	card.Draw(func(p *ui.Painter, rc ui.Rect) {
		p.Clip(rc, radius, func() {
			if bmp == nil {
				p.Fill(rc, bg, radius)
				return
			}
			fusePaintShot(p, bmp, rc, fill)
		})
	})
	if bmp == nil {
		card.Center().Children(func() { licon(c, "file-text", min(28, r.H*.4), k.muted) })
	}
	c.AnimationFrame()
}
