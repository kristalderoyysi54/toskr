package main

import (
	"image"
	"image/color"
	"image/draw"
	"math"
	"slices"
	"testing"

	"github.com/egoist/mygo/ui"

	"github.com/toskr/native/internal/macos"
	"github.com/toskr/native/internal/shot"
	"github.com/toskr/native/internal/store"
)

// 800×600pt @2x 的一块屏：灰桌面上一扇蓝窗口（进程 7，圆角 12），它开着一个绿色菜单；
// 右下角被进程 9 的红窗口压住一块。soloGrab 换成假的：窗口自己的画面是另一种蓝。
var (
	soloDesk, soloWin, soloMenu, soloTop = color.RGBA{200, 200, 200, 255}, color.RGBA{0, 0, 200, 255}, color.RGBA{0, 180, 0, 255}, color.RGBA{200, 0, 0, 255}
	soloLive                             = color.RGBA{0, 90, 200, 255}
	soloT, soloC                         = shot.Rect{X: 100, Y: 100, W: 500, H: 400}, shot.Rect{X: 450, Y: 350, W: 300, H: 200}
)

func soloTest(t *testing.T) (*app, *shotDisplay, *ui.Tester) {
	t.Helper()
	a, _ := testApp(t)
	img := image.NewRGBA(image.Rect(0, 0, 1600, 1200))
	fill := func(r shot.Rect, c color.RGBA) {
		draw.Draw(img, image.Rect(int(r.X*2), int(r.Y*2), int((r.X+r.W)*2), int((r.Y+r.H)*2)), image.NewUniform(c), image.Point{}, draw.Src)
	}
	fill(shot.Rect{W: 800, H: 600}, soloDesk)
	fill(soloT, soloWin)
	fill(shot.Rect{X: 150, Y: 150, W: 80, H: 100}, soloMenu)
	fill(soloC, soloTop)
	oldGrab, oldBounds := soloGrab, soloBounds
	t.Cleanup(func() { soloGrab, soloBounds = oldGrab, oldBounds })
	soloBounds = func(uint32) (macos.Rect, bool) {
		return macos.Rect{X: soloT.X, Y: soloT.Y, W: soloT.W, H: soloT.H}, true
	}
	soloGrab = func(id uint32, r macos.Rect, pw, ph int, below bool) *image.RGBA {
		if id != 70 {
			t.Fatalf("取错了窗口 %d", id)
		}
		m := image.NewRGBA(image.Rect(0, 0, pw, ph))
		for y := range ph {
			for x := range pw {
				gx, gy := r.X+(float64(x)+.5)*r.W/float64(pw), r.Y+(float64(y)+.5)*r.H/float64(ph)
				if below || inRound(gx, gy, soloT, 12) {
					m.SetRGBA(x, y, soloLive)
				}
			}
		}
		return m
	}
	d := &shotDisplay{W: 800, H: 600, pxW: 1600, pxH: 1200, sx: 2, sy: 2, img: img, bm: ui.NewBitmap(img), windows: []shot.Rect{soloC, soloT}, order: []int{1, 2}}
	a.shot = &shotSession{displays: []*shotDisplay{d}, done: make(chan struct{}), front: "Safari", wins: []macos.WinRect{
		{X: 150, Y: 150, W: 80, H: 100, ID: 71, PID: 7, Layer: 101},
		{X: soloC.X, Y: soloC.Y, W: soloC.W, H: soloC.H, ID: 90, PID: 9, Named: true, Snap: true},
		{X: soloT.X, Y: soloT.Y, W: soloT.W, H: soloT.H, ID: 70, PID: 7, Named: true, Snap: true},
	}}
	tt := ui.NewTester(func(c *ui.Context) { a.shotView(c, d) }, 800, 600)
	tt.Frame()
	return a, d, tt
}

func inRound(x, y float64, r shot.Rect, rad float64) bool {
	dx := math.Max(math.Max(r.X+rad-x, x-(r.X+r.W-rad)), 0)
	dy := math.Max(math.Max(r.Y+rad-y, y-(r.Y+r.H-rad)), 0)
	return math.Hypot(dx, dy) <= rad
}

// soloShot：出图，返回存下来的那张。
func soloShot(t *testing.T, a *app, d *shotDisplay) *image.RGBA {
	t.Helper()
	a.shotConfirm(d, shotSave, "")
	raw, err := a.store.LoadImage(a.store.Section(store.SectionClipboard)[0].ImageFile)
	if err != nil {
		t.Fatal(err)
	}
	m, err := decodePNG(raw)
	if err != nil {
		t.Fatal(err)
	}
	return asRGBA(m)
}

