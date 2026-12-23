package main

import (
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"

	"github.com/toskr/native/internal/macos"
	"github.com/toskr/native/internal/store"
)

// 面2：鼠标停在列表上不动时，↑↓ 和回车按键盘选的走；输入后选中回到第一条；选中行滚进可见范围。
func TestPaletteStillMouseKeepsKeyboardChoice(t *testing.T) {
	a, tt := testApp(t, "一张卡")
	tt.Move(180, 200) // 列表弹出后正好在鼠标下面
	tt.Frame()
	tt.Key(ui.Cmd, ui.KeyK)
	tt.Frame()
	tt.Frame()
	if a.cmdCursor != 0 {
		t.Fatalf("刚打开应选中第一条，got %d", a.cmdCursor)
	}
	tt.Key(0, ui.KeyDown)
	tt.Frame()
	if a.cmdCursor != 1 {
		t.Fatalf("↓ 应到第二条，got %d", a.cmdCursor)
	}
	tt.Type("切")
	tt.Frame()
	tt.Frame()
	if a.cmdCursor != 0 {
		t.Fatalf("输入后回到第一条，got %d", a.cmdCursor)
	}
	tt.Move(180, 202)
	tt.Frame()
	if a.cmdCursor == 0 {
		t.Fatal("鼠标真的动了，悬停照常选中")
	}
	tt.Key(0, ui.KeyBackspace)
	tt.Frame()
	n := len(a.commandItems(""))
	for range n - 1 {
		tt.Key(0, ui.KeyDown)
		tt.Frame()
	}
	tt.Advance(time.Second)
	tt.Frame()
	last := a.commandItems("")[n-1].label
	if r, ok := tt.Find(last); !ok || a.cmdCursor != n-1 || r.Y+r.H > 56+720*0.7 {
		t.Fatalf("最后一条「%s」要滚进可见范围：%+v 选中 %d/%d", last, r, a.cmdCursor, n)
	}
}

// 笔1：右键哪张就编辑哪张——折叠区里已完成的、收起分组速览里的都不在可见列表里。
func TestRightClickEditOpensThatCard(t *testing.T) {
	a, tt := testApp(t, "未完成的第一张", "已经做完的那张")
	tt.SetSize(360, 1000)
	old := openDetailFn
	var opened string
	openDetailFn = func(_ *app, n store.Note) { opened = n.Text; a.detail.id = n.ID }
	t.Cleanup(func() { openDetailFn = old })
	done := noteByText(a, "已经做完的那张")
	_ = a.store.SetDone(done.ID, true)
	a.doneOpen[store.SectionInbox] = true
	a.reload()
	tt.Frame()
	tt.Advance(time.Second) // 等展开动画走完再点
	tt.Frame()
	a.selected = 0
	if err := tt.RightClick("已经做完的那张"); err != nil {
		t.Fatal(err)
	}
	if err := tt.ChooseMenuItem("编辑"); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	if opened != "已经做完的那张" {
		t.Fatalf("打开的是「%s」", opened)
	}
}

