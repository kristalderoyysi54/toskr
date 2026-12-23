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

// cardTestApp：融合开着，剪贴、笔记（收件箱 + 两个分组）、任务都有内容；面板窗口按卡片开着时的宽度画，侧脊仍贴右缘。
func cardTestApp(t *testing.T) (*app, *ui.Tester) {
	t.Helper()
	a, _ := splitTestApp(t)
	cardSeed(a)
	old := fuseCursor
	fuseCursor = func() mygo.Point { return mygo.Point{} }
	t.Cleanup(func() { fuseCursor = old })
	w := a.fuseCardWindow(a.fuse)
	tt := ui.NewTester(a.panelView, w.Width, w.Height)
	settled(tt, false)
	return a, tt
}

func cardSeed(a *app) {
	now := time.Date(2026, 12, 22, 15, 20, 0, 0, time.Local)
	a.clock = func() time.Time { return now }
	add := func(sec, app, body string, ago time.Duration) string {
		n, _, _ := a.store.Add(store.Note{Section: sec, SourceApp: app, Text: body, CreatedAt: now.Add(-ago)})
		return n.ID
	}
	cl := store.SectionClipboard
	add(cl, "飞书", "明天下午 3 点评审，会议室改到 5 楼。", 26*time.Hour)
	add(cl, "Cursor", "SELECT id, status, cost_ms\nFROM callback_log\nWHERE cost_ms > 5000\nORDER BY created_at DESC;", 95*time.Minute)
	add(cl, "Claude", "连接数用满后，新请求会排队，排队时间算进总耗时。", 34*time.Minute)
	add(cl, "Cursor", "db.SetMaxOpenConns(20)\ndb.SetMaxIdleConns(5)\ndb.SetConnMaxLifetime(time.Hour)", 12*time.Minute)
	add(cl, "Ghostty", "req-7f31c9 网关转发 4,812ms，应用处理 96ms", 3*time.Minute)
	prompt, proj := a.store.AddSection("提示词库"), a.store.AddSection("超时排查")
	add(prompt, "Claude", "先复述需求，再列出假设，最后给出最小改动方案，不要改无关代码。", 200*time.Hour)
	add(proj, "备忘录", "要确认：超时的几笔是不是同一个商户", 5*time.Hour)
	add(proj, "Claude", "把排队等待时间单独打进日志，和处理时间分开看", 2*time.Hour)
	add(store.SectionInbox, "飞书", "高峰时段 10:00 到 11:30", 40*time.Minute)
	day := func(h, m int) time.Time { return time.Date(2026, 12, 22, h, m, 0, 0, time.Local) }
	a.store.AddTask(store.Task{Text: "给连接池等待时间加日志", Status: "doing", Priority: "high", DueAt: day(16, 30), DurationMin: 30})
	a.store.AddTask(store.Task{Text: "核对超时的几笔商户号", Status: "todo", Priority: "mid", DueAt: day(17, 30), DurationMin: 30})
	a.store.AddTask(store.Task{Text: "写排查结论", Status: "todo", DueAt: day(17, 30).AddDate(0, 0, 1)})
	a.reload()
}

