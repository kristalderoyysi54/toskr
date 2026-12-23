package main

import (
	"encoding/csv"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"time"

	"github.com/egoist/mygo"
	"github.com/egoist/mygo/ui"

	"github.com/toskr/native/internal/store"
)

// 往期扣款（12-23 清单 任12 / 任13 / 任14）：行下展开能改、能删、能补；标记已还、改动、取消都能撤销；按月度 / 年度导出 CSV；取消时带去官网。

// billHist：订阅页里展开着往期的那一笔。
type billHist struct {
	id     string
	all    bool   // 全部列出（先露最近 billHistShown 笔）
	edit   int    // 正在改金额的是第几笔（History 下标）；-1 = 没有
	amount string // 改金额 / 补一笔的金额
	adding bool
	date   time.Time
}

const billHistShown = 6

func (a *app) openBillHist(b store.Bill, scope string) {
	if scope != "list" { // 今天页、月历里的行不展开：切到订阅页的那一行
		a.focusBill(b.ID)
	}
	a.billHist = billHist{id: b.ID, edit: -1}
}

// putBillBack：撤销用，整条换回去。UpdateBill 会清掉提醒记录，撤销后当天又提醒一次。
func (a *app) putBillBack(before store.Bill) {
	a.store.DeleteBill(before.ID)
	_ = a.store.RestoreBill(before)
	a.reload()
}

// payBill：标记已还，记一笔 v（0 就记 0），可撤销。
func (a *app) payBill(before store.Bill, v float64) {
	_ = a.store.MarkPaid(before.ID, v, a.now())
	a.showHUDUndo("ok", fmt.Sprintf(tr("「%s」本期已还 %s"), before.Name, money(billCur(before, a.store.Settings().Currency), v)), func() { a.putBillBack(before) })
	a.reload()
}

// setHistory：换掉一笔账单的往期，可撤销。
func (a *app) setHistory(b store.Bill, hist []store.Payment, msg string) {
	before := b
	slices.SortStableFunc(hist, func(x, y store.Payment) int { return x.At.Compare(y.At) })
	b.History = hist[max(0, len(hist)-store.BillHistoryMax):]
	_ = a.store.UpdateBill(b)
	a.showHUDUndo("ok", msg, func() { a.putBillBack(before) })
	a.reload()
}

func parseMoney(s string) (float64, bool) {
	v, err := strconv.ParseFloat(strings.TrimSpace(s), 64)
	return v, err == nil && v >= 0
}

