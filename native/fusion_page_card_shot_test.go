package main

import (
	"image"
	"image/draw"
	"os"
	"path/filepath"
	"testing"

	"github.com/egoist/mygo/ui"

	"github.com/toskr/native/internal/store"
)

// 单页卡片的渲染图：中英文 × 浅深色，放在外框里看；TOSKR_SHOT_DIR 落盘目检。
func TestPageCardShots(t *testing.T) {
	dir := os.Getenv("TOSKR_SHOT_DIR")
	if dir == "" {
		t.Skip()
	}
	a, _ := cardTestApp(t)
	f := a.fuse
	W, H := f.frame.Width, f.frame.Height
	slot := fuseSpineSlot(W, H)
	w := a.fuseCardWindow(f)
	t.Cleanup(func() { setLanguage("zh", nil) })
	for _, lang := range []string{"zh", "en"} {
		a.patchSettings(func(s *store.Settings) { s.Language = lang })
		setLanguage(lang, nil)
		for _, dark := range []bool{false, true} {
			fr := ui.NewTester(a.fuseFrameView, W, H)
			fr.SetScale(2)
			pn := ui.NewTester(a.panelView, w.Width, w.Height)
			pn.SetScale(2)
			settled(pn, dark)
			for _, icon := range []string{"clipboard-list", "notebook-pen", "list-todo", "inbox"} {
				a.fuseCardTap(icon, func() { t.Fatal("放得下") })
				f.card.pin = icon == "inbox"
				settled(pn, dark)
				settled(fr, dark)
				out := image.NewRGBA(image.Rect(0, 0, 2*W, 2*H))
				bg := image.Uniform{C: map[bool]image.Image{false: image.White, true: image.Black}[dark].At(0, 0)}
				draw.Draw(out, out.Bounds(), &bg, image.Point{}, draw.Src)
				draw.Draw(out, out.Bounds(), fr.Image(), image.Point{}, draw.Over)
				x := 2 * (slot.X + slot.Width - w.Width)
				draw.Draw(out, image.Rect(x, 2*slot.Y, x+2*w.Width, 2*(slot.Y+slot.Height)), pn.Image(), image.Point{}, draw.Over)
				crop := out.SubImage(image.Rect(x-120, 0, 2*W, 2*H))
				save(t, filepath.Join(dir, "card-"+icon+"-"+lang+map[bool]string{false: "-light", true: "-dark"}[dark]+".png"), crop)
			}
			a.fuseCardClose("截图")
		}
	}
}
