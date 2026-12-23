package main

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/egoist/mygo"
	"github.com/egoist/mygo/ui"

	"github.com/toskr/native/internal/macos"
	"github.com/toskr/native/internal/store"
)

type offworkTest struct {
	*app
	t            *testing.T
	h            *fakeFuseHost
	spine, frame *ui.Tester
	now          *time.Time // 应用的钟
	tick         *time.Time // fuseNow
}

// offworkApp：融合开着（Cursor 和 Claude 等几扇窗），2026-12-22 周二 17:06，倒计时打开。指针停在侧脊那一格上。
func offworkApp(t *testing.T) *offworkTest {
	t.Helper()
	a, h := sceneTestApp(t)
	sceneColors(a)
	d := &offworkTest{app: a, t: t, h: h}
	now, tick := day(2026, 12, 22, 17, 6), fuseNow()
	d.now, d.tick = &now, &tick
	a.clock = func() time.Time { return *d.now }
	oldCursor, oldNow, oldDown, oldWatched := fuseCursor, fuseNow, fuseMouseDown, shadeWatched
	t.Cleanup(func() { fuseCursor, fuseNow, fuseMouseDown, shadeWatched = oldCursor, oldNow, oldDown, oldWatched })
	fuseNow = func() time.Time { return *d.tick }
	fuseMouseDown = func() bool { return false }
	shadeWatched = func() bool { return false }
	a.patchSettings(func(s *store.Settings) { s.WorkOn = true })
	f := a.fuse
	d.spine = ui.NewTester(a.panelView, fuseSpineW, f.frame.Height-2*fusePad)
	d.frame = ui.NewTester(a.fuseFrameView, f.frame.Width, f.frame.Height)
	settled(d.spine, false)
	if f.offworkAt.half == 0 {
		t.Fatal("侧脊应多出「下班」格", d.spine.Texts())
	}
	d.cell()
	return d
}

// cell：指针放到「下班」格上；away 放到舞台中间。
func (d *offworkTest) cell() {
	f := d.fuse
	slot := fuseSpineSlot(f.frame.Width, f.frame.Height)
	scenePopPoint(f, slot.X+slot.Width/2, slot.Y+f.offworkAt.y)
}

// hover：在侧脊里把指针移到 label 上，等提示出来。
func (d *offworkTest) hover(label string) {
	d.t.Helper()
	r, ok := d.spine.Find(label)
	if !ok {
		d.t.Fatalf("侧脊没有 %q：%v", label, d.spine.Texts())
	}
	d.spine.Move(r.X+r.W/2, r.Y+r.H/2)
	settled(d.spine, false)
}

func (d *offworkTest) away() { scenePopPoint(d.fuse, 120, 60) }

// ai：给窗口 id 安一个会话。since 为零 = 不知道从什么时候开始。
func (d *offworkTest) ai(id uint32, key string, st fuseState, ago time.Duration) {
	f := d.fuse
	for _, s := range f.slots {
		if s.ID != id {
			continue
		}
		x := &fuseSess{agent: "claude", pid: int32(9000 + id), state: st, window: id, bound: true, at: *d.tick}
		if ago > 0 {
			x.began, x.asked = d.tick.Add(-ago), d.tick.Add(-ago)
		}
		if f.agents.sess == nil {
			f.agents.sess = map[string]*fuseSess{}
		}
		if f.agents.owner == nil {
			f.agents.owner = map[int32]int32{}
		}
		f.agents.sess[key], f.agents.owner[x.pid] = x, s.PID
		return
	}
	d.t.Fatal("没有窗口", id)
}

func (d *offworkTest) shown(want bool, why string) mygo.Rectangle {
	d.t.Helper()
	settled(d.frame, false)
	f := d.fuse
	if f.offwork.shown() != want {
		d.t.Fatalf("%s：收工卡露着=%v", why, !want)
	}
	if !want {
		for _, s := range []string{"封存，明早 9:30 叫我", "关闭"} {
			if _, ok := d.frame.Find(s); ok {
				d.t.Fatalf("%s：外框里还有 %q", why, s)
			}
		}
		return mygo.Rectangle{}
	}
	if !slicesHasRect(f.inputRegions(), f.offwork.rect) {
		d.t.Fatal(why, "：卡片应接鼠标")
	}
	return f.offwork.rect
}

