package main

import (
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/egoist/mygo"

	"github.com/toskr/native/internal/macos"
)

var (
	fuseLoginFrame = macos.Rect{X: 600, Y: 300, W: 280, H: 380}
	fuseMainFrame  = macos.Rect{X: 300, Y: 120, W: 1000, H: 700}
)

// heirDesk：融合里有 7 Cursor、8 Claude 和微信的登录窗口 12（大小固定）。登录窗口是当前窗口，外框被它压小了。
type heirDesk struct {
	*app
	t     *testing.T
	h     *fakeFuseHost
	now   *time.Time
	f     *fusion
	s     *fuseSlot      // 微信那一格
	frame mygo.Rectangle // 压小之前的外框
}

func heirWin(id uint32, title string, fr macos.Rect) macos.Win {
	return macos.Win{ID: id, PID: 50, App: "WeChat", Bundle: "com.example.wechat", Title: title, Frame: fr}
}

func heirTestApp(t *testing.T) *heirDesk {
	t.Helper()
	a, _, h, now := fuseTestApp(t)
	d := &heirDesk{app: a, t: t, h: h, now: now}
	a.fuseEnterTarget()
	fuseAddWin(a, h, 8, 43, "Claude", fuseWinB)
	a.fuseEnterTarget()
	d.f = a.fuse
	d.pass(20)
	d.frame = d.f.frame
	h.add(heirWin(12, "登录", fuseLoginFrame))
	h.wins[12].fixed = true
	a.target = macos.FrontApp{PID: 50, BundleID: "com.example.wechat", Name: "WeChat"}
	a.fuseEnterTarget()
	d.s = d.f.cur
	d.pass(20)
	if d.s.ID != 12 || d.f.frame == d.frame || d.h.wins[7].win.Frame != d.f.stage {
		t.Fatalf("前提：登录窗口是当前窗口，外框缩到它那么大：%d %+v", d.s.ID, d.f.frame)
	}
	return d
}

// pass：过 n 拍，一拍 0.1 秒。
func (d *heirDesk) pass(n int) {
	for range n {
		*d.now = d.now.Add(100 * time.Millisecond)
		d.fuseTick()
	}
}

// login：登录窗口收起，主窗口 id 露出来，在最前面。
func (d *heirDesk) login(id uint32) {
	d.h.wins[12].folded = true
	d.h.add(heirWin(id, "微信", fuseMainFrame))
}

// strand：主窗口 60 早就开着，过了很久登录窗口才收起——没跟上，那一格还记着收起的登录窗口。
func (d *heirDesk) strand() {
	d.h.add(heirWin(60, "微信", fuseMainFrame))
	d.pass(150)
	d.h.wins[12].folded = true
	d.pass(30)
	if d.s.ID != 12 || !d.s.away || d.f.cur == d.s {
		d.t.Fatalf("前提：那一格还记着登录窗口：%d away=%v 当前 %d", d.s.ID, d.s.away, d.f.cur.ID)
	}
	d.hudText, d.hudAct, d.hudActLabel = "", nil, ""
}

// settled：微信那一格是窗口 id，它在舞台上、是当前窗口；外框回到压小之前的大小，别的窗口跟着。
func (d *heirDesk) settled(id uint32) {
	d.t.Helper()
	if d.fuse != d.f || !slices.Equal(fuseIDs(d.f), []uint32{7, 8, id}) || d.f.cur.ID != id || d.f.cur.away {
		d.t.Fatalf("那一格应改跟窗口 %d、成为当前窗口：%v 当前 %d away=%v", id, fuseIDs(d.f), d.f.cur.ID, d.f.cur.away)
	}
	if d.f.frame != d.frame {
		d.t.Fatalf("外框应回到被登录窗口压小之前的大小：%+v，原来 %+v", d.f.frame, d.frame)
	}
	for _, x := range []uint32{7, 8, id} {
		if d.h.wins[x].win.Frame != d.f.stage {
			d.t.Fatalf("窗口 %d 应在舞台上：%+v 舞台 %+v", x, d.h.wins[x].win.Frame, d.f.stage)
		}
	}
	if d.hudText != "" || d.hudActLabel != "" {
		d.t.Fatalf("不用再出气泡：%q %q", d.hudText, d.hudActLabel)
	}
}

