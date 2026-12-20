package main

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/egoist/mygo"
	"github.com/egoist/mygo/ui"

	"github.com/toskr/native/internal/macos"
	"github.com/toskr/native/internal/store"
)

func useClock12(t *testing.T) {
	setClock(mygo.Region{HourCycle: 12})
	t.Cleanup(func() { setClock(mygo.Region{HourCycle: 24}); setLanguage("zh", nil) })
}

func TestClockText(t *testing.T) {
	at := func(h, m int) time.Time { return time.Date(2026, 12, 10, h, m, 5, 0, time.Local) }
	next := at(0, 30).AddDate(0, 0, 1)
	if s := clockText(at(15, 4), "01-02 15:04:05") + " " + clockRange(at(9, 0), at(10, 30)) + " " + hourLabel(24); s != "12-10 15:04:05 09:00–10:30 00:00" {
		t.Fatalf("24 小时制 %q", s)
	}
	useClock12(t)
	for _, c := range []struct{ got, zh, en string }{
		{"15:04", "下午3:04", "3:04 PM"}, {"01-02 15:04:05", "12-10 下午3:04:05", "12-10 3:04:05 PM"},
	} {
		setLanguage("zh", nil)
		zh := clockText(at(15, 4), c.got)
		setLanguage("en", nil)
		if en := clockText(at(15, 4), c.got); zh != c.zh || en != c.en {
			t.Errorf("%s：%q / %q", c.got, zh, en)
		}
	}
	for _, c := range []struct {
		from, to time.Time
		zh, en   string
	}{
		{at(15, 0), at(16, 30), "下午3:00–4:30", "3:00–4:30 PM"},
		{at(11, 0), at(12, 30), "上午11:00–下午12:30", "11:00 AM–12:30 PM"}, // 中午 12 点算下午
		{at(0, 15), at(1, 0), "上午12:15–1:00", "12:15–1:00 AM"},
		{at(0, 15), next, "上午12:15–上午12:30", "12:15 AM–12:30 AM"}, // 跨天不合并
	} {
		setLanguage("zh", nil)
		zh := clockRange(c.from, c.to)
		setLanguage("en", nil)
		if en := clockRange(c.from, c.to); zh != c.zh || en != c.en {
			t.Errorf("得 %q / %q，应为 %q / %q", zh, en, c.zh, c.en)
		}
	}
	if s := hmRange(22*60, 24*60) + " " + hourLabel(0) + " " + hourLabel(12); s != "10:00 PM–12:00 AM 12 AM 12 PM" {
		t.Errorf("英文刻度 %q", s)
	}
	setLanguage("zh", nil)
	if s := hourLabel(9) + " " + hourLabel(15); s != "上午9时 下午3时" {
		t.Errorf("中文刻度 %q", s)
	}
}

// 到期快捷档的时刻输入框：显示什么写法就认什么写法，两种制式都认。
func TestParseHM(t *testing.T) {
	for s, want := range map[string]int{
		"9:30": 570, "21:30": 1290, "9：05": 545, " 9:5 ": 545, "0:00": 0, "9:30 PM": 1290, "9:30pm": 1290, "12:00 AM": 0, "12:15 PM": 735,
		"下午9:30": 1290, "上午 9:30": 570, "上午12:00": 0, "下午12:00": 720, "下午15:00": 900,
	} {
		if h, m, ok := parseHM(s); !ok || h*60+m != want {
			t.Errorf("%q → %d:%02d %v，应为 %d 分", s, h, m, ok, want)
		}
	}
	for _, s := range []string{"", "9", "24:00", "9:60", "25:00 PM", "下午", "9:30 XM"} {
		if _, _, ok := parseHM(s); ok {
			t.Errorf("%q 不应认成时刻", s)
		}
	}
	useClock12(t)
	for _, lang := range []string{"zh", "en"} { // 打开编辑再原样保存，时刻不变
		setLanguage(lang, nil)
		a, _ := testApp(t)
		for _, min := range []int{0, 9 * 60, 12 * 60, 20*60 + 30} {
			a.editPreset(store.DuePreset{ID: "x", Kind: "today", Hour: min / 60, Minute: min % 60})
			if p, ok := a.dueEdit.draft(); !ok || p.Hour*60+p.Minute != min {
				t.Errorf("%s %d 分：%q 读回 %d:%02d %v", lang, min, a.dueEdit.at, p.Hour, p.Minute, ok)
			}
		}
	}
}