// 笔2：条上写几张就作用几张，收起的分组和已完成的也算；没显示的张数写在条上。
func TestChosenActsOnAllCounted(t *testing.T) {
	a, tt := testApp(t)
	sys := &recSys{}
	a.sys = sys
	a.target = macos.FrontApp{PID: 42, Name: "Cursor"}
	tt.SetSize(360, 900)
	one, two := a.store.AddSection("甲组"), a.store.AddSection("乙组")
	add := func(sec, s string) store.Note {
		n, _, err := a.store.Add(store.Note{Section: sec, Text: s})
		if err != nil {
			t.Fatal(err)
		}
		return n
	}
	b2, b1, c1 := add(one, "甲二"), add(one, "甲一"), add(two, "乙一")
	d := add(one, "甲组做完的")
	_ = a.store.SetDone(d.ID, true)
	for _, s := range a.store.Sections() {
		if s.ID == one {
			s.Collapsed = true
			_ = a.store.UpdateSection(s)
		}
	}
	a.reload()
	for _, n := range []store.Note{c1, b2, b1, d} {
		a.chosen.Add(n.ID)
	}
	tt.Frame()
	if got := noteIDs(a.chosenNotes()); !slices.Equal(got, []string{b1.ID, b2.ID, d.ID, c1.ID}) {
		t.Fatalf("按分组顺序收集全部勾选：%v", got)
	}
	if !tt.HasText("已选 4") || !tt.HasText("· 3 条没显示") {
		t.Fatalf("条上写明没显示的：%v", tt.Texts())
	}
	shotLD(t, a, tt, "chosen-hidden")
	a.deleteSelected(nil)
	if len(a.store.Notes()) != 0 || !strings.Contains(a.hudText, "4") {
		t.Fatalf("删除 4 张：剩 %d，气泡 %q", len(a.store.Notes()), a.hudText)
	}
	a.hudUndo()
	if len(a.store.Notes()) != 4 {
		t.Fatal("撤销放回全部")
	}
}

// 剪8：先勾一条再搜索勾第二条，两条都算；点「没显示」清掉搜索词。
func TestClipChosenSurvivesFilter(t *testing.T) {
	a, tt, notes := objFixture(t, 380)
	a.chosen.Add(notes["slip"].ID)
	tt.Frame()
	a.query = "评审"
	a.reload()
	a.chosen.Add(notes["text"].ID)
	tt.Frame()
	if got := noteIDs(a.chosenNotes()); !slices.Equal(got, []string{notes["slip"].ID, notes["text"].ID}) {
		t.Fatalf("两条都算、按点选顺序：%v", got)
	}
	if err := tt.Click("· 1 条没显示"); err != nil {
		t.Fatalf("%v：%v", err, tt.Texts())
	}
	tt.Frame()
	if a.query != "" || tt.HasText("· 1 条没显示") || a.chosen.Len() != 2 {
		t.Fatalf("点了清掉搜索词、勾选还在：query=%q n=%d", a.query, a.chosen.Len())
	}
	a.clipView = "image"
	a.reload()
	tt.Frame()
	if len(a.chosenNotes()) != 2 || !tt.HasText("· 2 条没显示") {
		t.Fatalf("图片视图里两条都没显示但都算：%v", tt.Texts())
	}
}

// 剪2：发过之后标成完成的内容再收一次，放回组顶并写明，可撤销。
func TestDuplicateOfDoneComesBack(t *testing.T) {
	a, tt := testApp(t, "别的一张", "发过的一段话")
	n := noteByText(a, "发过的一段话")
	now := time.Now()
	a.store.MarkSent([]string{n.ID}, now.Add(-3*24*time.Hour-time.Hour))
	if n = mustNote(t, a, n.ID); !n.Done {
		t.Fatal("发送后应自动标成已完成")
	}
	_ = a.store.SetCreatedAt(n.ID, now.Add(-5*24*time.Hour))
	a.sys = clipTextSys{text: "发过的一段话"}
	a.clipboardToFirstCard()
	tt.Frame()
	got := mustNote(t, a, n.ID)
	if got.Done || now.Sub(got.CreatedAt) > time.Minute || a.notes[0].ID != n.ID {
		t.Fatalf("取消完成、时间改成现在、在最上面：%+v", got)
	}
	if a.hudText != "已放回「收件箱」" || a.hudSub != "上次发送 3 天前" || a.hudTarget != n.ID {
		t.Fatalf("气泡：%q / %q", a.hudText, a.hudSub)
	}
	ht := ui.NewTester(a.hudView, hudW, hudH)
	ht.Frame()
	if !ht.HasText("上次发送 3 天前") {
		t.Fatalf("第二行：%v", ht.Texts())
	}
	shotLD(t, a, ht, "hud-back")
	a.hudUndo()
	if got = mustNote(t, a, n.ID); !got.Done || now.Sub(got.CreatedAt) < 4*24*time.Hour {
		t.Fatalf("撤销后仍是已完成、原来的时间：%+v", got)
	}
	// 点气泡 / ⌘K 定位到折叠的「已完成」里的卡：先展开它
	a.focusNote(got)
	tt.Frame()
	if !tt.HasText("发过的一段话") {
		t.Fatalf("定位时展开「已完成」：%v", tt.Texts())
	}
	a.clipboardToFirstCard()
	a.clipboardToFirstCard()
	if a.hudKind != "duplicate" || a.hudTarget != n.ID {
		t.Fatalf("没完成的重复仍写已存在：%s", a.hudKind)
	}
}

