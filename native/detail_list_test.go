package main

import (
	"testing"

	"github.com/egoist/mygo/ui"

	"github.com/toskr/native/internal/store"
)

// 编6：回车续上记号，空的一项再回车退出（下级的先退一级）；代码块、普通段落照旧。
func TestDraftListEnter(t *testing.T) {
	for _, x := range []struct{ src, want string }{
		{"- 甲", "- 甲\n- "},
		{"* 甲", "* 甲\n* "},
		{"- 甲\n- ", "- 甲\n"},
		{"3. 甲", "3. 甲\n4. "},
		{"3) 甲", "3) 甲\n4) "},
		{"- [x] 甲", "- [x] 甲\n- [ ] "},
		{"- [ ] 甲\n- [ ] ", "- [ ] 甲\n"},
		{"> 引", "> 引\n> "},
		{"> 引\n> ", "> 引\n"},
		{"> - 甲", "> - 甲\n> - "},
		{"- 甲\n  - 乙", "- 甲\n  - 乙\n  - "},
		{"- 甲\n  - 乙\n  - ", "- 甲\n  - 乙\n- "},
		{"1. 甲\n   1. 乙\n   2. ", "1. 甲\n   1. 乙\n2. "},
		{"普通", "普通\n"},
		{"```\n- 甲", "```\n- 甲\n"},
	} {
		a, dt, _ := liveTester(t, x.src, -1)
		dt.Key(0, ui.KeyEnter)
		dt.Frame()
		if n := len([]rune(x.want)); a.detail.text != x.want || a.detail.editRange != [2]int{n, n} {
			t.Errorf("%q 回车：%q 光标=%v，应为 %q", x.src, a.detail.text, a.detail.editRange, x.want)
		}
		dt.Command("undo")
		dt.Frame()
		if a.detail.text != x.src {
			t.Errorf("%q 回车再 ⌘Z：%q", x.src, a.detail.text)
		}
	}
	a, dt, _ := liveTester(t, "- 甲乙", 3) // 项中间回车：后半截成为下一项
	dt.Key(0, ui.KeyEnter)
	dt.Frame()
	if a.detail.text != "- 甲\n- 乙" {
		t.Errorf("项中间回车：%q", a.detail.text)
	}
}

// Tab / ⇧Tab 调层级：一级的宽度跟上一项的记号，下级跟着走，编号按新的一级接着数；键盘留在编辑框里。
func TestDraftListTab(t *testing.T) {
	type sel = [2]int
	end := sel{-1, -1}
	for _, x := range []struct {
		name, src string
		at        sel
		back      bool
		want      string
	}{
		{"圆点两格", "- 甲\n- 乙", end, false, "- 甲\n  - 乙"},
		{"编号三格，从 1 数起", "1. 甲\n2. 乙", end, false, "1. 甲\n   1. 乙"},
		{"接在同级后面数", "1. 甲\n   1. 乙\n2. 丙", end, false, "1. 甲\n   1. 乙\n   2. 丙"},
		{"跟已有的下级对齐", "- 甲\n    - 乙\n- 丙", end, false, "- 甲\n    - 乙\n    - 丙"},
		{"第一项动不了", "- 甲", end, false, "- 甲"},
		{"已经是下级", "- 甲\n  - 乙", end, false, "- 甲\n  - 乙"},
		{"下级跟着走", "- 甲\n- 乙\n  - 丙\n    接着写\n- 丁", sel{6, 6}, false, "- 甲\n  - 乙\n    - 丙\n      接着写\n- 丁"},
		{"选中几项", "- 甲\n- 乙\n- 丙\n- 丁", sel{4, 11}, false, "- 甲\n  - 乙\n  - 丙\n- 丁"},
		{"退回一级", "1. 甲\n   1. 乙", end, true, "1. 甲\n2. 乙"},
		{"退回时下级跟着走", "- 甲\n  - 乙\n    - 丙", sel{8, 8}, true, "- 甲\n- 乙\n  - 丙"},
		{"最外层退不了", "- 甲\n- 乙", end, true, "- 甲\n- 乙"},
		{"用制表符缩进的", "- 甲\n\t- 乙", end, true, "- 甲\n- 乙"},
		{"引用里的", "> - 甲\n> - 乙", end, false, "> - 甲\n>   - 乙"},
		{"待办", "- [ ] 甲\n- [x] 乙", end, false, "- [ ] 甲\n  - [x] 乙"},
		{"普通段落插入缩进", "甲", sel{0, 0}, false, "    甲"},
	} {
		a, dt, _ := liveTester(t, x.src, -1)
		if x.at != end {
			a.detail.editSel = x.at
			dt.Frame()
		}
		mods := ui.Modifiers(0)
		if x.back {
			mods = ui.Shift
		}
		dt.Key(mods, ui.KeyTab)
		dt.Frame()
		if a.detail.text != x.want {
			t.Errorf("%s：%q，应为 %q", x.name, a.detail.text, x.want)
			continue
		}
		if x.want != x.src {
			dt.Command("undo")
			dt.Frame()
			if a.detail.text != x.src {
				t.Errorf("%s：⌘Z 应一次退回 %q", x.name, a.detail.text)
			}
		}
		dt.Type("字")
		dt.Frame()
		if a.detail.text == x.src {
			t.Errorf("%s：Tab 以后键盘不在编辑框里", x.name)
		}
	}
	a, dt, _ := liveTester(t, "- 甲\n- 乙", -1) // 光标跟着字走
	dt.Key(0, ui.KeyTab)
	dt.Type("字")
	dt.Frame()
	if a.detail.text != "- 甲\n  - 乙字" {
		t.Errorf("Tab 以后接着打字：%q", a.detail.text)
	}
	a, _ = testApp(t) // 代码卡：Tab 照常插入空格
	dt = editTester(t, a, addNote(t, a, store.Note{Text: "- a\n- b", Kind: "code", CodeLang: "yaml"}))
	dt.Key(0, ui.KeyTab)
	dt.Frame()
	if a.detail.text == "- a\n  - b" || a.detail.text == "- a\n- b" {
		t.Errorf("代码卡里 Tab 只插空格：%q", a.detail.text)
	}
}
