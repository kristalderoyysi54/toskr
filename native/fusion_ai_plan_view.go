package main

import (
	"slices"
	"strings"

	"github.com/egoist/mygo/ui"
	"github.com/toskr/native/internal/macos"
	"github.com/toskr/native/internal/store"
)

// 先查规则本身，避免未框选区域掩盖真正无法执行的动作。
func (a *app) fuseFlowStatus(k tokens, plan []fusePlanStep, i int, issue string) (fuseRuleState, string) {
	s := plan[i]
	r := *s.rule
	bad := func(msg string) fuseRuleState { return fuseRuleState{trAs("需修改", "Fix"), msg, k.danger} }
	pick := func(msg string) fuseRuleState { return fuseRuleState{trAs("待选择", "Select"), msg, fuseBlue(k)} }
	if r.Action == fuseUnsupported {
		return fuseRuleState{trAs("不支持", "Unsupported"), s.ai.problem, k.danger}, s.ai.advice
	}
	re, err := fuseCompile(r)
	if err != nil {
		return bad(tr(err.Error())), ""
	}
	if !validFuseWait(r.WaitSeconds) {
		return bad(fuseWaitIssue()), ""
	}
	if fuseTakesText(r.Action) {
		if _, issue := a.fuseRenderParam(r, re, ""); issue != "" {
			return bad(issue), ""
		}
	}
	tip := s.ai.advice
	if re != nil && s.sample != "" && !fuseHasMatch(re, s.sample) {
		tip = trAs("样例没有命中，请检查匹配条件。", "The sample does not match. Check the condition.")
	}
	if i > 0 && re != nil {
		prev := *plan[i-1].rule
		if ottyWrite(prev) && fuseHasMatch(re, prev.Param) {
			tip = trAs("回显会被过滤，请匹配终端的新输出。", "Typed echoes are ignored. Match new terminal output.")
		}
	}
	if !validFuseArea(r) {
		return pick(trAs("框选监听范围，同一选区只需框选一次。", "Select an area for steps without one.")), tip
	}
	if ottyWrite(r) && !ottyTarget(macos.FusionWebTarget(r.Web)) {
		return pick(trAs("选择写入窗格", "Choose input pane")), tip
	}
	if fuseNeedsTarget(r.Action) && r.Web.Role == "" {
		if fuseMouse(r.Action) {
			return pick(trAs("选取点击位置", "Pick click location")), tip
		}
		if fuseWebAction(r.Action) {
			return pick(trAs("在网页上选取操作目标", "Select a web target")), tip
		}
		return pick(trAs("选取输入框 ", "Choose input ") + itoa(s.ai.input) + trAs("，相同编号共用位置。", ". Matching numbers share a field.")), tip
	}
	if r.Action == fuseSave && r.Section == "" {
		return pick(trAs("选择笔记分组", "Select a note group")), tip
	}
	if issue != "" {
		return bad(issue), tip
	}
	if tip != "" {
		return fuseRuleState{trAs("建议", "Tip"), tip, k.amberText}, tip
	}
	return fuseRuleState{trAs("已就绪", "Ready"), "", k.ok}, ""
}

func fuseFlowHelp(c *ui.Context, k tokens, state fuseRuleState, tip string) {
	if state.detail != "" && state.detail != tip {
		text(c, state.detail, 11, 16, 500, state.ink).Wrap()
	}
	if tip != "" {
		text(c, trAs("建议 · ", "Tip · ")+tip, 11, 16, 500, k.amberText).Wrap()
	}
}

func fuseFlowExample(r store.FusionRule) string {
	if r.Bundle == fuseOtty {
		return trAs("第一步，看到 description: 就写入 demo 并回车。\n第二步，看到 entry point: 就写入 index.js 并回车。", "On description: write demo and press Return. Then on entry point: write index.js and press Return.")
	}
	if directTerminal(r) {
		return trAs("命令结束时展开右栏。随后看到 ERROR 时复制错误行。", "Open the sidebar when a command ends. Then copy the next ERROR line.")
	}
	if fuseBrowser(r.Bundle) {
		return trAs("第一步，页面出现「就绪」时点击按钮。\n第二步，出现「提交成功」时高亮这句话。", "Click a button on Ready. Then highlight Submitted when it appears.")
	}
	if fuseCanWrite(r) {
		return trAs("第一步，看到「需要补充」时写入「请继续」，不回车。\n第二步，出现「已完成」时高亮。", "Insert Continue on Need details, without Return. Then highlight Completed.")
	}
	return trAs("第一步，看到 ERROR 就复制错误行。\n第二步，看到「已恢复」时高亮。", "Copy the ERROR line. Then highlight Recovered.")
}

