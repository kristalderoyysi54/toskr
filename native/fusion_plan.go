package main

import (
	"crypto/rand"
	"fmt"
	"reflect"
	"slices"
	"strconv"
	"strings"

	"github.com/egoist/mygo/ui"
	"github.com/toskr/native/internal/macos"
	"github.com/toskr/native/internal/store"
)

// 所有步骤在同一个编辑会话中修改。退出前不写配置，也不修改正在运行的规则。
type fusePlanStep struct {
	ai             *fuseFlowHint
	rule           *store.FusionRule
	anchor         *macos.FusionPanel
	waitText       string
	sample, result string
	unchanged      bool
}
type fusePlanDrag struct{ rule *store.FusionRule }

func (t *fuseTools) planIndex() int {
	return slices.IndexFunc(t.plan, func(s fusePlanStep) bool { return s.rule == t.edit })
}

func (a *app) fuseStartPlan() {
	t := &a.fuse.tools
	t.plan = []fusePlanStep{{rule: t.edit, anchor: t.anchor, waitText: t.waitText, sample: t.example}}
	if t.edit.Next != "" {
		a.fuseLinkSteps(t.edit.Next)
	}
}

func (a *app) fuseLinkSteps(id string) {
	f := a.fuse
	t := &f.tools
	saved := a.store.Settings().FusionRules
	original := len(t.plan)
	for id != "" {
		i := slices.IndexFunc(saved, func(r store.FusionRule) bool { return r.ID == id && r.Kind == fuseArea && r.Bundle == f.cur.Bundle })
		if i < 0 || slices.ContainsFunc(t.plan, func(s fusePlanStep) bool { return s.rule.ID == id }) {
			t.plan = t.plan[:original]
			t.feedback = trAs("关联无效或形成循环，请更换步骤", "Invalid or circular step")
			a.showHUD("warn", t.feedback)
			return
		}
		r := saved[i]
		anchor := f.cur.pausedRules[id].anchor
		if live := t.runs[id]; live != nil && live.source == f.cur {
			anchor = live.anchor
		}
		t.plan = append(t.plan, fusePlanStep{rule: &r, anchor: anchor})
		id = r.Next
	}
}

func (a *app) fusePlanSelect(i int) {
	f := a.fuse
	t := &f.tools
	if old := t.planIndex(); old >= 0 {
		t.plan[old].anchor = t.anchor
	}
	t.stopSample()
	t.bark.resetForm()
	t.notePick = nil
	t.checking = nil
	t.edit, t.anchor = t.plan[i].rule, t.plan[i].anchor
	t.deleting, t.feedback, t.example, t.webIssue = nil, "", t.plan[i].sample, ""
	t.trialOpen, t.matchRaw = false, false
	t.trial = fuseMatch{}
	a.fuseToolsRepaint()
}

func (a *app) fusePlanAdd() {
	t := &a.fuse.tools
	if len(t.plan) == 0 {
		a.fuseStartPlan()
	}
	r := t.edit
	s := &store.FusionRule{Bundle: r.Bundle, Kind: fuseArea, Pane: r.Pane, Area: r.Area, Exclude: slices.Clone(r.Exclude), Follow: r.Follow}
	t.plan = append(t.plan, fusePlanStep{rule: s, anchor: t.anchor})
	a.fusePlanSelect(len(t.plan) - 1)
}

func (t *fuseTools) planLocked() bool {
	return t.checking != nil || t.webIssue != "" && t.edit.Web.Role != "" && t.edit.Web.Role != fuseWebPoint
}

// 调整共享步骤的顺序或时限时，保留其他入口的原有配置。
func (a *app) fuseCommitPlan(saveOnly bool) error {
	f := a.fuse
	t := &f.tools
	st := a.store.Settings()
	saved := slices.Clone(st.FusionRules)
	t.plan[t.planIndex()].anchor = t.anchor
	positions := map[string]int{}
	inside := map[string]bool{}
	for i, x := range saved {
		positions[x.ID] = i
	}
	for _, s := range t.plan {
		inside[s.rule.ID] = true
	}
	shared := map[string]bool{}
	for _, x := range saved {
		if inside[x.ID] {
			continue
		}
		for id := x.Next; id != "" && inside[id] && !shared[id]; {
			shared[id] = true
			i, ok := positions[id]
			if !ok {
				break
			}
			id = saved[i].Next
		}
	}
	rules := make([]store.FusionRule, len(t.plan))
	next := ""
	for i := len(t.plan) - 1; i >= 0; i-- {
		r := *t.plan[i].rule
		if r.ID != "" {
			if _, ok := positions[r.ID]; !ok {
				return fmt.Errorf("%s", trAs("步骤已被删除，请重新打开流程", "A step was removed. Reopen the flow."))
			}
		}
		if shared[r.ID] {
			old := saved[positions[r.ID]]
			if old.Next != next || !reflect.DeepEqual(old, r) {
				r.ID = ""
			}
		}
		if r.ID == "" {
			r.ID = rand.Text()
		}
		r.Next = next
		rules[i] = r
		next = r.ID
	}
	for _, r := range rules {
		if i, ok := positions[r.ID]; ok {
			saved[i] = r
		} else {
			positions[r.ID] = len(saved)
			saved = append(saved, r)
		}
	}
	first, err := a.fuseBuildRun(rules[0], nil, nil, saved, saveOnly)
	if err != nil {
		return err
	}
	steps := []*fuseRunState{first}
	if first.flow != nil {
		steps = first.flow.steps
	}
	for i, r := range steps {
		r.anchor = t.plan[i].anchor
		saved[positions[r.rule.ID]] = r.rule
	}
	st.FusionRules = saved
	if err := a.store.SetSettings(st); err != nil {
		return fmt.Errorf("%s", tr("规则保存失败"))
	}
	if !saveOnly {
		a.fuseEnableRun(first)
		return nil
	}
	for _, r := range steps {
		a.fuseKeepPaused(r)
	}
	t.clearEditor()
	a.fuseToolsRepaint()
	return nil
}

