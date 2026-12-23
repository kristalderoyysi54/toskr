package main

import (
	"regexp"
	"slices"
	"strings"

	"github.com/egoist/mygo/ui"
	"github.com/toskr/native/internal/macos"
	"github.com/toskr/native/internal/store"
)

func (a *app) fuseActionName(r store.FusionRule) string {
	if r.Bark {
		if r.Action == "" {
			return trAs("手机推送（Bark）", "Phone push (Bark)")
		}
		return a.fuseLocalActionName(r) + " · Bark"
	}
	return a.fuseLocalActionName(r)
}

func (a *app) fuseLocalActionName(r store.FusionRule) string {
	switch r.Action {
	case fuseWebClick, fuseWebEnter, fuseWebSend, fuseWrite, fuseReplaceWrite, fuseMouseLeft, fuseMouseRight, fuseMouseDouble, fuseFillMatch, fuseFillLine, fuseFillClip:
		return fuseWebTitle(r)
	case fuseUnsupported:
		return trAs("请选择动作", "Choose action")
	case fuseHighlight, fuseReplace:
		return fuseEventLabel(r.Action)
	case fuseReveal:
		return trAs("自动展开右栏", "Open sidebar")
	case fuseCopy:
		if r.Param != "" {
			return trAs("自动复制指定内容", "Copy text")
		}
		if r.TerminalEvent != "" {
			return trAs("自动复制事件名称", "Copy event name")
		}
		return trAs("自动复制命中行", "Copy matched line")
	case fuseSave:
		if a.fuseActionGroup(r.Section) {
			return trAs("存入笔记 · ", "Save note · ") + a.sectionName(r.Section)
		}
		return trAs("请重新选择笔记分组", "Choose a note group")
	case fuseText:
		return trAs("准备文本，确认后填入", "Prepare text for review")
	case fuseReply:
		if _, ok := a.fuseAllowed(r); !ok {
			return trAs("请重新选择笔记行", "Reselect note lines")
		}
		return trAs("准备笔记，确认后填入", "Prepare note for review")
	case "":
		return trAs("仅提醒", "Alert only")
	default:
		return trAs("动作不可用", "Unavailable")
	}
}

// 通知只作为编辑入口。沿用本地提醒的空动作和步骤独立的 Bark 配置。
const fuseNotify = "notify"

func (a *app) fuseChooseAction(r *store.FusionRule, id string) {
	t := &a.fuse.tools
	if i := t.planIndex(); i >= 0 && t.plan[i].ai != nil {
		t.plan[i].ai.advice = ""
	}
	t.bark.resetForm()
	t.notePick = nil
	if r.Action != id && (r.Action == fuseReply || id == fuseReply) {
		r.Note, r.NoteIDs, r.Digest, r.Rows = "", nil, "", nil
		r.Param = fuseNoteMarker.ReplaceAllString(r.Param, "")
		t.query = ""
	}
	if id == fuseNotify {
		t.bark.open = true
		id = ""
	} else if id == "" || r.Action == "" {
		r.Bark = false
	}
	if fuseMouse(r.Action) != fuseMouse(id) {
		r.Web = store.FusionWebTarget{}
	}
	if fuseFill(id) || fuseMouse(id) {
		r.Param, r.Note, r.NoteIDs = "", "", nil
	}
	r.Action, r.AfterKey = id, ""
	a.fuseReuseOttyPane(r)
	if !fuseWebAction(id) {
		r.Confirm = false
		if len(t.plan) < 2 {
			r.WaitSeconds, *t.waitInput() = 0, ""
		}
	}
	t.checking, t.webIssue, t.feedback = nil, "", ""
	if id == fuseSave && r.Section == "" {
		r.Section = a.fuseFolder(r.Bundle)
		if r.Section == "" && a.store.Settings().FusionFolders[r.Bundle] == "" {
			r.Section = a.captureSection()
		}
		if !a.fuseActionGroup(r.Section) {
			r.Section = ""
		}
	}
	if id == fuseReply {
		t.answer.source = 1
	}
}

