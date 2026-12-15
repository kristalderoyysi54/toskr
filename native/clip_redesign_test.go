package main

import (
	"image/color"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"

	"github.com/toskr/native/internal/core"
	"github.com/toskr/native/internal/macos"
	"github.com/toskr/native/internal/store"
)

// 剪贴页改版（2026-12-04，看板卡 c_i6mg3i）各项用例。

// F3：暂停记录时剪贴页顶部出细条，写剩余分钟；点「恢复」立即恢复、细条消失；没暂停不出。
func TestClipPauseStrip(t *testing.T) {
	a, tt, _ := objFixture(t, 380)
	now := time.Date(2026, 12, 4, 10, 0, 0, 0, time.Local)
	a.clock = func() time.Time { return now }
	tt.Frame()
	if tt.HasText("恢复") {
		t.Fatal("没暂停不出细条")
	}
	a.pauseClipboard(23)
	tt.Frame()
	if !tt.HasText("暂停记录中 · 还剩 23 分钟") {
		t.Fatalf("暂停细条：%v", tt.Texts())
	}
	now = now.Add(90 * time.Second)
	tt.Frame()
	if !tt.HasText("暂停记录中 · 还剩 22 分钟") {
		t.Fatalf("剩余分钟要走：%v", tt.Texts())
	}
	if err := tt.Click("恢复"); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	if !a.store.Settings().ClipPauseUntil.IsZero() || tt.HasText("暂停记录中 · 还剩 22 分钟") {
		t.Fatal("点恢复：暂停清掉、细条消失")
	}
	a.pauseClipboard(180)
	tt.Frame()
	if !tt.HasText("暂停记录中 · 到 13:01") {
		t.Fatalf("超过 1 小时写到点时刻：%v", tt.Texts())
	}
	if p := shotPath(""); p != "" {
		for _, dark := range []bool{false, true} {
			tt.SetDark(dark)
			a.invalidateAll()
			tt.Frame()
			tt.Advance(time.Second)
			tt.Frame()
			save(t, shotPath(map[bool]string{false: "clip-pause-strip-light.png", true: "clip-pause-strip-dark.png"}[dark]), tt.Image())
		}
	}
}

// A5：剪贴行右键「不再记录「微信」」写进剪贴忽略、气泡可撤销；「暂停记录 30 分钟」同理；已忽略 / 已暂停时不再出现。
func TestClipRecordMenu(t *testing.T) {
	a, tt, _ := objFixture(t, 380)
	row := "明早九点站会"
	if err := tt.RightClick(row); err != nil {
		t.Fatal(err)
	}
	if err := tt.ChooseMenuItem("不再记录「微信」"); err != nil {
		t.Fatalf("%v：%v", err, tt.Menu())
	}
	tt.Frame()
	if !slices.Contains(a.store.Settings().ClipExcludedApps, "com.tencent.xinWeChat") || !strings.Contains(a.setClipExcluded, "com.tencent.xinWeChat") {
		t.Fatal("写进剪贴忽略并同步设置窗编辑态")
	}
	tt.RightClick(row)
	if slices.Contains(tt.Menu(), "不再记录「微信」") {
		t.Fatal("已忽略不再出现")
	}
	tt.CloseMenu()
	a.hudUndo()
	if slices.Contains(a.store.Settings().ClipExcludedApps, "com.tencent.xinWeChat") || strings.Contains(a.setClipExcluded, "com.tencent.xinWeChat") {
		t.Fatal("撤销恢复原名单")
	}
	tt.Frame()
	tt.RightClick(row)
	if err := tt.ChooseMenuItem("暂停记录 30 分钟"); err != nil {
		t.Fatalf("%v：%v", err, tt.Menu())
	}
	if !a.now().Before(a.store.Settings().ClipPauseUntil) {
		t.Fatal("已暂停")
	}
	tt.Frame()
	tt.RightClick(row)
	if slices.Contains(tt.Menu(), "暂停记录 30 分钟") {
		t.Fatal("已暂停不再出现")
	}
	tt.CloseMenu()
	a.hudUndo()
	if !a.store.Settings().ClipPauseUntil.IsZero() {
		t.Fatal("撤销恢复记录")
	}
}

// srcSys：焦点窗口标题 / AXDocument 可控的系统桩。
type srcSys struct {
	nopSys
	title, doc, paste string
}

func (s srcSys) WindowDocument(int32) (string, string) { return s.title, s.doc }
func (s srcSys) ReadSourceURL() string                 { return s.paste }

