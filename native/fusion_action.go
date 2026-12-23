package main

import (
	"crypto/sha256"
	"fmt"
	"regexp"
	"slices"
	"strings"
	"time"

	"github.com/toskr/native/internal/core"
	"github.com/toskr/native/internal/diag"
	"github.com/toskr/native/internal/macos"
	"github.com/toskr/native/internal/store"
)

const (
	fuseReveal       = "reveal"
	fuseCopy         = "copy"
	fuseSave         = "save"
	fuseReply        = "reply"
	fuseText         = "text"
	fuseHighlight    = "highlight"
	fuseMouseLeft    = "mouse-left"
	fuseMouseRight   = "mouse-right"
	fuseMouseDouble  = "mouse-double"
	fuseFillMatch    = "fill-match"
	fuseFillLine     = "fill-line"
	fuseFillClip     = "fill-clipboard"
	fuseWrite        = "write"
	fuseReplace      = "replace"
	fuseReplaceWrite = "replace-write"
)

var fuseAfterKeys = []string{"", "enter", "tab", "escape"}

func fuseKeyLabel(key string) string {
	switch key {
	case "enter":
		return trAs("回车", "Return")
	case "tab":
		return "Tab"
	case "escape":
		return "Esc"
	case "":
		return trAs("不按键", "None")
	}
	return ""
}

func validFuseKey(r store.FusionRule) bool {
	return r.AfterKey == "" || (r.Action == fuseWrite || r.Action == fuseReplaceWrite) && slices.Contains(fuseAfterKeys, r.AfterKey)
}

func fuseMouse(action string) bool {
	return action == fuseMouseLeft || action == fuseMouseRight || action == fuseMouseDouble
}

func fuseFill(action string) bool {
	return action == fuseFillMatch || action == fuseFillLine || action == fuseFillClip
}

func fuseCanPoint(r store.FusionRule) bool {
	return r.Kind == fuseArea && r.Bundle != "" && !directTerminal(r)
}

func fuseNoFillText(r store.FusionRule) bool {
	return (r.Change || r.TerminalEvent != "") && (r.Action == fuseFillMatch || r.Action == fuseFillLine)
}

func fuseWrites(action string) bool {
	return action == fuseWrite || action == fuseReplaceWrite || fuseFill(action)
}

func fuseReplaces(action string) bool {
	return action == fuseReplace || action == fuseReplaceWrite
}

func fuseNeedsTarget(action string) bool {
	return fuseWebAction(action) || fuseWrites(action) || fuseMouse(action)
}

func fuseCanWrite(r store.FusionRule) bool {
	if r.Kind != fuseArea || directTerminal(r) && r.Bundle == fuseAlma {
		return false
	}
	switch r.Bundle {
	case "", "com.apple.Terminal", "com.googlecode.iterm2", "com.mitchellh.ghostty", "dev.warp.Warp-Stable", "net.kovidgoyal.kitty", "org.alacritty", "com.github.wez.wezterm":
		return false
	}
	return true
}

func fuseInputTarget(bundle string, t macos.FusionWebTarget) bool {
	if bundle == fuseOtty {
		return ottyTarget(t)
	}
	if fuseBrowser(bundle) {
		return t.Valid() && t.Editable() && t.Role != macos.FusionAddressBar
	}
	return t.ValidInput()
}

func fuseUsesNote(r store.FusionRule) bool {
	return r.Kind == fuseAnswer || r.Kind == fuseArea && r.Action == fuseReply
}

func (a *app) fuseActionGroup(id string) bool {
	return a.fuseSectionOK(id) && !a.sectionBlurred(id)
}

