package main

import (
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/toskr/native/internal/core"
	"github.com/toskr/native/internal/macos"
	"github.com/toskr/native/internal/store"
)

const egoLite = "com.citrolabs.ego.lite"

type webTestInput struct {
	*fakeDraftField
	enters int
	keys   []string
}

func (s *webTestInput) FocusInput(pid int32, id uint32, frame macos.Rect, t macos.FusionWebTarget) error {
	if !clickFuseWeb(t, pid, id, frame) {
		return macos.ErrFusionFieldChanged
	}
	if s.unreadable {
		return macos.ErrFusionFieldUnreadable
	}
	if s.value != "" {
		return macos.ErrFusionFieldBusy
	}
	return nil
}

func (s *webTestInput) Value(pid int32, id uint32, _ macos.Rect, t macos.FusionWebTarget) (string, bool) {
	if !t.Editable() {
		return "", false
	}
	return s.fakeDraftField.Value(pid, id)
}
func (s *webTestInput) Enter(int32) { s.enters++ }
func (s *webTestInput) Press(pid int32, key string) bool {
	if pid != s.front.PID {
		return false
	}
	s.keys = append(s.keys, key)
	return true
}

func webFixture(t *testing.T) (*app, *ui.Tester, *time.Time, *webTestInput, *int) {
	core.WaitIdle()
	a, tt, now := fuseToolsFixture(t)
	f := a.fuse
	f.cur.Bundle, f.cur.App, f.cur.Title = egoLite, "ego lite", "构建任务"
	d := &webTestInput{fakeDraftField: &fakeDraftField{front: macos.FrontApp{BundleID: egoLite, PID: f.cur.PID}, window: f.cur.ID, clip: "原剪贴板"}}
	a.sys = d.fakeDraftField
	oldField, oldClick, oldInspect := newFuseWebInput, clickFuseWeb, inspectFuseWeb
	t.Cleanup(func() {
		core.WaitIdle()
		newFuseWebInput, clickFuseWeb, inspectFuseWeb = oldField, oldClick, oldInspect
	})
	newFuseWebInput = func() fuseWebInput { return d }
	clicks := 0
	clickFuseWeb = func(t macos.FusionWebTarget, pid int32, id uint32, frame macos.Rect) bool {
		clicks++
		return t.Valid() && t.Origin == "https://example.test" && pid == 42 && id == 7 && frame == f.markBounds()
	}
	inspectFuseWeb = func(_ int32, _ uint32, _ macos.Rect, x, y float64) (macos.FusionWebTarget, bool) {
		return macos.FusionWebTarget{Origin: "https://example.test", Role: "AXButton", Label: "查看结果", X: x, Y: y}, true
	}
	return a, tt, now, d, &clicks
}

func testWebRule(kind string) store.FusionRule {
	r := actionArea()
	r.Bundle, r.Action = egoLite, kind
	r.Web = store.FusionWebTarget{Origin: "https://example.test", Role: "AXTextField", Label: "回复", X: .37, Y: .81}
	if kind == fuseWebSend {
		r.Param = "请检查构建 \\1"
	}
	if kind == fuseWebClick {
		r.Web.Role, r.Web.Label = "AXButton", "查看结果"
	}
	return r
}

