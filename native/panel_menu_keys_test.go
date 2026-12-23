package main

import (
	"os"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/egoist/mygo"
	"github.com/egoist/mygo/ui"

	"github.com/toskr/native/internal/store"
)

// ☰ 菜单开着时键盘归菜单：背后的卡不动；↑↓ 移动、↵ 执行、→ 进二级页、← / Esc 返回再关闭。
func TestPanelMenuKeys(t *testing.T) {
	a, tt := testApp(t, "甲", "乙")
	a.reload()
	tt.Frame()
	tt.Key(0, ui.KeyDown) // 列表先有焦点
	tt.Frame()
	sel := a.selected
	a.menuOpen = true
	tt.Frame()
	if a.menuCur != 0 {
		t.Fatal("刚打开不高亮")
	}
	for _, k := range []ui.Key{ui.KeyD, ui.KeyX, ui.KeyP} {
		tt.Key(0, k)
		tt.Frame()
	}
	tt.Key(ui.Cmd, ui.KeyBackspace)
	tt.Frame()
	if len(a.store.Notes()) != 2 || a.chosen.Len() != 0 || slices.ContainsFunc(a.store.Notes(), func(n store.Note) bool { return n.Done }) {
		t.Fatalf("按键漏给了背后的卡 %+v 勾选=%d", a.store.Notes(), a.chosen.Len())
	}
	tt.Key(0, ui.KeyDown)
	tt.Frame()
	if a.menuCur != 1 || a.selected != sel {
		t.Fatalf("↓ 从菜单第一项开始 cur=%d selected=%d→%d", a.menuCur, sel, a.selected)
	}
	tt.Key(0, ui.KeyDown) // 第二项：紧凑列表
	tt.Frame()
	tt.Key(0, ui.KeyEnter)
	tt.Frame()
	if a.store.Settings().CardDensity != "compact" || a.menuOpen {
		t.Fatalf("↵ 应执行并收起 %q", a.store.Settings().CardDensity)
	}
	a.menuOpen = true
	tt.Frame()
	tt.Key(0, ui.KeyUp) // 从没有高亮按 ↑：最后一项
	tt.Frame()
	last := a.menuCur
	for !a.placementOpen && a.menuCur > 1 {
		tt.Key(0, ui.KeyRight)
		tt.Frame()
		if !a.placementOpen {
			tt.Key(0, ui.KeyUp)
			tt.Frame()
		}
	}
	if !a.placementOpen || last < 3 || a.menuCur != 2 {
		t.Fatalf("→ 应只在「位置与停靠」上进二级页 last=%d cur=%d", last, a.menuCur)
	}
	tt.Key(0, ui.KeyLeft)
	tt.Frame()
	if a.placementOpen || !a.menuOpen || a.menuCur < 2 {
		t.Fatalf("← 应回到上一级并停在原来那项 cur=%d", a.menuCur)
	}
	tt.Key(0, ui.KeySpace)
	tt.Frame()
	tt.Key(0, ui.KeyEscape)
	tt.Frame()
	if a.placementOpen || !a.menuOpen {
		t.Fatal("二级页里 Esc 先返回")
	}
	tt.Key(0, ui.KeyEscape)
	tt.Frame()
	if a.menuOpen {
		t.Fatal("再按 Esc 关闭")
	}
}

// 切换「保持面板展开」时说清点别处会不会收起。
func TestPinToggleSays(t *testing.T) {
	a, tt := testApp(t, "甲")
	a.pinned = true
	tt.Frame()
	press := func(want string, pinned bool) {
		t.Helper()
		a.hudText = ""
		tt.Key(ui.Cmd, ui.KeyP)
		tt.Frame()
		if a.pinned != pinned || a.hudText != want {
			t.Fatalf("pinned=%v 气泡=%q，应为 %v %q", a.pinned, a.hudText, pinned, want)
		}
	}
	press("点别处面板会收起", false)
	press("面板会一直留着", true)
	a.patchSettings(func(s *store.Settings) { s.KeepOnBlur = true })
	press("设置里关了「失焦自动隐藏」，面板仍会留着", false)
}

