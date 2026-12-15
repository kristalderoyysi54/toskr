//go:build darwin

package macos

import (
	"math"
	"testing"
)

func TestFusionSnapFrame(t *testing.T) {
	frame := Rect{-1200, -300, 1000, 800}
	if !snapSameFrame(frame, Rect{-1200.5, -299.5, 1000.5, 799.5}) {
		t.Fatal("subpixel rounding rejected")
	}
	for _, r := range []Rect{{-1202, -300, 1000, 800}, {-1200, -300, 900, 800}, {0, 0, 0, 0}, {math.NaN(), -300, 1000, 800}} {
		if snapSameFrame(frame, r) {
			t.Fatalf("accepted stale frame %+v", r)
		}
	}
	if got := FusionSnapAreas(0, 0, frame); len(got) != 0 {
		t.Fatal("no target should mean free selection only")
	}
}

func TestFusionSnapAreas(t *testing.T) {
	frame := Rect{-1200, -300, 1000, 800}
	scroll := Rect{-1000, -220, 800, 600}
	for _, tt := range []struct {
		role                 string
		node, viewport, want Rect
	}{
		{"AXScrollArea", scroll, frame, Rect{.2, .1, .8, .75}},
		{"AXTextArea", Rect{-1100, -600, 700, 2400}, scroll, Rect{.2, .1, .6, .75}},
		{"AXWebArea", Rect{-1300, -220, 1600, 960}, frame, Rect{0, .1, 1, .9}},
		{"AXGroup", scroll, frame, Rect{.2, .1, .8, .75}},
		{"AXGroup", frame, frame, Rect{}},
		{"AXGroup", Rect{-900, -80, 400, 100}, frame, Rect{}},
		{"AXTextArea", Rect{-900, -80, 400, 100}, frame, Rect{.3, .275, .4, .125}},
		{"AXStaticText", scroll, frame, Rect{}},
		{"AXToolbar", scroll, frame, Rect{}},
		{"AXTextField", scroll, frame, Rect{}},
		{"AXScrollArea", Rect{-900, -80, 20, 240}, frame, Rect{}},
		{"AXScrollArea", Rect{0, 0, 600, 400}, frame, Rect{}},
		{"AXList", Rect{-1100, -290, 500, 60}, scroll, Rect{}},
		{"AXList", Rect{-1100, -290, 500, math.NaN()}, frame, Rect{}},
	} {
		if got := snapArea(tt.role, tt.node, tt.viewport, frame); got != tt.want {
			t.Errorf("%s %+v got %+v want %+v", tt.role, tt.node, got, tt.want)
		}
	}
}
