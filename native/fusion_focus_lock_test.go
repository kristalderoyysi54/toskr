package main

import (
	"math"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/egoist/mygo"
	"github.com/egoist/mygo/ui"

	"github.com/toskr/native/internal/macos"
	"github.com/toskr/native/internal/store"
)

// fakeDock：一份假的 Dock 角标。reads = 读过几次；before 在每次读之前调。
type fakeDock struct {
	labels map[string]string
	reads  int
	before func()
}

// lockTestApp：同 bossTestApp（融合里 7 Cursor、8 Claude，外面 9 Chat、10 Ghostty，工作组合「上班」），另有心流组合
// 「写代码」= Ghostty + Cursor，社交名单 = Claude、Chat、Cursor（Cursor 在心流组合里，不该藏）。
func lockTestApp(t *testing.T) (*app, *fakeFuseHost, *fakeDock, store.Task) {
	t.Helper()
	a, h, _, _ := bossTestApp(t)
	sets := slices.Clone(a.fuseNamedSets())
	sets = append(sets, &fuseNamedSet{Name: "写代码", Roles: []string{fuseRoleFlow}, Titles: []string{"", ""},
		Set: fuseSet{Frame: mygo.Rectangle{X: 80, Y: 90, Width: 1100, Height: 720}, Members: []fuseMember{{bossGhostty, "Ghostty", ""}, {bossCursor, "Cursor", ""}}}})
	a.fuseCommitSets(sets, "测试")
	a.patchSettings(func(s *store.Settings) {
		s.FocusHideSocial, s.SocialApps = true, []string{bossClaude, bossChat, bossCursor}
	})
	d := &fakeDock{labels: map[string]string{}}
	oldBadges, oldNames := focusBadges, appDisplayName
	focusBadges = func() map[string]string {
		if d.before != nil {
			d.before()
		}
		d.reads++
		if d.labels == nil {
			return nil
		}
		out := map[string]string{}
		for k, v := range d.labels {
			out[k] = v
		}
		return out
	}
	appDisplayName = func(b string) string {
		return map[string]string{bossChat: "Chat", bossClaude: "Claude", bossCursor: "Cursor", bossGhostty: "Ghostty"}[b]
	}
	t.Cleanup(func() { focusBadges, appDisplayName = oldBadges, oldNames })
	now := time.Date(2026, 11, 10, 14, 30, 0, 0, time.Local)
	a.clock = func() time.Time { return now }
	task := a.store.AddTask(store.Task{Text: "改超时取消", DurationMin: 25})
	a.reload()
	return a, h, d, task
}

// focusLocked：锁着的样子——社交应用藏着、心流组合里的不藏、屏上是心流组合。
func focusLocked(t *testing.T, a *app, h *fakeFuseHost) {
	t.Helper()
	if a.fuse == nil || a.fuse.named != "写代码" || !slices.Equal(fuseIDs(a.fuse), []uint32{10, 7}) {
		t.Fatalf("应切到心流组合：%+v", a.fuse)
	}
	if !h.hiddenApps[43] || !h.hiddenApps[44] || h.hiddenApps[42] || h.hiddenApps[45] {
		t.Fatal("只藏名单里、又不在心流组合里的", h.hiddenApps)
	}
}

func focusFreed(t *testing.T, a *app, h *fakeFuseHost) {
	t.Helper()
	if a.flock != nil || h.hiddenApps[43] || h.hiddenApps[44] || fileThere(fuseHidePath()) {
		t.Fatalf("应全部放回：锁=%+v 隐藏=%v", a.flock, h.hiddenApps)
	}
	if a.fuse == nil || !slices.Equal(fuseIDs(a.fuse), []uint32{7, 8}) || a.fuse.named != "" {
		t.Fatalf("应摆回专注前的融合：%+v", a.fuse)
	}
}

