package main

import (
	"fmt"
	"slices"
	"strings"
	"time"

	"github.com/egoist/mygo"
	"github.com/egoist/mygo/ui"

	"github.com/toskr/native/internal/macos"
	"github.com/toskr/native/internal/store"
)

// 提示词模板（同 Tauri「用模板发送」小窗 + 设置「提示词模板」页）：最近使用 → 当前目标推荐（常用）→ 其他模板，末尾管理入口；
// 模板含 {内容} 时注入占位处，否则作为前缀。

// templateMenu 往菜单里加「用模板发送」子菜单；notes 在选中时取要发送的卡。
func (a *app) templateMenu(m *ui.Menu, label string, notes func() []store.Note) {
	m.Submenu(label, func(sm *ui.Menu) {
		ns := notes()
		intent := ""
		if len(ns) == 1 {
			intent = a.clipIntent(ns[0])
		}
		pick := func(sn store.PromptSnippet) {
			if heldMods != nil && heldMods()&macos.FlagOption != 0 { // 按住 ⌥ 点：先检查再发送（同 Tauri isMenuAltHeld → forcePreflight）
				a.forceCheck = true
			}
			a.rememberIntent(intent, sn.ID) // 在这类内容上选了别的：下次推荐它（C2）
			a.sendWithTemplate(ns, sn)
			a.forceCheck = false
		}
		if a.templateItems(sm, a.intentMenuHead(sm, ns, pick), pick) {
			sm.Item(tr("按住 ⌥ 点击：先检查再发送")).Disabled(true)
		}
	})
}

// templateItems 列出全部模板和管理入口（一个都没有时只给「添加模板…」，返回 false）；listed 是已经列在最上面的推荐。
func (a *app) templateItems(sm *ui.Menu, listed string, pick func(store.PromptSnippet)) bool {
	st := a.store.Settings()
	r, _ := a.resolution()
	common, rest := store.SnippetsForGroup(st.PromptSnippets, r.Group.ID)
	var recent []store.PromptSnippet
	for _, id := range st.RecentSnippets {
		if i := slices.IndexFunc(st.PromptSnippets, func(s store.PromptSnippet) bool { return s.ID == id }); i >= 0 {
			recent = append(recent, st.PromptSnippets[i])
		}
	}
	isRecent := func(s store.PromptSnippet) bool {
		return slices.ContainsFunc(recent, func(x store.PromptSnippet) bool { return x.ID == s.ID })
	}
	common = slices.DeleteFunc(common, isRecent)
	rest = slices.DeleteFunc(rest, isRecent)
	sections := []struct {
		label string
		items []store.PromptSnippet
	}{{tr("最近使用"), recent}, {tr("当前目标推荐"), common}, {tr("其他模板"), rest}}
	sections = slices.DeleteFunc(sections, func(s struct {
		label string
		items []store.PromptSnippet
	}) bool {
		return len(s.items) == 0
	})
	if len(sections) == 0 {
		if sm.Item(tr("添加模板…")).Chosen() {
			a.openSettingsAt(setPagePaste, 2)
			a.startSnippetAdd()
		}
		return false
	}
	shown := 0
	for _, sec := range sections {
		items := slices.DeleteFunc(slices.Clone(sec.items), func(s store.PromptSnippet) bool { return s.ID == listed })
		if len(items) == 0 {
			continue
		}
		if shown > 0 {
			sm.Separator()
		}
		shown++
		if len(sections) > 1 { // 只有一组时不出标题
			sm.Item(sec.label).Disabled(true)
		}
		for _, sn := range items {
			if sm.Item(snippetLabel(sn)).Chosen() {
				pick(sn)
			}
		}
	}
	sm.Separator()
	if sm.Item(tr("管理模板…")).Chosen() {
		a.openSettingsAt(setPagePaste, 2)
	}
	return true
}

