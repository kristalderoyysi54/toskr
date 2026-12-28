package main

import (
	"strings"
	"unicode/utf8"

	"github.com/egoist/mygo/ui"

	"github.com/toskr/native/internal/core"
	"github.com/toskr/native/internal/store"
)

// 竖版列表舒适密度的行（用户 2026-11-18：列表样式「卡片 · 大图在下」；2026-12-06 对齐剪贴物件行样式）：
// 去掉左侧单独图标列，正文 / 图片整宽从左缘起排；有标题时顶部起标题行，无标题则内容直接顶格；
// 图片整宽等比（上限随面板宽放宽；长图只露顶部一段）+ 多图小缩略排；可选交互芯片行（标签 / 来源网页 / 化名 / 回复来源 / 报错与 AI 解释 / 建议分组）；
// 最底部固定一行统一元数据行（左端 14pt 来源 / 类型图标 + 时间 · 来源应用 · 类型/行数 + 常用 / 发送状态），悬停操作条挂在底部元数据行右端。
// 行高在构建前算好（正文用 MeasureText 量折行），分组窗口化、悬停滑动浅底都按它走。

const (
	cardPadY     = 9   // 上下留白，与剪贴物件行（objRowH 留白 9）一致
	cardHeadH    = 18  // 标题行高（仅在有标题 / 链接 / 首句标题 / 就地输入时出现）
	cardLineH    = 18
	cardCodeH    = 16.5
	cardLinkSubH = 16  // 链接次行（域名路径）行高，同剪贴物件行
	cardHeroMin  = 72  // 图片最矮
	cardHeroMax  = 132 // 图片最高（窄面板）；宽面板按内宽的一半放宽，见 cardHeroCap
	cardHeroWide = 220 // 图片最高的上限
	cardStripH   = 30  // 多图：大图下面一排小缩略的高
	cardStripGap = 4
	cardMaxH     = 196 // 一行最高（正文行数按它倒推）；图片上限放宽、带小缩略排时相应加高，见 cardLayout.capH
	cardBlurH    = 26  // 模糊卡正文处的遮罩高
	cardChipsH   = 18  // 可选交互芯片行高
	cardFootH    = 18  // 底部元数据行高（与剪贴物件行行底 18 一致）
	cardMetaGap  = 6   // 内容与底部区（交互芯片行 / 元数据行）间距
	cardChipsGap = 4   // 交互芯片行与底部元数据行间距
)

// cardLayout：一行卡片的排版结果（构建与高度计算共用一份，保证两者一致）。
type cardLayout struct {
	h        float32
	lines    int     // 正文行数（0 = 不显示正文）
	lineH    float32 // 正文行高
	body     string
	media    bool    // 有图片区
	mediaH   float32 // 图片区高
	strip    bool    // 多图：大图下面有一排小缩略
	capH     float32 // 这一行的高度上限
	hasTitle bool    // 有顶部标题行（自定义标题 / 链接 / 首句标题 / 就地输入）
	editing  bool    // 正在就地重命名或加标签
	chips    bool    // 有可选交互芯片行（在底部元数据行之上）
	blur     bool    // 模糊卡：保留一行内容高度给磨砂遮罩
	auto     string  // 没起标题的长文：取第一句作的显示标题（正文从下一句起）
	cut      bool    // 正文没排完（后面还有）
	hits     int     // 搜索词在这张卡里出现几次
	found    bool    // 正文换成了命中那一段（见 cardFindHit）
	log      bool    // 报错卡：等宽正文、交互行「报错」小标与「发给 AI 解释」
	r        float32 // 列表字号倍率（Settings.ListScale）：正文、标题与它们的行高按它放大
	headH    float32 // 标题行高（cardHeadH × r）
}

func (l cardLayout) firstLineH() float32 {
	if l.hasTitle {
		return l.headH
	}
	if l.lines > 0 {
		return l.lineH
	}
	return cardHeadH
}

// cardBody：卡片正文——链接有标题时写域名路径（无标题时域名路径已在标题行），图片写备注，其余写全文。
// 只取前 cardPreviewRunes 字：最多排 6 行，超大卡（MB 级）量折行 / 渲染都只碰这一截。
func cardBody(n store.Note) string { return previewCap(cardBodyFull(n)) }