// 12 小时制逐屏：中英文界面上不再露出 24 小时制的时刻；时间轴刻度栏放得下最长的时刻。设 TOSKR_SHOT_DIR 时存图目检。
func TestClock12Screens(t *testing.T) {
	skipInShort(t)
	useClock12(t)
	stubPermissions(t)
	old := curScheme
	t.Cleanup(func() { curScheme = old })
	now := time.Date(2026, 12, 10, 14, 30, 0, 0, time.Local)
	day := dayStart(now)
	dir := os.Getenv("TOSKR_SHOT_DIR")
	for _, lang := range []string{"zh", "en"} {
		for _, scheme := range []string{old, "platinum"} {
			for _, w := range []int{320, 380} {
				curScheme = scheme
				setLanguage(lang, nil)
				a, _ := testApp(t)
				a.clock = func() time.Time { return now }
				for _, m := range []int{20, 50, 60 * 3, 60 * 24, 60 * 24 * 3} {
					a.store.Add(store.Note{Section: store.SectionClipboard, Text: "clip " + itoa(m), SourceApp: "Safari", CreatedAt: now.Add(-time.Duration(m) * time.Minute)})
				}
				a.patchSettings(func(x *store.Settings) { x.CalendarOn = true })
				a.calEvents = []macos.CalendarEvent{{ID: "e1", Title: "Weekly sync", StartMs: day.Add(15 * time.Hour).UnixMilli(), EndMs: day.Add(16*time.Hour + 30*time.Minute).UnixMilli(), CalendarColor: "#2a78d6"}}
				for _, h := range []int{17, 22} {
					a.store.AddTask(store.Task{Text: "Task " + itoa(h), DueAt: day.Add(time.Duration(h)*time.Hour + 45*time.Minute), DurationMin: 60})
				}
				for d := range 9 {
					a.store.AddTask(store.Task{Text: "Later " + itoa(d), DueAt: day.AddDate(0, 0, d+1).Add(22*time.Hour + 45*time.Minute)})
				}
				a.reload()
				tt := ui.NewTester(a.panelView, w, 900)
				shot := func(name string, v *ui.Tester) {
					for range 4 {
						v.Frame()
						v.Advance(400 * time.Millisecond)
					}
					v.Frame()
					for _, s := range v.Texts() {
						if x := hmRe.FindStringSubmatch(s); x != nil && x[1] == "" && x[4] == "" {
							t.Errorf("%s %s %d %s 露出 24 小时制：%q", lang, scheme, w, name, s)
						}
					}
					if dir != "" {
						for _, dark := range []bool{true, false} {
							v.SetDark(dark)
							for range 3 { // 等颜色过渡走完
								v.Frame()
								v.Advance(400 * time.Millisecond)
							}
							v.Frame()
							save(t, filepath.Join(dir, strings.Join([]string{"clock12", name, lang, scheme, itoa(w), map[bool]string{false: "light", true: "dark"}[dark]}, "-")+".png"), v.Image())
						}
					}
				}
				want := map[string][]string{"zh": {"下午3:00–4:30", "下午10:45", "下午3时"}, "en": {"3:00–4:30 PM", "10:45 PM", "3 PM"}}[lang]
				a.switchPage(pageClip)
				shot("clip", tt)
				a.switchPage(pageTasks)
				a.taskSub = 1
				shot("tasks", tt)
				if !tt.HasText(want[1]) {
					t.Errorf("%s 任务列表缺 %q：%v", lang, want[1], tt.Texts())
				}
				a.taskSub = 0
				shot("today", tt)
				all := strings.Join(tt.Texts(), "\n")
				for _, s := range []string{want[0], want[2]} {
					if !strings.Contains(all, s) {
						t.Errorf("%s 今天页缺 %q：%v", lang, s, tt.Texts())
					}
				}
				a.openSettingsState()
				set := ui.NewTester(a.settingsView, 560, 900)
				a.setJump = "到期提醒"
				set.Frame()
				a.editPreset(a.store.Settings().Presets()[len(a.store.Settings().Presets())-1])
				shot("presets", set)
			}
		}
	}
	ui.NewTester(func(c *ui.Context) {
		for _, s := range []string{"下午10:45", "10:45 PM", "下午12时"} {
			if mw, _ := c.MeasureText(0, ui.Span{Text: s, Font: fontSans, Size: 10, Weight: 600}); mw > dayGutter()-8 {
				t.Errorf("刻度栏放不下 %q：%.1f > %.1f", s, mw, dayGutter()-8)
			}
		}
	}, 100, 100).Frame()
}
