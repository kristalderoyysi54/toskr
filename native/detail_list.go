package main

import (
	"cmp"
	"slices"
	"strconv"
	"strings"

	"github.com/egoist/mygo/ui/editor"
)

// 编辑时调列表的层级：Tab 往里一级，⇧Tab 往外一级，下级跟着走；数字编号按新的一级接着数。
// 一级有多宽看它挂在谁下面：「- 」两格、「1. 」三格，那一级已经有别的项就和它们对齐。回车续记号是编辑框自带的。

// shift：把选区碰到的列表项往里（dir = 1）或往外（-1）挪一级，返回要改的几处；ok = 选区里有列表项（可能挪不动）。
func (d *liveDoc) shift(sels []editor.Selection, dir int) (edits []editor.Edit, ok bool) {
	var rows []int
	for _, s := range sels {
		lo, hi := min(s.Anchor, s.Head), max(s.Anchor, s.Head)
		first, last := d.lineOf(lo), d.lineOf(hi)
		if last > first && hi == d.lines[last].at { // 选到下一行行首，那一行不算
			last--
		}
		for i := first; i <= last; i++ {
			rows = append(rows, i)
		}
	}
	slices.Sort(rows)

	inds, nums := map[int]int{}, map[int]int{} // 挪过的几行现在的缩进、编号
	ind := func(i int) int {
		if n, ok := inds[i]; ok {
			return n
		}
		return d.lines[i].t.indent
	}
	num := func(i int) int { // 0 = 不是数字编号
		if n, ok := nums[i]; ok {
			return n
		}
		n, _ := strconv.Atoi(strings.TrimRight(d.lines[i].item, ".)"))
		return n
	}
	item := func(i int) bool { return d.lines[i].kind == liveItem }
	same := func(i, j int) bool { // 第 j 行和第 i 行在同一个列表里
		return j >= 0 && j < len(d.lines) && (item(j) || d.lines[j].kind == liveMore) && d.lines[j].t.quote == d.lines[i].t.quote
	}
	done := -1
	for _, i := range rows {
		if i <= done || !item(i) {
			continue
		}
		ok = true
		from, to := ind(i), 0
		if dir > 0 {
			to = from
			for j, inner := i-1, 0; same(i, j); j-- {
				if at := ind(j); !item(j) {
					continue
				} else if at > from { // 上一项的下级
					if inner == 0 || at < inner {
						inner = at
					}
					continue
				} else if from < at+2 { // 上一项：挂到它下面，和已有的下级对齐
					to = cmp.Or(inner, at+len(d.lines[j].item)+1)
				}
				break
			}
		} else {
			for j := i - 1; same(i, j); j-- {
				if item(j) && ind(j)+2 <= from { // 上级
					to = ind(j)
					break
				}
			}
		}
		for done = i; same(i, done+1) && ind(done+1) > from; done++ {
			if to != from {
				inds[done+1] = max(0, ind(done+1)+to-from)
			}
		}
		if to == from {
			continue
		}
		inds[i] = to
		if num(i) > 0 {
			n := 1
			for j := i - 1; same(i, j) && (!item(j) || ind(j) >= to); j-- {
				if item(j) && ind(j) == to {
					n = num(j) + 1
					break
				}
			}
			nums[i] = n
		}
	}
	for i := range d.lines {
		l := &d.lines[i]
		if n, ok := inds[i]; ok {
			s := d.raw[i][l.t.inner:]
			ws := s[:len(s)-len(strings.TrimLeft(s, " \t"))]
			if was, at := len(ws), l.at+l.t.inner; strings.Contains(ws, "\t") {
				edits = append(edits, editor.Edit{Start: at, End: at + was, Text: strings.Repeat(" ", n)})
			} else if n != was {
				edits = append(edits, editor.Edit{Start: at, End: at + max(0, was-n), Text: strings.Repeat(" ", max(0, n-was))})
			}
		}
		if n, ok := nums[i]; ok && itoa(n) != l.item[:len(l.item)-1] {
			edits = append(edits, editor.Edit{Start: l.at + l.t.mark, End: l.at + l.t.end - 1, Text: itoa(n)})
		}
	}
	return edits, ok
}

// listTab：Tab / ⇧Tab；选区里没有列表项返回 false，编辑框照常插入或去掉缩进。
func (e *draftEd) listTab(dir int) bool {
	edits, ok := e.doc.shift(e.st.Selections(), dir)
	if len(edits) > 0 {
		e.st.Buffer.Edit(edits...)
	}
	return ok
}

// listOut：光标在一个空的下级项里，回车退回上一级，不直接变成空行。
func (e *draftEd) listOut() bool {
	s := e.st.Selection()
	if s.Anchor != s.Head {
		return false
	}
	l := &e.doc.lines[e.doc.lineOf(s.Head)]
	return l.kind == liveItem && l.depth > 0 && s.Head == l.end && l.t.body == l.end-l.at && e.listTab(-1)
}
