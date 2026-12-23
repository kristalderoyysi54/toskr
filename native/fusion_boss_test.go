package main

import (
	"math"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/egoist/mygo"
	"github.com/egoist/mygo/ui"

	"github.com/toskr/native/internal/macos"
	"github.com/toskr/native/internal/store"
)

// fakeAudio：一台假的输出设备。can = 有静音开关。
type fakeAudio struct {
	uid        string
	can, muted bool
	sets       int
}

func (o *fakeAudio) Default() (uint32, string, error) { return 7, o.uid, nil }
func (o *fakeAudio) Muted(uint32) (bool, error) {
	if !o.can {
		return false, macos.ErrNoMute
	}
	return o.muted, nil
}
func (o *fakeAudio) SetMuted(_ uint32, on bool) error {
	o.sets++
	o.muted = on
	return nil
}

const (
	bossCursor  = "com.example.cursor"
	bossClaude  = "com.example.claude"
	bossChat    = "com.example.chat"
	bossGhostty = "com.example.ghostty"
)

// bossTestApp：融合里是 7 Cursor、8 Claude；外面有 9 Chat（私密）、10 Ghostty。工作组合「上班」= Ghostty + Cursor，
// 私密名单 = Claude、Chat、Cursor（Cursor 在工作组合里，不该藏）。屏上一张钉图。
func bossTestApp(t *testing.T) (*app, *fakeFuseHost, *fakeAudio, *fakePinFrame) {
	t.Helper()
	a, h := splitTestApp(t)
	fuseAddWin(a, h, 9, 44, "Chat", fuseWinC)
	fuseAddWin(a, h, 10, 45, "Ghostty", fuseWinC)
	a.fuseCommitSets([]*fuseNamedSet{{Name: "上班", Roles: []string{fuseRoleWork}, Titles: []string{"", ""},
		Set: fuseSet{Frame: mygo.Rectangle{X: 100, Y: 100, Width: 1000, Height: 700}, Members: []fuseMember{{bossGhostty, "Ghostty", ""}, {bossCursor, "Cursor", ""}}}}}, "测试")
	a.patchSettings(func(s *store.Settings) { s.PrivateApps = []string{bossClaude, bossChat, bossCursor} })
	fr := &fakePinFrame{}
	a.pins = []*pinWin{{frame: fr}}
	return a, h, fuseAudio.(*fakeAudio), fr
}

func fileThere(path string) bool { _, err := os.Stat(path); return err == nil }

// 完整往返：静音、隐藏私密应用（工作组合里的不藏）和钉图、工作组合铺满；再按一次全部原样，上次融合没被工作组合盖掉。
func TestBossRoundTrip(t *testing.T) {
	a, h, audio, pin := bossTestApp(t)
	f := a.fuse
	p := &fuseSplit{slots: slices.Clone(f.slots), shares: []float64{.6, .4}, joined: slices.Clone(f.slots), last: f.slots[0]}
	a.fusePlaceSplitAs(f, p, f.slots[0], true, nil)
	if f.split == nil {
		t.Fatal("没摆成并排")
	}
	frame, cur := f.frame, f.cur.ID

	a.fuseBossKey()
	g := a.fuse
	if g == nil || g == f || g.named != "上班" || !slices.Equal(fuseIDs(g), []uint32{10, 7}) || g.frame != fuseTestWork {
		t.Fatalf("应切到工作组合并铺满：%+v", g)
	}
	if a.batch != nil || g.overview != nil || g.enterOverview != f.enterOverview || a.boss.busy {
		t.Fatal("不应开选窗和总览")
	}
	if !audio.muted || !pin.hidden || !h.hiddenApps[43] || !h.hiddenApps[44] || h.hiddenApps[42] || h.hiddenApps[45] {
		t.Fatalf("静音=%v 钉图收起=%v 隐藏的应用=%v", audio.muted, pin.hidden, h.hiddenApps)
	}
	if !fileThere(fuseMutePath()) || len(fuseReadHides(fuseHidePath())[fuseHideBoss]) != 2 {
		t.Fatal("静音和隐藏都应落盘")
	}
	fuseTicks(a, fuseSettleTicks)
	if set := fuseReadSet(fuseSetPath()); len(set.Members) != 2 || set.Members[1].Bundle != bossClaude {
		t.Fatalf("磁盘上的上次融合应还是切过来之前那份：%+v", set.Members)
	}

	a.fuseBossKey()
	g = a.fuse
	if a.boss != nil || g == nil || !slices.Equal(fuseIDs(g), []uint32{7, 8}) || g.frame != frame || g.cur.ID != cur || g.named != "" {
		t.Fatalf("应原样切回：%+v", g)
	}
	if g.split == nil || math.Abs(g.split.shares[0]-.6) > .01 {
		t.Fatalf("并排比例应还原：%+v", g.split)
	}
	if audio.muted || pin.hidden || h.hiddenApps[43] || h.hiddenApps[44] {
		t.Fatalf("静音=%v 钉图收起=%v 隐藏的应用=%v", audio.muted, pin.hidden, h.hiddenApps)
	}
	if fileThere(fuseMutePath()) || fileThere(fuseHidePath()) {
		t.Fatal("切回后记录应删掉")
	}
	if h.wins[10].win.Frame != fuseWinC {
		t.Fatal("工作组合的窗口应回原位", h.wins[10].win.Frame)
	}
	if last := a.fuseLastSet(); len(last.Members) != 2 || last.Members[1].Bundle != bossClaude || len(last.Split.Panes) != 2 {
		t.Fatalf("上次融合应是切过来之前那份：%+v", last)
	}
}

