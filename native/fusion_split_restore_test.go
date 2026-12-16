package main

import (
	"math"
	"os"
	"slices"
	"strings"
	"testing"

	"github.com/egoist/mygo"
	"github.com/toskr/native/internal/macos"
)

func TestFuseSplitRestoreRoundTrip(t *testing.T) {
	a, tt, h, _ := fuseTestApp(t)
	a.fuseEnterTarget()
	fuseAddWin(a, h, 8, 43, "Claude", fuseWinB)
	a.fuseEnterTarget()
	f := a.fuse
	l, r := f.slots[1], f.slots[0]
	a.fuseStartSplit(f, l, r)
	a.fuseNumber(0)
	a.fuseSnapshot()
	if !a.lastSet.Split.equal((fuseSavedSplit{Left: 1, Right: 0, Ratio: .5})) || a.lastSet.Active != 0 {
		t.Fatal("左右应与左栏顺序独立", a.lastSet)
	}
	f.resize = &fuseResize{edge: fuseDivider, start: f.frame, want: f.frame, startLeft: f.split.frames[0].W, startRatio: .5, wantRatio: .5}
	a.fuseResizeTo(mygo.Point{X: 137}, true, false)
	want := f.split.frames
	ratio := f.split.ratio()
	a.lastSet = nil
	if _, shares, _ := a.fuseLastSet().Split.panes(); len(shares) != 2 || shares[0] != ratio || ratio == .5 {
		t.Fatal("只变比例也要写盘", a.lastSet)
	}
	raw, err := os.ReadFile(fuseSetPath())
	if err != nil || strings.Contains(string(raw), "main.go") || strings.Contains(string(raw), "PID") || strings.Contains(string(raw), "的窗口") {
		t.Fatal("组合只应记录成员与布局", err)
	}
	a.fuseExit("测试")
	if h.wins[l.ID].win.Frame != l.Origin || h.wins[r.ID].win.Frame != r.Origin {
		t.Fatal("并排比例不能覆盖退出归位信息")
	}
	a.lastSet = nil
	tt.Frame()
	mustClick(t, tt, "融合")
	f = a.fuse
	if f == nil || f.split == nil || f.split.slots[0].ID != l.ID || f.split.slots[1].ID != r.ID || !slices.Equal(f.split.frames, want) || f.cur.ID != r.ID || h.order[0] != r.ID || f.matAnchor() != l.ID {
		t.Fatal("恢复后左右、比例、活动侧或层级错误", a.lastSet)
	}
	fuseTicks(a, 10)
	if f.split == nil || !slices.Equal(f.split.frames, want) || len(*f.others.Load()) != 0 {
		t.Fatal("恢复后被单窗逻辑重置")
	}
	a.fuseEndSplit()
	a.fuseExit("测试")
	a.lastSet = nil
	tt.Frame()
	mustClick(t, tt, "融合")
	if a.fuse == nil || a.fuse.split != nil || !a.lastSet.Split.equal((fuseSavedSplit{})) {
		t.Fatal("主动结束后重新进入应保留单窗")
	}
}