func cardBodyFull(n store.Note) string {
	switch {
	case n.Blur || n.Kind == "secret":
		return ""
	case n.Kind == "link":
		if strings.TrimSpace(n.Title) == "" && n.LinkTitle == "" {
			return ""
		}
		return linkHost(cmpOr(n.URL, n.Text))
	case n.Kind == "image":
		if s := strings.TrimSpace(imageNoteText(n)); s != "" && !store.IsImagePlaceholder(s) && s != cardTitle(n) && s != tr("图片") {
			return s
		}
		return ""
	}
	return strings.TrimSpace(previewCap(n.Text))
}

func (a *app) cardHasChips(n store.Note) bool {
	_, sug := a.inboxSug[n.ID]
	return (sug && n.Section == store.SectionInbox) ||
		n.Provenance != nil ||
		len(n.Tags) > 0 ||
		a.aliasCount(n) > 0 ||
		(n.SourceURL != "" && n.Kind != "link") ||
		a.isLog(n)
}

// cardKey / cardCached：排版缓存按「卡 + 宽」取，命中再比原文 / 标题 / 图片数——Go 比较同一份字符串
// 先比指针，未改动的卡是 O(1)（此前每帧对每张卡拼串 + 哈希整段正文，150 张卡一帧要 30ms+，用户 2026-11-17 反馈卡顿）。
type cardKey struct {
	id string
	w  int
	fs int // 列表字号（换字号后重排）
}

type cardCached struct {
	text, title, link, url, image string
	media                         int
	blur                          bool
	l                             cardLayout
}

// cardLayoutOf：按可用宽度算出一行卡片的排版；搜索时命中处不在看得见的几行里，正文换成命中那一段。
func (a *app) cardLayoutOf(c *ui.Context, n store.Note) cardLayout {
	l := a.cardBaseLayout(c, n)
	if a.page != pageNotes || !a.searching() || n.Blur || n.Kind == "secret" || n.Kind == "link" {
		return l
	}
	key := cardKey{n.ID, int(a.cardInnerW(c)), int(l.r*12 + 0.5)}
	e, ok := a.cardHits[key]
	if !ok || e.q != a.query || e.text != n.Text || e.title != n.Title || e.ocr != n.OCR {
		if a.cardHits == nil || len(a.cardHits) > 2000 {
			a.cardHits = map[cardKey]cardHit{}
		}
		e = cardHit{q: a.query, text: n.Text, title: n.Title, ocr: n.OCR}
		e.body, e.lines = a.cardFindHit(c, n, l)
		for _, s := range splitHighlight(n.Title+"\n"+n.Text, a.marksFor(n)) {
			if s.hit {
				e.n++
			}
		}
		a.cardHits[key] = e
	}
	l.hits = e.n
	if e.lines > 0 {
		l.body, l.lines, l.found = e.body, e.lines, true
		return cardFinish(l)
	}
	return l
}

// cardHit：一张卡在当前搜索词下的命中情况（按卡 + 宽缓存，搜索词或内容变了重算）。
type cardHit struct {
	q, text, title string
	ocr            *store.ImageText
	n              int
	body           string // 换上去的正文；lines 为 0 = 不用换
	lines          int
}