// 拾起的卡在换页、打开搜索时放下（打开详情要真窗口，在实机清单里），之后的 ↑↓ 不再改它的顺序。
func TestLiftedCardDropsOnLeave(t *testing.T) {
	for name, leave := range map[string]func(a *app){
		"换页":  func(a *app) { a.switchPage(pageClip) },
		"搜索":  func(a *app) { a.searchOpen = true },
		"换子页": func(a *app) { a.noteSub = subMessages },
	} {
		a, tt := testApp(t, "甲", "乙", "丙")
		a.reload()
		tt.Frame()
		order := func() string {
			var s []string
			for _, n := range a.store.Notes() {
				s = append(s, n.Text)
			}
			return strings.Join(s, " ")
		}
		a.kbPickUp(a.notes[0].ID)
		tt.Frame()
		before := order()
		leave(a)
		tt.Frame()
		if a.kbd.id != "" || a.hudText != "已放下" {
			t.Fatalf("%s：应放下 %q %q", name, a.kbd.id, a.hudText)
		}
		tt.Key(0, ui.KeyDown)
		tt.Frame()
		if order() != before {
			t.Fatalf("%s：看不见的卡被挪动了 %s → %s", name, before, order())
		}
	}
}

// 屏缘停够 0.2 秒才唤回；唤回后鼠标还在屏缘不算离开；外侧紧挨着别的屏不贴边。
func TestEdgeDwellAndSeam(t *testing.T) {
	a := &app{}
	if a.edgeRecall(true) || a.edgeRecall(false) || a.edgeRecall(true) || !a.edgeRecall(true) {
		t.Fatal("划过不唤回，连续两拍才唤回")
	}
	e := &edgeAnchor{x: 1132, y: 100, w: 380, h: 800, line: 1512, monH: 982}
	if !a.edgeStaying(e, 1510, 20) || !a.edgeStaying(e, 1510, 20) {
		t.Fatal("停在面板高度之外的屏缘不算离开")
	}
	if a.edgeStaying(e, 1300, 300) || a.edgeStaying(e, 1510, 20) {
		t.Fatal("进过面板之后照常判断离开")
	}
	at := func(x, y, w, h int) mygo.Display {
		return mygo.Display{Bounds: mygo.Rectangle{X: x, Y: y, Width: w, Height: h}}
	}
	main := at(0, 0, 1512, 982)
	for _, c := range []struct {
		name string
		ds   []mygo.Display
		axis int
		want bool
	}{
		{"一块屏", []mygo.Display{main}, edgeRight, false},
		{"右边有屏", []mygo.Display{main, at(1512, 0, 1920, 1080)}, edgeRight, true},
		{"右边的屏只挨着下半截", []mygo.Display{main, at(1512, 700, 1920, 1080)}, edgeRight, true},
		{"左边有屏", []mygo.Display{main, at(-1920, 0, 1920, 1080)}, edgeRight, false},
		{"下面有屏", []mygo.Display{main, at(0, 982, 1920, 1080)}, edgeBottom, true},
		{"底栏右边有屏", []mygo.Display{main, at(1512, 0, 1920, 1080)}, edgeBottom, false},
	} {
		e := edgeAnchor{x: 1132, y: 100, w: 380, h: 800, line: 1512, axis: c.axis}
		if c.axis == edgeBottom {
			e = edgeAnchor{x: 200, y: 700, w: 1100, h: 282, line: 982, axis: c.axis}
		}
		if got := e.screenBeyond(c.ds); got != c.want {
			t.Errorf("%s: %v", c.name, got)
		}
	}
}

