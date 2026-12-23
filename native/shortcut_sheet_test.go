package main

import (
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"

	"github.com/toskr/native/internal/store"
)

func sheetKeys(a *app) map[string][]string {
	m := map[string][]string{}
	for _, g := range a.keyGroups() {
		for _, r := range g.rows {
			m[g.title] = append(m[g.title], r.key+" "+r.label)
		}
	}
	return m
}

// 速查只列这一页用得上的；录过的全局键列进去；融合开着时多一组、不超过 6 行。
func TestShortcutSheetGroups(t *testing.T) {
	a, _ := testApp(t, "甲")
	a.patchSettings(func(s *store.Settings) {
		s.PanelHotkey, s.NewNoteKey, s.ScreenshotKey, s.ScreenshotOff = "Cmd+Shift+T", "", "Cmd+Shift+4", true
	})
	m := sheetKeys(a)
	has := func(g, want string) bool { return slices.Contains(m[g], want) }
	if !has("当前页", "⌘M 合并勾选") || !has("当前页", "p 设为常用") || !has("发送", "⌘1-9 发第 N 张卡") || !has("全局", "⌘⇧T 开关面板") ||
		strings.Contains(strings.Join(m["当前页"], ""), "优先级") || has("发送", "⌥⏎ 粘贴为…") || strings.Contains(strings.Join(m["全局"], ""), "截图") {
		t.Fatalf("笔记页 %v", m)
	}
	a.patchSettings(func(s *store.Settings) { s.ScreenshotOff = false })
	if g := strings.Join(sheetKeys(a)["全局"], " "); strings.Index(g, "开关面板") > strings.Index(g, "截图") {
		t.Fatalf("录过的键按设置页的顺序排 %s", g)
	}
	a.switchPage(pageClip)
	if m = sheetKeys(a); !has("当前页", "p 置顶") || !has("发送", "⌥⏎ 粘贴为…") || strings.Contains(strings.Join(m["当前页"], ""), "清理") {
		t.Fatalf("剪贴页 %v", m)
	}
	a.switchPage(pageTasks)
	a.taskSub = 1
	if m = sheetKeys(a); !has("当前页", "t / m / w 今天 / 明天 / 下周一") || !has("当前页", "x 完成 / 取消") || len(m["发送"]) != 0 {
		t.Fatalf("任务页 %v", m)
	}
	fa, _, _, _ := fuseTestApp(t, "笔记")
	fa.fuseEnterTarget()
	if m = sheetKeys(fa); fa.keyGroups()[0].title != "融合" || !has("融合", "⌘0 窗口总览") || !has("融合", "⌃⌥]  ⌃⌥[ 下 / 上一个应用") || len(m["融合"]) > fuseKeyRows ||
		strings.Contains(strings.Join(m["发送"], ""), "⌘1-9") {
		t.Fatalf("融合 %v", m)
	}
}

// 各种大小的面板里都放得下：不切字、不出界；放不下时写明还有几项。
func TestShortcutSheetFits(t *testing.T) {
	base := curScheme
	defer func() { curScheme = base }()
	for _, c := range []struct {
		name  string
		w, h  int
		theme string
		prep  func(a *app)
		all   bool // 一项都不少
	}{
		{"notes-360", 360, 360, "", func(a *app) {}, false},
		{"notes-760", 360, 760, "", func(a *app) {}, true},
		{"clip-760", 380, 760, "", func(a *app) { a.switchPage(pageClip) }, true},
		{"tasks-480", 360, 480, "", func(a *app) { a.switchPage(pageTasks); a.taskSub = 1 }, true},
		{"pt-560", 380, 560, "platinum", func(a *app) {}, false},
		{"bar-320", 1400, 320, "", func(a *app) { a.patchSettings(func(s *store.Settings) { s.SidebarEdge = "bottom" }) }, true},
		{"bar-pt", 1400, 320, "platinum", func(a *app) { a.patchSettings(func(s *store.Settings) { s.SidebarEdge = "bottom" }) }, true},
	} {
		for _, en := range []bool{false, true} {
			curScheme = base
			a, tt := testApp(t, "甲", "乙")
			if c.theme != "" {
				a.setStyleTheme(c.theme)
			}
			langEN.Store(en)
			c.prep(a)
			tt.SetSize(c.w, c.h)
			tt.Frame()
			tt.HoldModifiers(ui.Alt)
			tt.Frame()
			tt.Advance(time.Second)
			tt.Frame()
			tt.Advance(time.Second)
			tt.Frame()
			n := 0
			for _, g := range a.keyGroups() {
				for _, r := range g.rows {
					b, ok := tt.Find(r.label)
					if !ok {
						n++
						continue
					}
					if b.Y < 0 || b.Y+b.H > float32(c.h) || b.X+b.W > float32(c.w) {
						t.Errorf("%s 「%s」出界 %+v", c.name, r.label, b)
					}
				}
			}
			more := tt.HasText("其余 ") || tt.HasText(" more in Settings")
			if c.all && n > 0 || (n > 0) != more {
				t.Errorf("%s en=%v：少了 %d 项，写明了=%v", c.name, en, n, more)
			}
			if !en {
				shotLD(t, a, tt, "keys-"+c.name)
			} else if c.name == "bar-320" || c.name == "notes-760" {
				shotLD(t, a, tt, "keys-en-"+c.name)
			}
			langEN.Store(false)
		}
	}
	curScheme = base
	fa, tt, _, _ := fuseTestApp(t, "笔记")
	fa.fuseEnterTarget()
	fa.fuseSetOpen(true)
	tt.Frame()
	tt.HoldModifiers(ui.Alt)
	tt.Frame()
	tt.Advance(time.Second)
	tt.Frame()
	if !tt.HasText("窗口总览") {
		t.Fatalf("融合开着时速查要有融合的键 %v", tt.Texts())
	}
	shotLD(t, fa, tt, "keys-fusion")
	b, _ := testApp(t)
	b.openSettingsState()
	b.setJump = "快捷键"
	st := ui.NewTester(b.settingsView, 1040, 1200)
	st.Frame()
	if !st.HasText("上一个 / 下一个应用") || !st.HasText("固定：⌘1–9 切换窗口，⌘0 总览") {
		t.Fatal("设置里缺融合的固定键说明")
	}
	shotLD(t, b, st, "keys-settings")
}
