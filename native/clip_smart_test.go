package main

import (
	"strings"
	"testing"
	"time"

	"github.com/egoist/mygo"
	"github.com/egoist/mygo/ui"

	"github.com/toskr/native/internal/store"
)

// F2：行里的时间按所在时间段写——刚刚不写，今天 / 昨天写时刻，7 天内写星期 + 时刻，更早写日期。
func TestClipTimeInBand(t *testing.T) {
	now := time.Date(2026, 11, 30, 15, 0, 0, 0, time.Local)
	for _, x := range []struct {
		at   time.Time
		want string
	}{
		{now.Add(-5 * time.Minute), ""},
		{now.Add(-40 * time.Minute), "14:20"},
		{now.Add(-5 * time.Hour), "10:00"},
		{now.Add(-24 * time.Hour), "15:00"},
		{now.Add(-3 * 24 * time.Hour), weekdayLabel(int(now.Add(-3*24*time.Hour).Weekday())) + " 15:00"},
		{time.Date(2026, 10, 2, 9, 0, 0, 0, time.Local), "10月2日"},
		{time.Date(2025, 10, 2, 9, 0, 0, 0, time.Local), "2025/10/2"},
	} {
		if got := clipTimeInBand(x.at, now); got != x.want {
			t.Fatalf("%v → %q，want %q", x.at, got, x.want)
		}
	}
}

// A3 / D2：色值识别与 HEX↔RGB；路径拆成目录与文件名；链接去跟踪参数；多行合并成一行。
func TestClipSmartParse(t *testing.T) {
	c, ok := parseClipColor(" #0a84ff ")
	if !ok || !c.hex || c.rgbString() != "rgb(10, 132, 255)" || c.hexString() != "#0A84FF" {
		t.Fatalf("hex: %+v %v", c, ok)
	}
	if c, ok := parseClipColor("#abc"); !ok || c.hexString() != "#AABBCC" {
		t.Fatalf("short hex: %+v", c)
	}
	if c, ok := parseClipColor("rgba(10, 132, 255, .5)"); !ok || c.hex || c.hexString() != "#0A84FF80" || c.rgbString() != "rgba(10, 132, 255, 0.5)" {
		t.Fatalf("rgba: %+v %q", c, c.hexString())
	}
	for _, s := range []string{"#0a84f", "rgb(300, 1, 1)", "颜色 #fff", "#fff\n#000"} {
		if _, ok := parseClipColor(s); ok {
			t.Fatalf("不是色值：%q", s)
		}
	}
	if dir, base, ok := clipPath("~/Sites/demo/native/clip_object.go"); !ok || dir != "~/Sites/demo/native/" || base != "clip_object.go" || pathExt(base) != "go" {
		t.Fatalf("path: %q %q %v", dir, base, ok)
	}
	for _, s := range []string{"/开头的一句话", "https://a.b/c/d", "/usr/local bin/x", "a/b/c", "/tmp"} {
		if _, _, ok := clipPath(s); ok {
			t.Fatalf("不是路径：%q", s)
		}
	}
	if _, _, ok := clipPath("/usr/bin/grep"); !ok {
		t.Fatal("两级目录的路径")
	}
	out, ok := stripTracking("https://github.com/egoist/mygo?tab=readme&utm_source=newsletter&utm_medium=email&fbclid=x1")
	if !ok || out != "https://github.com/egoist/mygo?tab=readme" {
		t.Fatalf("strip: %q %v", out, ok)
	}
	if out, ok := stripTracking("https://a.b/c?utm_source=x"); !ok || out != "https://a.b/c" {
		t.Fatalf("strip all: %q", out)
	}
	if _, ok := stripTracking("https://a.b/c?q=utm_source"); ok {
		t.Fatal("没有跟踪参数")
	}
	if s, ok := joinLines(store.Note{Text: "下午的评审改到 4 点。\n  剪贴板那块记得演示。\n\nship it\nthen relax"}); !ok || s != "下午的评审改到 4 点。剪贴板那块记得演示。ship it then relax" {
		t.Fatalf("join: %q %v", s, ok)
	}
	for _, n := range []store.Note{{Text: "一行"}, {Text: "a\nb", CodeLang: "go"}, {Text: "a\nb", Kind: "link"}, {Text: strings.Repeat("a\n", 13)}} {
		if _, ok := joinLines(n); ok {
			t.Fatalf("不合并：%+v", n)
		}
	}
	if f, ok := clipFixOf(store.Note{Text: "#0A84FF"}); !ok || f.out != "rgb(10, 132, 255)" {
		t.Fatalf("fix color: %+v", f)
	}
	if _, ok := clipFixOf(store.Note{Text: "明早九点站会"}); ok {
		t.Fatal("普通短句没有一键处理")
	}
}

