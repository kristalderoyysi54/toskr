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

// 订阅页按 Tauri 版 SubscriptionsPage / BillWeekStrip / BillMonthGrid / BillList / BillTrendChart 复刻：
// 摘要条 36 → 滚动区（周条或月历 · 当日账单 · 即将到期/全部 列表 · 近 6 个月消费）。

var (
	cycleNames  = []string{"weekly", "monthly", "quarterly", "semiannual", "yearly"}
	cycleLabels = []string{"每周", "每月", "每季", "半年", "每年"}
	// 周期五色与首字色块色板：Tauri lib/bills.ts 的数据调色板
	cycleColors    = map[string]ui.Color{"weekly": hexColor("#0ea5e9"), "monthly": hexColor("#8b5cf6"), "quarterly": hexColor("#22c55e"), "semiannual": hexColor("#f97316"), "yearly": hexColor("#eab308")}
	fallbackColors = []string{"#ef4444", "#f97316", "#eab308", "#22c55e", "#14b8a6", "#3b82f6", "#8b5cf6", "#ec4899"}
	weekdayChars   = []string{"日", "一", "二", "三", "四", "五", "六"}
)

func hexColor(s string) ui.Color {
	v, _ := strconv.ParseUint(strings.TrimPrefix(s, "#"), 16, 32)
	return ui.RGB(uint8(v>>16), uint8(v>>8), uint8(v))
}

// billFallbackColor 与 Tauri 同算法：码点 31 进制滚动哈希（uint32）取模。
func billFallbackColor(name string) ui.Color {
	var h uint32
	for _, r := range name {
		h = h*31 + uint32(r)
	}
	return hexColor(fallbackColors[h%uint32(len(fallbackColors))])
}

func dayStart(t time.Time) time.Time {
	return time.Date(t.Year(), t.Month(), t.Day(), 0, 0, 0, 0, t.Location())
}

// billOccurrences：[from, to) 内的到期日（过去看记账、未来按 nextDueAt 投影；仅 active）。
func billOccurrences(b store.Bill, from, to time.Time) []time.Time {
	if b.Status != "active" {
		return nil
	}
	var out []time.Time
	add := func(d time.Time) {
		d = dayStart(d)
		if !slices.ContainsFunc(out, d.Equal) {
			out = append(out, d)
		}
	}
	for _, p := range b.History {
		if !p.Period.IsZero() && !p.Period.Before(from) && p.Period.Before(to) {
			add(p.Period)
		}
	}
	due := b.NextDueAt
	for g := 0; due.Before(to) && g < 40; g++ {
		if !due.Before(from) {
			add(due)
		}
		due = b.Advance(due)
	}
	slices.SortFunc(out, func(x, y time.Time) int { return x.Compare(y) })
	return out
}

// billsDueWithin：未来 days 天（含今天）到期的 active 账单，按到期升序。
func billsDueWithin(bills []store.Bill, now time.Time, days int) []store.Bill {
	from := dayStart(now)
	to := from.AddDate(0, 0, days)
	var out []store.Bill
	for _, b := range bills {
		if b.Status == "active" && !b.NextDueAt.Before(from) && b.NextDueAt.Before(to) {
			out = append(out, b)
		}
	}
	slices.SortStableFunc(out, func(x, y store.Bill) int { return x.NextDueAt.Compare(y.NextDueAt) })
	return out
}

// billsOverdue：过了还款日还没标记已还的卡，逾期最久的在前。
func billsOverdue(bills []store.Bill, now time.Time) []store.Bill {
	var out []store.Bill
	for _, b := range bills {
		if b.OverdueDays(now) > 0 {
			out = append(out, b)
		}
	}
	slices.SortStableFunc(out, compareBills)
	return out
}

// compareBills：active 在前（到期早在前），暂停/取消垫底按名称。
func compareBills(x, y store.Bill) int {
	rx, ry := x.Status != "active", y.Status != "active"
	if rx != ry {
		if rx {
			return 1
		}
		return -1
	}
	if !rx {
		return x.NextDueAt.Compare(y.NextDueAt)
	}
	return strings.Compare(x.Name, y.Name)
}

// fmtAmount：最多两位小数、去尾零（68 → 68，68.5 → 68.5）。
func fmtAmount(v float64) string {
	return strconv.FormatFloat(float64(int64(v*100+0.5))/100, 'f', -1, 64)
}

