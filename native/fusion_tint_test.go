package main

import (
	"image"
	"slices"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"

	"github.com/toskr/native/internal/macos"
)

// strip：n 个像素的取样带，按 (颜色, 个数) 依次填。
func strip(parts ...any) []byte {
	var pix []byte
	for i := 0; i < len(parts); i += 2 {
		c := parts[i].([4]uint8)
		for range parts[i+1].(int) {
			pix = append(pix, c[:]...)
		}
	}
	return pix
}

func TestFuseEdgeColor(t *testing.T) {
	bg, textGray, red := [4]uint8{0x19, 0x19, 0x19, 255}, [4]uint8{0xd0, 0xd0, 0xd0, 255}, [4]uint8{0xff, 0x5f, 0x57, 255}
	if c, share, alpha, ok := fuseEdgeColor(strip(bg, 400)); !ok || c != ui.RGB(0x19, 0x19, 0x19) || share != 1 || alpha != 1 {
		t.Fatalf("纯色带应原样取到：%v share=%v alpha=%v ok=%v", c, share, alpha, ok)
	}
	// 底色占七成，其余是文字和红绿灯：取到的仍是底色，一点不偏
	if c, share, _, _ := fuseEdgeColor(strip(textGray, 80, bg, 280, red, 40)); c != ui.RGB(0x19, 0x19, 0x19) || share != 0.7 {
		t.Fatalf("少数像素不应带偏底色：%v share=%v", c, share)
	}
	// 同一桶里的轻微起伏（抗锯齿、压缩噪点）取平均
	if c, _, _, _ := fuseEdgeColor(strip([4]uint8{0x20, 0x20, 0x20, 255}, 100, [4]uint8{0x24, 0x24, 0x24, 255}, 100)); c != ui.RGB(0x22, 0x22, 0x22) {
		t.Fatalf("同一档里的颜色应取平均：%v", c)
	}
	// 没有哪个颜色说了算（渐变 / 图片）：用整条的平均色
	var grad []any
	for i := range 16 {
		v := uint8(i * 16)
		grad = append(grad, [4]uint8{v, v, v, 255}, 10)
	}
	if c, share, _, _ := fuseEdgeColor(strip(grad...)); share >= fuseTintWeak || c != ui.RGB(120, 120, 120) {
		t.Fatalf("渐变应取平均色：%v share=%v", c, share)
	}
	// 透明像素（窗口之外）不算；全透明 = 没取到
	clear := [4]uint8{0, 0, 0, 0}
	if c, share, _, ok := fuseEdgeColor(strip(clear, 300, bg, 100)); !ok || c != ui.RGB(0x19, 0x19, 0x19) || share != 1 {
		t.Fatalf("透明像素不应参与：%v share=%v ok=%v", c, share, ok)
	}
	if _, _, _, ok := fuseEdgeColor(strip(clear, 300)); ok {
		t.Fatal("全透明应报没取到")
	}
	if _, _, _, ok := fuseEdgeColor(nil); ok {
		t.Fatal("没有像素应报没取到")
	}
}

func TestFuseEdgeStrip(t *testing.T) {
	fr := macos.Rect{X: 100, Y: 50, W: 900, H: 600}
	for edge := range 4 {
		r, ok := fuseEdgeStrip(fr, edge)
		if !ok || r.X < fr.X || r.Y < fr.Y || r.X+r.W > fr.X+fr.W || r.Y+r.H > fr.Y+fr.H {
			t.Fatalf("边 %d 的取样带应在窗口内：%+v ok=%v", edge, r, ok)
		}
	}
	top, _ := fuseEdgeStrip(fr, fuseEdgeTop)
	if want := (macos.Rect{X: 132, Y: 52, W: 836, H: 4}); top != want {
		t.Fatalf("上沿取样带 = %+v，应为 %+v", top, want)
	}
	if _, ok := fuseEdgeStrip(macos.Rect{W: 80, H: 600}, fuseEdgeTop); ok {
		t.Fatal("窗口窄到让不开圆角时不取")
	}
}

func TestFuseInkContrast(t *testing.T) {
	tints := []ui.Color{ui.RGB(0x19, 0x19, 0x19), ui.RGB(0xf2, 0xef, 0xe7), ui.RGB(0x58, 0x9e, 0xe7), ui.RGB(0x84, 0x3b, 0x2d), ui.RGB(0x97, 0x3b, 0x36)}
	for v := 0; v < 256; v += 5 { // 灰阶从黑到白：中间灰是最难的
		tints = append(tints, ui.RGB(uint8(v), uint8(v), uint8(v)))
	}
	for _, tint := range tints {
		ink := fuseInkOn(tint)
		if c := contrast(ink.fg, tint); c < 4.5 {
			t.Errorf("底色 %v 上的文字对比度 %.2f < 4.5", tint, c)
		}
		if c := contrast(ink.muted.Over(tint), tint); c < 3 {
			t.Errorf("底色 %v 上的图标对比度 %.2f < 3", tint, c)
		}
	}
	if fuseInkOn(ui.RGB(0x19, 0x19, 0x19)).fg != ui.RGB(255, 255, 255) || fuseInkOn(ui.RGB(0xf2, 0xef, 0xe7)).fg != ui.RGB(0, 0, 0) {
		t.Fatal("深底应配白、浅底应配黑")
	}
}

