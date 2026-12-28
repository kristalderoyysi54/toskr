package main

import (
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"

	"github.com/toskr/native/internal/store"
)

var pastNow = time.Date(2026, 12, 25, 15, 0, 0, 0, time.Local)

const (
	past0 = "回调偶发重复，先加日志。\n\n超时 3 秒。\n\n上线后看一天日志。"
	past1 = "回调偶发重复，按订单号去重后不再出现。\n\n超时从 3 秒放宽到 5 秒。\n\n上线后看一天日志。"
	past2 = "回调偶发重复，按订单号去重后不再出现。\n\n- 超时从 3 秒放宽到 5 秒\n- 重试最多 5 次\n- 每次间隔翻倍\n\n上线后看一天日志，再决定要不要告警。"
)

// pastApp：一张昨天写下、改过两次的卡，详情窗开着。
func pastApp(t *testing.T) (a *app, n store.Note, dt *ui.Tester) {
	t.Helper()
	a, _ = testApp(t)
	a.sys = &recSys{}
	at := func(day, h, m int) time.Time { return time.Date(2026, 12, day, h, m, 0, 0, time.Local) }
	n, _, _ = a.store.Add(store.Note{Section: store.SectionInbox, Title: "支付联调结论", Text: past0, SourceApp: "Claude", CreatedAt: at(24, 11, 5)})
	step := func(now time.Time, text, why string) {
		a.clock = func() time.Time { return now }
		before := mustNote(t, a, n.ID)
		_ = a.store.Update(n.ID, text)
		a.keepVersion(n.ID, before, why)
	}
	step(at(24, 18, 20), past1, store.WhyEdit)
	step(at(25, 14, 2), past2, store.WhyAI)
	a.clock = func() time.Time { return pastNow }
	n = mustNote(t, a, n.ID)
	return a, n, detailTester(t, a, n)
}

func pastWhys(a *app, id string) (out []string) {
	for _, v := range a.store.History(id, a.now()) {
		out = append(out, v.Why)
	}
	return
}

func clickPast(t *testing.T, dt *ui.Tester) {
	t.Helper()
	if err := dt.Click("以前的版本"); err != nil {
		t.Fatal("标题栏没有「以前的版本」", err, dt.Texts())
	}
	dt.Frame()
}

// 改过的卡标题栏才有「以前的版本」。点开停在上一版：正文是那时的，右边按天列着各版；上下键换版，Esc 回来。
func TestPastBrowse(t *testing.T) {
	a, _ := testApp(t, "没改过")
	if dt := detailTester(t, a, a.store.Notes()[0]); dt.HasText("以前的版本") {
		t.Fatal("没有以前的版本时不该有入口")
	}
	a, _, dt := pastApp(t)
	clickPast(t, dt)
	for _, s := range []string{"昨天 18:20 的版本", "返回当前", "恢复", "今天", "昨天", "14:02", "18:20", "11:05", "现在", "AI 改写 +4 −2", "编辑 +2 −2", "最早", "超时从 3 秒放宽到 5 秒。"} {
		if !dt.HasText(s) {
			t.Fatalf("缺「%s」%v", s, dt.Texts())
		}
	}
	if dt.HasText("重试最多 5 次") {
		t.Fatal("正文应换成旧的那一版")
	}
	dt.Key(0, ui.KeyUp)
	dt.Frame()
	if !dt.HasText("现在的内容") || !dt.HasText("重试最多 5 次") {
		t.Fatal("往上是现在的内容", dt.Texts())
	}
	dt.Key(0, ui.KeyDown)
	dt.Key(0, ui.KeyDown)
	dt.Frame()
	if !dt.HasText("超时 3 秒。") {
		t.Fatal("往下是更早的", dt.Texts())
	}
	dt.Key(0, ui.KeyEscape)
	dt.Frame()
	if dt.HasText("返回当前") || !dt.HasText("重试最多 5 次") || a.detail.id == "" {
		t.Fatal("Esc 回到现在的内容，不关窗", dt.Texts())
	}
}