// 微信重新登录：应用收起登录窗口、露出主窗口（用户 2026-12-25）。那一格改跟主窗口，左栏图标不重新进场；
// 退出融合时主窗口回它自己的位置，不按登录窗口的大小摆。主窗口可能是新建的，也可能是以前那扇又露出来（窗口号比见过的小）。
func TestFuseHeirLogin(t *testing.T) {
	for name, id := range map[string]uint32{"新建的主窗口": 60, "以前的主窗口": 3} {
		t.Run(name, func(t *testing.T) {
			d := heirTestApp(t)
			d.hudText = ""
			key := d.s.railID()
			d.login(id)
			d.pass(30)
			d.settled(id)
			if d.f.cur != d.s || d.s.railID() != key || d.s.Title != "微信" {
				t.Fatalf("还是原来那一格，图标不重新进场：%v %q", d.s.railID() == key, d.s.Title)
			}
			if got := fuseListed(t); !slices.Contains(got, id) {
				t.Fatalf("恢复清单应记着主窗口：%v", got)
			}
			d.fuseExit("测试")
			if got := d.h.wins[id].win.Frame; got != fuseMainFrame {
				t.Fatalf("退出后主窗口应回它自己的位置：%+v", got)
			}
			if d.fuseWaitNote() != "" || d.h.wins[12].win.Frame == fuseLoginFrame {
				t.Fatalf("前提：登录窗口收着，还停在舞台那里：%q %+v", d.fuseWaitNote(), d.h.wins[12].win.Frame)
			}
			d.hudText = ""
			d.h.wins[12].folded = false // 又退出登录：登录窗口再出来，回它进融合前的位置
			d.pass(60)
			if got := d.h.wins[12].win.Frame; got != fuseLoginFrame || len(d.fuseOwed) != 0 || d.hudText != "" {
				t.Fatalf("登录窗口应回它自己的位置、不出气泡：%+v 还欠 %d 扇 %q", got, len(d.fuseOwed), d.hudText)
			}
		})
	}
}

// 主窗口本来就在融合里，退出登录时收着；登录窗口也被加了进来。登录完主窗口回来，登录窗口那一格并掉。
func TestFuseHeirMerge(t *testing.T) {
	d := heirTestApp(t)
	d.login(60)
	d.pass(30)
	d.h.wins[60].folded, d.h.wins[12].folded = true, false
	d.pass(150)
	d.target = macos.FrontApp{PID: 50, BundleID: "com.example.wechat", Name: "WeChat"}
	d.fuseEnterTarget()
	d.pass(20)
	if !slices.Equal(fuseIDs(d.f), []uint32{7, 8, 60, 12}) || d.f.cur.ID != 12 {
		t.Fatalf("前提：主窗口收着、登录窗口另占一格：%v 当前 %d", fuseIDs(d.f), d.f.cur.ID)
	}
	d.h.wins[60].folded, d.h.wins[12].folded = false, true
	d.focusWin(60)
	d.pass(30)
	d.hudText = ""
	d.settled(60)
	d.h.wins[60].folded, d.h.wins[12].folded = true, false // 又退出登录：并掉的登录窗口回它自己的位置
	d.pass(60)
	if got := d.h.wins[12].win.Frame; got != fuseLoginFrame {
		t.Fatalf("登录窗口应回它自己的位置：%+v", got)
	}
}

func (d *heirDesk) focusWin(id uint32) {
	d.h.order = append([]uint32{id}, slices.DeleteFunc(d.h.order, func(v uint32) bool { return v == id })...)
}

// 主窗口先出来，过一秒登录窗口才收：已经弹出的「加入融合」收掉。隐身模式不弹气泡，照样跟过去。
func TestFuseHeirLateFold(t *testing.T) {
	d := heirTestApp(t)
	d.h.add(heirWin(60, "微信", fuseMainFrame))
	d.pass(10)
	if d.hudActLabel != "加入融合" {
		t.Fatalf("前提：登录窗口还在，先按开了新窗口提示：%q", d.hudText)
	}
	d.h.wins[12].folded = true
	d.pass(30)
	if d.hudActLabel != "" {
		t.Fatalf("已经跟过去了，气泡应收掉：%q %q", d.hudText, d.hudActLabel)
	}
	d.hudText = ""
	d.settled(60)

	d = heirTestApp(t)
	st := d.store.Settings()
	st.Stealth = true
	_ = d.store.SetSettings(st)
	d.hudText = ""
	d.login(60)
	d.pass(30)
	d.settled(60)
}

