package main

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/egoist/mygo"
	"github.com/egoist/mygo/ui"
	"github.com/toskr/native/internal/macos"
)

func TestFuseBatchPickRestore(t *testing.T) {
	a, tt, h, _ := fuseTestApp(t, "不要发送")
	sys := &recSys{}
	a.sys = sys
	for i, name := range []string{"Ghostty", "Codex", "Claude", "Alma"} {
		fuseAddWin(a, h, uint32(8+i), int32(43+i), name, fuseWinB)
	}
	mustClick(t, tt, "融合")
	mustClick(t, tt, "Codex · Codex 的窗口")
	mustClick(t, tt, "Alma · Alma 的窗口")
	mustClick(t, tt, "Claude · Claude 的窗口")
	mustClick(t, tt, "Alma · Alma 的窗口")
	tt.Key(ui.Cmd, ui.Key1)
	if len(sys.sent()) != 0 || a.fuse != nil || a.batch == nil || len(a.batch.selected) != 2 {
		t.Fatal("选窗时数字键不能进入卡片快发或改变勾选")
	}
	if dir := os.Getenv("TOSKR_SHOT_DIR"); dir != "" {
		tt.SetSize(330, 426)
		for _, dark := range []bool{false, true} {
			settled(tt, dark)
			mode := map[bool]string{false: "light", true: "dark"}[dark]
			save(t, filepath.Join(dir, "fuse-pick-"+mode+".png"), tt.Image())
		}
		tt.SetSize(360, 720)
		settled(tt, false)
	}
	mustClick(t, tt, "开始融合 · 2 个窗口")
	if strings.Count(strings.Join(h.calls, ","), "raise") != 1 {
		t.Fatalf("整批只应置前一次 %v", h.calls)
	}
	if a.fuse == nil || !slices.Equal(fuseIDs(a.fuse), []uint32{9, 10}) || a.batch != nil {
		t.Fatal("按勾选顺序进入融合")
	}
	a.fuseOpenPicker()
	tt.Frame()
	if tt.HasText("Codex · Codex 的窗口") || !a.fuseHoldPanel() {
		t.Fatal("已加入的窗口不得重复勾选，选择期间保持展开")
	}
	mustClick(t, tt, "Ghostty · Ghostty 的窗口")
	mustClick(t, tt, "Cursor · main.go")
	mustClick(t, tt, "加入融合 · 2 个窗口")
	f := a.fuse
	if !slices.Equal(fuseIDs(f), []uint32{9, 10, 8, 7}) || f.open {
		t.Fatalf("左栏多选后恢复到窄栏 %v open=%v", fuseIDs(f), f.open)
	}
	f.slots[0], f.slots[1] = f.slots[1], f.slots[0]
	f.slots[0].group = "开发"
	f.fuseGroupSlots()
	a.fuseSwitch(f.slots[0])
	expect := fuseIDs(f)
	want := mygo.Rectangle{X: 55, Y: 60, Width: 1100, Height: 620}
	f.frame = want
	a.fuseExit("测试")
	if _, err := os.Stat(fuseRestorePath()); !os.IsNotExist(err) {
		t.Fatal("归位清单应删掉")
	}
	raw, err := os.ReadFile(fuseSetPath())
	if err != nil || strings.Contains(string(raw), "的窗口") || strings.Contains(string(raw), "main.go") || strings.Contains(string(raw), "PID") {
		t.Fatalf("持久化不应含内容 %s (%v)", raw, err)
	}
	a.lastSet = nil
	tt.Frame()
	mustClick(t, tt, "融合")
	if f = a.fuse; f == nil || !slices.Equal(fuseIDs(f), expect) || f.cur.ID != 10 || f.slots[0].group != "开发" || f.frame != want {
		t.Fatalf("未恢复顺序、当前项、分类或位置 %v", a.lastSet)
	}
	a.fuseExit("测试")
	tt.Frame()
	mustClick(t, tt, "融合选项")
	if err := tt.ChooseMenuItem("清除上次融合"); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	if _, err := os.Stat(fuseSetPath()); !os.IsNotExist(err) {
		t.Fatal("清除后还保留组合")
	}
	mustClick(t, tt, "融合")
	tt.Key(0, ui.KeyEscape)
	if a.fuse != nil || a.batch != nil {
		t.Fatal("清除后打开多选页，Esc 应能退出")
	}
}

