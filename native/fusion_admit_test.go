package main

import (
	"strings"
	"testing"

	"github.com/toskr/native/internal/macos"
)

// 全屏的窗口不摆进来（摆进来会被缩成一小块、退出全屏动画里位置也读不准）：命令、快捷键、单选菜单都先拦下并说明。
func TestFuseAdmitFullScreen(t *testing.T) {
	a, _, h, _ := fuseTestApp(t)
	full := fuseRectOf(fuseTestScreen)
	h.add(macos.Win{ID: 8, PID: 43, App: "Keynote", Bundle: "com.apple.iWork.Keynote", Title: "演示", Frame: full})
	a.target = macos.FrontApp{PID: 43, Name: "Keynote"}
	a.fuseEnterTarget()
	if a.fuse != nil || !strings.Contains(a.hudText, "全屏") {
		t.Fatalf("全屏窗口不应开出融合，并应说明：fuse=%v 气泡 %q", a.fuse != nil, a.hudText)
	}
	if h.wins[8].win.Frame != full {
		t.Fatal("拦下时不应挪动窗口")
	}
	a.target = macos.FrontApp{PID: 42, Name: "Cursor"}
	a.fuseEnterTarget()
	a.hudText = ""
	a.target = macos.FrontApp{PID: 43, Name: "Keynote"}
	a.fuseEnterTarget()
	if f := a.fuse; f == nil || f.has(8) || !strings.Contains(a.hudText, "全屏") {
		t.Fatalf("融合开着时加全屏窗口也应拦下：气泡 %q", a.hudText)
	}
	h.wins[8].win.Frame = fuseWinB // 退出全屏后可以加
	a.fuseEnterTarget()
	if !a.fuse.has(8) {
		t.Fatal("退出全屏后应能加入")
	}
}

// 点「融合」/ 按快捷键没有开出选窗时说明原因：窗口还在放回途中、有内容正在发送或等确认。选窗已经开着的不重复提示。
func TestFuseStartBatchBlocked(t *testing.T) {
	for name, tc := range map[string]struct {
		set  func(a *app)
		want string
	}{
		"放回途中": {func(a *app) { a.fuseGiving = true }, "稍后再试"},
		"正在发送": {func(a *app) { a.deliverBusy = true }, "发送"},
		"等预检":  {func(a *app) { a.pending = append(a.pending, a.notes[0]) }, "发送"},
		"等回车":  {func(a *app) { a.enterAsk = append(a.enterAsk, a.notes[0]) }, "发送"},
	} {
		t.Run(name, func(t *testing.T) {
			a, _, _, _ := fuseTestApp(t, "一条内容")
			tc.set(a)
			a.hudText = ""
			a.fuseOpenPicker()
			if a.batch != nil || !strings.Contains(a.hudText, tc.want) {
				t.Fatalf("不应开出选窗，并应说明原因：batch=%v 气泡 %q", a.batch != nil, a.hudText)
			}
		})
	}
	a, _, _, _ := fuseTestApp(t)
	a.fuseOpenPicker()
	if a.batch == nil {
		t.Fatal("应开出选窗")
	}
	a.hudText = ""
	a.fuseOpenPicker()
	if a.hudText != "" {
		t.Fatalf("选窗已经开着：不提示 %q", a.hudText)
	}
}
