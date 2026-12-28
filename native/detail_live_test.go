package main

import (
	"fmt"
	"math/rand"
	"os"
	"strings"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"

	"github.com/toskr/native/internal/store"
)

// looks：编辑框现在显示出来的字（记号藏掉、换掉以后）。
func looks(e *draftEd) string {
	var b strings.Builder
	at := 0
	for _, r := range e.st.Replacements() {
		b.WriteString(e.text[at:r.Start] + r.Text)
		at = r.End
	}
	return b.String() + e.text[at:]
}

// liveTester：打开正文为 text 的卡进编辑，光标放在第 at 个字前面（-1 = 末尾）。
func liveTester(t *testing.T, text string, at int) (*app, *ui.Tester, *draftEd) {
	t.Helper()
	a, _ := testApp(t, text)
	dt := editTester(t, a, a.store.Notes()[0])
	if at >= 0 {
		a.detail.editSel = [2]int{at, at}
	}
	dt.Frame()
	dt.Frame()
	return a, dt, a.detail.ed
}

// 藏掉记号以后剩下的字，和阅读页画出来的一样：随机拼的行都要对得上。
func TestLiveMarksMatchReading(t *testing.T) {
	check := func(s string) {
		x, l := readLine(s), mdLineAt([]rune(s), 0, len([]rune(s)))
		if x.rule {
			return
		}
		var b strings.Builder
		at := x.body
		marks := append([]liveMark(nil), x.marks...)
		for len(marks) > 0 {
			k := 0
			for i := range marks {
				if marks[i].lo < marks[k].lo {
					k = i
				}
			}
			m := marks[k]
			marks = append(marks[:k], marks[k+1:]...)
			if m.lo < at {
				t.Fatalf("%q 的记号叠在一起 %+v", s, x.marks)
			}
			b.WriteString(s[at:m.lo])
			at = m.hi
		}
		b.WriteString(s[at:])
		if want := string(parseInline(l.from(prefixOf(l).body)).r); b.String() != want {
			t.Fatalf("%q 藏掉记号以后是 %q，阅读页是 %q", s, b.String(), want)
		}
		if n := len(x.toks); len(s) > 0 && (n == 0 || x.toks[n-1].End != len(s)) {
			t.Fatalf("%q 的颜色没有铺满 %+v", s, x.toks)
		}
	}
	for _, s := range strings.Split(draftSample, "\n") {
		check(s)
	}
	for _, s := range []string{"", "> ", ">", "> - [x] **甲**", `\*不是斜体\*`, `**\*粗\***`, "`` a`b ``", "[**粗**的链接](https://a.b/c(d))", "https://a.b/x，后面", "***粗斜***", "- ", "1. ", "> > 两层", "a\\"} {
		check(s)
	}
	parts := []string{"*", "**", "***", "_", "~~", "`", "``", "[", "](u)", "](", ")", "\\", "中", "文", "a", "b1", " ", "  ", "- ", "> ", "# ", "[x] ", "1. ", "|", "https://a.b", "!", "。"}
	r := rand.New(rand.NewSource(1))
	for range 20000 {
		s := ""
		for range 1 + r.Intn(12) {
			s += parts[r.Intn(len(parts))]
		}
		check(s)
	}
}

// 光标碰到哪一处就露出哪一处的记号，离开就藏回去；原文一个字不变。
func TestLiveReveal(t *testing.T) {
	src := "# 标题\n**粗**和`码`\n- 项\n> 引"
	a, dt, e := liveTester(t, src, 6)
	at := func(n int) string {
		a.detail.editSel = [2]int{n, n}
		dt.Frame()
		return strings.Join(strings.Fields(looks(e)), "|")
	}
	r := []rune(src)
	for _, x := range []struct {
		at   int
		want string
	}{
		{strings.Index(src, "#"), "#|标题|粗和码|项|引"},
		{4, "#|标题|粗和码|项|引"},
		{5, "标题|**粗**和码|项|引"},
		{10, "标题|**粗**和码|项|引"},
		{11, "标题|粗和`码`|项|引"},
		{len(r) - 6, "标题|粗和码|-|项|引"},
		{len(r) - 4, "标题|粗和码|项|引"}, // 正文开头：圆点还在
		{len(r) - 1, "标题|粗和码|项|引"},
		{len(r) - 3, "标题|粗和码|项|>|引"},
	} {
		if got := at(x.at); got != x.want {
			t.Errorf("光标在第 %d 个字：显示 %q，应为 %q", x.at, got, x.want)
		}
	}
	if a.detail.text != src {
		t.Fatalf("原文变了：%q", a.detail.text)
	}
}