func TestFuseTintFlow(t *testing.T) {
	a, _, h, _ := fuseTestApp(t)
	dark, light := ui.RGB(0x19, 0x19, 0x19), ui.RGB(0xf2, 0xef, 0xe7)
	sysDark := true
	fuseSysDark = func() bool { return sysDark }
	h.tint, h.tintOK = dark, true
	a.fuseEnterTarget()
	f := a.fuse
	if f == nil || !f.cur.tinted || f.cur.tint != dark || h.tints != 1 {
		t.Fatalf("进入时应已取到色：tinted=%v tint=%v 取了 %d 次", f != nil && f.cur.tinted, f.cur.tint, h.tints)
	}
	if h.tintAt[0] != 0 {
		t.Fatalf("应先取色再挪窗口（挪之后才取，外框会先灰一下）：取色前已有 %d 次挪动", h.tintAt[0])
	}
	fuseTicks(a, fuseSettleTicks-1)
	if h.tints != 1 {
		t.Fatalf("刚摆好的头几拍不取：%d 次", h.tints)
	}
	a.fuseTick()
	if h.tints != 2 {
		t.Fatalf("摆好后应再取一次：%d 次", h.tints)
	}
	// 之后不定时取：每取一次系统的录屏标记要亮十几秒
	h.tint = light
	fuseTicks(a, 600)
	if h.tints != 2 || f.cur.tint != dark {
		t.Fatalf("没事时不应再取色：%d 次", h.tints)
	}
	// 系统换成浅色：等应用换完再取
	sysDark = false
	fuseTicks(a, fuseTintAfterTheme-1)
	if h.tints != 2 {
		t.Fatalf("系统刚换深浅色时应先等一等：%d 次", h.tints)
	}
	a.fuseTick()
	if h.tints != 3 || f.cur.tint != light {
		t.Fatalf("系统换了深浅色应重新取到新颜色：%d 次 tint=%v", h.tints, f.cur.tint)
	}
	fuseTicks(a, 100)
	if h.tints != 3 {
		t.Fatalf("取过一次就不再取：%d 次", h.tints)
	}
	// 用户叫「重新取色」：差一点点（抗锯齿、合成误差）不算变
	run := func() {
		t.Helper()
		for _, it := range a.commandItems("颜色") {
			if it.label == "融合：刷新外框颜色" {
				it.run()
				return
			}
		}
		t.Fatal("融合时命令面板里应有「刷新外框颜色」")
	}
	h.tint = ui.RGB(0xf3, 0xee, 0xe8)
	run()
	if h.tints != 4 || f.cur.tint != light {
		t.Fatalf("每个通道差不到 %d 不应换色：取了 %d 次 tint=%v", fuseTintStep, h.tints, f.cur.tint)
	}
	h.tint = ui.RGB(0x58, 0x9e, 0xe7)
	run()
	if f.cur.tint != h.tint {
		t.Fatalf("重新取色应换上新颜色：%v", f.cur.tint)
	}
	// 没取到：留着上一次的颜色，并告诉用户
	h.tintOK = false
	run()
	if !f.cur.tinted || f.cur.tint != h.tint {
		t.Fatal("取不到时应保留上一次的颜色")
	}
	if a.hudKind != "warn" || a.hudText != "取色需要屏幕录制授权" {
		t.Fatalf("用户叫的取色没取到应提示：%s %q", a.hudKind, a.hudText)
	}
	fuseCanCapture = func() bool { return true } // 有授权却没取到（窗口服务器没给图）：说法不同
	a.fuseResample()
	if a.hudKind != "warn" || a.hudText != "没能刷新颜色" {
		t.Fatalf("有授权却没取到应另行提示：%s %q", a.hudKind, a.hudText)
	}
}

func TestFuseTintPausesWhenAway(t *testing.T) {
	a, _, h, _ := fuseTestApp(t)
	h.tint, h.tintOK = ui.RGB(0x19, 0x19, 0x19), true
	sysDark := true
	fuseSysDark = func() bool { return sysDark }
	sys := &frontSys{front: macos.FrontApp{PID: 42}}
	a.sys = sys
	a.fuseEnterTarget()
	f := a.fuse
	fuseTicks(a, fuseSettleTicks)
	n := h.tints
	sys.front.PID = 99 // 第三个应用到前台：侧脊让开
	fuseTicks(a, fuseApartTicks)
	sysDark = false // 让开期间系统换了浅色：不取，等回来
	h.tint = ui.RGB(0xf2, 0xef, 0xe7)
	fuseTicks(a, 100)
	if !f.parked || h.tints != n {
		t.Fatalf("让开期间不应取色：parked=%v 多取了 %d 次", f.parked, h.tints-n)
	}
	sys.front.PID = 42
	fuseTicks(a, fuseTintAfterTheme)
	if h.tints != n+1 || f.cur.tint != h.tint {
		t.Fatalf("回来后应补上这次取色：多取 %d 次 tint=%v", h.tints-n, f.cur.tint)
	}
	sysDark = true
	a.fuseShotHide() // 截图期间外框藏着：不取
	n = h.tints
	fuseTicks(a, 100)
	if h.tints != n {
		t.Fatal("截图期间不应取色")
	}
	a.fuseShotShow()
	fuseTicks(a, fuseTintAfterTheme)
	if h.tints != n+1 {
		t.Fatal("截完应补上这次取色")
	}
}

// 到点时窗口正在动（应用自己在调大小）：等它停稳再取，取样带才对得准。
func TestFuseTintWaitsForStill(t *testing.T) {
	a, _, h, _ := fuseTestApp(t)
	h.tint, h.tintOK = ui.RGB(0x19, 0x19, 0x19), true
	a.fuseEnterTarget()
	f := a.fuse
	fuseTicks(a, fuseSettleTicks-1)
	w := h.wins[7]
	for i := range 6 { // 每拍都在变（宽度来回差 10pt，最后回到舞台宽）：一直不取
		w.win.Frame.W = f.stage.W - float64(10*((i+1)%2))
		a.fuseTick()
	}
	if h.tints != 1 || a.fuse == nil {
		t.Fatalf("窗口没停稳不应取色：%d 次 fuse=%v", h.tints, a.fuse != nil)
	}
	fuseTicks(a, 2)
	if h.tints != 2 {
		t.Fatalf("停稳后应取：%d 次", h.tints)
	}
}

