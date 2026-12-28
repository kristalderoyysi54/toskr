package main

import (
	"fmt"
	"image"
	"image/color"
	"image/draw"
	"image/png"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/egoist/mygo"
	"github.com/egoist/mygo/transfer"
	"github.com/egoist/mygo/ui"

	"github.com/toskr/native/internal/core"
	"github.com/toskr/native/internal/macos"
	"github.com/toskr/native/internal/store"
)

func init() { fuseDragSeq = func() int { return 1 } } // 无头测试不问真的拖放剪贴板

// railFillSys：借键盘时前台换成目标，⌘V 落进目标的输入框。抢前台（Activate）、回车都不该发生。
type railFillSys struct {
	nopSys
	front  macos.FrontApp
	clip   string
	writes int
	value  string
	dead   bool // 按键没落地
	mute   bool // 读不到输入框
	keys   []uint16
	onKey  func()
}

func (s *railFillSys) Frontmost() (macos.FrontApp, bool) { return s.front, s.front.PID != 0 }
func (s *railFillSys) Activate(int32) bool               { panic("拖文字到左栏不应把窗口切到前台") }
func (s *railFillSys) FocusedValue() (string, bool)      { return s.value, !s.mute }
func (s *railFillSys) ChangeCount() int                  { return s.writes }
func (s *railFillSys) Snapshot() []macos.Item {
	return []macos.Item{{macos.TypeString: []byte(s.clip)}}
}
func (s *railFillSys) Write(items []macos.Item, _ bool) int {
	s.clip = string(items[0][macos.TypeString])
	s.writes++
	return s.writes
}
func (s *railFillSys) PostKey(k uint16, flags uint64) {
	s.keys = append(s.keys, k)
	if k == macos.KeyV && flags == macos.FlagCommand && !s.dead {
		s.value += s.clip
	}
	if s.onKey != nil {
		s.onKey()
	}
}

type keyMove struct {
	pid    int32
	window uint32
}

// fillTest：同 sameAppTest（Cursor 两扇 7、8，当前是 Claude 9），前台是 Claude。moves 记键盘交给过谁。
func fillTest(t *testing.T) (*app, *railFillSys, *[]keyMove, *ui.Tester) {
	t.Helper()
	core.WaitIdle()
	a, _, _, tt := sameAppTest(t)
	sys := &railFillSys{front: macos.FrontApp{PID: 43, BundleID: "com.example.claude", Name: "Claude"}, clip: "原剪贴板"}
	a.sys = sys
	moves := &[]keyMove{}
	oTo, oWin, oFocus := fuseKeyTo, fuseKeyWindow, fusePasteFocus
	fuseKeyWindow = func(int32) uint32 { return 9 }
	fusePasteFocus = func(macos.FrontApp, uint32) macos.PasteFocus { return macos.PasteReady }
	fuseKeyTo = func(pid int32, window uint32, _ int32, _ uint32) bool {
		*moves = append(*moves, keyMove{pid, window})
		sys.front = macos.FrontApp{PID: pid, BundleID: map[int32]string{42: "com.example.cursor", 43: "com.example.claude"}[pid]}
		return true
	}
	t.Cleanup(func() { core.WaitIdle(); fuseKeyTo, fuseKeyWindow, fusePasteFocus = oTo, oWin, oFocus })
	return a, sys, moves, tt
}

func fillSlot(a *app, id uint32) *fuseSlot {
	for _, s := range a.fuse.slots {
		if s.ID == id {
			return s
		}
	}
	return nil
}

