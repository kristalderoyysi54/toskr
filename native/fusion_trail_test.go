package main

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/egoist/mygo"
	"github.com/egoist/mygo/ui"

	"github.com/toskr/native/internal/macos"
)

// 进出融合的色块：飞到一半时看得见色块（各自的颜色），飞完撤掉。浅色 / 深色截图目检。
func TestFuseTrailView(t *testing.T) {
	a := &app{}
	l := &fuseTrailLayer{area: mygo.Rectangle{Width: 900, Height: 600}}
	tt := ui.NewTester(func(c *ui.Context) { a.fuseTrailView(c, l) }, 900, 600)
	start := tt.Now()
	l.blocks = []fuseTrailBlock{
		{from: macos.Rect{X: 40, Y: 40, W: 260, H: 180}, to: macos.Rect{X: 300, Y: 120, W: 560, H: 440}, tint: ui.RGB(217, 119, 87), tinted: true, start: start},
		{from: macos.Rect{X: 60, Y: 380, W: 220, H: 160}, to: macos.Rect{X: 300, Y: 120, W: 560, H: 440}, tint: ui.RGB(58, 66, 133), tinted: true, start: start.Add(fuseTrailStagger)},
	}
	tt.Advance(fuseTrailFly / 2)
	tt.Frame()
	if p := tt.Image().RGBAAt(300, 200); p.A == 0 {
		t.Fatal("飞到一半应画着色块", p)
	}
	dir := os.Getenv("TOSKR_SHOT_DIR")
	for _, dark := range []bool{false, true} {
		tt.SetDark(dark)
		tt.Frame()
		if dir != "" {
			save(t, filepath.Join(dir, "fuse-trail-"+map[bool]string{false: "light", true: "dark"}[dark]+".png"), tt.Image())
		}
	}
	tt.Advance(fuseTrailFly + fuseTrailStagger)
	tt.Frame()
	if p := tt.Image().RGBAAt(300, 200); p.A != 0 {
		t.Fatal("飞完应撤掉", p)
	}
}
