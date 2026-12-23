package main

import (
	"testing"

	"github.com/toskr/native/internal/core"
	"github.com/toskr/native/internal/macos"
)

// 没光标 / 没变化：警告、记为未确认、不标完成；核对后点「已贴上，标完成」才算已发送，可撤销。
func TestFinishDeliverUnverifiedStaysOpen(t *testing.T) {
	a, tt := testApp(t, "内容")
	n := a.store.Notes()[0]
	chrome := macos.FrontApp{PID: 42, Name: "Chrome", BundleID: "com.google.Chrome"}
	send := func(c core.Check) {
		a.finishDeliver(chrome, []string{n.ID}, []string{n.Text}, nil, 0, sendRedaction{}, "默认", c, nil)
	}
	send(core.CheckNoCaret)
	if a.hudKind != "warn" || a.hudText != "Chrome 里没有光标，内容可能没粘贴进去" {
		t.Fatalf("应警告没有光标 %s %q", a.hudKind, a.hudText)
	}
	d := a.store.Deliveries()[0]
	if d.Status != "unconfirmed" || !d.Unconfirmed || mustNote(t, a, n.ID).Done || mustNote(t, a, n.ID).SendCount != 0 {
		t.Fatalf("未核实不该标完成 %+v", d)
	}
	if a.hudAct == nil || a.hudActLabel != "已贴上，标完成" {
		t.Fatalf("气泡缺收尾按钮 %q", a.hudActLabel)
	}
	shotHUD(t, a, "unconfirmed")
	a.hudAct()
	if d = a.store.Deliveries()[0]; d.Status != "sent" || d.Unconfirmed || !mustNote(t, a, n.ID).Done {
		t.Fatalf("核对后应算已发送 %+v", d)
	}
	a.hudUndo()
	if d = a.store.Deliveries()[0]; d.Status != "unconfirmed" || mustNote(t, a, n.ID).Done {
		t.Fatalf("撤销应回到未确认 %+v", d)
	}

	// 「最近发送」里也能收尾
	send(core.CheckUnchanged)
	a.drawerOpen = true
	tt.Frame()
	shotLD(t, a, tt, "drawer-unconfirmed")
	if err := tt.Click("已贴上，标完成"); err != nil {
		t.Fatalf("%v %v", err, tt.Texts())
	}
	tt.Frame()
	if d = a.store.Deliveries()[0]; d.Status != "sent" || !mustNote(t, a, n.ID).Done || !tt.HasText("手动选择回复") {
		t.Fatalf("%+v %v", d, tt.Texts())
	}
}