// 「原文」⇄「排版」：光标、选区、撤销都在（编2）。
func TestLiveToggleKeepsCaretAndUndo(t *testing.T) {
	a, dt, e := liveTester(t, "**粗**字\n第二行", 2)
	dt.Type("新")
	dt.Frame()
	for _, s := range []string{"原文", "排版"} {
		dt.Click(s)
		dt.Frame()
		if a.detail.ed != e || a.detail.editRange != [2]int{3, 3} || a.detail.text != "**新粗**字\n第二行" {
			t.Fatalf("点「%s」以后 光标=%v 正文=%q", s, a.detail.editRange, a.detail.text)
		}
		if raw := s == "原文"; raw != (looks(e) == a.detail.text) && raw {
			t.Fatalf("「原文」应全部露出：%q", looks(e))
		}
	}
	dt.Type("字")
	dt.Frame()
	if a.detail.text != "**新字粗**字\n第二行" {
		t.Fatalf("切换以后接着打字：%q", a.detail.text)
	}
	dt.Command("undo")
	dt.Command("undo")
	dt.Frame()
	if a.detail.text != "**粗**字\n第二行" {
		t.Fatalf("切换以后还能一步步退：%q", a.detail.text)
	}
}

// 代码卡、网址卡不套排版：坞上没有切换，里面的 # 和 - 照原样显示，回车只跟着缩进。
func TestLiveSkipsCodeAndLinks(t *testing.T) {
	for _, n := range []store.Note{
		{Text: "# 注释\n- a: 1", Kind: "code", CodeLang: "yaml"},
		{Text: "https://a.b/__x__", Kind: "link", URL: "https://a.b/__x__"},
	} {
		a, _ := testApp(t)
		dt := editTester(t, a, addNote(t, a, n))
		if e := a.detail.ed; looks(e) != n.Text || len(e.st.LineStyles()) > 0 || dt.HasText("原文") || dt.HasText("排版") {
			t.Fatalf("%s 卡不该套排版：%q %v", n.Kind, looks(e), dt.Texts())
		}
	}
}

// 勾选框：点一下只改一个字，光标不动，自成一步撤销。
func TestLiveTick(t *testing.T) {
	a, dt, e := liveTester(t, "开头\n- [ ] 甲\n- [x] 乙", 1)
	dt.Type("字")
	dt.Frame()
	x, y := caretAt(t, a, len([]rune("开字头\n- [ ] ")))
	dt.ClickAt(x-e.markW()/2, y)
	dt.Frame()
	if a.detail.text != "开字头\n- [x] 甲\n- [x] 乙" || a.detail.editRange != [2]int{2, 2} {
		t.Fatalf("点勾选框 %q 光标=%v", a.detail.text, a.detail.editRange)
	}
	dt.Command("undo")
	dt.Frame()
	if a.detail.text != "开字头\n- [ ] 甲\n- [x] 乙" {
		t.Fatalf("撤销只退勾选：%q", a.detail.text)
	}
	dt.Type("了")
	dt.Frame()
	if !strings.Contains(a.detail.text, "了") {
		t.Fatalf("点过以后键盘还在编辑框：%q", a.detail.text)
	}
	dt.RightClickAt(x-e.markW()/2, y)
	if got := strings.Join(dt.Menu(), " "); !strings.HasPrefix(got, "剪切") || strings.Contains(got, "Comment") {
		t.Fatalf("勾选框上右键：%s", got)
	}
}