func (a *app) billHistList(c *ui.Context, k tokens, b store.Bill, cur string) {
	h := &a.billHist
	moneyIn := func(label string, done func(float64), cancel func()) { // 金额框：回车确定，Esc 取消
		ok := func(s string) {
			if v, valid := parseMoney(s); valid {
				done(v)
			} else {
				a.showHUD("warn", tr("金额无效"))
			}
		}
		ui.Row(c).Width(72).Height(20).Padding(0, 6).Radius(rr(7)).Border(1, stok(c).primary.Alpha(0.6)).AlignItems(ui.Center).Shrink(0).Children(func() {
			ui.TextInputBase(c, &h.amount).Grow(1).Font(fontSans).FontSize(11).FixedLineHeight(16).TextColor(k.fg).AutoFocus().Label(label).OnTextKey(func(key ui.TextKey) bool {
				switch key.Key {
				case ui.KeyEnter:
					ok(key.Text())
					return true
				case ui.KeyEscape:
					cancel()
					return true
				}
				return false
			})
		})
		if a.iconButton(c, k, "check", 20, 12, tr("保存")) {
			ok(h.amount)
		}
		if a.iconButton(c, k, "x", 20, 12, tr("取消")) {
			cancel()
		}
	}
	ui.Column(c).Margin(6, 0, 2, 32).Gap(1).Key("hist-" + b.ID).Children(func() {
		ui.Row(c).Height(20).Gap(6).AlignItems(ui.Center).Children(func() {
			text(c, tr("往期扣款"), 10, 14, 600, k.fg).SingleLine()
			text(c, trn("%d 笔", len(b.History)), 10, 14, 400, k.muted).SingleLine().Grow(1).Basis(0)
			if reviewLink(c, k, "hist-add", tr("补一笔")) {
				h.adding, h.edit, h.date, h.amount = true, -1, dayStart(a.now()), ""
				if b.Amount != 0 {
					h.amount = fmtAmount(b.Amount)
				}
			}
			if a.iconButton(c, k, "chevron-up", 20, 12, tr("收起")) {
				a.billHist = billHist{}
			}
		})
		if h.adding {
			ui.Row(c).Height(26).Gap(4).AlignItems(ui.Center).Key("hist-new").Children(func() {
				ui.DateInput(c, &h.date).FontSize(11).Grow(1).Label(tr("扣款日期"))
				moneyIn(tr("补记金额"), func(v float64) {
					h.adding = false
					a.setHistory(b, append(slices.Clone(b.History), store.Payment{At: dayStart(h.date), Amount: v, Manual: true}), fmt.Sprintf(tr("「%s」补记 %s %s"), b.Name, monthDay(h.date), money(cur, v)))
				}, func() { h.adding = false })
			})
		}
		n := len(b.History)
		if n == 0 && !h.adding {
			text(c, tr("还没有记过"), 10, 16, 400, k.muted)
		}
		shown := n
		if !h.all {
			shown = min(n, billHistShown)
		}
		for i := n - 1; i >= n-shown; i-- { // 最近的在前
			p := b.History[i]
			row := ui.Row(c).Height(22).Padding(0, 2, 0, 0).Gap(6).AlignItems(ui.Center).Radius(rr(5)).Key("pay-" + itoa(i))
			hov := row.Hovered()
			row.Children(func() {
				text(c, p.At.Format("2006-01-02"), 10, 14, 400, k.muted).FontFeatures("tnum").SingleLine().Shrink(0)
				text(c, payHow(p), 10, 14, 400, k.muted).SingleLine().Grow(1).Basis(0)
				if h.edit == i {
					moneyIn(tr("这一笔的金额"), func(v float64) {
						h.edit = -1
						hist := slices.Clone(b.History)
						hist[i].Amount = v
						a.setHistory(b, hist, fmt.Sprintf(tr("%s 改为 %s"), monthDay(p.At), money(cur, v)))
					}, func() { h.edit = -1 })
					return
				}
				if ghostIconButton(c, k, "pay-rm-"+itoa(i), "trash-2", fmt.Sprintf(tr("删除 %s 这一笔"), monthDay(p.At)), 18, 11, true, hov).Clicked() {
					h.edit = -1
					a.setHistory(b, slices.Delete(slices.Clone(b.History), i, i+1), fmt.Sprintf(tr("已删除 %s 的 %s"), monthDay(p.At), money(cur, p.Amount)))
				}
				amt := tipOf(c, ui.Row(c).Height(18).Padding(0, 4).Radius(rr(5)).AlignItems(ui.Center).Shrink(0).Key("pay-amt-"+itoa(i)).Role(ui.RoleButton).Label(fmt.Sprintf(tr("修改 %s 的金额"), monthDay(p.At))), tr("点一下修改"))
				if amt.Hovered() {
					amt.Background(k.fg.Alpha(0.08))
				}
				amt.Children(func() { text(c, money(cur, p.Amount), 11, 16, 500, k.fg).FontFeatures("tnum").SingleLine() })
				if amt.Clicked() {
					h.edit, h.adding, h.amount = i, false, fmtAmount(p.Amount)
				}
			})
		}
		if n > shown && reviewLink(c, k, "hist-all", trn("还有 %d 笔", n-shown)) {
			h.all = true
		}
	})
}

