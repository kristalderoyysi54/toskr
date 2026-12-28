package main

import (
	"math"
	"slices"

	"github.com/egoist/mygo/ui"

	"github.com/toskr/native/internal/diag"

	"github.com/toskr/native/internal/macos"
)

// 取色：外框和侧脊的底色跟着停靠窗口的边缘颜色走，窗口和外框之间看不出接缝。
// 只取窗口自己的画面（不管上面盖着什么），沿四条边各取一条细带：上沿占比最大的颜色是主色（底板、换应用的盖板用它）；
// 每条边再沿途分段记下颜色（fuseTints.edge），外框挨着那条边的带子照着画成渐变——上沿是深色标签栏、
// 左右是白色页面的应用，四边各自对得上。像素只用来算这些颜色，不留、不进日志。
//
// 只在有事时取，不定时取：每取一次图，系统会在菜单栏右端亮十几秒的紫色圆点（「有应用在读屏幕」，实测 15–30 秒才灭），
// 定时取会让它一直亮着。取的时机：摆进来之前、摆好之后、系统换了深浅色、用户叫「重新取色」。
// 颜色按窗口记着（fuseSlot.tint）：轨道上换应用时直接用记着的，不为切换取图；记着的可能过期时（系统换过深浅色），轮到它在最上面再取一次。

const (
	fuseTintInset = 2  // 取样带离窗口边 2pt：避开窗口自己的描边
	fuseTintThick = 4  // 取样带厚 4pt
	fuseTintSkip  = 32 // 两端各让开 32pt：圆角

	fuseTintCell  = 8   // 沿边每 8pt 一格，各算一个颜色
	fuseRunNear   = 6   // 一格和它前面那一段每个通道都差不到这么多：算同一段。浅色侧栏和白页面常只差十来个色阶（Alma #f2f2f4 / #fdfdfe），并成一段就是两边都不像的平均色
	fuseRunMin    = 3   // 不到 3 格（24pt）的一段并进旁边：图标、文字、分隔线，不是这条边的底色
	fuseRunMax    = 10  // 一条边分出的段数超过这个：是图片或花纹，改成等距的 fuseBlurStops 个平均色
	fuseBlurStops = 12  // 图片 / 花纹边：这么多个等距的平均色连成渐变
	fuseBlend     = 1.5 // 两段颜色之间的过渡向两边各占 1.5 格（共 24pt）；段太短时各占它的一半
	fuseStopsMax  = 32  // 一条渐变最多这么多个停靠点（界面库的上限）

	fuseTintAfterTheme = 15   // 系统换了深浅色之后等这么多拍（约 1.5 秒）再取：应用要一点时间换完
	fuseTintWeak       = 0.25 // 最大那一桶的占比低于这个：上沿是图片或渐变，没有一个说了算的颜色，改用整条的平均色
	fuseTintStep       = 3    // 新旧颜色每个通道都差不到这么多：当作没变，不重画
)

// fuseTintFade：外框换色的过渡。
var fuseTintFade = tw(180, easeStandard) // 用户 2026-12-16 选「高频动效缩短」：原 280

// fuseStop：边上一处的颜色。at 是沿这条边从头到尾的位置（0–1；上下两边从左到右，左右两边从上到下），
// 按取样带算——取样带两端各让开了 fuseTintSkip。
type fuseStop struct {
	at float32
	c  ui.Color
}

// fuseTints：一个窗口四条边的颜色。key 是上沿占比最大的颜色；edge[边] 是那条边沿途的颜色，
// 空 = 那条边整条就是 key。四条都空（flat）= 外框整个一个颜色。
type fuseTints struct {
	key  ui.Color
	edge [4][]fuseStop
}

func (t fuseTints) flat() bool {
	return len(t.edge[0])+len(t.edge[1])+len(t.edge[2])+len(t.edge[3]) == 0
}

// stops：某条边沿途的颜色，至少一个。
func (t fuseTints) stops(edge int) []fuseStop {
	if len(t.edge[edge]) == 0 {
		return []fuseStop{{0, t.key}}
	}
	return t.edge[edge]
}

// near：两套颜色看不出差别（主色和每个停靠点的颜色每通道差不到 d，位置差不到 1%）。
func (t fuseTints) near(o fuseTints, d int) bool {
	if !fuseColorNear(t.key, o.key, d) {
		return false
	}
	for e := range t.edge {
		if len(t.edge[e]) != len(o.edge[e]) {
			return false
		}
		for i, s := range t.edge[e] {
			if q := o.edge[e][i]; !fuseColorNear(s.c, q.c, d) || s.at-q.at > 0.01 || q.at-s.at > 0.01 {
				return false
			}
		}
	}
	return true
}

