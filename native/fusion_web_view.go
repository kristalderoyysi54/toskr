package main

import (
	"fmt"
	"github.com/egoist/mygo/ui"
	"github.com/toskr/native/internal/macos"
	"github.com/toskr/native/internal/store"
)

func fuseCondition(r store.FusionRule) string {
	if r.TerminalEvent != "" {
		name := terminalEventName(r.TerminalEvent)
		if r.TerminalEvent == termQuiet {
			name += " · " + itoa(r.QuietSeconds) + trAs(" 秒", "s")
		}
		return name
	}
	if r.Change {
		return trAs("画面变化", "Visual change")
	}
	if r.Kind == fuseArea && r.Regex {
		if kind, words := fuseSimpleFields(r); words != "" {
			return fuseSimpleKinds()[kind] + " · " + words
		}
	}
	return r.Pattern
}

func fuseWebTitle(r store.FusionRule) string {
	action := trAs("点击", "Click")
	switch r.Action {
	case fuseWrite, fuseReplaceWrite, fuseFillMatch, fuseFillLine, fuseFillClip, fuseMouseLeft, fuseMouseRight, fuseMouseDouble:
		action = fuseEventLabel(r.Action)
		if r.AfterKey != "" {
			action = trAs("写入", "Insert")
			if r.Action == fuseReplaceWrite {
				action = trAs("替换", "Replace")
			}
			action += " + " + fuseKeyLabel(r.AfterKey)
		}
	case fuseWebEnter:
		action = trAs("按回车", "Return")
	case fuseWebSend:
		action = trAs("发送文本", "Send text")
	}
	if r.Web.Role == "" {
		return action
	}
	return action + " · " + clipRunes(fuseTargetName(r), 18)
}

func fuseTargetName(r store.FusionRule) string {
	if ottyWrite(r) && r.Web.Role == "pane" {
		return trAs("Otty 窗格 · ", "Otty pane · ") + ottyPaneLabel(r.Web.Label)
	}
	switch r.Web.Role {
	case "mouse":
		if name, role := macos.SplitPointerLabel(r.Web.Label); name != "" {
			return name + fmt.Sprintf(trAs("（%s）", " (%s)"), fusePointerRole(role))
		}
		return fusePointAt(r.Web)
	case macos.FusionAddressBar:
		return trAs("浏览器地址栏", "Address bar")
	case fuseWebPoint:
		return trAs("位置待核对", "Unverified point")
	}
	if r.Web.Label == "" {
		return trAs("输入框", "Input")
	}
	return r.Web.Label
}

func fusePointAt(t store.FusionWebTarget) string {
	return itoa(int(t.X*100)) + "% / " + itoa(int(t.Y*100)) + "%"
}

func fusePointerRole(role string) string {
	switch role {
	case "AXLink":
		return trAs("链接", "link")
	case "AXCheckBox":
		return trAs("复选框", "checkbox")
	case "AXRadioButton":
		return trAs("单选项", "option")
	case "AXPopUpButton", "AXMenuButton", "AXMenuItem":
		return trAs("菜单", "menu")
	case "AXTextField", "AXTextArea", "AXComboBox":
		return trAs("输入框", "field")
	}
	return trAs("按钮", "button")
}

// fusePointerMoved：选位置时记下了按钮名，点之前再读一次，不是同一个就写明原因、不点。没记下名字的（读不到、旧规则）不核对。
func fusePointerMoved(t store.FusionWebTarget, read func() string) string {
	if t.Role != "mouse" || t.Label == "" {
		return ""
	}
	now := read()
	if macos.SamePointerLabel(t.Label, now) {
		return ""
	}
	if name, _ := macos.SplitPointerLabel(now); name != "" {
		return fmt.Sprintf(trAs("位置上现在是「%s」，没有点击", "That spot is now “%s”. Not clicked."), clipRunes(name, 18))
	}
	was, _ := macos.SplitPointerLabel(t.Label)
	return fmt.Sprintf(trAs("位置上已经没有「%s」，没有点击", "“%s” is no longer there. Not clicked."), clipRunes(was, 18))
}

func (a *app) fusePickWeb(q *fuseRegionPick, w, h float64) {
	a.fuseVerifyPoint(q, (q.box.X+6)/w, (q.box.Y+6)/h)
}

