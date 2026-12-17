package main

import (
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/toskr/native/internal/macos"
	"github.com/toskr/native/internal/shot"
	"github.com/toskr/native/internal/store"
)

func TestFuseFollow(t *testing.T) {
	a, tt, now := fuseToolsFixture(t)
	f := a.fuse
	f.see(macos.Rect{X: -1000, Y: 50, W: 800, H: 512})
	panel := &macos.FusionPanel{Box: macos.Rect{X: .125, Y: .125, W: .375, H: .75}}
	r := fuseActivate(t, a, store.FusionRule{Kind: fuseArea, Pattern: "FAIL", Follow: true, Area: store.FusionRect(panel.Box),
		Exclude: []store.FusionRect{{X: .125, Y: .6875, W: .375, H: .1875}}}, nil)
	r.anchor = panel
	before, read, ocr := fuseLocatePanel, fuseReadAI, fuseReadOCR
	t.Cleanup(func() { fuseLocatePanel, fuseReadAI, fuseReadOCR = before, read, ocr })
	box := panel.Box
	fuseLocatePanel = func(p *macos.FusionPanel, pid int32, id uint32, frame macos.Rect) macos.Rect {
		if p == nil {
			return macos.Rect{}
		}
		if p != panel || pid != f.cur.PID || id != f.cur.ID || frame != f.seen {
			t.Fatal("跟随目标不符")
		}
		return box
	}
	calls := 0
	line := "FAIL 首屏"
	unstable := false
	fuseReadAI = func(_ int32, _ uint32, _ macos.Rect, _ bool, areas []macos.FusionArea) (string, bool) {
		calls++
		for i, x := range areas {
			if x.Limit != box || x.Limit.W == 0 || len(x.Exclude) != 1 || x.Exclude[0] != (macos.Rect{X: box.X, Y: box.Y + box.H*.75, W: box.W, H: box.H * .25}) {
				t.Fatal("实际读取或排除范围错误", x)
			}
			areas[i].Lines = []string{line}
			areas[i].Content = x.Limit
		}
		if unstable {
			box = panel.Box
		}
		return "", true
	}
	fuseReadOCR = func(int32, uint32, macos.Rect, macos.Rect, []macos.Rect, *macos.FusionOCRState, macos.FusionOCRConfig) ([]macos.OCRLine, error) {
		t.Fatal("面板失效不能改用 OCR")
		return nil, nil
	}
	tick := func() {
		*now = now.Add(2 * time.Second)
		a.fuseToolsTick(macos.FrontApp{PID: f.cur.PID, BundleID: f.cur.Bundle})
		tt.Frame()
	}
	tick()
	if !r.primed || r.pending == nil || !r.pending.noted {
		t.Fatal("首屏已有的命中应提醒一次")
	}
	line = "FAIL 之前隐藏"
	box = macos.Rect{X: .5, Y: .25, W: .5, H: .5}
	tick()
	m := a.fuseMarkers(tokens{}, f)
	if r.pending != nil || r.rule.Area != store.FusionRect(box) || len(m) != 1 || m[0].box != (shot.Rect{X: 400, Y: 128, W: 400, H: 256}) || m[0].exclude[0].Y != 320 {
		t.Fatal("移动后标记、范围或基线错误", m)
	}
	if saved := a.store.Settings().FusionRules[0]; !saved.Follow || saved.Area != store.FusionRect(panel.Box) || saved.Exclude[0].X != .125 {
		t.Fatal("跟随不能改写已保存范围", saved)
	}
	toolsClick(t, tt, "暂停")
	m = a.fuseMarkers(tokens{}, f)
	if len(m) != 1 || !m[0].paused || m[0].box.X != 400 {
		t.Fatal("暂停时位置跳回原位", m)
	}
	toolsClick(t, tt, "启用")
	r = f.tools.runs[r.rule.ID]
	tick()
	if r.anchor != panel || r.pending == nil || !r.pending.noted {
		t.Fatal("恢复没有保留面板，或没提醒已在画面上的命中")
	}
	line = "FAIL 新输出"
	tick()
	if r.pending == nil {
		t.Fatal("真实新输出未触发")
	}
	box = macos.Rect{}
	n := calls
	tick()
	m = a.fuseMarkers(tokens{}, f)
	if r.pending != nil || r.primed || calls != n || r.issue == "" || !m[0].paused {
		t.Fatal("丢失面板后仍然读取或展示旧结果", m)
	}
	for _, dark := range []bool{false, true} {
		tt.SetDark(dark)
		tt.Frame()
		if dir := os.Getenv("TOSKR_SHOT_DIR"); dir != "" {
			save(t, filepath.Join(dir, "follow-paused-"+map[bool]string{true: "dark", false: "light"}[dark]+".png"), tt.Image())
		}
	}
	box = macos.Rect{X: .5, Y: .25, W: .5, H: .5}
	tick()
	if !r.primed || r.pending != nil || r.issue != "" {
		t.Fatal("重新出现时重放历史")
	}
	line = "FAIL 读取过程中移动"
	unstable = true
	tick()
	if r.primed || r.pending != nil || r.issue == "" {
		t.Fatal("未丢弃坐标变化期间读取的内容")
	}
	unstable = false
	a.fuseRuleEdit(a.store.Settings().FusionRules[0])
	toolsClick(t, tt, "查看内容")
	tick()
	if f.tools.edit.Area != store.FusionRect(panel.Box) || len(f.tools.sample.lines) != 1 || len(a.fuseMarkers(tokens{}, f)) != 1 {
		t.Fatal("预览和原面板没有一起移动")
	}
	f.tools.clearEditor()
	r.anchor = nil
	n = calls
	tick()
	if calls != n || r.primed || r.issue == "" {
		t.Fatal("缺少原面板时不应按旧位置继续读取")
	}
	toolsClick(t, tt, "重新吸附")
	if q := f.tools.picking; q == nil || q.box.W != 0 || q.anchor != nil || len(q.cuts) != 1 {
		t.Fatal("重新选择应保留相对排除区，不能使用失效的原框", q)
	}
}

func TestFuseFollowManual(t *testing.T) {
	panel := &macos.FusionPanel{}
	q := &fuseRegionPick{anchor: panel, box: shot.Rect{X: 10, Y: 10, W: 300, H: 200}}
	drag := func(cancel bool) {
		q.input(ui.InputEvent{Kind: ui.InputPointerDown, X: 40, Y: 60}, 600, 400)
		q.input(ui.InputEvent{Kind: ui.InputPointerUp, X: 80, Y: 70, Canceled: cancel}, 600, 400)
	}
	drag(true)
	if q.anchor != panel || q.box.X != 10 {
		t.Fatal("取消拖动不能丢失跟随")
	}
	drag(false)
	if q.anchor != nil || q.box.X != 50 {
		t.Fatal("手调主框后应改为自由框")
	}
}
