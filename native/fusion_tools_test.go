package main

import (
	"bytes"
	"errors"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/egoist/mygo"
	"github.com/egoist/mygo/ui"
	"github.com/toskr/native/internal/macos"
	"github.com/toskr/native/internal/store"
)

func fuseToolsFixture(t *testing.T) (*app, *ui.Tester, *time.Time) {
	t.Helper()
	a, _, _, clock := fuseTestApp(t, "开发框架 Go + mygo\n支持 arm64、amd64\n内部备注 个人计划")
	a.fuseEnterTarget()
	slot := a.fuse.cur
	slot.Bundle, slot.App, slot.Title = "com.anthropic.claudefordesktop", "Claude", "Toskr 项目"
	a.fuseToolsOpen(false)
	tt := ui.NewTester(a.panelView, 380, 650)
	tt.Frame()
	return a, tt, clock
}
func toolsClick(t *testing.T, tt *ui.Tester, label string) {
	t.Helper()
	tt.Frame()
	if err := tt.Click(label); err != nil {
		t.Fatalf("点击 %s 失败 %v, %v", label, err, tt.Texts())
	}
	tt.Frame()
}

// toolsMenu：点页头的 ⋯，选菜单里的一项（子菜单按路径给）。
func toolsMenu(t *testing.T, tt *ui.Tester, path ...string) {
	t.Helper()
	toolsClick(t, tt, "更多操作")
	if err := tt.ChooseMenuItem(path...); err != nil {
		t.Fatal(path, err, tt.Menu())
	}
	tt.Frame()
}

func fuseActivate(t *testing.T, a *app, rule store.FusionRule, dst *fuseSlot) *fuseRunState {
	t.Helper()
	rule.Bundle = a.fuse.cur.Bundle
	r, err := a.fuseMakeRun(rule, dst, nil)
	if err != nil {
		t.Fatal(err)
	}
	if err = a.fuseSaveRun(r, nil); err != nil {
		t.Fatal(err)
	}
	return r
}

func sampleAnswerRule(a *app) store.FusionRule {
	n := a.store.Section(store.SectionInbox)[0]
	r := store.FusionRule{Kind: fuseAnswer, Note: n.ID, Pattern: "架构|框架", Regex: true, Rows: []int{0, 1}}
	_, r.Digest = fuseNoteLines(n, r.Rows)
	return r
}

func TestFuseToolsAnswer(t *testing.T) {
	a, tt, now := fuseToolsFixture(t)
	a.fuseRuleEdit(store.FusionRule{Kind: fuseAnswer})
	tt.Frame()
	toolsClick(t, tt, "已有笔记")
	toolsClick(t, tt, "开发框架 Go + mygo")
	toolsClick(t, tt, "支持 arm64、amd64")
	a.fuse.tools.edit.Pattern = "架构"
	toolsClick(t, tt, "保存并启用")
	rules := a.store.Settings().FusionRules
	if len(rules) != 1 || len(rules[0].Rows) != 1 {
		t.Fatalf("未保存指定行 %#v", rules)
	}
	run := a.fuse.tools.runs[rules[0].ID]
	old := fuseReadAI
	t.Cleanup(func() { fuseReadAI = old })
	screen := "旧问题是什么架构？"
	fuseReadAI = func(pid int32, id uint32, _ macos.Rect, prepare bool, areas []macos.FusionArea) (string, bool) {
		if id != 7 || pid != 42 || len(areas) != 1 || areas[0].SelectionOnly {
			t.Fatal("读取错误目标")
		}
		areas[0].Lines = []string{screen}
		return "", true
	}
	front := macos.FrontApp{PID: 42, BundleID: a.fuse.cur.Bundle}
	a.fuseToolsTick(front)
	if run.pending != nil {
		t.Fatal("不能触发旧问题")
	}
	*now = now.Add(2 * time.Second)
	screen = "目前支持哪些架构？\n" + screen
	a.fuseToolsTick(front)
	if run.pending == nil || strings.Join(run.pending.text, "") != "支持 arm64、amd64" {
		t.Fatal("笔记行越权或未命中")
	}
	tt.Frame()
	if tt.HasText("内部备注 个人计划") || !tt.HasText("支持 arm64、amd64") {
		t.Fatal(tt.Texts())
	}
	toolsClick(t, tt, "忽略本次")
	*now = now.Add(2 * time.Second)
	a.fuseToolsTick(front)
	if run.pending != nil {
		t.Fatal("同一画面重复提醒")
	}
	if err := a.store.Update(rules[0].Note, "第一行\n替换成不同内容"); err != nil {
		t.Fatal(err)
	}
	if a.fuseConsider(run, "架构？") || run.issue == "" {
		t.Fatal("原文改变必须重新授权")
	}
	toolsClick(t, tt, "暂停")
	if len(a.fuse.tools.runs) > 0 {
		t.Fatal("暂停仍监听")
	}
	toolsClick(t, tt, "编辑规则")
	toolsClick(t, tt, "删除规则")
	toolsClick(t, tt, "确认删除")
	if len(a.store.Settings().FusionRules) != 0 || len(a.store.Section(store.SectionInbox)) != 1 {
		t.Fatal("删除规则不应删除原笔记")
	}
}