func payHow(p store.Payment) string {
	if p.Manual {
		return tr("手动")
	}
	return tr("自动")
}

// ---- 恢复启用、取消 ----

// resumeBill：恢复启用。停着的那几期没扣过，下次扣款推到今天起的第一期，不补记。
func (a *app) resumeBill(before store.Bill) {
	b, err := a.store.ResumeBill(before.ID, a.now())
	if err != nil || b.ID == "" {
		return
	}
	a.store.SkipPassedReminders(b.ID, a.now())
	say := tr("已恢复「%s」，下次扣款 %s")
	if b.Kind == "creditCard" {
		say = tr("已恢复「%s」，下次还款 %s")
	}
	a.showHUDUndo("ok", fmt.Sprintf(say, b.Name, fmt.Sprintf("%d/%d", b.NextDueAt.Month(), b.NextDueAt.Day())), func() { a.putBillBack(before) })
	a.reload()
}

// cancelBill：标记已取消。只改 Toskr 里的状态，目录里的服务带「去官网」。
func (a *app) cancelBill(before store.Bill) {
	b := before
	b.Status = "canceled"
	_ = a.store.UpdateBill(b)
	site := billSite(b)
	a.showHUDUndo("ok", fmt.Sprintf(tr("已标记取消「%s」"), b.Name), func() { a.putBillBack(before) })
	if site != "" && !a.store.Settings().Stealth {
		a.hudSub = tr("扣费要去官网停")
		label := tr("去官网")
		if site == appleSubs {
			label = tr("管理订阅")
		}
		a.hudOfferAction(label, "external-link", func() { openLink(site) })
	}
	a.reload()
}

const appleSubs = "https://apps.apple.com/account/subscriptions" // 系统会转到 App Store 的订阅管理

// billSite：目录服务的官网；苹果的服务是订阅管理页；自己填的账单没有。
func billSite(b store.Bill) string {
	i := slices.IndexFunc(billCatalog, func(s catalogService) bool { return s.ID == b.CatalogID })
	if b.CatalogID == "" || i < 0 || billCatalog[i].Domain == "" {
		return ""
	}
	if slices.Contains([]string{"appletv", "applemusic", "icloud"}, b.CatalogID) {
		return appleSubs
	}
	return "https://" + billCatalog[i].Domain
}

// ---- 导出 ----

// billCSV：记账明细，按趋势图正选着的范围（月度 = 近 12 个月，年度 = 近 4 年），从早到晚。返回笔数和最早一笔的日期。
func billCSV(bills []store.Bill, cur, rng string, now time.Time) (out string, n int, first time.Time) {
	from := time.Date(now.Year(), now.Month()-11, 1, 0, 0, 0, 0, now.Location())
	if rng == "year" {
		from = time.Date(now.Year()-3, 1, 1, 0, 0, 0, 0, now.Location())
	}
	type line struct {
		at  time.Time
		row []string
	}
	var lines []line
	for _, b := range bills {
		code := billCur(b, cur)
		for _, o := range currencyOptions { // 「¥ CNY」取后面的代码：¥ 在表格里分不清人民币和日元
			if o[0] == code {
				code = strings.TrimSpace(strings.TrimPrefix(o[1], o[0]))
			}
		}
		cat := tr("信用卡")
		if b.Kind != "creditCard" {
			cat = categoryName(b.Category)
		}
		for _, p := range b.History {
			if !p.At.Before(from) {
				lines = append(lines, line{p.At, []string{p.At.Format("2006-01-02"), b.Name, strconv.FormatFloat(p.Amount, 'f', -1, 64), code, cat, b.PayMethod, payHow(p)}})
			}
		}
	}
	if len(lines) == 0 {
		return "", 0, time.Time{}
	}
	slices.SortStableFunc(lines, func(x, y line) int { return x.at.Compare(y.at) })
	var sb strings.Builder
	sb.WriteString("\ufeff") // 没有它 Excel 会把中文当成别的编码
	w := csv.NewWriter(&sb)
	_ = w.Write([]string{tr("日期"), tr("名称"), tr("金额"), tr("币种"), tr("分类"), tr("支付方式"), tr("记录方式")})
	for _, l := range lines {
		_ = w.Write(l.row)
	}
	w.Flush()
	return sb.String(), len(lines), lines[0].at
}

