package main

import (
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/toskr/native/internal/macos"
	"github.com/toskr/native/internal/store"
)

// 网页监听的读屏替身：AX 返回 lines；ax=false 时 AX 读不到，退到 OCR（ocr 为空时 OCR 读到同样的行）。
type watchPage struct {
	lines, ocr []string
	ax         bool
	err        error
}

func stubWatchPage(t *testing.T, lines ...string) *watchPage {
	t.Helper()
	p := &watchPage{lines: lines, ax: true}
	oldRead, oldOCR := fuseReadAI, fuseReadOCR
	t.Cleanup(func() { fuseReadAI, fuseReadOCR = oldRead, oldOCR })
	fuseReadAI = func(_ int32, _ uint32, _ macos.Rect, _ bool, areas []macos.FusionArea) (string, bool) {
		for i := range areas {
			if p.ax {
				areas[i].Lines = slices.Clone(p.lines)
				areas[i].Content = areas[i].Limit
			}
		}
		return "", true
	}
	fuseReadOCR = func(int32, uint32, macos.Rect, macos.Rect, []macos.Rect, *macos.FusionOCRState, macos.FusionOCRConfig) ([]macos.OCRLine, error) {
		src := p.ocr
		if src == nil {
			src = p.lines
		}
		var out []macos.OCRLine
		for i, l := range src {
			out = append(out, macos.OCRLine{Text: l, X: .2, Y: .2 + float64(i)*.05, W: .3, H: .04})
		}
		return out, p.err
	}
	return p
}

var watchArea = store.FusionRect{X: .1, Y: .1, W: .8, H: .8}

func watchTicker(a *app, now *time.Time) func() {
	front := macos.FrontApp{PID: a.fuse.cur.PID, BundleID: a.fuse.cur.Bundle}
	return func() { *now = now.Add(2 * time.Second); a.fuseToolsTick(front) }
}

// 用户反馈：预览里看得到关键词命中，启用后却一直不提醒——启用时已在画面上的那行进了基线。
func TestFuseWatchAlertsExistingOnEnable(t *testing.T) {
	a, _, now, d, _ := webFixture(t)
	p := stubWatchPage(t, "商品详情", "库存：已到货")
	tick := watchTicker(a, now)
	alert := fuseActivate(t, a, store.FusionRule{Kind: fuseArea, Pattern: "已到货", Area: watchArea}, nil)
	copier := fuseActivate(t, a, store.FusionRule{Kind: fuseArea, Pattern: "已到货", Area: watchArea, Action: fuseCopy}, nil)
	tick()
	if alert.pending == nil || alert.pending.excerpt != "库存：已到货" || alert.pending.hits != 1 {
		t.Fatal("启用时画面上已有的命中应提醒一次", alert.pending)
	}
	if copier.pending == nil || d.writes != 0 || d.clip != "原剪贴板" {
		t.Fatal("启用时已有的命中只提醒，不执行动作", copier.pending, d.writes, d.clip)
	}
	if fill := (&fuseRunState{rule: store.FusionRule{Kind: fuseArea, Action: fuseText}, pending: copier.pending}); fill.needsConfirmation() {
		t.Fatal("启用提醒没有待填入的内容，不进入确认")
	}
	tick()
	if alert.pending.hits != 1 || d.writes != 0 {
		t.Fatal("画面不变不应重复提醒", alert.pending.hits)
	}
	alert.pending, copier.pending = nil, nil
	p.lines = append(p.lines, "第二件 已到货")
	tick()
	if alert.pending == nil || alert.pending.excerpt != "第二件 已到货" || d.writes != 1 || d.clip != "第二件 已到货" {
		t.Fatal("启用后新出现的命中照常提醒并执行动作", alert.pending, d.writes, d.clip)
	}
}