// C5：命中处前后的一段；前面截掉的补省略号；大小写不敏感。
func TestSearchSnippet(t *testing.T) {
	s := "时长：微交互 120–180ms。\n缓动：进场 ease-out。\n弹簧阻尼比 0.75，过冲控制在 3% 以内。"
	got := searchSnippet(s, "阻尼", 4, 20)
	if !strings.HasPrefix(got, "…") || !strings.Contains(got, "阻尼") || strings.Contains(got, "\n") {
		t.Fatalf("snippet: %q", got)
	}
	if searchSnippet(s, "EASE", 0, 10) == "" || searchSnippet(s, "不存在", 4, 20) != "" || searchSnippet(s, "", 4, 20) != "" {
		t.Fatal("大小写 / 未命中 / 空词")
	}
	if got := searchSnippet("abc", "a", 5, 20); got != "abc" {
		t.Fatalf("开头命中不补省略号：%q", got)
	}
}

func testAPIKey() string {
	return strings.Join([]string{"sk-", "proj-", strings.Repeat("Ab3", 10)}, "")
}

// D1：凭据打码，前缀保留；按住才显示原文；模糊、链接不扫；结果按内容缓存。
func TestSecretMask(t *testing.T) {
	a, _ := testApp(t)
	key := testAPIKey()
	n := store.Note{ID: "s1", Text: "OPENAI_API_KEY=" + key + "\n其余说明"}
	shown, secret := a.shownNote(n, false)
	if !secret || strings.Contains(shown.Text, key) || !strings.Contains(shown.Text, "••••") || !strings.Contains(shown.Text, "其余说明") {
		t.Fatalf("masked: %q %v", shown.Text, secret)
	}
	if raw, _ := a.shownNote(n, true); raw.Text != n.Text {
		t.Fatal("按住显示原文")
	}
	if _, secret := a.shownNote(store.Note{ID: "s2", Text: "明早九点站会"}, false); secret {
		t.Fatal("普通文字不打码")
	}
	n.Blur = true
	if a.secretFinds(n) != nil {
		t.Fatal("模糊的不扫")
	}
	n.Blur = false
	n.Text = "改过了"
	if len(a.secretFinds(n)) != 0 {
		t.Fatal("内容变了重新扫")
	}
}

// C2：剪贴页多选按点选顺序发送；取消的从顺序里去掉。笔记页同样按点选顺序（TestChosenListOrder）。
func TestChosenOrder(t *testing.T) {
	a, tt, notes := objFixture(t, 380)
	ids := []string{notes["link"].ID, notes["slip"].ID, notes["text"].ID}
	for _, id := range []string{ids[2], ids[0], ids[1]} {
		a.chosen.Add(id)
		tt.Frame()
	}
	got := a.chosenNotes()
	if len(got) != 3 || got[0].ID != ids[2] || got[1].ID != ids[0] || got[2].ID != ids[1] {
		t.Fatalf("按点选顺序：%v", noteIDs(got))
	}
	if a.chosenRank(ids[0]) != 2 {
		t.Fatalf("顺序号：%d", a.chosenRank(ids[0]))
	}
	a.chosen.Remove(ids[2])
	tt.Frame()
	if got := a.chosenNotes(); len(got) != 2 || got[0].ID != ids[0] || a.chosenRank(ids[0]) != 1 {
		t.Fatalf("取消后重排：%v", noteIDs(got))
	}
	if p := shotPath("object-chosen-order-light.png"); p != "" {
		a.chosen.Add(ids[2])
		tt.Frame()
		tt.Advance(400 * time.Millisecond)
		tt.Frame()
		save(t, p, tt.Image())
	}
}