var saveCSVDialog = func(name string) (string, error) { // 测试替换
	home, _ := os.UserHomeDir()
	return mygo.Dialog.Save(mygo.SaveDialogOptions{Title: tr("导出扣款记录"), DefaultPath: filepath.Join(home, "Desktop", name), CreateDirectories: true,
		Filters: []mygo.FileFilter{{Name: "CSV", Extensions: []string{"csv"}}}})
}

func (a *app) exportBillCSV() {
	now := a.now()
	body, n, first := billCSV(a.bills, a.store.Settings().Currency, a.billRange, now)
	if n == 0 {
		a.showHUD("info", tr("这段时间没有扣款记录"))
		return
	}
	go func() {
		path, err := saveCSVDialog(fmt.Sprintf(tr("扣款记录-%s至%s.csv"), first.Format("20060102"), now.Format("20060102")))
		if err != nil || path == "" {
			return
		}
		err = os.WriteFile(path, []byte(body), 0o600)
		a.onMain(func() {
			if err != nil {
				a.showHUD("warn", fmt.Sprintf(tr("导出失败：%s"), errText(err)))
				return
			}
			a.showHUD("ok", trn("已导出 %d 笔，从 %s 开始", n, first.Format("2006-01-02")))
			if !a.store.Settings().Stealth {
				a.hudSub = trn("每张账单只留最近 %d 笔", store.BillHistoryMax)
			}
		})
	}()
}

func init() {
	for k, v := range map[string]string{
		"往期扣款": "Past charges", "%d 笔": "%d {charge|charges}", "补一笔": "Add one", "扣款日期": "Charge date", "补记金额": "Amount to add", "还没有记过": "Nothing recorded yet",
		"这一笔的金额": "Amount", "「%s」补记 %s %s": "Added to “%s”: %s %s", "%s 改为 %s": "%s changed to %s", "删除 %s 这一笔": "Delete the %s charge", "已删除 %s 的 %s": "Deleted %s: %s",
		"修改 %s 的金额": "Edit the %s amount", "点一下修改": "Click to edit", "还有 %d 笔": "%d more", "手动": "Manual", "自动": "Automatic",
		"已恢复「%s」，下次扣款 %s": "Resumed “%s”, next charge %s", "已恢复「%s」，下次还款 %s": "Resumed “%s”, next payment %s",
		"扣费要去官网停": "Billing stops only on its website", "去官网": "Open website", "管理订阅": "Manage subscriptions", "打开官网": "Open website",
		"日期": "Date", "名称": "Name", "金额": "Amount", "币种": "Currency", "分类": "Category", "支付方式": "Payment method", "记录方式": "Recorded",
		"导出扣款记录": "Export charges", "导出 CSV": "Export CSV", "这段时间没有扣款记录": "No charges in this period", "扣款记录-%s至%s.csv": "charges-%s-to-%s.csv",
		"已导出 %d 笔，从 %s 开始": "Exported %d {charge|charges}, from %s", "每张账单只留最近 %d 笔": "Each bill keeps its latest %d charges",
		"按趋势图选的范围导出，每张账单只留最近 %d 笔": "Exports the range shown in the chart. Each bill keeps its latest %d charges.",
		"已更新「%s」，补记往期 %d 笔":        "Updated “%s”, {charge|charges} recorded: %d", "已有手动记录，没有补记往期": "It has manual records, so past charges were not rebuilt",
	} {
		if _, ok := en[k]; !ok {
			en[k] = v
		}
	}
}
