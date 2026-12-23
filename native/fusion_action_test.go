package main

import (
	"bytes"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/egoist/mygo/ui"
	"github.com/toskr/native/internal/core"
	"github.com/toskr/native/internal/macos"
	"github.com/toskr/native/internal/store"
)

func actionArea() store.FusionRule {
	return store.FusionRule{Kind: fuseArea, Pattern: "构建成功 #([0-9]+)", Regex: true, Area: store.FusionRect{X: .1, Y: .12, W: .78, H: .68}, Exclude: []store.FusionRect{{X: .12, Y: .69, W: .7, H: .08}}}
}

func chooseMoreAction(t *testing.T, tt *ui.Tester, name string) {
	t.Helper()
	toolsClick(t, tt, "更多")
	if err := tt.ChooseMenuItem(name); err != nil {
		t.Fatal(name, err, tt.Menu())
	}
	tt.Frame()
}

func TestFuseActionEditor(t *testing.T) {
	core.WaitIdle()
	a, tt, _ := fuseToolsFixture(t)
	sys := &fakeDraftField{clip: "初始值"}
	a.sys = sys
	f := a.fuse
	u := &f.tools
	g := a.store.AddSection("开发常用")
	_, _, _ = a.store.Add(store.Note{Section: g, Text: "请先复现问题，再补回归测试。", Title: "排查步骤"})
	_, _, _ = a.store.Add(store.Note{Section: g, Text: "请列出本轮验证结果和剩余风险。", Title: "交付检查"})
	tt.SetSize(327, 730)
	shot := func(name string) {
		if dir := os.Getenv("TOSKR_SHOT_DIR"); dir != "" {
			for _, theme := range []string{"light", "dark"} {
				settled(tt, theme == "dark")
				save(t, filepath.Join(dir, name+"-"+theme+".png"), tt.Image())
			}
			settled(tt, false)
		}
	}
	choose := func(label string) {
		t.Helper()
		if err := tt.ChooseMenuItem(label); err != nil {
			t.Fatal(label, err, tt.Menu(), tt.Texts())
		}
		tt.Frame()
	}
	toolsClick(t, tt, "绑定笔记文件夹")
	choose("开发常用")
	shot("folder")
	toolsClick(t, tt, "复制 交付检查")
	if sys.clip != "请列出本轮验证结果和剩余风险。" || sys.writes != 1 {
		t.Fatal(sys)
	}
	a.fuseRuleEdit(actionArea())
	u.startSample(f.cur)
	u.sample.run.primed = true
	u.sample.lines = []string{"依赖检查通过", "正在编译项目", "构建成功 #128"}
	tt.SetSize(327, 490)
	shot("short")
	toolsClick(t, tt, "复制")
	tt.SetSize(327, 730)
	u.edit.Param = "\\1"
	u.example = "构建成功 #128"
	toolsClick(t, tt, "试跑")
	if !strings.HasSuffix(u.feedback, "128") || sys.writes != 1 || len(u.runs) != 0 {
		t.Fatal(u.feedback, sys)
	}
	shot("action")
	toolsClick(t, tt, "开始监听")
	first := u.runs[a.store.Settings().FusionRules[0].ID]
	if first.rule.Action != fuseCopy || first.rule.Param != "\\1" {
		t.Fatal(first.rule)
	}
	first.primed = true
	toolsClick(t, tt, "同区加规则")
	if u.edit.ID != "" || u.edit.Pattern != "" || u.edit.Action != "" || u.edit.Area != first.rule.Area || !slices.Equal(u.edit.Exclude, first.rule.Exclude) || u.sample == nil || u.picking != nil {
		t.Fatal(u.edit)
	}
	toolsMenu(t, tt, "套用规则", first.rule.Pattern)
	if u.edit.ID != "" || u.edit.Action != fuseCopy || u.edit.Param != "\\1" || u.edit.Pattern != first.rule.Pattern {
		t.Fatal(u.edit)
	}
	u.edit.Param = ""
	u.edit.Pattern = "ERROR"
	u.edit.Regex = false
	chooseMoreAction(t, tt, "存笔记")
	if u.edit.Section != g {
		t.Fatal(u.edit)
	}
	shot("preset")
	toolsClick(t, tt, "仅保存")
	rules := a.store.Settings().FusionRules
	if len(rules) != 2 || len(u.runs) != 1 || u.edit != nil || rules[0].ID == rules[1].ID || rules[0].Pattern == rules[1].Pattern {
		t.Fatal(rules, u.edit)
	}
	toolsClick(t, tt, "启用")
	second := u.runs[rules[1].ID]
	if second == nil || u.runs[first.rule.ID] != first {
		t.Fatal(u.runs)
	}
	second.primed = true
	shot("rules")
	a.fuseConsider(second, "ERROR 缺少配置文件")
	shot("result")
	toolsClick(t, tt, "标为已读")
	if second.pending != nil {
		t.Fatal("确认查看不能保留待处理项")
	}
	a.fusePauseRule(second)
	if u.runs[first.rule.ID] != first || u.runs[second.rule.ID] != nil {
		t.Fatal(u.runs)
	}
	if err := a.fuseDeleteRule(second.rule.ID); err != nil || len(a.store.Settings().FusionRules) != 1 || u.runs[first.rule.ID] != first {
		t.Fatal(err)
	}
	toolsClick(t, tt, "同区加规则")
	u.edit.Pattern = "需要验证哪些内容"
	u.edit.Regex = false
	chooseMoreAction(t, tt, "确认后填入")
	if tt.HasText("开发框架 Go + mygo") || !tt.HasText("交付检查") {
		t.Fatal(tt.Texts())
	}
	toolsClick(t, tt, "交付检查")
	toolsClick(t, tt, "请列出本轮验证结果和剩余风险。")
	shot("note")
	toolsClick(t, tt, "开始监听")
	reply := u.runs[a.store.Settings().FusionRules[1].ID]
	if !a.fuseConsider(reply, "需要验证哪些内容？") || sys.writes != 1 || reply.pending.failed || len(reply.pending.text) != 1 {
		t.Fatal(reply.pending)
	}
	shot("review")
	tt.Frame()
	if !tt.HasText("确认填入 Claude") {
		t.Fatal(tt.Texts())
	}
	if err := a.store.SetBlur(reply.rule.Note, true); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	if tt.HasText("确认填入 Claude") {
		t.Fatal("已模糊的笔记仍可填入")
	}
	a.fuseRuleEdit(reply.rule)
	chooseMoreAction(t, tt, "仅提醒")
	toolsClick(t, tt, "更新并继续监听")
	updated := u.runs[reply.rule.ID]
	if updated == nil || updated.rule.Note != "" || len(updated.rule.Rows) != 0 || updated.rule.Digest != "" || updated.rule.Action != "" {
		t.Fatal("切换动作后仍有笔记授权")
	}
	toolsClick(t, tt, "新建规则")
	if u.picking == nil || u.edit.Kind != fuseArea {
		t.Fatal("新建区域提醒未直接进入框选")
	}
}

