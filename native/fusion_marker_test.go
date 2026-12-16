package main

import (
	"bytes"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/egoist/mygo"
	"github.com/egoist/mygo/ui"
	"github.com/toskr/native/internal/core"
	"github.com/toskr/native/internal/macos"
	"github.com/toskr/native/internal/store"
)

func TestFuseMatchRanges(t *testing.T) {
	for _, x := range []struct{ pattern, input, want string }{
		{"架构|框架", "什么架构，哪个框架？", "架构,框架"},
		{"(?i)fail", strings.Repeat("好", 270) + "fail FAIL", "fail,FAIL"},
		{"^--- FAIL: (Test.*)", " --- FAIL: TestFoo  ", "--- FAIL: TestFoo"},
		{"测试$", "测试" + strings.Repeat("一", 200) + "测试", "测试"},
		{"(?i)foo", "unmatched", ""},
	} {
		m := fuseMatches(regexp.MustCompile(x.pattern), x.input)
		var got []string
		for _, r := range m.ranges {
			got = append(got, m.excerpt[r[0]:r[1]])
		}
		if strings.Join(got, ",") != x.want {
			t.Fatal(m, got)
		}
	}
}

func TestFuseMarkerScope(t *testing.T) {
	a, tt, _ := fuseToolsFixture(t)
	f := a.fuse
	run := fuseActivate(t, a, sampleAnswerRule(a), nil)
	run.primed = true
	a.fuseConsider(run, "架构？")
	before := f.inputRegions()
	toolsClick(t, tt, "框选范围")
	b := f.markFrame()
	if f.tools.picking == nil || !slices.Contains(f.inputRegions(), b) || f.open {
		t.Fatal("框选入口未接管鼠标", b)
	}
	frame := ui.NewTester(a.fuseFrameView, f.frame.Width, f.frame.Height)
	frame.Frame()
	drag := func(x, y, u, v float32) {
		x += float32(b.X)
		y += float32(b.Y)
		u += float32(b.X)
		v += float32(b.Y)
		frame.Press(x, y)
		frame.Move(u, v)
		frame.Release(u, v)
		frame.Frame()
	}
	drag(100, 115, 450, 162)
	if q := f.tools.picking.box; q.W != 350 || q.H != 47 || q.X != 100 {
		t.Fatalf("选区不一致 %+v", q)
	}
	drag(450, 162, 510, 180)
	drag(200, 145, 210, 155)
	if q := f.tools.picking.box; q.W != 410 || q.H != 65 || q.X != 110 {
		t.Fatalf("调整未生效 %+v", q)
	}
	toolsClick(t, frame, "使用范围")
	run = f.tools.runs[run.rule.ID]
	if f.tools.picking != nil || !slices.Equal(before, f.inputRegions()) || run.rule.Area.W == 0 || run.pending != nil || run.primed || !f.open || !f.tools.visible {
		t.Fatal("确认后没有恢复穿透、重置基线或返回右栏")
	}
	old := run.rule.Area
	toolsClick(t, tt, "调整范围")
	frame.Frame()
	drag(650, 120, 780, 240)
	toolsClick(t, frame, "取消框选")
	if old != f.tools.runs[run.rule.ID].rule.Area {
		t.Fatal("取消改变了范围")
	}
	run.content = macos.Rect(old)
	run.primed = true
	frame.Frame()
	if !frame.HasText("1  ·  正在监听") {
		t.Fatal(frame.Texts())
	}
	a.fuseSetOpen(false)
	a.fuseConsider(run, "接口架构？")
	frame.Frame()
	if !frame.HasText("1  ·  已匹配") {
		t.Fatal(frame.Texts())
	}
	a.fuseToolsOpen(false)
	frame.Frame()
	if !frame.HasText("1  ·  待确认") {
		t.Fatal(frame.Texts())
	}
	toolsClick(t, tt, "暂停")
	frame.Frame()
	if !frame.HasText("1  ·  暂停监听") || len(f.tools.runs) != 0 || !slices.Equal(before, f.inputRegions()) {
		t.Fatal(frame.Texts())
	}
	f.parked = true
	frame.Frame()
	if frame.HasText("1  ·  暂停监听") {
		t.Fatal("后台残留标记")
	}
}