func TestFuseWebUI(t *testing.T) {
	a, tt, _, d, clicks := webFixture(t)
	f := a.fuse
	u := &f.tools
	tt.SetSize(327, 740)
	shot := func(name string) {
		if dir := os.Getenv("TOSKR_SHOT_DIR"); dir != "" {
			for _, theme := range []string{"light", "dark"} {
				settled(tt, theme == "dark")
				save(t, filepath.Join(dir, name+"-"+theme+".png"), tt.Image())
			}
			settled(tt, false)
		}
	}
	choose := func(title, item string) {
		t.Helper()
		toolsClick(t, tt, title)
		if err := tt.ChooseMenuItem(item); err != nil {
			t.Fatal(err, tt.Menu(), tt.Texts())
		}
		tt.Frame()
	}
	last := testWebRule(fuseWebSend)
	a.fuseRuleEdit(last)
	shot("web-send")
	toolsClick(t, tt, "仅保存")
	next := a.store.Settings().FusionRules[0]
	toolsClick(t, tt, "同区加规则")
	choose("关键词", "画面变化")
	toolsClick(t, tt, "网页")
	toolsClick(t, tt, "在网页上选取目标")
	q := u.picking
	if q == nil || !q.web || f.open {
		t.Fatal("没有开启网页选点")
	}
	frame := ui.NewTester(a.fuseFrameView, f.frame.Width, f.frame.Height)
	b := f.markFrame()
	frame.Frame()
	frame.Press(float32(b.X+184), float32(b.Y+185))
	frame.Release(float32(b.X+184), float32(b.Y+185))
	frame.Frame()
	if q.box.W == 0 {
		t.Fatal("未记录坐标")
	}
	toolsClick(t, frame, "使用此位置")
	if u.edit.Web.Label != "查看结果" || u.edit.Area != last.Area || !u.edit.Change {
		t.Fatal(u.edit)
	}
	choose("不关联下一步", next.Pattern)
	toolsClick(t, tt, "试跑")
	if *clicks != 0 || d.enters != 0 || u.edit.Next != next.ID {
		t.Fatal("试跑执行了操作或未关联")
	}
	shot("web-click")
	toolsClick(t, tt, "启用一次")
	if len(u.runs) != 2 {
		t.Fatal(u.edit, u.runs)
	}
	shot("web-active")
	first := u.runs[a.store.Settings().FusionRules[1].ID]
	follow := u.runs[next.ID]
	for _, v := range []byte{1, 1, 2, 3} {
		s := fuseScan{screen: macos.FusionOCRState{Digest: [32]byte{v}}}
		a.fuseAcceptChange(first, s, &macos.FusionArea{}, &fuseActionBatch{})
	}
	if *clicks != 0 {
		t.Fatal("首屏或抖动误触发")
	}
	batch := &fuseActionBatch{}
	s := fuseScan{screen: macos.FusionOCRState{Digest: [32]byte{3}, Unchanged: true}}
	a.fuseAcceptChange(first, s, &macos.FusionArea{}, batch)
	a.fuseMatchBatch(follow, []string{"构建成功 #127"}, batch)
	if *clicks != 1 || d.enters != 0 || first.flow.index != 1 || follow.pending != nil {
		t.Fatal(first.pending, follow.pending, *clicks)
	}
	a.fuseConsider(follow, "构建成功 #128")
	a.fuseConsider(follow, "构建成功 #129")
	core.WaitIdle()
	if d.enters != 1 || d.value != "请检查构建 128" || !first.flow.stopped.Load() || d.clip != "原剪贴板" {
		t.Fatal(d, follow.pending, first.flow.index)
	}
	shot("web-done")
}

func TestFuseWebGuards(t *testing.T) {
	for _, name := range []string{"错站", "非空", "剪贴板被改", "粘贴失败", "回车", "失焦", "暂停"} {
		t.Run(name, func(t *testing.T) {
			a, _, _, d, clicks := webFixture(t)
			rule := testWebRule(fuseWebSend)
			switch name {
			case "错站":
				rule.Web.Origin = "https://wrong.test"
			case "非空":
				d.value = "用户原文"
			case "剪贴板被改":
				d.afterWrite = func() { d.writes++; d.clip = "新复制" }
			case "粘贴失败":
				d.drop = true
			case "回车":
				rule.Action = fuseWebEnter
			case "失焦":
				d.front.PID = 300
			}
			r := fuseActivate(t, a, rule, nil)
			if name == "暂停" {
				a.fusePauseRule(r)
			}
			a.fuseConsider(r, "构建成功 #128")
			core.WaitIdle()
			if name == "回车" {
				if d.enters != 1 || d.writes != 0 || *clicks != 0 {
					t.Fatal(d)
				}
				return
			}
			if d.enters != 0 || name == "非空" && d.value != "用户原文" || name == "失焦" && *clicks != 0 || name == "暂停" && *clicks != 0 {
				t.Fatal(name, d)
			}
			if name != "暂停" && (!r.pending.failed || !r.flow.stopped.Load()) {
				t.Fatal(r.pending)
			}
		})
	}
}

func TestFuseWebSequence(t *testing.T) {
	a, _, now, d, clicks := webFixture(t)
	rule := testWebRule(fuseWebClick)
	fail := func(r store.FusionRule) {
		t.Helper()
		if _, err := a.fuseMakeRun(r, nil, nil); err == nil {
			t.Fatal("未拦截", r)
		}
	}
	rule.Next = "invalid"
	fail(rule)
	rule.ID = "invalid"
	fail(rule)
	rule.ID, rule.Next = "", ""
	next, err := a.store.SaveFusionRule(rule, nil)
	if err != nil {
		t.Fatal(err)
	}
	rule.Next = next.ID
	rule.Web.Origin = "https://other.test"
	fail(rule)
	rule.Web.Origin = next.Web.Origin
	first := fuseActivate(t, a, rule, nil)
	if a.fuseDeleteRule(next.ID) == nil {
		t.Fatal("不能删除被引用的步骤")
	}
	a.fuseConsider(first, "构建成功 #128")
	*now = now.Add(61 * time.Second)
	a.fuseToolsTick(d.front)
	if !first.flow.stopped.Load() || *clicks != 1 || !first.flow.steps[1].pending.failed {
		t.Fatal(first.flow)
	}
	a.fusePauseRule(first)
	if len(a.fuse.tools.runs) != 0 {
		t.Fatal("停止串行流程后还有监听")
	}
	rule.Bundle = fuseAlma
	fail(rule)
}
