package main

import (
	"encoding/base64"
	"fmt"
	"image/color"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"

	"github.com/toskr/native/internal/codehl"
	"github.com/toskr/native/internal/store"
)

// 骨架条按真实行长：中文一字记 1、其余 0.55，满一行折成整条；段间空行留缝；最多 maxN 条；大文本只看开头。
func TestObjBars(t *testing.T) {
	got := objBars("一二三四五\n\n一二三四五六七八九十一二三", 10, 8)
	want := []float32{0.5, -1, 1, 0.3}
	if len(got) != len(want) {
		t.Fatalf("got %v want %v", got, want)
	}
	for i := range want {
		if d := got[i] - want[i]; d > 0.001 || d < -0.001 {
			t.Fatalf("got %v want %v", got, want)
		}
	}
	if b := objBars("a", 10, 3); len(b) != 1 || b[0] != 0.16 {
		t.Fatalf("短行至少 0.16 宽：%v", b)
	}
	if b := objBars(strings.Repeat("字", 100), 10, 3); len(b) != 3 {
		t.Fatalf("最多 3 条：%v", b)
	}
	if b := objBars("\n\n一\n\n\n", 10, 5); len(b) != 1 {
		t.Fatalf("首尾空行不留缝：%v", b)
	}
	big := strings.Repeat("中文 abc\n", 400000)
	s := time.Now()
	objBars(big, 11, 7)
	if d := time.Since(s); d > 20*time.Millisecond {
		t.Fatalf("大文本只扫开头，用了 %v", d)
	}
	if runesUpTo(big, 701) != 701 || runesUpTo("一二", 10) != 2 {
		t.Fatal("runesUpTo 数到上限为止")
	}
}

func TestObjPhotoSize(t *testing.T) {
	if w, h := objPhotoSize(4000, 3000); w != 52 || h <= 30 || h >= 52 {
		t.Fatalf("横图：%v×%v", w, h)
	}
	if w, h := objPhotoSize(600, 20000); h != 52 || w < 28 {
		t.Fatalf("长截屏比例夹住，不画成细条：%v×%v", w, h)
	}
	if w, h := objPhotoSizeBox(400, 300, 26); w != 26 || h <= 15 || h >= 26 {
		t.Fatalf("小图等比缩：%v×%v", w, h)
	}
}

// 短句画成纸条：没标题、不带图、单行不超过 22 字的文字。
func TestIsSlip(t *testing.T) {
	for _, x := range []struct {
		n    store.Note
		want bool
	}{
		{store.Note{Text: "明早九点站会"}, true},
		{store.Note{Text: " " + strings.Repeat("字", 22) + "\n"}, true},
		{store.Note{Text: strings.Repeat("字", 23)}, false},
		{store.Note{Text: "两行\n文字"}, false},
		{store.Note{Text: "短", Title: "有标题"}, false},
		{store.Note{Text: "x := 1", Kind: "code"}, false},
		{store.Note{Text: "https://a.b", Kind: "link"}, false},
		{store.Note{Text: "带图", Attachments: []string{"a.png"}}, false},
		{store.Note{Text: "  "}, false},
	} {
		if got := isSlip(x.n); got != x.want {
			t.Fatalf("isSlip(%q) = %v", x.n.Text, got)
		}
	}
}

// 代码窗的色条：跳过空行、保留缩进（制表符 4 格）、按语法类别分段、超出列数截掉、最多 maxLines 行。
func TestObjCodeLines(t *testing.T) {
	got := objCodeLines("func f() {\n\n\treturn \"x\"\n}\n// c\n", "go", 3, 20)
	if len(got) != 3 {
		t.Fatalf("3 行：%v", got)
	}
	if l := got[0]; l[0].gap || l[0].kind != codehl.Keyword || l[0].w != 4 || !l[1].gap {
		t.Fatalf("首行以关键字 func 开头：%v", l)
	}
	l := got[1]
	if !l[0].gap || l[0].w != 4 || l[1].kind != codehl.Keyword || l[len(l)-1].kind != codehl.String {
		t.Fatalf("第二行缩进 4 格 + return + 字符串：%v", l)
	}
	w := float32(0)
	for _, sg := range objCodeLines(strings.Repeat("a", 80), "go", 2, 20)[0] {
		w += sg.w
	}
	if w != 20 {
		t.Fatalf("超出列数截掉：%v", w)
	}
	if len(objCodeLines("\n \n", "go", 3, 20)) != 0 {
		t.Fatal("全是空行不出条")
	}
}

