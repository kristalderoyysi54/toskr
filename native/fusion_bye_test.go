package main

import (
	"testing"
	"time"

	"github.com/egoist/mygo"
	"github.com/egoist/mygo/ui"

	"github.com/toskr/native/internal/store"
)

// 退出融合：状态当场清掉，外框和侧脊照退出前的样子画着淡出（用户 2026-12-15：融合里的切换都要有动效）
func TestFuseByeDrawsLastFrame(t *testing.T) {
	a, _ := splitTestApp(t)
	f := a.fuse
	frame := ui.NewTester(func(c *ui.Context) { a.fuseFrameOf(c, f) }, 900, 560)
	spine := ui.NewTester(a.panelView, 64, 560)
	settled(frame, false)
	settled(spine, false)
	if !frame.HasText("Cursor · 空闲") {
		t.Fatal(frame.Texts())
	}
	alpha := func(tt *ui.Tester, x, y int) uint8 { return tt.Image().RGBAAt(x, y).A }
	rail, side := alpha(frame, 22, 300), alpha(spine, 50, 300)
	// 无头测试没有窗口，fuseByeArm 不淡：这里照真机的样子手动接上
	f.bye = append([]*fuseSlot(nil), f.slots...)
	a.fuseExit("测试")
	a.fuseBye = f
	if a.fuse != nil || f.slots != nil || !f.done.Load() {
		t.Fatal("退出后状态应当场清掉")
	}
	frame.Frame()
	spine.Frame()
	if !frame.HasText("Cursor · 空闲") || a.fuse != nil || f.slots != nil {
		t.Fatal("淡出期间轨道应照退出前的窗口画，画完复原", frame.Texts())
	}
	frame.Advance(90 * time.Millisecond)
	frame.Frame()
	spine.Advance(90 * time.Millisecond)
	spine.Frame()
	mid, midSide := alpha(frame, 22, 300), alpha(spine, 50, 300)
	if rail == 0 || side == 0 || !(mid > 0 && mid < rail) || !(midSide > 0 && midSide < side) {
		t.Fatal("外框和侧脊应一起淡出，不是一帧消失", rail, mid, side, midSide)
	}
	a.fuseByeNow()
	frame.Frame()
	if a.fuseBye != nil || f.bye != nil || frame.HasText("Cursor · 空闲") {
		t.Fatal("淡完后不再画")
	}
}

// 当前窗口在动、外框淡出时侧脊跟着淡，不是一下消失；停稳后一起淡回来
func TestFuseSpineFadesWithFrame(t *testing.T) {
	a, _ := splitTestApp(t)
	spine := ui.NewTester(a.panelView, 64, 560)
	settled(spine, false)
	at := func() uint8 { return spine.Image().RGBAAt(50, 300).A }
	full := at()
	a.fuseSetPark(a.fuse.park | fuseParkAdrift)
	spine.Frame()
	spine.Advance(40 * time.Millisecond)
	spine.Frame()
	mid := at()
	settled(spine, false)
	gone := at()
	a.fuseSetPark(a.fuse.park &^ fuseParkAdrift)
	spine.Frame()
	spine.Advance(60 * time.Millisecond)
	spine.Frame()
	back := at()
	settled(spine, false)
	if full == 0 || !(mid > 0 && mid < full) || gone != 0 || !(back > 0 && back < full) || at() != full {
		t.Fatal("侧脊应跟外框一起淡出淡入", full, mid, gone, back, at())
	}
}

