package main

import (
	"fmt"
	"slices"
	"strings"
	"unicode/utf8"

	"github.com/egoist/mygo/ui"

	"github.com/toskr/native/internal/macos"
	"github.com/toskr/native/internal/store"
)

// 从「最近发送」再准备一次：记录里没有正文，按来源（卡片、选中片段、任务、消息）、模板和输出格式从现在的原件重新拼，
// 一律进预检。截图识别的文字没有存过，只能重新识别。

// sentHow：这次发送的来源、模板和格式，发完记进发送记录。
// format 只记本次另选的，跟着发送方案走的不记：换了目标就该用新方案的格式。
func (a *app) sentHow(notes []store.Note, format, tmpl string, pf *preflightState) store.DeliveryHow {
	h := store.DeliveryHow{Format: format}
	if pf != nil && pf.fillFor != "" { // tmpl 是变量填好之后的
		tmpl = pf.fillFor
	}
	if tmpl != "" {
		for _, sn := range slices.Concat(a.store.Settings().PromptSnippets, store.BuiltinSnippets()) {
			if sn.Text == tmpl {
				h.Template = sn.ID
				break
			}
		}
	}
	if len(notes) == 0 {
		return h
	}
	n := notes[0]
	if n.Frag != [2]int{} {
		h.Kind, h.From, h.To = "fragment", max(n.Frag[0], 0), max(n.Frag[1], 0)
		return h
	}
	if h.Kind = a.sentLookup().kindOf(n.ID); n.FromShot {
		h.Kind = "ocr"
	}
	return h
}

func (a *app) snippetByID(id string) (store.PromptSnippet, bool) {
	all := slices.Concat(a.store.Settings().PromptSnippets, store.BuiltinSnippets())
	i := slices.IndexFunc(all, func(x store.PromptSnippet) bool { return x.ID == id })
	if i < 0 {
		return store.PromptSnippet{}, false
	}
	return all[i], true
}

// fragNote：只发选中文字的发送副本（图片附件不随行），仍以原卡为来源。
func fragNote(n store.Note, frag string, at [2]int) store.Note {
	return store.Note{ID: n.ID, Section: n.Section, SourceApp: n.SourceApp, BundleID: n.BundleID, Text: frag, Frag: at}
}

// fragRange：选中的文字在原卡正文里的起止（字）；对不上是 {-1,-1}。
func (a *app) fragRange(n store.Note, frag string) [2]int {
	if i := strings.Index(n.Text, frag); i >= 0 {
		from := utf8.RuneCountInString(n.Text[:i])
		return [2]int{from, from + utf8.RuneCountInString(frag)}
	}
	if !a.detail.edit { // 排版后的文字少了标记，按段落记录换回原文
		if r := mapMDSelection(n.Text, a.detail.readSel, a.detail.mdSegs); r[0] >= 0 && r[1] > r[0] {
			return r
		}
	}
	return [2]int{-1, -1}
}

// sentFinder：按记录里的编号找原件；一帧建一次。
type sentFinder struct {
	a       *app
	tasks   map[string]store.Task
	msgs    map[string]store.Message
	secrets map[string]bool
}

func (a *app) sentLookup() sentFinder {
	f := sentFinder{a, map[string]store.Task{}, map[string]store.Message{}, map[string]bool{}}
	for _, t := range a.store.Tasks() {
		f.tasks[t.ID] = t
	}
	for _, m := range a.store.Messages() {
		f.msgs[m.ID] = m
	}
	for _, s := range a.store.Secrets() {
		f.secrets[s.ID] = true
	}
	return f
}

// kindOf：编号对应哪种来源；找不到的按卡片算。
func (f sentFinder) kindOf(id string) string {
	switch _, msg := f.msgs[id]; {
	case strings.HasPrefix(id, "task:"):
		return "task"
	case msg:
		return "message"
	case f.secrets[id]:
		return "secret"
	}
	return ""
}

func sentKindLabel(kind string) string {
	switch kind {
	case "fragment":
		return trAs("选中的一段", "Selection")
	case "task":
		return trAs("任务", "Task")
	case "message":
		return trAs("消息", "Message")
	case "secret":
		return trAs("秘文", "Secret message")
	case "ocr":
		return trAs("截图识别的文字", "Text from a screenshot")
	}
	return ""
}

// sentSource：一条发送记录现在能找到的原件。
type sentSource struct {
	kind    string
	summary string
	text    string       // 搜索用：原件现在的文字
	notes   []store.Note // 重新准备要发的；空 = 做不了
	whole   bool         // 片段对不上，改成整张
	edited  bool         // 原卡在发送之后改过
	open    func()
}

