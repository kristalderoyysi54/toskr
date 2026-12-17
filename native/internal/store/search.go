package store

import (
	"strings"
	"time"
	"unicode/utf8"
)

// SearchQuery：搜索框里的过滤词（空格分隔，可与普通文字混写）：
// app:名字（来源应用）、#标签、已发送 / 未发送、本周（本周一起捕获的）、有图。其余词拼回成 Text 做全文包含匹配。
type SearchQuery struct {
	Text  string
	App   string
	Tags  []string
	Sent  int // 1 已发送 / -1 未发送 / 0 不限
	Week  bool
	Image bool
}

// ParseSearch 拆出过滤词；只写了前缀（「app:」「#」）的词按普通文字处理。
func ParseSearch(q string) SearchQuery {
	var sq SearchQuery
	var free []string
	for _, f := range strings.Fields(q) {
		lf := strings.ToLower(f)
		switch {
		case strings.HasPrefix(lf, "app:") && len(lf) > 4:
			sq.App = lf[4:]
		case strings.HasPrefix(f, "#") && len(f) > 1:
			sq.Tags = append(sq.Tags, lf[1:])
		case f == "已发送":
			sq.Sent = 1
		case f == "未发送":
			sq.Sent = -1
		case f == "本周":
			sq.Week = true
		case f == "有图":
			sq.Image = true
		default:
			free = append(free, f)
		}
	}
	sq.Text = strings.Join(free, " ")
	return sq
}

// SearchFreeText：搜索词里的普通文字部分（命中高亮用）。
func SearchFreeText(q string) string { return ParseSearch(q).Text }

// Search 按搜索框内容过滤（空 = 全部）。
func Search(notes []Note, q string) []Note { return SearchAt(notes, q, time.Now()) }

// SearchAt 同 Search，「本周」按 now 所在周（周一 0 点起）算。
func SearchAt(notes []Note, q string, now time.Time) []Note {
	if strings.TrimSpace(q) == "" {
		return notes
	}
	sq := ParseSearch(q)
	text := strings.ToLower(sq.Text)
	wd := (int(now.Weekday()) + 6) % 7 // 周一 = 0
	y, m, d := now.Date()
	week := time.Date(y, m, d-wd, 0, 0, 0, 0, now.Location())
	var out []Note
	for _, n := range notes {
		switch {
		case text != "" && !strings.Contains(strings.ToLower(n.Text), text) && !strings.Contains(strings.ToLower(n.SourceApp), text) &&
			!strings.Contains(strings.ToLower(n.Title), text) && !strings.Contains(strings.ToLower(n.LinkTitle), text) && // 自定义标题、链接卡网页标题
			!strings.Contains(strings.ToLower(n.OCRText()), text): // 图片里识别出的字也算
		case sq.App != "" && !strings.Contains(strings.ToLower(n.SourceApp), sq.App):
		case sq.Sent == 1 && n.SendCount == 0, sq.Sent == -1 && n.SendCount > 0:
		case sq.Week && n.CreatedAt.Before(week):
		case sq.Image && len(n.MediaFiles()) == 0:
		case !hasTags(n.Tags, sq.Tags):
		default:
			out = append(out, n)
		}
	}
	return out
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