func (d *offworkTest) gone(rect mygo.Rectangle, why string) {
	d.t.Helper()
	d.shown(false, why)
	if slicesHasRect(d.fuse.inputRegions(), rect) {
		d.t.Fatal(why, "：接鼠标的区域没撤")
	}
}

// 侧脊那一格：停上去两行提示；点开卡片、再点收起、移开收起、Esc 收起；和「现场」浮层只开一个。
func TestOffworkCell(t *testing.T) {
	d := offworkApp(t)
	f := d.fuse
	d.hover("离下班还有 1 小时 24 分")
	if f.spineTip.label != "离下班还有 1 小时 24 分" || f.spineTip.more != "周二，离元旦还有 10 天" {
		t.Fatalf("悬停提示：%+v", f.spineTip)
	}
	settled(d.frame, false)
	if !d.frame.HasText("周二，离元旦还有 10 天") {
		t.Fatal("外框没画第二行", d.frame.Texts())
	}

	mustClick(t, d.spine, "离下班还有 1 小时 24 分")
	rect := d.shown(true, "点格子")
	if f.spineTip.label != "" {
		t.Fatal("卡片开着时不该再有提示")
	}
	mustClick(t, d.spine, "离下班还有 1 小时 24 分")
	d.gone(rect, "再点一次")

	mustClick(t, d.spine, "离下班还有 1 小时 24 分")
	d.away()
	d.fuseOffworkTick(f)
	*d.tick = d.tick.Add(scenePopGrace / 2)
	d.fuseOffworkTick(f)
	d.shown(true, "刚移开")
	*d.tick = d.tick.Add(scenePopGrace)
	d.fuseOffworkTick(f)
	d.gone(rect, "移开够久")

	d.cell()
	mustClick(t, d.spine, "离下班还有 1 小时 24 分")
	d.spine.Key(0, ui.KeyEscape)
	d.gone(rect, "侧脊里按 Esc")
	mustClick(t, d.spine, "离下班还有 1 小时 24 分")
	settled(d.frame, false)
	d.frame.Key(0, ui.KeyEscape)
	d.gone(rect, "外框里按 Esc")

	mustClick(t, d.spine, "离下班还有 1 小时 24 分")
	d.scenePopToggle(110, 24, false)
	if f.scenePop == nil {
		t.Fatal("「现场」浮层没打开")
	}
	d.gone(rect, "打开现场浮层")
	d.offworkToggle()
	if f.scenePop != nil {
		t.Fatal("打开收工卡应收起现场浮层")
	}
	d.shown(true, "从现场换过来")
}

// 哪天、什么时候有这一格：没打开、周末、上班前没有。最矮的外框里和笔记文件夹挤不下时不出，也不压缩别的格。
func TestOffworkCellWhen(t *testing.T) {
	d := offworkApp(t)
	has := func(want bool, why string) {
		t.Helper()
		settled(d.spine, false)
		if got := d.fuse.offworkAt.half > 0; got != want || d.spine.HasText("下班") != (want && d.fuse.offworkAt.half*2 >= 36) {
			t.Fatalf("%s：有这一格=%v（%v）", why, got, d.spine.Texts())
		}
	}
	has(true, "周二下午")
	*d.now = day(2026, 12, 26, 15, 0)
	has(false, "周六")
	*d.now = day(2026, 12, 23, 8, 0)
	has(false, "上班前")
	*d.now = day(2026, 12, 23, 19, 0)
	has(true, "下班后")
	d.patchSettings(func(s *store.Settings) { s.WorkOn = false })
	has(false, "关掉")
	d.patchSettings(func(s *store.Settings) { s.WorkOn = true })
	for _, c := range []struct {
		height int
		folder bool
		want   bool
	}{{fuseFloorH, false, true}, {fuseFloorH, true, false}, {fuseFloorH + 40, true, true}, {720, true, true}} {
		if c.folder {
			if !d.fuseSetFolder(d.fuse.cur.Bundle, d.store.AddSection("笔记夹")) {
				t.Fatal("没绑上文件夹")
			}
		}
		d.spine = ui.NewTester(d.panelView, fuseSpineW, c.height-2*fusePad)
		settled(d.spine, false)
		if got := d.fuse.offworkAt.half > 0; got != c.want {
			t.Fatalf("外框高 %d、有文件夹=%v：有这一格=%v", c.height, c.folder, got)
		}
		r, ok := d.spine.Find("打开收件箱")
		if !ok || r.H < offworkCellMin || int(r.Y+r.H) > c.height-2*fusePad-fuseSpinePad {
			t.Fatalf("外框高 %d：收件格 %+v 太矮或者出界", c.height, r)
		}
		if c.want {
			at := d.fuse.offworkAt
			if at.y+at.half > c.height-2*fusePad-fuseSpinePad {
				t.Fatalf("外框高 %d：下班格出界 %+v", c.height, at)
			}
		}
	}
}

