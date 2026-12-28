package main

import (
	"fmt"
	"os"
	"strings"
	"testing"

	"github.com/egoist/mygo/ui"
)

// 编14：编辑时 ⌘F 查找，当前这一处藏着的记号会露出来；只换一处、全部换，都能一步退掉；Esc 先关查找栏。
func TestDraftFindReplace(t *testing.T) {
	src := "超时一\n看 **超时** 二\n\n| 项 | 值 |\n|---|---|\n| 超时 | 5 |\n\n尾"
	a, dt, e := liveTester(t, src, 0)
	find := func(q string) {
		t.Helper()
		dt.Key(ui.Cmd, ui.KeyF)
		dt.Frame()
		dt.Type(q)
		for range 3 {
			dt.Frame()
		}
	}
	find("超时")
	if !dt.HasText("1 / 3") || !dt.HasText("替换为") || a.detail.text != src {
		t.Fatalf("⌘F：%v %q", dt.Texts(), a.detail.text)
	}
	dt.Key(0, ui.KeyEnter)
	dt.Frame()
	if !dt.HasText("2 / 3") || !strings.Contains(looks(e), "**超时**") {
		t.Fatalf("第二处在粗体里，记号应露出来：%q", looks(e))
	}
	dt.Key(0, ui.KeyEnter)
	dt.Frame()
	dt.Frame()
	if !dt.HasText("3 / 3") || !strings.Contains(looks(e), "| 超时 | 5 |") || strings.Contains(looks(e), "**") {
		t.Fatalf("第三处在表格里，表格应露出原文：%q", looks(e))
	}
	dt.Key(0, ui.KeyEnter)
	dt.Frame()

	// 只换一处：换完停在下一处
	mustClick(t, dt, "替换为")
	dt.Type("等待")
	mustClick(t, dt, "替换")
	dt.Frame()
	if want := strings.Replace(src, "超时", "等待", 1); a.detail.text != want || !dt.HasText("1 / 2") {
		t.Fatalf("替换一处：%q %v", a.detail.text, dt.Texts())
	}
	dt.Key(0, ui.KeyEnter) // 「替换为」里回车也是换一处
	dt.Frame()
	if want := strings.Replace(src, "超时", "等待", 2); a.detail.text != want || !dt.HasText("1 / 1") {
		t.Fatalf("回车再换一处：%q %v", a.detail.text, dt.Texts())
	}
	// Esc 先关查找栏，键盘回到编辑框，选中当前这一处；⌘Z 一次退一处
	dt.Key(0, ui.KeyEscape)
	dt.Frame()
	dt.Frame()
	if _, _, sel := a.detailSelection(""); a.detail.findOn || !a.detail.edit || sel != "超时" {
		t.Fatalf("Esc：查找栏=%v 编辑=%v 选中=%q", a.detail.findOn, a.detail.edit, sel)
	}
	for _, n := range []int{1, 0} {
		dt.Command("undo")
		dt.Frame()
		if want := strings.Replace(src, "超时", "等待", n); a.detail.text != want {
			t.Fatalf("⌘Z：%q，应为 %q", a.detail.text, want)
		}
	}

	// 全部替换：一步撤销，气泡上也能退
	for _, undo := range []func(){func() { a.hudUndo() }, func() {
		dt.Key(0, ui.KeyEscape)
		dt.Frame()
		dt.Command("undo")
	}} {
		if a.detail.findOn {
			dt.Key(0, ui.KeyEscape)
			dt.Frame()
		}
		a.detail.editSel = [2]int{0, 2} // 选中的字填进查找栏
		dt.Frame()
		dt.Frame()
		dt.Key(ui.Cmd, ui.KeyF)
		dt.Frame()
		dt.Frame()
		if a.detail.findQuery != "超时" || !dt.HasText("1 / 3") || dt.HasText("已选 2 字") {
			t.Fatalf("选中的字应填进查找栏，键盘在查找栏里时不出划词工具条：%q %v", a.detail.findQuery, dt.Texts())
		}
		mustClick(t, dt, "全部替换")
		dt.Frame()
		if a.detail.text != strings.ReplaceAll(src, "超时", "等待") || a.hudText != "已替换 3 处" {
			t.Fatalf("全部替换：%q %q", a.detail.text, a.hudText)
		}
		undo()
		dt.Frame()
		if a.detail.text != src {
			t.Fatalf("应一步退回：%q", a.detail.text)
		}
	}
	dt.Key(0, ui.KeyEscape)
	dt.Frame()
	if a.detail.edit {
		dt.Key(0, ui.KeyEscape)
		dt.Frame()
	}
	if a.detail.edit {
		t.Fatal("查找栏关掉以后，Esc 照常退出编辑")
	}
	// 阅读时没有「替换为」
	dt.Key(ui.Cmd, ui.KeyF)
	dt.Frame()
	dt.Frame()
	if !a.detail.findOn || dt.HasText("替换为") {
		t.Fatalf("阅读时的查找栏：%v", dt.Texts())
	}
}

// 从光标后面最近的一处开始找，并滚到看得见的地方；换成包含原词的字，不会在同一处反复换。
func TestDraftFindFromCaret(t *testing.T) {
	src := strings.Repeat("甲\n", 60) + "单号\n" + strings.Repeat("乙\n", 60) + "单号"
	a, dt, e := liveTester(t, src, 200)
	a.detail.scroll.Y = 0
	dt.Frame()
	dt.Key(ui.Cmd, ui.KeyF)
	dt.Frame()
	dt.Type("单号")
	for range 60 {
		dt.Advance(30e6)
		dt.Frame()
	}
	if !dt.HasText("2 / 2") {
		t.Fatalf("应从光标后面那一处开始：%v", dt.Texts())
	}
	r, _ := e.st.Rect(strings.LastIndex(src, "单号"))
	if y := e.box.Y + r.Y; y < 114 || y > 540-84 { // 上面是标题栏和两行查找，下面是操作坞
		t.Fatalf("当前这一处不在看得见的地方：y=%.0f", y)
	}
	a.detail.replace = "单号单号"
	mustClick(t, dt, "替换")
	dt.Frame()
	mustClick(t, dt, "替换")
	dt.Frame()
	if want := strings.ReplaceAll(src, "单号", "单号单号"); a.detail.text != want {
		t.Fatalf("换两次应各换一处：%q", strings.ReplaceAll(strings.ReplaceAll(a.detail.text, "甲\n", ""), "乙\n", ""))
	}
}

// 截图目检：编辑时的查找栏（TOSKR_SHOT_DIR）。
func TestShotDraftFind(t *testing.T) {
	if os.Getenv("TOSKR_SHOT_DIR") == "" {
		t.Skip("set TOSKR_SHOT_DIR")
	}
	for _, dark := range []bool{false, true} {
		for _, w := range []int{380, 560} {
			a, dt, _ := liveTester(t, "# 修登录超时\n\n回调的超时现在是 5 秒，网关的**超时**是 15 秒。\n\n- [ ] 超时改成和网关一致\n- [ ] 补上超时的用例\n\n| 环境 | 超时 |\n|---|---|\n| 沙箱 | 5 秒超时 |", 0)
			dt.SetScale(2)
			dt.SetDark(dark)
			dt.SetSize(w, 480)
			dt.Key(ui.Cmd, ui.KeyF)
			dt.Frame()
			dt.Type("超时")
			a.detail.replace = "等待时间"
			editShot(t, dt, fmt.Sprintf("find-%v-%d", dark, w))
		}
	}
}
