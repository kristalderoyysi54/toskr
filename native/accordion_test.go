package main

import (
	"fmt"
	"strings"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"

	"github.com/toskr/native/internal/store"
)

// accordionApp：三个分组（甲 19 条、乙 10 条、丙 12 条）+ 收件箱，顺序打乱成 丙 · 收件箱 · 甲 · 乙——
// 默认顺序下通过只能证明夹具迎合了实现（lessons 2026-08-17）。返回列出的分组 ID（按显示顺序）。
func accordionApp(t *testing.T) (*app, *ui.Tester, map[string]string, []string) {
	t.Helper()
	a, tt := testApp(t, "收件箱里的一条")
	ids := map[string]string{}
	for _, x := range []struct { // 切片定序：map 遍历顺序随机，建组顺序一变夹具就不成立
		name string
		cnt  int
	}{{"甲组", 19}, {"乙组", 10}, {"丙组", 12}} {
		name := x.name
		id := a.store.AddSection(name)
		ids[name] = id
		for j := range x.cnt {
			a.store.Add(store.Note{Section: id, Text: fmt.Sprintf("%s 第 %d 条", name, j)})
		}
	}
	if err := a.store.ReorderSection(ids["丙组"], store.SectionInbox); err != nil {
		t.Fatal(err)
	}
	a.switchPage(pageNotes)
	a.reload()
	var order []string
	for _, g := range a.noteGroups {
		order = append(order, g.sec.ID)
	}
	if want := []string{ids["丙组"], store.SectionInbox, ids["甲组"], ids["乙组"]}; strings.Join(order, ",") != strings.Join(want, ",") {
		t.Fatalf("夹具顺序应为 丙 · 收件箱 · 甲 · 乙：%v", order)
	}
	tt.Frame()
	return a, tt, ids, order
}

func sectionOpen(a *app) map[string]bool {
	out := map[string]bool{}
	for _, s := range a.store.Sections() {
		out[s.ID] = !s.Collapsed
	}
	return out
}

// 点文件夹图标：点开一个，列出的其余分组一起折叠；再点只折这一组。被点的组上方的大分组瞬时收起、滚动量同步补偿，
// 组头留在原位不跳（下方的分组照常带动画收起）。
func TestSectionAccordionFolderClick(t *testing.T) {
	a, tt, ids, order := accordionApp(t)
	folder := func(name string) ui.Rect { // 组头：文件夹图标在组名左边（Gap 4 + 16 宽）
		r, ok := tt.Find(name)
		if !ok {
			t.Fatalf("找不到 %s：%v", name, tt.Texts())
		}
		return ui.Rect{X: r.X - 12, Y: r.Y + r.H/2}
	}
	settle := func() {
		for range 3 {
			tt.Frame()
			tt.Advance(300 * time.Millisecond)
		}
		tt.Frame()
	}
	// 起点：甲组（目标，19 条）合上，夹在开着的丙组（上，12 条）与乙组（下，10 条）之间；滚到甲组头贴近列表顶
	for _, s := range a.store.Sections() {
		if s.ID == ids["甲组"] || s.ID == store.SectionInbox {
			s.Collapsed = true
			_ = a.store.UpdateSection(s)
		}
	}
	a.reload()
	settle()
	a.noteScroll.Y += folder("甲组").Y - 160
	settle()
	before := folder("甲组")
	if before.Y < 120 || before.Y > 200 || a.noteScroll.Y < 300 {
		t.Fatalf("夹具：甲组头应滚到列表上部 y=%v scroll=%v", before.Y, a.noteScroll.Y)
	}
	tt.ClickAt(before.X, before.Y)
	settle()
	open := sectionOpen(a)
	for _, id := range order {
		if open[id] != (id == ids["甲组"]) {
			t.Fatalf("点开甲组后只应甲组展开：%v（顺序 %v）", open, order)
		}
	}
	if after := folder("甲组"); after.Y < before.Y-1 || after.Y > before.Y+1 {
		t.Fatalf("上方丙组收起后甲组头应留在原位：%v → %v（滚动 %v）", before.Y, after.Y, a.noteScroll.Y)
	}
	if a.foldOnly != "" || a.foldShift != 0 {
		t.Fatalf("提交后清掉待办：%q %v", a.foldOnly, a.foldShift)
	}
	// 再点甲组：只折它，别的不动（仍都合上）
	r := folder("甲组")
	tt.ClickAt(r.X, r.Y)
	settle()
	for _, id := range order {
		if sectionOpen(a)[id] {
			t.Fatalf("折叠只折这一组，不该有展开的：%v", sectionOpen(a))
		}
	}
	// 依次点开乙组、丙组：始终只开一个
	for _, name := range []string{"乙组", "丙组"} {
		r := folder(name)
		tt.ClickAt(r.X, r.Y)
		settle()
		for _, id := range order {
			if sectionOpen(a)[id] != (id == ids[name]) {
				t.Fatalf("点开 %s 后应只开它：%v", name, sectionOpen(a))
			}
		}
	}
}

