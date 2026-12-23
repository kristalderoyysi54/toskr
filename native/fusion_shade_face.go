package main

import (
	"image"
	"image/color"
	"time"

	"github.com/egoist/mygo/ui"
)

// 私密窗口在 Toskr 自己画的地方也遮住（用户 2026-12-22）：左栏、总览、焦点侧栏、拖动时的替身里，图标换成灰色的「眼睛划掉」，
// 缩略图换成一团看不清的颜色，名字写「私密窗口」；鼠标停半秒才写真名。悬停卡片（多窗口预览、最后的回答）整张不出。
// 什么时候遮见 shadeHides：蒙着，或者没在台上。

const (
	shadePeekWait = 500 * time.Millisecond // 鼠标停多久写真名
	shadeFrostW   = 14                     // 缩略图先平均成这么多格宽：格子里没有字的信息，放多大都认不出
	shadeFrostOut = 224                    // 再平滑放大到这么宽
)

// shadePeeking：鼠标正停在哪个图标、卡片上，从什么时候开始。
type shadePeeking struct {
	key string
	at  time.Time
}

func shadeTitle() string { return trAs("私密窗口", "Private window") }

// slotName：界面上叫 s 什么。
func (a *app) slotName(s *fuseSlot) string {
	if a.shadeHides(s) {
		return shadeTitle()
	}
	return s.App
}

// slotFace：s 的图标；没有图标时画哪个图形。
func (a *app) slotFace(s *fuseSlot) (ui.ImageSource, string) {
	if a.shadeHides(s) {
		return nil, "eye-off"
	}
	return a.appIcon(s.Bundle), "app-window"
}

// slotShot：s 的缩略图该画哪张。遮着时换成糊掉的那张（还没有就是 nil，照没有图画）。
func (a *app) slotShot(s *fuseSlot, shot *ui.Bitmap) *ui.Bitmap {
	if shot != nil && a.shadeHides(s) {
		return s.frost
	}
	return shot
}

// shadeFrost：取到 s 的图时顺手备一张糊掉的。
func (a *app) shadeFrost(s *fuseSlot, img image.Image) {
	if s.own == nil && a.shadePrivate(s.Bundle) {
		s.frost = shadeFrosted(img)
	}
}

// shadePeek：鼠标在遮着的 s 上停够了，可以写真名。锁着时（共享屏幕、没见过的屏幕、全部蒙上）不写：旁边正有人看。
func (a *app) shadePeek(c *ui.Context, key string, s *fuseSlot, hovered bool) bool {
	p := &a.shade.peek
	key += itoa(int(s.ID))
	if !hovered || !a.shadeHides(s) || a.shade.why(s.Bundle, true, true) != shadeOpen {
		if p.key == key {
			*p = shadePeeking{}
		}
		return false
	}
	now := c.Now()
	if p.key != key {
		*p = shadePeeking{key: key, at: now}
	}
	if left := shadePeekWait - now.Sub(p.at); left > 0 {
		c.After(left)
		return false
	}
	return true
}

// shadeBadge：糊掉的缩略图中间的图形。
func shadeBadge(c *ui.Context, k tokens, size float32) {
	ui.Box(c).Absolute().Fill().Center().PassThrough().Children(func() {
		ui.Box(c).Size(size, size).Radius(size / 2).Background(k.card.Alpha(.72)).Center().Children(func() { licon(c, "eye-off", size*.53, k.muted) })
	})
}

// shadeFrosted：把一扇窗口的图化成几团颜色，长宽比不变。
func shadeFrosted(img image.Image) *ui.Bitmap {
	b := img.Bounds()
	w, h := b.Dx(), b.Dy()
	if w < shadeFrostW || h < 2 {
		return nil
	}
	gw, gh := shadeFrostW, max(2, (shadeFrostW*h+w/2)/w)
	grid := make([][3]float32, gw*gh)
	for gy := range gh {
		for gx := range gw {
			x0, x1, y0, y1 := b.Min.X+gx*w/gw, b.Min.X+(gx+1)*w/gw, b.Min.Y+gy*h/gh, b.Min.Y+(gy+1)*h/gh
			var r, g, bl, a float32
			for y := y0; y < y1; y += max(1, (y1-y0)/12) { // 大图抽样
				for x := x0; x < x1; x += max(1, (x1-x0)/12) {
					cr, cg, cb, ca := img.At(x, y).RGBA()
					r, g, bl, a = r+float32(cr), g+float32(cg), bl+float32(cb), a+float32(ca)
				}
			}
			if a > 0 {
				grid[gy*gw+gx] = [3]float32{r / a, g / a, bl / a}
			}
		}
	}
	ow, oh := shadeFrostOut, max(1, (shadeFrostOut*h+w/2)/w)
	across := make([][3]float32, ow*gh) // 先横着放大，再竖着放大
	for x := range ow {
		at, k := shadeSpline(x, ow, gw)
		for y := range gh {
			for i := range k {
				for ch := range 3 {
					across[y*ow+x][ch] += grid[y*gw+at[i]][ch] * k[i]
				}
			}
		}
	}
	out := image.NewRGBA(image.Rect(0, 0, ow, oh))
	for y := range oh {
		at, k := shadeSpline(y, oh, gh)
		for x := range ow {
			var v [3]float32
			for i := range k {
				for ch := range 3 {
					v[ch] += across[at[i]*ow+x][ch] * k[i]
				}
			}
			out.SetRGBA(x, y, color.RGBA{uint8(v[0]*255 + .5), uint8(v[1]*255 + .5), uint8(v[2]*255 + .5), 255})
		}
	}
	return ui.NewBitmap(out)
}

// shadeSpline：n 格放大到 out 个像素时，第 i 个像素取哪四格、各占多少（三次 B 样条，没有格子的边）。
func shadeSpline(i, out, n int) (at [4]int, k [4]float32) {
	u := (float32(i)+.5)*float32(n)/float32(out) - .5
	base := int(u+1) - 1 // 向下取整
	f := u - float32(base)
	k = [4]float32{(1 - f) * (1 - f) * (1 - f) / 6, (3*f*f*f - 6*f*f + 4) / 6, (-3*f*f*f + 3*f*f + 3*f + 1) / 6, f * f * f / 6}
	for j := range at {
		at[j] = min(max(base-1+j, 0), n-1)
	}
	return
}
