package store

import (
	"strings"
	"sync"
	"time"
	"unicode"
	"unicode/utf8"
)

// SearchQuery：搜索框里的过滤词（空格分隔，可与普通文字混写）：
// app:名字（来源应用）、#标签、已发送 / 未发送、本周（本周一起捕获的）、今天 / 昨天、有图、链接、代码。
// 其余的词各自匹配（可以分别落在正文、标题、来源、标签里），全部命中才算；加引号的按整句。
type SearchQuery struct {
	Text  string   // 普通文字拼回一句（按分组名找时用）
	Words []string // 普通文字的各个词，小写
	App   string
	Tags  []string
	Sent  int // 1 已发送 / -1 未发送 / 0 不限
	Week  bool
	Day   int // 1 今天 / 2 昨天 / 0 不限
	Image bool
	Link  bool // 链接卡；正文里写着「链接」的也算，免得这两个字搜不了
	Code  bool // 同上，代码
}

// SearchTokens 按空格把搜索词拆开；写在词头或 app: 后面的引号里，空格不拆。词保持原样（带引号），拼回去就是原来的搜索词。
func SearchTokens(q string) []string {
	var out []string
	var cur []rune
	quoted := false
	flush := func() {
		if len(cur) > 0 {
			out = append(out, string(cur))
		}
		cur, quoted = cur[:0], false
	}
	for _, r := range q {
		switch {
		case quoted:
			if cur = append(cur, r); isQuote(r) {
				flush()
			}
		case unicode.IsSpace(r):
			flush()
		default:
			quoted = isQuote(r) && (len(cur) == 0 || strings.EqualFold(string(cur), "app:"))
			cur = append(cur, r)
		}
	}
	flush()
	return out
}

func isQuote(r rune) bool { return r == '"' || r == '“' || r == '”' }

func unquote(s string) string { return strings.TrimSpace(strings.TrimFunc(s, isQuote)) }

// ParseSearch 拆出过滤词；只写了一个「#」的按普通文字处理。
func ParseSearch(q string) SearchQuery {
	var sq SearchQuery
	var free []string
	for _, f := range SearchTokens(q) {
		lf := strings.ToLower(f)
		if first, _ := utf8.DecodeRuneInString(f); isQuote(first) {
			if w := unquote(f); w != "" {
				free = append(free, w)
				sq.Words = append(sq.Words, strings.ToLower(w))
			}
			continue
		}
		switch {
		case strings.HasPrefix(lf, "app:"): // 只打了「app:」：还在挑应用，不收窄
			sq.App = unquote(lf[4:])
		case strings.HasPrefix(f, "#") && len(f) > 1:
			sq.Tags = append(sq.Tags, lf[1:])
		case f == "已发送":
			sq.Sent = 1
		case f == "未发送":
			sq.Sent = -1
		case f == "本周":
			sq.Week = true
		case f == "今天":
			sq.Day = 1
		case f == "昨天":
			sq.Day = 2
		case f == "有图":
			sq.Image = true
		case f == "链接":
			sq.Link = true
		case f == "代码":
			sq.Code = true
		default:
			free = append(free, f)
			sq.Words = append(sq.Words, lf)
		}
	}
	sq.Text = strings.Join(free, " ")
	return sq
}

// SearchFreeText：搜索词里的普通文字部分（命中高亮用）。
func SearchFreeText(q string) string { return ParseSearch(q).Text }

// SearchMarks：要在结果里标出来的词（小写）。
func SearchMarks(q string) []string {
	sq := ParseSearch(q)
	if sq.Link {
		sq.Words = append(sq.Words, "链接")
	}
	if sq.Code {
		sq.Words = append(sq.Words, "代码")
	}
	return sq.Words
}

// Search 按搜索框内容过滤（空 = 全部）。
func Search(notes []Note, q string) []Note { return SearchAt(notes, q, time.Now()) }

// SearchAt 同 Search，「本周」按 now 所在周（周一 0 点起）算。
func SearchAt(notes []Note, q string, now time.Time) []Note {
	hits, _ := SearchRanked(notes, q, now)
	return hits
}

// SearchRanked 同 SearchAt。文字命中的在前（exact 条），有词只按拼音对得上的接在后面，各自保持原来的顺序。
func SearchRanked(notes []Note, q string, now time.Time) (hits []Note, exact int) {
	if strings.TrimSpace(q) == "" {
		return notes, len(notes)
	}
	return search(notes, ParseSearch(q), now)
}