func money(cur string, v float64) string { return cur + fmtAmount(v) }

func monthDay(t time.Time) string {
	if langEN.Load() {
		return t.Format("Jan 2")
	}
	return fmt.Sprintf("%d月%d日", t.Month(), t.Day())
}

// monthYear：月历标题「2026 年 12 月」/「December 2026」。
func monthYear(t time.Time) string {
	if langEN.Load() {
		return t.Format("January 2006")
	}
	return fmt.Sprintf("%d 年 %d 月", t.Year(), t.Month())
}

// monthName：「12月」/「Dec」。
func monthName(m time.Month) string {
	if langEN.Load() {
		return m.String()[:3]
	}
	return fmt.Sprintf("%d月", m)
}

func billDueBadge(b store.Bill, now time.Time) (string, string) {
	days := int(math.Round(dayStart(b.NextDueAt).Sub(dayStart(now)).Hours() / 24))
	switch {
	case days < 0:
		return trn("逾期 %d 天", -days), "overdue"
	case days == 0:
		return tr("今天"), "today"
	case days == 1:
		return tr("明天"), "today"
	case days < 7:
		return trn("%d 天后", days), "later"
	}
	return fmt.Sprintf("%d/%d", b.NextDueAt.Month(), b.NextDueAt.Day()), "later"
}

// ---- 视图 ----

func (a *app) billsPage(c *ui.Context, k tokens) {
	now := a.now()
	cur := a.store.Settings().Currency
	if a.billDay.IsZero() {
		a.billDay = dayStart(now)
	}
	defer a.billFlow(c, k) // 添加 / 编辑流程是盖住整个面板的浮层（同 Tauri AddBillFlow 对话框）
	defer a.billAnalyticsSheet(c, k, cur, now)
	if len(a.bills) == 0 {
		ui.Column(c).Grow(1).Children(func() {
			a.emptyState(c, k, "credit-card", tr("还没有订阅账单"), tr("记下订阅和还款日，到期前提醒"))
			ui.Row(c).Padding(0, 0, 16, 0).Justify(ui.Center).Children(func() {
				if smallButton(c, k, "plus", tr("添加订阅")) {
					a.openBillForm(nil)
				}
			})
		})
		return
	}
	upcoming := billsDueWithin(a.bills, now, 7)
	ui.Row(c).Height(36).Padding(0, 14, 4, 14).Gap(8).AlignItems(ui.Center).Children(func() {
		ui.Column(c).Grow(1).Basis(0).Children(func() {
			// 有当日汇率且多币种：折算主货币带 ≈，悬停给分列；否则分币种并列（同 Tauri 摘要条）
			parts := fmtCurTotals(monthSpendByCur(a.bills, now, cur), cur)
			label := parts
			if cv, ok := a.billConv(cur); ok {
				label = approx(cur, monthSpend(a.bills, now, cv))
			}
			tipOf(c, text(c, fmt.Sprintf(tr("本月 %s"), label), 13, 18, 600, k.fg).SingleLine(), parts)
			sub := tr("未来 7 天没有到期账单")
			if len(upcoming) > 0 {
				sub = fmt.Sprintf(tr("未来 7 天有 %d 笔到期"), len(upcoming))
			}
			ui.Row(c).Children(func() {
				if n := len(billsOverdue(a.bills, now)); n > 0 {
					text(c, trn("%d 笔逾期", n), 10, 14, 500, k.danger).SingleLine().Shrink(0)
					text(c, " · ", 10, 14, 400, k.muted).Shrink(0)
				}
				text(c, sub, 10, 14, 400, k.muted).SingleLine()
			})
		})
		if v, ok := miniSegmented(c, k, a.billView, [][2]string{{"week", trAs("周", "Week")}, {"month", trAs("月", "Month")}}); ok {
			a.billView = v
			cur := a.store.Settings()
			cur.BillView = v
			_ = a.store.SetSettings(cur)
		}
		if a.iconButton(c, k, "chart-column", 22, 14, tr("消费分析")) {
			a.billAnalytics = !a.billAnalytics
		}
		if a.iconButton(c, k, "plus", 22, 14, tr("添加订阅")) {
			a.openBillForm(nil)
		}
	})
	ui.Scroll(c).Grow(1).Scrollbars(false).Children(func() {
		ui.Column(c).Padding(4, 14, 8, 14).Gap(8).Children(func() {
			// AddBillFlow / BillAnalytics 弹层：fade-in + 自下 8px 滑入，100ms ease；无离场动画
			bv := 0
			if a.billView == "month" {
				bv = 1
			}
			a.swapView(ui.Column(c), "bill-view", bv).Children(func() {
				if bv == 1 {
					a.billMonthGrid(c, k, now)
				} else {
					a.billWeekStrip(c, k, now)
				}
			})
			// 选中日不再单列一块（C1 / F2b）：列表里高亮该日的账单并滚过去，右侧给一行说明
			ui.Column(c).Children(func() {
				ui.Row(c).Padding(0, 4, 4, 4).Gap(6).AlignItems(ui.Center).Children(func() {
					if v, ok := miniSegmented(c, k, a.billFilter, [][2]string{{"upcoming", "即将到期"}, {"all", "全部"}}); ok {
						a.billFilter = v
					}
					label := monthDay(a.billDay)
					switch int(math.Round(a.billDay.Sub(dayStart(now)).Hours() / 24)) {
					case 0:
						label = tr("今天")
					case 1:
						label = tr("明天")
					}
					n := len(a.billsOnDay(a.billDay))
					hint := fmt.Sprintf(tr("%s · %d 笔"), label, n)
					if n == 0 {
						hint = fmt.Sprintf(tr("%s 没有到期"), label)
					}
					text(c, hint, 10, 14, 400, k.muted).SingleLine().Grow(1).Basis(0).TextAlign(ui.End)
				})
				a.swapView(ui.Column(c), "bill-filter", map[string]int{"upcoming": 0, "all": 1}[a.billFilter]).Children(func() { a.billList(c, k, cur, now) })
			})
			a.billTrend(c, k, cur, now)
		})
	})
}

