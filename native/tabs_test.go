package main

import (
	"slices"
	"testing"

	"github.com/egoist/mygo/ui"

	"github.com/toskr/native/internal/store"
)

// 一级页签（同 Tauri pageOrder）：拖动页签重排并写回设置；⌘←→ / ⌃Tab 按显示顺序走；关闭剪贴历史不出剪贴页；双击页签回到列表开头。
func TestTabsOrderDragAndDoubleClick(t *testing.T) {
	a, tt := testApp(t, "甲", "乙", "丙")
	st := a.store.Settings()
	st.ClipboardWatch = true
	_ = a.store.SetSettings(st)
	tt.Frame()
	x := func(label string) float32 { r, _ := tt.Find(label); return r.X }
	if !(x("剪贴") < x("笔记") && x("笔记") < x("任务")) {
		t.Fatal("默认顺序 剪贴 · 笔记 · 任务")
	}
	drag(t, tt, "任务", "剪贴", 0)
	if got := a.store.Settings().PageOrder; !slices.Equal(got[:3], []string{"tasks", "clipboard", "notes"}) {
		t.Fatalf("拖到剪贴上应移到最前 %v", got)
	}
	tt.Frame()
	if !(x("任务") < x("剪贴") && x("剪贴") < x("笔记")) {
		t.Fatal("页签按新顺序显示")
	}
	a.switchPage(pageNotes)
	tt.Key(ui.Cmd, ui.KeyRight)
	tt.Frame()
	if a.page != pageNotes {
		t.Fatal("已在最后一个页签，⌘→ 不动")
	}
	tt.Key(ui.Cmd, ui.KeyLeft)
	tt.Frame()
	if a.page != pageClip {
		t.Fatalf("⌘← 按显示顺序到剪贴，实为 %d", a.page)
	}
	tt.Key(ui.Ctrl, ui.KeyTab)
	tt.Key(ui.Ctrl, ui.KeyTab)
	tt.Frame()
	if a.page != pageTasks {
		t.Fatalf("⌃Tab 循环：剪贴 → 笔记 → 任务，实为 %d", a.page)
	}
	a.switchPage(pageNotes)
	st = a.store.Settings()
	st.ClipboardWatch = false
	_ = a.store.SetSettings(st)
	tt.Frame()
	if tt.HasText("剪贴") || slices.Contains(a.visiblePages(), pageClip) {
		t.Fatal("关闭剪贴历史不出剪贴页")
	}
	a.selected = 2
	r, _ := tt.Find("笔记")
	tt.ClickAt(r.X+r.W/2, r.Y+r.H/2)
	tt.ClickAt(r.X+r.W/2, r.Y+r.H/2)
	tt.Frame()
	if a.selected != 0 {
		t.Fatalf("双击页签焦点回第一张，实为 %d", a.selected)
	}
}

// ⇧点击范围选：锚点（上次点的卡）到当前卡之间全部勾选，并入已有勾选。
func TestShiftClickRangeSelect(t *testing.T) {
	a, tt := testApp(t, "一号", "二号", "三号", "四号")
	_ = tt.Click("一号")
	tt.Frame()
	_ = tt.ClickWith(ui.Shift, "三号")
	tt.Frame()
	for _, s := range []string{"一号", "二号", "三号"} {
		if !a.chosen.Has(a.notes[a.noteIdx[idOf(a, s)]].ID) {
			t.Fatalf("%s 应被勾选", s)
		}
	}
	if a.chosen.Has(idOf(a, "四号")) || a.chosen.Len() != 3 {
		t.Fatalf("范围外不勾选，实为 %d", a.chosen.Len())
	}
}

func idOf(a *app, text string) string {
	for _, n := range a.notes {
		if n.Text == text {
			return n.ID
		}
	}
	return ""
}

// 组内「新笔记」：分组头右键（与「…」同一份菜单）「新建内容」，在该组落一张新笔记并打开详情窗编辑；区头不再有「+」。
func TestNewNoteInSection(t *testing.T) {
	a, tt := testApp(t, "已有")
	old := openDetailFn
	defer func() { openDetailFn = old }()
	openDetailFn = func(a *app, n store.Note) { *a.detail = detailState{id: n.ID} }
	r, ok := tt.Find("收件箱")
	if !ok {
		t.Fatal(tt.Texts())
	}
	tt.Move(r.X+r.W/2, r.Y+r.H/2)
	tt.Frame()
	if _, ok := tt.Find("在「收件箱」中添加内容"); ok {
		t.Fatal("区头不应再有「+」")
	}
	if err := tt.RightClick("收件箱"); err != nil {
		t.Fatal(err)
	}
	if err := tt.ChooseMenuItem("新建内容"); err != nil {
		t.Fatalf("%v %v", err, tt.Menu())
	}
	tt.Frame()
	if got := a.store.Section("inbox"); len(got) != 2 || got[0].Text != "新笔记" || a.detail.id != got[0].ID || !a.detail.edit {
		t.Fatalf("应在收件箱落新笔记并打开编辑 %+v", a.detail)
	}
}

// 笔记列表短于视口（如全部分组折叠）时从顶部排起，不能整块浮到面板中间（Row 默认垂直居中的回归）。
func TestShortNotesListStartsAtTop(t *testing.T) {
	a, _ := testApp(t, "甲")
	for _, s := range a.store.Sections() {
		s.Collapsed = true
		_ = a.store.UpdateSection(s)
	}
	a.switchPage(pageNotes)
	a.reload()
	tt := ui.NewTester(a.panelView, 340, 1000)
	tt.Frame()
	head, _ := tt.Find("收件箱")
	tab, _ := tt.Find("笔记")
	if head.Y-tab.Y > 60 {
		t.Fatalf("分组头应紧跟子页签：页签 y=%v 分组 y=%v", tab.Y, head.Y)
	}
}