// 原来没开融合：切回时退出工作组合，原来最前面的窗口回到最前面；这期间关掉的钉图不再出来，本来就藏着的应用不动。
func TestBossFromDesktop(t *testing.T) {
	a, h, _, pin := bossTestApp(t)
	a.fuseExit("测试")
	a.sys = &frontSys{front: macos.FrontApp{PID: 44, BundleID: bossChat, Name: "Chat"}}
	h.order = []uint32{9, 10, 8, 7}
	h.setHidden(43, true)
	a.fuseBossKey()
	if a.fuse == nil || a.fuse.frame != fuseTestWork || !h.hiddenApps[44] {
		t.Fatal("没开融合时也应切过去")
	}
	a.closePin(a.pins[0])
	a.fuseBossKey()
	if a.fuse != nil || a.boss != nil || h.order[0] != 9 || h.hiddenApps[44] {
		t.Fatalf("应退出工作组合、原来的窗口回到最前：融合=%v 顺序=%v", a.fuse != nil, h.order)
	}
	if !h.hiddenApps[43] || !pin.hidden {
		t.Fatal("本来就隐藏的应用、关掉的钉图不该出来")
	}
	if h.wins[7].win.Frame != fuseTestOrigin || h.wins[10].win.Frame != fuseWinC {
		t.Fatal("窗口应在原位")
	}
}

// bossUnset：老板键什么都没指定过。
func bossUnset(a *app, private ...string) {
	a.fuseAssignRole(fuseRoleWork, "")
	a.patchSettings(func(s *store.Settings) { s.PrivateApps = private })
}

// 一次融合都没开过，什么都没设置：只提示，不静音也不动窗口。
func TestBossNotSetUp(t *testing.T) {
	a, h, audio, pin := bossTestApp(t)
	bossUnset(a, "com.example.notrunning")
	a.fuseExit("测试")
	a.fuseSaveSet(fuseSet{})
	a.fuseBossKey()
	if a.boss != nil || a.fuse != nil || audio.sets != 0 || pin.hidden || len(h.hiddenApps) != 0 || !strings.Contains(a.hudText, "先打开一次融合") {
		t.Fatalf("应只提示：%q", a.hudText)
	}
}

// 什么都没指定，融合开着：原地铺满，其他应用全部隐藏、静音、收起钉图；再按一次大小、应用、声音都回来，本来就藏着的不动。
func TestBossStayCurrent(t *testing.T) {
	a, h, audio, pin := bossTestApp(t)
	bossUnset(a)
	fuseAddWin(a, h, 11, 46, "Mail", fuseWinC)
	h.setHidden(46, true)
	f, frame := a.fuse, a.fuse.frame
	a.fuseBossKey()
	if a.fuse != f || f.frame != fuseTestWork || a.fuseBossBusy() || !audio.muted || !pin.hidden {
		t.Fatalf("应留下现在的融合并铺满：%v", f.frame)
	}
	if !h.hiddenApps[44] || !h.hiddenApps[45] || h.hiddenApps[42] || h.hiddenApps[43] {
		t.Fatalf("融合以外的都应隐藏：%v", h.hiddenApps)
	}
	a.fuseBossKey()
	if a.boss != nil || a.fuse != f || f.frame != frame || audio.muted || pin.hidden || h.hiddenApps[44] || h.hiddenApps[45] || !h.hiddenApps[46] {
		t.Fatalf("应原样回来：外框 %v 隐藏的应用 %v", f.frame, h.hiddenApps)
	}
}