// A1：剪贴记出处——浏览器记网页地址与标题，其余应用记窗口标题（与应用名相同不记）；链接本身不另记；
// 重复复制时出处跟着最近一次走；行上元数据写站点 / 窗口标题，速览里网页可点开。
func TestClipSource(t *testing.T) {
	for _, c := range []struct {
		name               string
		sys                srcSys
		front              macos.FrontApp
		wantURL, wantTitle string
	}{
		{"chromium", srcSys{title: "Efficient Transformers 综述", paste: "https://arxiv.org/abs/2009.06732"}, macos.FrontApp{PID: 9, Name: "Chrome"}, "https://arxiv.org/abs/2009.06732", "Efficient Transformers 综述"},
		{"safari", srcSys{title: "Go 博客", doc: "https://go.dev/blog/"}, macos.FrontApp{PID: 9, Name: "Safari"}, "https://go.dev/blog/", "Go 博客"},
		{"editor", srcSys{title: "store.go — toskr", doc: "file:///x/store.go"}, macos.FrontApp{PID: 9, Name: "Code"}, "", "store.go — toskr"},
		{"same-as-app", srcSys{title: "微信"}, macos.FrontApp{PID: 9, Name: "微信"}, "", ""},
		{"no-pid", srcSys{title: "x"}, macos.FrontApp{Name: "x"}, "", ""},
	} {
		u, ti := clipSourceOf(c.sys, c.front, c.sys.paste)
		if u != c.wantURL || ti != c.wantTitle {
			t.Errorf("%s：%q %q", c.name, u, ti)
		}
	}

	a, tt, _ := objFixture(t, 380)
	a.sys = srcSys{title: "Efficient Transformers 综述", doc: "https://arxiv.org/abs/2009.06732"}
	front := macos.FrontApp{PID: 7, Name: "Safari", BundleID: "com.apple.Safari"}
	n, err := a.addClip(core.ClipEvent{Text: "注意力机制的计算量随序列长度平方增长", Source: front})
	if err != nil || n.SourceURL != "https://arxiv.org/abs/2009.06732" || n.SourceTitle != "Efficient Transformers 综述" {
		t.Fatalf("记出处：%+v %v", n, err)
	}
	l, _ := a.addClip(core.ClipEvent{Text: "https://go.dev", Link: true, Source: front})
	if l.SourceURL != "" {
		t.Fatal("链接不另记出处")
	}
	a.sys = srcSys{title: "第二篇"}
	a.addClip(core.ClipEvent{Text: "注意力机制的计算量随序列长度平方增长", Source: macos.FrontApp{PID: 8, Name: "预览", BundleID: "com.apple.Preview"}})
	if got, _ := a.store.Note(n.ID); got.SourceURL != "" || got.SourceTitle != "第二篇" || got.SourceApp != "预览" {
		t.Fatalf("重复复制刷新出处：%+v", got)
	}
	a.store.BumpClip(n.ID, a.now(), "Safari", "com.apple.Safari", "https://arxiv.org/abs/2009.06732", "Efficient Transformers 综述")
	a.reload()
	tt.Frame()
	if a.page != pageClip {
		t.Fatalf("page=%v", a.page)
	}
	if !tt.HasText("arxiv.org") {
		t.Fatalf("行上写站点：%v", tt.Texts())
	}
	shotLD(t, a, tt, "clip-source-row")
	got, _ := a.store.Note(n.ID)
	a.cp.id, a.cp.viewID, a.cp.leaving = got.ID, got.ID, false
	pv := ui.NewTester(a.clipPeekView, cpW+2*cpPad, 620)
	pv.Frame()
	pv.Advance(time.Second)
	pv.Frame()
	if !pv.HasText("Efficient Transformers 综述 · arxiv.org") {
		t.Fatalf("速览出处行：%v", pv.Texts())
	}
	shotLD(t, a, pv, "clip-source-peek")
}

