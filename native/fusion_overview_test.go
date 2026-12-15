package main

import (
	"image"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/toskr/native/internal/macos"
)

func TestFuseOverviewSwitch(t *testing.T) {
	a, _, h, _ := fuseTestApp(t)
	a.sys = &frontSys{front: macos.FrontApp{PID: 43}}
	a.fuseEnterTarget()
	f := a.fuse
	fuseAddWin(a, h, 8, 43, "Claude", fuseWinB)
	a.fuseEnterTarget()
	fuseTicks(a, fuseSettleTicks)
	f.agents.apply("claude ask 500 question")
	a.fuseOwned(map[int32]int32{500: 43}, nil)
	tt := ui.NewTester(a.fuseFrameView, 1080, 675)
	settled(tt, false)
	click := func(label string) {
		t.Helper()
		if err := tt.Click(label); err != nil {
			t.Fatalf("%s: %v %v", label, err, tt.Texts())
		}
		settled(tt, false)
	}
	click("窗口总览")
	if f.overview == nil || a.fuseCanPreview(f) {
		t.Fatal("总览未打开或仍允许悬停预览")
	}
	for _, want := range []string{"无录屏权限", "Cursor · 空闲 · ⌘1", "Claude · 需要你处理 · ⌘2", "添加窗口"} {
		if _, ok := tt.Find(want); !ok {
			t.Fatalf("缺少 %s %v", want, tt.Texts())
		}
	}
	f.agents.apply("claude done 500 question")
	a.fuseSeen()
	tt.Frame()
	if _, ok := tt.Find("Claude · 已完成 · ⌘2"); !ok {
		t.Fatal("总览不应消除完成状态", tt.Texts())
	}
	tt.Key(0, ui.KeyEscape)
	tt.Frame()
	if f.overview != nil || f.cur.ID != 8 {
		t.Fatal("Esc 应保留当前应用")
	}
	click("窗口总览")
	click("Cursor · 空闲 · ⌘1")
	if f.overview != nil || f.cur.ID != 7 || h.order[0] != 7 {
		t.Fatal("点击没有切换到窗口")
	}
	fuseTicks(a, fuseSettleTicks)
	click("窗口总览")
	tt.Key(ui.Cmd, ui.Key2)
	tt.Frame()
	if f.overview != nil || f.cur.ID != 8 {
		t.Fatal("⌘2 应切换并关闭总览")
	}
	fuseTicks(a, fuseSettleTicks)
	click("窗口总览")
	click("添加窗口")
	if f.overview != nil || a.batch == nil || !f.open {
		t.Fatal("应打开原有批量选择器")
	}
}

func TestFuseOverviewRefresh(t *testing.T) {
	a, _, _, now := fuseTestApp(t)
	a.fuseEnterTarget()
	f := a.fuse
	prev := fuseOverviewImage
	t.Cleanup(func() { fuseOverviewImage = prev })
	allowed := true
	fuseCanCapture = func() bool { return allowed }
	calls := 0
	fuseOverviewImage = func(id uint32, pid int32) (*image.NRGBA, string) {
		if id != 7 || pid != 42 {
			t.Fatal("采集了其他窗口")
		}
		calls++
		return image.NewNRGBA(image.Rect(0, 0, 32+calls, 32)), itoa(calls)
	}
	a.fuseToggleOverview(f)
	v := f.overview
	first := v.cards[f.cur].thumb
	a.fuseOverviewTick(f)
	if calls != 1 || first == nil {
		t.Fatal("首次立即刷新，重复调用应限频")
	}
	*now = now.Add(time.Second)
	a.fuseOverviewTick(f)
	card := v.cards[f.cur]
	if w, _ := first.Size(); calls != 2 || card.thumb != first || card.title != "2" || w != 34 {
		t.Fatal("刷新应复用位图并同步标题")
	}
	allowed = false
	*now = now.Add(time.Second)
	a.fuseOverviewTick(f)
	if v.capture || len(v.cards) != 0 || calls != 2 {
		t.Fatal("撤权后还保留图像")
	}
	allowed = true
	var jobs []func()
	fuseAsync = func(fn func()) { jobs = append(jobs, fn) }
	for range 2 {
		*now = now.Add(time.Second)
		a.fuseOverviewTick(f)
	}
	if len(jobs) != 1 {
		t.Fatal("慢采集不应积压")
	}
	f.closeOverview()
	jobs[0]()
	if calls != 2 || len(v.cards) != 0 {
		t.Fatal("关闭后继续采集")
	}
}

func TestFuseOverviewDismiss(t *testing.T) {
	a, _, h, _ := fuseTestApp(t)
	a.fuseEnterTarget()
	f := a.fuse
	a.fuseToggleOverview(f)
	h.wins[f.cur.ID].win.PID++
	a.fuseOverviewPick(f, f.cur)
	if f.overview == nil {
		t.Fatal("不能切入被其他进程复用的窗口")
	}
	a.fuseSetPark(fuseParkSpace)
	if f.overview != nil {
		t.Fatal("换桌面必须停止采集")
	}
	a.fuseSetPark(0)
	a.fuseToggleOverview(f)
	a.fuseSetOpen(true)
	if f.overview != nil {
		t.Fatal("面板展开后必须恢复舞台")
	}
}

func TestFuseOverviewGrid(t *testing.T) {
	for _, tc := range []struct {
		w, h float32
		n    int
	}{{240, 220, 1}, {616, 466, 4}, {966, 746, 9}, {1558, 1013, 9}} {
		columns, w, h, gap := fuseOverviewGrid(tc.w, tc.h, tc.n)
		rows := (tc.n + columns - 1) / columns
		if (w+gap)*float32(columns)+gap > tc.w+0.1 || (h+43+gap)*float32(rows)+gap+52 > tc.h+0.1 {
			t.Errorf("内容超出可见区域 %+v: %d 列 %.1f × %.1f", tc, columns, w, h)
		}
	}
}