// 每一格弹出自己那一页，侧脊留着、面板不展开；点另一格直接换页，再点一次收起。
func TestPageCardCells(t *testing.T) {
	a, tt := cardTestApp(t)
	f := a.fuse
	sec := a.store.Sections()[slices.IndexFunc(a.store.Sections(), func(s store.Section) bool { return s.Name == "超时排查" })].ID
	if !a.fuseSetFolder(f.cur.Bundle, sec) {
		t.Fatal("应能给当前应用指定笔记文件夹")
	}
	settled(tt, false)
	for _, x := range []struct {
		cell, icon string
		page       int
		filter     string
		see, hide  string
	}{
		{"打开剪贴板", "clipboard-list", pageClip, "", "req-7f31c9", "高峰时段"},
		{"打开笔记", "notebook-pen", pageNotes, "", "把排队等待时间", "req-7f31c9"},
		{"打开收件箱", "inbox", pageNotes, store.SectionInbox, "高峰时段", "把排队等待时间"},
		{"打开笔记文件夹 · 超时排查", "folder", pageNotes, sec, "把排队等待时间", "高峰时段"},
		{"打开笔记", "notebook-pen", pageNotes, "", "把排队等待时间", "req-7f31c9"},
		{"打开任务", "list-todo", pageTasks, "", "给连接池等待时间加日志", "把排队等待时间"},
	} {
		mustClick(t, tt, x.cell)
		settled(tt, false)
		if f.card.icon != x.icon || f.open || a.page != x.page || a.noteFilter != x.filter {
			t.Fatalf("%s：卡片=%q 展开=%v 页=%d 筛选=%q", x.cell, f.card.icon, f.open, a.page, a.noteFilter)
		}
		if !hasPart(tt, x.see) || hasPart(tt, x.hide) {
			t.Fatalf("%s：应有「%s」、没有「%s」：%v", x.cell, x.see, x.hide, tt.Texts())
		}
		if tt.HasText("融合") && tt.HasText("只看") {
			t.Fatal("卡片里不该有主面板的标题栏、筛选条", tt.Texts())
		}
		if !tt.HasText("现场") {
			t.Fatal("侧脊应留着", tt.Texts())
		}
		card, spine := f.cardHit[1], f.cardHit[0]
		w := a.fuseCardWindow(f)
		if len(f.cardHit) != 2 || spine.X != w.Width-fuseSpineW || card.X+card.Width > spine.X || card.Y < 0 || card.Y+card.Height > w.Height {
			t.Fatalf("%s：接鼠标的区域不对 %v，窗口 %v", x.cell, f.cardHit, w)
		}
	}
	mustClick(t, tt, "打开任务")
	settled(tt, false)
	if f.cardOn() || f.cardHit != nil || hasPart(tt, "给连接池等待时间加日志") {
		t.Fatal("再点一次应收起，窗口恢复整窗接鼠标", f.card, f.cardHit)
	}
}

func hasPart(tt *ui.Tester, s string) bool {
	return slices.ContainsFunc(tt.Texts(), func(x string) bool { return strings.Contains(x, s) })
}

// 收起：Esc（先退搜索再收）、点外面、发送后；钉住后点外面和发送都不收，Esc 仍收。总览、截图一律收。
func TestPageCardClose(t *testing.T) {
	a, tt := cardTestApp(t)
	f := a.fuse
	open := func(pin bool) {
		t.Helper()
		if !f.cardOn() {
			mustClick(t, tt, "打开剪贴板")
			settled(tt, false)
		}
		if f.card.pin != pin {
			mustClick(t, tt, map[bool]string{true: "钉住，点外面不收起", false: "取消钉住"}[pin])
			settled(tt, false)
		}
		if !f.cardOn() || f.card.pin != pin {
			t.Fatal("没打开", f.card)
		}
	}
	open(false)
	mustClick(t, tt, "搜索")
	settled(tt, false)
	tt.Key(0, ui.KeyEscape)
	if !f.cardOn() || a.searchOpen {
		t.Fatal("第一下 Esc 只退搜索")
	}
	tt.Key(0, ui.KeyEscape)
	if f.cardOn() {
		t.Fatal("第二下 Esc 应收起")
	}
	for _, x := range []struct {
		name string
		do   func()
		pin  bool // 钉住时还收不收
	}{
		{"点外面", a.blurHide, false},
		{"发送收面板", a.hidePanelNow, false},
		{"发送让键盘", a.yieldPanelFocus, false},
		{"Esc", func() { tt.Key(0, ui.KeyEscape) }, true},
		{"总览", func() { a.fuseToggleOverview(f) }, true},
		{"截图", func() { a.fuseShotHide(); a.fuseShotShow() }, true},
	} {
		open(false)
		x.do()
		if f.overview != nil {
			f.closeOverview()
		}
		if f.cardOn() {
			t.Fatalf("%s：应收起", x.name)
		}
		settled(tt, false)
		open(true)
		x.do()
		if f.overview != nil {
			f.closeOverview()
		}
		if f.cardOn() == x.pin {
			t.Fatalf("%s：钉住后收起=%v，应为 %v", x.name, !f.cardOn(), x.pin)
		}
		settled(tt, false)
	}
}