// billsOnDay：某天有一期到期的账单。
func (a *app) billsOnDay(day time.Time) []store.Bill {
	var out []store.Bill
	for _, b := range a.bills {
		if len(billOccurrences(b, day, day.AddDate(0, 0, 1))) > 0 {
			out = append(out, b)
		}
	}
	return out
}

// billUpcomingSegs（C1）：即将到期按 已逾期 / 今天 / 7 天内 / 30 天内 分段；选中日的账单即使在 30 天外也并进来。
func (a *app) billUpcomingSegs(now time.Time) []struct {
	title string
	items []store.Bill
} {
	segs := []struct {
		title string
		items []store.Bill
	}{{title: "已逾期"}, {title: "今天"}, {title: "7 天内"}, {title: "30 天内"}}
	list := append(billsOverdue(a.bills, now), billsDueWithin(a.bills, now, 30)...)
	for _, b := range a.billsOnDay(a.billDay) {
		if !slices.ContainsFunc(list, func(x store.Bill) bool { return x.ID == b.ID }) {
			list = append(list, b)
		}
	}
	slices.SortStableFunc(list, compareBills)
	today := dayStart(now)
	for _, b := range list {
		d := int(math.Round(dayStart(b.NextDueAt).Sub(today).Hours() / 24))
		switch {
		case d < 0:
			segs[0].items = append(segs[0].items, b)
		case d == 0:
			segs[1].items = append(segs[1].items, b)
		case d < 7:
			segs[2].items = append(segs[2].items, b)
		default:
			segs[3].items = append(segs[3].items, b)
		}
	}
	return segs
}

