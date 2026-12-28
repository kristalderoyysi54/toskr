package main

import "github.com/toskr/native/internal/store"

// 阅读时直接点勾选框：把原文里那一项的 [ ] 改成 [x]（或反过来），别的字不动。

// tickRun：连着点勾选框。气泡还在时点下一项，接着在同一条里数；以前的版本整串只存一份。
type tickRun struct {
	last, said string     // 上次点完的正文、气泡上的字：对不上 = 中间改过别的，或气泡已经换成别的
	before     store.Note // 气泡的「撤销」恢复到这里
	gen        int        // 气泡的代次
}

// tickTask：at 是方括号里那个字在原文里的位置。
func (a *app) tickTask(id string, at int) {
	n, ok := a.store.Note(id)
	r := []rune(n.Text)
	if !ok || at < 1 || at+1 >= len(r) || r[at-1] != '[' || r[at+1] != ']' {
		return
	}
	said := trAs("已勾选", "Checked")
	if r[at] == ' ' {
		r[at] = 'x'
	} else {
		r[at], said = ' ', trAs("已取消勾选", "Unchecked")
	}
	t := &a.detail.tick
	run := t.last != "" && t.last == n.Text
	same := run && t.gen == a.hudGen && t.said == a.hudText
	if !same {
		t.before = n
	}
	_ = a.store.Update(id, string(r))
	after, _ := a.store.Note(id)
	if after.Text == n.Text { // 没写进去
		return
	}
	if !run {
		a.keepVersion(id, n, store.WhyEdit)
	}
	if k := ticked(t.before.Text, after.Text); k > 1 {
		said = trn("已改 %d 个勾选框", k)
	}
	before := t.before
	undo := func() { a.restoreEdited(before) }
	if same {
		a.hudRetext(said, undo)
	} else {
		a.showHUDUndo("ok", said, undo)
	}
	t.last, t.said, t.gen = after.Text, said, a.hudGen
	a.reload()
}

// ticked：两份只差勾选的正文之间，有几个勾选框不一样。
func ticked(x, y string) int {
	a, b, n := []rune(x), []rune(y), 0
	for i := range min(len(a), len(b)) {
		if a[i] != b[i] {
			n++
		}
	}
	return n
}