// 鼠标：按下时记号先不动，双击选中的还是原来那个词；松手过一会儿才露出来，按键则马上露出。
func TestLiveMouse(t *testing.T) {
	src := "看 **hello world** 这里"
	a, dt, e := liveTester(t, src, 0)
	x, y := caretAt(t, a, strings.Index(src, "hello")-2+2) // 「看」占三个字节，折成字数少 2
	dt.ClickAt(x+4, y)
	dt.Frame()
	if strings.Contains(looks(e), "**") {
		t.Fatalf("刚按下就露出记号，第二下会点错字：%q", looks(e))
	}
	dt.ClickAt(x+4, y)
	dt.Frame()
	if lo, hi, _ := a.detailSelection(""); string([]rune(src)[lo:hi]) != "hello" {
		t.Fatalf("双击选中的是 %q", string([]rune(src)[lo:hi]))
	}
	dt.Advance(liveHold + 20*time.Millisecond)
	dt.Frame()
	if !strings.Contains(looks(e), "**hello world**") {
		t.Fatalf("过一会儿应露出：%q", looks(e))
	}

	a, dt, e = liveTester(t, src, 0)
	x, y = caretAt(t, a, 2)
	x1, _ := caretAt(t, a, len([]rune("看 **hello world** ")))
	dt.Press(x+1, y)
	for i := range 6 {
		dt.Move(x+(x1-x)*float32(i+1)/6, y)
		dt.Frame()
		if strings.Contains(looks(e), "**") {
			t.Fatalf("拖选途中不该露出记号：%q", looks(e))
		}
	}
	dt.Release(x1, y)
	dt.Frame()
	if lo, hi, _ := a.detailSelection(""); hi <= lo || !strings.Contains(string([]rune(src)[lo:hi]), "hello world") {
		t.Fatalf("拖选：%d-%d", lo, hi)
	}

	// 点在粗体末尾后面，马上退格：退掉的是最后一个字，不是记号
	a, dt, e = liveTester(t, "**粗体** 后", 9)
	x, y = caretAt(t, a, 4)
	dt.ClickAt(x-1, y)
	dt.Key(0, ui.KeyBackspace)
	dt.Frame()
	if a.detail.text != "**粗** 后" && a.detail.text != "**粗体* 后" {
		t.Fatalf("点完马上退格：%q", a.detail.text)
	}
}

// 代码块里不续列表、不藏记号；没收尾的代码块一直到末尾。
func TestLiveCodeBlock(t *testing.T) {
	a, dt, e := liveTester(t, "```go\n- a **b**\n```\n- 项", -1)
	if got := looks(e); !strings.Contains(got, "- a **b**") || strings.Contains(got, "```") || !strings.HasPrefix(got, "go\n") {
		t.Fatalf("代码块显示 %q", got)
	}
	end := len([]rune("```go\n- a **b**"))
	a.detail.editSel = [2]int{end, end}
	dt.Frame()
	dt.Key(0, ui.KeyEnter)
	dt.Frame()
	if a.detail.text != "```go\n- a **b**\n\n```\n- 项" {
		t.Fatalf("代码块里回车不续列表：%q", a.detail.text)
	}
	_, _, e = liveTester(t, "字\n```\n# a\n- b", 0)
	if got := looks(e); !strings.HasSuffix(got, "# a\n- b") {
		t.Fatalf("没收尾的代码块：%q", got)
	}
}

// 表格画成表；光标进去露出原文，出来又画成表。
func TestLiveTable(t *testing.T) {
	src := "前\n\n| 环境 | 结果 |\n|---|---|\n| 沙箱 | 通过 |\n\n后"
	a, dt, e := liveTester(t, src, 0)
	if !dt.HasText("沙箱") || strings.Contains(looks(e), "|") {
		t.Fatalf("应画成表 %q %v", looks(e), dt.Texts())
	}
	x, y := boxAt(t, dt, "沙箱")
	dt.RightClickAt(x, y)
	if got := strings.Join(dt.Menu(), " "); got != "剪切 复制 粘贴 - 全选" {
		t.Fatalf("表格上右键：%s", got)
	}
	dt.CloseMenu()
	dt.ClickAt(x, y)
	dt.Advance(liveHold + 20*time.Millisecond)
	dt.Frame()
	dt.Frame()
	if !strings.Contains(looks(e), "| 沙箱 | 通过 |") || dt.HasText("沙箱") {
		t.Fatalf("点表格应露出原文 %q 光标=%v", looks(e), a.detail.editRange)
	}
	a.detail.editSel = [2]int{0, 0}
	dt.Frame()
	dt.Frame()
	if !dt.HasText("沙箱") || a.detail.text != src {
		t.Fatalf("光标离开应又画成表 %q", looks(e))
	}
}

