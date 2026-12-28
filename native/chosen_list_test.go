package main

import (
	"fmt"
	"strings"
	"testing"

	"github.com/egoist/mygo/ui"

	"github.com/toskr/native/internal/macos"
	"github.com/toskr/native/internal/store"
)

// pickCards 按先后 ⌘ 点选几张（走真实的卡片点击）。
func pickCards(t *testing.T, a *app, tt *ui.Tester, texts ...string) {
	t.Helper()
	for _, s := range texts {
		n := noteByText(a, s)
		a.cardClick(n.ID, a.noteIdx[n.ID], ui.Cmd)
		tt.Frame()
	}
}

func chosenTexts(a *app) string {
	var out []string
	for _, n := range a.chosenNotes() {
		out = append(out, n.Text)
	}
	return strings.Join(out, " ")
}

// dragRow 把清单里的一行拖到另一行上松手。
func dragRow(t *testing.T, tt *ui.Tester, from, to string) {
	t.Helper()
	f, ok1 := tt.Find("拖动排序：" + from)
	g, ok2 := tt.Find("拖动排序：" + to)
	if !ok1 || !ok2 {
		t.Fatalf("清单里找不到 %s / %s：%v", from, to, tt.Texts())
	}
	x := f.X + 60
	tt.Press(x, f.Y+13)
	tt.Move(x, f.Y+7)
	tt.Frame()
	tt.Move(x, g.Y+13)
	tt.Frame()
	tt.Move(x, g.Y+12)
	tt.Frame()
	tt.Release(x, g.Y+12)
	tt.Frame()
	settled(tt, false)
}

// 静3：笔记页也按点选的先后；点「已选 3」展开清单，拖完的顺序就是发送的顺序，卡片上标出序号；清除后还原。
func TestChosenListOrder(t *testing.T) {
	a, tt := testApp(t, "甲的正文", "乙", "丙", "丁")
	sys := &recSys{}
	a.sys = sys
	a.target = macos.FrontApp{PID: 42, Name: "Cursor"}
	tt.SetSize(360, 640)
	pickCards(t, a, tt, "丙", "甲的正文", "丁")
	settled(tt, false)
	if got := chosenTexts(a); got != "丙 甲的正文 丁" {
		t.Fatalf("按点选先后：%s", got)
	}
	for i, s := range []string{"丙", "甲的正文", "丁"} {
		card, _ := tt.Find(s)
		no, ok := tt.Find(fmt.Sprintf("第 %d 张", i+1))
		if !ok || no.Y < card.Y-12 || no.Y > card.Y+40 {
			t.Fatalf("「%s」的卡上没有序号 %d：%+v %+v", s, i+1, card, no)
		}
	}
	if tt.HasText("拖动排顺序") {
		t.Fatal("没点数字时清单收着")
	}
	mustClick(t, tt, "已选 3")
	settled(tt, false)
	for _, s := range []string{"3 张 · 6 字", "拖动排顺序", "拼法", "空一行"} {
		if !tt.HasText(s) {
			t.Fatalf("清单里缺 %q：%v", s, tt.Texts())
		}
	}
	shotLD(t, a, tt, "chosen-list")
	dragRow(t, tt, "丁", "丙")
	if got := chosenTexts(a); got != "丁 丙 甲的正文" {
		t.Fatalf("拖到最前：%s", got)
	}
	shotLD(t, a, tt, "chosen-list-moved")
	a.sendSelected()
	if got := notesText(a.pending); got != "丁 丙 甲的正文" {
		t.Fatalf("预检里的顺序：%s", got)
	}
	a.confirmPending(true)
	waitFor(t, func() bool { a.drainUpdates(); tt.Frame(); return len(sys.sent()) > 0 })
	if got := sys.sent()[0]; got != "1. 丁\n2. 丙\n3. 甲的正文" {
		t.Fatalf("发出去的顺序：%q", got)
	}
	deliverSettled(t, a)

	a.chosen.Clear()
	tt.Frame()
	settled(tt, false)
	if tt.HasText("拖动排顺序") || tt.HasText("第 1 张") {
		t.Fatalf("清除后清单收起、序号撤掉：%v", tt.Texts())
	}
	pickCards(t, a, tt, "乙", "甲的正文")
	if got := chosenTexts(a); got != "乙 甲的正文" || tt.HasText("拖动排顺序") {
		t.Fatalf("重新勾选从头排、清单仍收着：%s", got)
	}
}

