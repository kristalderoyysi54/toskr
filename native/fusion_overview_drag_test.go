package main

import (
	"math"
	"slices"
	"testing"
	"time"

	"github.com/egoist/mygo"
	"github.com/egoist/mygo/ui"
)

func TestFuseOverviewDragSplit(t *testing.T) {
	a, h := splitTestApp(t)
	f := a.fuse
	source, current := f.slots[0], f.cur
	current.App, current.Bundle, current.Title = source.App, source.Bundle, "go.mod"
	a.fuseToggleOverview(f)
	tt := ui.NewTester(a.fuseFrameView, 900, 560)
	settled(tt, false)
	before := len(h.calls)
	dragRailTo(t, tt, "Cursor · 空闲 · ⌘1", 180, 410)
	if !tt.HasText("松开放在左侧") || !tt.HasText("Cursor · main.go") || !tt.HasText("Cursor · go.mod") {
		t.Fatal("预览拖动缺少左侧落点或同应用窗口标题", tt.Texts())
	}
	tt.Move(710, 410)
	tt.Frame()
	if !tt.HasText("松开放在右侧") || tt.HasText("松开放在左侧") || len(h.calls) != before || f.split != nil || f.cur != current {
		t.Fatal("应仅切换放置提示，不能提前移动窗口", tt.Texts())
	}
	// 松手点与上一次指针所在区域不同。
	tt.Release(210, 410)
	tt.Frame()
	if f.split == nil || !slices.Equal(f.split.slots, []*fuseSlot{source, current}) || f.cur != source || !f.overview.expanding(source) || h.order[0] != source.ID || !slices.Equal(fuseIDs(f), []uint32{7, 8}) {
		t.Fatal("应按松手位置放大到并排区域并保持成员顺序", f.split)
	}
}

func TestFuseOverviewDragReplace(t *testing.T) {
	a, h := splitTestApp(t)
	f := a.fuse
	fuseAddWin(a, h, 9, 44, "Alma", fuseWinC)
	a.fuseEnterTarget()
	fuseTicks(a, fuseSettleTicks)
	// 舞台放不下第三扇（每扇至少 fuseSplitPaneMin）：拖进来的替换最早加入的那扇
	a.fuseMoveTo(mygo.Rectangle{X: f.frame.X, Y: f.frame.Y, Width: 1100, Height: f.frame.Height})
	fuseTicks(a, fuseSettleTicks)
	l, r, s := f.slots[0], f.slots[1], f.slots[2]
	a.fusePlaceSplit(f, fuseSplitAt(l, r, .58, true), l, nil)
	fuseTicks(a, fuseSettleTicks)
	a.fuseToggleOverview(f)
	tt := ui.NewTester(a.fuseFrameView, f.frame.Width, f.frame.Height)
	settled(tt, true)
	dragRailTo(t, tt, "Alma · 空闲 · ⌘2", 175, 170)
	if !tt.HasText("松开替换 Claude") || tt.HasText("松开放在左侧") {
		t.Fatal("应按原并排组合提示替换", tt.Texts())
	}
	tt.Release(175, 170)
	tt.Frame()
	if f.split == nil || !slices.Equal(f.split.slots, []*fuseSlot{l, s}) || f.split.ratio() != .58 || f.split.oldestRight() || f.cur != s || !f.overview.expanding(s) {
		t.Fatal("替换应保留原比例和另一侧窗口", f.split)
	}
	tt.Advance(300 * time.Millisecond)
	if pxAt(tt, f.frame.Width, f.frame.Width/4, 100).R != darkTokens.card.R || pxAt(tt, f.frame.Width, f.frame.Width*3/4, 100).R != darkTokens.card.R {
		t.Fatal("两张预览均应展开到各自的并排窗口")
	}
}

