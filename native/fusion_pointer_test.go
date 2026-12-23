package main

import (
	"strings"
	"testing"

	"github.com/egoist/mygo/ui"
	"github.com/toskr/native/internal/core"
	"github.com/toskr/native/internal/macos"
	"github.com/toskr/native/internal/store"
)

func TestFusePointerEditor(t *testing.T) {
	a, tt, _, _, _ := webFixture(t)
	tt.SetSize(320, 760)
	a.fuseRuleEdit(testWebRule(fuseWrite))
	tt.Frame()
	toolsClick(t, tt, "鼠标")
	toolsClick(t, tt, "右键")
	u := &a.fuse.tools
	if u.edit.Web.Role != "" || u.edit.Action != "mouse-right" {
		t.Fatal(u.edit)
	}
	flowShot(t, tt, "ptr")
	toolsClick(t, tt, "选取点击位置")
	if u.picking == nil || !u.picking.web {
		t.Fatal("没有进入位置选择")
	}
	old := inspectFusePointer
	t.Cleanup(func() { inspectFusePointer = old })
	inspectFusePointer = func(pid int32, id uint32, frame macos.Rect, x, y float64, browser bool) (macos.FusionWebTarget, bool) {
		if !browser || pid != 42 || id != 7 || frame != a.fuse.markBounds() {
			t.Fatal("选错窗口")
		}
		return macos.FusionWebTarget{Origin: "https://example.test", Role: "mouse", Page: strings.Repeat("a", 64), X: x, Y: y}, true
	}
	f := a.fuse
	frame := ui.NewTester(a.fuseFrameView, f.frame.Width, f.frame.Height)
	b := f.markFrame()
	frame.Frame()
	frame.Press(float32(b.X+804), float32(b.Y+558))
	frame.Release(float32(b.X+804), float32(b.Y+558))
	frame.Frame()
	toolsClick(t, frame, "使用此位置")
	target := u.edit.Web
	if target.X != 804/float64(b.Width) || target.Y != 558/float64(b.Height) {
		t.Fatal(target)
	}
	toolsClick(t, tt, "双击")
	if target != u.edit.Web || u.edit.Action != fuseMouseDouble {
		t.Fatal(u.edit)
	}
	tt.Move(1, 1)
	flowShot(t, tt, "ptr-target")
	toolsClick(t, tt, "仅保存")
	saved := a.store.Settings().FusionRules
	if len(saved) != 1 || saved[0].Web != target || saved[0].Action != fuseMouseDouble {
		t.Fatal(saved)
	}
	a.fuseRuleEdit(saved[0])
	toolsClick(t, tt, "复制填入")
	if u.edit.Web.Role != "" || u.edit.Action != fuseFillMatch {
		t.Fatal(u.edit)
	}
	toolsClick(t, tt, "命中整行")
	if u.edit.Action != fuseFillLine {
		t.Fatal(u.edit)
	}
	toolsClick(t, tt, "剪贴板")
	if u.edit.Action != fuseFillClip {
		t.Fatal(u.edit)
	}
	tt.Move(1, 1)
	flowShot(t, tt, "ptr-clip")
}

type fillTestSystem struct {
	*fakeDraftField
	types  []string
	reads  int
	mutate bool
}

func (d *fillTestSystem) Types() []string { return append([]string{macos.TypeString}, d.types...) }
func (d *fillTestSystem) ReadString() (string, string) {
	d.reads++
	if d.mutate {
		d.writes++
	}
	return d.clip, ""
}

func TestFuseCopyFillSources(t *testing.T) {
	const sample = "结果：构建成功 #42，可下载"
	for _, tc := range []struct{ action, want string }{{"fill-match", "构建成功 #42"}, {"fill-line", sample}, {"fill-clipboard", "原剪贴板\\1"}} {
		t.Run(tc.action, func(t *testing.T) {
			a, _, _, input, _ := webFixture(t)
			d := &fillTestSystem{fakeDraftField: input.fakeDraftField}
			a.sys = d
			d.clip = "原剪贴板\\1"
			r := testWebRule(tc.action)
			r.Param = "旧模板"
			run := fuseActivate(t, a, r, nil)
			preview := a.fuseTrialAction(run.rule, run.re, sample)
			if d.reads != 0 || strings.Contains(preview, d.clip) || run.rule.Param != "" {
				t.Fatal(preview, run.rule)
			}
			if tc.action != "fill-clipboard" && !strings.Contains(preview, tc.want) {
				t.Fatal(preview)
			}
			a.fuseMatchBatch(run, []string{sample}, &fuseActionBatch{})
			core.WaitIdle()
			if run.pending == nil || run.pending.failed || d.value != tc.want || d.clip != "原剪贴板\\1" || input.enters != 0 || len(input.keys) != 0 {
				t.Fatal(run.pending, d.value, d.clip)
			}
		})
	}
}