func (a *app) billList(c *ui.Context, k tokens, cur string, now time.Time) {
	defer func() { a.billJump = false }() // 选中日没有可滚到的行时也别留到下次
	if a.billFilter != "all" {
		segs := a.billUpcomingSegs(now)
		if len(segs[0].items)+len(segs[1].items)+len(segs[2].items)+len(segs[3].items) == 0 {
			text(c, tr("未来 30 天没有到期账单"), 11, 16, 400, k.muted).Padding(8, 0).TextAlign(ui.Center).FillWidth()
			return
		}
		ui.Column(c).Gap(2).Children(func() {
			for _, g := range segs {
				if len(g.items) == 0 {
					continue
				}
				ui.Column(c).Key("bseg-" + g.title).Transition(rowFollow).Children(func() { // 上面的分组增删行时整组跟着平移
					sum := map[string]float64{}
					for _, b := range g.items {
						sum[billCur(b, cur)] += b.Amount
					}
					ui.Row(c).Padding(4, 6, 2, 6).Gap(6).Children(func() {
						title := text(c, tr(g.title), 10, 14, 500, k.muted)
						if g.title == "已逾期" {
							title.TextColor(k.danger)
						}
						text(c, fmt.Sprintf(tr("%d 笔 · %s"), len(g.items), fmtCurTotals(sum, cur)), 10, 14, 400, k.muted.Alpha(0.8)).SingleLine()
					})
					ui.Column(c).Gap(2).Children(func() {
						for _, b := range g.items {
							a.rowInView = true // 账单列表不做窗口化
							a.billRow(c, k, b, cur, now, "list")
						}
					})
				})
			}
		})
		return
	}
	list := slices.Clone(a.bills)
	slices.SortStableFunc(list, compareBills)
	if len(list) == 0 {
		empty := tr("未来 7 天没有到期账单")
		if a.billFilter == "all" {
			empty = tr("还没有账单")
		}
		text(c, empty, 11, 16, 400, k.muted).Padding(8, 0).TextAlign(ui.Center).FillWidth()
		return
	}
	var subs, cards []store.Bill
	for _, b := range list {
		if b.Kind == "creditCard" {
			cards = append(cards, b)
		} else {
			subs = append(subs, b)
		}
	}
	headers := len(subs) > 0 && len(cards) > 0
	ui.Column(c).Gap(2).Children(func() {
		for _, g := range []struct {
			label string
			items []store.Bill
		}{{tr("订阅"), subs}, {tr("还款"), cards}} {
			if len(g.items) == 0 {
				continue
			}
			ui.Column(c).Key("bg-" + g.label).Transition(rowFollow).Children(func() {
				if headers {
					text(c, g.label, 10, 14, 500, k.muted).Padding(4, 6, 2, 6)
				}
				ui.Column(c).Gap(2).Children(func() {
					for _, b := range g.items {
						a.rowInView = true
						a.billRow(c, k, b, cur, now, "list")
					}
				})
			})
		}
	})
}

// billAvatar 同 Tauri BillAvatar：目录品牌图 → 首字色块。
func billAvatar(c *ui.Context, b store.Bill, size float32) { billLogo(c, b.CatalogID, b.Name, size) }