// A3 / C5 / D1 / D2 在物件行上：色值写另一种写法、路径拆开、凭据打码、操作行出现适用的一键处理；
// 搜索命中在深处时第二行是命中处。
func TestObjectSmartRows(t *testing.T) {
	a, tt, _ := objFixture(t, 380)
	key := testAPIKey()
	add := func(text, app string) store.Note {
		n, _, err := a.store.Add(store.Note{Section: store.SectionClipboard, Text: text, SourceApp: app})
		if err != nil {
			t.Fatal(err)
		}
		return n
	}
	color := add("#0A84FF", "Figma")
	add("~/Sites/demo/native/clip_object.go", "终端")
	add("OPENAI_API_KEY="+key, "终端")
	a.reload()
	tt.Frame()
	tt.Frame()
	for _, s := range []string{"rgb(10, 132, 255)", "clip_object.go", "~/Sites/demo/native/"} {
		if !tt.HasText(s) {
			t.Fatalf("缺 %q：%v", s, tt.Texts())
		}
	}
	all := strings.Join(tt.Texts(), "\n")
	if strings.Contains(all, key) || !strings.Contains(all, "含密钥 · 10 分后删除") {
		t.Fatal("凭据应打码，并写短保留倒计时（A4 默认 10 分钟）")
	}
	if p := shotPath("object-smart-rows-light.png"); p != "" {
		tt.Advance(time.Second) // 等换页动画播完
		tt.Frame()
		save(t, p, tt.Image())
		tt.SetDark(true)
		a.invalidateAll()
		tt.Frame()
		save(t, shotPath("object-smart-rows-dark.png"), tt.Image())
		tt.SetDark(false)
		tt.Frame()
	}
	r, ok := tt.Find("#0A84FF")
	if !ok {
		t.Fatal(tt.Texts())
	}
	tt.Move(r.X+20, r.Y+r.H/2)
	tt.Frame()
	tt.Advance(300 * time.Millisecond)
	tt.Frame()
	if err := tt.Click("转 RGB"); err != nil {
		t.Fatalf("色值行悬停出「转 RGB」：%v", err)
	}
	tt.Frame()
	if n, _ := a.store.Note(color.ID); n.Text != "rgb(10, 132, 255)" || a.hudUndo == nil {
		t.Fatalf("转换后可撤销：%q", n.Text)
	}
	a.hudUndo()
	if n, _ := a.store.Note(color.ID); n.Text != "#0A84FF" {
		t.Fatalf("撤销：%q", n.Text)
	}
	a.query = "阻尼"
	add("时长：微交互 120–180ms。\n缓动：进场 ease-out，离场 ease-in，位移用标准曲线。\n弹簧阻尼比 0.75，过冲控制在 3% 以内。", "飞书")
	a.reload()
	tt.Frame()
	tt.Frame()
	found := false
	for _, s := range tt.Texts() {
		if strings.HasPrefix(s, "…") && strings.Contains(s, "阻尼比") {
			found = true
		}
	}
	if !found {
		t.Fatalf("命中在深处显示命中处：%v", tt.Texts())
	}
}

// A2：时间视图的分段也带条数、能折叠；滚过段首浮出分段胶囊。
func TestClipBandFoldAndSticky(t *testing.T) {
	a, tt, notes := objFixture(t, 380)
	for i := range 12 {
		a.store.Add(store.Note{Section: store.SectionClipboard, Text: "填充 " + itoa(i), SourceApp: "Safari", CreatedAt: time.Now().Add(-30 * time.Hour)})
	}
	a.reload()
	tt.Frame()
	tt.Frame()
	if len(a.clipBandSpans) < 2 {
		t.Fatalf("分段：%v", a.clipBandSpans)
	}
	text := notes["slip"].Text
	if !tt.HasText(text) {
		t.Fatal("展开时看得到")
	}
	band := a.clipBandAt(notes["slip"], newBandClock(a.now()))
	a.toggleClipBand(band)
	tt.Frame()
	if tt.HasText(text) {
		t.Fatal("折叠后这一段的行不画")
	}
	a.toggleClipBand(band)
	tt.Frame()
	var last clipBandSpan
	for _, b := range a.clipBandSpans {
		if b.count > 5 {
			last = b
		}
	}
	if last.label == "" {
		t.Fatalf("没有长分段：%v", a.clipBandSpans)
	}
	a.clipScroll.Y = last.y0 + 60
	tt.Frame()
	tt.Frame()
	if p := shotPath("object-sticky-band-light.png"); p != "" {
		tt.Advance(300 * time.Millisecond)
		tt.Frame()
		save(t, p, tt.Image())
	}
	if err := tt.Click("折叠「" + last.label + "」"); err != nil {
		t.Fatalf("胶囊可点：%v", err)
	}
	tt.Frame()
	if !a.clipSrcCollapsed[a.clipCollapseKey(last.label)] {
		t.Fatal("点胶囊折叠这一段")
	}
}