// 到点：跨过下班时刻才弹；启动时已经过点的、过了太久的、过点后才改时间的不弹；正忙时等忙完。
func TestOffworkDue(t *testing.T) {
	d := offworkApp(t)
	f := d.fuse
	at := func(h, m int) {
		*d.now = day(2026, 12, 22, h, m)
		d.offworkTick()
	}
	at(18, 40)
	d.shown(false, "启动时已经过点")
	at(18, 29)
	d.shown(false, "还没到")
	at(18, 30)
	rect := d.shown(true, "到点")
	if !f.offwork.stay || !d.frame.HasText("18:30，该下班了") || !d.frame.HasText("周二，离元旦还有 10 天") || !d.frame.HasText("没有还在跑的 AI") {
		t.Fatal("卡片内容", d.frame.Texts())
	}
	d.away()
	*d.tick = d.tick.Add(time.Minute)
	d.fuseOffworkTick(f)
	fuseMouseDown = func() bool { return true }
	d.fuseOffworkTick(f)
	fuseMouseDown = func() bool { return false }
	d.shown(true, "指针移开、在外面按下，自动弹出的都不收")
	mustClick(t, d.frame, "关闭")
	d.gone(rect, "点关闭")
	at(18, 31)
	d.shown(false, "一天只弹一次")

	// 过点之后把下班时间改早：不补弹；改晚：到新的时间再弹
	*d.now = day(2026, 12, 22, 18, 0)
	d.offworkTick()
	d.patchSettings(func(s *store.Settings) { s.WorkEnd = "17:30" })
	at(18, 0)
	d.shown(false, "改早了")
	d.patchSettings(func(s *store.Settings) { s.WorkEnd = "19:00" })
	at(18, 1)
	at(19, 0)
	d.shown(true, "改晚了")
	d.offworkDismiss(f)

	// 正忙：等忙完；忙过两小时就算了
	busy := map[string]func(on bool){
		"共享屏幕": func(on bool) { shadeWatched = func() bool { return on } },
		"正在发送": func(on bool) { d.deliverBusy = on },
		"截图":   func(on bool) { f.shot = on },
		"专注": func(on bool) {
			d.focus = nil
			if on {
				d.focus = &focusState{}
			}
		},
	}
	for name, set := range busy {
		at(18, 0)
		set(true)
		at(19, 1)
		d.shown(false, name)
		set(false)
		at(19, 2)
		d.shown(true, name+"完了")
		d.offworkDismiss(f)
		at(18, 0)
		set(true)
		at(19, 1)
		at(21, 1)
		set(false)
		at(21, 2)
		d.shown(false, name+"太久")
	}
}

