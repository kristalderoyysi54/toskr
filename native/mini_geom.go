package main

import (
	"math"
	"slices"

	"github.com/egoist/mygo"

	"github.com/toskr/native/internal/macos"
)

// 小窗的位置和大小：只算数，不碰窗口。

// 停靠位置：四角和四边中点。存进偏好文件，不改名。
const (
	miniTL = "tl"
	miniT  = "t"
	miniTR = "tr"
	miniL  = "l"
	miniR  = "r"
	miniBL = "bl"
	miniB  = "b"
	miniBR = "br"
)

// miniSpots 按 3×3 的顺序排，中间那格空着。
var miniSpots = [...]string{miniTL, miniT, miniTR, miniL, "", miniR, miniBL, miniB, miniBR}

const (
	miniMargin = 16 // 停靠时离屏幕可用区域边的距离
	miniSnap   = 40 // 松手时离停靠位置这么近就吸过去；再远就留在松手的地方
	miniMinW   = 200
	miniMinH   = 112
	miniShare  = .9   // 最大占可用区域的九成
	miniShape  = .625 // 大小按 16:10 的窗口有多宽来记：同一个数，竖窗口和横窗口面积一样大
)

// miniSize：记着的大小 size 用在宽高比 ar（宽 / 高）的窗口上是多宽多高。放不下时等比缩到可用区域的九成。
func miniSize(size int, ar float64, work mygo.Rectangle) (w, h int) {
	return miniFit(float64(size)*math.Sqrt(miniShape*ar), ar, work)
}

// miniFit：宽 w、宽高比 ar 的小窗，夹在最小和最大之间。
func miniFit(w, ar float64, work mygo.Rectangle) (int, int) {
	w = max(w, miniMinW, miniMinH*ar)
	w = min(w, float64(work.Width)*miniShare, float64(work.Height)*miniShare*ar)
	return max(1, int(math.Round(w))), max(1, int(math.Round(w/ar)))
}

// miniSizeOf：小窗现在 w 宽时该记多大（miniSize 的反算）。
func miniSizeOf(w int, ar float64) int { return int(math.Round(float64(w) / math.Sqrt(miniShape*ar))) }

// miniDock：w×h 的小窗停在 spot 时的位置。
func miniDock(work mygo.Rectangle, spot string, w, h int) mygo.Rectangle {
	r := mygo.Rectangle{X: work.X + (work.Width-w)/2, Y: work.Y + (work.Height-h)/2, Width: w, Height: h}
	switch spot {
	case miniTL, miniL, miniBL:
		r.X = work.X + miniMargin
	case miniTR, miniR, miniBR:
		r.X = work.X + work.Width - w - miniMargin
	}
	switch spot {
	case miniTL, miniT, miniTR:
		r.Y = work.Y + miniMargin
	case miniBL, miniB, miniBR:
		r.Y = work.Y + work.Height - h - miniMargin
	}
	return r
}

// miniNearest：松手在 r 时吸到哪个停靠位置；离哪个都远就是 ""，留在松手的地方。
func miniNearest(work, r mygo.Rectangle) string {
	spot, best := "", float64(miniSnap)
	for _, s := range miniSpots {
		if s == "" {
			continue
		}
		at := miniDock(work, s, r.Width, r.Height)
		if d := math.Hypot(float64(at.X-r.X), float64(at.Y-r.Y)); d <= best {
			spot, best = s, d
		}
	}
	return spot
}

// miniKeepIn：小窗整个留在可用区域里。
func miniKeepIn(work, r mygo.Rectangle) mygo.Rectangle {
	r.X = max(work.X, min(r.X, work.X+work.Width-r.Width))
	r.Y = max(work.Y, min(r.Y, work.Y+work.Height-r.Height))
	return r
}

// miniLerp：从 from 飞到 to 途中进度 e 处的位置。
func miniLerp(from, to mygo.Rectangle, e float64) mygo.Rectangle {
	at := func(a, b int) int { return a + int(math.Round(float64(b-a)*e)) }
	return mygo.Rectangle{X: at(from.X, to.X), Y: at(from.Y, to.Y), Width: at(from.Width, to.Width), Height: at(from.Height, to.Height)}
}

