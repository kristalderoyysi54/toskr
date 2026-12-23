package main

import (
	"fmt"
	"image"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"

	"github.com/toskr/native/internal/macos"
	"github.com/toskr/native/internal/shot"
	"github.com/toskr/native/internal/store"
)

// enScreens：切到英文并返回逐屏检查——不露中文、文字都在窗口横向范围内；设 TOSKR_SHOT_DIR 时浅深各存一张目检。
func enScreens(t *testing.T) func(a *app, tt *ui.Tester, name string, w float32) {
	t.Helper()
	stubPermissions(t)
	setLanguage("en", nil)
	old := curScheme
	t.Cleanup(func() { setLanguage("zh", nil); curScheme = old })
	dir := os.Getenv("TOSKR_SHOT_DIR")
	return func(a *app, tt *ui.Tester, name string, w float32) {
		t.Helper()
		for range 3 {
			tt.Frame()
			tt.Advance(400 * time.Millisecond)
		}
		tt.Frame()
		texts := tt.Texts()
		checkEnglish(t, name, texts)
		for _, s := range texts {
			if r, ok := tt.Find(s); ok && r.W > 0 && (r.X < -0.5 || r.X+r.W > w+0.5) {
				t.Errorf("%s %q 超出窗口 %+v", name, s, r)
			}
		}
		if dir == "" {
			return
		}
		for _, dark := range []bool{false, true} {
			tt.SetDark(dark)
			a.invalidateAll()
			tt.Frame()
			tt.Advance(400 * time.Millisecond)
			tt.Frame()
			save(t, filepath.Join(dir, "en-"+name+map[bool]string{false: "", true: "-dark"}[dark]+".png"), tt.Image())
		}
		tt.SetDark(false)
		a.invalidateAll()
		tt.Frame()
	}
}

// 教程：导览、基础课每一步、两门进阶课每一步，最窄与默认面板宽、Modern 与 Platinum。
func TestEnglishTutorial(t *testing.T) {
	check := enScreens(t)
	base := curScheme
	for _, scheme := range []string{"", "platinum"} {
		for _, w := range []int{panelMinW, 380} {
			curScheme = cmpOr(scheme, base)
			open := func() (*app, *ui.Tester, func(string)) {
				a, tt := testApp(t)
				a.patchSettings(func(x *store.Settings) { x.ColorScheme = scheme })
				a.sys = &keySys{}
				tt.SetSize(w, 720)
				return a, tt, func(step string) { check(a, tt, fmt.Sprintf("%stour-%d-%s", scheme, w, step), float32(w)) }
			}
			a, tt, see := open()
			a.maybeOpenTour()
			see("welcome")
			a.leaveTour(true)
			see("basic-waiting")
			a.tapStarted = time.Now()
			a.tapReceiving.Store(true)
			see("basic-ready")
			mustClick(t, tt, tr("开始收一条内容"))
			see("basic-capture")
			n, _, _ := a.store.Add(store.Note{Section: store.SectionInbox, Text: store.SafeRehearsalText})
			a.afterCaptured(n.ID, false, true, 0)
			a.store.Delete(n.ID) // 示例正文是中文：已推进到下一步，卡片不再留着
			a.reload()
			see("basic-target")
			a.target = macos.FrontApp{PID: 42, BundleID: "com.apple.Safari", Name: "Safari"}
			see("basic-target-ready")
			a.transitionOnboarding(store.OnboardingEvent{Type: "pause"})
			see("basic-paused")
			a.transitionOnboarding(store.OnboardingEvent{Type: "skip"})

			for _, id := range []string{lessonMerge, lessonPrivacy} {
				a, _, see := open()
				a.target = macos.FrontApp{PID: 42, BundleID: "com.apple.Safari", Name: "Safari"}
				a.startAdvancedLesson(id)
				for step := range 4 {
					a.lesson.progress.step = step
					see(fmt.Sprintf("%s-%d", id, step))
				}
			}
		}
		a, tt := testApp(t) // 横栏
		a.patchSettings(func(x *store.Settings) { x.ColorScheme, x.SidebarEdge = scheme, "bottom" })
		tt.SetSize(1400, 320)
		a.maybeOpenTour()
		check(a, tt, scheme+"tour-bar-welcome", 1400)
		a.leaveTour(true)
		a.tapStarted = time.Now()
		a.tapReceiving.Store(true)
		tt.Frame()
		mustClick(t, tt, tr("开始收一条内容"))
		check(a, tt, scheme+"tour-bar-capture", 1400)
	}
}

