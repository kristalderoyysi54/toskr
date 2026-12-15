package main

import (
	"testing"
	"time"

	"github.com/egoist/mygo"
	"github.com/egoist/mygo/ui"

	"github.com/toskr/native/internal/macos"
)

// 多窗口预览不限 Chrome：任何应用有两个以上窗口时，悬停左栏图标都列出来；只有一个窗口的照旧出文字提示。
// Claude 有后台任务时那张任务卡优先，不换成窗口预览。
func TestFusePreviewAnyApp(t *testing.T) {
	a, _, h, now := fuseTestApp(t)
	a.fuseEnterTarget()
	fuseAddWin(a, h, 9, 44, "Notes", fuseWinC)
	a.fuseEnterTarget()
	fuseTicks(a, fuseSettleTicks)
	f := a.fuse
	h.add(macos.Win{ID: 8, PID: 42, App: "Cursor", Bundle: "com.example.cursor", Title: "第二个项目", Frame: fuseWinB})
	tt := ui.NewTester(a.fuseFrameView, 620, 480)
	settled(tt, false)
	hover := func(label string) {
		t.Helper()
		r, ok := tt.Find(label)
		if !ok {
			t.Fatalf("没找到 %s：%v", label, tt.Texts())
		}
		x, y := r.X+r.W/2, r.Y+r.H/2
		fuseCursor = func() mygo.Point { return mygo.Point{X: f.frame.X + int(x), Y: f.frame.Y + int(y)} }
		tt.Move(x, y)
		tt.Frame()
		*now = now.Add(400 * time.Millisecond)
		a.fuseTick()
		settled(tt, false)
		tt.Advance(time.Second)
		tt.Frame()
	}
	leave := func() {
		fuseCursor = func() mygo.Point { return mygo.Point{X: -5000, Y: -5000} }
		tt.Move(-50, -50)
		tt.Frame()
		a.fuseTick() // 第一拍只记下离开的时刻（斜着移向预览时会短暂出界）
		*now = now.Add(time.Second)
		a.fuseTick()
		settled(tt, false)
	}
	hover("Cursor · 空闲")
	if p := f.preview; p == nil || len(p.rows) != 2 || !tt.HasText("第二个项目") {
		t.Fatalf("两个窗口的应用应出窗口预览：%v", tt.Texts())
	}
	leave()
	if f.preview != nil {
		t.Fatal("移开后预览应关掉")
	}
	hover("Notes · 空闲")
	if p := f.preview; p == nil || !p.ready || len(p.rows) != 0 {
		t.Fatalf("只有一个窗口：查过之后不出预览 %+v", f.preview)
	}
	if !tt.HasText("Notes · 空闲") {
		t.Fatalf("只有一个窗口的照旧出文字提示：%v", tt.Texts())
	}
	leave()
	f.slots[0].claudeTasks = 1
	settled(tt, false)
	r, _ := tt.Find("Cursor · 运行中 · 1 个后台命令")
	if r.W == 0 {
		t.Fatalf("应显示后台命令数：%v", tt.Texts())
	}
	tt.Move(r.X+r.W/2, r.Y+r.H/2)
	tt.Frame()
	if f.preview != nil {
		t.Fatal("有后台任务卡时不开窗口预览")
	}
}