// 什么都没指定，融合没开：打开上一次的并铺满，其他应用全部隐藏；再按一次退出，窗口回原位。
func TestBossStayLast(t *testing.T) {
	a, h, _, _ := bossTestApp(t)
	bossUnset(a)
	a.fuseExit("测试")
	a.fuseBossKey()
	if a.fuse == nil || !slices.Equal(fuseIDs(a.fuse), []uint32{7, 8}) || a.fuse.frame != fuseTestWork || a.fuse.overview != nil || a.batch != nil {
		t.Fatalf("应打开上一次的融合：%+v", a.fuse)
	}
	if !h.hiddenApps[44] || !h.hiddenApps[45] || h.hiddenApps[42] || h.hiddenApps[43] {
		t.Fatalf("融合以外的都应隐藏：%v", h.hiddenApps)
	}
	a.fuseBossKey()
	if a.fuse != nil || a.boss != nil || h.hiddenApps[44] || h.hiddenApps[45] || h.wins[7].win.Frame != fuseTestOrigin {
		t.Fatal("应退出并放回原位")
	}
	if set := fuseReadSet(fuseSetPath()); len(set.Members) != 2 || set.Frame == fuseTestWork {
		t.Fatalf("上次融合的大小不该被铺满盖掉：%+v", set)
	}

	for id := range h.wins { // 上次融合的应用都退出了：说一声，其他应用照样藏着，再按能回来
		if w := h.wins[id].win; w.PID == 42 || w.PID == 43 {
			delete(h.wins, id)
		}
	}
	a.fuseBossKey()
	if a.fuse != nil || !h.hiddenApps[44] || !strings.Contains(a.hudText, "上次融合的窗口都没打开") {
		t.Fatalf("应提示：%q %v", a.hudText, h.hiddenApps)
	}
	if a.fuseBossKey(); a.boss != nil || h.hiddenApps[44] {
		t.Fatal("应能切回")
	}
}

// 输出设备没有静音开关（HDMI）：轻提示，切换照做；切回不碰设备。
func TestBossCannotMute(t *testing.T) {
	a, _, audio, _ := bossTestApp(t)
	audio.can = false
	a.fuseBossKey()
	if a.hudText != "当前输出设备无法静音" || a.fuse.named != "上班" || fileThere(fuseMutePath()) {
		t.Fatalf("应提示并照常切换：%q", a.hudText)
	}
	audio.can, audio.muted = true, true // 这期间插回扬声器，它本来就静音着
	a.fuseBossKey()
	if audio.sets != 0 || !audio.muted || a.boss != nil {
		t.Fatal("不是我们静的，不该还原")
	}
}

// 一次融合都没开过、只列了要隐藏的应用：只隐藏它们；这期间用户自己开的融合切回时不动。
func TestBossHideOnly(t *testing.T) {
	a, h, _, _ := bossTestApp(t)
	bossUnset(a, bossChat)
	a.fuseExit("测试")
	a.fuseSaveSet(fuseSet{})
	a.fuseBossKey()
	if a.fuse != nil || !h.hiddenApps[44] || h.hiddenApps[45] || a.fuseBossBusy() {
		t.Fatalf("只该隐藏名单里的：%v", h.hiddenApps)
	}
	a.target = macos.FrontApp{PID: 45, BundleID: bossGhostty, Name: "Ghostty"}
	a.fuseEnterTarget()
	g := a.fuse
	a.fuseBossKey()
	if g == nil || a.fuse != g {
		t.Fatal("用户自己开的融合不该被关掉")
	}
}

