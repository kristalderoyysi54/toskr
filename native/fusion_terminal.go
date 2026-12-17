package main

import (
	"crypto/sha256"
	"errors"
	"os/exec"
	"strconv"
	"strings"
	"time"

	"github.com/toskr/native/internal/macos"
	"github.com/toskr/native/internal/store"
)

const (
	termQuiet   = "quiet"
	termExit    = "exit"
	termCommand = "command"
	termDir     = "directory"
	termDone    = "done"
	termInput   = "input"
)

// 保留区域提醒的规则、动作和流程。显式指定窗格时，不允许再读屏幕选区。
func terminalApp(bundle string) bool         { return bundle == fuseAlma || bundle == fuseOtty }
func directTerminal(r store.FusionRule) bool { return r.Kind == fuseArea && r.Pane != "" }
func herdrStream(r store.FusionRule) bool {
	return r.Kind == fuseTerm || directTerminal(r) && r.Bundle == fuseAlma && (r.TerminalEvent == "" || r.TerminalEvent == termQuiet)
}

func paneName(r store.FusionRule) string {
	if r.Bundle == fuseOtty {
		return "Otty · " + ottyPaneLabel(ottyPaneTarget(r.Pane).Label)
	}
	_, rest, _ := strings.Cut(r.Pane, ":")
	addr, _, _ := strings.Cut(rest, ":")
	return "Herdr · hc:" + addr
}

func terminalEventName(event string) string {
	switch event {
	case termQuiet:
		return trAs("输出静默", "Output quiet")
	case termExit:
		return trAs("进程退出", "Process exited")
	case termCommand:
		return trAs("命令结束", "Command ended")
	case termDir:
		return trAs("目录变化", "Directory changed")
	case termDone:
		return trAs("任务完成", "Task finished")
	case termInput:
		return trAs("等待输入", "Waiting for input")
	}
	return ""
}

func checkTerminalRule(r store.FusionRule) error {
	if !directTerminal(r) {
		if r.TerminalEvent != "" {
			return errors.New(trAs("事件需要绑定终端", "Bind a terminal first"))
		}
		return nil
	}
	invalid := errors.New(trAs("请重新绑定终端窗格", "Rebind the terminal pane"))
	if !terminalApp(r.Bundle) || r.Change || r.Follow || r.Area != (store.FusionRect{}) || len(r.Exclude) > 0 {
		return invalid
	}
	if r.Bundle == fuseOtty {
		t := ottyPaneTarget(r.Pane)
		if !ottyTarget(t) || ottyWrite(r) && t != macos.FusionWebTarget(r.Web) {
			return invalid
		}
	} else {
		p := strings.SplitN(r.Pane, ":", 5)
		if len(p) != 5 || p[0] == "" || !herdrAddress.MatchString(p[1]) || p[2] == "" || p[3] == "" {
			return invalid
		}
	}
	if r.TerminalEvent != "" && (terminalEventName(r.TerminalEvent) == "" || r.TerminalEvent == termExit && r.Bundle != fuseAlma || fuseReplaces(r.Action)) {
		return invalid
	}
	if r.TerminalEvent == termQuiet && (r.QuietSeconds < 1 || r.QuietSeconds > 86400) {
		return errors.New(trAs("静默时间需为 1 至 86400 秒", "Use 1–86400 seconds"))
	}
	if r.TerminalEvent == termQuiet && r.WaitSeconds > 0 && r.WaitSeconds <= r.QuietSeconds {
		return errors.New(trAs("最长等待需大于静默时间", "Timeout must exceed quiet time"))
	}
	if r.Action == fuseHighlight || r.Bundle == fuseAlma && fuseWrites(r.Action) {
		return errors.New(trAs("此动作请使用屏幕选区", "Use a screen area for this action"))
	}
	return nil
}

// 每次只为同一窗格取一次快照。元数据事件不需要读取正文，也不保留路径或命令。
type terminalRequest struct {
	runs            []*fuseRunState
	screen, command bool
}
type terminalSnapshot struct {
	text, state         string
	cwd                 [32]byte
	exited, busy, known bool
	cols, rows          int
}

func (p *terminalRequest) add(r *fuseRunState, preview bool) {
	p.runs = append(p.runs, r)
	event := r.rule.TerminalEvent
	p.screen = p.screen || preview || event == "" || event == termQuiet
	p.command = p.command || !preview && event == termCommand
}
func dirDigest(s string) (d [32]byte) {
	if s != "" {
		return sha256.Sum256([]byte(s))
	}
	return
}

func readHerdrSnapshot(key string, screen bool) (terminalSnapshot, error) {
	var out terminalSnapshot
	parts := strings.SplitN(key, ":", 5)
	if len(parts) != 5 || parts[0] == "" {
		return out, errHerdrChanged
	}
	c, t, err := herdrLookup(parts[1], parts[0])
	if err != nil {
		return out, err
	}
	defer c.Close()
	// 地址重用、断连和 keep 重启均不能模拟退出事件。
	if t.State == "finished" {
		if t.Finished <= 0 || strconv.FormatInt(t.Created, 10) != parts[2] || itoa(t.PID) != parts[3] || t.Labels["herdr.space"] != parts[4] {
			return out, errHerdrChanged
		}
		out.exited = true
		return out, nil
	}
	if t.key(c.core) != key {
		return out, errHerdrChanged
	}
	out.cwd = dirDigest(t.Foreground.CWD)
	out.state = t.Status.State
	out.known = t.Foreground.PID > 0
	out.busy = out.known && t.Foreground.PID != t.PID
	if screen {
		out.text, err = c.readScreen(t.Address)
	}
	return out, err
}

