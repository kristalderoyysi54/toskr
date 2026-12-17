package main

import (
	"reflect"
	"slices"

	"github.com/egoist/mygo/ui"
	"github.com/toskr/native/internal/store"
)

// 只摘出可编辑配置。试读样例、AI 上下文、面板锚点、运行状态、Bark 连接表单都不进入草稿。
type fuseEditorDraft struct {
	originals []store.FusionRule
	id        string
	index     int
	steps     []fusePlanStep
	answer    fuseAnswerDraft
}

func (t *fuseTools) editorDraft() *fuseEditorDraft {
	d := &fuseEditorDraft{id: t.editID, index: t.planIndex()}
	d.answer = fuseAnswerDraft{source: t.answer.source, section: t.answer.section, body: t.answer.body}
	add := func(rule store.FusionRule, wait string) {
		rule.Rows = slices.Clone(rule.Rows)
		rule.NoteIDs = slices.Clone(rule.NoteIDs)
		rule.Exclude = slices.Clone(rule.Exclude)
		d.steps = append(d.steps, fusePlanStep{rule: &rule, waitText: wait})
	}
	if d.index < 0 {
		add(*t.edit, t.waitText)
	} else {
		for _, s := range t.plan {
			add(*s.rule, s.waitText)
		}
	}
	return d
}

func (a *app) parkEditor(from *fuseSlot) {
	t := &a.fuse.tools
	if t.edit == nil || from == nil || t.edit.Bundle != from.Bundle {
		return
	}
	d := t.editorDraft()
	if !reflect.DeepEqual(d, t.initialDraft) {
		// 同应用的另一扇窗口也能修改这条规则。记住离开时的配置，用来识别覆盖冲突。
		for _, saved := range a.store.Settings().FusionRules {
			if slices.ContainsFunc(d.steps, func(step fusePlanStep) bool { return step.rule.ID == saved.ID }) {
				d.originals = append(d.originals, saved)
			}
		}
		from.draft = d
	}
}

func (a *app) resumeEditor(s *fuseSlot) {
	if s != a.fuse.cur || s.draft == nil {
		return
	}
	t := &a.fuse.tools
	d := s.draft
	s.draft = nil
	t.clearEditor()
	t.creating, t.carryTo = false, nil
	saved := a.store.Settings().FusionRules
	for _, original := range d.originals {
		if !slices.ContainsFunc(saved, func(r store.FusionRule) bool { return reflect.DeepEqual(original, r) }) {
			d.id = ""
			for _, step := range d.steps {
				step.rule.ID, step.rule.Next = "", ""
			}
			a.showHUD("warn", trAs("原规则已变化，草稿将另存为新规则", "Rule changed. This draft will be saved separately."))
			break
		}
	}
	t.editID, t.answer = d.id, d.answer
	// 切窗后旧坐标不能直接操作。保持手填动作，要求重新选取目标和已丢失的吸附范围。
	for _, step := range d.steps {
		r := step.rule
		if fuseNeedsTarget(r.Action) {
			r.Web = store.FusionWebTarget{}
		}
		if r.Follow {
			r.Area = store.FusionRect{}
		}
	}
	if d.index < 0 {
		t.edit, t.waitText = d.steps[0].rule, d.steps[0].waitText
	} else {
		t.plan, t.edit = d.steps, d.steps[d.index].rule
	}
	t.reviewDraft = true
	a.fuseToolsRepaint()
}

func (a *app) fuseResumeView(c *ui.Context, k tokens, s *fuseSlot) {
	d := s.draft
	if d == nil {
		return
	}
	todayCard(c, k, "resume-rule", func() {
		ui.Row(c).FillWidth().Gap(6).AlignItems(ui.Center).Children(func() {
			licon(c, "pencil", 14, fuseBlue(k))
			label := trAs("未保存的规则", "Unsaved rule")
			if d.index >= 0 {
				label += " · " + itoa(d.index+1) + " / " + itoa(len(d.steps))
			}
			text(c, label, 12, 17, 600, k.fg).Grow(1).Basis(0).SingleLine()
			if fuseRuleLink(c, k, "discard-rule", trAs("丢弃草稿", "Discard")) {
				s.draft = nil
			}
		})
		r := d.steps[max(0, d.index)].rule
		title := fuseKindName(r.Kind)
		if r.Pattern != "" {
			title += " · " + clipRunes(r.Pattern, 32)
		}
		text(c, title, 12, 17, 450, k.muted).SingleLine()
		if fuseConfirm(c, k, trAs("继续编辑", "Continue editing")) {
			a.resumeEditor(s)
		}
	})
}