// fuseMixColor：a 到 b 之间 t 处的颜色（sRGB 里线性混，和界面库画渐变的算法一致）。
func fuseMixColor(a, b ui.Color, t float32) ui.Color {
	m := func(x, y uint8) uint8 { return uint8(float32(x) + (float32(y)-float32(x))*t + 0.5) }
	return ui.Color{R: m(a.R, b.R), G: m(a.G, b.G), B: m(a.B, b.B), A: m(a.A, b.A)}
}

// fuseStopAt：一串停靠点（at 递增）在 at 处的颜色：第一个之前是第一个的颜色，最后一个之后是最后一个的。
func fuseStopAt(stops []fuseStop, at float32) ui.Color {
	if len(stops) == 0 {
		return ui.Color{}
	}
	for i, s := range stops {
		if at <= s.at {
			if i == 0 || s.at <= stops[i-1].at {
				return s.c
			}
			p := stops[i-1]
			return fuseMixColor(p.c, s.c, (at-p.at)/(s.at-p.at))
		}
	}
	return stops[len(stops)-1].c
}

// fuseEdgeCells：一条取样带（pw×ph 未预乘 RGBA）沿长边每 fuseTintCell 一格，各算一个占比最大的颜色。
// 没有有效像素的格（窗口没画到那里）用它前面一格的；开头就没有的用后面第一个有的。整条都没有：nil。
func fuseEdgeCells(pix []byte, pw, ph int, vertical bool) []ui.Color {
	long, short := pw, ph
	if vertical {
		long, short = ph, pw
	}
	if long <= 0 || short <= 0 || len(pix) < pw*ph*4 {
		return nil
	}
	n := max(long/fuseTintCell, 1)
	out, have := make([]ui.Color, n), make([]bool, n)
	buf := make([]byte, 0, (long/n+1)*short*4)
	any := false
	for i := range n {
		buf = buf[:0]
		for l := i * long / n; l < (i+1)*long/n; l++ {
			for s := range short {
				x, y := l, s
				if vertical {
					x, y = s, l
				}
				o := (y*pw + x) * 4
				buf = append(buf, pix[o:o+4]...)
			}
		}
		if c, _, _, ok := fuseEdgeColor(buf); ok {
			out[i], have[i], any = c, true, true
		}
	}
	if !any {
		return nil
	}
	first := slices.Index(have, true)
	for i := range n {
		switch {
		case have[i]:
		case i < first:
			out[i] = out[first]
		default:
			out[i] = out[i-1]
		}
	}
	return out
}