var readOttyIdle = func(id string) (bool, bool) {
	_, err := ottyCommand("", "pane", "wait", "--pane", id, "--timeout-secs", "1", "--settle-ms", "0")
	if err == nil {
		return true, true
	}
	var exit *exec.ExitError
	if errors.As(err, &exit) && exit.ExitCode() == 9 {
		return false, true
	}
	return false, false
}

func readOttySnapshot(pid int32, window uint32, key string, req terminalRequest) (terminalSnapshot, error) {
	var out terminalSnapshot
	p, ok := activeOttyInfo(pid, window)
	if !ok || ottyPaneKey(p.target()) != key {
		return out, errors.New(trAs("请切回绑定的 Otty 窗格或重新绑定", "Return to the bound Otty pane or rebind"))
	}
	if req.command {
		// wait 可能阻塞一秒。返回后再核对焦点并采样，以免把旧画面当成新输出。
		idle, known := readOttyIdle(p.ID)
		current, ok := activeOttyInfo(pid, window)
		if !ok || current.target() != p.target() {
			return out, errors.New(trAs("Otty 窗格已切换，已停止本次读取", "Otty pane changed. Read cancelled."))
		}
		p = current
		out.known, out.busy = known, !idle
	}
	out.cwd, out.cols, out.rows = dirDigest(p.CWD), p.Cols, p.Rows
	out.state = p.AgentState
	if req.screen {
		var err error
		out.text, err = captureOttyScreen(p.ID)
		if err != nil {
			return out, err
		}
	}
	return out, nil
}

type terminalState struct {
	state      string
	cwd        [32]byte
	busy       bool
	cols, rows int
	quietSince time.Time
	quietFired bool
}

func (r *fuseRunState) quietHit(changed bool) bool {
	s := &r.terminal
	now := fuseNow()
	if changed || s.quietSince.IsZero() {
		s.quietSince, s.quietFired = now, false
		return false
	}
	if !s.quietFired && now.Sub(s.quietSince) >= time.Duration(r.rule.QuietSeconds)*time.Second {
		s.quietFired = true
		return true
	}
	return false
}

func (a *app) acceptTerminal(r *fuseRunState, s terminalSnapshot, batch *fuseActionBatch) bool {
	st := &r.terminal
	primed := r.primed
	before := *st
	if !primed {
		*st = terminalState{}
	}
	r.primed, r.issue = true, ""
	event := r.rule.TerminalEvent
	if s.exited {
		r.paneLost = true
		if primed && event == termExit {
			a.fuseHit(r, fuseCondition(r.rule), 1, batch)
		}
		r.issue = trAs("终端进程已退出", "Terminal process exited")
		return true
	}
	matched := false
	switch event {
	case "", termQuiet:
		r.primed = primed && st.cols == s.cols && st.rows == s.rows
		st.cols, st.rows = s.cols, s.rows
		fresh, changed := r.newLines(s.text)
		if event == "" {
			a.fuseMatchBatch(r, fresh, batch)
			return changed
		}
		if r.quietHit(changed) {
			a.fuseHit(r, fuseCondition(r.rule), 1, batch)
			return true
		}
		return changed
	case termDir:
		matched = primed && st.cwd != ([32]byte{}) && s.cwd != ([32]byte{}) && s.cwd != st.cwd
		st.cwd = s.cwd
	case termCommand:
		matched = primed && s.known && st.busy && !s.busy
		if s.known {
			st.busy = s.busy
		}
		if !s.known {
			r.issue = trAs("等待终端上报进程状态", "Waiting for process status")
			r.primed = false
		}
	case termInput:
		matched = primed && st.state != s.state && (s.state == "blocked" || s.state == "awaiting")
		st.state = s.state
	case termDone:
		matched = primed && (st.state == "working" || st.state == "processing") && (s.state == "done" || s.state == "idle")
		st.state = s.state
	}
	if (event == termDone || event == termInput) && s.state == "" {
		r.issue = trAs("尚未收到 AI 状态，可改用关键词", "No agent status yet. Try a keyword.")
	} else if event == termDir && s.cwd == ([32]byte{}) {
		r.issue = trAs("等待终端上报目录", "Waiting for reported directory")
	}
	if matched {
		a.fuseHit(r, fuseCondition(r.rule), 1, batch)
	}
	return !primed || before != *st || matched
}

func (a *app) deliverTerminal(runs []*fuseRunState, view terminalSnapshot, err error) bool {
	f := a.fuse
	t := &f.tools
	changed := false
	var batch fuseActionBatch
	for _, r := range runs {
		if p := t.sample; p != nil && r == &p.run && t.visible && f.open && !p.held {
			scan := fuseScan{}
			if err != nil {
				scan.issue = tr(err.Error())
			} else if view.exited {
				scan.issue = trAs("终端进程已退出", "Terminal process exited")
			}
			changed = p.accept(scan, fuseLines(view.text)) || changed
			continue
		}
		if t.runs[r.rule.ID] != r || r.flow != nil && r.flow.stopped.Load() {
			continue
		}
		if err != nil {
			r.issue, r.primed, r.paneLost = tr(err.Error()), false, err == errHerdrChanged
			r.noteDecision(decisionUnreadable)
			if r.flow != nil {
				t.stopFlow(r.flow, r.issue)
			}
			continue
		}
		p, event := r.pending, r.event
		updated := a.acceptTerminal(r, view, &batch)
		r.observed(p, event, updated, false)
		changed = updated || changed
	}
	return changed
}
