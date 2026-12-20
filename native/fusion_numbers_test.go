package main

import (
	"os"
	"path/filepath"
	"slices"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"

	"github.com/toskr/native/internal/macos"
)

func TestFuseNumbersAndQuickSend(t *testing.T) {
	a, tt, h, _ := fuseTestApp(t, "甲", "乙")
	sys := &recSys{}
	a.sys = sys
	a.fuseEnterTarget()
	for i := 1; i < 9; i++ {
		fuseAddWin(a, h, uint32(7+i), int32(42+i), "Desk"+itoa(i), fuseWinB)
		a.fuseEnterTarget()
	}
	f := a.fuse
	if len(f.slots) != 9 {
		t.Fatal("应能加入第 9 个窗口")
	}
	for i, key := range digitKeys {
		a.fuseSetOpen(true)
		tt.Frame()
		tt.Key(ui.Cmd, key)
		tt.Frame()
		if f.cur != f.slots[i] || h.order[0] != f.cur.ID || len(sys.sent()) != 0 || f.open {
			t.Fatalf("⌘%d 当前=%d 收起=%v 模拟粘贴=%d", i+1, f.cur.ID, !f.open, len(sys.sent()))
		}
	}
	a.fuseExit("测试")
	a.fuseEnterTarget()
	a.fuseSetOpen(true)
	tt.HoldModifiers(ui.Cmd)
	tt.Frame()
	if tt.HasText("⌘1") {
		t.Fatal("融合模式中卡片不应再提示快发")
	}
	tt.Key(ui.Cmd, ui.Key2)
	if len(sys.sent()) != 0 {
		t.Fatal("空号不能回落到第二张卡片")
	}
	a.fuseExit("测试")
	tt.Frame()
	tt.Key(ui.Cmd, ui.Key1)
	waitFor(t, func() bool { return len(sys.sent()) == 1 }) // 退出融合应恢复正常快发
}

func TestFuseNumberScope(t *testing.T) {
	a, _, h, _ := fuseTestApp(t)
	a.fuseEnterTarget()
	fuseAddWin(a, h, 8, 42, "Cursor", fuseWinB)
	a.fuseEnterTarget()
	f := a.fuse
	if a.fuseMemberNumber(71, 0, false) || a.fuseMemberNumber(42, 8, false) {
		t.Fatal("不应占用其他应用和空槽位的按键")
	}
	if !a.fuseMemberNumber(42, 0, true) || f.cur.ID != 8 {
		t.Fatal("长按不得重复切换")
	}
	a.deliverBusy = true
	a.fuseMemberNumber(42, 0, false)
	if f.cur.ID != 8 {
		t.Fatal("投递中不可改变目标窗口")
	}
	a.deliverBusy = false
	if !a.fuseMemberNumber(42, 0, false) || f.cur.ID != 7 || h.order[0] != 7 {
		t.Fatal("同应用两个窗口应可分别切换")
	}
	h.add(macos.Win{ID: 10, PID: 42, App: "Cursor", Frame: fuseWinC})
	if a.fuseMemberNumber(42, 1, false) || f.cur.ID != 7 {
		t.Fatal("同一应用的非融合窗口保持原按键")
	}
	a.fuseExit("测试")
	if a.fuseMemberNumber(42, 0, false) {
		t.Fatal("退出后不应接管快捷键")
	}
}

func TestFuseOverviewNumberScope(t *testing.T) {
	a, _, h, _ := fuseTestApp(t)
	a.fuseEnterTarget()
	f := a.fuse
	if a.fuseMemberNumber(99, macos.NumberZero, false) || f.overview != nil {
		t.Fatal("不能拦截未融合应用的 ⌘0")
	}
	if !a.fuseMemberNumber(42, macos.NumberZero, false) || f.overview == nil {
		t.Fatal("⌘0 应从融合成员打开总览")
	}
	if !a.fuseMemberNumber(42, macos.NumberZero, true) || f.overview == nil {
		t.Fatal("长按不能反复开关总览")
	}
	a.deliverBusy = true
	if !a.fuseMemberNumber(42, macos.NumberZero, false) || f.overview != nil {
		t.Fatal("即使暂不能打开新总览，⌘0 也应能关闭已打开的总览")
	}
	if a.fuseMemberNumber(42, macos.NumberZero, false) || f.overview != nil {
		t.Fatal("发送中不应接管 ⌘0")
	}
	a.deliverBusy = false
	a.fuseSetOpen(true)
	f.editing = true
	if a.fuseMemberNumber(42, macos.NumberZero, false) || f.overview != nil {
		t.Fatal("编辑右栏时不能抢用应用的 ⌘0")
	}
	a.fuseSetOpen(false)
	h.add(macos.Win{ID: 70, PID: 42, App: "Cursor", Frame: fuseWinC})
	if a.fuseMemberNumber(42, macos.NumberZero, false) || f.overview != nil {
		t.Fatal("同应用的其他窗口应保留 ⌘0")
	}
	a.fuseExit("测试")
	if a.fuseMemberNumber(42, macos.NumberZero, false) {
		t.Fatal("退出后不应接管 ⌘0")
	}
}