// cardFindHit：命中处看不见时，正文换成什么、排几行。没有标题的留住开头一行（认得出是哪张），下面接命中处前后的文字；
// 图片卡命中的是图里的字或图片说明，就写那一行。
func (a *app) cardFindHit(c *ui.Context, n store.Note, l cardLayout) (string, int) {
	q := a.marksFor(n)
	if n.Kind == "image" {
		if hasHit(n.Title, q) || hasHit(l.body, q) {
			return "", 0
		}
		s := ocrHitLine(n, q)
		for _, alt := range n.AltTexts() {
			if s == "" && hasHit(alt, q) {
				s = alt
			}
		}
		if s == "" {
			return "", 0
		}
		return s, 1
	}
	if !l.cut || l.lines == 0 {
		return "", 0
	}
	w, mono := a.cardInnerW(c), isCode(n) || l.log
	size := lsz(l.r, 12)
	font := fontSans
	if mono {
		size, font = lsz(l.r, 11), fontMono
	}
	measure := func(s string) int {
		_, h := c.MeasureText(w, ui.Span{Text: s, Size: size, Font: font})
		_, one := c.MeasureText(0, ui.Span{Text: "国", Size: size, Font: font})
		return max(int(h/max(one, 1)+0.5), 1)
	}
	low := strings.ToLower(l.body)
	at, hit := firstHit(low, store.SearchMarks(q))
	if at < 0 && hasHit(cmpOr(n.Title, l.auto), q) {
		return "", 0 // 命中的是标题
	}
	if at >= 0 && len(low) == len(l.body) && measure(l.body[:at+hit]) <= l.lines {
		return "", 0 // 看得见
	}
	rows := max(l.lines, 2)
	head := ""
	if !l.hasTitle {
		rows--
		head = firstLine(n.Text)
		for rs := []rune(head); len(rs) > 1 && measure(head+"…") > 1; {
			rs = rs[:len(rs)*9/10]
			head = string(rs) + "…"
		}
		head += "\n"
	}
	perLine := int(w / size)
	sn := searchSnippet(n.Text, q, 10, perLine*rows*2)
	if mono { // 代码、报错保留换行：从命中的那一行开始
		sn = hitLines(n.Text, q, rows)
	}
	if sn == "" {
		return "", 0
	}
	return head + sn, min(measure(sn), rows) + map[bool]int{true: 1}[head != ""]
}

// hitLines：从命中的那一行起的几行原文，前面加「…」。
func hitLines(s, q string, rows int) string {
	low := strings.ToLower(s)
	if len(low) != len(s) {
		low = s
	}
	at, _ := firstHit(low, store.SearchMarks(q))
	if at < 0 {
		return ""
	}
	from := strings.LastIndexByte(s[:at], '\n') + 1
	for ; from < at && at-from > 200; from = at - 40 { // 一行特别长（压缩过的代码）：别从行首起
	}
	for from > 0 && from < len(s) && !utf8.RuneStart(s[from]) {
		from++
	}
	lines := strings.SplitN(s[from:], "\n", rows+1)
	return "…" + strings.TrimLeft(runesPrefix(strings.Join(lines[:min(len(lines), rows)], "\n"), 1000), " \t")
}

// cardBaseLayout：不管搜索时的排版（结果缓存，见 cardKey）。
func (a *app) cardBaseLayout(c *ui.Context, n store.Note) cardLayout {
	w := a.cardInnerW(c)
	r := a.listScale()
	key := cardKey{n.ID, int(w), int(r*12 + 0.5)}
	editing := a.titleEditID == n.ID || a.tagEditID == n.ID
	chips := a.cardHasChips(n)
	media := len(n.Attachments)
	if e, ok := a.cardLayouts[key]; ok && e.text == n.Text && e.title == n.Title && e.link == n.LinkTitle && e.url == n.URL && e.image == n.ImageFile && e.media == media && e.blur == n.Blur {
		l := e.l
		l.editing, l.chips = editing, chips
		if editing {
			l.hasTitle = true
		}
		return cardFinish(l)
	}
	body := cardBody(n)
	hasTitle := n.Blur || strings.TrimSpace(n.Title) != "" || n.Kind == "link"
	l := cardLayout{body: body, lineH: lsz(r, cardLineH), hasTitle: hasTitle, blur: n.Blur, r: r, headH: lsz(r, cardHeadH), log: a.isLog(n)}
	if t, rest, ok := autoTitle(n); ok {
		l.auto, l.body, l.hasTitle = t, rest, true
	}
	mono := isCode(n) || l.log
	isLink := n.Kind == "link" && !n.Blur
	baseLineH := float32(cardLineH)
	switch {
	case isLink:
		l.lineH, baseLineH = lsz(r, cardLinkSubH), cardLinkSubH
	case mono:
		l.lineH, baseLineH = lsz(r, cardCodeH), cardCodeH
	}
	files := n.MediaFiles()
	l.media = len(files) > 0 && !n.Blur
	l.capH = cardMaxH
	maxLines := 6
	if isLink {
		maxLines = 1
	} else if l.media {
		maxLines = 2
	}
	if l.media {
		hero := cardHeroCap(w)
		l.mediaH = hero
		if img := a.thumb(files[0]); img != nil {
			iw, ih := ui.ImageSize(img)
			l.mediaH = min(max(w*float32(ih)/max(float32(iw), 1), cardHeroMin), hero)
		}
		l.capH += hero - cardHeroMax
		if l.strip = len(files) > 1; l.strip {
			l.capH += cardStripGap + cardStripH
		}
	}
	l.capH += l.headH - cardHeadH + float32(maxLines)*(l.lineH-baseLineH) // 字号放大：上限跟着加高，可排的正文行数不变
	if l.body != "" && w > 40 {
		if isLink {
			l.lines = 1
		} else {
			sp := ui.Span{Text: l.body, Size: lsz(r, 12)}
			one := ui.Span{Text: "国", Size: lsz(r, 12)}
			if mono {
				sp.Font, sp.Size, one.Font, one.Size = fontMono, lsz(r, 11), fontMono, lsz(r, 11)
			}
			_, th := c.MeasureText(w, sp)
			_, lh := c.MeasureText(0, one)
			all := max(int(th/max(lh, 1)+0.5), 1)
			l.lines = min(all, maxLines)
			l.cut = all > l.lines || len(l.body) < len(strings.TrimSpace(n.Text))-len(l.auto)-8
		}
	}
	a.cardLayouts[key] = cardCached{text: n.Text, title: n.Title, link: n.LinkTitle, url: n.URL, image: n.ImageFile, media: media, blur: n.Blur, l: l}
	l.editing, l.chips = editing, chips
	if editing {
		l.hasTitle = true
	}
	return cardFinish(l)
}