// objFixture：剪贴页用物件模板，放齐各类剪贴：文字、带标题、长文、代码、链接（有 / 无站点图标）、图片、多图、图文、模糊、置顶、已收下。
func objFixture(t *testing.T, w int) (*app, *ui.Tester, map[string]store.Note) {
	t.Helper()
	oldPNG, oldAsync := appIconPNG, appIconAsync
	appIconPNG = func(b string) []byte {
		cols := map[string]color.RGBA{"com.apple.Safari": {30, 140, 240, 255}, "com.tencent.xinWeChat": {40, 190, 80, 255}, "com.microsoft.VSCode": {20, 110, 200, 255}, "com.apple.Notes": {250, 200, 40, 255}}
		col, ok := cols[b]
		if !ok {
			col = color.RGBA{140, 140, 150, 255}
		}
		return colorPNG(t, 64, 64, col)
	}
	appIconAsync = func(f func()) { f() }
	t.Cleanup(func() { appIconPNG, appIconAsync = oldPNG, oldAsync })
	a, tt := testApp(t)
	tt.SetSize(w, 760)
	icon := "data:image/png;base64," + base64.StdEncoding.EncodeToString(colorPNG(t, 32, 32, color.RGBA{24, 24, 28, 255}))
	img1, _ := a.store.SaveImage(colorPNG(t, 400, 300, color.RGBA{230, 140, 90, 255}))
	img2, _ := a.store.SaveImage(colorPNG(t, 300, 400, color.RGBA{90, 150, 220, 255}))
	img3, _ := a.store.SaveImage(colorPNG(t, 400, 225, color.RGBA{160, 120, 220, 255}))
	notes := map[string]store.Note{}
	// 先加的在下面
	for _, x := range []struct {
		key string
		n   store.Note
	}{
		{"saved", store.Note{Text: "收进来的一段说明：发布前在正式身份包上再走一遍更新链路。", SourceApp: "备忘录", BundleID: "com.apple.Notes"}},
		{"blur", store.Note{Title: "客户报价", Text: "基础版 39,800 / 年，专业版 89,000 / 年", SourceApp: "飞书"}},
		{"mixed", store.Note{Text: "按钮圆角改成 8，见截图标注。", SourceApp: "飞书", Attachments: []string{img2}}},
		{"multi", store.Note{Kind: "image", Text: "图片 400×300", ImageFile: img1, ImageW: 400, ImageH: 300, Attachments: []string{img2, img3}, SourceApp: "照片"}},
		{"code", store.Note{Kind: "code", CodeLang: "go", Text: "func clipTimeBand(ts, now time.Time) string {\n\td := now.Sub(ts)\n\treturn tr(\"刚刚\")\n}", SourceApp: "VS Code", BundleID: "com.microsoft.VSCode"}},
		{"long", store.Note{Title: "交互动效规范 v2", Text: strings.Repeat("时长：微交互 120–180ms；位移与布局 300–450ms。\n\n", 12), SourceApp: "飞书"}},
		{"bare", store.Note{Kind: "link", Text: "https://example.org/docs/clip", URL: "https://example.org/docs/clip", SourceApp: "Safari", BundleID: "com.apple.Safari"}},
		{"image", store.Note{Kind: "image", Text: "图片 400×300", ImageFile: img1, ImageW: 400, ImageH: 300, SourceApp: "截图"}},
		{"link", store.Note{Kind: "link", Text: "https://github.com/egoist/mygo", URL: "https://github.com/egoist/mygo", LinkTitle: "egoist/mygo：用 Go 写原生 macOS 界面", LinkIcon: icon, SourceApp: "Safari", BundleID: "com.apple.Safari"}},
		{"slip", store.Note{Text: "明早九点站会", SourceApp: "微信", BundleID: "com.tencent.xinWeChat"}},
		{"text", store.Note{Text: "下午的评审改到 4 点，会议室换成 3F。\n剪贴板那块记得演示新列表。", SourceApp: "微信", BundleID: "com.tencent.xinWeChat", Tags: []string{"会议"}}},
		{"kept", store.Note{Title: "常用回复", Text: "已收到，今天下班前给你答复。", SourceApp: "备忘录", BundleID: "com.apple.Notes"}},
	} {
		x.n.Section = store.SectionClipboard
		n, _, err := a.store.Add(x.n)
		if err != nil {
			t.Fatal(err)
		}
		notes[x.key] = n
	}
	_ = a.store.SetKept(notes["kept"].ID, true)
	_ = a.store.SetBlur(notes["blur"].ID, true)
	a.moveClipsTo([]store.Note{notes["saved"]}, store.SectionInbox)
	for k, n := range notes {
		notes[k], _ = a.store.Note(n.ID)
	}
	a.switchPage(pageClip)
	a.reload()
	tt.Frame()
	tt.Frame()
	return a, tt, notes
}

