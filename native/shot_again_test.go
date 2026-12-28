package main

import (
	"math"
	"testing"

	"github.com/egoist/mygo/ui"

	"github.com/toskr/native/internal/shot"
)

// againOn：另起一次截图，同一块屏。
func againOn(t *testing.T, a *app) (*shotDisplay, *ui.Tester) {
	t.Helper()
	_, d, _ := shotTest(t)
	a.shot = &shotSession{displays: []*shotDisplay{d}, done: make(chan struct{}), front: "Safari"}
	tt := ui.NewTester(func(c *ui.Context) { a.shotView(c, d) }, 400, 300)
	tt.Frame()
	return d, tt
}

// 出过一次图之后，再截时标出上次的范围，按 R 选中同一块；拖框照旧。
func TestShotAgain(t *testing.T) {
	a, d, tt := shotTest(t)
	const hint = "上次 280 × 160 · 按"
	if tt.Key(0, ui.KeyR); d.ed.sel != nil || tt.HasText(hint) {
		t.Fatal("还没截过，按 R 没有反应")
	}
	dragOn(tt, 60, 60, 200, 140)
	want := *d.ed.sel
	a.shotConfirm(d, shotSave, "")

	d, tt = againOn(t, a)
	if !tt.HasText(hint) {
		t.Fatalf("应写出上次的范围：%v", tt.Texts())
	}
	tt.Key(0, ui.KeyR)
	tt.Frame()
	if d.ed.sel == nil || *d.ed.sel != want || tt.HasText(hint) {
		t.Fatalf("按 R 应选中上次那一块 %+v，实为 %+v", want, d.ed.sel)
	}
	tt.Key(0, ui.KeyRight) // 选中以后照常微调，记着的那份不跟着变
	tt.Frame()
	a.endShot(true)

	for _, key := range []bool{false, true} { // 上一次是取消的：范围还是出过图的那一块。从说明的字上、键帽上起拖也行
		d, tt = againOn(t, a)
		at, ok := tt.Find(hint)
		if !ok {
			t.Fatalf("应写出上次的范围：%v", tt.Texts())
		}
		x, y := at.X+4, at.Y+at.H/2
		if key {
			x = at.X + at.W + 10
		}
		tt.Press(x, y)
		tt.Move(300, 240)
		tt.Frame()
		if tt.HasText(hint) {
			t.Fatal("拖框时不该再写上次的范围")
		}
		tt.Release(300, 240)
		tt.Frame()
		if d.ed.sel == nil || math.Abs(d.ed.sel.X-float64(x)) > 8 {
			t.Fatalf("从 %.0f, %.0f 起拖照旧 %+v", x, y, d.ed.sel)
		}
		a.endShot(true)
	}

	d, tt = againOn(t, a)
	if tt.Key(0, ui.KeyR); d.ed.sel == nil || *d.ed.sel != want {
		t.Fatalf("取消的那次不该记 %+v", d.ed.sel)
	}
	a.endShot(true)

	d, _ = againOn(t, a) // 换了分辨率：不算数
	d.pxW, d.pxH = 400, 300
	d.sx, d.sy = 1, 1
	tt = ui.NewTester(func(c *ui.Context) { a.shotView(c, d) }, 400, 300)
	tt.Frame()
	if tt.Key(0, ui.KeyR); d.ed.sel != nil || tt.HasText("按") {
		t.Fatalf("屏幕换了就不显示 %+v %v", d.ed.sel, tt.Texts())
	}
}

// 说明和悬停窗口的尺寸标签不叠在一起：上次选的就是这扇窗口时最容易撞上。
func TestShotAgainHintClear(t *testing.T) {
	for _, r := range []shot.Rect{{X: 50, Y: 40, W: 200, H: 120}, {X: 50, Y: 10, W: 200, H: 120}, {X: 330, Y: 40, W: 60, H: 60}} {
		a, d, _ := shotTest(t)
		d.windows = []shot.Rect{r}
		d.ed.sel = &r
		a.keepShotArea(d)
		d.ed.sel = nil
		tt := ui.NewTester(func(c *ui.Context) { a.shotView(c, d) }, 400, 300)
		tt.Move(float32(r.X+r.W/2), float32(r.Y+r.H-4))
		tt.Frame()
		px := shot.ToPixelRect(r, 2, 2, 800, 600)
		size, ok := tt.Find(itoa(int(px.W)) + " × " + itoa(int(px.H)))
		say, ok2 := tt.Find("上次 " + itoa(int(px.W)) + " × " + itoa(int(px.H)) + " · 按")
		if !ok || !ok2 {
			t.Fatalf("%+v：尺寸 %v 说明 %v %v", r, ok, ok2, tt.Texts())
		}
		if size.X < say.X+say.W && say.X < size.X+size.W && size.Y < say.Y+say.H && say.Y < size.Y+size.H {
			t.Fatalf("%+v：说明 %+v 压住了尺寸 %+v", r, say, size)
		}
		if say.X < 0 || say.Y < 0 || say.X+say.W > 400 {
			t.Fatalf("%+v：说明出了屏幕 %+v", r, say)
		}
	}
}