// fuseProfile：一条边各格的颜色归成沿途的停靠点。
// 相邻、颜色相近的格连成段；很短的段（图标、文字）并进旁边；段与段之间留一小截过渡，其余是纯色——
// 工具栏和内容区这种分界照原样对上，只在交界处化开。段太多（图片、花纹）时改成等距的平均色，连成一条平缓的渐变。
// 整条一个颜色、且和 key 看不出差别（每通道差不到 fuseTintStep）：返回 nil（这条边就是 key）。
// key 是上沿按 16 档归桶的平均色，侧栏和页面落在同一桶时它是两者的混合，所以这里要按「贴在一起看不出」比，不能放宽。
func fuseProfile(cells []ui.Color, key ui.Color) []fuseStop {
	n := len(cells)
	if n == 0 {
		return nil
	}
	type run struct {
		from, n int
		r, g, b int // 段里各格颜色之和
	}
	col := func(u run) ui.Color {
		h := u.n / 2
		return ui.RGB(uint8((u.r+h)/u.n), uint8((u.g+h)/u.n), uint8((u.b+h)/u.n))
	}
	var runs []run
	for i, c := range cells {
		if k := len(runs) - 1; k >= 0 && fuseColorNear(col(runs[k]), c, fuseRunNear) {
			runs[k].n++
			runs[k].r, runs[k].g, runs[k].b = runs[k].r+int(c.R), runs[k].g+int(c.G), runs[k].b+int(c.B)
			continue
		}
		runs = append(runs, run{from: i, n: 1, r: int(c.R), g: int(c.G), b: int(c.B)})
	}
	// 短段并进颜色更接近的那个邻居（邻居的颜色不变，只是变长）；并完相邻两段颜色相近的再连起来
	dist := func(a, b ui.Color) int {
		d := func(x, y uint8) int { return max(int(x)-int(y), int(y)-int(x)) }
		return d(a.R, b.R) + d(a.G, b.G) + d(a.B, b.B)
	}
	grow := func(u *run, by int) {
		c := col(*u)
		u.n += by
		u.r, u.g, u.b = int(c.R)*u.n, int(c.G)*u.n, int(c.B)*u.n
	}
	for len(runs) > 1 {
		short := -1
		for i, u := range runs {
			if u.n < fuseRunMin && (short < 0 || u.n < runs[short].n) {
				short = i
			}
		}
		if short < 0 {
			break
		}
		into := short - 1
		if short == 0 || (short+1 < len(runs) && dist(col(runs[short]), col(runs[short+1])) < dist(col(runs[short]), col(runs[short-1]))) {
			into = short + 1
		}
		if into > short {
			runs[into].from = runs[short].from
		}
		grow(&runs[into], runs[short].n)
		runs = slices.Delete(runs, short, short+1)
		for i := 1; i < len(runs); i++ {
			if fuseColorNear(col(runs[i-1]), col(runs[i]), fuseRunNear) {
				runs[i-1].n += runs[i].n
				runs[i-1].r, runs[i-1].g, runs[i-1].b = runs[i-1].r+runs[i].r, runs[i-1].g+runs[i].g, runs[i-1].b+runs[i].b
				runs = slices.Delete(runs, i, i+1)
				i--
			}
		}
	}
	if len(runs) == 1 {
		if c := col(runs[0]); !fuseColorNear(c, key, fuseTintStep) {
			return []fuseStop{{0, c}}
		}
		return nil
	}
	if len(runs) > fuseRunMax {
		k := min(fuseBlurStops, n)
		out := make([]fuseStop, k)
		for i := range k {
			var u run
			for _, c := range cells[i*n/k : (i+1)*n/k] {
				u.n++
				u.r, u.g, u.b = u.r+int(c.R), u.g+int(c.G), u.b+int(c.B)
			}
			out[i] = fuseStop{at: (float32(i) + 0.5) / float32(k), c: col(u)}
		}
		return out
	}
	out := []fuseStop{{0, col(runs[0])}}
	for i := 1; i < len(runs); i++ {
		half := min(float32(fuseBlend), float32(runs[i-1].n)/2, float32(runs[i].n)/2)
		edge := float32(runs[i].from)
		out = append(out, fuseStop{(edge - half) / float32(n), col(runs[i-1])}, fuseStop{(edge + half) / float32(n), col(runs[i])})
	}
	return append(out, fuseStop{1, col(runs[len(runs)-1])})
}

// 窗口的四条边。
const (
	fuseEdgeTop = iota
	fuseEdgeRight
	fuseEdgeBottom
	fuseEdgeLeft
)

// fuseEdgeStrip：窗口 fr 某条边上的取样带（全局 pt）。窗口太小、放不下取样带时 ok=false。
func fuseEdgeStrip(fr macos.Rect, edge int) (r macos.Rect, ok bool) {
	long, short := fr.W-2*fuseTintSkip, float64(fuseTintThick)
	if edge == fuseEdgeLeft || edge == fuseEdgeRight {
		long = fr.H - 2*fuseTintSkip
	}
	if long < fuseTintSkip || fr.W < 2*(fuseTintInset+fuseTintThick) || fr.H < 2*(fuseTintInset+fuseTintThick) {
		return macos.Rect{}, false
	}
	switch edge {
	case fuseEdgeTop:
		r = macos.Rect{X: fr.X + fuseTintSkip, Y: fr.Y + fuseTintInset, W: long, H: short}
	case fuseEdgeBottom:
		r = macos.Rect{X: fr.X + fuseTintSkip, Y: fr.Y + fr.H - fuseTintInset - short, W: long, H: short}
	case fuseEdgeLeft:
		r = macos.Rect{X: fr.X + fuseTintInset, Y: fr.Y + fuseTintSkip, W: short, H: long}
	default:
		r = macos.Rect{X: fr.X + fr.W - fuseTintInset - short, Y: fr.Y + fuseTintSkip, W: short, H: long}
	}
	return r, true
}