// 要用户确认、命令面板这些铺满整窗的层：卡片换成完整面板，停在同一页。
func TestPageCardToFull(t *testing.T) {
	a, tt := cardTestApp(t)
	f := a.fuse
	for name, do := range map[string]func(){
		"展开按钮": func() { mustClick(t, tt, "展开完整面板") },
		"命令面板": func() { tt.Key(ui.Cmd, ui.KeyK) },
		"快捷键":  func() { a.fuseSetOpen(true) },
	} {
		mustClick(t, tt, "打开笔记")
		settled(tt, false)
		do()
		waitFor(t, func() bool { tt.Frame(); return f.open })
		settled(tt, false)
		if f.cardOn() || a.page != pageNotes || !tt.HasText("融合") && !hasPart(tt, "收件箱") {
			t.Fatalf("%s：应换成完整面板并停在笔记页 %+v 页=%d", name, f.card, a.page)
		}
		a.cmdOpen = false
		a.fuseSetOpen(false)
		settled(tt, false)
	}
}

// 等用户确认的事不在卡片里画：钉住时也换成完整面板，确认条看得见；取消后不残留卡片。
func TestPageCardConfirmToFull(t *testing.T) {
	for name, ask := range map[string]func(a *app){
		"发送预检": func(a *app) { a.pending = []store.Note{{ID: "x", Text: "等预检的一条"}} },
		"回车确认": func(a *app) { a.enterAsk = []store.Note{{ID: "x", Text: "等回车的一条"}} },
	} {
		for _, pin := range []bool{false, true} {
			a, tt := cardTestApp(t)
			f := a.fuse
			a.fuseCardTap("clipboard-list", func() { t.Fatal("放得下") })
			f.card.pin = pin
			settled(tt, false)
			ask(a)
			waitFor(t, func() bool { tt.Frame(); return f.open })
			settled(tt, false)
			if f.cardOn() || !a.fuseHoldPanel() || a.page != pageClip {
				t.Fatalf("%s 钉住=%v：应换成完整面板等确认 %+v", name, pin, f.card)
			}
			tt.Key(0, ui.KeyEscape)
			settled(tt, false)
			if len(a.pending)+len(a.enterAsk) != 0 {
				t.Fatalf("%s：Esc 应取消确认", name)
			}
		}
	}
}

// 单击选中、双击发送：和主面板一样；发送时读得到这一条。
func TestPageCardRowClick(t *testing.T) {
	a, tt := cardTestApp(t)
	mustClick(t, tt, "打开剪贴板")
	settled(tt, false)
	mustClick(t, tt, "req-7f31c9 网关转发 4,812ms，应用处理 96ms")
	settled(tt, false)
	if cur, ok := a.current(); !ok || !strings.HasPrefix(cur.Text, "req-7f31c9") || a.fuse.open || !a.fuse.cardOn() {
		t.Fatal("单击应只选中这一条，卡片留着")
	}
}

// 高度：拖下沿调，每页各记，写盘后重读还在；双击复位。拖的时候上缘不动。
func TestPageCardHeight(t *testing.T) {
	a, tt := cardTestApp(t)
	f := a.fuse
	at := mygo.Point{X: 500, Y: 500}
	fuseCursor = func() mygo.Point { return at }
	mustClick(t, tt, "打开剪贴板")
	settled(tt, false)
	drag := func(dy int) {
		t.Helper()
		r, ok := tt.Find("拖动调高矮 · 双击复位")
		if !ok {
			t.Fatal("没有下沿把手")
		}
		x, y := r.X+r.W/2, r.Y+r.H/2
		tt.Press(x, y)
		tt.Frame()
		at.Y += dy
		tt.Move(x, y+float32(dy))
		tt.Frame()
		tt.Frame()
		tt.Release(x, y+float32(dy))
		tt.Frame()
		tt.Advance(time.Second)
	}
	before := a.fuseCardBox(f)
	drag(-110)
	after := a.fuseCardBox(f)
	if after.Height != before.Height-110 || after.Y != before.Y {
		t.Fatalf("往上拖 110：%v → %v", before, after)
	}
	drag(-2000)
	if h := a.fuseCardBox(f).Height; h != fuseCardMinH {
		t.Fatal("最矮", h)
	}
	drag(60)
	mustClick(t, tt, "打开任务")
	settled(tt, false)
	if h := a.fuseCardBox(f).Height; h != fuseCardPages[pageTasks].h {
		t.Fatal("任务页不该跟着变", h)
	}
	a.cardHeights = nil // 重启
	if c, n := a.fuseCardHeight(pageClip), a.fuseCardHeight(pageNotes); c != fuseCardMinH+60 || n != fuseCardPages[pageNotes].h {
		t.Fatal("重读后不对", c, n)
	}
	mustClick(t, tt, "打开剪贴板")
	settled(tt, false)
	r, _ := tt.Find("拖动调高矮 · 双击复位")
	for range 2 {
		tt.ClickAt(r.X+r.W/2, r.Y+r.H/2)
	}
	if h := a.fuseCardHeight(pageClip); h != fuseCardPages[pageClip].h {
		t.Fatal("双击应复位", h)
	}
	if raw, err := os.ReadFile(fuseCardPath()); err != nil || strings.Contains(string(raw), "clipboard") {
		t.Fatal("复位也要写盘", string(raw), err)
	}
}