// 单击组名（220ms 后，与双击区分）同样走手风琴：点开着的只折它，点合上的点开它、其余收起。
func TestSectionAccordionNameClick(t *testing.T) {
	a, tt, ids, order := accordionApp(t)
	orig := lpAfter
	t.Cleanup(func() { lpAfter = orig })
	var fire func()
	lpAfter = func(_ time.Duration, f func()) { fire = f }
	settle := func() { // 时钟要走：展开 / 跟随平移的动画停在起点时组头会叠在一起，点到压在上面的那个
		for range 3 {
			tt.Frame()
			tt.Advance(300 * time.Millisecond)
		}
		tt.Frame()
	}
	a.foldAllSections(false)
	settle()
	click := func() { // 丙组排在最前：组头一直在窗内
		fire = nil
		if err := tt.Click("丙组"); err != nil {
			t.Fatal(err)
		}
		if fire == nil {
			t.Fatal("单击组名应计时")
		}
		fire()
		settle()
	}
	click()
	if sectionOpen(a)[ids["丙组"]] || !sectionOpen(a)[ids["甲组"]] || !sectionOpen(a)[ids["乙组"]] {
		t.Fatalf("单击开着的组名只折它：%v", sectionOpen(a))
	}
	click()
	for _, id := range order {
		if sectionOpen(a)[id] != (id == ids["丙组"]) {
			t.Fatalf("单击合上的组名：点开它、其余收起：%v", sectionOpen(a))
		}
	}
}

// 「全部展开」保留（用户选定）：照旧全开；之后再点任一组又回到只开一个。
func TestSectionAccordionExpandAllKept(t *testing.T) {
	a, tt, ids, order := accordionApp(t)
	a.foldAllSections(false)
	tt.Frame()
	for _, id := range order {
		if !sectionOpen(a)[id] {
			t.Fatalf("全部展开：%v", sectionOpen(a))
		}
	}
	a.foldAllSections(true)
	tt.Frame()
	a.openOnlySection(ids["乙组"])
	tt.Frame()
	tt.Frame()
	for _, id := range order {
		if sectionOpen(a)[id] != (id == ids["乙组"]) {
			t.Fatalf("openOnlySection：%v", sectionOpen(a))
		}
	}
}

// 展开分组里的行：悬停工具条有「复制」，排在发送后面（同剪贴页工具条）；图片卡复制写图。
func TestNoteRowToolbarCopy(t *testing.T) {
	a, tt := testApp(t, "要复制的一条")
	f, _ := a.store.SaveImage(whitePNG(t, 40, 30))
	img, _, _ := a.store.Add(store.Note{Section: store.SectionInbox, Kind: "image", Text: "图片 40×30", ImageFile: f, ImageW: 40, ImageH: 30})
	a.reload()
	tt.Frame()
	r, ok := tt.Find("要复制的一条")
	if !ok {
		t.Fatal(tt.Texts())
	}
	tt.Move(r.X+10, r.Y+r.H/2)
	tt.Frame()
	tt.Advance(200 * time.Millisecond)
	tt.Frame()
	if _, ok := tt.Find("复制原文（不脱敏）"); !ok {
		t.Fatalf("工具条应有复制：%v", tt.Texts())
	}
	a.sys = &writeSys{}
	n, ok := a.store.Note(img.ID)
	if !ok || n.ImageFile == "" {
		t.Fatalf("夹具：图片卡 %+v", n) // 落到纯文字分支会调真实剪贴板，无头下会一直等主线程
	}
	a.copyNote(n)
	if !strings.Contains(a.hudText, "已复制图片") {
		t.Fatalf("图片卡复制写图：%q", a.hudText)
	}
	// 横栏卡片窄：不加复制（再多一钮会溢出卡片）
	a.patchSettings(func(s *store.Settings) { s.SidebarEdge = "bottom" })
	a.reload()
	hb := ui.NewTester(a.panelView, 1200, 260)
	hb.Frame()
	hb.Advance(time.Second)
	hb.Frame()
	for _, s := range hb.Texts() {
		if strings.HasPrefix(s, "要复制的一条") {
			r, _ := hb.Find(s)
			hb.Move(r.X+10, r.Y+r.H/2)
		}
	}
	hb.Frame()
	hb.Advance(300 * time.Millisecond)
	hb.Frame()
	if _, ok := hb.Find("删除"); !ok {
		t.Fatalf("横栏卡片悬停应出工具条：%v", hb.Texts())
	}
	if _, ok := hb.Find("复制原文（不脱敏）"); ok {
		t.Fatal("横栏卡片工具条不加复制")
	}
}