func TestFuseTintNoPermission(t *testing.T) {
	a, _, h, _ := fuseTestApp(t)
	a.fuseEnterTarget() // 假环境默认取不到色（没有屏幕录制授权）
	f := a.fuse
	if f == nil || f.cur.tinted {
		t.Fatal("取不到色照样进入融合，按两档底色")
	}
	for _, dark := range []bool{false, true} {
		fr := ui.NewTester(a.fuseFrameView, 900, 560)
		settled(fr, dark)
		if got, want := pxAt(fr, 900, 22, 280), fuseBaseTint(dark); !fuseColorNear(got, want, 2) {
			t.Fatalf("没取到色时外框应是两档底色 dark=%v：%v 应为 %v", dark, got, want)
		}
	}
	fuseTicks(a, fuseSettleTicks)
	if a.hudKind == "warn" {
		t.Fatalf("自动取色没取到不打扰用户：%q", a.hudText)
	}
	h.tint, h.tintOK = ui.RGB(0x58, 0x9e, 0xe7), true // 之后给了授权：叫一次重新取色就有
	a.fuseResample()
	if !f.cur.tinted || f.cur.tint != h.tint {
		t.Fatal("授权补上后应取到色")
	}
}

// 取色的结果晚于退出才回来：丢掉，不碰已经没有的融合状态。
func TestFuseTintLateResult(t *testing.T) {
	a, _, h, _ := fuseTestApp(t)
	h.tint, h.tintOK = ui.RGB(0x19, 0x19, 0x19), true
	a.fuseEnterTarget()
	f := a.fuse
	var late []func()
	fuseAsync = func(fn func()) { late = append(late, fn) }
	fuseTicks(a, fuseSettleTicks)
	if len(late) != 1 || !f.sampling {
		t.Fatalf("应有一次取色在路上：%d", len(late))
	}
	a.fuseResample()
	if len(late) != 1 {
		t.Fatalf("上一次没回来之前不应再发：%d", len(late))
	}
	fuseAsync = func(fn func()) { fn() }
	a.fuseExit("测试")
	h.tint = ui.RGB(0xf2, 0xef, 0xe7)
	late[0]()
	if a.fuse != nil || f.cur.tint != ui.RGB(0x19, 0x19, 0x19) {
		t.Fatal("退出之后回来的结果应丢掉")
	}
}

// settled：切到浅 / 深色并等过渡走完（换主题后的头一帧还是原来的颜色）。
func settled(tt *ui.Tester, dark bool) {
	tt.SetDark(dark)
	tt.Frame()
	tt.Advance(time.Second)
	tt.Frame()
}

// pxAt：宽 w pt 的测试画面里 (x, y) pt 处的颜色。
func pxAt(tt *ui.Tester, w, x, y int) ui.Color {
	var img *image.RGBA = tt.Image()
	s := img.Bounds().Dx() / w
	p := img.RGBAAt(x*s+s/2, y*s+s/2)
	return ui.Color{R: p.R, G: p.G, B: p.B, A: p.A}
}

func absInt(v int) int {
	if v < 0 {
		return -v
	}
	return v
}

// 外框和侧脊的底色是取到的颜色，上面的图标看得见——Toskr 浅 / 深色 × 应用浅 / 深色四种都要对。
func TestFuseTintRender(t *testing.T) {
	skipInShort(t)
	a, _, h, _ := fuseTestApp(t, "一", "二", "三")
	h.tintOK = true
	h.tint = ui.RGB(0x19, 0x19, 0x19)
	a.fuseEnterTarget()
	f := a.fuse
	inkSeen := func(tt *ui.Tester, w, x0, y0, x1, y1 int, tint ui.Color) (best int) { // 这块里离底色最远的像素差多少
		for y := y0; y < y1; y++ {
			for x := x0; x < x1; x++ {
				p := pxAt(tt, w, x, y)
				best = max(best, absInt(int(p.R)-int(tint.R)), absInt(int(p.G)-int(tint.G)), absInt(int(p.B)-int(tint.B)))
			}
		}
		return best
	}
	for _, tint := range []ui.Color{ui.RGB(0x19, 0x19, 0x19), ui.RGB(0xf2, 0xef, 0xe7), ui.RGB(0x58, 0x9e, 0xe7)} {
		for _, dark := range []bool{false, true} {
			f.cur.tint = tint
			fr := ui.NewTester(a.fuseFrameView, 900, 560)
			settled(fr, dark)
			if got := pxAt(fr, 900, 22, 280); !fuseColorNear(got, tint, 2) {
				t.Fatalf("外框底色 = %v，应为取到的 %v（dark=%v）", got, tint, dark)
			}
			if got := pxAt(fr, 900, 450, 280); got.A != 0 {
				t.Fatalf("舞台应是洞：%v", got)
			}
			if d := inkSeen(fr, 900, 8, 560-fusePad-4-28, 36, 560-fusePad-4, tint); d < 90 {
				t.Fatalf("退出按钮在底色 %v 上看不清（dark=%v，最大色差 %d）", tint, dark, d)
			}
			sp := ui.NewTester(a.panelView, fuseSpineW, 560)
			settled(sp, dark)
			if got := pxAt(sp, fuseSpineW, 3, 400); !fuseColorNear(got, tint, 2) {
				t.Fatalf("侧脊底色 = %v，应与外框同为 %v（dark=%v）", got, tint, dark)
			}
			if d := inkSeen(sp, fuseSpineW, 8, 8, 38, 36, tint); d < 90 {
				t.Fatalf("侧脊上的条数在底色 %v 上看不清（dark=%v，最大色差 %d）", tint, dark, d)
			}
			if r, ok := sp.Find("打开收件箱"); !ok || inkSeen(sp, fuseSpineW, 12, int(r.Y)+5, 34, int(r.Y+r.H)-5, tint) < 90 {
				t.Fatalf("侧脊上的收件入口在底色 %v 上看不清（dark=%v）", tint, dark)
			}
		}
	}
}

