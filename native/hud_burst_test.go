package main

import (
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"

	"github.com/toskr/native/internal/store"
)

// burstApp：收件箱外有三个分组，连着收进 texts 这几条，指针还没停上去。
func burstApp(t *testing.T, texts ...string) (*app, *ui.Tester, *pickSys, []string) {
	t.Helper()
	a, _ := testApp(t)
	secs := []string{a.store.AddSection("支付联调"), a.store.AddSection("周报素材"), a.store.AddSection("提示词")}
	sys := &pickSys{recSys: recSys{front: 42}}
	a.sys = sys
	for _, s := range texts {
		sys.pick(t, a, s)
	}
	hud := ui.NewTester(a.hudView, hudW, hudBurstH)
	hud.Frame()
	return a, hud, sys, secs
}

// hoverHUD：指针停到气泡上（或移开），等展开的动画走完。
func hoverHUD(a *app, hud *ui.Tester, on bool) {
	a.hudHover = on
	hud.Frame()
	hud.Advance(time.Second)
	hud.Frame()
}

// tapHUD 点一下气泡里的按钮，等它走完。
func tapHUD(t *testing.T, hud *ui.Tester, label string) {
	t.Helper()
	mustClick(t, hud, label)
	hud.Advance(time.Second)
	hud.Frame()
}

var burst3 = []string{"网关确认重试间隔 15 秒", "超时从 3 秒放宽到 8 秒", "回调偶发重复，按订单号去重"}

// 静7：指针停上去才逐条列出来，先收的在上；标题那一行和右上角的按钮不挪位置；移开收回一行。
func TestBurstListsEachOnHover(t *testing.T) {
	a, hud, _, _ := burstApp(t, burst3...)
	shotLD(t, a, hud, "burst-closed")
	head, ok := hud.Find("全部撤销")
	if !ok || !hud.HasText("已捕获 ×3") || hud.HasText("归到分组") || hud.HasText("支付联调") {
		t.Fatalf("收着时只有标题、最后一条的开头和「全部撤销」：%v", hud.Texts())
	}
	closed := a.hudBubbleH()

	hoverHUD(a, hud, true)
	shotLD(t, a, hud, "burst-open")
	y := float32(0)
	for _, s := range burst3 {
		r, ok := hud.Find("看这一条：" + s)
		f, ok2 := hud.Find("归到分组：" + s)
		u, ok3 := hud.Find("撤销：" + s)
		if !ok || !ok2 || !ok3 || r.Y <= y || r.X+r.W > f.X || f.X+f.W > u.X || u.X+u.W > hudW-12 {
			t.Fatalf("「%s」要有自己的一行，两个按钮在右边：%v %v %v %v", s, r, f, u, hud.Texts())
		}
		if int(u.Y+u.H) >= a.hudBubbleH() {
			t.Fatalf("按钮要在能点的区域里：%v 高 %d", u, a.hudBubbleH())
		}
		y = r.Y
	}
	if now, _ := hud.Find("全部撤销"); now != head {
		t.Fatalf("展开后「全部撤销」挪了位置：%v → %v", head, now)
	}
	if a.hudBubbleH() != a.hudBoxH {
		t.Fatalf("能点的区域 %d 和画出来的 %d 对不上", a.hudBubbleH(), a.hudBoxH)
	}

	hoverHUD(a, hud, false)
	if hud.HasText("归到分组") || a.hudBubbleH() != closed {
		t.Fatalf("移开应收回一行：%d / %d %v", a.hudBubbleH(), closed, hud.Texts())
	}
}

// 静7：只收了一条时和原来一样，直接给去向和「撤销」。
func TestBurstSingleUnchanged(t *testing.T) {
	a, hud, _, _ := burstApp(t, "网关确认重试间隔 15 秒")
	hoverHUD(a, hud, true)
	if !hud.HasText("支付联调") || !hud.HasText("撤销") || hud.HasText("全部撤销") || hud.HasText("归到分组") {
		t.Fatalf("%v", hud.Texts())
	}
}