func TestFocusMissed(t *testing.T) {
	type m = map[string]string
	for _, c := range []struct {
		name      string
		base, now m
		n         int
		vague     []string
	}{
		{"没有变成有", m{}, m{"a": "3"}, 3, nil},
		{"数字涨了", m{"a": "2"}, m{"a": "7"}, 5, nil},
		{"几个应用加起来", m{"a": "2", "b": "1"}, m{"a": "3", "b": "4"}, 4, nil},
		{"一个涨一个落，落的不抵扣", m{"a": "2", "b": "9"}, m{"a": "5"}, 3, nil},
		{"千位分隔", m{"a": "1,000"}, m{"a": "1,002"}, 2, nil},
		{"没变", m{"a": "4"}, m{"a": "4"}, 0, nil},
		{"变小了", m{"a": "4"}, m{"a": "1"}, 0, nil},
		{"清掉了", m{"a": "4"}, m{}, 0, nil},
		{"出现红点", m{}, m{"a": "•"}, 0, []string{"a"}},
		{"数字变成红点", m{"a": "2"}, m{"a": "•"}, 0, []string{"a"}},
		{"红点没变", m{"a": "•"}, m{"a": "•"}, 0, nil},
		{"红点消失", m{"a": "•"}, m{}, 0, nil},
		{"红点变成数字", m{"a": "•"}, m{"a": "2"}, 0, []string{"a"}},
		{"涨到 99+", m{"a": "5"}, m{"a": "99+"}, 0, []string{"a"}},
		{"99+ 没变", m{"a": "99+"}, m{"a": "99+"}, 0, nil},
		{"99+ 落到 3", m{"a": "99+"}, m{"a": "3"}, 0, nil},
		{"99+ 涨到 120", m{"a": "99+"}, m{"a": "120"}, 0, []string{"a"}},
		{"又有数字又有红点", m{"a": "1"}, m{"a": "2", "b": "•"}, 1, []string{"b"}},
		{"不在名单里的不看", m{}, m{"别的": "8"}, 0, nil},
		{"开始时没读到", nil, m{"a": "8"}, 0, nil},
		{"结束时没读到", m{"a": "8"}, nil, 0, nil},
	} {
		if n, vague := focusMissed([]string{"a", "b"}, c.base, c.now); n != c.n || !slices.Equal(vague, c.vague) {
			t.Errorf("%s：得 %d %v，应为 %d %v", c.name, n, vague, c.n, c.vague)
		}
	}
}

// 完整往返：切到心流组合、藏社交应用；中途换任务不重来；到点先读角标再放回，窗口、比例、上次融合都是专注前的。
func TestFocusLockRoundTrip(t *testing.T) {
	a, h, d, task := lockTestApp(t)
	f := a.fuse
	p := &fuseSplit{slots: slices.Clone(f.slots), shares: []float64{.6, .4}, joined: slices.Clone(f.slots), last: f.slots[0]}
	a.fusePlaceSplitAs(f, p, f.slots[0], true, nil)
	frame, cur := f.frame, f.cur.ID
	d.labels = map[string]string{bossChat: "2", bossGhostty: "1"}

	a.startFocus(task)
	focusLocked(t, a, h)
	if a.batch != nil || a.fuse.overview != nil || len(fuseReadHides(fuseHidePath())[fuseHideFocus]) != 2 {
		t.Fatal("不开选窗和总览，隐藏要落盘")
	}
	fuseTicks(a, fuseSettleTicks)
	if set := fuseReadSet(fuseSetPath()); len(set.Members) != 2 || set.Members[1].Bundle != bossClaude {
		t.Fatalf("磁盘上的上次融合应还是专注前那份：%+v", set.Members)
	}

	l, g := a.flock, a.fuse
	d.labels = map[string]string{bossChat: "4"}
	other := a.store.AddTask(store.Task{Text: "换一件", DurationMin: 30})
	a.startFocus(other)
	if a.flock != l || a.fuse != g || d.reads != 1 || l.base[bossChat] != "2" || len(a.hides.scopes[fuseHideFocus]) != 2 {
		t.Fatal("换任务不该重新锁、重新读角标", d.reads, l.base)
	}

	d.labels = map[string]string{bossChat: "5", bossClaude: "1", bossGhostty: "9"}
	d.before = func() {
		if !h.hiddenApps[44] {
			t.Fatal("要在聊天露出来之前读角标")
		}
	}
	at := a.now().Add(31 * time.Minute)
	a.clock = func() time.Time { return at }
	a.focusTick()
	focusFreed(t, a, h)
	if a.hudText != "专注结束，休息 5 分钟 · 期间有 4 条聊天消息" || a.hudKind != "ok" {
		t.Fatalf("%s %q", a.hudKind, a.hudText)
	}
	g = a.fuse
	if g.split == nil || math.Abs(g.split.shares[0]-.6) > .01 || g.frame != frame || g.cur.ID != cur {
		t.Fatalf("并排、外框、当前窗口应还原：%+v", g.split)
	}
	if last := a.fuseLastSet(); len(last.Members) != 2 || last.Members[1].Bundle != bossClaude {
		t.Fatalf("上次融合应是专注前那份：%+v", last.Members)
	}
	if h.wins[10].win.Frame != fuseWinC {
		t.Fatal("心流组合的窗口应回原位", h.wins[10].win.Frame)
	}
}