// SearchFilters 只按过滤词（app: / #标签 / 已发送…）过滤，不看普通文字：分组名命中搜索词时用它列出整组。
func SearchFilters(notes []Note, q string) []Note {
	sq := ParseSearch(q)
	sq.Words = nil
	hits, _ := search(notes, sq, time.Now())
	return hits
}

func search(notes []Note, sq SearchQuery, now time.Time) (hits []Note, exact int) {
	wd := (int(now.Weekday()) + 6) % 7 // 周一 = 0
	y, m, d := now.Date()
	week := time.Date(y, m, d-wd, 0, 0, 0, 0, now.Location())
	today, yesterday := time.Date(y, m, d, 0, 0, 0, 0, now.Location()), time.Date(y, m, d-1, 0, 0, 0, 0, now.Location())
	var at, spelt []int
	for i := range notes {
		n := &notes[i]
		ok, byPinyin := hasWords(n, sq.Words)
		switch {
		case !ok:
		case sq.App != "" && !strings.Contains(strings.ToLower(n.SourceApp), sq.App):
		case sq.Sent == 1 && n.SendCount == 0, sq.Sent == -1 && n.SendCount > 0:
		case sq.Week && n.CreatedAt.Before(week):
		case sq.Day == 1 && n.CreatedAt.Before(today), sq.Day == 2 && (n.CreatedAt.Before(yesterday) || !n.CreatedAt.Before(today)):
		case sq.Image && len(n.MediaFiles()) == 0:
		case sq.Link && n.Kind != "link" && !folded(n).has("链接"):
		case sq.Code && n.Kind != "code" && n.CodeLang == "" && !folded(n).has("代码"):
		case !hasTags(n.Tags, sq.Tags):
		case byPinyin:
			spelt = append(spelt, i)
		default:
			at = append(at, i)
		}
	}
	return take(notes, append(at, spelt...)), len(at)
}

// hasWords：搜索词是不是每个都对得上；byPinyin：有的词文字里没有，是按拼音对上的。
func hasWords(n *Note, words []string) (ok, byPinyin bool) {
	if len(words) == 0 {
		return true, false
	}
	f := folded(n)
	for _, w := range words {
		if f.has(w) {
			continue
		}
		if !n.spells(w) {
			return false, false
		}
		byPinyin = true
	}
	return true, byPinyin
}

// InSection 从 notes 里挑出一个分组的（保持顺序）。
func InSection(notes []Note, section string) []Note {
	var at []int
	for i := range notes {
		if notes[i].Section == section {
			at = append(at, i)
		}
	}
	return take(notes, at)
}

// take 取出 at 里的这几条。Note 很大：先记下标，再一次拷到位，不边挑边扩容反复搬。
func take(notes []Note, at []int) []Note {
	if len(at) == 0 {
		return nil
	}
	out := make([]Note, len(at))
	for k, i := range at {
		out[k] = notes[i]
	}
	return out
}

// fold 是一条笔记能被搜到的文字，转成小写后的样子：正文、来源应用、自定义标题、链接卡网页标题、来源网页标题、图片里识别出的字、标签、图片说明。
// src 是转之前的原文：和现在的对得上才用，不用管笔记是在哪里被改的（没改过时两边是同一份字符串，比较不逐字看）。
type fold struct {
	src [5]string
	ocr *ImageText
	img string // OCR 只对识别时的那张图有效
	tag string // 标签、图片说明（多数卡没有）
	low [7]string
}

// folds：搜索框每打一个字都要全文比一遍，几千条每次重转小写要好几毫秒，所以按 ID 记着。
var folds = struct {
	sync.Mutex
	m map[string]*fold
}{m: map[string]*fold{}}

const maxFolds = 20000 // 删掉的笔记会留在里面：太多就清空重来

func folded(n *Note) *fold {
	src := [5]string{n.Text, n.SourceApp, n.Title, n.LinkTitle, n.pageTitle()}
	tag := tagText(n)
	folds.Lock()
	defer folds.Unlock()
	if f := folds.m[n.ID]; f != nil && f.src == src && f.ocr == n.OCR && f.img == n.ImageFile && f.tag == tag {
		return f
	}
	if len(folds.m) >= maxFolds {
		clear(folds.m)
	}
	f := &fold{src: src, ocr: n.OCR, img: n.ImageFile, tag: tag}
	for i, v := range src {
		f.low[i] = strings.ToLower(v)
	}
	f.low[5] = strings.ToLower(n.OCRText())
	f.low[6] = strings.ToLower(tag)
	folds.m[n.ID] = f
	return f
}