func (f sentFinder) source(d store.Delivery) sentSource {
	a, s := f.a, sentSource{kind: d.Kind}
	if len(d.SourceIDs) == 0 || d.Kind == "" && d.SourceIDs[0] == "" { // 没存成卡的内容
		s.summary = tr("无正文内容")
		return s
	}
	id := d.SourceIDs[0]
	if s.kind == "" { // 更早的记录没有存类型
		s.kind = f.kindOf(id)
	}
	gone := tr("原内容已删除")
	switch s.kind {
	case "ocr", "secret": // 识别的文字没存过；秘文在秘文页再发
		s.summary = sentKindLabel(s.kind)
	case "task":
		t, ok := f.tasks[strings.TrimPrefix(id, "task:")]
		if !ok {
			s.summary = gone
			return s
		}
		s.notes, s.text = []store.Note{taskAsNote(t)}, t.Text+"\n"+t.Note
		s.summary = sentKindLabel(s.kind) + " · " + preview(t.Text, 60)
		s.open = func() {
			a.drawerOpen = false
			a.focusTask(t.ID)
		}
	case "message":
		m, ok := f.msgs[id]
		n, sendable := messageNote(m)
		if !ok || !sendable {
			s.summary = gone
			return s
		}
		s.notes, s.text = []store.Note{n}, m.Text
		s.summary = sentKindLabel(s.kind) + " · " + cmpOr(preview(m.Text, 60), tr("图片"))
		s.open = func() { a.openMessageDetail(m) }
	default:
		for _, id := range d.SourceIDs {
			if n, ok := a.store.Note(id); ok {
				s.notes = append(s.notes, n)
				s.text += n.Title + "\n" + n.Text + "\n"
				s.edited = s.edited || n.UpdatedAt.After(d.At)
			}
		}
		if len(s.notes) == 0 {
			s.summary = gone
			return s
		}
		cards := s.notes
		s.open = func() { a.openBatchDetail(cards, len(d.SourceIDs)) } // 多张来源：只读合并预览（同 Tauri openNoteBatchDetail）
		if s.kind == "fragment" {
			n := cards[0]
			r := []rune(n.Text)
			if s.whole = s.edited || d.To <= d.From || d.To > len(r); !s.whole {
				s.notes = []store.Note{fragNote(n, string(r[d.From:d.To]), [2]int{d.From, d.To})}
			}
		}
		s.summary = "“" + preview(s.notes[0].Text, 60) + "”"
		if s.kind == "fragment" {
			s.summary = sentKindLabel(s.kind) + " · " + s.summary
		}
		if len(cards) < len(d.SourceIDs) {
			s.summary += " · " + tr("部分原内容已删除")
		}
	}
	return s
}

// matches：应用名或原件现在的文字里有 q（记录本身不存正文）。
func (f sentFinder) matches(d store.Delivery, q string) bool {
	return strings.Contains(strings.ToLower(d.TargetName), q) || strings.Contains(strings.ToLower(f.source(d).text), q)
}

// resendDelivery：按记录重新准备，一律进预检确认，不直接粘贴（同 Tauri）。目标是现在的目标，和上次不同时预检里写明。
func (a *app) resendDelivery(d store.Delivery, src sentSource, retry bool) {
	say, tmpl := tr("已重新准备，确认后再发送"), ""
	if src.whole {
		say = trAs("选中的那段对不上了，改成发整张", "The selection no longer matches. Using the whole card")
	}
	if d.Template != "" {
		if sn, ok := a.snippetByID(d.Template); ok {
			tmpl = sn.Text
		} else {
			say = trAs("上次用的模板已删除，这次不套模板", "The template was deleted. Sending without it")
		}
	}
	a.drawerOpen = false
	a.showHUD("info", say)
	a.outRetry = retry // 统计里的「重试次数」（同 Tauri retry-prepared）
	a.forceCheck, a.sendMode = true, d.Format
	a.sendT(src.notes, tmpl)
	a.outRetry, a.forceCheck = false, false
	if len(a.pending) == 0 { // 没有目标等，没进预检
		a.sendMode = ""
		return
	}
	a.pf.last = macos.FrontApp{Name: d.TargetName, BundleID: d.TargetBundle}
}

// pfLastTarget：重新准备时目标和上次不同，写明两个应用，并给「换回」。
func (a *app) pfLastTarget(c *ui.Context, k tokens) {
	last := a.pf.last
	if last.BundleID == "" || last.BundleID == a.target.BundleID {
		return
	}
	name := cmpOr(last.Name, last.BundleID)
	ui.Row(c).Gap(4).AlignItems(ui.Center).Key("pf-last").Children(func() {
		licon(c, "info", 12, k.amberText)
		text(c, fmt.Sprintf(trAs("上次发往 %s，这次是 %s", "Last sent to %s, now %s"), name, a.target.Name), 11, 16, 400, k.fg).Wrap().Grow(1).Basis(0)
		if a.fuse == nil && linkButton(c, k, "pf-last-back", fmt.Sprintf(trAs("换回 %s", "Use %s"), name)) {
			a.pfBackToLast()
		}
	})
}

func (a *app) pfBackToLast() {
	last := a.pf.last
	apps := runningTargets()
	i := slices.IndexFunc(apps, func(x macos.AppInfo) bool { return x.BundleID == last.BundleID })
	if i < 0 {
		a.showHUD("warn", fmt.Sprintf(trAs("%s 没在运行，打开后再换回", "%s isn't running. Open it first"), cmpOr(last.Name, last.BundleID)))
		return
	}
	a.pickTarget(apps[i])
	a.freezeDraftTarget()
	a.pfReapply() // 换了应用，发送方案可能跟着变
}