func (a *app) fuseCheckAction(r store.FusionRule) error {
	if !validFuseKey(r) {
		return fmt.Errorf("%s", trAs("请重新选择写入后的按键", "Reselect the key after writing"))
	}
	if fuseMouse(r.Action) {
		if !macos.FusionPointerAvailable() {
			return fmt.Errorf("%s", trAs("此 macOS 版本不支持定向点击，请更换动作", "This macOS version cannot target clicks. Choose another action."))
		}
		if !fuseCanPoint(r) || !macos.FusionWebTarget(r.Web).ValidPointer(fuseBrowser(r.Bundle)) {
			return fmt.Errorf("%s", trAs("请先选取点击位置", "Pick a click location first"))
		}
		return nil
	}
	if fuseNoFillText(r) || r.Change && (fuseReplaces(r.Action) || r.Action == fuseHighlight) {
		return fmt.Errorf("%s", trAs("请用关键词或正则匹配文字", "Choose a keyword or regular expression"))
	}
	if r.Change && (r.Kind != fuseArea || (r.Action == fuseCopy || r.Action == fuseSave) && strings.TrimSpace(r.Param) == "") {
		return fmt.Errorf("%s", trAs("画面变化没有匹配行，请填写固定内容", "Enter text for a visual change"))
	}
	if fuseWebAction(r.Action) {
		return fuseCheckWeb(r)
	}
	if r.Action == "" {
		return nil
	}
	if r.Kind == fuseTerm || r.Kind == fuseArea {
		switch r.Action {
		case fuseHighlight:
			if r.Kind == fuseArea {
				return nil
			}
		case fuseWrite, fuseReplaceWrite, fuseFillMatch, fuseFillLine, fuseFillClip:
			if r.Bundle == fuseOtty && !ottyTarget(macos.FusionWebTarget(r.Web)) {
				return fmt.Errorf("%s", trAs("请先绑定 Otty 窗格", "Bind an Otty pane first"))
			}
			if !fuseCanWrite(r) || !fuseInputTarget(r.Bundle, macos.FusionWebTarget(r.Web)) {
				return fmt.Errorf("%s", trAs("请先选取要写入的输入框", "Select a text field first"))
			}
			return nil
		case fuseReveal, fuseCopy, fuseReplace:
			return nil
		case fuseSave:
			if !a.fuseActionGroup(r.Section) {
				return fmt.Errorf("%s", trAs("请选择可用的笔记分组", "Choose an available note group"))
			}
			return nil
		case fuseReply, fuseText:
			if r.Kind == fuseArea && isFuseAI(r.Bundle) {
				return nil
			}
		}
	}
	return fmt.Errorf("%s", trAs("此窗口不支持该动作，请重新选择", "Choose an action supported by this window"))
}

// 同一次读窗或终端回调按侧栏顺序执行，首条复制成功后不再覆盖剪贴板。
type fuseActionBatch struct {
	copied bool
	locate func(string) macos.Rect
}

// 读屏和终端兼容模式与 Herdr 实时流一样，每次只处理最后一条，计数保留全部命中。
func (a *app) fuseMatchBatch(r *fuseRunState, lines []string, batch *fuseActionBatch) bool {
	if r.re == nil {
		return false
	}
	var last string
	n := 0
	for _, line := range lines {
		if q := r.flow; q != nil && q.echo != "" && q.steps[q.index] == r && !q.stopped.Load() {
			if ottyEcho(line, q.echo) {
				continue
			}
		}
		if fuseHasMatch(r.re, line) {
			last = line
			n++
		}
	}
	if n == 0 {
		return false
	}
	a.fuseHit(r, last, n, batch)
	return true
}

