package main

import (
	"strings"
	"testing"

	"github.com/egoist/mygo"

	"github.com/toskr/native/internal/macos"
)

// 放满之后再把窗口拖到融合上松手：说明原因、不加入；只是拖着路过，或没拖窗口，不提示。
func TestFuseDropWhenFull(t *testing.T) {
	for _, tc := range []string{"停在中央", "停在左栏", "停在舞台边角", "中央没停稳", "路过", "没拖窗口", "没放满"} {
		t.Run(tc, func(t *testing.T) {
			a, _, h, now := fuseTestApp(t)
			a.fuseEnterTarget()
			n := fuseMaxSlots
			if tc == "没放满" {
				n--
			}
			for i := 1; i < n; i++ {
				fuseAddWin(a, h, uint32(30+i), int32(80+i), "App", fuseWinC)
				a.fuseEnterTarget()
			}
			f := a.fuse
			h.add(macos.Win{ID: 8, PID: 43, App: "Alma", Bundle: "com.example.alma", Title: "Alma 的窗口", Frame: fuseWinB})
			pos, down := mygo.Point{X: int(fuseWinB.X) + 90, Y: int(fuseWinB.Y) + 15}, true
			fuseMouseDown = func() bool { return down }
			fuseCursor = func() mygo.Point { return pos }
			move := func(x, y int) {
				pos = mygo.Point{X: x, Y: y}
				if tc != "没拖窗口" {
					h.Move(8, float64(x-90), float64(y-15))
				}
				a.fuseDragTick()
			}
			a.hudText = ""
			a.fuseDragTick() // 按下
			z := fuseCenterBox(f, a.fusePanelHit())
			in := mygo.Point{X: z.X + z.Width/2, Y: z.Y + z.Height/2}
			switch tc {
			case "停在左栏":
				in = mygo.Point{X: f.frame.X + fuseRailW/2, Y: f.frame.Y + f.frame.Height/2}
			case "停在舞台边角": // 在外框里，但不在任何落点上：没放满时这里也不收
				in = mygo.Point{X: z.X - 40, Y: z.Y - 40}
			}
			move(in.X-40, in.Y)
			for range fuseDropTicks {
				move(in.X, in.Y)
			}
			if tc != "中央没停稳" {
				*now = now.Add(fuseCenterDwell)
				move(in.X, in.Y)
			}
			if tc == "路过" {
				move(f.frame.X+f.frame.Width+200, in.Y)
			}
			down = false
			a.fuseDragTick()
			said := strings.Contains(a.hudText, "放满")
			if want := tc == "停在中央" || tc == "停在左栏"; said != want {
				t.Fatalf("提示「放满」= %v，应为 %v（气泡 %q）", said, want, a.hudText)
			}
			if tc != "没放满" && (f.has(8) || len(f.slots) != fuseMaxSlots) {
				t.Fatal("放满时不应加入")
			}
		})
	}
}