// 外框太矮、或侧脊左边放不下时，点格子照旧展开完整面板；开着时变成放不下就收。
func TestPageCardFallback(t *testing.T) {
	a, tt := cardTestApp(t)
	f := a.fuse
	was := f.frame
	f.frame.Height = 230
	mustClick(t, tt, "打开剪贴板")
	if f.cardOn() || !f.open || a.page != pageClip {
		t.Fatal("外框太矮应展开完整面板", f.card, f.open)
	}
	a.fuseSetOpen(false)
	f.frame = was
	settled(tt, false)
	mustClick(t, tt, "打开剪贴板")
	if !f.cardOn() {
		t.Fatal("放得下就出卡片")
	}
	f.frame.X = -f.frame.Width + 200 // 拖到屏幕左缘外面，侧脊左边没地方
	a.fuseCardTick(f)
	if f.cardOn() {
		t.Fatal("放不下了应收起")
	}
}

// 卡片贴着格子、随界面缩放变大，任何外框高度都不出窗口。
func TestPageCardBox(t *testing.T) {
	a, _ := cardTestApp(t)
	f := a.fuse
	for _, zoom := range []int{85, 100, 125} {
		a.patchSettings(func(s *store.Settings) { s.UIZoom = zoom })
		for h := 420; h <= 1100; h += 40 {
			f.frame.Height = h
			for _, p := range []int{pageClip, pageNotes, pageTasks} {
				a.page = p
				for _, mid := range []int{30, 200, h - 80} {
					f.card = fusePageCard{icon: "x", mid: mid}
					w, r := a.fuseCardWindow(f), a.fuseCardBox(f)
					if r.Y < fuseCardPad || r.Y+r.Height > w.Height-fuseCardPad || r.X+r.Width+fuseCardGap+fuseSpineW != w.Width {
						t.Fatalf("缩放 %d 高 %d 页 %d 格 %d：卡片 %v 窗口 %v", zoom, h, p, mid, r, w)
					}
					if top := mid - fuseCardLead; top >= fuseCardPad && top+r.Height < w.Height-fuseCardPad && r.Y != top {
						t.Fatalf("放得下时上缘应对着格子：%d ≠ %d", r.Y, top)
					}
				}
			}
		}
	}
}

