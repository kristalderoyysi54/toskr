package main

import (
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"

	"github.com/toskr/native/internal/macos"
	"github.com/toskr/native/internal/store"
)

var (
	cjkText  = regexp.MustCompile(`[\p{Han}：，。；、（）「」！？]`)
	diagLine = regexp.MustCompile(`^\d\d:\d\d:\d\d `)
)

// stubPermissions：系统权限查询每次约 10ms，结果还随本机授权变，测试里换成固定结果。
func stubPermissions(t *testing.T) {
	s, l := screenAllowed, listenAllowed
	screenAllowed, listenAllowed = func() bool { return false }, func() bool { return true }
	t.Cleanup(func() { screenAllowed, listenAllowed = s, l })
}

// checkEnglish：英文界面上不该出现汉字、全角标点，也不该露出没处理的单复数标记。
func checkEnglish(t *testing.T, name string, texts []string) {
	t.Helper()
	for _, s := range texts {
		// 自动备份文件夹名是磁盘上的真实路径，不随界面语言改名（改了就接不上已有备份）
		// 诊断日志行（时:分:秒 开头）按约定保持中文
		if cjkText.MatchString(s) && s != "简体中文" && !strings.HasSuffix(s, "自动备份") && !diagLine.MatchString(s) {
			t.Errorf("%s 露出中文：%q", name, s)
		}
		if pluralMark.MatchString(s) {
			t.Errorf("%s 单复数标记没处理（要用 trn）：%q", name, s)
		}
		if strings.HasPrefix(s, " ") && !strings.HasPrefix(s, " · ") && strings.TrimSpace(s) != "" {
			t.Errorf("%s 用了拼接句子的译文（带前导空格）：%q", name, s)
		}
	}
}

// TestEnglishPagesShowNoChinese：英文界面下逐页渲染（设置全部子页签含「高级」、主面板各页、详情窗），
// 库里只放英文内容，屏幕上出现任何汉字或全角标点都是漏译。设 TOSKR_SHOT_DIR 时顺便存图目检。
func TestEnglishPagesShowNoChinese(t *testing.T) {
	skipInShort(t)
	installFakeReminders(t)
	stubPermissions(t)
	setLanguage("en", nil)
	old := curScheme
	defer func() { setLanguage("zh", nil); curScheme = old }()
	dir := os.Getenv("TOSKR_SHOT_DIR")
	check := func(tt *ui.Tester, name string) {
		t.Helper()
		for range 3 {
			tt.Frame()
			tt.Advance(400 * time.Millisecond)
		}
		tt.Frame()
		checkEnglish(t, name, tt.Texts())
		if dir != "" {
			base := filepath.Join(dir, "en-"+strings.NewReplacer("/", "_", " ", "_").Replace(name))
			save(t, base+".png", tt.Image())
			tt.SetDark(true)
			tt.Frame()
			tt.Advance(400 * time.Millisecond) // 颜色有过渡
			tt.Frame()
			save(t, base+"-dark.png", tt.Image())
			tt.SetDark(false)
		}
	}
	for _, scheme := range []string{"", "platinum"} {
		curScheme = cmpOr(scheme, old)
		a, tt := testApp(t)
		now := time.Now()
		a.patchSettings(func(x *store.Settings) {
			x.ColorScheme = scheme
			x.MessagesEnabled, x.SecretEnabled, x.SubscriptionsEnabled, x.ClipboardWatch = true, true, true, true
			on := true
			x.AIEnabled, x.DueReminders, x.CalendarOn, x.RemindersOn = &on, true, true, true
		})
		sec := a.store.AddSection("Work")
		a.store.Add(store.Note{Section: store.SectionInbox, Text: "Contact ops@example.com about the build", SourceApp: "Safari"})
		n, _, _ := a.store.Add(store.Note{Section: sec, Title: "Plan", Text: "# Plan\n\n- one\n- two\n\nSome **bold** text.", SourceApp: "Notes"})
		a.store.Add(store.Note{Section: sec, Text: "func main() {\n\tprintln(1)\n}\n", CodeLang: "go", SourceApp: "Xcode"})
		a.store.Add(store.Note{Section: store.SectionClipboard, Text: "https://example.com/docs", Kind: "link", URL: "https://example.com/docs", SourceApp: "Safari"})
		a.store.Add(store.Note{Section: store.SectionClipboard, Text: "plain clip", SourceApp: "Mail"})
		a.store.AddTask(store.Task{Text: "Write notes", DueAt: now.Add(2 * time.Hour), Priority: "high"})
		a.store.AddTask(store.Task{Text: "Overdue one", DueAt: now.Add(-50 * time.Hour)})
		a.store.AddTask(store.Task{Text: "Next month", DueAt: now.AddDate(0, 0, 20)})
		a.store.AddBill(store.Bill{Kind: "subscription", Name: "Netflix", Amount: 15, Currency: "US$", Cycle: "monthly", NextDueAt: now.AddDate(0, 0, 3), Status: "active"})
		a.target = macos.FrontApp{PID: 42, BundleID: "com.apple.Safari", Name: "Safari"}
		a.reload()
		a.openSettingsState()
		set := ui.NewTester(a.settingsView, 1040, 1500)
		narrow := ui.NewTester(a.settingsView, 560, 1500)
		pages := []string{"通用", "伴随停靠", "右键菜单", "快捷键", "数据与备份", "权限", "使用概览", "诊断", "关于"}
		pages = slices.Concat(pages, captureSubs(a.store.Settings()), pasteSubs, featureSubs(a.store.Settings()))
		for _, p := range pages {
			a.setJump = p
			set.Frame()
			_ = set.Click(tr("高级"))
			check(set, scheme+"settings/"+tr(p))
			if dir != "" { // 只为目检：设置窗拉到最窄
				a.setJump = p
				narrow.Frame()
				check(narrow, scheme+"narrow/"+tr(p))
			}
		}
		for name, page := range map[string]int{"clip": pageClip, "notes": pageNotes, "tasks": pageTasks} {
			a.switchPage(page)
			subs := 1
			if page != pageClip {
				subs = 3
			}
			for sub := range subs {
				if page == pageNotes {
					a.noteSub = sub
				} else {
					a.taskSub = sub
				}
				check(tt, fmt.Sprintf("%spanel/%s-%d", scheme, name, sub))
			}
		}
		a.noteSub, a.taskSub = 0, 0
		*a.detail = detailState{id: n.ID, pickAnchor: -1, pickEnd: -1, editSel: [2]int{-1, -1}, title: n.Title, text: n.Text} // openDetail 会建真窗口
		check(ui.NewTester(a.detailView, 720, 560), scheme+"detail")
	}
}
