package main

import (
	"crypto/sha256"
	"fmt"
	"regexp"
	"slices"
	"strings"
	"sync/atomic"
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/toskr/native/internal/macos"
	"github.com/toskr/native/internal/store"
)

const (
	fuseAlma   = "com.yetone.alma"
	fuseTerm   = "terminal"
	fuseArea   = "area"
	fuseAnswer = "answer"
	fuseMemory = "memory"
	fuseCarry  = "carry"
)

func fuseKindName(kind string) string {
	switch kind {
	case fuseArea:
		return trAs("区域提醒", "Area alert")
	case fuseTerm:
		return trAs("旧窗格规则", "Legacy pane rule")
	case fuseAnswer:
		return tr("提问补全")
	case fuseMemory:
		return tr("记住约定")
	case fuseCarry:
		return tr("跨 AI 续接")
	}
	return ""
}

type fuseTools struct {
	outbox                   []*fuseOutbox
	initialDraft             *fuseEditorDraft
	reviewDraft              bool
	pageDepth                int // 工具面板上一帧在第几层（概览 0、新建 / 历史 1、编辑 2 起）：换页往里还是往外滑（fusion_tools_view.go）
	binding                  *terminalBinding
	almaBound                almaPane
	bark                     fuseBarkEditorState
	visible, creating        bool
	examples                 bool
	replaceExample           string
	edit                     *store.FusionRule
	newFolder                *fuseFolderDraft
	notePick                 *fuseNotePick
	mentionScroll            ui.ScrollState
	answer                   fuseAnswerDraft
	matchDraft               *fuseMatchDraft
	flowPrompt               string
	flowNotes                fuseNoteRefs
	matchRaw                 bool
	carryTo                  *fuseSlot
	editID                   string // 打开时的已存规则，不随草稿重排或步骤切换改变
	deleting                 *fuseDeletion
	query, example, feedback string
	trialOpen                bool
	trial                    fuseMatch
	picking                  *fuseRegionPick
	checking                 *fuseRegionPick
	webIssue                 string
	plan                     []fusePlanStep
	simulation               *fuseSimulation
	groupTrial               *fuseGroupTrial
	waitText                 string
	history                  []*fuseEvent
	historySerial            int
	historyAll               bool
	historyFailed            bool
	historyDetail            *fuseEvent
	showHistory              bool
	markerHits               []fuseMarkerHit
	hover                    fuseMarkerHover
	sample                   *fuseSample
	anchor                   *macos.FusionPanel
	runs                     map[string]*fuseRunState
	back                     *fuseReturn
	watches                  map[string]*herdrWatch
	next                     time.Time
	quiet                    int // 当前窗口连续没有文字变化的采样次数
	frontOK                  bool
	reading                  bool
	revision                 atomic.Uint64
}

type fusePaused struct {
	target  *fuseSlot
	content macos.Rect
	anchor  *macos.FusionPanel
	rule    store.FusionRule
	left    time.Time // 切走窗口时被停掉的时刻；手动暂停为零值
}

// fuseReturn：气泡上点了「切回…」，等那个窗口真的成为当前窗口再做的事（并排要等各窗口摆好）。
type fuseReturn struct {
	to   *fuseSlot
	till time.Time
	do   func()
}

type fuseRunState struct {
	terminal               terminalState
	bark                   fuseBarkDelivery
	anchor                 *macos.FusionPanel
	source, target         *fuseSlot
	rule                   store.FusionRule
	re                     *regexp.Regexp
	primed, paneLost, poll bool
	panelLost              bool
	content                macos.Rect
	ocr                    bool
	screen                 macos.FusionOCRState
	retry                  time.Time
	prior                  []string
	issue, manual          string
	selected               [32]byte
	pending                *fuseSuggestion
	flow                   *fuseSequence
	receipt                *fuseReceipt
	event                  *fuseEvent
	decisions              []fuseDecision
	showDecisions          bool
	stable                 [32]byte
	// 刚启用：首屏里已在画面上的命中提醒一次，不执行动作（fuseAcceptScan 消费）。
	initial bool
	// 上一屏各命中片段的摘要计数。切窗回来、换读法要重建基线时，按它找出真正新出现的命中。
	marks    map[[32]byte]int
	marksVia int8      // 得出 marks 的读法（fuseVia）
	hudAt    time.Time // 上次为这条规则弹气泡（仅提醒、失败）
	leftTold bool      // 这次启用后，第一次切走已经说过「已暂停监听」
}

