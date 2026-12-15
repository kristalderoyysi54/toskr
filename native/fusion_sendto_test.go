package main

import (
	"slices"
	"testing"

	"github.com/toskr/native/internal/macos"
)

// 卡片右键「发到 ▸ 各格」：列出每一格（同应用的两格都在），选了就切过去、按那一格的窗口发送；只有一格时不出。
func TestFuseSendToSlot(t *testing.T) {
	a, tt, h, _ := fuseTestApp(t, "甲")
	sys := &recSys{}
	a.sys = sys
	a.fuseEnterTarget()
	a.fuseSetOpen(true)
	tt.Frame()
	menu := func() []string {
		t.Helper()
		if err := tt.RightClick("甲"); err != nil {
			t.Fatal(err)
		}
		tt.Frame()
		return tt.Menu()
	}
	if got := menu(); slices.Contains(got, "发到") {
		t.Fatalf("只有一格时不出「发到」：%v", got)
	}
	tt.CloseMenu()
	h.add(macos.Win{ID: 8, PID: 42, App: "Cursor", Bundle: "com.example.cursor", Title: "第二个项目", Frame: fuseWinB})
	a.fuseFetch(h, func(ws []macos.Win) macos.Win {
		for _, w := range ws {
			if w.ID == 8 {
				return w
			}
		}
		return macos.Win{}
	}, nil)
	fuseAddWin(a, h, 9, 44, "Ghostty", fuseWinC)
	a.fuseEnterTarget()
	f := a.fuse
	if !slices.Equal(fuseIDs(f), []uint32{7, 8, 9}) || f.cur.ID != 9 {
		t.Fatalf("应有三格、当前是 Ghostty：%v 当前 %d", fuseIDs(f), f.cur.ID)
	}
	a.fuseSetOpen(true)
	tt.Frame()
	if got := menu(); !slices.Contains(got, "发到") {
		t.Fatalf("多格时应有「发到」：%v", got)
	}
	if err := tt.ChooseMenuItem("发到", "2 · Cursor"); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	if f.cur.ID != 8 || a.target.PID != 42 || a.deliveryWindow() != 8 {
		t.Fatalf("应切到第 2 格并按它的窗口定向：当前 %d 目标 %d 窗口 %d", f.cur.ID, a.target.PID, a.deliveryWindow())
	}
	waitFor(t, func() bool { tt.Frame(); return len(sys.sent()) == 1 })
	if got := sys.sent(); got[0] != "甲" {
		t.Fatalf("发出的内容不对：%v", got)
	}
	// 那一格在别的桌面 / 全屏时不硬切
	f.slots[0].away = true
	a.hudText = ""
	a.fuseSendTo(f.slots[0], a.notes[:1])
	if f.cur.ID != 8 || a.hudText == "" || len(sys.sent()) != 1 {
		t.Fatalf("切不过去时应说明并且不发：当前 %d 气泡 %q", f.cur.ID, a.hudText)
	}
}