// 静7：任一条都能归组，气泡不换掉；再撤先放回收件箱，再撤才是删掉。撤掉的不算在 ×N 里，⌘Z 也不会再撤一遍。
func TestBurstFileAndUndoOne(t *testing.T) {
	a, hud, _, secs := burstApp(t, burst3...)
	two := noteByText(a, burst3[1])
	hoverHUD(a, hud, true)
	btn, _ := hud.Find("归到分组：" + burst3[1])
	tapHUD(t, hud, "归到分组："+burst3[1])
	if now, _ := hud.Find("归到分组：" + burst3[1]); now != btn {
		t.Fatalf("点开之后按钮挪了位置：%v → %v", btn, now)
	}
	shotLD(t, a, hud, "burst-pick")
	if a.hudBubbleH() != a.hudBoxH {
		t.Fatalf("能点的区域 %d 和画出来的 %d 对不上", a.hudBubbleH(), a.hudBoxH)
	}
	tapHUD(t, hud, "归到「支付联调」")
	if n, _ := a.store.Note(two.ID); n.Section != secs[0] {
		t.Fatalf("应归到支付联调：%q", n.Section)
	}
	if a.hudKind != "added" || !hud.HasText("已捕获 ×3") || !hud.HasText("支付联调") || hud.HasText("周报素材") {
		t.Fatalf("气泡不换，那一行写归到了哪里：%v", hud.Texts())
	}
	shotLD(t, a, hud, "burst-filed")

	tapHUD(t, hud, "撤销："+burst3[1])
	if n, ok := a.store.Note(two.ID); !ok || n.Section != store.SectionInbox {
		t.Fatalf("先放回收件箱：%v %+v", ok, n)
	}
	tapHUD(t, hud, "撤销："+burst3[1])
	if _, ok := a.store.Note(two.ID); ok || !hud.HasText("已捕获 ×2") || !hud.HasText("已撤销") {
		t.Fatalf("再撤才删掉：%v", hud.Texts())
	}
	shotLD(t, a, hud, "burst-undone")
	if len(a.undoLog) != 2 {
		t.Fatalf("撤掉的不留在 ⌘Z 里：%d 步", len(a.undoLog))
	}
	tapHUD(t, hud, "撤销："+burst3[0])
	tapHUD(t, hud, "撤销："+burst3[2])
	if a.hudKind != "undone" || a.hudText != "已撤销 3 条" || len(a.undoLog) != 0 {
		t.Fatalf("一条不剩就换成一句话：%q %q", a.hudKind, a.hudText)
	}
}

// 静7：全部撤销把这一串都撤掉（不只是列出来的三条），改过的留着并说一声。
func TestBurstUndoAll(t *testing.T) {
	five := append([]string{"第一段：先看日志", "第二段：再对订单号"}, burst3...)
	a, hud, _, secs := burstApp(t, five...)
	before := len(a.store.Notes())
	hoverHUD(a, hud, true)
	if !hud.HasText("已捕获 ×5") || !hud.HasText("最近 3 条") {
		t.Fatalf("只列最近三条要写明：%v", hud.Texts())
	}
	if _, ok := hud.Find("撤销：" + five[1]); ok {
		t.Fatal("只列最近三条")
	}
	shotLD(t, a, hud, "burst-five")
	first := noteByText(a, five[0])
	_ = a.store.Update(first.ID, "第一段：先看日志，再看监控")
	tapHUD(t, hud, "归到分组："+burst3[2])
	tapHUD(t, hud, "归到「周报素材」")
	if n := noteByText(a, burst3[2]); n.Section != secs[1] {
		t.Fatalf("%q", n.Section)
	}
	tapHUD(t, hud, "全部撤销")
	if n := len(a.store.Notes()); n != before-4 || a.hudKind != "undone" || a.hudText != "已撤销 4 条" || !strings.Contains(a.hudSub, "改过的 1 条") {
		t.Fatalf("撤掉四条、改过的留着：剩 %d %q %q", n-before+5, a.hudText, a.hudSub)
	}
	if n, ok := a.store.Note(first.ID); !ok || !strings.Contains(n.Text, "监控") {
		t.Fatal("改过的不能删")
	}
	if slices.ContainsFunc(a.undoLog, func(s undoStep) bool { return strings.Contains(s.text, "归到") || strings.Contains(s.text, "超时") }) {
		t.Fatalf("撤过的不留在 ⌘Z 里：%d 步", len(a.undoLog))
	}
	shotLD(t, a, hud, "burst-all")
}

