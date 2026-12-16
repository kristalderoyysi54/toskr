package main

import (
	"image"
	"image/draw"
	"time"

	"github.com/egoist/mygo/ui"

	"github.com/toskr/native/internal/diag"
	"github.com/toskr/native/internal/macos"
)

// 截图过渡（用户 2026-12-15「12 处全做」第 12 条）：真窗口要等应用答复才到位，不能一帧一帧挪，先拿图在洞上过渡。
//   - 换窗口：取新窗口的图，在洞上从透明渐显、盖住旧窗口，再把真窗口叫到最上面；它到了，盖板和图一起撤（图和真窗口一样，看不出换）。
//   - 拖左栏图标开始并排：松手后接着画拖动时已取的两张图（铺一层实色底），从落点块挪到并排的位置，两扇摆好再淡掉。
//
// 只在用户这一下操作时取图，不定时取（读屏标记不常亮）；没有录屏授权、减弱动态、窗口不在舞台上时照旧用同色底板。
// 代价：换窗口每次取一张图，读屏标记亮一下；画面要等取图，晚 0.1–0.3 秒开始。
type fusePhoto struct {
	pics   []fusePhotoPic
	split  *fuseSplit // 并排开场：这次并排摆好（或没摆成）后撤
	stage  ui.Rect    // 并排开场时洞在外框视图里的位置（摆好后按窗口的屏幕位置换算回来）
	placed bool       // 并排两扇已摆好：图挪到位后撤
	solid  bool       // 接着拖动替身出现（替身已铺好实色底）：底不再渐显，免得两层底交替时透出下面的窗口
	shown  time.Time  // 第一帧画出的时刻、placed 后第一次画的时刻（按视图的时钟）
	ready  time.Time
}

type fusePhotoPic struct {
	slot     *fuseSlot
	bmp      *ui.Bitmap
	from, to ui.Rect // 外框视图里的位置：第一帧在 from，之后挪到 to
}

var (
	// fusePhotoGrab：取一扇窗口按 w×h pt 显示要的画面（像素按窗口所在屏的倍率）。测试换掉它。
	fusePhotoGrab = func(id uint32, pid int32, w, h float64) *image.NRGBA {
		img, _ := fuseOverviewShot(id, pid, w, h)
		return img
	}
	// fusePhotoLive：这个融合有没有真的外框窗口可画（无头测试里没有）。测试换掉它。
	fusePhotoLive = func(f *fusion) bool { return f.win != nil }
)

const (
	fusePhotoWait = 250 * time.Millisecond // 取图最多等这么久，过了改用同色底板
	fusePhotoGap  = 400 * time.Millisecond // 两次取图至少隔这么久：按住 ⌘数字 连切时不每下都取（读屏标记会常亮）
	fusePhotoLead = 150 * time.Millisecond // 新窗口的图渐显盖满旧窗口用的时间，之后才把真窗口叫上来
	fusePhotoHold = 260 * time.Millisecond // 并排摆好后图再挪这么久到位，之后淡掉露出真窗口
	fusePhotoMax  = 3 * time.Second        // 并排迟迟没回话也撤掉，不一直盖着
)

// photoFor：换到 s 要不要取图过渡（界面线程）。取的话记下时刻，挡住紧接着的下一次。
func (f *fusion) photoFor(s *fuseSlot) bool {
	if !fusePhotoLive(f) || reduceMotionPref || !fuseCanCapture() || s.away || f.overview != nil || fuseNow().Sub(f.photoAt) < fusePhotoGap {
		return false
	}
	f.photoAt = fuseNow()
	return true
}

// uncover：撤掉换窗口的盖板，跟着它的截图一起撤（并排开场的图另有时机）。
func (f *fusion) uncover() {
	f.cover = false
	if f.photo != nil && f.photo.split == nil {
		f.photo = nil
	}
}