// fuseEdgeColor：一条取样带（未预乘 RGBA）里占比最大的颜色——每通道分 16 档归桶，取最大那一桶里的平均色：
// 标题文字、红绿灯、图标只占少数像素，不会把底色带偏。最大那一桶占不到 fuseTintWeak 时改用整条的平均色。
// share 是最大那一桶占有效像素的比例，alpha 是有效像素的平均不透明度；
// 没有有效像素（窗口没画出来、取样带落在窗口外）时 ok=false。
func fuseEdgeColor(pix []byte) (c ui.Color, share, alpha float32, ok bool) {
	type bucket struct{ n, r, g, b int }
	buckets := map[uint16]*bucket{}
	var all bucket
	var alphaSum int
	var best *bucket
	for i := 0; i+3 < len(pix); i += 4 {
		a := pix[i+3]
		if a < 8 {
			continue
		}
		alphaSum += int(a)
		key := uint16(pix[i]>>4)<<8 | uint16(pix[i+1]>>4)<<4 | uint16(pix[i+2]>>4)
		k := buckets[key]
		if k == nil {
			k = &bucket{}
			buckets[key] = k
		}
		for _, t := range [...]*bucket{k, &all} {
			t.n++
			t.r += int(pix[i])
			t.g += int(pix[i+1])
			t.b += int(pix[i+2])
		}
		if best == nil || k.n > best.n {
			best = k
		}
	}
	if best == nil {
		return ui.Color{}, 0, 0, false
	}
	share = float32(best.n) / float32(all.n)
	if share < fuseTintWeak {
		best = &all
	}
	half := best.n / 2
	c = ui.RGB(uint8((best.r+half)/best.n), uint8((best.g+half)/best.n), uint8((best.b+half)/best.n))
	return c, share, float32(alphaSum) / float32(all.n) / 255, true
}

// fuseSampleTint：窗口 id（位置 fr）四条边的颜色，连它下面的东西一起合成——半透明的窗口在屏幕上看到的就是这个颜色。
// 主色取上沿：它是应用自己的「框」的颜色（标题栏、标签栏），不随内容滚动变；左右和下边是内容，换一页就变——
// 这三条边的颜色是取的那一刻的，之后内容变了要等下一次取（摆好后、系统换深浅色、用户叫「重新取色」）。
// 四条带子连着取，算一次取图（菜单栏的紫点只亮一回）。上沿没取到就整个不算；别的边没取到的按主色。
// 没有屏幕录制授权时不取：取一次图本身就可能弹出系统的授权提示。会等窗口服务器出图（每条约 20ms），不在界面线程调。
func fuseSampleTint(id uint32, fr macos.Rect) (fuseTints, bool) {
	if !fuseCanCapture() {
		return fuseTints{}, false
	}
	var t fuseTints
	var cells [4][]ui.Color
	for _, edge := range [...]int{fuseEdgeTop, fuseEdgeRight, fuseEdgeBottom, fuseEdgeLeft} {
		r, ok := fuseEdgeStrip(fr, edge)
		if !ok {
			return fuseTints{}, false
		}
		pix, pw, ph := macos.CaptureWindow(id, r.X, r.Y, r.W, r.H, true)
		if edge == fuseEdgeTop {
			c, _, _, ok := fuseEdgeColor(pix)
			if !ok {
				return fuseTints{}, false
			}
			t.key = c
		}
		cells[edge] = fuseEdgeCells(pix, pw, ph, edge == fuseEdgeLeft || edge == fuseEdgeRight)
	}
	for edge := range cells {
		t.edge[edge] = fuseProfile(cells[edge], t.key)
	}
	return t, true
}

// fuseBaseTint：没取到色时外框的底色，按 Toskr 自己的浅 / 深色两档给。
func fuseBaseTint(dark bool) ui.Color {
	if dark {
		return ui.RGB(36, 36, 38)
	}
	return ui.RGB(232, 232, 234)
}

// fuseTintsOf：外框和侧脊现在该用的颜色（没取到色时按 Toskr 的浅 / 深色给一个底色）。
// 双窗并排时按位置拼：轨道挨着左窗、右边带子和侧脊挨着右窗，上下带子左段跟左窗、右段跟右窗——和谁是当前窗口无关；
// 主色（换应用的盖板、分隔条的前景）仍跟当前窗口。
func (a *app) fuseTintsOf(k tokens) fuseTints {
	f := a.fuse
	if f == nil {
		return fuseSlotTints(nil, k)
	}
	if p := f.split; p != nil {
		tints := make([]fuseTints, len(p.slots))
		for i, s := range p.slots {
			tints[i] = fuseSlotTints(s, k)
		}
		return fuseSplitTints(tints, p.frames, f.stage, fuseSlotTints(f.cur, k).key)
	}
	return fuseSlotTints(f.cur, k)
}