func (a *app) startSnippetAdd() {
	a.snipCancelAI()
	a.snip = snipUI{}
	a.snipAdd, a.snipEditID = true, ""
	a.snipLabel, a.snipText, a.snipGroup = "", "", store.GeneralPromptGroup
}

// snipBox：模板内容的输入框；「插入…」选的变量插在光标处（选中的字换掉）。
func (a *app) snipBox(c *ui.Context, k tokens, s settingsTokens) {
	box := ui.Column(c).Padding(6, 8).Radius(rr(10)).Background(s.input).Border(1, s.inputBorder)
	s.th.Well(box)
	box.Children(func() {
		ta := ui.TextAreaBase(c, &a.snipText).FillWidth().Lines(3, 10).Font(fontMono).FontSize(12).FixedLineHeight(17).TextColor(k.fg)
		if tok := a.snip.insert; tok != "" {
			a.snip.insert = ""
			ta.Focus().ReplaceText(a.snip.sel[0], a.snip.sel[1], tok)
		} else {
			a.snip.sel[0], a.snip.sel[1] = ta.TextSelection()
		}
	})
}

func (a *app) editSnippets(fn func(ss []store.PromptSnippet) []store.PromptSnippet) {
	st := a.store.Settings()
	old := st.PromptSnippets
	st.PromptSnippets = fn(slices.Clone(old))
	_ = a.store.SetSettings(st)
	a.snipKeysSync(old)
}

func (a *app) startSnippetEdit(sn store.PromptSnippet) {
	a.snipCancelAI()
	a.snip = snipUI{}
	a.snipEditID, a.snipAdd = sn.ID, false
	a.snipLabel, a.snipText, a.snipGroup = sn.Label, sn.Text, sn.GroupID
}

