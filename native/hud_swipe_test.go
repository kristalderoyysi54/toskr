package main

import (
	"errors"
	"testing"
	"time"

	"github.com/egoist/mygo"
	"github.com/egoist/mygo/ui"
)

const longErr = "Post \"https://api.example.com/v1/chat/completions\": dial tcp: lookup api.example.com: no such host (after 3 retries, last at 21:04:11, proxy=system)"

// 失败气泡：显示的可以截短，「复制原因」给全的；点完按钮自己变勾，气泡不收。
func TestHUDCopyReason(t *testing.T) {
	a, _ := testApp(t)
	sys := &recSys{}
	a.sys = sys
	hud := ui.NewTester(a.hudView, hudW, a.hudTall()+8)
	a.showHUD("warn", "连接失败："+truncateRunes(errText(errors.New(longErr)), 80))
	hud.Frame()
	shotLD(t, a, hud, "hud-reason")
	mustClick(t, hud, "复制原因")
	if w := sys.sent(); len(w) != 1 || w[0] != "连接失败："+longErr {
		t.Fatalf("复制的是没截短的整句：%q", w)
	}
	if !hud.HasText("已复制") || a.hudWhy == "" || a.hudKind != "warn" {
		t.Fatalf("按钮变勾、气泡不收：%v", hud.Texts())
	}
	shotLD(t, a, hud, "hud-reason-copied")

	// 和「重试」并排时「重试」在前
	a.showHUD("warn", errText(errors.New("目标没到前台")))
	a.hudOfferAction("重试", "rotate-ccw", func() {})
	hud.Frame()
	retry, ok1 := hud.Find("重试")
	why, ok2 := hud.Find("复制原因")
	if !ok1 || !ok2 || why.X < retry.X+retry.W || why.Y != retry.Y {
		t.Fatalf("两颗并排，「重试」在前：%v %v", retry, why)
	}
	shotLD(t, a, hud, "hud-reason-retry")

	for _, x := range [][2]string{{"warn", "剪贴板忙，请重试"}, {"info", "目标没到前台"}} {
		a.showHUD(x[0], x[1])
		hud.Frame()
		if hud.HasText("复制原因") || a.hudActionable() {
			t.Fatalf("没有报错可查的提示不给这颗按钮：%v", x)
		}
	}
}

// 往右拨走：拖够远或够快才收；没拨够回原位；拖过的不算点击。
func TestHUDSwipe(t *testing.T) {
	a, _ := testApp(t, "一条")
	a.hud = &mygo.Window{} // 用测试时钟推进进出场，不创建原生窗口；收起后还有协程要用它，结束时不清空
	tt := ui.NewTester(a.hudView, hudW, hudH+28)
	show := func() ui.Rect {
		t.Helper()
		a.hudKind, a.hudText, a.hudUndo, a.hudSwipe = "ok", "已删除 1 条", func() {}, hudSwipe{}
		a.hudAt, a.hudLeaveAt, a.hudLeaving = time.Time{}, time.Time{}, false
		tt.Frame()
		tt.Advance(time.Second)
		tt.Frame()
		r, ok := tt.Find("已删除 1 条")
		if !ok {
			t.Fatal(tt.Texts())
		}
		return r
	}
	drag := func(dist float32, took time.Duration) (from ui.Rect) {
		t.Helper()
		from = show()
		x, y := from.X+6, from.Y+from.H/2
		tt.Press(x, y)
		tt.Frame()
		tt.Advance(took)
		tt.Move(x+dist, y)
		tt.Frame()
		if now, _ := tt.Find("已删除 1 条"); dist > 0 && now.X < from.X+dist-1 {
			t.Fatalf("气泡应跟着指针：挪 %v，气泡在 %v → %v", dist, from.X, now.X)
		}
		tt.Release(x+dist, y)
		tt.Frame()
		return from
	}

	from := drag(20, time.Second)
	if a.hudLeaving || !a.hudSwipe.out.IsZero() || a.hudKind != "ok" {
		t.Fatal("慢慢挪 20 点：不收，也不算点击")
	}
	tt.Advance(time.Second)
	tt.Frame()
	if now, _ := tt.Find("已删除 1 条"); abs32(now.X-from.X) > .5 {
		t.Fatalf("没拨够要回原位：%v → %v", from.X, now.X)
	}
	drag(60, time.Second)
	if !a.hudLeaving || a.hudSwipe.out.IsZero() {
		t.Fatal("拨过 45 点应收起")
	}
	tt.Advance(100 * time.Millisecond)
	tt.Frame()
	if now, _ := tt.Find("已删除 1 条"); now.X < from.X+100 {
		t.Fatalf("应往右滑出去：%v → %v", from.X, now.X)
	}
	drag(20, 100*time.Millisecond)
	if !a.hudLeaving {
		t.Fatal("拨得快，不到 45 点也收起")
	}
	drag(-80, time.Second)
	if a.hudLeaving {
		t.Fatal("往左拨不收")
	}

	// 触控板两指往右扫：停手（或进入惯性）时再定；竖着的不理
	r := show()
	tt.Scroll(r.X+6, r.Y+4, -30, 0)
	tt.Scroll(r.X+6, r.Y+4, -30, 2)
	tt.Frame()
	if a.hudLeaving || a.hudSwipe.x != 60 {
		t.Fatalf("手还没抬：%+v", a.hudSwipe)
	}
	tt.Advance(hudSwipeRest + time.Millisecond)
	tt.Frame()
	if !a.hudLeaving || a.hudSwipe.out.IsZero() {
		t.Fatalf("停手后应收起：%+v", a.hudSwipe)
	}
	r = show()
	tt.Scroll(r.X+6, r.Y+4, -3, -40)
	tt.Frame()
	if a.hudSwipe.by != "" {
		t.Fatal("竖着滚不算拨")
	}

	// 减弱动态效果：不滑，只淡掉
	reduced := reduceMotionPref
	reduceMotionPref = true
	t.Cleanup(func() { reduceMotionPref = reduced })
	drag(60, time.Second)
	at, _ := tt.Find("已删除 1 条")
	tt.Advance(60 * time.Millisecond)
	tt.Frame()
	if now, _ := tt.Find("已删除 1 条"); !a.hudLeaving || abs32(now.X-at.X) > .5 {
		t.Fatalf("减弱动态效果时不滑：%v → %v", at.X, now.X)
	}
}

// 点一下照旧：小药丸收起，气泡打开面板。
func TestHUDClickStillWorks(t *testing.T) {
	a, _ := testApp(t, "一条")
	tt := ui.NewTester(a.hudView, hudW, hudH+28)
	a.showHUDUndo("ok", "已删除 1 条", func() {})
	a.hudTarget = a.store.Notes()[0].ID
	tt.Frame()
	gen := a.hudGen
	mustClick(t, tt, "已删除 1 条")
	if a.hudGen == gen || a.hudSwipe.by != "" {
		t.Fatal("点气泡应打开并收起")
	}
	a.showHUD("ok", "已复制")
	tt.Frame()
	gen = a.hudGen
	mustClick(t, tt, "已复制")
	if a.hudGen == gen {
		t.Fatal("点小药丸应收起")
	}
}