func (a *app) fuseKeepPaused(r *fuseRunState) {
	f := a.fuse
	f.tools.stopRun(r.rule.ID)
	for _, s := range f.slots {
		delete(s.pausedRules, r.rule.ID)
	}
	if f.cur.pausedRules == nil {
		f.cur.pausedRules = make(map[string]fusePaused)
	}
	f.cur.pausedRules[r.rule.ID] = fusePaused{target: f.cur, anchor: r.anchor, rule: r.rule}
}

// 和实际启用共用步骤校验。这里只读取草稿，不能启动监听或核对真实网页。
func (a *app) fusePlanIssues() []string {
	_, issues := a.fuseCheckPlan()
	return issues
}

func (a *app) fuseCheckPlan() ([]*fuseRunState, []string) {
	return a.fuseCheckSteps(a.fuse.tools.plan)
}

func (a *app) fuseCheckSteps(plan []fusePlanStep) ([]*fuseRunState, []string) {
	t := &a.fuse.tools
	steps := make([]*fuseRunState, len(plan))
	issues := make([]string, len(plan))
	scope := ""
	for i, s := range plan {
		r := *s.rule
		step, err := a.fuseMakeStep(r, nil, nil, false)
		steps[i] = step
		if err != nil {
			issues[i] = tr(err.Error())
		} else if i > 0 && t.stepInUse(r.ID, plan[0].rule.ID) {
			issues[i] = trAs("请先暂停独立运行的下一条规则", "Pause the next rule first")
		} else {
			scope, issues[i] = fuseStepScope(scope, r)
		}
		if t.edit == s.rule && t.webIssue != "" && fuseNeedsTarget(r.Action) {
			issues[i] = t.webIssue
		}
	}
	return steps, issues
}

func fuseMissingStep(r *store.FusionRule) string {
	switch {
	case !validFuseWait(r.WaitSeconds):
		return trAs("等待无效", "Timeout")
	case !validFuseArea(*r):
		return trAs("缺范围", "Area")
	case !r.Change && r.TerminalEvent == "" && strings.TrimSpace(r.Pattern) == "":
		return trAs("缺条件", "Match")
	case ottyWrite(*r) && !ottyTarget(macos.FusionWebTarget(r.Web)):
		return trAs("待绑定", "Bind")
	case fuseNeedsTarget(r.Action) && r.Web.Role == "":
		return trAs("缺目标", "Target")
	case fuseWebAction(r.Action) && r.Web.Role == fuseWebPoint:
		return trAs("待核对", "Verify")
	case r.Confirm && fuseWebAction(r.Action) && strings.TrimSpace(r.Success) == "":
		return trAs("缺结果", "Result")
	case (r.Action == fuseWebSend || r.Action == fuseWrite || fuseReplaces(r.Action)) && strings.TrimSpace(r.Param) == "":
		return trAs("缺文本", "Text")
	default:
		return trAs("需修改", "Check")
	}
}

