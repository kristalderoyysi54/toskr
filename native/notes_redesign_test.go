package main

import (
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"

	"github.com/toskr/native/internal/macos"
	"github.com/toskr/native/internal/store"
)

// 笔记页改版（tasks/notes-redesign）的回归用例。数据：2026-12-04 周五 14:30。

var nrNow = time.Date(2026, 12, 4, 14, 30, 0, 0, time.Local)

type nrIDs struct{ prompt, proj, read, p1, p2, p3, code, log, quote, todo, done1, done2 string }

func nrSeed(t *testing.T) (*app, *ui.Tester, nrIDs) {
	t.Helper()
	a, tt := testApp(t)
	now := nrNow
	a.clock = func() time.Time { return now }
	var id nrIDs
	id.prompt = a.store.AddSection("提示词库")
	id.proj = a.store.AddSection("Toskr 发版")
	id.read = a.store.AddSection("读到的好句")
	for _, s := range a.store.Sections() {
		switch s.ID {
		case id.prompt:
			s.KeepAfterSend, s.Color = true, "#7c5cff"
		case id.proj:
			s.Color = "#2a9d8f"
		default:
			continue
		}
		_ = a.store.UpdateSection(s)
	}
	add := func(n store.Note, ago time.Duration) string {
		n.CreatedAt = now.Add(-ago)
		got, _, _ := a.store.Add(n)
		return got.ID
	}
	sent := func(id string, cnt int, ago time.Duration, to string) {
		_ = a.store.MarkSent([]string{id}, now.Add(-ago))
		_, _ = a.store.SetSendCount(id, cnt)
		a.store.AddDelivery(store.Delivery{At: now.Add(-ago), Status: "sent", TargetName: to, TargetBundle: "b." + to, SourceIDs: []string{id}})
	}
	id.quote = add(store.Note{Section: id.read, Text: "好的工具不是让你做更多事，而是让你少想一步。", SourceApp: "Safari",
		SourceURL: "https://www.inkandswitch.com/local-first/", SourceTitle: "Local-first software", Tags: []string{"论文第二章"}}, 50*time.Hour)
	id.done1 = add(store.Note{Section: id.proj, Text: "确认 DMG 挂载后有 Applications 快捷方式", SourceApp: "备忘录"}, 26*time.Hour)
	id.done2 = add(store.Note{Section: id.proj, Text: "跑 verify-release.sh 核对附件", SourceApp: "备忘录"}, 25*time.Hour)
	_ = a.store.SetDone(id.done1, true)
	_ = a.store.SetDone(id.done2, true)
	id.todo = add(store.Note{Section: id.proj, Text: "release-native.sh 1.0.8 \"修复：详情窗多开串字\"", SourceApp: "Ghostty"}, 5*time.Hour)
	id.code = add(store.Note{Section: id.proj, Text: "func (a *app) groups() []noteGroup {\n\tall := store.Search(a.store.Notes(), a.query)\n\tvar out []noteGroup\n\treturn out\n}", SourceApp: "Cursor"}, 3*time.Hour)
	id.p1 = add(store.Note{Section: id.prompt, Text: "请用中文逐条审查下面的 diff，只指出会导致 bug 的问题，按严重程度排序，每条给出文件:行号。", SourceApp: "Claude"}, 400*time.Hour)
	id.p2 = add(store.Note{Section: id.prompt, Text: "把下面这段话改写得更口语、更短，保留所有事实，不要加修饰。然后给出一个二十字以内的标题。", SourceApp: "ChatGPT"}, 300*time.Hour)
	id.p3 = add(store.Note{Section: id.prompt, Text: "你是资深 Go 工程师。先复述需求，再列出你的假设，最后给出最小改动方案，不要改无关代码。", SourceApp: "Claude"}, 200*time.Hour)
	_ = a.store.SetTitle(id.p1, "Diff 审查")
	sent(id.p1, 38, 2*time.Hour, "Claude")
	sent(id.p2, 13, 20*time.Minute, "ChatGPT")
	sent(id.p3, 21, 30*time.Hour, "Claude")
	id.log = add(store.Note{Section: store.SectionInbox, Text: "ERROR store: flush failed: rename toskr.dat.tmp: file exists\nexit status 1", SourceApp: "Ghostty"}, 3*time.Hour)
	add(store.Note{Section: store.SectionInbox, Text: "用户反馈：发送过的剪贴列表看不到操作按钮，复现路径是先发送再回到剪贴页，这时候悬停也不出操作条。", SourceApp: "飞书"}, 40*time.Minute)
	add(store.Note{Section: store.SectionInbox, Text: "离线优先的软件，数据首先属于用户自己的设备。", SourceApp: "Safari"}, 28*time.Hour)
	p1, _ := a.store.Note(id.p1)
	p3, _ := a.store.Note(id.p3)
	a.keepNotes([]store.Note{p1, p3}, "")
	a.reload()
	tt.Frame()
	return a, tt, id
}