// 午饭到点：只出气泡，不出收工卡；同样启动时已经过点的不弹、正忙时等忙完，晚过半小时作废。之后晚上那次照旧。
func TestOffworkLunchDue(t *testing.T) {
	d := offworkApp(t)
	at := func(h, m int) {
		*d.now = day(2026, 12, 22, h, m)
		d.offworkTick()
	}
	rang := func(want bool, why string) {
		t.Helper()
		if got := d.hudKind == "due" && d.hudText == "12:00，该吃饭了"; got != want {
			t.Fatalf("%s：午饭气泡=%v（%q）", why, got, d.hudText)
		}
		if d.hudActLabel != "" || d.fuse.offwork != nil {
			t.Fatal(why, "：午饭不封存、不出收工卡", d.hudActLabel)
		}
		d.hudKind, d.hudText = "", ""
	}
	evening := func(why string) {
		t.Helper()
		at(18, 30)
		d.shown(true, why)
		if !d.frame.HasText("18:30，该下班了") {
			t.Fatal(why, d.frame.Texts())
		}
		d.offworkDismiss(d.fuse)
	}
	at(12, 5)
	rang(false, "启动时已经过点")
	at(11, 59)
	rang(false, "还没到")
	at(12, 0)
	rang(true, "到点")
	at(12, 1)
	rang(false, "一天只弹一次")
	evening("午饭之后")

	// 正忙：等忙完；忙过半小时就算了，不耽误晚上那次
	at(11, 59)
	d.deliverBusy = true
	at(12, 0)
	at(12, 29)
	rang(false, "正在发送")
	d.deliverBusy = false
	at(12, 30)
	rang(true, "忙完了")
	at(11, 59)
	d.deliverBusy = true
	at(12, 0)
	at(12, 31)
	d.deliverBusy = false
	at(12, 32)
	rang(false, "太晚")
	evening("午饭作废之后")

	// 从上午睡到下班以后：只提醒下班
	at(11, 59)
	at(18, 40)
	if d.hudText != "" || !d.fuse.offwork.shown() {
		t.Fatal("醒来只该出收工卡", d.hudText)
	}
	d.offworkDismiss(d.fuse)

	// 没点掉的半小时后自己收；这期间换成了别的气泡就不动它
	at(11, 59)
	at(12, 0)
	gen := d.hudGen
	at(12, 29)
	if d.hudGen != gen {
		t.Fatal("还没到半小时")
	}
	at(12, 30)
	if d.hudGen == gen {
		t.Fatal("半小时后应收掉")
	}
	at(11, 59)
	at(12, 0)
	d.showHUD("ok", "别的")
	gen = d.hudGen
	at(12, 40)
	if d.hudGen != gen {
		t.Fatal("收掉了别的气泡")
	}

	// 12 小时制
	defer clock12.Store(clock12.Load())
	defer setLanguage("zh", nil)
	clock12.Store(true)
	noon := offwork{end: day(2026, 12, 22, 12, 0), lunch: true}
	if got := offworkTitle(noon); got != "12:00，该吃饭了" {
		t.Fatal(got)
	}
	setLanguage("en", nil)
	if got := offworkTitle(noon); got != "12:00 PM. Time for lunch" {
		t.Fatal(got)
	}
}

// 上午那一格写「午饭」，悬停两行分别是离午饭、离下班；点开仍是收工卡，请半天假也能封存。
func TestOffworkLunchCell(t *testing.T) {
	d := offworkApp(t)
	*d.now = day(2026, 12, 22, 10, 36)
	settled(d.spine, false)
	if !d.spine.HasText("午饭") || d.spine.HasText("下班") {
		t.Fatal("上午应写午饭", d.spine.Texts())
	}
	d.cell()
	d.hover("离午饭还有 1 小时 24 分")
	if tip := d.fuse.spineTip; tip.label != "离午饭还有 1 小时 24 分" || tip.more != "离下班还有 7 小时 54 分" {
		t.Fatalf("悬停提示：%+v", tip)
	}
	mustClick(t, d.spine, "离午饭还有 1 小时 24 分")
	d.shown(true, "上午点开")
	d.shownLabel("封存，明早 9:30 叫我")
	if !d.frame.HasText("离午饭还有 1 小时 24 分") || !d.frame.HasText("周二，离元旦还有 10 天") {
		t.Fatal("卡片标题", d.frame.Texts())
	}
}