func TestFuseToolsMemory(t *testing.T) {
	a, tt, _ := fuseToolsFixture(t)
	id := a.store.AddSection("项目决策")
	r := fuseActivate(t, a, store.FusionRule{Kind: fuseMemory, Section: id}, nil)
	for _, q := range []string{"你好", "以后应该这样做吗？"} {
		if a.fuseConsider(r, q) {
			t.Fatal("误识别", q)
		}
	}
	for range 2 {
		a.fuseConsider(r, "以后发版默认只增加修订号。")
		if len(a.store.Section(id)) > 1 {
			t.Fatal("未确认不能写入")
		}
		toolsClick(t, tt, "保存到 项目决策")
		if len(a.store.Section(id)) != 1 || r.pending != nil {
			t.Fatal("保存未去重")
		}
	}
	if len(a.store.Section(store.SectionInbox)) != 1 {
		t.Fatal("不应覆盖旧笔记")
	}
}

func TestFuseToolsCarry(t *testing.T) {
	a, tt, _ := fuseToolsFixture(t)
	f := a.fuse
	src := f.cur
	dst := &fuseSlot{fuseDock: fuseDock{ID: 8, PID: 45, App: "Codex", Bundle: "com.openai.codex"}}
	f.slots = append(f.slots, dst)
	r := fuseActivate(t, a, store.FusionRule{Kind: fuseCarry}, dst)
	a.fuseConsider(r, "发言 1\n已完成窗口跟随\n私人备注\n待处理副屏偏移\n下一步核对跨屏拖动")
	if _, count := a.fuseToolsBadge(); count != 0 {
		t.Fatal("还没切换就提示填入")
	}
	a.fuseSetCur(dst, "测试")
	if _, count := a.fuseToolsBadge(); count != 1 {
		t.Fatal("未出现续接提示")
	}
	tt.Frame()
	if !tt.HasText("确认填入 Codex") || tt.HasText("私人备注") || len(r.pending.text) != 3 {
		t.Fatal(tt.Texts())
	}
	toolsClick(t, tt, "待处理副屏偏移")
	if !r.pending.skip[1] {
		t.Fatal("未排除该行")
	}
	f.tools.removeWindow(src)
	if len(f.tools.runs) != 0 {
		t.Fatal("分离后仍保留授权")
	}
}

func TestFuseToolsTerminal(t *testing.T) {
	a, tt, clock := fuseToolsFixture(t)
	s := a.fuse.cur
	s.App, s.Bundle = "Alma", fuseAlma
	for _, p := range []string{"", "[", "a*"} {
		if _, err := fuseCompile(store.FusionRule{Regex: true, Pattern: p}); err == nil {
			t.Fatalf("应阻止 %q", p)
		}
	}
	rule := store.FusionRule{Kind: fuseTerm, Pane: "local:t3:11", Pattern: "^FAIL|^ERROR", Regex: true}
	r := fuseActivate(t, a, rule, nil)
	r.poll = true // 不支持实时输出的旧 Core 仍应能按屏幕增量提醒。
	old := fuseReadPane
	t.Cleanup(func() { fuseReadPane = old })
	calls := 0
	var err error
	data := "FAIL old\nok"
	fuseReadPane = func(id string) (string, error) {
		calls++
		if id != rule.Pane {
			t.Fatal("错误的窗格")
		}
		return data, err
	}
	tick := func() { *clock = clock.Add(2 * time.Second); a.fuseToolsTick(macos.FrontApp{}) }
	tick()
	a.fuseToolsTick(macos.FrontApp{})
	if r.pending != nil || calls != 1 {
		t.Fatal("旧内容或没有限频")
	}
	data = "ok\nERROR new\nFAIL new"
	tick()
	tick()
	if r.pending == nil || r.pending.hits != 2 || r.pending.excerpt != "FAIL new" {
		t.Fatalf("滚屏去重失败 %+v", r.pending)
	}
	toolsClick(t, tt, "标为已读")
	err = errors.New("断开")
	tick()
	if r.primed || r.issue == "" {
		t.Fatal("断开未暂停")
	}
	err = nil
	data = "ERROR reconnect"
	tick()
	if r.pending != nil {
		t.Fatal("重连不应重放")
	}
	toolsClick(t, tt, "暂停")
	before := calls
	tick()
	if calls != before {
		t.Fatal("暂停期间仍在读取")
	}
}