// billRow：头像 24 + 名称/周期金额 + 悬停操作（信用卡「标记已还」、更多）+ 行尾到期徽标。
func (a *app) billRow(c *ui.Context, k tokens, b store.Bill, cur string, now time.Time, scope string) {
	if b.Currency != "" {
		cur = b.Currency
	}
	inactive := b.Status != "active"
	paid := store.CardPaidForCurrentCycle(b, now)
	// 增删 / 换组时平移（模式 h）
	row := ui.Column(c).Padding(6).Radius(rr(10)).Key(scope + "-" + b.ID).Transition(a.rowMove("bill-"+scope, b.ID))
	if scope == "list" && len(billOccurrences(b, a.billDay, a.billDay.AddDate(0, 0, 1))) > 0 { // 周 / 月格选中的那天：描边并滚过去（C1）
		row.Border(1.5, stok(c).primary.Alpha(0.55))
		if a.billJump {
			row.ScrollIntoView()
			a.billJump = false
		}
	}
	if scope == "list" {
		a.jumpRow(c, row, "bill-"+b.ID)
	}
	hovered := row.Hovered()
	rowBg := ui.Transparent
	if hovered {
		rowBg = k.track
	}
	fadeColor(row, "bg", rowBg, tweenTw) // BillList 行：colors 150ms
	row.Children(func() {
		ui.Row(c).Gap(8).AlignItems(ui.Center).Children(func() {
			billAvatar(c, b, 24)
			ui.Column(c).Grow(1).Basis(0).Children(func() {
				name := text(c, b.Name, 12, 17, 500, k.fg).SingleLine()
				if inactive {
					name.TextColor(k.muted).Strikethrough()
				}
				sub := tr(cycleLabels[max(0, slices.Index(cycleNames, b.Cycle))])
				if b.Kind == "creditCard" {
					sub = fmt.Sprintf(tr("每月 %d 日还款"), b.PayDay())
				}
				if b.Amount != 0 {
					amt := money(cur, b.Amount)
					if cardPeriodPending(b, now) { // 本期金额还没填：先按上期预估
						amt = "≈" + amt
					}
					sub += " · " + amt
				}
				if b.Kind == "subscription" && !inactive && len(b.History) == 0 && b.TrialDays(now) < 0 {
					sub += " · " + tr("首次扣款")
				}
				if b.PayMethod != "" {
					sub += " · " + b.PayMethod
				}
				switch b.Status {
				case "paused":
					sub += " · " + tr("已暂停")
				case "canceled":
					sub += " · " + tr("已取消")
				}
				text(c, sub, 10, 14, 400, k.muted).SingleLine()
			})
			overdue := b.OverdueDays(now) > 0
			if b.Kind == "creditCard" && !inactive && !paid && a.paying != b.ID {
				pay := false
				if overdue { // 逾期的不用悬停也看得到
					pay = reviewBtn(c, k, "bpay-"+b.ID, tr("标记已还"))
				} else {
					pay = ghostIconButton(c, k, "bpay-"+b.ID, "check", tr("标记已还"), 20, 12, false, hovered).Clicked()
				}
				if pay {
					a.paying, a.payAmount = b.ID, ""
					if b.Amount != 0 {
						a.payAmount = fmtAmount(b.Amount)
					}
				}
			}
			more := ghostIconButton(c, k, "bmore-"+b.ID, "ellipsis", fmt.Sprintf(tr("「%s」更多操作"), b.Name), 20, 12, false, hovered)
			more.Menu(func(m *ui.Menu) { a.billMenu(c, m, b, scope) })
			if inactive {
				return
			}
			if paid {
				text(c, fmt.Sprintf(tr("已还 · 下期 %d/%d"), b.NextDueAt.Month(), b.NextDueAt.Day()), 10, 14, 400, k.ok).Padding(1, 4).Radius(rr(6)).Background(k.ok.Alpha(0.1))
				return
			}
			if td := b.TrialDays(now); td >= 0 { // C3：试用期内行尾给试用倒计时
				label := trn("试用剩 %d 天", td)
				if td == 0 {
					label = tr("试用今天结束")
				}
				billChip(c, k, "btrial-"+b.ID, label, false)
				return
			}
			if !overdue && cardPeriodPending(b, now) && a.periodEdit != b.ID && billChip(c, k, "bperiod-"+b.ID, tr("填本期金额"), true) { // C4
				a.periodEdit, a.periodAmount = b.ID, ""
				if b.Amount != 0 {
					a.periodAmount = fmtAmount(b.Amount)
				}
			}
			label, tone := billDueBadge(b, now)
			badge := text(c, label, 10, 14, 400, k.muted).Padding(1, 4).Radius(rr(6))
			switch tone {
			case "overdue":
				badge.TextColor(k.danger).Background(k.danger.Alpha(0.1))
			case "today":
				badge.TextColor(k.amberText).Background(k.amberBar.Alpha(0.15))
			}
		})
		if a.periodEdit == b.ID {
			a.billPeriodEditor(c, k, b, cur)
		}
		if scope != "cal" && keepAsk(b, now) { // C2：扣费前问一句
			a.billKeepStrip(c, k, b, cur)
		}
		if a.paying == b.ID {
			ui.Row(c).Margin(6, 0, 0, 32).Gap(6).AlignItems(ui.Center).Children(func() {
				text(c, tr("本期实付"), 10, 14, 400, k.muted)
				ui.Row(c).Width(80).Height(22).Padding(0, 6).Radius(rr(8)).Border(1, k.inputBorder).AlignItems(ui.Center).Children(func() {
					ui.TextInputBase(c, &a.payAmount).Grow(1).Font(fontSans).FontSize(12).FixedLineHeight(17).TextColor(k.fg).AutoFocus().
						OnTextKey(func(key ui.TextKey) bool {
							switch key.Key {
							case ui.KeyEnter:
								a.payAmount = key.Text()
								a.confirmPaid(c, b, cur)
								return true
							case ui.KeyEscape:
								a.paying = ""
								return true
							}
							return false
						})
				})
				if a.iconButton(c, k, "check", 20, 12, tr("确认已还")) {
					a.confirmPaid(c, b, cur)
				}
				if a.iconButton(c, k, "x", 20, 12, tr("取消")) {
					a.paying = ""
				}
			})
		}
	})
}

