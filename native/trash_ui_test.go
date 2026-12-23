package main

import (
	"testing"
	"time"

	"github.com/toskr/native/internal/store"
)

// 删掉的笔记过了气泡还能从「最近删除」恢复或立即清除；模糊的卡不露正文；没有时说明会留 7 天。
func TestRecentlyDeleted(t *testing.T) {
	a, tt := testApp(t, "留着的")
	add := func(n store.Note) string { n.Section = store.SectionInbox; return addNote(t, a, n).ID }
	ids := []string{add(store.Note{Text: "周报草稿"}), add(store.Note{Text: "私密内容", Blur: true}), add(store.Note{Text: "报价说明"})}
	a.switchPage(pageNotes)
	a.trashOpen = true
	tt.Frame()
	tt.Frame()
	if !tt.HasText("删掉的笔记会在这里留 7 天") {
		t.Fatal(tt.Texts())
	}
	shotLD(t, a, tt, "trash-empty")
	now := time.Now()
	a.deleteNotesUndo(ids[:2], "")
	a.clock = func() time.Time { return now.Add(26 * time.Hour) }
	a.deleteNotesUndo(ids[2:], "")
	a.reload()
	tt.Frame()
	tt.Advance(time.Second)
	if !tt.HasText("剩 6 天") || !tt.HasText("剩 7 天") || tt.HasText("私密内容") || !tt.HasText("已模糊") {
		t.Fatal(tt.Texts())
	}
	shotLD(t, a, tt, "trash")
	tt.SetSize(1100, 300)
	st := a.store.Settings()
	edge := st.SidebarEdge
	st.SidebarEdge = "bottom"
	_ = a.store.SetSettings(st)
	tt.Frame()
	tt.Advance(time.Second)
	shotLD(t, a, tt, "trash-bar")
	st.SidebarEdge = edge
	_ = a.store.SetSettings(st)
	tt.SetSize(380, 780)
	tt.Frame()
	tt.Advance(time.Second)
	setLanguage("en", nil)
	tt.Frame()
	shotLD(t, a, tt, "trash-en")
	setLanguage("zh", nil)
	tt.Frame()

	mustClick(t, tt, "恢复") // 最后删的在最上面
	if _, ok := a.store.Note(ids[2]); !ok || len(a.store.Trashed()) != 2 {
		t.Fatal("应恢复报价说明")
	}
	a.hudUndo()
	if _, ok := a.store.Note(ids[2]); ok || len(a.store.Trashed()) != 3 {
		t.Fatal("撤销恢复 = 放回最近删除")
	}
	answer, asked := false, 0
	old := trashAsk
	trashAsk = func(n int) bool { asked = n; return answer }
	defer func() { trashAsk = old }()
	tt.Frame()
	mustClick(t, tt, "全部清除")
	waitFor(t, func() bool { return asked == 3 })
	if len(a.store.Trashed()) != 3 {
		t.Fatal("取消不清")
	}
	answer = true
	mustClick(t, tt, "全部清除")
	waitFor(t, func() bool { return len(a.store.Trashed()) == 0 })
}
