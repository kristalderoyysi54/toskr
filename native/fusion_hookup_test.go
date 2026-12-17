package main

import (
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/egoist/mygo"
	"github.com/egoist/mygo/ui"

	"github.com/toskr/native/internal/macos"
)

// 左栏格子的右键菜单：没接入状态钩子的工具给「接入」，点了就接上、菜单里不再有；没装的工具、无关的应用不给。
func TestFuseHookMenu(t *testing.T) {
	home := agentTestHome(t)
	if err := os.MkdirAll(filepath.Join(home, ".claude"), 0o755); err != nil { // 只装了 Claude Code
		t.Fatal(err)
	}
	if err := os.WriteFile(agentKindOf("claude").file(), []byte(agentFixture), 0o600); err != nil {
		t.Fatal(err)
	}
	evFile := agentEventsFile
	a, _, h, now := fuseTestApp(t)
	agentEventsFile = evFile // 钩子命令里写的是事件文件的位置：用 agentTestHome 那个
	fuseHookStates = agentHookStates
	h.add(macos.Win{ID: 8, PID: 43, App: "Claude", Bundle: "com.anthropic.claudefordesktop", Title: "对话", Frame: fuseWinB})
	h.add(macos.Win{ID: 9, PID: 44, App: "Ghostty", Bundle: "com.mitchellh.ghostty", Title: "zsh", Frame: fuseWinB})
	h.add(macos.Win{ID: 10, PID: 45, App: "Codex", Bundle: "com.openai.codex", Title: "任务", Frame: fuseWinB})
	h.add(macos.Win{ID: 11, PID: 46, App: "Safari", Bundle: "com.apple.Safari", Title: "页面", Frame: fuseWinB})
	a.fuseEnterTarget()
	for _, w := range []struct {
		id   uint32
		pid  int32
		name string
	}{{8, 43, "Claude"}, {9, 44, "Ghostty"}, {10, 45, "Codex"}, {11, 46, "Safari"}} {
		a.target = macos.FrontApp{PID: w.pid, Name: w.name}
		a.fuseEnterTarget()
	}
	f := a.fuse
	if len(f.slots) != 5 {
		t.Fatalf("应有 5 格：%v", fuseIDs(f))
	}
	tt := ui.NewTester(a.fuseFrameView, 900, 620)
	tt.Frame()
	menu := func(label string) []string {
		t.Helper()
		if err := tt.RightClick(label); err != nil {
			t.Fatal(err)
		}
		tt.Frame()
		return tt.Menu()
	}
	const item = "接入 Claude Code 状态"
	// 顺序固定，Claude 放最后：接下来就悬停它，「刚点过右键的格」这一种最容易出岔子
	for _, tc := range []struct {
		label string
		want  bool
	}{{"Ghostty · 空闲", true}, {"Codex · 空闲", false}, {"Safari · 空闲", false}, {"Claude · 空闲", true}} {
		label, want := tc.label, tc.want
		got := menu(label)
		if slices.Contains(got, item) != want {
			t.Fatalf("%s 的菜单里「%s」应为 %v：%v", label, item, want, got)
		}
		if slices.ContainsFunc(got, func(s string) bool { return strings.Contains(s, "Codex 状态") }) {
			t.Fatalf("没装 Codex 命令行时不该给它的接入：%v", got)
		}
		tt.CloseMenu()
		tt.Frame()
	}
	tip := func(label string) bool { // 悬停到提示出来：看得见的提示只有名字和状态，「右键显示任务状态」只给读屏（用户 2026-12-16）
		t.Helper()
		r, ok := tt.Find(label)
		if !ok {
			t.Fatalf("没找到 %s：%v", label, tt.Texts())
		}
		x, y := r.X+r.W/2, r.Y+r.H/2
		tt.Move(-50, -50) // 刚在这一格上点过右键的话，提示要等指针离开再回来才出（和别处的提示一样）
		tt.Frame()
		fuseCursor = func() mygo.Point { return mygo.Point{X: f.frame.X + int(x), Y: f.frame.Y + int(y)} }
		tt.Move(x, y)
		tt.Frame()
		*now = now.Add(400 * time.Millisecond) // 期间会查这个应用有几个窗口；只有一个，文字提示不让位
		a.fuseTick()
		tt.Frame()
		tt.Advance(time.Second)
		tt.Frame()
		if tt.HasText("未接入状态") || tt.HasText("右键显示任务状态") {
			t.Fatalf("悬停提示只留名字和状态：%v", tt.Texts())
		}
		info, _ := tt.Access(label)
		said := strings.Contains(info.Description, "右键显示任务状态")
		fuseCursor = func() mygo.Point { return mygo.Point{X: -5000, Y: -5000} }
		tt.Move(-50, -50)
		tt.Frame()
		a.fuseTick()
		tt.Advance(time.Second)
		tt.Frame()
		return said
	}
	if !tip("Claude · 空闲") {
		t.Fatalf("Claude 格应向读屏说明右键能显示任务状态：%v", tt.Texts())
	}
	if tip("Ghostty · 空闲") {
		t.Fatal("终端格只在菜单里给，不在提示里反复说")
	}
	menu("Ghostty · 空闲")
	if err := tt.ChooseMenuItem(item); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	if agentKindOf("claude").state() != agentOn || !strings.Contains(a.hudText, "Claude Code") {
		t.Fatalf("选了之后应已接入并出气泡：%q", a.hudText)
	}
	if got := menu("Claude · 空闲"); slices.Contains(got, item) {
		t.Fatalf("接入后菜单里不再有：%v", got)
	}
	tt.CloseMenu()
	tt.Frame()
	if tip("Claude · 空闲") {
		t.Fatal("接入后提示里不再说")
	}
}