func codehlLabel(lang string) string { return tr(codehl.Label(lang)) }

func shotPath(name string) string {
	if dir := os.Getenv("TOSKR_SHOT_DIR"); dir != "" {
		return filepath.Join(dir, name)
	}
	return ""
}

// 物件行：各类剪贴都画出原文两行 + 元数据；链接写标题与域名路径、图片写尺寸、模糊的不露内容；行高 76。
func TestObjectRowsRender(t *testing.T) {
	a, tt, _ := objFixture(t, 380)
	if a.clipLayout() != clipObject || a.clipCardH(clipObject) != objRowH {
		t.Fatal("物件模板")
	}
	for _, s := range []string{
		"下午的评审改到 4 点，会议室换成 3F。\n剪贴板那块记得演示新列表。", "egoist/mygo：用 Go 写原生 macOS 界面", "github.com/egoist/mygo",
		"example.org/docs/clip", "常用回复", "已收到，今天下班前给你答复。", "交互动效规范 v2", "400 × 300", "图片 ×3", "已模糊的内容", "#会议", "收件箱",
	} {
		if !tt.HasText(s) {
			t.Fatalf("缺少 %q：%v", s, tt.Texts())
		}
	}
	if tt.HasText("基础版 39,800 / 年，专业版 89,000 / 年") {
		t.Fatal("模糊的不显示内容")
	}
	if p := shotPath(""); p != "" {
		for _, w := range []int{380, 480} {
			for _, dark := range []bool{false, true} {
				tt.SetSize(w, 980) // 截图拉高：把所有类型的行都拍进去
				tt.SetDark(dark)
				a.invalidateAll()
				tt.Frame()
				tt.Advance(time.Second)
				tt.Frame()
				save(t, shotPath(fmt.Sprintf("object-rows-%d-%s.png", w, map[bool]string{false: "light", true: "dark"}[dark])), tt.Image())
			}
		}
	}
}

// 悬停：整行变白纸；元数据行换成操作行（只有发送 / 置顶 / 复制 / 收下 / 提醒 / 删除），置顶就地生效；不悬停时操作钮点不到。
// 物件不接点击：点它等于点这一行（选中），不开详情窗。
func TestObjectRowHoverActions(t *testing.T) {
	a, tt, notes := objFixture(t, 380)
	r, ok := tt.Find("下午的评审改到 4 点，会议室换成 3F。\n剪贴板那块记得演示新列表。")
	if !ok {
		t.Fatal(tt.Texts())
	}
	_ = tt.Click("置顶（固定不清理）")
	for key, n := range notes {
		if n, _ := a.store.Note(n.ID); n.Kept != (key == "kept") {
			t.Fatalf("不悬停时操作行不接点击：%s", key)
		}
	}
	tt.Move(r.X+r.W/2, r.Y+r.H/2)
	tt.Frame()
	tt.Advance(300 * time.Millisecond)
	tt.Frame()
	if p := shotPath("object-row-hover-light.png"); p != "" {
		save(t, p, tt.Image())
		tt.SetDark(true)
		a.invalidateAll()
		tt.Frame()
		tt.Advance(300 * time.Millisecond)
		tt.Frame()
		save(t, shotPath("object-row-hover-dark.png"), tt.Image())
		tt.SetDark(false)
		tt.Frame()
	}
	for _, label := range []string{"模糊内容", "编辑", "恢复化名"} { // 这几样在侧边速览里
		if tt.Click(label) == nil {
			t.Fatalf("操作行不该有「%s」", label)
		}
	}
	if n, _ := a.store.Note(notes["text"].ID); n.Blur || a.detail.id != "" {
		t.Fatal("操作行里没有模糊 / 编辑")
	}
	b, ok := tt.Find("置顶（固定不清理）")
	if !ok || b.Y < r.Y || b.Y > r.Y+60 {
		t.Fatalf("悬停行的操作行应出现：%v %v", b, ok)
	}
	tt.ClickAt(b.X+b.W/2, b.Y+b.H/2)
	tt.Frame()
	if n, _ := a.store.Note(notes["text"].ID); !n.Kept {
		t.Fatal("点置顶应生效")
	}
	tt.Advance(time.Second) // 置顶后这一行挪到了「置顶」段：等挪动播完再找
	tt.Frame()
	r, _ = tt.Find("下午的评审改到 4 点，会议室换成 3F。\n剪贴板那块记得演示新列表。")
	a.selected = -1
	tt.ClickAt(380-14-4, r.Y+r.H/2) // 物件露在行里的部分（面板宽 380，列表右留白 14）
	tt.Frame()
	if a.selected != a.noteIdx[notes["text"].ID] || a.detail.id != "" {
		t.Fatalf("点物件 = 点这一行：selected=%d detail=%q", a.selected, a.detail.id)
	}
}

