package main

import (
	"image/color"
	"testing"

	"github.com/toskr/native/internal/macos"
	"github.com/toskr/native/internal/store"
)

// imgSys：⌘C 之后剪贴板里只有一张图片。
type imgSys struct {
	recSys
	png   []byte
	count int
	items []macos.Item
}

func (s *imgSys) ChangeCount() int { return s.count }
func (s *imgSys) Types() []string {
	var out []string
	for _, it := range s.items {
		for k := range it {
			out = append(out, k)
		}
	}
	return out
}
func (s *imgSys) Snapshot() []macos.Item { return s.items }
func (s *imgSys) Write(items []macos.Item, _ bool) int {
	s.items = items
	s.count++
	return s.count
}
func (s *imgSys) PostKey(k uint16, _ uint64) {
	if k == macos.KeyC && s.png != nil {
		s.Write([]macos.Item{{macos.TypePNG: s.png}}, false)
	}
}

func TestTriggerCapturesSelectedImage(t *testing.T) {
	a, tt := testApp(t)
	sys := &imgSys{png: colorPNG(t, 120, 80, color.RGBA{30, 90, 160, 255})}
	sys.front = 42
	a.sys = sys
	before := len(a.store.Section(store.SectionInbox))
	a.onTrigger()
	waitFor(t, func() bool { a.drainUpdates(); return a.hudKind == "added" })
	n := a.store.Section(store.SectionInbox)[0]
	if len(a.store.Section(store.SectionInbox)) != before+1 || n.Kind != "image" || n.ImageW != 120 || n.ImageFile == "" {
		t.Fatalf("%+v", n)
	}
	shotHUD(t, a, "capture-image")

	// 「只划词」没读到：有提示
	st := a.store.Settings()
	st.DoubleTapCaptureOnly = true
	_ = a.store.SetSettings(st)
	sys.png = nil
	a.onTrigger()
	waitFor(t, func() bool { a.drainUpdates(); return a.hudKind == "info" })
	if a.hudText != tr("没读到选中的内容") {
		t.Fatal(a.hudText)
	}
	tt.Frame()
}
