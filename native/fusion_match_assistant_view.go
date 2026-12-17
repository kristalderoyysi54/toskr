package main

import (
	"strings"

	"github.com/egoist/mygo/ui"
)

func (a *app) fuseMatchAssistant(c *ui.Context, k tokens, d *fuseMatchDraft) {
	f := a.fuse
	t := &f.tools
	r := *t.edit
	ui.Scroll(c).Grow(1).Basis(0).FillWidth().Scrollbars(false).Key("match-assistant-" + itoa(d.mode)).Children(func() {
		fuseSections(c, k, ui.Column(c).FillWidth().Padding(0, 11, 14, 11)).Children(func() {
			fuseEditorCard(c, k, "match-build", func() {
				switch d.mode {
				case matchSimple:
					ui.Row(c).FillWidth().Gap(5).AlignItems(ui.Center).Children(func() {
						fuseAreaHeading(c, k, trAs("匹配方式", "Match"))
						labels := fuseSimpleKinds()
						formSelect(c, k, "simple-kind", labels[d.kind], 117, func(m *ui.Menu) {
							for i, name := range labels {
								if m.Item(name).Checked(i == d.kind).Chosen() {
									d.kind = i
								}
							}
						})
					})
					hint := trAs("填写要匹配的文字", "Text to match")
					note := trAs("忽略大小写，标点按原文匹配", "Case insensitive · Literal punctuation")
					if d.kind == 0 {
						hint = trAs("例如  失败，ERROR，FAIL", "e.g.  Error, Fail")
						note = trAs("多个词用逗号隔开，忽略大小写", "Separate with commas · Case insensitive")
					}
					formInput(c, k, &d.words, hint).Label(hint)
					fuseTip(c, k, note)
				case matchAI:
					a.fuseMatchPrompt(c, k, d)
				case matchExtract:
					ui.Row(c).FillWidth().Gap(5).AlignItems(ui.Center).Children(func() {
						fuseAreaHeading(c, k, trAs("变量类型", "Value type"))
						labels := []string{trAs("数字", "Digits"), trAs("无空格文字", "Non-space"), trAs("路径", "Path"), trAs("任意文字", "Any text")}
						formSelect(c, k, "extract-kind", labels[d.kind], 115, func(m *ui.Menu) {
							for i, name := range labels {
								if m.Item(name).Checked(i == d.kind).Chosen() {
									d.kind = i
								}
							}
						})
					})
					ui.RichText(c, ui.Span{Text: d.before, Color: k.fg}, ui.Span{Text: d.value, Color: fuseBlue(k), Background: fuseBlue(k).Alpha(.12), Radius: 3}, ui.Span{Text: d.after, Color: k.fg}).Font(fontSans).FontSize(13).FixedLineHeight(19).Wrap()
					fuseTip(c, k, trAs("蓝色部分可变，其余文字需与原行一致。", "Only the blue value changes. The rest must match exactly."))
					if d.before == "" && d.after == "" {
						text(c, trAs("选中了整行，所有同类型的行都会匹配。", "All lines of this type will match."), 11, 16, 500, k.amberText).Wrap()
					}
				}
			})
			r.Pattern, r.Regex = d.pattern(), true
			if r.Pattern == "" {
				return
			}
			re, err := fuseCompile(r)
			if err != nil {
				text(c, tr(err.Error()), 11, 16, 500, k.amberText).Wrap()
				return
			}
			ok := false
			line := ""
			fuseEditorCard(c, k, "match-check", func() {
				ui.Row(c).FillWidth().Gap(5).AlignItems(ui.Center).Children(func() {
					fuseAreaHeading(c, k, trAs("本机试跑", "Local test"))
					fuseTip(c, k, trAs("不执行动作", "No actions"))
				})
				if d.idea != nil {
					text(c, d.idea.Summary, 12, 18, 500, k.fg).Wrap()
				}
				fallback := ""
				if d.mode == matchSimple {
					fallback = fuseSimpleWords(d.kind, d.words)[0]
				}
				line = fuseMatchSample(c, k, trAs("应命中", "Match"), &d.positive, fallback)
				hit := fuseHasMatch(re, line)
				if hit {
					fuseMatches(re, line).view(c, k, false)
					for i, group := range re.FindStringSubmatch(line)[1:] {
						if i >= 9 {
							break
						}
						if group != "" {
							ui.Row(c).FillWidth().Gap(6).AlignItems(ui.Center).Children(func() {
								fuseRuleState{label: trAs("分组 ", "Group ") + itoa(i+1), ink: fuseBlue(k)}.badge(c)
								tipOf(c, text(c, group, 12, 18, 550, k.fg).SingleLine().Grow(1).Basis(0), group)
							})
						}
					}
				} else {
					text(c, trAs("样例未命中，请调整条件或样例", "No match. Adjust the condition or sample."), 11, 16, 500, k.amberText).Wrap()
				}
				neg := fuseMatchSample(c, k, trAs("应排除", "Exclude"), &d.negative, "")
				if neg != "" && fuseHasMatch(re, neg) {
					text(c, trAs("反例也会命中，请缩小匹配范围", "This also matches. Narrow the condition."), 11, 16, 500, k.amberText).Wrap()
					fuseMatches(re, neg).view(c, k, false)
					return
				}
				if d.mode == matchAI && neg == "" {
					text(c, trAs("请填写一条应排除的样例", "Provide one example to exclude."), 11, 16, 500, k.amberText).Wrap()
					return
				}
				if !hit {
					return
				}
				if fuseTakesText(r.Action) && r.Param != "" {
					if _, problem := a.fuseRenderParam(r, re, line); problem != "" {
						text(c, trAs("与当前动作不兼容 · ", "Action conflict · ")+problem, 11, 16, 500, k.amberText).Wrap()
						return
					}
				}
				ok = true
				ui.Row(c).FillWidth().Gap(4).AlignItems(ui.Center).Children(func() {
					licon(c, "circle-check", 14, k.ok)
					label := trAs("样例命中", "Matched")
					if neg != "" {
						label = trAs("样例命中，反例已排除", "Matched · Negative excluded")
					}
					text(c, label, 11, 16, 550, k.ok).SingleLine().Grow(1).Basis(0)
					title := trAs("查看正则", "Regex")
					if d.raw {
						title = trAs("收起正则", "Hide regex")
					}
					if linkButton(c, k, "show-regex", title) {
						d.raw = !d.raw
					}
				})
				if d.raw {
					text(c, r.Pattern, 11, 16, 450, k.muted).Wrap().Selectable()
				}
			})
			if ok {
				ui.Column(c).FillWidth().Padding(0, 2).Gap(8).Key("match-use").Children(func() {
					if re.NumSubexp() > 0 {
						fuseTip(c, k, trAs("在动作的「变量」菜单中插入提取结果。", "Use the action’s Token menu to insert a value."))
					}
					if fuseConfirm(c, k, trAs("采用匹配条件", "Use condition")) {
						t.edit.Pattern, t.edit.Regex, t.matchRaw = r.Pattern, true, false
						a.fuseTrialLine(*t.edit, line)
						t.stopMatch()
						if d.resume {
							t.startSample(f.cur)
						}
						a.fuseToolsRepaint()
					}
					fuseTip(c, k, trAs("仅更新当前草稿，保留原动作。", "Updates this draft only. Keeps the action."))
				})
			}
		})
	})
}