// 停留 0.4 秒弹侧边速览；开着时换行 90ms 后切换；指针没动（列表滚到指针下）不弹；按下这一行收起；滚动收起；收起后 1 秒内再停留立即弹出。
func TestClipPeekDwellSwitchClose(t *testing.T) {
	skipUnderRace(t)
	a, tt, notes := objFixture(t, 380)
	for i := range 14 { // 让列表能滚动
		a.store.Add(store.Note{Section: store.SectionClipboard, Text: fmt.Sprintf("填充 %d", i), SourceApp: "Safari", CreatedAt: time.Now().Add(-48*time.Hour - time.Duration(i)*time.Minute)})
	}
	a.reload()
	tt.Frame()
	find := func(s string) ui.Rect {
		r, ok := tt.Find(s)
		if !ok {
			t.Fatalf("找不到 %q", s)
		}
		return r
	}
	link := find("egoist/mygo：用 Go 写原生 macOS 界面")
	tt.Move(link.X+20, link.Y+link.H/2)
	tt.Frame()
	if a.cp.id != "" || a.cp.arm != notes["link"].ID || a.cp.armWait != gpDelay {
		t.Fatalf("刚悬停只计时：id=%q arm=%q wait=%v", a.cp.id, a.cp.arm, a.cp.armWait)
	}
	tt.Advance(gpDelay + 10*time.Millisecond)
	tt.Frame()
	if a.cp.id != notes["link"].ID {
		t.Fatal("停留 0.4 秒应弹出")
	}
	tt.Advance(700 * time.Millisecond)
	tt.Frame()
	if p := shotPath("object-row-peeking-light.png"); p != "" {
		save(t, p, tt.Image())
		tt.SetDark(true)
		a.invalidateAll()
		tt.Frame()
		tt.Advance(300 * time.Millisecond)
		tt.Frame()
		save(t, shotPath("object-row-peeking-dark.png"), tt.Image())
		tt.SetDark(false)
		tt.Frame()
	}
	img := find("400 × 300")
	tt.Move(img.X+20, img.Y)
	tt.Frame()
	if a.cp.id != notes["link"].ID || a.cp.armWait != cpSwitch {
		t.Fatalf("开着时换行先等 90ms：id=%q wait=%v", a.cp.id, a.cp.armWait)
	}
	tt.Advance(cpSwitch + 10*time.Millisecond)
	tt.Frame()
	if a.cp.id != notes["image"].ID {
		t.Fatalf("应切到图片：%q", a.cp.id)
	}
	tt.Press(img.X+20, img.Y)
	tt.Frame()
	tt.Release(img.X+20, img.Y)
	tt.Frame()
	if a.cp.id != "" {
		t.Fatal("按下这一行应收起")
	}
	if time.Since(a.cp.closedAt) > cpWarm {
		t.Fatal("记下收起时刻")
	}
	text := find("下午的评审改到 4 点，会议室换成 3F。\n剪贴板那块记得演示新列表。")
	tt.Move(text.X+30, text.Y+4)
	tt.Frame()
	if a.cp.armWait != 0 || a.cp.id != notes["text"].ID {
		t.Fatalf("收起后 1 秒内再停留立即弹出：wait=%v id=%q", a.cp.armWait, a.cp.id)
	}
	tt.Scroll(text.X+30, text.Y+4, 0, 160)
	tt.Frame()
	tt.Frame()
	if a.cp.id != "" {
		t.Fatalf("列表滚动应收起（scroll=%v）", a.clipScroll.Y)
	}
	a.cp.closedAt = time.Time{}
	tt.Advance(2 * time.Second)
	tt.Frame()
	tt.Advance(time.Second)
	tt.Frame()
	if a.cp.id != "" || a.cp.arm != "" {
		t.Fatalf("指针没动（行被滚到指针下）不弹：id=%q arm=%q", a.cp.id, a.cp.arm)
	}
	a.switchPage(pageNotes)
	if a.cp.id != "" || a.cp.arm != "" {
		t.Fatal("换页收起")
	}
}