// fusePhotoTake：在后台取图，最多等 fusePhotoWait（取图本身不能中途停，超时的那张丢掉）。
// 给出的是预乘图：ui.NewBitmap 直接用，不在界面线程再换算复制一份（舞台大小一张近 30MB）。
func fusePhotoTake(id uint32, pid int32, w, h float64) *image.RGBA {
	got := make(chan *image.RGBA, 1)
	go func() { got <- fusePremul(fusePhotoGrab(id, pid, w, h)) }()
	select {
	case img := <-got:
		return img
	case <-time.After(fusePhotoWait):
		return nil
	}
}

// fusePhotoSwitch：换窗口时取新窗口的图盖上洞（后台调）。取不到、窗口不在舞台上返回 false，由调用方改用同色底板。
func (a *app) fusePhotoSwitch(f *fusion, s *fuseSlot, h fuseHost, stage macos.Rect, current func() bool) bool {
	id, pid := s.ID, s.PID
	if r, ok := h.Bounds(id); !ok || !fuseNear(r, stage) {
		return false // 在别的桌面、全屏、还没摆到舞台上：图和它到了之后的样子对不上
	}
	start := time.Now()
	img := fusePhotoTake(id, pid, stage.W, stage.H)
	if img == nil || !current() {
		return false
	}
	took := time.Since(start).Milliseconds()
	a.onMain(func() {
		if a.fuse != f || !current() || f.want != s {
			return
		}
		hole := fuseStage(f.frame.Width, f.frame.Height)
		r := ui.Rect{X: float32(hole.X), Y: float32(hole.Y), W: float32(hole.Width), H: float32(hole.Height)}
		f.photo = &fusePhoto{pics: []fusePhotoPic{{slot: s, bmp: ui.NewBitmap(img), from: r, to: r}}}
		f.cover = true
		a.fuseRepaint()
		diag.Push("融合: 换窗口截图过渡，窗口 %d 取图 %dms %d×%dpx", id, took, img.Rect.Dx(), img.Rect.Dy())
	})
	fuseSleep(fusePhotoLead)
	return true
}

// fusePhotoSplit：拖左栏图标开始并排、松手后的过渡（界面线程）。用拖动时已取的图，没有图的那扇只铺底色。
// hint 是松手前各扇落点在外框视图里的位置（与 p.slots 同序，图从那里挪到并排的位置）。
func (a *app) fusePhotoSplit(f *fusion, p *fuseSplit, hint []ui.Rect, cards map[*fuseSlot]fuseOverviewCard) *fusePhoto {
	if !fusePhotoLive(f) || reduceMotionPref {
		return nil
	}
	hole := fuseStage(f.frame.Width, f.frame.Height)
	stage := ui.Rect{X: float32(hole.X), Y: float32(hole.Y), W: float32(hole.Width), H: float32(hole.Height)}
	ph := &fusePhoto{split: p, stage: stage}
	to := fuseSplitPlan(stage, p.shares)
	for i, s := range p.slots {
		pic := fusePhotoPic{slot: s, from: hint[i], to: to[i]}
		if card, ok := cards[s]; ok && card.thumb != nil {
			pic.bmp = card.thumb
		}
		ph.pics = append(ph.pics, pic)
	}
	return ph
}

// fuseSplitPlan：按 layout 的算法算各扇要去的位置（还没问应用；摆好后按实际接受的位置再挪一点）。
func fuseSplitPlan(stage ui.Rect, shares []float64) []ui.Rect {
	widths := fuseSplitWidths(float64(stage.W), shares)
	out := make([]ui.Rect, len(shares))
	x, end := stage.X, stage.X+stage.W
	for i := range out {
		w := float32(widths[i])
		if i == len(out)-1 {
			w = end - x
		}
		out[i] = ui.Rect{X: x, Y: stage.Y, W: max(w, 1), H: stage.H}
		x += w + fuseSplitGap
	}
	return out
}