// 私密应用在融合里、又没有工作组合：留下的融合不带它，它和别的应用一起隐藏；切回时照原样摆回来，横排比例也在。
func TestBossPrivateInFusion(t *testing.T) {
	a, h, _, _ := bossTestApp(t)
	bossUnset(a, bossClaude)
	f := a.fuse
	p := &fuseSplit{slots: slices.Clone(f.slots), shares: []float64{.6, .4}, joined: slices.Clone(f.slots), last: f.slots[0]}
	a.fusePlaceSplitAs(f, p, f.slots[1], true, nil) // 正看着私密的那扇
	a.fuseBossKey()
	if g := a.fuse; g == nil || !slices.Equal(fuseIDs(g), []uint32{7}) || g.frame != fuseTestWork || g.split != nil || !h.hiddenApps[43] || !h.hiddenApps[45] {
		t.Fatalf("应只留不私密的：%+v %v", g, h.hiddenApps)
	}
	a.fuseBossKey()
	if g := a.fuse; g == nil || !slices.Equal(fuseIDs(g), []uint32{7, 8}) || h.hiddenApps[43] || g.split == nil || math.Abs(g.split.shares[0]-.6) > .01 || g.cur.ID != 8 {
		t.Fatalf("应摆回来：%+v", g)
	}

	bossUnset(a, bossClaude, bossCursor) // 融合里全是私密的：都藏起来，没有可留的
	a.fuseBossKey()
	if a.fuse != nil || a.fuseBossBusy() || !h.hiddenApps[42] || !h.hiddenApps[43] || !h.hiddenApps[44] {
		t.Fatalf("应全部隐藏：%v", h.hiddenApps)
	}
	if a.fuseBossKey(); a.fuse == nil || !slices.Equal(fuseIDs(a.fuse), []uint32{7, 8}) {
		t.Fatal("应摆回来")
	}
}

// 开着的就是工作组合：不重开，只铺满；切回时恢复大小，用户自己改过大小就不动。
func TestBossAlreadyWork(t *testing.T) {
	a, _, audio, _ := bossTestApp(t)
	a.fuseOpenNamed(a.fuseRoleSet(fuseRoleWork))
	fuseTicks(a, fuseSettleTicks)
	f := a.fuse
	frame := f.frame
	if f.named != "上班" || frame == fuseTestWork {
		t.Fatal("准备阶段应开着没铺满的工作组合", f.named, frame)
	}
	a.fuseBossKey()
	if a.fuse != f || f.frame != fuseTestWork || !audio.muted {
		t.Fatal("应原地铺满", f.frame)
	}
	a.fuseBossKey()
	if a.fuse != f || f.frame != frame || audio.muted {
		t.Fatal("应恢复大小", f.frame, frame)
	}
	a.fuseBossKey()
	a.fuseZoomKey() // 用户自己还原
	a.fuseBossKey()
	if a.fuse != f || f.frame != frame {
		t.Fatal("用户改过大小就不再动", f.frame)
	}
}

// 切到一半就反悔（后台步骤还没做完）：以最后一次按键为准，现场是第一次按下时的那份。
func TestBossTurnAround(t *testing.T) {
	for presses, away := range map[int]bool{2: false, 3: true, 4: false} {
		a, h, audio, pin := bossTestApp(t)
		var queue []func()
		old := fuseAsync
		fuseAsync = func(fn func()) { queue = append(queue, fn) }
		run := func(n int) {
			for ; n > 0 && len(queue) > 0; n-- {
				fn := queue[0]
				queue = queue[1:]
				fn()
			}
		}
		for range presses {
			a.fuseBossKey()
			run(2)
		}
		run(10_000)
		fuseAsync = old
		if audio.muted != away || pin.hidden != away || h.hiddenApps[43] != away || h.hiddenApps[44] != away || (a.boss != nil) != away || a.fuse == nil || a.fuseBossBusy() {
			t.Fatalf("按 %d 次：静音=%v 钉图收起=%v 隐藏=%v 在工作台=%v 融合=%v", presses, audio.muted, pin.hidden, h.hiddenApps, a.boss != nil, a.fuse != nil)
		}
		if want := map[bool][]uint32{false: {7, 8}, true: {10, 7}}[away]; !slices.Equal(fuseIDs(a.fuse), want) {
			t.Fatalf("按 %d 次：融合里是 %v，应为 %v", presses, fuseIDs(a.fuse), want)
		}
		if away {
			a.fuseBossKey()
			if !slices.Equal(fuseIDs(a.fuse), []uint32{7, 8}) || audio.muted {
				t.Fatal("掉头之后再切回，应是最初的现场")
			}
		}
	}
}

