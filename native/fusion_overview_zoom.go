package main

import (
	"time"

	"github.com/egoist/mygo/ui"

	"github.com/toskr/native/internal/diag"
)

const fuseOverviewFade = 150 * time.Millisecond

// 总览缩放的节奏（用户 2026-12-14：原 300ms 太快、结尾一刀切换，要顺滑，参考 ego lite 的多窗口查看——
// 只看了截图，没有测它的时长，以下按观感定）。曲线 easeZoom 起步柔、后段长滑行。
const (
	fuseOverviewZoomTime = 420 * time.Millisecond // 鼠标打开 / 点开窗口，按剩余距离折算
	fuseOverviewKeyTime  = 340 * time.Millisecond // 键盘
	fuseOverviewMinTime  = 150 * time.Millisecond
	fuseOverviewSettle   = 160 * time.Millisecond // 放大到位、真窗口已在最上面后，预览再淡出露出它
)

// position 为窗口占满舞台的比例。反向时从上一帧的位置和列表透明度继续。
type fuseOverviewZoom struct {
	slot            *fuseSlot
	from            ui.Rect
	peer            *fuseSlot // 从总览拖出并排时，另一张预览同步展开
	peerFrom        ui.Rect
	start, wait     time.Time
	keyboard        bool
	begin, position float32
	gridFrom        float32
	outgoing        float32
	settle          time.Time // 收尾淡出开始的时刻
	meter           fuseFrameMeter
}

// fuseFrameMeter：一段动画逐帧的间隔，播完写一行诊断日志，用来在真机上找掉帧
// （无头测试里的帧是推进出来的，量不到真实卡顿）。超过 25ms 的间隔在 60Hz 屏上至少丢了一帧。
type fuseFrameMeter struct {
	start, last time.Time
	frames      int
	worst       time.Duration
	slow        int
}

func (m *fuseFrameMeter) tick(now time.Time) {
	if m.frames > 0 {
		d := now.Sub(m.last)
		m.worst = max(m.worst, d)
		if d > 25*time.Millisecond {
			m.slow++
		}
	} else {
		m.start = now
	}
	m.last = now
	m.frames++
}

func (m *fuseFrameMeter) report(what string) {
	if m.frames > 1 {
		diag.Push("融合: %s %dms 帧 %d 最长间隔 %dms 超过 25ms %d 次", what, m.last.Sub(m.start).Milliseconds(), m.frames, m.worst.Milliseconds(), m.slow)
	}
	*m = fuseFrameMeter{}
}

func (v *fuseOverview) expanding(s *fuseSlot) bool {
	return v != nil && v.zoom != nil && v.zoom.slot == s
}

func (v *fuseOverview) reverse() {
	z := v.zoom
	v.enter = fuseOverviewZoom{slot: z.slot, from: z.from, peer: z.peer, begin: z.position, position: z.position, gridFrom: v.grid}
	v.zoom, v.out = nil, 0
}

func (z *fuseOverviewZoom) duration(opening bool) time.Duration {
	d := fuseOverviewZoomTime
	if z.keyboard {
		d = fuseOverviewKeyTime
	}
	distance := 1 - z.begin
	if opening {
		distance = z.begin
	}
	return max(fuseOverviewMinTime, time.Duration(float32(d)*distance))
}

// 列表先做布局。等待首图时保留真实窗口，超时后用应用图标。
func (v *fuseOverview) advance(c *ui.Context, f *fusion) (opaque, done bool) {
	now := c.Now()
	v.lastFrame, v.reduced = now, reduceMotion(c)
	opening := v.zoom == nil
	z := v.zoom
	if opening {
		z = &v.enter
	}
	if z.slot == nil || z.slot != f.cur || z.slot.away {
		z.slot, v.grid = nil, 1
		return true, !opening
	}
	if z.start.IsZero() {
		if _, ready := v.cards[z.slot]; opening && !v.reduced && v.capture && v.busy && !ready {
			if z.wait.IsZero() {
				z.wait = now
			}
			if now.Sub(z.wait) < 100*time.Millisecond {
				c.AnimationFrame()
				return false, false
			}
		}
		z.start = now
	}
	z.meter.tick(now)
	elapsed := now.Sub(z.start)
	d := z.duration(opening)
	if v.reduced {
		d = fuseOverviewFade
	}
	t := min(1, float32(elapsed)/float32(d))
	switch {
	case v.reduced:
		z.position, v.grid = 0, easeMInOut(t)
		if !opening {
			return false, true
		}
	case opening:
		z.position = z.begin * (1 - easeZoom(t))
		// 其余内容在位移过半后浮现。反向时保留已显示的部分。
		v.grid = z.gridFrom + (1-z.gridFrom)*easeMInOut(max(0, 2*easeZoom(t)-1))
	default:
		z.position = z.begin + (1-z.begin)*easeZoom(t)
		z.outgoing = 1 - easeMInOut(min(1, t/.30))
		v.grid = z.gridFrom * z.outgoing
		v.enter.position = v.enter.begin * (1 - easeZoom(t))
	}
	if t >= 1 {
		if opening {
			z.meter.report("总览展开")
			z.slot = nil
			return true, false
		}
		// 底板保持实色到真窗就位，慢窗口由原有的置前超时兜底。
		if f.want == nil || elapsed >= fuseWantGrace {
			// 真窗口到了最上面：预览淡出露出它，不再一帧切掉
			if z.settle.IsZero() {
				z.settle = now
			}
			s := min(1, float32(now.Sub(z.settle))/float32(fuseOverviewSettle))
			if v.out = easeMInOut(s); s >= 1 {
				z.meter.report("点开窗口")
				return false, true
			}
		}
	}
	c.AnimationFrame()
	return true, false
}

