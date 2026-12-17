package main

import (
	"image"
	"image/color"
	"image/draw"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"

	"github.com/toskr/native/internal/macos"
)

// 左栏放得下 16 个：第 17 个不收；按住 ⌘ 只有前 9 项出编号（⌘0 是总览，第 10 项起没有按键）；总览列得出全部 16 个。
func TestFuseSixteenSlots(t *testing.T) {
	a, _, h, now := fuseTestApp(t)
	a.fuseEnterTarget()
	f := a.fuse
	for id := uint32(20); len(f.slots) < fuseMaxSlots; id++ {
		fuseAddWin(a, h, id, int32(id), "App"+string(rune('A'+id-20)), fuseWinB)
		a.fuseEnterTarget()
	}
	if len(f.slots) != 16 {
		t.Fatalf("应放得下 16 个，现有 %d", len(f.slots))
	}
	fuseAddWin(a, h, 60, 60, "Late", fuseWinC)
	a.fuseEnterTarget()
	if len(f.slots) != 16 || f.has(60) || a.hudKind != "warn" {
		t.Fatalf("第 17 个不应收：%d 个 hud=%s", len(f.slots), a.hudKind)
	}
	fuseTicks(a, fuseSettleTicks)

	old := heldMods
	heldMods = func() uint64 { return macos.FlagCommand }
	t.Cleanup(func() { heldMods = old })
	prev := fuseOverviewImage
	t.Cleanup(func() { fuseOverviewImage = prev })
	fuseCanCapture = func() bool { return true }
	fuseOverviewImage = func(id uint32, _ int32) (*image.NRGBA, string) {
		im := image.NewNRGBA(image.Rect(0, 0, 480, 300))
		hue := uint8(id * 37)
		draw.Draw(im, im.Bounds(), image.NewUniform(color.NRGBA{R: 90 + hue/3, G: 120, B: 200 - hue/3, A: 255}), image.Point{}, draw.Src)
		return im, ""
	}
	dir := os.Getenv("TOSKR_SHOT_DIR")
	for _, dark := range []bool{false, true} {
		name := map[bool]string{true: "dark", false: "light"}[dark]
		tt := ui.NewTester(a.fuseFrameView, 1080, 675)
		settled(tt, dark)
		a.fuseTick()
		*now = now.Add(300 * time.Millisecond)
		a.fuseTick()
		settled(tt, dark)
		if !f.showNumbers {
			t.Fatal("按住 ⌘ 应出编号")
		}
		if f.overview != nil {
			t.Fatal("测试前提：总览没开")
		}
		if !tt.HasText("9") || tt.HasText("10") || tt.HasText("15") {
			t.Fatalf("只有前 9 项有编号：%v", tt.Texts())
		}
		if dir != "" {
			save(t, filepath.Join(dir, "fusion-16-rail-"+name+".png"), tt.Image())
		}
		a.fuseToggleOverview(f)
		tt.Advance(time.Second)
		settled(tt, dark)
		if f.overview == nil || !tt.HasText("AppO") || !tt.HasText("⌘9") || tt.HasText("⌘10") || tt.HasText("⌘16") {
			t.Fatalf("总览应列出第 16 个窗口、编号只到 ⌘9：%v", tt.Texts())
		}
		if dir != "" {
			save(t, filepath.Join(dir, "fusion-16-overview-"+name+".png"), tt.Image())
		}
		a.fuseToggleOverview(f)
		tt.Advance(time.Second)
	}
}