// 速览：各类剪贴的标题、来源齐全，模糊的不露内容；功能只有展开编辑 / 模糊 / 换张等要看着内容做的，行上已有的不重复。
func TestClipPeekView(t *testing.T) {
	a, _, notes := objFixture(t, 380)
	open := func(key string) *ui.Tester {
		n := notes[key]
		a.cp.id, a.cp.viewID, a.cp.leaving = n.ID, n.ID, false
		pv := ui.NewTester(a.clipPeekView, cpW+2*cpPad, 620)
		pv.Frame()
		pv.Advance(time.Second)
		pv.Frame()
		return pv
	}
	for _, sc := range []struct {
		key  string
		want []string
	}{
		{"text", []string{"下午的评审改到 4 点，会议室换成 3F。\n剪贴板那块记得演示新列表。", "微信", "刚刚 · 2 行", "#会议", "展开编辑"}},
		{"link", []string{"egoist/mygo：用 Go 写原生 macOS 界面", "https://github.com/egoist/mygo", "Safari · 刚刚"}},
		{"code", []string{"VS Code", "刚刚 · " + codehlLabel("go") + " · 4 行"}},
		{"multi", []string{"1 / 3", "图片 ×3", "展开查看"}},
		{"mixed", []string{"按钮圆角改成 8，见截图标注。", "飞书"}},
		{"long", []string{"交互动效规范 v2", "展开编辑"}},
		{"blur", []string{"已模糊", "客户报价"}},
		{"saved", []string{"收件箱"}},
	} {
		pv := open(sc.key)
		for _, s := range sc.want {
			if !pv.HasText(s) {
				t.Fatalf("%s 速览缺少 %q：%v", sc.key, s, pv.Texts())
			}
		}
		if p := shotPath(""); p != "" {
			for _, dark := range []bool{false, true} {
				pv.SetDark(dark)
				a.invalidateAll()
				pv.Frame()
				pv.Advance(time.Second)
				pv.Frame()
				save(t, shotPath("clip-peek-"+sc.key+"-"+map[bool]string{false: "light", true: "dark"}[dark]+".png"), pv.Image())
			}
		}
	}
	if pv := open("blur"); pv.HasText("基础版 39,800 / 年，专业版 89,000 / 年") {
		t.Fatal("模糊的不显示内容")
	}
	for _, key := range []string{"text", "link", "multi", "blur"} { // 行上已有的功能这里不重复
		pv := open(key)
		for _, label := range []string{"发送", "删除", "置顶（固定不清理）", "复制原文（不脱敏）"} {
			if pv.Click(label) == nil {
				t.Fatalf("%s 速览不该有「%s」", key, label)
			}
		}
	}
	pv := open("multi")
	if err := pv.Click(fmt.Sprintf(tr("第 %d 张"), 3)); err != nil {
		t.Fatal(err)
	}
	pv.Frame()
	if a.cp.imgIdx != 2 || !pv.HasText("3 / 3") || a.cp.id == "" {
		t.Fatalf("点缩略换张、速览不收：%d %q", a.cp.imgIdx, a.cp.id)
	}
	if p := shotPath("clip-peek-multi-switched-light.png"); p != "" {
		pv.Advance(time.Second)
		pv.Frame()
		save(t, p, pv.Image())
	}
	pv = open("blur")
	if err := pv.Click("取消模糊"); err != nil {
		t.Fatal(err)
	}
	if n, _ := a.store.Note(notes["blur"].ID); n.Blur || a.cp.id != n.ID {
		t.Fatal("速览里取消模糊就地生效、速览不收")
	}
	pv = open("link")
	if !pv.HasText("展开编辑") {
		t.Fatalf("链接速览有展开编辑：%v", pv.Texts())
	}
	pv = open("image")
	if !pv.HasText("展开查看") {
		t.Fatalf("图片速览是展开查看：%v", pv.Texts())
	}
	pv = open("long") // 长文：内容区限高，卡片不超过窗口；在上面滚轮能滚到后面的内容
	foot, ok := pv.Find("展开编辑")
	if !ok || foot.Y > cpTextMaxH+140 {
		t.Fatalf("长文限高后功能行仍在卡片里：%v %v", foot, ok)
	}
	if a.cp.scroll.MaxY <= 0 || a.cp.scroll.Y != 0 {
		t.Fatalf("长文未滚动时下方还有内容（画底部渐隐）：%+v", a.cp.scroll.MaxY)
	}
	pv.Advance(300 * time.Millisecond)
	pv.Frame()
	if p := shotPath("clip-peek-long-fade-light.png"); p != "" {
		save(t, p, pv.Image())
	}
	before := pv.Image()
	pv.Scroll(150, 150, 0, 200)
	pv.Frame()
	pv.Advance(500 * time.Millisecond)
	pv.Frame()
	after := pv.Image()
	if string(before.Pix) == string(after.Pix) {
		t.Fatal("长文在速览里应能滚动")
	}
	if p := shotPath("clip-peek-long-scrolled-light.png"); p != "" {
		save(t, p, after)
	}
	if cpClip(strings.Repeat("字", 10000)) == strings.Repeat("字", 10000) || cpClip("短") != "短" {
		t.Fatal("超长正文截断补省略号")
	}
	oldOpen, opened := openDetailFn, ""
	openDetailFn = func(_ *app, n store.Note) { opened = n.ID } // 真开详情窗要建原生窗口，无头测试里会卡住
	t.Cleanup(func() { openDetailFn = oldOpen })
	pv = open("text")
	if err := pv.Click("展开编辑"); err != nil {
		t.Fatal(err)
	}
	if a.cp.id != "" || opened != notes["text"].ID {
		t.Fatalf("展开编辑：收起速览、详情窗打开这一条：cp=%q opened=%q", a.cp.id, opened)
	}
}