// 任1：筛选开着时，展开任务改标题要进标题框，不进搜索框。
func TestTaskFilterOpenLetsTitleType(t *testing.T) {
	a, tt := testApp(t)
	a.page, a.taskSub = pageTasks, 1
	x := a.store.AddTask(store.Task{Text: "报税资料"})
	a.reload()
	a.taskFilterOn = true
	tt.Frame()
	tt.Type("报税")
	tt.Frame()
	if a.taskFilter.query != "报税" {
		t.Fatalf("筛选栏刚打开应直接能打字，got %q", a.taskFilter.query)
	}
	a.openTaskEdit(x)
	tt.Frame()
	tt.Frame()
	tt.Type("甲")
	tt.Frame()
	if a.taskFilter.query != "报税" || !strings.Contains(a.taskTitle, "甲") {
		t.Fatalf("打的字要进标题：搜索框 %q 标题 %q", a.taskFilter.query, a.taskTitle)
	}
}

// 任1：筛选时 ↑↓、⇧ 连选只走看得见的；条件变了，不再显示的取消选中；Esc 不管焦点在哪都先清词再关栏。
func TestTaskFilterKeysAndChosenFollowVisible(t *testing.T) {
	a, tt := testApp(t)
	a.page, a.taskSub = pageTasks, 1
	for _, s := range []string{"报税一", "买菜", "寄快递", "报税二"} {
		a.store.AddTask(store.Task{Text: s})
	}
	a.reload()
	a.taskFilterOn, a.taskFilter = true, taskFilter{query: "报税"}
	tt.Frame()
	shown := filterTasks(a.tasks, a.taskFilter, a.now())
	if len(shown) != 2 {
		t.Fatalf("应筛出 2 条，got %d", len(shown))
	}
	if ids := a.taskNavIDs(a.now()); !slices.Equal(ids, []string{shown[0].ID, shown[1].ID}) {
		t.Fatalf("键盘顺序要和筛选结果一致：%v", ids)
	}
	a.taskChooseClick(shown[0].ID, ui.Cmd)
	a.taskChooseClick(shown[1].ID, ui.Shift)
	if len(a.taskChosen) != 2 {
		t.Fatalf("连选只选看得见的 2 条，got %d", len(a.taskChosen))
	}
	a.taskFilter.query = "报税一"
	tt.Frame()
	if n := len(a.chosenTasks()); n != 1 {
		t.Fatalf("不再显示的要取消选中，还剩 %d", n)
	}
	a.clearTaskChosen()
	tt.Frame()
	tt.ClickAt(180, 600) // 点空处，焦点离开搜索框
	tt.Frame()
	tt.Key(0, ui.KeyEscape)
	tt.Frame()
	if !a.taskFilterOn || a.taskFilter.query != "" {
		t.Fatalf("第一次 Esc 清关键词：开 %v 词 %q", a.taskFilterOn, a.taskFilter.query)
	}
	tt.Key(0, ui.KeyEscape)
	tt.Frame()
	if a.taskFilterOn {
		t.Fatal("第二次 Esc 关筛选栏")
	}
}
