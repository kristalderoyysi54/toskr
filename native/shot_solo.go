package main

import (
	"image"
	"image/draw"
	"math"
	"time"

	"github.com/toskr/native/internal/diag"
	"github.com/toskr/native/internal/macos"
	"github.com/toskr/native/internal/shot"
)

// 遮罩里单击一扇窗口：只截它自己。压在上面的别的窗口不进图，圆角外透明。
//
// 底子仍是按下截图键那一刻的冻结帧：没被挡住的地方和当时看到的一样，开着的菜单、选中的文字、输入框的焦点都在。
// 只有两处向系统要窗口自己的画面：被别的窗口（连同它们的投影）挡住的几块，和四个圆角。
// 之后又改了选区大小、位置，就按屏幕裁，四角不再透明。

type shotSolo struct {
	rect    shot.Rect // 窗口在本屏的位置（pt，已裁到屏内）
	pid     int32
	radius  float64    // 圆角（pt）：遮罩上四角照着压暗
	parts   []soloPart // 原来被挡住的几块
	corners []soloPart // 有圆角的几个角，各一小块
}

// soloPart：冻结帧 at 处的一块（像素）。
type soloPart struct {
	at       image.Point
	now, was *image.RGBA // 窗口自己的画面；冻结帧上原来的（放回用，圆角不用）
	ref      int         // 圆角：窗口里面的不透明度，半透明的窗口不是 255
}

// 测试替换
var (
	soloGrab   = macos.WindowPart
	soloBounds = macos.WindowBounds
)

const soloCorner = 44 // 每个角取多大一块（pt）：放得下系统最大的窗口圆角

// pickSolo：刚选中的是 d.windows[i]。它刚关掉、挪了位置、不让截的，就还是按屏幕原样截。
func (a *app) pickSolo(d *shotDisplay, i int) {
	e := &d.ed
	e.solo = nil
	d.syncSolo()
	if a.shot == nil || e.sel == nil || i < 0 || i >= len(d.order) {
		return
	}
	start, w := time.Now(), a.shot.wins[d.order[i]]
	if r, ok := soloBounds(w.ID); !ok || r != (macos.Rect{X: w.X, Y: w.Y, W: w.W, H: w.H}) {
		return
	}
	grab := func(r shot.Rect, below bool) (soloPart, bool) {
		px := shot.ToPixelRect(r, d.sx, d.sy, float64(d.pxW), float64(d.pxH))
		img := soloGrab(w.ID, macos.Rect{X: d.X + px.X/d.sx, Y: d.Y + px.Y/d.sy, W: px.W / d.sx, H: px.H / d.sy}, int(px.W), int(px.H), below)
		return soloPart{at: image.Pt(int(px.X), int(px.Y)), now: img}, img != nil
	}
	s := &shotSolo{rect: *e.sel, pid: w.PID}
	for _, r := range a.shot.soloCovers(d, i) {
		p, ok := grab(r, true)
		if !ok {
			diag.Push("截图: 取不到这扇窗口的画面，按屏幕原样截")
			return
		}
		p.was, _ = d.crop(r)
		s.parts = append(s.parts, p)
	}
	q := math.Min(soloCorner, math.Min(w.W, w.H)/2)
	for k := range 4 { // 左上、右上、左下、右下
		right, bottom := k&1 != 0, k&2 != 0
		r := shot.Rect{X: w.X - d.X, Y: w.Y - d.Y, W: q, H: q}
		if right {
			r.X += w.W - q
		}
		if bottom {
			r.Y += w.H - q
		}
		if r.X < 0 || r.Y < 0 || r.X+q > d.W || r.Y+q > d.H {
			continue // 这个角在屏幕外
		}
		if p, ok := grab(r, false); ok && p.round(right, bottom) {
			s.corners = append(s.corners, p)
			s.radius = math.Max(s.radius, p.radius(right, bottom)/d.sx)
		}
	}
	e.solo = s
	d.syncSolo()
	diag.Push("截图: 只截这扇窗口 补 %d 块 圆角 %d 个 %.0fpt %dms", len(s.parts), len(s.corners), s.radius, time.Since(start).Milliseconds())
}

// diag：从这个角的最外面往里数第 n 个对角线像素的不透明度。
func (p soloPart) diag(n int, right, bottom bool) int {
	x, y := n, n
	if right {
		x = p.now.Rect.Dx() - 1 - n
	}
	if bottom {
		y = p.now.Rect.Dy() - 1 - n
	}
	return int(p.now.Pix[y*p.now.Stride+x*4+3])
}

func (p soloPart) size() int { return min(p.now.Rect.Dx(), p.now.Rect.Dy()) }

