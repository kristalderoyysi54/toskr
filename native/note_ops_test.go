package main

import (
	"slices"
	"testing"

	"github.com/egoist/mygo/ui"

	"github.com/toskr/native/internal/store"
)

func secTexts(a *app, sec string) (out []string) {
	for _, n := range a.store.Section(sec) {
		out = append(out, n.Text)
	}
	return
}

// 删除分组：气泡写去向、可撤销；默认模糊的组删掉后卡片仍模糊，撤销后分组设置、位置、归属、每张卡自己的模糊都回来。
func TestDeleteSectionUndo(t *testing.T) {
	a, tt := testApp(t, "收件箱的")
	one, two := a.store.AddSection("资料"), a.store.AddSection("别的")
	for _, s := range a.store.Sections() {
		if s.ID == one {
			s.Blur, s.KeepAfterSend, s.Color = true, true, "#22c55e"
			_ = a.store.UpdateSection(s)
		}
	}
	x, _, _ := a.store.Add(store.Note{Section: one, Text: "合同"})
	y, _, _ := a.store.Add(store.Note{Section: one, Text: "发票", Blur: true})
	a.reload()
	before := a.store.Sections()
	tt.Frame()
	if err := tt.RightClick("资料"); err != nil {
		t.Fatal(err)
	}
	if err := tt.ChooseMenuItem("删除分组"); err != nil {
		t.Fatal(err, tt.Menu())
	}
	if n := mustNote(t, a, x.ID); n.Section != store.SectionInbox || !n.Blur {
		t.Fatalf("进收件箱并保持模糊 %+v", n)
	}
	if a.hudText != "已删除「资料」 · 2 张进收件箱" || a.hudUndo == nil {
		t.Fatalf("气泡 %q", a.hudText)
	}
	shotLD(t, a, tt, "secdel")
	shotHUD(t, a, "secdelhud")
	_ = a.store.MoveToAt(y.ID, two, 0) // 撤销前又挪去别的组：不拉回来
	a.hudUndo()
	a.reload()
	if got := a.store.Sections(); !slices.Equal(got, before) {
		t.Fatalf("分组没原样回来\n%+v\n%+v", got, before)
	}
	if n := mustNote(t, a, x.ID); n.Section != one || n.Blur {
		t.Fatalf("归属和模糊没回来 %+v", n)
	}
	if n := mustNote(t, a, y.ID); n.Section != two || !n.Blur {
		t.Fatalf("自己设的模糊、后来的归属不该动 %+v", n)
	}
}

// 分组菜单「清理已完成」不改输入框的目标分组。
func TestSectionClearDoneKeepsTarget(t *testing.T) {
	a, tt := testApp(t, "甲")
	sec := a.store.AddSection("资料")
	n, _, _ := a.store.Add(store.Note{Section: sec, Text: "做完的"})
	_, _, _ = a.store.Add(store.Note{Section: sec, Text: "没做的"})
	_ = a.store.SetDone(n.ID, true)
	a.reload()
	tt.Frame()
	was := a.section
	if err := tt.RightClick("资料"); err != nil {
		t.Fatal(err)
	}
	if err := tt.ChooseMenuItem("清理已完成"); err != nil {
		t.Fatal(err)
	}
	if _, ok := a.store.Note(n.ID); ok || a.section != was {
		t.Fatalf("清掉 %v，目标分组 %q → %q", ok, was, a.section)
	}
}