// A2：新捕获的剪贴图片后台识别文字——存进 Note.OCR（正文仍是占位，发送 / 复制不变）；行与速览的标题用识别出的第一行，
// 搜索能搜到图里的字、行上第二行换成命中那一行、速览大图上框出命中行；换图后识别结果作废；图里有密钥不留；1 小时前的旧图不回填。
func TestClipImageOCR(t *testing.T) {
	a, tt, _ := objFixture(t, 380) // 先建 fixture：testApp 默认把识别换成空结果，这里再换成本用例的假识别
	calls := 0
	oldFn, oldAsync := ocrLinesFn, ocrAsync
	ocrLinesFn = func(path string, w, h int) ([]macos.OCRLine, error) {
		calls++
		if w == 333 {
			return []macos.OCRLine{{Text: "OPENAI_API_KEY=" + "sk-" + strings.Repeat("Ab3", 16), X: 10, Y: 10, W: 200, H: 20}}, nil
		}
		return []macos.OCRLine{
			{Text: "订单 #8812 退款超时，请联系客服", X: 40, Y: 60, W: 300, H: 24},
			{Text: "状态：处理中", X: 40, Y: 100, W: 120, H: 20},
		}, nil
	}
	ocrAsync = func(f func()) { f() }
	t.Cleanup(func() { ocrLinesFn, ocrAsync = oldFn, oldAsync })

	calls = 0 // fixture 里的两张图也是新捕获的，已识别过
	front := macos.FrontApp{Name: "截图", BundleID: "com.apple.screenshot"}
	n, err := a.addClip(core.ClipEvent{PNG: colorPNG(t, 400, 300, color.RGBA{250, 250, 250, 255}), W: 400, H: 300, Source: front})
	if err != nil {
		t.Fatal(err)
	}
	a.reload()
	got, _ := a.store.Note(n.ID)
	if got.OCRText() != "订单 #8812 退款超时，请联系客服\n状态：处理中" || !store.IsImagePlaceholder(got.Text) {
		t.Fatalf("识别结果存进 OCR、正文不动：%q / %q", got.OCRText(), got.Text)
	}
	if l := got.OCRLines()[0]; l.X != 0.1 || l.Y != 0.2 || l.W != 0.75 || l.H != 0.08 {
		t.Fatalf("位置换成相对值：%+v", l)
	}
	a.reload()
	if calls != 1 {
		t.Fatalf("同一张只识别一次：%d", calls)
	}
	tt.Frame()
	if !tt.HasText("订单 #8812 退款超时，请联系客服") {
		t.Fatalf("标题用识别出的第一行：%v", tt.Texts())
	}
	a.query = "处理中"
	a.reload()
	tt.Frame()
	if !tt.HasText("状态：处理中") || !slices.ContainsFunc(a.clipList, func(x store.Note) bool { return x.ID == n.ID }) || slices.ContainsFunc(a.clipList, func(x store.Note) bool { return x.Kind != "image" }) {
		t.Fatalf("搜得到图里的字、第二行换成命中行：%d %v", len(a.clipList), tt.Texts())
	}
	shotLD(t, a, tt, "clip-ocr-row")
	a.cp.id, a.cp.viewID, a.cp.leaving = got.ID, got.ID, false
	pv := ui.NewTester(a.clipPeekView, cpW+2*cpPad, 620)
	pv.Frame()
	pv.Advance(time.Second)
	pv.Frame()
	if !pv.HasText("复制文字") || !pv.HasText("识别文字 · 2 行") {
		t.Fatalf("速览里的识别文字：%v", pv.Texts())
	}
	shotLD(t, a, pv, "clip-ocr-peek")
	ws := &writeSys{}
	a.sys = ws
	pv.Click("复制文字")
	if ws.text != got.OCRText() {
		t.Fatalf("复制识别文字：%q", ws.text)
	}

	// 换图：识别结果作废（打码 / 编辑图片后）
	if a.store.SetOCR(got.ID, "not-the-file", nil) {
		t.Fatal("图不一致不写")
	}
	changed := got
	changed.ImageFile = "other.png"
	if changed.OCRText() != "" {
		t.Fatal("换图后识别结果作废")
	}

	// 图里有密钥：不留识别文字
	s, _ := a.addClip(core.ClipEvent{PNG: colorPNG(t, 333, 100, color.RGBA{1, 2, 3, 255}), W: 333, H: 100, Source: front})
	a.reload()
	if g, _ := a.store.Note(s.ID); g.OCR == nil || g.OCRText() != "" {
		t.Fatalf("有密钥记空结果：%+v", g.OCR)
	}
	// 旧图不回填
	old, _, _ := a.store.Add(store.Note{Section: store.SectionClipboard, Kind: "image", ImageFile: got.ImageFile, ImageW: 400, ImageH: 300, Text: "图片 400×300", CreatedAt: a.now().Add(-2 * time.Hour)})
	before := calls
	a.reload()
	if calls != before {
		t.Fatalf("1 小时前的图不识别：%s", old.ID)
	}
}

// writeSys：记下写进剪贴板的文字；board 是「系统剪贴板当前内容」，写空 = 清空。
type writeSys struct {
	nopSys
	text, board string
	cleared     bool
}

func (s *writeSys) ReadString() (string, string) { return s.board, "" }

func (s *writeSys) Write(items []macos.Item, _ bool) int {
	if len(items) == 0 {
		s.cleared, s.board = true, ""
	}
	for _, it := range items {
		if b, ok := it[macos.TypeString]; ok {
			s.text, s.board = string(b), string(b)
		}
	}
	return 1
}

