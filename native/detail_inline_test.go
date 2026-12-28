package main

import (
	"strings"
	"testing"

	"github.com/egoist/mygo/ui"
)

// 选中的字已经有这一层就去掉，没有就加上；其余的字和别的格式都不动。用 ⟦⟧ 标选区。
func TestToggleInline(t *testing.T) {
	for _, c := range []struct {
		k        inlineMark
		in, want string
	}{
		{markBold, "给⟦回调⟧加上", "给⟦**回调**⟧加上"},
		{markBold, "给**⟦回调⟧**加上", "给⟦回调⟧加上"},
		{markBold, "给⟦**回调**⟧加上", "给⟦回调⟧加上"},
		{markBold, "给__⟦回调⟧__加上", "给⟦回调⟧加上"},
		// 三个记号只去掉对应的那一层
		{markBold, "***⟦回调⟧***", "*⟦回调⟧*"},
		{markItalic, "***⟦回调⟧***", "**⟦回调⟧**"},
		{markItalic, "**⟦回调⟧**", "**⟦*回调*⟧**"},
		{markBold, "*⟦回调⟧*", "*⟦**回调**⟧*"},
		{markItalic, "*⟦回调⟧*", "⟦回调⟧"},
		{markItalic, "给_⟦回调⟧_加上", "给⟦回调⟧加上"},
		// 只选了一部分；前后留下的照旧加粗，空格不留在记号里面
		{markBold, "**⟦回调⟧超时**", "⟦回调⟧**超时**"},
		{markBold, "**回调⟦超时⟧**", "**回调**⟦超时⟧"},
		{markBold, "**回调 ⟦超时⟧ 重试**", "**回调** ⟦超时⟧ **重试**"},
		// 选区比粗体大、和粗体挨着：并成一处
		{markBold, "⟦给**回调**加上⟧", "⟦**给回调加上**⟧"},
		{markBold, "**回调**⟦超时⟧", "**回调⟦超时**⟧"},
		// 两头的空白留在记号外面，不然画不成粗体
		{markBold, "给⟦ 回调 ⟧加上", "给⟦ **回调** ⟧加上"},
		// 别的格式不拆坏
		{markBold, "⟦看[文档](https://a.b)⟧", "⟦**看[文档](https://a.b)**⟧"},
		{markBold, "看[⟦文档⟧](https://a.b)", "看[⟦**文档**⟧](https://a.b)"},
		{markBold, "用`⟦foo⟧`试", "用**`⟦foo⟧`**试"},
		{markBold, "**a *b⟦ c* d⟧**", "__a__ *__b__⟦ c* d⟧"},
		{markStrike, "先⟦重试⟧三次", "先⟦~~重试~~⟧三次"},
		{markStrike, "先~~⟦重试⟧~~三次", "先⟦重试⟧三次"},
		{markCode, "改⟦user_id⟧这一列", "改⟦`user_id`⟧这一列"},
		{markCode, "改`⟦user_id⟧`这一列", "改⟦user_id⟧这一列"},
		{markCode, "写⟦a`b⟧", "写⟦``a`b``⟧"},
		{markCode, "**⟦回调⟧**", "**⟦`回调`⟧**"},
		// 每行各自加，不把列表、标题、引用的记号包进去
		{markBold, "⟦- 回调\n- 超时⟧", "⟦- **回调**\n- **超时**⟧"},
		{markBold, "⟦- **回调**\n- **超时**⟧", "⟦- 回调\n- 超时⟧"},
		{markBold, "⟦- **回调**\n- 超时⟧", "⟦- **回调**\n- **超时**⟧"},
		{markBold, "⟦## 1. 标题\n> - [ ] 核对⟧", "⟦## **1. 标题**\n> - [ ] **核对**⟧"},
		// 代码块里没有粗体
		{markBold, "```\n⟦a := 1⟧\n```", "```\n⟦a := 1⟧\n```"},
	} {
		src, lo, hi := unmark(c.in)
		out, nlo, nhi := toggleInline(src, lo, hi, c.k)
		r := []rune(out)
		if got := string(r[:nlo]) + "⟦" + string(r[nlo:nhi]) + "⟧" + string(r[nhi:]); got != c.want {
			t.Errorf("%s 按 %s\n  得到 %s\n  应为 %s", c.in, c.k.mark, got, c.want)
		}
	}
}

// 加上再去掉，回到原文；选区还是那几个字。
func TestToggleInlineRoundTrip(t *testing.T) {
	src := "回调 *超时* 时按 `retry` 重试，见[文档](https://a.b)和 **上线** 说明"
	n := len([]rune(src))
	for _, k := range []inlineMark{markBold, markItalic, markStrike} {
		for lo := 0; lo < n; lo++ {
			for hi := lo + 1; hi <= n; hi++ {
				if inlineOn(src, lo, hi, k) {
					continue
				}
				one, a, b := toggleInline(src, lo, hi, k)
				if one == src { // 选中的只有空白或记号
					continue
				}
				if shown, was := string(parseInline(mdLines(one, 0)[0]).r), string(parseInline(mdLines(src, 0)[0]).r); shown != was {
					t.Fatalf("%s 选中 [%d,%d)：画出来的字变了\n%s\n%s", k.mark, lo, hi, one, shown)
				}
				if !inlineOn(one, a, b, k) {
					t.Fatalf("%s 选中 [%d,%d)：加完应认得出已经加上 %s", k.mark, lo, hi, one)
				}
				two, _, _ := toggleInline(one, a, b, k)
				if shown := string(parseInline(mdLines(two, 0)[0]).r); shown != string(parseInline(mdLines(src, 0)[0]).r) || inlineOn(two, a, b, k) {
					t.Fatalf("%s 选中 [%d,%d)：再按一次应去掉\n%s\n%s", k.mark, lo, hi, one, two)
				}
			}
		}
	}
}

func unmark(s string) (string, int, int) {
	lo := len([]rune(s[:strings.Index(s, "⟦")]))
	s = strings.Replace(s, "⟦", "", 1)
	hi := len([]rune(s[:strings.Index(s, "⟧")]))
	return strings.Replace(s, "⟧", "", 1), lo, hi
}

// 已加粗的字再按 ⌘B 去掉；已斜体的再按 ⌘I 去掉，不会变成粗体。
func TestDetailBoldTogglesOff(t *testing.T) {
	a, _ := testApp(t, "请在**回调**里重试")
	n := a.store.Notes()[0]
	dt := detailTester(t, a, n)
	a.enterDetailEdit(n)
	a.detail.editSel = [2]int{4, 6} // 回调
	dt.Frame()
	dt.Frame()
	dt.Key(ui.Cmd, ui.KeyB)
	dt.Frame()
	dt.Frame()
	if a.detail.text != "请在回调里重试" || a.detail.editRange != [2]int{2, 4} {
		t.Fatalf("已加粗再按 ⌘B 应去掉 %q %v", a.detail.text, a.detail.editRange)
	}
	dt.Key(ui.Cmd, ui.KeyI)
	dt.Frame()
	dt.Frame()
	dt.Key(ui.Cmd, ui.KeyI)
	dt.Frame()
	if a.detail.text != "请在回调里重试" {
		t.Fatalf("已斜体再按 ⌘I 应去掉 %q", a.detail.text)
	}
}