func TestFuseToolsLateResult(t *testing.T) {
	a, _, _ := fuseToolsFixture(t)
	r := fuseActivate(t, a, sampleAnswerRule(a), nil)
	prev := fuseReadAI
	t.Cleanup(func() { fuseReadAI = prev })
	fuseReadAI = func(int32, uint32, macos.Rect, bool, []macos.FusionArea) (string, bool) {
		delete(a.fuse.tools.runs, r.rule.ID)
		return "架构？", true
	}
	a.fuseToolsTick(macos.FrontApp{PID: 42, BundleID: a.fuse.cur.Bundle})
	if r.pending != nil || a.fuse.tools.reading {
		t.Fatal("迟到的结果复活了已停用的规则")
	}
}

func TestFuseSlideKeepsRightEdge(t *testing.T) {
	from := mygo.Rectangle{X: 400, Y: 80, Width: 46, Height: 650}
	to := mygo.Rectangle{X: 66, Y: 80, Width: 380, Height: 650}
	for range 2 {
		for i := 0; i <= 40; i++ {
			got := fuseSlideFrame(from, to, float64(i)/40)
			if got.X+got.Width != 446 || got.Y != 80 || got.Height != 650 || got.Width < 46 || got.Width > 380 || i == 0 && got != from || i == 40 && got != to {
				t.Fatalf("第 %d 帧 %v", i, got)
			}
		}
		from, to = to, from
	}
}

func TestFuseToolsShots(t *testing.T) {
	dir := os.Getenv("TOSKR_SHOT_DIR")
	if dir == "" {
		t.Skip("set TOSKR_SHOT_DIR")
	}
	for _, dark := range []bool{false, true} {
		a, tt, _ := fuseToolsFixture(t)
		tt.SetDark(dark)
		shot := func(name string) {
			tt.Frame()
			tt.Advance(time.Second)
			tt.Frame()
			mode := map[bool]string{false: "light", true: "dark"}[dark]
			save(t, filepath.Join(dir, "tools-"+name+"-"+mode+".png"), tt.Image())
		}
		shot("start")
		rule := sampleAnswerRule(a)
		a.fuseRuleEdit(rule)
		shot("edit")
		run := fuseActivate(t, a, rule, nil)
		run.primed = true
		a.fuseConsider(run, "支持哪些架构？界面用什么框架？")
		shot("answer")
		delete(a.fuse.tools.runs, run.rule.ID)
		run = fuseActivate(t, a, store.FusionRule{Kind: fuseMemory, Section: store.SectionInbox}, nil)
		run.primed = true
		a.fuseConsider(run, "以后发版默认只增加修订号。")
		shot("memory")
		f := a.fuse
		dst := &fuseSlot{fuseDock: fuseDock{ID: 8, PID: 45, App: "Codex", Bundle: "com.openai.codex", Title: "继续处理 Toskr"}}
		f.slots = append(f.slots, dst)
		run = fuseActivate(t, a, store.FusionRule{Kind: fuseCarry}, dst)
		a.fuseConsider(run, "已完成窗口跟随\n待处理副屏偏移\n下一步核对跨屏拖动")
		a.fuseSetCur(dst, "测试")
		shot("carry")
		f.cur.Bundle, f.cur.App, f.cur.Title = fuseAlma, "Alma", "Herdr"
		f.tools.runs = nil
		r := store.FusionRule{Bundle: fuseAlma, Kind: fuseTerm, Pattern: "^--- FAIL: (Test.*)", Pane: "local:t8:23", Regex: true}
		f.tools.edit = &r
		f.tools.example = "--- FAIL: TestFuseDrag"
		shot("terminal")
		run = fuseActivate(t, a, r, nil)
		run.primed = true
		a.fuseConsider(run, "--- FAIL: TestFuseDrag (0.91s)")
		shot("trigger")
	}
}