type fuseSuggestion struct {
	outcome   string
	duplicate bool
	yielded   bool // 同一轮里前一条已经复制，这条按顺序让开：不算失败

	noted    bool // 只提醒、未执行动作：启用时已在画面上，或换读法后才读到
	word     macos.Rect
	wordHash [32]byte
	noteHash [32]byte
	editing  bool
	draft    string
	reason   string
	result   string
	failed   bool
	fuseMatch
	text []string
	skip []bool
	hits int
}

func (t *fuseTools) removeWindow(s *fuseSlot) {
	if q := t.outboxFor(s); q != nil {
		q.slot = nil
	}
	for id, r := range t.runs {
		if r.source == s || r.target == s {
			t.stopRun(id)
		}
	}
}

func (a *app) fuseToolsBadge() (bool, int) {
	if a.fuse == nil {
		return false, 0
	}
	live, n := false, 0
	for _, r := range a.fuse.tools.runs {
		if r.source == a.fuse.cur && r.issue == "" && r.primed && (r.flow == nil || !r.flow.stopped.Load()) {
			live = true
		}
		if r.pending != nil && (r.rule.Kind == fuseTerm || r.target == a.fuse.cur) {
			n++
		}
	}
	return live, n
}

func (t *fuseTools) clearEditor() {
	t.stopSample()
	t.answer.stop()
	t.answer = fuseAnswerDraft{}
	t.initialDraft, t.reviewDraft = nil, false
	t.edit, t.binding = nil, nil
	t.almaBound = almaPane{}
	t.flowPrompt, t.flowNotes = "", nil
	t.editID, t.deleting = "", nil
	t.examples, t.replaceExample = false, ""
	t.bark.resetForm()
	t.newFolder = nil
	t.notePick = nil
	t.mentionScroll = ui.ScrollState{}
	t.groupTrial = nil
	t.showHistory = false
	t.historyDetail = nil
	t.plan, t.simulation, t.waitText = nil, nil, ""
	t.checking, t.webIssue = nil, ""
	t.anchor = nil
	t.trialOpen, t.matchRaw = false, false
	t.trial = fuseMatch{}
	t.feedback, t.example, t.query = "", "", ""
}

func (a *app) fuseToolsSwitch(from, to *fuseSlot) {
	a.fuse.cancelScope()
	a.fuse.clearMarkerHover()
	a.fuse.tools.markerHits = nil
	t := &a.fuse.tools
	if from != to && slices.Contains(a.fuse.slots, from) {
		a.parkEditor(from)
	}
	t.next = time.Time{}
	t.revision.Add(1)
	t.creating = false
	t.clearEditor()
	var left []*fuseRunState
	for _, r := range t.runs {
		if q := r.flow; r.source == from && q != nil {
			if !q.stopped.Load() {
				left = append(left, q.steps[0])
				t.stopFlow(q, trAs("已切换窗口，流程停止", "Window switched"))
				from.keepLeft(q)
			} else if slices.ContainsFunc(q.steps, func(s *fuseRunState) bool { return s.pending != nil }) {
				continue // 结果还没标为已读：留在来源窗口，切回来还在
			}
			t.stopRun(r.rule.ID)
			continue
		}
		if r.source == from && r.rule.Kind != fuseTerm {
			r.content = macos.Rect{}
			r.primed = false
			r.prior = nil
			r.selected = [32]byte{}
			if fuseUsesNote(r.rule) || r.rule.Action == fuseText {
				r.pending = nil
			}
			if r.rule.Kind == fuseCarry && r.target != to {
				r.pending = nil
			}
		}
	}
	if len(left) > 0 && to != nil && slices.Contains(a.fuse.slots, from) {
		for _, r := range t.runs { // 只弹停掉的那一条，同一窗口还在等的不再另说
			r.leftTold = r.leftTold || r.source == from
		}
		a.fuseLeftHUD(from, left)
	}
}

// keepLeft：切走时停掉的规则记在来源窗口上，切回来看得到是什么时候停的。
func (s *fuseSlot) keepLeft(q *fuseSequence) {
	if s.pausedRules == nil {
		s.pausedRules = make(map[string]fusePaused)
	}
	for _, r := range q.steps {
		s.pausedRules[r.rule.ID] = fusePaused{r.target, r.content, r.anchor, r.rule, fuseNow()}
	}
}

