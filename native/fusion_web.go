package main

import (
	"errors"
	"fmt"
	"slices"
	"strings"
	"sync/atomic"
	"time"

	"github.com/toskr/native/internal/core"
	"github.com/toskr/native/internal/macos"
	"github.com/toskr/native/internal/store"
)

const (
	fuseWebPoint = "point" // 仅保留草稿位置，不能用于执行
	fuseWebClick = "click"
	fuseWebEnter = "enter"
	fuseWebSend  = "send"
)

func fuseBrowser(id string) bool {
	switch id {
	case "com.citrolabs.ego.lite", "com.google.Chrome", "com.google.Chrome.beta", "com.google.Chrome.canary", "org.chromium.Chromium", "com.apple.Safari", "com.apple.SafariTechnologyPreview", "com.microsoft.edgemac", "company.thebrowser.Browser", "com.brave.Browser", "com.vivaldi.Vivaldi", "org.mozilla.firefox", "com.operasoftware.Opera", "com.openai.atlas", "com.openai.atlas.beta":
		return true
	}
	return false
}

func fuseWebAction(id string) bool {
	return id == fuseWebClick || id == fuseWebEnter || id == fuseWebSend
}

func fuseCheckWeb(r store.FusionRule) error {
	if r.Web.Role == fuseWebPoint {
		return errors.New(trAs("位置已保存，启用前请核对网页控件", "Recheck the saved point before enabling"))
	}
	t := macos.FusionWebTarget(r.Web)
	if r.Kind != fuseArea || !fuseBrowser(r.Bundle) || !t.Valid() {
		return errors.New(trAs("请先在网页上选取操作目标", "Select a web target first"))
	}
	if t.Role == macos.FusionAddressBar && r.Action == fuseWebSend && macos.WebPageHash(r.Param) == "" {
		return errors.New(trAs("请填写固定的完整 HTTP(S) 网址", "Enter a fixed HTTP(S) URL"))
	}
	if r.Action != fuseWebClick && !t.Editable() {
		return errors.New(trAs("请选网页中的文字输入框", "Select a web text field"))
	}
	return nil
}

// 每一步同时建立初始画面，只有轮到的规则能响应新变化。一次启用最多走完一遍。
type fuseSequence struct {
	steps   []*fuseRunState
	index   int
	last    *fuseActionBatch
	busy    bool
	echo    string
	until   time.Time
	stopped atomic.Bool
}

func (a *app) fuseMakeRun(rule store.FusionRule, target *fuseSlot, draft *store.Note) (*fuseRunState, error) {
	return a.fuseBuildRun(rule, target, draft, a.store.Settings().FusionRules, false)
}

// 编辑、试跑和启用使用同一目标限制，避免后续步骤切到另一站点或窗格。
func fuseStepScope(scope string, r store.FusionRule) (string, string) {
	if directTerminal(r) {
		if scope != "" && scope != r.Pane {
			return scope, trAs("请将各步绑定到同一终端窗格", "Use the same terminal pane in all steps")
		}
		return r.Pane, ""
	}
	if !fuseNeedsTarget(r.Action) || fuseMouse(r.Action) && r.Bundle == fuseOtty {
		return scope, ""
	}
	key := r.Web.Origin
	if ottyWrite(r) {
		key = ottyPaneKey(macos.FusionWebTarget(r.Web))
	}
	if key == "" {
		return scope, ""
	}
	if scope != "" && scope != key {
		if ottyWrite(r) {
			return scope, trAs("请将各步绑定到同一 Otty 窗格", "Bind all steps to the same Otty pane")
		}
		return scope, trAs("串行操作必须在同一网站内", "Keep all steps on one site")
	}
	return key, ""
}

func (a *app) fuseBuildRun(rule store.FusionRule, target *fuseSlot, draft *store.Note, saved []store.FusionRule, saveOnly bool) (*fuseRunState, error) {
	first, err := a.fuseMakeStep(rule, target, draft, saveOnly)
	if err != nil || rule.Next == "" && !fuseNeedsTarget(rule.Action) {
		return first, err
	}
	if rule.Kind != fuseArea {
		return nil, errors.New(trAs("请选择同一应用的规则", "Link rules in the same app"))
	}
	seq := &fuseSequence{steps: []*fuseRunState{first}}
	first.flow = seq
	seen := map[string]bool{rule.ID: true}
	scope, _ := fuseStepScope("", first.rule)
	for id := rule.Next; id != ""; {
		if seen[id] {
			return nil, errors.New(trAs("下一步形成循环，请重新选择", "A linked step would create a loop"))
		}
		seen[id] = true
		i := slices.IndexFunc(saved, func(r store.FusionRule) bool { return r.ID == id && r.Kind == fuseArea && r.Bundle == rule.Bundle })
		if i < 0 {
			return nil, errors.New(trAs("下一条规则不可用，请重新选择", "Choose another next rule"))
		}
		if a.fuse.tools.stepInUse(id, rule.ID) {
			return nil, errors.New(trAs("请先暂停独立运行的下一条规则", "Pause the next rule first"))
		}
		next, e := a.fuseMakeStep(saved[i], nil, nil, saveOnly)
		if e != nil {
			return nil, fmt.Errorf("%s · %w", fuseCondition(saved[i]), e)
		}
		var issue string
		scope, issue = fuseStepScope(scope, next.rule)
		if issue != "" {
			return nil, errors.New(issue)
		}
		next.flow = seq
		seq.steps = append(seq.steps, next)
		id = next.rule.Next
	}
	return first, nil
}