func (a *app) fuseActionEditor(c *ui.Context, k tokens, r *store.FusionRule) {
	t := &a.fuse.tools
	fuseEditorCard(c, k, "match-action", func() {
		ui.Row(c).FillWidth().Gap(5).AlignItems(ui.Center).Children(func() {
			text(c, trAs("命中后执行", "On match"), 13, 18, 600, k.fg).SingleLine()
			if r.Action == "" && !r.Bark && !t.bark.open {
				tipOf(c, text(c, trAs("仅提醒", "Alert only"), 11, 16, 450, k.muted).SingleLine(), trAs("命中时弹气泡，并列在右栏", "Shows a bubble and stays in the sidebar"))
			} else if r.Action == fuseText || r.Action == fuseReply {
				text(c, trAs("确认后填入", "Review before filling"), 11, 16, 500, fuseBlue(k)).SingleLine().Shrink(1)
			} else if r.Action == fuseSave || r.Action == fuseReveal {
				text(c, fuseEventLabel(r.Action), 11, 16, 500, fuseBlue(k)).SingleLine().Shrink(1)
			}
			ui.Box(c).Grow(1)
			if r.TerminalEvent != "" && r.Action == "" {
				return
			}
			more := ui.Row(c).Height(22).Gap(3).AlignItems(ui.Center).Key("more-actions").Role(ui.RoleButton).Label(trAs("更多", "More"))
			col := k.muted
			if more.Hovered() || r.Action == fuseSave || r.Action == fuseReveal || r.Action == fuseText || r.Action == fuseReply {
				col = fuseBlue(k)
			}
			more.Children(func() {
				text(c, trAs("更多", "More"), 12, 17, 500, col)
				licon(c, "chevron-down", 12, col)
			})
			more.PopoverMenuButton(func(m *ui.Menu) {
				item := func(id, title string) {
					active := r.Action == id && (id != "" || !r.Bark && !t.bark.open) || id == fuseReply && r.Action == fuseText
					if m.Item(title).ID("extra-"+id).Checked(active).Chosen() && !active {
						a.fuseChooseAction(r, id)
					}
				}
				if r.Action != "" && m.Item(trAs("同时通知", "Also notify")).ID("extra-notify").Checked(r.Bark).Chosen() {
					t.bark.open, t.bark.reveal = true, true
				}
				if r.TerminalEvent != "" {
					return
				}
				if r.Kind == fuseArea && isFuseAI(r.Bundle) {
					item(fuseReply, trAs("确认后填入", "Review before filling"))
				}
				item(fuseSave, trAs("存笔记", "Save note"))
				item("", trAs("仅提醒", "Alert only"))
				item(fuseReveal, trAs("展开右栏", "Open sidebar"))
			})
		})
		secondRow := !r.Change && (fuseCanPoint(*r) || fuseCanWrite(*r))
		option := func(id, icon, title string) {
			active := r.Action == id || id == fuseReplace && r.Action == fuseReplaceWrite || id == fuseWebClick && fuseWebAction(r.Action)
			if id == fuseNotify {
				active = r.Bark || t.bark.open
				if r.Action != "" && r.Bark {
					icon = "circle-check"
				}
			} else if fuseMouse(id) || fuseFill(id) {
				active = fuseMouse(id) && fuseMouse(r.Action) || fuseFill(id) && fuseFill(r.Action)
			}
			var b ui.Element
			if secondRow && (fuseMouse(id) || fuseFill(id) || id == fuseNotify) {
				b = ui.Row(c).Height(32).Gap(5)
			} else {
				b = ui.Column(c).Height(47).Gap(3)
			}
			b.Grow(1).Basis(0).Radius(rr(8)).Center().Key("on-match-" + id).Role(ui.RoleButton).Label(title)
			col := k.muted
			b.Background(k.track) // 平铺的编辑页上没有卡片底，动作格自己带底色
			if active {
				col = fuseBlue(k)
				b.Background(col.Alpha(.1)).Border(1, col.Alpha(.40))
			} else if b.Hovered() {
				b.Background(k.pressed)
				col = k.fg
			}
			b.Children(func() {
				licon(c, icon, 15, col)
				text(c, title, 11, 15, 550, col).SingleLine()
			})
			if b.Clicked() {
				if id == fuseNotify && r.Action != "" && active {
					// 组合规则只展开通知详情，不改写原动作或目标。
					t.bark.open = !t.bark.open
					t.bark.reveal = t.bark.open
				} else if !active {
					a.fuseChooseAction(r, id)
				}
			}
		}
		ui.Row(c).FillWidth().Gap(4).Children(func() {
			if r.TerminalEvent != "" {
				option(fuseReveal, "panel-right", trAs("展开", "Open"))
			}
			if fuseCanWrite(*r) {
				option(fuseWrite, "text-cursor-input", trAs("写入", "Insert"))
			}
			if !r.Change && r.TerminalEvent == "" {
				option(fuseReplace, "repeat", trAs("替换", "Replace"))
				if r.Kind == fuseArea && !directTerminal(*r) {
					option(fuseHighlight, "pen-line", trAs("高亮", "Highlight"))
				}
			}
			option(fuseCopy, "copy", trAs("复制", "Copy"))
			if r.TerminalEvent != "" {
				option(fuseSave, "notebook-pen", trAs("存笔记", "Save"))
			}
			if r.Kind == fuseArea && fuseBrowser(r.Bundle) {
				option(fuseWebClick, "app-window", trAs("网页", "Web"))
				if r.Change {
					option(fuseMouseLeft, "mouse-pointer-click", trAs("鼠标", "Mouse"))
					option(fuseFillClip, "clipboard-check", trAs("粘贴", "Paste"))
				}
			}
			if !secondRow {
				option(fuseNotify, "send", trAs("通知", "Notify"))
			}
		})
		if secondRow {
			ui.Row(c).FillWidth().Gap(4).Children(func() {
				if fuseCanPoint(*r) {
					option(fuseMouseLeft, "mouse-pointer-click", trAs("鼠标", "Mouse"))
				}
				if fuseCanWrite(*r) {
					source := fuseFillMatch
					if r.TerminalEvent != "" {
						source = fuseFillClip
					}
					option(source, "clipboard-check", trAs("复制填入", "Copy & fill"))
				}
				option(fuseNotify, "send", trAs("通知", "Notify"))
			})
		}
		switch r.Action {
		case fuseMouseLeft, fuseMouseRight, fuseMouseDouble:
			modes := []string{fuseMouseLeft, fuseMouseRight, fuseMouseDouble}
			mode := slices.Index(modes, r.Action)
			if segmented(c, k, &mode, trAs("左键", "Left"), trAs("右键", "Right"), trAs("双击", "Double")) {
				a.fuseChooseAction(r, modes[mode])
			}
			a.fuseTargetEditor(c, k, r)
			fuseTip(c, k, trAs("按窗口内的相对位置执行，布局变化后请重新选取。", "One action at the relative position. Reselect if the layout changes."))
		case fuseFillMatch, fuseFillLine, fuseFillClip:
			if !r.Change && r.TerminalEvent == "" {
				sources := []string{fuseFillMatch, fuseFillLine, fuseFillClip}
				source := slices.Index(sources, r.Action)
				if segmented(c, k, &source, trAs("匹配文字", "Match"), trAs("命中整行", "Line"), trAs("剪贴板", "Clipboard")) {
					a.fuseChooseAction(r, sources[source])
				}
			}
			if r.Action == fuseFillClip {
				fuseTip(c, k, trAs("命中时读取剪贴板纯文字，试跑不读取。", "Reads plain clipboard text on a live match only."))
			}
		case fuseWebClick, fuseWebEnter, fuseWebSend:
			a.fuseWebEditor(c, k, r)
		case "":
		case fuseHighlight:
			fuseTip(c, k, trAs("在原位置标出匹配内容", "Mark the match in place"))
		case fuseReplace, fuseReplaceWrite:
			if fuseCanWrite(*r) {
				dest := 0
				if r.Action == fuseReplaceWrite {
					dest = 1
				}
				ui.Row(c).FillWidth().AlignItems(ui.Center).Children(func() {
					text(c, trAs("结果去向", "Output"), 12, 17, 500, k.fg).Grow(1)
					field := trAs("输入框", "Text field")
					if r.Bundle == fuseOtty {
						field = trAs("终端窗格", "Pane")
					}
					if segmented(c, k, &dest, trAs("剪贴板", "Clipboard"), field) {
						a.fuseChooseAction(r, []string{fuseReplace, fuseReplaceWrite}[dest])
					}
				})
			}
			if r.Action == fuseReplace && !fuseCanWrite(*r) {
				fuseTip(c, k, trAs("替换行内所有匹配并复制，原文不变。", "Replace all matches in a copy of the line."))
			} else {
				fuseTip(c, k, trAs("替换行内所有匹配，保留原文。", "Replace all matches. The original stays intact."))
			}
		case fuseReveal:
			fuseTip(c, k, trAs("自动展开融合工具，显示最新匹配。", "Open Fusion tools to show the latest match."))
		case fuseCopy:
			fuseTip(c, k, trAs("会替换剪贴板", "Replaces the clipboard"))
		case fuseSave:
			formSelect(c, k, "save-match", a.fuseActionName(*r), 0, func(m *ui.Menu) {
				for _, g := range a.store.Sections() {
					if !g.Blur && g.ID != store.SectionClipboard && m.Item(sectionName(g)).ID("save-"+g.ID).Checked(r.Section == g.ID).Chosen() {
						r.Section = g.ID
						t.feedback = ""
					}
				}
			})
			fuseTip(c, k, trAs("同组相同内容只存一份。", "Identical text is saved once per group."))
		case fuseReply, fuseText:
			source := 0
			if r.Action == fuseText {
				source = 1
			}
			if segmented(c, k, &source, tr("已有笔记"), trAs("自定义文本", "Custom text")) {
				a.fuseChooseAction(r, []string{fuseReply, fuseText}[source])
			}
			fuseTip(c, k, trAs("仅在确认后填入当前空输入框，不发送。", "Review before filling an empty input. Never sends."))
		}
		if fuseTakesText(r.Action) {
			ph := trAs("留空取整行，或填写自定义内容", "Full line by default, or custom text")
			if r.TerminalEvent != "" {
				ph = trAs("留空取事件名称，或填写自定义内容", "Event name by default, or custom text")
			}
			if r.Action == fuseWebSend || r.Change {
				ph = trAs("填写要执行的文本", "Text to use")
			}
			if r.Action == fuseWrite {
				ph = trAs("要自动写入的文本", "Text to insert")
			}
			if fuseReplaces(r.Action) {
				ph = trAs("将匹配内容替换为…", "Replace matches with…")
			}
			if r.Action == fuseText {
				ph = trAs("填写要准备的文本", "Text to prepare")
			}
			address := r.Action == fuseWebSend && r.Web.Role == macos.FusionAddressBar
			if address {
				ph = trAs("完整网址，例如 https://example.com", "Full URL such as https://example.com")
				t.notePick = nil
				if formInput(c, k, &r.Param, ph).Changed() {
					t.feedback = ""
					r.Note, r.NoteIDs = "", nil
				}
			} else {
				a.fuseTemplateInput(c, k, r, ph)
			}
		}
		if ottyWrite(*r) && fuseNoteMarker.MatchString(r.Param) {
			fuseTip(c, k, trAs("终端只写入单行笔记，不按键。", "Terminal notes must be a single line. No keys are pressed."))
		} else if ottyWrite(*r) && r.Action == fuseReplaceWrite {
			fuseTip(c, k, trAs("替换结果只写入。若需按键，请改用「写入」固定文本。", "For keys, choose Insert with fixed text."))
		} else if fuseWrites(r.Action) && !fuseFill(r.Action) {
			ui.Row(c).FillWidth().Gap(6).AlignItems(ui.Center).Children(func() {
				licon(c, "keyboard", 14, k.muted)
				text(c, trAs("写入后", "After typing"), 12, 17, 500, k.fg).Grow(1).SingleLine()
				var labels []string
				for _, key := range fuseAfterKeys {
					labels = append(labels, fuseKeyLabel(key))
				}
				selected := slices.Index(fuseAfterKeys, r.AfterKey)
				if segmented(c, k, &selected, labels...) {
					r.AfterKey = fuseAfterKeys[selected]
					t.feedback = ""
				}
			})
		}
		if ottyWrite(*r) {
			a.ottyTargetEditor(c, k, r)
		} else if fuseWrites(r.Action) {
			a.fuseTargetEditor(c, k, r)
			switch r.AfterKey {
			case "enter":
				text(c, trAs("仅向空输入框写入，核对后按回车，可能发送内容。", "Empty fields only. Return may submit the text."), 11, 16, 500, k.amberText).Wrap()
			case "tab":
				fuseTip(c, k, trAs("核对写入内容后按 Tab，焦点可能移到下一个控件。", "Tab may move focus to the next control."))
			case "escape":
				fuseTip(c, k, trAs("核对写入内容后按 Esc，可能关闭当前面板。", "Esc may close the current panel."))
			default:
				if fuseFill(r.Action) {
					fuseTip(c, k, trAs("只填空输入框，不按键，不发送。", "Empty fields only. No keys or submission."))
				} else {
					fuseTip(c, k, trAs("只写入一次，输入框非空时跳过，不发送。", "Once, in an empty field. Never sends."))
				}
			}
		}
		if r.Bark && !a.bark.loaded && !a.bark.busy {
			a.fuseLoadBark()
		}
		if t.bark.open || r.Bark && r.Action == "" {
			a.fuseBarkEditor(c, k, r)
		}
	})
	if r.Action == fuseReply {
		a.fuseNotePicker(c, k, r)
	}
	if r.Kind == fuseArea {
		if fuseWebAction(r.Action) {
			fuseEditorCard(c, k, "web-followup", func() {
				if len(t.plan) == 0 || len(t.plan) == 1 && t.plan[0].ai == nil {
					t.fuseWaitEditor(c, k)
				}
				a.fuseResultEditor(c, k, r)
			})
		}
		a.fuseSequenceEditor(c, k, r)
	}
}