// 工作组合里的应用也在私密名单里、标题对不上：当它暂缺，不拿别的窗口顶上。其他应用标题变了照样取得到。
func TestBossPrivateWindowNotGuessed(t *testing.T) {
	a, h, _, _ := bossTestApp(t)
	h.add(macos.Win{ID: 11, PID: 42, App: "Cursor", Bundle: bossCursor, Title: "私人项目", Frame: fuseWinC})
	h.add(macos.Win{ID: 12, PID: 45, App: "Ghostty", Bundle: bossGhostty, Title: "另一个终端", Frame: fuseWinC})
	a.fuseBossKey()
	if a.fuse == nil || len(a.fuse.slots) != 1 || a.fuse.cur.Bundle != bossGhostty || len(a.fuse.missing) != 1 {
		t.Fatalf("应只摆 Ghostty：%v", fuseIDs(a.fuse))
	}
}

// 工作组合的应用都没在运行：说一声，私密应用照样藏着，再按能切回。
func TestBossWorkSetGone(t *testing.T) {
	a, h, _, _ := bossTestApp(t)
	sets := a.fuseNamedSets()
	sets[0].Set.Members = []fuseMember{{"com.example.gone", "Gone", ""}}
	sets[0].Titles = nil
	a.fuseBossKey()
	if a.fuse != nil || !h.hiddenApps[43] || !strings.Contains(a.hudText, "都没打开") {
		t.Fatalf("应提示：%q", a.hudText)
	}
	a.fuseBossKey()
	if a.fuse == nil || !slices.Equal(fuseIDs(a.fuse), []uint32{7, 8}) {
		t.Fatal("应能切回")
	}
}

// 等确认的发送在切走时作废：它对着的窗口已经换了。
func TestBossDropsPendingSend(t *testing.T) {
	a, _, _, _ := bossTestApp(t)
	n, _, _ := a.store.Add(store.Note{Section: store.SectionInbox, Text: "等确认"})
	a.pending = []store.Note{n}
	a.fuseBossKey()
	if len(a.pending) != 0 || a.fuse.named != "上班" {
		t.Fatal("应取消等确认的发送并切过去")
	}
	if _, ok := a.store.Note(n.ID); !ok {
		t.Fatal("笔记应还在")
	}
}

// 发送一直没做完：应用照样藏、声音照样静，提示说的是正在发送，不是窗口没打开。
func TestBossWhileSending(t *testing.T) {
	a, h, audio, _ := bossTestApp(t)
	a.deliverBusy = true
	a.fuseBossKey()
	waitFor(t, func() bool { return !a.fuseBossBusy() }) // 等待在测试里是同步递归，层数多了认不出测试协程，最后一步会排队
	if a.fuse != nil || !h.hiddenApps[43] || !audio.muted || a.fuseBossBusy() || !strings.Contains(a.hudText, "正在发送") {
		t.Fatalf("应藏好并说明原因：%q", a.hudText)
	}
	a.deliverBusy = false
	a.fuseBossKey()
	if a.fuse == nil || !slices.Equal(fuseIDs(a.fuse), []uint32{7, 8}) || audio.muted {
		t.Fatal("发完之后应能切回")
	}
}

// 崩溃后下次启动还原声音；正常退出当场还原，磁盘上的上次融合仍是切过来之前那份。
func TestBossMuteRecover(t *testing.T) {
	a, _, audio, _ := bossTestApp(t)
	a.fuseBossKey()
	fuseMuteRecover() // 像被强杀后重新启动
	if audio.muted || fileThere(fuseMutePath()) {
		t.Fatal("启动时应还原声音并删掉记录")
	}
	fuseMuteRecover()
	if audio.sets != 2 {
		t.Fatal("没有记录时不该动设备", audio.sets)
	}

	a, h, audio, _ := bossTestApp(t)
	a.fuseBossKey()
	a.fuseQuit()
	a.fuseHideQuit()
	a.fuseBossQuit()
	if audio.muted || h.hiddenApps[43] || fileThere(fuseMutePath()) || fileThere(fuseHidePath()) {
		t.Fatal("退出时应还原声音、显示应用")
	}
	if set := fuseReadSet(fuseSetPath()); len(set.Members) != 2 || set.Members[1].Bundle != bossClaude {
		t.Fatalf("上次融合不该变成工作组合：%+v", set.Members)
	}
}

