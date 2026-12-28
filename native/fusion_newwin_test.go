package main

import (
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/toskr/native/internal/macos"
)

// 成员的窗口关了又开（应用没退出）：问要不要放回融合，点了回到原来的位置和分组；错过了从菜单里放回。
func TestFuseReopened(t *testing.T) {
	for _, menu := range []bool{false, true} {
		a, tt, h, now := fuseTestApp(t)
		a.fuseEnterTarget()
		fuseAddWin(a, h, 8, 43, "Ghostty", fuseWinB)
		a.fuseEnterTarget()
		f := a.fuse
		fuseTicks(a, fuseSettleTicks)
		h.quitting = map[int32]string{42: "com.example.cursor"} // 没有窗口了，进程还在
		delete(h.wins, 7)
		fuseTicks(a, fuseLostTicks)
		*now = now.Add(fuseQuitWait)
		fuseTicks(a, 2)
		if len(f.missing) != 1 || len(a.fusePending) != 0 {
			t.Fatal("准备：关掉的那扇应记成暂时不在", len(f.missing), len(a.fusePending))
		}
		h.add(macos.Win{ID: 70, PID: 42, App: "Cursor", Bundle: "com.example.cursor", Title: "main.go", Frame: fuseWinC})
		a.hudText = ""
		fuseTicks(a, fuseNewWinTicks+2)
		if a.hudText != "Cursor 重新打开了" || a.hudActLabel != "放回融合" {
			t.Fatalf("应提示放回：%q %q", a.hudText, a.hudActLabel)
		}
		if menu {
			a.fuseSetOpen(true)
			tt.Frame()
			mustClick(t, tt, "融合选项")
			if err := tt.ChooseMenuItem("暂时不在的应用", "放回 Cursor"); err != nil {
				t.Fatal(err, tt.Menu())
			}
		} else {
			a.hudActNow()
		}
		if !slices.Equal(fuseIDs(f), []uint32{70, 8}) || len(f.missing) != 0 {
			t.Fatal("应回到原来的位置", fuseIDs(f), len(f.missing))
		}
	}
}

// 应用重启后一次开了好几扇：同一条提示，点了放回标题最像原来那扇的；都不像就最前面那扇。
func TestFuseRestartPicksByTitle(t *testing.T) {
	for title, want := range map[string]uint32{"notes — todo.md": 17, "": 18} {
		a, _, h, now := fuseTestApp(t)
		h.wins[7].win.Title = title
		a.fuseEnterTarget()
		fuseAddWin(a, h, 8, 43, "Ghostty", fuseWinB)
		a.fuseEnterTarget()
		delete(h.wins, 7)
		fuseTicks(a, fuseLostTicks)
		h.add(macos.Win{ID: 17, PID: 142, App: "Cursor", Bundle: "com.example.cursor", Title: "notes — readme.md", Frame: fuseWinC})
		h.add(macos.Win{ID: 18, PID: 142, App: "Cursor", Bundle: "com.example.cursor", Title: "toskr — app.go", Frame: fuseWinB})
		a.hudText = ""
		for range 3 {
			*now = now.Add(time.Second)
			a.fuseTick()
		}
		if a.hudText != "Cursor 重新打开了" || a.fuse.has(17) || a.fuse.has(18) {
			t.Fatal("应提示、不自动接回", a.hudText)
		}
		a.hudActNow()
		if !slices.Equal(fuseIDs(a.fuse), []uint32{want, 8}) || len(a.fusePending) != 0 {
			t.Fatal("放回的不对", title, fuseIDs(a.fuse))
		}
	}
}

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

// 同一个应用连着问了 3 次要不要加入、都没点：这次融合里不再问（用户 2026-12-25：Alma 每开一张图片都弹一次）。
// 点过就重新数，别的应用照问，换一次融合重新问；一下开好几扇只算一次；原来那扇关了问「放回融合」的不受影响。
func TestFuseNewWindowHush(t *testing.T) {
	a, _, h, now := fuseTestApp(t)
	enter := func() {
		a.target = macos.FrontApp{PID: 42, BundleID: "com.example.cursor", Name: "Cursor"}
		a.fuseEnterTarget()
		fuseAddWin(a, h, 8, 43, "Ghostty", fuseWinB)
		a.fuseEnterTarget()
		fuseTicks(a, fuseSettleTicks)
	}
	enter()
	id := uint32(100)
	add := func(pid int32, app string) {
		id++
		h.add(macos.Win{ID: id, PID: pid, App: app, Bundle: "com.example." + strings.ToLower(app), Title: "图片", Frame: fuseWinC})
	}
	open := func(pid int32, app string) bool { // 开一扇新窗口：问了没有
		*now = now.Add(5 * time.Second)
		a.hudText, a.hudAct, a.hudActLabel = "", nil, ""
		add(pid, app)
		fuseTicks(a, fuseNewWinTicks+1)
		return a.hudActLabel == "加入融合"
	}
	shut := func() { delete(h.wins, id); fuseTicks(a, 2) }
	want := func(step string, pid int32, app string, asks ...bool) {
		t.Helper()
		for i, ask := range asks {
			if got := open(pid, app); got != ask {
				t.Fatalf("%s：第 %d 扇 问了=%v，应为 %v（%q）", step, i+1, got, ask, a.hudText)
			}
			shut()
		}
	}

	want("一直没点", 42, "Cursor", true, true, true, false, false)
	want("别的应用", 43, "Ghostty", true, true)
	open(43, "Ghostty") // 第 3 次点了
	a.hudActNow()
	if !a.fuse.has(id) {
		t.Fatal("点了应加入融合")
	}
	want("点过以后重新数", 43, "Ghostty", true, true, true, false)

	a.fuseExit("测试")
	enter()
	*now = now.Add(5 * time.Second)
	a.hudActLabel = ""
	for range 4 { // 一下开了好几扇
		add(42, "Cursor")
	}
	fuseTicks(a, fuseNewWinTicks+1)
	if a.hudActLabel != "加入融合" {
		t.Fatal("换一次融合应重新问")
	}
	want("一下开几扇只算一次", 42, "Cursor", true, true, false)

	delete(h.wins, 7) // Cursor 原来那扇关了，又开了一扇
	fuseTicks(a, fuseLostTicks)
	if open(42, "Cursor"); a.hudActLabel != "放回融合" {
		t.Fatalf("不问加入以后，放回照问：%q %q", a.hudText, a.hudActLabel)
	}
}