// 换色是渐变过去的：刚换的那一帧还是旧颜色，过了过渡时间才是新颜色。
func TestFuseTintFades(t *testing.T) {
	a, _, h, _ := fuseTestApp(t)
	from, to := ui.RGB(0x19, 0x19, 0x19), ui.RGB(0xf2, 0xef, 0xe7)
	h.tint, h.tintOK = from, true
	a.fuseEnterTarget()
	fr := ui.NewTester(a.fuseFrameView, 900, 560)
	fr.Frame()
	a.fuseSetTint(a.fuse.cur, fuseTints{key: to})
	fr.Frame()
	fr.Advance(fuseTintFade.Duration / 2)
	fr.Frame()
	mid := pxAt(fr, 900, 22, 280)
	if fuseColorNear(mid, from, 8) || fuseColorNear(mid, to, 8) {
		t.Fatalf("过渡到一半应在两个颜色之间：%v", mid)
	}
	fr.Advance(time.Second)
	fr.Frame()
	if got := pxAt(fr, 900, 22, 280); !fuseColorNear(got, to, 2) {
		t.Fatalf("过渡完应是新颜色：%v", got)
	}
}

// 一条取样带沿长边每 8pt 一格，各算一个颜色；横、竖两种带子都按长边切；没画到的格用旁边的。
func TestFuseEdgeCells(t *testing.T) {
	red, blue := ui.RGB(200, 30, 30), ui.RGB(30, 30, 200)
	strip := func(pw, ph int, at func(x, y int) (ui.Color, bool)) []byte {
		pix := make([]byte, pw*ph*4)
		for y := range ph {
			for x := range pw {
				if c, ok := at(x, y); ok {
					copy(pix[(y*pw+x)*4:], []byte{c.R, c.G, c.B, 255})
				}
			}
		}
		return pix
	}
	halves := func(l int) (ui.Color, bool) {
		if l < 80 {
			return red, true
		}
		return blue, true
	}
	for _, vertical := range []bool{false, true} {
		pw, ph := 160, 4
		at := func(x, _ int) (ui.Color, bool) { return halves(x) }
		if vertical {
			pw, ph = 4, 160
			at = func(_, y int) (ui.Color, bool) { return halves(y) }
		}
		cells := fuseEdgeCells(strip(pw, ph, at), pw, ph, vertical)
		if len(cells) != 20 || cells[0] != red || cells[9] != red || cells[10] != blue || cells[19] != blue {
			t.Fatalf("竖=%v：应切成 20 格，前 10 红后 10 蓝：%v", vertical, cells)
		}
	}
	// 中间一段没画到（透明）：用它前面一格的；开头没画到：用后面第一个有的
	gap := fuseEdgeCells(strip(160, 4, func(x, _ int) (ui.Color, bool) {
		if x < 16 || (x >= 40 && x < 56) {
			return ui.Color{}, false
		}
		return halves(x)
	}), 160, 4, false)
	if gap[0] != red || gap[1] != red || gap[5] != red || gap[6] != red || gap[10] != blue {
		t.Fatalf("没画到的格应用旁边的颜色：%v", gap)
	}
	if fuseEdgeCells(make([]byte, 160*4*4), 160, 4, false) != nil {
		t.Fatal("整条都没画到：没有颜色")
	}
}