type fuseNotePick struct {
	start, end int
	replace    string
	reveal     bool
}

func (a *app) fuseTemplateInput(c *ui.Context, k tokens, r *store.FusionRule, ph string) {
	t := &a.fuse.tools
	var input ui.Element
	palette := t.flowNotes
	if len(palette) == 0 || slices.ContainsFunc(r.NoteIDs, func(id string) bool { return !slices.Contains(palette, id) }) {
		palette = r.NoteIDs
	}
	v := a.fuseMentionDisplay(k, r.Param, r.Note, r.NoteIDs, palette)
	value := v.text
	ui.Row(c).FillWidth().Gap(6).AlignItems(ui.Center).Children(func() {
		ui.Column(c).Grow(1).Basis(0).Children(func() {
			input = fuseAnswerInput(c, k, &value, ph).Lines(1, 4)
			if input.Changed() {
				_, caret := input.TextSelection()
				fuseSetTemplate(r, v.edit(value, caret), r.NoteIDs)
				t.feedback = ""
				t.typedMention(input, value, v)
			} else {
				v.decorate(input, &t.mentionScroll)
			}
		})
		title := trAs("变量", "Token")
		formSelect(c, k, "insert-variable", title, textW(c, title, 12, 400)+36, func(m *ui.Menu) {
			if m.Item(trAs("引用笔记", "Reference note")).ID("insert-note").Subtitle(trAs("命中时读取最新正文", "Read the latest text on match")).Chosen() {
				t.openNotePicker(input)
			}
			if r.Change || r.TerminalEvent != "" {
				return
			}
			m.Separator()
			count := 0
			var groups []string
			if re, err := fuseCompile(*r); err == nil && re != nil {
				count = min(9, re.NumSubexp())
				groups = re.FindStringSubmatch(strings.TrimSpace(t.example))
			}
			for n := 0; n <= count; n++ {
				label := trAs("匹配文字", "Matched text")
				if n > 0 {
					label = trAs("分组 ", "Group ") + itoa(n)
				}
				token := "\\" + itoa(n)
				detail := token
				if n > 0 && n < len(groups) && groups[n] != "" {
					detail += " · " + clipRunes(groups[n], 24)
				}
				if m.Item(label).ID("insert-" + itoa(n)).Subtitle(detail).Chosen() {
					start, end := input.TextSelection()
					input.ReplaceText(start, end, token).Focus()
					fuseSetTemplate(r, v.splice(start, end, token), r.NoteIDs)
					t.feedback, t.notePick = "", nil
				}
			}
		})
	})
	if d := t.notePick; d != nil {
		if id := a.fuseMentionChoices(c, k, r); id != "" {
			refs := append(slices.Clone(r.NoteIDs), id)
			key := fuseNoteKey(len(refs) - 1)
			var raw string
			if d.replace != "" {
				raw = strings.ReplaceAll(r.Param, d.replace, key)
			} else {
				raw = v.insertNote(input, d, key, a.fuseNoteLabel(id))
			}
			fuseSetTemplate(r, raw, refs)
			if ottyWrite(*r) {
				r.AfterKey = ""
			}
			r.Rows, r.Digest = nil, ""
			t.notePick, t.feedback = nil, ""
		}
		return
	}
	ids := r.NoteIDs
	if len(ids) == 0 && strings.Contains(r.Param, fuseNoteToken) {
		ids = []string{r.Note}
	}
	for i, id := range ids {
		key := fuseNoteKey(i)
		if len(r.NoteIDs) == 0 {
			key = fuseNoteToken
		}
		n, ok := a.fuseNoteByID(id)
		title, col := trAs("笔记不可用", "Note unavailable"), k.amberText
		if ok {
			title, col = a.sectionName(n.Section)+trAs(" · 跟随更新", " · Live"), k.muted
			if len(ids) > 1 {
				title, col = a.fuseMention(k, id, palette)
			}
		}
		ui.Row(c).Key("ref-" + key).FillWidth().Gap(5).AlignItems(ui.Center).Children(func() {
			licon(c, "notebook-pen", 13, col)
			name := text(c, title, 11, 16, 450, col).SingleLine().Shrink(1)
			if ok {
				tipOf(c, name, a.sectionName(n.Section)+" / "+fuseNoteName(n))
				if len(ids) > 1 {
					text(c, a.sectionName(n.Section), 11, 16, 400, k.muted).SingleLine().MaxWidth(66)
				}
			}
			ui.Box(c).Grow(1)
			if linkButton(c, k, "switch-note-"+key, tr("换笔记")) {
				t.openNotePicker(input)
				t.notePick.replace = key
			}
			if a.iconButton(c, k, "x", 22, 13, trAs("移除笔记引用", "Remove note reference")) {
				fuseSetTemplate(r, strings.ReplaceAll(r.Param, key, ""), r.NoteIDs)
				t.feedback = ""
			}
		})
	}
}

