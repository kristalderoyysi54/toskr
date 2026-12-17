package main

import (
	"image"
	"image/color"
	"os"
	"path/filepath"
	"slices"
	"testing"
	"time"

	"github.com/egoist/mygo"
	"github.com/egoist/mygo/ui"
)

// 侧栏在右 / 在左 / 没开：fuseHug 与 fuseStage 互为逆运算（外框改大小、跟着窗口重新围时不会一拍漂一个侧栏宽），
// 侧栏夹在舞台与侧脊（或左栏）之间，各留一道缝、不和舞台重叠。
func TestFuseFocusGeometry(t *testing.T) {
	t.Cleanup(func() { fuseFocusGeoAt.Store(nil) })
	owner := &fusion{}
	for _, tc := range []struct {
		name string
		geo  *fuseFocusGeo
	}{{"没开", nil}, {"在右", &fuseFocusGeo{inset: 200, owner: owner}}, {"在左", &fuseFocusGeo{inset: 200, left: true, owner: owner}}} {
		t.Run(tc.name, func(t *testing.T) {
			fuseFocusGeoAt.Store(tc.geo)
			win := mygo.Rectangle{X: 300, Y: 120, Width: 900, Height: 640}
			hug := fuseHug(win.X, win.Y, win.Width, win.Height)
			if got := fuseOnScreen(hug, fuseStage(hug.Width, hug.Height)); got != win {
				t.Fatalf("围住窗口的外框里，舞台应正好是窗口 %+v，实际 %+v", win, got)
			}
			st, slot := fuseStage(hug.Width, hug.Height), fuseFocusSlot(hug.Width, hug.Height)
			switch {
			case tc.geo == nil:
				if slot.Width != 0 || hug.Width != win.Width+fuseRailW+fuseGap+fuseSpineW+fusePad {
					t.Fatalf("没开焦点时不应有侧栏、外框不加宽 %+v %+v", slot, hug)
				}
			case tc.geo.left:
				if slot.X != fuseRailW || slot.X+slot.Width+fuseGap != st.X {
					t.Fatalf("侧栏在左应紧挨左栏、和舞台隔一道缝：侧栏 %+v 舞台 %+v", slot, st)
				}
			default:
				spine := fuseSpineSlot(hug.Width, hug.Height)
				if st.X+st.Width+fuseGap != slot.X || slot.X+slot.Width+fuseGap != spine.X {
					t.Fatalf("侧栏在右应夹在舞台与侧脊之间：舞台 %+v 侧栏 %+v 侧脊 %+v", st, slot, spine)
				}
			}
			if tc.geo != nil && (slot.Width != tc.geo.inset-fuseGap || slot.Height != st.Height) {
				t.Fatalf("侧栏宽应是让出的宽度减缝、和舞台一样高 %+v", slot)
			}
		})
	}
	owner.done.Store(true)
	fuseFocusGeoAt.Store(&fuseFocusGeo{inset: 200, owner: owner})
	if inset, _ := fuseFocusInset(); inset != 0 {
		t.Fatal("融合结束后侧栏几何应失效")
	}
}

func focusTestApp(t *testing.T) (*app, *fakeFuseHost) {
	t.Helper()
	a, h := splitTestApp(t) // 两扇：7 Cursor、8 Claude，当前是 8
	t.Cleanup(func() { fuseFocusGeoAt.Store(nil) })
	return a, h
}