// fuseSlotTints：一个窗口记着的颜色；没取到时按 Toskr 的浅 / 深色给一个底色。自己的笔记窗用它上一帧画的颜色（noteRim）。
func fuseSlotTints(s *fuseSlot, k tokens) fuseTints {
	if s != nil && s.own != nil && s.own.pane != nil && s.own.pane.st != nil && s.own.pane.st.rim.key.A != 0 {
		return s.own.pane.st.rim
	}
	if s != nil && s.tinted {
		return fuseTints{key: s.tint, edge: s.edge}
	}
	return fuseTints{key: fuseBaseTint(k.dark)}
}

// fuseSplitTints：并排时外框的一套颜色。tints / frames 是各扇（从左到右）的颜色和在屏上的位置，stage 是舞台。
// 左边跟最左那扇、右边跟最右那扇，上下带子按各扇拼；四条边都给出沿途的颜色（不留空），画的时候不会退回主色。
func fuseSplitTints(tints []fuseTints, frames []macos.Rect, stage macos.Rect, key ui.Color) fuseTints {
	out := fuseTints{key: key}
	n := len(tints)
	out.edge[fuseEdgeLeft] = tints[0].stops(fuseEdgeLeft)
	out.edge[fuseEdgeRight] = tints[n-1].stops(fuseEdgeRight)
	for _, e := range [...]int{fuseEdgeTop, fuseEdgeBottom} {
		rows := make([][]fuseStop, n)
		for i, t := range tints {
			rows[i] = t.stops(e)
		}
		out.edge[e] = fuseSplitRow(rows, frames, stage)
	}
	return out
}

// fuseSplitRow：上 / 下带子沿途的颜色——各扇那条边的停靠点换算到整个舞台的取样段上（fuseBands 按舞台两端各让开
// fuseTintSkip 铺停靠点）。每扇的颜色一直到它的右缘，过了缝换成下一扇的；停靠点太多时每扇各自等距重取，不超过一条渐变的上限。
func fuseSplitRow(rows [][]fuseStop, frames []macos.Rect, stage macos.Rect) []fuseStop {
	skip := min(float64(fuseTintSkip), stage.W/2)
	span := stage.W - 2*skip
	n := len(rows)
	if span <= 0 || slices.ContainsFunc(rows, func(st []fuseStop) bool { return len(st) == 0 }) {
		return rows[0]
	}
	along := func(fr macos.Rect, at float32) float64 { // 窗口自己那条取样带上 at 处的横坐标
		s := min(float64(fuseTintSkip), fr.W/2)
		return fr.X + s + float64(at)*(fr.W-2*s)
	}
	most := max(2, (fuseStopsMax-4-2*(n-1))/n) // 两头 4 个归 fuseBandStops，每条缝两边各钉 1 个
	thin := func(st []fuseStop) []fuseStop {   // 停靠点太多：每扇各自等距重取（缝两边的硬切不能跟着抹成渐变）
		if len(st) <= most {
			return st
		}
		even := make([]fuseStop, most)
		for i := range even {
			at := float32(i) / float32(most-1)
			even[i] = fuseStop{at, fuseStopAt(st, at)}
		}
		return even
	}
	total := 0
	for i := range rows {
		rows[i] = thin(rows[i])
		total += len(rows[i]) + 2
	}
	out := make([]fuseStop, 0, total)
	put := func(x float64, c ui.Color) {
		at := float32(min(max((x-stage.X-skip)/span, 0), 1))
		if n := len(out); n > 0 && at < out[n-1].at {
			at = out[n-1].at
		}
		out = append(out, fuseStop{at, c})
	}
	for i, st := range rows {
		fr := frames[i]
		if i > 0 {
			put(fr.X, st[0].c)
		}
		for _, s := range st {
			put(along(fr, s.at), s.c)
		}
		if i < n-1 {
			put(fr.X+fr.W, st[len(st)-1].c)
		}
	}
	return out
}

