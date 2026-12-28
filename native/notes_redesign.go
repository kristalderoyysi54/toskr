package main

// 笔记页改版（tasks/notes-redesign，用户 2026-12-04 选定 F1–F4、A4、A5、B1–B4、C1、C2、D3、E1、G3）用到的小件。

import (
	"fmt"
	"net/url"
	"regexp"
	"slices"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/egoist/mygo/ui"

	"github.com/toskr/native/internal/store"
)

// ---- A4 捕获时记下来源网页 ----

// capturePageSource：浏览器复制带的来源地址（Chromium 系）优先，其次焦点窗口的 AXDocument（Safari）；
// 只收 http / https。标题取焦点窗口标题（浏览器里即网页标题），没拿到地址时不记标题。
func capturePageSource(sys any, pid int32, pasteURL string) (u, title string) {
	if isWebURL(pasteURL) {
		u = pasteURL
	}
	r, ok := sys.(interface{ WindowDocument(int32) (string, string) })
	if !ok || pid == 0 {
		return u, ""
	}
	t, doc := r.WindowDocument(pid)
	if u == "" && isWebURL(doc) {
		u = doc
	}
	if u == "" {
		return "", ""
	}
	return u, strings.TrimSpace(t)
}

// sourceHost：页脚链接胶囊里的站点名（去掉 www.）。
func sourceHost(raw string) string {
	p, err := url.Parse(raw)
	if err != nil {
		return raw
	}
	return strings.TrimPrefix(p.Hostname(), "www.")
}

// sourceChip：页脚「↗ 网页标题 · 站点」，点开原网页。
func (a *app) sourceChip(c *ui.Context, k tokens, n store.Note) {
	if n.SourceURL == "" || n.Kind == "link" {
		return
	}
	label := sourceHost(n.SourceURL)
	if t := strings.TrimSpace(n.SourceTitle); t != "" {
		label = preview(t, 24) + " · " + label
	}
	if footLinkButton(c, k, "src-"+n.ID, "external-link", label, n.SourceURL, k.muted) && isWebURL(n.SourceURL) {
		c.OpenURL(n.SourceURL)
	}
}

// ---- A5 捕获到与已有卡几乎相同的内容 ----

// hudOfferReplace：捕获气泡第二行给「替换相似旧卡」（替代去向钮）。
func (a *app) hudOfferReplace(old, n store.Note) {
	if a.hudKind != "added" || a.hudTarget != n.ID {
		return // 隐身模式没弹气泡
	}
	a.hudFile = nil
	a.hudReplaceTo = preview(cmpOr(strings.TrimSpace(old.Title), a.addedText(old)), 10)
	a.hudReplace = func() { a.replaceSimilar(old.ID, n.ID) }
	if a.hud != nil && !a.hudBurstOn() {
		a.hud.SetSize(hudW, hudH+28)
	}
}

func (a *app) hudReplaceAction(c *ui.Context, ink ui.Color, to string, ghost bool) {
	ui.Row(c).Margin(4, 4, 2, 28).Children(func() {
		label := fmt.Sprintf(tr("替换相似旧卡「%s」"), to)
		tip := tr("已有几乎相同的卡：用这次的内容替换它（保留它的分组、发送次数与常用），并删掉刚收进的这条")
		b := tipOf(c, ui.Row(c).Height(20).Padding(0, 7).Gap(4).Radius(rr(6)).AlignItems(ui.Center).Shrink(1).Key("hr-replace").Role(ui.RoleButton).Label(tip), tip)
		bg, bd := ink.Alpha(0.1), ink.Alpha(0.1)
		if b.Hovered() {
			bg, bd = ink.Alpha(0.16), ink.Alpha(0.3)
		}
		b.Background(bg).Border(1, bd)
		b.Children(func() {
			licon(c, "merge", 10, ink.Alpha(0.75))
			text(c, label, 10, 14, 500, ink.Alpha(0.85)).SingleLine().Shrink(1)
		})
		if !ghost && b.Clicked() && a.hudReplace != nil {
			fn := a.hudReplace
			a.hudReplace, a.hudReplaceTo = nil, ""
			a.dropHUDUndo()
			fn()
		}
	})
}

// replaceSimilar：旧卡换成新内容，刚收进的删掉；可撤销。
func (a *app) replaceSimilar(oldID, newID string) {
	old, ok1 := a.store.Note(oldID)
	cur, ok2 := a.store.Note(newID)
	if !ok1 || !ok2 {
		a.showHUD("info", tr("那张卡已经不在了"))
		return
	}
	_, pos, _ := a.store.Delete(newID)
	_ = a.store.Update(oldID, cur.Text)
	a.reload()
	a.showHUDUndo("ok", tr("已用新内容替换相似旧卡"), func() {
		_ = a.store.Update(oldID, old.Text)
		_ = a.store.Restore(cur, pos)
		a.reload()
	})
	a.hudTarget = oldID
}

