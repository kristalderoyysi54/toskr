package main

import (
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"

	"github.com/toskr/native/internal/store"
)

func billNamed(t *testing.T, a *app, name string) store.Bill {
	t.Helper()
	bs := a.store.Bills()
	i := slices.IndexFunc(bs, func(b store.Bill) bool { return b.Name == name })
	if i < 0 {
		t.Fatalf("没有账单 %s", name)
	}
	return bs[i]
}

// 任12：改备注不动还款日（已还的还是已还，逾期的还是逾期）；恢复启用不补记；编辑补填开始日期按期重建，有手动记录就不动。
func TestBillEditKeepsLedger(t *testing.T) {
	a, _, card := overdueSeed(t)
	save := func(name string, change func(f *billForm)) store.Bill {
		t.Helper()
		b := billNamed(t, a, name)
		a.openBillForm(&b)
		change(&a.billForm)
		a.saveBillForm()
		return billNamed(t, a, name)
	}
	if b := save(card.Name, func(f *billForm) { f.note = "改了备注" }); !b.NextDueAt.Equal(card.NextDueAt) || b.Note != "改了备注" || b.OverdueDays(rdNow) == 0 {
		t.Fatalf("逾期的卡改备注不该跳到下一期：%v → %v", card.NextDueAt, b.NextDueAt)
	}
	a.payBill(billNamed(t, a, card.Name), 0)
	paid := billNamed(t, a, card.Name)
	if paid.History[0].Amount != 0 {
		t.Fatalf("填 0 就记 0：%+v", paid.History)
	}
	if b := save(card.Name, func(f *billForm) { f.note = "再改" }); !store.CardPaidForCurrentCycle(b, rdNow) {
		t.Fatal("已还的卡改备注后还是已还")
	}
	if b := save(card.Name, func(f *billForm) { f.repayDay = "20" }); b.NextDueAt.Day() != 20 {
		t.Fatalf("还款日改了就按新的：%v", b.NextDueAt)
	}
	a.hudUndo = nil

	day := dayStart(rdNow) // 12-04
	a.store.AddBill(store.Bill{Kind: "subscription", Name: "健身房", Amount: 200, Cycle: "monthly", Status: "paused", NextDueAt: day.AddDate(0, -5, 1)})
	a.reload()
	before := billNamed(t, a, "健身房")
	a.resumeBill(before)
	a.store.RollForward(rdNow)
	if b := billNamed(t, a, "健身房"); b.Status != "active" || !b.NextDueAt.Equal(day.AddDate(0, 0, 1)) || len(b.History) != 0 || a.hudText != "已恢复「健身房」，下次扣款 12/5" {
		t.Fatalf("恢复不补记：%+v %q", b, a.hudText)
	}
	a.hudUndo()
	if b := billNamed(t, a, "健身房"); b.Status != "paused" || !b.NextDueAt.Equal(before.NextDueAt) {
		t.Fatalf("撤销回到暂停：%+v", b)
	}

	b := save("iCloud+", func(f *billForm) { f.start = day.AddDate(0, -3, 2) })
	if len(b.History) != 3 || a.hudText != "已更新「iCloud+」，补记往期 3 笔" {
		t.Fatalf("补填开始日期要补记 3 期：%+v %q", b.History, a.hudText)
	}
	b.History[1].Amount = 6 // 那期当时是别的价
	_ = a.store.UpdateBill(b)
	if b = save("iCloud+", func(f *billForm) { f.start = day.AddDate(0, -4, 2) }); len(b.History) != 4 || b.History[2].Amount != 6 {
		t.Fatalf("重建时沿用原来那期的金额：%+v", b.History)
	}
	b.History[0].Manual = true
	_ = a.store.UpdateBill(b)
	if b = save("iCloud+", func(f *billForm) { f.start = day.AddDate(0, -1, 2) }); len(b.History) != 4 || a.hudSub != "已有手动记录，没有补记往期" {
		t.Fatalf("有手动记录不动：%d %q", len(b.History), a.hudSub)
	}
}

