package main

import (
	"bytes"
	"fmt"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"

	"github.com/toskr/native/internal/macos"
	"github.com/toskr/native/internal/store"
)

func pageWarmSeed(a *app) {
	now := time.Now()
	for i := range 400 {
		a.store.Add(store.Note{Section: store.SectionClipboard, Text: fmt.Sprintf("第 %d 条：", i) + strings.Repeat("下午的评审改到 4 点。", 1+i%9), SourceApp: "Safari", CreatedAt: now.Add(-time.Duration(i) * time.Minute)})
	}
	for i := range 60 {
		a.store.Add(store.Note{Section: store.SectionInbox, Text: fmt.Sprintf("笔记 %d：", i) + strings.Repeat("再走一遍更新链路。\n", 1+i%9), SourceApp: "备忘录"})
	}
	for i := range 20 {
		a.store.AddTask(store.Task{Text: fmt.Sprintf("任务 %d", i), DueAt: now.Add(time.Duration(i-8) * 3 * time.Hour), DurationMin: 30})
	}
	a.reload()
}

// 隔了 240 帧以上（排版缓存已丢）再点侧栏选项：光标先到入口上的，首帧应明显比没预热的快（用户 2026-12-19：切换融合选项会卡一下）。
func TestPageWarmFirstFrame(t *testing.T) {
	a, _, _, _ := fuseTestApp(t)
	pageWarmSeed(a)
	a.fuseEnterTarget()
	tt := ui.NewTester(a.panelView, 380, 1100)
	open := func(p int, warm bool) time.Duration {
		for range 260 {
			tt.Frame()
		}
		tt.Advance(2 * pageWarmKeep)
		if warm {
			a.warm.full = true // 接着展开的是完整面板
			a.warmPage(tt.Now(), p)
			tt.Frame()
			tt.Advance(300 * time.Millisecond) // 光标移到入口上到点下去，总要隔一会儿
		}
		a.fuseShowMain(p, false)
		s := time.Now()
		tt.Frame()
		d := time.Since(s)
		tt.Advance(time.Second)
		a.fuseSetOpen(false)
		tt.Advance(time.Second)
		return d
	}
	for _, p := range []int{pageClip, pageNotes} {
		open(p, false)
		cold, warm := time.Hour, time.Hour
		for range 4 {
			cold, warm = min(cold, open(p, false)), min(warm, open(p, true))
		}
		t.Logf("第 %d 页 没预热 %v 预热 %v", p, cold, warm)
		if warm > cold/2 {
			t.Errorf("第 %d 页预热后首帧 %v，没预热 %v：应不到一半", p, warm, cold)
		}
	}
}

// 预热只排版：侧脊画面、停留的页、滚动位置、发送目标都不变，之后展开看到的也一样。
func TestPageWarmInvisible(t *testing.T) {
	shot := func(warm bool) (closed, moving, opened []byte, ys [3]float32, page int) {
		a, _, _, _ := fuseTestApp(t)
		pageWarmSeed(a)
		a.fuseEnterTarget()
		tt := ui.NewTesterWith(a.panelView, 380, 900, ui.TesterOptions{Now: time.Unix(1_800_000_000, 0)})
		for _, p := range []int{pageClip, pageNotes, pageTasks} { // 各页都滚到底
			a.fuseShowMain(p, false)
			tt.Frame()
			tt.Advance(time.Second)
			a.clipScroll.Y, a.noteScroll.Y, a.taskScroll.Y = 1e6, 1e6, 1e6
			tt.Frame()
			tt.Frame()
		}
		a.switchPage(pageNotes)
		tt.Advance(time.Second)
		a.fuseSetOpen(false)
		tt.Advance(2 * pageWarmKeep)
		for _, p := range []int{pageClip, pageTasks, pageNotes} { // 最后排的就是马上要展开的那一页
			if warm {
				a.warmPage(tt.Now(), p)
				if !slices.Equal(a.warm.want, []int{p}) {
					t.Fatalf("第 %d 页应排进预热：%v", p, a.warm.want)
				}
			}
			tt.Frame()
			if warm && len(a.warm.at) != 3 {
				t.Fatal("应记下排过的时刻")
			}
			tt.Advance(300 * time.Millisecond)
		}
		closed = bytes.Clone(tt.Image().Pix)
		ys, page = [3]float32{a.clipScroll.Y, a.noteScroll.Y, a.taskScroll.Y}, a.page
		a.fuseShowMain(-1, false)
		tt.Frame()
		tt.Advance(60 * time.Millisecond)
		moving = bytes.Clone(tt.Image().Pix)
		tt.Advance(time.Second)
		return closed, moving, bytes.Clone(tt.Image().Pix), ys, page
	}
	c0, m0, o0, y0, p0 := shot(false)
	c1, m1, o1, y1, p1 := shot(true)
	if y0 != y1 || p0 != p1 {
		t.Fatalf("预热改了滚动位置或停留的页：%v 第 %d 页 → %v 第 %d 页", y0, p0, y1, p1)
	}
	if !bytes.Equal(c0, c1) {
		t.Error("预热后侧脊画面变了")
	}
	if !bytes.Equal(m0, m1) {
		t.Error("预热后展开途中的画面变了")
	}
	if !bytes.Equal(o0, o1) {
		t.Error("预热后展开的面板画面变了")
	}
}