// A3：采集中复制的文字 / 图片并进同一张置顶卡（不另成条），每段带出处、同一出处不重复；状态条显示段数；
// 结束三条路：结束（留在剪贴页）、移入笔记、发送；采集卡被删后再复制重新建卡。
func TestClipCollect(t *testing.T) {
	a, tt, _ := objFixture(t, 380)
	before := len(a.store.Section(store.SectionClipboard))
	a.sys = srcSys{title: "Efficient Transformers 综述", doc: "https://arxiv.org/abs/2009.06732"}
	safari := macos.FrontApp{PID: 7, Name: "Safari", BundleID: "com.apple.Safari"}
	a.startCollect()
	a.addClip(core.ClipEvent{Text: "注意力机制的计算量随序列长度平方增长", Source: safari})
	a.addClip(core.ClipEvent{Text: "稀疏注意力将复杂度降到 O(n√n)", Source: safari})
	a.addClip(core.ClipEvent{PNG: colorPNG(t, 40, 30, color.RGBA{200, 10, 10, 255}), W: 40, H: 30, Source: safari})
	a.sys = srcSys{title: "笔记.md"}
	a.addClip(core.ClipEvent{Text: "自己的想法", Source: macos.FrontApp{PID: 8, Name: "Obsidian"}})
	clips := a.store.Section(store.SectionClipboard)
	if len(clips) != before+1 {
		t.Fatalf("只多一张采集卡：%d → %d", before, len(clips))
	}
	_, id, cnt := a.collect.snapshot()
	n, _ := a.store.Note(id)
	want := "注意力机制的计算量随序列长度平方增长\n—— Efficient Transformers 综述 · https://arxiv.org/abs/2009.06732\n\n稀疏注意力将复杂度降到 O(n√n)\n\n自己的想法\n—— Obsidian · 笔记.md"
	if cnt != 4 || !n.Kept || n.Text != want || len(store.ImageBlocks(n.ContentBlocks())) != 1 || !strings.HasPrefix(n.Title, "采集 · ") {
		t.Fatalf("采集卡：cnt=%d kept=%v\n%q", cnt, n.Kept, n.Text)
	}
	a.reload()
	tt.Frame()
	if !tt.HasText("采集中 · 4 段") || !tt.HasText("移入笔记") {
		t.Fatalf("状态条：%v", tt.Texts())
	}
	shotLD(t, a, tt, "clip-collect-strip")
	if err := tt.Click("结束"); err != nil {
		t.Fatal(err)
	}
	if on, _, _ := a.collect.snapshot(); on {
		t.Fatal("结束采集")
	}
	a.addClip(core.ClipEvent{Text: "结束之后的复制", Source: safari})
	if len(a.store.Section(store.SectionClipboard)) != before+2 {
		t.Fatal("结束后照常各自成条")
	}
	// 移入笔记
	a.startCollect()
	a.addClip(core.ClipEvent{Text: "第二次采集", Source: safari})
	tt.Frame()
	_, id2, _ := a.collect.snapshot()
	if err := tt.Click("移入笔记"); err != nil {
		t.Fatal(err)
	}
	if on, _, _ := a.collect.snapshot(); on || a.store.SavedSection(mustNote(t, a, id2)) == "" {
		t.Fatal("移入笔记并结束")
	}
	// 采集卡被删：再复制重新建卡
	a.startCollect()
	a.addClip(core.ClipEvent{Text: "第三次", Source: safari})
	_, id3, _ := a.collect.snapshot()
	a.store.Delete(id3)
	a.addClip(core.ClipEvent{Text: "删掉后", Source: safari})
	if _, id4, cnt := a.collect.snapshot(); id4 == "" || id4 == id3 || cnt != 1 {
		t.Fatalf("重新建卡：%q %d", id4, cnt)
	}
	a.stopCollect()
}

// 采集中复制到含密钥的一段：不并进置顶的采集卡，单独成一条普通剪贴、照短保留倒计时；「按保留时长」档照旧并进去。
func TestClipCollectKeepsSecretsOut(t *testing.T) {
	a, _ := testApp(t)
	src := macos.FrontApp{PID: 7, Name: "终端"}
	key := "OPENAI_API_KEY=" + testAPIKey()
	a.startCollect()
	a.addClip(core.ClipEvent{Text: "部署步骤第一步", Source: src})
	a.addClip(core.ClipEvent{Text: key, Source: src})
	if !strings.Contains(a.hudText, "没并入采集") {
		t.Fatalf("气泡说明去向：%q", a.hudText)
	}
	a.addClip(core.ClipEvent{Text: "部署步骤第二步", Source: src})
	_, id, cnt := a.collect.snapshot()
	card := mustNote(t, a, id)
	if cnt != 2 || strings.Contains(card.Text, testAPIKey()) {
		t.Fatalf("密钥不进采集卡：%d 段 %q", cnt, card.Text)
	}
	n := noteByText(a, key)
	if n.ID == "" || n.Kept {
		t.Fatalf("含密钥的一段单独成条、不置顶：%+v", n)
	}
	if _, ok := a.secretDeadline(n); !ok {
		t.Fatal("单独那条照短保留倒计时")
	}
	a.patchSettings(func(x *store.Settings) { x.ClipSecretTTL = "normal" })
	a.addClip(core.ClipEvent{Text: "DEPLOY_" + key, Source: src})
	if _, _, cnt := a.collect.snapshot(); cnt != 3 {
		t.Fatalf("「按保留时长」档：含密钥的照常并进采集卡，段数 %d", cnt)
	}
	a.stopCollect()
}

// shotLD：浅色、深色各存一张（TOSKR_SHOT_DIR 未设时不做）；存完回到浅色。
func shotLD(t *testing.T, a *app, tt *ui.Tester, name string) {
	t.Helper()
	if shotPath("") == "" {
		return
	}
	for _, dark := range []bool{false, true} {
		tt.SetDark(dark)
		a.invalidateAll()
		tt.Frame()
		tt.Advance(time.Second)
		tt.Frame()
		save(t, shotPath(name+map[bool]string{false: "-light.png", true: "-dark.png"}[dark]), tt.Image())
	}
	tt.SetDark(false)
	a.invalidateAll()
	tt.Frame()
}