// 各种结束方式的文案；功能没开时仍是原来的提示。
func TestFocusLockEndings(t *testing.T) {
	done := func(a *app, task store.Task) { a.setTaskStatus(task, "done"); a.focusTick() }
	cancel := func(a *app, _ store.Task) { a.endFocus(focusCancel) }
	up := func(a *app, _ store.Task) {
		at := a.now().Add(time.Hour)
		a.clock = func() time.Time { return at }
		a.focusTick()
	}
	gone := func(a *app, task store.Task) { a.store.DeleteTask(task.ID); a.reload(); a.focusTick() }
	for _, c := range []struct {
		name string
		end  func(*app, store.Task)
		now  map[string]string
		want string
	}{
		{"到点，红点", up, map[string]string{bossChat: "•"}, "专注结束，休息 5 分钟 · Chat 有新消息"},
		{"到点，没变化", up, map[string]string{}, "专注结束，休息 5 分钟 · 聊天已放回原位"},
		{"到点，读不到", up, nil, "专注结束，休息 5 分钟 · 聊天已放回原位"},
		{"做完了", done, map[string]string{bossChat: "2", bossClaude: "•"}, "专注结束，休息 5 分钟 · 期间有 2 条聊天消息"},
		{"提前结束", cancel, map[string]string{bossChat: "1"}, "已结束专注 · 期间有 1 条聊天消息"},
		{"提前结束，没变化", cancel, map[string]string{}, "已结束专注 · 聊天已放回原位"},
		{"任务删了", gone, map[string]string{bossChat: "•", bossClaude: "99+"}, "已结束专注 · Claude、Chat 有新消息"},
	} {
		t.Run(c.name, func(t *testing.T) {
			a, h, d, task := lockTestApp(t)
			a.startFocus(task)
			focusLocked(t, a, h)
			d.labels = c.now
			c.end(a, task)
			focusFreed(t, a, h)
			if a.focus != nil || a.hudText != c.want {
				t.Fatalf("得 %q，应为 %q", a.hudText, c.want)
			}
		})
	}

	a, h, d, task := lockTestApp(t)
	a.patchSettings(func(s *store.Settings) { s.FocusHideSocial = false })
	f := a.fuse
	a.startFocus(task)
	up(a, task)
	if a.fuse != f || len(h.hiddenApps) != 0 || d.reads != 0 || a.hudText != "专注时间到 · 改超时取消" {
		t.Fatalf("没开时应和原来一样：%q", a.hudText)
	}
}