// 开：外框不动，舞台让出侧栏，当前窗口和其余窗口都摆成新舞台的大小，之后连跑多拍不漂；换边：舞台平移到侧栏另一边；
// 关：舞台收回整块，窗口铺回去。换边记进设置。
func TestFuseFocusToggle(t *testing.T) {
	a, h := focusTestApp(t)
	f := a.fuse
	frame, full := f.frame, f.stage
	a.fuseFocusToggle("测试")
	inset := fuseFocusStripW(frame.Width) + fuseGap
	fuseTicks(a, 12)
	want := full
	want.W -= float64(inset)
	if f.focus == nil || f.resize != nil || f.frame != frame || f.stage != want {
		t.Fatalf("开焦点后外框应不动、舞台让出 %d：外框 %+v 舞台 %+v", inset, f.frame, f.stage)
	}
	for _, s := range f.slots {
		if got := h.wins[s.ID].win.Frame; got != f.stage {
			t.Fatalf("窗口 %d 应摆成新舞台 %+v，实际 %+v", s.ID, f.stage, got)
		}
	}
	a.fuseFocusFlip("测试")
	fuseTicks(a, 12)
	left := want
	left.X += float64(inset)
	if f.focus == nil || !f.focus.left || f.frame != frame || f.stage != left || h.wins[f.cur.ID].win.Frame != left {
		t.Fatalf("换到左边后舞台应右移 %d：舞台 %+v 窗口 %+v", inset, f.stage, h.wins[f.cur.ID].win.Frame)
	}
	if !a.store.Settings().FuseFocusLeft {
		t.Fatal("换边应记进设置")
	}
	a.fuseFocusToggle("测试")
	fuseTicks(a, 12)
	if f.focus != nil || f.frame != frame || f.stage != full || h.wins[f.cur.ID].win.Frame != full {
		t.Fatalf("关焦点后舞台应收回整块 %+v，实际 %+v", full, f.stage)
	}
	a.fuseFocusToggle("测试")
	if f.focus == nil || !f.focus.left {
		t.Fatal("再开应按上次的边（左）")
	}
}

// 应用不肯变窄（最小宽度）：外框按它的宽度重新围、被撑出屏幕时退回开之前的样子（两边都一样）并提示；
// 外框太窄、并排的几扇放不下时一开始就不开；命令在别的手势进行中时不动。
func TestFuseFocusRefused(t *testing.T) {
	for _, left := range []bool{false, true} {
		t.Run(map[bool]string{false: "在右", true: "在左"}[left], func(t *testing.T) {
			a, h := focusTestApp(t)
			f := a.fuse
			frame, full := f.frame, f.stage
			for _, s := range f.slots {
				h.wins[s.ID].minW = f.stage.W - 20
			}
			a.fuseFocusSet(f, true, left, "测试")
			fuseTicks(a, 12)
			if f.focus != nil || f.frame != frame || f.stage != full || !fuseInside(f.frame, fuseTestWork) {
				t.Fatalf("撑出屏幕后应退回：焦点 %v 外框 %+v（原 %+v）", f.focus != nil, f.frame, frame)
			}
			if got := h.wins[f.cur.ID].win.Frame; got != full {
				t.Fatalf("窗口应回到整块舞台 %+v，实际 %+v", full, got)
			}
			if inset, _ := fuseFocusInset(); inset != 0 {
				t.Fatal("退回后不应再让出侧栏")
			}
		})
	}

	a, h := focusTestApp(t)
	f := a.fuse
	narrow := f.frame
	narrow.Width = fuseRailW + fuseGap + fuseSpineW + fusePad + 168 + fuseGap + fuseFocusMinStage + 30
	a.fuseMoveTo(narrow)
	if !a.fuseFocusSet(f, true, false, "测试") || f.focus == nil {
		t.Fatal("舞台让出侧栏后还有最小宽度时应能开")
	}
	a.fuseFocusSet(f, false, false, "测试")
	fuseTicks(a, 12)
	narrow.Width -= 40 // 窄外框上侧栏取下限 168
	a.fuseMoveTo(narrow)
	if a.fuseFocusSet(f, true, false, "测试") || f.focus != nil {
		t.Fatal("外框放不下侧栏 + 最小舞台时不应开")
	}
	if inset, _ := fuseFocusInset(); inset != 0 || f.stage != fuseRectOf(fuseOnScreen(narrow, fuseStage(narrow.Width, narrow.Height))) {
		t.Fatal("没开成时几何应保持原样")
	}
	fuseMouseDown = func() bool { return true } // 正按着鼠标拖别的东西
	a.fuseMoveTo(fuseFrameRectOrFail(t))
	a.fuseFocusCommand()
	fuseMouseDown = func() bool { return false }
	if f.focus != nil {
		t.Fatal("按着鼠标时命令不应开焦点")
	}
	_ = h
}

