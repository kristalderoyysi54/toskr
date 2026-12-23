package main

import (
	"fmt"
	"slices"
	"strings"
	"sync/atomic"
	"time"

	"github.com/egoist/mygo"

	"github.com/toskr/native/internal/store"
)

// 下班倒计时用到的时间：今天几点上班、吃午饭、下班，今天上不上班、下一个工作日、离放假还有几天。
// 格子和收工卡见 fusion_offwork.go。

// holiday 是一次法定假期，首尾两天都放假。月日写成 101、1007。
type holiday struct {
	zh, en   string
	from, to int
}

// holidayYears：国务院办公厅每年 11 月公布下一年的放假安排，照着加一年。没有列进来的年份只按周末算，也不写离放假还有几天。
//
//	2026 年：2025-11-04 公布
//	2027 年：国办发明电〔2026〕10 号，https://www.gov.cn/zhengce/content/202611/content_7085101.htm
var holidayYears = map[int]struct {
	off  []holiday
	work []int // 调休上班的周末
}{
	2026: {
		off: []holiday{
			{"元旦", "New Year's Day", 101, 103},
			{"春节", "Spring Festival", 215, 223},
			{"清明", "Qingming Festival", 404, 406},
			{"劳动节", "Labour Day", 501, 505},
			{"端午", "Dragon Boat Festival", 619, 621},
			{"中秋", "Mid-Autumn Festival", 925, 927},
			{"国庆", "National Day", 1001, 1007},
		},
		work: []int{104, 214, 228, 509, 920, 1010},
	},
	2027: {
		off: []holiday{
			{"元旦", "New Year's Day", 101, 103},
			{"春节", "Spring Festival", 205, 213},
			{"清明", "Qingming Festival", 403, 405},
			{"劳动节", "Labour Day", 501, 505},
			{"端午", "Dragon Boat Festival", 609, 609},
			{"中秋", "Mid-Autumn Festival", 915, 915},
			{"国庆", "National Day", 1001, 1007},
		},
		work: []int{131, 214, 508, 926, 1009},
	},
}

// regionCode：系统地区（CN、TW、US…），不知道时为空。main.go 启动时和用户改了地区时更新（setClock）。
var regionCode atomic.Value

func setRegion(r mygo.Region) {
	code := ""
	for i, p := range strings.FieldsFunc(r.Locale, func(c rune) bool { return c == '-' || c == '_' }) {
		if len(p) == 1 { // 后面是扩展（u-hc-h23），不是地区
			break
		}
		if i > 0 && len(p) == 2 {
			code = strings.ToUpper(p)
		}
	}
	regionCode.Store(code)
}

// cnHolidays：按不按大陆的放假安排算。地区是大陆的都算；中文界面、地区选了别国的也算（不少人只是把地区改成美国），
// 港澳台和新马的中文用户不算。
func cnHolidays() bool {
	code, _ := regionCode.Load().(string)
	return code == "CN" || !langEN.Load() && !slices.Contains([]string{"TW", "HK", "MO", "SG", "MY"}, code)
}

// workday：t 那天上不上班。
func workday(t time.Time) bool {
	if y, ok := holidayYears[t.Year()]; ok && cnHolidays() {
		if d := int(t.Month())*100 + t.Day(); slices.Contains(y.work, d) {
			return true
		} else if slices.ContainsFunc(y.off, func(h holiday) bool { return h.from <= d && d <= h.to }) {
			return false
		}
	}
	return t.Weekday() != time.Saturday && t.Weekday() != time.Sunday
}

// nextWorkday：t 之后的第一个工作日（零点）。
func nextWorkday(t time.Time) time.Time {
	d := dayStart(t)
	for {
		if d = d.AddDate(0, 0, 1); workday(d) {
			return d
		}
	}
}

// nextHoliday：t 之后最近的一次假期，和离它放假还有几天。
func nextHoliday(t time.Time) (h holiday, days int, ok bool) {
	if !cnHolidays() {
		return h, 0, false
	}
	today := dayStart(t)
	for year := t.Year(); year <= t.Year()+1; year++ {
		for _, h := range holidayYears[year].off {
			if at := time.Date(year, time.Month(h.from/100), h.from%100, 0, 0, 0, 0, t.Location()); at.After(today) {
				return h, daysUntil(at, today), true
			}
		}
	}
	return h, 0, false
}