func TestFuseToolsAutomaticHandoff(t *testing.T) {
	a, _, clock := fuseToolsFixture(t)
	f := a.fuse
	dst := &fuseSlot{fuseDock: fuseDock{ID: 12, PID: 43, App: "Codex", Bundle: "com.openai.codex"}}
	f.slots = append(f.slots, dst)
	r := fuseActivate(t, a, store.FusionRule{Kind: fuseCarry}, dst)
	old := fuseReadAI
	t.Cleanup(func() { fuseReadAI = old })
	transcript := "已完成上一项\n待处理历史问题"
	fuseReadAI = func(_ int32, _ uint32, _ macos.Rect, _ bool, areas []macos.FusionArea) (string, bool) {
		if len(areas) != 1 || areas[0].SelectionOnly {
			t.Fatal("续接需要检查可见进度行")
		}
		areas[0].Lines = []string{transcript}
		return "", true
	}
	front := macos.FrontApp{PID: 42, BundleID: f.cur.Bundle}
	a.fuseToolsTick(front)
	if r.pending != nil {
		t.Fatal("不得带入历史内容")
	}
	transcript += "\n内部备注\n已完成拖动排序\n待处理侧栏\n下一步复测"
	*clock = clock.Add(2 * time.Second)
	a.fuseToolsTick(front)
	if r.pending == nil || strings.Join(r.pending.text, ",") != "已完成拖动排序,待处理侧栏,下一步复测" {
		t.Fatal(r.pending)
	}
	a.fuseSetCur(dst, "切换")
	if _, n := a.fuseToolsBadge(); n != 1 {
		t.Fatal("目标窗口应出现交接")
	}
}

// 页头只有一行：首页是当前窗口名 + ⋯ + 收起；「打开 Toskr / AI 生成 / 示例 / 执行记录」都收进 ⋯。
func TestFuseToolsHeaderMenu(t *testing.T) {
	a, tt, _ := fuseToolsFixture(t)
	tt.Frame()
	for _, gone := range []string{"打开 Toskr", "当前融合", "AI 生成", "示例", "实例", "执行记录"} {
		if _, ok := tt.Find(gone); ok {
			t.Fatal("页头不应再常驻", gone, tt.Texts())
		}
	}
	name, ok := tt.Find("Claude")
	more, found := tt.Find("更多操作")
	if !ok || !found || name.Y > 42 || name.Y+name.H/2-(more.Y+more.H/2) > 2 || more.Y+more.H/2-(name.Y+name.H/2) > 2 {
		t.Fatal("窗口名和 ⋯ 应在同一行", name, more)
	}
	toolsClick(t, tt, "更多操作")
	if got := tt.Menu(); !slices.Equal(got, []string{"AI 生成规则", "示例", "执行记录", "-", "打开 Toskr"}) {
		t.Fatal("首页菜单", got)
	}
	tt.CloseMenu()
	// 子页同样是「‹ 页名 ⋯ »」；网页目标没核对通过时不给 AI 生成，执行记录只在首页。
	a.fuseRuleEdit(store.FusionRule{Kind: fuseArea})
	a.fuse.tools.webIssue = "未通过"
	tt.Frame()
	if _, ok := tt.Find("打开 Toskr"); ok {
		t.Fatal("子页也不再常驻「打开 Toskr」")
	}
	toolsClick(t, tt, "更多操作")
	if got := tt.Menu(); !slices.Equal(got, []string{"AI 生成规则", "示例", "-", "打开 Toskr"}) {
		t.Fatal("编辑页菜单", got)
	}
	if err := tt.ChooseMenuItem("AI 生成规则"); err == nil {
		t.Fatal("网页目标未通过核对时不应能 AI 生成")
	}
	tt.CloseMenu()
	a.fuse.tools.webIssue = ""
	toolsMenu(t, tt, "示例")
	if !a.fuse.tools.examples || !tt.HasText("示例") {
		t.Fatal("⋯ 里的示例没打开示例页", tt.Texts())
	}
	toolsClick(t, tt, "更多操作")
	if got := tt.Menu(); !slices.Equal(got, []string{"打开 Toskr"}) {
		t.Fatal("示例页只留打开 Toskr", got)
	}
	tt.CloseMenu()
}

