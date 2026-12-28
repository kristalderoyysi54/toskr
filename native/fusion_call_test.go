package main

import (
	"errors"
	"slices"
	"strings"
	"testing"

	"github.com/egoist/mygo/ui"

	"github.com/toskr/native/internal/macos"
)

// callTestApp：同 chatTestApp，用户正看着 Claude，微信的窗口都收着。
func callTestApp(t *testing.T) *heirDesk {
	t.Helper()
	d := chatTestApp(t)
	d.fuseSwitch(d.f.slotOf(8))
	d.pass(20)
	d.h.wins[60].folded = true
	d.pass(150) // 收起有一阵了：换一扇出来也不会当成来接替它的，除非是点了图标打开的
	if d.f.cur.ID != 8 || !d.s.away || d.s.ID != 60 {
		t.Fatalf("前提：看着 Claude，微信那一格还在、窗口收着：当前 %d away=%v", d.f.cur.ID, d.s.away)
	}
	d.quiet()
	d.h.calls = nil
	return d
}

func (d *heirDesk) reopened() int {
	n := 0
	for _, c := range d.h.calls {
		if c == "reopen" {
			n++
		}
	}
	return n
}

// 微信的窗口都收着，点左栏图标：请微信重新打开，窗口出来就回到那一格、成为当前窗口（用户 2026-12-25）。
func TestFuseCallOpens(t *testing.T) {
	chat := heirWin(62, "文件传输助手", fuseMainFrame)
	for _, c := range []struct {
		name string
		open func(d *heirDesk)
		late int // 过几拍才拿出来
		want uint32
		say  string
	}{
		{"同一扇又露出来", func(d *heirDesk) { d.back(60, true) }, 0, 60, ""},
		{"另外开了一扇", func(d *heirDesk) { d.back(61, true) }, 0, 61, ""},
		{"没到最前面", func(d *heirDesk) { d.back(60, false) }, 0, 60, ""},
		{"另外开了一扇、没到最前面", func(d *heirDesk) { d.back(61, false) }, 0, 61, ""},
		{"过了 3 秒才出来", func(d *heirDesk) { d.back(60, true) }, 30, 60, "正在打开 WeChat…"},
		{"过了 3 秒另外开了一扇", func(d *heirDesk) { d.back(61, true) }, 30, 61, "正在打开 WeChat…"},
		{"一次露出两扇", func(d *heirDesk) { d.back(61, true); d.h.add(chat) }, 0, 61, ""},
	} {
		t.Run(c.name, func(t *testing.T) {
			d := callTestApp(t)
			if c.late == 0 {
				d.h.reopen = func(pid int32) error { c.open(d); return nil }
			}
			key := d.s.railID()
			d.fusePick(d.s)
			if c.late > 0 {
				d.pass(c.late)
				if d.f.cur.ID != 8 || d.f.cover || d.hudText != c.say {
					t.Fatalf("还没出来：舞台回到 Claude、撤掉盖板、说正在打开：当前 %d 盖板=%v %q", d.f.cur.ID, d.f.cover, d.hudText)
				}
				d.hudText = ""
				c.open(d)
			}
			if c.name == "一次露出两扇" { // 认不准的那一会儿会先问要不要加入
				d.pass(30)
				if d.s.ID != c.want || d.f.cur != d.s || d.h.wins[c.want].win.Frame != d.f.stage {
					t.Fatalf("应接上标题最像的那扇：%d 当前 %d", d.s.ID, d.f.cur.ID)
				}
				return
			}
			d.pass(30)
			d.settled(c.want)
			if d.f.cur != d.s || d.s.railID() != key || d.f.call != nil || d.reopened() != 1 {
				t.Fatalf("还是原来那一格，只请一次：同一格=%v 重新打开 %d 次 还在等=%v", d.f.cur == d.s, d.reopened(), d.f.call != nil)
			}
		})
	}
}

// 微信原来在横排里、主窗口被关掉收着：点图标打开以后，直接回到横排里原来的位置。横排收成了一页、正看着别的窗口时也一样。
func TestFuseCallIntoSplit(t *testing.T) {
	for _, paged := range []bool{false, true} {
		for _, front := range []bool{true, false} {
			d := seatTestApp(t, []uint32{60, 8}, []float64{.62, .38}, 60)
			if paged {
				d.fuseSwitch(d.f.slotOf(7))
				d.pass(20)
				if len(d.f.pages) != 1 {
					t.Fatal("前提：横排收成一页")
				}
			}
			d.h.wins[60].folded = true
			d.pass(3) // 还没来得及核实是不是应用自己收的
			d.h.reopen = func(int32) error { d.back(60, front); return nil }
			d.fusePick(d.s)
			d.pass(30)
			if d.reopened() != 1 {
				t.Fatalf("收成一页=%v：应请微信重新打开一次，得到 %d 次", paged, d.reopened())
			}
			d.row([]uint32{60, 8}, []float64{.62, .38}, 60)
		}
	}
}