func (a *app) fusePlanView(c *ui.Context, k tokens, issues []string) {
	t := &a.fuse.tools
	_, height := c.Size()
	pad, rowH := float32(9), float32(34)
	if height < 560 {
		pad, rowH = 6, 26
	}
	// 草稿重排、增删后不套用原顺序的进度。
	first := t.runs[t.plan[0].rule.ID]
	live := first != nil && first.source == a.fuse.cur && first.flow != nil && slices.EqualFunc(t.plan, first.flow.steps, func(step fusePlanStep, run *fuseRunState) bool {
		return reflect.DeepEqual(*step.rule, run.rule)
	})
	ui.Column(c).FillWidth().Key("flow-order").Padding(pad, 10).Radius(rr(12)).Background(k.card).Children(func() {
		ui.Row(c).AlignItems(ui.Center).Gap(5).Children(func() {
			licon(c, "list-ordered", 15, fuseBlue(k))
			text(c, trAs("执行顺序", "Steps"), 12, 17, 600, k.fg).Grow(1)
			fuseTip(c, k, trAs("点击编辑 · 拖动排序", "Click to edit · Drag to sort"))
			if fuseAreaLink(c, k, "simulate-flow", "flask-conical", trAs("整条试跑", "Test flow")) {
				if t.planLocked() {
					a.showHUD("info", trAs("请先完成操作目标核对", "Finish verifying the target first"))
				} else {
					t.stopSample()
					t.simulation = &fuseSimulation{}
					a.fuseToolsRepaint()
				}
			}
		})
		var current fuseRuleState
		var tip string
		var move *store.FusionRule
		dest, edit, remove := -1, -1, -1
		for i, step := range t.plan {
			r := step.rule
			row := ui.Row(c).FillWidth().Height(rowH).AlignItems(ui.Center).Gap(4).Padding(0, 3).Radius(rr(7)).Key("flow-row-" + itoa(i))
			col := k.muted
			if d, over := ui.DragOver[fusePlanDrag](row); over && d.rule != r {
				row.Border(1, fuseBlue(k))
			}
			if d, ok := ui.Drop[fusePlanDrag](row); ok && d.rule != r {
				move, dest = d.rule, i
			}
			if t.edit == r {
				col = fuseBlue(k)
				row.Background(col.Alpha(.09))
			} else if row.Hovered() {
				row.Background(k.track)
			}
			state := fuseRuleState{ink: col}
			if step.ai != nil {
				var advice string
				state, advice = a.fuseFlowStatus(k, t.plan, i, issues[i])
				if t.edit == r {
					current, tip = state, advice
				}
			} else if issues[i] != "" {
				state = fuseRuleState{fuseMissingStep(r), issues[i], k.amberText}
			} else if live {
				state = a.fuse.ruleState(k, first.flow.steps[i])
			}
			row.Children(func() {
				grip := ui.Box(c).Size(17, rowH).Center().Key("grip-" + itoa(i)).Role(ui.RoleButton).Label(trAs("拖动步骤 ", "Move step ") + itoa(i+1))
				grip.Drag(fusePlanDrag{r})
				grip.Children(func() { licon(c, "grip-vertical", 14, col) })
				if a.fuseStepSummary(c, k, i, len(t.plan), rowH, *r, state) {
					edit = i
				}
				if i == 0 {
					ui.Box(c).Width(22)
				} else if a.iconButton(c, k, "minus", 22, 13, trAs("移出流程，保留已存规则", "Remove from flow, keep saved rule")) {
					remove = i
				}
			})
		}
		t.fuseWaitEditor(c, k)
		// 窗格绑定的提示只放在写入目标旁边。
		binding := ottyWrite(*t.edit) && !ottyTarget(macos.FusionWebTarget(t.edit.Web))
		if i := t.planIndex(); i >= 0 && t.plan[i].ai != nil {
			fuseFlowHelp(c, k, current, tip)
		} else if i >= 0 && issues[i] != "" && validFuseWait(t.edit.WaitSeconds) && !binding {
			text(c, issues[i], 11, 16, 500, k.amberText).Wrap()
		} else if i >= 0 && live && first.flow.stopped.Load() {
			if e := first.flow.steps[i].event; e != nil && e.failed {
				text(c, e.status, 11, 16, 500, k.danger).Wrap()
			}
		}
		// 切换步骤会取消 Otty 的选择，异步回调只接受原草稿。
		if t.planLocked() && !(edit >= 0 && ottyWrite(*t.edit)) {
			return
		}
		switch {
		case dest >= 0:
			from := slices.IndexFunc(t.plan, func(s fusePlanStep) bool { return s.rule == move })
			if from >= 0 {
				s := t.plan[from]
				t.plan = slices.Insert(slices.Delete(t.plan, from, from+1), dest, s)
			}
		case edit >= 0 && edit != t.planIndex():
			a.fusePlanSelect(edit)
		case remove > 0:
			if t.plan[remove].rule == t.edit {
				a.fusePlanSelect(remove - 1)
			}
			t.plan = slices.Delete(t.plan, remove, remove+1)
			if len(t.plan) == 1 && !fuseWebAction(t.edit.Action) {
				t.edit.WaitSeconds, t.plan[0].waitText = 0, ""
			}
		}
	})
}

func fuseParents(saved []store.FusionRule) map[string][]string {
	parents := map[string][]string{}
	for _, r := range saved {
		if r.Next != "" {
			parents[r.Next] = append(parents[r.Next], r.ID)
		}
	}
	return parents
}

