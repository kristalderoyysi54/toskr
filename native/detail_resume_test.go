package main

import (
	"strings"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"

	"github.com/toskr/native/internal/store"
)

// paraText：n 段正文，一段一行。
func paraText(n int) string {
	var b strings.Builder
	for i := range n {
		b.WriteString("第 " + itoa(i+1) + " 段：把回调的超时和重试对齐，核对日志里的订单号，补上缺的用例。\n\n")
	}
	return b.String()
}

// reopen 关掉详情窗再打开 n（真窗口要有运行中的应用：这里照 openDetailThen 收尾、换一份新状态）。
func reopen(t *testing.T, a *app, n store.Note) *ui.Tester {
	t.Helper()
	a.leaveDetail()
	dt := detailTester(t, a, n)
	settled(dt, false)
	return dt
}

// 长卡滚下去之后关窗再打开、换走再换回来，都回到原来的地方；右下角「从头看」回到开头。
func TestDetailComesBack(t *testing.T) {
	a, _ := testApp(t)
	short := addNote(t, a, store.Note{Section: store.SectionInbox, Text: "短的一张"})
	long := addNote(t, a, store.Note{Section: store.SectionInbox, Text: paraText(80)})
	dt := detailTester(t, a, long)
	if dt.HasText("从头看") {
		t.Fatal("第一次打开不该有「从头看」")
	}
	dt.Scroll(280, 270, 0, 1200)
	settled(dt, false)
	if y := a.detail.scroll.Y; y != 1200 {
		t.Fatalf("先滚下去 %v", y)
	}
	dt = reopen(t, a, long)
	if y := a.detail.scroll.Y; y != 1200 {
		t.Fatalf("关窗再打开停在 %v", y)
	}
	a.swapDetail(short)
	settled(dt, false)
	if dt.HasText("从头看") {
		t.Fatal("短卡没有「从头看」")
	}
	a.swapDetail(long)
	settled(dt, false)
	if y := a.detail.scroll.Y; y != 1200 {
		t.Fatalf("换走再换回来停在 %v", y)
	}
	mustClick(t, dt, "从头看")
	dt.Advance(2 * time.Second)
	dt.Frame()
	if y := a.detail.scroll.Y; y != 0 || dt.HasText("从头看") {
		t.Fatalf("应回到开头并收起按钮 %v", y)
	}
	reopen(t, a, long)
	if y := a.detail.scroll.Y; y != 0 {
		t.Fatalf("回到过开头，下次就从头开始 %v", y)
	}
}

// 哪些情况不回到旧位置：从搜索打开、正文改过、读到底、不到两屏、直接进编辑。
func TestDetailComesBackRules(t *testing.T) {
	a, tt := testApp(t)
	long := addNote(t, a, store.Note{Section: store.SectionInbox, Text: paraText(80)})
	leaveAt := func(n store.Note, y float32) *ui.Tester {
		t.Helper()
		a.readAt = nil
		dt := reopen(t, a, n)
		dt.Scroll(280, 270, 0, y)
		settled(dt, false)
		a.leaveDetail()
		return dt
	}
	open := func(n store.Note) (*ui.Tester, float32) {
		t.Helper()
		dt := detailTester(t, a, n)
		settled(dt, false)
		return dt, a.detail.scroll.Y
	}

	leaveAt(long, 1200)
	searchFor(a, tt, "第 5 段")
	*a.detail = detailState{id: long.ID, pickAnchor: -1, pickEnd: -1, editSel: [2]int{-1, -1}}
	a.findFromSearch(long)
	dt := ui.NewTester(a.detailView, 560, 540)
	settled(dt, false)
	dt.Advance(2 * time.Second)
	dt.Frame()
	if y := a.detail.scroll.Y; !a.detail.findOn || y > 400 || dt.HasText("从头看") {
		t.Fatalf("从搜索打开应跳到命中处 findOn=%v y=%v", a.detail.findOn, y)
	}
	searchFor(a, tt, "")

	leaveAt(long, 1200)
	if err := a.store.Update(long.ID, long.Text+"补一句。"); err != nil {
		t.Fatal(err)
	}
	long = mustNote(t, a, long.ID)
	if dt, y := open(long); y != 0 || dt.HasText("从头看") {
		t.Fatalf("正文改过就从头开始 %v", y)
	}

	leaveAt(long, 9999)
	if _, y := open(long); y != 0 {
		t.Fatalf("读到底的下次从头开始 %v", y)
	}

	mid := addNote(t, a, store.Note{Section: store.SectionInbox, Text: paraText(30)})
	leaveAt(mid, 200)
	if m := a.detail.scroll.MaxY; m <= 200 || m > 540 {
		t.Fatalf("这张应是一到两屏之间 %v", m)
	}
	if _, y := open(mid); y != 0 {
		t.Fatalf("不到两屏的不记 %v", y)
	}

	leaveAt(long, 1200)
	*a.detail = detailState{id: long.ID, pickAnchor: -1, pickEnd: -1, editSel: [2]int{-1, -1}}
	a.enterDetailEdit(long)
	dt = ui.NewTester(a.detailView, 560, 540)
	settled(dt, false)
	if y := a.detail.scroll.Y; y != 0 || dt.HasText("从头看") {
		t.Fatalf("直接进编辑的从头开始 %v", y)
	}
}