func TestFuseActionBatch(t *testing.T) {
	a, sys := draftTestApp(t)
	rule := actionArea()
	rule.Action, rule.Param = fuseCopy, "版本 \\1"
	r := fuseActivate(t, a, rule, nil)
	area := macos.FusionArea{Limit: macos.Rect(r.rule.Area), Lines: []string{"构建成功 #126"}}
	accept := func() { a.fuseAcceptScan(newFuseScan(r), &area, "", &fuseActionBatch{}) }
	accept()
	if sys.writes != 0 || r.pending == nil || !r.pending.noted {
		t.Fatal("首屏已有的命中只提醒，不执行动作", r.pending)
	}
	area.Lines = append(area.Lines, "构建成功 #127", "构建成功 #128", "已结束")
	accept()
	accept()
	if sys.writes != 1 || sys.clip != "版本 128" || r.pending.hits != 2 || r.pending.failed {
		t.Fatal(sys, r.pending)
	}
	a.deliverBusy = true
	a.fuseConsider(r, "构建成功 #129")
	if !r.pending.failed || sys.writes != 1 {
		t.Fatal("不应覆盖正在投递的剪贴板")
	}
	a.deliverBusy = false
	a.fusePauseRule(r)
	a.fuseConsider(r, "构建成功 #130")
	if sys.writes != 1 || r.pending != nil {
		t.Fatal("暂停后执行")
	}
	rule.Param = "\\2"
	rule.Bundle = a.fuse.cur.Bundle
	if _, err := a.fuseMakeRun(rule, nil, nil); err == nil {
		t.Fatal("未校验分组")
	}
	rule.Param = "\\0 · \\1 · \\\\1"
	if s, issue := a.fuseRenderParam(rule, r.re, "日志 构建成功 #128"); s != "构建成功 #128 · 128 · \\1" || issue != "" {
		t.Fatal(s, issue)
	}
	rule.Pattern = "(FAIL)|(ERROR)"
	rule.Param = "\\1"
	r = fuseActivate(t, a, rule, nil)
	a.fuseConsider(r, "ERROR")
	if !r.pending.failed || sys.writes != 1 {
		t.Fatal(r.pending)
	}
}