func TestFuseOverviewDragZoom(t *testing.T) {
	a, h := splitTestApp(t)
	f := a.fuse
	source, keep := f.slots[0], f.cur
	overviewMarked(t, f)
	h.wins[keep.ID].minW = 780
	a.fuseToggleOverview(f)
	tt := ui.NewTester(a.fuseFrameView, f.frame.Width, f.frame.Height)
	settled(tt, false)
	card := overviewRed(tt)
	row, _ := tt.Find("Cursor · 空闲 · ⌘1")
	dragRailTo(t, tt, "Cursor · 空闲 · ⌘1", 1050, 650)
	settleHint(tt)
	hint := overviewRed(tt) // 留下的那扇在落点提示里的缩略图
	tt.Release(1050, 650)
	tt.Frame()
	if !f.overview.expanding(source) || f.split == nil || f.split.slots[1] != source || f.inputRegions() != nil || f.cover {
		t.Fatal("松手后应先在总览中放大，再交还输入")
	}
	// 拖着的那扇没有预览（跟手的是图标）：从卡片放大；留下的那扇从提示里的位置放大，不先跳回卡片
	from, now := f.overview.zoom.from, overviewRed(tt)
	near := func(a, b int) bool { return a-b <= 6 && b-a <= 6 }
	if from.X < row.X || from.X > row.X+10 || from.Y < row.Y || from.Y > row.Y+10 || card.Empty() || hint == card ||
		!near(now.Min.X, hint.Min.X) || !near(now.Max.X, hint.Max.X) || !near(now.Min.Y, hint.Min.Y) || !near(now.Max.Y, hint.Max.Y) {
		t.Fatal("首帧应从各自松手前的位置开始", from, row, card, hint, now)
	}
	card = now
	tt.Advance(fuseOverviewZoomTime * 4 / 10) // 新曲线起步柔，取与旧时长 90ms 处相当的进度（约 0.8）
	mid := overviewRed(tt)
	tt.Advance(fuseOverviewZoomTime)
	end := overviewRed(tt)
	edge := fuseRailW + int(f.split.frames[0].W)
	if mid.Dx() <= card.Dx() || end.Dx() <= mid.Dx() || absInt(end.Max.X-edge) > 6 || f.split.frames[0].W != 780 ||
		end.Min.Y > fusePad+5 || end.Max.Y < f.frame.Height-fusePad-5 ||
		pxAt(tt, f.frame.Width, edge+fuseSplitGap+20, 100).R != lightTokens.card.R {
		t.Fatal("放大终点应铺满两窗实际接受的区域", card, mid, end, f.split.frames)
	}
	fuseTicks(a, 3)
	tt.Advance(fuseOverviewSettle + 40*time.Millisecond)
	if f.overview != nil || f.inputRegions() == nil || f.cur != source || !overviewRed(tt).Empty() {
		t.Fatal("动画完成后应由真实窗口接收输入")
	}
}

func TestFuseOverviewDragRollback(t *testing.T) {
	a, h := splitTestApp(t)
	f := a.fuse
	h.wins[7].minW = f.stage.W
	a.fuseToggleOverview(f)
	v := f.overview
	tt := ui.NewTester(a.fuseFrameView, 900, 560)
	settled(tt, false)
	dragRailTo(t, tt, "Cursor · 空闲 · ⌘1", 180, 410)
	tt.Release(180, 410)
	tt.Advance(time.Second)
	if f.overview != v || v.zoom != nil || f.split != nil || f.cur.ID != 8 || v.drag != nil {
		t.Fatal("放不下时应保留总览，不得启动放大")
	}
}

// 拖起后松回卡片也不应触发点击。左栏和框外都不是预览卡片的落点。
func TestFuseOverviewDragCancel(t *testing.T) {
	for _, how := range []string{"Esc", "失焦", "左栏", "框外", "发送中", "总览已变化"} {
		t.Run(how, func(t *testing.T) {
			a, h := splitTestApp(t)
			f := a.fuse
			a.fuseToggleOverview(f)
			tt := ui.NewTester(a.fuseFrameView, 900, 560)
			settled(tt, false)
			n := len(h.calls)
			x := float32(210)
			dragRailTo(t, tt, "Cursor · 空闲 · ⌘1", x, 122)
			if !tt.HasText("松开放在左侧") {
				t.Fatal("未拖起卡片")
			}
			var jobs []func()
			switch how {
			case "Esc":
				tt.Key(0, ui.KeyEscape)
			case "失焦":
				tt.CancelPress()
			case "左栏":
				x = 22
			case "框外":
				x = -40
			case "发送中":
				a.deliverBusy = true
			case "总览已变化":
				fuseAsync = func(job func()) { jobs = append(jobs, job) }
			}
			tt.Release(x, 122)
			tt.Frame()
			if how == "总览已变化" {
				if len(jobs) == 0 {
					t.Fatal("未产生延迟落位请求")
				}
				f.closeOverview()
				a.fuseToggleOverview(f)
				for _, job := range jobs {
					job()
				}
				tt.Frame()
			}
			if f.overview == nil || f.overview.zoom != nil || f.split != nil || f.cur.ID != 8 || len(h.calls) != n || !slices.Equal(fuseIDs(f), []uint32{7, 8}) || tt.HasText("松开放在左侧") {
				t.Fatal("取消不应改变布局、切窗或残留分区提示", f.split, tt.Texts())
			}
		})
	}
}

