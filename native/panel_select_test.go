package main

import (
	"testing"

	"github.com/egoist/mygo/ui"
)

// 勾选着卡、又没在写东西时输入区收起；写着的、有草稿的不收；已选几张在最左边，清除选择紧挨着它，离删除远。
func TestComposerYieldsToSelection(t *testing.T) {
	for _, theme := range []string{"", "platinum"} {
		base := curScheme
		a, tt := testApp(t, "甲", "乙", "丙")
		if theme != "" {
			a.setStyleTheme(theme)
		}
		tt.SetSize(380, 560)
		settled(tt, false)
		has := func() bool { _, ok := tt.Find("转大窗编辑"); return ok }
		if !has() {
			t.Fatal("没勾选时有输入区")
		}
		a.chosen.Add(a.notes[0].ID)
		a.chosen.Add(a.notes[1].ID)
		settled(tt, false)
		if has() {
			t.Fatal("勾选后输入区应收起")
		}
		shotLD(t, a, tt, "select"+theme)
		num, ok0 := tt.Find("已选 2")
		clr, ok := tt.Find("清除选择")
		del, ok2 := tt.Find("删除")
		if !ok || !ok0 || num.X > 40 || clr.X-num.X-num.W > 40 || ok2 && del.X-clr.X-clr.W < 40 {
			t.Fatalf("已选几张应在最左、清除选择挨着它、离删除远 %+v %+v %+v", num, clr, del)
		}
		mustClick(t, tt, "清除选择")
		settled(tt, false)
		if a.chosen.Len() != 0 || !has() {
			t.Fatal("清空后输入区回来")
		}
		a.draftIn.Focus()
		tt.Frame()
		tt.Type("写了一半")
		tt.Frame()
		a.chosen.Add(a.notes[0].ID)
		settled(tt, false)
		if !has() {
			t.Fatal("有草稿时不收")
		}
		a.draft = ""
		settled(tt, false)
		if !a.draftFocused || !has() {
			t.Fatal("正在输入时不收")
		}
		tt.Key(0, ui.KeyEscape) // 离开输入框
		a.chosen.Clear()
		settled(tt, false)
		curScheme = base
	}
}

// 勾选着卡时按全局「新建笔记」：输入区要回来并拿到键盘，不能按了没反应。
func TestNewNoteHotkeyShowsComposer(t *testing.T) {
	a, tt := testApp(t, "甲")
	a.chosen.Add(a.notes[0].ID)
	settled(tt, false)
	a.draftShow = true // newNoteHotkey 要真窗口，这里做它对输入区做的两步
	a.draftIn.Focus()
	tt.Frame()
	tt.Frame()
	tt.Type("记一条")
	tt.Frame()
	if a.draft != "记一条" {
		t.Fatalf("没拿到键盘 %q", a.draft)
	}
}