// 用户自己改过外框大小：跟到主窗口时用改过的大小，不退回登录前的。
func TestFuseHeirKeepsResized(t *testing.T) {
	d := heirTestApp(t)
	d.strand()
	fuseTileWant := fuseTileRect(d.f.frameWork(), fuseTileCenter)
	d.fuseTileFrame(fuseTileCenter)
	d.pass(20)
	if d.f.frame != fuseTileWant {
		t.Fatalf("前提：外框铺到居中：%+v", d.f.frame)
	}
	d.fuseSwitch(d.s)
	d.pass(20)
	if d.s.ID != 60 || d.f.frame != fuseTileWant || d.h.wins[60].win.Frame != d.f.stage {
		t.Fatalf("应留在用户改过的大小：窗口 %d 外框 %+v", d.s.ID, d.f.frame)
	}
}

// 不该跟的：不是同一时刻换的、一直露着的、收起的原因不是应用自己收的、认不准是哪扇的，那一格都不动。
func TestFuseHeirRefuses(t *testing.T) {
	fold := func(d *heirDesk) { d.h.wins[12].folded = true }
	open := func(d *heirDesk, id uint32) { d.h.add(heirWin(id, "微信", fuseMainFrame)) }
	for name, do := range map[string]func(d *heirDesk){
		"收起很久以后才开的":        func(d *heirDesk) { fold(d); d.pass(120); open(d, 60) },
		"一直露着的聊天窗口":        func(d *heirDesk) { open(d, 60); d.pass(120); fold(d) },
		"只是最小化":            func(d *heirDesk) { d.h.wins[12].hidden = true; open(d, 60) },
		"在别的桌面":            func(d *heirDesk) { d.h.wins[12].otherSpace = true; open(d, 60) },
		"同时露出两扇":           func(d *heirDesk) { fold(d); open(d, 60); open(d, 61) },
		"登录窗口还露着、只是闪过一扇小窗": func(d *heirDesk) { open(d, 59); d.pass(4); delete(d.h.wins, 59); open(d, 60) },
		"一闪而过":             func(d *heirDesk) { fold(d); open(d, 60); d.pass(2); delete(d.h.wins, 60) },
		"小面板": func(d *heirDesk) {
			fold(d)
			d.h.add(heirWin(60, "通知", macos.Rect{X: 900, Y: 60, W: 300, H: 120}))
		},
		"别的应用开的": func(d *heirDesk) {
			fold(d)
			d.h.add(macos.Win{ID: 60, PID: 77, App: "Safari", Bundle: "com.apple.Safari", Title: "网页", Frame: fuseMainFrame})
		},
	} {
		t.Run(name, func(t *testing.T) {
			d := heirTestApp(t)
			do(d)
			d.pass(60)
			if got := fuseIDs(d.f); !slices.Equal(got, []uint32{7, 8, 12}) || d.s.ID != 12 {
				t.Fatalf("那一格不该换窗口：%v", got)
			}
			if w := d.h.wins[60]; w != nil && w.win.PID == 50 && w.win.Frame != fuseMainFrame && w.win.Frame.W != 300 {
				t.Fatalf("不该挪它：%+v", w.win.Frame)
			}
			if asks := name == "只是最小化" || strings.HasPrefix(name, "登录窗口还露着"); asks && d.hudActLabel != "加入融合" {
				t.Fatalf("不是来接替的新窗口，照常问要不要加入：%q", d.hudText)
			}
		})
	}
}

