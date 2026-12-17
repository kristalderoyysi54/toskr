package main

import (
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
)

// fuseQueue：后台任务先排着，由测试决定什么时候跑；跑的时候 inBg 为真。
type fuseQueue struct {
	jobs []func()
	inBg bool
}

func queueFuseAsync(t *testing.T) *fuseQueue {
	q := &fuseQueue{}
	prev := fuseAsync
	t.Cleanup(func() { fuseAsync = prev })
	fuseAsync = func(fn func()) { q.jobs = append(q.jobs, fn) }
	return q
}

// next：跑排在最前面的一个（ui 为真时当作界面线程上的动作跑）
func (q *fuseQueue) next(ui bool) bool {
	if len(q.jobs) == 0 {
		return false
	}
	job := q.jobs[0]
	q.jobs = q.jobs[1:]
	q.inBg = !ui
	job()
	q.inBg = false
	return true
}

func (q *fuseQueue) all() {
	for q.next(false) {
	}
}

// 总览里选好两扇窗开始并排：改大小、置前要等应用答复，不在界面线程上等（用户 2026-12-15）。
// 点下去这一拍不动窗口；后台摆好后在界面线程上收尾，摆的期间定时检查不把半宽的窗口当成被挪走。
func TestFuseStartSplitFromOverviewNoBlock(t *testing.T) {
	a, h := splitTestApp(t)
	f := a.fuse
	l, r := f.slots[0], f.slots[1]
	tt := ui.NewTester(a.fuseFrameView, 1080, 675)
	settled(tt, false)
	click := func(label string) {
		t.Helper()
		if err := tt.Click(label); err != nil {
			t.Fatal(err, label, tt.Texts())
		}
		settled(tt, false)
	}
	click("窗口总览")
	click("横排")
	click("Cursor · 空闲 · ⌘1")
	click("Claude · 空闲 · ⌘2")
	q := queueFuseAsync(t)
	onUI := 0
	h.beforeSet = func() {
		if !q.inBg {
			onUI++
		}
	}
	raises := len(h.calls)
	if err := tt.Click("横排 2 个"); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	// 卡片的动作也排在队列里（在界面线程上跑）：只跑它，再看界面线程上做了什么
	for i := 0; i < 4 && !f.placing && q.next(true); i++ {
	}
	if !f.placing {
		t.Fatal("应在后台摆放两扇窗")
	}
	if onUI != 0 {
		t.Fatalf("界面线程上改了 %d 次窗口大小", onUI)
	}
	for _, c := range h.calls[raises:] {
		if c == "raise" {
			t.Fatal("界面线程上不应置前窗口")
		}
	}
	if f.split != nil {
		t.Fatal("摆好之前不算并排")
	}
	fuseTicks(a, 6)
	if f.overview == nil {
		t.Fatal("摆的期间总览照常显示")
	}
	q.all()
	fuseTicks(a, 10)
	if f.placing || f.split == nil || f.overview != nil {
		t.Fatalf("摆好后应进入并排并收起总览：placing=%t split=%v", f.placing, f.split != nil)
	}
	fr := f.split.frames
	if h.wins[l.ID].win.Frame != fr[0] || h.wins[r.ID].win.Frame != fr[1] || fr[0].X != f.stage.X || fr[1].X+fr[1].W != f.stage.X+f.stage.W {
		t.Fatalf("两扇窗应各占一侧：%v %v", h.wins[l.ID].win.Frame, h.wins[r.ID].win.Frame)
	}
}

// 摆的期间融合变了（开始拖外框）：不认这次并排，两扇窗排队回到舞台
func TestFuseStartSplitStaleOnFinish(t *testing.T) {
	a, _ := splitTestApp(t)
	f := a.fuse
	l, r := f.slots[0], f.slots[1]
	q := queueFuseAsync(t)
	a.fuseStartSplit(f, l, r)
	if !f.placing {
		t.Fatal("应在后台摆放")
	}
	f.resize = &fuseResize{}
	q.all()
	f.resize = nil
	if f.placing || f.split != nil {
		t.Fatal("这次摆放不应被采用")
	}
	if !l.returning || !r.returning || !f.strays {
		t.Fatal("两扇窗应排队回到舞台")
	}
}

// 总览里拖卡片去并排：两扇窗在后台摆的期间放大动画停在卡片上，不因当前窗口还没换过来就收掉总览；摆好后照常放大到并排区域
func TestFuseOverviewDragSplitWaitsForPlacing(t *testing.T) {
	a, _ := splitTestApp(t)
	f := a.fuse
	source := f.slots[0]
	a.fuseToggleOverview(f)
	tt := ui.NewTester(a.fuseFrameView, 900, 560)
	settled(tt, false)
	q := queueFuseAsync(t)
	dragRailTo(t, tt, "Cursor · 空闲 · ⌘1", 180, 410)
	tt.Release(180, 410)
	tt.Frame()
	for i := 0; i < 4 && !f.placing && q.next(true); i++ {
	}
	if !f.placing {
		t.Fatal("应在后台摆放")
	}
	for i := 0; i < 5; i++ {
		tt.Advance(50 * time.Millisecond)
		tt.Frame()
		fuseTicks(a, 1)
	}
	if f.overview == nil || f.overview.zoom == nil {
		t.Fatal("摆的期间总览和放大应保持")
	}
	q.all()
	tt.Frame()
	if f.split == nil || f.cur != source || !f.overview.expanding(source) {
		t.Fatal("摆好后应从卡片放大到并排区域")
	}
}
