package main

import (
	"cmp"
	"slices"
	"strings"
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/toskr/native/internal/diag"
	"github.com/toskr/native/internal/macos"
	"github.com/toskr/native/internal/shot"
	"github.com/toskr/native/internal/store"
)

type terminalBinding struct {
	panes               []almaPane
	selected            *almaPane
	query               string
	manual              bool
	address, key, issue string
	lines               []string
	busy                bool
	fromHome            bool
}

func (b *terminalBinding) backToList() *terminalBinding {
	return &terminalBinding{panes: b.panes, query: b.query, fromHome: b.fromHome}
}

func (a *app) chooseTerminal() {
	t := &a.fuse.tools
	home := t.edit == nil
	if home {
		a.fuseRuleEdit(store.FusionRule{Kind: fuseArea})
	}
	t.stopSample()
	t.binding = &terminalBinding{fromHome: home}
	a.fuseToolsRepaint()
}

// 框选只识别地址。必须由用户核对并主动点击预览，OCR 不会隐式读取任何终端。
func (a *app) pickHerdrID(q *fuseRegionPick, w, h float64) {
	f := a.fuse
	b := f.tools.binding
	if b == nil || !q.herdr || f.tools.edit != q.draft || f.cur.Bundle != fuseAlma || !f.canMark() || q.frame != f.markBounds() || slices.Contains(a.store.Settings().ExcludedApps, fuseAlma) {
		return
	}
	limit := macos.Rect(relativeBox(q.box, shot.Rect{W: w, H: h}))
	if limit.W <= 0 || limit.H <= 0 {
		return
	}
	b.busy, b.key, b.address, b.issue, b.lines = true, "", "", "", nil
	pid, id, config := f.cur.PID, f.cur.ID, a.localOCR.config()
	fuseAsync(func() {
		lines, err := fuseReadOCR(pid, id, q.frame, limit, nil, &macos.FusionOCRState{}, config)
		a.onMain(func() {
			if a.fuse != f || f.tools.binding != b {
				return
			}
			b.busy = false
			if b.address != "" || f.cur.ID != id || f.cur.PID != pid || slices.Contains(a.store.Settings().ExcludedApps, fuseAlma) {
				return
			}
			switch {
			case err == macos.ErrFusionScreenPermission:
				b.issue = trAs("框选需屏幕录制权限，也可直接输入标识", "Screen Recording required. Or type the ID.")
			case err != nil || len(lines) != 1 || herdrAddressOf(lines[0].Text) == "" || f.markBounds() != q.frame:
				b.issue = trAs("请只框住一个 hc:t… 标识或手动输入", "Select only one hc:t… ID or enter it manually")
			default:
				b.address = "hc:" + herdrAddressOf(lines[0].Text)
			}
			a.fuseToolsRepaint()
		})
	})
}

func (a *app) previewTerminal(b *terminalBinding) {
	f := a.fuse
	slot := f.cur.fuseDock
	if f.tools.binding != b || b.busy || !terminalApp(slot.Bundle) {
		return
	}
	if !f.canMark() || slices.Contains(a.store.Settings().ExcludedApps, slot.Bundle) {
		b.issue = trAs("请检查应用捕获权限并等窗口停稳", "Check capture permission and wait for the window")
		return
	}
	raw, selected := b.address, b.selected
	b.key, b.issue, b.lines = "", "", nil
	if slot.Bundle == fuseAlma && selected == nil && herdrAddressOf(raw) == "" {
		b.issue = trAs("请填写一个完整编号，或返回列表点选终端", "Enter a local ID or select a terminal from the list")
		return
	}
	b.busy = true
	// 点「读取预览」时侧栏拿着键盘。只藏侧栏的话 AppKit 会把键盘转给外框，Otty 窗口一直不算获得焦点（keyback.go）。
	a.fuseYieldMoveKey(f)
	fuseAsync(func() {
		var key, screen, issue string
		var err error
		if slot.Bundle == fuseAlma && selected != nil {
			key = selected.key
			screen, err = readHerdrPane(key)
		} else if slot.Bundle == fuseAlma {
			key, screen, err = herdrPreview(raw)
		} else {
			// 交还键盘后，Otty 的焦点和 CLI 的 active 状态可能晚一拍；交还没生效时 150ms 后才兜底藏一下再显示。
			var target macos.FusionWebTarget
			ok := false
			for attempt := 0; attempt < 4 && !ok; attempt++ {
				a.sys.Sleep(100 * time.Millisecond)
				target, ok = currentOttyPane(slot.PID, slot.ID)
				ok = ok && ottyTarget(target)
			}
			if !ok {
				issue = trAs("请点击目标 Otty 窗格，再读取预览", "Focus the Otty pane and retry")
				front, _ := macos.Frontmost()
				a.onMain(func() {
					held, _ := a.toskrKeyWindow()
					diag.Push("融合: Otty 预览没核对到窗格，前台=%s，键盘在 Toskr 的%s", front.BundleID, cmp.Or(held, "窗口之外"))
				})
			} else {
				key = ottyPaneKey(target)
				screen, err = captureOttyScreen(target.Label)
			}
		}
		if err != nil {
			issue = tr(err.Error())
			if selected != nil {
				issue = trAs("这个终端已变化或无法读取，请刷新后重新选择。", "This terminal changed or is unavailable. Refresh and select again.")
			}
		}
		lines := fuseLines(screen)
		a.onMain(func() {
			if a.fuse != f || f.tools.binding != b {
				return
			}
			b.busy = false
			if f.cur == nil || f.cur.Bundle != slot.Bundle || f.cur.PID != slot.PID || f.cur.ID != slot.ID || b.selected != selected || b.address != raw || slices.Contains(a.store.Settings().ExcludedApps, slot.Bundle) {
				return
			}
			b.issue = issue
			if issue == "" {
				b.key = key
				for _, line := range lines[max(0, len(lines)-3):] {
					b.lines = append(b.lines, clipRunes(line, 96))
				}
			}
			a.fuseToolsRepaint()
		})
	})
}