// 出来的只有登录窗口、点之前登录窗口就露着、拿出来的是融合里它的另一扇：都不说打不开。
func TestFuseCallQuiet(t *testing.T) {
	login := func(d *heirDesk) { d.h.add(heirWin(12, "登录", fuseLoginFrame)); d.h.wins[12].fixed = true }
	for name, before := range map[string]bool{"出来的是登录窗口": false, "登录窗口本来就露着": true} {
		d := callTestApp(t)
		if before {
			login(d)
			d.pass(20)
			d.focusWin(8)
			d.pass(5)
		}
		d.h.reopen = func(int32) error {
			if before {
				d.focusWin(12)
			} else {
				login(d)
			}
			return nil
		}
		d.fusePick(d.s)
		d.pass(100)
		if d.hudText != "" || d.f.cover || d.f.cur.ID != 8 || d.f.call != nil || d.reopened() != 1 || d.h.Stack()[0].ID != 12 {
			t.Fatalf("%s：等用户登录，不出气泡，舞台回到 Claude：%q 盖板=%v 当前 %d", name, d.hudText, d.f.cover, d.f.cur.ID)
		}
		d.h.wins[12].folded = true // 登录完
		d.back(60, true)
		d.pass(30)
		d.settled(60)
	}

	d := chatTestApp(t)
	d.h.add(heirWin(61, "聊天", fuseMainFrame))
	d.fuseEnterTarget()
	d.pass(20)
	chat := d.f.cur
	d.fuseSwitch(d.f.slotOf(8))
	d.pass(20)
	d.h.wins[60].folded, d.h.wins[61].folded = true, true
	d.pass(40)
	d.quiet()
	d.h.reopen = func(int32) error { d.back(60, true); return nil }
	d.fusePick(chat)
	d.pass(100)
	if !slices.Equal(fuseIDs(d.f), []uint32{7, 8, 60, 61}) || !chat.away || d.f.cur != d.s || d.hudText != "" {
		t.Fatalf("微信拿出来的是主窗口：它成为当前窗口，两格都留着，不出气泡：%v 当前 %d %q", fuseIDs(d.f), d.f.cur.ID, d.hudText)
	}
}

// 微信一直没拿出窗口：一秒后说正在打开，五秒后说没能打开，舞台回到原来那扇。
func TestFuseCallFails(t *testing.T) {
	d := callTestApp(t)
	d.fusePick(d.s)
	if !d.f.cover || d.f.cur != d.s {
		t.Fatal("刚点：先选中那一格、盖上盖板")
	}
	d.pass(9)
	if d.hudText != "" {
		t.Fatalf("一秒以内不说话：%q", d.hudText)
	}
	d.pass(5)
	if d.hudText != "正在打开 WeChat…" || d.hudKind != "info" || d.f.cover || d.f.cur.ID != 8 {
		t.Fatalf("一秒后：%s %q 盖板=%v 当前 %d", d.hudKind, d.hudText, d.f.cover, d.f.cur.ID)
	}
	d.hudText = ""
	d.pass(30)
	if d.hudText != "" {
		t.Fatalf("说过一次就不再说：%q", d.hudText)
	}
	d.pass(10)
	if d.hudText != "没能打开 WeChat 的窗口" || d.hudKind != "warn" || d.f.call != nil {
		t.Fatalf("五秒后：%s %q", d.hudKind, d.hudText)
	}
	d.quiet()
	d.back(61, true) // 更晚才出来：照样认得是那一格的
	d.pass(30)
	d.settled(61)
}