func TestFuseActionFolder(t *testing.T) {
	a, tt, _ := fuseToolsFixture(t)
	f := a.fuse
	claude := f.cur.Bundle
	g := a.store.AddSection("开发规范")
	st := a.store.Settings()
	if a.fuseSetFolder(claude, store.SectionClipboard) || !a.fuseSetFolder(claude, g) || st.FusionFolders[claude] != "" {
		t.Fatal("绑定异常")
	}
	_, _, _ = a.store.Add(store.Note{Section: g, Text: "不可展示", Blur: true})
	rule := actionArea()
	rule.Action, rule.Section = fuseSave, g
	run := fuseActivate(t, a, rule, nil)
	for range 2 {
		a.fuseConsider(run, "构建成功 #128")
	}
	if run.pending.failed || !strings.Contains(run.pending.result, "已存在") || len(a.store.Section(g)) != 2 || len(a.store.FusionShortcuts(g)) != 1 {
		t.Fatal(run.pending)
	}
	if err := a.store.Flush(); err != nil {
		t.Fatal(err)
	}
	reopened, err := store.OpenDir(a.store.Dir(), bytes.Repeat([]byte{1}, 32))
	if err != nil || reopened.Settings().FusionFolders[claude] != g || reopened.Settings().FusionRules[0].Action != fuseSave {
		t.Fatal(err)
	}
	tt.Frame()
	if tt.HasText("不可展示") || !tt.HasText("开发规范") {
		t.Fatal(tt.Texts())
	}
	toolsClick(t, tt, "打开")
	if a.page != pageNotes || a.noteFilter != g || f.tools.visible {
		t.Fatal("没有进入对应分组")
	}
	f.cur.Bundle = "com.openai.codex"
	if a.fuseFolder(f.cur.Bundle) != "" || a.fuseSetFolder(claude, g) || !a.fuseSetFolder(f.cur.Bundle, store.SectionInbox) || a.fuseFolder(claude) != g {
		t.Fatal("窗口间串用绑定")
	}
	f.cur.Bundle = claude
	if _, ok := a.store.DeleteSection(g); !ok || a.fuseFolder(claude) != "" {
		t.Fatal("删除仍可见")
	}
	count := len(a.store.Notes())
	a.fuseConsider(run, "构建成功 #129")
	if !run.pending.failed || len(a.store.Notes()) != count {
		t.Fatal("组失效不应另存")
	}
	if !a.fuseSetFolder(claude, "") || a.store.Settings().FusionFolders[claude] != "" {
		t.Fatal("解绑失败")
	}
}