func TestFuseRailFill(t *testing.T) {
	a, sys, moves, _ := fillTest(t)
	f, s := a.fuse, fillSlot(a, 8)
	st := a.store.Settings() // 发送方案允许回车也不能回车
	st.PasteThenEnter = true
	if err := a.store.SetSettings(st); err != nil {
		t.Fatal(err)
	}
	a.lastFront = sys.front
	target := a.target
	sys.onKey = func() { // 借着键盘的时候监督循环照样在跑：不能当成用户切了应用
		a.observeFront()
		a.fuseTick()
	}
	a.fuseFill(f, s, "\n第一行\n  第二行\n\n")
	core.WaitIdle()
	if sys.value != "第一行\n  第二行" || len(sys.keys) != 1 || sys.keys[0] != macos.KeyV {
		t.Fatalf("应只贴一次、不回车、去掉末尾换行：%q %v", sys.value, sys.keys)
	}
	if want := []keyMove{{42, 8}, {43, 9}}; len(*moves) != 2 || (*moves)[0] != want[0] || (*moves)[1] != want[1] {
		t.Fatalf("键盘应借给那扇再还回原来那扇：%v", *moves)
	}
	if f.cur.ID != 9 || a.target != target || a.deliverBusy || a.keyLent || sys.clip != "原剪贴板" {
		t.Fatalf("舞台、发送目标、剪贴板都应不变：当前=%d 目标=%v 剪贴板=%q", f.cur.ID, a.target, sys.clip)
	}
	if len(a.store.Deliveries()) != 0 || a.hudKind != "ok" || !strings.Contains(a.hudText, "Cursor") || a.hudAct == nil || !s.filled {
		t.Fatalf("应说填进了哪、能去看看、图标上留记号，不记成发送：%s %q %v", a.hudKind, a.hudText, s.filled)
	}
	sys.onKey = nil
	a.fuseFill(f, s, "再来一段") // 已有的草稿留着，接在光标处
	core.WaitIdle()
	if sys.value != "第一行\n  第二行再来一段" {
		t.Fatalf("第二段应接在后面：%q", sys.value)
	}
	a.hudActNow()
	fuseTicks(a, 2)
	if f.cur != s || s.filled {
		t.Fatalf("去看看应切过去并收掉记号：当前=%d 记号=%v", f.cur.ID, s.filled)
	}
}

func TestFuseRailFillRejects(t *testing.T) {
	for _, tc := range []struct {
		name, hud string
		lent      bool // 键盘借出去过（借了就要还）
	}{
		{"已排除", "已排除", false}, {"正在发送", "正在进行", false}, {"含敏感内容", "敏感内容", false}, {"读不到前台", "读不到当前应用", false},
		{"不在台前", "现在填不了", false}, {"借不到键盘", "没能把键盘交给", false}, {"没有光标", "没有光标", true}, {"中途退出融合", "没能把键盘交给", true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			a, sys, moves, _ := fillTest(t)
			f, s, text := a.fuse, fillSlot(a, 8), "一段话"
			switch tc.name {
			case "已排除":
				st := a.store.Settings()
				st.ExcludedApps = []string{s.Bundle}
				if err := a.store.SetSettings(st); err != nil {
					t.Fatal(err)
				}
			case "正在发送":
				a.deliverBusy = true
			case "含敏感内容":
				st := a.store.Settings()
				st.FirewallCustomFields = []string{"customer_id"}
				if err := a.store.SetSettings(st); err != nil {
					t.Fatal(err)
				}
				text = "customer_id=4487163"
			case "读不到前台":
				sys.front = macos.FrontApp{}
			case "不在台前":
				s.away = true
			case "借不到键盘":
				fuseKeyTo = func(int32, uint32, int32, uint32) bool { return false }
			case "没有光标":
				a.caretApps = map[string]bool{s.Bundle: true}
				fusePasteFocus = func(macos.FrontApp, uint32) macos.PasteFocus { return macos.PasteUnfocused }
			case "中途退出融合":
				lend := fuseKeyTo
				fuseKeyTo = func(pid int32, w uint32, from int32, back uint32) bool {
					f.done.Store(true)
					return lend(pid, w, from, back)
				}
			}
			a.fuseFill(f, s, text)
			core.WaitIdle()
			if len(sys.keys) != 0 || sys.writes != 0 || s.filled || !strings.Contains(a.hudText, tc.hud) {
				t.Fatalf("不该粘贴：按键=%v 写剪贴板=%d 气泡=%q", sys.keys, sys.writes, a.hudText)
			}
			if n := len(*moves); tc.lent != (n == 2) || n == 2 && (*moves)[1] != (keyMove{43, 9}) {
				t.Fatalf("键盘的借还不对：%v", *moves)
			}
			if tc.name == "含敏感内容" { // 存成笔记后走面板发送，那边有预检
				a.hudActNow()
				if n := a.store.Notes(); len(n) != 1 || n[0].Text != text {
					t.Fatalf("应存成笔记：%v", n)
				}
			}
		})
	}
}

// 贴完发现前台已经不是目标：用户自己切走了，不抢回来。读不到输入框的应用照实说「请看一眼」。
func TestFuseRailFillReturn(t *testing.T) {
	a, sys, moves, _ := fillTest(t)
	sys.mute = true
	sys.onKey = func() { sys.front = macos.FrontApp{PID: 77, BundleID: "com.example.other"} }
	a.fuseFill(a.fuse, fillSlot(a, 8), "一段话")
	core.WaitIdle()
	if len(*moves) != 1 || sys.front.PID != 77 {
		t.Fatalf("用户切走了不该抢回键盘：%v %v", *moves, sys.front)
	}
	if a.hudKind != "info" || !strings.Contains(a.hudText, "请看一眼") {
		t.Fatalf("核实不了要照实说：%s %q", a.hudKind, a.hudText)
	}
}

