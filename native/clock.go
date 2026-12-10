package main

import (
	"fmt"
	"regexp"
	"strconv"
	"strings"
	"sync/atomic"
	"time"

	"github.com/egoist/mygo"
)

// 时刻的写法跟随系统的 12 / 24 小时制（系统设置里的「24 小时制」与地区），系统里改了立即生效（main.go 的 OnRegionChanged）。
// 只管给人看的文字：文件名、导出、日志、发给 AI 的内容仍直接用 t.Format，恒为 24 小时制。

var clock12 atomic.Bool

func setClock(r mygo.Region) { clock12.Store(r.HourCycle == 12) }

var (
	clockLayoutEN = strings.NewReplacer("15:04:05", "3:04:05 PM", "15:04", "3:04 PM")
	clockLayoutZH = strings.NewReplacer("15:04:05", "PM3:04:05", "15:04", "PM3:04")
	clockPeriodZH = strings.NewReplacer("AM", "上午", "PM", "下午")
)

// clockText 按 layout 写时间；12 小时制下其中的 15:04 写成 3:04 PM（英文界面）或 下午3:04（中文界面）。
func clockText(t time.Time, layout string) string {
	switch {
	case !clock12.Load():
		return t.Format(layout)
	case langEN.Load():
		return t.Format(clockLayoutEN.Replace(layout))
	}
	return clockPeriodZH.Replace(t.Format(clockLayoutZH.Replace(layout)))
}

// clockRange：15:00–16:30。12 小时制下同一天且同在上午或下午时只写一次：3:00–4:30 PM、下午3:00–4:30。
func clockRange(from, to time.Time) string {
	a, b := clockText(from, "15:04"), clockText(to, "15:04")
	if clock12.Load() && sameDay(from, to) && (from.Hour() < 12) == (to.Hour() < 12) {
		if langEN.Load() {
			a = a[:len(a)-len(" PM")]
		} else {
			b = b[len("下午"):]
		}
	}
	return a + "–" + b
}

// dayMinute：当天第 min 分钟（1440 = 次日零点），只取时分用。
func dayMinute(min int) time.Time { return time.Date(2000, 1, 1, 0, min, 0, 0, time.UTC) }

// hourLabel：时间轴刻度。12 小时制不带分钟，窄一些。
func hourLabel(h int) string {
	switch {
	case !clock12.Load():
		return fmt.Sprintf("%02d:00", h%24)
	case langEN.Load():
		return dayMinute(h * 60).Format("3 PM")
	}
	return clockPeriodZH.Replace(dayMinute(h * 60).Format("PM3时"))
}

// clockShort：12 小时制的整点省去分钟（8 PM、下午8时），用在放不下的地方。
func clockShort(t time.Time) string {
	if clock12.Load() && t.Minute() == 0 {
		return hourLabel(t.Hour())
	}
	return clockText(t, "15:04")
}

var hmRe = regexp.MustCompile(`(?i)^(上午|下午)?\s*(\d{1,2})[:：](\d{1,2})\s*(am|pm)?$`)

// parseHM 读手输的时刻：9:30、21:30，或 12 小时制的 9:30 PM、下午9:30。
func parseHM(s string) (int, int, bool) {
	x := hmRe.FindStringSubmatch(strings.TrimSpace(s))
	if x == nil {
		return 0, 0, false
	}
	h, _ := strconv.Atoi(x[2])
	m, _ := strconv.Atoi(x[3])
	switch period := x[1] + strings.ToLower(x[4]); {
	case (period == "下午" || period == "pm") && h < 12:
		h += 12
	case (period == "上午" || period == "am") && h == 12:
		h = 0
	}
	return h, m, h <= 23 && m <= 59
}
