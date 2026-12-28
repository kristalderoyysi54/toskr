package main

import (
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"time"

	"github.com/egoist/mygo"
	"github.com/egoist/mygo/ui"

	"github.com/toskr/native/internal/diag"
	"github.com/toskr/native/internal/macos"
	"github.com/toskr/native/internal/store"
)

// 悬停左栏图标，看它最后说了什么（设置 › 融合 › 应用状态，默认关）。
//
// 悬停够久才在后台读一次本机的会话记录（internal/macos/agent_words.go），只在卡片显示期间留在内存；日志只写来源和耗时。
// 宁可不出也不张冠李戴：会话要能确定属于这个窗口；同一应用开着几个窗口时分不清是哪个说的，照旧列窗口。
// 正在看的窗口不出：内容就在眼前，而且点图标切过去之后指针还停在图标上，卡片会盖住刚切到的窗口。

// fuseWordsFrom：一个窗口的话从哪读。
type fuseWordsFrom struct {
	agent string    // claude / codex / antigravity
	sids  []string  // 候选会话号；空 = 这个应用桌面端最近的会话
	state fuseState // 这些会话的状态（窗口的状态还算上后台命令，不能拿来算这一轮的时长）
	many  bool      // 这个窗口里不止一个会话：卡片上写出是哪个目录的
}

type fuseWords struct {
	head, tail string // 开头几行；放不下时另取最后几行（结论多在开头，问题和选项多在末尾）
	at         time.Time
	took       string // 「用时 8 分钟」「已运行 8 分钟」；空 = 不知道
	dir        string
}

// fuseReadWords：测试替换。
var fuseReadWords = func(from fuseWordsFrom) (macos.AgentWords, bool) {
	switch from.agent {
	case "claude":
		return macos.ClaudeWords(agentHome(), from.sids)
	case "codex":
		return macos.CodexWords(filepath.Join(agentHome(), ".codex"), from.sids)
	}
	return macos.AntigravityWords(antigravityConversations())
}

// wordsFrom：这个窗口的话该读哪些会话。先看钩子报上来的（状态最要紧的那几个），再看没有窗口号的 Codex / Antigravity 桌面任务。
func (f *fusion) wordsFrom(slot *fuseSlot) (from fuseWordsFrom, ok bool) {
	if slot.own != nil || slot == f.cur || f.split != nil && f.split.has(slot) {
		return from, false
	}
	alone := !slices.ContainsFunc(f.slots, func(o *fuseSlot) bool { return o != slot && o.PID == slot.PID })
	count := 0
	var newest time.Time
	for key, s := range f.agents.sess {
		agent, sid, _ := strings.Cut(key, ":")
		if (agent != "claude" && agent != "codex") || strings.HasPrefix(sid, "#") || f.agents.owner[s.pid] != slot.PID {
			continue
		}
		// 看过之后会话不再绑着窗口：同进程只有这一个窗口时仍然算它的
		if s.window != slot.ID && (s.window != 0 || s.bound || !alone) {
			continue
		}
		count++
		st := s.state
		if s.stale && st == fuseRun {
			st = fuseStale
		}
		switch by := fuseRank(st) - fuseRank(from.state); {
		case !ok || by > 0 || by == 0 && agent != from.agent && s.at.After(newest):
			from = fuseWordsFrom{agent: agent, sids: []string{sid}, state: st}
			ok, newest = true, s.at
		case by == 0 && agent == from.agent:
			from.sids = append(from.sids, sid)
			if s.at.After(newest) {
				newest = s.at
			}
		}
	}
	from.many = count > 1
	if ok {
		// 在跑、做完的是窗口里的项目，不是这些会话：读出来的话和标着的状态对不上，不出
		need := fuseQuiet
		if slot.claudeBusy {
			need = fuseRun
		} else if slot.claudeDone {
			need = fuseDone
		}
		return from, fuseRank(from.state) >= fuseRank(need)
	}
	running := false
	switch slot {
	case f.codexSlot.Load():
		from.agent, running = "codex", f.codexRun
	case f.agSlot.Load():
		from.agent, running = "antigravity", f.agRun
	default:
		return from, false
	}
	if running {
		from.state = fuseRun
	}
	return from, true
}