// 紧凑密度的剪贴行：停留弹侧边速览（所有类型），不再弹光标旁的原图窥视。
func TestCompactClipRowSidePeek(t *testing.T) {
	a, tt, notes := objFixture(t, 380)
	st := a.store.Settings()
	st.CardDensity = "compact"
	_ = a.store.SetSettings(st)
	tt.Frame()
	tt.Advance(time.Second) // 换密度后的入场横移播完再找行
	tt.Frame()
	if a.clipLayout() != clipCompact {
		t.Fatal("紧凑密度")
	}
	r, ok := tt.Find("图片 ×3") // 紧凑行写类型标题（「图片」会先找到分段头的视图切换）
	if !ok {
		t.Fatal(tt.Texts())
	}
	tt.Move(r.X+r.W/2, r.Y+r.H/2)
	tt.Frame()
	tt.Advance(gpDelay + 10*time.Millisecond)
	tt.Frame()
	if a.cp.id == "" || a.peekOn {
		t.Fatalf("紧凑行应弹侧边速览、不弹原图窥视：cp=%q peek=%v", a.cp.id, a.peekOn)
	}
	if a.cp.id != notes["multi"].ID {
		t.Fatalf("速览的是悬停的那一行：%q", a.cp.id)
	}
}

// 飞行姿态：先抽出放大（比静止大），再一路缩小到终点；起点、终点位移准确。
func TestObjFlyPose(t *testing.T) {
	x, y, sc, rot := objFlyPose(0, -300, -200)
	if x != 0 || y != 0 || sc != objScale || rot != objTiltDeg {
		t.Fatalf("起点：%v %v %v %v", x, y, sc, rot)
	}
	_, y, sc, rot = objFlyPose(objFlyPeak, -300, -200)
	if sc != objFlyBig || rot != 0 || y >= -200*0.35 {
		t.Fatalf("抽出后最大、摆正、抬高：%v %v %v", y, sc, rot)
	}
	x, y, sc, _ = objFlyPose(1, -300, -200)
	if x != -300 || y != -200 || sc > objFlyEnd+0.001 {
		t.Fatalf("终点：%v %v %v", x, y, sc)
	}
	if _, _, a, _ := objFlyPose(0.6, -300, -200); a >= objFlyBig || a <= objFlyEnd {
		t.Fatalf("后段一路缩小：%v", a)
	}
}