// templateSections：设置「提示词模板」页。
func (a *app) templateSections(c *ui.Context, k tokens, s settingsTokens) []setSection {
	st := a.store.Settings()
	groups, _, _ := st.ProfileConfig()
	groupName := func(id string) string {
		if i := slices.IndexFunc(groups, func(g store.PromptGroup) bool { return g.ID == id }); i >= 0 {
			return tr(groups[i].Name)
		}
		return tr("通用")
	}
	form := func(key string, commit func()) func() {
		return func() {
			ui.Column(c).Gap(8).Padding(8, 0, 4, 0).Key(key).Children(func() {
				aiLabel := "AI 创建"
				if a.snipEditID != "" {
					aiLabel = "AI 调整"
				}
				if button(c, s, aiLabel) {
					a.snip.aiOpen = !a.snip.aiOpen
				}
				if a.snip.aiOpen {
					a.snipAssistant(c, k, s)
				}
				ui.Row(c).Gap(12).AlignItems(ui.Center).Children(func() {
					text(c, tr("名称"), 12, 17, 400, k.muted).Width(56)
					fs, missing := s, a.snip.tried && strings.TrimSpace(a.snipLabel) == ""
					if missing {
						fs.inputBorder = k.danger
					}
					textField(c, k, fs, &a.snipLabel, 240, tr("如：翻译成英文"), false)
					if missing {
						text(c, trAs("先写个名称", "Add a name first"), 11, 16, 400, k.danger).SingleLine()
					}
				})
				ui.Row(c).Gap(12).Children(func() {
					text(c, tr("内容"), 12, 17, 400, k.muted).Width(56)
					fs, missing := s, a.snip.tried && strings.TrimSpace(a.snipText) == ""
					if missing {
						fs.inputBorder = k.danger
					}
					ui.Column(c).Grow(1).Basis(0).Gap(4).Children(func() {
						a.snipBox(c, k, fs)
						if missing {
							text(c, trAs("先写内容", "Add the text first"), 11, 16, 400, k.danger)
						}
					})
				})
				ui.Row(c).Gap(8).AlignItems(ui.Center).Children(func() {
					hint := tr("未插入 {内容} 时，选中内容会追加在模板末尾。")
					if strings.Contains(a.snipText, "{内容}") {
						hint = tr("选中内容会替换 {内容}。")
					}
					text(c, hint, 11, 16, 400, k.muted).Wrap().Grow(1).Basis(0)
					if !strings.Contains(a.snipText, "{内容}") && button(c, s, "插入 {内容}") { // 同 Tauri insertContent（原生插在末尾）
						a.snipText = strings.TrimRight(a.snipText, "\n") + "\n\n{内容}"
					}
					ui.PopoverMenuButton(c, trAs("插入…", "Insert…"), func(m *ui.Menu) { varMenu(m, func(tok string) { a.snip.insert = tok }) })
				})
				unknownVarNote(c, k, a.snipText)
				a.snipPreview(c, k, s)
				ui.Row(c).Gap(12).AlignItems(ui.Center).Children(func() {
					if len(groups) > 1 {
						text(c, tr("提示词组"), 12, 17, 400, k.muted).Width(56)
						ui.PopoverMenuButton(c, groupName(a.snipGroup), func(m *ui.Menu) {
							for _, g := range groups {
								if m.Item(tr(g.Name)).Checked(g.ID == a.snipGroup).Chosen() {
									a.snipGroup = g.ID
								}
							}
						})
					}
					ui.Spacer(c)
					if button(c, s, "取消") {
						a.snipAdd, a.snipEditID = false, ""
						a.snipCancelAI()
						a.snip = snipUI{}
					}
					if button(c, s, "保存") {
						if a.snip.tried = true; strings.TrimSpace(a.snipLabel) == "" || strings.TrimSpace(a.snipText) == "" {
							return
						}
						commit()
						a.snipAdd, a.snipEditID = false, ""
						a.snipCancelAI()
						a.snip = snipUI{}
					}
				})
			})
		}
	}
	row := func(sn store.PromptSnippet) setRow {
		hint := tr(store.SnippetSource(sn)) + " · " + preview(sn.Text, 60)
		if len(groups) > 1 {
			hint += " · " + groupName(sn.GroupID)
		}
		slot := snipSlot(sn)
		r := setRow{title: snippetLabel(sn), hint: hint, control: func() {
			ui.Row(c).Gap(6).AlignItems(ui.Center).Children(func() {
				if sn.Hotkey != "" && a.snipEditID != sn.ID {
					keycaps(c, k, slot.show(sn.Hotkey), capSmall)
				}
				star := tr("设为常用")
				if sn.IsCommon {
					star = tr("取消常用")
				}
				if button(c, s, star) {
					a.editSnippets(func(ss []store.PromptSnippet) []store.PromptSnippet {
						for i := range ss {
							if ss[i].ID == sn.ID {
								ss[i].IsCommon = !ss[i].IsCommon
							}
						}
						return ss
					})
				}
				if button(c, s, "编辑") {
					a.startSnippetEdit(sn)
				}
				if a.iconButton(c, k, "trash-2", 24, 14, tr("删除模板")) {
					prev := a.store.Settings().PromptSnippets
					a.editSnippets(func(ss []store.PromptSnippet) []store.PromptSnippet {
						return slices.DeleteFunc(ss, func(x store.PromptSnippet) bool { return x.ID == sn.ID })
					})
					a.showHUDUndo("ok", fmt.Sprintf(tr("已删除模板「%s」"), snippetLabel(sn)), func() {
						a.editSnippets(func([]store.PromptSnippet) []store.PromptSnippet { return prev })
					})
				}
			})
		}}
		if sn.Hotkey != "" {
			r.keys = []string{slot.show(sn.Hotkey)}
			if why := a.keyTrouble(slot); why != "" {
				r.hint, r.alert = why, true
			}
		}
		if a.snipEditID == sn.ID {
			edit := form("snip-edit-"+sn.ID, func() {
				a.editSnippets(func(ss []store.PromptSnippet) []store.PromptSnippet {
					for i := range ss {
						if ss[i].ID == sn.ID {
							ss[i].Label, ss[i].Text, ss[i].GroupID = strings.TrimSpace(a.snipLabel), a.snipText, a.snipGroup
						}
					}
					return ss
				})
			})
			r.below = func() {
				ui.Column(c).Gap(8).Padding(8, 0, 0, 0).Key("snip-key-" + sn.ID).Children(func() { a.snipKeyRows(c, k, sn) })
				edit()
			}
		}
		return r
	}
	var common, other []setRow
	for _, sn := range st.PromptSnippets {
		if sn.IsCommon {
			common = append(common, row(sn))
		} else {
			other = append(other, row(sn))
		}
	}
	if len(common) == 0 {
		common = []setRow{{title: tr("暂无常用模板，可在“其他模板”中选择“设为常用”。")}}
	}
	add := setRow{title: tr("新增模板"), hint: tr("在右键「用模板发送」里使用"), control: func() {
		if !a.snipAdd && button(c, s, trAs("新增", "Add")) {
			a.startSnippetAdd()
		}
	}}
	if a.snipAdd {
		add.below = form("snip-add", func() {
			sn := store.PromptSnippet{ID: fmt.Sprintf("snippet-%x", time.Now().UnixNano()), Label: strings.TrimSpace(a.snipLabel), Text: a.snipText, GroupID: a.snipGroup}
			a.editSnippets(func(ss []store.PromptSnippet) []store.PromptSnippet { return append(ss, sn) })
			a.showHUD("ok", fmt.Sprintf(tr("已添加模板「%s」"), sn.Label))
			a.hudOfferAction(trAs("录快捷键", "Record shortcut"), "keyboard", func() { a.openSnippet(sn, true) })
		})
	}
	export := setRow{title: tr("导出所有模板"), hint: tr("不含其他设置和密钥"), control: func() {
		if len(st.PromptSnippets) > 0 && button(c, s, "导出") {
			a.exportTemplates()
		}
	}}
	imp := setRow{title: trAs("导入模板", "Import templates"), hint: trAs("用「导出所有模板」存下的文件", "From a file saved by “Export all templates”"), control: func() {
		if button(c, s, trAs("导入", "Import")) {
			a.importTemplates()
		}
	}}
	own := setSection{title: tr("添加"), rows: []setRow{add, imp, export}}
	builtin := setSection{title: trAs("内置模板", "Built-in templates"), body: func() { a.builtinGrid(c, k, s, st) },
		footer: trAs("点一下加进自己的列表，之后可以改", "Click to add one to your list; you can edit it later")}
	switch {
	case len(st.PromptSnippets) == 0 && a.snipAdd: // 正在写新的：表单在上
		return []setSection{own, builtin}
	case len(st.PromptSnippets) == 0: // 一个都没有：先给现成的
		return []setSection{builtin, own}
	case len(other) == 0:
		return []setSection{{title: tr("常用模板"), rows: common}, own, builtin}
	}
	return []setSection{{title: tr("常用模板"), rows: common}, {title: tr("其他模板"), rows: other}, own, builtin}
}

