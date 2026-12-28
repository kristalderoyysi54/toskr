package main

import (
	"fmt"
	"os"
	"strings"
	"testing"

	"github.com/egoist/mygo/ui"

	"github.com/toskr/native/internal/store"
)

// editTester：打开 n 的详情窗并进编辑，光标在末尾。
func editTester(t *testing.T, a *app, n store.Note) *ui.Tester {
	t.Helper()
	dt := detailTester(t, a, n)
	a.enterDetailEdit(n)
	for range 3 {
		dt.Frame()
	}
	return dt
}

// caretAt：第 n 个字前面那个光标的位置（窗口坐标，光标中点）。
func caretAt(t *testing.T, a *app, n int) (float32, float32) {
	t.Helper()
	e := a.detail.ed
	r, ok := e.st.Rect(byteAt(e.text, n))
	if !ok {
		t.Fatalf("第 %d 个字没有位置", n)
	}
	return e.box.X + r.X, e.box.Y + r.Y + r.H/2
}

func TestDiffSpan(t *testing.T) {
	for _, x := range [][2]string{{"", ""}, {"", "中"}, {"中文", "中间文"}, {"abc", "abbc"}, {"你好", "你妈"}, {"好", "妈"}, {"aa", "aaa"}, {"中中", "中"}, {"é中", "è中"}, {"一二三", ""}, {"𠀀", "𠀁"}} {
		lo, hi, in := diffSpan(x[0], x[1])
		if got := x[0][:lo] + in + x[0][hi:]; got != x[1] {
			t.Errorf("%q → %q：拼回来是 %q", x[0], x[1], got)
		}
		for _, s := range []string{x[0][:lo], x[0][lo:hi], in} {
			if s != strings.ToValidUTF8(s, "?") {
				t.Errorf("%q → %q：切在字中间 %q", x[0], x[1], s)
			}
		}
	}
}

// 编辑框里复制、剪切、粘贴：⌘ 键、右键菜单、系统「编辑」菜单都一样；没选中字时复制、剪切什么都不做。
func TestDraftClipboard(t *testing.T) {
	a, _ := testApp(t, "第一行\n第二行")
	dt := editTester(t, a, a.store.Notes()[0])
	dt.SetClipboard("原来的")
	dt.Key(ui.Cmd, ui.KeyC)
	dt.Key(ui.Cmd, ui.KeyX)
	dt.Command("copy")
	dt.Command("cut")
	dt.Frame()
	if dt.Clipboard() != "原来的" || a.detail.text != "第一行\n第二行" {
		t.Fatalf("没选中字：剪贴板=%q 正文=%q", dt.Clipboard(), a.detail.text)
	}
	dt.SetClipboard("甲")
	dt.Key(ui.Cmd, ui.KeyV)
	dt.SetClipboard("乙")
	dt.Command("paste")
	dt.Frame()
	if a.detail.text != "第一行\n第二行甲乙" {
		t.Fatalf("粘贴：%q", a.detail.text)
	}
	x, y := caretAt(t, a, 1)
	dt.SetClipboard("丙")
	dt.RightClickAt(x+3, y)
	if got := strings.Join(dt.Menu(), " "); got != "剪切 复制 粘贴 - 全选" {
		t.Fatalf("右键菜单：%s", got)
	}
	if err := dt.ChooseMenuItem("粘贴"); err != nil {
		t.Fatal(err, dt.Menu())
	}
	dt.Frame()
	if a.detail.text != "第丙一行\n第二行甲乙" {
		t.Fatalf("右键粘贴：%q", a.detail.text)
	}
	a.detail.editSel = [2]int{0, 2}
	dt.Frame()
	dt.Key(ui.Cmd, ui.KeyC)
	if want := string([]rune(a.detail.text)[:2]); dt.Clipboard() != want {
		t.Fatalf("复制选中的两个字：%q", dt.Clipboard())
	}
}