func TestFuseRailFillTarget(t *testing.T) {
	a, sys, _, _ := fillTest(t)
	f := a.fuse
	items := f.railItems()
	pick := func(i int) (uint32, string) {
		s, why := a.fuseFillTarget(f, items[i])
		if s == nil {
			return 0, why
		}
		return s.ID, why
	}
	if id, _ := pick(0); id != f.railPick(items[0]).ID {
		t.Fatalf("应和点这一格会切到的那扇一致：%d", id)
	}
	if id, why := pick(1); id != 0 || !strings.Contains(why, "当前窗口") {
		t.Fatalf("从当前窗口拖到它自己：%d %q", id, why)
	}
	sys.front = macos.FrontApp{PID: 77}
	if id, _ := pick(1); id != 9 {
		t.Fatalf("从融合外拖来的可以填当前窗口：%d", id)
	}
	a.fuseSwitch(fillSlot(a, 7))
	sys.front = macos.FrontApp{PID: 42}
	items = f.railItems()
	if id, _ := pick(0); id != 8 {
		t.Fatalf("从同一应用的一扇拖到它们那格，应填另一扇：%d", id)
	}
	fillSlot(a, 9).away = true
	if id, why := pick(1); id != 0 || !strings.Contains(why, "不在台前") {
		t.Fatalf("不在台前的不填：%d %q", id, why)
	}
}

// 按着鼠标拖东西到左栏：外框临时接住，离开放行，松手恢复；只是按着（选字、拖窗口）不动它。
func TestFuseCatchTick(t *testing.T) {
	a, _, _, _ := fillTest(t)
	f := a.fuse
	var got []bool
	seq, down, x := 5, false, 400
	oSeq, oCatch := fuseDragSeq, fuseCatch
	fuseDragSeq, fuseCatch = func() int { return seq }, func(_ *fusion, through bool) { got = append(got, through) }
	fuseMouseDown = func() bool { return down }
	fuseCursor = func() mygo.Point { return mygo.Point{X: f.frame.X + x, Y: f.frame.Y + 200} }
	t.Cleanup(func() { fuseDragSeq, fuseCatch = oSeq, oCatch })
	step := func(want ...bool) {
		t.Helper()
		got = nil
		a.fuseCatchTick()
		if len(got) != len(want) || len(want) == 1 && got[0] != want[0] {
			t.Fatalf("外框接鼠标：%v，应是 %v", got, want)
		}
	}
	step()
	down = true
	x = 20
	step() // 按着但没在拖东西
	seq++
	step(false)
	step()
	x = 400
	step(true)
	x = 20
	step(false)
	down = false
	step(false)
	down = true
	step() // 上一次拖动的版本号不算这次的
	if f.fill.live.Load() {
		t.Fatal("没在拖东西，不该让 fuseWatch 多跑")
	}
	seq++
	f.adrift = true
	step() // 外框淡出着：不接
	f.adrift = false
	step(false)
	if !f.fill.live.Load() {
		t.Fatal("在拖东西时应由 fuseWatch 每 12ms 看一次")
	}
	down = false
	step(false)
	seq++ // 松手后应用才清拖放剪贴板：下次按下不能当成在拖东西
	step()
	down = true
	step()
	if f.fill.live.Load() {
		t.Fatal("松手后的版本号变化不该算进下一次按下")
	}
}

// 从舞台拖到左栏没成时，日志要说清断在哪一步；没到左栏的、从左栏自己开始的不记。
func TestFuseRailFillTrace(t *testing.T) {
	a, _, _, _ := fillTest(t)
	f := a.fuse
	oSeq, oCatch, oTypes := fuseDragSeq, fuseCatch, fuseDragTypes
	seq, down, x := 5, false, 0
	fuseDragSeq, fuseCatch, fuseDragTypes = func() int { return seq }, func(*fusion, bool) {}, func() []string { return []string{"public.utf8-plain-text"} }
	fuseMouseDown = func() bool { return down }
	fuseCursor = func() mygo.Point { return mygo.Point{X: f.frame.X + x, Y: f.frame.Y + 200} }
	t.Cleanup(func() { fuseDragSeq, fuseCatch, fuseDragTypes = oSeq, oCatch, oTypes })
	for _, tc := range []struct {
		from, to int
		drag     bool
		want     string
	}{{400, 20, false, "没有开始拖东西"}, {400, 20, true, "外框接住=true 松手时在图标上=false"}, {400, 300, true, ""}, {20, 20, false, ""}, {-50, 20, true, ""}} {
		down = false
		a.fuseCatchTick()
		down, x = true, tc.from
		a.fuseCatchTick()
		if tc.drag {
			seq++
		}
		x = tc.to
		a.fuseCatchTick()
		if got := f.fill.trace(f); (got == "") != (tc.want == "") || !strings.Contains(got, tc.want) {
			t.Fatalf("从 %d 到 %d 拖着=%v：%q，应含 %q", tc.from, tc.to, tc.drag, got, tc.want)
		}
	}
}