// 多选：移动保持顺序、可撤销；完成、常用作用于全部勾选，菜单写张数；d / p 同样，再撤销恢复。
func TestMultiSelectMenuActs(t *testing.T) {
	a, tt := testApp(t, "三", "二", "一", "没勾的")
	sec := a.store.AddSection("资料")
	a.reload()
	tt.Frame()
	inbox := secTexts(a, store.SectionInbox)
	pick := func() (want []string) {
		a.chosen.Clear()
		for _, n := range a.notes {
			if n.Text != "没勾的" {
				a.chosen.Add(n.ID)
				want = append(want, n.Text)
			}
		}
		a.reload()
		tt.Frame()
		return
	}
	menu := func(path ...string) {
		t.Helper()
		if err := tt.RightClick("二"); err != nil {
			t.Fatal(err)
		}
		if err := tt.ChooseMenuItem(path...); err != nil {
			t.Fatal(err, tt.Menu())
		}
		tt.Frame()
	}
	want := pick()
	menu("移动到", "资料")
	if got := secTexts(a, sec); !slices.Equal(got, want) || a.hudText != "3 条已移到「资料」" {
		t.Fatalf("顺序 %v 应为 %v；%q", got, want, a.hudText)
	}
	a.hudUndo()
	if got := secTexts(a, store.SectionInbox); !slices.Equal(got, inbox) {
		t.Fatalf("撤销后 %v 应为 %v", got, inbox)
	}
	count := func(is func(store.Note) bool) (n int) {
		for _, x := range a.store.Notes() {
			if is(x) {
				n++
			}
		}
		return
	}
	done, kept := func(n store.Note) bool { return n.Done }, func(n store.Note) bool { return n.Kept }

	pick()
	_ = a.store.SetDone(a.notes[0].ID, true) // 有一张已完成：只把剩下的标上，撤销也只动那几张
	a.reload()
	tt.Frame()
	menu("标记完成 3 项")
	if count(done) != 3 || a.hudText != "已标记完成 · 2 张" || a.chosen.Len() != 0 {
		t.Fatalf("完成 %d %q 勾选 %d", count(done), a.hudText, a.chosen.Len())
	}
	a.hudUndo()
	if count(done) != 1 {
		t.Fatalf("撤销后完成 %d", count(done))
	}
	for _, n := range a.store.Notes() {
		_ = a.store.SetDone(n.ID, false)
	}
	a.reload()
	pick()
	menu("设为常用 · 发送后保留 3 项")
	if count(kept) != 3 {
		t.Fatalf("常用 %d", count(kept))
	}
	pick()
	tt.Key(0, ui.KeyDown)
	tt.Frame()
	if !tt.HasText("完成 3 张") {
		t.Fatalf("键位提示要写张数 %v", a.keyHints())
	}
	shotLD(t, a, tt, "multikeys")
	tt.Key(0, ui.KeyP)
	if count(kept) != 0 || a.hudText != "已取消常用 · 3 张" {
		t.Fatalf("p 取消常用 %d %q", count(kept), a.hudText)
	}
	tt.Key(0, ui.KeyD)
	if count(done) != 3 {
		t.Fatalf("d 完成 %d", count(done))
	}
}

// 紧凑列表和分组速览：改名、加标签都出输入框，打字进这个框，↵ 保存、Esc 取消；速览里不进搜索框，收起时清状态。
func TestCompactInlineEdit(t *testing.T) {
	a, tt := testApp(t, "乙", "甲卡正文")
	a.patchSettings(func(s *store.Settings) { s.CardDensity = "compact" })
	tt.Frame()
	open := func(tt *ui.Tester, on string, path ...string) {
		t.Helper()
		if err := tt.RightClick(on); err != nil {
			t.Fatal(err)
		}
		if err := tt.ChooseMenuItem(path...); err != nil {
			t.Fatal(err, tt.Menu())
		}
		tt.Frame()
		tt.Frame()
	}
	id := a.notes[slices.IndexFunc(a.notes, func(n store.Note) bool { return n.Text == "甲卡正文" })].ID
	open(tt, "甲卡正文", "整理", "重命名…")
	shotLD(t, a, tt, "compactrename")
	tt.Type("新标题")
	tt.Key(0, ui.KeyEnter)
	tt.Frame()
	if n := mustNote(t, a, id); n.Title != "新标题" || a.inlineEditing() {
		t.Fatalf("%+v", n)
	}
	open(tt, "新标题 — 甲卡正文", "整理", "标签", "新标签…")
	tt.Type("会议")
	shotLD(t, a, tt, "compacttag")
	tt.Key(0, ui.KeyEnter)
	tt.Frame()
	if n := mustNote(t, a, id); !slices.Equal(n.Tags, []string{"会议"}) {
		t.Fatalf("%+v", n)
	}

	a, _, sec := peekApp(t)
	var g noteGroup
	for _, x := range a.noteGroups {
		if x.sec.ID == sec {
			g = x
		}
	}
	a.openGroupPeek(g, ui.Rect{Y: 120, W: 300, H: 20})
	pv := ui.NewTester(a.groupPeekView, gpW+2*gpPad, gpHeight(len(g.open)))
	pv.Frame()
	open(pv, "发送：代码审查清单", "整理", "重命名…")
	pv.Type("审查")
	shotLD(t, a, pv, "peekrename")
	if a.gp.query != "" || a.titleText != "审查" {
		t.Fatalf("打的字应进改名框 %q %q", a.gp.query, a.titleText)
	}
	pv.Key(0, ui.KeyEnter)
	pv.Frame()
	if !pv.HasText("发送：审查") {
		t.Fatal(pv.Texts())
	}
	open(pv, "发送：审查", "整理", "标签", "新标签…")
	a.closeGroupPeek("测试", false)
	if a.inlineEditing() {
		t.Fatal("速览收起后不能停在改名状态")
	}
}