func TestFuseOverviewDragScrolled(t *testing.T) {
	a, _ := splitTestApp(t)
	f := a.fuse
	a.fuseToggleOverview(f)
	tt := ui.NewTester(a.fuseFrameView, 820, 320)
	tt.SetPreferences(ui.Preferences{ReduceMotion: true})
	settled(tt, true)
	const label = "Cursor · 空闲 · ⌘1"
	r, ok := tt.Find(label)
	if !ok {
		t.Fatal(tt.Texts())
	}
	tt.Scroll(r.X+30, r.Y+24, 0, 60)
	tt.Frame()
	after, ok := tt.Find(label)
	if !ok || after.Y >= r.Y {
		t.Fatal("卡片不能滚动", r, after)
	}
	// 标题部分也可拖动。
	tt.Press(after.X+40, after.Y+after.H-10)
	tt.Move(680, 200)
	tt.Frame()
	if !tt.HasText("松开放在右侧") {
		t.Fatal(tt.Texts())
	}
	tt.Release(680, 200)
	tt.Frame()
	if f.split == nil || !slices.Equal(f.split.slots, []*fuseSlot{f.slots[1], f.slots[0]}) || f.overview != nil {
		t.Fatal("滚动后拖动标题未放在右侧")
	}
}

// 不能与自身并排，也不能把已在并排中的窗口当成第三窗替换。
func TestFuseOverviewDragUnavailable(t *testing.T) {
	a, h := splitTestApp(t)
	f := a.fuse
	tt := ui.NewTester(a.fuseFrameView, 900, 560)
	a.fuseToggleOverview(f)
	check := func(label string) {
		t.Helper()
		settled(tt, false)
		v, cur, split, n := f.overview, f.cur, f.split, len(h.calls)
		dragRailTo(t, tt, label, 670, 420)
		if tt.HasText("松开放在右侧") || tt.HasText("松开替换 Cursor") || tt.HasText("松开替换 Claude") {
			t.Fatal("不应出现无效的并排落点", tt.Texts())
		}
		tt.Release(670, 420)
		tt.Frame()
		if f.overview != v || v.zoom != nil || f.cur != cur || f.split != split || len(h.calls) != n {
			t.Fatal("无效拖动不应改变布局或退出总览")
		}
	}
	check("Claude · 空闲 · ⌘2")
	a.fuseStartSplit(f, f.slots[0], f.slots[1])
	fuseTicks(a, fuseSettleTicks)
	a.fuseToggleOverview(f)
	// 并排里右侧那扇拖到右侧：提示「放回」，松手不动
	check("Claude · 空闲 · ⌘1")
	if err := tt.Click("Claude · 空闲 · ⌘1"); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	if !f.overview.expanding(f.slots[1]) {
		t.Fatal("拖动结束后仍应可以点击放大")
	}
}