func TestFuseOverviewNumberPanel(t *testing.T) {
	a, panel, _, _ := fuseTestApp(t)
	a.fuseEnterTarget()
	f := a.fuse
	a.fuseSetOpen(true)
	a.holdOpen = true
	settled(panel, false)
	panel.Key(ui.Cmd, ui.KeyEqual)
	panel.Frame()
	zoom := a.store.Settings().UIZoom
	if zoom == 0 {
		t.Fatal("缺少缩放前置条件")
	}
	panel.Key(ui.Cmd, ui.Key0)
	panel.Frame()
	if f.overview == nil || f.open || a.store.Settings().UIZoom != zoom {
		t.Fatal("右栏 ⌘0 应打开总览且保留面板缩放")
	}
	frame := ui.NewTester(a.fuseFrameView, 720, 480)
	settled(frame, false)
	frame.Key(ui.Cmd|ui.Alt, ui.Key0)
	frame.Frame()
	if f.overview == nil {
		t.Fatal("组合修饰键不应触发总览")
	}
	frame.KeyRepeat(ui.Cmd, ui.Key0)
	frame.Frame()
	if f.overview == nil {
		t.Fatal("外框不应处理自动重复")
	}
	frame.Key(ui.Cmd, ui.Key0)
	frame.Frame()
	if f.overview != nil {
		t.Fatal("外框 ⌘0 应关闭总览")
	}
	a.fuseExit("测试")
	panel.Frame()
	panel.Key(ui.Cmd, ui.Key0)
	panel.Frame()
	if a.store.Settings().UIZoom != 0 {
		t.Fatal("退出后面板 ⌘0 应恢复缩放")
	}
}

func TestFuseRailGroups(t *testing.T) {
	a, _, h, _ := fuseTestApp(t)
	a.fuseEnterTarget()
	for i, n := range []string{"Codex", "Chrome", "Claude", "Alma", "Antigravity", "iTerm2", "微信", "哔哩哔哩"} {
		fuseAddWin(a, h, uint32(i+8), int32(43+i), n, fuseWinB)
		a.fuseEnterTarget()
	}
	f := a.fuse
	if got := fuseIDs(f); !slices.Equal(got, []uint32{7, 12, 8, 10, 11, 9, 13, 14, 15}) {
		t.Fatalf("按首次出现的组和组内加入顺序排列 %v", got)
	}
	if !a.fuseMemberNumber(42, 2, false) || f.cur.ID != 8 {
		t.Fatal("分类标题不占号")
	}
	fuseTicks(a, fuseStillTicks+2)
	for _, dark := range []bool{false, true} {
		tt := ui.NewTester(a.fuseFrameView, 620, 600)
		settled(tt, dark)
		codex, ok := tt.Find("Codex · 空闲")
		if !ok {
			t.Fatal("找不到 Codex")
		}
		tt.Move(codex.X+16, codex.Y+16)
		settled(tt, dark)
		same, _ := tt.Find("Codex · 空闲")
		if !tt.HasText("AI") || same != codex {
			t.Fatalf("悬停应显示组名且图标原位 %v", tt.Texts())
		}
		if dir := os.Getenv("TOSKR_SHOT_DIR"); dir != "" {
			name := map[bool]string{true: "dark", false: "light"}[dark]
			save(t, filepath.Join(dir, "fusion-group-"+name+".png"), tt.Image())
		}
		tt.Move(188, 70)
		tt.Frame()
		if tt.HasText("AI") {
			t.Fatal("移开后应收起组名")
		}
	}
	tt := ui.NewTester(a.fuseFrameView, 620, 600)
	settled(tt, false)
	drag(t, tt, "Codex · 空闲", "Antigravity · 空闲", 0)
	if f.slots[1].ID != 8 || f.slots[1].fuseGroup() != "开发" {
		t.Fatal("跨组拖动应修改分类")
	}
	if !a.fuseMemberNumber(42, 2, false) || f.cur.ID != 12 {
		t.Fatal("快捷键未跟随新顺序")
	}
	if err := tt.RightClick("Codex · 空闲"); err != nil {
		t.Fatal(err)
	}
	if err := tt.ChooseMenuItem("窗口分类", "自动分类"); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	if f.slots[2].ID != 8 || f.slots[2].fuseGroup() != "AI" {
		t.Fatalf("还原自动分类 %v", fuseIDs(f))
	}
}

func TestFuseResizeFeedback(t *testing.T) {
	a, _, _, _ := fuseTestApp(t)
	a.fuseEnterTarget()
	f := a.fuse
	f.frame.Width, f.frame.Height = 680, 420
	for _, dark := range []bool{false, true} {
		tt := ui.NewTester(a.fuseFrameView, 680, 420)
		settled(tt, dark)
		normal := pxAt(tt, 680, 2, 96)
		tt.Move(2, 96)
		settled(tt, dark)
		if pxAt(tt, 680, 2, 96) == normal {
			t.Fatal("缩放区悬停没有高亮")
		}
		tt.Press(2, 96)
		settled(tt, dark)
		if !tt.HasText("680 × 420") {
			t.Fatal("拖动中没有显示实际尺寸")
		}
		if dir := os.Getenv("TOSKR_SHOT_DIR"); dir != "" {
			name := map[bool]string{true: "dark", false: "light"}[dark]
			save(t, filepath.Join(dir, "fusion-size-"+name+".png"), tt.Image())
		}
		tt.Release(2, 96)
		settled(tt, dark)
		if tt.HasText("680 × 420") {
			t.Fatal("松手应收起尺寸提示")
		}
	}
}

