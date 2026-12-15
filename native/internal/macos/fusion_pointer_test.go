//go:build darwin

package macos

import (
	"github.com/ebitengine/purego"
	"math"
	"os"
	"strings"
	"testing"
)

func TestFusionPointerScope(t *testing.T) {
	desktop := FusionWebTarget{Origin: "app", Role: "mouse", X: .7, Y: .2}
	page := FusionWebTarget{Origin: "https://example.test", Role: "mouse", Page: strings.Repeat("a", 64), X: .7, Y: .2}
	if !desktop.ValidPointer(false) || desktop.ValidPointer(true) || page.ValidPointer(false) || !page.ValidPointer(true) || page.Valid() || desktop.ValidInput() {
		t.Fatal("目标类型混用")
	}
	for _, x := range []float64{-1, 1, math.NaN(), math.Inf(1)} {
		bad := desktop
		bad.X = x
		if bad.ValidPointer(false) {
			t.Fatal(x)
		}
	}
	frame := Rect{X: -1050, Y: 65, W: 800, H: 500}
	target := StackWin{PID: 42, ID: 7, Frame: frame}
	overlay := StackWin{PID: int32(os.Getpid()), ID: 88, Frame: frame}
	p := cgPoint{-490, 165}
	if !pointerVisible([]StackWin{overlay, target}, 42, 7, 88, frame, p) {
		t.Fatal("外框不应阻挡选点")
	}
	for _, w := range []StackWin{{ID: 88, PID: 43, Frame: frame}, {ID: 80, PID: 42, Frame: frame}, {ID: 7, PID: 42, Frame: Rect{X: -1000, Y: 65, W: 800, H: 500}}} {
		if pointerVisible([]StackWin{overlay, w, target}, 42, 7, 88, frame, p) {
			t.Fatal("窗口被遮挡或移动", w)
		}
	}
	if pointerVisible(nil, 42, 7, 88, frame, p) {
		t.Fatal("窗口不可见")
	}
}

func TestFusionPointerEventPairs(t *testing.T) {
	loadDraft()
	var getType func(uintptr) uint32
	var getPoint, getLocal func(uintptr) cgPoint
	if !FusionPointerAvailable() {
		t.Skip("当前系统未提供定向点击")
	}
	purego.RegisterLibFunc(&getLocal, cg, "CGEventGetWindowLocation")
	purego.RegisterLibFunc(&getType, cg, "CGEventGetType")
	purego.RegisterLibFunc(&getPoint, cg, "CGEventGetLocation")
	old := draftPost
	t.Cleanup(func() { draftPost = old })
	for _, tc := range []struct {
		down          uint32
		button, count int64
	}{{1, 0, 1}, {3, 1, 1}, {1, 0, 2}} {
		p := cgPoint{-325, 240}
		n := uint32(0)
		draftPost = func(pid int32, e uintptr) {
			if getLocal(e) != (cgPoint{120, 60}) {
				t.Fatal("窗口内位置不符", getLocal(e))
			}
			if pid != 42 || getPoint(e) != p || getType(e) != tc.down+n || CGEventGetFlags(e) != 0 {
				t.Fatal(pid, getPoint(e), getType(e), CGEventGetFlags(e))
			}
			for key, want := range map[uint32]int64{1: tc.count, 3: tc.button, 51: 7, 91: 7, 92: 7, fieldSourceUser: SynthMarker} {
				if got := CGEventGetIntegerValueField(e, key); got != want {
					t.Fatalf("field %d got %d want %d", key, got, want)
				}
			}
			n++
		}
		if !postPointer(42, 7, p, cgPoint{120, 60}, tc.button == 1, tc.count) || n != 2 {
			t.Fatal(n)
		}
	}
}