func (a *app) confirmTerminal(b *terminalBinding) {
	t := &a.fuse.tools
	if t.binding != b || b.key == "" || b.busy || t.edit == nil || slices.Contains(a.store.Settings().ExcludedApps, t.edit.Bundle) {
		return
	}
	old := t.edit.Pane
	apply := func(r *store.FusionRule) {
		r.Pane, r.Area, r.Exclude, r.Follow = b.key, store.FusionRect{}, nil, false
		r.Web = store.FusionWebTarget{}
		if ottyWrite(*r) {
			r.Web = store.FusionWebTarget(ottyPaneTarget(b.key))
		}
		if r.Action == fuseHighlight || fuseMouse(r.Action) || r.Bundle == fuseAlma && fuseWrites(r.Action) {
			r.Action, r.AfterKey = "", ""
		}
	}
	for i := range t.plan {
		s := &t.plan[i]
		if s.rule == t.edit || s.rule.Pane == old && (old != "" || s.rule.ID == "" && s.rule.Area.W == 0) {
			apply(s.rule)
			s.anchor = nil
		}
	}
	apply(t.edit)
	if b.selected != nil {
		t.almaBound = *b.selected
	}
	t.binding, t.anchor, t.checking, t.webIssue, t.feedback = nil, nil, nil, "", ""
	t.startSample(a.fuse.cur)
	a.ottySampleKey()
	a.fuseToolsRepaint()
}

// Otty 直连只读拿着焦点的窗格：在侧栏里点了确认绑定 / 查看内容，键盘还在侧栏，第一拍就会报「请切回」。交还给 Otty。
func (a *app) ottySampleKey() {
	if f := a.fuse; f != nil && f.tools.sample != nil && f.tools.edit != nil && f.tools.edit.Bundle == fuseOtty && directTerminal(*f.tools.edit) {
		a.fuseYieldMoveKey(f)
	}
}