func TestFusePointerOnce(t *testing.T) {
	for _, action := range []string{fuseMouseLeft, fuseMouseRight, fuseMouseDouble} {
		t.Run(action, func(t *testing.T) {
			a, _, _, input, controls := webFixture(t)
			f := a.fuse
			f.cur.Bundle, input.front.BundleID = "com.openai.codex", "com.openai.codex"
			r := actionArea()
			r.Bundle, r.Action = f.cur.Bundle, action
			r.Web = store.FusionWebTarget{Origin: "app", Role: "mouse", X: .3, Y: .8}
			run := fuseActivate(t, a, r, nil)
			old := clickFusePointer
			t.Cleanup(func() { clickFusePointer = old })
			clicks := 0
			clickFusePointer = func(target macos.FusionWebTarget, pid int32, id, overlay uint32, frame macos.Rect, right, double bool, current func() bool) int {
				if !current() || pid != 42 || id != 7 || overlay != f.frameID || target != macos.FusionWebTarget(r.Web) || frame != f.markBounds() || right != (action == fuseMouseRight) || double != (action == fuseMouseDouble) {
					t.Fatal("目标不正确")
				}
				clicks++
				if double {
					return 2
				}
				return 1
			}
			const line = "构建成功 #42"
			if !strings.Contains(a.fuseTrialAction(r, run.re, line), fuseEventLabel(action)) || clicks != 0 {
				t.Fatal("预览错误")
			}
			for range 2 {
				a.fuseMatchBatch(run, []string{line, line}, &fuseActionBatch{})
			}
			if clicks != 1 || !run.flow.stopped.Load() || run.pending == nil || run.pending.failed || *controls != 0 || input.enters != 0 || run.event.status != run.pending.result {
				t.Fatal(clicks, run.pending, run.event)
			}
		})
	}
}

// 选位置时记下了按钮名：点之前名字变了就不点、写明现在是什么；倒计时不算变；没记名字的照旧点。
func TestFusePointerName(t *testing.T) {
	save, now := macos.PointerLabel("允许 (12)", "AXButton"), ""
	for _, tc := range []struct{ saved, now, want string }{
		{save, macos.PointerLabel("允许 (3)", "AXButton"), ""},
		{save, macos.PointerLabel("拒绝", "AXButton"), "位置上现在是「拒绝」，没有点击"},
		{save, "", "位置上已经没有「允许 (12)」，没有点击"},
		{"", macos.PointerLabel("拒绝", "AXButton"), ""},
	} {
		a, tt, _, input, _ := webFixture(t)
		f := a.fuse
		f.cur.Bundle, input.front.BundleID = "com.openai.codex", "com.openai.codex"
		r := actionArea()
		r.Bundle, r.Action = f.cur.Bundle, fuseMouseLeft
		r.Web = store.FusionWebTarget{Origin: "app", Role: "mouse", Label: tc.saved, X: .3, Y: .8}
		oldClick, oldRead := clickFusePointer, readFusePointer
		t.Cleanup(func() { clickFusePointer, readFusePointer = oldClick, oldRead })
		now = tc.now
		clicks := 0
		readFusePointer = func(int32, uint32, macos.Rect, float64, float64) string { return now }
		clickFusePointer = func(macos.FusionWebTarget, int32, uint32, uint32, macos.Rect, bool, bool, func() bool) int {
			clicks++
			return 1
		}
		run := fuseActivate(t, a, r, nil)
		a.fuseMatchBatch(run, []string{"构建成功 #42"}, &fuseActionBatch{})
		if tc.want == "" {
			if clicks != 1 || run.pending.failed {
				t.Fatal("应照常点击", tc, clicks, run.pending)
			}
		} else if clicks != 0 || !run.pending.failed || run.pending.result != tc.want {
			t.Fatal("名字变了不该点", tc, clicks, run.pending)
		}

		a.fuseRuleEdit(r)
		tt.Frame()
		if tc.saved != "" && (!tt.HasText("目标 · 允许 (12)（按钮）") || !tt.HasText("30% / 80%")) || tc.saved == "" && !tt.HasText("没有按钮名，点击前只核对窗口") {
			t.Fatal("目标卡", tt.Texts())
		}
		tt.SetSize(327, 660)
		if tc.want == "" {
			flowShot(t, tt, "ptr-name-"+map[bool]string{true: "read", false: "none"}[tc.saved != ""])
		}
	}
}

