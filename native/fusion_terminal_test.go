package main

import (
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/toskr/native/internal/macos"
	"github.com/toskr/native/internal/shot"
	"github.com/toskr/native/internal/store"
)

func TestFuseTerminalBinding(t *testing.T) {
	a, tt, _, d, _ := webFixture(t)
	f := a.fuse
	u := &f.tools
	f.cur.Bundle, f.cur.App, f.cur.Title, d.front.BundleID = fuseAlma, "Alma", "Herdr", fuseAlma
	tt.SetSize(320, 680)
	t.Setenv("HOME", t.TempDir())
	toolsClick(t, tt, "终端直连")
	toolsClick(t, tt, "手动填写")
	b := u.binding
	if b == nil || b.key != "" || len(u.runs) != 0 {
		t.Fatal("应由用户指定窗格")
	}
	b.address = "hc:t1 hc:t2"
	toolsClick(t, tt, "读取预览")
	if b.issue == "" || b.key != "" {
		t.Fatal("不允许选择多个标识")
	}
	prev := fuseReadOCR
	t.Cleanup(func() { fuseReadOCR = prev })
	fuseReadOCR = func(_ int32, _ uint32, _, limit macos.Rect, _ []macos.Rect, _ *macos.FusionOCRState, _ macos.FusionOCRConfig) ([]macos.OCRLine, error) {
		if limit.W <= 0 || limit.W >= .4 || limit.H <= 0 || limit.H >= .4 {
			t.Fatal("识别超出标识选区", limit)
		}
		return []macos.OCRLine{{Text: "hc:t7"}}, nil
	}
	toolsClick(t, tt, "框选标识")
	q := u.picking
	if q == nil || !q.herdr || len(q.candidates) > 0 {
		t.Fatal("框选不应使用面板枚举")
	}
	frame := ui.NewTester(a.fuseFrameView, f.frame.Width, f.frame.Height)
	q.box = shot.Rect{X: 24, Y: 120, W: 110, H: 32}
	toolsClick(t, frame, "识别标识")
	if u.binding != b || b.address != "hc:t7" || b.key != "" || u.sample != nil {
		t.Fatal("识别标识不应直接绑定", b)
	}
	done := herdrTestServer(t, herdrTestCore, herdrTestTerm, `{"text":"old\nproject ready\nRunning tests\nPASS","how":"screen"}`)
	toolsClick(t, tt, "读取预览")
	if b.key != herdrTestID || u.edit.Pane != "" || len(b.lines) != 3 || b.lines[0] != "project ready" || len(u.runs) > 0 {
		t.Fatal("只预览，不应启动", b)
	}
	if calls := strings.Join(<-done, " "); strings.Contains(calls, "list") || strings.Count(calls, "t7") != 2 {
		t.Fatal(calls)
	}
	flowShot(t, tt, "term-alma-bind")
	toolsClick(t, tt, "确认绑定")
	if u.edit.Pane != herdrTestID || u.binding != nil || u.sample == nil || len(u.runs) != 0 {
		t.Fatal("绑定未完成")
	}
	u.sample.accept(fuseScan{}, []string{"PASS"})
	toolsClick(t, tt, "关键词")
	if err := tt.ChooseMenuItem("输出静默"); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	if u.edit.TerminalEvent != termQuiet || u.edit.QuietSeconds != 30 {
		t.Fatal(u.edit)
	}
	toolsClick(t, tt, "试跑")
	if len(u.runs) != 0 || !strings.Contains(u.feedback, "未执行") {
		t.Fatal(u.feedback)
	}
	flowShot(t, tt, "term-alma-quiet")
	toolsClick(t, tt, "开始监听")
	saved := a.store.Settings().FusionRules
	if len(saved) != 1 || saved[0].Pane != herdrTestID || saved[0].TerminalEvent != termQuiet || saved[0].QuietSeconds != 30 {
		t.Fatal(saved, u.feedback)
	}
	flowShot(t, tt, "term-alma-saved")
	toolsClick(t, tt, "同窗加规则")
	if u.edit.Pane != herdrTestID || u.edit.TerminalEvent != "" {
		t.Fatal("应只复用已确认的来源")
	}
	u.stopSample()
	toolsClick(t, tt, "改为框选屏幕")
	q = u.picking
	if q == nil || q.herdr {
		t.Fatal("应使用原屏幕选区")
	}
	q.box = shot.Rect{X: 30, Y: 10, W: 128, H: 60}
	a.fuseApplyArea(q, 800, 400)
	if u.edit.Pane != "" || u.edit.Area.W == 0 || u.edit.TerminalEvent != "" {
		t.Fatal(u.edit)
	}
}