// fuseLeftHUD：还在等的一次性规则因为切走而停了，当场说，并给一颗切回去的按钮。
func (a *app) fuseLeftHUD(from *fuseSlot, left []*fuseRunState) {
	if len(left) > 1 {
		a.showHUD("warn", trAs("切走后停掉 ", "Switching stopped ")+itoa(len(left))+trAs(" 条规则", " rules"))
		a.hudOfferAction(trAs("查看", "View"), "", func() {
			a.fuseBackTo(from, func() { a.fuseToolsOpen(false) })
		})
		return
	}
	id := left[0].rule.ID
	a.showHUD("warn", trAs("切走后停掉「", "Switching stopped “")+clipRunes(fuseCondition(left[0].rule), 12)+trAs("」", "”"))
	a.hudOfferAction(trAs("切回并启用", "Go back and enable"), "", func() {
		a.fuseBackTo(from, func() {
			if p, ok := from.pausedRules[id]; ok { // 已经自己启用或删掉的不再管
				a.fuseResumeRule(p.rule)
			}
		})
	})
}

// fuseTellLeft：规则启用后第一次切走时说一声监听暂停了；同一窗口的几条只说一次，点进 Toskr 自己不算切走。
func (a *app) fuseTellLeft(front macos.FrontApp, frontOK bool) {
	f := a.fuse
	if front.PID == 0 || front.PID == a.sys.SelfPID() || f.shot || f.tow.on || f.want != nil {
		return
	}
	var from *fuseSlot
	for _, r := range f.tools.runs {
		if r.leftTold || r.flow != nil || r.rule.Kind != fuseArea || r.source == f.cur && (frontOK || !f.parked || directTerminal(r.rule) && f.cur.Bundle == fuseAlma) {
			continue
		}
		from = r.source
		break
	}
	if from == nil {
		return
	}
	for _, r := range f.tools.runs {
		r.leftTold = r.leftTold || r.source == from
	}
	a.showHUD("info", fmt.Sprintf(trAs("已暂停监听 · 切回 %s 继续", "Listening paused · Go back to %s to resume"), from.App))
}

func (a *app) fuseBackTo(s *fuseSlot, do func()) {
	f := a.fuse
	if f == nil || !slices.Contains(f.slots, s) {
		a.showHUD("warn", trAs("来源窗口已不可用", "Source window unavailable"))
		return
	}
	f.tools.back = &fuseReturn{s, fuseNow().Add(5 * time.Second), do}
	if f.cur == s {
		a.fuseArrived()
		return
	}
	a.fuseSwitch(s)
}

// fuseArrived：当前窗口换好了。等的正是它就接着做；到了别的窗口或等太久都作废。
func (a *app) fuseArrived() {
	t := &a.fuse.tools
	b := t.back
	t.back = nil
	if b != nil && b.to == a.fuse.cur && fuseNow().Before(b.till) {
		b.do()
	}
}

func (a *app) fuseToolsOpen(create bool) {
	f := a.fuse
	if f == nil {
		return
	}
	if len(a.pending) > 0 || len(a.enterAsk) > 0 || a.deliverBusy {
		a.fuseShowMain(-1, false)
		return
	}
	t := &f.tools
	t.visible = true
	if !a.bark.loaded && slices.ContainsFunc(a.store.Settings().FusionRules, func(r store.FusionRule) bool { return r.Bark }) {
		a.fuseLoadBark()
	}
	if create {
		t.creating = true
		t.clearEditor()
	} else if _, count := a.fuseToolsBadge(); count > 0 && t.edit == nil {
		t.creating = false
	}
	a.fuseSetOpen(true)
	a.fuseToolsRepaint()
}

func (a *app) fuseToolsRepaint() {
	if f := a.fuse; f != nil && f.win != nil {
		f.win.Invalidate()
	}
	if a.panel != nil {
		a.panel.Invalidate()
	}
}

func (a *app) fuseRuleEdit(rule store.FusionRule) {
	f := a.fuse
	t := &f.tools
	rule.Bundle = f.cur.Bundle
	if rule.Kind == fuseTerm && rule.Bundle == fuseAlma {
		rule.Kind, rule.Pane = fuseArea, ""
	}
	rule.Rows = slices.Clone(rule.Rows)
	rule.NoteIDs = slices.Clone(rule.NoteIDs)
	rule.Exclude = slices.Clone(rule.Exclude)
	if rule.Kind == fuseMemory && rule.Section == "" {
		rule.Section = a.captureSection()
	}
	t.clearEditor()
	if rule.Follow {
		if r := t.runs[rule.ID]; r != nil && r.source == f.cur {
			rule.Area, rule.Exclude, t.anchor = r.rule.Area, slices.Clone(r.rule.Exclude), r.anchor
		} else if p, ok := f.cur.pausedRules[rule.ID]; ok {
			rule.Area, rule.Exclude, t.anchor = p.rule.Area, slices.Clone(p.rule.Exclude), p.anchor
		}
	}
	if fuseUsesNote(rule) {
		t.answer.section = a.captureSection()
		if t.answer.section == store.SectionClipboard || a.sectionBlurred(t.answer.section) {
			t.answer.section = ""
		}
		if rule.Note != "" {
			t.answer.source = 1
		}
	}
	t.edit, t.editID = &rule, rule.ID
	if rule.Next != "" && rule.Kind == fuseArea {
		a.fuseStartPlan()
	}
	t.carryTo = nil
	if rule.Kind == fuseCarry {
		if run := t.runs[rule.ID]; run != nil {
			t.carryTo = run.target
		}
		if t.carryTo == nil {
			for _, s := range f.slots {
				if isFuseAI(s.Bundle) && s.Bundle != rule.Bundle {
					if t.carryTo != nil {
						t.carryTo = nil
						break
					}
					t.carryTo = s
				}
			}
		}
	}
	t.creating = false
	t.initialDraft = t.editorDraft()
}