func (a *app) fuseFlowAssistant(c *ui.Context, k tokens, d *fuseMatchDraft) {
	t := &a.fuse.tools
	r := t.edit
	st := a.store.Settings()
	selected, first := -1, 0
	pickTarget := false
	ui.Scroll(c).Grow(1).Basis(0).FillWidth().Scrollbars(false).Key("ai-flow-review").Children(func() {
		ui.Column(c).FillWidth().Padding(0, 11, 12, 11).Gap(8).Children(func() {
			fuseEditorCard(c, k, r, "flow-prompt", func() {
				ui.Row(c).FillWidth().AlignItems(ui.Center).Gap(6).Children(func() {
					fuseAreaHeading(c, k, "sparkles", trAs("描述整个流程", "Describe the flow"))
					if d.prompt == "" && linkButton(c, k, "flow-example", trAs("填入示例", "Example")) {
						d.prompt = fuseFlowExample(*r)
					}
				})
				a.fuseFlowPromptInput(c, k, d)
				if d.noteIssue != "" {
					text(c, d.noteIssue, 11, 16, 500, k.amberText).Wrap()
				}
				if !st.AIOn() || strings.TrimSpace(st.AIModel) == "" {
					fuseTip(c, k, trAs("请先启用 AI 并选择模型。", "Enable AI and choose a model first."))
					if wideButton(c, stok(c), "settings-2", trAs("打开 AI 设置", "Open AI settings")) {
						a.openSettings()
						a.setJump = "AI 智能"
					}
					return
				}
				privacy := trAs("仅发送描述到 ", "Only your description goes to ") + endpointHost(st.AIEndpoint)
				if fuseNoteMarker.MatchString(d.prompt) {
					privacy = trAs("引用只发编号，笔记标题和正文留在本机。", "Only reference numbers are sent. Titles and notes stay local.")
				}
				text(c, privacy, 11, 16, 400, k.muted).Wrap()
				switch {
				case d.cancel != nil:
					if wideButton(c, stok(c), "x", trAs("正在生成 · 取消", "Generating · Cancel")) {
						d.resetAI()
					}
				case len(d.flow) > 0:
					if wideButton(c, stok(c), "sparkles", trAs("重新生成", "Regenerate")) {
						a.fuseGenerateMatch()
					}
				default:
					if fuseConfirm(c, k, trAs("生成流程", "Generate flow")) {
						a.fuseGenerateMatch()
					}
				}
			})
			if len(d.flow) == 0 {
				text(c, trAs("位置由你选择。生成草稿不会开启监听或执行动作。", "You choose locations. Generating a draft runs nothing."), 11, 16, 400, k.muted).Wrap()
				return
			}
			ui.Row(c).FillWidth().AlignItems(ui.Center).Gap(6).Padding(4, 2, 0, 2).Children(func() {
				fuseAreaHeading(c, k, "list-ordered", trAs("流程预览", "Review flow"))
				fuseTip(c, k, itoa(len(d.flow))+trAs(" 步 · 尚未执行", " steps · Not run"))
			})
			_, issues := a.fuseCheckSteps(d.flow)
			blocked := false
			for i, s := range d.flow {
				rule := *s.rule
				state, tip := a.fuseFlowStatus(k, d.flow, i, issues[i])
				if !blocked && state.ink == k.danger {
					first, blocked = i, true
				}
				fuseEditorCard(c, k, r, "ai-step-"+itoa(i), func() {
					ui.Row(c).FillWidth().AlignItems(ui.Center).Gap(5).Children(func() {
						fuseStepNode(c, k, i, len(d.flow), 22, state.ink)
						title := fuseCondition(rule)
						if title == "" {
							title = trAs("待设置条件", "Set condition")
						}
						tipOf(c, text(c, title, 12, 17, 600, k.fg).Grow(1).Basis(0).SingleLine(), title)
						state.badge(c)
						if a.iconButton(c, k, "pencil", 22, 13, trAs("带入并编辑第 "+itoa(i+1)+" 步", "Edit step "+itoa(i+1))) {
							selected = i
						}
					})
					ui.Row(c).FillWidth().Gap(6).AlignItems(ui.Center).Children(func() {
						licon(c, "arrow-right", 13, k.muted)
						action := a.fuseActionName(rule)
						if fuseWrites(rule.Action) && !ottyWrite(rule) && rule.Web.Role == "" {
							action += trAs(" · 输入框 ", " · Input ") + itoa(s.ai.input)
						}
						text(c, action, 12, 17, 500, k.fg).Grow(1).Basis(0).Wrap()
						if rule.WaitSeconds > 0 {
							fuseTip(c, k, itoa(rule.WaitSeconds)+trAs(" 秒", " s"))
						}
					})
					if rule.Param != "" {
						a.fuseMentionDisplay(k, rule.Param, rule.Note, rule.NoteIDs, d.notes).preview(c, k)
					}
					if i > 0 && !validFuseArea(rule) && state.ink == fuseBlue(k) {
						state.detail = ""
					}
					if state.ink == fuseBlue(k) && validFuseArea(rule) && rule.Web.Role == "" && (fuseMouse(rule.Action) || fuseWrites(rule.Action) && !ottyWrite(rule)) {
						label := trAs("选取点击位置", "Pick click location")
						if fuseWrites(rule.Action) {
							label = trAs("选取输入框 ", "Choose input ") + itoa(s.ai.input)
						}
						if fuseAreaLink(c, k, "pick-flow-target-"+itoa(i), "mouse-pointer-click", label) {
							selected, pickTarget = i, true
						}
						state.detail = ""
					}
					fuseFlowHelp(c, k, state, tip)
				})
			}
		})
	})
	if len(d.flow) > 0 {
		ui.Column(c).FillWidth().Padding(6, 11, 10, 11).Gap(5).Children(func() {
			text(c, trAs("带入后替换当前草稿，已保存的规则不变。", "Replaces this draft only. Saved rules stay unchanged."), 11, 16, 400, k.muted).Wrap()
			if fuseConfirm(c, k, trAs("带入编辑器", "Open in editor")) {
				selected = first
			}
		})
	}
	if selected >= 0 {
		a.useFuseFlow(d, selected)
		if pickTarget {
			a.fuseBeginPick(*t.edit, nil, "web")
		}
	}
}