// tintDue：并排换了宽度时该再取色的窗口和它现在的位置（当前窗口先）。各边沿途的颜色按取色时的宽排：开始并排、
// 拖分隔条后两侧变窄，结束并排后又回到满宽，位置都对不上。不在并排里、也不是刚从并排出来的不管（那边「摆好之后取」走 tintWait）。
// 按上次试过的宽比（取没取到都算试过）：取不到色时不会每拍重试。另一侧过期时也再取（调用处取之前清掉过期标记）。
func (f *fusion) tintDue(r macos.Rect) (*fuseSlot, macos.Rect) {
	if p := f.split; p != nil {
		order := make([]int, 0, len(p.slots)) // 当前窗口先
		if i := p.index(f.cur); i >= 0 {
			order = append(order, i)
		}
		for i := range p.slots {
			if p.slots[i] != f.cur {
				order = append(order, i)
			}
		}
		for _, i := range order {
			s := p.slots[i]
			// 过期（系统换过深浅色）只看另一侧：当前窗口过期由 tintWait 取，取不到时标记留着，这里再看会多取一次
			if (s.stale && s != f.cur) || !s.tintSplit || math.Abs(s.tintW-p.frames[i].W) > 2 {
				return s, p.frames[i]
			}
		}
		return nil, macos.Rect{}
	}
	if f.cur.tintSplit {
		return f.cur, r
	}
	return nil, macos.Rect{}
}

// fuseTintOf：外框的主色——底板、换应用时洞里的盖板用它。
func (a *app) fuseTintOf(k tokens) ui.Color { return a.fuseTintsOf(k).key }

// fuseMix：外框和侧脊换色时从哪一套颜色（from）渐变到哪一套（to）。gen 每换一次加一：画面按它起一段过渡
// （fuseMixFrac）。整个外框一个颜色时不走这里，直接按主色渐变。外框和侧脊各自调用，结果一样。
func (a *app) fuseMix(k tokens) (from, to fuseTints, gen int) {
	f := a.fuse
	to = a.fuseTintsOf(k)
	switch {
	case !f.mixed:
		f.mixFrom, f.mixTo, f.mixed = to, to, true
	case !to.near(f.mixTo, 1):
		f.mixFrom, f.mixTo = f.mixTo, to
		f.mixGen++
	}
	return f.mixFrom, f.mixTo, f.mixGen
}

// fuseMixFrac：元素 e 上第 gen 段换色过渡走到了哪里（0 = 还是旧的那套，1 = 已经是新的）。
func fuseMixFrac(e ui.Element, gen int) float32 {
	v := e.Animate("mix", float32(gen), fuseTintFade.Duration)
	return min(max(v-float32(gen-1), 0), 1)
}

// fuseBandStops：一条边的颜色换成画它旁边那条带子用的渐变停靠点。带子全长 span（pt），取样段从 lead 处开始、
// 长 span-lead-tail；head / tail 是带子两头的颜色（左右两条带子的两头接着上下两条带子的角，颜色跟它们一致，
// 角上不出接缝；上下两条带子两头就是自己两端的颜色）。alpha<1 时整条按它淡（叠在旧的那套上面过渡用）。
func fuseBandStops(stops []fuseStop, span, lead, trail float32, head, tail ui.Color, alpha float32) []ui.GradientStop {
	out := make([]ui.GradientStop, 0, len(stops)+4)
	put := func(c ui.Color, at float32) {
		if alpha < 1 {
			c = c.Alpha(alpha)
		}
		if n := len(out); n > 0 && at < out[n-1].At {
			at = out[n-1].At
		}
		out = append(out, ui.GradientStop{Color: c, At: at})
	}
	if span <= 0 || len(stops) == 0 {
		return append(out, ui.GradientStop{Color: head, At: 0})
	}
	inner := max(span-lead-trail, 0)
	put(head, 0)
	put(stops[0].c, lead/span) // 取样段两头各钉一个：往带子两头的过渡只在让开的那一小截里，不拖过整条边
	for _, s := range stops {
		put(s.c, (lead+s.at*inner)/span)
	}
	put(stops[len(stops)-1].c, (lead+inner)/span)
	put(tail, 1)
	if len(out) > fuseStopsMax { // 不会到这里（一条边最多 2×fuseRunMax + 4 个）：保险起见截到上限，留住两头
		out = append(out[:fuseStopsMax-1], out[len(out)-1])
	}
	return out
}