// 等的时候用户去了别处：点了别的图标、切到了别的应用、换了桌面。不再说话，窗口出来也不抢。
func TestFuseCallMovesOn(t *testing.T) {
	d := callTestApp(t)
	d.fusePick(d.s)
	d.pass(5)
	d.fusePick(d.f.slotOf(7))
	d.pass(20)
	d.h.calls = nil
	d.back(60, false)
	d.pass(60)
	if d.hudText != "" || d.f.cur.ID != 7 || slices.Contains(d.h.calls, "raise") || d.s.away || d.h.wins[60].win.Frame != d.f.stage {
		t.Fatalf("点了别的：微信在后面归位，不抢：%q 当前 %d %v", d.hudText, d.f.cur.ID, d.h.calls)
	}

	d = callTestApp(t)
	front := &frontSys{front: macos.FrontApp{PID: 43}}
	d.sys = front
	d.h.reopen = func(int32) error { front.front.PID = 50; return nil }
	d.fusePick(d.s)
	d.pass(5)
	front.front.PID = 90 // 微信到了前台，还没拿出窗口，用户就去了 Safari
	d.pass(5)
	d.h.calls = nil
	d.back(60, false)
	d.pass(60)
	if d.hudText != "" || slices.Contains(d.h.calls, "raise") || d.f.call != nil {
		t.Fatalf("去了别的应用：不说话、不抢前台：%q %v", d.hudText, d.h.calls)
	}

	d = callTestApp(t)
	d.f.frameID = 900
	d.h.add(macos.Win{ID: 900, PID: 1})
	d.pass(5)
	d.fusePick(d.s)
	d.pass(2)
	d.h.wins[900].otherSpace = true
	d.pass(60)
	if d.hudText != "" || d.f.call != nil {
		t.Fatalf("换了桌面：不说话：%q", d.hudText)
	}
}

// 刚点完就截图、拖外框，那阵子没在看：隔了很久才回来，不补说打不开。
func TestFuseCallAfterShot(t *testing.T) {
	d := callTestApp(t)
	d.fusePick(d.s)
	d.f.shot = true
	d.pass(80)
	d.f.shot = false
	d.pass(30)
	if d.hudText != "" || d.f.call != nil || d.f.cover || d.f.cur.ID != 8 {
		t.Fatalf("不补说：%q 还在等=%v 盖板=%v 当前 %d", d.hudText, d.f.call != nil, d.f.cover, d.f.cur.ID)
	}
}

// 连点两次：各请一次，结果一样，只说一遍。
func TestFuseCallTwice(t *testing.T) {
	d := callTestApp(t)
	d.fusePick(d.s)
	d.pass(3)
	d.fusePick(d.s)
	d.pass(20)
	if d.reopened() != 2 || d.hudText != "正在打开 WeChat…" {
		t.Fatalf("重新打开 %d 次 %q", d.reopened(), d.hudText)
	}
	d.hudText = ""
	d.back(60, true)
	d.pass(30)
	d.settled(60)
}

// 请不动（同一应用开着两份、系统没答复）：照原来的做法，把应用叫到前面，没有窗口就说一声。
func TestFuseCallRefused(t *testing.T) {
	d := callTestApp(t)
	d.h.reopen = func(int32) error { return errors.New("开着 2 份") }
	d.fusePick(d.s)
	d.pass(20)
	if d.reopened() != 1 || !slices.Contains(d.h.calls, "raise") || d.f.call != nil || !strings.Contains(d.hudText, "没有开着的窗口") {
		t.Fatalf("应退回原来的做法：%v %q", d.h.calls, d.hudText)
	}
}

// 哪些入口替用户打开应用：左栏图标、⌘数字、总览里选。依次切换这类路过的只提示，不打开。
func TestFuseCallEntries(t *testing.T) {
	for name, c := range map[string]struct {
		do   func(d *heirDesk)
		want int
	}{
		"左栏图标": {func(d *heirDesk) {
			tt := ui.NewTester(d.fuseFrameView, 1472, 880)
			tt.Frame()
			if err := tt.Click("WeChat · 空闲"); err != nil {
				t.Fatal(err)
			}
			tt.Frame()
		}, 1},
		"⌘数字": {func(d *heirDesk) {
			d.fuseNumber(slices.IndexFunc(d.f.railItems(), func(it fuseRailItem) bool { return slices.Contains(it.slots, d.s) }))
		}, 1},
		"总览里选":  {func(d *heirDesk) { d.fuseToggleOverview(d.f); d.fuseOverviewPick(d.f, d.s) }, 1},
		"依次切换":  {func(d *heirDesk) { d.fuseSwitch(d.f.slotOf(8)); d.pass(5); d.fuseNextApp(); d.fuseNextApp() }, 0},
		"别处切过去": {func(d *heirDesk) { d.fuseSwitch(d.s) }, 0},
	} {
		d := callTestApp(t)
		c.do(d)
		if got := d.reopened(); got != c.want || d.f.byHand {
			t.Errorf("%s：请应用重新打开 %d 次，应为 %d；用完要清掉标记", name, got, c.want)
		}
	}
}