// 任13：行下展开往期；点金额改、悬停删、补一笔，都能撤销；标记已还能撤销；CSV 按范围导出。
func TestBillHistoryEditAndCSV(t *testing.T) {
	a, tt, _ := rdSeed(t)
	day := dayStart(rdNow)
	a.store.AddBill(store.Bill{Kind: "subscription", Name: "云盘, 家庭版", Amount: 30, Cycle: "monthly", Category: "cloud", PayMethod: "支付宝", StartedAt: day.AddDate(0, -14, 1), NextDueAt: day.AddDate(0, 0, 1)})
	a.reload()
	a.taskSub = 2
	tt.SetSize(360, 900)
	b := billNamed(t, a, "云盘, 家庭版")
	if len(b.History) != 14 {
		t.Fatalf("%d", len(b.History))
	}
	a.openBillHist(b, "list")
	tt.Frame()
	tt.Frame()
	if !tt.HasText("14 笔") || !tt.HasText("还有 8 笔") || !tt.HasText("2026-11-05") || tt.HasText("2026-05-05") {
		t.Fatalf("先露最近 6 笔：%v", tt.Texts())
	}
	shotLD(t, a, tt, "bill-hist")
	mustClick(t, tt, "修改 11月5日 的金额")
	tt.Frame()
	tt.Frame()
	tt.Key(0, ui.KeyEscape) // 不能一下把面板收了
	tt.Frame()
	if a.billHist.edit != -1 || a.billHist.id != b.ID {
		t.Fatalf("Esc 只取消改金额：%+v", a.billHist)
	}
	mustClick(t, tt, "修改 11月5日 的金额")
	tt.Frame()
	a.billHist.amount = "25"
	tt.Frame()
	tt.Frame()
	shotLD(t, a, tt, "bill-hist-edit")
	tt.Key(0, ui.KeyEnter)
	if got := billNamed(t, a, b.Name); got.History[13].Amount != 25 || a.hudText != "11月5日 改为 ¥25" {
		t.Fatalf("%+v %q", got.History[13], a.hudText)
	}
	a.hudUndo()
	if got := billNamed(t, a, b.Name); got.History[13].Amount != 30 {
		t.Fatal("撤销改金额")
	}
	tt.Frame()
	mustClick(t, tt, "删除 11月5日 这一笔")
	if got := billNamed(t, a, b.Name); len(got.History) != 13 {
		t.Fatal("删除一笔")
	}
	a.hudUndo()
	tt.Frame()
	mustClick(t, tt, "补一笔")
	tt.Frame()
	a.billHist.date, a.billHist.amount = day.AddDate(0, -2, 0), "12.5"
	tt.Frame()
	tt.Frame()
	tt.Key(0, ui.KeyEnter)
	got := billNamed(t, a, b.Name)
	if i := slices.IndexFunc(got.History, func(p store.Payment) bool { return p.Amount == 12.5 }); len(got.History) != 15 || i != 12 || !got.History[i].Manual {
		t.Fatalf("补的那笔按日期排进去：%+v", got.History)
	}

	csv, n, first := billCSV(a.bills, "¥", "month", rdNow)
	lines := strings.Split(strings.TrimSpace(csv), "\n")
	if n != 12 || len(lines) != 13 || first.Format("2006-01-02") != "2026-01-05" || strings.TrimPrefix(lines[0], "\ufeff") != "日期,名称,金额,币种,分类,支付方式,记录方式" ||
		lines[1] != `2026-01-05,"云盘, 家庭版",30,CNY,云存储,支付宝,自动` || !slices.Contains(lines, `2026-10-04,"云盘, 家庭版",12.5,CNY,云存储,支付宝,手动`) {
		t.Fatalf("月度 = 近 12 个月：%d %v\n%s", n, first, csv)
	}
	if _, n, _ := billCSV(a.bills, "¥", "year", rdNow); n != 15 {
		t.Fatalf("年度 = 近 4 年：%d", n)
	}
	path := filepath.Join(t.TempDir(), "x.csv")
	old := saveCSVDialog
	defer func() { saveCSVDialog = old }()
	name := ""
	saveCSVDialog = func(n string) (string, error) { name = n; return path, nil }
	a.billHist = billHist{}
	a.billAnalytics = true
	tt.Frame()
	tt.Advance(time.Second)
	tt.Frame()
	shotLD(t, a, tt, "bill-csv")
	mustClick(t, tt, "导出 CSV")
	waitFor(t, func() bool { a.drainUpdates(); return strings.HasPrefix(a.hudText, "已导出") })
	if raw, err := os.ReadFile(path); err != nil || string(raw) != csv || a.hudText != "已导出 12 笔，从 2026-01-05 开始" || name != "扣款记录-20260105至20261204.csv" {
		t.Fatalf("%v %q %q", err, a.hudText, name)
	}
}

// 任14：标记取消后说明扣费要去官网停，带「去官网」和撤销；苹果的服务去订阅管理；自己填的没有。
func TestCancelBillOffersSite(t *testing.T) {
	a, _, _ := rdSeed(t)
	opened := ""
	old := openLink
	openLink = func(u string) { opened = u }
	defer func() { openLink = old }()
	for _, c := range []struct{ name, id, url, act string }{
		{"Netflix", "netflix", "https://netflix.com", "去官网"}, {"iCloud+", "icloud", appleSubs, "管理订阅"}, {"ChatGPT Plus", "", "", ""},
	} {
		b := billNamed(t, a, c.name)
		b.CatalogID = c.id
		_ = a.store.UpdateBill(b)
		a.cancelBill(b)
		if a.hudActLabel != c.act || a.hudUndo == nil || (c.url != "") != (a.hudSub == "扣费要去官网停") {
			t.Fatalf("%s：%q %q", c.name, a.hudText, a.hudActLabel)
		}
		undo := a.hudUndo
		if c.act != "" {
			if c.id == "netflix" {
				shotHUD(t, a, "hud-cancel")
			}
			a.hudActNow()
			if opened != c.url {
				t.Fatalf("%s 应打开 %s，得 %s", c.name, c.url, opened)
			}
		}
		undo()
		if billNamed(t, a, c.name).Status != "active" {
			t.Fatalf("%s 撤销回到在用", c.name)
		}
	}
	for _, s := range billCatalog {
		if site := billSite(store.Bill{CatalogID: s.ID}); site != "" && !strings.HasPrefix(site, "https://") || strings.Contains(site, " ") {
			t.Errorf("%s 的官网地址不对：%q", s.ID, site)
		}
	}
}