// fuseBands：按一套颜色画外框——四条带子各照着挨着的那条窗口边画成渐变，洞的四个圆角补上角上的颜色。
// 上下两条带子通栏（轨道和侧脊的上下方是它们两端的颜色），左右两条夹在中间。alpha：整套的不透明度。
func fuseBands(p *ui.Painter, bounds, hole ui.Rect, radius float32, t fuseTints, alpha float32) {
	s := p.Scale()
	snap := func(v float32) float32 { return float32(math.Round(float64(v*s))) / s }
	x0, y0, x1, y1 := snap(hole.X), snap(hole.Y), snap(hole.X+hole.W), snap(hole.Y+hole.H)
	bx1, by1 := bounds.X+bounds.W, bounds.Y+bounds.H
	top, right, bottom, left := t.stops(fuseEdgeTop), t.stops(fuseEdgeRight), t.stops(fuseEdgeBottom), t.stops(fuseEdgeLeft)
	tl, tr, bl, br := top[0].c, top[len(top)-1].c, bottom[0].c, bottom[len(bottom)-1].c
	band := func(l, t, r, b float32, angle float32, stops []ui.GradientStop) {
		if r > l && b > t {
			p.FillGradient(ui.Rect{X: l, Y: t, W: r - l, H: b - t}, ui.LinearGradient{Angle: angle, Stops: stops}, 0)
		}
	}
	if x1 <= x0 || y1 <= y0 {
		p.Fill(bounds, t.key.Alpha(alpha), 0)
		return
	}
	w, h := x1-x0, y1-y0
	skipW, skipH := min(float32(fuseTintSkip), w/2), min(float32(fuseTintSkip), h/2)
	lead, trail := x0-bounds.X+skipW, bx1-x1+skipW
	band(bounds.X, bounds.Y, bx1, y0, 90, fuseBandStops(top, bounds.W, lead, trail, tl, tr, alpha))
	band(bounds.X, y1, bx1, by1, 90, fuseBandStops(bottom, bounds.W, lead, trail, bl, br, alpha))
	band(bounds.X, y0, x0, y1, 180, fuseBandStops(left, h, skipH, skipH, tl, bl, alpha))
	band(x1, y0, bx1, y1, 180, fuseBandStops(right, h, skipH, skipH, tr, br, alpha))
	r := min(radius, w/2, h/2)
	if r <= 0 {
		return
	}
	const k = 0.5523 // 与 dimOutside 同一条圆角曲线
	for _, q := range [4]struct {
		x, y, dx, dy float32
		c            ui.Color
	}{{x0, y0, 1, 1, tl}, {x1, y0, -1, 1, tr}, {x1, y1, -1, -1, br}, {x0, y1, 1, -1, bl}} {
		dx, dy := q.dx*r, q.dy*r
		var corner ui.Path
		corner.MoveTo(q.x, q.y).LineTo(q.x+dx, q.y).CubeTo(q.x+dx*(1-k), q.y, q.x, q.y+dy*(1-k), q.x, q.y+dy).Close()
		p.FillPath(&corner, q.c.Alpha(alpha))
	}
}

// fuseSideStops：侧脊（和外框右边那条带子）自上而下的颜色——右边缘沿途的颜色，两头接上、下两条带子的右端。
// h 是舞台的高（侧脊和舞台一样高）。fuseSideAt 给其中一处的颜色（按它配前景色）。
func fuseSideStops(t fuseTints, edge int, h, alpha float32) []ui.GradientStop {
	top, bottom := t.stops(fuseEdgeTop), t.stops(fuseEdgeBottom)
	head, tail := top[0].c, bottom[0].c
	if edge == fuseEdgeRight {
		head, tail = top[len(top)-1].c, bottom[len(bottom)-1].c
	}
	skip := min(float32(fuseTintSkip), h/2)
	return fuseBandStops(t.stops(edge), h, skip, skip, head, tail, alpha)
}

// fuseSideAt：左（轨道）/ 右（侧脊）那条带子上、离舞台上沿 y 处的颜色。
func fuseSideAt(t fuseTints, edge int, h, y float32) ui.Color {
	if t.flat() || h <= 0 {
		return t.key
	}
	g := fuseSideStops(t, edge, h, 1)
	stops := make([]fuseStop, len(g))
	for i, s := range g {
		stops[i] = fuseStop{s.At, s.Color}
	}
	return fuseStopAt(stops, min(max(y/h, 0), 1))
}

// fuseColorNear：两个颜色每个通道都差不到 d。
func fuseColorNear(a, b ui.Color, d int) bool {
	diff := func(x, y uint8) bool { return int(x)-int(y) < d && int(y)-int(x) < d }
	return diff(a.R, b.R) && diff(a.G, b.G) && diff(a.B, b.B)
}

// fuseLuma：颜色的相对亮度（WCAG），0 黑 1 白。
func fuseLuma(c ui.Color) float64 {
	lin := func(v uint8) float64 {
		x := float64(v) / 255
		if x <= 0.04045 {
			return x / 12.92
		}
		return math.Pow((x+0.055)/1.055, 2.4)
	}
	return 0.2126*lin(c.R) + 0.7152*lin(c.G) + 0.0722*lin(c.B)
}