// 退出登录时主窗口销毁了，那一格跟着没了；登录窗口没加进融合。登录完，新的主窗口直接回到原来的位置和分类。
// 中间没有隔着登录窗口、只是关掉一扇又开了一扇的，照旧先问；附属窗口跟主窗口一起没的，不算隔着。
func TestFuseHeirRelogin(t *testing.T) {
	for _, between := range []string{"登录窗口", "没有", "附属窗口一起没的"} {
		login := between == "登录窗口"
		a, _, h, now := fuseTestApp(t)
		a.fuseEnterTarget()
		h.add(heirWin(60, "微信", fuseMainFrame))
		a.target = macos.FrontApp{PID: 50, BundleID: "com.example.wechat", Name: "WeChat"}
		a.fuseEnterTarget()
		a.fuse.cur.group = "聊天"
		if between == "附属窗口一起没的" {
			h.add(heirWin(5, "", macos.Rect{X: 400, Y: 200, W: 600, H: 90}))
			h.order = append(h.order[1:], 5)
		}
		fuseAddWin(a, h, 8, 43, "Claude", fuseWinB)
		a.fuseEnterTarget()
		d := &heirDesk{app: a, t: t, h: h, now: now, f: a.fuse}
		d.pass(20)
		h.quitting = map[int32]string{50: "com.example.wechat"} // 没有窗口的那一会儿进程也还在
		delete(h.wins, 60)
		delete(h.wins, 5)
		if login {
			h.add(heirWin(12, "登录", fuseLoginFrame))
		}
		d.pass(40)
		if !slices.Equal(fuseIDs(d.f), []uint32{7, 8}) || len(d.f.missing) != 1 {
			t.Fatalf("前提：微信记成暂时不在：%v %d", fuseIDs(d.f), len(d.f.missing))
		}
		d.hudText, d.hudAct, d.hudActLabel = "", nil, ""
		if login {
			h.wins[12].folded = true
		}
		h.add(heirWin(61, "微信", fuseMainFrame))
		d.pass(30)
		if !login {
			if !slices.Equal(fuseIDs(d.f), []uint32{7, 8}) || d.hudActLabel != "放回融合" {
				t.Fatalf("只是关了又开：应先问：%v %q", fuseIDs(d.f), d.hudActLabel)
			}
			continue
		}
		if !slices.Equal(fuseIDs(d.f), []uint32{7, 61, 8}) || d.f.cur.ID != 61 || d.f.cur.group != "聊天" || len(d.f.missing) != 0 || d.hudActLabel != "" {
			t.Fatalf("应直接回到原来那一格：%v 当前 %d 分类 %q 气泡 %q", fuseIDs(d.f), d.f.cur.ID, d.f.cur.group, d.hudText)
		}
		if h.wins[61].win.Frame != d.f.stage {
			t.Fatalf("应在舞台上：%+v", h.wins[61].win.Frame)
		}
	}
}

// 没跟上的那一格：点左栏图标，改跟微信现在露着的窗口。一扇都没露着就把应用叫到前面：它自己开了一扇就跟那扇，
// 没开就说没有窗口（原来说「请先退出全屏」）。
func TestFuseHeirByClick(t *testing.T) {
	d := heirTestApp(t)
	d.strand()
	d.fuseGiving = true // 后台正在放回别的窗口：说一声，不能点了没反应
	d.fuseSwitch(d.s)
	if d.s.ID != 12 || !strings.Contains(d.hudText, "稍后再试") || d.f.cover || d.f.want != nil {
		t.Fatalf("应说稍后再试、撤掉盖板：窗口 %d 气泡 %q 盖板=%v", d.s.ID, d.hudText, d.f.cover)
	}
	d.fuseGiving, d.hudText = false, ""
	d.fuseSwitch(d.s)
	d.pass(20)
	d.settled(60)

	for _, opens := range []bool{true, false} {
		d = heirTestApp(t)
		d.h.wins[12].folded = true
		d.pass(150)
		d.hudText, d.h.calls = "", nil
		fuseSleep = func(w time.Duration) {
			if opens && w == fuseOpenWait {
				d.h.add(heirWin(60, "微信", fuseMainFrame))
			}
		}
		d.fuseSwitch(d.s)
		if !slices.Contains(d.h.calls, "raise") {
			t.Fatal("应把应用叫到前面")
		}
		if opens {
			d.pass(20)
			d.settled(60)
			continue
		}
		if d.s.ID != 12 || !strings.Contains(d.hudText, "没有开着的窗口") || d.f.cover || d.f.want != nil {
			t.Fatalf("应说没有窗口、撤掉盖板：窗口 %d 气泡 %q 盖板=%v", d.s.ID, d.hudText, d.f.cover)
		}
	}
}