func TestFuseToolsEditAndReturn(t *testing.T) {
	a, tt, _ := fuseToolsFixture(t)
	a.fuseRuleEdit(store.FusionRule{Kind: fuseAnswer})
	tt.Frame()
	toolsClick(t, tt, "已有笔记")
	toolsClick(t, tt, "开发框架 Go + mygo")
	toolsClick(t, tt, "支持 arm64、amd64")
	draft := a.fuse.tools.edit
	draft.Pattern = "架构"
	toolsMenu(t, tt, "打开 Toskr")
	toolsClick(t, tt, "返回规则草稿")
	if a.fuse.tools.edit != draft || len(draft.Rows) != 1 || draft.Pattern != "架构" {
		t.Fatal("查看笔记后丢了草稿")
	}
	toolsClick(t, tt, "保存并启用")
	toolsClick(t, tt, "编辑规则")
	a.fuse.tools.edit.Pattern = "框架"
	toolsClick(t, tt, "保存并启用")
	if rules := a.store.Settings().FusionRules; len(rules) != 1 || rules[0].Pattern != "框架" {
		t.Fatalf("没有更新原规则 %v", rules)
	}
}

func TestFuseToolsPrivacyAndReopen(t *testing.T) {
	a, _, _ := fuseToolsFixture(t)
	r := fuseActivate(t, a, sampleAnswerRule(a), nil)
	owner := a.fuse.cur
	if err := a.store.Flush(); err != nil {
		t.Fatal(err)
	}
	st, err := store.OpenDir(a.store.Dir(), bytes.Repeat([]byte{1}, 32))
	if err != nil {
		t.Fatal(err)
	}
	if rules := st.Settings().FusionRules; len(rules) != 1 || rules[0].Digest != r.rule.Digest || len(rules[0].Rows) != 2 {
		t.Fatalf("重开后未保留规则条件与授权")
	}
	raw, err := os.ReadFile(filepath.Join(a.store.Dir(), store.DataFile))
	if err != nil || !store.Sealed(raw) || bytes.Contains(raw, []byte(r.rule.Pattern)) {
		t.Fatal("不能保存明文规则")
	}
	a.patchSettings(func(st *store.Settings) { st.ExcludedApps = append(st.ExcludedApps, owner.Bundle) })
	a.fuseToolsTick(macos.FrontApp{PID: 42, BundleID: owner.Bundle})
	if len(a.fuse.tools.runs) != 0 {
		t.Fatal("排除的应用仍有活动规则")
	}
	if _, err := a.fuseMakeRun(r.rule, nil, nil); err == nil {
		t.Fatal("排除无效")
	}
	if len(a.store.Settings().FusionRules) != 1 {
		t.Fatal("暂停不得删除原规则")
	}
}

func TestFuseRailMotion(t *testing.T) {
	a, _, h, _ := fuseTestApp(t)
	a.fuseEnterTarget()
	fuseAddWin(a, h, 8, 43, "Alma", fuseWinB)
	a.fuseEnterTarget()
	fuseAddWin(a, h, 9, 44, "Codex", fuseWinC)
	a.fuseEnterTarget()
	tt := ui.NewTester(a.fuseFrameView, 500, 420)
	settled(tt, false)
	first, okFirst := tt.Find("Cursor · 空闲")
	last, okLast := tt.Find("Codex · 空闲")
	if !okFirst || !okLast {
		t.Fatal("缺少首尾应用图标")
	}
	pos := func() int {
		ground := pxAt(tt, 500, 10, int(last.Y+last.H)+3)
		start, end := -1, 0
		for y := int(first.Y); y < int(last.Y+last.H); y++ {
			if !fuseColorNear(pxAt(tt, 500, 10, y), ground, 8) {
				if start < 0 {
					start = y
				}
				end = y
			}
		}
		if start < 0 {
			t.Fatal("轨道没有选中背景")
		}
		return (start + end) / 2
	}
	start := pos()
	a.fuseSetCur(a.fuse.slots[0], "测试连续切换")
	tt.Frame()
	tt.Advance(70 * time.Millisecond)
	tt.Frame()
	mid := pos()
	tt.Advance(time.Second)
	tt.Frame()
	end := pos()
	centered := func(y int, cell ui.Rect) bool {
		center := int(cell.Y + cell.H/2)
		return y >= center-1 && y <= center+1
	}
	if !(centered(start, last) && start > mid && mid > end && centered(end, first)) {
		t.Fatalf("选中背景应经过中间位置，得到 %d → %d → %d", start, mid, end)
	}
	tt.SetPreferences(ui.Preferences{ReduceMotion: true})
	a.fuseSetCur(a.fuse.slots[2], "减弱动态")
	tt.Frame()
	if got := pos(); got != start {
		t.Fatalf("减弱动态应立即到位，目标 %d，得到 %d", start, got)
	}
}