func TestFuseSplitRestoreMissing(t *testing.T) {
	a, tt, h, _ := fuseTestApp(t)
	fuseAddWin(a, h, 8, 43, "Claude", fuseWinB)
	fuseAddWin(a, h, 9, 44, "Alma", fuseWinC)
	set := fuseSet{Members: []fuseMember{{"com.example.cursor", "Cursor", "开发"}, {"com.example.alma", "Alma", "其他"}, {"com.example.claude", "Claude", "开发"}}, Split: fuseSavedSplit{Left: 2, Right: 0, Ratio: .63, OldestRight: true}, Active: 0}
	a.fuseSaveSet(set)
	h.wins[9].otherSpace = true
	mustClick(t, tt, "融合")
	f := a.fuse
	if f == nil || f.split == nil || f.split.slots[0].ID != 8 || f.split.slots[1].ID != 7 || !f.split.oldestRight() || !a.lastSet.Split.equal(set.Split) {
		t.Fatal("中间暂缺成员扰乱了两侧索引", a.lastSet)
	}
	a.fuseExit("测试")
	h.wins[8].otherSpace = true
	tt.Frame()
	mustClick(t, tt, "融合")
	fuseTicks(a, 5)
	if a.fuse == nil || a.fuse.split != nil || a.fuse.cur.ID != 7 || !a.lastSet.Split.equal(set.Split) {
		t.Fatal("缺少左窗应只显示可用窗口，并为下次保留配对", a.lastSet)
	}
	a.fuseExit("测试")
	h.wins[9].otherSpace = false
	h.wins[8].otherSpace = false
	tt.Frame()
	mustClick(t, tt, "融合")
	f = a.fuse
	if f == nil || f.split == nil || f.split.slots[0].ID != 8 || f.split.slots[1].ID != 7 || !slices.Equal(a.lastSet.Split.Panes, []int{1, 0}) {
		t.Fatal("分组重新排序后未按应用还原", a.lastSet)
	}
	a.fuseSwitch(f.slots[2])
	a.fuseExit("测试")
	if !a.lastSet.Split.equal((fuseSavedSplit{})) {
		t.Fatal("切到第三窗不能复活原配对")
	}
}

func TestFuseSplitRestoreAmbiguous(t *testing.T) {
	a, tt, h, _ := fuseTestApp(t)
	h.add(macos.Win{ID: 8, PID: 42, Bundle: "com.example.cursor", App: "Cursor", Title: "second", Frame: fuseWinB})
	m := fuseMember{"com.example.cursor", "Cursor", ""}
	a.fuseSaveSet(fuseSet{Members: []fuseMember{m, m}, Split: fuseSavedSplit{Left: 1, Right: 0, Ratio: .35}, Active: 1})
	mustClick(t, tt, "融合")
	if a.fuse != nil || a.batch == nil {
		t.Fatal("同应用多窗必须由用户选择")
	}
	mustClick(t, tt, "Cursor · second")
	mustClick(t, tt, "Cursor · main.go")
	mustClick(t, tt, "恢复 · 2 个窗口")
	f := a.fuse
	if f == nil || f.split == nil || f.cur.ID != 7 || f.split.slots[0].ID != 7 || f.split.slots[1].ID != 8 || f.split.frames[0].W != math.Round(.35*(f.stage.W-fuseSplitGap)) {
		t.Fatal("同应用选窗顺序不正确")
	}
}

func TestFuseSplitRestoreFallback(t *testing.T) {
	for _, sp := range []fuseSavedSplit{
		{},
		{Left: 0, Right: 0, Ratio: .6},
		{Left: -1, Right: 1, Ratio: .5},
		{Left: 0, Right: 2, Ratio: .5},
		{Left: 1, Right: 0, Ratio: 1},
		{Left: 1, Right: 0, Ratio: .6},
	} {
		a, tt, h, _ := fuseTestApp(t)
		fuseAddWin(a, h, 8, 43, "Claude", fuseWinB)
		a.fuseSaveSet(fuseSet{Members: []fuseMember{{"com.example.cursor", "Cursor", ""}, {"com.example.claude", "Claude", ""}}, Split: sp})
		h.wins[7].minW, h.wins[8].minW = 800, 800
		mustClick(t, tt, "融合")
		f := a.fuse
		if f == nil || f.split != nil || h.wins[7].win.Frame != f.stage || h.wins[8].win.Frame != f.stage || a.batch != nil {
			t.Fatal("不可恢复的布局应回退单窗", sp)
		}
		want := fuseSavedSplit{}
		if sp.valid(2) {
			want = sp
		}
		if !a.lastSet.Split.equal(want) {
			t.Fatal("只保留暂时放不下的合法记录", a.lastSet)
		}
		a.fuseExit("测试")
	}
}