func TestFuseBatchLaunchMissing(t *testing.T) {
	a, tt, h, _ := fuseTestApp(t)
	orig := fuseLaunchApp
	t.Cleanup(func() { fuseLaunchApp = orig })
	var attempts []string
	fuseLaunchApp = func(ctx context.Context, b string) error {
		attempts = append(attempts, b)
		if b == "com.example.missing" {
			return errors.New("未安装")
		}
		fuseAddWin(a, h, 8, 43, "Ghostty", fuseWinB)
		return nil
	}
	a.fuseSaveSet(fuseSet{Members: []fuseMember{{"com.example.cursor", "Cursor", ""}, {"com.example.missing", "Missing", "开发"}, {"com.example.ghostty", "Ghostty", ""}}, Active: 0, Frame: mygo.Rectangle{X: 9999, Width: 1000, Height: 650}})
	a.lastSet = nil
	tt.Frame()
	mustClick(t, tt, "融合选项")
	tt.CloseMenu()
	if len(attempts) > 0 {
		t.Fatal("展示菜单不启动应用")
	}
	mustClick(t, tt, "融合")
	if !slices.Equal(attempts, []string{"com.example.missing", "com.example.ghostty"}) || a.fuse == nil || !slices.Equal(fuseIDs(a.fuse), []uint32{7, 8}) || a.fuse.cur.ID != 7 || !fuseInside(a.fuse.frame, fuseTestWork) {
		t.Fatalf("部分恢复或异屏回退失败 %v", attempts)
	}
	if !strings.Contains(a.hudText, "1 个窗口不可用") {
		t.Fatalf("部分恢复要说有几个没加进来：%q", a.hudText)
	}
	a.fuseTick()
	if len(a.lastSet.Members) != 3 || a.lastSet.Members[1].App != "Missing" {
		t.Fatal("部分成功不能覆盖暂缺成员")
	}
	fuseAddWin(a, h, 9, 44, "Missing", fuseWinB)
	a.fuseEnterTarget()
	a.fuseTick()
	if len(a.lastSet.Members) != 3 || !slices.Equal(fuseIDs(a.fuse), []uint32{7, 9, 8}) || a.fuse.slots[1].group != "开发" {
		t.Fatal("迟到的手动补选应替换原成员")
	}
}

func TestFuseBatchAmbiguityAndCancel(t *testing.T) {
	a, tt, h, _ := fuseTestApp(t)
	h.add(macos.Win{ID: 8, PID: 42, Bundle: "com.example.cursor", App: "Cursor", Title: "second", Frame: fuseWinB})
	a.fuseSaveSet(fuseSet{Members: []fuseMember{{"com.example.cursor", "Cursor", ""}}})
	mustClick(t, tt, "融合")
	if a.fuse != nil || a.batch == nil || len(a.batch.choices) != 2 {
		t.Fatal("多个匹配窗口应让用户补选")
	}
	mustClick(t, tt, "Cursor · main.go")
	mustClick(t, tt, "Cursor · second")
	if n := len(a.batch.selected); n != 1 {
		t.Fatalf("只能勾选一个，得到 %d", n)
	}
	a.hudText = ""
	mustClick(t, tt, "恢复 · 1 个窗口")
	if a.fuse == nil || a.fuse.cur.ID != 7 || a.hudText != "" {
		t.Fatalf("应恢复选定的窗口，全都恢复了不弹气泡：%q", a.hudText)
	}
	var later func()
	prev := fuseAsync
	fuseAsync = func(fn func()) { later = fn }
	a.fuseOpenPicker()
	fuseAsync = prev
	a.fuseExit("测试关闭")
	later()
	if a.fuse != nil || a.batch != nil {
		t.Fatal("迟到的选窗回调不能再打开融合")
	}
}

func TestFuseBatchRecheckWindowAndConfirm(t *testing.T) {
	a, tt, h, _ := fuseTestApp(t, "待确认")
	a.fuseEnterTarget()
	fuseAddWin(a, h, 8, 43, "Codex", fuseWinB)
	a.fuseOpenPicker()
	tt.Frame()
	mustClick(t, tt, "Codex · Codex 的窗口")
	h.wins[8].otherSpace = true
	mustClick(t, tt, "加入融合 · 1 个窗口")
	if len(a.fuse.slots) != 1 || h.wins[8].win.Frame != fuseWinB {
		t.Fatal("切换桌面的窗口不可移动")
	}
	a.fuseOpenPicker()
	a.pending = a.notes
	tt.Frame()
	if a.batch != nil || !a.fuse.open || len(a.pending) == 0 {
		t.Fatal("不能遮住待确认项或收回右栏")
	}
}

func TestFuseBatchCancelBeforeLaunch(t *testing.T) {
	a, tt, _, _ := fuseTestApp(t)
	a.fuseSaveSet(fuseSet{Members: []fuseMember{{"com.example.missing", "Missing", ""}}})
	start := fuseLaunchApp
	defer func() { fuseLaunchApp = start }()
	fuseLaunchApp = func(ctx context.Context, b string) error { t.Fatalf("已取消却启动了应用 %s", b); return nil }
	var jobs []func()
	prev := fuseAsync
	defer func() { fuseAsync = prev }()
	fuseAsync = func(job func()) { jobs = append(jobs, job) }
	mustClick(t, tt, "融合")
	tt.Key(0, ui.KeyEscape)
	for _, job := range jobs {
		job()
	}
	if a.fuse != nil || a.batch != nil || len(a.lastSet.Members) != 1 {
		t.Fatal("取消后不得打开或清除记录")
	}
}
