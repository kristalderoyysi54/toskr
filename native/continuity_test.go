package main

import (
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/toskr/native/internal/macos"
	"github.com/toskr/native/internal/store"
)

// 连续性动画的无头核对：中间帧的位置落在起点与终点之间（是移过去的，不是跳过去的），末帧与静止状态重合。

func findY(t *testing.T, tt *ui.Tester, s string) float32 {
	t.Helper()
	r, ok := tt.Find(s)
	if !ok {
		t.Fatalf("找不到 %q：%v", s, tt.Texts())
	}
	return r.Y
}

// between：mid 严格落在 from 与 to 之间（留 1pt 余量，排除「还在起点」「已到终点」）。
func between(from, mid, to float32) bool {
	lo, hi := min(from, to), max(from, to)
	return mid > lo+1 && mid < hi-1
}

// 模式 h：新卡入库时下面的卡平移让位，删卡时下面的卡平移补位。
func TestContinuityRowsMoveOnInsertDelete(t *testing.T) {
	a, tt := testApp(t, "第一条笔记", "第二条笔记")
	from := findY(t, tt, "第二条笔记")
	a.store.Add(store.Note{Section: store.SectionInbox, Text: "新来的一条", SourceApp: "Safari"})
	tt.Frame()
	tt.Advance(60 * time.Millisecond)
	mid := findY(t, tt, "第二条笔记")
	tt.Advance(time.Second)
	to := findY(t, tt, "第二条笔记")
	if to == from {
		t.Fatalf("插入后第二条应换位置：%v", from)
	}
	if !between(from, mid, to) {
		t.Fatalf("插入：中间帧应在起止之间 from=%v mid=%v to=%v", from, mid, to)
	}
	// 删除最上面的一条：其余平移补位
	var id string
	for _, n := range a.store.Notes() {
		if n.Text == "新来的一条" {
			id = n.ID
		}
	}
	a.store.Delete(id)
	tt.Frame()
	tt.Advance(60 * time.Millisecond)
	mid2 := findY(t, tt, "第二条笔记")
	tt.Advance(time.Second)
	back := findY(t, tt, "第二条笔记")
	if back != from {
		t.Fatalf("删除后应回到原位 %v，实为 %v", from, back)
	}
	if !between(to, mid2, back) {
		t.Fatalf("删除：中间帧应在起止之间 from=%v mid=%v to=%v", to, mid2, back)
	}
}

// 减弱动态效果：不位移，直接到位。
func TestContinuityRowsReduceMotion(t *testing.T) {
	a, tt := testApp(t, "第一条笔记", "第二条笔记")
	tt.SetPreferences(ui.Preferences{ReduceMotion: true})
	tt.Frame()
	a.store.Add(store.Note{Section: store.SectionInbox, Text: "新来的一条", SourceApp: "Safari"})
	tt.Frame()
	tt.Advance(16 * time.Millisecond)
	mid := findY(t, tt, "第二条笔记")
	tt.Advance(time.Second)
	if to := findY(t, tt, "第二条笔记"); mid != to {
		t.Fatalf("减弱动效时应直接到位：%v → %v", mid, to)
	}
}

// 模式 h：换分组的卡从原位置移到新分组里（按卡片 ID 配对），不是原地消失、在新分组里重新出现。
func TestContinuityRowMovesAcrossSections(t *testing.T) {
	a, tt := testApp(t, "第一条笔记", "第二条笔记", "第三条笔记")
	sec := a.store.AddSection("稍后")
	a.store.Add(store.Note{Section: sec, Text: "占位卡", SourceApp: "Safari"})
	tt.Frame()
	tt.Advance(time.Second)
	from := findY(t, tt, "第一条笔记")
	var moved []store.Note
	for _, n := range a.store.Notes() {
		if n.Text == "第一条笔记" {
			moved = append(moved, n)
		}
	}
	a.moveNotesTo(moved, sec)
	tt.Frame()
	tt.Advance(60 * time.Millisecond)
	mid := findY(t, tt, "第一条笔记")
	tt.Advance(time.Second)
	to := findY(t, tt, "第一条笔记")
	if !between(from, mid, to) {
		t.Fatalf("换分组：中间帧应在起止之间 from=%v mid=%v to=%v", from, mid, to)
	}
}