// 英文文案：单复数、应用多于两个时只列两个。
func TestFocusEndTextEnglish(t *testing.T) {
	a, _, _, _ := lockTestApp(t)
	langEN.Store(true)
	t.Cleanup(func() { langEN.Store(false) })
	l := &focusLock{hid: 3}
	for _, c := range []struct {
		why   focusWhy
		n     int
		vague []string
		want  string
	}{
		{focusUp, 1, nil, "Focus done, take 5 minutes · 1 new chat message"},
		{focusDone, 4, nil, "Focus done, take 5 minutes · 4 new chat messages"},
		{focusCancel, 0, []string{bossChat}, "Focus ended · New messages in Chat"},
		{focusUp, 0, []string{bossChat, bossClaude, bossCursor}, "Focus done, take 5 minutes · New messages in Chat, Claude and others (3 apps)"},
		{focusUp, 0, nil, "Focus done, take 5 minutes · Chats are back"},
	} {
		if got := a.focusEndText(l, c.why, c.n, c.vague); got != c.want {
			t.Errorf("得 %q，应为 %q", got, c.want)
		}
	}
}

// 没绑心流组合：现有融合不拆，只藏应用；被藏的那扇原来在并排里，放回后按原比例摆好。
func TestFocusLockHideOnly(t *testing.T) {
	a, h, _, task := lockTestApp(t)
	a.fuseAssignRole(fuseRoleFlow, "")
	a.patchSettings(func(s *store.Settings) { s.SocialApps = []string{bossClaude, bossChat} })
	f := a.fuse
	p := &fuseSplit{slots: slices.Clone(f.slots), shares: []float64{.6, .4}, joined: slices.Clone(f.slots), last: f.slots[0]}
	a.fusePlaceSplitAs(f, p, f.slots[0], true, nil)
	a.startFocus(task)
	fuseTicks(a, fuseSettleTicks)
	if a.fuse != f || len(f.slots) != 2 || f.split != nil || !h.hiddenApps[43] || !h.hiddenApps[44] {
		t.Fatalf("融合还是那份，Claude 那扇藏着：%v 并排=%v", fuseIDs(f), f.split)
	}
	resplit := false
	old := fuseSleep
	fuseSleep = func(time.Duration) { a.fuseTick() } // 等窗口回到屏上的时候，监督循环照常在跑
	a.endFocus(focusDone)
	fuseSleep = old
	waitFor(t, func() bool { resplit = a.flock == nil; return resplit })
	if a.fuse != f || f.split == nil || math.Abs(f.split.shares[0]-.6) > .01 || h.hiddenApps[43] {
		t.Fatalf("并排应按原比例摆回：%+v", f.split)
	}
}

// 藏着的期间用户自己改过并排：放回后不动它。当前窗口就是被藏的那扇时也不出错。
func TestFocusLockHideOnlyEdges(t *testing.T) {
	a, h, _, task := lockTestApp(t)
	a.fuseAssignRole(fuseRoleFlow, "")
	a.patchSettings(func(s *store.Settings) { s.SocialApps = []string{bossClaude} })
	f := a.fuse
	a.fuseSwitch(f.slots[1]) // Claude 在最上面
	fuseTicks(a, fuseSettleTicks)
	a.startFocus(task)
	fuseTicks(a, fuseLostTicks+fuseSettleTicks)
	if a.fuse != f || len(f.slots) != 2 {
		t.Fatal("当前窗口被藏起来，融合不该散")
	}
	a.endFocus(focusCancel)
	fuseTicks(a, fuseSettleTicks)
	if a.fuse != f || f.split != nil || h.hiddenApps[43] || a.flock != nil || f.slots[1].away {
		t.Fatal("放回后应照常", f.split, h.hiddenApps)
	}
}

// 什么都没配：开了总开关也不锁，到点还是原来的提示。
func TestFocusLockNothingSet(t *testing.T) {
	a, h, d, task := lockTestApp(t)
	a.fuseAssignRole(fuseRoleFlow, "")
	a.patchSettings(func(s *store.Settings) { s.SocialApps = nil })
	f := a.fuse
	a.startFocus(task)
	if a.flock != nil || a.fuse != f || len(h.hiddenApps) != 0 || d.reads != 0 {
		t.Fatal("没有可锁的")
	}
	if a.endFocus(focusUp) {
		t.Fatal("没锁时由调用方弹提示")
	}
}

