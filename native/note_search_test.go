package main

import (
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"

	"github.com/toskr/native/internal/store"
)

func searchFor(a *app, tt *ui.Tester, q string) {
	a.searchOpen, a.query = true, q
	a.reload()
	tt.Frame()
	tt.Advance(time.Second)
	tt.Frame()
}

func shownNotes(a *app) (out []string) {
	for _, n := range a.notes {
		out = append(out, cmpOr(n.Title, firstLine(n.Text)))
	}
	slices.Sort(out)
	return
}

// 几个词分开找，可以分别落在正文、标题、来源、标签、图片说明里；加引号按整句；标签命中标琥珀底。
func TestSearchWordsApart(t *testing.T) {
	a, tt := testApp(t)
	add := func(n store.Note) store.Note {
		n.Section = store.SectionInbox
		x, _, _ := a.store.Add(n)
		return x
	}
	add(store.Note{Text: "阻尼参数调小一点", SourceApp: "飞书"})
	add(store.Note{Text: "阻尼和微交互"})
	tagged := add(store.Note{Text: "检查安装包"})
	_ = a.store.SetTags(tagged.ID, []string{"上线检查"})
	f, _ := a.store.SaveImage(whitePNG(t, 40, 30))
	pic := add(store.Note{Kind: "image", Title: "图", Text: "图片 40×30", ImageFile: f, ImageW: 40, ImageH: 30})
	_, _, _ = a.store.SetImageAlt(pic.ID, f, "退款流程图")
	for q, want := range map[string][]string{
		"阻尼 飞书": {"阻尼参数调小一点"}, "微交互 阻尼": {"阻尼和微交互"}, `"微交互 阻尼"`: nil, "“阻尼和微”": {"阻尼和微交互"},
		"上线检查": {"检查安装包"}, "退款流程": {"图"}, "app:飞书 阻尼": {"阻尼参数调小一点"},
	} {
		searchFor(a, tt, q)
		if got := shownNotes(a); !slices.Equal(got, want) {
			t.Errorf("%s → %v，应为 %v", q, got, want)
		}
	}
	searchFor(a, tt, "上线检查 安装")
	shotLD(t, a, tt, "searchtag")
	if segs := splitHighlight("微交互和阻尼", "阻尼 微交互"); len(segs) != 3 || !segs[0].hit || !segs[2].hit {
		t.Fatalf("两个词都要标 %+v", segs)
	}
}

// 今天 / 昨天按日期；链接、代码按类型，正文里写着这两个字的也算。
func TestSearchDayAndKind(t *testing.T) {
	now := time.Date(2026, 12, 4, 0, 30, 0, 0, time.Local)
	ns := []store.Note{
		{ID: "a", Text: "刚记的", CreatedAt: now.Add(-10 * time.Minute)},
		{ID: "b", Text: "昨晚的", CreatedAt: now.Add(-time.Hour)},
		{ID: "c", Text: "https://go.dev", Kind: "link", CreatedAt: now.AddDate(0, 0, -5)},
		{ID: "d", Text: "代码评审清单", CreatedAt: now.AddDate(0, 0, -5)},
		{ID: "e", Text: "x := 1", CodeLang: "go", CreatedAt: now.AddDate(0, 0, -5)},
	}
	for q, want := range map[string]string{"今天": "a", "昨天": "b", "链接": "c", "代码": "de", "代码 评审": "d", `"今天"`: ""} {
		got := ""
		for _, n := range store.SearchAt(ns, q, now) {
			got += n.ID
		}
		if got != want {
			t.Errorf("%s → %q，应为 %q", q, got, want)
		}
	}
}

// 输入 app: 列出来源应用和条数，点一下填进去；名字里有空格的带引号。
func TestSearchAppHints(t *testing.T) {
	a, tt := testApp(t)
	for i, s := range []string{"甲", "乙", "丙"} {
		_, _, _ = a.store.Add(store.Note{Section: store.SectionClipboard, Text: s, SourceApp: []string{"Google Chrome", "微信", "Google Chrome"}[i]})
	}
	a.switchPage(pageClip)
	searchFor(a, tt, "app:")
	if !tt.HasText("Google Chrome · 2") || !tt.HasText("微信 · 1") {
		t.Fatal(tt.Texts())
	}
	shotLD(t, a, tt, "searchapps")
	mustClick(t, tt, "Google Chrome · 2")
	if a.query != `app:"Google Chrome" ` || len(a.clipList) != 2 {
		t.Fatalf("%q %d", a.query, len(a.clipList))
	}
	searchFor(a, tt, "")
	shotLD(t, a, tt, "searchhints-clip")
	a.switchPage(pageNotes)
	searchFor(a, tt, "")
	shotLD(t, a, tt, "searchhints-note")
}

// 搜不到：给出去掉过滤词、只搜一个词、剪贴里有几条，点了就照做。
func TestSearchSuggest(t *testing.T) {
	a, tt := testApp(t, "登录页改版", "登录要加验证码")
	_, _, _ = a.store.Add(store.Note{Section: store.SectionClipboard, Text: "登录 报错 500"})
	a.reload()
	searchFor(a, tt, "登录 报错")
	for _, s := range []string{"没有匹配「登录 报错」的卡片", "只搜「登录」 · 2 张", "剪贴里有 1 条", "清除搜索"} {
		if !tt.HasText(s) {
			t.Fatalf("缺 %q：%v", s, tt.Texts())
		}
	}
	shotLD(t, a, tt, "searchnone")
	mustClick(t, tt, "剪贴里有 1 条")
	if a.page != pageClip || len(a.clipList) != 1 {
		t.Fatalf("应去剪贴页并保留搜索词 %d %q", a.page, a.query)
	}
	a.switchPage(pageNotes)
	searchFor(a, tt, "登录 已发送")
	mustClick(t, tt, "去掉「已发送」 · 2 张")
	if len(a.notes) != 2 {
		t.Fatalf("%q %v", a.query, shownNotes(a))
	}
	searchFor(a, tt, "查无此词")
	mustClick(t, tt, "清除搜索")
	if a.query != "" || !a.searchOpen {
		t.Fatalf("清掉词、搜索框留着 %q", a.query)
	}
}