// ---- B1 没起标题的长文：第一句当标题（只显示，不写回） ----

var autoTitlePrefixes = []string{"把下面这段话", "把下面这段", "把以下内容", "把下面的", "请你", "请帮我", "帮我", "麻烦", "请"}

// autoTitle：40 字以上、没有标题的纯文字卡，取第一句（太长则取到第一个逗号 / 顿号 / 冒号）作标题，4–24 字才用；
// 去掉「请 / 把下面这段话」这类开头。rest 是标题那一句之后的正文。
func autoTitle(n store.Note) (title, rest string, ok bool) {
	if strings.TrimSpace(n.Title) != "" || n.LinkTitle != "" || n.Blur || n.Kind != "" && n.Kind != "text" || isCode(n) || len(n.MediaFiles()) > 0 {
		return "", "", false
	}
	s := strings.TrimSpace(previewCap(n.Text))
	if utf8.RuneCountInString(s) < 40 || isLogText(s) {
		return "", "", false
	}
	end := len(s)
	if i := strings.IndexAny(s, "。！？!?；;\n"); i >= 0 {
		end = i
	}
	if i := strings.Index(s, ". "); i >= 0 && i < end {
		end = i
		if h := strings.TrimRight(s[:i], "0123456789 "); strings.HasSuffix(h, ":") || strings.HasSuffix(h, "：") { // 「步骤：1. …」：点号前是序号，标题只取冒号前
			end = len(strings.TrimRight(h, ":："))
		}
	}
	clause := s[:end]
	if utf8.RuneCountInString(clause) > 24 {
		i := strings.IndexAny(clause, "，,、：:")
		if i < 0 {
			return "", "", false
		}
		clause, end = clause[:i], i
	}
	t := clause
	for range 2 {
		for _, p := range autoTitlePrefixes {
			if strings.HasPrefix(t, p) {
				t = strings.TrimSpace(t[len(p):])
				break
			}
		}
	}
	t = strings.TrimSpace(t)
	if c := utf8.RuneCountInString(t); c < 4 || c > 24 {
		return "", "", false
	}
	rest = strings.TrimLeft(s[end:], "。！？!?；;，,、：:. \n\t")
	if rest == "" {
		return "", "", false
	}
	return t, rest, true
}

// ---- B2 报错日志 ----

var logRe = regexp.MustCompile(`(?m)^\s*(?:\[?(?:ERROR|FATAL|PANIC|CRITICAL)\]?[\s:]|panic: |Traceback \(most recent call last\)|Exception in thread |goroutine \d+ \[|[A-Z][A-Za-z]*(?:Error|Exception): |error(?:\[E\d+\])?: |npm ERR! |exit status \d+|\s+at .+\(.+:\d+:\d+\)$)`)

// isLogText：开头一段里有报错 / 异常 / 堆栈特征行。
func isLogText(s string) bool {
	if len(s) > 800 {
		s = s[:800]
	}
	return logRe.MatchString(s)
}

type logHit struct {
	text string
	ok   bool
}

// isLog：报错卡（结果按原文缓存，列表逐帧问）。
func (a *app) isLog(n store.Note) bool {
	if n.Blur || n.Kind == "link" || n.Kind == "image" || n.Kind == "secret" || len(n.MediaFiles()) > 0 || n.Text == "" {
		return false
	}
	if a.logHits == nil {
		a.logHits = map[string]logHit{}
	}
	if h, ok := a.logHits[n.ID]; ok && h.text == n.Text {
		return h.ok
	}
	ok := isLogText(n.Text)
	a.logHits[n.ID] = logHit{n.Text, ok}
	return ok
}

// explainLogPrompt：「发给 AI 解释」套的前缀模板。
func explainLogPrompt() string {
	return tr("解释下面这个报错的原因，并给出排查与修复步骤：") + "\n\n"
}

// logChip：头行的「报错」小标（状态色只落在小标上）。
func logChip(c *ui.Context, k tokens) {
	ui.Row(c).Height(16).Padding(0, 5).Radius(5).Background(k.danger.Alpha(0.12)).AlignItems(ui.Center).Shrink(0).Children(func() {
		text(c, tr("报错"), 10, 14, 600, k.danger).SingleLine()
	})
}