// 侧脊多出文件夹一格：其余各格滑到新位置，不是一帧跳过去
func TestFuseSpineCellsSlide(t *testing.T) {
	a, _ := splitTestApp(t)
	f := a.fuse
	f.cur.Bundle = "com.openai.codex"
	spine := ui.NewTester(a.panelView, 64, 380) // 矮窗：多一格时其余各格变矮、往上挪
	settled(spine, false)
	var id string
	for _, s := range a.store.Sections() {
		if a.fuseActionGroup(s.ID) {
			id = s.ID
			break
		}
	}
	before, ok := spine.Find("收件")
	if id == "" || !ok {
		t.Fatal("没有可绑定的文件夹或找不到收件", spine.Texts())
	}
	if !a.fuseSetFolder(f.cur.Bundle, id) {
		t.Fatal("绑定失败")
	}
	spine.Frame()
	spine.Advance(30 * time.Millisecond)
	spine.Frame()
	mid, _ := spine.Find("收件")
	settled(spine, false)
	after, _ := spine.Find("收件")
	if before.Y == after.Y || !(min(before.Y, after.Y) < mid.Y && mid.Y < max(before.Y, after.Y)) {
		t.Fatal("各格应滑到新位置", before, mid, after)
	}
}

// 移走一个窗口：左栏其余图标滑上去，不是一帧跳过去；减弱动态效果时一帧到位
func TestFuseRailSlidesOnRemove(t *testing.T) {
	for _, reduced := range []bool{false, true} {
		a, _ := splitTestApp(t)
		f := a.fuse
		old := reduceMotionPref
		reduceMotionPref = reduced
		tt := ui.NewTester(a.fuseFrameView, 900, 560)
		settled(tt, false)
		before, ok := tt.Find("Claude · 空闲")
		if !ok {
			t.Fatal(tt.Texts())
		}
		a.fuseDetachByUser(f.slots[0])
		tt.Frame()
		tt.Advance(40 * time.Millisecond)
		tt.Frame()
		mid, _ := tt.Find("Claude · 空闲")
		settled(tt, false)
		after, _ := tt.Find("Claude · 空闲")
		reduceMotionPref = old
		slid := after.Y < mid.Y && mid.Y < before.Y
		if after.Y >= before.Y || slid == reduced || reduced && mid.Y != after.Y {
			t.Fatal("移走后其余图标应滑上去（减弱动态效果时一帧到位）", reduced, before, mid, after)
		}
	}
}

// 悬停左栏出的窗口列表：淡入、从图标旁滑出；关掉时淡出，不是一帧消失
func TestFusePreviewFades(t *testing.T) {
	a, _, now, _ := previewFixture(t)
	f := a.fuse
	tt := ui.NewTester(a.fuseFrameView, 620, 480)
	settled(tt, false)
	r, _ := tt.Find("Chrome · 空闲")
	x, y := r.X+r.W/2, r.Y+r.H/2
	fuseCursor = func() mygo.Point { return mygo.Point{X: f.frame.X + int(x), Y: f.frame.Y + int(y)} }
	tt.Move(x, y)
	tt.Frame()
	*now = now.Add(400 * time.Millisecond)
	a.fuseTick()
	a.fuseTick()
	if f.preview == nil || f.preview.rect.Width == 0 {
		t.Fatal("悬停应出窗口列表")
	}
	pr := f.preview.rect
	px, py := pr.X+pr.Width/2, pr.Y+20
	alpha := func() uint8 { return tt.Image().RGBAAt(px, py).A }
	tt.Frame()
	tt.Advance(40 * time.Millisecond)
	tt.Frame()
	in := alpha()
	settled(tt, false)
	full := alpha()
	f.closePreview()
	tt.Frame()
	tt.Advance(40 * time.Millisecond)
	tt.Frame()
	out := alpha()
	settled(tt, false)
	if full == 0 || !(in > 0 && in < full) || !(out > 0 && out < full) || alpha() != 0 {
		t.Fatal("窗口列表应淡入淡出", in, full, out, alpha())
	}
}

// 并排分隔线悬停时颜色渐变过去，不是一帧变色
func TestFuseDividerHoverFades(t *testing.T) {
	a, _ := splitTestApp(t)
	f := a.fuse
	a.fuseStartSplit(f, f.slots[0], f.slots[1])
	fuseTicks(a, fuseSettleTicks)
	tt := ui.NewTester(a.fuseFrameView, 900, 560)
	settled(tt, false)
	r := f.dividerRect()
	x, y := float32(r.X)+float32(r.Width)/2, float32(r.Y)+float32(r.Height)/2
	px := func() [3]uint8 { c := tt.Image().RGBAAt(int(x), int(y)); return [3]uint8{c.R, c.G, c.B} }
	idle := px()
	tt.Move(x, y)
	tt.Frame()
	tt.Advance(40 * time.Millisecond)
	tt.Frame()
	mid := px()
	settled(tt, false)
	hot := px()
	if idle == hot || mid == idle || mid == hot {
		t.Fatal("分隔线悬停颜色应渐变", idle, mid, hot)
	}
}