// 托盘：恢复时刻写几点（隔天带日子），不写会过时的分钟数；逾期任务列最早三条，隐身只有数量。
func TestTrayPauseAndOverdue(t *testing.T) {
	a, _ := testApp(t)
	now := time.Date(2026, 12, 23, 14, 30, 0, 0, time.Local)
	a.clock = func() time.Time { return now }
	a.pauseClipboard(60)
	if got := a.clipResumeAt(); got != "15:30" || a.trayTip("paused") != "Toskr · 已暂停记录剪贴板，15:30 恢复" {
		t.Fatal(got, a.trayTip("paused"))
	}
	now = now.Add(25 * time.Minute)
	if got := a.clipResumeAt(); got != "15:30" {
		t.Fatal(got)
	}
	now = time.Date(2026, 12, 23, 23, 0, 0, 0, time.Local)
	a.pauseClipboard(180)
	if got := a.clipResumeAt(); got != "明天 02:00" {
		t.Fatal(got)
	}
	key := a.trayKey()
	for i, d := range []time.Duration{30 * time.Minute, 26 * time.Hour, 3 * time.Hour, 50 * time.Hour} {
		a.store.AddTask(store.Task{Text: "很长很长很长很长的任务标题" + itoa(i), DueAt: now.Add(-d)})
	}
	a.reload()
	n, list := a.trayOverdue()
	if n != 4 || len(list) != 3 || list[0].label != "很长很长很长很长的任务标题3 · 2 天前" || list[2].label != "很长很长很长很长的任务标题2 · 3 小时前" {
		t.Fatalf("%d %+v", n, list)
	}
	if a.trayKey() == key {
		t.Fatal("逾期变了菜单要重建")
	}
	for name, do := range map[string]func(store.Task){
		"完成": func(x store.Task) { a.setTaskStatus(x, "done") },
		"推迟": func(x store.Task) { a.moveTasksTo([]store.Task{x}, now.Add(time.Hour), "") },
	} {
		x := a.tasks[0]
		a.trayStale = false
		do(x)
		if !a.trayStale {
			t.Errorf("%s任务后托盘菜单没跟着刷新", name)
		}
		_ = a.store.UpdateTask(x)
		a.reload()
	}
	key = a.trayKey()
	now = now.Add(5 * time.Minute)
	if a.trayKey() != key {
		t.Fatal("过几分钟不该重建菜单")
	}
	a.patchSettings(func(s *store.Settings) { s.Stealth = true })
	if n, list := a.trayOverdue(); n != 4 || list != nil {
		t.Fatalf("隐身时只写数量 %d %+v", n, list)
	}
}

// ⌘K：换页命令跟着页签的名字；常用词、拼音、首字母都搜得到；名字命中的排在别名命中前面。
func TestCommandAliases(t *testing.T) {
	a, _ := testApp(t, "一张卡")
	a.patchSettings(func(s *store.Settings) {
		s.ClipboardWatch, s.SecretEnabled, s.MessagesEnabled, s.SubscriptionsEnabled = true, false, false, false
	})
	first := func(q string) string { return cmdLabels(a.commandItems(q))[0] }
	for q, want := range map[string]string{
		"笔记": "切到笔记页", "内容": "切到笔记页", "任务": "切到任务页", "提醒": "切到任务页", "今天": "打开今天",
		"jietu": "区域截图", "截屏": "区域截图", "升级": "检查更新", "rb": "写日报", "图钉": "保持面板展开", "勿扰": "开启隐身模式（不弹捕获提示）", "夜间": "主题：深色",
	} {
		if got := first(q); got != want {
			t.Errorf("搜「%s」第一条是「%s」，应为「%s」", q, got, want)
		}
	}
	a.store.Add(store.Note{Section: store.SectionInbox, Text: "report draft"})
	if got := first("r"); got != "report draft" {
		t.Errorf("一个字母不匹配别名，要找的卡片应排最前，实际「%s」", got)
	}
	if got := cmdLabels(a.commandItems("zanting")); len(got) < 2 {
		t.Errorf("搜 zanting 没有暂停命令 %v", got)
	}
	a.patchSettings(func(s *store.Settings) { s.SecretEnabled, s.SubscriptionsEnabled = true, true })
	if got := cmdLabels(a.commandItems("")); !slices.Contains(got, "切到内容页") || !slices.Contains(got, "切到提醒页") || slices.Contains(got, "切到笔记页") {
		t.Errorf("命令名要跟着页签 %v", got)
	}
	a.switchPage(pageTasks)
	if slices.Contains(cmdLabels(a.commandItems("")), "搜索当前页") {
		t.Error("任务页没有页内搜索，不列")
	}
	for id := range cmdAlias { // 别名表里没有写错的编号
		if !slices.ContainsFunc([]string{"send-", "preflight-", "scene-seal", "boss", "shade-all", "clip-", "collect-", "stealth-", "theme-", "fusion", "join"}, func(p string) bool { return strings.HasPrefix(id, p) }) &&
			!slices.ContainsFunc(append(a.commandItems(""), cmdItem{id: "search"}), func(it cmdItem) bool { return it.id == id }) {
			t.Errorf("别名「%s」对不上任何命令", id)
		}
	}
}

