package main

import (
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
)

// 收起总览不再一下子消失：先关系统玻璃（换成实色底），整块在 fuseOverviewFade 里淡出，淡完才撤掉；
// 淡出期间不接点击、不占键盘，状态上总览已经关了（f.overview == nil）。淡出途中再打开，直接换成新的总览。
func TestFuseOverviewCloseFades(t *testing.T) {
	a, _ := splitTestApp(t)
	f := a.fuse
	const w, hh = 1080, 675
	tt := ui.NewTester(a.fuseFrameView, w, hh)
	settled(tt, false)
	open := func() {
		t.Helper()
		if err := tt.Click("窗口总览"); err != nil {
			t.Fatal(err)
		}
		settled(tt, false)
		if f.overview == nil {
			t.Fatal("总览应已打开")
		}
	}
	open()
	st := fuseStage(w, hh)
	cx, cy := st.X+st.Width/2, st.Y+st.Height-24 // 总览底部空白处
	if got := pxAt(tt, w, cx, cy); got.A < 250 {
		t.Fatalf("总览开着时舞台应被盖住：%v", got)
	}
	tt.Key(0, ui.KeyEscape)
	tt.Frame()
	if f.overview != nil {
		t.Fatal("Esc 应收起总览")
	}
	if f.overviewGhost == nil {
		t.Fatal("收起后应留着淡出")
	}
	tt.Frame()
	tt.Advance(fuseOverviewFade / 2)
	tt.Frame()
	if mid := pxAt(tt, w, cx, cy); mid.A == 0 || mid.A >= 250 {
		t.Fatalf("收起途中应在淡出：%v", mid)
	}
	for _, r := range f.inputRegions() {
		if r.X <= cx && cx < r.X+r.Width && r.Y <= cy && cy < r.Y+r.Height {
			t.Fatal("淡出时舞台不接点击")
		}
	}
	tt.Advance(time.Second)
	tt.Frame()
	if got := pxAt(tt, w, cx, cy); got.A != 0 {
		t.Fatalf("淡完舞台应露出窗口：%v", got)
	}
	if f.overviewGhost != nil {
		t.Fatal("淡完应撤掉")
	}
	// 淡出途中再打开：换成新的总览，旧的不再画
	open()
	tt.Key(0, ui.KeyEscape)
	tt.Frame()
	tt.Frame()
	open()
	if f.overviewGhost != nil {
		t.Fatal("重新打开时应丢掉还在淡出的那个")
	}
	// 收起后外框一直没画（藏着、截图中）：再画时已过了淡出时长，不冒出旧总览
	f.closeOverview()
	tt.Advance(time.Second)
	tt.Frame()
	if got := pxAt(tt, w, cx, cy); got.A != 0 || f.overviewGhost != nil {
		t.Fatalf("隔了很久才画的第一帧不应再有总览：%v", got)
	}
}

// 点开窗口（放大到舞台后淡出）收尾时不再留淡出：那一帧面板已经透明
func TestFuseOverviewZoomCloseNoGhost(t *testing.T) {
	a, _ := splitTestApp(t)
	f := a.fuse
	tt := ui.NewTester(a.fuseFrameView, 1080, 675)
	settled(tt, false)
	if err := tt.Click("窗口总览"); err != nil {
		t.Fatal(err)
	}
	settled(tt, false)
	v := f.overview
	if v == nil {
		t.Fatal("总览应已打开")
	}
	v.zoom = &fuseOverviewZoom{slot: f.cur, begin: 1, position: 1}
	for i := 0; i < 80 && f.overview != nil; i++ {
		tt.Advance(20 * time.Millisecond)
		tt.Frame()
	}
	if f.overview != nil {
		t.Fatal("放大收尾后总览应已关闭")
	}
	if f.overviewGhost != nil {
		t.Fatal("放大收尾已经淡完，不应再留淡出")
	}
}