func (t *fuseTools) stepInUse(id, first string) bool {
	active := t.runs[id]
	return active != nil && (active.flow == nil || active.flow.steps[0].rule.ID != first && !active.flow.stopped.Load())
}

func fuseDefaultWait(rule store.FusionRule) int {
	// 给静默阈值留出采样和前台调度时间。
	if rule.TerminalEvent == termQuiet {
		return max(60, rule.QuietSeconds+5)
	}
	return 60
}

func fuseStepWait(rule store.FusionRule) time.Duration {
	if rule.WaitSeconds == 0 {
		return time.Duration(fuseDefaultWait(rule)) * time.Second
	}
	return time.Duration(rule.WaitSeconds) * time.Second
}

func (a *app) fuseStepDone(r *fuseRunState) {
	q := r.flow
	if q == nil || q.stopped.Load() {
		return
	}
	r.recordEnd()
	if r.pending != nil {
		a.fuseReport(r, false)
	}
	if r.pending == nil || r.pending.failed || q.index+1 == len(q.steps) {
		q.stopped.Store(true)
		q.echo = ""
		return
	}
	if !ottyWrite(r.rule) {
		q.echo = ""
	}
	q.index++
	next := q.steps[q.index]
	if next.rule.TerminalEvent == termQuiet {
		next.terminal.quietSince, next.terminal.quietFired = fuseNow(), false
	}
	q.until = fuseNow().Add(fuseStepWait(q.steps[q.index].rule))
	a.fuse.tools.next = time.Time{}
}

func (a *app) fuseAcceptChange(r *fuseRunState, s fuseScan, area *macos.FusionArea, batch *fuseActionBatch) bool {
	r.issue, r.content, r.ocr = s.issue, area.Limit, true
	if s.issue != "" || s.screen.Digest == ([32]byte{}) {
		r.primed = false
		return false
	}
	if !r.primed {
		r.stable, r.primed = s.screen.Digest, true
		return true
	}
	if r.stable == s.screen.Digest {
		return false
	}
	if s.screen.Unchanged {
		r.stable = s.screen.Digest
		a.fuseHit(r, trAs("选区画面已稳定变化", "Stable visual change"), 1, batch)
	}
	return true
}

var inspectFusePointer = macos.InspectFusionPointer
var readFusePointer = macos.ReadPointerLabel
var clickFusePointer = macos.FusionWebTarget.ClickPointer
var inspectFuseWeb = macos.InspectFusionWeb
var inspectFuseInput = macos.InspectFusionInput
var clickFuseWeb = macos.FusionWebTarget.Click

type fuseWebInput interface {
	FocusInput(int32, uint32, macos.Rect, macos.FusionWebTarget) error
	Value(int32, uint32, macos.Rect, macos.FusionWebTarget) (string, bool)
	Paste(int32)
	Enter(int32)
	Press(int32, string) bool
	Close()
}

var newFuseWebInput = func() fuseWebInput { return &macos.FusionWebField{} }

