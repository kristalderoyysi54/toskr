package main

import (
	"image"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"

	"github.com/toskr/native/internal/store"
)

// 主面板上这些条 / 层出现和消失都要有过渡（用户 2026-12-16「动画从哪里进、从哪里出，都要有空间连续性」）：
// 消失后 40ms，它原来那一横条的画面应仍带着它的残影，与完全收好时不同；之前它们是瞬间没的，两帧一样。
// 只比它所在的那一横条：取消勾选时卡片的选中色本身也在淡出，比整屏会让没有退场的旧版也通过。
func TestPanelBarsLeaveGradually(t *testing.T) {
	for _, c := range []struct {
		name, probe string // probe：显示时它里面的一段文字，用来定位比较的横条
		show, hide  func(a *app)
	}{
		{"批量条", "已选 1", func(a *app) { a.chosen.Add(a.notes[0].ID) }, func(a *app) { a.chosen.Clear() }},
		{"最近发送抽屉", "暂无发送记录", func(a *app) { a.drawerOpen = true }, func(a *app) { a.drawerOpen = false }},
	} {
		t.Run(c.name, func(t *testing.T) {
			a, tt := testApp(t, "第一条", "第二条")
			tt.SetSize(380, 560) // 横条按 380 宽换算像素（bandOf）
			a.switchPage(pageNotes)
			settle(tt)
			c.show(a)
			settle(tt)
			r, ok := tt.Find(c.probe)
			if !ok {
				t.Fatalf("找不到「%s」 %v", c.probe, tt.Texts())
			}
			c.hide(a)
			tt.Frame()
			tt.Advance(40 * time.Millisecond)
			tt.Frame()
			mid := bandOf(tt.Image(), r.Y-8, r.Y+r.H+8)
			settle(tt)
			if samePix(mid, bandOf(tt.Image(), r.Y-8, r.Y+r.H+8)) {
				t.Fatalf("%s消失后 40ms 它那一横条已与收好时一样：没有退场过渡", c.name)
			}
		})
	}
}

// 目标条展开区、回车确认条展开时把下面的内容推开：40ms 时下面的元素在起点与终点之间，不是一下跳到终点。
func TestPanelTopBarsPushGradually(t *testing.T) {
	for _, c := range []struct {
		name, below string // below：条下面用来量位置的文字
		show        func(a *app)
	}{
		{"目标条展开区", "剪贴", func(a *app) { a.lensOpen = true }},
		{"回车确认条", "第一条", func(a *app) { a.enterAsk = []store.Note{{Text: "x"}} }},
	} {
		t.Run(c.name, func(t *testing.T) {
			a, tt := testApp(t, "第一条")
			settle(tt)
			y0 := textY(t, tt, c.below)
			c.show(a)
			tt.Frame()
			tt.Advance(40 * time.Millisecond)
			tt.Frame()
			mid := textY(t, tt, c.below)
			settle(tt)
			end := textY(t, tt, c.below)
			if !(end > y0+4 && mid > y0+0.5 && mid < end-0.5) {
				t.Fatalf("「%s」应逐帧下移：起点 %.1f、40ms %.1f、终点 %.1f", c.below, y0, mid, end)
			}
		})
	}
}

// TestPanelMotionShots：设了 TOSKR_SHOT_DIR 时，把几处进出场按 0 / 40 / 80 / 160 / 400ms 各存一帧，供目检。
func TestPanelMotionShots(t *testing.T) {
	dir := os.Getenv("TOSKR_SHOT_DIR")
	if dir == "" {
		t.Skip("set TOSKR_SHOT_DIR")
	}
	for _, c := range []struct {
		name   string
		act    func(a *app)
		before func(a *app)
	}{
		{"lens-open", func(a *app) { a.lensOpen = true }, nil},
		{"drawer-open", func(a *app) { a.drawerOpen = true }, func(a *app) { a.lensOpen = true }},
		{"quick-open", func(a *app) { a.quickOpen = true }, func(a *app) { a.lensOpen = true }},
		{"task-open", func(a *app) { a.taskOpen = a.store.Tasks()[0].ID }, func(a *app) { a.switchPage(pageTasks); a.taskSub = 1 }},
		{"task-close", func(a *app) { a.taskOpen = "" }, func(a *app) { a.switchPage(pageTasks); a.taskSub = 1; a.taskOpen = a.store.Tasks()[0].ID }},
	} {
		a, tt := testApp(t, "第一条", "第二条")
		tt.SetSize(380, 560)
		a.store.AddTask(store.Task{Text: "甲任务"})
		a.store.AddTask(store.Task{Text: "乙任务"})
		a.reload()
		if c.before != nil {
			c.before(a)
		}
		settle(tt)
		c.act(a)
		tt.Frame()
		last := time.Duration(0)
		for _, ms := range []int{0, 40, 80, 160, 400} {
			d := time.Duration(ms) * time.Millisecond
			tt.Advance(d - last)
			last = d
			tt.Frame()
			save(t, filepath.Join(dir, "motion-"+c.name+"-"+itoa(ms)+".png"), tt.Image())
		}
	}
}