func TestFuseMarkerBreathing(t *testing.T) {
	a, _, _ := fuseToolsFixture(t)
	oldScheme := curScheme
	t.Cleanup(func() { curScheme = oldScheme })
	curScheme = "sakura"
	f := a.fuse
	f.frame = mygo.Rectangle{Width: 400, Height: 160}
	f.see(macos.Rect{W: 400, H: 160})
	rule := store.FusionRule{Kind: fuseArea, Pattern: "FAIL", Area: store.FusionRect{X: .1, Y: .4, W: .8, H: .3}}
	run := fuseActivate(t, a, rule, nil)
	regions := f.inputRegions()
	builds := 0
	view := ui.NewTesterWith(func(c *ui.Context) {
		builds++
		k := tok(c)
		ui.Box(c).Absolute().Fill().Background(k.card)
		a.fuseMarkView(c, k, f)
	}, 400, 160, ui.TesterOptions{Now: time.Unix(0, 0)})
	check := func(label string, moving bool) {
		t.Helper()
		view.Frame()
		if !view.HasText("1  ·  " + label) {
			t.Fatal(view.Texts())
		}
		before, n := slices.Clone(view.Image().Pix), builds
		view.Advance(1500 * time.Millisecond)
		changed := !bytes.Equal(before, view.Image().Pix)
		if changed != moving || builds != n {
			t.Fatalf("%s 动效异常或重复构建视图，期望动效 %v，构建次数 %d", label, moving, builds-n)
		}
		if !slices.Equal(f.inputRegions(), regions) || run.rule.Area != rule.Area || view.Image().RGBAAt(200, 88) != view.Image().RGBAAt(200, 130) {
			t.Fatal("改变了穿透区、监听范围或覆盖正文")
		}
	}
	check("正在连接", false)
	run.primed = true
	check("正在监听", true)
	if got := a.fuseMarkers(schemed(lightTokens), f)[0].ink; got != fuseBlue(lightTokens) {
		t.Fatal("亮色监听框应保留蓝色", got)
	}
	view.SetDark(true)
	check("正在监听", true)
	if got := a.fuseMarkers(schemed(darkTokens), f)[0].ink; got != fuseBlue(darkTokens) {
		t.Fatal("深色监听框应保留蓝色", got)
	}
	view.SetPreferences(ui.Preferences{ReduceMotion: true})
	check("正在监听", false)
	view.SetPreferences(ui.Preferences{})
	run.pending = &fuseSuggestion{}
	check("已匹配", false)
	run.pending = nil
	run.receipt = &fuseReceipt{waiting: true}
	check("等待网页结果", false)
	run.receipt = nil
	a.fusePauseRule(run)
	check("暂停监听", false)
	a.fuseResumeRule(run.rule)
	f.tools.runs[run.rule.ID].primed = true
	check("正在监听", true)
}

func TestFuseMarkerSplit(t *testing.T) {
	a, _, _ := fuseToolsFixture(t)
	f := a.fuse
	f.frame.X = -1500
	f.split = &fuseSplit{slots: []*fuseSlot{{}, f.cur}, shares: []float64{.5, .5}, frames: []macos.Rect{{X: -1440, W: 500, H: 600}, {X: -934, Y: 60, W: 820, H: 600}}}
	b := f.markFrame()
	if b.X != 566 || b.Width != 820 {
		t.Fatal(b)
	}
	if area := scopeBox(macos.Rect{X: .5, Y: .2, W: .25, H: .1}, b); area.X != 410 || area.W != 205 || area.Y != 120 || area.H != 60 {
		t.Fatal(area)
	}
}