// 总览：进入「选并排」时选中框和「添加」格淡出，标题交叉淡化；选好左窗时选中框淡进来
func TestFuseOverviewSelectFades(t *testing.T) {
	a, _ := splitTestApp(t)
	f := a.fuse
	a.fuseToggleOverview(f)
	tt := ui.NewTester(a.fuseFrameView, 1080, 675)
	settled(tt, false)
	add, ok := tt.Find("添加窗口")
	if !ok {
		t.Fatal(tt.Texts())
	}
	// 「添加」格中间的「＋」：淡出时颜色从图标色过渡到底色
	ax, ay := int(add.X+add.W/2), int(add.Y+add.H/2)
	at := func() [3]uint8 { c := tt.Image().RGBAAt(ax, ay); return [3]uint8{c.R, c.G, c.B} }
	before := at()
	if err := tt.Click("横排"); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	tt.Advance(40 * time.Millisecond)
	tt.Frame()
	mid := at()
	settled(tt, false)
	if !tt.HasText("选横排窗口") || tt.HasText("添加窗口") || mid == at() || mid == before {
		t.Fatal("「添加」格应淡出", before, mid, at(), tt.Texts())
	}
}

// 介绍换步：卡片从上一处滑到下一处（左栏旁 → 右栏旁），不是一帧跳过去
func TestFuseTourCardSlides(t *testing.T) {
	a, _ := fuseTourApp(t)
	tt := ui.NewTester(a.fuseFrameView, 900, 560)
	settled(tt, false)
	mustClick(t, tt, "下一步")
	settled(tt, false)
	from, _ := tt.Find("下一步")
	mustClick(t, tt, "下一步")
	tt.Frame()
	tt.Advance(50 * time.Millisecond)
	tt.Frame()
	mid, _ := tt.Find("下一步")
	settled(tt, false)
	to, _ := tt.Find("下一步")
	if a.fuse.tour.step != tourSpine || to.X <= from.X+100 || mid.X <= from.X+5 || mid.X >= to.X-5 {
		t.Fatal("卡片应滑过去", from.X, mid.X, to.X)
	}
}

// 工具面板换页：往里走新页从右边滑进来，退回时从左边进来
func TestFuseToolsPageSlides(t *testing.T) {
	a, tt, _ := fuseToolsFixture(t)
	settled(tt, false)
	slide := func(label string) (mid, end float32) {
		t.Helper()
		tt.Frame()
		tt.Advance(30 * time.Millisecond)
		tt.Frame()
		m, ok := tt.Find(label)
		if !ok {
			t.Fatal(label, tt.Texts())
		}
		settled(tt, false)
		e, _ := tt.Find(label)
		return m.X, e.X
	}
	a.fuseRuleEdit(store.FusionRule{Kind: fuseAnswer})
	a.fuseToolsRepaint()
	if mid, end := slide("已有笔记"); mid <= end+1 {
		t.Fatal("进编辑页应从右边滑进来", mid, end)
	}
	a.fuse.tools.clearEditor()
	a.fuseToolsRepaint()
	if mid, end := slide("窗口里出现指定内容时提醒你"); mid >= end-1 {
		t.Fatal("退回概览应从左边滑进来", mid, end)
	}
	reduced := ui.Preferences{ReduceMotion: true}
	tt.SetPreferences(reduced)
	a.fuseRuleEdit(store.FusionRule{Kind: fuseAnswer})
	a.fuseToolsRepaint()
	if mid, end := slide("已有笔记"); mid != end {
		t.Fatal("减弱动态效果时一帧到位", mid, end)
	}
}