func mustNote(t *testing.T, a *app, id string) store.Note {
	t.Helper()
	n, ok := a.store.Note(id)
	if !ok {
		t.Fatalf("找不到 %s", id)
	}
	return n
}

// C2：按内容类型推荐模板——报错 → 分析问题、代码 → 代码审查、外文长文 → 翻译、链接 → 总结；
// 「用模板发送」子菜单第一项是推荐（下面不重复）；在这类内容上改选别的模板，下次推荐它；⇧⌘⏎ 按推荐发送。
func TestClipIntentTemplate(t *testing.T) {
	a, tt, notes := objFixture(t, 380)
	a.target = macos.FrontApp{PID: 42, Name: "Claude"}
	errNote, _, _ := a.store.Add(store.Note{Section: store.SectionClipboard, Text: "panic: runtime error: index out of range [3]\n\ngoroutine 1 [running]:", SourceApp: "终端"})
	en, _, _ := a.store.Add(store.Note{Section: store.SectionClipboard, Text: strings.Repeat("Attention scales quadratically with sequence length. ", 8), SourceApp: "Safari"})
	for _, c := range []struct {
		n    store.Note
		want string
	}{{errNote, "error"}, {notes["code"], "code"}, {en, "foreign"}, {notes["link"], "link"}, {notes["text"], ""}, {notes["image"], ""}, {notes["blur"], ""}} {
		if got := a.clipIntent(c.n); got != c.want {
			t.Errorf("%q：%q 应为 %q", preview(c.n.Text, 20), got, c.want)
		}
	}
	if _, ok := a.intentSnippet("error"); ok {
		t.Fatal("没有模板时不推荐")
	}
	a.patchSettings(func(x *store.Settings) {
		x.PromptSnippets = []store.PromptSnippet{
			{ID: "workflow-diagnose", Label: "分析问题", Text: "分析以下问题：\n\n{内容}"},
			{ID: "review", Label: "代码审查", Text: "请 review：\n\n{内容}"},
			{ID: "my-sum", Label: "总结要点", Text: "总结：{内容}"}, // 自建同名：按名称对上
		}
	})
	if sn, ok := a.intentSnippet("link"); !ok || sn.ID != "my-sum" {
		t.Fatalf("同名自建模板也能推荐：%+v", sn)
	}
	if sn, ok := a.intentSnippet("error"); !ok || sn.ID != "workflow-diagnose" {
		t.Fatalf("报错默认推荐「分析问题」：%+v", sn)
	}
	a.reload()
	tt.Frame()
	tt.Advance(time.Second) // 新行插入的位移动画走完
	tt.Frame()
	var row string
	for _, x := range tt.Texts() {
		if strings.HasPrefix(x, "panic: runtime error") {
			row = x
			break
		}
	}
	r, ok := tt.Find(row)
	if !ok {
		t.Fatalf("找不到报错行：%v", tt.Texts())
	}
	tt.RightClickAt(r.X+20, r.Y+6) // 多行文字比行高，点首行
	if err := tt.ChooseMenuItem("用模板发送", "分析问题"); err != nil {
		t.Fatal(err)
	}
	if len(a.pending) != 1 || a.pending[0].ID != errNote.ID || !strings.HasPrefix(a.pendingTmpl, "分析以下问题") {
		t.Fatalf("右键「用模板发送」的推荐项：%d %q", len(a.pending), a.pendingTmpl)
	}
	a.pending, a.pendingTmpl = nil, ""
	tt.Frame()
	review, _ := findSnippet(a, "review")
	a.menuTarget = &errNote
	a.rememberIntent("error", review.ID)
	a.menuTarget = nil
	if sn, _ := a.intentSnippet("error"); sn.ID != "review" {
		t.Fatal("改选后记住")
	}
	a.chosen.Add(errNote.ID)
	tt.Key(ui.Cmd|ui.Shift, ui.KeyEnter)
	tt.Frame()
	if a.pendingTmpl != review.Text || len(a.pending) != 1 || a.pending[0].ID != errNote.ID {
		t.Fatalf("⇧⌘⏎ 按推荐发送（带模板先进预检）：%q", a.pendingTmpl)
	}
}

func findSnippet(a *app, id string) (store.PromptSnippet, bool) {
	for _, s := range a.store.Settings().PromptSnippets {
		if s.ID == id {
			return s, true
		}
	}
	return store.PromptSnippet{}, false
}