func TestFuseMarkerRead(t *testing.T) {
	a, _, now := fuseToolsFixture(t)
	f := a.fuse
	limit := macos.Rect{X: .2, Y: .3, W: .5, H: .3}
	rule := sampleAnswerRule(a)
	rule.Area = store.FusionRect(limit)
	r := fuseActivate(t, a, rule, nil)
	prev := fuseReadAI
	t.Cleanup(func() { fuseReadAI = prev })
	sample := "旧的架构？"
	fuseReadAI = func(_ int32, _ uint32, _ macos.Rect, _ bool, areas []macos.FusionArea) (string, bool) {
		area := &areas[0]
		if area.Limit != limit {
			t.Fatal("未传递区域")
		}
		area.Content = limit
		area.Lines = []string{sample}
		return "错误架构？", true
	}
	front := macos.FrontApp{PID: f.cur.PID, BundleID: f.cur.Bundle}
	a.fuseToolsTick(front)
	if r.pending != nil || r.content != limit {
		t.Fatal("历史或框外选文触发")
	}
	sample = "新的架构？"
	*now = now.Add(2 * time.Second)
	a.fuseToolsTick(front)
	if r.pending == nil || r.pending.excerpt != sample {
		t.Fatal(r.pending)
	}
}

func TestFuseMarkerShots(t *testing.T) {
	dir := os.Getenv("TOSKR_SHOT_DIR")
	if dir == "" {
		t.Skip("set TOSKR_SHOT_DIR")
	}
	for _, dark := range []bool{false, true} {
		a, tt, _ := fuseToolsFixture(t)
		tt.SetDark(dark)
		saveShot := func(view *ui.Tester, name string) {
			view.Frame()
			view.Advance(time.Second)
			view.Frame()
			save(t, filepath.Join(dir, name+"-"+map[bool]string{true: "dark", false: "light"}[dark]+".png"), view.Image())
		}
		f := a.fuse
		f.frame = mygo.Rectangle{X: 10, Y: 32, Width: 620, Height: 370}
		f.stage = fuseRectOf(fuseOnScreen(f.frame, fuseStage(f.frame.Width, f.frame.Height)))
		f.see(f.stage)
		box := macos.Rect{X: 80 / f.stage.W, Y: 132 / f.stage.H, W: 316 / f.stage.W, H: 48 / f.stage.H}
		frame := ui.NewTester(func(c *ui.Context) {
			k := tok(c)
			ui.Box(c).Absolute().Fill().Background(k.card)
			if f.cur.Bundle == fuseAlma {
				text(c, "Alma   /   Herdr", 14, 20, 600, k.muted).Absolute().Top(56).Left(82)
				text(c, "$ go test ./...\n    build FAIL · ERROR in TestLayout", 13, 21, 400, k.fg).Font(fontMono).Absolute().Top(102).Left(82)
			} else {
				text(c, "Claude", 14, 20, 600, k.muted).Absolute().Top(32).Left(82)
				text(c, "需要支持哪些 Mac 架构？", 14, 20, 400, k.fg).Absolute().Left(152).Top(153)
			}
			ui.Box(c).Absolute().Fill().Children(func() { a.fuseFrameView(c) })
		}, 620, 370)
		frame.SetDark(dark)
		rule := sampleAnswerRule(a)
		rule.Area = store.FusionRect(box)
		r := fuseActivate(t, a, rule, nil)
		r.primed = true
		r.content = box
		toolsClick(t, tt, "调整范围")
		saveShot(frame, "01-pick")
		toolsClick(t, frame, "取消框选")
		a.fuseSetOpen(false)
		saveShot(frame, "02-live")
		a.fuseConsider(r, "需要支持哪些 Mac 架构？")
		r.pending.word = macos.Rect{X: 227 / f.stage.W, Y: 146 / f.stage.H, W: 28 / f.stage.W, H: 20 / f.stage.H}
		saveShot(frame, "03-hit")
		a.fuseToolsOpen(false)
		saveShot(frame, "04-review")
		saveShot(tt, "answer")
		toolsClick(t, tt, "暂停")
		saveShot(frame, "05-pause")
		f.cur.Bundle, f.cur.App = fuseAlma, "Alma"
		f.cur.pausedRules = nil
		term := store.FusionRule{Kind: fuseTerm, Bundle: fuseAlma, Pane: herdrTestID, Pattern: "FAIL|ERROR", Regex: true}
		f.tools.edit = &term
		f.tools.example = "build FAIL · ERROR in TestLayout"
		toolsClick(t, tt, "试跑")
		if len(f.tools.trial.ranges) != 2 {
			t.Fatal("试跑高亮缺失")
		}
		saveShot(tt, "trial")
		r = fuseActivate(t, a, term, nil)
		r.primed = true
		a.fuseSetOpen(false)
		saveShot(frame, "herdr-live")
		if !frame.HasText("正在监听  ·  Herdr · t7") {
			t.Fatal(frame.Texts())
		}
		a.fuseConsider(r, "build FAIL · ERROR in TestLayout")
		saveShot(frame, "herdr-hit")
		a.fuseToolsOpen(false)
		saveShot(tt, "terminal")
	}
}

