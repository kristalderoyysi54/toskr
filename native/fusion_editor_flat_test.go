package main

import (
	"testing"

	"github.com/egoist/mygo/ui"
	"github.com/toskr/native/internal/store"
)

// 提问补全、记住约定、续接、终端规则的编辑页同区域提醒一样平铺（用户 2026-12-17）：段与段之间只有细线，不再一段一张卡。
// TOSKR_SHOT_DIR 下出浅 / 深色截图。
func editorFlatFixture(t *testing.T, r store.FusionRule) (*app, *ui.Tester) {
	t.Helper()
	a, _, _, _ := fuseTestApp(t)
	a.fuseEnterTarget()
	f := a.fuse
	slot := f.cur
	slot.Bundle, slot.App, slot.Title = "com.openai.codex", "Codex", "查看当前功能修改"
	if r.Kind == fuseCarry { // 续接要有另一个 AI 客户端可选
		f.slots = append(f.slots, &fuseSlot{fuseDock: fuseDock{ID: 9, PID: 43, App: "Claude", Bundle: "com.anthropic.claudefordesktop", Title: "Toskr 项目"}})
	}
	if r.Kind == fuseTerm {
		slot.Bundle, slot.App, slot.Title = fuseAlma, "Alma", "终端"
	}
	a.fuseToolsOpen(false)
	tt := ui.NewTester(a.panelView, 320, 620)
	a.fuseRuleEdit(r)
	tt.Frame()
	return a, tt
}

func TestFuseEditorsFlat(t *testing.T) {
	for _, c := range []struct {
		name string
		rule store.FusionRule
	}{
		{"ed-answer", store.FusionRule{Kind: fuseAnswer}},
		{"ed-memory", store.FusionRule{Kind: fuseMemory}},
		{"ed-carry", store.FusionRule{Kind: fuseCarry}},
		{"ed-term", store.FusionRule{Kind: fuseTerm, Pattern: "FAILED", Pane: "local:test", Action: fuseCopy}},
	} {
		t.Run(c.name, func(t *testing.T) {
			_, tt := editorFlatFixture(t, c.rule)
			flowShot(t, tt, c.name)
		})
	}
}

// 编辑页每段的标题在内容之上、不叠住下面的控件（标题放在纵向列里曾被压成 0 高）。
func TestFuseEditorsFlatHeadings(t *testing.T) {
	for _, c := range []struct {
		rule          store.FusionRule
		heading, next string
	}{
		{store.FusionRule{Kind: fuseAnswer}, "补全内容", "新建笔记"},
		{store.FusionRule{Kind: fuseAnswer}, "监听范围", "可见正文"},
		{store.FusionRule{Kind: fuseMemory}, "确认后存入笔记分组", "收件箱"},
		{store.FusionRule{Kind: fuseCarry}, "切换到哪个窗口时提示", "Claude  ·  Toskr 项目"},
	} {
		_, tt := editorFlatFixture(t, c.rule)
		h, ok1 := tt.Find(c.heading)
		n, ok2 := tt.Find(c.next)
		if !ok1 || !ok2 || h.H < 12 || h.Y+h.H > n.Y+1 {
			t.Fatalf("%s：标题应在「%s」之上且不被压扁：%v %v %v", c.rule.Kind, c.next, h, n, tt.Texts())
		}
	}
}

// 规则列表里提问补全、记住约定、续接、终端规则的卡同区域提醒的规则行：状态是行首的点，编辑、暂停悬停或键盘焦点进来才出现。
func TestFuseRuleCardHoverOps(t *testing.T) {
	a, tt, _ := fuseToolsFixture(t)
	tt.SetSize(327, 490)
	tt.UseScreenReader()
	r := fuseActivate(t, a, store.FusionRule{Kind: fuseMemory, Section: store.SectionInbox}, nil)
	r.primed = true
	tt.Move(5, 480)
	settled(tt, false)
	dot, ok := tt.Find("正在监听")
	if !ok || dot.W > 10 || dot.H > 10 {
		t.Fatal("状态应是行首的小圆点", dot, tt.Texts())
	}
	edit, found := tt.Find("编辑规则")
	if !found {
		t.Fatal(tt.Texts())
	}
	ink := func() int {
		img := tt.Image()
		s := img.Bounds().Dx() / 327
		bg := img.RGBAAt(int(edit.X)*s+1, int(edit.Y)*s+1)
		n := 0
		for y := int(edit.Y) * s; y < int(edit.Y+edit.H)*s; y++ {
			for x := int(edit.X) * s; x < int(edit.X+edit.W)*s; x++ {
				if p := img.RGBAAt(x, y); max(p.R, bg.R)-min(p.R, bg.R) > 40 {
					n++
				}
			}
		}
		return n
	}
	if ink() != 0 {
		t.Fatal("指针不在卡上时不应画出操作")
	}
	tt.Move(dot.X+80, dot.Y+dot.H/2)
	settled(tt, false)
	if ink() == 0 {
		t.Fatal("指针停在卡上时应出现操作")
	}
	tt.Move(5, 480)
	settled(tt, false)
	for range 40 {
		if tt.Focused("编辑规则") {
			break
		}
		tt.Key(0, ui.KeyTab)
		tt.Frame()
	}
	settled(tt, false)
	if !tt.Focused("编辑规则") || ink() == 0 {
		t.Fatal("键盘焦点进到卡里时操作应出现", tt.Focused("编辑规则"))
	}
	toolsClick(t, tt, "暂停")
	if a.fuse.tools.runs[r.rule.ID] != nil {
		t.Fatal("悬停出现的暂停应能点")
	}
	flowShot(t, tt, "rule-card-paused")
}
