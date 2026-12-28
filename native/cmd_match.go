package main

import (
	"slices"
	"strings"

	"github.com/toskr/native/internal/store"
)

// ⌘K 里怎么算搜到、谁排前面。
//
// 按空格拆成词，每个词都要在名字、别名或组名里。中文不打空格也能拆（深色主题 = 深色 + 主题）：从左往右取对得上的最长一段。
// 两个字以上的段在哪里都算；单个字只认名字里的，而且至少有一段超过一个字，免得碰巧有同一个字就算。
// 只对上组名不算（「设置」不把每个设置页都列出来）。

const (
	cmdSame   = iota // 和名字一样
	cmdStarts        // 名字以它开头
	cmdHolds         // 名字里有它
	cmdSplit         // 拆成几段，都在名字里
	cmdNear          // 有的段在别名或组名里

	cmdSetAfter = 5 // 设置页和开关排在动作后面（和名字一样的除外）：搜「截图」先给截图，再给它的设置
)

// 开头的这些词可以不管：「打开最近删除」就是「最近删除」。开关上「关闭」也不管，它只有切换一个动作。
var (
	cmdVerbs    = []string{"打开", "切换到", "切换", "切到", "开启", "进入", "open ", "show ", "go to ", "switch to ", "turn on "}
	cmdOffVerbs = []string{"关闭", "关掉", "停用", "turn off ", "disable ", "enable "}
)

func cmdBare(q string, verbs []string) string {
	for _, v := range verbs {
		if rest, ok := strings.CutPrefix(q, v); ok && strings.TrimSpace(rest) != "" {
			return strings.TrimSpace(rest)
		}
	}
	return q
}

// cmdTarget：一条命令拿来比的几样，都是小写。
type cmdTarget struct {
	name, group string
	alias       []string
}

func cmdAliasOf(id string) string {
	words, ok := cmdAlias[id]
	if i := strings.LastIndexByte(id, '-'); !ok && i > 0 {
		words = cmdAlias[id[:i]]
	}
	return words
}

// aliased：w 是某个别名的开头。一个字母会命中一大片，把要找的卡片挤到下面，不算。
func (t cmdTarget) aliased(w string) bool {
	return len([]rune(w)) >= 2 && slices.ContainsFunc(t.alias, func(x string) bool { return strings.HasPrefix(x, w) })
}

func (t cmdTarget) has(w string) bool {
	return strings.Contains(t.name, w) || t.aliased(w) || len([]rune(w)) >= 2 && strings.Contains(t.group, w)
}

// pieces：一个词对上的几段，对不上为 nil。
func (t cmdTarget) pieces(w string) (out []string) {
	if t.has(w) {
		return []string{w}
	}
	rs := []rune(w)
	if len(rs) < 3 || !slices.ContainsFunc(rs, isHan) {
		return nil
	}
	long := false
	for len(rs) > 0 {
		n := len(rs)
		for ; n > 0 && !(t.has(string(rs[:n])) && (n > 1 || strings.Contains(t.name, string(rs[:1])))); n-- {
		}
		if n == 0 {
			return nil
		}
		out, rs, long = append(out, string(rs[:n])), rs[n:], long || n > 1
	}
	if !long {
		return nil
	}
	return out
}

func (t cmdTarget) rank(q string) (rank int, parts []string, ok bool) {
	switch {
	case t.name == q:
		return cmdSame, []string{q}, true
	case strings.HasPrefix(t.name, q):
		return cmdStarts, []string{q}, true
	case strings.Contains(t.name, q):
		return cmdHolds, []string{q}, true
	}
	rank = cmdSplit
	for _, w := range strings.Fields(q) {
		ps := t.pieces(w)
		if ps == nil {
			return 0, nil, false
		}
		for _, p := range ps {
			if in := strings.Contains(t.name, p); in || t.aliased(p) {
				ok = true
				if in {
					continue
				}
			}
			rank = cmdNear
		}
		parts = append(parts, ps...)
	}
	return rank, parts, ok
}

// cmdFilter：留下对得上 q（小写）的，最像的在前，一样像的保持原来的先后。
func cmdFilter(pool []cmdItem, q string) []cmdItem {
	type hit struct {
		it   cmdItem
		rank int
	}
	var hits []hit
	for _, it := range pool {
		t := cmdTarget{strings.ToLower(it.label), strings.ToLower(tr(it.group)), strings.Fields(strings.ToLower(cmpOr(it.alias, cmdAliasOf(it.id))))}
		bare := cmdBare(q, cmdVerbs)
		if it.on != nil {
			bare = cmdBare(bare, cmdOffVerbs)
		}
		rank, marks, ok := t.rank(q)
		if bare != q {
			if r, m, yes := t.rank(bare); yes && (!ok || r < rank) {
				rank, marks, ok = r, m, true
			}
		}
		if !ok {
			continue
		}
		if rank != cmdSame && it.group == "设置" {
			rank += cmdSetAfter
		}
		it.marks = marks
		hits = append(hits, hit{it, rank})
	}
	slices.SortStableFunc(hits, func(x, y hit) int { return x.rank - y.rank })
	out := make([]cmdItem, len(hits))
	for i, h := range hits {
		out[i] = h.it
	}
	return out
}

// cmdFinds：卡片、任务——每个词都在标题或正文里。有词只按拼音对得上标题时 spelt 为真，排在文字命中后面。
func cmdFinds(words []string, head, body string) (ok, spelt bool) {
	head, low := strings.ToLower(head), ""
	for _, w := range words {
		if strings.Contains(head, w) {
			continue
		}
		if low == "" { // 正文可能很长，用到才转小写
			low = strings.ToLower(body)
		}
		if strings.Contains(low, w) {
			continue
		}
		if !store.Spells(head, w) {
			return false, false
		}
		spelt = true
	}
	return true, spelt
}

const cmdHeadRunes = 22 // 标题一行大约放得下几个字，再往后就看不见了

// cmdSnippet：词在正文里命中时，取那一句写在标题下面。标题上已经看得见的词不算，都看得见就不写。
func cmdSnippet(label, body string, words []string) string {
	head := strings.ToLower(runesPrefix(label, cmdHeadRunes))
	rest := slices.DeleteFunc(slices.Clone(words), func(w string) bool { return strings.Contains(head, w) })
	if len(rest) == 0 {
		return ""
	}
	return searchSnippet(body, strings.Join(rest, " "), 8, 60)
}