// ---- B3 代码行数 ----

func codeLines(n store.Note) int { return strings.Count(strings.TrimRight(n.Text, "\n"), "\n") + 1 }

// headLabel：头行左段的类型字（文字卡不写；代码卡带行数）。
func headLabel(n store.Note) string {
	switch {
	case isCode(n) && len(n.MediaFiles()) == 0:
		return trn("%s · %d 行", cardTitle(n), codeLines(n))
	case cardTitle(n) == tr("文本"):
		return ""
	}
	return cardTitle(n)
}

// ---- B4 / D3 发送记录索引 ----

// indexDeliveries：每张卡最近一次成功发送，以及按目标应用统计的发送次数（reload 时重建）。
func (a *app) indexDeliveries() {
	a.lastSent = map[string]store.Delivery{}
	a.sentTo = map[string]map[string]int{}
	for _, d := range a.store.Deliveries() { // 新的在前
		if d.Status != "sent" {
			continue
		}
		for _, id := range d.SourceIDs {
			if _, ok := a.lastSent[id]; !ok {
				a.lastSent[id] = d
			}
			if d.TargetBundle != "" {
				if a.sentTo[d.TargetBundle] == nil {
					a.sentTo[d.TargetBundle] = map[string]int{}
				}
				a.sentTo[d.TargetBundle][id]++
			}
		}
	}
}

// quickForTarget：常用区按当前目标重排——这些卡发往当前目标合计 ≥ 3 次时，发得多的排前，没发过的保持手动顺序。
func (a *app) quickForTarget(base []store.Note, bundle string) []store.Note {
	cnt := a.sentTo[bundle]
	total := 0
	for _, n := range base {
		total += cnt[n.ID]
	}
	if bundle == "" || total < 3 {
		return base
	}
	out := slices.Clone(base)
	slices.SortStableFunc(out, func(x, y store.Note) int { return cnt[y.ID] - cnt[x.ID] })
	return out
}

// syncQuickTarget：目标换了（不经 reload）时重排常用区；拖动排序进行中不动。
func (a *app) syncQuickTarget() {
	b := ""
	if a.target.PID != 0 {
		b = a.target.BundleID
	}
	if b == a.quickFor || a.quickSort.active != "" || a.quickDragLast != "" {
		return
	}
	a.quickFor = b
	a.quick = a.quickForTarget(a.quickBase, b)
	a.quickPos = map[string]int{}
	for i, n := range a.quick {
		a.quickPos[n.ID] = i + 1
	}
}

// keptMark：卡上的「常用 N」（N = 在常用区的位置），代替原来的黄星（黄星与分组头「发送后保留」撞了意思）。
func (a *app) keptMark(c *ui.Context, k tokens, n store.Note) {
	label := tr("常用")
	if p := a.quickPos[n.ID]; p > 0 {
		label += " " + itoa(p)
	}
	tipOf(c, ui.Row(c).Height(15).Padding(0, 5).Radius(4).Background(k.track).AlignItems(ui.Center).Shrink(0).Label(label).Children(func() {
		text(c, label, 9.5, 13, 500, k.muted).SingleLine()
	}), tr("已在常用区"))
}

// ---- E1 分组默认模糊 ----

// blurBySection：组设了默认模糊的卡按模糊显示（只改这份显示用副本）。
func (a *app) blurBySection(ns []store.Note) {
	var on map[string]bool
	for _, s := range a.store.Sections() {
		if s.Blur {
			if on == nil {
				on = map[string]bool{}
			}
			on[s.ID] = true
		}
	}
	if on == nil {
		return
	}
	for i := range ns {
		if on[ns[i].Section] {
			ns[i].Blur = true
		}
	}
}

// shownTitle：卡片只写一行时的文字（常用方块、收件箱收起条、拖动小卡、⌘K、分组速览、侧脊）——标题，没有就正文首行。
// 模糊的不露正文：没起标题写「已模糊」。n 须是显示用副本（分组默认模糊已合进 n.Blur），直接从库里取的先过 withBlur。
func shownTitle(n store.Note) string {
	t := strings.TrimSpace(n.Title)
	if n.Blur {
		return cmpOr(t, tr("已模糊"))
	}
	return cmpOr(t, cmpOr(firstLine(n.Text), cardTitle(n)))
}

// withBlur：直接从库里取的一张，合上所在分组的默认模糊。
func (a *app) withBlur(n store.Note) store.Note {
	n.Blur = n.Blur || a.sectionBlurred(n.Section)
	return n
}