func fuseFrameRectOrFail(t *testing.T) mygo.Rectangle {
	t.Helper()
	fr, ok := fuseFrameRect(fuseTestWork)
	if !ok {
		t.Fatal("测试屏幕应放得下融合框")
	}
	return fr
}

// hoverFocusStrip：指针停到焦点侧栏上。外框收不到洞里的指针，侧栏的悬停靠 fuseFocusTick 轮询 fuseCursor。
func hoverFocusStrip(t *testing.T, a *app, tt *ui.Tester) {
	t.Helper()
	f := a.fuse
	r := fuseFocusSlot(f.frame.Width, f.frame.Height)
	if r.Width == 0 {
		t.Fatal("焦点模式没开")
	}
	x, y := r.X+r.Width/2, r.Y+r.Height/2
	fuseCursor = func() mygo.Point { return mygo.Point{X: f.frame.X + x, Y: f.frame.Y + y} }
	tt.Move(float32(x), float32(y))
	a.fuseFocusTick(f)
	settled(tt, false)
}

// 侧栏列出不在舞台上的窗口；点一张换它上舞台，刚换下来的排进侧栏。左栏按钮、侧栏 ✕ 开关，⇄ 换边。
// 侧栏顶上不写标题和计数；⇄、✕ 只在指针停在侧栏上、或键盘焦点在侧栏里时出现（用户 2026-12-16）。
func TestFuseFocusStrip(t *testing.T) {
	a, h := focusTestApp(t)
	f := a.fuse
	tt := ui.NewTester(a.fuseFrameView, f.frame.Width, f.frame.Height)
	settled(tt, false)
	click := func(label string) {
		t.Helper()
		if err := tt.Click(label); err != nil {
			t.Fatal(err, label, tt.Texts())
		}
		settled(tt, false)
		fuseTicks(a, 3)
		settled(tt, false)
	}
	hoverViewMenu(t, a, tt)
	click("焦点模式")
	if f.focus == nil || len(f.focusList()) != 1 || f.focusList()[0].ID != 7 {
		t.Fatal("左栏分段条应开焦点，侧栏只列不在舞台上的 7")
	}
	header := func() bool {
		_, flip := tt.Find("侧栏换到左边")
		_, exit := tt.Find("退出焦点模式")
		if flip != exit {
			t.Fatalf("⇄、✕ 应同进同出：⇄ %v ✕ %v", flip, exit)
		}
		return flip
	}
	if header() || tt.HasText("其余窗口") {
		t.Fatalf("指针不在侧栏上：顶上不出 ⇄、✕，也不写标题 %v", tt.Texts())
	}
	hoverFocusStrip(t, a, tt)
	if !header() {
		t.Fatalf("指针停在侧栏上应出 ⇄、✕：%v", tt.Texts())
	}
	fuseCursor = func() mygo.Point { return mygo.Point{X: -5000, Y: -5000} } // 指针离开
	tt.Move(-50, -50)
	a.fuseFocusTick(f)
	settled(tt, false)
	if header() {
		t.Fatal("指针离开侧栏后 ⇄、✕ 收起")
	}
	for range 30 { // 键盘焦点走进侧栏也出
		if tt.Focused("Cursor · 空闲") {
			break
		}
		tt.Key(0, ui.KeyTab)
		tt.Frame()
	}
	settled(tt, false)
	if !tt.Focused("Cursor · 空闲") || !header() {
		t.Fatalf("键盘焦点在侧栏里时应出 ⇄、✕：focused=%v %v", tt.Focused("Cursor · 空闲"), tt.Texts())
	}
	hoverFocusStrip(t, a, tt)
	click("Cursor · 空闲")
	if f.cur.ID != 7 || len(f.focusList()) != 1 || f.focusList()[0].ID != 8 {
		t.Fatalf("点侧栏应换 7 上舞台、8 排进侧栏，当前 %d", f.cur.ID)
	}
	if got := h.wins[7].win.Frame; got != f.stage {
		t.Fatalf("换上舞台的窗口应是舞台大小 %+v，实际 %+v", f.stage, got)
	}
	click("侧栏换到左边")
	if f.focus == nil || !f.focus.left {
		t.Fatal("⇄ 应把侧栏换到左边")
	}
	hoverFocusStrip(t, a, tt) // 侧栏换了边，指针跟过去
	click("退出焦点模式")
	if f.focus != nil {
		t.Fatal("侧栏 ✕ 应退出焦点模式")
	}
	if _, ok := tt.Find("窗口总览"); ok {
		t.Fatal("从分段条选过「焦点」，左栏按钮应换成焦点")
	}
	hoverViewMenu(t, a, tt)
	click("打开窗口总览")
	click("焦点模式")
	if f.focus == nil || f.overview != nil {
		t.Fatal("总览标题栏的焦点开关应收起总览、开焦点模式")
	}
}