// 拖文字到格子：笔记进捕获分组、带来源、能撤销，重复的只提示；任务认时间，多行的整段进备注。
func TestSpineDropText(t *testing.T) {
	a, _ := cardTestApp(t)
	n0, t0 := len(a.store.Notes()), len(a.store.Tasks())
	if a.fuseDropText("notebook-pen", "  \n ") || len(a.store.Notes()) != n0 {
		t.Fatal("空白不存")
	}
	if !a.fuseDropText("notebook-pen", "  拖过来的一段话 ") {
		t.Fatal("应存成笔记")
	}
	i := slices.IndexFunc(a.store.Notes(), func(n store.Note) bool { return n.Text == "拖过来的一段话" })
	if i < 0 || a.store.Notes()[i].Section != store.SectionInbox || a.hudKind != "added" || a.hudUndo == nil {
		t.Fatal("应进收件箱并能撤销", i, a.hudKind)
	}
	if !a.fuseDropText("notebook-pen", "拖过来的一段话") || a.hudKind != "duplicate" || len(a.store.Notes()) != n0+1 {
		t.Fatal("重复的只提示", a.hudKind)
	}
	a.fuseDropText("notebook-pen", "另一段")
	a.hudUndo()
	if len(a.store.Notes()) != n0+1 {
		t.Fatal("撤销应删掉刚存的")
	}
	a.taskQuickOff = map[string]bool{"due": true}
	if !a.fuseDropText("list-todo", "明天下午3点对账\n流水号 88 和 91 对不上") {
		t.Fatal("应建成任务")
	}
	if !a.taskQuickOff["due"] {
		t.Fatal("速记框里点掉的片不该被改")
	}
	a.taskQuickOff = nil
	ts := a.store.Tasks()
	j := slices.IndexFunc(ts, func(x store.Task) bool { return strings.Contains(x.Text, "对账") })
	if j < 0 || len(ts) != t0+1 || ts[j].DueAt.Day() != 23 || ts[j].DueAt.Hour() != 15 || !strings.Contains(ts[j].Note, "流水号 88") {
		t.Fatalf("任务不对 %+v", ts)
	}
	a.hudUndo()
	if len(a.store.Tasks()) != t0 {
		t.Fatal("撤销应删掉任务")
	}
}

// 换成完整面板时窗口跟着变窄，卡片的残影会错位：不留。正常收起时照常淡出。
func TestPageCardNoGhost(t *testing.T) {
	ghost := func(full bool) bool {
		a, tt := cardTestApp(t)
		f := a.fuse
		a.fuseCardTap("clipboard-list", func() { t.Fatal("放得下") })
		settled(tt, false)
		b := a.fuseCardBox(f)
		x, y := b.X+4, b.Y+b.Height/2 // 卡片左缘里面一点：残影还在的话这里有颜色
		if tt.Image().RGBAAt(x, y).A == 0 {
			t.Fatal("卡片应画在这里")
		}
		if full {
			a.fuseSetOpen(true)
			f.slide = fusePanelSlide{active: true, frame: mygo.Rectangle{X: b.X + b.Width, Width: 60, Height: 560}} // 面板还没滑到这里
		} else {
			a.fuseCardClose("测试")
		}
		tt.Frame()
		tt.Advance(16 * time.Millisecond)
		return tt.Image().RGBAAt(x, y).A != 0
	}
	if !ghost(false) {
		t.Fatal("收起时应淡出")
	}
	if ghost(true) {
		t.Fatal("换成完整面板时不应留卡片的残影")
	}
}

// 卡片里自己摆的浮层可能伸出卡片：开着时整窗接鼠标，点卡片外的空处关掉它、卡片留着；关掉后空处又穿透。
func TestPageCardOverlayRegion(t *testing.T) {
	a, tt := cardTestApp(t)
	f := a.fuse
	a.fuseCardTap("clipboard-list", func() { t.Fatal("放得下") })
	settled(tt, false)
	n := a.store.Section(store.SectionClipboard)[1]
	for name, x := range map[string]struct {
		open func()
		on   func() bool
	}{
		"提醒":   {func() { a.remindPick = n.ID }, func() bool { return a.remindPick != "" }},
		"收到分组": {func() { a.clipPick = n.ID }, func() bool { return a.clipPick != "" }},
		"粘贴为":  {func() { a.openPasteAs(n) }, func() bool { return a.pasteAs.id != "" }},
	} {
		x.open()
		settled(tt, false)
		if w := a.fuseCardWindow(f); !x.on() || len(f.cardHit) != 1 || f.cardHit[0].Width != w.Width {
			t.Fatalf("%s开着时应整窗接鼠标 %v", name, f.cardHit)
		}
		tt.ClickAt(6, 600) // 卡片左下方的空处
		settled(tt, false)
		if x.on() || !f.cardOn() || len(f.cardHit) != 2 {
			t.Fatalf("%s：点空处应只关掉浮层 %v 卡片=%v", name, f.cardHit, f.cardOn())
		}
	}
}
