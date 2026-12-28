package main

import (
	"testing"
	"time"

	"github.com/egoist/mygo"
	"github.com/egoist/mygo/ui"

	"github.com/toskr/native/internal/store"
)

// ⌘Q：第一次只提示，提示还在时再按才退；按住不放不算第二次；隐身模式下也提示。
func TestQuitTwice(t *testing.T) {
	a, tt := testApp(t)
	now, quits := time.Date(2026, 12, 25, 21, 0, 0, 0, time.Local), 0
	oNow, oQuit := fuseNow, quitApp
	t.Cleanup(func() { fuseNow, quitApp = oNow, oQuit })
	fuseNow, quitApp = func() time.Time { return now }, func() { quits++ }
	a.patchSettings(func(s *store.Settings) { s.Stealth = true })
	tt.Frame()

	tt.Key(ui.Cmd, ui.KeyQ)
	if quits != 0 || a.hudText != "再按一次 ⌘Q 退出" {
		t.Fatalf("第一次应只提示 退出=%d 气泡=%q", quits, a.hudText)
	}
	a.quitKey(true)
	if quits != 0 {
		t.Fatal("按住不放不算又按了一次")
	}
	now = now.Add(a.store.Settings().HUDDuration() + time.Millisecond)
	tt.Key(ui.Cmd, ui.KeyQ)
	if quits != 0 {
		t.Fatal("提示已经收了，应重新提示")
	}
	now = now.Add(time.Second)
	tt.Key(ui.Cmd, ui.KeyQ)
	if quits != 1 {
		t.Fatalf("提示还在时再按应退出 退出=%d", quits)
	}

	a.quitBy = time.Time{}
	a.menuOpen = true // ☰ 菜单开着时走的是另一处
	tt.Frame()
	tt.Key(ui.Cmd, ui.KeyQ)
	if quits != 1 || a.quitBy.IsZero() {
		t.Fatal("菜单开着时也应先提示")
	}
}

// 默认菜单里的 ⌘Q 换成先问一次的；别的项一个不少。
func TestQuitMenu(t *testing.T) {
	a, _ := testApp(t)
	oQuit := quitApp
	t.Cleanup(func() { quitApp = oQuit })
	quitApp = func() { t.Fatal("不该退出") }
	want := mygo.NewMenu([]*mygo.MenuItem{{Role: mygo.RoleAppMenu}, {Role: mygo.RoleFileMenu}, {Role: mygo.RoleEditMenu}, {Role: mygo.RoleViewMenu}, {Role: mygo.RoleWindowMenu}}).Items()
	got := a.quitMenu().Items()
	if len(got) != len(want) {
		t.Fatalf("顶层 %d 项，默认 %d 项", len(got), len(want))
	}
	asked := 0
	for i := range want {
		if len(got[i].Submenu) != len(want[i].Submenu) {
			t.Fatalf("%s：%d 项，默认 %d 项", want[i].Role, len(got[i].Submenu), len(want[i].Submenu))
		}
		for j, w := range want[i].Submenu {
			g := got[i].Submenu[j]
			if w.Role != mygo.RoleQuit {
				if g.Role != w.Role || g.Accelerator != w.Accelerator {
					t.Fatalf("%s 变了：%s %s", w.Role, g.Role, g.Accelerator)
				}
				continue
			}
			if g.Role != "" || g.Accelerator != "Cmd+Q" || g.Click == nil {
				t.Fatalf("⌘Q 应交给我们处理 %+v", g)
			}
			g.Click(g, nil)
			asked++
		}
	}
	if asked != 1 || a.quitBy.IsZero() {
		t.Fatalf("⌘Q 应有且只有一项 %d", asked)
	}
}