// 刚开始就结束（后台步骤还没做完）、结束到一半又开始：以最后一次为准，现场始终是最初那份。
func TestFocusLockTurnAround(t *testing.T) {
	for _, steps := range []int{0, 1, 2, 3, 5, 8} {
		for _, again := range []bool{false, true} {
			a, h, _, task := lockTestApp(t)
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
			a.startFocus(task)
			run(steps)
			a.endFocus(focusCancel)
			if again {
				run(steps)
				a.startFocus(task)
			}
			run(10_000)
			fuseAsync = old
			if again {
				focusLocked(t, a, h)
				a.endFocus(focusCancel)
			}
			focusFreed(t, a, h)
			if len(queue) != 0 {
				t.Fatal("后台步骤没停下来")
			}
		}
	}
}

// 12 月 25 日：换上、换回组合时不弹节日气泡，它会顶掉「专注结束」；当天自己进融合时照常弹。
func TestFocusLockNoGreeting(t *testing.T) {
	a, h, _, task := lockTestApp(t)
	old := fuseHolidayNow
	fuseHolidayNow = func() time.Time { return time.Date(2026, 12, 25, 10, 0, 0, 0, time.Local) }
	t.Cleanup(func() { fuseHolidayNow = old })
	a.startFocus(task)
	a.endFocus(focusUp)
	focusFreed(t, a, h)
	if a.hudText != "专注结束，休息 5 分钟 · 聊天已放回原位" || a.store.Settings().FuseXmasGreeted != 0 {
		t.Fatalf("节日气泡不该顶掉结束提示：%q", a.hudText)
	}
	a.fuseExit("测试")
	a.target = macos.FrontApp{PID: 45, BundleID: bossGhostty, Name: "Ghostty"}
	a.fuseEnterTarget()
	if a.store.Settings().FuseXmasGreeted != 2026 {
		t.Fatal("自己进融合应照常弹")
	}
}

// 专注期间用户退出了心流组合、自己另开了一份：结束时不动它，只把应用放回。
func TestFocusLockUserFusion(t *testing.T) {
	a, h, _, task := lockTestApp(t)
	a.startFocus(task)
	a.fuseExit("测试")
	a.target = macos.FrontApp{PID: 45, BundleID: bossGhostty, Name: "Ghostty"}
	a.fuseEnterTarget()
	g := a.fuse
	a.endFocus(focusDone)
	if g == nil || a.fuse != g || h.hiddenApps[43] || a.flock != nil {
		t.Fatal("用户自己开的融合不该被关掉")
	}
	if set := fuseReadSet(fuseSetPath()); len(set.Members) != 1 || set.Members[0].Bundle != bossGhostty {
		t.Fatalf("上次融合是用户自己开的那份：%+v", set.Members)
	}
}