func (a *app) confirmPaid(c *ui.Context, b store.Bill, cur string) {
	v, err := strconv.ParseFloat(strings.TrimSpace(a.payAmount), 64)
	if err != nil || v < 0 {
		a.showHUD("warn", tr("金额无效"))
		return
	}
	_ = a.store.MarkPaid(b.ID, v, a.now())
	a.paying = ""
	a.showHUD("ok", fmt.Sprintf(tr("「%s」本期已还 %s"), b.Name, money(cur, v)))
	a.reload()
}

// markPaidNow：提醒气泡里的「标记已还」——按账单金额记一笔（可撤销）。提醒还挂着时可能已在别处还了，那时不重复记。
func (a *app) markPaidNow(was store.Bill) {
	i := slices.IndexFunc(a.store.Bills(), func(b store.Bill) bool { return b.ID == was.ID })
	if i < 0 || !a.store.Bills()[i].NextDueAt.Equal(was.NextDueAt) {
		return
	}
	before := a.store.Bills()[i]
	_ = a.store.MarkPaid(before.ID, before.Amount, a.now())
	a.showHUDUndo("ok", fmt.Sprintf(tr("「%s」本期已还 %s"), before.Name, money(billCur(before, a.store.Settings().Currency), before.Amount)), func() {
		a.store.DeleteBill(before.ID) // 整条换回去：UpdateBill 会清掉提醒记录，撤销后当天又提醒一次
		_ = a.store.RestoreBill(before)
		a.reload()
	})
	a.reload()
}

func (a *app) billMenu(c *ui.Context, m *ui.Menu, b store.Bill, scope string) {
	if m.Item(tr("编辑")).Chosen() {
		if scope == "today" || scope == "cal" { // 同 Tauri TodayPage / TaskCalendar onEdit：切到订阅子页（编辑框只在那里渲染）
			a.focusBill(b.ID)
		}
		a.openBillForm(&b)
	}
	set := func(status, msg string) {
		b.Status = status
		_ = a.store.UpdateBill(b)
		a.showHUD("ok", fmt.Sprintf(msg, b.Name))
		a.reload()
	}
	if b.Status == "active" {
		if m.Item(tr("暂停（不再提醒）")).Chosen() {
			set("paused", tr("已暂停「%s」"))
		}
		if m.Item(tr("标记已取消")).Chosen() {
			set("canceled", tr("已标记取消「%s」"))
		}
	} else if m.Item(tr("恢复启用")).Chosen() {
		set("active", tr("已恢复「%s」"))
	}
	m.Separator()
	if m.Item(tr("删除")).Chosen() {
		removed := b
		if a.store.DeleteBill(b.ID) {
			a.showHUDStep("ok", fmt.Sprintf(tr("已删除「%s」"), b.Name), func() {
				_ = a.store.RestoreBill(removed)
				a.reload()
			})
		}
		a.reload()
	}
}

// billWeekStrip：7 天日期胶囊 + 到期服务图标点，选中格为主色实底。
func (a *app) billWeekStrip(c *ui.Context, k tokens, now time.Time) {
	s := stok(c)
	from := dayStart(now)
	ui.Row(c).Padding(4).Gap(4).Radius(rr(14)).Background(k.track).Children(func() {
		for i := range 7 {
			day := from.AddDate(0, 0, i)
			var due []store.Bill
			for _, b := range a.bills {
				if len(billOccurrences(b, day, day.AddDate(0, 0, 1))) > 0 {
					due = append(due, b)
				}
			}
			sel := day.Equal(a.billDay)
			cell := ui.Box(c).Grow(1).Basis(0).Height(65).Radius(rr(10)).Key(day.Format("0102"))
			wcol, dcol := k.muted, k.fg
			hoverBg := ui.Transparent
			if sel {
				wcol, dcol = gray(0.985, 0.8), gray(0.985, 1)
			} else if cell.Hovered() {
				hoverBg = k.track
			}
			fadeColor(cell, "bg", hoverBg, tweenTw) // 日格 colors 150ms
			wcol, dcol = cell.AnimateColor("w", wcol, tweenTw), cell.AnimateColor("d", dcol, tweenTw)
			cell.Children(func() {
				if sel { // 选中块：换日时从旧日格伸过来（stretchThumb）
					a.stretchThumb(c, "bill-week", i, cell, 0).Radius(rr(10)).Background(s.primary)
				}
				// 日格内容绝对定位、排在滑块之后（mygo 绝对定位元素压在流内兄弟之上）
				ui.Column(c).Absolute().Top(0).Left(0).Right(0).Bottom(0).Padding(6, 2).Gap(4).AlignItems(ui.Center).Children(func() {
					text(c, weekdayChar(int(day.Weekday())), 10, 14, 400, wcol)
					text(c, itoa(day.Day()), 12, 17, 600, dcol)
					ui.Row(c).Height(14).Gap(2).AlignItems(ui.Center).Children(func() {
						if len(due) == 0 {
							bc := s.inputBorder
							if sel {
								bc = gray(0.985, 0.4)
							}
							ui.Box(c).Size(8, 8).Radius(4).Border(1, bc).BorderStyle(ui.BorderDashed)
							return
						}
						billAvatar(c, due[0], 14)
						if len(due) > 1 {
							text(c, "+"+itoa(len(due)-1), 10, 14, 400, wcol)
						}
					})
				})
			})
			if cell.Clicked() {
				a.billDay, a.billJump = day, true
			}
		}
	})
}