// 最窄面板：教程卡标题行与底部键位提示都只占一行，中英文、Modern 与 Platinum 一样。
func TestTutorialNarrowOneLine(t *testing.T) {
	base := curScheme
	t.Cleanup(func() { setLanguage("zh", nil); curScheme = base })
	for _, lang := range []string{"zh", "en"} {
		for _, scheme := range []string{"", "platinum"} {
			setLanguage(lang, nil)
			curScheme = cmpOr(scheme, base)
			a, tt := testApp(t)
			a.patchSettings(func(x *store.Settings) { x.ColorScheme = scheme })
			tt.SetSize(panelMinW, 720)
			a.startRehearsal("start")
			tt.Frame()
			for s, h := range map[string]float32{tr("不会自动按回车"): 16, tr("稍后继续"): 20, tr("长按 ⌥ Option"): 14, tr("快捷键"): 14} {
				if r, ok := tt.Find(s); !ok || r.H > h || r.X+r.W > panelMinW {
					t.Errorf("%s %q：%q 应在一行内 %+v", lang, scheme, s, r)
				}
			}
			// 标题与今天页输入提示：给到的宽度放得下整句，不截断
			title, _ := tt.Find(tr("上手教程"))
			a.switchPage(pageTasks)
			a.taskSub = 0
			tt.Frame()
			tt.Frame()
			ui.NewTester(func(c *ui.Context) {
				if w, _ := c.MeasureText(0, ui.Span{Text: tr("上手教程"), Font: fontSans, Size: 13, Weight: 600}); w > title.W+0.5 {
					t.Errorf("%s %q：教程标题要 %.1f，只有 %.1f", lang, scheme, w, title.W)
				}
			}, 100, 100).Frame()
			for _, h12 := range []bool{false, true} {
				clock12.Store(h12)
				hint := a.todayQuickHint(time.Date(2026, 12, 10, 23, 10, 0, 0, time.Local)) // 最长的时刻：下午11:59
				var want, got float32
				v := ui.NewTester(func(c *ui.Context) {
					a.panelView(c)
					want, _ = c.MeasureText(0, ui.Span{Text: hint, Font: fontSans, Size: 13})
					got = a.taskIn.Bounds(c).W
				}, panelMinW, 720)
				v.Frame()
				v.Frame()
				if got == 0 || want > got {
					t.Errorf("%s %q：输入提示 %q 要 %.1f，只有 %.1f", lang, scheme, hint, want, got)
				}
			}
			clock12.Store(false)
		}
	}
}