func fillHover(t *testing.T) {
	t.Helper()
	old := fuseFillOver
	fuseFillOver = func(e ui.Element, _ transfer.DropOptions) (transfer.Offer, bool) {
		r := e.Bounds()
		return transfer.Offer{Formats: []transfer.Format{transfer.Text}}, r.H > 0 && fillAt.X >= r.X && fillAt.X < r.X+r.W && fillAt.Y >= r.Y && fillAt.Y < r.Y+r.H
	}
	t.Cleanup(func() { fuseFillOver = old })
}

var fillAt ui.Point

// 拖在格子上时说会填到哪扇，同时收起悬停预览；填过的格子左上角有一支笔。TOSKR_SHOT_DIR 落盘目检。
func TestFuseRailFillHint(t *testing.T) {
	a, sys, _, tt := fillTest(t)
	f := a.fuse
	cell := func(label string) {
		t.Helper()
		r, ok := tt.Find(label)
		if !ok {
			t.Fatalf("没找到 %s：%v", label, tt.Texts())
		}
		fillAt = ui.Point{X: r.X + r.W/2, Y: r.Y + r.H/2}
	}
	cell("Cursor · 2 个窗口 · 空闲")
	fillHover(t)
	settled(tt, false)
	if !tt.HasText("松开填进 Cursor") || !tt.HasText("不切过去，也不按回车") || f.fill.over == "" || a.fuseCanPreview(f) {
		t.Fatalf("应说会填到哪、不出预览：%v", tt.Texts())
	}
	shoot := func(name string, tt *ui.Tester) {
		if dir := os.Getenv("TOSKR_SHOT_DIR"); dir != "" {
			m := tt.Image()
			out := image.NewRGBA(m.Bounds())
			draw.Draw(out, out.Bounds(), image.NewUniform(color.RGBA{120, 126, 134, 255}), image.Point{}, draw.Src) // 舞台那块是空的，垫一层灰
			draw.Draw(out, out.Bounds(), m, m.Bounds().Min, draw.Over)
			w, err := os.Create(filepath.Join(dir, name+".png"))
			if err != nil {
				t.Fatal(err)
			}
			defer w.Close()
			_ = png.Encode(w, out)
		}
	}
	t.Cleanup(func() { setLanguage("zh", nil) })
	for _, lang := range []string{"zh", "en"} {
		a.patchSettings(func(s *store.Settings) { s.Language = lang })
		setLanguage(lang, nil)
		for _, dark := range []bool{false, true} {
			fuseSysDark = func() bool { return dark }
			shot := ui.NewTester(a.fuseFrameView, 900, 560)
			shot.SetScale(2)
			settled(shot, dark)
			shoot("fill-over-"+lang+map[bool]string{true: "-dark", false: "-light"}[dark], shot)
		}
	}
	setLanguage("zh", nil)
	cell("Claude · 空闲")
	settled(tt, false)
	if !tt.HasText("这就是当前窗口") {
		t.Fatalf("拖回当前窗口要说明：%v", tt.Texts())
	}
	fillAt = ui.Point{X: -9, Y: -9}
	a.fuseFill(f, fillSlot(a, 8), "一段话")
	core.WaitIdle()
	settled(tt, false)
	if f.fill.over != "" || sys.value != "一段话" || !fillSlot(a, 8).filled {
		t.Fatal("拖完应收起提示、留下记号")
	}
	for _, dark := range []bool{false, true} {
		shot := ui.NewTester(a.fuseFrameView, 900, 560)
		shot.SetScale(2)
		settled(shot, dark)
		shoot("fill-mark"+map[bool]string{true: "-dark", false: "-light"}[dark], shot)
	}
}