// billMonthGrid：周一起排的月历，周期色点（右上，最多两色）+ 首笔头像 + 图例与统计。
func (a *app) billMonthGrid(c *ui.Context, k tokens, now time.Time) {
	s := stok(c)
	first := time.Date(now.Year(), now.Month()+time.Month(a.billMonth), 1, 0, 0, 0, 0, now.Location())
	end := first.AddDate(0, 1, 0)
	lead := (int(first.Weekday()) + 6) % 7
	days := end.AddDate(0, 0, -1).Day()
	rows := (lead + days + 6) / 7
	gridStart := first.AddDate(0, 0, -lead)
	today := dayStart(now)
	ui.Column(c).Padding(8).Radius(rr(14)).Background(k.track).Children(func() {
		ui.Row(c).Margin(0, 0, 4, 0).Gap(4).AlignItems(ui.Center).Children(func() {
			text(c, monthYear(first), 11, 16, 600, k.fg).Padding(0, 0, 0, 4).Grow(1)
			if a.billMonth != 0 {
				b := ui.Box(c).Padding(2, 6).Radius(rr(8))
				b.Children(func() { text(c, tr("今天"), 10, 14, 400, k.muted) })
				if b.Clicked() {
					a.billMonth = 0
				}
			}
			if a.iconButton(c, k, "chevron-left", 18, 12, tr("上个月")) {
				a.billMonth--
			}
			if a.iconButton(c, k, "chevron-right", 18, 12, tr("下个月")) {
				a.billMonth++
			}
		})
		ui.Row(c).Gap(4).Children(func() {
			for _, w := range []int{1, 2, 3, 4, 5, 6, 0} {
				text(c, weekdayChar(w), 10, 14, 400, k.muted).Grow(1).Basis(0).Padding(2, 0).TextAlign(ui.Center)
			}
		})
		ui.Column(c).Margin(4, 0, 0, 0).Gap(4).Children(func() {
			for r := range rows {
				ui.Row(c).Gap(4).Key("r" + itoa(r)).Children(func() {
					for col := range 7 {
						day := gridStart.AddDate(0, 0, r*7+col)
						in := !day.Before(first) && day.Before(end)
						var due []store.Bill
						var cycles []string
						for _, b := range a.bills {
							if len(billOccurrences(b, day, day.AddDate(0, 0, 1))) > 0 {
								due = append(due, b)
								if !slices.Contains(cycles, b.Cycle) {
									cycles = append(cycles, b.Cycle)
								}
							}
						}
						sel := day.Equal(a.billDay)
						cell := ui.Column(c).Grow(1).Basis(0).Height(44).Padding(4, 0, 0, 0).Radius(rr(10)).AlignItems(ui.Center).Key(day.Format("0102"))
						col := k.fg
						switch {
						case sel:
							cell.Background(s.primary)
							col = gray(0.985, 1)
						case in:
							cell.Background(k.track)
						default:
							cell.Background(k.track.Alpha(0.6))
							col = k.muted.Alpha(0.7)
						}
						weight := 400
						if day.Equal(today) && !sel {
							col, weight = s.primary, 600
						}
						cell.Children(func() {
							ui.Row(c).Absolute().Top(4).Right(4).Gap(2).Children(func() {
								for _, cy := range cycles[:min(2, len(cycles))] {
									ui.Box(c).Size(6, 6).Radius(3).Background(cycleColors[cy])
								}
							})
							text(c, itoa(day.Day()), 11, 16, weight, col)
							if len(due) > 0 {
								ui.Row(c).Margin(1, 0, 0, 0).Children(func() { billAvatar(c, due[0], 14) })
							}
						})
						if cell.Clicked() {
							a.billDay, a.billJump = day, true
						}
					}
				})
			}
		})
		ui.Row(c).Margin(8, 0, 0, 0).Padding(0, 4).Gap(10).Wrap().Children(func() {
			for i, cy := range cycleNames {
				ui.Row(c).Gap(4).AlignItems(ui.Center).Children(func() {
					ui.Box(c).Size(6, 6).Radius(3).Background(cycleColors[cy])
					text(c, tr(cycleLabels[i]), 10, 14, 400, k.muted)
				})
			}
		})
		var active, paused, canceled, renewed, upcoming int
		for _, b := range a.bills {
			if b.Kind != "subscription" {
				continue
			}
			switch b.Status {
			case "active":
				active++
			case "paused":
				paused++
			default:
				canceled++
			}
			for _, p := range b.History {
				if !p.Period.Before(first) && p.Period.Before(end) {
					renewed++
				}
			}
			if b.Status == "active" {
				due := b.NextDueAt
				for g := 0; due.Before(end) && g < 8; g++ {
					if !due.Before(first) && !due.Before(today) {
						upcoming++
					}
					due = b.Advance(due)
				}
			}
		}
		ui.Row(c).Margin(6, 0, 0, 0).Padding(0, 4).Gap(12).Wrap().Children(func() {
			for _, st := range []struct {
				n     int
				label string
				col   ui.Color
			}{{active, "活跃", s.primary}, {paused, "已暂停", k.amberBar}, {canceled, "已取消", k.danger}, {renewed, "已续订", k.ok}, {upcoming, "即将续订", k.amberBar}} {
				ui.Row(c).Gap(3).Children(func() {
					text(c, capCount(st.n), 10, 14, 600, st.col)
					text(c, tr(st.label), 10, 14, 400, k.muted)
				})
			}
		})
	})
}