// ⌘K：用过三条以上才列「最近用过」，重开应用还在，文件里只有命令编号；暂停时长在二级里选，Esc 退回。
func TestCommandRecentAndPause(t *testing.T) {
	a, tt := testApp(t, "秘密计划", "乙")
	a.patchSettings(func(s *store.Settings) { s.ClipboardWatch = true })
	a.reload()
	use := func(q string) {
		t.Helper()
		tt.Key(ui.Cmd, ui.KeyK)
		tt.Frame()
		tt.Type(q)
		tt.Frame()
		tt.Key(0, ui.KeyEnter)
		tt.Frame()
	}
	use("紧凑")
	use("切到剪贴")
	use("秘密计划") // 打开卡片不算命令
	if got := a.commandItems(""); got[0].group == "最近用过" {
		t.Fatal("没到三条不该出现")
	}
	use("暂停 30")
	got := cmdLabels(a.commandItems(""))
	if !slices.Contains(got, "恢复记录剪贴板") || got[0] != "切到剪贴页" || got[1] != "切换为舒适列表" {
		t.Fatalf("新的在前、暂停着时不列暂停 %v", got[:4])
	}
	a.pauseClipboard(0)
	a.cmdRecent = nil // 重开应用：从文件读
	got = cmdLabels(a.commandItems(""))
	if got[0] != "暂停记录剪贴板 · 暂停 30 分钟" || got[1] != "切到剪贴页" || strings.Count(strings.Join(got, "\n"), "切到剪贴页") != 1 {
		t.Fatalf("最近用过 %v", got[:5])
	}
	if b, _ := os.ReadFile(a.cmdRecentPath()); string(b) != `["clip-pause-30","page-clipboard","density"]` {
		t.Fatalf("文件里只该有命令编号 %s", b)
	}
	if n := strings.Count(strings.Join(got, "\n"), "暂停记录剪贴板"); n != 2 { // 最近那条 + 合成的那条
		t.Fatalf("暂停占了 %d 行", n)
	}
	use("暂停")
	if !a.cmdOpen || !a.cmdPause || !tt.HasText("暂停 8 小时") || tt.HasText("打开设置") {
		t.Fatalf("应在同一弹层里选时长 %v", tt.Texts())
	}
	tt.Key(0, ui.KeyEscape)
	tt.Frame()
	if !a.cmdOpen || a.cmdPause || a.commandItems("")[a.cmdCursor].id != "clip-pause" {
		t.Fatal("Esc 退回命令列表，停在刚才那条")
	}
	tt.Key(0, ui.KeyEnter)
	tt.Frame()
	tt.Key(0, ui.KeyDown)
	tt.Key(0, ui.KeyEnter)
	tt.Frame()
	if left := a.store.Settings().ClipPauseUntil.Sub(a.now()); a.cmdOpen || left < 29*time.Minute || left > 30*time.Minute {
		t.Fatalf("应暂停 30 分钟并关掉面板 %v", left)
	}
}

func TestMenuAndCommandShots(t *testing.T) {
	if shotPath("") == "" {
		t.Skip("只在 TOSKR_SHOT_DIR 设了时出图")
	}
	base := curScheme
	defer func() { curScheme = base }()
	for _, scheme := range []string{"", "platinum"} {
		a, tt := testApp(t, "周报草稿", "另一条")
		a.pinned = true
		a.patchSettings(func(s *store.Settings) { s.ClipboardWatch = true })
		if scheme != "" {
			a.setStyleTheme(scheme)
		}
		a.cmdRecent = []string{"clip-pause-30", "page-clipboard", "density"}
		a.menuOpen = true
		tt.Frame()
		tt.Key(0, ui.KeyDown)
		tt.Key(0, ui.KeyDown)
		shotLD(t, a, tt, "menu"+scheme)
		a.menuOpen = false
		a.openCommands()
		shotLD(t, a, tt, "cmd"+scheme)
		a.cmdPause = true
		shotLD(t, a, tt, "cmdpause"+scheme)
	}
}