// C1：粘贴为…——只列这条能用的变换（链接只给 Markdown 链接，图片 / 模糊不给）；弹层 ↑↓ 选、预览跟着变；
// 「只复制」写进剪贴板不另收一条，并按来源记住；再开默认选上次用的；⏎ 发送变换后的副本，原条目不变。
func TestClipPasteAs(t *testing.T) {
	if got := oneLine("第一行\n  第二行\nline three\n\tend。\n下一句，\nok"); got != "第一行第二行 line three end。下一句，ok" {
		t.Errorf("合成一行：%q", got)
	}
	if got := dedent("    a\n      b\n\n    c"); got != "a\n  b\n\nc" {
		t.Errorf("去缩进：%q", got)
	}
	if got := pangu("用Go写macOS应用v2版"); got != "用 Go 写 macOS 应用 v2 版" {
		t.Errorf("加空格：%q", got)
	}
	if got := quoteWithSource(store.Note{Text: "一句话\n第二句", SourceApp: "Safari", SourceURL: "https://go.dev/blog/", SourceTitle: "Go 博客"}); got != "> 一句话\n> 第二句\n>\n> —— Go 博客 · https://go.dev/blog/" {
		t.Errorf("引用：%q", got)
	}

	a, tt, notes := objFixture(t, 380)
	a.target = macos.FrontApp{PID: 42, Name: "Claude"}
	ids := func(n store.Note) (out []string) {
		for _, x := range pasteOptions(n) {
			out = append(out, x.id)
		}
		return
	}
	if got := ids(notes["link"]); !slices.Equal(got, []string{"mdlink"}) {
		t.Errorf("链接：%v", got)
	}
	if len(pasteOptions(notes["image"])) > 0 || len(pasteOptions(notes["blur"])) > 0 || len(pasteOptions(notes["mixed"])) > 0 {
		t.Error("图片 / 模糊 / 图文不给")
	}
	if got := ids(notes["text"]); !slices.Contains(got, "oneline") || slices.Contains(got, "dedent") || slices.Contains(got, "mdlink") {
		t.Errorf("文字只列会变的：%v", got)
	}
	if got := ids(notes["code"]); got[0] != "code" || slices.Contains(got, "dedent") { // 首行没缩进：去缩进不变，不列
		t.Errorf("代码：%v", got)
	}

	tt.Frame()
	tt.Advance(time.Second)
	tt.Frame()
	if err := tt.RightClick("图片 400×300"); err == nil {
		if slices.Contains(tt.Menu(), "粘贴为…") {
			t.Fatal("图片不出菜单项")
		}
		tt.CloseMenu()
	}
	r, ok := tt.Find("下午的评审改到 4 点，会议室换成 3F。")
	if !ok {
		var row string
		for _, x := range tt.Texts() {
			if strings.HasPrefix(x, "下午的评审") {
				row = x
			}
		}
		if r, ok = tt.Find(row); !ok {
			t.Fatalf("找不到文字行：%v", tt.Texts())
		}
	}
	tt.RightClickAt(r.X+20, r.Y+6)
	if err := tt.ChooseMenuItem("粘贴为…"); err != nil {
		t.Fatalf("%v：%v", err, tt.Menu())
	}
	tt.Frame()
	if a.pasteAs.id != notes["text"].ID || !tt.HasText("预览") || !tt.HasText("合成一行") {
		t.Fatalf("弹层：%+v %v", a.pasteAs, tt.Texts())
	}
	first := a.pasteAs.sel
	tt.Key(0, ui.KeyDown)
	tt.Frame()
	if a.pasteAs.sel == first {
		t.Fatal("↓ 换选")
	}
	if err := tt.Click("合成一行"); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	want := "下午的评审改到 4 点，会议室换成 3F。剪贴板那块记得演示新列表。"
	if !tt.HasText(want) {
		t.Fatalf("预览跟着变：%v", tt.Texts())
	}
	if p := shotPath(""); p != "" {
		for _, dark := range []bool{false, true} {
			tt.SetDark(dark)
			a.invalidateAll()
			tt.Frame()
			tt.Advance(time.Second)
			tt.Frame()
			save(t, shotPath(map[bool]string{false: "clip-pasteas-light.png", true: "clip-pasteas-dark.png"}[dark]), tt.Image())
		}
		tt.SetDark(false)
	}
	ws := &writeSys{}
	a.sys = ws
	before := len(a.store.Section(store.SectionClipboard))
	if err := tt.Click("只复制 ⌘C"); err != nil {
		t.Fatal(err)
	}
	if ws.text != want || a.pasteAs.id != "" {
		t.Fatalf("只复制：%q", ws.text)
	}
	if a.store.Settings().ClipPasteAs[store.ClipSourceKey(notes["text"])] != "oneline" || len(a.store.Section(store.SectionClipboard)) != before {
		t.Fatal("按来源记住、不另收一条")
	}
	// ⌥⏎ 再开：默认选上次用的；⏎ 发送副本（强制预检以便读到发出的正文）
	a.focusList = true
	a.selected = slices.IndexFunc(a.notes, func(x store.Note) bool { return x.ID == notes["text"].ID })
	tt.Frame()
	tt.Key(ui.Alt, ui.KeyEnter)
	tt.Frame()
	if a.pasteAs.sel != "oneline" {
		t.Fatalf("默认选上次用的：%+v", a.pasteAs)
	}
	if !tt.HasText("上次用") {
		t.Fatal("标「上次用」")
	}
	a.forceCheck = true
	tt.Key(0, ui.KeyEnter)
	tt.Frame()
	if len(a.pending) != 1 || a.pending[0].Text != want || a.pending[0].ID != notes["text"].ID {
		t.Fatalf("发送变换后的副本：%+v", a.pending)
	}
	if got := mustNote(t, a, notes["text"].ID); got.Text != notes["text"].Text {
		t.Fatal("原条目不变")
	}
}