// 与秒切工作台交叉：谁后放手谁显示；切回时摆的是专注前的现场，不是心流组合。
func TestFocusLockWithBoss(t *testing.T) {
	t.Run("专注中切去工作台，到点，再切回", func(t *testing.T) {
		a, h, d, task := lockTestApp(t)
		a.patchSettings(func(s *store.Settings) { s.PrivateApps = []string{bossChat} }) // Claude 只有专注藏着
		a.startFocus(task)
		a.fuseBossKey()
		if a.fuse.named != "上班" || !h.hiddenApps[43] || !h.hiddenApps[44] {
			t.Fatal("应切到工作组合")
		}
		g := a.fuse
		d.labels = map[string]string{bossChat: "•"}
		a.endFocus(focusUp)
		if a.fuse != g || !h.hiddenApps[43] || !h.hiddenApps[44] || a.flock != nil || a.hudText != "专注结束，休息 5 分钟 · 有新消息" {
			t.Fatalf("在工作台上聊天不该露出来，也不说是哪个应用：%v %q", h.hiddenApps, a.hudText)
		}
		a.fuseBossKey()
		if a.boss != nil {
			t.Fatal("应切回")
		}
		focusFreed(t, a, h)
		if set := fuseReadSet(fuseSetPath()); len(set.Members) != 2 || set.Members[1].Bundle != bossClaude {
			t.Fatalf("上次融合应是专注前那份：%+v", set.Members)
		}
	})
	t.Run("专注中切去工作台又切回，再到点", func(t *testing.T) {
		a, h, _, task := lockTestApp(t)
		a.startFocus(task)
		a.fuseBossKey()
		a.fuseBossKey()
		focusLocked(t, a, h)
		if set := fuseReadSet(fuseSetPath()); len(set.Members) != 2 || set.Members[1].Bundle != bossClaude {
			t.Fatalf("切回心流组合时不该把它写成上次融合：%+v", set.Members)
		}
		a.endFocus(focusUp)
		focusFreed(t, a, h)
	})
	t.Run("在工作台上开始并结束专注", func(t *testing.T) {
		a, h, _, task := lockTestApp(t)
		a.patchSettings(func(s *store.Settings) { s.PrivateApps = []string{bossChat} })
		a.fuseBossKey()
		g := a.fuse
		a.startFocus(task)
		if a.fuse != g || !h.hiddenApps[43] || a.flock == nil || a.flock.scene != nil {
			t.Fatal("只藏应用，不动工作组合")
		}
		a.endFocus(focusDone)
		if a.fuse != g || !h.hiddenApps[43] || !h.hiddenApps[44] {
			t.Fatal("还在工作台上，聊天先不露出来", h.hiddenApps)
		}
		a.fuseBossKey()
		focusFreed(t, a, h)
	})
	t.Run("在工作台上开始专注，切回后再结束", func(t *testing.T) {
		a, h, _, task := lockTestApp(t)
		a.fuseBossKey()
		a.startFocus(task)
		a.hudText = ""
		a.fuseBossKey()
		if a.boss != nil || !h.hiddenApps[43] || !h.hiddenApps[44] || a.hudText != "" || !slices.Equal(fuseIDs(a.fuse), []uint32{7}) {
			t.Fatalf("专注还要它们藏着，也不该说有窗口没找回：%v %q", h.hiddenApps, a.hudText)
		}
		fuseTicks(a, fuseSettleTicks)
		if set := fuseReadSet(fuseSetPath()); len(set.Members) != 2 || set.Members[1].Bundle != bossClaude {
			t.Fatalf("上次融合应还是原来那份：%+v", set.Members)
		}
		a.endFocus(focusUp)
		focusFreed(t, a, h) // 藏着的那扇也回到融合里
	})
	t.Run("放回到一半切去工作台", func(t *testing.T) {
		for _, steps := range []int{0, 1, 2, 3, 4, 6} {
			a, h, _, task := lockTestApp(t)
			a.startFocus(task)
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
			a.endFocus(focusUp)
			run(steps)
			a.fuseBossKey()
			run(10_000)
			fuseAsync = old
			if !strings.HasPrefix(a.hudText, "专注结束，休息 5 分钟") {
				t.Fatalf("第 %d 步：结束提示不能丢：%q", steps, a.hudText)
			}
			if a.fuse == nil || a.fuse.named != "上班" || !h.hiddenApps[43] || !h.hiddenApps[44] || a.flock != nil {
				t.Fatalf("第 %d 步：应在工作台上 %v 锁=%v", steps, h.hiddenApps, a.flock)
			}
			a.fuseBossKey()
			focusFreed(t, a, h)
		}
	})
	t.Run("切回到一半专注结束", func(t *testing.T) {
		for _, steps := range []int{0, 1, 2, 3, 4, 6} {
			a, h, _, task := lockTestApp(t)
			a.startFocus(task)
			a.fuseBossKey()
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
			a.fuseBossKey()
			run(steps)
			a.endFocus(focusUp)
			run(10_000)
			fuseAsync = old
			if a.boss != nil {
				t.Fatalf("第 %d 步：应已切回", steps)
			}
			focusFreed(t, a, h)
		}
	})
}