func nrShot(t *testing.T, a *app, name string, h int) {
	dir := os.Getenv("TOSKR_SHOT_DIR")
	if dir == "" {
		return
	}
	for _, dark := range []bool{false, true} {
		v := ui.NewTester(a.panelView, 360, h)
		v.SetDark(dark)
		v.Frame()
		v.Advance(time.Second)
		v.Frame()
		save(t, filepath.Join(dir, name+"-"+map[bool]string{false: "light", true: "dark"}[dark]+".png"), v.Image())
	}
}

// F1 分组头只数未完成；F2 文字卡头行不写「文本」；B3 代码卡带行数；F4 发后保留胶囊 + 常用序号。
func TestNRCardHeads(t *testing.T) {
	a, tt, id := nrSeed(t)
	tt.SetSize(360, 1500)
	tt.Frame()
	if !tt.HasText("已完成 2") || slices.Contains(tt.Texts(), "4") {
		t.Fatalf("「Toskr 发版」2 条未完成 + 2 条已完成，组头应写 2：%v", tt.Texts())
	}
	if tt.HasText("文本") {
		t.Fatal("纯文字卡头行不应再写「文本」")
	}
	code, _ := a.store.Note(id.code)
	if want := cardTitle(code) + " · 5 行"; !tt.HasText(want) {
		t.Fatalf("代码卡头行应有 %q：%v", want, tt.Texts())
	}
	if !tt.HasText("发后保留") || !tt.HasText("常用 1") || !tt.HasText("常用 2") {
		t.Fatalf("缺发后保留胶囊 / 常用序号：%v", tt.Texts())
	}
	nrShot(t, a, "nr-list", 1500)
}

// F3 + B4：一小时内发过的绿色「刚发送 → 目标」，更早的灰字带次数、目标与时间。
func TestNRSentChip(t *testing.T) {
	_, tt, _ := nrSeed(t)
	tt.SetSize(360, 1500)
	tt.Frame()
	for _, s := range []string{"×38 · → Claude · 2 小时前", "刚发送 ×13 → ChatGPT"} {
		if !tt.HasText(s) {
			t.Fatalf("缺 %q：%v", s, tt.Texts())
		}
	}
	if tt.HasText("已发送 ×38") {
		t.Fatal("旧的绿色「已发送 ×N」不应再出现")
	}
}

// B1：没起标题的长文第一句当标题，正文从下一句起；短句、代码、报错不套。
func TestNRAutoTitle(t *testing.T) {
	for in, want := range map[string]string{
		"请用中文逐条审查下面的 diff，只指出会导致 bug 的问题，按严重程度排序，每条给出文件:行号。": "用中文逐条审查下面的 diff",
		"把下面这段话改写得更口语、更短，保留所有事实，不要加修饰。然后给出一个二十字以内的标题。":      "改写得更口语",
		"你是资深 Go 工程师。先复述需求，再列出你的假设，最后给出最小改动方案，不要改无关代码。":      "你是资深 Go 工程师",
		"离线优先的软件，数据首先属于用户自己的设备。":                              "",
		"复现步骤：1. 打开设置 → 账单；2. 切到年付；3. 返回后合计仍是月付金额，刷新也一样。": "复现步骤",
		"Steps: 1. Open Settings; 2. Switch to yearly; 3. Go back and read the total.": "Steps",
		"Bump Go to 1.27. Then run the whole suite again and compare the numbers.": "Bump Go to 1.27",
		"ERROR store: flush failed: rename toskr.dat.tmp: file exists and the process exits": "",
	} {
		got, rest, ok := autoTitle(store.Note{Text: in})
		if got != want || ok != (want != "") {
			t.Errorf("%q → %q（%v），应为 %q", in, got, ok, want)
		}
		if ok && strings.Contains(in, "1. ") && !strings.HasPrefix(rest, "1. ") {
			t.Errorf("%q 的正文 %q 应从序号开始", in, rest)
		}
		if ok && (rest == "" || strings.Contains(rest, got)) {
			t.Errorf("%q 的正文 %q 不应为空或重复标题", in, rest)
		}
	}
	if _, _, ok := autoTitle(store.Note{Text: strings.Repeat("代码 ", 20), CodeLang: "go"}); ok {
		t.Fatal("代码卡不套")
	}
	_, tt, _ := nrSeed(t)
	tt.SetSize(360, 1500)
	tt.Frame()
	if !tt.HasText("改写得更口语") {
		t.Fatalf("列表里应显示首句标题：%v", tt.Texts())
	}
}