// 在工作台上、专注切到了心流组合时不做台前调度的自动编组：它会自己移动鼠标。换回之后照常。
func TestBossNoAutoGroup(t *testing.T) {
	a, h, _ := fuseGroupTwo(t)
	drags := 0
	fuseDragPointer = func(_, _, _ mygo.Point) { drags++; h.wins[7].shelf = nil }
	thumb := macos.Rect{X: 15, Y: 620, W: 120, H: 140}
	h.wins[7].shelf = &thumb
	fuseStageGroupOn = true
	a.boss = &fuseBoss{away: true}
	fuseTicks(a, fuseGroupWait+fuseGroupLook+fuseGroupSteady)
	if drags != 0 || a.fuse.groupDone {
		t.Fatalf("在工作台上不该动鼠标：%d 次", drags)
	}
	a.boss = nil
	a.flock = &focusLock{scene: &fuseScene{}} // 专注时切到了心流组合：同样是替用户换上来的
	fuseTicks(a, fuseGroupWait+fuseGroupLook+fuseGroupSteady)
	if drags != 0 || a.fuse.groupDone {
		t.Fatalf("在心流组合里不该动鼠标：%d 次", drags)
	}
	a.flock = &focusLock{} // 专注只藏了应用、没换组合：还是用户自己的布局
	fuseTicks(a, fuseGroupWait+fuseGroupLook+fuseGroupSteady)
	if drags == 0 {
		t.Fatal("屏上是用户自己的布局时应照常编组")
	}
}

// 快捷键排在原有几个之后（设置页按下标取），不以 fuse 开头（没开融合也注册），默认 ⌥⇧D，清除 = 恢复默认；关掉总开关时先切回。
func TestBossHotkey(t *testing.T) {
	s := hotkeySlots[hotkeyBoss]
	if s.id != "boss" || s.fused() || hotkeySlots[8].id != "fusezoom" || s.get(store.Settings{}) != "Alt+Shift+D" || keyLabel(s.get(store.Settings{})) != "⌥⇧D" {
		t.Fatalf("位置或名字不对：%d %q", hotkeyBoss, s.id)
	}
	a, _, audio, _ := bossTestApp(t)
	if err := a.setHotkey(s, "Ctrl+Alt+B"); err != nil || a.store.Settings().BossKey != "Ctrl+Alt+B" {
		t.Fatal("没存下来", err)
	}
	if err := a.setHotkey(hotkeySlotOf(t, "fusion"), "Ctrl+Alt+B"); err == nil {
		t.Fatal("不应和别的快捷键重复")
	}
	a.fuseBossKey()
	a.setBossEnabled(false)
	if a.boss != nil || audio.muted || !a.store.Settings().BossOff || a.store.Settings().BossKey == "" {
		t.Fatal("关掉总开关应切回，快捷键留着")
	}
	if err := a.setHotkey(s, ""); err != nil || a.store.Settings().BossKey != "" || s.get(a.store.Settings()) != bossKeyDefault {
		t.Fatal("清除后应回到默认的 ⌥⇧D，设置里存空", err)
	}
}