func (a *app) fuseTrialAction(r store.FusionRule, re *regexp.Regexp, line string) string {
	if err := a.fuseCheckAction(r); err != nil {
		return err.Error()
	}
	value, issue := a.fusePreviewValue(r, re, line)
	if issue != "" {
		return issue
	}
	label := trAs("试跑命中，未执行 · ", "Preview only · ") + a.fuseActionName(r)
	if value != "" {
		label += "\n" + value
	}
	return label
}

func (a *app) fusePreviewValue(r store.FusionRule, re *regexp.Regexp, line string) (string, string) {
	if r.Action == fuseFillClip {
		return trAs("仅实际执行时读取剪贴板", "Clipboard read only on execution"), ""
	}
	if !fuseTakesText(r.Action) && !fuseFill(r.Action) {
		return "", ""
	}
	value, issue := a.fuseRenderParam(r, re, line)
	if issue != "" {
		return "", issue
	}
	safe, issue := a.fuseSafeAction(r, value)
	if issue != "" {
		return "", issue
	}
	if r.Action == fuseWebSend && r.Web.Role == macos.FusionAddressBar && (safe != r.Param || macos.WebPageHash(safe) == "") {
		return "", trAs("网址已变化，无法确认跳转", "URL changed. Cannot verify navigation.")
	}
	preview := clipRunes(safe, 90)
	if r.AfterKey == "enter" {
		preview += " ↵"
	} else if r.AfterKey != "" {
		preview += " · " + fuseKeyLabel(r.AfterKey)
	}
	return preview, ""
}