func fuseCompile(r store.FusionRule) (*regexp.Regexp, error) {
	if r.Kind == fuseArea && (r.Change || r.TerminalEvent != "") {
		return nil, nil
	}
	p := strings.TrimSpace(r.Pattern)
	if p == "" || len(p) > 512 {
		return nil, fmt.Errorf("请填写匹配内容，最多 512 字节")
	}
	if !r.Regex {
		p = "(?i)" + regexp.QuoteMeta(p)
	}
	re, err := regexp.Compile(p)
	if err != nil || re.MatchString("") {
		return nil, fmt.Errorf("请检查正则表达式，不能匹配空文本")
	}
	return re, nil
}

// 只引用选定的原文行。行号之外再校验摘要，防止增删、替换行后取错私人内容。
func fuseNoteLines(n store.Note, rows []int) ([]string, string) {
	if n.Blur || n.Section == store.SectionClipboard || n.Text == "" || len(rows) == 0 {
		return nil, ""
	}
	lines := strings.Split(n.Text, "\n")
	var out []string
	for _, i := range rows {
		if i < 0 || i >= len(lines) || strings.TrimSpace(lines[i]) == "" {
			return nil, ""
		}
		out = append(out, strings.TrimSpace(lines[i]))
	}
	return out, fmt.Sprintf("%x", sha256.Sum256([]byte(strings.Join(out, "\n"))))
}

func (a *app) fuseAllowed(r store.FusionRule) ([]string, bool) {
	n, ok := a.store.Note(r.Note)
	lines, sum := fuseNoteLines(n, r.Rows)
	return lines, ok && !a.sectionBlurred(n.Section) && sum != "" && sum == r.Digest
}