// 并排时在总览里拖其中一扇：过中线两扇互换（另一扇滑到对侧），各自宽度不变；拖出外框松手结束并排（用户 2026-12-15）
func TestFuseOverviewDragSwapSplit(t *testing.T) {
	a, h := splitTestApp(t)
	f := a.fuse
	l, r := f.slots[0], f.slots[1]
	a.fusePlaceSplit(f, fuseSplitAt(l, r, .6, false), r, nil)
	fuseTicks(a, fuseSettleTicks)
	overviewMarked(t, f) // 留下的那扇（当前窗口 Claude）的预览是红色
	a.fuseToggleOverview(f)
	tt := ui.NewTester(a.fuseFrameView, 900, 560)
	settled(tt, false)
	dragRailTo(t, tt, "Cursor · 空闲 · ⌘1", 200, 300)
	settleHint(tt)
	if !tt.HasText("松开放回左侧") {
		t.Fatal("拖回原来那侧应提示放回", tt.Texts())
	}
	stayed := overviewRed(tt).Min.X
	// 过中线：另一扇从右侧滑到左侧，中途在两处之间
	tt.Move(700, 300)
	tt.Frame()
	tt.Advance(60 * time.Millisecond)
	tt.Frame()
	mid := overviewRed(tt).Min.X
	settleHint(tt)
	moved := overviewRed(tt).Min.X
	if !tt.HasText("松开放在右侧") || !(moved < mid && mid < stayed) {
		t.Fatal("另一扇应滑到对侧，不是一帧换过去", stayed, mid, moved, tt.Texts())
	}
	tt.Release(700, 300)
	tt.Frame()
	fuseTicks(a, fuseSettleTicks)
	if f.split == nil || !slices.Equal(f.split.slots, []*fuseSlot{r, l}) || math.Abs(f.split.ratio()-.4) > .02 {
		t.Fatal("松手应两扇互换、各自宽度不变", f.split)
	}
	// 外框两侧的颜色按 split.slots / frames 的位置拼（fuseTintsOf）：真窗口也得跟着换了边
	if lf, rf := h.wins[l.ID].win.Frame, h.wins[r.ID].win.Frame; rf.X >= lf.X || f.split.frames[0] != rf || f.split.frames[1] != lf {
		t.Fatal("互换后真窗口应换边", lf, rf, f.split.frames)
	}
	w := h.wins[l.ID].win.Frame.W
	// 拖出外框：留下的那扇铺满提示，松手结束并排
	a.fuseToggleOverview(f)
	for f.overview == nil || f.overview.zoom != nil {
		a.fuseToggleOverview(f)
	}
	settled(tt, false)
	dragRailTo(t, tt, "Cursor · 空闲 · ⌘1", 920, 300)
	settleHint(tt)
	if !tt.HasText("松开结束横排") {
		t.Fatal("拖出外框应提示结束并排", tt.Texts())
	}
	// 改大小、置前要等应用答复：都在后台做，界面线程上不碰真窗口
	q := queueFuseAsync(t)
	onUI, n := 0, len(h.calls)
	h.beforeSet = func() {
		if !q.inBg {
			onUI++
		}
	}
	tt.Release(920, 300)
	tt.Frame()
	for i := 0; i < 4 && f.split != nil && q.next(true); i++ {
	}
	if f.split != nil || f.cur != r || !f.overview.expanding(r) {
		t.Fatal("松手应结束并排，留下的那扇放大铺满")
	}
	if onUI != 0 || slices.Contains(h.calls[n:], "raise") {
		t.Fatal("界面线程上不应改窗口大小或置前", onUI, h.calls[n:])
	}
	q.all()
	fuseTicks(a, fuseSettleTicks)
	// 结束并排不是离开融合（拆开只走专门的分离按钮）：拖着的那扇仍在融合里，也回到满宽
	if w <= 0 || h.wins[r.ID].win.Frame != f.stage || h.wins[l.ID].win.Frame != f.stage ||
		!slices.Equal(fuseIDs(f), []uint32{l.ID, r.ID}) || l.away {
		t.Fatal("结束并排后两扇都应留在融合里、铺满舞台", h.wins[l.ID].win.Frame, h.wins[r.ID].win.Frame, f.stage, fuseIDs(f))
	}
}

// 减弱动态效果：换边一帧到位，不滑
func TestFuseOverviewDragSwapReduced(t *testing.T) {
	a, _ := splitTestApp(t)
	f := a.fuse
	l, r := f.slots[0], f.slots[1]
	a.fusePlaceSplit(f, fuseSplitAt(l, r, .6, false), r, nil)
	fuseTicks(a, fuseSettleTicks)
	old := reduceMotionPref
	reduceMotionPref = true
	t.Cleanup(func() { reduceMotionPref = old })
	overviewMarked(t, f)
	a.fuseToggleOverview(f)
	tt := ui.NewTester(a.fuseFrameView, 900, 560)
	settled(tt, false)
	dragRailTo(t, tt, "Cursor · 空闲 · ⌘1", 200, 300)
	settleHint(tt)
	tt.Move(700, 300)
	tt.Frame()
	now := overviewRed(tt).Min.X
	settleHint(tt)
	if end := overviewRed(tt).Min.X; now != end || end == 0 {
		t.Fatal("减弱动态效果时换边应一帧到位", now, end)
	}
}