func (a *app) fuseHit(r *fuseRunState, line string, hits int, batch *fuseActionBatch) {
	if q := r.flow; q != nil {
		if q.stopped.Load() || q.busy || r.waitingResult() || r.pending != nil && r.needsConfirmation() || q.steps[q.index] != r || q.last == batch || a.flowExpired(q) {
			return
		}
		q.last = batch
		defer func() {
			if r.pending != nil && r.needsConfirmation() && !q.stopped.Load() {
				q.until = time.Time{}
				return
			}
			if !q.busy && !r.waitingResult() && !q.stopped.Load() && q.steps[q.index] == r {
				a.fuseStepDone(r)
			}
		}()
	}
	if a.fuse != nil {
		a.fuse.tools.recordStart(r)
		if r.flow == nil {
			defer func() {
				r.recordEnd()
				if r.pending != nil {
					a.fuseReport(r, false)
				}
			}()
		}
	}
	label := trAs("区域匹配", "Area matched")
	if r.rule.TerminalEvent != "" {
		label = fuseCondition(r.rule)
	}
	if r.rule.Change {
		label = trAs("画面已变化", "Area changed")
	}
	if r.rule.Kind == fuseTerm {
		label = tr("终端新内容")
	}
	r.suggest(label, line, nil)
	p := r.pending
	p.hits += hits - 1
	if r.rule.Action == "" {
		a.fuseHitHUD(r, trAs("监听命中", "Match"))
		if !r.rule.Bark {
			return
		}
	}
	f := a.fuse
	if f == nil || f.tools.runs[r.rule.ID] != r || f.parked || f.shot || r.source.away || r.source.Bundle != r.rule.Bundle ||
		slices.Contains(a.store.Settings().ExcludedApps, r.source.Bundle) {
		r.pending = nil
		return
	}
	if r.rule.Bark && !r.rule.BarkOptions.Results {
		a.fusePushBark(r, r.rule.BarkText, hits)
	}
	if err := a.fuseCheckAction(r.rule); err != nil {
		p.result, p.failed = err.Error(), true
		return
	}
	value := line
	if fuseTakesText(r.rule.Action) || fuseFill(r.rule.Action) {
		var problem string
		value, problem = a.fuseRenderForHit(r.rule, r.re, line, p)
		if problem != "" {
			p.result, p.failed = problem, true
			return
		}
	}
	if fuseNeedsTarget(r.rule.Action) {
		a.fuseRunWeb(r, value)
		return
	}
	switch r.rule.Action {
	case fuseHighlight:
		if batch.locate != nil {
			p.word = batch.locate(line)
		}
		if p.word.W == 0 {
			p.failed, p.result = true, trAs("文字位置不可用，未高亮", "Text position unavailable. Not highlighted.")
		} else if r.ocr {
			p.result = trAs("已高亮命中行", "Highlighted matching line")
		} else {
			p.result = trAs("已高亮匹配文字", "Highlighted match")
		}
	case fuseReveal, fuseReply, fuseText:
		if r.rule.Action == fuseText {
			p.text, p.skip = []string{value}, []bool{false}
			p.reason = trAs("待确认填入", "Review reply")
		}
		if r.rule.Action == fuseReply {
			lines, ok := a.fuseAllowed(r.rule)
			if !ok {
				p.result, p.failed = tr("原文已更改，需重新选择笔记行。"), true
				return
			}
			p.text, p.skip = lines, make([]bool, len(lines))
			p.reason = trAs("待确认填入", "Review reply")
		}
		if f.tools.edit != nil || f.tools.creating || f.tools.picking != nil || f.overview != nil || f.busy() && !f.tools.visible || a.deliverBusy || a.fuseHoldPanel() {
			p.failed = r.flow != nil
			p.result = trAs("已保留提醒，未打断当前操作", "Alert kept without interrupting your work")
			return
		}
		a.fuseToolsOpen(false)
		p.result = trAs("已展开融合工具", "Fusion tools opened")
	case fuseCopy, fuseReplace, fuseSave:
		safe, issue := a.fuseDraftText(value)
		if issue != "" {
			p.result, p.failed = issue, true
			return
		}
		if r.rule.Action != fuseSave {
			if batch.copied {
				p.result = trAs("前一条已复制，这条没覆盖", "An earlier rule already copied. Clipboard unchanged.")
				p.yielded, p.failed = r.flow == nil, r.flow != nil // 流程的下一步可能要用剪贴板：没复制成就停
				if p.yielded {
					p.outcome = trAs("没覆盖", "Not copied")
				}
				return
			}
			if a.deliverBusy || !core.TryWriteOwn(a.sys, []macos.Item{{macos.TypeString: []byte(safe)}}) {
				p.result, p.failed = trAs("未能复制，请检查剪贴板", "Clipboard unavailable. Copy failed."), true
				return
			}
			batch.copied = true
			p.outcome = trAs("已复制", "Copied")
			p.result = trAs("已复制到剪贴板", "Copied to clipboard")
			if r.rule.Action == fuseReplace {
				p.result = trAs("已替换并复制整行", "Replaced and copied the line")
			}
		} else {
			_, dup, err := a.store.Add(store.Note{Kind: "text", Section: r.rule.Section, Text: safe, SourceApp: r.source.App, BundleID: r.source.Bundle})
			if err != nil {
				p.result, p.failed = trAs("未能保存笔记", "Could not save note"), true
				return
			}
			if dup {
				p.duplicate = true
				p.outcome = trAs("笔记已存在", "Already saved")
				p.result = trAs("笔记已存在，未重复添加", "Already saved · No duplicate")
			} else {
				p.outcome = trAs("已保存", "Saved")
				p.result = trAs("已存入 ", "Saved to ") + a.sectionName(r.rule.Section)
			}
		}
		if safe != value {
			p.result += trAs(" · 已化名", " · Aliases applied")
		}
	}
}