// 静7：连点的第二下不算——第一下刚换过内容，手底下可能已经是别的按钮。
func TestBurstIgnoresSecondTap(t *testing.T) {
	a, hud, _, _ := burstApp(t, burst3...)
	hoverHUD(a, hud, true)
	one := noteByText(a, burst3[0])
	tapHUD(t, hud, "归到分组："+burst3[0])
	tapHUD(t, hud, "归到「提示词」")
	mustClick(t, hud, "撤销："+burst3[0])
	hud.Frame()
	mustClick(t, hud, "撤销："+burst3[0])
	hud.Frame()
	if n, ok := a.store.Note(one.ID); !ok || n.Section != store.SectionInbox {
		t.Fatalf("连点两下只撤一步：%v %+v", ok, n)
	}
}

// 静7：没有分组可归、或者直接收进了分组的，不给「归到分组」；模糊的分组里不露出正文；点一行打开那张卡。
func TestBurstRowDetails(t *testing.T) {
	a, _ := testApp(t)
	sys := &pickSys{recSys: recSys{front: 42}}
	a.sys = sys
	sys.pick(t, a, "甲段")
	sys.pick(t, a, "乙段")
	hud := ui.NewTester(a.hudView, hudW, hudBurstH)
	hoverHUD(a, hud, true)
	if hud.HasText("归到分组") || !hud.HasText("全部撤销") {
		t.Fatalf("没有分组：%v", hud.Texts())
	}
	tapHUD(t, hud, "看这一条：甲段")
	if cur, ok := a.current(); !ok || cur.Text != "甲段" {
		t.Fatalf("点一行应打开那张卡：%q", cur.Text)
	}

	a, hud, _, secs := burstApp(t, burst3[0])
	a.patchSettings(func(s *store.Settings) { s.CaptureSection = secs[2] })
	for _, s := range a.store.Sections() {
		if s.ID == secs[2] {
			s.Blur = true
			_ = a.store.UpdateSection(s)
		}
	}
	a.reload()
	a.sys.(*pickSys).pick(t, a, "密码是 hunter2")
	hoverHUD(a, hud, true)
	for _, s := range hud.Texts() {
		if strings.Contains(s, "hunter2") {
			t.Fatalf("模糊的不露正文：%v", hud.Texts())
		}
	}
	n := 0
	for _, s := range hud.Texts() {
		if s == "归到分组" {
			n++
		}
	}
	if n != 1 {
		t.Fatalf("直接收进分组的不给「归到分组」：%v", hud.Texts())
	}
}

// 静7：隐身模式照旧不弹；关掉隐身后重新数。
func TestBurstStealth(t *testing.T) {
	a, hud, sys, _ := burstApp(t, burst3[0])
	a.showHUD("ok", "别的")
	a.patchSettings(func(s *store.Settings) { s.Stealth = true })
	sys.text = burst3[1]
	a.onTrigger()
	waitFor(t, func() bool { a.drainUpdates(); return noteByText(a, burst3[1]).ID != "" })
	sys.text = burst3[2]
	a.onTrigger()
	waitFor(t, func() bool { a.drainUpdates(); return noteByText(a, burst3[2]).ID != "" && len(a.undoLog) == 3 })
	hoverHUD(a, hud, true)
	if a.hudKind != "ok" || hud.HasText("全部撤销") {
		t.Fatalf("隐身时不弹：%q %v", a.hudKind, hud.Texts())
	}
}
