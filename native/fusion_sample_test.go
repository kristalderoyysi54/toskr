package main

import (
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/toskr/native/internal/macos"
	"github.com/toskr/native/internal/store"
)

func TestFuseSample(t *testing.T) {
	for _, dark := range []bool{false, true} {
		a, tt, now := fuseToolsFixture(t)
		tt.SetDark(dark)
		f := a.fuse
		f.cur.App, f.cur.Bundle, f.cur.Title = "Alma", fuseAlma, "Herdr · 本地开发"
		rule := store.FusionRule{Kind: fuseArea, Pattern: "FAIL|ERROR", Regex: true, Area: store.FusionRect{X: .2, Y: .15, W: .7, H: .65}, Exclude: []store.FusionRect{{X: .2, Y: .72, W: .7, H: .08}}}
		old, ocr := fuseReadAI, fuseReadOCR
		t.Cleanup(func() { fuseReadAI, fuseReadOCR = old, ocr })
		calls := 0
		line := "FAIL   TestLayout"
		fuseReadAI = func(_ int32, _ uint32, _ macos.Rect, _ bool, areas []macos.FusionArea) (string, bool) {
			calls++
			if len(areas) != 1 || areas[0].Limit != macos.Rect(rule.Area) || len(areas[0].Exclude) != 1 {
				t.Fatal("预览区域不一致", areas)
			}
			areas[0].Lines = []string{"old", "$ go test ./...", "ok     internal/store", line}
			return "忽略私人选文", true
		}
		front := macos.FrontApp{PID: f.cur.PID, BundleID: f.cur.Bundle}
		tick := func() { *now = now.Add(2 * time.Second); a.fuseToolsTick(front); tt.Frame() }
		a.fuseRuleEdit(rule)
		tick()
		if calls != 0 {
			t.Fatal("未点击即开始读取")
		}
		toolsClick(t, tt, "查看内容")
		tick()
		if calls != 1 || !tt.HasText("实时预览") || tt.HasText("old") || tt.HasText("忽略私人选文") || len(f.tools.runs) > 0 || len(a.store.Settings().FusionRules) != 0 || len(f.tools.sample.lines) != 3 {
			t.Fatal(tt.Texts())
		}
		if d := os.Getenv("TOSKR_SHOT_DIR"); d != "" {
			save(t, filepath.Join(d, "preview-"+map[bool]string{true: "dark", false: "light"}[dark]+".png"), tt.Image())
		}
		line = "ok    tests"
		tick()
		if !tt.HasText(line) || calls != 2 {
			t.Fatal(tt.Texts())
		}
		a.fuseToolsTick(macos.FrontApp{PID: a.sys.SelfPID()})
		tt.Frame()
		if f.tools.sample == nil || !f.tools.sample.waiting || len(f.tools.sample.lines) > 0 || tt.HasText(line) || calls != 2 {
			t.Fatal("侧栏有焦点时不应继续读取或留下原文")
		}
		tick()
		if calls != 3 || !tt.HasText(line) {
			t.Fatal("回到目标窗口未恢复预览")
		}
		toolsClick(t, tt, "关闭预览")
		tick()
		if f.tools.sample != nil || calls != 3 || tt.HasText(line) {
			t.Fatal("关闭后仍在读")
		}
		fuseReadAI = func(int32, uint32, macos.Rect, bool, []macos.FusionArea) (string, bool) { return "", true }
		fuseReadOCR = func(int32, uint32, macos.Rect, macos.Rect, []macos.Rect, *macos.FusionOCRState, macos.FusionOCRConfig) ([]macos.OCRLine, error) {
			return nil, macos.ErrFusionScreenPermission
		}
		toolsClick(t, tt, "查看内容")
		tick()
		if f.tools.sample.run.issue == "" || len(f.tools.sample.lines) > 0 {
			t.Fatal("无权限不能展示上次识别结果")
		}
		a.fuseShowMain(-1, false)
		if f.tools.sample != nil {
			t.Fatal("返回全页仍有预览")
		}
		a.fuseToolsOpen(false)
		toolsClick(t, tt, "查看内容")
		fuseReadAI = func(int32, uint32, macos.Rect, bool, []macos.FusionArea) (string, bool) {
			a.fuseSetOpen(false)
			return "", true
		}
		fuseReadOCR = func(int32, uint32, macos.Rect, macos.Rect, []macos.Rect, *macos.FusionOCRState, macos.FusionOCRConfig) ([]macos.OCRLine, error) {
			t.Fatal("收起后仍然调用 OCR")
			return nil, nil
		}
		tick()
		if f.tools.sample != nil || f.tools.reading {
			t.Fatal("迟到读取未取消")
		}
	}
}