// unfold：等一段折叠过渡（展开区、横幅、任务编辑区，200ms 补间或 springSnappy）走完；用户不会在它展开的同一帧里点里面的东西。
func unfold(tt *ui.Tester) {
	tt.Advance(400 * time.Millisecond)
	tt.Frame()
}

// TestPanelMotionVariantShots：Platinum 与横栏布局下顶部条的平移、带展开区时关抽屉（缩回那一行），逐帧存图供目检。
func TestPanelMotionVariantShots(t *testing.T) {
	dir := os.Getenv("TOSKR_SHOT_DIR")
	if dir == "" {
		t.Skip("set TOSKR_SHOT_DIR")
	}
	old := curScheme
	t.Cleanup(func() { curScheme = old })
	for _, c := range []struct {
		name         string
		w, h         int
		setup, act   func(a *app)
		scheme, edge string
	}{
		{"pt-lens-open", 380, 560, nil, func(a *app) { a.lensOpen = true }, "platinum", ""},
		{"bar-enter-ask", 1400, 320, nil, func(a *app) { a.enterAsk = []store.Note{{Text: "x"}} }, "", "bottom"},
		{"drawer-close", 380, 560, func(a *app) { a.lensOpen = true; a.drawerOpen = true }, func(a *app) { a.drawerOpen = false }, "", ""},
		{"drawer-close-plain", 380, 560, func(a *app) { a.drawerOpen = true }, func(a *app) { a.drawerOpen = false }, "", ""},
		{"selbar-exit", 380, 560, func(a *app) { a.chosen.Add(a.notes[0].ID) }, func(a *app) { a.chosen.Clear() }, "", ""},
	} {
		a, tt := testApp(t, "第一条", "第二条")
		curScheme = "default"
		if c.scheme != "" {
			a.patchSettings(func(x *store.Settings) { x.ColorScheme = c.scheme })
			curScheme = c.scheme
		}
		if c.edge != "" {
			a.patchSettings(func(x *store.Settings) { x.SidebarEdge = c.edge })
		}
		tt.SetSize(c.w, c.h)
		if c.setup != nil {
			c.setup(a)
		}
		settle(tt)
		c.act(a)
		tt.Frame()
		last := time.Duration(0)
		for _, ms := range []int{0, 40, 80, 160, 400} {
			d := time.Duration(ms) * time.Millisecond
			tt.Advance(d - last)
			last = d
			tt.Frame()
			save(t, filepath.Join(dir, "motion-"+c.name+"-"+itoa(ms)+".png"), tt.Image())
		}
	}
}

func settle(tt *ui.Tester) {
	for range 4 {
		tt.Frame()
		tt.Advance(500 * time.Millisecond)
	}
	tt.Frame()
}

func textY(t *testing.T, tt *ui.Tester, s string) float32 {
	t.Helper()
	r, ok := tt.Find(s)
	if !ok {
		t.Fatalf("找不到「%s」 %v", s, tt.Texts())
	}
	return r.Y
}

// bandOf：图里 [y0, y1)（逻辑坐标，按图宽与 380 的比例换算成像素）这一横条的拷贝。
func bandOf(m *image.RGBA, y0, y1 float32) *image.RGBA {
	scale := float32(m.Rect.Dx()) / 380
	r := image.Rect(0, int(y0*scale), m.Rect.Dx(), int(y1*scale)).Intersect(m.Rect)
	c := image.NewRGBA(r)
	for y := r.Min.Y; y < r.Max.Y; y++ {
		copy(c.Pix[(y-r.Min.Y)*c.Stride:], m.Pix[(y-m.Rect.Min.Y)*m.Stride+(r.Min.X-m.Rect.Min.X)*4:][:r.Dx()*4])
	}
	return c
}

func samePix(a, b *image.RGBA) bool {
	if a.Rect != b.Rect {
		return false
	}
	for i := range a.Pix {
		if a.Pix[i] != b.Pix[i] {
			return false
		}
	}
	return true
}