// 静3：数字是展开，× 是清除，两块分开；去掉一张、Esc 先收清单再清勾选；只剩一张时收起。
func TestChosenListControls(t *testing.T) {
	a, tt := testApp(t, "甲", "乙", "丙")
	tt.SetSize(360, 640)
	pickCards(t, a, tt, "甲")
	if _, ok := tt.Find("清除选择"); !ok || !tt.HasText("已选 1") {
		t.Fatal("一张时照旧")
	}
	pickCards(t, a, tt, "乙", "丙")
	settled(tt, false)
	num, _ := tt.Find("已选 3")
	clr, ok := tt.Find("清除选择")
	if !ok || clr.X < num.X+num.W || clr.W > 26 {
		t.Fatalf("× 在数字右边、是单独一块：%+v %+v", num, clr)
	}
	mustClick(t, tt, "已选 3")
	settled(tt, false)
	if a.chosen.Len() != 3 || !tt.HasText("拖动排顺序") {
		t.Fatal("点数字只展开，不清除")
	}
	if err := tt.Click("去掉：乙"); err != nil {
		t.Fatal(err)
	}
	settled(tt, false)
	if got := chosenTexts(a); got != "甲 丙" || !tt.HasText("已选 2") {
		t.Fatalf("去掉一张：%s", got)
	}
	tt.Move(5, 5) // 离开「去掉」钮：它的提示开着时 Esc 先收提示
	settled(tt, false)
	tt.Key(0, ui.KeyEscape)
	settled(tt, false)
	if a.chosen.Len() != 2 || tt.HasText("拖动排顺序") {
		t.Fatalf("Esc 先收清单，勾选还在：%d", a.chosen.Len())
	}
	mustClick(t, tt, "已选 2")
	settled(tt, false)
	if err := tt.Click("去掉：丙"); err != nil {
		t.Fatal(err)
	}
	settled(tt, false)
	if a.chosen.Len() != 1 || tt.HasText("拖动排顺序") {
		t.Fatal("只剩一张时清单收起")
	}
	pickCards(t, a, tt, "丙")
	settled(tt, false)
	mustClick(t, tt, "清除选择")
	settled(tt, false)
	if a.chosen.Len() != 0 {
		t.Fatal("× 仍是清除")
	}
}

// 静3：全选、⇧ 连选的几张之间按列表顺序，先点过其中一张也不把它提到最前。
func TestChosenRunKeepsListOrder(t *testing.T) {
	a, tt := testApp(t, "甲", "乙", "丙", "丁")
	pickCards(t, a, tt, "丙")
	a.focusList = true
	tt.Key(ui.Cmd, ui.KeyA)
	tt.Frame()
	if got := chosenTexts(a); got != "甲 乙 丙 丁" {
		t.Fatalf("⌘A：%s", got)
	}
	a.chosen.Clear()
	tt.Frame()
	pickCards(t, a, tt, "丁", "丙")
	if !a.rangeSelect(noteByText(a, "甲").ID) { // 从丙 ⇧ 点到甲
		t.Fatal("连选没生效")
	}
	tt.Frame()
	if got := chosenTexts(a); got != "丁 甲 乙 丙" {
		t.Fatalf("单独点的丁在前，连选的一段按列表顺序：%s", got)
	}
}