// cardFinish：由各部分拼出行高；超过上限时先减正文行数，再压矮图片（不低于 cardHeroMin）。
func cardFinish(l cardLayout) cardLayout {
	calc := func() float32 {
		h := float32(cardPadY * 2)
		above := false
		if l.hasTitle {
			h += l.headH
			above = true
		}
		if l.blur {
			h += 3 + cardBlurH
		}
		if l.lines > 0 {
			if above {
				h += 3
			}
			h += float32(l.lines) * l.lineH
			above = true
		}
		if l.media {
			if above {
				h += 8
			}
			h += l.mediaH
			if l.strip {
				h += cardStripGap + cardStripH
			}
			above = true
		}
		if l.chips {
			if above {
				h += cardMetaGap
			}
			h += cardChipsH + cardChipsGap + cardFootH
		} else {
			if above {
				h += cardMetaGap
			}
			h += cardFootH
		}
		return h
	}
	l.h = calc()
	for l.h > l.capH && l.lines > 1 {
		l.lines--
		l.h = calc()
	}
	if l.media && l.h > l.capH {
		l.mediaH = max(l.mediaH-(l.h-l.capH), cardHeroMin)
		l.h = calc()
	}
	l.h = min(l.h, l.capH)
	return l
}

// cardHeroCap：图片区最高多少——面板越宽越高（内宽的一半），窄面板保持 132。
func cardHeroCap(w float32) float32 { return min(max(w*0.5, cardHeroMax), cardHeroWide) }

// cardInnerW：卡片内可用于正文的宽（分组框内宽 − 行左右内边距），取上一帧量到的列表宽。
func (a *app) cardInnerW(c *ui.Context) float32 {
	w := a.listBodyW
	if w <= 0 {
		w, _ = c.Size()
		w -= 24
	}
	return max(w-2*secPad-2*listPadX, 60)
}

// noteRowH：一行的高度（舒适密度按内容算，紧凑固定）。
func (a *app) noteRowH(c *ui.Context, n store.Note) float32 {
	if a.rowDragLast == n.ID { // 拖起中：原位收成一行小卡高（下面的行跟着上移）
		return dragRowH
	}
	if !a.compactCards() {
		return a.cardLayoutOf(c, n).h
	}
	return a.cardHeight()
}