// 剪贴页的空状态：搜不到、没有图片、真的没有，各写各的。
func TestClipEmptyStates(t *testing.T) {
	a, tt := testApp(t)
	a.patchSettings(func(s *store.Settings) { s.ClipboardWatch = true })
	a.switchPage(pageClip)
	tt.Frame()
	if !tt.HasText("还没有剪贴板记录") {
		t.Fatal(tt.Texts())
	}
	_, _, _ = a.store.Add(store.Note{Section: store.SectionClipboard, Text: "一条"})
	a.clipView = "image"
	a.reload()
	tt.Frame()
	if !tt.HasText("还没有图片") {
		t.Fatal(tt.Texts())
	}
	shotLD(t, a, tt, "clipnoimage")
	mustClick(t, tt, "看全部记录")
	for range 4 {
		tt.Frame()
	}
	if a.clipView != "time" || len(a.clipList) != 1 {
		t.Fatalf("%s %d", a.clipView, len(a.clipList))
	}
	searchFor(a, tt, "退款单")
	if !tt.HasText("没有匹配「退款单」的剪贴") {
		t.Fatal(tt.Texts())
	}
	shotLD(t, a, tt, "clipnomatch")
	mustClick(t, tt, "清除搜索")
	if len(a.clipList) != 1 {
		t.Fatal("清除后应列回来")
	}
	for _, n := range a.store.Notes() {
		a.store.Delete(n.ID)
	}
	a.patchSettings(func(s *store.Settings) { s.ClipboardWatch = false })
	a.searchOpen = false
	a.reload()
	tt.Frame()
	shotLD(t, a, tt, "clipoff")
	mustClick(t, tt, "开启剪贴板历史")
	if !a.store.Settings().ClipboardWatch {
		t.Fatal("应开启")
	}
}

// 命中在看不见的地方：正文换成那一段（没标题的留住开头一句），多处时写数量；清空搜索恢复原样。
// 从结果打开详情：查找栏带上搜索词，阅读态的键照常，Esc 先关查找。
func TestSearchShowsPassage(t *testing.T) {
	var b strings.Builder
	b.WriteString("部署步骤\n")
	for i := 1; i <= 20; i++ {
		b.WriteString("第 " + itoa(i) + " 步：准备好环境然后逐项核对")
		if i == 12 || i == 15 {
			b.WriteString("，重启 redis")
		}
		b.WriteString("\n")
	}
	a, tt := testApp(t, b.String(), "redis 在开头，看得见", "没有关系")
	code, _, _ := a.store.Add(store.Note{Section: store.SectionInbox, CodeLang: "go", Text: "package main\n" + strings.Repeat("// 占位\n", 12) + "func dial() {\n\tredis.Dial()\n}"})
	a.reload()
	long := a.notes[slices.IndexFunc(a.notes, func(n store.Note) bool { return strings.HasPrefix(n.Text, "部署") })]
	var before, during cardLayout
	tt.Frame()
	a.cardProbe(tt, func(c *ui.Context) { before = a.cardLayoutOf(c, long) })
	searchFor(a, tt, "redis")
	a.cardProbe(tt, func(c *ui.Context) { during = a.cardLayoutOf(c, long) })
	if !during.found || !strings.Contains(during.body, "redis") || !strings.HasPrefix(during.body, before.body[:3]) && !during.hasTitle || during.hits != 2 {
		t.Fatalf("%+v", during)
	}
	if !tt.HasText("2 处") {
		t.Fatal(tt.Texts())
	}
	var cl cardLayout
	a.cardProbe(tt, func(c *ui.Context) { cl = a.cardLayoutOf(c, code) })
	if !cl.found || !strings.Contains(cl.body, "redis.Dial()") {
		t.Fatalf("%+v", cl)
	}
	shotLD(t, a, tt, "searchpassage")
	a.patchSettings(func(s *store.Settings) { s.CardDensity = "compact" })
	tt.Frame()
	shotLD(t, a, tt, "searchpassage-compact")
	a.patchSettings(func(s *store.Settings) { s.CardDensity = "" })

	*a.detail = detailState{id: long.ID, text: long.Text, pickAnchor: -1, pickEnd: -1}
	a.findFromSearch(long)
	dt := ui.NewTester(a.detailView, 460, 420)
	for range 30 {
		dt.Advance(50 * time.Millisecond)
		dt.Frame()
	}
	if a.detail.findQuery != "redis" || a.detail.findTotal != 2 || a.detail.scroll.Y <= 0 {
		t.Fatalf("%q %d %v", a.detail.findQuery, a.detail.findTotal, a.detail.scroll.Y)
	}
	shotLD(t, a, dt, "searchdetail")
	dt.Key(0, ui.KeyEscape)
	if a.detail.findOn || a.detail.id == "" {
		t.Fatal("Esc 先关查找")
	}
	searchFor(a, tt, "")
	a.cardProbe(tt, func(c *ui.Context) { during = a.cardLayoutOf(c, long) })
	if during.body != before.body || during.h != before.h {
		t.Fatal("清空搜索应恢复原样")
	}
}

func (a *app) cardProbe(tt *ui.Tester, fn func(*ui.Context)) {
	_ = tt
	pt := ui.NewTester(func(c *ui.Context) { fn(c) }, 380, 760)
	pt.Frame()
}