func TestFuseNumberLastChoice(t *testing.T) {
	a, _, h, _ := fuseTestApp(t)
	a.fuseEnterTarget()
	for i, name := range []string{"Codex", "Ghostty"} {
		fuseAddWin(a, h, uint32(8+i), int32(43+i), name, fuseWinB)
		a.fuseEnterTarget()
	}
	var jobs []func()
	fuseAsync = func(job func()) { jobs = append(jobs, job) }
	a.fuseNumber(0)
	a.fuseNumber(1)
	if len(jobs) != 2 {
		t.Fatal("应有两次延后置前")
	}
	jobs[1]()
	jobs[0]()
	if h.order[0] != 8 {
		t.Fatal("第一次按键迟到，不应覆盖最后选择")
	}
	a.fuseNumber(0)
	a.fuseExit("测试")
	jobs[2]()
	if h.order[0] != 8 {
		t.Fatal("退出后不应再置前融合窗口")
	}
}

func TestFuseAddButtonOpensMultiPicker(t *testing.T) {
	a, tt, h, _ := fuseTestApp(t)
	a.fuseEnterTarget()
	fuseAddWin(a, h, 8, 43, "Claude", fuseWinB)
	fr := ui.NewTester(a.fuseFrameView, 620, 480)
	settled(fr, false)
	mustClick(t, fr, "加入窗口")
	tt.Frame()
	if !tt.HasText("选择融合窗口") || !tt.HasText("Claude") || !a.fuse.open {
		t.Fatal("左栏加号应打开可选窗口列表")
	}
	tt.Key(0, ui.KeyEscape)
	if a.fuse.open || a.batch != nil {
		t.Fatal("取消选择应收回右栏")
	}
}

func TestFuseNumberHints(t *testing.T) {
	a, _, h, now := fuseTestApp(t)
	a.fuseEnterTarget()
	for i, name := range []string{"Codex", "Chrome", "Claude", "Alma", "Antigravity", "iTerm2", "微信", "哔哩哔哩"} {
		fuseAddWin(a, h, uint32(i+8), int32(43+i), name, fuseWinB)
		a.fuseEnterTarget()
	}
	f := a.fuse
	fuseTicks(a, fuseSettleTicks)
	f.badges = map[int32]fuseBadge{43: {news: true}}
	old := heldMods
	flags := macos.FlagCommand
	heldMods = func() uint64 { return flags }
	t.Cleanup(func() { heldMods = old })
	for _, dark := range []bool{false, true} {
		tt := ui.NewTester(a.fuseFrameView, 620, 600)
		settled(tt, dark)
		before, ok := tt.Find("Chrome · 空闲")
		if !ok {
			t.Fatal("缺少 Chrome 图标")
		}
		a.fuseTick()
		*now = now.Add(150 * time.Millisecond)
		a.fuseTick()
		tt.Frame()
		if tt.HasText("1") {
			t.Fatal("短按不显示序号")
		}
		*now = now.Add(150 * time.Millisecond)
		a.fuseTick()
		settled(tt, dark)
		for i := range f.slots {
			if !tt.HasText(itoa(i + 1)) {
				t.Fatalf("没有序号 %d %v", i+1, tt.Texts())
			}
		}
		if after, _ := tt.Find("Chrome · 空闲"); after != before {
			t.Fatal("序号挤动了图标")
		}
		if dir := os.Getenv("TOSKR_SHOT_DIR"); dir != "" {
			name := map[bool]string{true: "dark", false: "light"}[dark]
			save(t, filepath.Join(dir, "fusion-number-"+name+".png"), tt.Image())
		}
		flags = 0
		a.fuseTick()
		tt.Frame()
		if tt.HasText("1") {
			t.Fatal("松开应收起序号")
		}
		flags = macos.FlagCommand
	}
	for _, flags2 := range []uint64{macos.FlagCommand | macos.FlagShift, macos.FlagCommand | macos.FlagControl, macos.FlagCommand | macos.FlagOption} {
		flags = flags2
		a.fuseTick()
		*now = now.Add(time.Second)
		a.fuseTick()
		if f.showNumbers {
			t.Fatal("其他按键组合不显示序号")
		}
	}
	flags = macos.FlagCommand
	h.add(macos.Win{ID: 70, PID: 42, Frame: fuseWinB})
	a.fuseTick()
	*now = now.Add(time.Second)
	a.fuseTick()
	if f.showNumbers {
		t.Fatal("同应用的非融合窗口不显示序号")
	}
}