func (a *app) fuseMakeStep(r store.FusionRule, target *fuseSlot, draft *store.Note, saveOnly bool) (*fuseRunState, error) {
	f := a.fuse
	if f == nil || f.cur == nil || r.Bundle != f.cur.Bundle || slices.Contains(a.store.Settings().ExcludedApps, r.Bundle) {
		return nil, fmt.Errorf("该窗口未关联或已排除捕获")
	}
	if err := checkTerminalRule(r); err != nil {
		return nil, err
	}
	if !validFuseArea(r) {
		return nil, fmt.Errorf("%s", trAs("请先框选有效的监听区域", "Select a valid area first"))
	}
	if r.Kind == fuseArea || r.Kind == fuseTerm {
		if r.TerminalEvent != "" {
			r.Pattern, r.Regex = "", false
		}
		if r.TerminalEvent != termQuiet {
			r.QuietSeconds = 0
		}
		if r.Bark {
			if err := a.bark.check(&r); err != nil {
				return nil, err
			}
		} else {
			r.BarkText, r.BarkOptions = "", store.FusionBarkOptions{}
		}
		if !validFuseWait(r.WaitSeconds) {
			return nil, fmt.Errorf("%s", fuseWaitIssue())
		}
		if !fuseNeedsTarget(r.Action) {
			r.Web = store.FusionWebTarget{}
		}
		if !fuseWebAction(r.Action) {
			r.Confirm = false
		}
		if !r.Confirm {
			r.Success, r.Failure, r.ResultArea = "", "", store.FusionRect{}
		} else {
			r.Success = strings.TrimSpace(r.Success)
			r.Failure = strings.TrimSpace(r.Failure)
			if r.Success == "" || strings.EqualFold(r.Success, r.Failure) || len(r.Success) > 512 || len(r.Failure) > 512 {
				return nil, fmt.Errorf("%s", trAs("请填写成功关键词，失败词须不同，每项最多 512 字节", "Use distinct result keywords, up to 512 bytes"))
			}
			if r.ResultArea != (store.FusionRect{}) && !validFuseArea(store.FusionRule{Kind: fuseArea, Area: r.ResultArea}) {
				return nil, fmt.Errorf("%s", trAs("请重新选择结果范围", "Reselect the result area"))
			}
		}
		if r.Change {
			r.Pattern = ""
			r.Regex = false
		}
		if r.Action != fuseReply {
			if !fuseTakesText(r.Action) || !fuseNoteMarker.MatchString(r.Param) || r.Digest != "" || len(r.Rows) > 0 {
				r.Note, r.NoteIDs = "", nil
			}
			r.Digest, r.Rows = "", nil
		} else {
			r.NoteIDs = nil
		}
		if r.Action != fuseSave {
			r.Section = ""
		}
		if !fuseTakesText(r.Action) {
			r.Param = ""
		}
	}
	run := &fuseRunState{source: f.cur, target: f.cur, rule: r}
	if r.Follow {
		if f.tools.edit != nil && f.tools.edit.ID == r.ID {
			run.anchor = f.tools.anchor
		} else {
			run.anchor = f.cur.pausedRules[r.ID].anchor
		}
	}
	if r.Kind == fuseTerm {
		if r.Bundle != fuseAlma || r.Pane == "" {
			return nil, fmt.Errorf("请选择 Alma 的本地 Herdr 窗格")
		}
	} else if r.Kind != fuseArea && !isFuseAI(r.Bundle) {
		return nil, fmt.Errorf("请切换到 Claude 或 Codex 客户端")
	}
	if err := a.fuseCheckAction(r); err != nil && !(saveOnly && r.Kind == fuseArea && fuseBrowser(r.Bundle) && fuseWebAction(r.Action) && r.Web.Role == fuseWebPoint) {
		return nil, err
	}
	switch r.Kind {
	case fuseTerm, fuseAnswer, fuseArea:
		var err error
		if run.re, err = fuseCompile(r); err != nil {
			return nil, err
		}
		if fuseTakesText(r.Action) {
			if _, problem := a.fuseRenderParam(r, run.re, ""); problem != "" {
				return nil, fmt.Errorf("%s", problem)
			}
		}
		if fuseUsesNote(r) {
			if draft != nil {
				if strings.TrimSpace(draft.Text) == "" {
					return nil, fmt.Errorf("请先填写笔记内容")
				}
				if _, sum := fuseNoteLines(*draft, r.Rows); sum == "" || sum != r.Digest {
					return nil, fmt.Errorf("请勾选允许取用的行")
				}
			} else if _, ok := a.fuseAllowed(r); !ok {
				return nil, fmt.Errorf("请重新核对笔记和允许使用的行")
			}
		}
	case fuseMemory:
		if !a.fuseSectionOK(r.Section) {
			return nil, fmt.Errorf("请选择现有的笔记分组")
		}
	case fuseCarry:
		if target == nil || !slices.Contains(f.slots, target) || !isFuseAI(target.Bundle) || target.Bundle == r.Bundle || slices.Contains(a.store.Settings().ExcludedApps, target.Bundle) {
			return nil, fmt.Errorf("请在左侧加入另一个 AI 客户端并选择目标")
		}
		run.target = target
	default:
		return nil, fmt.Errorf("请选择规则类型")
	}
	return run, nil
}

func (a *app) fuseSectionOK(id string) bool {
	return id != store.SectionClipboard && slices.ContainsFunc(a.store.Sections(), func(s store.Section) bool { return s.ID == id })
}

func (a *app) fuseSaveRun(run *fuseRunState, draft *store.Note) error {
	r, err := a.store.SaveFusionRule(run.rule, draft)
	if err != nil {
		return err
	}
	run.rule = r
	a.fuseEnableRun(run)
	return nil
}

func (a *app) fusePauseRule(r *fuseRunState) {
	f := a.fuse
	if f.cur.pausedRules == nil {
		f.cur.pausedRules = make(map[string]fusePaused)
	}
	f.cur.pausedRules[r.rule.ID] = fusePaused{r.target, r.content, r.anchor, r.rule, time.Time{}}
	if r.flow != nil {
		f.tools.stopFlow(r.flow, trAs("手动暂停", "Paused manually"))
	}
	f.tools.stopRun(r.rule.ID)
	a.fuseToolsRepaint()
}

func (a *app) fuseResumeRule(rule store.FusionRule) {
	f := a.fuse
	run, err := a.fuseMakeRun(rule, f.cur.pausedRules[rule.ID].target, nil)
	if err != nil {
		a.fuseRuleEdit(rule)
		f.tools.feedback = tr(err.Error())
		a.fuseToolsOpen(false)
		return
	}
	a.fuseEnableRun(run)
}