// 模式 d：⌘F 打开搜索行时下面的内容平移让位、搜索框长出来；关闭时原路退回。
func TestContinuitySearchRowPushesContent(t *testing.T) {
	a, tt := testApp(t, "第一条笔记")
	from := findY(t, tt, "第一条笔记")
	a.searchOpen = true
	tt.Frame()
	tt.Advance(60 * time.Millisecond)
	mid := findY(t, tt, "第一条笔记")
	tt.Advance(time.Second)
	to := findY(t, tt, "第一条笔记")
	if !between(from, mid, to) {
		t.Fatalf("打开搜索：中间帧应在起止之间 from=%v mid=%v to=%v", from, mid, to)
	}
	a.searchOpen = false
	tt.Frame()
	tt.Advance(60 * time.Millisecond)
	mid = findY(t, tt, "第一条笔记")
	tt.Advance(time.Second)
	if back := findY(t, tt, "第一条笔记"); back != from || !between(to, mid, back) {
		t.Fatalf("关闭搜索：应原路退回 from=%v mid=%v back=%v", to, mid, back)
	}
}

// 模式 h（剪贴页）：删掉一行，下面的行平移补位。
func TestContinuityClipRowsMoveOnDelete(t *testing.T) {
	a, tt, notes := objFixture(t, 380)
	tt.Advance(time.Second)
	const probe = "明早九点站会"
	from := findY(t, tt, probe)
	a.store.Delete(notes["text"].ID)
	tt.Frame()
	tt.Advance(60 * time.Millisecond)
	mid := findY(t, tt, probe)
	tt.Advance(time.Second)
	to := findY(t, tt, probe)
	if !between(from, mid, to) {
		t.Fatalf("剪贴行删除：中间帧应在起止之间 from=%v mid=%v to=%v", from, mid, to)
	}
}

// tileTransition：换行的瓷砖不斜穿——被挤到下一行的从行首左侧进，补到上一行的从行尾右侧进；末列 / 首列的退场方向随之。
func TestContinuityTileWrapDirection(t *testing.T) {
	a := &app{}
	a.rowsSeen.next()
	a.rowInView = true
	a.tileTransition("x", 0, 2, 3, 110) // 上一帧：第 0 行末列
	a.rowsSeen.next()
	a.rowInView = true
	tr := a.tileTransition("x", 1, 0, 3, 110) // 这一帧：第 1 行首列
	if tr.Enter == nil || tr.Enter.X != -110 || tr.Exit == nil || tr.Exit.X != -110 {
		t.Fatalf("挤到下一行：应从左侧进、首列退场向左 %+v %+v", tr.Enter, tr.Exit)
	}
	a.rowsSeen.next()
	a.rowInView = true
	tr = a.tileTransition("x", 0, 2, 3, 110) // 补回上一行末列
	if tr.Enter == nil || tr.Enter.X != 110 || tr.Exit.X != 110 {
		t.Fatalf("补到上一行：应从右侧进 %+v", tr.Enter)
	}
	a.rowsSeen.next()
	a.rowInView = true
	if tr = a.tileTransition("y", 0, 1, 3, 110); tr.Enter == nil || tr.Enter.X != 0 || tr.Animation.Delay == 0 {
		t.Fatalf("新瓷砖：原地淡入并等让位过半 %+v", tr)
	}
	a.rowsSeen.next()
	if tr = a.tileTransition("y", 0, 1, 3, 110); tr.Enter != nil || tr.Exit != nil {
		t.Fatal("视口外不做进出场")
	}
}