func (a *app) terminalBindingView(c *ui.Context, k tokens, b *terminalBinding) {
	t := &a.fuse.tools
	r := t.edit
	if r.Bundle == fuseAlma && !b.manual && b.selected == nil {
		a.almaPaneList(c, k, b)
		return
	}
	ui.Scroll(c).Grow(1).Basis(0).FillWidth().Scrollbars(false).Key("pane-connect").Children(func() {
		ui.Column(c).FillWidth().Padding(0, 11, 12, 11).Gap(10).Children(func() {
			fuseEditorCard(c, k, r, "pane-id", func() {
				if r.Bundle == fuseAlma {
					ui.Row(c).FillWidth().AlignItems(ui.Center).Gap(5).Children(func() {
						title := trAs("手动填写", "Enter manually")
						if b.selected != nil {
							title = b.selected.project
						}
						fuseAreaHeading(c, k, "text-cursor-input", title)
						if fuseAreaLink(c, k, "alma-back", "chevron-left", trAs("返回列表", "Back to list")) {
							t.binding = b.backToList()
							a.fuseToolsRepaint()
						}
					})
					if b.selected != nil {
						text(c, b.selected.title, 13, 18, 550, k.fg).Wrap()
					} else {
						if formInput(c, k, &b.address, trAs("输入或粘贴终端编号", "Paste a terminal ID")).Label(trAs("窗格标识", "Pane ID")).Changed() {
							b.key, b.lines, b.issue = "", nil, ""
						}
						if !b.busy && fuseAreaLink(c, k, "hc-id", "scan-text", trAs("框选标识", "Select ID")) {
							a.fuseBeginPick(*r, nil, "herdr")
						}
					}
				} else {
					ui.Row(c).FillWidth().AlignItems(ui.Center).Gap(5).Children(func() {
						fuseAreaHeading(c, k, "text-cursor-input", trAs("当前 Otty 窗格", "Current Otty pane"))
					})
					fuseTip(c, k, trAs("先点击要监听的窗格，再读取预览。写入动作也会绑定到这里。", "Focus a pane before previewing. Writes use the same pane."))
				}
				if b.issue != "" {
					text(c, b.issue, 11, 16, 500, k.amberText).Wrap()
				}
				if b.busy {
					fuseTip(c, k, trAs("正在核对…", "Checking…"))
				} else if b.key == "" && b.selected != nil && b.issue != "" {
					if fuseConfirm(c, k, trAs("刷新终端列表", "Refresh terminals")) {
						t.binding = &terminalBinding{fromHome: b.fromHome, query: b.query}
						a.fuseToolsRepaint()
					}
				} else if b.key == "" && (!b.manual || strings.TrimSpace(b.address) != "") {
					if fuseConfirm(c, k, trAs("读取预览", "Read preview")) {
						a.previewTerminal(b)
					}
				}
			})
			if b.key != "" {
				fuseEditorCard(c, k, r, "pane-check", func() {
					target := *r
					target.Pane = b.key
					ui.Row(c).FillWidth().AlignItems(ui.Center).Gap(5).Children(func() {
						title := paneName(target)
						if r.Bundle == fuseAlma {
							title = trAs("终端预览", "Terminal preview")
						}
						fuseAreaHeading(c, k, "eye", title)
						if linkButton(c, k, "refresh-pane", trAs("重新读取", "Refresh")) {
							a.previewTerminal(b)
						}
					})
					if len(b.lines) == 0 {
						fuseTip(c, k, trAs("当前屏幕为空", "Empty screen"))
					}
					for _, line := range b.lines {
						text(c, line, 12, 17, 450, k.fg).Wrap()
					}
					fuseTip(c, k, trAs("仅预览末尾 3 行。启用规则后才会执行动作。", "Last 3 lines. Actions run only after enabling."))
					if r.Action == fuseHighlight || fuseMouse(r.Action) || r.Bundle == fuseAlma && fuseWrites(r.Action) {
						text(c, trAs("直连不支持当前动作，确认后改为仅提醒。", "Binding will change this action to alert only."), 11, 16, 500, k.amberText).Wrap()
					}
					if len(t.plan) > 1 {
						fuseTip(c, k, trAs("同一窗格的步骤将一起绑定", "Steps on the same pane will share the binding"))
					}
					if fuseConfirm(c, k, trAs("确认绑定", "Confirm pane")) {
						a.confirmTerminal(b)
					}
				})
			}
		})
	})
}

func (a *app) terminalScope(c *ui.Context, k tokens, r *store.FusionRule) {
	fuseEditorCard(c, k, r, "terminal-scope", func() {
		ui.Row(c).FillWidth().AlignItems(ui.Center).Gap(5).Children(func() {
			name := paneName(*r)
			if bound := a.fuse.tools.almaBound; bound.key == r.Pane && bound.title != "" {
				name = bound.title
			}
			fuseAreaHeading(c, k, "text-cursor-input", name)
			if linkButton(c, k, "rebind-source", trAs("重新绑定", "Rebind")) {
				a.chooseTerminal()
			}
		})
		ui.Row(c).FillWidth().AlignItems(ui.Center).Children(func() {
			if a.fuse.tools.sample == nil {
				if fuseAreaLink(c, k, "inspect-pane", "eye", trAs("查看内容", "Preview text")) {
					a.fuse.tools.startSample(a.fuse.cur)
					a.ottySampleKey()
				}
			} else {
				method := trAs("仅当前活动窗格", "Focused pane only")
				if r.Bundle == fuseAlma {
					method = trAs("只读输出流", "Read-only stream")
				}
				if r.TerminalEvent != "" && r.TerminalEvent != termQuiet {
					method = trAs("窗格状态轮询", "Status polling")
				}
				fuseTip(c, k, method)
			}
			ui.Box(c).Grow(1)
			if linkButton(c, k, "watch-screen", trAs("改为框选屏幕", "Use screen area")) {
				a.fuseStartPick(*r, nil)
			}
		})
		if a.fuse.tools.sample != nil {
			a.fuseSampleView(c, k, *r)
		}
	})
}