func TestFusePointerPlan(t *testing.T) {
	a, _, _, input, _ := webFixture(t)
	d := &fillTestSystem{fakeDraftField: input.fakeDraftField}
	a.sys = d
	r := testWebRule(fuseWrite)
	a.fuseRuleEdit(r)
	steps := a.fuseDraftFlow([]fuseFlowSpec{
		{Trigger: "keyword", Pattern: "NEW", Action: fuseMouseDouble, Example: "NEW"},
		{Trigger: "keyword", Pattern: "NEXT", Action: fuseFillClip, Example: "NEXT"},
		{Trigger: "keyword", Pattern: "OK", Action: fuseFillClip, Key: "enter"},
		{Trigger: "change", Action: fuseFillLine},
	})
	if steps[0].rule.Web.Role != "" || steps[0].rule.Action != fuseMouseDouble || steps[1].rule.Web != r.Web || steps[2].rule.Action != fuseUnsupported || steps[3].rule.Action != fuseUnsupported {
		t.Fatal("AI 生成时复用了点击位置或允许了无效配置")
	}
	u := &a.fuse.tools
	u.plan, u.edit = steps[:2], steps[0].rule
	pt := store.FusionWebTarget{Origin: r.Web.Origin, Role: "mouse", Page: strings.Repeat("a", 64), X: .6, Y: .3}
	for _, bad := range []store.FusionWebTarget{r.Web, {Role: fuseWebPoint, X: .3, Y: .4}, {Origin: "app", Role: "mouse"}, {Role: "mouse", Origin: r.Web.Origin}} {
		u.edit.Web = bad
		if a.fuseCheckAction(*u.edit) == nil {
			t.Fatal("无效位置", bad)
		}
	}
	u.edit.Web = pt
	if out := a.fuseSimulate(); len(out) != 2 || out[1].issue != "" || !strings.Contains(out[1].value, "剪贴板") || d.reads != 0 {
		t.Fatal(out, d.reads)
	}
	next, err := a.store.SaveFusionRule(*steps[1].rule, nil)
	if err != nil {
		t.Fatal(err)
	}
	first := *u.edit
	u.edit = nil
	first.Next = next.ID
	old := clickFusePointer
	t.Cleanup(func() { clickFusePointer = old })
	clickFusePointer = func(macos.FusionWebTarget, int32, uint32, uint32, macos.Rect, bool, bool, func() bool) int { return 1 }
	run := fuseActivate(t, a, first, nil)
	a.fuseMatchBatch(run, []string{"NEW"}, &fuseActionBatch{})
	if !run.flow.stopped.Load() || run.pending == nil || !run.pending.failed || !strings.Contains(run.pending.result, "第一次") || run.flow.index != 0 || d.reads != 0 {
		t.Fatal(run.pending)
	}
}

func TestFuseCopyFillGuard(t *testing.T) {
	for _, tc := range []string{"hidden", "temp", "changed", "empty", "away", "occupied", "too-long", "sensitive"} {
		t.Run(tc, func(t *testing.T) {
			a, _, _, input, _ := webFixture(t)
			d := &fillTestSystem{fakeDraftField: input.fakeDraftField}
			a.sys = d
			switch tc {
			case "hidden":
				d.types = []string{"org.nspasteboard.ConcealedType"}
			case "temp":
				d.types = []string{macos.TypeTransient}
			case "changed":
				d.mutate = true
			case "empty":
				d.clip = " "
			case "away":
				d.front.PID++
			case "occupied":
				d.value = "草稿"
			case "too-long":
				d.clip = strings.Repeat("a", fuseTextLimit+1)
			case "sensitive":
				d.clip = "-----BEGIN RSA " + "PRIVATE KEY-----\nMIIB\n-----END RSA " + "PRIVATE KEY-----"
			}
			run := fuseActivate(t, a, testWebRule(fuseFillClip), nil)
			a.fuseMatchBatch(run, []string{"构建成功 #42"}, &fuseActionBatch{})
			core.WaitIdle()
			if run.pending == nil || !run.pending.failed || d.pastedTo != 0 || d.value != "" && d.value != "草稿" || input.enters != 0 || (tc == "hidden" || tc == "temp" || tc == "away") && d.reads != 0 {
				t.Fatal(run.pending, d.reads)
			}
		})
	}
}

func TestFuseCopyFillOtty(t *testing.T) {
	a, _, _, input, _ := webFixture(t)
	d := &fillTestSystem{fakeDraftField: input.fakeDraftField}
	a.sys = d
	a.fuse.cur.Bundle, d.front.BundleID = fuseOtty, fuseOtty
	r := actionArea()
	r.Bundle, r.Action, r.Web = fuseOtty, fuseFillClip, store.FusionWebTarget(testOttyTarget())
	r.AfterKey = "enter"
	if a.fuseCheckAction(r) == nil {
		t.Fatal("动态内容不能执行")
	}
	r.AfterKey = ""
	oldPane, oldWrite := currentOttyPane, writeOttyPane
	t.Cleanup(func() { currentOttyPane, writeOttyPane = oldPane, oldWrite })
	currentOttyPane = func(int32, uint32) (macos.FusionWebTarget, bool) { return testOttyTarget(), true }
	var written string
	writeOttyPane = func(id, value string) error {
		if id != r.Web.Label {
			t.Fatal(id)
		}
		written += value
		return nil
	}
	for _, clip := range []string{"abc\n", "\x1b[A", "a\rb", "修复\\n"} {
		d.clip = clip
		run := fuseActivate(t, a, r, nil)
		a.fuseMatchBatch(run, []string{"构建成功 #42"}, &fuseActionBatch{})
		if run.pending == nil || run.pending.failed == (clip == "修复\\n") {
			t.Fatal(clip, run.pending)
		}
	}
	if written != "修复\\n" {
		t.Fatal(written)
	}
}