// addedText：「已捕获」气泡里的正文摘要；收进默认模糊的分组时不露正文。
func (a *app) addedText(n store.Note) string {
	if n = a.withBlur(n); n.Blur {
		return shownTitle(n)
	}
	return preview(n.Text, 40)
}

func (a *app) sectionBlurred(id string) bool {
	return slices.ContainsFunc(a.store.Sections(), func(s store.Section) bool { return s.ID == id && s.Blur })
}

// toggleBlur：卡片「模糊 / 取消模糊」；所在组默认模糊时单卡取消不了，提示去分组菜单关。
func (a *app) toggleBlur(n store.Note) {
	if a.sectionBlurred(n.Section) {
		a.showHUD("info", tr("这个分组设了默认模糊，可在分组菜单里关闭"))
		return
	}
	if cur, ok := a.store.Note(n.ID); ok {
		_ = a.store.SetBlur(n.ID, !cur.Blur)
	}
}

// ---- C1 / C2 搜索提示 ----

type searchHint struct{ label, insert, tip string }

// 一行放得下七个：剪贴页多按时间和类型找，笔记页多按标签和发没发过找。没列出来的照样能打字用。
var searchFilterHints = map[int][]searchHint{
	pageNotes: {
		{"app:", "app:", "按来源应用，如 app:Safari"}, {"#标签", "#", "按标签"}, {"已发送", "已发送", "发送过的"},
		{"未发送", "未发送", "还没发送过的"}, {"今天", "今天", "今天收进的"}, {"本周", "本周", "本周一以来收进的"}, {"有图", "有图", "带图片的"},
	},
	pageClip: {
		{"app:", "app:", "按来源应用，如 app:Safari"}, {"今天", "今天", "今天收进的"}, {"昨天", "昨天", "昨天收进的"}, {"本周", "本周", "本周一以来收进的"},
		{"链接", "链接", "链接，或写着「链接」的"}, {"代码", "代码", "代码，或写着「代码」的"}, {"有图", "有图", "带图片的"},
	},
}

// searchPool：这一页的搜索从哪些卡里找。
func (a *app) searchPool(clip bool) []store.Note {
	return slices.DeleteFunc(a.store.Notes(), func(n store.Note) bool { return (n.Section == store.SectionClipboard) != clip })
}

type appCount struct {
	name, bundle string
	n            int
}

// searchApps：有记录的来源应用（名字含 pre），条数多的在前。
func (a *app) searchApps(pre string) (out []appCount) {
	at := map[string]int{}
	for _, n := range a.searchPool(a.page == pageClip) {
		if n.SourceApp == "" || !strings.Contains(strings.ToLower(n.SourceApp), pre) && !store.Spells(n.SourceApp, pre) {
			continue
		}
		i, ok := at[n.SourceApp]
		if !ok {
			i = len(out)
			at[n.SourceApp] = i
			out = append(out, appCount{name: n.SourceApp, bundle: n.BundleID})
		}
		out[i].n++
	}
	slices.SortStableFunc(out, func(x, y appCount) int { return y.n - x.n })
	return out[:min(len(out), 8)]
}