func TestFuseTerminalOtty(t *testing.T) {
	a, tt, _, d, _ := webFixture(t)
	f := a.fuse
	u := &f.tools
	f.cur.Bundle, d.front.BundleID, f.cur.App, f.cur.Title = fuseOtty, fuseOtty, "Otty", "npm init"
	info := ottyPaneInfo{ID: "p_12345678", Tab: "A", Window: "1", Active: true, Cols: 80, Rows: 24}
	oldInfo, oldCapture, oldWrite := activeOttyInfo, captureOttyScreen, writeOttyPane
	t.Cleanup(func() { activeOttyInfo, captureOttyScreen, writeOttyPane = oldInfo, oldCapture, oldWrite })
	activeOttyInfo = func(pid int32, w uint32) (ottyPaneInfo, bool) { return info, pid == f.cur.PID && w == f.cur.ID }
	screen, reads := "description:", 0
	var writes []string
	captureOttyScreen = func(id string) (string, error) {
		if id != "p_12345678" {
			t.Fatal("读了别的窗格")
		}
		reads++
		return screen, nil
	}
	writeOttyPane = func(id, text string) error {
		if id != "p_12345678" {
			t.Fatal("写到了别的窗格")
		}
		writes = append(writes, text)
		return nil
	}
	tt.SetSize(320, 710)
	a.fuseUseExample(fuseExamples(fuseOtty)[0])
	toolsClick(t, tt, "终端直连")
	title, ok1 := tt.Find("当前 Otty 窗格")
	tip, ok2 := tt.Find("先点击要监听的窗格，再读取预览。写入动作也会绑定到这里。")
	if !ok1 || !ok2 || title.H < 10 || title.Y+title.H > tip.Y {
		t.Fatal("窗格卡片的标题与说明重叠", title, tip)
	}
	flowShot(t, tt, "term-otty-connect")
	toolsClick(t, tt, "读取预览")
	if u.edit.Pane != "" || reads != 1 || len(writes) != 0 {
		t.Fatal("预览不应绑定或执行")
	}
	toolsClick(t, tt, "确认绑定")
	if len(u.plan) != 2 || u.edit.Pane != ottyPaneKey(info.target()) || u.plan[1].rule.Pane != u.edit.Pane || u.edit.Web != u.plan[1].rule.Web {
		t.Fatal("步骤未共用目标")
	}
	if got := a.fuseSimulate(); len(got) != 2 || got[1].issue != "" || len(writes) != 0 {
		t.Fatal(got)
	}
	tick := func() { u.next = time.Time{}; a.fuseToolsTick(d.front) }
	tick()
	flowShot(t, tt, "term-otty")
	if err := a.fuseCommitPlan(false); err != nil {
		t.Fatal(err)
	}
	reads = 0
	tick()
	if reads != 1 || len(writes) != 0 {
		t.Fatal("首屏只读一次并建立基线", reads, writes)
	}
	screen = "ready"
	tick()
	screen += "\ndescription:\nentry point: (index.js)"
	tick()
	tick()
	if !slices.Equal(writes, []string{"demo\r"}) {
		t.Fatal("单次采样不应跨步骤", writes)
	}
	screen += "\nentry point: (index.js)"
	tick()
	if !slices.Equal(writes, []string{"demo\r", "index.js\r"}) {
		t.Fatal(writes)
	}
	a.fuseResumeRule(a.store.Settings().FusionRules[0])
	tick()
	info.Tab = "B"
	reads = 0
	tick()
	if reads != 0 || len(writes) != 2 {
		t.Fatal("切换标签后仍然读取或写入", reads, writes)
	}
}