// B2：报错日志识别成「报错」卡，「发给 AI 解释」套上前缀发到目标。
func TestNRLogCard(t *testing.T) {
	for s, want := range map[string]bool{
		"ERROR store: flush failed":                     true,
		"Traceback (most recent call last):\n  File x":  true,
		"TypeError: x is undefined\n    at f (a.js:1:2)": true,
		"panic: runtime error: index out of range":       true,
		"error[E0382]: borrow of moved value":            true,
		"今天的会议记录：讨论了错误处理的方案":                            false,
		"这个 error 处理写得不错":                                false,
	} {
		if isLogText(s) != want {
			t.Errorf("isLogText(%q) 应为 %v", s, want)
		}
	}
	_, tt, _ := nrSeed(t)
	tt.SetSize(360, 1500)
	tt.Frame()
	if !tt.HasText("报错") || !tt.HasText("发给 AI 解释") {
		t.Fatalf("报错卡缺小标或解释钮：%v", tt.Texts())
	}
}

// A4：来源地址优先取复制带的，其次窗口文档地址；只收 http(s)。页脚胶囊点开原网页。
type docSys struct {
	nopSys
	title, doc string
}

func (s docSys) WindowDocument(int32) (string, string) { return s.title, s.doc }

func TestNRPageSource(t *testing.T) {
	cases := []struct {
		sys          any
		paste        string
		wantU, wantT string
	}{
		{docSys{title: "Local-first", doc: "https://b.com/"}, "https://a.com/x", "https://a.com/x", "Local-first"},
		{docSys{title: "Safari 页", doc: "https://b.com/"}, "", "https://b.com/", "Safari 页"},
		{docSys{title: "readme.md", doc: "file:///Users/x/readme.md"}, "", "", ""},
		{nopSys{}, "https://a.com/x", "https://a.com/x", ""},
	}
	for i, c := range cases {
		u, ti := capturePageSource(c.sys, 1, c.paste)
		if u != c.wantU || ti != c.wantT {
			t.Errorf("#%d → %q %q，应为 %q %q", i, u, ti, c.wantU, c.wantT)
		}
	}
	_, tt, _ := nrSeed(t)
	tt.SetSize(360, 1500)
	tt.Frame()
	label := "Local-first software · inkandswitch.com"
	if !tt.HasText(label) {
		t.Fatalf("缺来源胶囊：%v", tt.Texts())
	}
	if err := tt.Click(label); err != nil {
		t.Fatal(err)
	}
	if got := tt.OpenedURLs(); len(got) != 1 || got[0] != "https://www.inkandswitch.com/local-first/" {
		t.Fatalf("应打开原网页，得 %v", got)
	}
}

// A5：替换相似旧卡——旧卡换成新内容、刚收进的删掉；撤销复原两者。
func TestNRReplaceSimilar(t *testing.T) {
	a, _, id := nrSeed(t)
	n, _, _ := a.store.Add(store.Note{Section: store.SectionInbox, Text: "你是资深 Go 工程师。先复述需求，再列出你的假设，最后给出最小改动方案，不要改动无关代码。"})
	old, ok := store.SimilarNote(a.store.Notes(), n)
	if !ok || old.ID != id.p3 {
		t.Fatalf("应找到相似的 p3，得 %v %v", old.ID, ok)
	}
	a.showHUDUndo("added", "x", func() {})
	a.hudTarget = n.ID
	a.hudOfferReplace(old, n)
	if a.hudReplaceTo == "" || a.hudReplace == nil {
		t.Fatal("气泡应给出替换钮")
	}
	a.hudReplace()
	got, _ := a.store.Note(id.p3)
	if _, still := a.store.Note(n.ID); still || got.Text != n.Text || got.SendCount != 21 || !got.Kept {
		t.Fatalf("替换后：新卡应删、旧卡换内容且保留次数与常用：%+v", got)
	}
	a.hudUndo()
	got, _ = a.store.Note(id.p3)
	if _, back := a.store.Note(n.ID); !back || got.Text != old.Text {
		t.Fatal("撤销应复原两张卡")
	}
}