// fuseLoadWords：读一次并整理成卡片上的样子。后台调。
func fuseLoadWords(from fuseWordsFrom, now time.Time) *fuseWords {
	start := time.Now()
	said, ok := fuseReadWords(from)
	diag.Push("融合: 悬停读最后的回答（%s，%d 个会话），读到=%t，%dms", from.agent, len(from.sids), ok, time.Since(start).Milliseconds())
	if !ok {
		return nil
	}
	w := &fuseWords{at: said.At}
	if w.head, w.tail = fuseWordsSplit(said.Text); w.head == "" {
		return nil
	}
	if from.many && said.Dir != "" {
		w.dir = filepath.Base(said.Dir)
	}
	switch {
	case said.Began.IsZero():
	case from.state == fuseRun:
		w.took = trAs("已运行 ", "Running ") + fuseTook(now.Sub(said.Began))
	case (from.state == fuseDone || from.state == fuseQuiet) && said.At.After(said.Began):
		w.took = trAs("用时 ", "Took ") + fuseTook(said.At.Sub(said.Began))
	}
	return w
}

func fuseTook(d time.Duration) string {
	if d < time.Minute {
		return trn("%d 秒", max(1, int(d.Seconds())))
	}
	return minutesLabel(int(d.Minutes()))
}

const (
	fuseWordsRow  = 21 // 卡片一行大约放得下几个汉字（西文算半个），只用来决定取哪几行，画的时候还有行数上限
	fuseWordsRows = 3  // 开头、末尾各最多几行
)

var (
	wordsFence = regexp.MustCompile("(?ms)^[ \t]*```.*?^[ \t]*```[ \t]*$")
	wordsHead  = regexp.MustCompile(`(?m)^#{1,6}[ \t]+`)
	wordsLink  = regexp.MustCompile(`!?\[([^\]\n]*)\]\([^)\n]*\)`)
)

func fuseWordsWidth(s string) (w int) { // 半个汉字为 1
	for _, r := range s {
		if w++; r >= 0x2e80 {
			w++
		}
	}
	return w
}

func fuseWordsNeed(s string) int {
	return max(1, (fuseWordsWidth(s)+2*fuseWordsRow-1)/(2*fuseWordsRow))
}

// fuseWordsSplit：回答整理成几行纯文字。放得下就全放在 head；放不下时 head 是开头几行、tail 是最后几行。
func fuseWordsSplit(md string) (head, tail string) {
	md = strings.ReplaceAll(md, "\r\n", "\n")
	if s := wordsFence.ReplaceAllString(md, ""); strings.TrimSpace(s) != "" { // 代码块占地方又看不出结论；整段都是代码时才留
		md = s
	}
	md = wordsHead.ReplaceAllString(wordsLink.ReplaceAllString(md, "$1"), "$0\x00") // 记住哪几行是小标题
	var lines []string
	var titles []bool
	need := 0
	for l := range strings.SplitSeq(store.MarkdownToPlain(md), "\n") {
		l, title := strings.CutPrefix(l, "\x00")
		if l = strings.TrimSpace(strings.ReplaceAll(l, "\t", " · ")); l != "" {
			lines, titles = append(lines, l), append(titles, title)
			need += fuseWordsNeed(l)
		}
	}
	if len(lines) == 0 {
		return "", ""
	}
	if need <= 2*fuseWordsRows {
		return strings.Join(lines, "\n"), ""
	}
	i, used := 1, fuseWordsNeed(lines[0])
	for i < len(lines)-1 && used+fuseWordsNeed(lines[i]) <= fuseWordsRows {
		used += fuseWordsNeed(lines[i])
		i++
	}
	for i > 1 && titles[i-1] { // 开头几行不停在一个小标题上
		i--
	}
	j, used := len(lines), 0
	for j > i && used+fuseWordsNeed(lines[j-1]) <= fuseWordsRows {
		j--
		used += fuseWordsNeed(lines[j])
	}
	head, tail = strings.Join(lines[:i], "\n"), strings.Join(lines[j:], "\n")
	if tail == "" { // 最后一段自己就放不下：取它的末尾
		tail = fuseWordsEnd(lines[len(lines)-1])
	}
	return head, tail
}

// fuseWordsEnd：一长段的末尾几行，尽量从一句话的开头起。
func fuseWordsEnd(s string) string {
	r := []rune(s)
	from, w := len(r), 0
	for from > 0 && w < 2*fuseWordsRow*fuseWordsRows-4 {
		from--
		w += fuseWordsWidth(string(r[from]))
	}
	for i := from; i < len(r)-6; i++ {
		if strings.ContainsRune("。！？；", r[i]) || strings.ContainsRune(".!?;", r[i]) && r[i+1] == ' ' {
			return strings.TrimSpace(string(r[i+1:]))
		}
	}
	return "…" + string(r[from:])
}

func fuseWordsText(c *ui.Context, k tokens, w *fuseWords) {
	rows := fuseWordsRows
	if w.tail == "" {
		rows *= 2
	}
	ui.Column(c).FillWidth().Gap(3).Children(func() {
		text(c, w.head, 13, 20, 450, k.fg).Wrap().MaxLines(rows).FillWidth()
		if w.tail != "" {
			text(c, "⋯", 12, 12, 500, k.muted)
			text(c, w.tail, 13, 20, 450, k.fg).Wrap().MaxLines(fuseWordsRows).FillWidth()
		}
	})
}

