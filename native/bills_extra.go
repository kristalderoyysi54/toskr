package main

import (
	"fmt"
	"math"
	"slices"
	"strconv"
	"strings"
	"time"

	"github.com/egoist/mygo/ui"

	"github.com/toskr/native/internal/store"
)

// 订阅页改版（tasks/reminder-redesign C2 / C3 / C4）：扣费前问「还在用吗」、免费试用倒计时、信用卡本期金额待填。

const (
	keepAskDays   = 3  // 订阅扣费前几天开始问「还在用吗」
	periodAskDays = 25 // 信用卡还款日前几天开始提示填本期金额（约为出账日之后）
)

func daysUntil(t, now time.Time) int {
	return int(math.Round(dayStart(t).Sub(dayStart(now)).Hours() / 24))
}

// keepAsk（C2）：在用的订阅、不在试用期、keepAskDays 天内扣费、这一期还没确认过。
func keepAsk(b store.Bill, now time.Time) bool {
	if b.Kind != "subscription" || b.Status != "active" || b.TrialDays(now) >= 0 || sameDay(b.KeptFor, b.NextDueAt) {
		return false
	}
	d := daysUntil(b.NextDueAt, now)
	return d >= 0 && d <= keepAskDays
}

// cardPeriodPending（C4）：信用卡本期金额还没填（PeriodFor 不是当前这期）且临近还款日、本期未还。
func cardPeriodPending(b store.Bill, now time.Time) bool {
	if b.Kind != "creditCard" || b.Status != "active" || sameDay(b.PeriodFor, b.NextDueAt) || store.CardPaidForCurrentCycle(b, now) {
		return false
	}
	d := daysUntil(b.NextDueAt, now)
	return d <= periodAskDays
}

// billKeepStrip：行下一条「还在用吗？」——年化花费与已扣期数 + 还在用 / 暂停 / 已取消（复用现有状态）。
func (a *app) billKeepStrip(c *ui.Context, k tokens, b store.Bill, cur string) {
	ui.Column(c).Margin(4, 0, 0, 32).Gap(2).Key("keep-" + b.ID).Children(func() {
		info := fmt.Sprintf(tr("折合每年 %s"), money(cur, math.Round(monthlyEquivalent(b)*12)))
		if n := len(b.History); n > 0 {
			info += " · " + fmt.Sprintf(tr("已扣 %d 期"), n)
		}
		ui.Row(c).Gap(6).AlignItems(ui.Center).Children(func() {
			text(c, tr("还在用吗？"), 11, 16, 500, k.fg)
			text(c, info, 10, 14, 400, k.muted).SingleLine().Grow(1).Basis(0)
		})
		ui.Row(c).Gap(2).AlignItems(ui.Center).Children(func() {
			if reviewLink(c, k, "keep-yes-"+b.ID, tr("还在用")) {
				b.KeptFor = b.NextDueAt
				_ = a.store.UpdateBill(b)
				a.reload()
			}
			set := func(status, msg string) {
				before := b
				b.Status = status
				_ = a.store.UpdateBill(b)
				a.showHUDUndo("ok", fmt.Sprintf(msg, b.Name), func() {
					_ = a.store.UpdateBill(before)
					a.reload()
				})
				a.reload()
			}
			if reviewLink(c, k, "keep-pause-"+b.ID, tr("暂停")) {
				set("paused", tr("已暂停「%s」"))
			}
			if reviewLink(c, k, "keep-cancel-"+b.ID, tr("已取消")) {
				set("canceled", tr("已标记取消「%s」"))
			}
		})
	})
}

// billPeriodEditor：行下「本期金额」输入（回车保存；保存即作为本期与之后的预估金额）。
func (a *app) billPeriodEditor(c *ui.Context, k tokens, b store.Bill, cur string) {
	save := func() {
		v, err := strconv.ParseFloat(strings.TrimSpace(a.periodAmount), 64)
		if err != nil || v < 0 {
			a.showHUD("warn", tr("金额无效"))
			return
		}
		before := b
		b.Amount, b.PeriodAmount, b.PeriodFor = v, v, b.NextDueAt
		_ = a.store.UpdateBill(b)
		a.periodEdit = ""
		a.showHUDUndo("ok", fmt.Sprintf(tr("「%s」本期账单 %s"), b.Name, money(cur, v)), func() {
			_ = a.store.UpdateBill(before)
			a.reload()
		})
		a.reload()
	}
	ui.Row(c).Margin(6, 0, 0, 32).Gap(6).AlignItems(ui.Center).Key("period-" + b.ID).Children(func() {
		text(c, fmt.Sprintf(tr("%d月账单金额"), b.NextDueAt.Month()), 10, 14, 400, k.muted)
		ui.Row(c).Width(80).Height(22).Padding(0, 6).Radius(rr(8)).Border(1, k.inputBorder).AlignItems(ui.Center).Children(func() {
			ui.TextInputBase(c, &a.periodAmount).Grow(1).Font(fontSans).FontSize(12).FixedLineHeight(17).TextColor(k.fg).Focus().Label(tr("本期账单金额")).
				OnTextKey(func(key ui.TextKey) bool {
					switch key.Key {
					case ui.KeyEnter:
						a.periodAmount = key.Text()
						save()
						return true
					case ui.KeyEscape:
						a.periodEdit = ""
						return true
					}
					return false
				})
		})
		if a.iconButton(c, k, "check", 20, 12, tr("保存")) {
			save()
		}
		if a.iconButton(c, k, "x", 20, 12, tr("取消")) {
			a.periodEdit = ""
		}
	})
}