// 恢复：正文、标题换回去，换掉的那份也留成一版；气泡里能撤销。⌘⏎ 同「恢复」。
func TestPastRestore(t *testing.T) {
	a, n, dt := pastApp(t)
	clickPast(t, dt)
	dt.Key(ui.Cmd, ui.KeyEnter)
	dt.Frame()
	if got := mustNote(t, a, n.ID); got.Text != past1 || dt.HasText("返回当前") {
		t.Fatalf("应恢复成昨天那一版 %q", got.Text)
	}
	if a.hudText != "已恢复到昨天 18:20 的版本" {
		t.Fatal("气泡", a.hudText)
	}
	if got := pastWhys(a, n.ID); !slices.Equal(got, []string{store.WhyRestore, store.WhyAI, store.WhyEdit, ""}) {
		t.Fatal("换掉的那份也要留着", got)
	}
	a.undoLast()
	dt.Frame()
	if got := mustNote(t, a, n.ID); got.Text != past2 || !dt.HasText("重试最多 5 次") {
		t.Fatalf("撤销后应回到恢复前 %q", got.Text)
	}
	if got := pastWhys(a, n.ID); !slices.Equal(got, []string{store.WhyAI, store.WhyEdit, ""}) {
		t.Fatal("撤销后不该多出一版", got)
	}
	clickPast(t, dt)
	dt.Key(0, ui.KeyUp) // 现在的内容没有什么可恢复的
	dt.Key(ui.Cmd, ui.KeyEnter)
	dt.Frame()
	if mustNote(t, a, n.ID).Text != past2 || !dt.HasText("返回当前") {
		t.Fatal("停在现在的内容时 ⌘⏎ 不做事")
	}
}

// 编辑到一半去看旧版本：返回后草稿还在、接着写；直接恢复时，写到一半的也留成一版。
func TestPastWhileEditing(t *testing.T) {
	a, n, dt := pastApp(t)
	a.enterDetailEdit(n)
	dt.Frame()
	a.detail.text = past2 + "\n\n写到一半"
	dt.Frame()
	clickPast(t, dt)
	if !dt.HasText("现在") || dt.HasText("写到一半") {
		t.Fatal("看的是旧版本", dt.Texts())
	}
	mustClick(t, dt, "返回当前")
	if !a.detail.edit || a.detail.text != past2+"\n\n写到一半" {
		t.Fatalf("草稿没了 %v %q", a.detail.edit, a.detail.text)
	}
	clickPast(t, dt)
	mustClick(t, dt, "恢复")
	if got := mustNote(t, a, n.ID); a.detail.edit || !strings.HasPrefix(got.Text, "回调偶发重复") || strings.Contains(got.Text, "写到一半") {
		t.Fatalf("应恢复并退出编辑 %v %q", a.detail.edit, got.Text)
	}
	vs := a.store.History(n.ID, a.now())
	if !slices.ContainsFunc(vs, func(v store.Version) bool { return strings.HasSuffix(v.Note.Text, "写到一半") }) {
		t.Fatal("写到一半的也要留成一版")
	}
}