func (a *app) fuseEnableRun(run *fuseRunState) {
	t := &a.fuse.tools
	if t.runs == nil {
		t.runs = make(map[string]*fuseRunState)
	}
	t.stopRun(run.rule.ID)
	t.stopWatch(run.rule.Pane)
	for _, s := range a.fuse.slots {
		delete(s.pausedRules, run.rule.ID)
	}
	t.runs[run.rule.ID] = run
	run.initial = run.flow == nil
	if seq := run.flow; seq != nil {
		if run.rule.WaitSeconds > 0 {
			seq.until = fuseNow().Add(fuseStepWait(run.rule))
		}
		for _, step := range seq.steps {
			step.prepareResult()
		}
		for _, step := range seq.steps[1:] {
			t.stopRun(step.rule.ID)
			t.runs[step.rule.ID] = step
			for _, s := range a.fuse.slots {
				delete(s.pausedRules, step.rule.ID)
			}
		}
	}
	t.clearEditor()
	t.creating = false
	t.next = time.Time{}
	a.fuseToolsRepaint()
}

func fuseLines(raw string) []string {
	ls := strings.Split(strings.ReplaceAll(raw, "\r", ""), "\n")
	ls = ls[max(len(ls)-240, 0):]
	for j, s := range ls {
		ls[j] = strings.TrimSpace(s)
	}
	return slices.DeleteFunc(ls, func(x string) bool { return x == "" })
}

// 屏幕快照可能滚动，也可能只刷新进度。相同行按出现次数抵消，静止屏幕不会反复提示。
// 只在内存留摘要，已匹配的短片段在处理或暂停后释放。
func (r *fuseRunState) newLines(raw string) ([]string, bool) {
	lines := fuseLines(raw)
	old := map[string]int{}
	for _, s := range r.prior {
		old[s]++
	}
	prior := r.prior
	changed := !r.primed || len(prior) != len(lines)
	r.prior = prior[:0]
	var fresh []string
	for i, s := range lines {
		sum := sha256.Sum256([]byte(s))
		key := string(sum[:])
		if i < len(prior) && prior[i] != key {
			changed = true
		}
		r.prior = append(r.prior, key)
		if old[key] > 0 {
			old[key]--
		} else if r.primed {
			fresh = append(fresh, s)
		}
	}
	r.primed = true
	return fresh, changed
}

var fuseCommitment = regexp.MustCompile("(?i)(以后|今后|往后|从现在起|记住|默认|一律|始终|每次都|总是|不要再|never |always |from now on|by default)")

func fuseMemoryText(s string) string {
	for _, line := range fuseLines(s) {
		if len(line) <= 1200 && fuseCommitment.MatchString(line) && !strings.ContainsAny(line, "?？") {
			return line
		}
	}
	return ""
}

// 自动交接只认明确标注的进度，整段对话不进入待处理区。
func fuseProgress(lines []string) []string {
	var out []string
	for _, line := range lines {
		l := strings.TrimLeft(line, " >-•*#0123456789.、")
		for _, tag := range []string{"完成", "已完成", "进度", "已验证", "待办", "待处理", "未完成", "问题", "下一步", "接下来", "Done", "Next", "TODO"} {
			if strings.HasPrefix(l, tag) {
				out = append(out, clipRunes(l, 160))
				break
			}
		}
		if len(out) == 3 {
			break
		}
	}
	return out
}

func (r *fuseRunState) suggest(why, excerpt string, lines []string) {
	n := 1
	if r.pending != nil && !r.pending.noted { // 只提醒的那条不计入之后的命中次数
		n += r.pending.hits
	}
	r.pending = &fuseSuggestion{reason: why, fuseMatch: fuseMatches(r.re, excerpt), text: lines, skip: make([]bool, len(lines)), hits: n}
}

func (a *app) fuseConsider(r *fuseRunState, input string) bool {
	input = strings.TrimSpace(input)
	if input == "" {
		return false
	}
	switch r.rule.Kind {
	case fuseTerm, fuseArea:
		return a.fuseMatchBatch(r, []string{input}, &fuseActionBatch{})
	case fuseAnswer:
		if fuseHasMatch(r.re, input) {
			if lines, ok := a.fuseAllowed(r.rule); ok {
				r.suggest(tr("匹配笔记"), input, lines)
				return true
			}
			r.issue = tr("笔记已变更，请重新确认范围")
			r.pending = nil
		}
	case fuseMemory:
		if sentence := fuseMemoryText(input); sentence != "" {
			r.suggest(tr("发现长期约定"), "", []string{sentence})
			return true
		}
	case fuseCarry:
		if r.pending != nil && r.pending.editing {
			return false
		}
		lines := fuseLines(input)
		summary := fuseProgress(lines)
		if len(summary) == 0 && len(lines) > 0 {
			summary = []string{clipRunes(lines[0], 160)}
		} // 用户主动选取的文字
		if len(summary) > 0 {
			r.suggest(tr("工作续接"), "", summary)
			return true
		}
	}
	return false
}