// 挨着表格、代码块按键：照原文走一步，不会一次删掉整张表。
func TestLiveKeysNextToTable(t *testing.T) {
	src := "前\n\n| 环境 | 结果 |\n|---|---|\n| 沙箱 | 通过 |\n\n后\n```go\nx\n```"
	n := func(s string) int { return len([]rune(src[:strings.Index(src, s)])) }
	below, end := n("\n后"), n("\n\n后")
	for _, x := range []struct {
		name string
		at   int
		mods ui.Modifiers
		key  ui.Key
		text string
		want int
	}{
		{"表格下一行退格", below, 0, ui.KeyBackspace, strings.Replace(src, "|\n\n后", "|\n后", 1), end},
		{"表格下一行 ⌘ 退格", below, ui.Cmd, ui.KeyBackspace, strings.Replace(src, "|\n\n后", "|\n后", 1), end},
		{"表格下一行 ⌃H", below, ui.Ctrl, ui.KeyH, strings.Replace(src, "|\n\n后", "|\n后", 1), end},
		{"表格下一行 ↑", below, 0, ui.KeyUp, src, n("| 沙箱")},
		{"表格下一行 ←", below, 0, ui.KeyLeft, src, end},
		{"表格上一行 ↓", 2, 0, ui.KeyDown, src, 3},
		{"表格上一行往后删", 2, 0, ui.KeyDelete, strings.Replace(src, "前\n\n", "前\n", 1), 2},
		{"代码第一行行首退格", n("x\n"), 0, ui.KeyBackspace, strings.Replace(src, "go\nx", "gox", 1), n("\nx")},
	} {
		a, dt, _ := liveTester(t, src, x.at)
		dt.Key(x.mods, x.key)
		dt.Frame()
		if a.detail.text != x.text || a.detail.editRange != [2]int{x.want, x.want} {
			t.Errorf("%s：光标=%v 应为 %d，正文 %q", x.name, a.detail.editRange, x.want, a.detail.text)
		}
	}
	a, dt, _ := liveTester(t, src, below)
	dt.Key(ui.Alt, ui.KeyBackspace)
	dt.Frame()
	if !strings.Contains(a.detail.text, "| 沙箱 | 通过") {
		t.Errorf("⌥ 退格只退一个词：%q", a.detail.text)
	}
}

// ⌘←：先停在正文开头（圆点后面），再按才到记号前面；没有记号的行一次到头。⇧⌘← 选中这一段。
func TestLiveLineStart(t *testing.T) {
	a, dt, _ := liveTester(t, "普通\n- [ ] 甲乙", -1)
	for i, want := range []int{9, 3} {
		dt.Key(ui.Cmd, ui.KeyLeft)
		dt.Frame()
		if a.detail.editRange != [2]int{want, want} {
			t.Fatalf("第 %d 次 ⌘←：%v，应为 %d", i+1, a.detail.editRange, want)
		}
	}
	a.detail.editSel = [2]int{11, 11}
	dt.Frame()
	dt.Key(ui.Cmd|ui.Shift, ui.KeyLeft)
	dt.Frame()
	if a.detail.editRange != [2]int{11, 9} {
		t.Fatalf("⇧⌘←：%v", a.detail.editRange)
	}
	a.detail.editSel = [2]int{2, 2}
	dt.Frame()
	dt.Key(ui.Cmd, ui.KeyLeft)
	dt.Frame()
	if a.detail.editRange != [2]int{0, 0} {
		t.Fatalf("普通行 ⌘←：%v", a.detail.editRange)
	}
}