// 换走时还没画过一帧（一路按着 ↑↓ 扫过去），记着的位置还在。
func TestDetailComesBackAfterPassing(t *testing.T) {
	a, _ := testApp(t)
	short := addNote(t, a, store.Note{Section: store.SectionInbox, Text: "短的一张"})
	long := addNote(t, a, store.Note{Section: store.SectionInbox, Text: paraText(80)})
	dt := detailTester(t, a, long)
	dt.Scroll(280, 270, 0, 1200)
	settled(dt, false)
	for range 3 {
		a.swapDetail(short)
		a.swapDetail(long)
	}
	settled(dt, false)
	if y := a.detail.scroll.Y; y != 1200 {
		t.Fatalf("应还是 1200，现在 %v", y)
	}
	dt.Key(0, ui.KeyDown) // 接着用 ↓ 往下读，从这里开始
	dt.Frame()
	dt.Advance(time.Second)
	dt.Frame()
	if y := a.detail.scroll.Y; y != 1200+detailKeyStep {
		t.Fatalf("↓ 应从 1200 接着滚 %v", y)
	}
	if !dt.HasText("从头看") {
		t.Fatal("只滚了一点，按钮还在")
	}
	dt.Scroll(280, 270, 0, 300)
	settled(dt, false)
	if dt.HasText("从头看") {
		t.Fatal("滚开半屏就收起")
	}
}

// 这次的窗口宽窄不同（停进融合的一栏）：按读到几成对齐，不是按原来的点数。
func TestDetailComesBackOtherWidth(t *testing.T) {
	a, _ := testApp(t)
	long := addNote(t, a, store.Note{Section: store.SectionInbox, Text: paraText(80)})
	dt := detailTester(t, a, long)
	dt.Scroll(280, 270, 0, 900)
	settled(dt, false)
	was := a.detail.scroll.Y / a.detail.scroll.MaxY
	a.leaveDetail()
	*a.detail = detailState{id: long.ID, pickAnchor: -1, pickEnd: -1, editSel: [2]int{-1, -1}}
	narrow := ui.NewTester(a.detailView, 320, 540)
	settled(narrow, false)
	s := a.detail.scroll
	if now := s.Y / s.MaxY; s.MaxY < 2000 || abs32(now-was) > 0.01 {
		t.Fatalf("原来读到 %.2f，现在停在 %.2f（共 %v）", was, now, s.MaxY)
	}
	narrow.SetSize(560, 540) // 窗口从卡片长到原来的宽：回到原处
	settled(narrow, false)
	narrow.Frame()
	if y := a.detail.scroll.Y; y != 900 {
		t.Fatalf("长回原来的宽应停在 900，现在 %v", y)
	}
}

