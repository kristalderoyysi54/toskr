package main

import (
	"testing"

	"github.com/toskr/native/internal/macos"
)

// 并排的分隔线画在外框上、伸进舞台：整个落在舞台里、压到分隔线的窗口（Toskr 的设置窗）在当前窗口上面时，
// 外框退到普通层，分隔线不再压在它上面；没碰到分隔线的照旧不让；结束并排后外框回高一层。
func TestFuseDividerUnderCover(t *testing.T) {
	a, h := splitTestApp(t)
	f := a.fuse
	a.fuseStartSplit(f, f.slots[0], f.slots[1])
	fuseTicks(a, 8)
	if f.split == nil || f.z != fuseZLift {
		t.Fatalf("并排后外框应在高一层：split=%v z=%d", f.split != nil, f.z)
	}
	seam := float64(f.frame.X + f.dividerRect().X)
	h.wins[9] = &fakeWin{win: macos.Win{ID: 9, PID: 1, Frame: macos.Rect{X: f.stage.X + 20, Y: f.stage.Y + 60, W: seam - f.stage.X - 60, H: 300}}}
	h.order = append([]uint32{9}, h.order...)
	fuseTicks(a, 2)
	if f.z != fuseZLift {
		t.Fatal("舞台里没碰到分隔线的窗口不该让外框换层")
	}
	h.wins[9].win.Frame = macos.Rect{X: seam - 300, Y: f.stage.Y + 60, W: 600, H: 400}
	a.fuseTick()
	if f.z != fuseZAbove {
		t.Fatal("压到分隔线的窗口在上面时外框应退到普通层")
	}
	a.fuseEndSplit()
	fuseTicks(a, 8)
	if f.split != nil || f.z != fuseZLift {
		t.Fatalf("结束并排后舞台里没有分隔线，外框应回高一层：split=%v z=%d", f.split != nil, f.z)
	}
}