// fusePhotoPlaced：并排摆好了（ok=false 是没摆成）。摆成就按实际位置再挪一点、过一会儿撤；没摆成马上撤。
func (a *app) fusePhotoPlaced(f *fusion, ph *fusePhoto) {
	if f.photo != ph {
		return
	}
	if f.split != ph.split {
		f.photo = nil
		a.fuseRepaint()
		return
	}
	for i := range ph.pics { // 应用可能有最小宽度，实际接受的位置和算的不一样
		fr := ph.split.frames[i]
		ph.pics[i].to = ui.Rect{X: ph.stage.X + float32(fr.X-f.stage.X), Y: ph.stage.Y + float32(fr.Y-f.stage.Y), W: float32(fr.W), H: float32(fr.H)}
	}
	ph.placed = true
	a.fuseRepaint()
}

// fusePhotoView：画截图过渡（外框视图里，盖在洞上）。外层每帧都在：撤掉时图照各自的 Exit 淡出。
func (a *app) fusePhotoView(c *ui.Context, k tokens, f *fusion) {
	ph := f.photo
	if ph != nil && ph.split == nil && !f.cover {
		f.photo, ph = nil, nil // 盖板撤了（新窗口到了 / 等不到了）：图一起撤
	}
	if ph != nil && ph.split != nil {
		now := c.Now()
		if ph.placed && ph.ready.IsZero() {
			ph.ready = now
		}
		switch {
		case ph.shown.IsZero():
			c.AnimationFrame()
		case !ph.ready.IsZero() && now.Sub(ph.ready) >= fusePhotoHold, now.Sub(ph.shown) >= fusePhotoMax:
			diag.Push("融合: 并排截图过渡撤掉，用时 %dms", now.Sub(ph.shown).Milliseconds())
			f.photo, ph = nil, nil
		default:
			c.AnimationFrame()
		}
	}
	w, h := c.Size()
	layer := ui.Box(c).Absolute().Left(0).Top(0).Size(w, h).IgnoreInput(true).AccessHidden(true).Key("fusion-photo")
	layer.Children(func() {
		if ph == nil {
			return
		}
		hole := fuseStage(int(w), int(h))
		stage := ui.Rect{X: float32(hole.X), Y: float32(hole.Y), W: float32(hole.Width), H: float32(hole.Height)}
		if ph.split != nil { // 两张图挪动时露出来的地方不能看到原来的窗口：铺一层实色
			tr := fuseOpacityTr(c)
			if ph.solid {
				tr.Enter = nil
			}
			ui.Box(c).Absolute().Left(stage.X).Top(stage.Y).Size(stage.W, stage.H).Radius(fuseHoleRadius).
				Background(ui.RGB(k.window.R, k.window.G, k.window.B)).Key("photo-plate").Transition(tr)
		}
		first := ph.shown.IsZero()
		if first {
			ph.shown = c.Now()
		}
		for i := range ph.pics {
			pic := ph.pics[i]
			el := ui.Box(c).Absolute().Left(0).Top(0).Size(w, h).Key("photo-" + itoa(int(pic.slot.ID))).Transition(fusePhotoTr(c, ph.split == nil))
			at := func(key string, from, to float32) float32 {
				if first || reduceMotion(c) {
					el.Jump(key, from)
					if reduceMotion(c) {
						el.Jump(key, to)
						return to
					}
					return from
				}
				return el.AnimateTo(key, to, springSnappy)
			}
			r := ui.Rect{X: at("x", pic.from.X, pic.to.X), Y: at("y", pic.from.Y, pic.to.Y), W: at("w", pic.from.W, pic.to.W), H: at("h", pic.from.H, pic.to.H)}
			bg := ui.RGB(k.card.R, k.card.G, k.card.B)
			el.Draw(func(p *ui.Painter, _ ui.Rect) {
				p.Clip(stage, fuseHoleRadius, func() {
					p.Clip(r, 10, func() {
						if pic.bmp == nil {
							p.Fill(r, bg, 10)
							return
						}
						fusePaintShot(p, pic.bmp, r, fuseShotFill(pic.slot, k))
					})
				})
			})
		}
	})
}