func (a *app) fuseSequenceEditor(c *ui.Context, k tokens, r *store.FusionRule) {
	t := &a.fuse.tools
	saved := a.store.Settings().FusionRules
	// 追加任一上游步骤都会回到当前流程，不将它们列为候选。
	parents := fuseParents(saved)
	blocked := map[string]bool{}
	queue := []string{r.ID}
	for _, step := range t.plan {
		queue = append(queue, step.rule.ID)
	}
	for len(queue) > 0 {
		id := queue[0]
		queue = queue[1:]
		if !blocked[id] {
			blocked[id] = true
			queue = append(queue, parents[id]...)
		}
	}
	var choices []store.FusionRule
	for _, x := range saved {
		if x.Kind == fuseArea && x.Bundle == r.Bundle && !blocked[x.ID] {
			choices = append(choices, x)
		}
	}
	ui.Column(c).FillWidth().Gap(5).Key("next-rule").Children(func() {
		ui.Row(c).AlignItems(ui.Center).Gap(6).Children(func() {
			licon(c, "link-2", 14, fuseBlue(k))
			text(c, trAs("执行成功后", "After success"), 12, 17, 550, k.fg).Grow(1)
			if linkButton(c, k, "flow-new", trAs("＋ 新建下一步", "+ Add step")) && !t.planLocked() {
				a.fusePlanAdd()
			}
		})
		if len(choices) > 0 {
			label := trAs("不关联下一步", "No next step")
			if len(t.plan) > 1 {
				label = trAs("追加已有规则", "Append saved rule")
			}
			formSelect(c, k, "next", label, 0, func(m *ui.Menu) {
				for _, x := range choices {
					if m.Item(clipRunes(fuseCondition(x), 30)).ID(x.ID).Subtitle(a.fuseActionName(x)).Chosen() && !t.planLocked() {
						if len(t.plan) == 0 {
							a.fuseStartPlan()
						}
						last := t.plan[len(t.plan)-1].rule
						n := len(t.plan)
						a.fuseLinkSteps(x.ID)
						if len(t.plan) > n {
							last.Next = x.ID
						}
					}
				}
			})
		}
		if len(t.plan) > 1 {
			fuseTip(c, k, trAs("从第 1 步开始，只响应新匹配，超时即停。", "Only new matches count. A timeout ends the flow."))
		}
	})
}

func validFuseWait(n int) bool { return n >= 0 && n <= 86400 }

func fuseWaitIssue() string {
	return trAs("请输入 1 至 86400 的整数秒，留空恢复默认。", "Enter 1–86400 seconds or clear for default.")
}

// 空白表示默认值，负数让编辑器保留输入并阻止保存。
func fuseParseSeconds(raw string) int {
	s := strings.TrimSpace(raw)
	if s == "" {
		return 0
	}
	n, err := strconv.Atoi(s)
	if err != nil || n < 1 || !validFuseWait(n) {
		return -1
	}
	return n
}

func (t *fuseTools) waitInput() *string {
	if i := t.planIndex(); i >= 0 {
		return &t.plan[i].waitText
	}
	return &t.waitText
}

func (t *fuseTools) fuseWaitEditor(c *ui.Context, k tokens) {
	i := t.planIndex()
	r, raw := t.edit, t.waitInput()
	if *raw == "" && r.WaitSeconds > 0 {
		*raw = itoa(r.WaitSeconds)
	}
	hint := itoa(fuseDefaultWait(*r))
	if i <= 0 {
		hint = trAs("不限", "No limit")
	}
	label := trAs("最长等待", "Timeout")
	if len(t.plan) > 1 {
		label = trAs("第 "+itoa(i+1)+" 步 · ", "Step "+itoa(i+1)+" · ") + label
	}
	ui.Row(c).FillWidth().AlignItems(ui.Center).Gap(6).Padding(4, 3, 0, 3).Children(func() {
		licon(c, "clock", 14, fuseBlue(k))
		text(c, label, 11, 16, 500, k.fg).Grow(1).SingleLine()
		ui.Column(c).Width(68).Children(func() {
			if formInput(c, k, raw, hint).Label(trAs("最长等待秒数", "Timeout in seconds")).Changed() {
				r.WaitSeconds = fuseParseSeconds(*raw)
			}
		})
		fuseTip(c, k, trAs("秒", "s"))
		ui.Box(c).Width(36).Center().Children(func() {
			if r.WaitSeconds != 0 && linkButton(c, k, "reset-wait", trAs("默认", "Reset")) {
				*raw, r.WaitSeconds = "", 0
			}
		})
	})
	if !validFuseWait(r.WaitSeconds) {
		text(c, fuseWaitIssue(), 11, 16, 500, k.amberText).Wrap()
	}
}