func (a *app) fuseRunWeb(r *fuseRunState, value string) {
	q, p, f := r.flow, r.pending, a.fuse
	if r.rule.Confirm && (r.receipt == nil || !r.receipt.read.primed) {
		p.failed, p.result = true, trAs("无法读取结果区域，未执行操作", "Result area unreadable. No action taken.")
		return
	}
	if q == nil || len(a.pending) > 0 || len(a.enterAsk) > 0 || !f.canMark() || f.cur != r.source || a.deliverBusy || f.tools.edit != nil || f.tools.creating || a.fuseHoldPanel() || a.fanout != nil {
		p.failed, p.result = true, trAs("窗口忙，已停止。请重新启用。", "Window busy. Enable again.")
		return
	}
	if r.rule.Action == fuseFillClip {
		front, ok := a.sys.Frontmost()
		if !ok || front.PID != r.source.PID || front.BundleID != r.rule.Bundle || f.curID.Load() != r.source.ID {
			p.failed, p.result = true, trAs("目标窗口不在前台，未读取剪贴板", "Target not in front. Clipboard not read.")
			return
		}
		value, ok = core.ReadFillText(a.sys)
		if !ok {
			p.failed, p.result = true, trAs("剪贴板没有可用的普通文字，未填入", "No available plain text on clipboard. Skipped.")
			return
		}
	}
	if r.rule.Action == fuseWebSend || fuseWrites(r.rule.Action) {
		safe, issue := a.fuseSafeAction(r.rule, value)
		if issue != "" {
			p.failed, p.result = true, issue
			return
		}
		value = safe
	}
	frame, slot, rule, overlay := f.markBounds(), r.source.fuseDock, r.rule, f.frameID
	q.busy, a.deliverBusy = true, true
	p.result = trAs("正在核对操作目标…", "Checking target…")
	fuseAsync(func() {
		current := func() bool {
			front, ok := a.sys.Frontmost()
			return ok && front.PID == slot.PID && front.BundleID == slot.Bundle && !q.stopped.Load() && !f.done.Load() && f.curID.Load() == slot.ID && !slices.Contains(a.store.Settings().ExcludedApps, slot.Bundle)
		}
		var ok bool
		var result string
		if moved := fusePointerMoved(rule.Web, func() string { return readFusePointer(slot.PID, slot.ID, frame, rule.Web.X, rule.Web.Y) }); fuseMouse(rule.Action) && moved != "" {
			result = moved
		} else if fuseMouse(rule.Action) {
			clicks := clickFusePointer(macos.FusionWebTarget(rule.Web), slot.PID, slot.ID, overlay, frame, rule.Action == fuseMouseRight, rule.Action == fuseMouseDouble, current)
			switch {
			case clicks == 0:
				result = trAs("未点击，请检查前台窗口、页面和位置遮挡", "Click blocked. Check the front window, page and location.")
			case rule.Action == fuseMouseDouble && clicks == 1:
				result = trAs("只发出了第一次点击，已停止", "Only the first click was sent. Stopped.")
			default:
				ok, result = true, trAs("已发出", "Sent ")+fuseEventLabel(rule.Action)
			}
		} else {
			ok, result = performFuseWeb(a.sys, slot, frame, rule, value, current)
		}
		a.onMain(func() {
			a.deliverBusy, q.busy = false, false
			if a.fuse != f || f.tools.runs[rule.ID] != r || q.stopped.Load() {
				return
			}
			p.failed, p.result = !ok, result
			if ok && ottyWrite(rule) {
				q.echo = strings.TrimSpace(value)
			}
			r.pending = p
			if ok && r.receipt != nil {
				r.receipt.waiting = true
				if rule.Web.Role == macos.FusionAddressBar && rule.Action == fuseWebSend {
					r.receipt.read.rule.Web.Page = macos.WebPageHash(value)
				}
				if r.event != nil {
					r.event.status = trAs("等待网页结果", "Awaiting result")
				}
				p.result = trAs("操作已执行，等待网页结果…", "Action performed. Awaiting result…")
				q.until = fuseNow().Add(fuseStepWait(rule))
				f.tools.next = time.Time{}
			} else {
				a.fuseStepDone(r)
			}
			a.fuseToolsRepaint()
		})
	})
}