// 从舞台按着鼠标停到图标上、应用却没开始拖：说怎么做。选字划过头、每个应用说过一次的，不打扰。
func TestFuseStuckTip(t *testing.T) {
	a, sys, _, tt := fillTest(t)
	f := a.fuse
	settled(tt, false)
	cell, ok := tt.Find("Cursor · 2 个窗口 · 空闲")
	if !ok {
		t.Fatal(tt.Texts())
	}
	on := mygo.Point{X: int(cell.X + cell.W/2), Y: int(cell.Y + cell.H/2)}
	oSeq, oCatch, oTypes, oNow := fuseDragSeq, fuseCatch, fuseDragTypes, fuseNow
	seq, down, at, now := 5, false, mygo.Point{}, time.Unix(1_800_000_000, 0)
	fuseDragSeq, fuseCatch, fuseDragTypes = func() int { return seq }, func(*fusion, bool) {}, func() []string { return nil }
	fuseNow = func() time.Time { return now }
	fuseMouseDown = func() bool { return down }
	fuseCursor = func() mygo.Point { return mygo.Point{X: f.frame.X + at.X, Y: f.frame.Y + at.Y} }
	t.Cleanup(func() { fuseDragSeq, fuseCatch, fuseDragTypes, fuseNow = oSeq, oCatch, oTypes, oNow })
	tick := func(d time.Duration) { now = now.Add(d); a.fuseCatchTick() }
	drag := func(hold, dwell time.Duration, end mygo.Point, system bool) string {
		a.hudText = ""
		down = false
		tick(100 * time.Millisecond)
		down, at = true, mygo.Point{X: 400, Y: 200}
		tick(0)
		if system {
			seq++
		}
		at.X -= 50
		tick(hold)
		at = end
		tick(100 * time.Millisecond)
		tick(dwell)
		down = false
		tick(10 * time.Millisecond)
		return a.hudText
	}
	const quick, held, stay = 100 * time.Millisecond, 600 * time.Millisecond, 500 * time.Millisecond
	reset := func() { f.fill.told, f.fill.drags = nil, nil }
	if got := drag(quick, stay, on, false); !strings.Contains(got, "先按住") {
		t.Fatalf("马上就动：应教先按住：%q", got)
	}
	if got := drag(quick, stay, on, false); got != "" {
		t.Fatalf("同一个应用说过了：%q", got)
	}
	if got := drag(held, stay, on, false); !strings.Contains(got, "Claude 的文字拖不出来") || !strings.Contains(got, a.captureKeyLabel()) {
		t.Fatalf("按够了还没拖起来：应说拖不出来、给另一条路：%q", got)
	}
	reset()
	for name, got := range map[string]string{
		"划过就松手": drag(held, 50*time.Millisecond, on, false), "松在图标外": drag(held, stay, mygo.Point{X: 20, Y: f.frame.Height - 5}, false), "没到左栏": drag(held, stay, mygo.Point{X: 200, Y: 200}, false),
	} {
		if got != "" {
			t.Fatalf("%s：不该提示：%q", name, got)
		}
	}
	if got := drag(held, stay, on, true); got != "" { // 拖起来了
		t.Fatalf("拖起来了不该提示：%q", got)
	}
	if got := drag(held, stay, on, false); !strings.Contains(got, "先按住") {
		t.Fatalf("它拖得出来，这次只是没按在选中的文字上：%q", got)
	}
	reset()
	sys.front = macos.FrontApp{PID: 77, BundleID: "com.example.other"}
	if got := drag(held, stay, on, false); got != "" {
		t.Fatalf("按的是别的应用的窗口：%q", got)
	}
}

// 两句提示在气泡里放得下。
func TestFuseStuckTipShot(t *testing.T) {
	dir := os.Getenv("TOSKR_SHOT_DIR")
	if dir == "" {
		t.Skip("只在要截图时跑")
	}
	a, _, _, _ := fillTest(t)
	f := a.fuse
	t.Cleanup(func() { langEN.Store(false) })
	for _, en := range []bool{false, true} {
		langEN.Store(en)
		for _, held := range []time.Duration{0, time.Second} {
			f.fill.told, f.fill.held, f.fill.on, f.fill.onAt = nil, held, "x", fuseNow().Add(-time.Second)
			a.fuseStuckTip(f)
			for _, dark := range []bool{false, true} {
				v := ui.NewTester(a.hudView, hudW, hudH)
				settled(v, dark)
				save(t, filepath.Join(dir, fmt.Sprintf("stuck-en%v-%v-dark%v.png", en, held, dark)), v.Image())
			}
		}
	}
}