// A4：含密钥的剪贴默认 10 分钟后删——行上写剩余分钟；到点删时系统剪贴板里还是同一段就一并清空；撤销 = 放回并置顶、以后不再删；
// 置顶的不删；规则生效（首次运行）前的历史不删；「按保留时长」不删，切回会删的档时重记生效时刻（期间复制的不受影响）；
// 「用一次就删」发送 / 复制成功后立即删，删除并进结果气泡，不清剪贴板。
// A4 审查补漏：短保留按「含不含密钥」判，不跟行上打码的跳过条件走——模糊的、链接里的、长日志里的、隐私检查关掉时都照删；
// 连续复制两次也不给含密钥的自动置顶（置顶的不删）。
func TestClipSecretTTLIndependentOfMasking(t *testing.T) {
	a, _ := testApp(t)
	now := time.Now().Add(2 * time.Minute)
	a.clock = func() time.Time { return now }
	add := func(n store.Note) store.Note {
		n.Section, n.CreatedAt = store.SectionClipboard, now
		got, _, err := a.store.Add(n)
		if err != nil {
			t.Fatal(err)
		}
		return got
	}
	key := "OPENAI_API_KEY=" + testAPIKey()
	cases := map[string]store.Note{
		"模糊的":   add(store.Note{Text: key, Blur: true}),
		"链接里的":  add(store.Note{Kind: "link", Text: "https://api.example.org/cb?token=" + testAPIKey(), URL: "https://api.example.org/cb?token=" + testAPIKey()}),
		"长日志里的": add(store.Note{Text: strings.Repeat("INFO request ok\n", 2000) + key}),
	}
	for name, n := range cases {
		if _, ok := a.secretDeadline(n); !ok {
			t.Errorf("%s含密钥剪贴也要按短保留删", name)
		}
	}
	a.patchSettings(func(x *store.Settings) { x.FirewallOff = true })
	if _, ok := a.secretDeadline(add(store.Note{Text: "DEPLOY_" + key})); !ok {
		t.Error("隐私检查关掉不影响「含密钥的条目」")
	}
	if _, ok := a.secretDeadline(add(store.Note{Text: "普通的一段文字"})); ok {
		t.Error("不含密钥的不倒计时")
	}

	src := macos.FrontApp{Name: "终端"}
	for range 2 {
		if _, err := a.addClip(core.ClipEvent{Text: "export " + key, Source: src}); err != nil {
			t.Fatal(err)
		}
	}
	if n := noteByText(a, "export "+key); n.Kept {
		t.Fatal("含密钥的连续复制两次不自动置顶")
	}
	for range 2 {
		a.addClip(core.ClipEvent{Text: "会议室 3F", Source: src})
	}
	if n := noteByText(a, "会议室 3F"); !n.Kept {
		t.Fatal("普通内容连续复制两次照常置顶")
	}
}

