package main

import (
	"testing"
	"time"

	"github.com/egoist/mygo"

	"github.com/toskr/native/internal/store"
)

func day(y, m, d int, hm ...int) time.Time {
	t := time.Date(y, time.Month(m), d, 0, 0, 0, 0, time.Local)
	if len(hm) == 2 {
		t = t.Add(time.Duration(hm[0])*time.Hour + time.Duration(hm[1])*time.Minute)
	}
	return t
}

// setTestRegion：换系统地区，测完换回「不知道」。
func setTestRegion(t *testing.T, locale string) {
	t.Helper()
	setRegion(mygo.Region{Locale: locale})
	t.Cleanup(func() { setRegion(mygo.Region{}) })
}

// 放假安排的表：调休上班的都是周末、不在假期里；每次假期首尾有序、当年内不重叠。加新一年时抄错会在这里露出来。
func TestHolidayTable(t *testing.T) {
	for year, y := range holidayYears {
		last := 0
		for _, h := range y.off {
			if h.from <= last || h.to < h.from {
				t.Errorf("%d 年%s：%d–%d 和前一次重叠或首尾反了", year, h.zh, h.from, h.to)
			}
			last = h.to
			if h.zh == "" || h.en == "" {
				t.Errorf("%d 年 %d 的假期没有名字", year, h.from)
			}
		}
		for _, d := range y.work {
			at := day(year, d/100, d%100)
			if w := at.Weekday(); w != time.Saturday && w != time.Sunday {
				t.Errorf("%d 年 %d 是%v，调休上班只会在周末", year, d, w)
			}
			for _, h := range y.off {
				if h.from <= d && d <= h.to {
					t.Errorf("%d 年 %d 又上班又放假（%s）", year, d, h.zh)
				}
			}
		}
	}
	// 通知里写明的天数
	for _, c := range []struct{ year, i, days int }{{2026, 1, 9}, {2026, 6, 7}, {2027, 0, 3}, {2027, 1, 9}, {2027, 2, 3}, {2027, 3, 5}, {2027, 4, 1}, {2027, 5, 1}, {2027, 6, 7}} {
		h := holidayYears[c.year].off[c.i]
		from, to := day(c.year, h.from/100, h.from%100), day(c.year, h.to/100, h.to%100)
		if n := daysUntil(to, from) + 1; n != c.days {
			t.Errorf("%d 年%s放 %d 天，通知是 %d 天", c.year, h.zh, n, c.days)
		}
	}
}

func TestWorkdays(t *testing.T) {
	for _, c := range []struct {
		at, next time.Time
		work     bool
	}{
		{day(2026, 12, 22), day(2026, 12, 23), true},
		{day(2026, 12, 25), day(2026, 12, 28), true},
		{day(2026, 12, 31), day(2027, 1, 4), true}, // 元旦放到周日
		{day(2027, 1, 30), day(2027, 1, 31), false},
		{day(2027, 1, 31), day(2027, 2, 1), true}, // 周日补班
		{day(2027, 2, 4), day(2027, 2, 14), true}, // 过完春节的第一天是周日
		{day(2027, 6, 9), day(2027, 6, 10), false},
		{day(2027, 10, 8), day(2027, 10, 9), true},
		{day(2028, 1, 1), day(2028, 1, 3), false}, // 表里没有的年份只看周末
	} {
		if got := workday(c.at); got != c.work {
			t.Errorf("%s 上班=%v，应为 %v", c.at.Format("2006-01-02"), got, c.work)
		}
		if got := nextWorkday(c.at.Add(18 * time.Hour)); !got.Equal(c.next) {
			t.Errorf("%s 之后的工作日是 %s，应为 %s", c.at.Format("2006-01-02"), got.Format("2006-01-02"), c.next.Format("2006-01-02"))
		}
	}
}

// 大陆的放假安排给谁用：地区是大陆的；中文界面但地区改成美国的。港澳台新马的中文用户、英文界面的外国用户只按周末算。
func TestHolidayRegion(t *testing.T) {
	defer setLanguage("zh", nil)
	for _, c := range []struct {
		locale, lang string
		want         bool
	}{
		{"zh-CN", "zh", true}, {"en-CN", "en", true}, {"zh-Hans-CN-u-hc-h23", "zh", true}, {"en-US", "zh", true}, {"", "zh", true},
		{"zh-TW", "zh", false}, {"zh-Hant-HK", "zh", false}, {"en-US", "en", false}, {"en-GB-u-ca-gregory", "en", false}, {"", "en", false},
	} {
		setTestRegion(t, c.locale)
		setLanguage(c.lang, nil)
		if got := !workday(day(2027, 2, 8)); got != c.want {
			t.Errorf("地区 %q 界面 %s：春节放假=%v，应为 %v", c.locale, c.lang, got, c.want)
		}
	}
}

func TestOffworkText(t *testing.T) {
	defer setLanguage("zh", nil)
	setTestRegion(t, "zh-CN")
	texts := func(want ...string) {
		t.Helper()
		got := []string{
			offworkDayText(day(2026, 12, 22)), offworkDayText(day(2026, 12, 31)), offworkDayText(day(2027, 12, 1)),
			wakeText(day(2026, 12, 23, 9, 30), day(2026, 12, 22, 18, 30)), wakeText(day(2026, 12, 23, 14, 0), day(2026, 12, 22, 18, 30)),
			wakeText(day(2026, 12, 28, 9, 30), day(2026, 12, 25, 18, 30)), wakeText(day(2027, 2, 14, 9, 30), day(2027, 2, 4, 18, 30)),
		}
		for i := range want {
			if got[i] != want[i] {
				t.Errorf("第 %d 句是 %q，应为 %q", i+1, got[i], want[i])
			}
		}
	}
	texts("周二，离元旦还有 10 天", "周四，明天元旦放假", "周三", "明早 9:30", "明天 14:00", "周一 9:30", "2 月 14 日 9:30")
	setLanguage("en", nil)
	texts("Tuesday, 10 days to New Year's Day", "Thursday, New Year's Day starts tomorrow", "Wednesday", "tomorrow 9:30", "tomorrow 14:00", "Mon 9:30", "Feb 14, 9:30")
}