// cardRow：舒适密度一行的内容（对齐剪贴物件行样式）：内容整宽顶格排，图标整合在最底部统一元数据行左端。
func (a *app) cardRow(c *ui.Context, k tokens, n store.Note, l cardLayout, active bool) {
	files := n.MediaFiles()
	ui.Column(c).Fill().Padding(cardPadY, listPadX).Clip().Children(func() {
		above := false
		if l.hasTitle {
			a.cardTitleRow(c, k, n, l)
			above = true
		}
		if l.blur { // 只遮正文：标题、来源和时间照写，认得出是哪张
			ui.Box(c).Margin(3, 0, 0, 0).Height(cardBlurH).FillWidth().Children(func() { blurOverlay(c, k, 14) })
		}
		if l.lines > 0 {
			mt := float32(0)
			if above {
				mt = 3
			}
			ui.Column(c).Margin(mt, 0, 0, 0).Height(float32(l.lines) * l.lineH).Clip().Children(func() {
				switch {
				case n.Kind == "link":
					highlightText(c, k, l.body, a.marksFor(n), lsz(l.r, 11), l.lineH, k.muted).SingleLine()
				case isCode(n) || l.log:
					a.codeText(c, k, n, l)
				default:
					doneText(highlightText(c, k, l.body, a.marksFor(n), lsz(l.r, 12), l.lineH, k.fg).Wrap().MaxLines(l.lines), k, n)
				}
			})
			above = true
		}
		if l.media {
			if above {
				ui.Box(c).Height(8)
			}
			a.cardMedia(c, k, n, files, l)
			above = true
		}
		if l.chips {
			mt := float32(0)
			if above {
				mt = cardMetaGap
			}
			a.cardChipsRow(c, k, n, l, mt)
		}
		metaMT := float32(0)
		if l.chips {
			metaMT = cardChipsGap
		} else if above {
			metaMT = cardMetaGap
		}
		a.cardMetaRow(c, k, n, l, active, metaMT)
	})
}

// cardTitleRow：顶部标题行（仅在有自定义标题 / 链接 / 首句标题 / 就地输入时绘制）。
func (a *app) cardTitleRow(c *ui.Context, k tokens, n store.Note, l cardLayout) {
	ui.Row(c).Height(l.headH).Gap(6).AlignItems(ui.Center).Children(func() {
		if a.cardInlineInputOn(c, k, n, k.fg) {
			return
		}
		if n.Blur {
			col := k.fg
			if strings.TrimSpace(n.Title) == "" {
				col = k.muted
			}
			doneText(highlightText(c, k, shownTitle(n), a.marksFor(n), lsz(l.r, 12.5), l.headH, col).FontWeight(600).SingleLine().Shrink(1), k, n)
			return
		}
		if n.Kind == "link" {
			ui.Box(c).Size(14, 14).Center().Shrink(0).Children(func() {
				if img := a.favicon(n.LinkIcon); img != nil {
					ui.Image(c, img).Size(14, 14).Radius(3)
				} else {
					licon(c, "link-2", 12, k.muted)
				}
			})
			t := cmpOr(strings.TrimSpace(n.Title), cmpOr(n.LinkTitle, linkHost(cmpOr(n.URL, n.Text))))
			doneText(highlightText(c, k, t, a.marksFor(n), lsz(l.r, 12.5), l.headH, k.fg).FontWeight(600).SingleLine().Shrink(1), k, n)
			return
		}
		t := strings.TrimSpace(n.Title)
		if t == "" {
			t = l.auto
		}
		doneText(highlightText(c, k, t, a.marksFor(n), lsz(l.r, 12.5), l.headH, k.fg).FontWeight(600).SingleLine().Shrink(1), k, n)
	})
}

// cardChipsRow：可选交互芯片行（位于底部元数据行上方，悬停操作条落在元数据行右端时不遮挡这些可点项）。
func (a *app) cardChipsRow(c *ui.Context, k tokens, n store.Note, l cardLayout, mt float32) {
	ui.Row(c).Margin(mt, 0, 0, 0).Height(cardChipsH).Gap(6).AlignItems(ui.Center).Clip().Children(func() {
		if l.log {
			logChip(c, k)
		}
		if a.bandFor(n.ID) == nil {
			a.inboxSugChip(c, k, n)
		}
		a.cardFooterLeadOpt(c, k, n, false)
		if l.log && a.bandFor(n.ID) == nil && footLinkButton(c, k, "explain-"+n.ID, "sparkles", tr("发给 AI 解释"), tr("套上「解释这个报错」的提示发到当前目标"), stok(c).primary) {
			a.sendT([]store.Note{n}, explainLogPrompt())
		}
	})
}