// 关窗时窗口先缩回卡片再真正关：记的是缩之前的位置，不是缩小后重排过的。
func TestDetailComesBackAfterShrink(t *testing.T) {
	a, _ := testApp(t)
	long := addNote(t, a, store.Note{Section: store.SectionInbox, Text: paraText(80)})
	dt := detailTester(t, a, long)
	dt.Scroll(280, 270, 0, 1200)
	settled(dt, false)
	a.detail.leavingAt, a.detail.left = time.Now(), a.detail.readPos() // shrinkDetail 开始时
	dt.SetSize(200, 80)
	settled(dt, false)
	if a.detail.scroll.MaxY < 3000 {
		t.Fatalf("缩小后正文应变长 %v", a.detail.scroll.MaxY)
	}
	reopen(t, a, long)
	if y := a.detail.scroll.Y; y != 1200 {
		t.Fatalf("应回到 1200，现在 %v", y)
	}
}

// 「从头看」浅、深、Platinum、英文、窄窗、带缩略条各出一张图。
func TestDetailBackTopShots(t *testing.T) {
	if shotPath("") == "" {
		t.Skip("set TOSKR_SHOT_DIR")
	}
	a, _ := testApp(t)
	old := curScheme
	t.Cleanup(func() { curScheme = old; setLanguage("zh", nil) })
	md := "# 方案二：翻倍间隔\n\n" + paraText(20) + "## 上线步骤\n\n" + paraText(20) + "## 回滚\n\n" + paraText(20)
	long := addNote(t, a, store.Note{Section: store.SectionInbox, Text: md, SourceApp: "Claude"})
	pics := addNote(t, a, store.Note{Section: store.SectionInbox, Text: paraText(60), SourceApp: "Claude", Attachments: addColorImages(t, a, 3)})
	shot := func(n store.Note, w int, name string) {
		t.Helper()
		*a.detail = detailState{id: n.ID, pickAnchor: -1, pickEnd: -1, editSel: [2]int{-1, -1}}
		a.readAt = map[string]readMark{n.ID: {y: 900, max: 1800, view: 540, body: bodySum(mustNote(t, a, n.ID))}}
		dt := ui.NewTester(a.detailView, w, 540)
		dt.SetScale(2)
		dt.Move(float32(w)/2, 200)
		settled(dt, false)
		if !dt.HasText(tr("从头看")) {
			t.Fatalf("%s：没有按钮 %v", name, dt.Texts())
		}
		if isTheme(curScheme) || name == "backtop-en" {
			save(t, shotPath(name+".png"), dt.Image())
			return
		}
		shotLD(t, a, dt, name)
	}
	shot(long, 560, "backtop")
	shot(long, 320, "backtop-narrow")
	shot(pics, 560, "backtop-strip")
	setLanguage("en", nil)
	shot(long, 560, "backtop-en")
	setLanguage("zh", nil)
	a.setStyleTheme("platinum")
	shot(long, 560, "backtop-platinum")
}

// 回到旧位置后慢慢滚、按 ↓ 滚：不会被拉回去。
func TestDetailComesBackSlowScroll(t *testing.T) {
	a, _ := testApp(t)
	long := addNote(t, a, store.Note{Section: store.SectionInbox, Text: paraText(80)})
	dt := detailTester(t, a, long)
	dt.Scroll(280, 270, 0, 1200)
	settled(dt, false)
	dt = reopen(t, a, long)
	for range 10 {
		dt.Scroll(280, 270, 0, 0.6)
		dt.Frame()
	}
	if y := a.detail.scroll.Y; y < 1205.9 || y > 1206.1 {
		t.Fatalf("触控板慢滚 10 次、每次 0.6，应到 1206，现在 %v", y)
	}
	dt = reopen(t, a, long)
	from := a.detail.scroll.Y
	dt.Key(0, ui.KeyDown)
	for range 200 { // 按屏幕刷新率一帧帧走，不是一下跳过去
		dt.Advance(8 * time.Millisecond)
		dt.Frame()
	}
	if y := a.detail.scroll.Y; abs32(y-from-detailKeyStep) > 1 {
		t.Fatalf("↓ 应从 %v 滚 %v，现在 %v", from, detailKeyStep, y)
	}
}