// 崩溃后重新启动：专注藏着的应用按账本显示回来，原本就藏着的不动。
func TestFocusHideRecover(t *testing.T) {
	a, h, _, _ := lockTestApp(t)
	h.setHidden(43, true)
	h.setHidden(44, true)
	if err := fuseWriteHides(fuseHidePath(), map[string][]*fuseHidden{fuseHideFocus: {
		{PID: 43, Bundle: bossClaude, Start: fuseProcStart(43)},
		{PID: 44, Bundle: bossChat, Start: fuseProcStart(44), WasHidden: true},
	}}); err != nil {
		t.Fatal(err)
	}
	a.hides = fuseHides{}
	called := false
	a.fuseHideRecover(func() { called = true })
	if !called || h.hiddenApps[43] || !h.hiddenApps[44] || fileThere(fuseHidePath()) {
		t.Fatal("应只显示我们藏的，并清掉账本", h.hiddenApps)
	}
}

// 专注中退出应用：藏着的都显示回来，磁盘上的上次融合仍是专注前那份。
func TestFocusLockQuit(t *testing.T) {
	a, h, _, task := lockTestApp(t)
	a.startFocus(task)
	a.fuseQuit()
	a.fuseHideQuit()
	if h.hiddenApps[43] || h.hiddenApps[44] || fileThere(fuseHidePath()) {
		t.Fatal("退出时应显示应用", h.hiddenApps)
	}
	if set := fuseReadSet(fuseSetPath()); len(set.Members) != 2 || set.Members[1].Bundle != bossClaude {
		t.Fatalf("上次融合不该变成心流组合：%+v", set.Members)
	}
}

// 设置 › 融合 › 专注自动锁社交：开关、选心流组合、编辑名单；专注中关掉马上放回，专注继续。
func TestFocusLockSettings(t *testing.T) {
	agentTestHome(t)
	a, h, _, task := lockTestApp(t)
	a.bark.loaded = true
	a.fuseAssignRole(fuseRoleFlow, "")
	a.patchSettings(func(s *store.Settings) { s.FocusHideSocial, s.SocialApps = false, []string{bossChat, bossClaude} })
	a.openSettingsState()
	dir := os.Getenv("TOSKR_SHOT_DIR")
	page := func(name string, width int) *ui.Tester {
		a.setJump = "融合"
		var set *ui.Tester
		for _, dark := range []bool{false, true} {
			set = ui.NewTester(a.settingsView, width, 1700)
			settled(set, dark)
			if dir != "" {
				save(t, filepath.Join(dir, name+map[bool]string{false: "-light", true: "-dark"}[dark]+".png"), set.Image())
			}
		}
		return set
	}
	set := page("set-focus-off", 1040)
	if set.HasText("开始专注时切到它，结束换回") || !set.HasText("专注时隐藏社交应用") {
		t.Fatal("关着时只有总开关", set.Texts())
	}
	a.patchSettings(func(s *store.Settings) { s.FocusHideSocial = true })
	set = page("set-focus-none", 1040)
	mustClick(t, set, "心流组合: 未指定")
	set.Frame()
	if err := set.ChooseMenuItem("上班"); err != nil {
		t.Fatal(err)
	}
	set.Frame()
	set.Frame()
	if ns := a.fuseRoleSet(fuseRoleFlow); ns == nil || ns.Name != "上班" || a.fuseRoleSet(fuseRoleWork) != ns {
		t.Fatal("同一份组合应能兼任工作组合和心流组合")
	}
	if issue := a.fuseRenameNamed("上班", "专心写"); issue != "" {
		t.Fatal(issue)
	}
	set = page("set-focus-on", 1040)
	if _, ok := set.Find("心流组合: 专心写"); !ok {
		t.Fatal("改名后还绑着", set.Texts())
	}
	page("set-focus-narrow", 560)
	langEN.Store(true)
	page("set-focus-en", 1040)
	page("set-focus-narrow-en", 560)
	langEN.Store(false)

	a.startFocus(task)
	if !h.hiddenApps[44] {
		t.Fatal("应锁上")
	}
	a.patchSettings(func(s *store.Settings) { s.FocusHideSocial = false })
	a.focusLockQuit()
	if a.focus == nil || a.flock != nil || h.hiddenApps[44] || strings.Contains(a.hudText, "专注") {
		t.Fatalf("应放回、专注继续、不弹结束气泡：%q", a.hudText)
	}
}