// round：这个角最外面是空的，才算圆角。
func (p *soloPart) round(right, bottom bool) bool {
	p.ref = p.diag(p.size()-1, right, bottom)
	return p.ref > 0 && p.diag(0, right, bottom) < p.ref/2
}

// radius：圆角半径（像素）。圆角矩形从角上沿对角线走到边，是半径的 √2-1 倍，横竖各是 1-1/√2 倍。
func (p soloPart) radius(right, bottom bool) float64 {
	n := 0
	for n < p.size()-1 && p.diag(n, right, bottom) < p.ref/2 {
		n++
	}
	return float64(n) / (1 - 1/math.Sqrt2)
}

// soloCovers：冻结那一刻压在第 i 扇窗口上面的几块（本屏 pt），连投影一起算。它自己的菜单、气泡、下拉不算，那是它的内容。
func (s *shotSession) soloCovers(d *shotDisplay, i int) (out []shot.Rect) {
	at := d.order[i]
	t := s.wins[at]
	add := func(r shot.Rect) {
		x0, y0 := math.Max(math.Max(r.X, d.windows[i].X), 0), math.Max(math.Max(r.Y, d.windows[i].Y), 0)
		x1, y1 := math.Min(math.Min(r.X+r.W, d.windows[i].X+t.W), d.W), math.Min(math.Min(r.Y+r.H, d.windows[i].Y+t.H), d.H)
		if x1 > x0 && y1 > y0 {
			out = append(out, shot.Rect{X: x0, Y: y0, W: x1 - x0, H: y1 - y0})
		}
	}
	const dock, menuBar = 20, 24 // 窗口层级
	for _, o := range s.wins[:at] {
		switch {
		case o.PID == t.PID && !(o.Named && o.Layer == t.Layer):
		case o.Layer == menuBar || o.Layer >= dock && o.W*o.H > 0.9*d.W*d.H: // 程序坞、通知中心是铺满整屏的透明底板
		default:
			add(shot.Rect{X: o.X - d.X - 60, Y: o.Y - d.Y - 40, W: o.W + 120, H: o.H + 120})
		}
	}
	if w := d.work; w.W > 0 { // 程序坞占着的边
		add(shot.Rect{W: w.X, H: d.H})
		add(shot.Rect{X: w.X + w.W, W: d.W - w.X - w.W, H: d.H})
		add(shot.Rect{Y: w.Y + w.H, W: d.W, H: d.H - w.Y - w.H})
	}
	if len(out) > 4 { // 太碎：整扇一次取完
		out = nil
		add(d.windows[i])
	}
	return out
}

// syncSolo：冻结帧上贴着的和当前点中的窗口对上——被挡住的几块换成窗口自己的画面，换了一扇或取消了就放回原样。
func (d *shotDisplay) syncSolo() {
	if d.pasted == d.ed.solo || d.img == nil {
		return
	}
	n := 0
	put := func(at image.Point, m *image.RGBA) {
		draw.Draw(d.img, m.Rect.Add(at), m, image.Point{}, draw.Src)
		n++
	}
	if d.pasted != nil {
		for _, p := range d.pasted.parts {
			put(p.at, p.was)
		}
	}
	if d.pasted = d.ed.solo; d.pasted != nil {
		for _, p := range d.pasted.parts {
			put(p.at, p.now)
		}
	}
	if n > 0 {
		d.bm.Update(d.img)
	}
}

// soloAt：选区 sel 正好是点中的那扇窗口。
func (e *shotEditor) soloAt(sel shot.Rect) *shotSolo {
	if e.solo != nil && e.solo.rect == sel {
		return e.solo
	}
	return nil
}

// cut：出图的底图，四角按窗口自己的形状变透明。
func (s *shotSolo) cut(d *shotDisplay) *image.RGBA {
	out, pr := d.crop(s.rect)
	for _, c := range s.corners {
		for y := range c.now.Rect.Dy() {
			for x := range c.now.Rect.Dx() {
				i, o := y*c.now.Stride+x*4, (c.at.Y-int(pr.Y)+y)*out.Stride+(c.at.X-int(pr.X)+x)*4
				live, px := c.now.Pix[i:i+4], out.Pix[o:o+4]
				switch al := int(live[3]) * 255 / c.ref; {
				case al >= 255:
				case c.ref == 255:
					copy(px, live)
				default: // 半透明的窗口：单取的画面没有底下的东西，仍用看到的颜色
					for ch := range px {
						px[ch] = uint8(int(px[ch]) * al / 255)
					}
				}
			}
		}
	}
	return out
}