func fuseMatchSample(c *ui.Context, k tokens, label string, value *string, fallback string) string {
	ui.Row(c).FillWidth().Gap(7).AlignItems(ui.Center).Children(func() {
		text(c, label, 11, 16, 500, k.muted).Width(textW(c, trAs("应命中", "Exclude"), 11, 500) + 2)
		ui.Column(c).Grow(1).Basis(0).Children(func() {
			formInput(c, k, value, fallback).Label(label)
		})
	})
	if s := strings.TrimSpace(*value); s != "" {
		return s
	}
	return fallback
}

func (a *app) fuseMatchPrompt(c *ui.Context, k tokens, d *fuseMatchDraft) {
	ui.Row(c).FillWidth().Gap(5).AlignItems(ui.Center).Children(func() {
		fuseAreaHeading(c, k, trAs("想匹配什么？", "What should match?"))
	})
	st := a.store.Settings()
	if !st.AIOn() || strings.TrimSpace(st.AIModel) == "" {
		fuseTip(c, k, trAs("请先启用 AI 并选择模型。", "Enable AI and choose a model first."))
		if wideButton(c, stok(c), "settings-2", trAs("打开 AI 设置", "Open AI settings")) {
			a.openSettings()
			a.setJump = "AI 智能"
		}
		return
	}
	if fuseAnswerText(c, k, &d.prompt, trAs("例如，只在构建失败时提取 # 后的编号", "Extract the ID after # only for failed builds")) {
		d.resetAI()
	}
	fuseTip(c, k, trAs("仅发送上方描述到 ", "Only this description goes to ")+endpointHost(st.AIEndpoint))
	if d.cancel != nil {
		if linkButton(c, k, "cancel-match", trAs("正在生成 · 取消", "Generating · Cancel")) {
			d.resetAI()
		}
		return
	}
	label := trAs("生成条件", "Generate")
	if d.idea != nil {
		label = trAs("重新生成", "Regenerate")
	}
	if wideButton(c, stok(c), "sparkles", label) {
		a.fuseGenerateMatch()
	}
}