// openWords：读到了，在图标旁打开卡片。高度要画出来才知道，先按估计登记鼠标区，下一帧换成实际的（fuseWordsCard）。
func (f *fusion) openWords(p *fusePreview, w *fuseWords) {
	p.words = w
	p.rect = mygo.Rectangle{X: fuseRailW + 5, Y: p.y - 30, Width: f.wordsWidth(), Height: 120}
	if p.y > f.frame.Height/2 { // 下半截的图标，卡片往上长，不会超出外框
		p.rect.Y = p.y + 30 - p.rect.Height
	}
	f.previewRegion()
}

func (f *fusion) wordsWidth() int { return min(316, fuseStage(f.frame.Width, f.frame.Height).Width-10) }

func (a *app) fuseWordsCard(c *ui.Context, k tokens, f *fusion, p *fusePreview) {
	s, w, st := p.slot, p.words, f.stateOf(p.slot)
	note := fuseAwayName(s.absence)
	if f.ungrouped(s) {
		note = trAs("不在当前组，右键图标加入", "Not in this set. Right-click to add")
	} else {
		note = joinDot(w.took, w.dir, note)
	}
	card := shade(ui.Column(c).Absolute().Left(fuseRailW+5).Width(float32(f.wordsWidth())).Padding(12, 14).Gap(9).
		Background(k.card).Radius(rr(13)).Border(1, k.floatBorder), k, shadePop).
		Key("fuse-words-" + itoa(int(s.ID))).Label(s.App + " · " + tr(fuseStateNames[st])).Transition(fuseFadeTr(c, ui.Motion{Opacity: 0, X: -8}))
	if p.y > f.frame.Height/2 {
		card.Bottom(float32(f.frame.Height - p.y - 30))
	} else {
		card.Top(float32(p.y - 30))
	}
	card.Children(func() {
		ui.Row(c).FillWidth().AlignItems(ui.Center).Gap(7).Children(func() {
			a.fuseRailFace(c, s, 20, fuseInkOn(k.card))
			text(c, s.App, 13, 18, 600, k.fg).SingleLine()
			fuseStatePill(c, k, st)
			ui.Box(c).Grow(1)
			text(c, ago(w.at, fuseNow()), 11, 15, 400, k.muted).SingleLine().Shrink(0)
		})
		fuseWordsText(c, k, w)
		ui.Row(c).FillWidth().AlignItems(ui.Center).Gap(10).Children(func() {
			if primaryButton(c, k, "fuse-words-go", trAs("切过去", "Switch")) {
				fuseAsync(func() { a.onMain(func() { a.fuseGoWords(f, p) }) })
			}
			text(c, note, 11, 15, 400, k.muted).SingleLine().Grow(1).Basis(0)
		})
	})
	if r := card.Bounds(); r.H > 0 {
		if at := (mygo.Rectangle{X: int(r.X), Y: int(r.Y), Width: int(r.W) + 1, Height: int(r.H) + 1}); at != p.rect {
			p.rect = at
			f.previewRegion()
		}
	}
}

func (a *app) fuseGoWords(f *fusion, p *fusePreview) {
	if a.fuse != f || f.preview != p {
		return
	}
	f.closePreview()
	a.fuseChooseSlot(slices.Index(f.slots, p.slot), false)
}

// fuseStatePill：状态胶囊。颜色只在圆点上，与左栏的标记同色；字用正文色，浅深两套都看得清。
func fuseStatePill(c *ui.Context, k tokens, st fuseState) {
	dot := k.muted
	switch st {
	case fuseRun:
		dot = stok(c).primary
	case fuseAsk, fuseNews:
		dot = fuseNewsColor(k.card, fuseInkOn(k.card))
	case fuseDone:
		dot = fuseDoneColor(k.card, fuseInkOn(k.card))
	case fuseFail:
		dot = fuseFailColor(k.card, fuseInkOn(k.card))
	}
	ui.Row(c).Height(18).Padding(0, 7).Gap(5).Radius(9).Background(k.track).AlignItems(ui.Center).Shrink(0).Children(func() {
		ui.Box(c).Size(6, 6).Radius(3).Background(dot)
		text(c, tr(fuseStateNames[st]), 11, 15, 500, k.fg).SingleLine()
	})
}

// joinDot：非空的几段用「 · 」连起来。
func joinDot(parts ...string) string {
	return strings.Join(slices.DeleteFunc(parts, func(s string) bool { return s == "" }), " · ")
}
