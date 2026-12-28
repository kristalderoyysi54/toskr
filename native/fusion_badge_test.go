package main

import (
	"testing"

	"github.com/toskr/native/internal/macos"
)

// 当前窗口正被会议软件、录屏单独录着：系统在它自己的进程里压一扇 66×20 的小控件，也在第 0 层（只在替身应用上实测见过）。
// 认「前台应用最上面那扇」的地方不能取到它：⌘数字、发送定向、记现场最前面的窗口。
func TestFuseCaptureBadge(t *testing.T) {
	a, _, h, _ := fuseTestApp(t)
	a.fuseEnterTarget()
	f := a.fuse
	fuseTicks(a, fuseSettleTicks)
	a.sys = &frontSys{front: macos.FrontApp{PID: 42, BundleID: "com.example.cursor"}}
	check := func(when string) {
		t.Helper()
		fuseTicks(a, 1)
		if !f.numberTarget(42, h.Stack()) {
			t.Errorf("%s：⌘数字应认得当前窗口", when)
		}
		if id := a.deliveryWindow(); id != 7 {
			t.Errorf("%s：发送应定向到窗口 7，得到 %d", when, id)
		}
		if sc := a.fuseSceneTake(); sc.Front.ID != 7 {
			t.Errorf("%s：现场最前面的应是窗口 7，得到 %d", when, sc.Front.ID)
		}
	}
	check("没在录")
	h.add(macos.Win{ID: 99, PID: 42, Frame: macos.Rect{X: f.stage.X + 6, Y: f.stage.Y + 6, W: 66, H: 20}})
	check("正在录")
	h.add(macos.Win{ID: 100, PID: 42, Frame: fuseWinB}) // 同一应用在融合外的真窗口：照旧不算
	fuseTicks(a, 1)
	if f.numberTarget(42, h.Stack()) || a.deliveryWindow() != 0 {
		t.Error("用户在同应用的另一扇里，不该当成融合的当前窗口")
	}
}