// cardMetaRow：行底统一元数据行（对齐剪贴物件行 objectRow / objectMeta）：
// 最左侧来源 / 类型小图标（14pt，悬停放大 1.1）+ 时间 · 来源应用 · 类型/行数 + 常用 / 发送状态 / AI 处理中。
func (a *app) cardMetaRow(c *ui.Context, k tokens, n store.Note, l cardLayout, active bool, mt float32) {
	ui.Row(c).Margin(mt, 0, 0, 0).Height(cardFootH).FillWidth().Gap(5).Shrink(0).AlignItems(ui.Center).Clip().Key("row-meta").Children(func() {
		lead := ui.Box(c).Shrink(0).Key("row-lead")
		lead.AnimatePose(ui.Pose{Scale: map[bool]float32{true: 1.1, false: 1}[active]}, springControl)
		lead.Children(func() { a.rankOrIcon(c, k, n, listIcon) })
		ui.Row(c).Height(cardFootH).Grow(1).Basis(0).Gap(4).AlignItems(ui.Center).Clip().Children(func() {
			if isCode(n) && !n.Blur && a.appIcon(n.BundleID) != nil {
				licon(c, "braces", 11, k.muted).Shrink(0)
			}
			sep := func() { text(c, "·", 11, 16, 400, k.muted.Alpha(0.6)).Shrink(0) }
			leadDot := false
			part := func() {
				if leadDot {
					sep()
				}
				leadDot = true
			}
			part()
			text(c, ago(n.CreatedAt, a.now()), 11, 16, 400, k.muted).FontFeatures("tnum").SingleLine().Shrink(0).Key("row-time")
			if n.SourceApp != "" {
				part()
				text(c, n.SourceApp, 11, 16, 400, k.muted).SingleLine().Shrink(1)
			}
			if hl := headLabel(n); hl != "" && n.Kind != "link" {
				part()
				text(c, hl, 11, 16, 400, k.muted).SingleLine().Shrink(0)
			}
			if l.hits > 1 {
				part()
				text(c, trn("%d 处", l.hits), 11, 16, 400, k.muted).FontFeatures("tnum").SingleLine().Shrink(0)
			}
			a.aiBusyMark(c, k, n.ID)
			if a.bandFor(n.ID) == nil {
				if n.Kept {
					a.keptMark(c, k, n)
				}
				a.sentChip(c, k, n)
			}
		})
	})
}

// cardMedia：图片区。大图整宽放第 1 张：比例合适就等比放全（文字截图也看得清）；长图铺满宽、只露顶部一段，
// 底缘压一道暗影表示下面还有。多图在大图下面排一排小缩略（第 2 张起，放不下的最后一格写 +N）。
// 悬停大图 360ms 弹原图窥视窗（← → 换张）。
func (a *app) cardMedia(c *ui.Context, k tokens, n store.Note, files []string, l cardLayout) {
	bw, bh := a.cardInnerW(c), l.mediaH
	wrap := ui.Box(c).Size(bw, bh).Shrink(0).Radius(rr(10)).Clip().Background(k.track).Border(1, k.fg.Alpha(0.06)).Key("card-media")
	wrap.Children(func() {
		img := a.thumb(files[0])
		if img == nil {
			return
		}
		iw, ih := ui.ImageSize(img)
		full := bw * float32(ih) / max(float32(iw), 1) // 铺满宽时的高
		if cardIsLong(full, bh) {
			ui.Column(c).Fill().Children(func() { ui.Image(c, img).Size(bw, full).Shrink(0) })
			ui.Box(c).Absolute().Left(0).Right(0).Bottom(0).Height(22).Gradient(ui.RGBA(0, 0, 0, 0), ui.RGBA(0, 0, 0, 0.32), 180).PassThrough().Key("card-media-more")
			return
		}
		s := min(bw/max(float32(iw), 1), bh/max(float32(ih), 1))
		ui.Box(c).Fill().Center().Children(func() { ui.Image(c, img).Size(float32(iw)*s, float32(ih)*s) })
	})
	wrap.Label(tr("拖出原图"))
	wrap.AnimatePose(ui.Pose{Scale: map[bool]float32{true: 1.01, false: 1}[wrap.Hovered()]}, springControl)
	a.compactHover(c, wrap, n)
	a.imageDragOut(wrap, n, files)
	if l.strip {
		a.cardStrip(c, k, files[1:], bw)
	}
}