func (a *app) fuseAddAreaRule(rule store.FusionRule) {
	f := a.fuse
	t := &f.tools
	a.fuseRuleEdit(store.FusionRule{Kind: fuseArea, Pane: rule.Pane, Area: rule.Area, Exclude: rule.Exclude, Follow: rule.Follow})
	if rule.Follow {
		t.anchor = f.cur.pausedRules[rule.ID].anchor
		if run := t.runs[rule.ID]; run != nil && run.source == f.cur {
			t.anchor = run.anchor
		}
		if t.anchor == nil {
			a.fuseStartPick(*t.edit, nil)
			return
		}
	}
	t.startSample(f.cur)
	a.fuseToolsRepaint()
}

// fusePreset：已存规则 x 能否套用到新建草稿 r（同一应用；直连终端时去掉它做不了的动作）。
func fusePreset(x, r store.FusionRule) bool {
	return x.Kind == fuseArea && x.Bundle == r.Bundle && (x.TerminalEvent == "" || directTerminal(r)) && (!directTerminal(r) || !fuseMouse(x.Action) && x.Action != fuseHighlight && !(x.Bundle == fuseAlma && fuseWrites(x.Action)))
}

func (a *app) fuseHasPresets(r store.FusionRule) bool {
	return slices.ContainsFunc(a.store.Settings().FusionRules, func(x store.FusionRule) bool { return fusePreset(x, r) })
}