// 只提醒、不执行动作、不推 Bark 的命中：启用时已在画面上（initial），或换读法后才读到。动作只对同一读法下新出现的内容执行。
func (a *app) fuseNotedHit(r *fuseRunState, lines []string, initial bool) {
	var last string
	n := 0
	for _, line := range lines {
		if fuseHasMatch(r.re, line) {
			last = line
			n++
		}
	}
	if n == 0 {
		return
	}
	why, title := trAs("换读取方式后读到", "Found after read method changed"), trAs("监听命中", "Match")
	if initial {
		why, title = trAs("启用时已在画面上", "Already on screen when enabled"), trAs("已在画面上", "On screen")
	}
	r.suggest(why, last, nil)
	p := r.pending
	p.noted, p.hits, p.result = true, n, why
	if initial {
		r.noteDecision(decisionInitial)
	} else {
		r.noteDecision(decisionMethod)
	}
	p.outcome = trAs("只提醒", "Alert only")
	switch r.rule.Action {
	case fuseCopy, fuseReplace:
		p.outcome = trAs("只提醒 · 未复制", "Alert only · Not copied")
		p.result = why + trAs("，未复制", " · Not copied")
	case fuseSave:
		p.outcome = trAs("只提醒 · 未保存", "Alert only · Not saved")
		p.result = why + trAs("，未保存", " · Not saved")
	case fuseReply, fuseText, fuseWrite, fuseReplaceWrite, fuseFillMatch, fuseFillLine, fuseFillClip, fuseWebSend:
		p.outcome = trAs("只提醒 · 未填入", "Alert only · Not filled")
		p.result = why + trAs("，未填入", " · Not filled")
	case "":
	default:
		p.result = why + trAs("，未执行动作", " · No action run")
	}
	a.fuseHitHUD(r, title)
}

const fuseHitHUDGap = 10 * time.Second

// 「仅提醒」和只提醒的命中只在右栏列出，右栏收着时弹气泡，否则只剩侧脊角标。同一条规则 10 秒内只弹一次。
func (a *app) fuseHitHUD(r *fuseRunState, title string) {
	f, p := a.fuse, r.pending
	if f == nil || p == nil || r.flow != nil || f.tools.runs[r.rule.ID] != r || f.parked || f.shot ||
		f.open && f.tools.visible || fuseNow().Sub(r.hudAt) < fuseHitHUDGap {
		return
	}
	r.hudAt = fuseNow()
	if p.hits > 1 {
		title += " ×" + itoa(p.hits)
	}
	detail := p.excerpt
	if detail == "" { // 画面变化、终端状态没有命中文字
		detail = p.reason
	}
	a.showHUD("info", title+" · "+clipRunes(detail, 48))
	a.hudOfferAction(trAs("查看", "View"), "eye", func() {
		if a.fuse == f {
			a.fuseToolsOpen(false)
		}
	})
}

// fuseReport：一次命中有了结果（手动暂停、切窗停掉的不走这里）。失败时弹气泡，再按规则推送手机。
func (a *app) fuseReport(r *fuseRunState, timeout bool) {
	if r.pending != nil && r.pending.failed {
		a.fuseFailHUD(r, timeout)
	}
	a.fuseBarkResult(r, timeout)
}

func (a *app) fuseFailHUD(r *fuseRunState, timeout bool) {
	f, p := a.fuse, r.pending
	via := "辅助功能"
	if r.ocr {
		via = "截图识别"
	}
	diag.Push("融合规则: 失败 规则=%s 应用=%s 动作=%s 超时=%v 读取=%s 原因=%s", r.rule.ID, r.rule.Bundle, r.rule.Action, timeout, via, p.result) // 原因都是固定句子，不含命中文字
	if f.tools.runs[r.rule.ID] != r || f.shot || f.open && f.tools.visible || !r.hudAt.IsZero() && fuseNow().Sub(r.hudAt) < fuseHitHUDGap {
		return
	}
	r.hudAt = fuseNow()
	said := fuseFailTitle(r.rule.Action)
	if timeout {
		said = trAs("流程停了", "Flow stopped")
	}
	if why := fuseFailWhy(p.result); why != "" {
		said += " · " + why
	}
	a.showHUD("warn", said)
	a.hudOfferAction(trAs("查看", "View"), "eye", func() {
		if a.fuse == f {
			a.fuseToolsOpen(false)
		}
	})
}