// 模式 h / b：速记框回车，新任务行从速记框的位置长到列表里它的位置。
func TestContinuityQuickAddFliesIntoRow(t *testing.T) {
	a, tt := testApp(t)
	a.switchPage(pageTasks)
	a.taskSub = 1
	a.store.AddTask(store.Task{Text: "已有的一条"})
	tt.Frame()
	tt.Advance(time.Second)
	in, ok := tt.Find("点击进入闪念模式：随手记灵感") // 与速记框同一行
	if !ok {
		t.Fatal(tt.Texts())
	}
	a.taskDraft = "新的待办"
	tt.Frame()
	tt.Advance(50 * time.Millisecond)
	a.addTaskDraft()
	tt.Frame()
	tt.Advance(40 * time.Millisecond)
	mid := findY(t, tt, "新的待办")
	tt.Advance(time.Second)
	to := findY(t, tt, "新的待办")
	if !between(in.Y, mid, to) {
		t.Fatalf("新任务应从速记框移到行位 框=%v mid=%v 行=%v", in.Y, mid, to)
	}
}

// 模式 f：到期弹层从触发的 chip 长出来（中间帧的面板比终态小、靠近 chip），关着时内容不在半路露出来。
func TestContinuityDuePopoverGrowsFromChip(t *testing.T) {
	a, tt := testApp(t)
	a.switchPage(pageTasks)
	a.taskSub = 1
	a.store.AddTask(store.Task{Text: "要到期的事", DueAt: time.Now().Add(26 * time.Hour)})
	tt.Frame()
	tt.Advance(time.Second)
	chip, ok := tt.Find("修改到期时间")
	if !ok {
		t.Fatal(tt.Texts())
	}
	_ = tt.Click("修改到期时间")
	tt.Frame()
	if a.dueOpenID == "" {
		t.Fatal("应打开到期弹层")
	}
	tt.Advance(40 * time.Millisecond)
	mid, ok := tt.Find("清除到期")
	if !ok {
		t.Fatal(tt.Texts())
	}
	tt.Advance(time.Second)
	end, _ := tt.Find("清除到期")
	// 面板从 chip 的大小长开：途中里面的内容排在更小的框里，离 chip 更近
	if !(mid.Y < end.Y-1 && mid.Y > chip.Y-1) {
		t.Fatalf("弹层应从 chip 处长出 chip=%v mid=%v end=%v", chip, mid, end)
	}
	if _, open := popOpenAt["due-"+a.dueOpenID]; !open {
		t.Fatal("应记下打开时刻")
	}
}

// 模式 f：☰ 菜单从右上角（按钮处）长出来，条目在面板展开过半后才淡入。
func TestContinuityPanelMenuGrowsFromButton(t *testing.T) {
	a, tt := testApp(t, "一条")
	a.menuOpen = true
	tt.Frame()
	tt.Advance(40 * time.Millisecond)
	mid, ok := tt.Find("面板")
	if !ok {
		t.Fatal(tt.Texts())
	}
	tt.Advance(time.Second)
	end, _ := tt.Find("面板")
	if !(mid.X > end.X+1 && mid.Y < end.Y-1) {
		t.Fatalf("菜单应从右上角长出 mid=%v end=%v", mid, end)
	}
}

// 模式 b / c：竖栏预检对话框从被发送的那一行长成整面板——途中对话框标题在行与终态之间。
func TestContinuityPreflightGrowsFromRow(t *testing.T) {
	a, tt := testApp(t, "第一条笔记", "要发送的笔记", "第三条笔记")
	tt.Advance(time.Second)
	row := findY(t, tt, "要发送的笔记")
	var n store.Note
	for _, x := range a.store.Notes() {
		if x.Text == "要发送的笔记" {
			n = x
		}
	}
	a.target = macos.FrontApp{PID: 42, Name: "Cursor"}
	a.forceCheck = true
	a.checkSend([]store.Note{n})
	if len(a.pending) == 0 {
		t.Fatal("应进入预检")
	}
	tt.Frame()
	tt.Advance(30 * time.Millisecond)
	mid := findY(t, tt, "发送预检")
	tt.Advance(time.Second)
	end := findY(t, tt, "发送预检")
	if !between(end, mid, row) {
		t.Fatalf("对话框应从行长出来 行=%v mid=%v 终=%v", row, mid, end)
	}
}