const (
	workStartDefault = "09:30"
	workLunchDefault = "12:00"
	workEndDefault   = "18:30"
)

// workHours：day 那天几点上班、几点吃午饭、几点下班。设置里的写法认不出时按默认。
func workHours(st store.Settings, day time.Time) (start, lunch, end time.Time) {
	at := func(s, def string) time.Time {
		h, m, ok := parseHM(s)
		if !ok {
			h, m, _ = parseHM(def)
		}
		return time.Date(day.Year(), day.Month(), day.Day(), h, m, 0, 0, day.Location())
	}
	return at(st.WorkStart, workStartDefault), at(st.WorkLunch, workLunchDefault), at(st.WorkEnd, workEndDefault)
}

// offwork 是今天的倒计时。下班分两次（用户 2026-12-23）：上午倒数到午饭，过了午饭倒数到晚上下班。
type offwork struct {
	start, end time.Time     // 正在倒数的这一段
	left       time.Duration // 离 end 还有多久；不大于 0 = 已经过点
	lunch      bool          // end 是午饭
}

// offworkToday：今天的倒计时。没打开、今天不上班、还没到上班时间、下班不比上班晚时 ok 为 false。
// 午饭不在上下班之间时没有这一段，从上班一直倒数到下班。
func (a *app) offworkToday() (o offwork, ok bool) {
	st, now := a.store.Settings(), a.now()
	if !st.WorkOn || !workday(now) {
		return o, false
	}
	start, lunch, end := workHours(st, now)
	o.start, o.end = start, end
	if lunch.After(start) && lunch.Before(end) {
		if o.lunch = now.Before(lunch); o.lunch {
			o.end = lunch
		} else {
			o.start = lunch
		}
	}
	o.left = o.end.Sub(now)
	return o, end.After(start) && !now.Before(start)
}

// frac：剩下的时间占这一段的多少。
func (o offwork) frac() float32 {
	return float32(min(max(float64(o.left)/float64(o.end.Sub(o.start)), 0), 1))
}

// leftText：「离午饭还有 1 小时 24 分」「离下班还有 …」；过了下班时间写过了多久。
func (o offwork) leftText() string {
	if o.left > 0 {
		say := trAs("离下班还有 %s", "%s to go")
		if o.lunch {
			say = trAs("离午饭还有 %s", "%s to lunch")
		}
		return fmt.Sprintf(say, minutesLabel(int((o.left+time.Minute-1)/time.Minute)))
	}
	if m := int(-o.left / time.Minute); m > 0 {
		return fmt.Sprintf(trAs("已过下班时间 %s", "%s past your day"), minutesLabel(m))
	}
	return trAs("到下班时间了", "Your day is done")
}

// weekdayText：「周二」/「Tuesday」。
func weekdayText(t time.Time) string {
	if langEN.Load() {
		return t.Format("Monday")
	}
	return "周" + weekdayChar(int(t.Weekday()))
}

// offworkDayText：「周二，离元旦还有 10 天」。
func offworkDayText(now time.Time) string {
	day := weekdayText(now)
	h, n, ok := nextHoliday(now)
	switch {
	case !ok:
		return day
	case n == 1:
		return fmt.Sprintf(trAs("%s，明天%s放假", "%s, %s starts tomorrow"), day, trAs(h.zh, h.en))
	case langEN.Load():
		return fmt.Sprintf("%s, %d days to %s", day, n, h.en)
	}
	return fmt.Sprintf("%s，离%s还有 %d 天", day, h.zh, n)
}

// wakeText：「明早 9:30」「周一 9:30」「1 月 4 日 9:30」。下午才上班的不写「早」。
func wakeText(at, now time.Time) string {
	clock := strings.TrimPrefix(clockText(at, "15:04"), "0")
	switch n := daysUntil(at, now); {
	case n == 1 && langEN.Load():
		return "tomorrow " + clock
	case n == 1 && at.Hour() < 12 && !clock12.Load():
		return "明早 " + clock
	case n == 1:
		return "明天 " + clock
	case n < 7 && langEN.Load():
		return at.Format("Mon ") + clock
	case n < 7:
		return "周" + weekdayChar(int(at.Weekday())) + " " + clock
	case langEN.Load():
		return at.Format("Jan 2, ") + clock
	}
	return at.Format("1 月 2 日 ") + clock
}