// 截图遮罩、长图标注窗、钉图：工具条与各浮层的英文都在窗内。
func TestEnglishScreenshotTools(t *testing.T) {
	check := enScreens(t)
	ocr := func() *shotOCR {
		return &shotOCR{text: "Name\n1603 430874\nhttps://example.com", anchor: -1,
			lines: []macos.OCRLine{{Text: "Name", X: 20, Y: 20, W: 60, H: 24}, {Text: "1603 430874", X: 20, Y: 70, W: 160, H: 24}, {Text: "https://example.com", X: 20, Y: 120, W: 160, H: 24}}}
	}
	for _, p := range []struct {
		name           string
		x0, y0, x1, y1 float32
	}{{"center", 300, 200, 900, 400}, {"left", 40, 300, 340, 400}} {
		a, d, tt := wideShotTest(t, p.x0, p.y0, p.x1, p.y1)
		a.store.AddSection("Work")
		see := func(s string) { check(a, tt, "shot-"+p.name+"-"+s, 1200) }
		see("bar")
		for _, b := range []string{"直线", "马赛克", "长截屏", "图内翻译", "识别敏感文字并打码", "在编辑窗中打开 ⌥⏎", "完成"} { // 悬停提示：两头的按钮贴着工具条边
			b = strings.TrimSuffix(tr(b), " ⌥⏎") // 按钮名不含快捷键
			r, ok := tt.Find(b)
			if !ok {
				t.Fatalf("工具条缺 %q：%v", b, tt.Texts())
			}
			tt.Move(r.X+r.W/2, r.Y+r.H/2)
			see("tip-" + strings.ReplaceAll(b, " ", "-"))
			if d.ed.tip == "" {
				t.Errorf("悬停 %q 没出说明", b)
			}
			checkEnglish(t, "shot 提示", []string{d.ed.tip})
		}
		for _, tool := range []string{"矩形", "箭头", "马赛克", "序号", "批注", "文字", "聚光灯"} {
			mustClick(t, tt, tr(tool))
			see("tool-" + tr(tool))
		}
		mustClick(t, tt, tr("批注"))
		dragOn(tt, p.x0+20, p.y0+10, p.x0+220, p.y0+60)
		see("callout")
		tt.Type("Make this blue")
		tt.Key(ui.Cmd, ui.KeyEnter)
		a.shotFrameOpen = true
		see("frame")
		a.shotFrameOpen = false
		d.ed.sectionMenu = true
		see("sections")
		d.ed.sectionMenu = false
		d.ed.ocr = ocr()
		see("ocr")
	}
	for _, w := range []int{longEditFullW, longEditMinW} {
		a, le, _ := longTest(t, nil)
		tt := ui.NewTester(func(c *ui.Context) { a.longEditorView(c, le) }, w, 600)
		see := func(s string) { check(a, tt, fmt.Sprintf("long-%d-%s", w, s), float32(w)) }
		see("bar")
		mustClick(t, tt, tr("裁剪"))
		le.crop = &shot.Rect{X: 20, Y: 20, W: 200, H: 200}
		see("crop")
		le.cropping = false
		a.shotFrameOpen = true
		see("frame")
		a.shotFrameOpen = false
		le.d.ed.ocr = ocr()
		see("ocr")
	}
	a, _ := testApp(t)
	lc := &longCapture{}
	lc.stitched(a, shot.NewStitcher(make([]byte, 800*600*4), 800, 600))
	lc.setStalled(a, true)
	check(a, ui.NewTester(func(c *ui.Context) { a.longPreviewView(c, lc) }, 220, 400), "long-preview", 220)
}

// menuLabels：打开着的菜单全部文字，含各级子菜单（Tester.Menu 只给第一级）。
func menuLabels(tt *ui.Tester) []string {
	var out []string
	var walk func(m reflect.Value)
	walk = func(m reflect.Value) {
		if m.IsNil() {
			return
		}
		items := m.Elem().FieldByName("Items")
		for i := range items.Len() {
			it := items.Index(i).Elem()
			if s := it.FieldByName("Label").String(); s != "" {
				out = append(out, s)
			}
			walk(it.FieldByName("Submenu"))
		}
	}
	walk(reflect.ValueOf(tt).Elem().FieldByName("h").Elem().FieldByName("menu"))
	return out
}