var fuseReadPane = readHerdrPane

// 同一轮共用读窗和识别。任一规则出现新文字就加速，光标闪动不算新内容。
func (t *fuseTools) interval() time.Duration {
	switch {
	case t.quiet >= 6:
		return 2 * time.Second
	case t.quiet >= 3:
		return time.Second
	default:
		return 500 * time.Millisecond
	}
}

// 任一时刻只有一轮后台读取。界面只接受仍绑定同一规则和同一窗口的结果。
func (a *app) fuseToolsTick(front macos.FrontApp) {
	f := a.fuse
	t := &f.tools
	a.fuseFlushBark()
	a.fuseWatchTick()
	cur := f.cur
	frontOK := f.canMark() && front.PID == cur.PID && front.BundleID == cur.Bundle
	a.fuseTellLeft(front, frontOK)
	if frontOK != t.frontOK {
		if cur != nil && cur.Bundle == fuseOtty && t.reading {
			t.revision.Add(1)
		}
		t.frontOK = frontOK
		if frontOK {
			for _, r := range t.runs {
				if r.rule.Change || r.flow != nil || directTerminal(r.rule) && r.rule.Bundle == fuseOtty {
					r.primed = false
				}
			}
			t.next = time.Time{}
		}
	}
	if p := t.sample; p != nil {
		// Toskr 暂时持焦时只保留用户正在选词的快照，切到其他应用仍清空。
		wait := !frontOK && f.canMark() && front.PID == a.sys.SelfPID()
		if (!frontOK && !wait) || !f.open || !t.visible || t.edit == nil || p.run.source != cur || slices.Contains(a.store.Settings().ExcludedApps, cur.Bundle) {
			t.stopSample()
			a.fuseToolsRepaint()
		} else if wait != p.waiting && !p.held {
			t.stopSample()
			t.startSample(cur)
			if t.sample != nil {
				t.sample.waiting = wait
			}
			a.fuseToolsRepaint()
		}
	}
	// 超时不受自适应取样间隔或正在进行的 OCR 影响。
	for _, r := range t.runs {
		if q := r.flow; q != nil && q.steps[q.index] == r && !q.busy && !q.stopped.Load() && a.flowExpired(q) {
			a.fuseToolsRepaint()
		}
	}
	if len(t.runs) == 0 && (t.sample == nil || !frontOK) || t.reading || fuseNow().Before(t.next) || f.parked || f.tow.on || f.want != nil || f.shot || t.picking != nil || f.overview != nil {
		return
	}
	if t.next.IsZero() {
		t.quiet = 0
	}
	var scans []fuseScan
	terms := map[string][]*fuseRunState{}
	direct := map[string]*terminalRequest{}
	addTerminal := func(r *fuseRunState, preview bool) {
		pane := r.rule.Pane
		if direct[pane] == nil {
			direct[pane] = &terminalRequest{}
		}
		direct[pane].add(r, preview)
	}
	if p := t.sample; p != nil && frontOK && !p.held {
		if directTerminal(p.run.rule) {
			addTerminal(&p.run, true)
		} else {
			scans = append(scans, newFuseScan(&p.run))
		}
	}
	frame := f.markBounds()
	settings := a.store.Settings()
	excluded := settings.ExcludedApps
	for _, rule := range settings.FusionRules {
		id := rule.ID
		r := t.runs[id]
		if r == nil {
			continue
		}
		if slices.Contains(excluded, r.source.Bundle) || slices.Contains(excluded, r.target.Bundle) {
			t.stopRun(id)
			a.fuseToolsRepaint()
			continue
		}
		if fuseUsesNote(r.rule) {
			if _, ok := a.fuseAllowed(r.rule); !ok {
				t.stopRun(id)
				a.fuseToolsRepaint()
				continue
			}
		}
		if q := r.flow; q != nil {
			if q.stopped.Load() || q.busy {
				continue
			}
		}
		canRead := r.rule.Kind == fuseTerm || cur == r.source && (frontOK || directTerminal(r.rule) && cur.Bundle == fuseAlma)
		if r.source.away || !canRead {
			r.noteDecision(decisionFront)
			if r.showDecisions && f.open && t.visible {
				a.fuseToolsRepaint()
			}
			continue
		}
		if r.rule.Kind == fuseTerm {
			if !r.paneLost && r.poll {
				terms[r.rule.Pane] = append(terms[r.rule.Pane], r)
			}
		} else if directTerminal(r.rule) {
			if !r.paneLost && (!herdrStream(r.rule) || r.poll) {
				addTerminal(r, false)
			}
		} else {
			if r.receipt != nil && r.flow.steps[r.flow.index] == r {
				result := newFuseScan(&r.receipt.read)
				result.resultFor = r
				scans = append(scans, result)
				if r.waitingResult() {
					continue
				}
			}
			scans = append(scans, newFuseScan(r))
		}
	}
	if len(terms) == 0 && len(scans) == 0 && len(direct) == 0 {
		t.next = fuseNow().Add(500 * time.Millisecond)
		return
	}
	t.reading = true
	t.next = fuseNow()
	changed := false // 只在主线程合并各规则的结果
	rev := t.revision.Load()
	config := a.localOCR.config()
	pid, id, bundle := cur.PID, cur.ID, cur.Bundle
	fuseAsync(func() {
		if len(scans) > 0 {
			valid := func() bool { return !f.done.Load() && rev == t.revision.Load() }
			selected, areas := fuseScanWindow(pid, id, frame, scans, valid, config)
			a.onMain(func() {
				if a.fuse != f || !valid() || f.cur != cur || !f.canMark() || t.picking != nil || f.markBounds() != frame {
					return
				}
				excluded := a.store.Settings().ExcludedApps
				var batch fuseActionBatch
				for i, scan := range scans {
					r := scan.r
					if slices.Contains(excluded, r.source.Bundle) || slices.Contains(excluded, r.target.Bundle) {
						continue
					}
					if owner := scan.resultFor; owner != nil {
						if t.runs[owner.rule.ID] == owner && !owner.flow.stopped.Load() {
							scan.applyScope(areas[i])
							changed = a.fuseAcceptResult(owner, scan, areas[i], &batch) || changed
						}
					} else if p := t.sample; p != nil && r == &p.run && t.visible && f.open && !p.held {
						scan.applyScope(areas[i])
						t.edit.Area, t.edit.Exclude = r.rule.Area, r.rule.Exclude
						changed = p.accept(scan, areas[i].Lines) || changed
					} else if t.runs[r.rule.ID] == r {
						scan.applyScope(areas[i])
						changed = a.fuseAcceptScan(scan, &areas[i], selected, &batch) || changed
					}
				}
				a.fuseToolsRepaint()
			})
		}
		for pane, req := range direct {
			if f.done.Load() || t.revision.Load() != rev {
				break
			}
			var view terminalSnapshot
			var err error
			if bundle == fuseOtty {
				view, err = readOttySnapshot(pid, id, pane, *req)
			} else {
				view, err = readHerdrSnapshot(pane, req.screen)
			}
			a.onMain(func() {
				if a.fuse != f || t.revision.Load() != rev || f.cur != cur || cur.ID != id || cur.PID != pid || cur.away || f.parked || f.shot || f.want != nil || f.overview != nil || t.picking != nil || slices.Contains(a.store.Settings().ExcludedApps, bundle) {
					return
				}
				changed = a.deliverTerminal(req.runs, view, err) || changed
				a.fuseToolsRepaint()
			})
		}
		for pane, runs := range terms {
			if f.done.Load() {
				return
			}
			screen, err := fuseReadPane(pane)
			a.onMain(func() {
				if a.fuse != f {
					return
				}
				var batch fuseActionBatch
				for _, r := range runs {
					if t.runs[r.rule.ID] != r {
						continue
					}
					if err != nil {
						r.issue = tr(err.Error())
						r.noteDecision(decisionUnreadable)
						r.paneLost = err == errHerdrChanged
						r.primed = false
						continue
					}
					r.issue = ""
					fresh, updated := r.newLines(screen)
					changed = changed || updated
					if !a.fuseMatchBatch(r, fresh, &batch) {
						r.observed(r.pending, r.event, updated, false)
					}
				}
				a.fuseToolsRepaint()
			})
		}
		a.onMain(func() {
			t.reading = false
			// 结束后再计时，慢识别不追赶。新预览或切窗已经要求立即读取时保留原请求。
			if a.fuse != f || t.next.IsZero() || t.revision.Load() != rev {
				return
			}
			before := t.interval()
			t.quiet = min(6, t.quiet+1)
			if changed {
				t.quiet = 0
			}
			t.next = fuseNow().Add(t.interval())
			if before != t.interval() {
				a.fuseToolsRepaint()
			}
		})
	})
}
