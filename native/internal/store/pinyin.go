package store

import (
	_ "embed"
	"slices"
	"strings"
	"sync"
	"unicode"
	"unicode/utf8"
)

// 按拼音找汉字：笔记 = biji / bj / bji。规则照 Quiet 的 spell.rs（github.com/s1dashu/quiet-md，MIT，
// Copyright (c) 2026 s1dashu）：从某个字的开头起，每个字打全读音或只打首字母，最后一个字打到一半也算；
// 字母数字按原样对，空格跳过；两个字母起。和它不同的是多音字每个读音都算，不然搜 yinhang 找不到「银行」。

//go:embed pinyin.txt
var pinyinFile string

const (
	hanFirst, hanLast = 0x4E00, 0x9FFF
	spellRunes        = 60 // 标题、首行只看前 60 个字
	spellWord         = 40 // 比这还长的词不是在打拼音
)

type pinyinTable struct {
	set   [hanLast - hanFirst + 1]uint16 // 每个汉字是哪一组读音（sets 的下标，0 = 没有）
	sets  []string                       // 一组读音：「hang,heng,xing」
	first []uint32                       // 这组读音有哪几种首字母（一位一个字母）
}

var pinyins = sync.OnceValue(func() *pinyinTable {
	t := &pinyinTable{sets: []string{""}, first: []uint32{0}}
	for line := range strings.Lines(pinyinFile) {
		if set, chars, ok := strings.Cut(strings.TrimSpace(line), "\t"); ok && line[0] != '#' {
			for _, r := range chars {
				t.set[r-hanFirst] = uint16(len(t.sets))
			}
			first := uint32(0)
			for w := range strings.SplitSeq(set, ",") {
				first |= 1 << (w[0] - 'a')
			}
			t.sets, t.first = append(t.sets, set), append(t.first, first)
		}
	}
	return t
})

// lower：字母数字的小写；别的字符给 0，和什么都对不上。
func lower(r rune) byte {
	if r >= utf8.RuneSelf {
		return 0
	}
	return byte(unicode.ToLower(r))
}

func isHan(r rune) bool { return r >= hanFirst && r <= hanLast }

// spellable：w 是不是在打拼音：小写字母和数字，两个字以上，至少有一个字母。
func spellable(w string) bool {
	letter := false
	for i := range len(w) {
		switch c := w[i]; {
		case c >= 'a' && c <= 'z':
			letter = true
		case c < '0' || c > '9':
			return false
		}
	}
	return letter && len(w) >= 2 && len(w) <= spellWord
}

// SpellAt：拼音 w 在 s 里对上的第一处的起止字节；对不上 from = -1。
func SpellAt(s, w string) (from, to int) {
	if !spellable(w) {
		return -1, -1
	}
	t := pinyins()
	at := uint64(1)              // 第 p 位：w 的前 p 个字母已经对上了
	var start [spellWord + 1]int // 对到第 p 个字母的那一处，是从 s 的哪里开始的
	n := 0
	for i, r := range s {
		if n++; n > spellRunes {
			break
		}
		if unicode.IsSpace(r) {
			continue
		}
		k := uint16(0)
		if isHan(r) {
			k = t.set[r-hanFirst]
		}
		if at == 1 && (k == 0 && lower(r) != w[0] || k > 0 && (w[0] < 'a' || t.first[k]&(1<<(w[0]-'a')) == 0)) {
			continue // 前面没有对到一半的，这个字又起不了头：多数字在这里就过去了
		}
		set := t.sets[k]
		end := i + utf8.RuneLen(r)
		start[0] = i
		var next uint64
		begin := start
		for p := range len(w) {
			if at&(1<<p) == 0 {
				continue
			}
			rest := w[p:]
			step := func(k int) { next |= 1 << (p + k); begin[p+k] = start[p] }
			if set == "" {
				if lower(r) == rest[0] {
					step(1)
				}
				continue
			}
			for word := range strings.SplitSeq(set, ",") {
				if strings.HasPrefix(word, rest) {
					return start[p], end
				}
				if strings.HasPrefix(rest, word) {
					step(len(word))
				}
				if word[0] == rest[0] {
					step(1)
				}
			}
		}
		if next&(1<<len(w)) != 0 && strings.ContainsFunc(s[begin[len(w)]:end], isHan) { // 全是字母的不算，那是文字命中
			return begin[len(w)], end
		}
		at, start = next&^(1<<len(w))|1, begin
	}
	return -1, -1
}

// Spells：按拼音能不能在 s 里找到 w。
func Spells(s, w string) bool {
	from, _ := SpellAt(s, w)
	return from >= 0
}

// SpellName：这张卡认拼音的那一行：标题，没有就取网页标题、首行。
func SpellName(n *Note) string {
	if s := cmp(strings.TrimSpace(n.Title), strings.TrimSpace(n.LinkTitle)); s != "" {
		return s
	}
	s, _, _ := strings.Cut(strings.TrimSpace(n.Text), "\n")
	return s
}

// spells：按拼音能不能从这张卡里找到 w。只看标题（首行）、来源和标签，不看正文。
func (n *Note) spells(w string) bool {
	if !spellable(w) {
		return false
	}
	return Spells(SpellName(n), w) || Spells(n.SourceApp, w) || slices.ContainsFunc(n.Tags, func(t string) bool { return Spells(t, w) })
}

// WithSpelled 把 names 里按拼音对上的那几个字补进搜索词（加引号的词），标色、取摘要时和打汉字一样：zb → zb "周报"。
func WithSpelled(q string, names ...string) string {
	for _, w := range SearchMarks(q) {
		for _, s := range names {
			if from, to := SpellAt(s, w); from >= 0 && !strings.Contains(strings.ToLower(s), w) {
				q += ` "` + s[from:to] + `"`
				break
			}
		}
	}
	return q
}
