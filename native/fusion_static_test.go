package main

import (
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/toskr/native/internal/macos"
	"github.com/toskr/native/internal/store"
)

func TestFuseStaticOCR(t *testing.T) {
	a, tt, now := fuseToolsFixture(t)
	f := a.fuse
	rule := store.FusionRule{Kind: fuseArea, Area: store.FusionRect{X: .1, Y: .1, W: .75, H: .6}, Pattern: "FAIL"}
	r := fuseActivate(t, a, rule, nil)
	old, ocr := fuseReadAI, fuseReadOCR
	t.Cleanup(func() { fuseReadAI, fuseReadOCR = old, ocr })
	ax, denied := false, false
	frame := byte(1)
	scans, reads := 0, 0
	fuseReadAI = func(_ int32, _ uint32, _ macos.Rect, _ bool, areas []macos.FusionArea) (string, bool) {
		if ax {
			for i := range areas {
				areas[i].Lines = []string{"FAIL 新来源"}
				areas[i].Content = areas[i].Limit
			}
		}
		return "", true
	}
	fuseReadOCR = func(_ int32, _ uint32, _, _ macos.Rect, _ []macos.Rect, s *macos.FusionOCRState, _ macos.FusionOCRConfig) ([]macos.OCRLine, error) {
		reads++
		if denied {
			return nil, macos.ErrFusionScreenPermission
		}
		if s.Digest[0] == frame {
			s.Unchanged = true
			return nil, nil
		}
		scans++
		s.Digest[0] = frame
		return []macos.OCRLine{{Text: "FAIL " + itoa(int(frame)), X: .2, Y: .2, W: .2, H: .1}}, nil
	}
	tick := func() {
		*now = now.Add(2 * time.Second)
		a.fuseToolsTick(macos.FrontApp{PID: f.cur.PID, BundleID: f.cur.Bundle})
		tt.Frame()
	}
	tick()
	tick()
	if !r.screen.Unchanged || scans != 1 || reads != 2 || r.pending == nil || !r.pending.noted || r.pending.hits != 1 || len(r.prior) != 1 {
		t.Fatal("静止跳过、首屏基线或启用提醒错误", scans, reads)
	}
	for _, dark := range []bool{false, true} {
		tt.SetDark(dark)
		tt.Frame()
		if dir := os.Getenv("TOSKR_SHOT_DIR"); dir != "" {
			save(t, filepath.Join(dir, "static-"+map[bool]string{true: "dark", false: "light"}[dark]+".png"), tt.Image())
		}
	}
	frame++
	tick()
	tick()
	if scans != 2 || r.pending == nil || r.pending.hits != 1 || r.pending.word.X != .2 {
		t.Fatal("静止时丢失命中位置或重复提醒", scans)
	}
	other := fuseActivate(t, a, rule, nil)
	tick()
	tick()
	if scans != 3 || reads != 6 || !other.screen.Unchanged || other.pending == nil || !other.pending.noted || r.pending.hits != 1 {
		t.Fatal("新规则应共用一次识别，已在画面上的命中提醒一次", scans, reads)
	}
	other.pending = nil
	a.fuseRuleEdit(rule)
	toolsClick(t, tt, "查看内容")
	tick()
	tick()
	p := f.tools.sample
	if scans != 4 || reads != 8 || !p.run.screen.Unchanged || len(p.lines) != 1 || p.lines[0] != "FAIL 2" || p.run.pending != nil || len(a.fuseMarkers(tokens{}, f)) != 3 {
		t.Fatal("预览和已有规则不能互相覆盖", scans, reads)
	}
	denied = true
	tick()
	if r.primed || other.screen.Unchanged || len(p.lines) != 0 || p.run.issue == "" || r.screen.Digest != ([32]byte{}) {
		t.Fatal("权限丢失后保留了旧画面")
	}
	denied = false
	tick()
	if scans != 5 || !r.primed || len(p.lines) != 1 {
		t.Fatal("权限恢复未重读")
	}
	ax = true
	tick()
	if r.ocr || r.screen.Unchanged || r.screen.Digest != ([32]byte{}) || other.pending != nil {
		t.Fatal("切换文字来源应丢弃摘要和旧基线")
	}
	ax = false
	tick()
	if scans != 6 || other.pending != nil {
		t.Fatal("重新使用 OCR 首屏应重读且不触发")
	}
}