// searchHints：搜索框下的一行小胶囊。空搜索时列过滤词；正在输入 #… 时列匹配的标签、app:… 时列来源应用（都带数量）。
func (a *app) searchHints(c *ui.Context, k tokens) {
	if a.hbar() || !(a.page == pageClip || a.page == pageNotes && a.noteSub == 0) {
		return
	}
	q := a.query
	fields := store.SearchTokens(q)
	last, rest := "", ""
	if n := len(fields); n > 0 && strings.HasSuffix(q, fields[n-1]) { // 最后一个词还没打完
		last, rest = fields[n-1], strings.TrimSuffix(q, fields[n-1])
	}
	tagMode, appMode := strings.HasPrefix(last, "#"), len(last) >= 4 && strings.EqualFold(last[:4], "app:")
	if strings.TrimSpace(q) != "" && !tagMode && !appMode {
		return
	}
	type chip struct {
		label, tip string
		icon       ui.ImageSource
		tag        string // 标签胶囊：右键改名、移除
	}
	var chips []chip
	var apply []func()
	more := 0
	if tagMode {
		pre := strings.ToLower(strings.TrimPrefix(last, "#"))
		counts := store.TagCounts(a.store.Notes())
		for _, t := range a.store.AllTags() {
			if pre != "" && !strings.HasPrefix(strings.ToLower(t), pre) && !store.Spells(t, pre) || strings.EqualFold(t, pre) {
				continue
			}
			if len(chips) == 8 {
				more = len(a.store.AllTags())
				break
			}
			chips = append(chips, chip{label: fmt.Sprintf("#%s · %d", t, counts[t]), tag: t})
			apply = append(apply, func() { a.applySearch(c, rest+"#"+t+" ") })
		}
		if len(chips) == 0 {
			return
		}
	} else if appMode {
		for _, x := range a.searchApps(strings.ToLower(strings.Trim(last[4:], "\"“” "))) {
			chips = append(chips, chip{label: fmt.Sprintf("%s · %d", x.name, x.n), icon: a.appIcon(x.bundle)})
			name := x.name
			if strings.ContainsAny(name, " \u00a0") {
				name = `"` + name + `"`
			}
			apply = append(apply, func() { a.applySearch(c, rest+"app:"+name+" ") })
		}
		if len(chips) == 0 {
			return
		}
	} else {
		for _, h := range searchFilterHints[a.page] {
			if h.label == "#标签" && len(a.store.AllTags()) == 0 {
				continue
			}
			chips = append(chips, chip{label: tr(h.label), tip: tr(h.tip)})
			apply = append(apply, func() {
				sep := " "
				if strings.HasSuffix(h.insert, ":") || h.insert == "#" {
					sep = ""
				}
				a.applySearch(c, h.insert+sep)
			})
		}
	}
	row := func() {
		for i, ch := range chips {
			b := ui.Row(c).Height(18).Padding(0, 7).Gap(4).Radius(rr(6)).Background(k.track).AlignItems(ui.Center).Shrink(0).
				Key("sh-" + itoa(i)).Role(ui.RoleButton).Label(ch.label)
			if ch.tip != "" {
				tipOf(c, b, ch.tip)
			}
			if ch.tag != "" {
				b.ContextMenu(func(m *ui.Menu) { a.tagMenu(m, ch.tag) })
			}
			if b.Hovered() {
				b.Background(k.hoverBg)
			}
			b.Children(func() {
				if ch.icon != nil {
					ui.Image(c, ch.icon).Size(12, 12)
				}
				text(c, ch.label, 10.5, 14, 500, k.muted).SingleLine()
			})
			if b.Clicked() {
				apply[i]()
			}
		}
	}
	ui.Row(c).Height(20).Margin(-2, 12, 6, 14).Gap(4).AlignItems(ui.Center).Key("search-hints").Children(func() {
		if more == 0 {
			ui.Row(c).Grow(1).Basis(0).Height(20).Gap(4).AlignItems(ui.Center).Clip().Children(row)
			return
		}
		ui.Row(c).Shrink(1).Height(20).Gap(4).AlignItems(ui.Center).Clip().Children(row)
		ui.Box(c).Shrink(0).Children(func() { // 固定在行尾：不能被前面的胶囊挤出去
			if linkButton(c, k, "sh-all", trn("全部 %d 个", more)) {
				a.tagPop = tagPop{open: true, pick: func(t string) { a.applySearch(c, rest+"#"+t+" ") }}
			}
		})
	})
}

// applySearch：程序改搜索词（点标签 / 过滤词）——打开搜索框、刷新列表、焦点回输入框。
func (a *app) applySearch(c *ui.Context, q string) {
	a.searchOpen, a.query, a.selected = true, q, 0
	a.reload()
	a.search.Focus(c)
}

// tagChip：页脚标签，点一下 = 搜索该标签。
func (a *app) tagChip(c *ui.Context, k tokens, n store.Note, t string) {
	b := ui.Row(c).Height(16).Padding(0, 4).Radius(3).Background(k.track).InsetShadow(0, 1, 2, 0, k.insetShadow).AlignItems(ui.Center).MaxWidth(80).Shrink(0).
		Key("tag-" + n.ID + "-" + t).Role(ui.RoleButton).Label(tr("只看此标签"))
	col := k.muted
	if b.Hovered() {
		col = k.fg
	}
	tipOf(c, b, tr("只看此标签"))
	b.Children(func() { highlightText(c, k, "#"+t, a.marksFor(n), 10, 14, col).SingleLine() })
	if b.Clicked() {
		a.applySearch(c, "#"+t+" ")
	}
}

// lastSentAt：上次发送的时间与目标应用名（B4）；没有记录为零值。
func (a *app) lastSentAt(n store.Note) (time.Time, string) {
	d, ok := a.lastSent[n.ID]
	at := n.SentAt
	if at.IsZero() && ok {
		at = d.At
	}
	if ok {
		return at, d.TargetName
	}
	return at, ""
}
