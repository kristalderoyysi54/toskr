package main

import (
	"strings"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
)

func TestFuseOverviewRetake(t *testing.T) {
	a, _ := splitTestApp(t)
	f := a.fuse
	overviewMarked(t, f)
	tt := ui.NewTester(a.fuseFrameView, 1080, 675)
	settled(tt, true)
	click := func(label string) {
		t.Helper()
		if err := tt.Click(label); err != nil {
			t.Fatal(err)
		}
		tt.Frame()
	}
	click("窗口总览")
	tt.Advance(16 * time.Millisecond)
	v := f.overview
	if v.grid != 0 || v.enter.position <= .5 {
		t.Fatal("起步时不应提前显示列表")
	}
	tt.Advance(98 * time.Millisecond)
	tt.Frame()
	if v.tileAlpha(0) <= v.tileAlpha(1) || v.tileAlpha(1) <= v.tileAlpha(2) {
		t.Fatal("卡片未按顺序出现", v.tileAlpha(0), v.tileAlpha(1), v.tileAlpha(2))
	}
	tt.Advance(fuseOverviewZoomTime)
	card := overviewRed(tt)
	click("窗口总览")
	tt.Advance(44 * time.Millisecond)
	tt.Frame()
	mid := overviewRed(tt)
	fade := v.grid
	if fade <= 0 || fade >= 1 || mid.Dx() <= card.Dx() {
		t.Fatal("还原起步时列表未淡出", fade, mid, card)
	}
	click("窗口总览")
	if f.overview != v || v.zoom != nil || v.grid != fade || overviewRed(tt) != mid {
		t.Fatal("放大中途返回应从原帧接管", mid, overviewRed(tt), fade, v.grid)
	}
	tt.Advance(320 * time.Millisecond)
	if got := overviewRed(tt); got != card {
		t.Fatal("反向后未在同一位置落位", got, card)
	}
	click("窗口总览")
	tt.Advance(30 * time.Millisecond)
	click("Cursor · 空闲 · ⌘1")
	if !v.expanding(f.slots[0]) || f.cur != f.slots[0] {
		t.Fatal("展开中不能拦截其他卡片的点击")
	}
	fuseTicks(a, 3)
	tt.Advance(fuseZoomDone)
	if f.overview != nil || f.inputRegions() == nil {
		t.Fatal("中途改选没有交还输入")
	}
}

func TestFuseOverviewKeyboardFocus(t *testing.T) {
	a, _ := splitTestApp(t)
	f := a.fuse
	f.slots[0].Title = strings.Repeat("很长的标题与文件名。", 40)
	f.slots[1].Title = "短"
	tt := ui.NewTester(a.fuseFrameView, 800, 475)
	tt.UseScreenReader()
	settled(tt, false)
	tt.Key(ui.Cmd, ui.Key0)
	tt.Frame()
	if f.overview == nil || !f.overview.enter.keyboard || !tt.Focused("窗口总览") {
		t.Fatal("快捷键打开应聚焦标题")
	}
	if fuseOverviewKeyTime >= fuseOverviewZoomTime {
		t.Fatal("键盘打开应比鼠标快")
	}
	tt.Advance(fuseOverviewKeyTime + 20*time.Millisecond)
	if f.overview.enter.slot != nil {
		t.Fatal("键盘打开用时过长")
	}
	tt.Key(0, ui.KeyTab)
	tt.Frame()
	if !tt.Focused("横排") {
		t.Fatal("标题后应能用 Tab 到达首个控件")
	}
	tt.Key(0, ui.KeyEscape)
	tt.Frame()
	if f.overview != nil || !tt.Focused("窗口总览") {
		t.Fatal("关闭后焦点没有回到入口")
	}
	if len(tt.Alerts()) != 0 || len(tt.Announcements()) != 0 {
		t.Fatal("预览动画不应重复发出播报")
	}
}

func TestFuseOverviewReducedAndEmpty(t *testing.T) {
	a, _ := splitTestApp(t)
	f := a.fuse
	overviewMarked(t, f)
	tt := ui.NewTester(a.fuseFrameView, 1080, 675)
	tt.SetPreferences(ui.Preferences{ReduceMotion: true})
	settled(tt, false)
	a.fuseToggleOverview(f)
	tt.Frame()
	tt.Advance(75 * time.Millisecond)
	tt.Frame()
	v := f.overview
	if v.enter.position != 0 || v.grid < .45 || v.grid > .55 {
		t.Fatal("减弱动态只应淡入", v.enter.position, v.grid)
	}
	tt.Advance(75 * time.Millisecond)
	tt.Frame()
	if v.grid != 1 || overviewRed(tt).Dx() > 400 {
		t.Fatal("减弱动态不应移动卡片")
	}
	tt.Key(0, ui.KeyEscape)
	tt.Frame()
	tt.Advance(75 * time.Millisecond)
	tt.Frame()
	if c := pxAt(tt, 1080, 600, 64); f.overview != nil || c.A < 110 || c.A > 144 {
		t.Fatal("退出应立即交还输入，底板原地淡出", c)
	}
	tt.Advance(90 * time.Millisecond)
	if c := pxAt(tt, 1080, 600, 64); c.A != 0 {
		t.Fatal("底板残留", c)
	}
	// 实际分离最后一窗会结束融合。只挂载总览来检查空数据的布局。
	f.slots, f.cur = nil, nil
	a.fuseToggleOverview(f)
	tt = ui.NewTester(func(c *ui.Context) { a.fuseOverviewView(c, tok(c), f, nil) }, 540, 320)
	settled(tt, false)
	if _, ok := tt.Find("添加窗口"); !ok {
		t.Fatal("空列表无法添加窗口")
	}
}
