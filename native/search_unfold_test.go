package main

import (
	"fmt"
	"slices"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"

	"github.com/toskr/native/internal/store"
)

func storedShut(a *app, id string) bool {
	for _, s := range a.store.Sections() {
		if s.ID == id {
			return s.Collapsed
		}
	}
	return false
}

// 搜索时有命中的分组直接列出笔记，不用再点开文件夹（用户 2026-12-22）：键盘也选得到；存下的折叠状态不动，
// 清空搜索恢复原样；搜索期间点组头只临时收起这一组，换搜索词复位。
func TestSearchUnfoldsGroups(t *testing.T) {
	a, tt, ids, order := accordionApp(t)
	done, _, _ := a.store.Add(store.Note{Section: ids["乙组"], Text: "乙组 做完的 第 3 条"})
	_ = a.store.SetDone(done.ID, true)
	settle := func() {
		for range 3 {
			tt.Frame()
			tt.Advance(300 * time.Millisecond)
		}
		tt.Frame()
	}
	a.foldAllSections(true)
	settle()
	if tt.HasText("乙组 第 3 条") || len(a.notes) != 0 {
		t.Fatal("夹具：平时各组都合着")
	}
	search := func(q string) {
		a.searchOpen, a.query = true, q
		a.reload()
		settle()
	}
	search(`"第 3 条"`) // 加引号按整句找，不然「第 13 条」也算
	for _, s := range []string{"丙组 第 3 条", "甲组 第 3 条", "乙组 第 3 条", "乙组 做完的 第 3 条"} {
		if !tt.HasText(s) {
			t.Fatalf("搜索应直接列出 %q：%v", s, tt.Texts())
		}
	}
	shotLD(t, a, tt, "search")
	if len(a.notes) != 3 {
		t.Fatalf("键盘应能选到 3 条未完成的命中：%d", len(a.notes))
	}
	for _, id := range order {
		if !storedShut(a, id) {
			t.Fatal("搜索不该改存下的折叠状态")
		}
	}
	// 点文件夹图标：只临时收起这一组，别的照常列着
	r, _ := tt.Find("甲组")
	tt.ClickAt(r.X-12, r.Y+r.H/2)
	settle()
	if tt.HasText("甲组 第 3 条") || !tt.HasText("乙组 第 3 条") || !tt.HasText("丙组 第 3 条") || len(a.notes) != 2 {
		t.Fatalf("只应收起甲组：%v", tt.Texts())
	}
	a.foldAllSections(true) // ☰「全部折叠」同样只管这次搜索
	settle()
	if tt.HasText("乙组 第 3 条") || len(a.notes) != 0 {
		t.Fatalf("全部折叠应收起命中的各组：%v", tt.Texts())
	}
	search("第 4 条")
	if !tt.HasText("甲组 第 4 条") || !tt.HasText("乙组 第 4 条") {
		t.Fatalf("换搜索词后应重新直接列出：%v", tt.Texts())
	}
	search("")
	if tt.HasText("甲组 第 4 条") || len(a.notes) != 0 {
		t.Fatalf("清空搜索应恢复原来的折叠：%v", tt.Texts())
	}
	for _, id := range order {
		if !storedShut(a, id) {
			t.Fatal("搜索期间的收起 / 展开不该存盘")
		}
	}
}

// 几个大分组同时展开：展开动画走着的每一帧，看得见的地方都要有卡，不能先空一片。
func TestSearchUnfoldNoBlank(t *testing.T) {
	a, tt := testApp(t)
	for i := range 6 {
		id := a.store.AddSection(fmt.Sprintf("组%d", i))
		for j := range 40 {
			a.store.Add(store.Note{Section: id, Text: fmt.Sprintf("命中 %d-%d", i, j)})
		}
	}
	a.reload()
	a.foldAllSections(true)
	for range 3 {
		tt.Frame()
		tt.Advance(300 * time.Millisecond)
	}
	a.searchOpen, a.query = true, "命中"
	a.reload()
	for f := range 12 {
		tt.Frame()
		var ys []float32
		for i := range 6 {
			for j := range 40 {
				if r, ok := tt.Find(fmt.Sprintf("命中 %d-%d", i, j)); ok && r.Y > 100 && r.Y < 640 {
					ys = append(ys, r.Y)
				}
			}
		}
		slices.Sort(ys)
		prev := float32(100)
		for _, y := range append(ys, 640) {
			if f > 0 && y-prev > 140 {
				t.Fatalf("第 %d 帧 %v–%v 之间是空的", f, prev, y)
			}
			prev = y
		}
		tt.Advance(20 * time.Millisecond)
	}
}