// 菜单：各页逐格右键、逐个点开「更多」类按钮，含全部子菜单。
func TestEnglishMenus(t *testing.T) {
	skipInShort(t)
	check := enScreens(t)
	installFakeReminders(t)
	// 扫描会展开融合选窗菜单，使用固定窗口，避免把本机应用名当成未翻译的界面文案。
	a, tt, _, _ := fuseTestApp(t)
	now := time.Now()
	on := true
	a.patchSettings(func(x *store.Settings) {
		x.MessagesEnabled, x.SecretEnabled, x.SubscriptionsEnabled, x.ClipboardWatch = true, true, true, true
		x.AIEnabled, x.DueReminders, x.CalendarOn, x.RemindersOn = &on, true, true, true
	})
	sec := a.store.AddSection("Work")
	a.store.AddSection("Home")
	a.store.Add(store.Note{Section: store.SectionInbox, Text: "Contact ops@example.com", SourceApp: "Safari"})
	a.store.Add(store.Note{Section: sec, Title: "Plan", Text: "# Plan\n\n- one\n- two", SourceApp: "Notes"})
	a.store.Add(store.Note{Section: sec, Text: "func main() {\n\tprintln(1)\n}\n", CodeLang: "go", SourceApp: "Xcode"})
	a.store.Add(store.Note{Section: store.SectionClipboard, Text: "https://example.com/docs", Kind: "link", URL: "https://example.com/docs", SourceApp: "Safari"})
	a.store.Add(store.Note{Section: store.SectionClipboard, Text: "plain clip", SourceApp: "Mail"})
	a.store.AddTask(store.Task{Text: "Write notes", DueAt: now.Add(2 * time.Hour), Priority: "high"})
	a.store.AddTask(store.Task{Text: "Overdue one", DueAt: now.Add(-50 * time.Hour)})
	a.store.AddBill(store.Bill{Kind: "subscription", Name: "Netflix", Amount: 15, Currency: "US$", Cycle: "monthly", NextDueAt: now.AddDate(0, 0, 3), Status: "active"})
	a.store.IngestMessages([]store.Message{{MessageID: "m1", ConversationID: "c1", ConversationName: "Team", SenderName: "Ann", Text: "Can you review this?", MentionedSelf: true, OccurredAtMs: now.UnixMilli(), SourceApp: "Chat", SourceBundle: "com.example.im"}}, false)
	a.target = macos.FrontApp{PID: 42, BundleID: "com.apple.Safari", Name: "Safari"}
	a.reload()
	tt.SetSize(380, 900)

	menus := map[string]bool{}
	collect := func(name string) {
		t.Helper()
		if l := menuLabels(tt); len(l) > 0 {
			if key := strings.Join(l, "|"); !menus[key] {
				menus[key] = true
				checkEnglish(t, name+" 菜单", l)
				if os.Getenv("TOSKR_SHOT_DIR") != "" {
					t.Logf("%s\n  %s", name, strings.Join(l, "\n  "))
				}
			}
		}
		tt.CloseMenu()
	}
	buttons := []string{tr("全部顺延"), tr("列表视图"), tr("收集箱") + " " + tr("分组操作"), fmt.Sprintf(tr("「%s」更多操作"), "Netflix"), tr("更多消息操作")}
	opened := map[string]bool{}
	sweep := func(name string) {
		t.Helper()
		check(a, tt, "menu-"+name, 380)
		for y := float32(50); y < 880; y += 14 {
			for _, x := range []float32{60, 190, 320} {
				tt.RightClickAt(x, y)
				collect(name)
			}
		}
		for _, b := range buttons {
			for _, s := range tt.Texts() {
				if strings.HasPrefix(s, b) && tt.Click(s) == nil && tt.Menu() != nil {
					opened[b] = true
					collect(name + " " + s)
					break
				}
			}
		}
	}
	for name, page := range map[string]int{"clip": pageClip, "notes": pageNotes, "tasks": pageTasks} {
		a.switchPage(page)
		subs := 3
		if page == pageClip {
			subs = 1
		}
		for sub := range subs {
			if page == pageNotes {
				a.noteSub = sub
			} else {
				a.taskSub = sub
			}
			sweep(fmt.Sprintf("%s-%d", name, sub))
		}
	}
	if len(menus) < 12 || len(opened) != len(buttons) {
		t.Errorf("只扫到 %d 种菜单、点开 %v，夹具或坐标失效了", len(menus), opened)
	}

	a.switchPage(pageNotes)
	a.noteSub = subNotes
	a.menuOpen = true
	check(a, tt, "menu-list", 380)
	a.menuOpen = false

	img := image.NewRGBA(image.Rect(0, 0, 200, 100))
	p := &pinWin{img: img, bm: ui.NewBitmap(img), w: 100, h: 50, factor: 1, alpha: 100, frame: &fakePinFrame{}}
	tt = ui.NewTester(func(c *ui.Context) { a.pinView(c, p) }, 100, 50)
	tt.Frame()
	tt.RightClickAt(50, 25)
	if len(menuLabels(tt)) == 0 {
		t.Error("钉图右键没有菜单")
	}
	collect("pin")
	for _, s := range []string{"perm", "overdue", "paused", "stealth", "normal"} {
		checkEnglish(t, "托盘提示", []string{a.trayTip(s)})
	}
	for _, m := range clipPauseMinutes {
		checkEnglish(t, "托盘菜单", []string{pauseLabel(m)})
	}
}