// cardIsLong：铺满宽后的高超过图片区 2 倍（等比放全只占不到一半宽）算长图，裁顶部；否则等比放全。
func cardIsLong(full, boxH float32) bool { return full > boxH*2 }

// cardStripCells：小缩略排里各格的宽（按比例，24–54），以及放不下而没列出的张数。
func cardStripCells(ratios []float32, w float32) (ws []float32, rest int) {
	used := float32(0)
	for i, r := range ratios {
		cw := min(max(cardStripH*r, 24), 54)
		if used+cw > w {
			return ws, len(ratios) - i
		}
		ws = append(ws, cw)
		used += cw + cardStripGap
	}
	return ws, 0
}

// cardStrip：多图卡大图下面的一排小缩略（铺满裁切）。点它等同点这一行。
func (a *app) cardStrip(c *ui.Context, k tokens, files []string, w float32) {
	ratios := make([]float32, len(files))
	for i, f := range files {
		ratios[i] = 1
		if img := a.thumb(f); img != nil {
			iw, ih := ui.ImageSize(img)
			ratios[i] = float32(iw) / max(float32(ih), 1)
		}
	}
	ws, rest := cardStripCells(ratios, w)
	ui.Row(c).Margin(cardStripGap, 0, 0, 0).Height(cardStripH).Gap(cardStripGap).PassThrough().Key("card-strip").Children(func() {
		for i, cw := range ws {
			cell := ui.Box(c).Size(cw, cardStripH).Shrink(0).Radius(rr(6)).Clip().Center().Background(k.track).Border(1, k.fg.Alpha(0.06)).PassThrough()
			last := rest > 0 && i == len(ws)-1
			cell.Children(func() {
				if img := a.thumb(files[i]); img != nil {
					iw, ih := ui.ImageSize(img)
					s := max(cw/max(float32(iw), 1), cardStripH/max(float32(ih), 1))
					ui.Image(c, img).Size(float32(iw)*s, float32(ih)*s).Shrink(0)
				}
				if last { // 这一格和后面没列出的都算进 +N
					ui.Box(c).Absolute().Left(0).Top(0).Right(0).Bottom(0).Background(ui.RGBA(0, 0, 0, 0.5)).Center().PassThrough().
						Children(func() { text(c, "+"+itoa(rest+1), 10.5, 14, 600, ui.RGB(255, 255, 255)) })
				}
			})
		}
	})
}

// aliasHit：一张卡的别名占位命中数缓存（原文 + 字典不变就不重扫；字典按长度 + 首元素地址认同一份）。
type aliasHit struct {
	text string
	dict *store.AliasEntity
	dn   int
	n    int
}

// aliasCount：卡里命中的别名占位数。列表逐帧逐卡都要问（页脚是否显示、操作条按钮数），正则全文扫描只在原文或字典变了时做。
func (a *app) aliasCount(n store.Note) int {
	var dict []store.AliasEntity
	a.store.View(func(s *store.Settings) { dict = s.AliasEntities }) // 只取切片头：同 Settings() 复制出来的一样共用底层数组
	if len(dict) == 0 || n.Text == "" {
		return 0
	}
	if a.aliasHits == nil {
		a.aliasHits = map[string]aliasHit{}
	}
	if h, ok := a.aliasHits[n.ID]; ok && h.text == n.Text && h.dict == &dict[0] && h.dn == len(dict) {
		return h.n
	}
	c := core.AliasOccurrences(n.Text, dict)
	a.aliasHits[n.ID] = aliasHit{text: n.Text, dict: &dict[0], dn: len(dict), n: c}
	return c
}