// 切到融合里别的窗口期间网页出现了新命中，切回来时不能被当成新基线吞掉。
func TestFuseWatchKeepsHitsAcrossSwitch(t *testing.T) {
	a, _, now, _, _ := webFixture(t)
	f := a.fuse
	p := stubWatchPage(t, "商品详情", "库存：已到货")
	tick := watchTicker(a, now)
	r := fuseActivate(t, a, store.FusionRule{Kind: fuseArea, Pattern: "已到货", Area: watchArea}, nil)
	tick()
	tick()
	r.pending = nil
	src := f.cur
	dst := &fuseSlot{fuseDock: fuseDock{ID: 8, PID: 45, App: "Codex", Bundle: "com.openai.codex"}}
	f.slots = append(f.slots, dst)
	a.fuseSetCur(dst, "测试")
	tick()
	a.fuseSetCur(src, "测试")
	tick()
	if r.pending != nil {
		t.Fatal("切回来时画面没变，不应重复提醒")
	}
	a.fuseSetCur(dst, "测试")
	p.lines = append(p.lines, "第二件 已到货")
	a.fuseSetCur(src, "测试")
	tick()
	if r.pending == nil || r.pending.excerpt != "第二件 已到货" {
		t.Fatal("离开期间出现的新命中被切窗吞掉", r.pending)
	}
}

// 网页的辅助功能读不全时退到 OCR，断行会变；换读法那一轮出现的新命中不能丢，旧命中换个断行也不能当新的。
func TestFuseWatchKeepsHitsAcrossReadFlip(t *testing.T) {
	a, _, now, _, _ := webFixture(t)
	p := stubWatchPage(t, "商品详情", "库存：已到货")
	tick := watchTicker(a, now)
	r := fuseActivate(t, a, store.FusionRule{Kind: fuseArea, Pattern: "已到货", Area: watchArea}, nil)
	tick()
	r.pending = nil
	p.ax, p.ocr = false, []string{"商品详情 库存：已到货"}
	tick()
	if r.pending != nil || !r.ocr {
		t.Fatal("同一条命中换了断行不算新内容", r.pending, r.ocr)
	}
	p.ax = true
	tick()
	if r.pending != nil || r.ocr {
		t.Fatal("读法换回来时旧命中不算新内容", r.pending, r.ocr)
	}
	p.ax, p.ocr = false, []string{"商品详情 库存：己到货"} // OCR 认错一个字
	tick()
	p.ax = true
	tick()
	if r.pending != nil || r.ocr {
		t.Fatal("OCR 认错后换回辅助功能，旧命中不算新内容", r.pending)
	}
	p.ax, p.ocr = false, []string{"商品详情 库存：已到货", "第二件 已到货"}
	tick()
	if r.pending == nil || r.pending.excerpt != "第二件 已到货" {
		t.Fatal("换读法那一轮出现的新命中被吞掉", r.pending)
	}
}

// 辅助功能不读链接、按钮里的字，OCR 读整框：换读法才读到的命中可能早就在屏上，只提醒，不执行动作。
func TestFuseWatchReadFlipNoAction(t *testing.T) {
	a, _, now, d, _ := webFixture(t)
	p := stubWatchPage(t, "商品详情")
	tick := watchTicker(a, now)
	r := fuseActivate(t, a, store.FusionRule{Kind: fuseArea, Pattern: "已到货", Area: watchArea, Action: fuseCopy}, nil)
	tick()
	tick()
	if r.pending != nil {
		t.Fatal("辅助功能读不到链接文字，首屏没有命中")
	}
	p.ax, p.ocr = false, []string{"商品详情", "已到货通知我"} // 页面上一直有的链接
	tick()
	if r.pending == nil || d.writes != 0 || d.clip != "原剪贴板" {
		t.Fatal("换读法才读到的命中只提醒，不执行动作", r.pending, d.writes)
	}
	if fill := (&fuseRunState{rule: store.FusionRule{Kind: fuseArea, Action: fuseText}, pending: r.pending}); fill.needsConfirmation() {
		t.Fatal("没执行动作的提醒不进入确认")
	}
	r.pending = nil
	p.ocr = append(p.ocr, "第二件 已到货")
	tick()
	if r.pending == nil || d.writes != 1 || d.clip != "第二件 已到货" {
		t.Fatal("同一读法下新出现的命中照常执行动作", r.pending, d.writes, d.clip)
	}
}