func (a *app) fuseVerifyPoint(q *fuseRegionPick, x, y float64) {
	f := a.fuse
	t := &f.tools
	r, slot := q.draft, f.cur
	if t.edit != r || r == nil {
		return
	}
	if !f.canMark() || f.markBounds() != q.frame {
		t.webIssue = trAs("窗口已移动，请重新选取。", "Window moved. Reselect the target.")
		return
	}
	pid, id := slot.PID, slot.ID
	mouse, browser := fuseMouse(r.Action), fuseBrowser(r.Bundle)
	desktop := fuseWrites(r.Action) && !browser
	t.checking, t.webIssue, t.feedback = q, "", ""
	fuseAsync(func() {
		var target macos.FusionWebTarget
		var ok bool
		switch {
		case mouse:
			target, ok = inspectFusePointer(pid, id, q.frame, x, y, browser)
		case desktop:
			target, ok = inspectFuseInput(pid, id, q.frame, x, y)
		default:
			target, ok = inspectFuseWeb(pid, id, q.frame, x, y)
		}
		a.onMain(func() {
			if a.fuse != f || t.checking != q {
				return
			}
			t.checking = nil
			if t.edit != r || !fuseNeedsTarget(r.Action) {
				return
			}
			switch {
			case f.cur != slot || slot.ID != id || slot.PID != pid || q.frame != f.markBounds():
				t.webIssue = trAs("窗口已移动，请重新选取。", "Window moved. Reselect the target.")
			case fuseMouse(r.Action):
				if ok && target.ValidPointer(browser) {
					r.Web = store.FusionWebTarget(target)
				} else if browser {
					t.webIssue = trAs("无法核对网页，请在普通网页内选点。", "Pick a point inside a verifiable web page.")
				} else {
					t.webIssue = trAs("无法核对位置，请检查窗口和辅助功能权限。", "Check the window and Accessibility permission.")
				}
			case fuseWrites(r.Action):
				if ok && fuseInputTarget(r.Bundle, target) {
					r.Web = store.FusionWebTarget(target)
					t.shareFlowInput(r)
				} else {
					t.webIssue = trAs("未识别输入框，请点选可编辑的文字区域。", "Select an editable text field.")
				}
			case !ok || !target.Valid():
				t.webIssue = trAs("未识别控件。请选按钮、链接、输入框或地址栏。", "Choose a button, link or field on a regular web page.")
				if !macos.FusionWebTarget(r.Web).Valid() {
					r.Web = store.FusionWebTarget{Role: fuseWebPoint, X: x, Y: y}
				}
			case r.Action != fuseWebClick && !target.Editable():
				t.webIssue = trAs("此处不是文字输入框，请重新选取。", "Select a text field for this action.")
			default:
				r.Web = store.FusionWebTarget(target)
			}
			a.fuseToolsRepaint()
		})
	})
}

func (a *app) fuseWebEditor(c *ui.Context, k tokens, r *store.FusionRule) {
	t := &a.fuse.tools
	action := 0
	if r.Action == fuseWebEnter {
		action = 1
	} else if r.Action == fuseWebSend {
		action = 2
	}
	if segmented(c, k, &action, trAs("点击", "Click"), trAs("回车", "Return"), trAs("发送文本", "Send text")) {
		r.Action = []string{fuseWebClick, fuseWebEnter, fuseWebSend}[action]
		t.feedback, t.webIssue = "", ""
	}
	a.fuseTargetEditor(c, k, r)
	hint := ""
	if action == 1 {
		hint = trAs("仅对已聚焦的目标按回车，可能提交已有内容。", "Return can submit the current field contents.")
	}
	if action == 2 {
		hint = trAs("自动聚焦空输入框，填入并复核后按回车。", "Focus the empty field, paste, verify and press Return.")
	}
	if r.Web.Role == macos.FusionAddressBar {
		hint = []string{trAs("聚焦原窗口的地址栏，不会跳转。", "Focus the address bar without navigating."), trAs("仅在已聚焦且地址未被编辑时按回车。", "Return only if the original address is focused and unchanged."), trAs("仅打开填写的完整 HTTP(S) 网址。手动编辑过的地址不会被覆盖。", "Open a fixed HTTP(S) URL. Edited addresses are preserved.")}[action]
	}
	if hint != "" {
		fuseTip(c, k, hint)
	}
}