// 「已完成」命中很多时仍收着（展开后不做窗口化），点一下照常展开。
func TestSearchManyDoneStaysFolded(t *testing.T) {
	a, tt := testApp(t, "命中 未完成")
	for i := range searchDoneMax + 1 {
		n, _, _ := a.store.Add(store.Note{Section: store.SectionInbox, Text: fmt.Sprintf("命中 做完 %d", i)})
		_ = a.store.SetDone(n.ID, true)
	}
	a.searchOpen, a.query = true, "命中"
	a.reload()
	tt.Frame()
	tt.Advance(time.Second)
	tt.Frame()
	if tt.HasText("命中 做完 0") {
		t.Fatal("超过上限的已完成应先收着")
	}
	if err := tt.Click(fmt.Sprintf("已完成 %d", searchDoneMax+1)); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	tt.Advance(time.Second)
	tt.Frame()
	if !tt.HasText("命中 做完 0") || a.doneOpen[store.SectionInbox] {
		t.Fatalf("点一下应只在这次搜索里展开 %v", tt.Texts())
	}
}

// 分组坞：名字独占整格宽，不再被条数挤成「收…」；拖到格上时标题行写出完整去向（名字再长也看得到）。
func TestNoteDockFullNames(t *testing.T) {
	a, tt := testApp(t, "甲卡")
	const long = "writing-prompts-for-long-articles"
	for _, name := range []string{"writing", "提示词收藏夹", long, "bot", "资料"} {
		id := a.store.AddSection(name)
		for j := range 11 {
			a.store.Add(store.Note{Section: id, Text: fmt.Sprintf("%s %d", name, j)})
		}
		if name == long {
			a.noteDockUse(id) // 排到第一页
		}
	}
	a.reload()
	tt.SetSize(panelMinW, 720) // 用户截图里的面板宽（最窄）：4 格时一格只有 52，改放 3 格
	tt.Frame()
	liftFirstRow(t, tt)
	tt.Advance(time.Second)
	tt.Frame()
	g, ok := tt.Find("放到「" + long + "」")
	if !ok || !tt.HasText("放到哪个分组") {
		t.Fatal("应出坞，长名分组在第一页", tt.Texts())
	}
	if g.W < 68 {
		t.Fatalf("窄面板一页应只放 3 格，一格 %v 宽", g.W)
	}
	tt.Move(g.X+g.W/2, g.Y+g.H/2)
	tt.Frame()
	tt.Frame()
	if a.dockOver != "放到「"+long+"」" || tt.HasText("放到哪个分组") {
		t.Fatalf("拖到格上标题行应换成完整去向：%q %v", a.dockOver, tt.Texts())
	}
	shotLD(t, a, tt, "dock-over")
	tt.Move(g.X+g.W/2, g.Y+300)
	tt.Frame()
	tt.Frame()
	if !tt.HasText("放到哪个分组") {
		t.Fatal("移开后标题行应复原", tt.Texts())
	}
	shotLD(t, a, tt, "dock-idle")
	if !dropOn(tt, "放到「"+long+"」") {
		t.Fatal("找不到格子")
	}
	tt.Advance(120 * time.Millisecond)
	tt.Frame()
	shotLD(t, a, tt, "dock-drop")
}

// 面板够宽一页 4 格，窄了 3 格；还没量到列表宽度时按 4 格。
func TestDockPerPage(t *testing.T) {
	for w, want := range map[float32]int{0: 4, 320: 3, 335: 3, 336: 4, 360: 4, 380: 4} {
		if got := dockPerPage(w, 10, 10); got != want {
			t.Errorf("列表宽 %v：一页 %d 格，应为 %d", w, got, want)
		}
	}
}

func shutAll(t *testing.T, a *app, tt *ui.Tester) {
	t.Helper()
	a.foldAllSections(true)
	for range 3 {
		tt.Frame()
		tt.Advance(300 * time.Millisecond)
	}
	tt.Frame()
}

// 搜索词是文件夹名（不分大小写）时列出整个文件夹：内容也命中的排前面；过滤词照常收窄；别的文件夹只列内容命中的。
func TestSearchByGroupName(t *testing.T) {
	a, tt := testApp(t, "收件箱里提到 bot 的", "无关的一条")
	id := a.store.AddSection("Bot")
	add := func(n store.Note) string {
		n.Section = id
		x, _, err := a.store.Add(n)
		if err != nil {
			t.Fatal(err)
		}
		return x.ID
	}
	_ = a.store.SetDone(add(store.Note{Text: "做完的"}), true)
	add(store.Note{Text: "讲 bot 的内容"})
	add(store.Note{Text: "乙", Tags: []string{"设计"}})
	add(store.Note{Text: "甲"}) // 新加的在最上面
	shutAll(t, a, tt)
	texts := func(ns []store.Note) (out []string) {
		for _, n := range ns {
			out = append(out, n.Text)
		}
		return
	}
	search := func(q string) {
		a.searchOpen, a.query = true, q
		a.reload()
		for range 3 {
			tt.Frame()
			tt.Advance(300 * time.Millisecond)
		}
		tt.Frame()
	}
	search("bot")
	var got []string
	for _, g := range a.noteGroups {
		if g.sec.ID == id {
			got = append(texts(g.open), texts(g.done)...)
		}
	}
	if want := []string{"讲 bot 的内容", "甲", "乙", "做完的"}; !slices.Equal(got, want) {
		t.Fatalf("文件夹名命中应列出整组、内容命中的在前：%v，应为 %v", got, want)
	}
	if !tt.HasText("甲") || !tt.HasText("做完的") || !tt.HasText("收件箱里提到 bot 的") || tt.HasText("无关的一条") {
		t.Fatalf("整组直接列出，别的文件夹只列内容命中的：%v", tt.Texts())
	}
	shotLD(t, a, tt, "by-name")
	search("bot #设计")
	if got := texts(a.notes); !slices.Equal(got, []string{"乙"}) {
		t.Fatalf("过滤词应照常收窄：%v", got)
	}
	search("#设计")
	if got := texts(a.notes); !slices.Equal(got, []string{"乙"}) {
		t.Fatalf("只写过滤词时不按名字匹配：%v", got)
	}
}