// 侧栏缩略图不按状态描边（有更新 / 需要你处理只落在下面的胶囊上）；描边只在悬停、键盘焦点时出（用户 2026-12-16）。
func TestFuseFocusCardRing(t *testing.T) {
	a, _ := focusTestApp(t)
	f := a.fuse
	a.fuseFocusToggle("测试")
	fuseTicks(a, 12)
	f.badges = map[int32]fuseBadge{42: {news: true}} // 侧栏里的 Cursor 有更新
	tt := ui.NewTester(a.fuseFrameView, f.frame.Width, f.frame.Height)
	settled(tt, false)
	r, ok := tt.Find("Cursor · 有更新")
	if !ok || !slices.Contains(tt.Texts(), "有更新") {
		t.Fatalf("侧栏卡片下面应有「有更新」胶囊：%v", tt.Texts())
	}
	x := int(r.X + r.W/2)
	ground := pxAt(tt, f.frame.Width, x, int(r.Y)-3)
	edge := func() ui.Color { return pxAt(tt, f.frame.Width, x, int(r.Y)+1) }
	if got := edge(); got != ground {
		t.Fatalf("有更新的缩略图不该描边：边上 %v 外框 %v", got, ground)
	}
	tt.Move(r.X+r.W/2, r.Y+r.H/2)
	settled(tt, false)
	if edge() == ground {
		t.Fatal("悬停的卡片应出描边")
	}
}

// 缩略图只按事件取：开启时取侧栏里的每扇，之后不定时取；换下舞台的那扇、状态变了的那扇（隔够时间）再取；撤了录屏授权不留旧图。
func TestFuseFocusGrabEvents(t *testing.T) {
	a, _ := focusTestApp(t)
	f := a.fuse
	now := fuseNow()
	fuseNow = func() time.Time { return now }
	prev := fuseOverviewImage
	t.Cleanup(func() { fuseOverviewImage = prev })
	allowed := true
	fuseCanCapture = func() bool { return allowed }
	calls := map[uint32]int{}
	fuseOverviewImage = func(id uint32, _ int32) (*image.NRGBA, string) {
		calls[id]++
		return image.NewNRGBA(image.Rect(0, 0, 4, 3)), ""
	}
	a.fuseFocusToggle("测试")
	fuseTicks(a, 3)
	if calls[7] != 1 || calls[8] != 0 || f.focus.thumbs[f.slots[0]] == nil {
		t.Fatalf("开启后应只取侧栏里的 7 一次：%v", calls)
	}
	now = now.Add(time.Minute)
	fuseTicks(a, 30)
	if calls[7] != 1 || calls[8] != 0 {
		t.Fatalf("没有事件时不应再取：%v", calls)
	}
	a.fuseSwitch(f.slots[0])
	fuseTicks(a, 3)
	if f.cur.ID != 7 || calls[8] != 1 || calls[7] != 1 {
		t.Fatalf("换下舞台的 8 应取一次，上舞台的 7 不取：%v", calls)
	}
	f.badges = map[int32]fuseBadge{43: {news: true}} // 8 有了新消息
	fuseTicks(a, 3)
	if calls[8] != 1 {
		t.Fatalf("状态变化离上次取图不到 %v 时先不取：%v", fuseFocusGrabGap, calls)
	}
	now = now.Add(fuseFocusGrabGap)
	fuseTicks(a, 3)
	if calls[8] != 2 {
		t.Fatalf("状态变了的 8 隔够时间应再取一次：%v", calls)
	}
	allowed = false
	fuseTicks(a, 1)
	if len(f.focus.thumbs) != 0 {
		t.Fatal("撤了录屏授权应清掉缩略图")
	}
}