// 设置 › 融合 › 秒切工作台：选工作组合、关掉后只剩总开关。要隐藏的应用在「私密窗口」一节，关掉总开关仍然留着。
func TestBossSettings(t *testing.T) {
	agentTestHome(t)
	a, _, _, _ := bossTestApp(t)
	a.bark.loaded = true
	a.fuseAssignRole(fuseRoleWork, "")
	names := appDisplayName
	appDisplayName = func(b string) string { return map[string]string{bossChat: "Chat", bossClaude: "Claude"}[b] }
	t.Cleanup(func() { appDisplayName = names })
	a.patchSettings(func(s *store.Settings) { s.PrivateApps = []string{bossChat, bossClaude}; s.BossKey = "Ctrl+Alt+B" })
	a.openSettingsState()
	dir := os.Getenv("TOSKR_SHOT_DIR")
	page := func(name string) *ui.Tester {
		a.setJump = "融合"
		var set *ui.Tester
		for _, dark := range []bool{false, true} {
			set = ui.NewTester(a.settingsView, 1040, 1500)
			settled(set, dark)
			if dir != "" {
				save(t, filepath.Join(dir, name+map[bool]string{false: "-light", true: "-dark"}[dark]+".png"), set.Image())
			}
		}
		return set
	}
	set := page("set-boss-none")
	for _, want := range []string{"工作台与专注", "一键切到工作组合", "⌃⌥B", "工作组合: 现在的融合", "没开融合时打开上一次的，其他应用全部隐藏", "私密应用", "秒切工作台时也会隐藏它们", "Chat", "Claude"} {
		if _, ok := set.Find(want); !ok {
			t.Fatalf("应有 %q：%v", want, set.Texts())
		}
	}
	mustClick(t, set, "工作组合: 现在的融合")
	if err := set.ChooseMenuItem("上班"); err != nil {
		t.Fatal(err, set.Menu())
	}
	set.Frame()
	if ns := a.fuseRoleSet(fuseRoleWork); ns == nil || ns.Name != "上班" {
		t.Fatal("应指定好工作组合")
	}
	a.target = macos.FrontApp{PID: 45, BundleID: bossGhostty, Name: "Ghostty"}
	mustClick(t, set, "移除 Chat")
	if got := a.store.Settings().PrivateApps; !slices.Equal(got, []string{bossClaude}) {
		t.Fatalf("移除后名单：%v", got)
	}
	page("set-boss")
	a.setBossEnabled(false)
	set = page("set-boss-off")
	if _, ok := set.Find("工作组合: 上班"); ok {
		t.Fatal("关掉后只留总开关")
	}
	if _, ok := set.Find("Claude"); !ok {
		t.Fatal("名单还给私密窗口用，要留着")
	}

	a.setBossEnabled(true)
	a.fuseCommitSets(nil, "测试")
	setLanguage("en", nil)
	defer setLanguage("zh", nil)
	set = page("set-boss-en")
	for _, want := range []string{"Work & focus", "Switch to the work set in one press", "Work set", "Private apps"} {
		if _, ok := set.Find(want); !ok {
			t.Fatalf("英文界面应有 %q：%v", want, set.Texts())
		}
	}
}

// 静音记不下来就不静音：崩溃后没有人会去还原。别的照常切换。写到一半崩溃时，原来那份记录还在。
func TestBossMuteNotSaved(t *testing.T) {
	a, h, audio, _ := bossTestApp(t)
	if err := os.Mkdir(fuseMutePath()+".tmp", 0o700); err != nil {
		t.Fatal(err)
	}
	a.fuseBossKey()
	if audio.sets != 0 || audio.muted || fileThere(fuseMutePath()) || a.hudText != "未能静音" || !h.hiddenApps[43] || a.fuse.named != "上班" {
		t.Fatalf("应不静音、提示、照常切换：动了 %d 次 %q", audio.sets, a.hudText)
	}
	a.fuseBossKey()
	if audio.sets != 0 || a.boss != nil {
		t.Fatal("没静过就不该还原")
	}

	_ = os.Remove(fuseMutePath() + ".tmp")
	if err := fuseSaveMute(macos.MuteRecord{Device: 7, UID: "扬声器", ByUs: true}); err != nil {
		t.Fatal(err)
	}
	_ = os.Mkdir(fuseMutePath()+".tmp", 0o700)
	if err := fuseSaveMute(macos.MuteRecord{Device: 9, UID: "别的", ByUs: true}); err == nil {
		t.Fatal("应报错")
	}
	audio.muted = true
	if fuseMuteRecover(); audio.muted {
		t.Fatal("原来那份记录应还在、还能还原")
	}
}

// 没开融合、面板里开着现场抽屉时切过去：抽屉不能留在工作台的面板上；切到一半掉头也一样。
func TestBossClosesSceneDrawer(t *testing.T) {
	a, _, _, _ := bossTestApp(t)
	a.fuseExit("测试")
	a.sceneViewOpen()
	if a.shelf.view == nil {
		t.Fatal("准备：抽屉应开着")
	}
	a.fuseBossKey()
	if a.shelf.view != nil || a.fuse == nil {
		t.Fatal("抽屉应收起")
	}
	a.boss.away, a.shelf.view = false, &sceneView{}
	a.fuseBossKey()
	if a.shelf.view != nil {
		t.Fatal("掉头再切过去也应收起")
	}
}