// 倒计时什么时候有：打开了、今天上班、到了上班时间。
func TestOffworkToday(t *testing.T) {
	a, _ := testApp(t)
	now := day(2026, 12, 22, 17, 6)
	a.clock = func() time.Time { return now }
	if _, ok := a.offworkToday(); ok {
		t.Fatal("没打开时不该有")
	}
	a.patchSettings(func(s *store.Settings) { s.WorkOn = true })
	o, ok := a.offworkToday()
	if !ok || o.left != 84*time.Minute || o.leftText() != "离下班还有 1 小时 24 分" {
		t.Fatal(ok, o.left, o.leftText())
	}
	if f := o.frac(); f < .21 || f > .22 { // 84 / 390，从午饭算起
		t.Fatal("剩下的比例", f)
	}
	now = day(2026, 12, 22, 9, 29)
	if _, ok = a.offworkToday(); ok {
		t.Fatal("还没上班")
	}
	now = day(2026, 12, 22, 18, 55)
	if o, ok = a.offworkToday(); !ok || o.frac() != 0 || o.leftText() != "已过下班时间 25 分钟" {
		t.Fatal(ok, o.frac(), o.leftText())
	}
	now = day(2026, 12, 26, 17, 0)
	if _, ok = a.offworkToday(); ok {
		t.Fatal("周六不上班")
	}
	now = day(2027, 1, 31, 17, 0)
	if _, ok = a.offworkToday(); !ok {
		t.Fatal("周日补班，应该有")
	}
	a.patchSettings(func(s *store.Settings) { s.WorkStart, s.WorkEnd = "10:00", "19:00" })
	if o, ok = a.offworkToday(); !ok || o.left != 2*time.Hour {
		t.Fatal("改过时间", ok, o.left)
	}
	a.patchSettings(func(s *store.Settings) { s.WorkEnd = "09:00" })
	if _, ok = a.offworkToday(); ok {
		t.Fatal("下班比上班早，不算")
	}
}

// 下班分两次：上午倒数到午饭，到点换成倒数到晚上，圆环重新满圈。午饭不在上下班之间时只有晚上这一次。
func TestOffworkLunch(t *testing.T) {
	defer setLanguage("zh", nil)
	setTestRegion(t, "zh-CN")
	a, _ := testApp(t)
	var now time.Time
	a.clock = func() time.Time { return now }
	a.patchSettings(func(s *store.Settings) { s.WorkOn = true })
	const today = "周二，离元旦还有 10 天"
	for _, c := range []struct {
		h, m       int
		set        string // 设置里的午饭时间
		lunch      bool
		left, more string
		frac       float32
	}{
		{9, 30, "", true, "离午饭还有 2 小时 30 分", "离下班还有 9 小时", 1},
		{10, 36, "", true, "离午饭还有 1 小时 24 分", "离下班还有 7 小时 54 分", 84. / 150},
		{11, 59, "", true, "离午饭还有 1 分钟", "离下班还有 6 小时 31 分", 1. / 150},
		{12, 0, "", false, "离下班还有 6 小时 30 分", today, 1},
		{17, 6, "", false, "离下班还有 1 小时 24 分", today, 84. / 390},
		{19, 0, "", false, "已过下班时间 30 分钟", today, 0},
		{10, 36, "11:06", true, "离午饭还有 30 分钟", "离下班还有 7 小时 54 分", 30. / 96},
		{10, 36, "09:30", false, "离下班还有 7 小时 54 分", today, 474. / 540},
		{10, 36, "18:30", false, "离下班还有 7 小时 54 分", today, 474. / 540},
		{10, 36, "乱写", true, "离午饭还有 1 小时 24 分", "离下班还有 7 小时 54 分", 84. / 150},
	} {
		now = day(2026, 12, 22, c.h, c.m)
		a.patchSettings(func(s *store.Settings) { s.WorkLunch = c.set })
		o, ok := a.offworkToday()
		if !ok || o.lunch != c.lunch || o.leftText() != c.left || a.offworkMore(o) != c.more {
			t.Errorf("%02d:%02d 午饭 %q：午饭=%v %q / %q", c.h, c.m, c.set, o.lunch, o.leftText(), a.offworkMore(o))
		}
		if f := o.frac(); f < c.frac-.001 || f > c.frac+.001 {
			t.Errorf("%02d:%02d 午饭 %q：剩下的比例 %v，应为 %v", c.h, c.m, c.set, f, c.frac)
		}
	}
	setLanguage("en", nil)
	now = day(2026, 12, 22, 10, 36)
	a.patchSettings(func(s *store.Settings) { s.WorkLunch = "" })
	if o, _ := a.offworkToday(); o.leftText() != "1h 24m to lunch" || a.offworkMore(o) != "7h 54m to go" {
		t.Error("英文", o.leftText(), a.offworkMore(o))
	}
}