func TestClipSecretTTL(t *testing.T) {
	a, tt, _ := objFixture(t, 380)
	now := time.Now().Add(2 * time.Minute).Truncate(time.Minute) // 晚于 fixture 的条目：排在列表最上面，截图看得到
	a.clock = func() time.Time { return now }
	ws := &writeSys{}
	a.sys = ws
	add := func(text string, kept bool) store.Note {
		n, _, err := a.store.Add(store.Note{Section: store.SectionClipboard, Text: text, Kept: kept, SourceApp: "终端", BundleID: "com.apple.Terminal", CreatedAt: now})
		if err != nil {
			t.Fatal(err)
		}
		return n
	}
	key := "OPENAI_API_KEY=" + testAPIKey()
	s := add(key, false)
	pinned := add("DEPLOY_KEY="+testAPIKey()+"x", true)
	plain := add("普通的一段文字", false)
	from := a.store.Settings().ClipSecretFrom
	if from.IsZero() {
		t.Fatal("首次运行记下生效时刻")
	}
	hist, _, _ := a.store.Add(store.Note{Section: store.SectionClipboard, Text: "GITHUB_TOKEN=" + testAPIKey() + "h", SourceApp: "终端", CreatedAt: from.Add(-time.Hour)})
	if len(a.secretFinds(s)) == 0 || len(a.secretFinds(pinned)) == 0 || len(a.secretFinds(hist)) == 0 {
		t.Fatal("测试数据要检出为密钥")
	}
	if _, _, timed := a.secretMeta(hist); timed {
		t.Fatal("生效前复制的历史不倒计时")
	}
	a.reload()
	tt.Frame()
	if !tt.HasText("含密钥 · 10 分后删除") {
		t.Fatalf("行上写剩余分钟：%v", tt.Texts())
	}
	now = now.Add(3*time.Minute + 10*time.Second)
	if !a.secretSweep(now) {
		t.Fatal("还在倒计时")
	}
	tt.Frame()
	if !tt.HasText("含密钥 · 7 分后删除") || mustNote(t, a, s.ID).ID == "" {
		t.Fatalf("没到点不删、分钟在走：%v", tt.Texts())
	}
	if p := shotPath(""); p != "" {
		for _, dark := range []bool{false, true} {
			tt.SetDark(dark)
			a.invalidateAll()
			tt.Frame()
			tt.Advance(time.Second)
			tt.Frame()
			save(t, shotPath(map[bool]string{false: "clip-secret-ttl-light.png", true: "clip-secret-ttl-dark.png"}[dark]), tt.Image())
		}
		tt.SetDark(false)
	}
	ws.board = key
	now = now.Add(7 * time.Minute)
	a.secretSweep(now)
	if _, ok := a.store.Note(s.ID); ok {
		t.Fatal("满 10 分钟删除")
	}
	if !ws.cleared {
		t.Fatal("系统剪贴板里还是这段：一并清空")
	}
	if _, ok := a.store.Note(pinned.ID); !ok {
		t.Fatal("置顶的不删")
	}
	if _, ok := a.store.Note(plain.ID); !ok {
		t.Fatal("没密钥的不动")
	}
	if _, ok := a.store.Note(hist.ID); !ok {
		t.Fatal("生效前的历史不删（升级不一次删光）")
	}
	a.hudUndo()
	if got := mustNote(t, a, s.ID); !got.Kept {
		t.Fatal("撤销：放回并置顶")
	}
	a.secretSweep(now.Add(time.Hour))
	mustNote(t, a, s.ID) // 置顶后不再删

	// 按保留时长：到点也不删
	a.setSecretTTL("normal")
	n2 := add("AWS_SECRET="+testAPIKey()+"y", false)
	if a.secretSweep(now.Add(time.Hour)) {
		t.Fatal("按保留时长没有倒计时")
	}
	mustNote(t, a, n2.ID)

	// 切回会删的档：重记生效时刻，「按保留时长」期间复制的不受影响；再复制一次（时间刷新）才算
	now = now.Add(time.Minute)
	a.setSecretTTL("once")
	if got := a.store.Settings().ClipSecretFrom; !got.Equal(now) {
		t.Fatalf("重记生效时刻：%v", got)
	}
	if _, ok := a.secretDeadline(mustNote(t, a, n2.ID)); ok {
		t.Fatal("切回前复制的不受影响")
	}
	// 用一次就删：发送成功后立即删，气泡里写明、可撤销；剪贴板不清
	a.store.SetCreatedAt(n2.ID, now)
	ws.cleared, ws.board = false, n2.Text
	a.target = macos.FrontApp{PID: 42, Name: "Claude"}
	a.finishDeliver(a.target, []string{n2.ID, plain.ID}, []string{n2.Text, plain.Text}, nil, 0, sendRedaction{}, "默认", core.CheckVerified, nil)
	if _, ok := a.store.Note(n2.ID); ok {
		t.Fatal("用一次就删：发送后删掉")
	}
	if _, ok := a.store.Note(plain.ID); !ok || ws.cleared {
		t.Fatal("没密钥的同批条目不动、剪贴板不清")
	}
	if !strings.Contains(a.hudText, "含密钥的剪贴已删除") || !strings.Contains(a.hudText, "已发送 2 条到 Claude") {
		t.Fatalf("删除并进发送气泡：%q", a.hudText)
	}
	a.hudUndo()
	mustNote(t, a, n2.ID)
	// 复制：自己写剪贴板（监听不收回来），随后删掉
	n3 := add("STRIPE_KEY="+testAPIKey()+"z", false)
	a.clipDo(n3, "copy")
	if _, ok := a.store.Note(n3.ID); ok || ws.text != n3.Text {
		t.Fatalf("复制后删掉：%q", ws.text)
	}
	// 发送没确认落地（输入框没变化）：不删
	n4 := add("SLACK_TOKEN="+testAPIKey()+"w", false)
	a.finishDeliver(a.target, []string{n4.ID}, []string{n4.Text}, nil, 0, sendRedaction{}, "默认", core.CheckUnchanged, nil)
	mustNote(t, a, n4.ID)
	// Claude 输入框不可读：按键已执行也不能消耗「用一次就删」。
	a.target.BundleID = macos.ClaudeDesktop
	n5 := add("SLACK_TOKEN="+testAPIKey()+"v", false)
	a.finishDeliver(a.target, []string{n5.ID}, []string{n5.Text}, nil, 0, sendRedaction{}, "默认", core.CheckUnknown, nil)
	if mustNote(t, a, n5.ID).SendCount != 0 {
		t.Fatal("Claude 未核实不应标记已发")
	}
}