// fusePresetMenu：页头 ⋯ 里「套用规则」的子菜单。
func (a *app) fusePresetMenu(m *ui.Menu, r *store.FusionRule) {
	for _, x := range a.store.Settings().FusionRules {
		if fusePreset(x, *r) && m.Item(clipRunes(fuseCondition(x), 32)).ID("apply-"+x.ID).Subtitle(a.fuseActionName(x)).Chosen() {
			if a.fuse == nil || a.fuse.tools.edit != r {
				return
			}
			r.Pattern, r.Regex, r.Action, r.Param = x.Pattern, x.Regex, x.Action, x.Param
			r.Web, r.Change, r.AfterKey = x.Web, x.Change, x.AfterKey
			r.TerminalEvent, r.QuietSeconds = x.TerminalEvent, x.QuietSeconds
			if fuseMouse(x.Action) || r.Bundle == fuseOtty {
				r.Web = store.FusionWebTarget{}
				a.fuseReuseOttyPane(r)
			}
			t := &a.fuse.tools
			t.example, t.trial, t.trialOpen = "", fuseMatch{}, false
			if i := t.planIndex(); i >= 0 {
				t.plan[i].sample, t.plan[i].result, t.plan[i].unchanged = "", "", false
			}
			r.Bark, r.BarkText, r.BarkOptions = x.Bark, x.BarkText, x.BarkOptions
			a.fuse.tools.bark.resetForm()
			t.notePick = nil
			r.WaitSeconds, *a.fuse.tools.waitInput() = x.WaitSeconds, ""
			r.Confirm, r.Success, r.Failure, r.ResultArea = x.Confirm, x.Success, x.Failure, x.ResultArea
			a.fuse.tools.checking, a.fuse.tools.webIssue = nil, ""
			if a.fuse.tools.sample != nil {
				a.fuse.tools.startSample(a.fuse.cur)
			}
			r.Section, r.Note, r.Rows, r.Digest = x.Section, x.Note, slices.Clone(x.Rows), x.Digest
			r.NoteIDs = slices.Clone(x.NoteIDs)
			a.fuse.tools.feedback = ""
			a.fuse.tools.query = ""
			a.fuse.tools.answer.source = 1
		}
	}
}
