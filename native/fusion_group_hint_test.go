package main

import (
	"slices"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
)

// 融合开着时新加进来、不在台前调度当前组的窗口：左栏图标旁主动出一次「不在当前组 · 右键编进来」，停 6 秒；
// 悬停时让给文字提示；进入融合时就在的成员不出（进入时有自动编组）（用户 2026-12-16）。
func TestFuseGroupHint(t *testing.T) {
	a, _, _ := fuseGroupTwo(t)
	f := a.fuse
	s := f.slots[0]
	tt := ui.NewTester(tourView(a), 900, 560)
	tt.Frame()
	if slices.Contains(tt.Texts(), "不在当前组 · 右键编进来") || !s.groupHint.IsZero() {
		t.Fatal("进入时就在的成员不主动提示")
	}
	s.late = true // 同 fuseJoin 加进来的
	tt.Frame()
	if !slices.Contains(tt.Texts(), "不在当前组 · 右键编进来") {
		t.Fatalf("新加进来、不在当前组：图标旁应提示右键编进来 %v", tt.Texts())
	}
	tourShot(t, tt, "fuse-group-hint")
	at := s.groupHint
	fuseNow = func() time.Time { return at.Add(fuseGroupHintFor + time.Millisecond) }
	tt.Advance(time.Second)
	tt.Frame()
	if slices.Contains(tt.Texts(), "不在当前组 · 右键编进来") {
		t.Fatal("停够时间应收起，之后不再出")
	}
}

// fuseJoin 加进来的记为 late。
func TestFuseJoinMarksLate(t *testing.T) {
	a, _, h, _ := fuseTestApp(t, "x")
	a.fuseEnterTarget()
	fuseAddWin(a, h, 8, 43, "Claude", fuseWinB)
	a.fuseEnterTarget()
	f := a.fuse
	if len(f.slots) != 2 || f.slots[0].late || !f.slots[1].late {
		t.Fatal("进入时的不算，之后加进来的算", len(f.slots))
	}
}