// 各格的颜色归成沿途的停靠点：整条一个颜色不出停靠点；两段之间只留一小截过渡；图标 / 文字那样的短段不算；
// 图片、花纹改成等距的平均色。任何情况都不超过界面库一条渐变的上限。
func TestFuseProfile(t *testing.T) {
	dark, white, blue := ui.RGB(0x1c, 0x1c, 0x1e), ui.RGB(0xff, 0xff, 0xff), ui.RGB(0x58, 0x9e, 0xe7)
	rep := func(parts ...any) (out []ui.Color) { // 颜色, 格数, 颜色, 格数…
		for i := 0; i < len(parts); i += 2 {
			for range parts[i+1].(int) {
				out = append(out, parts[i].(ui.Color))
			}
		}
		return out
	}
	if got := fuseProfile(rep(dark, 40), dark); got != nil {
		t.Fatalf("整条就是主色：不出停靠点 %v", got)
	}
	if got := fuseProfile(rep(white, 40), dark); len(got) != 1 || got[0].c != white {
		t.Fatalf("整条一个颜色但不是主色：一个停靠点 %v", got)
	}
	got := fuseProfile(rep(dark, 10, white, 30), dark)
	if len(got) != 4 || got[0] != (fuseStop{0, dark}) || got[3] != (fuseStop{1, white}) || got[1].c != dark || got[2].c != white {
		t.Fatalf("两段：两头各一个、交界两侧各一个 %v", got)
	}
	if lo, hi := got[1].at*40, got[2].at*40; lo != 10-fuseBlend || hi != 10+fuseBlend {
		t.Fatalf("过渡应以交界（第 10 格）为中心、向两边各 %.1f 格：%.2f–%.2f", fuseBlend, lo, hi)
	}
	// 浅色侧栏挨着白页面（Alma：侧栏 #f2f2f4、页面 #fdfdfe，每通道只差 11）：贴在一起看得出，不能当成同一个颜色
	side, page := ui.RGB(0xf2, 0xf2, 0xf4), ui.RGB(0xfd, 0xfd, 0xfe)
	if got := fuseProfile(rep(side, 40), page); len(got) != 1 || got[0].c != side {
		t.Fatalf("整条是侧栏色、和主色差 11：应留一个停靠点 %v", got)
	}
	if got := fuseProfile(rep(side, 27, page, 100), page); len(got) != 4 || got[0].c != side || got[3].c != page {
		t.Fatalf("侧栏 + 页面：两段各是各的颜色，不并成平均色 %v", got)
	}
	if got := fuseProfile(rep(ui.RGB(0xfc, 0xfc, 0xfd), 40), page); got != nil {
		t.Fatalf("和主色每通道只差 1：看不出，不出停靠点 %v", got)
	}
	// 工具栏上的图标、分隔线：不到 3 格的段并进旁边
	if got := fuseProfile(rep(dark, 12, blue, 1, dark, 9, white, 2, dark, 16), dark); got != nil {
		t.Fatalf("短段不该留下停靠点 %v", got)
	}
	if got := fuseProfile(rep(blue, 2, dark, 10, white, 28), dark); len(got) != 4 || got[0].c != dark {
		t.Fatalf("开头的短段并进后面那段 %v", got)
	}
	// 图片 / 花纹：段太多，改成等距的平均色
	var busy []ui.Color
	for i := range 120 {
		busy = append(busy, []ui.Color{dark, white, blue}[(i/3)%3])
	}
	got = fuseProfile(busy, dark)
	if len(got) != fuseBlurStops {
		t.Fatalf("花纹边应是 %d 个等距的平均色：%d 个", fuseBlurStops, len(got))
	}
	// 平缓的渐变：停靠点的颜色一路变亮
	var ramp []ui.Color
	for i := range 128 {
		ramp = append(ramp, ui.RGB(uint8(i*2), uint8(i*2), uint8(i*2)))
	}
	got = fuseProfile(ramp, dark)
	for i := 1; i < len(got); i++ {
		if got[i].at < got[i-1].at || got[i].c.R < got[i-1].c.R {
			t.Fatalf("渐变边的停靠点应按位置递增、一路变亮：%v", got)
		}
	}
	for _, cells := range [][]ui.Color{busy, ramp, rep(dark, 10, white, 30), rep(dark, 3, white, 3, blue, 3, dark, 3, white, 3, blue, 3, dark, 3, white, 3, blue, 3, dark, 3)} {
		stops := fuseBandStops(fuseProfile(cells, dark), 560, 32, 32, dark, white, 1)
		if len(stops) > fuseStopsMax || stops[0].At != 0 || stops[len(stops)-1].At != 1 {
			t.Fatalf("一条带子的停靠点应从 0 到 1、不超过 %d 个：%d 个", fuseStopsMax, len(stops))
		}
		for i := 1; i < len(stops); i++ {
			if stops[i].At < stops[i-1].At {
				t.Fatalf("停靠点的位置不能回头：%v", stops)
			}
		}
	}
}