func fuseFailTitle(action string) string {
	switch {
	case action == fuseCopy || action == fuseReplace:
		return trAs("没复制成", "Not copied")
	case action == fuseSave:
		return trAs("没存成笔记", "Note not saved")
	case action == fuseHighlight:
		return trAs("没高亮", "Not highlighted")
	case fuseMouse(action) || action == fuseWebClick:
		return trAs("没点击", "Not clicked")
	case action == fuseWebSend:
		return trAs("没发出去", "Not sent")
	case action == fuseWebEnter:
		return trAs("没按回车", "Return not pressed")
	case fuseWrites(action) || action == fuseReply || action == fuseText:
		return trAs("没填进去", "Not filled")
	}
	return trAs("动作没执行", "Action not run")
}

// fuseFailWhy：去掉「未能复制」「已停止」这种和气泡标题重复的半句，只留原因。
func fuseFailWhy(result string) string {
	if langEN.Load() {
		return result
	}
	parts := strings.Split(strings.TrimSuffix(result, "。"), "，")
	parts = slices.DeleteFunc(parts, func(s string) bool {
		return s == "已停止" || strings.HasPrefix(s, "未") && !strings.HasPrefix(s, "未找到")
	})
	return strings.Join(parts, "，")
}

func fuseTakesText(action string) bool {
	return fuseReplaces(action) || action == fuseWrite || action == fuseCopy || action == fuseSave || action == fuseText || action == fuseWebSend
}

const fuseTextLimit = 65536
const fuseNoteToken = "{{note}}"

func fuseVariableNoteOK(n store.Note) bool {
	return !n.Blur && n.Kind != "image" && n.Kind != "secret" && n.Section != store.SectionClipboard && strings.TrimSpace(n.Text) != ""
}

// 只加载当前模板实际引用的正文。逐篇摘要保留笔记边界，任一篇变动都要重新确认。
func (a *app) fuseNoteValues(r store.FusionRule, markers [][]int) (map[string]string, [32]byte, string) {
	var values map[string]string
	var digest [32]byte
	for _, loc := range markers {
		key := r.Param[loc[0]:loc[1]]
		if key[0] != '{' || values[key] != "" {
			continue
		}
		id := fuseReferenceID(key, r.Note, r.NoteIDs)
		n, ok := a.fuseNoteByID(id)
		if !ok || r.Digest != "" || len(r.Rows) != 0 || !fuseTakesText(r.Action) {
			return nil, digest, trAs("引用的笔记不可用，请重新选择", "Note unavailable. Choose another note.")
		}
		if r.Action == fuseWebSend && r.Web.Role == macos.FusionAddressBar {
			return nil, digest, trAs("地址栏只能使用固定网址，请移除笔记引用", "Remove the note and enter a fixed URL")
		}
		if ottyWrite(r) {
			if r.AfterKey != "" {
				return nil, digest, trAs("终端引用笔记时，请选择「不按键」", "Choose None for terminal input with notes")
			}
			if strings.IndexFunc(n.Text, ottyControl) >= 0 {
				return nil, digest, trAs("终端文本包含换行或控制字符，未写入", "Terminal line breaks and control characters blocked")
			}
		}
		if values == nil {
			values = make(map[string]string)
		}
		values[key] = n.Text
		if r.Action == fuseText {
			sum := sha256.Sum256([]byte(n.Text))
			digest = sha256.Sum256(append(digest[:], sum[:]...))
		}
	}
	return values, digest, ""
}

func (a *app) fuseNoteByID(id string) (store.Note, bool) {
	if id == "" {
		return store.Note{}, false
	}
	n, ok := a.store.Note(id)
	return n, ok && fuseVariableNoteOK(n) && a.fuseActionGroup(n.Section)
}

// 模板取第一处匹配。替换逐处展开同一套 \0 至 \9，保留未命中的原文。
// line 为空时只校验模板，试跑和实际动作都走这里。
func (a *app) fuseRenderParam(r store.FusionRule, re *regexp.Regexp, line string) (string, string) {
	return a.fuseRenderForHit(r, re, line, nil)
}