func builtinSnippet(id string) (store.PromptSnippet, bool) {
	ss := store.BuiltinSnippets()
	if i := slices.IndexFunc(ss, func(s store.PromptSnippet) bool { return s.ID == id }); i >= 0 {
		return ss[i], true
	}
	return store.PromptSnippet{}, false
}

func (a *app) addBuiltinSnippet(sn store.PromptSnippet) {
	sn.IsCommon = true
	a.editSnippets(func(ss []store.PromptSnippet) []store.PromptSnippet { return append(ss, sn) })
}

// builtinUse：内置模板的一句用途和图标。
func builtinUse(id string) (icon, use string) {
	switch id {
	case "workflow-requirements":
		return "list-checks", trAs("理成任务说明", "Turn notes into a brief")
	case "workflow-diagnose":
		return "search", trAs("列原因和验证步骤", "Causes and checks")
	case "workflow-review-plan":
		return "file-check-corner", trAs("找遗漏和风险", "Gaps and risks")
	case "review":
		return "braces", trAs("指出问题和改法", "Problems and fixes")
	case "translate":
		return "languages", trAs("外文译成中文", "Translate to Chinese")
	case "summarize":
		return "list-ordered", trAs("长文提炼要点", "Key points")
	case "explain":
		return "info", trAs("讲清楚是什么", "Explain what it is")
	}
	return "sparkles", trAs("把提示词改好", "Improve a prompt")
}