func performFuseWeb(sys core.System, slot fuseDock, frame macos.Rect, rule store.FusionRule, value string, current func() bool) (bool, string) {
	if rule.Bundle == fuseOtty {
		return performOtty(slot, rule, value, current)
	}
	t := macos.FusionWebTarget(rule.Web)
	blocked := trAs("网页或控件无法核对，操作已停止", "Could not verify web target. Stopped.")
	write := fuseWrites(rule.Action)
	valid := t.Valid()
	if write {
		blocked = trAs("输入框无法核对，未写入", "Cannot verify text field. Nothing inserted.")
		valid = slot.Bundle == rule.Bundle && fuseCanWrite(rule) && fuseInputTarget(slot.Bundle, t)
	}
	if !valid || !validFuseKey(rule) {
		return false, blocked
	}
	if !current() {
		if write {
			return false, trAs("目标窗口不在前台，未写入", "Target not in front. Nothing inserted.")
		}
		return false, blocked
	}
	if rule.Action == fuseWebClick {
		if !clickFuseWeb(t, slot.PID, slot.ID, frame) {
			return false, blocked
		}
		if t.Role == macos.FusionAddressBar {
			sys.Sleep(100 * time.Millisecond)
			field := newFuseWebInput()
			defer field.Close()
			if _, ok := field.Value(slot.PID, slot.ID, frame, t); !ok || !current() {
				return false, trAs("未能确认地址栏焦点", "Could not verify address bar focus")
			}
			return true, trAs("已聚焦浏览器地址栏", "Address bar focused")
		}
		return true, trAs("已点击指定控件", "Clicked target")
	}
	if !t.Editable() {
		return false, blocked
	}
	field := newFuseWebInput()
	defer field.Close()
	read := func() (string, bool) {
		if !current() {
			return "", false
		}
		got, ok := field.Value(slot.PID, slot.ID, frame, t)
		return got, ok && current()
	}
	if rule.Action == fuseWebEnter {
		if got, ok := read(); !ok || t.Role == macos.FusionAddressBar && !macos.PageMatches(got, t.Page) {
			return false, blocked
		}
		field.Enter(slot.PID)
		return true, trAs("已向选定输入框按回车", "Pressed Return in selected field")
	}
	if t.Role == macos.FusionAddressBar && (macos.WebPageHash(value) == "" || value != rule.Param) {
		return false, blocked
	}
	if (!write && rule.Action != fuseWebSend) || value == "" || !current() {
		return false, blocked
	}
	if write && t.ValidInput() {
		switch field.FocusInput(slot.PID, slot.ID, frame, t) {
		case nil:
		case macos.ErrFusionFieldBusy:
			return false, trAs("输入框已有内容，未覆盖", "Input contains a draft. Left unchanged.")
		case macos.ErrFusionFieldUnreadable:
			return false, trAs("无法确认输入框为空，未写入", "Could not verify the field is empty.")
		case macos.ErrFusionFieldFocus:
			return false, trAs("无法聚焦，请点选原输入框", "Cannot focus. Click the original field.")
		default:
			return false, trAs("目标已变化，请重新选取输入框", "Target changed. Reselect the field.")
		}
	} else if !clickFuseWeb(t, slot.PID, slot.ID, frame) {
		return false, blocked
	}
	sys.Sleep(100 * time.Millisecond)
	if t.Role == macos.FusionAddressBar {
		writer, canSet := field.(interface{ SetAddress(int32, string) bool })
		got, ready := read()
		if !canSet || !ready || !macos.PageMatches(got, t.Page) || !writer.SetAddress(slot.PID, value) {
			return false, trAs("地址栏不可用或已编辑，未跳转", "Address bar unavailable or edited. No navigation.")
		}
		sys.Sleep(120 * time.Millisecond)
		if got, ok := read(); !ok || got != value {
			return false, trAs("无法核对新网址，未按回车", "URL not verified. Return withheld.")
		}
		field.Enter(slot.PID)
		return true, trAs("已在地址栏填入网址并按回车", "Entered the URL and pressed Return")
	}
	occupied := false
	err := core.PasteDraft(sys, value, func() bool {
		got, ok := read()
		occupied = ok && got != ""
		return ok && !occupied
	}, func() {
		if current() {
			field.Paste(slot.PID)
		}
	})
	if err != nil {
		if write {
			if occupied {
				return false, trAs("输入框已有内容，未覆盖", "Input contains a draft. Left unchanged.")
			}
			if errors.Is(err, core.ErrTargetFocus) {
				return false, trAs("输入焦点已变化，未写入", "Field focus changed. Nothing inserted.")
			}
			return false, trAs("未写入，请检查剪贴板", "Check the clipboard. Nothing inserted.")
		}
		return false, trAs("请检查空输入框及剪贴板，未发送", "Check the empty field and clipboard. Not sent.")
	}
	sys.Sleep(250 * time.Millisecond)
	if got, ok := read(); !ok || got != value {
		return false, trAs("无法核实填入结果，未按键", "Could not verify pasted text. No key pressed.")
	}
	if write {
		if rule.AfterKey != "" {
			if !current() || !field.Press(slot.PID, rule.AfterKey) {
				return false, trAs("已写入，按键未确认，已停止", "Text inserted. Key not confirmed. Stopped.")
			}
			return true, trAs("已写入并按", "Inserted and pressed ") + fuseKeyLabel(rule.AfterKey)
		}
		if rule.Action == fuseReplaceWrite {
			return true, trAs("已替换并写入，未发送", "Replaced and inserted. Not sent.")
		}
		return true, trAs("已写入文本，未发送", "Text inserted. Not sent.")
	}
	field.Enter(slot.PID)
	return true, trAs("已填入并按回车，请核对网页结果", "Pasted and pressed Return. Check the page.")
}