func (a *app) fuseTargetEditor(c *ui.Context, k tokens, r *store.FusionRule) {
	t := &a.fuse.tools
	switch {
	case t.checking != nil:
		fuseTip(c, k, trAs("正在核对操作目标…", "Checking the selected control…"))
	case fuseMouse(r.Action) && !macos.FusionWebTarget(r.Web).ValidPointer(fuseBrowser(r.Bundle)):
		fuseTip(c, k, trAs("点击下方「选取点击位置」，在窗口内标记目标。", "Pick a location below to mark the target."))
	case fuseWrites(r.Action) && !fuseInputTarget(r.Bundle, macos.FusionWebTarget(r.Web)):
		if !fuseFill(r.Action) {
			fuseTip(c, k, trAs("点击下方「选取输入框」，指定写入位置。", "Pick a text field below to set the destination."))
		}
	case r.Web.Role == fuseWebPoint:
		ui.Row(c).AlignItems(ui.Center).Gap(5).Children(func() {
			text(c, trAs("位置待核对", "Unverified point")+" · "+itoa(int(r.Web.X*100))+"% / "+itoa(int(r.Web.Y*100))+"%", 11, 16, 500, k.amberText).Grow(1)
			if linkButton(c, k, "verify-point", trAs("重新核对", "Recheck")) {
				q := &fuseRegionPick{draft: r, frame: a.fuse.markBounds(), web: true}
				a.fuseVerifyPoint(q, r.Web.X, r.Web.Y)
			}
		})
		if wideButton(c, stok(c), "focus", trAs("重新选取", "Reselect")) {
			a.fuseBeginPick(*r, nil, "web")
		}
	case r.Web.Origin == "":
		if wideButton(c, stok(c), "focus", trAs("在网页上选取目标", "Pick target on page")) {
			a.fuseBeginPick(*r, nil, "web")
		}
	default:
		invalidField := !fuseMouse(r.Action) && r.Action != fuseWebClick && !macos.FusionWebTarget(r.Web).Editable()
		ui.Row(c).FillWidth().Padding(6, 8).Gap(6).AlignItems(ui.Center).Background(k.track).Radius(rr(8)).Children(func() {
			if invalidField || t.webIssue != "" {
				licon(c, "circle-alert", 15, k.amberText)
			} else if fuseMouse(r.Action) {
				ui.Box(c).Width(40).Height(26).Radius(rr(5)).Border(1, k.inputBorder).Background(k.card).Children(func() {
					ui.Box(c).Absolute().Left(2 + float32(r.Web.X)*29).Top(2 + float32(r.Web.Y)*15).Width(7).Height(7).Radius(rr(4)).Background(fuseBlue(k))
				})
			} else {
				licon(c, "circle-check", 15, k.ok)
			}
			ui.Column(c).Grow(1).Basis(0).Gap(1).Children(func() {
				name := fuseTargetName(*r)
				tipOf(c, text(c, trAs("目标 · ", "Target · ")+name, 12, 17, 550, k.fg).SingleLine(), name)
				if fuseMouse(r.Action) {
					line := fusePointAt(r.Web)
					if r.Web.Label == "" {
						line = trAs("没有按钮名，点击前只核对窗口", "No button name. Only the window is checked.")
						if fuseBrowser(r.Bundle) {
							line = trAs("没有按钮名，点击前只核对窗口和网址", "No button name. Only the window and page are checked.")
						}
					}
					text(c, line, 11, 16, 450, k.muted).Wrap()
				}
				if fuseBrowser(r.Bundle) {
					text(c, r.Web.Origin, 11, 16, 450, k.muted).Wrap()
				}
			})
			if linkButton(c, k, "new-target", trAs("重新选取", "Reselect")) {
				a.fuseBeginPick(*r, nil, "web")
			}
		})
		if invalidField {
			text(c, trAs("回车和发送需要选中输入框。", "Return and send need a text field."), 11, 16, 500, k.amberText)
		}
	}
	if t.webIssue != "" {
		text(c, t.webIssue, 11, 16, 500, k.amberText).Wrap()
	}
}

func (a *app) fuseNextLabel(r store.FusionRule) string {
	for _, x := range a.store.Settings().FusionRules {
		if x.ID == r.Next && x.Bundle == r.Bundle && x.Kind == r.Kind {
			return trAs("下一步 · ", "Next · ") + clipRunes(fuseCondition(x), 16) + " → " + a.fuseActionName(x)
		}
	}
	return trAs("下一条规则已失效", "Missing next rule")
}