// 焦点侧栏在右 / 在左、浅色 / 深色的样子（目检用）。
func TestFuseFocusShots(t *testing.T) {
	dir := os.Getenv("TOSKR_SHOT_DIR")
	if dir == "" {
		t.Skip("set TOSKR_SHOT_DIR")
	}
	for _, dark := range []bool{false, true} {
		for _, left := range []bool{false, true} {
			a, _, h, _ := fuseTestApp(t)
			t.Cleanup(func() { fuseFocusGeoAt.Store(nil) })
			a.fuseEnterTarget()
			for i, name := range []string{"Claude", "Codex", "Grok", "Ghostty"} {
				fuseAddWin(a, h, uint32(8+i), int32(43+i), name, fuseWinB)
				a.fuseEnterTarget()
			}
			f := a.fuse
			a.fuseSwitch(f.slots[0])
			fuseTicks(a, fuseSettleTicks)
			f.agents.sess = map[string]*fuseSess{"claude:a": {pid: 500, state: fuseRun}, "codex:b": {pid: 501, state: fuseAsk}}
			f.agents.owner = map[int32]int32{500: 44, 501: 46}
			f.agents.bind(f.slots)
			f.badges = map[int32]fuseBadge{45: {news: true}}
			a.fuseFocusSet(f, true, left, "截图")
			fuseTicks(a, 12)
			colors := []color.NRGBA{{0xf4, 0xf1, 0xea, 255}, {0x22, 0x24, 0x2b, 255}, {0xe8, 0xee, 0xf8, 255}, {0x12, 0x12, 0x14, 255}}
			for i, s := range f.focusList() {
				img := image.NewNRGBA(image.Rect(0, 0, 220, 150))
				for y := range 150 {
					for x := range 220 {
						c := colors[i%len(colors)]
						if y < 14 || (y > 30 && y%18 < 6 && x > 16 && x < 120+i*20) {
							c = color.NRGBA{c.R ^ 0x40, c.G ^ 0x40, c.B ^ 0x40, 255}
						}
						img.SetNRGBA(x, y, c)
					}
				}
				f.focus.thumbs[s] = ui.NewBitmap(img)
			}
			f.cur.tint, f.cur.tinted = map[bool]ui.Color{false: ui.RGB(0xf2, 0xef, 0xe7), true: ui.RGB(0x1d, 0x1d, 0x20)}[dark], true
			tt := ui.NewTester(a.fuseFrameView, f.frame.Width, f.frame.Height)
			settled(tt, dark)
			name := "fuse-focus-" + map[bool]string{false: "right", true: "left"}[left] + "-" + map[bool]string{false: "light", true: "dark"}[dark] + ".png"
			save(t, filepath.Join(dir, name), tt.Image())
			r := fuseFocusSlot(f.frame.Width, f.frame.Height) // 指针停在侧栏第一张卡上：顶上出 ⇄、✕，那张卡出描边
			x, y := r.X+r.Width/2, r.Y+90
			fuseCursor = func() mygo.Point { return mygo.Point{X: f.frame.X + x, Y: f.frame.Y + y} }
			tt.Move(float32(x), float32(y))
			a.fuseFocusTick(f)
			settled(tt, dark)
			save(t, filepath.Join(dir, "fuse-focus-hover-"+name[len("fuse-focus-"):]), tt.Image())
			fuseCursor = func() mygo.Point { return mygo.Point{X: -5000, Y: -5000} }
			tt.Move(-50, -50)
			a.fuseFocusTick(f)
			hoverViewMenu(t, a, tt) // 左栏视图按钮悬停展开的「总览 | 焦点」
			save(t, filepath.Join(dir, "fuse-viewmenu-"+name[len("fuse-focus-"):]), tt.Image())
			f.closeViewMenu()
			a.fuseViewPick = fuseViewFocus // 选过「焦点」后：按钮换成焦点图标、铺选中底
			settled(tt, dark)
			save(t, filepath.Join(dir, "fuse-viewbtn-"+name[len("fuse-focus-"):]), tt.Image())
			if !left {
				a.fuseToggleOverview(f) // 总览开着时：标题栏的「退出焦点」、侧栏在总览旁边
				settled(tt, dark)
				save(t, filepath.Join(dir, "fuse-focus-overview-"+map[bool]string{false: "light", true: "dark"}[dark]+".png"), tt.Image())
			}
		}
	}
}