func TestFuseActionReview(t *testing.T) {
	a, sys := draftTestApp(t)
	f := a.fuse
	f.cur.App = "Codex"
	tt := ui.NewTester(a.panelView, 360, 700)
	rule := actionArea()
	a.fuseToolsOpen(false)
	a.fuseRuleEdit(rule)
	chooseMoreAction(t, tt, "确认后填入")
	toolsClick(t, tt, "自定义文本")
	f.tools.edit.Param = "请检查第 \\1 次构建"
	toolsClick(t, tt, "开始监听")
	r := f.tools.runs[a.store.Settings().FusionRules[0].ID]
	a.fuseSetOpen(false)
	a.fuseConsider(r, "构建成功 #128")
	if !f.open || !f.tools.visible || sys.writes != 0 || sys.pastedTo != 0 {
		t.Fatal("应仅展开供确认")
	}
	settled(tt, false)
	toolsClick(t, tt, "确认填入 Codex")
	if sys.value != "请检查第 128 次构建" || r.pending != nil || !sys.released {
		t.Fatal(sys, r.pending)
	}
	rule.Action = fuseReveal
	r = fuseActivate(t, a, rule, nil)
	a.fuseSetOpen(false)
	a.fuseRuleEdit(rule)
	a.fuseConsider(r, "构建成功 #129")
	if f.open || f.tools.edit == nil || r.pending == nil {
		t.Fatal("命中打断编辑")
	}
	f.tools.clearEditor()
	a.fuseConsider(r, "构建成功 #130")
	if !f.open || !f.tools.visible {
		t.Fatal("未展开")
	}
}

func TestFuseActionHerdr(t *testing.T) {
	a, sys := draftTestApp(t)
	a.fuse.cur.Bundle = fuseAlma
	rule := store.FusionRule{Kind: fuseTerm, Pattern: "FAILED", Pane: "local:test", Action: fuseCopy}
	r := fuseActivate(t, a, rule, nil)
	rule.Param = "另一条"
	other := fuseActivate(t, a, rule, nil)
	w := &herdrWatch{ready: true, cancel: func() {}, hits: map[*fuseRunState]*herdrHits{r: {}, other: {}}}
	a.fuse.tools.watches = map[string]*herdrWatch{rule.Pane: w}
	for range 1000 {
		w.line("FAILED old", false)
	}
	w.line("FAILED latest", false)
	a.fuseWatchTick()
	a.fuseWatchTick()
	if sys.writes != 1 || sys.clip != "FAILED latest" || r.pending.hits != 1001 || !other.pending.yielded || other.pending.failed {
		t.Fatal(sys, r.pending)
	}
	rule.Bundle, rule.Action = fuseAlma, fuseText
	if _, err := a.fuseMakeRun(rule, nil, nil); err == nil {
		t.Fatal("终端不允许自动输入")
	}
}

func TestFuseActionPrivacy(t *testing.T) {
	a, sys := draftTestApp(t)
	st := a.store.Settings()
	st.FirewallCustomFields = []string{"customer_id"}
	if err := a.store.SetSettings(st); err != nil {
		t.Fatal(err)
	}
	rule := actionArea()
	rule.Pattern = "customer_id"
	rule.Regex = false
	for _, kind := range []string{fuseCopy, fuseSave} {
		rule.Action, rule.Section = kind, store.SectionInbox
		r := fuseActivate(t, a, rule, nil)
		a.fuseConsider(r, "customer_id=4487163")
		if r.pending == nil || !r.pending.failed || sys.writes != 0 || len(a.store.Section(store.SectionInbox)) != 1 {
			t.Fatal("预检未拦截", kind)
		}
	}
}

func TestFuseActionSpine(t *testing.T) {
	a, _, _ := fuseToolsFixture(t)
	g := a.store.AddSection("规范")
	if !a.fuseSetFolder(a.fuse.cur.Bundle, g) {
		t.Fatal("绑定失败")
	}
	a.fuseSetOpen(false)
	tt := ui.NewTester(a.panelView, fuseSpineW, 560)
	settled(tt, false)
	if !tt.HasText("规范") {
		t.Fatal(tt.Texts())
	}
	if err := tt.Click("打开笔记文件夹 · 规范"); err != nil {
		t.Fatal(err)
	}
	if a.fuse.open || a.fuse.card.icon != "folder" || a.noteFilter != g {
		t.Fatal("没有打开应用文件夹")
	}
}