// 自动弹出的卡片：面板展开、总览打开、前台换成别的应用时先藏起，回来再露；过了零点收掉。
func TestOffworkStay(t *testing.T) {
	d := offworkApp(t)
	f := d.fuse
	if !d.offworkOpen(f, true) {
		t.Fatal("没弹出来")
	}
	d.away()
	rect := d.shown(true, "弹出")
	for name, set := range map[string]func(on bool){
		"面板展开": func(on bool) { f.open = on },
		"前台换人": func(on bool) { f.parked = on },
		"现场浮层": func(on bool) { d.scenePopToggle(110, 24, false) },
		"页面卡片": func(on bool) {
			if on {
				d.fuseCardOpen("notebook-pen")
			} else {
				d.fuseCardClose("测试")
			}
		},
		"被压着": func(on bool) { f.z = map[bool]int{true: fuseZAbove, false: fuseZLift}[on] },
	} {
		set(true)
		d.fuseOffworkTick(f)
		if f.offwork == nil || f.offwork.shown() || slicesHasRect(f.inputRegions(), rect) {
			t.Fatal(name, "：应先藏着、撤掉接鼠标的区域")
		}
		set(false)
		d.fuseOffworkTick(f)
		d.shown(true, name+"之后")
	}
	*d.now = day(2026, 12, 23, 0, 0)
	d.fuseOffworkTick(f)
	d.gone(rect, "过了零点")
}

// 收工卡上先看日报：日报打开，卡片还在，看完能接着封存。
func TestOffworkDaily(t *testing.T) {
	d := offworkApp(t)
	old := dayTalks
	t.Cleanup(func() { dayTalks = old })
	dayTalks = func(time.Time, time.Time) []macos.AgentTalk { return nil }
	*d.now = day(2026, 12, 22, 18, 30)
	if !d.offworkOpen(d.fuse, true) {
		t.Fatal("没弹出收工卡")
	}
	settled(d.frame, false)
	mustClick(t, d.frame, "先看日报草稿")
	waitFor(t, func() bool { return d.daily != nil && d.daily.reading == 0 })
	d.shown(true, "看日报时")
	mustClick(t, d.frame, "封存，明早 9:30 叫我")
	waitFor(t, func() bool { return d.fuse == nil })
}

// 出不了浮层、没开融合时改出气泡；隐身模式下照样出，操作钮也在。
func TestOffworkHUD(t *testing.T) {
	d := offworkApp(t)
	d.patchSettings(func(s *store.Settings) { s.Stealth = true })
	d.fuse.open = true
	*d.now = day(2026, 12, 22, 18, 29)
	d.offworkTick()
	*d.now = day(2026, 12, 22, 18, 30)
	d.offworkTick()
	if d.hudKind != "due" || d.hudText != "18:30，该下班了" || d.hudActLabel != "封存，明早 9:30 叫我" {
		t.Fatal(d.hudKind, d.hudText, d.hudActLabel)
	}
	d.fuse.open = false
	d.hudActNow()
	waitFor(t, func() bool { return d.fuse == nil && !d.shelf.busy })
	if cards := d.sceneCards(); len(cards) != 1 || cards[0].Wake != day(2026, 12, 23, 9, 30).UnixMilli() {
		t.Fatal("气泡上的按钮应封存并记下提醒时间", len(d.sceneCards()))
	}
	*d.now = day(2026, 12, 22, 18, 29)
	d.offworkTick()
	*d.now = day(2026, 12, 22, 18, 30)
	d.hudKind, d.hudText = "", ""
	d.offworkTick()
	if d.hudKind != "due" || d.hudText != "18:30，该下班了" || d.hudActLabel != "看日报草稿" {
		t.Fatal("没开融合时没有现场可封存，给日报", d.hudText, d.hudActLabel)
	}
}

// 没完的 AI：等确认的在前；点一行切过去；时长只在知道时写。
func TestOffworkUnfinished(t *testing.T) {
	d := offworkApp(t)
	f := d.fuse
	other := f.slots[0]
	if other == f.cur {
		other = f.slots[1]
	}
	d.ai(f.cur.ID, "claude:a", fuseRun, 12*time.Minute)
	d.ai(other.ID, "claude:b", fuseAsk, 4*time.Minute)
	left := f.unfinished()
	if len(left) != 2 || left[0].slot != other || left[0].state != fuseAsk || left[1].state != fuseRun {
		t.Fatalf("%+v", left)
	}
	mustClick(t, d.spine, "离下班还有 1 小时 24 分")
	d.shown(true, "打开")
	for _, s := range []string{"等你确认", "4 分钟", "还在跑", "12 分钟"} {
		if !d.frame.HasText(s) {
			t.Fatalf("缺 %q：%v", s, d.frame.Texts())
		}
	}
	mustClick(t, d.frame, "切到 "+other.App+"，等你确认")
	waitFor(t, func() bool { return f.cur == other })
	d.shown(false, "切过去之后")

	// 同一扇窗里两个会话都在等：有一个不知道从什么时候开始，就不写时长
	d.ai(other.ID, "claude:c", fuseAsk, 0)
	if at := f.agents.since(other, fuseAsk); !at.IsZero() {
		t.Fatal("有一个说不清，不该写时长", at)
	}
}