// 静3：换组、插队这类挪位置的操作仍按列表顺序；拖进打开的卡片、拖到别的应用按点选先后。
func TestChosenMoveKeepsListOrder(t *testing.T) {
	a, tt := testApp(t, "甲", "乙", "丙")
	sec := a.store.AddSection("素材")
	a.reload()
	pickCards(t, a, tt, "丙", "甲")
	id := noteByText(a, "甲").ID
	if got := notesText(cardDragNotes(mustNote(t, a, id))); got != "丙 甲" {
		t.Fatalf("拖到别的应用按点选先后：%s", got)
	}
	var texts []string
	for _, x := range (noteDrag{id: id}).cardIDs() {
		texts = append(texts, mustNote(t, a, x).Text)
	}
	if got := strings.Join(texts, " "); got != "丙 甲" {
		t.Fatalf("拖进打开的卡片按点选先后：%s", got)
	}
	a.moveNotesTo(a.dragNotes(id), sec)
	if got := notesText(a.store.Section(sec)); got != "甲 丙" {
		t.Fatalf("换组后仍是原来的上下：%s", got)
	}
}

func notesText(ns []store.Note) string {
	var out []string
	for _, n := range ns {
		out = append(out, n.Text)
	}
	return strings.Join(out, " ")
}

// 静3：合并平时按捕获先后；在清单里拖动排过，就按排好的先后。
func TestChosenListMergeOrder(t *testing.T) {
	a, tt := testApp(t, "甲", "乙", "丙") // 丙最早
	tt.SetSize(360, 640)
	pickCards(t, a, tt, "乙", "甲", "丙")
	a.mergeChosen(nil)
	if len(a.notes) != 1 || a.notes[0].Text != "丙\n\n乙\n\n甲" {
		t.Fatalf("没排过：按捕获先后 %q", a.notes[0].Text)
	}
	a.hudUndo()
	tt.Frame()
	pickCards(t, a, tt, "乙", "甲", "丙")
	mustClick(t, tt, "已选 3")
	settled(tt, false)
	dragRow(t, tt, "丙", "甲")
	if got := chosenTexts(a); got != "乙 丙 甲" {
		t.Fatalf("排好的顺序 %s", got)
	}
	a.mergeChosen(nil)
	if len(a.notes) != 1 || a.notes[0].Text != "乙\n\n丙\n\n甲" {
		t.Fatalf("排过：按清单 %q", a.notes[0].Text)
	}
}

// 静3：勾得很多时只列前 50 张，其余写成一行；横栏里清单浮在卡串上面，不挤掉它。
func TestChosenListManyAndBar(t *testing.T) {
	a, tt := testApp(t)
	for i := range 60 {
		if _, _, err := a.store.Add(store.Note{Section: store.SectionInbox, Text: fmt.Sprintf("第 %d 条笔记", i)}); err != nil {
			t.Fatal(err)
		}
	}
	a.reload()
	tt.SetSize(360, 700)
	a.focusList = true
	tt.Key(ui.Cmd, ui.KeyA)
	settled(tt, false)
	mustClick(t, tt, "已选 60")
	settled(tt, false)
	if !tt.HasText("还有 10 张没列出") {
		t.Fatalf("超过 50 张：%v", tt.Texts())
	}
	a.chosen.Clear()
	tt.Frame()
	st := a.store.Settings()
	st.SidebarEdge = "bottom"
	_ = a.store.SetSettings(st)
	if !a.hbar() {
		t.Fatal("横栏没打开")
	}
	tt.SetSize(1400, 300)
	settled(tt, false)
	pickCards(t, a, tt, "第 59 条笔记", "第 57 条笔记", "第 58 条笔记")
	settled(tt, false)
	before, _ := tt.Find("第 56 条笔记")
	mustClick(t, tt, "已选 3")
	settled(tt, false)
	after, ok := tt.Find("第 56 条笔记")
	if !ok || before != after || !tt.HasText("拖动排顺序") {
		t.Fatalf("清单浮在上面，卡串不动：%+v → %+v", before, after)
	}
	shotLD(t, a, tt, "chosen-list-bar")
}