// contrast：WCAG 对比度。
func contrast(a, b ui.Color) float64 {
	la, lb := fuseLuma(a), fuseLuma(b)
	if la < lb {
		la, lb = lb, la
	}
	return (la + 0.05) / (lb + 0.05)
}

// fuseInk：压在外框底色上的前景色。底色跟着别的应用走，和 Toskr 自己的浅 / 深色无关，所以前景按底色的明暗现算：
// 黑、白里取对比度高的那个（相对亮度 0.179 是两者对比度相等的地方），再按用途给不同的浓度。
type fuseInk struct{ fg, muted, track, sel, tick ui.Color } // sel：轨道上当前应用的底

func fuseInkOn(tint ui.Color) fuseInk {
	on := ui.RGB(255, 255, 255)
	if fuseLuma(tint) > 0.179 {
		on = ui.RGB(0, 0, 0)
	}
	return fuseInk{fg: on, muted: on.Alpha(0.70), track: on.Alpha(0.10), sel: on.Alpha(0.18), tick: on.Alpha(0.30)}
}

// fuseSample：后台给 s 取一次色，取到了记在它身上（它是当前窗口的话外框跟着换）。同一时间只有一次在路上；
// 退出融合、或它已经分出去之后才回来的结果丢掉。loud：用户自己叫的——没取到要告诉他。
func (a *app) fuseSample(s *fuseSlot, fr macos.Rect, loud bool) {
	f := a.fuse
	f.sampling, f.tintWait = true, 0
	s.tintW, s.tintSplit = fr.W, f.split.has(s)
	h, id := f.host, s.ID
	fuseAsync(func() {
		t, ok := h.Tint(id, fr)
		a.onMain(func() {
			if a.fuse != f {
				return
			}
			f.sampling = false
			switch {
			case ok && slices.Contains(f.slots, s):
				s.stale = false
				a.fuseSetTint(s, t)
				if loud { // 颜色没变时外框没动静，不说一声像没点着
					a.showHUD("ok", trAs("颜色已刷新", "Colors refreshed"))
				}
			case ok:
			case loud:
				allowed := fuseCanCapture()
				diag.Push("融合: 重新取色没取到（屏幕录制授权=%v）", allowed)
				if allowed {
					a.showHUD("warn", tr("没能刷新颜色"))
				} else {
					a.showHUD("warn", tr("取色需要屏幕录制授权"))
				}
			}
		})
	})
}

// fuseResample：用户叫的「重新取色」（应用自己换了主题、换了标签页颜色时用）。取的是当前窗口。
// 并排时 f.seen 不跟着当前窗口走：按它在并排里的位置取，另一侧记成过期，停稳后由 tintDue 接着取。
func (a *app) fuseResample() {
	f := a.fuse
	if f == nil || f.sampling {
		return
	}
	fr := f.seen
	if p := f.split; p != nil {
		for i, s := range p.slots {
			if s == f.cur {
				fr = p.frames[i]
			} else {
				s.stale = true
			}
		}
	}
	if f.cur.own != nil { // 自己的笔记窗不截屏：颜色是它自己画的，重画外框就是最新的；并排的另一侧照上面记成过期再取
		a.fuseRepaint()
		a.showHUD("ok", trAs("颜色已刷新", "Colors refreshed"))
		return
	}
	a.fuseSample(f.cur, fr, true)
}

// fuseSetTint：记下 s 的边缘色（没变就不动）。它是当前窗口时外框、底板和收着的侧脊重画，颜色在画面里渐变过去。
func (a *app) fuseSetTint(s *fuseSlot, t fuseTints) {
	was := fuseTints{key: s.tint, edge: s.edge}
	if s.tinted && t.near(was, fuseTintStep) {
		return
	}
	if c := t.key; !s.tinted || !t.near(was, 16) { // 小幅漂移不记：只记看得出来的变化
		diag.Push("融合: %s 的边缘色 #%02x%02x%02x，各边分段 上%d 右%d 下%d 左%d", s.Bundle, c.R, c.G, c.B,
			len(t.edge[fuseEdgeTop]), len(t.edge[fuseEdgeRight]), len(t.edge[fuseEdgeBottom]), len(t.edge[fuseEdgeLeft]))
	}
	s.tint, s.edge, s.tinted = t.key, t.edge, true
	if a.fuse.cur == s || a.fuse.split.has(s) { // 并排时两侧的颜色都在外框上
		a.fuseRepaint()
	}
}