// 结束气泡在 264 宽里放得下。
func TestFocusEndBubbleShot(t *testing.T) {
	dir := os.Getenv("TOSKR_SHOT_DIR")
	if dir == "" {
		t.Skip("只在要截图时跑")
	}
	a, _, _, _ := lockTestApp(t)
	l := &focusLock{hid: 3}
	for _, en := range []bool{false, true} {
		langEN.Store(en)
		for i, c := range []struct {
			n     int
			vague []string
		}{{12, nil}, {0, []string{bossChat, bossClaude, bossCursor}}, {0, nil}} {
			a.hudKind, a.hudText, a.hudUndo = "ok", a.focusEndText(l, focusUp, c.n, c.vague), nil
			for _, dark := range []bool{false, true} {
				v := ui.NewTester(a.hudView, hudW, hudH)
				settled(v, dark)
				save(t, filepath.Join(dir, "hud-focus-"+itoa(i)+map[bool]string{false: "-zh", true: "-en"}[en]+map[bool]string{false: "-light", true: "-dark"}[dark]+".png"), v.Image())
			}
		}
	}
	langEN.Store(false)
}

// 专注那边藏到一半、放回到一半、切回到一半时换手：接手的工作台要重新藏好，在工作台上谁都不能露出来；切回后全部放回、账本清空。
// Claude 只在社交名单里，工作台自己的名单不管它。
func TestFocusHandOverMidway(t *testing.T) {
	setup := func(t *testing.T) (*app, *fakeFuseHost, store.Task) {
		a, h, _, task := lockTestApp(t)
		a.patchSettings(func(s *store.Settings) { s.PrivateApps = []string{bossChat} })
		return a, h, task
	}
	check := func(t *testing.T, a *app, h *fakeFuseHost) {
		t.Helper()
		if a.fuse == nil || a.fuse.named != "上班" || !h.hiddenApps[43] || !h.hiddenApps[44] || a.flock != nil {
			t.Fatalf("应在工作台上、都藏着：%v 锁=%v", h.hiddenApps, a.flock)
		}
		if es := fuseReadHides(fuseHidePath()); len(es[fuseHideBoss]) != 2 || es[fuseHideFocus] != nil || len(a.hides.doing) != 0 {
			t.Fatal("都应记在工作台名下", es, a.hides.doing)
		}
		a.fuseBossKey()
		focusFreed(t, a, h)
	}
	t.Run("专注还没藏好就切去工作台，专注随即结束", func(t *testing.T) {
		a, h, task := setup(t)
		h.hideStuck = map[int32]int{43: 1}
		run := hideMidway(t, func() {
			a.fuseBossKey()
			a.focusUnlockWith(a.flock, nil, func(string) {}, focusUp)
		})
		a.startFocus(task)
		run()
		check(t, a, h)
	})
	t.Run("专注正在放回时切去工作台", func(t *testing.T) {
		a, h, task := setup(t)
		a.startFocus(task)
		h.hideStuck = map[int32]int{44: 1} // Claude 已经放出来，Chat 还没
		run := hideMidway(t, func() {
			if h.hiddenApps[43] {
				t.Fatal("准备：Claude 应已放出来")
			}
			a.fuseBossKey()
		})
		a.endFocus(focusUp)
		run()
		check(t, a, h)
	})
	t.Run("工作台正在切回时又掉头", func(t *testing.T) {
		a, h, task := setup(t)
		a.startFocus(task)
		a.fuseBossKey()
		a.endFocus(focusUp) // Claude 转到工作台名下
		h.hideStuck = map[int32]int{44: 1}
		run := hideMidway(t, a.fuseBossKey)
		a.fuseBossKey()
		run()
		check(t, a, h)
	})
}