// billChip：行尾小胶囊（琥珀 = 需要处理；点了执行 onClick）。
func billChip(c *ui.Context, k tokens, key, label string, click bool) bool {
	b := ui.Row(c).Height(18).Padding(0, 5).Radius(rr(6)).Background(k.amberBar.Alpha(0.15)).AlignItems(ui.Center).Shrink(0).Key(key)
	if click {
		b.Role(ui.RoleButton).Label(label)
		if b.Hovered() {
			b.Background(k.amberBar.Alpha(0.25))
		}
	}
	b.Children(func() { text(c, label, 10, 14, 500, k.amberText).SingleLine() })
	return click && b.Clicked()
}

func init() {
	for k, v := range map[string]string{
		"还在用吗？": "Still using it?", "还在用": "Keep", "已扣 %d 期": "%d charges so far", "%d月账单金额": "Statement for month %d",
		"本期账单金额": "This statement", "「%s」本期账单 %s": "“%s” statement %s", "填本期金额": "Enter statement", "试用剩 %d 天": "Trial: %d days left",
		"试用今天结束": "Trial ends today", "首次扣款": "First charge", "%s · %d 笔": "%s · %d due", "%s 没有到期": "Nothing due %s",
		"%d 笔 · %s": "%d · %s", "30 天内": "Within 30 days", "未来 30 天没有到期账单": "Nothing due in the next 30 days",
		"%s 免费试用今天结束，之后自动扣 %s；不用了记得取消": "%s free trial ends today, then charges %s. Cancel if you don't need it",
		"%s 免费试用明天结束，之后自动扣 %s；不用了记得取消": "%s free trial ends tomorrow, then charges %s. Cancel if you don't need it",
		" · 还在用吗？点开处理":                 " · Still using it? Click to review", "免费试用至（可选）": "Free trial until (optional)", "设置试用截止日": "Set trial end", "免费试用至": "Free trial until", "清除试用截止日": "Clear trial end",
	} {
		if _, ok := en[k]; !ok {
			en[k] = v
		}
	}
}

// ---- 任务行提醒标记（D2） ----

// offsetShort：提前量短标签（15 分 / 1 小时 / 1 天）。
func offsetShort(m int) string {
	switch {
	case m >= 1440 && m%1440 == 0:
		return fmt.Sprintf(tr("%d 天"), m/1440)
	case m >= 60 && m%60 == 0:
		return fmt.Sprintf(tr("%d 小时"), m/60)
	}
	return fmt.Sprintf(tr("%d 分"), m)
}

// taskRemindMark：只在非默认状态出——不提醒、提前提醒（取最早一档）、提醒事项那边已删除不再同步。
func (a *app) taskRemindMark(c *ui.Context, k tokens, t store.Task) {
	if t.Status == "done" {
		return
	}
	mark := func(key, icon, label, tip string, col ui.Color) {
		r := tipOf(c, ui.Row(c).Gap(2).AlignItems(ui.Center).Shrink(0).Key(key).Label(tip), tip)
		r.Children(func() {
			licon(c, icon, 11, col)
			if label != "" {
				text(c, label, 10, 14, 400, col).SingleLine()
			}
		})
	}
	if t.AppleSyncOff && t.AppleSyncedID != "" {
		mark("tsync-"+t.ID, "unlink", "", tr("提醒事项里已删除这条，不再同步到 iPhone"), k.muted)
	}
	if t.DueAt.IsZero() || t.ReminderOffsets == nil {
		return
	}
	offs := *t.ReminderOffsets
	switch {
	case len(offs) == 0:
		mark("trem-"+t.ID, "alarm-clock", tr("不提醒"), tr("这条到期不提醒"), k.muted.Alpha(0.7))
	case len(offs) == 1 && offs[0] == 0:
	default:
		early := slices.Max(offs)
		tip := tr("提醒：")
		for i, o := range offs {
			if i > 0 {
				tip += " · "
			}
			if o == 0 {
				tip += tr("到期时")
			} else {
				tip += fmt.Sprintf(tr("提前 %s"), offsetShort(o))
			}
		}
		mark("trem-"+t.ID, "alarm-clock", fmt.Sprintf(tr("提前 %s"), offsetShort(early)), tip, k.muted)
	}
}

func init() {
	for k, v := range map[string]string{
		"%d 天": "%d d", "%d 分": "%d min", "不提醒": "Silent", "这条到期不提醒": "No reminder for this task", "提醒：": "Reminds: ",
		"到期时": "at due time", "提前 %s": "%s early", "提醒事项里已删除这条，不再同步到 iPhone": "Deleted in Reminders; no longer syncs to iPhone",
		"明早 9:00": "Tomorrow 9:00", "%s · %d′": "%s · %d′",
	} {
		if _, ok := en[k]; !ok {
			en[k] = v
		}
	}
}