// 用鼠标选字：拖选、双击、点三下，选区和工具条都跟着。
func TestDraftMouseSelect(t *testing.T) {
	a, _ := testApp(t, "hello world\n第二行")
	dt := editTester(t, a, a.store.Notes()[0])
	x0, y0 := caretAt(t, a, 0)
	x1, _ := caretAt(t, a, 5)
	dt.Press(x0, y0)
	dt.Move(x0+20, y0)
	dt.Move(x1, y0)
	dt.Release(x1, y0)
	dt.Frame()
	dt.Frame()
	if a.detail.editRange != [2]int{0, 5} || !dt.HasText("已选 5 字") {
		t.Fatalf("拖选：%v %v", a.detail.editRange, dt.Texts())
	}
	x, y := caretAt(t, a, 8)
	dt.ClickAt(x, y)
	dt.ClickAt(x, y)
	dt.Frame()
	if a.detail.editRange != [2]int{6, 11} {
		t.Fatalf("双击选一个词：%v", a.detail.editRange)
	}
	dt.ClickAt(x, y)
	dt.Frame()
	if lo, hi, sel := a.detailSelection(""); strings.TrimSpace(sel) != "hello world" {
		t.Fatalf("点三下选整行：%d-%d %q", lo, hi, sel)
	}
}

// 点正文下方的空白：光标落到末尾，接着就能打字。
func TestDraftClickBelowText(t *testing.T) {
	a, _ := testApp(t, "第一行\n第二行")
	dt := editTester(t, a, a.store.Notes()[0])
	x, y := caretAt(t, a, 1)
	dt.ClickAt(x, y)
	dt.Frame()
	if a.detail.editRange != [2]int{1, 1} {
		t.Fatalf("先点到第一行：%v", a.detail.editRange)
	}
	_, y = caretAt(t, a, 7)
	dt.ClickAt(200, y+80)
	dt.Frame()
	dt.Type("尾")
	dt.Frame()
	if a.detail.text != "第一行\n第二行尾" {
		t.Fatalf("应接在末尾：%q", a.detail.text)
	}
}

// 换行写成 \r\n 的旧卡：进编辑再退出不算改过；真改了照常保存。
func TestDraftCRLFUntouched(t *testing.T) {
	a, _ := testApp(t)
	n := addNote(t, a, store.Note{Text: "第一行\r\n第二行"})
	dt := editTester(t, a, n)
	a.hudText = ""
	dt.Key(0, ui.KeyEscape)
	dt.Frame()
	if got, _ := a.store.Note(n.ID); a.detail.edit || got.Text != "第一行\r\n第二行" || a.hudText != "" {
		t.Fatalf("没改过 edit=%v 正文=%q 气泡=%q", a.detail.edit, got.Text, a.hudText)
	}
	dt = editTester(t, a, n)
	dt.Type("尾")
	dt.Key(0, ui.KeyEscape)
	dt.Frame()
	if got, _ := a.store.Note(n.ID); got.Text != "第一行\n第二行尾" {
		t.Fatalf("改过应保存：%q", got.Text)
	}
}

// 截图目检：同一张卡阅读和编辑（TOSKR_SHOT_DIR）。
func TestShotDraft(t *testing.T) {
	if os.Getenv("TOSKR_SHOT_DIR") == "" {
		t.Skip("set TOSKR_SHOT_DIR")
	}
	for _, dark := range []bool{false, true} {
		a, _ := testApp(t, draftSample)
		dt := detailTester(t, a, a.store.Notes()[0])
		dt.SetScale(2)
		dt.SetDark(dark)
		dt.SetSize(560, 860)
		dt.Frame()
		editShot(t, dt, fmt.Sprintf("draft-%v-0", dark))
		a.enterDetailEdit(a.store.Notes()[0])
		editShot(t, dt, fmt.Sprintf("draft-%v-1", dark))
		a.detail.editSel = [2]int{12, 20}
		editShot(t, dt, fmt.Sprintf("draft-%v-2", dark))
	}
}