// 发送成功：这一行的物件飞向目标栏的目标图标，飞完清掉；发送失败不飞；紧凑流水行不飞。
func TestObjectFlyToTarget(t *testing.T) {
	a, tt, notes := objFixture(t, 380)
	id := notes["link"].ID
	a.beginBand([]string{id}) // 点下发送就起飞（不等回执）
	if len(a.flights) != 1 {
		t.Fatalf("发送开始即起飞：%d", len(a.flights))
	}
	tt.Frame()
	tt.Frame()
	tt.Advance(objFlyDur / 3)
	tt.Frame()
	a.settleBand(true, false, false, nil) // 半路失败：折返
	if f := a.flightFor(id); f == nil || !f.back {
		t.Fatal("发送失败时还在路上的物件折返")
	}
	tt.Advance(time.Second)
	tt.Frame()
	tt.Frame()
	if len(a.flights) != 0 {
		t.Fatalf("折返回口袋后结束：%d", len(a.flights))
	}
	a.beginBand([]string{id})
	tt.Frame()
	tt.Frame()
	a.settleBand(false, true, true, nil)
	f := a.flightFor(id)
	if f == nil || f.from.W == 0 || a.targetIconAt.W == 0 {
		t.Fatalf("量到起点与终点：%+v 终点 %+v", f, a.targetIconAt)
	}
	if f.from.Y < a.targetIconAt.Y || f.from.X < a.targetIconAt.X {
		t.Fatalf("起点在行右侧、终点在目标栏：%+v → %+v", f.from, a.targetIconAt)
	}
	for i, at := range []time.Duration{objFlyDur * 3 / 10, objFlyDur * 2 / 10} { // 抽出放大中、飞行途中各拍一张
		tt.Advance(at)
		tt.Frame()
		if p := shotPath(fmt.Sprintf("object-fly-%d-light.png", i+1)); p != "" {
			save(t, p, tt.Image())
		}
	}
	if a.flightFor(id) == nil {
		t.Fatal("飞到一半还在")
	}
	tt.Advance(objFlyDur)
	tt.Frame()
	tt.Frame()
	if len(a.flights) != 0 || a.flyHit.IsZero() {
		t.Fatalf("飞完清掉并记下到达：%d", len(a.flights))
	}
	st := a.store.Settings()
	st.CardDensity = "compact"
	_ = a.store.SetSettings(st)
	a.beginBand([]string{id})
	a.settleBand(false, true, true, nil)
	if len(a.flights) != 0 {
		t.Fatal("紧凑流水行没有物件，不飞")
	}
}

// 键盘选中的行也弹速览：停 0.4 秒弹出，↓ 换行跟着换；收起后同一行不重复弹；改用鼠标点选后不再按键盘留着。
func TestClipPeekFollowsKeyboard(t *testing.T) {
	a, tt, _ := objFixture(t, 380)
	a.focusAt(1)
	tt.Frame()
	first := a.notes[a.selected].ID
	if a.cp.id != "" || a.cp.kbArm != first {
		t.Fatalf("刚选中只计时：id=%q arm=%q", a.cp.id, a.cp.kbArm)
	}
	tt.Advance(gpDelay + 10*time.Millisecond)
	tt.Frame()
	if a.cp.id != first || !a.cp.kb || !a.cpKbHold() {
		t.Fatalf("选中停留 0.4 秒应弹出并留着：id=%q kb=%v", a.cp.id, a.cp.kb)
	}
	a.focusAt(2)
	tt.Frame()
	tt.Advance(cpSwitch + 10*time.Millisecond)
	tt.Frame()
	second := a.notes[a.selected].ID
	if second == first || a.cp.id != second || !a.cp.kb {
		t.Fatalf("换行应跟着换：id=%q want %q", a.cp.id, second)
	}
	a.closeClipPeek("测试", false)
	tt.Advance(time.Second)
	tt.Frame()
	tt.Frame()
	if a.cp.id != "" {
		t.Fatal("收起后同一行不重复弹")
	}
	a.focusAt(1)
	tt.Frame()
	tt.Advance(gpDelay + 10*time.Millisecond)
	tt.Frame()
	if a.cp.id != first {
		t.Fatal("再选别的行照常弹")
	}
	a.kbFocus = false // 鼠标点选
	if a.cpKbHold() {
		t.Fatal("改用鼠标后不按键盘留着")
	}
}

