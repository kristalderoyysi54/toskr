package main

import (
	"slices"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"

	"github.com/toskr/native/internal/store"
)

func pressUndo(tt *ui.Tester) {
	tt.Key(ui.Cmd, ui.KeyZ)
	tt.Frame()
}

// 面3：连删两张、中间又弹过没有撤销的气泡，⌘Z 能一张一张找回来。
func TestUndoKeepsSeveralSteps(t *testing.T) {
	a, tt := testApp(t, "第一张", "第二张", "第三张")
	now := time.Now()
	a.clock = func() time.Time { return now }
	del := func(s string) {
		n := noteByText(a, s)
		a.deleteNotesUndo([]string{n.ID}, "")
		a.reload()
	}
	has := func(s string) bool {
		return slices.ContainsFunc(a.store.Notes(), func(n store.Note) bool { return n.Text == s })
	}
	del("第一张")
	del("第二张")
	a.showHUD("ok", "已复制")
	tt.Frame()
	pressUndo(tt)
	if !has("第二张") || has("第一张") || a.hudText != "已撤销：已删除 · 第二张" || a.hudSub == "" {
		t.Fatalf("先找回第二张：%q / %q", a.hudText, a.hudSub)
	}
	shotHUD(t, a, "hud-undone")
	pressUndo(tt)
	if !has("第一张") || a.hudSub != "" {
		t.Fatalf("再按找回第一张，没有更早的了：%q", a.hudSub)
	}
	text := a.hudText
	pressUndo(tt)
	if a.hudText != text {
		t.Fatal("没有可撤的时候什么也不做")
	}
	// 点气泡里的「撤销」只撤它自己那步，之后 ⌘Z 撤更早的，不重复执行
	del("第一张")
	del("第二张")
	hud := ui.NewTester(a.hudView, hudW, hudH)
	a.hudHover = true
	hud.Frame()
	if err := hud.Click("撤销"); err != nil {
		t.Fatal(err)
	}
	if !has("第二张") || has("第一张") {
		t.Fatal("气泡里的撤销只撤自己")
	}
	a.reload()
	tt.Frame()
	pressUndo(tt)
	if !has("第一张") || len(a.store.Notes()) != 3 {
		t.Fatalf("⌘Z 接着撤更早的：%d 张", len(a.store.Notes()))
	}
}

// 面3：整份写回的只有在最后一步时能撤；超过 10 分钟、自己过了时限的跳过；最多 10 步。
func TestUndoStepsExpireAndCap(t *testing.T) {
	a, tt := testApp(t)
	now := time.Now()
	a.clock = func() time.Time { return now }
	var ran []string
	step := func(s string) func() { return func() { ran = append(ran, s) } }
	a.showHUDStep("ok", "删除", step("删除"))
	a.showHUDUndo("ok", "改正文", step("改正文"))
	a.showHUDStep("ok", "移动", step("移动"))
	pressUndo(tt)
	pressUndo(tt)
	pressUndo(tt)
	if !slices.Equal(ran, []string{"移动", "删除"}) {
		t.Fatalf("改正文后面还有别的，不再能撤：%v", ran)
	}
	ran = nil
	a.showHUDStep("ok", "很早的", step("很早的"))
	now = now.Add(11 * time.Minute)
	a.showHUDUndo("info", "退出融合", step("退出融合"))
	a.undoExpires(func() bool { return true })
	pressUndo(tt)
	if len(ran) != 0 {
		t.Fatalf("过时的不执行：%v", ran)
	}
	for i := range 12 {
		a.showHUDStep("ok", itoa(i), step(itoa(i)))
	}
	for range 14 {
		pressUndo(tt)
	}
	if len(ran) != 10 || ran[9] != "2" {
		t.Fatalf("最多 10 步：%v", ran)
	}
}

// 任3：新到期的并进气泡；被别的气泡顶掉后还会回来；在面板里处理完就收起；✕ 清空。
func TestDueToastStaysUntilHandled(t *testing.T) {
	a, _ := testApp(t)
	now := time.Now()
	add := func(s string) store.Task { return a.store.AddTask(store.Task{Text: s, DueAt: now.Add(-time.Minute)}) }
	one := add("交周报")
	a.showDueHUD("交周报", []string{one.ID})
	two := add("给客户回电话")
	a.showDueHUD("给客户回电话", []string{two.ID})
	if len(a.hudDue) != 2 || a.hudText != "2 个任务到期" || a.hudSub != "交周报、给客户回电话" {
		t.Fatalf("两条并在一起：%v %q %q", a.hudDue, a.hudText, a.hudSub)
	}
	shotHUD(t, a, "hud-due-two")
	a.showHUDUndo("added", "刚捕获的一段", func() {})
	if a.hudKind != "added" {
		t.Fatal("普通气泡照常显示")
	}
	a.hudGone()
	if a.hudKind != "due" || len(a.hudDue) != 2 {
		t.Fatalf("普通气泡收起后到期气泡回来：%q %v", a.hudKind, a.hudDue)
	}
	if _, ok := a.store.CompleteTask(one.ID, true, now); ok {
		t.Fatal("不是重复任务")
	}
	a.reload()
	if len(a.hudDue) != 1 || a.hudText != "给客户回电话" || a.hudSub != "" {
		t.Fatalf("面板里完成一条，气泡只剩另一条：%v %q", a.hudDue, a.hudText)
	}
	two, _ = a.taskByID(two.ID)
	two.DueAt = now.Add(time.Hour)
	_ = a.store.UpdateTask(two)
	a.reload()
	a.showHUD("ok", "别的")
	a.hudGone()
	if len(a.duePend) != 0 || a.hudKind == "due" {
		t.Fatalf("改期后不再回来：%v", a.duePend)
	}
	three := add("取快递")
	a.showDueHUD("取快递", []string{three.ID})
	hud := ui.NewTester(a.hudView, hudW, hudH+28)
	hud.Frame()
	hud.ClickAt(hudW-12-6-11, 44) // ✕
	if len(a.duePend) != 0 {
		t.Fatal("✕ 清空")
	}
	a.hudGone()
	if a.hudKind == "due" {
		t.Fatal("点 ✕ 后不再回来")
	}
}

func shotHUD(t *testing.T, a *app, name string) {
	hud := ui.NewTester(a.hudView, hudW, hudH+28)
	shotLD(t, a, hud, name)
}