// 四条边颜色不一样的窗口（上沿深色标签栏，左边上半深、下半白，右边和下边是白页面）：外框四条带子各照着挨着的那条边画，
// 角上不出接缝；侧脊和外框右边那条带子同一套颜色；轨道和侧脊上的东西各按所在那一处的底色配前景色。
func TestFuseGradedRender(t *testing.T) {
	a, _, h, _ := fuseTestApp(t, "一", "二", "三")
	dark, white := ui.RGB(0x1c, 0x1c, 0x1e), ui.RGB(0xff, 0xff, 0xff)
	h.tintOK, h.tint = true, dark
	h.edges[fuseEdgeLeft] = []fuseStop{{0, dark}, {0.45, dark}, {0.55, white}, {1, white}}
	h.edges[fuseEdgeRight] = []fuseStop{{0, white}}
	h.edges[fuseEdgeBottom] = []fuseStop{{0, white}}
	a.fuseEnterTarget()
	f := a.fuse
	if f.cur.tint != dark || len(f.cur.edge[fuseEdgeLeft]) != 4 {
		t.Fatalf("各边的颜色应记在窗口上：%+v", f.cur.edge)
	}
	const w, hh = 900, 560
	for _, appDark := range []bool{false, true} {
		fr := ui.NewTester(a.fuseFrameView, w, hh)
		settled(fr, appDark)
		stage := fuseStage(w, hh)
		right := stage.X + stage.Width + 3 // 舞台和侧脊之间那一条里
		for _, c := range []struct {
			name string
			x, y int
			want ui.Color
		}{
			{"上边那条带子中段", 400, 3, dark},
			{"下边那条带子中段", 400, hh - 4, white},
			{"左边（轨道）上段", 3, 120, dark}, // 贴着轨道外沿取：总览移到顶上后图标列下移，x=22 会落在图标上
			{"左边（轨道）下段", 22, 440, white},
			{"右边那条带子中段", right, 280, white},
			{"左上角（轨道上方）", 22, 3, dark},
			{"右上角（侧脊上方）", w - 20, 3, dark},
			{"右边带子最上面：接着上边带子的颜色", right, fusePad + 1, dark},
			{"左下角（轨道下方）", 22, hh - 4, white},
		} {
			if got := pxAt(fr, w, c.x, c.y); !fuseColorNear(got, c.want, 14) { // 右边带子最上面那一点已经往白走了 1.5pt
				t.Errorf("%s = %v，应为 %v（Toskr dark=%v）", c.name, got, c.want, appDark)
			}
		}
		if mid := pxAt(fr, w, 450, 3); !fuseColorNear(mid, dark, 14) { // 四边的移动抓手已去掉（用户 2026-12-15），中段就是底带
			t.Errorf("上沿中段应是深色底带，不再有抓手：%v", mid)
		}
		if got := pxAt(fr, w, 450, 280); got.A != 0 {
			t.Fatalf("舞台应是洞：%v", got)
		}
		// 左边带子上的过渡：交界处的颜色在两者之间
		if mid := pxAt(fr, w, 22, fusePad+32+(stage.Height-64)/2); fuseColorNear(mid, dark, 20) || fuseColorNear(mid, white, 20) {
			t.Errorf("左边带子交界处应在深、白之间：%v", mid)
		}
		sp := ui.NewTester(a.panelView, fuseSpineW, stage.Height)
		settled(sp, appDark)
		for _, y := range []int{1, 20, 60, 280, stage.Height - 2} {
			if got, want := pxAt(sp, fuseSpineW, 3, y), pxAt(fr, w, right, fusePad+y); !fuseColorNear(got, want, 6) {
				t.Errorf("侧脊离上沿 %d 处 = %v，外框右边带子同一处 = %v（Toskr dark=%v）", y, got, want, appDark)
			}
		}
	}
	// 前景色按所在那一处的底色配：轨道上段是深底配白，下段是白底配黑；侧脊整条白底配黑，只有最上面一点接着深色
	set, stageH := fuseTints{key: f.cur.tint, edge: f.cur.edge}, float32(hh-2*fusePad)
	if fuseInkOn(fuseSideAt(set, fuseEdgeLeft, stageH, 30)).fg != white || fuseInkOn(fuseSideAt(set, fuseEdgeLeft, stageH, 500)).fg != ui.RGB(0, 0, 0) {
		t.Fatal("轨道上段应配白、下段应配黑")
	}
	if fuseInkOn(fuseSideAt(set, fuseEdgeRight, stageH, 280)).fg != ui.RGB(0, 0, 0) || fuseSideAt(set, fuseEdgeRight, stageH, 0) != dark {
		t.Fatal("侧脊中段应配黑；最上面接着上边带子的深色")
	}
	// 换到四边一个颜色的窗口：渐变着过去，到头是整个一个颜色
	fr := ui.NewTester(a.fuseFrameView, w, hh)
	fr.Frame()
	blue := ui.RGB(0x58, 0x9e, 0xe7)
	a.fuseSetTint(f.cur, fuseTints{key: blue})
	fr.Frame()
	fr.Advance(fuseTintFade.Duration / 2)
	fr.Frame()
	if mid := pxAt(fr, w, 22, 440); fuseColorNear(mid, white, 8) || fuseColorNear(mid, blue, 8) {
		t.Fatalf("换色到一半，轨道下段应在白和蓝之间：%v", mid)
	}
	fr.Advance(time.Second)
	fr.Frame()
	for _, p := range [][2]int{{22, 440}, {3, 120}, {400, hh - 4}, {400, 3}} {
		if got := pxAt(fr, w, p[0], p[1]); !fuseColorNear(got, blue, 2) {
			t.Fatalf("换完应整个是新颜色：%v 处 %v", p, got)
		}
	}
}

// 浅色侧栏一直通到顶的窗口（Alma：侧栏 #f2f2f4、页面 #fdfdfe）：轨道和左上、左下角要是侧栏色。
// 用户 2026-12-15 截图：轨道按主色画成 #fdfdfe，和窗口左缘差 11 个色阶，接缝一眼可见。各边颜色走真实的 fuseProfile。
func TestFuseLightSidebarSeam(t *testing.T) {
	a, _, h, _ := fuseTestApp(t, "一", "二", "三")
	side, page := ui.RGB(0xf2, 0xf2, 0xf4), ui.RGB(0xfd, 0xfd, 0xfe)
	rep := func(c ui.Color, n int, more ...any) (out []ui.Color) {
		parts := append([]any{c, n}, more...)
		for i := 0; i < len(parts); i += 2 {
			for range parts[i+1].(int) {
				out = append(out, parts[i].(ui.Color))
			}
		}
		return out
	}
	h.tintOK, h.tint = true, page
	h.edges[fuseEdgeTop] = fuseProfile(rep(side, 27, page, 100), page)
	h.edges[fuseEdgeBottom] = fuseProfile(rep(side, 27, page, 100), page)
	h.edges[fuseEdgeLeft] = fuseProfile(rep(side, 60), page)
	h.edges[fuseEdgeRight] = fuseProfile(rep(page, 60), page)
	a.fuseEnterTarget()
	const w, hh = 900, 560
	fr := ui.NewTester(a.fuseFrameView, w, hh)
	settled(fr, false)
	for _, c := range []struct {
		name string
		x, y int
		want ui.Color
	}{
		{"轨道外沿上段", 3, 120, side},
		{"轨道外沿下段", 3, 420, side},
		{"左上角（轨道上方）", 22, 3, side},
		{"洞左上圆角里", fuseRailW + 2, fusePad + 2, side},
		{"左下角（轨道下方）", 22, hh - 4, side},
		{"上边带子中段（页面上方）", 500, 3, page},
		{"下边带子中段", 500, hh - 4, page},
	} {
		if got := pxAt(fr, w, c.x, c.y); !fuseColorNear(got, c.want, 3) {
			t.Errorf("%s = %v，应为 %v", c.name, got, c.want)
		}
	}
}