// 会议应用：开会时收起主界面、换出会议窗口，散会后主界面再露出来。那一格先跟会议窗口、再退回主界面，哪种先后都一样。
// 原位一直是主界面自己的，途中也不先被放回原位；会议窗口大小固定、把外框压小了的，散会后撑回来。
func TestFuseHeirGoesBack(t *testing.T) {
	show := func(d *heirDesk) {
		d.h.wins[60].folded = false
		d.focusWin(60)
		for range 30 {
			d.fuseDeskCheck = time.Time{} // 哪一拍都可能轮到检查待归位
			d.pass(1)
			if m := d.h.wins[70]; (m == nil || m.folded) && d.h.wins[60].win.Frame == fuseMainFrame {
				d.t.Fatal("主界面被放回了原位，应直接回舞台")
			}
		}
	}
	for name, after := range map[string]func(d *heirDesk){
		"会议窗口关掉、主界面当场回来": func(d *heirDesk) { delete(d.h.wins, 70); show(d) },
		"会议窗口收起、主界面当场回来": func(d *heirDesk) { d.h.wins[70].folded = true; show(d) },
		"会议窗口收起、很久以后才回来": func(d *heirDesk) { d.h.wins[70].folded = true; d.pass(200); show(d) },
		"会议窗口关掉、过一会儿才回来": func(d *heirDesk) {
			delete(d.h.wins, 70)
			d.pass(20)
			if d.s.ID != 60 || !d.s.away || d.f.cur == d.s || d.f.frame != d.frame || d.h.wins[8].win.Frame != d.f.stage {
				d.t.Fatalf("先退回主界面等着，外框撑回来：%d away=%v 当前 %d 外框 %+v", d.s.ID, d.s.away, d.f.cur.ID, d.f.frame)
			}
			show(d)
		},
		"后台正在放回窗口，放完才退回": func(d *heirDesk) {
			d.fuseGiving = true
			delete(d.h.wins, 70)
			d.h.wins[60].folded = false
			d.focusWin(60)
			d.pass(10)
			if d.s.ID != 70 {
				d.t.Fatalf("放回途中不能抢着挪：%d", d.s.ID)
			}
			d.fuseGiving = false
			d.pass(30)
		},
		"主界面先露出来、过一阵才关会议窗口": func(d *heirDesk) {
			show(d)
			d.pass(30)
			if d.s.ID != 70 || d.h.wins[60].win.Frame != fuseMainFrame {
				d.t.Fatalf("会议窗口还开着：那一格不动，主界面回它的原位：%d %+v", d.s.ID, d.h.wins[60].win.Frame)
			}
			delete(d.h.wins, 70)
			d.pass(30)
		},
	} {
		for _, fixed := range []bool{true, false} {
			t.Run(name+map[bool]string{true: "（固定大小）"}[fixed], func(t *testing.T) {
				d := heirTestApp(t)
				d.login(60)
				d.pass(30)
				d.h.wins[60].folded = true
				d.h.add(heirWin(70, "会议", macos.Rect{X: 500, Y: 200, W: 420, H: 300}))
				d.h.wins[70].fixed = fixed
				d.pass(30)
				if d.s.ID != 70 || d.f.cur != d.s || (d.f.frame == d.frame) == fixed {
					t.Fatalf("前提：那一格跟到了会议窗口，大小固定的把外框压小：%d %+v", d.s.ID, d.f.frame)
				}
				d.hudText = ""
				after(d)
				d.settled(60)
				if d.s.Origin != fuseMainFrame {
					t.Fatalf("原位应一直是主界面自己的：%+v", d.s.Origin)
				}
			})
		}
	}
}

