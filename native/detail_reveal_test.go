package main

import (
	"testing"
	"unicode/utf8"

	"github.com/toskr/native/internal/store"
)

// 编辑器随内容长高、外层滚动区不跟光标：面板添加进来（光标落在新内容之后）要把外层滚到露出光标；
// 进编辑那帧不滚（光标虽在末尾，点「编辑」不该跳到底）；用户自己滚走、光标没动时不拉回。
func TestDetailEditRevealsCaretAfterInsert(t *testing.T) {
	a, _ := testApp(t, longDoc())
	n := a.store.Notes()[0]
	dt := detailTester(t, a, n)
	a.enterDetailEdit(n)
	settle := func() {
		for range 30 {
			dt.Advance(50_000_000)
			dt.Frame()
		}
	}
	settle()
	if a.detail.scroll.Y != 0 || a.detail.scroll.MaxY < 300 {
		t.Fatalf("进编辑不应滚动 scroll=%v max=%v", a.detail.scroll.Y, a.detail.scroll.MaxY)
	}
	a.insertWithUndo(n.ID, "新复制的一段", nil, false)
	settle()
	if end := utf8.RuneCountInString(a.detail.text); a.detail.editRange != [2]int{end, end} {
		t.Fatalf("光标应在末尾 %v / %d", a.detail.editRange, end)
	}
	if y, max := a.detail.scroll.Y, a.detail.scroll.MaxY; y < max-120 {
		t.Fatalf("添加后应滚到底部露出光标 scroll=%v max=%v", y, max)
	}
	a.detail.scroll.Y = 0 // 用户滚回顶部看前文
	settle()
	if a.detail.scroll.Y != 0 {
		t.Fatalf("光标没动时不应把视图拉回 scroll=%v", a.detail.scroll.Y)
	}
	dt.Type("x") // 光标在末尾、视图在顶部时继续打字：跟到光标
	settle()
	if y, max := a.detail.scroll.Y, a.detail.scroll.MaxY; y < max-120 {
		t.Fatalf("打字后应滚回光标处 scroll=%v max=%v", y, max)
	}
}

// 图文卡块编辑：添加进当前文字块的光标处后滚到光标；当前块是图片（没有文字光标）时追加在末尾，外层直接到底。
func TestDetailBlocksEditRevealsInsert(t *testing.T) {
	a, _ := testApp(t, longDoc())
	n := a.store.Notes()[0]
	dt := detailTester(t, a, n)
	a.enterDetailEdit(n)
	doc := longDoc()
	end := utf8.RuneCountInString(doc)
	a.detail.blocks = []store.ContentBlock{{Type: "text", Text: doc}, {Type: "image", File: "x.png"}, {Type: "text", Text: "尾段"}}
	a.detail.blkSet = [3]int{1, end, end}
	settle := func() {
		for range 30 {
			dt.Advance(50_000_000)
			dt.Frame()
		}
	}
	settle()
	if a.detail.scroll.Y != 0 {
		t.Fatalf("进编辑定位光标不应滚动 scroll=%v", a.detail.scroll.Y)
	}
	a.insertIntoDraft(n.ID, "新复制的一段", nil)
	settle()
	if y := a.detail.scroll.Y; y < 1500 || y >= a.detail.scroll.MaxY-1 {
		t.Fatalf("应滚到第一块末尾的光标处（不到底）scroll=%v max=%v", y, a.detail.scroll.MaxY)
	}
	a.detail.blkActive = 2 // 选中的是图片块
	a.insertIntoDraft(n.ID, "再一段", nil)
	settle()
	if last := a.detail.blocks[len(a.detail.blocks)-1]; last.Text != "再一段" {
		t.Fatalf("应追加为末尾文字块 %+v", last)
	}
	if y, max := a.detail.scroll.Y, a.detail.scroll.MaxY; y < max-1 {
		t.Fatalf("追加后应到底 scroll=%v max=%v", y, max)
	}
}