// 外框刚出现的头两拍不画、第 2 拍起淡进来：实机不这样做时 38 次进入里 6 次外框一直是空的，改成淡入后 60 次里 0 次
// （原因见 fuseTick 里的说明，是推断）。没有真窗口时（无头）一开始就是画出来的。
func TestFuseFrameFadesIn(t *testing.T) {
	a, _, h, _ := fuseTestApp(t, "一")
	tint := ui.RGB(0x20, 0x5c, 0x9e)
	h.tintOK, h.tint = true, tint
	a.fuseEnterTarget()
	f := a.fuse
	if f.age != fuseFreshTicks {
		t.Fatalf("没有真窗口时外框一开始就该是画出来的：age=%d", f.age)
	}
	const w, hh = 900, 560
	f.age = 0 // 真窗口刚显示出来时
	fr := ui.NewTester(a.fuseFrameView, w, hh)
	settled(fr, false)
	if got := pxAt(fr, w, 450, 3); got.A != 0 {
		t.Fatalf("头两拍外框不该画出来：%v", got)
	}
	a.fuseTick()
	if f.age != 1 {
		t.Fatalf("每拍数一下：age=%d", f.age)
	}
	a.fuseTick()
	fr.Frame()
	fr.Advance(fuseFormIn.Duration / 2)
	fr.Frame()
	if mid := pxAt(fr, w, 450, 3); mid.A == 0 || mid.A == 255 {
		t.Fatalf("第 2 拍起淡进来，淡到一半应是半透明：%v", mid)
	}
	settled(fr, false)
	if got := pxAt(fr, w, 400, 3); !fuseColorNear(got, tint, 2) || got.A != 255 {
		t.Fatalf("淡完应是外框的颜色 %v：%v", tint, got)
	}
	for range 5 {
		a.fuseTick()
	}
	if f.age != fuseFreshTicks {
		t.Fatalf("数到 %d 为止：age=%d", fuseFreshTicks, f.age)
	}
}

// 双窗并排（用户 2026-12-15 截图：左窗深色 Claude、右窗浅色 Alma，轨道却是 Alma 的浅灰）：轨道挨着左窗，按左窗左边的颜色画；
// 右边带子和侧脊挨着右窗，按右窗右边的颜色画；上下带子左段跟左窗、右段跟右窗；两窗之间的缝和里侧圆角（底板）各跟各的。
// 并排里换焦点，外框颜色不跟着翻。
func TestFuseSplitTintSides(t *testing.T) {
	a, _ := splitTestApp(t)
	f := a.fuse
	l, r := f.slots[0], f.slots[1]
	a.fuseStartSplit(f, l, r)
	fuseTicks(a, 8)
	if f.split == nil {
		t.Fatal("应已并排")
	}
	dark, side, page := ui.RGB(0x27, 0x23, 0x2a), ui.RGB(0xf2, 0xf2, 0xf4), ui.RGB(0xfd, 0xfd, 0xfe)
	rowR := []fuseStop{{0, side}, {0.3, side}, {0.36, page}, {1, page}} // 右窗：左边 30% 是侧栏，其余是页面
	l.tint, l.edge, l.tinted, l.stale = dark, [4][]fuseStop{}, true, false
	r.tint, r.edge, r.tinted, r.stale = page, [4][]fuseStop{fuseEdgeTop: rowR, fuseEdgeBottom: rowR, fuseEdgeLeft: {{0, side}}}, true, false
	w, hh := f.frame.Width, f.frame.Height
	stage := fuseStage(w, hh)
	lf, rf := f.split.frames[0], f.split.frames[1]
	vx := func(x float64) int { return stage.X + int(x-f.stage.X) } // 屏上横坐标 → 外框里的
	rAt := func(at float64) int { return vx(rf.X + fuseTintSkip + at*(rf.W-2*fuseTintSkip)) }
	for _, cur := range []*fuseSlot{l, r} {
		a.fuseSetCur(cur, "测试")
		fr := ui.NewTester(a.fuseFrameView, w, hh)
		settled(fr, false)
		for _, c := range []struct {
			name string
			x, y int
			want ui.Color
		}{
			{"轨道外沿上段", 3, 120, dark},
			{"轨道外沿下段", 3, hh - 120, dark},
			{"左上角（轨道上方）", 22, 3, dark},
			{"洞左上圆角里", stage.X + 2, stage.Y + 2, dark},
			{"上边带子、左窗上方", vx(lf.X + lf.W/2), 3, dark},
			{"下边带子、左窗下方", vx(lf.X + lf.W/2), hh - 4, dark},
			{"上边带子、右窗侧栏上方", rAt(0.15), 3, side},
			{"上边带子、右窗页面上方", rAt(0.8), 3, page},
			{"下边带子、右窗页面下方", rAt(0.8), hh - 4, page},
			{"右边带子中段", stage.X + stage.Width + 3, hh / 2, page},
			{"右上角（侧脊上方）", w - 20, 3, page},
		} {
			if got := pxAt(fr, w, c.x, c.y); !fuseColorNear(got, c.want, 3) {
				t.Errorf("当前窗口=%d：%s = %v，应为 %v", cur.ID, c.name, got, c.want)
			}
		}
		sp := ui.NewTester(a.panelView, fuseSpineW, stage.Height)
		settled(sp, false)
		if got := pxAt(sp, fuseSpineW, 3, stage.Height/2); !fuseColorNear(got, page, 3) {
			t.Errorf("当前窗口=%d：侧脊中段 = %v，应是右窗右边的颜色 %v", cur.ID, got, page)
		}
		mw, mh := int(f.stage.W), int(f.stage.H)
		mt := ui.NewTester(a.fuseMatView, mw, mh)
		settled(mt, false)
		gap := int((lf.X+lf.W+rf.X)/2 - f.stage.X)
		if got := pxAt(mt, mw, gap-2, mh/2); !fuseColorNear(got, dark, 3) {
			t.Errorf("当前窗口=%d：缝的左半（左窗右边）= %v，应为 %v", cur.ID, got, dark)
		}
		if got := pxAt(mt, mw, gap+2, mh/2); !fuseColorNear(got, side, 3) {
			t.Errorf("当前窗口=%d：缝的右半（右窗左边）= %v，应为 %v", cur.ID, got, side)
		}
	}
}