// 会话的时刻：一轮从开始跑算起，中途等确认不重新算；批准后等确认的时刻清掉；进融合时回看到的不知道时刻。
func TestAgentTurnTimes(t *testing.T) {
	old := fuseNow
	defer func() { fuseNow = old }()
	now := day(2026, 12, 22, 17, 0)
	fuseNow = func() time.Time { return now }
	g := &fuseAgents{}
	step := func(line string, began, asked time.Time) {
		t.Helper()
		g.apply(line)
		s := g.sess["claude:s"]
		if !s.began.Equal(began) || !s.asked.Equal(asked) {
			t.Fatalf("%s：began %v asked %v", line, s.began, s.asked)
		}
		now = now.Add(time.Minute)
	}
	m := func(n int) time.Time { return day(2026, 12, 22, 17, n) }
	step("claude run 900 s", m(0), time.Time{})
	step("claude run 900 s", m(0), time.Time{})
	step("claude ask 900 s", m(0), m(2))
	step("claude ask 900 s", m(0), m(2))
	step("claude run 900 s", m(0), time.Time{})
	step("claude done 900 s", time.Time{}, time.Time{})
	step("claude run 900 s", m(6), time.Time{})
	step("claude ask 901 s", m(7), m(7)) // 换了进程：新的一轮
	g = &fuseAgents{replay: true}
	step("claude run 900 s", time.Time{}, time.Time{})
	step("claude ask 900 s", time.Time{}, time.Time{})
	g.replay = false
	step("claude ask 900 s", time.Time{}, time.Time{})
	step("claude run 900 s", time.Time{}, time.Time{}) // 还是那一轮，仍不知道
	step("claude done 900 s", time.Time{}, time.Time{})
	step("claude run 900 s", m(13), time.Time{})
}

// 封存后到下个工作日上班时间出气泡，一点恢复。只提醒一次；重启后补；没到时间、正在共享屏幕时不出。
func TestSceneWake(t *testing.T) {
	d := offworkApp(t)
	*d.now = day(2026, 12, 25, 18, 30) // 周五
	settled(d.spine, false)
	mustClick(t, d.spine, "到下班时间了")
	d.shownLabel("封存，周一 9:30 叫我")
	mustClick(t, d.frame, "封存，周一 9:30 叫我")
	waitFor(t, func() bool { return d.fuse == nil && !d.shelf.busy })
	if d.hudText != "已封存，周一 9:30 叫你" {
		t.Fatal(d.hudText)
	}
	name := d.sceneCards()[0].Name
	wake := func(why string, want bool) {
		t.Helper()
		d.hudKind, d.hudText = "", ""
		d.sceneWakeTick()
		if (d.hudKind == "due") != want {
			t.Fatalf("%s：提醒了=%v %q", why, !want, d.hudText)
		}
	}
	d.shelf = sceneShelf{} // 像重启那样重新读
	*d.now = day(2026, 12, 28, 9, 29)
	wake("还没到", false)
	*d.now = day(2026, 12, 28, 9, 30)
	shadeWatched = func() bool { return true }
	wake("共享屏幕", false)
	shadeWatched = func() bool { return false }
	wake("到了", true)
	if d.hudText != "接着做「"+name+"」" || d.hudActLabel != "恢复现场" {
		t.Fatal(d.hudText, d.hudActLabel)
	}
	act := d.hudAct
	wake("只提醒一次", false)
	d.shelf = sceneShelf{}
	wake("重启后也不再提醒", false)
	act()
	waitFor(t, func() bool { return d.fuse != nil && !d.shelf.busy })
	if len(d.sceneCards()) != 0 {
		t.Fatal("恢复后卡片应用掉")
	}
}