// 选中样式同笔记页文件夹：悬停 / 键盘焦点由段里唯一的滑动浅底标出，换行时浅底的落点跟着换；勾选是主色浅底、不画柔光。
func TestClipGlide(t *testing.T) {
	a, tt, notes := objFixture(t, 380)
	r1, _ := tt.Find(notes["slip"].Text)
	tt.Move(r1.X+r1.W/2, r1.Y+r1.H/2)
	tt.Frame()
	tt.Frame()
	first := a.clipGlideHov
	if first.sec == "" || first.h != objRowH {
		t.Fatalf("悬停行的浅底：%+v", first)
	}
	r2, _ := tt.Find(notes["text"].Text)
	tt.Move(r2.X+r2.W/2, r2.Y+r2.H/2)
	tt.Frame()
	tt.Frame()
	if a.clipGlideHov.sec != first.sec || a.clipGlideHov.y == first.y {
		t.Fatalf("换行时浅底换落点：%+v → %+v", first, a.clipGlideHov)
	}
	if p := shotPath("object-glide-light.png"); p != "" {
		a.chosen.Add(notes["link"].ID)
		tt.Advance(120 * time.Millisecond) // 弹簧半途：截到正在滑动的一帧
		tt.Frame()
		tt.Move(r1.X+r1.W/2, r1.Y+r1.H/2)
		tt.Frame()
		tt.Advance(60 * time.Millisecond)
		tt.Frame()
		save(t, p, tt.Image())
		tt.Advance(600 * time.Millisecond)
		tt.Frame()
		save(t, shotPath("object-glide-settled-light.png"), tt.Image())
		tt.SetDark(true)
		a.invalidateAll()
		tt.Frame()
		tt.Advance(500 * time.Millisecond) // 等勾选底色过渡到深色值
		tt.Frame()
		save(t, shotPath("object-glide-settled-dark.png"), tt.Image())
	}
}

// 合并卡：记下由几条合成，右边画合并物件，元数据写「合并 N 条」；行底最左边是来源应用图标（与笔记列表同为 18pt）。
func TestMergedClipObject(t *testing.T) {
	a, tt, notes := objFixture(t, 380)
	combo, ok := a.store.MergeClipsAsNew([]string{notes["slip"].ID, notes["text"].ID, notes["image"].ID}, "\n\n", false)
	if !ok || combo.MergedFrom != 3 || !hasObject(combo) {
		t.Fatalf("合并卡：%+v %v", combo.MergedFrom, ok)
	}
	if got := mergedPreview("明早九点站会\n\n下午的评审\n改到 4 点\n\n\n图片"); got != "明早九点站会 · 下午的评审 改到 4 点 · 图片" {
		t.Fatalf("合并预览：%q", got)
	}
	if hasObject(notes["text"]) {
		t.Fatal("普通文字仍不画物件")
	}
	a.reload()
	tt.Frame()
	tt.Frame()
	if !tt.HasText("合并 3 条") {
		t.Fatalf("元数据写合并条数：%v", tt.Texts())
	}
	if p := shotPath("object-merged-light.png"); p != "" {
		tt.Advance(time.Second)
		tt.Frame()
		save(t, p, tt.Image())
		tt.SetDark(true)
		a.invalidateAll()
		tt.Frame()
		tt.Advance(500 * time.Millisecond)
		tt.Frame()
		save(t, shotPath("object-merged-dark.png"), tt.Image())
	}
}

// 速览卡里的图悬停弹原图放大；离开即收。行里没有断点的长串不越出行框（裁切在正文列里）。
func TestClipPeekImageZoomAndLongRun(t *testing.T) {
	a, tt, notes := objFixture(t, 380)
	n := notes["multi"]
	a.cp.id, a.cp.viewID, a.cp.leaving = n.ID, n.ID, false
	pv := ui.NewTester(a.clipPeekView, cpW+2*cpPad, 620)
	pv.Frame()
	pv.Advance(time.Second)
	pv.Frame()
	pv.Move(cpPad+cpW/2, cpPad+60)
	pv.Frame()
	if !strings.HasPrefix(a.rowHov.id, cpHoverPrefix) || a.rowHov.rect.W == 0 {
		t.Fatalf("悬停大图应开始计时弹原图：%q", a.rowHov.id)
	}
	pv.Move(2, 610)
	pv.Frame()
	if strings.HasPrefix(a.rowHov.id, cpHoverPrefix) {
		t.Fatal("离开图片收起")
	}
	long := strings.Repeat("=", 120) + "\n2609 " + strings.Repeat("=", 80)
	a.store.Add(store.Note{Section: store.SectionClipboard, Text: long, SourceApp: "Cursor"})
	a.reload()
	tt.Frame()
	tt.Frame()
	r1, _ := tt.Find(strings.Repeat("=", 120) + "\n2609 " + strings.Repeat("=", 80))
	r2, _ := tt.Find("下午的评审改到 4 点，会议室换成 3F。\n剪贴板那块记得演示新列表。")
	if r1.W == 0 || r1.X+r1.W > r2.X+r2.W+0.5 {
		t.Fatalf("长串不越出行框：%v，普通行 %v", r1, r2)
	}
	if p := shotPath("object-long-run-light.png"); p != "" {
		tt.Advance(time.Second)
		tt.Frame()
		save(t, p, tt.Image())
	}
}