// 结束编辑、采纳 AI 改写、合并时各存一份；编辑中第一次自动保存时就存下编辑前的；新建占位卡的「新笔记」不算一版。
func TestPastKeptWhen(t *testing.T) {
	a, tt := testApp(t, "上面那张", "下面那张")
	now := pastNow
	a.clock = func() time.Time { return now }
	n := noteByText(a, "上面那张")
	dt := detailTester(t, a, n)

	a.enterDetailEdit(n)
	dt.Frame()
	a.detail.text = "上面那张，改了一半"
	old := detailAutosave
	detailAutosave = time.Millisecond
	defer func() { detailAutosave = old }()
	dt.Frame()
	waitFor(t, func() bool { a.drainUpdates(); return mustNote(t, a, n.ID).Text == "上面那张，改了一半" })
	if got := pastWhys(a, n.ID); !slices.Equal(got, []string{store.WhyEdit, ""}) {
		t.Fatal("自动保存时就该存下编辑前的", got)
	}
	a.detail.text = "上面那张，改完了"
	a.commitDetailEdit(n)
	if got := pastWhys(a, n.ID); !slices.Equal(got, []string{store.WhyEdit, ""}) {
		t.Fatal("一次编辑只算一版", got)
	}
	a.undoLast()
	if got := pastWhys(a, n.ID); got != nil {
		t.Fatal("撤销后没有以前的版本", got)
	}

	n = mustNote(t, a, n.ID)
	a.applyReview(n, &aiReview{noteID: n.ID, done: true, replace: true, buf: "上面那张，AI 改过"}, 1)
	if got := pastWhys(a, n.ID); !slices.Equal(got, []string{store.WhyAI, ""}) {
		t.Fatal("采纳 AI 改写", got)
	}
	tt.Frame()
	pickCards(t, a, tt, "上面那张，AI 改过", "下面那张")
	a.mergeChosen(nil)
	if m := a.store.Notes()[0]; m.MergedFrom != 2 || !slices.Equal(pastWhys(a, m.ID), []string{store.WhyMerge, store.WhyAI, ""}) {
		t.Fatalf("合并后接着上面那张的记录 %+v %v", m, pastWhys(a, m.ID))
	}

	blank, _, _ := a.store.Add(store.Note{Section: store.SectionInbox, Text: "新笔记"})
	dt = detailTester(t, a, blank)
	a.enterDetailEdit(blank)
	a.detail.text = "第一次写下的"
	a.commitDetailEdit(blank)
	if got := pastWhys(a, blank.ID); got != nil {
		t.Fatal("占位文字不算一版", got)
	}
}

// 清除以前的版本：入口跟着没了，气泡里能撤销。
func TestPastClear(t *testing.T) {
	a, n, dt := pastApp(t)
	clickPast(t, dt)
	mustClick(t, dt, "清除旧版本")
	if pastWhys(a, n.ID) != nil || dt.HasText("返回当前") || dt.HasText("以前的版本") {
		t.Fatal("清掉后不该还有", dt.Texts())
	}
	a.undoLast()
	dt.Frame()
	if len(pastWhys(a, n.ID)) != 3 {
		t.Fatal("撤销后放回来")
	}

	a.enterDetailEdit(n) // 编辑到一半清掉：结束编辑时不能把刚清掉的又存回去
	a.detail.text = past2 + "写到一半"
	dt.Frame()
	clickPast(t, dt)
	mustClick(t, dt, "清除旧版本")
	a.detail.text = past2 + "写完了"
	a.commitDetailEdit(n)
	vs := a.store.History(n.ID, a.now())
	if len(vs) != 2 || vs[1].Note.Text != past2+"写到一半" {
		t.Fatalf("清掉之后从那一刻算起 %+v", vs)
	}
}

// 图文卡在阅读态改写选中的字，也算一次编辑；AI 改写核对着的时候不给入口。
func TestPastMixedCard(t *testing.T) {
	a, _ := testApp(t, "甲")
	img, err := a.store.SaveImage(pngBytes(t, 40, 20))
	if err != nil {
		t.Fatal(err)
	}
	n := a.store.Notes()[0]
	_, _ = a.store.SetBlocks(n.ID, []store.ContentBlock{{Type: "text", Text: "图前"}, {Type: "image", File: img}, {Type: "text", Text: "图后"}})
	n = mustNote(t, a, n.ID)
	dt := detailTester(t, a, n)
	a.applyDetailEdit(n, strings.Replace(n.Text, "图后", "**图后**", 1), 0, 0)
	if got := pastWhys(a, n.ID); !slices.Equal(got, []string{store.WhyEdit, ""}) {
		t.Fatal(got)
	}
	dt.Frame()
	if !dt.HasText("以前的版本") {
		t.Fatal(dt.Texts())
	}
	n = mustNote(t, a, n.ID)
	a.detail.review = &aiReview{noteID: n.ID, orig: n.Text}
	dt.Frame()
	if dt.HasText("以前的版本") {
		t.Fatal("核对着的原文不能换掉")
	}
}