// 那一格是从预览列表换进来的（fuseSwapBack），又被应用收起、换成第三扇。第三扇关了：收起的那扇已经露着就退回它，
// 没露着就换回预览里顶替的那扇，两扇都没露着才等收起的那扇。为第三扇压小过的外框都撑回来。
func TestFuseHeirAfterPreview(t *testing.T) {
	for name, c := range map[string]struct {
		shown, main bool // 收起的那扇又露出来了；预览里顶替的那扇还开着
		want        uint32
	}{
		"收起的那扇露着": {true, true, 61},
		"只有顶替的露着": {false, true, 60},
		"都没露着":    {false, false, 61},
	} {
		t.Run(name, func(t *testing.T) {
			d := heirTestApp(t)
			d.login(60)
			d.pass(30)
			d.settled(60)
			d.pass(50) // 主窗口露出来有一阵了，不会被当成来接替的
			chat := heirWin(61, "聊天", fuseMainFrame)
			d.h.add(chat)
			d.f.preview = &fusePreview{slot: d.s}
			d.fuseChoosePreview(d.f, d.f.preview, fusePreviewRow{Win: chat})
			d.pass(20)
			s := d.f.cur
			d.h.wins[61].folded = true
			d.h.add(heirWin(70, "会议", macos.Rect{X: 500, Y: 200, W: 420, H: 300}))
			d.h.wins[70].fixed = true
			d.pass(30)
			if d.f.cur != s || s.ID != 70 || s.prior.ID != 61 || s.swapped.ID != 60 || d.f.frame == d.frame {
				t.Fatalf("前提：换进来的那一格跟到了第三扇，外框被它压小：%d ← %d ← %d %+v", s.ID, s.prior.ID, s.swapped.ID, d.f.frame)
			}
			d.hudText, d.hudAct, d.hudActLabel = "", nil, ""
			delete(d.h.wins, 70)
			d.h.wins[61].folded = !c.shown
			if !c.main {
				delete(d.h.wins, 60)
			}
			d.pass(30)
			if c.shown || c.main {
				d.settled(c.want)
				return
			}
			if !slices.Equal(fuseIDs(d.f), []uint32{7, 8, c.want}) || !d.f.slots[2].away || d.f.frame != d.frame {
				t.Fatalf("应等着收起的那扇，外框撑回来：%v %+v", fuseIDs(d.f), d.f.frame)
			}
		})
	}
}

// 没认出来的标签页（两扇窗口的标题一样时核对不上）看着和收起来的一样：那一格照样来回跟着露着的那页，窗口不离开舞台、原位不变。
// 移出以后切了标签页再撤销，放回露着的那页。
func TestFuseHeirBlindTab(t *testing.T) {
	a, _, h, now := fuseTestApp(t)
	fuseAddWin(a, h, 8, 43, "Claude", fuseWinB)
	a.fuseEnterTarget()
	a.target = macos.FrontApp{PID: 42, BundleID: "com.example.cursor", Name: "Cursor"}
	a.fuseEnterTarget()
	d := &heirDesk{app: a, t: t, h: h, now: now, f: a.fuse, s: a.fuse.cur}
	d.pass(20)
	h.tabBlind = true
	for _, v := range [][2]uint32{{7, 9}, {9, 7}, {7, 9}} {
		h.showTab(v[0], v[1])
		for range 30 {
			d.pass(1)
			if h.wins[v[1]].win.Frame != d.f.stage {
				t.Fatalf("切到 %d：被挪离了舞台 %+v", v[1], h.wins[v[1]].win.Frame)
			}
		}
		if d.s.ID != v[1] || d.f.cur != d.s || d.s.away || d.s.Origin != fuseTestOrigin || d.hudText != "" {
			t.Fatalf("切到 %d：那一格是 %d，原位 %+v 气泡 %q", v[1], d.s.ID, d.s.Origin, d.hudText)
		}
	}

	h.tabBlind = false
	a.fuseDetachByUser(d.s)
	d.pass(5)
	h.showTab(9, 7)
	undo := a.hudUndo
	undo()
	d.pass(20)
	if !slices.Equal(fuseIDs(d.f), []uint32{8, 7}) || d.f.cur.Origin != fuseTestOrigin || h.wins[7].win.Frame != d.f.stage {
		t.Fatalf("应放回露着的那页：%v 原位 %+v 气泡 %q", fuseIDs(d.f), d.f.cur.Origin, a.hudText)
	}
}