func (d *offworkTest) shownLabel(label string) {
	d.t.Helper()
	settled(d.frame, false)
	if _, ok := d.frame.Find(label); !ok {
		d.t.Fatalf("没有 %q：%v", label, d.frame.Texts())
	}
}

// 私密窗口在卡片里不写真名。
func TestOffworkPrivate(t *testing.T) {
	d := offworkApp(t)
	s := d.fuse.slots[0]
	if s == d.fuse.cur {
		s = d.fuse.slots[1]
	}
	d.ai(s.ID, "claude:a", fuseAsk, 4*time.Minute)
	d.patchSettings(func(st *store.Settings) { st.PrivateApps = []string{s.Bundle} })
	mustClick(t, d.spine, "离下班还有 1 小时 24 分")
	settled(d.frame, false)
	d.shownLabel("切到 私密窗口，等你确认")
}

// 中英文、浅深色、最矮的外框截图目检：卡片不出舞台，字不溢出。
func TestOffworkShots(t *testing.T) {
	defer setLanguage("zh", nil)
	dir := os.Getenv("TOSKR_SHOT_DIR")
	for _, lang := range []string{"zh", "en"} {
		setLanguage("zh", nil)
		d := offworkApp(t)
		setLanguage(lang, nil)
		f := d.fuse
		for i, s := range f.slots {
			if i < 3 {
				d.ai(s.ID, "claude:"+itoa(i), []fuseState{fuseAsk, fuseRun, fuseRun}[i], time.Duration(4+8*i)*time.Minute)
			}
		}
		if dir != "" { // 悬停提示和侧脊
			settled(d.spine, false)
			label := map[string]string{"zh": "离下班还有 1 小时 24 分", "en": "1h 24m to go"}[lang]
			d.hover(label)
			flowShot(t, d.frame, "offwork-tip-"+lang)
			for _, dark := range []bool{false, true} {
				settled(d.spine, dark)
				save(t, filepath.Join(dir, "offwork-spine-"+lang+map[bool]string{false: "-light", true: "-dark"}[dark]+".png"), d.spine.Image())
			}
		}
		if dir != "" { // 上午：格子写「午饭」；到点的气泡
			*d.now = day(2026, 12, 22, 10, 36)
			settled(d.spine, false)
			d.cell()
			d.hover(map[string]string{"zh": "离午饭还有 1 小时 24 分", "en": "1h 24m to lunch"}[lang])
			flowShot(t, d.frame, "offwork-lunch-tip-"+lang)
			for _, dark := range []bool{false, true} {
				settled(d.spine, dark)
				save(t, filepath.Join(dir, "offwork-lunch-spine-"+lang+map[bool]string{false: "-light", true: "-dark"}[dark]+".png"), d.spine.Image())
			}
			d.offworkDue(offwork{end: day(2026, 12, 22, 12, 0), lunch: true})
			for _, dark := range []bool{false, true} {
				hv := ui.NewTester(d.hudView, hudW, hudH)
				settled(hv, dark)
				save(t, filepath.Join(dir, "offwork-lunch-hud-"+lang+map[bool]string{false: "-light", true: "-dark"}[dark]+".png"), hv.Image())
			}
		}
		*d.now = day(2026, 12, 22, 18, 30)
		for _, height := range []int{f.frame.Height, fuseFloorH + 60} {
			f.frame.Height = height
			d.spine = ui.NewTester(d.panelView, fuseSpineW, height-2*fusePad)
			settled(d.spine, false)
			f.closeOffwork()
			if !d.offworkOpen(f, true) {
				t.Fatal(lang, height, "没弹出来")
			}
			s, r := fuseStage(f.frame.Width, f.frame.Height), f.offwork.rect
			if r.X < s.X || r.Y < s.Y || r.X+r.Width > s.X+s.Width || r.Y+r.Height > s.Y+s.Height {
				t.Fatalf("%s 高 %d：卡片 %+v 出了舞台 %+v", lang, height, r, s)
			}
			tt := ui.NewTester(d.fuseFrameView, f.frame.Width, height)
			settled(tt, false)
			if lang == "en" {
				var own []string // 应用名是测试数据
				for _, x := range tt.Texts() {
					if !strings.Contains(x, "窗") {
						own = append(own, x)
					}
				}
				checkEnglish(t, "收工卡", own)
			}
			flowShot(t, tt, "offwork-"+lang+"-"+itoa(height))
		}
	}
}