// 改过的段落垫底色：只垫变了的那几段，空行不算行数，末尾加一行不把上一行也算进去。
func TestLineDiff(t *testing.T) {
	marked := func(s string, d pastDiff) string {
		var b strings.Builder
		for i, r := range []rune(s) {
			if d.mark[i] {
				b.WriteRune(r)
			}
		}
		return b.String()
	}
	for _, x := range []struct {
		old, new, mark string
		add, del       int
	}{
		{"甲\n\n乙", "甲\n\n乙\n\n丙", "丙", 1, 0},
		{"甲\n乙\n丙", "甲\n丙", "", 0, 1},
		{"甲\n乙\n丙", "甲\n乙二\n丙", "乙二", 1, 1},
		{"甲  \n乙", "甲\n乙", "", 0, 0},
		{"", "全新", "全新", 1, 0},
		{strings.Repeat("旧\n", 900), strings.Repeat("新\n", 900), strings.Repeat("新", 900), 900, 900},
	} {
		if d := lineDiff(x.old, x.new); d.add != x.add || d.del != x.del || marked(x.new, d) != x.mark {
			t.Errorf("%.12q → %.12q：+%d −%d %.12q", x.old, x.new, d.add, d.del, marked(x.new, d))
		}
	}
}

// 图文卡、代码卡、旧版里才有的图片都画得出来；停在融合里最窄 300 时按钮不出界。
func TestPastShapes(t *testing.T) {
	a, _ := testApp(t, "甲")
	a.sys = &recSys{}
	a.clock = func() time.Time { return pastNow }
	img, err := a.store.SaveImage(pngBytes(t, 40, 20))
	if err != nil {
		t.Fatal(err)
	}
	n := a.store.Notes()[0]
	_, _ = a.store.SetBlocks(n.ID, []store.ContentBlock{{Type: "text", Text: "图前"}, {Type: "image", File: img}, {Type: "text", Text: "图后"}})
	before := mustNote(t, a, n.ID)
	_, _ = a.store.SetBlocks(n.ID, []store.ContentBlock{{Type: "text", Text: "没有图了"}})
	a.keepVersion(n.ID, before, store.WhyEdit)
	dt := detailTester(t, a, mustNote(t, a, n.ID))
	clickPast(t, dt)
	if !dt.HasText("图前") || !dt.HasText("图后") || dt.HasText("（图片缺失）") {
		t.Fatal(dt.Texts())
	}

	code, _, _ := a.store.Add(store.Note{Section: store.SectionInbox, Text: "package main\n\nfunc main() {\n\tprintln(1)\n}", CodeLang: "go", Kind: "code"})
	before = mustNote(t, a, code.ID)
	_ = a.store.Update(code.ID, "package main\n\nfunc main() {\n\tprintln(2)\n}")
	a.keepVersion(code.ID, before, store.WhyEdit)
	*a.detail = detailState{id: code.ID, pickAnchor: -1, pickEnd: -1, editSel: [2]int{-1, -1}}
	narrow := ui.NewTester(a.detailView, 300, 400)
	narrow.Frame()
	clickPast(t, narrow)
	r, ok := narrow.Find("恢复")
	if !ok || r.X+r.W > 300 || !strings.Contains(strings.Join(narrow.Texts(), ""), "println(1)") {
		t.Fatal("最窄时按钮出界，或代码没画出来", r, narrow.Texts())
	}
}