// 侧栏交还键盘后 Otty 的焦点晚一拍才到：预览继续核对，始终核对不上才提示点窗格。
func TestFuseOttyPreviewWaitsForFocus(t *testing.T) {
	a, tt, _, d, _ := webFixture(t)
	f := a.fuse
	u := &f.tools
	f.cur.Bundle, d.front.BundleID, f.cur.App = fuseOtty, fuseOtty, "Otty"
	oldPane, oldCapture := currentOttyPane, captureOttyScreen
	t.Cleanup(func() { currentOttyPane, captureOttyScreen = oldPane, oldCapture })
	calls, ready := 0, 3
	currentOttyPane = func(int32, uint32) (macos.FusionWebTarget, bool) {
		calls++
		return testOttyTarget(), calls >= ready
	}
	captureOttyScreen = func(string) (string, error) { return "ready", nil }
	tt.SetSize(320, 710)
	toolsClick(t, tt, "终端直连")
	toolsClick(t, tt, "读取预览")
	b := u.binding
	if b == nil || b.key != ottyPaneKey(testOttyTarget()) || b.issue != "" || calls != ready {
		t.Fatal("焦点晚到时应继续核对", calls, b)
	}
	calls, ready = 0, 99
	toolsClick(t, tt, "重新读取")
	if b.key != "" || b.issue == "" || calls != 4 || len(b.lines) != 0 {
		t.Fatal("始终核对不上应提示并清掉旧预览", calls, b)
	}
}

func TestFuseTerminalTransitions(t *testing.T) {
	a, _, now := fuseToolsFixture(t)
	f := a.fuse
	f.cur.Bundle = fuseAlma
	rule := store.FusionRule{Kind: fuseArea, Pane: herdrTestID, Bundle: fuseAlma}
	for _, x := range []struct {
		event         string
		before, after terminalSnapshot
	}{
		{termDir, terminalSnapshot{cwd: dirDigest("a")}, terminalSnapshot{cwd: dirDigest("b")}},
		{termCommand, terminalSnapshot{known: true, busy: true}, terminalSnapshot{known: true}},
		{termInput, terminalSnapshot{state: "working"}, terminalSnapshot{state: "blocked"}},
		{termDone, terminalSnapshot{state: "processing"}, terminalSnapshot{state: "idle"}},
		{termExit, terminalSnapshot{}, terminalSnapshot{exited: true}},
	} {
		rule.TerminalEvent = x.event
		r := fuseActivate(t, a, rule, nil)
		accept := func(s terminalSnapshot) { a.deliverTerminal([]*fuseRunState{r}, s, nil) }
		accept(x.after)
		if r.pending != nil {
			t.Fatal(x.event, "首屏误触发")
		}
		r.paneLost, r.primed = false, false
		accept(x.before)
		accept(x.after)
		if !r.paneLost {
			accept(x.after)
		}
		if r.pending == nil || r.pending.hits != 1 {
			t.Fatal(x.event, r.pending)
		}
		f.tools.stopRun(r.rule.ID)
	}
	rule.TerminalEvent, rule.QuietSeconds = termQuiet, 3
	r := fuseActivate(t, a, rule, nil)
	for i, line := range []string{"A", "B", "B", "B", "B", "C", "C", "C"} {
		*now = now.Add(2 * time.Second)
		a.acceptTerminal(r, terminalSnapshot{text: line}, &fuseActionBatch{})
		if i < 3 && r.pending != nil {
			t.Fatal("静默提前触发")
		}
	}
	if r.pending == nil || r.pending.hits != 2 {
		t.Fatal("每次静默只触发一次", r.pending)
	}
	rule.Action = fuseHighlight
	if checkTerminalRule(rule) == nil {
		t.Fatal("直连无屏幕坐标")
	}
	rule.Action, rule.Pane = "", ""
	if checkTerminalRule(rule) == nil {
		t.Fatal("事件不可脱离绑定")
	}
}