// 图里屏幕坐标 (x, y) 处的颜色。
func soloAt(m *image.RGBA, x, y float64) color.RGBA {
	return m.RGBAAt(int((x-soloT.X)*2), int((y-soloT.Y)*2))
}

func click(tt *ui.Tester, x, y float32) {
	tt.Move(x, y)
	tt.Frame()
	tt.Press(x, y)
	tt.Release(x, y)
	tt.Frame()
}

// 单击窗口：压着它的红窗口不进图，它自己开着的菜单还在，没被挡住的地方就是当时看到的，圆角外透明。
func TestShotSoloWindow(t *testing.T) {
	a, d, tt := soloTest(t)
	click(tt, 300, 300)
	if d.ed.sel == nil || *d.ed.sel != soloT || d.ed.solo == nil {
		t.Fatalf("应选中整扇窗口 %+v", d.ed.sel)
	}
	if r := d.ed.solo.radius; r < 10 || r > 14 {
		t.Fatalf("圆角量成了 %.1f", r)
	}
	m := soloShot(t, a, d)
	for _, x := range []struct {
		what string
		x, y float64
		want color.RGBA
	}{{"被挡住的地方", 560, 460, soloLive}, {"红窗口的投影", 420, 400, soloLive}, {"没被挡住的地方", 300, 300, soloWin}, {"它自己的菜单", 180, 200, soloMenu},
		{"左上角", 100, 100, color.RGBA{}}, {"右下角", 599.5, 499.5, color.RGBA{}}, {"上边中间", 300, 100, soloWin}} {
		if got := soloAt(m, x.x, x.y); got != x.want {
			t.Errorf("%s 是 %v，应为 %v", x.what, got, x.want)
		}
	}
}

// 换成拖框、取消、挪了选区：拖框照旧按屏幕原样；挪动后四角不再透明；取消后画面放回原样，⌘Z 找回时又贴上。
func TestShotSoloChanges(t *testing.T) {
	_, d, tt := soloTest(t)
	before := slices.Clone(d.img.Pix)
	click(tt, 300, 300)
	tt.Key(0, ui.KeyLeft)
	tt.Frame()
	tt.Key(0, ui.KeyRight)
	tt.Key(0, ui.KeyRight)
	tt.Frame()
	if d.ed.sel.X != 101 {
		t.Fatalf("方向键微调 %+v", d.ed.sel)
	}
	m := renderShot(d, *d.ed.sel, nil, shotFrame{})
	if c := m.RGBAAt(0, 0); c.A != 255 {
		t.Fatalf("挪过的选区四角不该透明 %v", c)
	}
	if c := m.RGBAAt((560-101)*2, (460-100)*2); c != soloLive {
		t.Fatalf("压着的窗口不该又冒出来 %v", c)
	}

	d.ed.setHist(shot.PushShape(d.ed.hist, &shot.Shape{Kind: shot.RectK, X1: 200, Y1: 200, X2: 300, Y2: 260, Color: "#ff0000", Size: 1}))
	tt.Key(0, ui.KeyEscape)
	tt.Frame()
	if d.ed.sel != nil || !slices.Equal(d.img.Pix, before) {
		t.Fatal("取消后冻结画面要放回原样")
	}
	tt.Key(ui.Cmd, ui.KeyZ)
	tt.Frame()
	if d.ed.sel == nil || d.img.RGBAAt(560*2, 460*2) != soloLive {
		t.Fatalf("找回后应还是那扇窗口自己 %+v", d.ed.sel)
	}
	tt.Key(0, ui.KeyEscape)
	tt.Frame()
	d.ed.cleared = nil
	tt.Frame()

	tt.Move(20, 20) // 先离开：放大镜在光标右下方，直接跳进去按下会落在放大镜上
	tt.Frame()
	dragOn(tt, 420, 340, 590, 490) // 拖框：红窗口照样在
	if d.ed.sel == nil || d.ed.solo != nil || !slices.Equal(d.img.Pix, before) {
		t.Fatal("拖框按屏幕原样截")
	}
	if c := renderShot(d, *d.ed.sel, nil, shotFrame{}).RGBAAt((560-420)*2, (460-340)*2); c != soloTop {
		t.Fatalf("拖框里红窗口应在 %v", c)
	}
}