// 设置里的一节：打开后出三个时间，各存各的；下班不比上班晚、午饭不在上下班之间时写明。
func TestOffworkSettings(t *testing.T) {
	agentTestHome(t)
	defer setLanguage("zh", nil)
	a, _ := testApp(t)
	a.bark.loaded = true
	a.openSettingsState()
	width := 1040
	page := func(name string) *ui.Tester {
		var set *ui.Tester
		for _, dark := range []bool{true, false} {
			a.setJump = "融合"
			set = ui.NewTester(a.settingsView, width, 1700)
			settled(set, dark)
			if dir := os.Getenv("TOSKR_SHOT_DIR"); dir != "" {
				save(t, filepath.Join(dir, name+map[bool]string{false: "-light", true: "-dark"}[dark]+".png"), set.Image())
			}
		}
		return set
	}
	set := page("set-offwork-off")
	if !set.HasText("下班倒计时") || set.HasText("上班") {
		t.Fatal("没打开时只有开关", set.Texts())
	}
	a.patchSettings(func(s *store.Settings) { s.WorkOn = true })
	set = page("set-offwork")
	const bad, noLunch = "下班要晚于上班，不然倒计时不出现", "中午的时间不在上下班之间，只倒数到晚上"
	if !set.HasText("上班") || !set.HasText("中午下班") || !set.HasText("晚上下班") || set.HasText(bad) || set.HasText(noLunch) {
		t.Fatal("打开后有三个时间", set.Texts())
	}
	for _, c := range []struct {
		label, hour string
		get         func(store.Settings) string
		want        string
	}{
		{"上班", "9", func(s store.Settings) string { return s.WorkStart }, "10:30"},
		{"中午下班", "12", func(s store.Settings) string { return s.WorkLunch }, "13:00"},
		{"晚上下班", "6", func(s store.Settings) string { return s.WorkEnd }, "19:30"},
	} {
		name, _ := set.Find(c.label)
		r, ok := set.Find(c.hour)
		if !ok || r.X < name.X || r.X > name.X+240 || r.Y < name.Y-8 || r.Y > name.Y+8 {
			t.Fatalf("%s 右边没有 %q：%+v %+v", c.label, c.hour, name, r)
		}
		set.ClickAt(r.X+r.W/2, r.Y+r.H/2)
		set.Key(0, ui.KeyUp)
		settled(set, false)
		if got := c.get(a.store.Settings()); got != c.want {
			t.Fatalf("%s 往上拨一小时存成 %q，应为 %q", c.label, got, c.want)
		}
	}
	a.patchSettings(func(s *store.Settings) { s.WorkStart, s.WorkLunch, s.WorkEnd = "", "20:00", "" })
	if set = page("set-offwork-nolunch"); !set.HasText(noLunch) || set.HasText(bad) {
		t.Fatal("应写明中午这次不算", set.Texts())
	}
	a.patchSettings(func(s *store.Settings) { s.WorkEnd = "09:00" })
	if set = page("set-offwork-bad"); !set.HasText(bad) || set.HasText(noLunch) {
		t.Fatal("应提示时间不对", set.Texts())
	}
	a.patchSettings(func(s *store.Settings) { s.WorkLunch, s.WorkEnd = "", "" })
	for _, width = range []int{1040, 860, 760, 660, 560} { // 各种宽度下标签都不截断
		setLanguage("zh", nil)
		set = page("set-offwork-" + itoa(width))
		for _, label := range []string{"上班", "中午下班", "晚上下班"} {
			if r, _ := set.Find(label); r.W < 48 {
				t.Errorf("窗口宽 %d：%q 只剩 %v 宽", width, label, r.W)
			}
		}
		setLanguage("en", nil)
		page("set-offwork-en-" + itoa(width))
	}
	a.patchSettings(func(s *store.Settings) { s.WorkLunch = "20:00" })
	page("set-offwork-en-nolunch-560")
}