// C1 / C2：点卡上的标签 = 搜该标签；空搜索框下列过滤词；输入 # 联想标签。
func TestNRSearchHintsAndTags(t *testing.T) {
	a, tt, id := nrSeed(t)
	tt.SetSize(360, 1500)
	tt.Frame()
	if err := tt.Click("#论文第二章"); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	if a.query != "#论文第二章 " || !a.searchOpen {
		t.Fatalf("点标签应搜索该标签，query=%q", a.query)
	}
	if n := a.searchMatchCount(); n != 1 {
		t.Fatalf("标签只挂在 1 张卡上，命中 %d", n)
	}
	a.query = ""
	a.reload()
	tt.Frame()
	tt.Advance(2 * time.Second) // 搜索行展开时下面的内容在让位动画里，等它走完再点
	tt.Frame()
	for _, s := range []string{"app:", "#标签", "未发送", "本周", "有图"} {
		if !tt.HasText(s) {
			t.Fatalf("空搜索应列过滤词 %q：%v", s, tt.Texts())
		}
	}
	nrShot(t, a, "nr-search-hints", 520)
	a.query = "#论"
	a.reload()
	tt.Frame()
	if !tt.HasText("#论文第二章 · 1") {
		t.Fatalf("输入 #论 应联想标签：%v", tt.Texts())
	}
	_ = tt.Click("#论文第二章 · 1")
	if a.query != "#论文第二章 " {
		t.Fatalf("点联想应补全，query=%q", a.query)
	}
	a.query = "app:claude 已发送"
	a.reload()
	if n := a.searchMatchCount(); n != 2 {
		t.Fatalf("app:claude 已发送 应命中 p1、p3，得 %d", n)
	}
	_ = id
}

// D3：常用区按当前目标发送次数重排；目标不同不排。
func TestNRQuickByTarget(t *testing.T) {
	a, tt, id := nrSeed(t)
	if a.quick[0].ID != id.p1 {
		t.Fatalf("默认按手动顺序，首个应为 p1")
	}
	for range 3 {
		a.store.AddDelivery(store.Delivery{At: nrNow, Status: "sent", TargetName: "微信", TargetBundle: "com.tencent.xinWeChat", SourceIDs: []string{id.p3}})
	}
	a.reload()
	a.target = macos.FrontApp{PID: 9, BundleID: "com.tencent.xinWeChat", Name: "微信"}
	tt.Frame()
	if a.quick[0].ID != id.p3 || a.quickPos[id.p3] != 1 {
		t.Fatalf("目标为微信时 p3 应排第一：%v", noteIDs(a.quick))
	}
	a.target = macos.FrontApp{PID: 9, BundleID: "com.other", Name: "别的"}
	tt.Frame()
	if a.quick[0].ID != id.p1 {
		t.Fatal("换到没记录的目标应回到手动顺序")
	}
}

// E1：分组默认模糊——组内正文不显示；单卡「取消模糊」给提示而不是静默无效。
func TestNRSectionBlur(t *testing.T) {
	a, tt, id := nrSeed(t)
	tt.SetSize(360, 1500)
	for _, s := range a.store.Sections() {
		if s.ID == id.read {
			s.Blur = true
			_ = a.store.UpdateSection(s)
		}
	}
	tt.Frame()
	if tt.HasText("好的工具不是让你做更多事，而是让你少想一步。") {
		t.Fatal("默认模糊的组不应露出正文")
	}
	n, _ := a.store.Note(id.quote)
	a.toggleBlur(n)
	if got, _ := a.store.Note(id.quote); got.Blur || !strings.Contains(a.hudText, "默认模糊") {
		t.Fatalf("应提示去分组菜单关闭，hud=%q", a.hudText)
	}
	nrShot(t, a, "nr-blur", 1500)
}

// G3 + 紧凑密度整体截图（把手只在悬停时出现，平时是来源图标）。
func TestNRCompactShot(t *testing.T) {
	a, tt, _ := nrSeed(t)
	a.patchSettings(func(x *store.Settings) { x.CardDensity = "compact" })
	tt.Frame()
	if !tt.HasText("报错") || !tt.HasText("5 行") {
		t.Fatalf("紧凑行尾应有报错小标与代码行数：%v", tt.Texts())
	}
	nrShot(t, a, "nr-compact", 1100)
}