// 没人操作时一拍排一页，各页只排一次；正在操作时不排。
func TestPageWarmIdle(t *testing.T) {
	a, _, _, _ := fuseTestApp(t)
	pageWarmSeed(a)
	a.fuseEnterTarget()
	tt := ui.NewTester(a.panelView, 380, 900)
	tt.Frame()
	clear(a.warm.at) // 夹具建应用时已经画过笔记页
	idle := false
	fuseInputIdle = func() bool { return idle }
	a.fuseTick()
	if len(a.warm.want) != 0 {
		t.Fatal("正在操作时不应预热")
	}
	idle = true
	for i, p := range a.visiblePages() {
		a.fuseTick()
		if !slices.Equal(a.warm.want, []int{p}) {
			t.Fatalf("第 %d 拍应排第 %d 页：%v", i+1, p, a.warm.want)
		}
		tt.Frame()
	}
	a.fuseTick()
	if len(a.warm.want) != 0 {
		t.Fatal("各页都排过了，不应再排")
	}
}

// 面板开着按下 ⌘：别的页先排好，画面不变，再按方向键照常换页（用户 2026-12-19：快捷键切页也提前排版）。
func TestPageWarmKeys(t *testing.T) {
	old, flags := heldMods, uint64(0)
	heldMods = func() uint64 { return flags }
	t.Cleanup(func() { heldMods = old })
	a, _, _, _ := fuseTestApp(t)
	pageWarmSeed(a)
	a.fuseEnterTarget()
	tt := ui.NewTesterWith(a.panelView, 380, 900, ui.TesterOptions{Now: time.Unix(1_800_000_000, 0)})
	a.fuseShowMain(pageNotes, false)
	tt.Frame()
	tt.Advance(time.Second)
	a.switchPage(pageTasks)
	tt.Frame()
	tt.Advance(time.Second)
	a.switchPage(pageNotes)
	tt.Frame()
	tt.Advance(time.Second + 2*pageWarmKeep)
	warmed := func() (out []int) {
		for _, p := range a.visiblePages() {
			if p != a.page && tt.Now().Sub(a.warm.at[p]) < 200*time.Millisecond {
				out = append(out, p)
			}
		}
		return out
	}
	before := bytes.Clone(tt.Image().Pix)
	tt.HoldModifiers(ui.Cmd) // 界面上残留的 ⌘：键盘上并没有按着
	tt.Frame()
	if got := warmed(); got != nil {
		t.Fatalf("没真按着 ⌘ 不应排：%v", got)
	}
	tt.HoldModifiers(0)
	flags = macos.FlagCommand
	tt.HoldModifiers(ui.Cmd)
	tt.Frame()
	tt.Advance(50 * time.Millisecond)
	if got := warmed(); len(got) != len(a.visiblePages())-1 {
		t.Fatalf("按下 ⌘ 应把别的页都排好：%v", got)
	}
	if !bytes.Equal(before, tt.Image().Pix) {
		t.Error("排别的页时画面变了")
	}
	pages := a.visiblePages()
	i := slices.Index(pages, pageNotes)
	d, key := 1, ui.KeyRight
	if i == len(pages)-1 {
		d, key = -1, ui.KeyLeft
	}
	clear(a.warm.at)
	tt.Key(ui.Cmd, key)
	tt.Advance(100 * time.Millisecond)
	if a.page != pages[i+d] {
		t.Fatalf("应换到第 %d 页：%d", pages[i+d], a.page)
	}
	if got := warmed(); !slices.Equal(got, []int{pageNotes}) { // 旧页还在滑出，本来就在画
		t.Fatalf("换页动画播着时不应排别的页：%v", got)
	}
}