func TestFuseCarryEdit(t *testing.T) {
	for _, dark := range []bool{false, true} {
		a, tt, _ := fuseToolsFixture(t)
		tt.SetDark(dark)
		f := a.fuse
		dst := &fuseSlot{fuseDock: fuseDock{ID: 8, PID: 45, App: "Codex", Bundle: "com.openai.codex"}}
		f.slots = append(f.slots, dst)
		r := fuseActivate(t, a, store.FusionRule{Kind: fuseCarry}, dst)
		a.fuseConsider(r, "已完成窗口跟随\n待处理副屏偏移\n下一步核对跨屏拖动")
		a.fuseSetCur(dst, "续接测试")
		toolsClick(t, tt, "待处理副屏偏移")
		toolsClick(t, tt, "编辑摘要")
		if r.pending.draft != "已完成窗口跟随\n下一步核对跨屏拖动" {
			t.Fatal(r.pending.draft)
		}
		toolsClick(t, tt, "编辑交接内容")
		tt.Type("对照窄屏")
		tt.Frame()
		if !strings.Contains(r.pending.draft, "对照窄屏") {
			t.Fatal("输入没有写回")
		}
		if a.fuseConsider(r, "已完成下一轮") {
			t.Fatal("不能覆盖手改内容")
		}
		toolsClick(t, tt, "取消编辑")
		if !r.pending.skip[1] || r.pending.editing || r.pending.draft != "" {
			t.Fatal("取消没有还原勾选")
		}
		toolsClick(t, tt, "编辑摘要")
		st := a.store.Settings()
		st.FirewallCustomFields = []string{"customer_id"}
		if err := a.store.SetSettings(st); err != nil {
			t.Fatal(err)
		}
		for _, s := range []string{" ", "customer_id=4487163"} {
			r.pending.draft = s
			tt.Frame()
			if tt.HasText("确认填入 Codex") || tt.HasText("仅复制") {
				t.Fatal("未重新预检")
			}
		}
		const edited = "已完成窗口跟随。\n下一步用两台显示器复测跨屏拖动。"
		r.pending.draft = edited
		tt.Frame()
		if dir := os.Getenv("TOSKR_SHOT_DIR"); dir != "" {
			save(t, filepath.Join(dir, "carry-"+map[bool]string{true: "dark", false: "light"}[dark]+".png"), tt.Image())
		}
		sys := &fakeDraftField{front: macos.FrontApp{PID: dst.PID, BundleID: dst.Bundle}, window: dst.ID, clip: "原剪贴板"}
		a.sys = sys
		old := newFuseDraftField
		newFuseDraftField = func() fuseDraftField { return sys }
		defer func() { newFuseDraftField = old }()
		toolsClick(t, tt, "确认填入 Codex")
		core.WaitIdle()
		if sys.value != edited || sys.clip != "原剪贴板" || r.pending != nil || len(a.store.Deliveries()) > 0 {
			t.Fatalf("填入后未核对成功 %q", sys.value)
		}
	}
}
