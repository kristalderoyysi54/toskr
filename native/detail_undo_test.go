package main

import (
	"testing"

	"github.com/egoist/mygo/ui"

	"github.com/toskr/native/internal/store"
)

// 编1：程序改的每一处自成一步，⌘Z 一次只退一步；先退改动，再退之前打的字。重做反过来。
func TestDraftUndoOneStep(t *testing.T) {
	upper := textOps[2].apply
	for _, x := range []struct {
		name string
		do   func(a *app, dt *ui.Tester, n store.Note)
		want string
	}{
		{"加粗", func(a *app, dt *ui.Tester, n store.Note) {
			a.detail.editSel = [2]int{0, 5}
			dt.Frame()
			dt.Key(ui.Cmd, ui.KeyB)
		}, "**hello** world字"},
		{"处理选中的字", func(a *app, dt *ui.Tester, n store.Note) {
			a.detail.editSel = [2]int{0, 5}
			dt.Frame()
			a.applyEditTextOp(n, upper)
		}, "HELLO world字"},
		{"处理整篇", func(a *app, dt *ui.Tester, n store.Note) { a.applyEditTextOp(n, upper) }, "HELLO WORLD字"},
		{"插入卡片", func(a *app, dt *ui.Tester, n store.Note) {
			a.detail.editSel = [2]int{6, 6}
			dt.Frame()
			a.insertWithUndo(n.ID, "big ", nil, false)
		}, "hello big world字"},
		{"替换选中的字", func(a *app, dt *ui.Tester, n store.Note) {
			a.detail.editSel = [2]int{0, 5}
			dt.Frame()
			a.insertWithUndo(n.ID, "goodbye", nil, true)
		}, "goodbye world字"},
		{"拖进来", func(a *app, dt *ui.Tester, n store.Note) {
			a.dropIntoDraft(n, []store.Note{{ID: "drop", Text: "new "}}, 6, [2]int{12, 12}, -1)
		}, "hello new world字"},
		{"图片说明", func(a *app, dt *ui.Tester, n store.Note) { a.detail.text = withCallouts(a.detail.text, "① 按钮") }, withCallouts("hello world字", "① 按钮")},
	} {
		a, _ := testApp(t, "hello world")
		n := a.store.Notes()[0]
		dt := editTester(t, a, n)
		dt.Type("字")
		dt.Frame()
		x.do(a, dt, n)
		dt.Frame()
		dt.Frame()
		if a.detail.text != x.want {
			t.Errorf("%s：%q，应为 %q", x.name, a.detail.text, x.want)
			continue
		}
		for i, want := range []string{"hello world字", "hello world"} {
			dt.Command("undo")
			dt.Frame()
			if a.detail.text != want {
				t.Errorf("%s：第 %d 次 ⌘Z 是 %q，应为 %q", x.name, i+1, a.detail.text, want)
			}
			t.Logf("%s 第 %d 次 ⌘Z 光标 %v", x.name, i+1, a.detail.editRange)
		}
		dt.Command("redo")
		dt.Command("redo")
		dt.Frame()
		if a.detail.text != x.want {
			t.Errorf("%s：重做两次是 %q", x.name, a.detail.text)
		}
	}
}

// 阅读时划词加粗会进编辑：⌘Z 先退掉加粗，再按就没有可退的了。
func TestReadingBoldThenUndo(t *testing.T) {
	a, _ := testApp(t, "hello world")
	n := a.store.Notes()[0]
	dt := detailTester(t, a, n)
	a.replaceDetailRange(n, 0, 5, "**hello**")
	dt.Frame()
	dt.Frame()
	if !a.detail.edit || a.detail.text != "**hello** world" {
		t.Fatalf("进编辑并加粗 %v %q", a.detail.edit, a.detail.text)
	}
	for range 2 {
		dt.Command("undo")
		dt.Frame()
		if a.detail.text != "hello world" {
			t.Fatalf("⌘Z 应退掉加粗：%q", a.detail.text)
		}
	}
	dt.Command("redo")
	dt.Frame()
	if a.detail.text != "**hello** world" {
		t.Fatalf("重做：%q", a.detail.text)
	}
}