// 速览卡里的图放大时摆在卡片远离面板的一侧；那一侧放不下最小尺寸时退回贴光标。
func TestPeekBeside(t *testing.T) {
	wa := mygo.Rectangle{X: 0, Y: 25, Width: 1600, Height: 975}
	panel := mygo.Rectangle{X: 1260, Y: 100, Width: 340, Height: 700}
	card := mygo.Rectangle{X: 950, Y: 200, Width: 300, Height: 360}
	x, y, w, h, ok := peekBeside(card, panel, 400, wa, 800, 600)
	if !ok || x+w > float64(card.X) || w != 800 || h != 600 || y < 25 || y+h > 1000 {
		t.Fatalf("卡片在面板左侧：放大图在卡片左边、原尺寸：%v %v %v %v %v", x, y, w, h, ok)
	}
	if _, _, w, _, ok := peekBeside(card, panel, 400, wa, 3000, 1000); !ok || w > float64(card.X)-10+0.5 {
		t.Fatalf("超出可用宽度等比缩小：%v", w)
	}
	right := mygo.Rectangle{X: 360, Y: 200, Width: 300, Height: 360}
	if x, _, _, _, ok := peekBeside(right, mygo.Rectangle{X: 0, Y: 100, Width: 340, Height: 700}, 400, wa, 400, 300); !ok || x < float64(right.X+right.Width) {
		t.Fatalf("卡片在面板右侧：放大图在卡片右边：%v", x)
	}
	if _, _, _, _, ok := peekBeside(mygo.Rectangle{X: 100, Y: 200, Width: 300, Height: 360}, panel, 400, wa, 400, 300); ok {
		t.Fatal("外侧不足 240 宽：退回贴光标")
	}
}

// 速览卡放大多图：← / → 在同一条的几张之间换，卡上的大图跟着换；收下钮按住时有填满提示，按满弹出分组选择。
func TestPeekStepSyncsCardAndInboxHold(t *testing.T) {
	a, tt, notes := objFixture(t, 380)
	n := notes["multi"]
	files := n.MediaFiles()
	a.cp.id, a.cp.viewID = n.ID, n.ID
	a.rowHov.id = cpHoverPrefix + n.ID + ":big"
	a.peekOn, a.peekFiles, a.peekIdx = true, files, 0
	tt.Key(0, ui.KeyRight)
	tt.Frame()
	if a.peekIdx != 1 || a.cp.imgIdx != 1 {
		t.Fatalf("→ 换到第 2 张，卡上跟着换：peek=%d card=%d", a.peekIdx, a.cp.imgIdx)
	}
	a.peekOn, a.rowHov.id, a.cp.id = false, "", ""

	orig := lpAfter
	t.Cleanup(func() { lpAfter = orig })
	var fire func()
	lpAfter = func(_ time.Duration, f func()) { fire = f }
	a.store.AddSection("Bug")
	r, _ := tt.Find("常用回复") // 悬停这一行，操作条只给它构建
	tt.Move(r.X+r.W/2, r.Y+r.H/2)
	tt.Frame()
	tt.Advance(300 * time.Millisecond)
	tt.Frame()
	b, ok := tt.Find("收下（长按选择分类）")
	if !ok {
		t.Fatal("收下钮")
	}
	tt.Move(b.X+b.W/2, b.Y+b.H/2)
	tt.Frame()
	tt.Press(b.X+b.W/2, b.Y+b.H/2)
	tt.Frame()
	if fire == nil {
		t.Fatalf("按下应开始长按计时：%+v", a.lp)
	}
	tt.Advance(250 * time.Millisecond)
	tt.Frame()
	if p := shotPath("object-inbox-hold-light.png"); p != "" {
		save(t, p, tt.Image())
	}
	fire()
	tt.Frame()
	tt.Release(b.X+b.W/2, b.Y+b.H/2)
	tt.Frame()
	if a.clipPick != notes["kept"].ID || !tt.HasText("收到哪里") {
		t.Fatalf("按满弹出分组选择：%q", a.clipPick)
	}
	if p := shotPath("object-inbox-pick-light.png"); p != "" {
		tt.Advance(300 * time.Millisecond)
		tt.Frame()
		save(t, p, tt.Image())
	}
}