func TestFuseSampleKeyword(t *testing.T) {
	for _, dark := range []bool{false, true} {
		a, tt, _ := fuseToolsFixture(t)
		tt.SetDark(dark)
		f := a.fuse
		rule := store.FusionRule{Kind: fuseArea, Area: store.FusionRect{X: .2, Y: .15, W: .7, H: .65}, Exclude: []store.FusionRect{{X: .2, Y: .72, W: .7, H: .08}}}
		a.fuseRuleEdit(rule)
		f.tools.startSample(f.cur)
		p := f.tools.sample
		line := "构建 [FAIL]+    internal/store"
		p.accept(fuseScan{}, []string{"$ go test ./...", line, "Tests finished in 0.41s"})
		settled(tt, dark)
		b, ok := tt.Find(line)
		if !ok {
			t.Fatal(tt.Texts())
		}
		y := b.Y + b.H/2
		tt.Press(b.X+27, y)
		if !p.held {
			t.Fatal("按下时未固定预览", b, tt.Texts())
		}
		a.fuseToolsTick(macos.FrontApp{PID: a.sys.SelfPID()})
		tt.Move(b.X+68, y)
		tt.Release(b.X+68, y)
		tt.Frame()
		if !p.held || f.tools.sample != p || !tt.HasText("用作关键词") {
			t.Fatal(tt.Texts())
		}
		if d := os.Getenv("TOSKR_SHOT_DIR"); d != "" {
			save(t, filepath.Join(d, "select-"+map[bool]string{true: "dark", false: "light"}[dark]+".png"), tt.Image())
		}
		toolsClick(t, tt, "用作关键词")
		r := f.tools.edit
		if r.Pattern != "[FAIL]+" || r.Regex || p.held || r.Area != rule.Area || len(r.Exclude) != 1 || len(f.tools.runs) != 0 || len(a.store.Settings().FusionRules) > 0 {
			t.Fatalf("关键词 %q 固定 %v %v", r.Pattern, p.held, tt.Texts())
		}
		re, err := fuseCompile(*r)
		if err != nil || !re.MatchString(line) || re.MatchString("FAIL") {
			t.Fatal("未按纯文本匹配")
		}
		toolsClick(t, tt, "开始监听")
		if len(f.tools.runs) != 1 || a.store.Settings().FusionRules[0].Pattern != "[FAIL]+" {
			t.Fatal("没有保存")
		}
	}
}

func TestFuseSampleKeywordBounds(t *testing.T) {
	p := fuseSample{lines: []string{"请确认 macOS 版本"}}
	for _, x := range []ui.SelectedText{{Text: "旧文字", End: 2}, {Text: "请确认…", End: 4}, {Text: "请确认", End: 4}, {Text: " ", End: 1}} {
		if p.keyword([]ui.SelectedText{x}) != "" {
			t.Fatal(x)
		}
	}
	s := ui.SelectedText{Text: p.lines[0], Start: 1, End: 3}
	if p.keyword([]ui.SelectedText{s}) != "确认" || p.keyword([]ui.SelectedText{s, s}) != "" {
		t.Fatal("中文或跨行")
	}
}

func TestFuseSampleReplace(t *testing.T) {
	a, tt, _ := fuseToolsFixture(t)
	rule := sampleAnswerRule(a)
	rule.Area = store.FusionRect{X: .1, Y: .2, W: .8, H: .4}
	r := fuseActivate(t, a, rule, nil)
	a.fuseRuleEdit(r.rule)
	f := a.fuse
	f.tools.startSample(f.cur)
	p := f.tools.sample
	line := "架构  macOS?"
	p.accept(fuseScan{}, []string{line})
	pick := func() {
		tt.Frame()
		tt.Frame()
		b, ok := tt.Find(line)
		if !ok {
			t.Fatal(tt.Texts())
		}
		y := b.Y + b.H/2
		tt.Press(b.X, y)
		tt.Move(b.X+24, y)
		tt.Release(b.X+24, y)
		tt.Frame()
	}
	pick()
	toolsClick(t, tt, "取消")
	if p.held || !f.tools.edit.Regex || f.tools.edit.Pattern != rule.Pattern {
		t.Fatal("取消选词改写了草稿")
	}
	pick()
	toolsClick(t, tt, "替换为关键词")
	e := f.tools.edit
	if e.Pattern != "架构" || e.Regex || e.ID != r.rule.ID || e.Note != rule.Note || e.Digest != rule.Digest || r.rule.Pattern != rule.Pattern || !r.rule.Regex {
		t.Fatalf("替换后原规则或笔记有误 %q", e.Pattern)
	}
	pick()
	a.fuseToolsTick(macos.FrontApp{PID: 99991})
	if f.tools.sample != nil {
		t.Fatal("离开窗口后仍保留选区")
	}
}