// pageTitle：卡片上写着的来源网页标题。剪贴里的文字条目只写站点名，不算——搜到了也看不出为什么。
func (n *Note) pageTitle() string {
	if n.SourceURL == "" || n.Section == SectionClipboard && n.Kind != "image" {
		return ""
	}
	return n.SourceTitle
}

// FoldAll 把 notes 的小写都先转好。打开搜索框时在后台调，第一个字也不用等。
func FoldAll(notes []Note) {
	for i := range notes {
		folded(&notes[i])
	}
}

// tagText：标签和图片说明，一行一个。
func tagText(n *Note) string {
	if len(n.Tags) == 0 && len(n.ImageAlts) == 0 && len(n.Blocks) == 0 {
		return ""
	}
	return strings.Join(append(n.Tags[:len(n.Tags):len(n.Tags)], n.AltTexts()...), "\n")
}

// AltTexts：这条笔记里写了说明的图片，各自的说明。
func (n Note) AltTexts() (out []string) {
	for _, f := range n.MediaFiles() {
		if s := n.AltOf(f); s != "" {
			out = append(out, s)
		}
	}
	return
}

func (f *fold) has(q string) bool {
	for _, v := range f.low {
		if strings.Contains(v, q) {
			return true
		}
	}
	return false
}

func hasTags(have, want []string) bool {
	for _, w := range want {
		ok := false
		for _, h := range have {
			if strings.EqualFold(h, w) {
				ok = true
				break
			}
		}
		if !ok {
			return false
		}
	}
	return true
}

// TagCounts：各标签挂在几张卡上（不含剪贴板），顺序同 AllTags。
func TagCounts(notes []Note) map[string]int {
	out := map[string]int{}
	for _, n := range notes {
		if n.Section == SectionClipboard {
			continue
		}
		for _, t := range n.Tags {
			out[t]++
		}
	}
	return out
}

// SimilarNote：在 notes 里找与 n 几乎相同的另一张文字卡（字的二元组 Dice 系数 ≥ 0.85，长度相差不超过 20%）。
// 只比没有图片的未完成卡，跳过剪贴板与 n 自己；太短的（< 12 字）不比，免得「好的」之类误报。
func SimilarNote(notes []Note, n Note) (Note, bool) {
	if !plainText(n) {
		return Note{}, false
	}
	nl := utf8.RuneCountInString(n.Text)
	if nl < 12 || nl > 4000 {
		return Note{}, false
	}
	var grams map[[2]rune]int
	best, bestScore := Note{}, 0.0
	for _, o := range notes {
		if o.ID == n.ID || o.Done || o.Section == SectionClipboard || !plainText(o) {
			continue
		}
		ol := utf8.RuneCountInString(o.Text)
		if ol < 12 || float64(min(nl, ol))/float64(max(nl, ol)) < 0.8 {
			continue
		}
		if grams == nil {
			grams = bigrams(n.Text)
		}
		if s := dice(grams, bigrams(o.Text)); s >= 0.85 && s > bestScore {
			best, bestScore = o, s
		}
	}
	return best, bestScore > 0
}

func plainText(n Note) bool {
	return (n.Kind == "" || n.Kind == "text") && len(n.MediaFiles()) == 0 && strings.TrimSpace(n.Text) != ""
}

// bigrams：去掉空白后相邻两字的计数（大小写不敏感）。
func bigrams(s string) map[[2]rune]int {
	var rs []rune
	for _, r := range strings.ToLower(s) {
		if r != ' ' && r != '\n' && r != '\t' && r != '\r' {
			rs = append(rs, r)
		}
	}
	out := make(map[[2]rune]int, len(rs))
	for i := 1; i < len(rs); i++ {
		out[[2]rune{rs[i-1], rs[i]}]++
	}
	return out
}

func dice(a, b map[[2]rune]int) float64 {
	na, nb, common := 0, 0, 0
	for g, c := range a {
		na += c
		common += min(c, b[g])
	}
	for _, c := range b {
		nb += c
	}
	if na+nb == 0 {
		return 0
	}
	return 2 * float64(common) / float64(na+nb)
}