// ---- 添加 / 编辑 ----

// nextMonthlyDue：「每月 N 日还款」的下一个还款日（今天即今天；短月钳到月末）。
func nextMonthlyDue(day int, now time.Time) time.Time {
	at := func(y int, m time.Month) time.Time {
		last := time.Date(y, m+1, 0, 0, 0, 0, 0, now.Location()).Day()
		return time.Date(y, m, min(day, last), 0, 0, 0, 0, now.Location())
	}
	if t := at(now.Year(), now.Month()); !t.Before(dayStart(now)) {
		return t
	}
	return at(now.Year(), now.Month()+1)
}

// miniSegmented 是 Tauri Segmented size="xs"：槽高 22，项 18 高、10/14 字。
func miniSegmented(c *ui.Context, k tokens, value string, opts [][2]string) (string, bool) {
	picked, changed := value, false
	seg := ui.Row(c).Height(22).Padding(2).Radius(rr(10)).Background(k.track).InsetShadow(0, 1, 2, 0, k.insetShadow)
	k.th.SegTrack(seg)
	seg.Children(func() {
		for _, o := range opts {
			sel := value == o[0]
			b := ui.Box(c).Height(18).Padding(2, 6).Radius(rr(8)).Center().Key("ms-" + o[0])
			w, col := 400, k.muted
			if sel {
				w, col = 500, k.fg
				b.Background(k.pill).Shadow(0, 1, 2, 0, k.pillShadow)
				if !k.dark {
					b.InsetShadow(0, 1, 0, 0, k.pillHighlight)
				}
				k.th.SegThumb(b)
			}
			b.Children(func() { text(c, tr(o[1]), 10, 14, w, col) })
			if b.Clicked() && !sel {
				picked, changed = o[0], true
			}
		}
	})
	return picked, changed
}

// smallButton 是 Tauri Button size="sm"（白底描边主键，图标 14 + 文字）。
func smallButton(c *ui.Context, k tokens, icon, label string) bool {
	s := stok(c)
	b := ui.Row(c).Height(28).Padding(0, 10).Gap(4).Radius(rr(10)).Background(s.btn).Border(1, s.btnBorder).Shadow(0, 1, 2, 0, s.btnShadow).AlignItems(ui.Center)
	b.Children(func() {
		licon(c, icon, 14, s.btnFg)
		text(c, label, 12, 17, 500, s.btnFg)
	})
	return b.Clicked()
}