// builtinGrid：8 个内置模板的小格，点一下加进自己的列表；已有的显示对勾。
func (a *app) builtinGrid(c *ui.Context, k tokens, s settingsTokens, st store.Settings) {
	cols := 4
	if w, _ := c.Size(); w < pasteRuleWideW {
		cols = 2
	}
	ui.Column(c).Grid().Columns(cols).Gap(8).Children(func() {
		for _, sn := range store.BuiltinSnippets() {
			have := slices.ContainsFunc(st.PromptSnippets, func(x store.PromptSnippet) bool { return x.ID == sn.ID })
			icon, use := builtinUse(sn.ID)
			b := tipOf(c, ui.Column(c).Padding(10).Gap(2).Radius(rr(10)).Background(s.card).Border(1, s.cardBorder).Key("builtin-"+sn.ID).
				Role(ui.RoleButton).Label(snippetLabel(sn)).Selected(have), sn.Text)
			if !have && b.Hovered() {
				b.Background(k.track)
			}
			b.Children(func() {
				ui.Row(c).Gap(6).AlignItems(ui.Center).Margin(0, 0, 2, 0).Children(func() {
					licon(c, icon, 14, k.muted)
					ui.Box(c).Grow(1)
					if have {
						licon(c, "check", 13, k.ok)
					} else {
						licon(c, "plus", 13, k.muted)
					}
				})
				text(c, snippetLabel(sn), 12, 17, 500, k.fg).SingleLine()
				text(c, use, 11, 16, 400, k.muted).SingleLine()
			})
			if b.Clicked() && !have {
				a.addBuiltinSnippet(sn)
				a.showHUDUndo("ok", fmt.Sprintf(tr("已添加模板「%s」"), snippetLabel(sn)), func() {
					a.editSnippets(func(ss []store.PromptSnippet) []store.PromptSnippet {
						return slices.DeleteFunc(ss, func(x store.PromptSnippet) bool { return x.ID == sn.ID })
					})
				})
			}
		}
	})
}

var saveTemplatesPath = func(a *app) (string, error) { // 测试替换
	return mygo.Dialog.Save(mygo.SaveDialogOptions{Parent: a.settingsWin, Title: tr("导出提示词模板"), DefaultPath: "toskr-prompt-templates.json",
		Filters: []mygo.FileFilter{{Name: tr("Toskr 提示词模板"), Extensions: []string{"json"}}}})
}

// exportTemplates 同 Tauri exportPromptTemplates：选位置后写出；取消不写。
func (a *app) exportTemplates() {
	st := a.store.Settings()
	groups, _, _ := st.ProfileConfig()
	p, err := store.BuildPromptTemplatesExport(st.PromptSnippets, groups)
	if err != nil {
		a.showHUD("warn", fmt.Sprintf(tr("模板导出失败：%v"), errText(err)))
		return
	}
	path, err := saveTemplatesPath(a)
	if err != nil || path == "" {
		return
	}
	if err := store.WritePromptTemplatesExport(path, p); err != nil {
		a.showHUD("warn", fmt.Sprintf(tr("模板导出失败：%v"), errText(err)))
		return
	}
	a.showHUD("ok", trn("已导出 %d 个提示词模板", len(p.Snippets)))
}