func (a *app) terminalLink(c *ui.Context, k tokens) {
	if terminalApp(a.fuse.cur.Bundle) && fuseAreaLink(c, k, "bind-terminal", "text-cursor-input", trAs("终端直连", "Connect pane")) {
		a.chooseTerminal()
	}
}

func (a *app) terminalTriggerMenu(c *ui.Context, k tokens, r *store.FusionRule, method, simple string) {
	t := &a.fuse.tools
	labels := []string{trAs("关键词", "Keyword"), trAs("正则表达式", "Regex")}
	events := []string{"", "", termQuiet, termCommand, termDir, termDone, termInput}
	if r.Bundle == fuseAlma {
		events = append(events, termExit)
	}
	for _, event := range events[2:] {
		labels = append(labels, terminalEventName(event))
	}
	selected := slices.Index(events, r.TerminalEvent)
	if selected == 0 && r.Regex {
		selected = 1
	}
	label := labels[max(0, selected)]
	if method != "" {
		label = method
		selected = -1
	}
	formSelect(c, k, "when", label, max(96, 36+textW(c, label, 12, 400)), func(m *ui.Menu) {
		for i, title := range labels {
			if m.Item(title).Checked(i == selected).Chosen() && i != selected {
				if simple != "" && i == 0 {
					r.Pattern = simple
				}
				t.matchRaw = i == 1
				r.TerminalEvent, r.Regex, r.QuietSeconds = events[i], i == 1, 0
				t.feedback, t.trial, t.trialOpen = "", fuseMatch{}, false
				if r.TerminalEvent == termQuiet {
					r.QuietSeconds = 30
				}
				if r.TerminalEvent != "" {
					r.Pattern, t.example = "", ""
					if fuseReplaces(r.Action) || fuseNoFillText(*r) {
						a.fuseChooseAction(r, "")
					}
				}
				if r.TerminalEvent != "" {
					t.stopSample()
				} else if t.sample != nil {
					t.startSample(a.fuse.cur)
				}
			}
		}
	})
}

func (a *app) terminalTriggerDetail(c *ui.Context, k tokens, r *store.FusionRule) {
	t := &a.fuse.tools
	hint := ""
	switch r.TerminalEvent {
	case termQuiet:
		ui.Row(c).AlignItems(ui.Center).Gap(5).Children(func() {
			text(c, trAs("持续无新输出", "No output for"), 12, 17, 450, k.fg).Grow(1)
			seconds := func(n int) string { return itoa(n) + trAs(" 秒", "s") }
			formSelect(c, k, "quiet", seconds(r.QuietSeconds), 96, func(m *ui.Menu) {
				for _, n := range []int{1, 3, 5, 10, 15, 30, 60, 120, 300, 600} {
					if m.Item(seconds(n)).Checked(n == r.QuietSeconds).Chosen() {
						r.QuietSeconds = n
						t.feedback = ""
					}
				}
			})
		})
		hint = trAs("每次静默只触发一次，有新输出后重新计时。", "Once per quiet period. New output restarts the timer.")
	case termExit:
		hint = trAs("仅在 Herdr 确认进程退出时触发。断线不触发。", "Only a confirmed exit counts. A disconnect does not.")
	case termCommand:
		hint = trAs("命令结束、终端恢复空闲时触发，短命令可能漏过。", "Triggers on return to the shell. Short commands can be missed.")
		if r.Bundle == fuseOtty {
			hint = trAs("需 Otty 上报从忙碌转为空闲，短命令可能漏过。", "Requires Otty busy to idle status. Short commands may be missed.")
		}
	case termDir:
		hint = trAs("仅在上报的工作目录发生变化时触发。", "Triggers when the reported working directory changes.")
	case termDone:
		hint = trAs("仅当 AI 上报从工作中转为完成或空闲。", "Requires an agent transition from working to done or idle.")
	case termInput:
		hint = trAs("仅当 AI 上报进入等待输入状态。普通提示请用关键词。", "Requires an agent waiting for input. Use keywords for prompts.")
	}
	ui.Row(c).FillWidth().AlignItems(ui.Center).Gap(6).Children(func() {
		text(c, hint, 11, 16, 400, k.muted).Grow(1).Basis(0).Wrap()
		if fuseAreaLink(c, k, "test-event", "flask-conical", tr("试跑")) {
			t.feedback = a.fuseTrialAction(*r, nil, fuseCondition(*r))
		}
	})
	if t.feedback != "" {
		fuseTip(c, k, t.feedback)
	}
}
