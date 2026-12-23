package main

import (
	"slices"
	"testing"

	"github.com/egoist/mygo/ui"

	"github.com/toskr/native/internal/store"
)

// 标签胶囊右键改名、移除，写已有的名字就是合并（先说明共几张），都能撤销；超过 8 个时「全部 N 个」列全。
func TestTagManage(t *testing.T) {
	a, tt := testApp(t)
	add := func(text string, tags ...string) string {
		n := addNote(t, a, store.Note{Section: store.SectionInbox, Text: text})
		_ = a.store.SetTags(n.ID, tags)
		return n.ID
	}
	one := add("一", "bug", "缺陷")
	two := add("二", "bug")
	add("三", "缺陷")
	tags := func(id string) []string { n, _ := a.store.Note(id); return n.Tags }
	a.switchPage(pageNotes)
	searchFor(a, tt, "#")
	menu := func(s, item string) {
		t.Helper()
		if err := tt.RightClick(s); err != nil {
			t.Fatal(err, tt.Texts())
		}
		tt.Frame()
		if err := tt.ChooseMenuItem(item); err != nil {
			t.Fatal(err)
		}
		tt.Frame()
		tt.Frame()
	}
	menu("#bug · 2", "改名…")
	tt.Key(ui.Cmd, ui.KeyA)
	tt.Type("缺陷")
	tt.Frame()
	if !tt.HasText("合并到「#缺陷」，共 3 张卡") {
		t.Fatal(tt.Texts())
	}
	shotLD(t, a, tt, "tag-merge")
	tt.Key(0, ui.KeyEnter)
	tt.Frame()
	if !slices.Equal(tags(one), []string{"缺陷"}) || !slices.Equal(tags(two), []string{"缺陷"}) || a.tagPop.edit != "" {
		t.Fatalf("%v %v", tags(one), tags(two))
	}
	a.undoLast()
	if !slices.Equal(tags(one), []string{"bug", "缺陷"}) || !slices.Equal(tags(two), []string{"bug"}) {
		t.Fatalf("撤销 %v %v", tags(one), tags(two))
	}
	tt.Frame()
	menu("#bug · 2", "从 2 张卡移除")
	if len(tags(two)) != 0 || !slices.Equal(tags(one), []string{"缺陷"}) {
		t.Fatal("移除")
	}
	a.undoLast()

	for i := range 9 {
		add("更多"+itoa(i), "标签"+itoa(i))
	}
	searchFor(a, tt, "#")
	shotLD(t, a, tt, "tag-hints")
	mustClick(t, tt, "全部 11 个")
	tt.Frame()
	shotLD(t, a, tt, "tag-all")
	if !tt.HasText("#标签8") {
		t.Fatal(tt.Texts())
	}
	menu("#标签8", "改名…")
	tt.Key(0, ui.KeyEscape)
	tt.Frame()
	if a.tagPop.edit != "" || !a.tagPop.open {
		t.Fatalf("Esc 先回到列表 %+v", a.tagPop)
	}
	mustClick(t, tt, "只看 #标签8")
	tt.Frame()
	if a.tagPop.open || a.query != "#标签8 " {
		t.Fatalf("%q", a.query)
	}
}