// 模式 d（命令面板）：输入时留下的结果行从原位置移到新位置，不是整表瞬间替换。
func TestContinuityCommandPaletteFilterMoves(t *testing.T) {
	a, tt := testApp(t, "一条")
	a.cmdOpen = true
	tt.Frame()
	tt.Advance(time.Second)
	from := findY(t, tt, "切到内容页")
	a.cmdQuery = "切到"
	tt.Frame()
	tt.Advance(40 * time.Millisecond)
	mid := findY(t, tt, "切到内容页")
	tt.Advance(time.Second)
	to := findY(t, tt, "切到内容页")
	if !between(from, mid, to) {
		t.Fatalf("过滤后行应平移 from=%v mid=%v to=%v", from, mid, to)
	}
}

// 模式 g：选中胶囊前缘先走、后缘跟进，途中伸长并压扁，到位恢复原宽高。
func TestContinuityThumbStretch(t *testing.T) {
	t0 := time.Unix(0, 0)
	r := thumbRun{from: ui.Rect{X: 0, W: 40, H: 26}, to: ui.Rect{X: 100, W: 40, H: 26}, at: t0}
	l, rt, sq, done := r.edges(t0.Add(thumbSpan * 2 / 5))
	if done || rt-l <= 40 || sq <= 0 || sq > 0.15 {
		t.Fatalf("途中应伸长并压扁 l=%v r=%v sq=%v", l, rt, sq)
	}
	if lk, rk := l/100, (rt-40)/100; rk <= lk {
		t.Fatalf("往右走：右缘（前缘）应领先 左 %v 右 %v", lk, rk)
	}
	if l, rt, sq, done := r.edges(t0.Add(thumbSpan)); !done || l != 100 || rt != 140 || sq != 0 {
		t.Fatalf("到位应与静止状态重合 %v %v %v", l, rt, sq)
	}
	back := thumbRun{from: r.to, to: r.from, at: t0}
	l, rt, _, _ = back.edges(t0.Add(thumbSpan * 2 / 5))
	if (100-l)/100 <= (140-rt)/100 {
		t.Fatalf("往左走：左缘应领先 l=%v r=%v", l, rt)
	}
}

// 换页时页签胶囊走过去的途中不出错、到位后不再要帧。
func TestContinuityPageTabThumbSwitch(t *testing.T) {
	a, tt := testApp(t, "一条")
	tt.Advance(time.Second)
	a.switchPage(pageTasks)
	tt.Frame()
	tt.Advance(100 * time.Millisecond)
	if r := a.tabThumbs["page-tab"]; r == nil || r.from == r.to {
		t.Fatalf("应在移动中 %+v", r)
	}
	tt.Advance(time.Second)
	if tt.FramePending() {
		t.Fatal("到位后不应再要帧")
	}
}

// 剪贴视图切换与顶部页签换页同款：新视图从切换方向滑入（旧视图的退场残影不进文字表，靠中间帧截图目检）。
func TestContinuityClipViewSwapSlides(t *testing.T) {
	a, tt, _ := objFixture(t, 380)
	tt.Advance(time.Second)
	if a.clipView != "time" {
		t.Fatalf("初始视图 %q", a.clipView)
	}
	if err := tt.Click("按来源"); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	tt.Advance(50 * time.Millisecond)
	if a.clipView != "source" {
		t.Fatalf("应已换到按来源 %q", a.clipView)
	}
	mid, ok := tt.Find("微信")
	if !ok {
		t.Fatal(tt.Texts())
	}
	tt.Advance(time.Second)
	end, _ := tt.Find("微信")
	if mid.X <= end.X+1 {
		t.Fatalf("新视图应从右侧滑入 mid=%v end=%v", mid.X, end.X)
	}
}

// 关闭详情窗缩回卡片只在面板可见、卡片露着时做；无面板窗口（无头）时不拦关闭，照常走保存与回收。
func TestContinuityDetailShrinkFallback(t *testing.T) {
	a, _ := testApp(t, "一条")
	if a.shrinkDetail(&detailPane{}, nil) {
		t.Fatal("无面板窗口时不应拦下关闭")
	}
}