// fusePaintShot：一扇窗口的截图画进 r——按高度对齐、从左上角起（标题栏留在顶上）。r 比截图窄（宽窗变成半宽）裁掉右边；
// r 比截图宽（并排里的一扇离开、其余铺满）不放大，右边多出来的用 fill（这扇右缘的颜色）补上：
// 按宽铺满会把内容放大一倍（用户 2026-12-16：拖笔记去暂存时舞台里剩下那扇的内容被放大）。真窗口随后按新宽度重排。
func fusePaintShot(p *ui.Painter, bmp *ui.Bitmap, r ui.Rect, fill ui.Color) {
	bw, bh := bmp.Size()
	img, pad := fuseShotRects(bw, bh, r)
	if pad.W > 0 {
		p.Fill(pad, fill, 0)
	}
	if img.W > 0 {
		p.Image(bmp, img, ui.Contain)
	}
}

// fuseShotRects：bw×bh 的截图画进 r 时图占的地方和右边要补色的地方（不用补时 pad 宽为 0）。补色和图重叠 1 点，接缝不露底。
func fuseShotRects(bw, bh int, r ui.Rect) (img, pad ui.Rect) {
	if bw <= 0 || bh <= 0 {
		return
	}
	w := float32(bw) * r.H / float32(bh)
	img = ui.Rect{X: r.X, Y: r.Y, W: w, H: r.H}
	if w < r.W {
		pad = ui.Rect{X: r.X + w - 1, Y: r.Y, W: r.W - w + 1, H: r.H}
	}
	return
}

// fuseShotFill：截图右边补色——这扇窗口右缘中段的颜色（没取到色时按 Toskr 的浅 / 深底）。
func fuseShotFill(s *fuseSlot, k tokens) ui.Color {
	stops := fuseSlotTints(s, k).stops(fuseEdgeRight)
	c := stops[0].c
	for _, st := range stops {
		if st.at <= .5 {
			c = st.c
		}
	}
	return c
}

// fusePhotoTr：换窗口的图从透明渐显（盖住旧窗口），并排的图直接接着落点块出现；撤时都淡出。
func fusePhotoTr(c *ui.Context, fadeIn bool) ui.ElementTransition {
	if reduceMotion(c) {
		return ui.ElementTransition{Duration: -1}
	}
	t := ui.ElementTransition{Animation: &springSnappy, Shadows: true, Exit: &ui.Motion{Opacity: 0}, ExitDuration: 160 * time.Millisecond}
	if fadeIn {
		t.Enter = &ui.Motion{Opacity: 0}
	}
	return t
}

// fuseSplitHintBoxes：拖动时各块落点框在外框视图里的位置（同 fuseSplitDragHint：按并排的位置分开，四周内缩）。
func fuseSplitHintBoxes(stage ui.Rect, shares []float64) []ui.Rect {
	cols := fuseSplitPlan(stage, shares)
	for i, r := range cols {
		cols[i] = ui.Rect{X: r.X + 5, Y: r.Y + 7, W: max(r.W-10, 1), H: r.H - 14}
	}
	return cols
}

// fusePremul：把未预乘的图就地换成预乘，算法与 ui.NewBitmap 换算 NRGBA 时用的 draw.Draw 逐像素相同。img 之后不能再用。
func fusePremul(img *image.NRGBA) *image.RGBA {
	if img == nil {
		return nil
	}
	if img.Rect.Min != (image.Point{}) || img.Stride != 4*img.Rect.Dx() {
		dst := image.NewRGBA(image.Rect(0, 0, img.Rect.Dx(), img.Rect.Dy()))
		draw.Draw(dst, dst.Rect, img, img.Rect.Min, draw.Src)
		return dst
	}
	p := img.Pix
	for i := 0; i+3 < len(p); i += 4 {
		if p[i+3] == 255 {
			continue
		}
		a := uint32(p[i+3]) * 0x101
		p[i] = uint8(uint32(p[i]) * a / 0xff >> 8)
		p[i+1] = uint8(uint32(p[i+1]) * a / 0xff >> 8)
		p[i+2] = uint8(uint32(p[i+2]) * a / 0xff >> 8)
	}
	return &image.RGBA{Pix: p, Stride: img.Stride, Rect: img.Rect}
}