// 并排开着时开焦点：各扇在变窄的舞台里重新排开，侧栏不列并排里的窗口。
func TestFuseFocusSplit(t *testing.T) {
	a, h := focusTestApp(t)
	f := a.fuse
	a.fuseStartSplit(f, f.slots[0], f.slots[1])
	fuseTicks(a, 12)
	if f.split.count() != 2 {
		t.Fatal("准备：应在两扇并排")
	}
	full := f.stage
	a.fuseFocusToggle("测试")
	fuseTicks(a, 12)
	if f.focus == nil || f.split.count() != 2 || len(f.focusList()) != 0 || f.stage.W >= full.W {
		t.Fatalf("开焦点后应仍并排、舞台变窄、侧栏为空：舞台 %+v", f.stage)
	}
	right := f.stage.X + f.stage.W
	for i, s := range f.split.slots {
		fr := h.wins[s.ID].win.Frame
		if fr != f.split.frames[i] || fr.X < f.stage.X-1 || fr.X+fr.W > right+1 {
			t.Fatalf("并排第 %d 扇应排在变窄的舞台里 %+v，实际 %+v", i, f.stage, fr)
		}
	}
}

// 并排时：窄到每扇放不下 fuseSplitPaneMin 就不开；开了以后哪扇不肯变窄、伸出舞台，退回开之前。
func TestFuseFocusSplitRefused(t *testing.T) {
	a, h := focusTestApp(t)
	f := a.fuse
	a.fuseStartSplit(f, f.slots[0], f.slots[1])
	fuseTicks(a, 12)
	frame, full := f.frame, f.stage
	for _, s := range f.split.slots {
		h.wins[s.ID].minW = 600
	}
	a.fuseFocusToggle("测试")
	fuseTicks(a, 12)
	if f.focus != nil || f.frame != frame || f.stage != full || f.split.count() != 2 {
		t.Fatalf("并排放不下时应退回：焦点 %v 外框 %+v 舞台 %+v", f.focus != nil, f.frame, f.stage)
	}
	right := full.X + full.W
	for i, s := range f.split.slots {
		if fr := h.wins[s.ID].win.Frame; fr.X < full.X-1 || fr.X+fr.W > right+1 {
			t.Fatalf("退回后第 %d 扇应回到整块舞台里 %+v", i, fr)
		}
	}
	narrow := f.frame
	narrow.Width = fuseRailW + fuseGap + fuseSpineW + fusePad + 168 + fuseGap + 2*fuseSplitPaneMin + fuseSplitGap - 20 // 窄外框上侧栏取下限 168
	a.fuseMoveTo(narrow)
	if a.fuseFocusSet(f, true, false, "测试") || f.focus != nil {
		t.Fatal("每扇不到 fuseSplitPaneMin 宽时不应开")
	}
}