// 移出已经被微信收起的那一格再撤销：原来拿旧窗口号去摆，提示「这个应用暂时没有响应」（用户 2026-12-25 的日志）。
// 应把微信现在的主窗口放回原来那一格；没有可放的就说窗口已经关闭。
func TestFuseHeirUndoDetach(t *testing.T) {
	d := heirTestApp(t)
	d.strand()
	d.fuseSwitchBack()
	d.fuseDetachByUser(d.s)
	if d.fuse.has(12) || d.hudUndo == nil {
		t.Fatal("前提：移出了，气泡带撤销")
	}
	undo := d.hudUndo
	d.hudText = ""
	undo()
	d.pass(20)
	if !slices.Equal(fuseIDs(d.f), []uint32{7, 8, 60}) || d.f.cur.ID != 60 || d.h.wins[60].win.Frame != d.f.stage || strings.Contains(d.hudText, "没有响应") {
		t.Fatalf("应放回主窗口：%v 当前 %d 气泡 %q", fuseIDs(d.f), d.f.cur.ID, d.hudText)
	}
	if d.f.cur.Origin != fuseMainFrame {
		t.Fatalf("原位应是主窗口自己的：%+v", d.f.cur.Origin)
	}

	for _, closed := range []bool{false, true} {
		d = heirTestApp(t)
		d.h.wins[12].folded = true
		d.pass(30)
		d.fuseDetachByUser(d.s)
		if closed {
			delete(d.h.wins, 12)
		}
		undo = d.hudUndo
		undo()
		d.pass(20)
		if !slices.Equal(fuseIDs(d.f), []uint32{7, 8}) || !strings.Contains(d.hudText, "已经关闭") {
			t.Fatalf("没有可放的（销毁了=%v）：%v %q", closed, fuseIDs(d.f), d.hudText)
		}
	}
}

// 移出以后用户自己关掉的，撤销时不拿这个应用别的窗口顶；窗口还开着、在别的桌面，也不说成应用没有响应。
func TestFuseHeirUndoClosed(t *testing.T) {
	for _, c := range []struct {
		do   func(w *fakeWin)
		want string
	}{
		{func(w *fakeWin) { w.folded = true }, "已经关闭"},
		{func(w *fakeWin) { w.otherSpace, w.gone = true, true }, "不在当前桌面"},
	} {
		d := heirTestApp(t)
		d.h.add(heirWin(60, "微信", fuseMainFrame))
		d.pass(150)
		d.fuseDetachByUser(d.s)
		d.pass(5)
		c.do(d.h.wins[12])
		undo := d.hudUndo
		undo()
		d.pass(20)
		if !slices.Equal(fuseIDs(d.f), []uint32{7, 8}) || !strings.Contains(d.hudText, c.want) {
			t.Fatalf("应提示「%s」：%v %q", c.want, fuseIDs(d.f), d.hudText)
		}
	}
}

// fuseSwitchBack：先点别的，微信不是当前窗口。
func (d *heirDesk) fuseSwitchBack() {
	d.fuseSwitch(d.f.slots[0])
	d.pass(10)
}

// 退出融合时那一格的窗口收着：不说「等切到那个桌面再放回」；撤销后那一格接上主窗口。
func TestFuseHeirExitUndo(t *testing.T) {
	d := heirTestApp(t)
	d.strand()
	d.fuseExitByUser("测试")
	if d.fuse != nil || d.hudUndo == nil || d.hudSub != "" || d.fuseWaitNote() != "" {
		t.Fatalf("收起的窗口切哪个桌面都等不到：%q %q", d.hudText, d.hudSub)
	}
	undo := d.hudUndo
	undo()
	d.pass(20)
	if d.fuse == nil || !slices.Equal(fuseIDs(d.fuse), []uint32{7, 8, 60}) || len(d.fuse.missing) != 0 {
		t.Fatalf("撤销后应接上主窗口：%v", d.fuse != nil && true)
	}
}

// 登录窗口收成了小窗：登录完小窗收掉，融合里那一格接着跟主窗口。
func TestFuseHeirFromMini(t *testing.T) {
	d, f := miniFusedDesk(t, 0, nil, 0)
	pass := func(n int) {
		for range n {
			*d.now = d.now.Add(100 * time.Millisecond)
			d.miniTick()
			d.fuseTick()
		}
	}
	pass(20)
	d.open(7)
	d.focus(8)
	pass(20)
	d.h.wins[7].folded = true
	d.h.add(macos.Win{ID: 70, PID: 42, App: "Cursor", Bundle: "com.example.cursor", Title: "主窗口", Frame: fuseMainFrame})
	d.focus(70)
	pass(60)
	if d.mini != nil || !slices.Equal(fuseIDs(f), []uint32{70, 8, 9}) || d.win(70) != f.stage {
		t.Fatalf("小窗应收掉、那一格改跟主窗口：小窗=%v %v 主窗口 %+v", d.mini != nil, fuseIDs(f), d.win(70))
	}
}