// 并排换了两侧的宽度：颜色是按铺满舞台时取的，各边沿途的位置对不上——停稳后两侧按各自的新位置各取一次，之后不再取；
// 结束并排后当前窗口回到满宽，再取一次。取不到色（没有授权）也只试一次，不每拍重试（每取一次菜单栏紫点亮十几秒）。
func TestFuseSplitTintResample(t *testing.T) {
	for _, ok := range []bool{true, false} {
		a, h := splitTestApp(t)
		h.tint, h.tintOK = ui.RGB(0x19, 0x19, 0x19), ok
		f := a.fuse
		l, r := f.slots[0], f.slots[1]
		fuseTicks(a, 10)
		before := h.tints
		a.fuseStartSplit(f, l, r)
		fuseTicks(a, 40)
		if f.split == nil || h.tints != before+2 {
			t.Fatalf("取得到=%v：并排停稳后两侧应各取一次，取了 %d 次", ok, h.tints-before)
		}
		for i, s := range f.split.slots {
			if s.tintW != f.split.frames[i].W {
				t.Fatalf("取得到=%v：第 %d 侧应按并排后的宽 %.0f 取，记的是 %.0f", ok, i, f.split.frames[i].W, s.tintW)
			}
		}
		fuseTicks(a, 300)
		if h.tints != before+2 {
			t.Fatalf("取得到=%v：并排停稳后不应再取：又取了 %d 次", ok, h.tints-before-2)
		}
		// 用户叫「重新取色」：当前窗口按它在并排里的位置取，另一侧停稳后接着取
		f.cur.tintW = 0
		a.fuseResample()
		if h.tints != before+3 || f.cur.tintW != f.split.frames[slices.Index(f.split.slots[:], f.cur)].W {
			t.Fatalf("取得到=%v：重新取色应按并排里的宽取当前窗口：取了 %d 次，宽 %.0f", ok, h.tints-before, f.cur.tintW)
		}
		fuseTicks(a, 40)
		if h.tints != before+4 {
			t.Fatalf("取得到=%v：重新取色后另一侧也应再取一次：取了 %d 次", ok, h.tints-before)
		}
		before += 2
		a.fuseEndSplit()
		fuseTicks(a, 40)
		if h.tints != before+3 || f.cur.tintW != f.stage.W {
			t.Fatalf("取得到=%v：结束并排后当前窗口应按满宽再取一次：共取 %d 次，宽 %.0f / %.0f", ok, h.tints-before, f.cur.tintW, f.stage.W)
		}
		fuseTicks(a, 300)
		if h.tints != before+3 {
			t.Fatalf("取得到=%v：结束并排后不应再取", ok)
		}
	}
}

// 并排里拖着分隔条停一下：鼠标还按着，不取色；松手停稳后才按新宽度取
func TestFuseSplitTintWaitsForRelease(t *testing.T) {
	a, h := splitTestApp(t)
	h.tint, h.tintOK = ui.RGB(0x19, 0x19, 0x19), true
	f := a.fuse
	fuseTicks(a, 10)
	for _, s := range f.slots { // 两侧都取到过色：换焦点本身不排取色，只看并排换宽度这一条
		s.tinted, s.stale = true, false
	}
	before := h.tints
	down := true
	old := fuseMouseDown
	fuseMouseDown = func() bool { return down }
	t.Cleanup(func() { fuseMouseDown = old })
	a.fuseStartSplit(f, f.slots[0], f.slots[1])
	fuseTicks(a, 40)
	if f.split == nil || h.tints != before {
		t.Fatalf("按着鼠标时不应取色：取了 %d 次", h.tints-before)
	}
	down = false
	fuseTicks(a, 40)
	if h.tints != before+2 {
		t.Fatalf("松手停稳后两侧应各取一次：取了 %d 次", h.tints-before)
	}
}

// 两侧停靠点都很多：每侧各自等距重取，不超过一条渐变的上限；缝两边仍是各自的颜色，不被抹成一段渐变
func TestFuseSplitRowThin(t *testing.T) {
	stage := macos.Rect{X: 100, Y: 40, W: 1200, H: 800}
	lf, rf := macos.Rect{X: 100, Y: 40, W: 597, H: 800}, macos.Rect{X: 703, Y: 40, W: 597, H: 800}
	end, start := ui.RGB(0x10, 0x10, 0x10), ui.RGB(0xf0, 0xf0, 0xf0)
	many := func(a, b, last ui.Color, first bool) []fuseStop {
		out := make([]fuseStop, 20)
		for i := range out {
			c := a
			if i%2 == 1 {
				c = b
			}
			out[i] = fuseStop{float32(i) / 19, c}
		}
		if first {
			out[0].c = last
		} else {
			out[19].c = last
		}
		return out
	}
	ls := many(ui.RGB(0x30, 0x20, 0x20), ui.RGB(0x20, 0x30, 0x20), end, false)
	rs := many(ui.RGB(0xd0, 0xe0, 0xd0), ui.RGB(0xe0, 0xd0, 0xd0), start, true)
	row := fuseSplitRow([][]fuseStop{ls, rs}, []macos.Rect{lf, rf}, stage)
	if len(row)+4 > fuseStopsMax {
		t.Fatalf("加上两头应不超过 %d 个停靠点：%d 个", fuseStopsMax, len(row)+4)
	}
	pos := func(x float64) float32 { return float32((x - stage.X - fuseTintSkip) / (stage.W - 2*fuseTintSkip)) }
	if got := fuseStopAt(row, pos(lf.X+lf.W-2)); got != end {
		t.Errorf("缝左边应是左窗最右的颜色 %v：%v", end, got)
	}
	if got := fuseStopAt(row, pos(rf.X+2)); got != start {
		t.Errorf("缝右边应是右窗最左的颜色 %v：%v", start, got)
	}
}