// 侧脊收着：快捷键的修饰键按齐、或双击的第一击松开时排要展开的页；已经展开的不排第二遍。
func TestPageWarmSpineKeys(t *testing.T) {
	a, _, _, _ := fuseTestApp(t)
	pageWarmSeed(a)
	a.fuseEnterTarget()
	tt := ui.NewTester(a.panelView, 380, 900)
	a.switchPage(pageTasks)
	tt.Frame()
	tt.Advance(2 * pageWarmKeep)
	a.warmSpine(tt.Now(), true, true)
	if !slices.Equal(a.warm.want, []int{pageTasks, pageNotes}) {
		t.Fatalf("应排停留的页和笔记页：%v", a.warm.want)
	}
	a.fuseShowMain(pageTasks, false)
	a.warm.want = a.warm.want[:1]
	tt.Frame()
	if len(a.warm.want) != 0 || a.warm.undo != nil {
		t.Fatal("这一帧已经画出来的页不应再排一遍")
	}
	tt.Advance(2 * pageWarmKeep)
	if a.warmSpine(tt.Now(), true, false); len(a.warm.want) != 0 {
		t.Fatal("已经展开了，不用排")
	}
}

// 在侧栏入口上停够久再点：悬停排队与点击展开落在同一帧，同一页不能建两遍（mygo 会 panic）。
func TestPageWarmHoverThenClick(t *testing.T) {
	a, _, _, _ := fuseTestApp(t)
	pageWarmSeed(a)
	a.fuseEnterTarget()
	tt := ui.NewTester(a.panelView, 380, 900)
	for p, label := range map[int]string{pageClip: "打开剪贴板", pageNotes: "打开笔记", pageTasks: "打开任务"} {
		tt.Frame()
		r, ok := tt.Find(label)
		if !ok {
			t.Fatalf("侧脊上没有「%s」", label)
		}
		x, y := r.X+r.W/2, r.Y+r.H/2
		tt.Move(x, y)
		tt.Press(x, y)
		tt.Advance(2 * pageWarmKeep)
		tt.Release(x, y)
		tt.Advance(time.Second)
		if !a.fuse.cardOn() || a.page != p {
			t.Fatalf("「%s」应弹出第 %d 页：%v 第 %d 页", label, p, a.fuse.cardOn(), a.page)
		}
		a.fuseCardClose("测试")
		tt.Advance(time.Second)
	}
}

// 第一帧比一帧长：多出来的时间要退给动画；之后的慢帧照实际时间走。
func TestFuseFrameMeterLate(t *testing.T) {
	t0 := time.Unix(1_800_000_000, 0)
	var m fuseFrameMeter
	if late := m.tick(t0); late != 0 {
		t.Fatalf("第一帧没有可比的：%v", late)
	}
	if late := m.tick(t0.Add(60 * time.Millisecond)); late != 60*time.Millisecond-time.Second/60 {
		t.Fatalf("应退回第一帧多花的时间：%v", late)
	}
	if late := m.tick(t0.Add(160 * time.Millisecond)); late != 0 {
		t.Fatalf("只退一次：%v", late)
	}
	if m.worst != 100*time.Millisecond || m.worstAt != 3 || m.slow != 2 {
		t.Fatalf("最长间隔应记在第 3 帧：%+v", m)
	}
}

// 总览展开的第一帧慢了 100ms：第二帧仍接着从头展开，不一下跳过去一截（用户 2026-12-19）。
func TestFuseOverviewSlowFirstFrame(t *testing.T) {
	position := func(slow time.Duration) float32 {
		a, _ := splitTestApp(t)
		f := a.fuse
		overviewMarked(t, f)
		tt := ui.NewTester(a.fuseFrameView, 1080, 675)
		settled(tt, true)
		if err := tt.Click("窗口总览"); err != nil {
			t.Fatal(err)
		}
		tt.Frame()
		z := &f.overview.enter
		z.start = tt.Now().Add(-slow)
		z.meter = fuseFrameMeter{start: z.start, last: z.start, frames: 1}
		tt.Advance(20 * time.Millisecond) // 下一帧在 1/60 秒后
		if z.meter.frames != 2 {
			t.Fatalf("应正好又画了一帧：%d", z.meter.frames)
		}
		return z.position
	}
	want, got := position(0), position(100*time.Millisecond)
	if d := want - got; d < -0.01 || d > 0.01 {
		t.Fatalf("第二帧应在 %.3f，却在 %.3f", want, got)
	}
}
