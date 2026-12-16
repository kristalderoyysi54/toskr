package main

import (
	"testing"

	"github.com/egoist/mygo/ui"
)

// 总览里点「结束并排」：两个窗口改回满宽要等应用答复（每次最多 0.3 秒、每扇约 6 次），不能在界面线程上等——
// 原来先同步改完大小才关总览，应用忙时界面卡住、总览一直停在屏上（用户 2026-12-15：「窗口预览没有关闭，不知道是不是卡」）。
// 点下去这一拍：总览收起、并排结束，界面线程上不改任何窗口的大小；后台改完两扇都铺满舞台。
func TestFuseEndSplitFromOverviewNoBlock(t *testing.T) {
	a, h := splitTestApp(t)
	f := a.fuse
	l, r := f.slots[0], f.slots[1]
	a.fuseStartSplit(f, l, r)
	fuseTicks(a, 8)
	if f.split == nil {
		t.Fatal("应已并排")
	}
	tt := ui.NewTester(a.fuseFrameView, 1080, 675)
	settled(tt, false)
	if err := tt.Click("窗口总览"); err != nil {
		t.Fatal(err)
	}
	settled(tt, false)
	if f.overview == nil {
		t.Fatal("总览应已打开")
	}
	var bg []func()
	prev := fuseAsync
	t.Cleanup(func() { fuseAsync = prev })
	fuseAsync = func(fn func()) { bg = append(bg, fn) }
	onUI := 0
	inBg := false
	h.beforeSet = func() {
		if !inBg {
			onUI++
		}
	}
	if err := tt.Click("结束并排"); err != nil {
		t.Fatal(err, tt.Texts())
	}
	tt.Frame()
	if len(bg) == 0 {
		t.Fatal("按钮的动作应排在这一帧之后")
	}
	act := bg[0] // 按钮的动作（在界面线程上跑）
	bg = bg[1:]
	act()
	if f.overview != nil || f.split != nil {
		t.Fatal("点下去这一拍总览就该收起、并排结束")
	}
	if onUI != 0 {
		t.Fatalf("界面线程上改了 %d 次窗口大小：应用忙时总览会卡在屏上", onUI)
	}
	inBg = true
	for len(bg) > 0 {
		job := bg[0]
		bg = bg[1:]
		job()
	}
	inBg = false
	fuseAsync = prev
	fuseTicks(a, 8)
	if h.wins[l.ID].win.Frame != f.stage || h.wins[r.ID].win.Frame != f.stage {
		t.Fatalf("后台改完两扇都应铺满舞台：%v %v 舞台 %v", h.wins[l.ID].win.Frame, h.wins[r.ID].win.Frame, f.stage)
	}
	if f.aligning {
		t.Fatal("铺满之后应能接新的并排")
	}
}