const draftSample = "# 支付回调超时排查\n\n**结论**：回调重复到达时没有做*幂等*，`notify_url` 被写了两次，~~先回滚~~再补用例。长一点的段落要看得出折行之后左右两边是不是和阅读时对得齐。\n\n## 要做的事\n\n- [x] 复现超时的那次回调\n- [ ] 补一条重复回调的用例，见[接口文档](https://example.com/docs)\n- 普通列表\n  - 第二层\n\n1. 先看日志\n2. 再看代码\n\n> 引用一句：先别动线上的配置\n\n```go\nfunc main() {\n\tfmt.Println(\"hi\")\n}\n```\n\n| 环境 | 结果 |\n|---|---|\n| 沙箱 | 通过 |\n\n---\n\n收尾一句"

// 代码卡、网址卡不排版：移动、换行、缩进、删除这些键都照编辑框自己的来，不出错。
func TestDraftPlainCardKeys(t *testing.T) {
	for _, n := range []store.Note{
		{Section: store.SectionInbox, Kind: "code", CodeLang: "go", Text: "func main() {\n\tprintln(1)\n}"},
		{Section: store.SectionInbox, Text: "https://example.com/a?b=1"},
	} {
		a, _ := testApp(t)
		n, _, _ = a.store.Add(n)
		dt := editTester(t, a, n)
		if a.detail.ed.live {
			t.Fatalf("%q 不该排版", n.Text)
		}
		for _, k := range []ui.Key{ui.KeyUp, ui.KeyDown, ui.KeyLeft, ui.KeyRight, ui.KeyHome, ui.KeyEnd, ui.KeyPageUp, ui.KeyPageDown, ui.KeyA, ui.KeyE, ui.KeyTab, ui.KeyEnter, ui.KeyBackspace, ui.KeyDelete} {
			for _, m := range []ui.Modifiers{0, ui.Shift, ui.Alt, ui.Cmd, ui.Ctrl, ui.Cmd | ui.Shift, ui.Ctrl | ui.Shift, ui.Alt | ui.Shift} {
				if m == ui.Cmd && k == ui.KeyEnter { // 保存
					continue
				}
				dt.Key(m, k)
				dt.Frame()
			}
		}
		if !a.detail.edit {
			t.Fatal("不该退出编辑")
		}
	}
}

// 没有缩进可退时按 ⇧Tab，键盘还在编辑框里，接着打的字不会丢。
func TestDraftBacktabStays(t *testing.T) {
	stays := func(name string, a *app, dt *ui.Tester) {
		t.Helper()
		dt.Key(ui.Shift, ui.KeyTab)
		dt.Frame()
		if a.edFocused() < 0 {
			t.Errorf("%s：⇧Tab 把键盘移出了编辑框", name)
			return
		}
		e := a.draftEds()[a.edFocused()]
		dt.Type("字")
		dt.Frame()
		if !strings.Contains(e.text, "字") {
			t.Errorf("%s：⇧Tab 以后打的字丢了", name)
		}
	}
	for _, n := range []store.Note{
		{Text: "one"},
		{Text: "# one\n\n- two"},
		{Kind: "code", CodeLang: "go", Text: "func main() {}"},
		{Text: "https://example.com/a?b=1"},
	} {
		a, _ := testApp(t)
		n.Section = store.SectionInbox
		n, _, _ = a.store.Add(n)
		stays(n.Text, a, editTester(t, a, n))
	}
	a, dt, _ := mixedTester(t, 1, 0, "one", "two")
	stays("图文卡", a, dt)
	a, _ = testApp(t, "one\n\n\n\ntwo") // 只选中空行：Tab 也没有可缩进的
	dt = editTester(t, a, a.store.Notes()[0])
	a.detail.editSel = [2]int{4, 6}
	dt.Frame()
	dt.Key(0, ui.KeyTab)
	dt.Frame()
	if a.edFocused() < 0 {
		t.Error("选中空行按 Tab 把键盘移出了编辑框")
	}
	a, _ = testApp(t) // 有缩进的照常退
	dt = editTester(t, a, addNote(t, a, store.Note{Text: "if x {\n    y()", Kind: "code", CodeLang: "go"}))
	dt.Key(ui.Shift, ui.KeyTab)
	dt.Frame()
	if a.detail.text != "if x {\ny()" {
		t.Errorf("代码卡 ⇧Tab 去掉一级缩进：%q", a.detail.text)
	}
}