// rect：按记着的位置和大小，宽高比 ar 的小窗在 work 里停在哪。
func (p *miniPrefs) rect(work mygo.Rectangle, ar float64) mygo.Rectangle {
	w, h := miniSize(p.Size, ar, work)
	if p.Spot != "" || p.Own == nil {
		return miniDock(work, p.Spot, w, h)
	}
	at := func(from, room int, share float64) int {
		return from + int(math.Round(float64(max(room, 0))*min(max(share, 0), 1)))
	}
	return mygo.Rectangle{X: at(work.X, work.Width-w, p.Own[0]), Y: at(work.Y, work.Height-h, p.Own[1]), Width: w, Height: h}
}

// miniOwnAt：停在 r 时该记的自定义位置（rect 的反算）。
func miniOwnAt(work, r mygo.Rectangle) *[2]float64 {
	share := func(gap, room int) float64 { return float64(gap) / float64(max(room, 1)) }
	return &[2]float64{share(r.X-work.X, work.Width-r.Width), share(r.Y-work.Y, work.Height-r.Height)}
}

// miniClear：r 压着 block（一直展开着的主面板）时横着让开，往近的那边让；两边都放不下就不让。
func miniClear(work, r, block mygo.Rectangle) mygo.Rectangle {
	if r.X >= block.X+block.Width || block.X >= r.X+r.Width || r.Y >= block.Y+block.Height || block.Y >= r.Y+r.Height {
		return r
	}
	left, right := block.X-miniMargin-r.Width, block.X+block.Width+miniMargin
	fitsL, fitsR := left >= work.X, right+r.Width <= work.X+work.Width
	switch {
	case fitsL && (!fitsR || r.X-left <= right-r.X):
		r.X = left
	case fitsR:
		r.X = right
	}
	return r
}

// miniTitle：窗口往下推出屏幕时，系统至少把标题栏这么高留在屏上（实测 32pt，程序坞在下面时更多）。
const miniTitle = 32

// miniParkAt：w×h 的真窗口收起时停在哪——某块屏的右下或左下角外，只留 1 点。旁边紧挨着别的屏的那个角不行，窗口会整个露在那块屏上。
// 先看小窗 near 所在的那块屏，右下优先；露得一样多就用先看的。
func miniParkAt(screens []mygo.Rectangle, near mygo.Rectangle, w, h float64) macos.Rect {
	home := 0
	for i, d := range screens {
		if x, y := near.X+near.Width/2, near.Y+near.Height/2; x >= d.X && x < d.X+d.Width && y >= d.Y && y < d.Y+d.Height {
			home = i
		}
	}
	best, at := math.Inf(1), macos.Rect{W: w, H: h}
	for i := range screens {
		d := fuseRectOf(screens[(home+i)%len(screens)])
		for _, x := range [2]float64{d.X + d.W - 1, d.X - w + 1} {
			shown, y := 0., d.Y+d.H-1
			for _, o := range screens {
				o := fuseRectOf(o)
				shown += max(0, min(x+w, o.X+o.W)-max(x, o.X)) * max(0, min(y-miniTitle+h, o.Y+o.H)-max(y-miniTitle, o.Y))
			}
			if shown < best {
				best, at.X, at.Y = shown, x, y
			}
		}
	}
	return at
}

// miniShows：窗口在 r 时，有没有在哪块屏上露出够得着的一块。只露着一条边的，用户找不回来，还算在屏幕外。
func miniShows(screens []mygo.Rectangle, r macos.Rect) bool {
	const reach = 80
	return slices.ContainsFunc(screens, func(d mygo.Rectangle) bool {
		o := fuseRectOf(d)
		return min(r.X+r.W, o.X+o.W)-max(r.X, o.X) > reach && min(r.Y+r.H, o.Y+o.H)-max(r.Y, o.Y) > reach
	})
}

// miniRectOf：取整到点。
func miniRectOf(r macos.Rect) mygo.Rectangle {
	return mygo.Rectangle{X: int(math.Round(r.X)), Y: int(math.Round(r.Y)), Width: int(math.Round(r.W)), Height: int(math.Round(r.H))}
}