func TestFuseTerminalStatusOnly(t *testing.T) {
	info := ottyPaneInfo{ID: "p_named", Window: "a", Tab: "1", AgentState: "processing"}
	before, idle, capture := activeOttyInfo, readOttyIdle, captureOttyScreen
	t.Cleanup(func() { activeOttyInfo, readOttyIdle, captureOttyScreen = before, idle, capture })
	captureOttyScreen = func(string) (string, error) { t.Fatal("元数据事件不需要读取正文"); return "", nil }
	activeOttyInfo = func(int32, uint32) (ottyPaneInfo, bool) { return info, true }
	key := ottyPaneKey(info.target())
	req := terminalRequest{}
	for _, name := range []string{termDone, termInput, termDir, termCommand} {
		req.add(&fuseRunState{rule: store.FusionRule{TerminalEvent: name}}, false)
	}
	readOttyIdle = func(id string) (bool, bool) {
		if id != info.ID {
			t.Fatal(id)
		}
		return false, true
	}
	if s, err := readOttySnapshot(1, 2, key, req); err != nil || !s.known || !s.busy || s.state != "processing" {
		t.Fatal(err, s)
	}
	readOttyIdle = func(id string) (bool, bool) { info.Tab = "2"; return true, true }
	if _, err := readOttySnapshot(1, 2, key, req); err == nil {
		t.Fatal("阻塞期间切窗格不应触发命令完成")
	}
	for _, record := range []string{
		`{"address":"t7","state":"finished","created_ms":123,"finished_ms":133,"pid":56,"labels":{"herdr.space":"one"}}`,
		`{"address":"t7","state":"finished","created_ms":123,"pid":42,"labels":{"herdr.space":"one"}}`,
	} {
		done := herdrTestServer(t, herdrTestCore, record)
		if s, err := readHerdrSnapshot(herdrTestID, false); err != errHerdrChanged || s.exited {
			t.Fatal("不可将身份变化当成进程退出", s, err)
		}
		if calls := <-done; len(calls) != 2 {
			t.Fatal(calls)
		}
	}
}

func TestFuseTerminalQuietFlow(t *testing.T) {
	a, _, now := fuseToolsFixture(t)
	f := a.fuse
	f.cur.Bundle = fuseAlma
	a.fuseRuleEdit(store.FusionRule{Kind: fuseArea, Pane: herdrTestID, Pattern: "ready"})
	a.fusePlanAdd()
	u := &f.tools
	u.edit.TerminalEvent, u.edit.QuietSeconds = termQuiet, 120
	u.plan[0].sample = "ready"
	u.edit.WaitSeconds = 90
	if issues := a.fusePlanIssues(); issues[1] == "" {
		t.Fatal("无效等待时间")
	}
	u.edit.WaitSeconds = 0
	u.plan[1].unchanged = true
	if result := a.fuseSimulate(); len(result) != 2 || result[1].issue == "" {
		t.Fatal(result)
	}
	u.plan[1].unchanged = false
	if result := a.fuseSimulate(); len(result) != 2 || result[1].issue != "" {
		t.Fatal(result)
	}
	if err := a.fuseCommitPlan(false); err != nil {
		t.Fatal(err)
	}
	var first, quiet *fuseRunState
	for _, r := range u.runs {
		if r.rule.TerminalEvent == termQuiet {
			quiet = r
		} else {
			first = r
		}
	}
	if first == nil || quiet == nil || quiet.rule.Pane != herdrTestID {
		t.Fatal("流程丢失绑定")
	}
	quiet.quietHit(false)
	*now = now.Add(3 * time.Minute)
	a.fuseHit(first, "ready", 1, &fuseActionBatch{})
	if quiet.flow.index != 1 || quiet.flow.until.Sub(*now) <= 120*time.Second || quiet.quietHit(false) {
		t.Fatal("静默应从下一步开始计时")
	}
	*now = now.Add(120 * time.Second)
	if !quiet.quietHit(false) || quiet.quietHit(false) {
		t.Fatal("静默应只触发一次")
	}
}