// 鼠标停在勾选框、画出来的表格上，滚轮照常滚页面。
func TestLiveWheel(t *testing.T) {
	a, dt, e := liveTester(t, strings.Repeat("段落\n", 6)+"- [ ] 勾选\n\n| a | b |\n|---|---|\n| 格子 | d |\n\n"+strings.Repeat("段落\n\n", 40), 0)
	x, y := caretAt(t, a, len([]rune(strings.Repeat("段落\n", 6)+"- [ ] ")))
	tx, ty := boxAt(t, dt, "格子")
	for _, p := range [][2]float32{{x - e.markW()/2, y}, {tx, ty}} {
		a.detail.scroll.Y = 0
		dt.Frame()
		dt.Scroll(p[0], p[1], 0, 60)
		dt.Frame()
		if a.detail.scroll.Y < 40 {
			t.Errorf("在 %v 滚了 60，只走了 %.0f", p, a.detail.scroll.Y)
		}
	}
}

// 输入法组字挨着记号：组字时记号露着、不跳，上屏以后只多了那个字，⌘Z 一次退掉。
func TestLiveCompose(t *testing.T) {
	a, dt, e := liveTester(t, "看**粗**字", 4)
	dt.Compose("ni", 2)
	dt.Frame()
	if !strings.Contains(looks(e), "**粗ni**") {
		t.Fatalf("组字时 %q", looks(e))
	}
	dt.Type("你")
	dt.Frame()
	if a.detail.text != "看**粗你**字" || a.detail.editRange != [2]int{5, 5} {
		t.Fatalf("上屏 %q %v", a.detail.text, a.detail.editRange)
	}
	dt.Command("undo")
	dt.Frame()
	if a.detail.text != "看**粗**字" {
		t.Fatalf("撤销 %q", a.detail.text)
	}
}

// 落点不会停在藏着的记号中间，也不会落进粗体里面；画成表的表格只落在前面或后面。
func TestLiveDropSettles(t *testing.T) {
	src := "看**粗**字\n# 标题\n- 项\n\n| a | b |\n|---|---|\n| c | d |\n\n尾"
	_, _, e := liveTester(t, src, -1)
	at := func(s string) int { return strings.Index(src, s) }
	for _, x := range []struct{ off, want int }{
		{3, 3}, {4, 3}, {5, 3}, {8, 10}, {9, 10}, {10, 10},
		{at("# ") + 1, at("标题")}, {at("# "), at("# ")}, {at("- ") + 1, at("- ")}, {at("项"), at("项")},
	} {
		if got := e.settle(x.off); got != x.want {
			t.Errorf("第 %d 个字节应挪到 %d，得到 %d", x.off, x.want, got)
		}
	}
	top, bot := float32(e.st.LineTop(4)), float32(e.st.LineTop(7))
	if off, _ := e.at(20, top+4); off != at("\n| a") {
		t.Errorf("表格上半：%d，应为 %d", off, at("\n| a"))
	}
	if off, _ := e.at(20, bot-4); off != at("\n尾") {
		t.Errorf("表格下半：%d，应为 %d", off, at("\n尾"))
	}
}

// 截图目检：「原文」，以及最窄、较宽的窗口（TOSKR_SHOT_DIR）。
func TestShotLive(t *testing.T) {
	if os.Getenv("TOSKR_SHOT_DIR") == "" {
		t.Skip("set TOSKR_SHOT_DIR")
	}
	for _, dark := range []bool{false, true} {
		a, _ := testApp(t, draftSample)
		dt := editTester(t, a, a.store.Notes()[0])
		dt.SetScale(2)
		dt.SetDark(dark)
		a.detail.editSel = [2]int{0, 0}
		for _, w := range []int{380, 560, 800} {
			dt.SetSize(w, 860)
			for _, raw := range []bool{false, true} {
				a.detail.editRaw = raw
				editShot(t, dt, fmt.Sprintf("live-%v-%d-%v", dark, w, raw))
			}
		}
	}
}