func (a *app) fuseRenderForHit(r store.FusionRule, re *regexp.Regexp, line string, pending *fuseSuggestion) (string, string) {
	if fuseFill(r.Action) {
		if r.Action == fuseFillClip {
			return "", ""
		}
		if r.Action == fuseFillMatch {
			if re == nil {
				return "", tr("样例未命中")
			}
			line = re.FindString(line)
			if line == "" {
				return "", tr("样例未命中")
			}
		}
		return line, ""
	}
	replace := fuseReplaces(r.Action)
	tooLong := trAs("提取内容过长", "Captured text too long")
	if len(r.Param) > fuseTextLimit {
		return "", tooLong
	}
	markers := fuseTemplateMarker.FindAllStringIndex(r.Param, -1)
	notes, digest, problem := a.fuseNoteValues(r, markers)
	if problem != "" {
		return "", problem
	}
	if pending != nil && r.Action == fuseText {
		pending.noteHash = digest
	}
	if ottyWrite(r) {
		if strings.IndexFunc(r.Param, ottyControl) >= 0 || strings.IndexFunc(line, ottyControl) >= 0 {
			return "", trAs("终端文本包含换行或控制字符，未写入", "Terminal line breaks and control characters blocked")
		}
		// 自动按键不能把不受信任的屏幕输出拼成可执行的命令。
		if r.AfterKey != "" && (replace || ottyCapture.MatchString(strings.ReplaceAll(r.Param, `\\`, ""))) {
			return "", trAs("终端自动按键仅支持「写入」固定文本，请移除捕获变量", "Use fixed text in Write for terminal keys. Remove captures.")
		}
	}
	if strings.TrimSpace(r.Param) == "" {
		if replace {
			return "", trAs("请填写替换内容", "Enter replacement text")
		}
		if r.Action == fuseWrite {
			return "", trAs("请填写要写入的文本", "Enter text to insert")
		}
		if r.Action == fuseText || r.Action == fuseWebSend {
			return "", trAs("请填写要准备的文本", "Enter text to prepare")
		}
		return line, ""
	}
	matches := [][]int{nil}
	if line != "" && re != nil {
		count := 1
		if replace {
			if len(line) > fuseTextLimit {
				return "", tooLong
			}
			count = -1
		}
		matches = re.FindAllStringSubmatchIndex(line, count)
		if len(matches) == 0 {
			return "", tr("样例未命中")
		}
	}
	var b strings.Builder
	end := 0
	for _, group := range matches {
		if replace && group != nil {
			if group[0] == group[1] {
				continue
			}
			b.WriteString(line[end:group[0]])
			end = group[1]
		}
		if problem := fuseExpand(&b, r.Param, markers, notes, re, line, group); problem != "" {
			return "", problem
		}
		if b.Len() > fuseTextLimit {
			return "", tooLong
		}
	}
	if replace {
		b.WriteString(line[end:])
		if b.Len() > fuseTextLimit {
			return "", tooLong
		}
	}
	return b.String(), ""
}

// 只解析模板。正文和匹配结果中的反斜杠、占位符都按字面插入。
func fuseExpand(b *strings.Builder, param string, markers [][]int, notes map[string]string, re *regexp.Regexp, line string, group []int) string {
	pos := 0
	for _, loc := range markers {
		b.WriteString(param[pos:loc[0]])
		pos = loc[1]
		key := param[loc[0]:pos]
		if key[0] == '{' {
			note := notes[key]
			if b.Len()+len(note) > fuseTextLimit {
				return trAs("提取内容过长", "Captured text too long")
			}
			b.WriteString(note)
			continue
		}
		next := key[1]
		if next == '\\' {
			b.WriteByte('\\')
			continue
		}
		n := int(next - '0')
		if re == nil || n > re.NumSubexp() {
			return trAs("请检查正则捕获组 ", "Check capture group ") + "\\" + string(next)
		}
		if group == nil {
			continue
		}
		start, end := group[2*n], group[2*n+1]
		if start < 0 || start == end {
			return trAs("未提取到内容，已跳过", "No captured text. Skipped.")
		}
		if b.Len()+end-start > fuseTextLimit {
			return trAs("提取内容过长", "Captured text too long")
		}
		b.WriteString(line[start:end])
	}
	b.WriteString(param[pos:])
	return ""
}