// 选区、目标和网页位置草稿继续用原有的底栏操作。
func (a *app) fuseFlowCorrection(c *ui.Context, k tokens, issues []string) bool {
	t := &a.fuse.tools
	i := t.planIndex()
	if i < 0 || len(t.plan) != len(issues) || t.checking != nil || t.webIssue != "" {
		return false
	}
	r := t.edit
	if r.Action == fuseUnsupported {
		text(c, trAs("第 "+itoa(i+1)+" 步 · 请在「命中后执行」中选择动作", "Step "+itoa(i+1)+" · Choose an action under On match"), 12, 18, 550, k.danger).Wrap()
		return true
	}
	if issues[i] != "" {
		if !validFuseArea(*r) || fuseWrites(r.Action) && !fuseInputTarget(r.Bundle, macos.FusionWebTarget(r.Web)) || fuseMouse(r.Action) && !macos.FusionWebTarget(r.Web).ValidPointer(fuseBrowser(r.Bundle)) || fuseWebAction(r.Action) && (r.Web.Role == "" || r.Web.Role == fuseWebPoint) {
			return false
		}
		text(c, trAs("第 "+itoa(i+1)+" 步 · ", "Step "+itoa(i+1)+" · ")+issues[i], 12, 18, 550, k.danger).Wrap()
		return true
	}
	for j, issue := range issues {
		if issue != "" && t.plan[j].rule.Web.Role != fuseWebPoint {
			if fuseConfirm(c, k, trAs("去设置第 "+itoa(j+1)+" 步", "Set up step "+itoa(j+1))) {
				a.fusePlanSelect(j)
			}
			return true
		}
	}
	return false
}

func (a *app) fuseFlowPromptInput(c *ui.Context, k tokens, d *fuseMatchDraft) {
	t := &a.fuse.tools
	v := a.fuseMentionDisplay(k, d.prompt, "", d.notes, d.notes)
	value := v.text
	input := fuseAnswerInput(c, k, &value, trAs("第一步看到什么，做什么？\n第二步等到什么，再做什么？", "What starts each step? What happens next?"))
	if input.Changed() {
		d.resetAI()
		_, caret := input.TextSelection()
		d.prompt = v.edit(value, caret)
		for i := range d.notes {
			if !strings.Contains(d.prompt, fuseNoteKey(i)) {
				d.notes[i] = ""
			}
		}
		t.typedMention(input, value, v)
	} else {
		v.decorate(input, &d.mentionScroll)
	}
	if pick := t.notePick; pick != nil {
		if id := a.fuseMentionChoices(c, k, t.edit); id != "" {
			d.resetAI()
			i := slices.Index(d.notes, id)
			if i < 0 {
				i = len(d.notes)
				d.notes = append(d.notes, id)
			}
			d.prompt = v.insertNote(input, pick, fuseNoteKey(i), a.fuseNoteLabel(id))
			t.notePick = nil
		}
		return
	}
	ui.Row(c).FillWidth().AlignItems(ui.Center).Gap(6).Children(func() {
		if linkButton(c, k, "mention-note", trAs("@ 引用笔记", "@ Add note")) {
			t.openNotePicker(input)
		}
		text(c, trAs("同一步可组合多篇笔记", "Combine notes in one step"), 11, 16, 400, k.muted).Grow(1).SingleLine()
	})
}