func (v *fuseOverview) tileAlpha(i int) float32 {
	z := &v.enter
	if z.slot == nil || v.zoom != nil || v.reduced || z.start.IsZero() || z.begin != 1 || z.gridFrom > 0 {
		return v.grid
	}
	// 三列一组，交错 24ms。同一行所有卡片在落位前出现。
	d := z.duration(true)
	delay := time.Duration(i%3) * 24 * time.Millisecond
	t := min(1, max(0, float32(v.lastFrame.Sub(z.start)-delay)/float32(d)))
	return easeMInOut(max(0, 2*easeZoom(t)-1))
}

// 占位框只参加列表布局。每个窗口只有一个绘图层，按窗口 ID 保持身份，
// 与滚动区同级，移动时才提到其他卡片上方。
type fuseOverviewPreview struct {
	slot              *fuseSlot
	box, icon, button ui.Element
	alpha             float32
}

func (a *app) fuseOverviewImageView(c *ui.Context, k tokens, f *fusion, item fuseOverviewPreview) {
	v, s := f.overview, item.slot
	thumb := v.cards[s].thumb
	if s.away {
		thumb = nil
	}
	var icon ui.ImageSource
	if thumb == nil {
		icon = a.appIcon(s.Bundle)
	}
	t, alpha := float32(0), item.alpha
	z := &v.enter
	if v.zoom != nil && (v.zoom.slot == s || v.zoom.peer == s) {
		z = v.zoom
	}
	moving := z.slot != nil && (z.slot == s || z.peer == s) && !v.reduced
	layer := ui.Box(c).Absolute().Left(0).Top(0).Fill().Key("overview-image-" + itoa(int(s.ID))).IgnoreInput(true).AccessHidden(true)
	if moving {
		t, alpha = z.position, 1
		if v.zoom == nil || v.zoom == z {
			layer.ZIndex(1)
			if z.peer != nil && z.slot == s {
				layer.ZIndex(2)
			}
		} else {
			alpha = v.zoom.outgoing
		}
	}
	layer.Opacity(alpha).Draw(func(p *ui.Painter, stage ui.Rect) {
		from := item.box.Bounds()
		if moving && v.zoom != nil {
			from = z.from
			if z.peer == s {
				from = z.peerFrom
			}
		}
		if from.W <= 0 && t < 1 {
			return
		}
		to := stage
		if pair := f.split; moving && pair != nil {
			for i, slot := range pair.slots {
				if slot == s {
					b := pair.frames[i]
					to = ui.Rect{X: stage.X + float32(b.X-f.stage.X), Y: stage.Y + float32(b.Y-f.stage.Y), W: float32(b.W), H: float32(b.H)}
				}
			}
		}
		at := func(a, b float32) float32 { return a + (b-a)*t }
		r := ui.Rect{X: at(from.X, to.X), Y: at(from.Y, to.Y), W: at(from.W, to.W), H: at(from.H, to.H)}
		rad := at(rr(10), fuseHoleRadius)
		// 部分滚出列表的预览只在离开卡片时解开顶部裁剪。
		clip := stage
		clip.Y += 52 * (1 - t)
		p.Clip(clip, 0, func() {
			if moving {
				bg := k.card
				bg.A = 255
				p.Fill(r, bg, rad)
			}
			inset := 1 - t
			inner := ui.Rect{X: r.X + inset, Y: r.Y + inset, W: r.W - 2*inset, H: r.H - 2*inset}
			p.Clip(inner, rad-inset, func() {
				if thumb != nil {
					if t == 0 {
						p.Image(thumb, inner, ui.Contain)
						return
					}
					w, h := thumb.Size()
					base := ui.Rect{W: float32(w), H: float32(h)}
					scale := min(inner.W/base.W, inner.H/base.H)
					x, y := r.X+(r.W-base.W*scale)/2, r.Y+(r.H-base.H*scale)/2
					if z.peer != nil {
						// 宽窗变成窄分屏时，保持比例并从左上角裁剪，标题栏随预览到达窗顶。
						start := min((from.W-2)/base.W, (from.H-2)/base.H)
						scale = at(start, max(to.W/base.W, to.H/base.H))
						x = at(from.X+(from.W-base.W*start)/2, to.X)
						y = at(from.Y+(from.H-base.H*start)/2, to.Y)
					}
					p.Transform(ui.Scaling(scale, scale).Then(ui.Translation(x, y)), 0, 0, func() { p.Image(thumb, base, ui.Contain) })
					return
				}
				b := item.icon.Bounds()
				size, end := float32(30), float32(50)
				if icon != nil {
					size, end = 38, 64
				}
				scale := at(1, end/size)
				x, y := at(b.X, to.X+(to.W-end)/2), at(b.Y, to.Y+(to.H-end)/2)
				base := ui.Rect{W: size, H: size}
				p.Transform(ui.Scaling(scale, scale).Then(ui.Translation(x, y)), 0, 0, func() {
					if icon != nil {
						p.Image(icon, base, ui.Contain)
					} else {
						p.Icon(lucideIcon("app-window"), base, k.muted)
					}
				})
			})
			p.Stroke(r, k.floatBorder.Alpha(inset), rad, inset)
		})
	})
}