// ⌘K 输入文件夹名，↵ 打开：展开它、组头滚到列表顶、焦点在第一张卡，别的文件夹折叠状态不动。
func TestCommandOpensGroup(t *testing.T) {
	a, tt, ids, _ := accordionApp(t)
	last := a.store.AddSection("设置备忘")
	for j := range 8 {
		a.store.Add(store.Note{Section: last, Text: fmt.Sprintf("备忘 %d", j)})
	}
	for _, s := range a.store.Sections() {
		if s.ID == last || s.ID == ids["乙组"] {
			s.Collapsed = true
			_ = a.store.UpdateSection(s)
		}
	}
	a.reload()
	tt.Frame()
	open := func(q string) {
		tt.Key(ui.Cmd, ui.KeyK)
		tt.Frame()
		tt.Type(q)
		tt.Frame()
	}
	settle := func() {
		for range 30 {
			tt.Frame()
			tt.Advance(20 * time.Millisecond)
		}
		tt.Frame()
	}
	atTop := func(name string) {
		t.Helper()
		r, ok := tt.Find(name)
		if top := a.stick.view.Y; !ok || r.Y < top-1 || r.Y > top+12 {
			t.Fatalf("%s 的组头应在列表顶（%v）：%v %v", name, top, r, ok)
		}
	}
	open("乙组")
	if items := a.commandItems(a.cmdQuery); items[0].id != "sec:"+ids["乙组"] || items[0].hint != "10 条" {
		t.Fatalf("名字完全一致的分组应排最前：%v", cmdLabels(items))
	}
	tt.Advance(300 * time.Millisecond)
	shotLD(t, a, tt, "cmdk")
	tt.Key(0, ui.KeyEnter)
	settle()
	if a.cmdOpen || a.secReveal != "" || storedShut(a, ids["乙组"]) || !storedShut(a, last) || storedShut(a, ids["甲组"]) {
		t.Fatal("只应展开乙组，别的不动")
	}
	atTop("乙组")
	if cur, ok := a.current(); !ok || cur.Section != ids["乙组"] || !a.focusList || !tt.HasText(cur.Text) {
		t.Fatalf("焦点应在乙组第一张卡：%+v", cur.Text)
	}
	shotLD(t, a, tt, "cmdk-open")
	a.switchPage(pageClip) // 从别的页、带着搜索词和「只看此组」打开也一样
	a.query, a.noteFilter = "备忘", ids["甲组"]
	open("设置")
	if items := a.commandItems(a.cmdQuery); items[0].label != "打开设置" || !slices.Contains(cmdLabels(items), "设置备忘") {
		t.Fatalf("名字只是包含时动作仍在前：%v", cmdLabels(items))
	}
	tt.Type("备忘")
	tt.Frame()
	tt.Key(0, ui.KeyEnter)
	settle()
	if a.page != pageNotes || a.query != "" || a.noteFilter != "" || storedShut(a, last) || !tt.HasText("备忘 7") {
		t.Fatalf("应切回笔记页并展开设置备忘：page=%d %v", a.page, tt.Texts())
	}
}

// 收件箱在底部抽屉里时，⌘K 打开它 = 展开抽屉；空收件箱不列。
func TestCommandOpensInboxDrawer(t *testing.T) {
	a, tt := testApp(t, "收件箱里的一条")
	inboxDrawer = true
	a.store.AddSection("资料")
	a.reload()
	tt.Frame()
	find := func() int {
		return slices.IndexFunc(a.commandItems("收件箱"), func(it cmdItem) bool { return it.id == "sec:"+store.SectionInbox })
	}
	i := find()
	if i < 0 {
		t.Fatal("应能找到收件箱")
	}
	a.commandItems("收件箱")[i].run()
	if !a.inboxDrawerOpen() || a.secReveal != "" || len(a.notes) != 1 {
		t.Fatal("应展开收件箱抽屉")
	}
	a.store.Delete(a.notes[0].ID)
	a.reload()
	if find() >= 0 {
		t.Fatal("空收件箱不该列出来")
	}
}