func TestPastShots(t *testing.T) {
	if shotPath("") == "" {
		t.Skip("只在出图时跑")
	}
	a, n, dt := pastApp(t)
	shotLD(t, a, dt, "past-entry")
	clickPast(t, dt)
	shotLD(t, a, dt, "past-old")
	dt.Key(0, ui.KeyUp)
	shotLD(t, a, dt, "past-now")
	*a.detail = detailState{id: n.ID, pickAnchor: -1, pickEnd: -1, editSel: [2]int{-1, -1}}
	narrow := ui.NewTester(a.detailView, 300, 420)
	narrow.Frame()
	clickPast(t, narrow)
	shotLD(t, a, narrow, "past-narrow")

	img, _ := a.store.SaveImage(pngBytes(t, 900, 300))
	swap := func(from, to store.Note) *ui.Tester { // 改一次，看改完的那一版
		m, _, _ := a.store.Add(from)
		before := mustNote(t, a, m.ID)
		_ = a.store.PutContent(m.ID, to)
		a.keepVersion(m.ID, before, store.WhyEdit)
		*a.detail = detailState{id: m.ID, pickAnchor: -1, pickEnd: -1, editSel: [2]int{-1, -1}}
		tt := ui.NewTester(a.detailView, 560, 540)
		tt.Frame()
		clickPast(t, tt)
		tt.Key(0, ui.KeyUp)
		tt.Frame()
		return tt
	}
	long := "# 回调重试\n\n> 先看日志，再改代码。\n\n1. 核对订单号\n   - 重复的去掉\n2. 补用例\n\n```go\nfunc retry(n int) {\n\tsleep(15)\n\tcall(n)\n}\n```\n\n| 次数 | 间隔 |\n| --- | --- |\n| 1 | 15 秒 |\n| 2 | 15 秒 |\n\n结尾不变。"
	to := strings.NewReplacer("先看日志", "先看昨天的日志", "重复的去掉", "重复的按订单号去掉", "sleep(15)", "sleep(15 << n)", "| 2 | 15 秒 |", "| 2 | 30 秒 |").Replace(long)
	shotLD(t, a, swap(store.Note{Section: store.SectionInbox, Text: long}, store.Note{Text: to}), "past-blocks")
	shotLD(t, a, swap(store.Note{Section: store.SectionInbox, Kind: "code", CodeLang: "go", Text: "package main\n\n/* 跨行\n注释 */\nfunc main() {\n\tprintln(1)\n\n\tprintln(\"结束\")\n}"},
		store.Note{Kind: "code", CodeLang: "go", Text: "package main\n\n/* 跨行的\n注释 */\nfunc main() {\n\tprintln(2)\n\n\tprintln(\"结束\")\n}"}), "past-code")
	bs := func(s string) []store.ContentBlock {
		return []store.ContentBlock{{Type: "text", Text: "图前面的字"}, {Type: "image", File: img}, {Type: "text", Text: s}}
	}
	shotLD(t, a, swap(store.Note{Section: store.SectionInbox, Text: store.TextFromBlocks(bs("图后面")), Blocks: bs("图后面")},
		store.Note{Text: store.TextFromBlocks(bs("图后面改了")), Blocks: bs("图后面改了")}), "past-mixed")

	setLanguage("en", nil)
	defer setLanguage("zh", nil)
	for _, w := range []int{300, 560} {
		*a.detail = detailState{id: n.ID, pickAnchor: -1, pickEnd: -1, editSel: [2]int{-1, -1}}
		tt := ui.NewTester(a.detailView, w, 420)
		tt.Frame()
		mustClick(t, tt, "Version history")
		shotLD(t, a, tt, "past-english-"+itoa(w))
	}
	setLanguage("zh", nil)
	was := curScheme
	defer func() { curScheme = was }()
	a.setStyleTheme("platinum")
	*a.detail = detailState{id: n.ID, pickAnchor: -1, pickEnd: -1, editSel: [2]int{-1, -1}}
	pt := ui.NewTester(a.detailView, 560, 420)
	pt.Frame()
	shotLD(t, a, pt, "past-pt-entry")
	clickPast(t, pt)
	shotLD(t, a, pt, "past-pt")
}