// 用快捷键依次切换，路过窗口都收着的那一格：跳过去，不停在它前面、不出气泡（用户 2026-12-25：连按都停在原处）。
// 问不清是不是收着的（应用没答复、开着台前调度）也叫不出来，一样跳过。窗口回来了就照常停。
func TestFuseStepPastFolded(t *testing.T) {
	for name, blind := range map[string]bool{"收着": false, "问不清": true} {
		t.Run(name, func(t *testing.T) {
			d := callTestApp(t) // 顺序 7、8、60，正看着 8
			d.h.foldBlind = blind
			for i, c := range []struct {
				step func()
				want uint32
			}{{d.fuseNextApp, 7}, {d.fuseNextApp, 8}, {d.fuseNextApp, 7}, {d.fusePrevApp, 8}, {d.fusePrevApp, 7}} {
				c.step()
				d.pass(30)
				if d.f.cur.ID != c.want || d.hudText != "" || d.reopened() != 0 {
					t.Fatalf("第 %d 次：应到 %d，得到 %d，气泡 %q，重新打开 %d 次", i+1, c.want, d.f.cur.ID, d.hudText, d.reopened())
				}
			}
			d.h.foldBlind = false
			d.back(60, false)
			d.pass(20)
			d.quiet()
			d.fusePrevApp() // 7 的上一个绕回 60
			d.pass(30)
			d.settled(60)
			if d.f.cur != d.s {
				t.Fatalf("窗口回来了照常停：当前 %d", d.f.cur.ID)
			}
		})
	}

	for name, c := range map[string]struct { // 还露着别的窗口，但都换不进那一格：一样跳过
		show func(d *heirDesk)
		want uint32
	}{
		"别的应用的窗口": {func(d *heirDesk) {
			d.h.add(macos.Win{ID: 62, PID: 77, App: "Safari", Bundle: "com.apple.Safari", Title: "新闻", Frame: fuseMainFrame})
		}, 7},
		"只有登录窗口": {func(d *heirDesk) { d.h.add(heirWin(62, "登录", fuseLoginFrame)) }, 7},
		"铺满整块屏幕": {func(d *heirDesk) {
			r := fuseDisplays()[0]
			d.h.add(heirWin(62, "视频", macos.Rect{X: float64(r.X), Y: float64(r.Y), W: float64(r.Width), H: float64(r.Height)}))
		}, 7},
		"那扇已经在融合里": {func(d *heirDesk) { d.h.add(heirWin(62, "聊天", fuseMainFrame)); d.fuseEnterTarget() }, 62},
	} {
		d := callTestApp(t)
		c.show(d)
		d.pass(20)
		d.focusWin(8)
		d.pass(20)
		d.quiet()
		d.fuseNextApp()
		d.pass(30)
		if d.f.cur.ID != c.want || d.hudText != "" || d.s.ID != 60 {
			t.Fatalf("%s：应跳过收着的那一格到 %d，得到 %d，那一格跟着 %d，气泡 %q", name, c.want, d.f.cur.ID, d.s.ID, d.hudText)
		}
	}

	d := callTestApp(t) // 主窗口收着、聊天窗口露着：照旧改跟聊天窗口
	d.h.add(heirWin(62, "文件传输助手", fuseMainFrame))
	d.focusWin(8)
	d.pass(20)
	d.quiet()
	d.fuseNextApp()
	d.pass(30)
	d.settled(62)
	if d.f.cur != d.s || d.reopened() != 0 {
		t.Fatalf("应停在微信那一格、改跟露着的聊天窗口：当前 %d", d.f.cur.ID)
	}

	d = callTestApp(t) // 别的都看不到：只提示
	for _, s := range d.f.slots {
		if s.ID == 7 {
			d.h.wins[7].otherSpace = true
		}
	}
	d.pass(20)
	d.quiet()
	d.fuseNextApp()
	d.pass(30)
	if d.f.cur.ID != 8 || d.hudText != "其他窗口现在都看不到，点左栏图标可以叫回" {
		t.Fatalf("都看不到时只提示：当前 %d %q", d.f.cur.ID, d.hudText)
	}
	if !d.f.stepsTo(&fuseSlot{own: &fuseOwn{}, away: true}) {
		t.Fatal("自己的笔记窗没有别的应用来收它：照旧停")
	}
}