// 笔记页展开分组里的行也弹侧边速览：停留 0.4 秒弹出，滚动 / 换页收起；分组速览开着时不弹。
func TestNotePeekHover(t *testing.T) {
	a, tt := testApp(t)
	tt.SetSize(380, 760)
	sec := a.store.AddSection("提示词")
	for i := range 14 {
		a.store.Add(store.Note{Section: sec, Text: fmt.Sprintf("第 %d 条提示词", i), SourceApp: "Arc"})
	}
	a.switchPage(pageNotes)
	a.foldAllSections(false)
	tt.Frame()
	tt.Frame()
	r, ok := tt.Find("第 12 条提示词")
	if !ok || r.W == 0 || r.Y > 700 {
		t.Fatal(tt.Texts())
	}
	tt.Move(r.X+r.W/2, r.Y+r.H/2)
	tt.Frame()
	tt.Advance(gpDelay + 10*time.Millisecond)
	tt.Frame()
	id := a.cp.id
	if n, _ := a.store.Note(id); id == "" || n.Text != "第 12 条提示词" || a.cp.page != pageNotes {
		t.Fatalf("停留 0.4 秒应弹速览：id=%q page=%d", id, a.cp.page)
	}
	a.noteScroll.Y += 40
	tt.Frame()
	if a.cp.id != "" {
		t.Fatal("列表滚动应收起")
	}
	a.noteScroll.Y = 0
	tt.Advance(2 * time.Second)
	tt.Frame()
	tt.Move(r.X+r.W/2+3, r.Y+r.H/2)
	tt.Frame()
	tt.Advance(gpDelay + 10*time.Millisecond)
	tt.Frame()
	if a.cp.id == "" {
		t.Fatal("再停留应弹出")
	}
	a.switchPage(pageClip)
	if a.cp.id != "" {
		t.Fatal("换页应收起")
	}
}

// 发过的行底缘挂着发送状态带（物件行是无文字的细带）时，悬停照常出操作条——此前带在就隐藏，而悬停又给带续停留，指针不离开就永远看不到按钮。
func TestObjectRowActsWithDeliveryBand(t *testing.T) {
	a, tt, notes := objFixture(t, 380)
	id := notes["text"].ID
	r, ok := tt.Find("下午的评审改到 4 点，会议室换成 3F。\n剪贴板那块记得演示新列表。")
	if !ok {
		t.Fatal(tt.Texts())
	}
	a.beginBand([]string{id})
	a.settleBand(false, true, false, nil)
	tt.Move(r.X+r.W/2, r.Y+r.H/2)
	tt.Frame()
	tt.Advance(300 * time.Millisecond)
	tt.Frame()
	if a.bandFor(id) == nil {
		t.Fatal("状态带应还在")
	}
	if p := shotPath("object-row-band-hover-light.png"); p != "" {
		save(t, p, tt.Image())
	}
	b, ok := tt.Find("置顶（固定不清理）")
	if !ok || b.Y < r.Y || b.Y > r.Y+60 {
		t.Fatalf("悬停行的操作条应出现：%v %v", b, ok)
	}
	if err := tt.Click("置顶（固定不清理）"); err != nil {
		t.Fatal(err)
	}
	if n, _ := a.store.Note(id); !n.Kept {
		t.Fatal("状态带期间操作条可点")
	}
}

// 操作条只给悬停 / 焦点行和最近一次显示过的行构建（每行七八颗钮，全构建时占剪贴页一帧约两成）。
func TestObjectActsBuiltOnlyForShownRow(t *testing.T) {
	a, tt, notes := objFixture(t, 380)
	count := func() (n int) {
		for _, s := range tt.Texts() {
			if s == "收下（长按选择分类）" {
				n++
			}
		}
		return
	}
	a.selected = -1
	a.actsHold = ""
	tt.Frame()
	if n := count(); n != 0 {
		t.Fatalf("没有悬停 / 焦点行时不该构建操作条：%d 条", n)
	}
	for _, key := range []string{"slip", "text"} {
		r, ok := tt.Find(notes[key].Text)
		if !ok {
			r, ok = tt.Find(strings.SplitN(notes[key].Text, "\n", 2)[0])
		}
		if !ok {
			t.Fatalf("找不到 %s：%v", key, tt.Texts())
		}
		tt.Move(r.X+r.W/2, r.Y+r.H/2)
		tt.Frame()
		if n := count(); n != 1 {
			t.Fatalf("悬停 %s 应只有它一行构建操作条：%d 条", key, n)
		}
		if a.actsHold != notes[key].ID {
			t.Fatalf("最近显示过的行应记成 %s：%q", key, a.actsHold)
		}
	}
	tt.Move(2, 2) // 移出列表：最近一行照常构建（菜单选择下一帧才送达），只是不接输入
	tt.Frame()
	if n := count(); n != 1 {
		t.Fatalf("移走后最近一行仍应构建：%d 条", n)
	}
}