// 取不到窗口自己的画面、窗口挪走了：退回按屏幕原样截那一块。
func TestShotSoloFallback(t *testing.T) {
	for name, set := range map[string]func(){
		"不让截": func() { soloGrab = func(uint32, macos.Rect, int, int, bool) *image.RGBA { return nil } },
		"挪走了": func() { soloBounds = func(uint32) (macos.Rect, bool) { return macos.Rect{X: 1}, true } },
		"关掉了": func() { soloBounds = func(uint32) (macos.Rect, bool) { return macos.Rect{}, false } },
	} {
		a, d, tt := soloTest(t)
		set()
		click(tt, 300, 300)
		if d.ed.sel == nil || *d.ed.sel != soloT || d.ed.solo != nil {
			t.Fatalf("%s：选区 %+v 单独 %v", name, d.ed.sel, d.ed.solo != nil)
		}
		if m := soloShot(t, a, d); soloAt(m, 560, 460) != soloTop || soloAt(m, 100, 100).A != 255 {
			t.Fatalf("%s：应按屏幕原样", name)
		}
	}
}

// 按 R：上次截的是整扇窗口，这次还是只截它自己；窗口重开过、编号变了也认得。
func TestShotSoloAgain(t *testing.T) {
	a, d, tt := soloTest(t)
	click(tt, 300, 300)
	a.shotConfirm(d, shotSave, "")
	last := a.shotLast
	a, d, tt = soloTest(t)
	a.shotLast = last
	tt.Frame()
	tt.Key(0, ui.KeyR)
	tt.Frame()
	if d.ed.sel == nil || *d.ed.sel != soloT || d.ed.solo == nil {
		t.Fatalf("按 R 应又只截那扇窗口 %+v", d.ed.sel)
	}
}

// 哪些算「压在上面」：别的应用的窗口、同一应用的另一扇窗口、程序坞占着的边；它自己的菜单气泡、菜单栏、铺满整屏的透明底板不算。
func TestShotSoloCovers(t *testing.T) {
	win := macos.WinRect{X: 100, Y: 100, W: 500, H: 400, PID: 7, Named: true, Snap: true}
	for name, x := range map[string]struct {
		o    macos.WinRect
		want int
	}{
		"别的应用":    {macos.WinRect{X: 450, Y: 350, W: 300, H: 200, PID: 9}, 1},
		"同一应用另一扇": {macos.WinRect{X: 450, Y: 350, W: 300, H: 200, PID: 7, Named: true}, 1},
		"它的气泡":    {macos.WinRect{X: 450, Y: 350, W: 300, H: 200, PID: 7}, 0},
		"它的菜单":    {macos.WinRect{X: 150, Y: 150, W: 80, H: 100, PID: 7, Layer: 101, Named: true}, 0},
		"菜单栏":     {macos.WinRect{W: 800, H: 90, PID: 1, Layer: 24}, 0},
		"透明底板":    {macos.WinRect{W: 800, H: 600, PID: 2, Layer: 20, Named: true}, 0},
		"不挨着":     {macos.WinRect{X: 700, Y: 0, W: 90, H: 60, PID: 9}, 0},
	} {
		d := &shotDisplay{W: 800, H: 600, windows: []shot.Rect{soloT}, order: []int{1}}
		s := &shotSession{wins: []macos.WinRect{x.o, win}}
		if got := s.soloCovers(d, 0); len(got) != x.want {
			t.Errorf("%s：%d 块 %+v", name, len(got), got)
		}
		d.work = shot.Rect{Y: 30, W: 800, H: 430} // 底边 140pt 是程序坞
		if got := s.soloCovers(d, 0); len(got) != x.want+1 || got[len(got)-1] != (shot.Rect{X: 100, Y: 460, W: 500, H: 40}) {
			t.Errorf("%s：程序坞压着的底边 %+v", name, got)
		}
	}
	d := &shotDisplay{W: 800, H: 600, windows: []shot.Rect{soloT}, order: []int{6}}
	many := []macos.WinRect{{}, {}, {}, {}, {}, {}, win}
	for i := range 6 {
		many[i] = macos.WinRect{X: 100 + float64(i)*20, Y: 100, W: 50, H: 50, PID: 9}
	}
	if got := (&shotSession{wins: many}).soloCovers(d, 0); len(got) != 1 || got[0] != soloT {
		t.Errorf("太碎时整扇一次取完 %+v", got)
	}
}
