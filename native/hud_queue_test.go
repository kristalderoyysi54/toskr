package main

import (
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"

	"github.com/toskr/native/internal/macos"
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

// pickSys：双击 ⇧ 时选中的是 text（走真实的捕获路径）。
type pickSys struct {
	recSys
	text string
}

func (s *pickSys) SelectedText() (macos.Selection, string) { return macos.SelText, s.text }
func (s *pickSys) ReadString() (string, string)            { return s.text, "" }
func (s *pickSys) PostKey(k uint16, _ uint64) {
	if k == macos.KeyC {
		s.Write([]macos.Item{{macos.TypeString: []byte(s.text)}}, false)
	}
}

// pick 选中 s 双击 ⇧，等气泡出来，返回收进来的那张卡。
func (s *pickSys) pick(t *testing.T, a *app, text string) store.Note {
	t.Helper()
	s.text = text
	a.onTrigger()
	waitFor(t, func() bool { a.drainUpdates(); n := noteByText(a, text); return n.ID != "" && a.hudTarget == n.ID })
	return noteByText(a, text)
}

// 静1：连着收三条，气泡写「已捕获 ×3」，按三次 ⌘Z 就一条不剩；提示写得出撤的是哪条。
func TestUndoEveryCapture(t *testing.T) {
	a, tt := testApp(t)
	sys := &pickSys{recSys: recSys{front: 42}}
	a.sys = sys
	before := len(a.store.Notes())
	for i, s := range []string{"网关确认重试间隔 15 秒", "超时从 3 秒放宽到 8 秒", "回调偶发重复，按订单号去重"} {
		sys.pick(t, a, s)
		if n := len(a.store.Notes()); n != before+i+1 {
			t.Fatalf("收第 %d 条后有 %d 张", i+1, n)
		}
	}
	tt.Frame()
	for i, want := range []string{"回调偶发重复", "超时从 3 秒", "网关确认重试"} {
		pressUndo(tt)
		if n := len(a.store.Notes()); n != before+2-i {
			t.Fatalf("按第 %d 次 ⌘Z 后还有 %d 张", i+1, n-before)
		}
		if !strings.Contains(a.hudText, want) || (a.hudSub != "") != (i < 2) {
			t.Fatalf("第 %d 次的提示：%q / %q", i+1, a.hudText, a.hudSub)
		}
		if i == 0 {
			shotHUD(t, a, "undo-capture")
		}
	}
}

// 静1：收进来之后改过正文、合并走的那条不删，只说一声；前面的照样能接着撤。点气泡上的「撤销」同样。
func TestUndoCaptureKeepsEdited(t *testing.T) {
	a, tt := testApp(t)
	sys := &pickSys{recSys: recSys{front: 42}}
	a.sys = sys
	before := len(a.store.Notes())
	sys.pick(t, a, "第一段")
	two := sys.pick(t, a, "第二段")
	_ = a.store.Update(two.ID, "第二段，我补了一句")
	sys.pick(t, a, "第三段")
	tt.Frame()
	pressUndo(tt)
	pressUndo(tt)
	if n, ok := a.store.Note(two.ID); !ok || n.Text != "第二段，我补了一句" || !strings.Contains(a.hudText, "改过") || a.hudSub == "" {
		t.Fatalf("改过正文的不删，并说一声：%q / %q", a.hudText, a.hudSub)
	}
	shotHUD(t, a, "undo-capture-kept")
	pressUndo(tt)
	if noteByText(a, "第一段").ID != "" || len(a.store.Notes()) != before+1 {
		t.Fatalf("前面那条照样能撤：%d 张", len(a.store.Notes())-before)
	}

	four := sys.pick(t, a, "第四段")
	_ = a.store.Update(four.ID, "第四段，也改了")
	hud := ui.NewTester(a.hudView, hudW, hudH)
	a.hudHover = true
	hud.Frame()
	if err := hud.Click("撤销"); err != nil {
		t.Fatal(err)
	}
	if n, ok := a.store.Note(four.ID); !ok || n.Text != "第四段，也改了" || !strings.Contains(a.hudText, "改过") {
		t.Fatalf("点气泡上的撤销也不删改过的：%q", a.hudText)
	}

	five, six := sys.pick(t, a, "第五段"), sys.pick(t, a, "第六段")
	merged, _, ok := a.store.Merge([]string{five.ID, six.ID}, "\n\n", false)
	if !ok {
		t.Fatal("合并失败")
	}
	tt.Frame()
	pressUndo(tt)
	pressUndo(tt)
	if n, ok := a.store.Note(merged.ID); !ok || !strings.Contains(n.Text, "第五段") || !strings.Contains(n.Text, "第六段") {
		t.Fatal("合并过的不删")
	}
}

// 静1：重复捕获不占一步；归到分组之后先撤归组，再撤捕获。
func TestUndoCaptureAroundOthers(t *testing.T) {
	a, tt := testApp(t)
	sec := a.store.AddSection("支付联调")
	sys := &pickSys{recSys: recSys{front: 42}}
	a.sys = sys
	one := sys.pick(t, a, "第一段")
	two := sys.pick(t, a, "第二段")
	sys.pick(t, a, "第一段") // 已经有了
	if a.hudKind != "duplicate" {
		t.Fatalf("应提示已存在：%q", a.hudKind)
	}
	a.hudTarget = two.ID
	a.hudFileTo(sec)
	tt.Frame()
	pressUndo(tt)
	if n, ok := a.store.Note(two.ID); !ok || n.Section != store.SectionInbox {
		t.Fatalf("先撤归组：%+v", n)
	}
	pressUndo(tt)
	pressUndo(tt)
	if _, ok := a.store.Note(two.ID); ok {
		t.Fatal("再撤第二条")
	}
	if _, ok := a.store.Note(one.ID); ok {
		t.Fatal("再撤第一条")
	}
}
