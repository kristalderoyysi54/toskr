package main

import (
	"strings"
	"testing"

	"github.com/toskr/native/internal/macos"
)

// 成员应用开了新窗口：稳住之后出气泡，带「加入融合」；点了就加进来。
// 进融合前就有的窗口、别的应用的窗口、一闪而过的、太小的都不提示；隐身模式不提示。
func TestFuseNewWindowOffer(t *testing.T) {
	a, _, h, _ := fuseTestApp(t)
	a.fuseEnterTarget()
	f := a.fuse
	fuseTicks(a, fuseSettleTicks)
	offered := func() bool { return a.hudActLabel == "加入融合" && strings.Contains(a.hudText, "开了新窗口") }
	clear := func() { a.hudText, a.hudAct, a.hudActLabel = "", nil, "" }

	h.add(macos.Win{ID: 3, PID: 42, App: "Cursor", Bundle: "com.example.cursor", Title: "别的桌面上的旧窗口", Frame: fuseWinB})
	h.add(macos.Win{ID: 30, PID: 77, App: "Safari", Bundle: "com.apple.Safari", Title: "别的应用", Frame: fuseWinB})
	h.add(macos.Win{ID: 31, PID: 42, App: "Cursor", Bundle: "com.example.cursor", Title: "小面板", Frame: macos.Rect{X: 10, Y: 10, W: 200, H: 120}})
	fuseTicks(a, fuseNewWinTicks+2)
	if offered() {
		t.Fatalf("旧窗口、别的应用、小面板都不该提示：%q", a.hudText)
	}

	h.add(macos.Win{ID: 40, PID: 42, App: "Cursor", Bundle: "com.example.cursor", Title: "一闪而过", Frame: fuseWinB})
	fuseTicks(a, fuseNewWinTicks-2)
	delete(h.wins, 40)
	fuseTicks(a, fuseNewWinTicks)
	if offered() {
		t.Fatal("没稳住就消失的窗口不提示")
	}

	st := a.store.Settings()
	st.Stealth = true
	_ = a.store.SetSettings(st)
	h.add(macos.Win{ID: 41, PID: 42, App: "Cursor", Bundle: "com.example.cursor", Title: "隐身时开的", Frame: fuseWinB})
	fuseTicks(a, fuseNewWinTicks+2)
	if offered() {
		t.Fatal("隐身模式不提示")
	}
	st.Stealth = false
	_ = a.store.SetSettings(st)
	fuseTicks(a, fuseNewWinTicks+2)
	if offered() {
		t.Fatal("隐身期间开的窗口，之后也不补提示")
	}

	h.add(macos.Win{ID: 50, PID: 42, App: "Cursor", Bundle: "com.example.cursor", Title: "第二个项目", Frame: fuseWinC})
	fuseTicks(a, fuseNewWinTicks-1)
	if offered() {
		t.Fatal("还没稳住")
	}
	fuseTicks(a, 2)
	if !offered() || !strings.Contains(a.hudText, "Cursor") {
		t.Fatalf("应提示 Cursor 开了新窗口：%q %q", a.hudText, a.hudActLabel)
	}
	clear()
	fuseTicks(a, fuseNewWinTicks+2)
	if offered() {
		t.Fatal("同一个窗口只提示一次")
	}
	a.hudActLabel, a.hudAct = "加入融合", nil
	h.add(macos.Win{ID: 51, PID: 42, App: "Cursor", Bundle: "com.example.cursor", Title: "第三个项目", Frame: fuseWinC})
	fuseTicks(a, fuseNewWinTicks+1)
	if a.hudAct == nil {
		t.Fatal("应挂上操作")
	}
	a.hudActNow()
	if !f.has(51) || f.cur.ID != 51 || a.hudActLabel != "" {
		t.Fatalf("点了应加入并成为当前窗口：%v", fuseIDs(f))
	}
}