// 读不到（如屏幕录制授权被撤）期间出现的内容，恢复后仍作新基线，不重放。
func TestFuseWatchRecoveryStaysQuiet(t *testing.T) {
	a, _, now, _, _ := webFixture(t)
	p := stubWatchPage(t, "商品详情", "库存：已到货")
	tick := watchTicker(a, now)
	r := fuseActivate(t, a, store.FusionRule{Kind: fuseArea, Pattern: "已到货", Area: watchArea}, nil)
	tick()
	r.pending = nil
	p.ax, p.err = false, macos.ErrFusionScreenPermission
	tick()
	if r.issue == "" || r.primed {
		t.Fatal("读不到时应中断", r.issue)
	}
	p.lines = append(p.lines, "第二件 已到货")
	p.err = nil
	tick()
	if !r.primed || r.issue != "" || r.pending != nil {
		t.Fatal("恢复时重放了读不到期间的内容", r.pending)
	}
}

// 「仅提醒」命中原来只在右栏列出，面板收着时只剩侧脊角标。
func TestFuseAlertOnlyHUD(t *testing.T) {
	a, _, now, _, _ := webFixture(t)
	f := a.fuse
	p := stubWatchPage(t, "商品详情", "库存：缺货")
	tick := watchTicker(a, now)
	alert := fuseActivate(t, a, store.FusionRule{Kind: fuseArea, Pattern: "已到货", Area: watchArea}, nil)
	copier := fuseActivate(t, a, store.FusionRule{Kind: fuseArea, Pattern: "已复制", Area: watchArea, Action: fuseCopy}, nil)
	tick()
	a.fuseSetOpen(false)
	gen := a.hudGen
	p.lines = append(p.lines, "库存：已到货")
	tick()
	if a.hudGen == gen || a.hudKind != "info" || !strings.Contains(a.hudText, "库存：已到货") || a.hudAct == nil {
		t.Fatal("面板收着时「仅提醒」命中应弹气泡", a.hudKind, a.hudText)
	}
	for _, dark := range []bool{false, true} {
		hv := ui.NewTester(a.hudView, hudW, hudH+28)
		settled(hv, dark)
		if _, ok := hv.Find("查看"); !ok {
			t.Fatalf("气泡应带「查看」：%v", hv.Texts())
		}
		if dir := os.Getenv("TOSKR_SHOT_DIR"); dir != "" {
			save(t, filepath.Join(dir, "hud-watch-hit-"+map[bool]string{false: "light", true: "dark"}[dark]+".png"), hv.Image())
		}
	}
	a.hudActNow()
	if !f.open || !f.tools.visible {
		t.Fatal("气泡上的「查看」应展开融合工具")
	}
	a.fuseSetOpen(false)
	gen = a.hudGen
	p.lines = append(p.lines, "库存：已到货 2 件")
	tick()
	if a.hudGen != gen {
		t.Fatal("同一条规则 10 秒内只弹一次")
	}
	*now = now.Add(10 * time.Second)
	p.lines = append(p.lines, "库存：已到货 3 件")
	tick()
	if a.hudGen == gen || !strings.Contains(a.hudText, "×3") {
		t.Fatal("间隔过后再弹，并带上累计次数", a.hudText)
	}
	a.fuseToolsOpen(false)
	gen = a.hudGen
	*now = now.Add(10 * time.Second)
	p.lines = append(p.lines, "库存：已到货 4 件")
	tick()
	if a.hudGen != gen {
		t.Fatal("右栏展开时命中已在眼前，不再弹气泡")
	}
	a.fuseSetOpen(false)
	gen = a.hudGen
	p.lines = append(p.lines, "已复制 1")
	tick()
	if copier.pending == nil || a.hudGen != gen {
		t.Fatal("带动作的规则命中不弹「仅提醒」气泡", copier.pending, a.hudText)
	}
	if alert.pending == nil {
		t.Fatal(alert)
	}
}
