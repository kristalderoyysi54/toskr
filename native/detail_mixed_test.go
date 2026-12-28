package main

import (
	"fmt"
	"image/color"
	"os"
	"strings"
	"testing"

	"github.com/egoist/mygo/ui"

	"github.com/toskr/native/internal/store"
)

// mixedTester：文字块之间各夹一张图的卡，进了编辑，光标在第 blk 段（0 起）第 at 个字前面。
func mixedTester(t *testing.T, blk, at int, texts ...string) (*app, *ui.Tester, store.Note) {
	t.Helper()
	a, _ := testApp(t)
	fs := addColorImages(t, a, len(texts))
	var bs []store.ContentBlock
	for i, s := range texts {
		if i > 0 {
			bs = append(bs, store.ContentBlock{Type: "image", File: fs[i-1], Width: 40, Height: 40})
		}
		bs = append(bs, store.ContentBlock{Type: "text", Text: s})
	}
	n, _, _ := a.store.Add(store.Note{Section: store.SectionInbox, Text: store.TextFromBlocks(bs), Blocks: bs})
	dt := detailTester(t, a, n)
	dt.SetSize(560, 700)
	a.enterDetailEdit(n)
	a.detail.blkSet = [3]int{2*blk + 1, at, at}
	for range 4 {
		dt.Frame()
	}
	return a, dt, n
}

func blockTexts(a *app) string {
	var out []string
	for _, b := range a.detail.blocks {
		if b.Type != "image" {
			out = append(out, b.Text)
		}
	}
	return strings.Join(out, " / ")
}

// 图文卡每段文字和纯文字卡用同一个编辑框：只有光标所在那一段露出记号，字号跟阅读一样；
// 「原文」和「排版」来回切，图片还在，光标和撤销也在。
func TestMixedEditSameEditor(t *testing.T) {
	a, dt, _ := mixedTester(t, 1, 0, "# 甲\n一 **粗** 字", "二 **粗** 字")
	eds := a.detail.eds
	if len(eds) != 2 || looks(eds[0]) != "甲\n一 粗 字" || looks(eds[1]) != "二 粗 字" {
		t.Fatalf("没有光标的一段应藏起记号：%d %q %q", len(eds), looks(eds[0]), looks(eds[1]))
	}
	if fs := a.detailFS(); eds[0].look.fs != fs || eds[1].look.fs != fs {
		t.Fatalf("字号应跟阅读一样 %v：%v %v", fs, eds[0].look.fs, eds[1].look.fs)
	}
	dt.Type("新")
	dt.Frame()
	if dt.HasText("渲染") {
		t.Fatal("边写边排版，不用再单独看「渲染」")
	}
	mustClick(t, dt, "原文")
	dt.Frame()
	if looks(eds[0]) != "# 甲\n一 **粗** 字" || !dt.HasText("图片 1") || !dt.HasText("排版") {
		t.Fatalf("「原文」应露出记号、图片还在：%q", looks(eds[0]))
	}
	mustClick(t, dt, "排版")
	dt.Type("字")
	dt.Frame()
	if got := blockTexts(a); got != "# 甲\n一 **粗** 字 / 新字二 **粗** 字" {
		t.Fatalf("切换后光标应在原处：%q", got)
	}
	x, y := eds[0].box.X+60, eds[0].box.Y+eds[0].box.H-8
	dt.ClickAt(x, y) // 点到第一段：记号跟着光标走
	for range 3 {
		dt.Advance(4e8)
		dt.Frame()
	}
	dt.Type("A")
	dt.Frame()
	if got := a.detail.blocks[0].Text; a.detail.blkActive != 1 || !strings.Contains(got, "A") {
		t.Fatalf("点了哪一段就写进哪一段：%d %q", a.detail.blkActive, got)
	}
}

// 图文卡里 ⌘Z 一次只退一步；一次改了几段的（处理整篇、全部替换），一步全退，重做也一起。
func TestMixedUndoOneStep(t *testing.T) {
	upper := textOps[2].apply
	for _, x := range []struct {
		name string
		do   func(a *app, dt *ui.Tester, n store.Note)
		want string
	}{
		{"加粗", func(a *app, dt *ui.Tester, n store.Note) {
			a.detail.blkSet = [3]int{3, 0, 5}
			dt.Frame()
			dt.Key(ui.Cmd, ui.KeyB)
		}, "hello one / **hello** two字"},
		{"处理整篇", func(a *app, dt *ui.Tester, n store.Note) { a.applyEditTextOp(n, upper) }, "HELLO ONE / HELLO TWO字"},
		{"插入卡片", func(a *app, dt *ui.Tester, n store.Note) {
			a.detail.blkSet = [3]int{3, 6, 6}
			dt.Frame()
			a.insertWithUndo(n.ID, "big ", nil, false)
		}, "hello one / hello big two字"},
		{"拖进来", func(a *app, dt *ui.Tester, n store.Note) {
			a.dropIntoDraft(n, []store.Note{{ID: "drop", Text: "new "}}, 6, [2]int{0, 0}, 2)
		}, "hello one / hello new two字"},
		{"全部替换", func(a *app, dt *ui.Tester, n store.Note) {
			dt.Key(ui.Cmd, ui.KeyF)
			dt.Frame()
			dt.Type("hello")
			a.detail.replace = "bye"
			mustClick(t, dt, "全部替换")
			dt.Key(0, ui.KeyEscape)
			dt.Frame()
		}, "bye one / bye two字"},
	} {
		a, dt, n := mixedTester(t, 1, 9, "hello one", "hello two")
		dt.Type("字")
		dt.Frame()
		x.do(a, dt, n)
		dt.Frame()
		dt.Frame()
		if got := blockTexts(a); got != x.want {
			t.Errorf("%s：%q，应为 %q", x.name, got, x.want)
			continue
		}
		for i, want := range []string{"hello one / hello two字", "hello one / hello two"} {
			dt.Command("undo")
			dt.Frame()
			if got := blockTexts(a); got != want {
				t.Errorf("%s：第 %d 次 ⌘Z 是 %q，应为 %q", x.name, i+1, got, want)
			}
		}
		dt.Command("redo")
		dt.Command("redo")
		dt.Frame()
		if got := blockTexts(a); got != x.want {
			t.Errorf("%s：重做两次是 %q", x.name, got)
		}
	}
}

// 删掉前面的图片，后面那段的光标和撤销都还在；回车续列表、选中文字粘贴网址，在图文卡里一样。
func TestMixedTyping(t *testing.T) {
	a, dt, _ := mixedTester(t, 1, 5, "甲", "- 第一项")
	dt.Key(0, ui.KeyEnter)
	dt.Type("第二项")
	dt.Frame()
	if got := a.detail.blocks[2].Text; got != "- 第一项\n- 第二项" {
		t.Fatalf("回车应续上列表：%q", got)
	}
	dt.Key(0, ui.KeyTab)
	dt.Frame()
	if got := a.detail.blocks[2].Text; got != "- 第一项\n  - 第二项" {
		t.Fatalf("Tab 往里一级：%q", got)
	}
	mustClick(t, dt, "删除图片 1")
	dt.Frame()
	dt.Type("完")
	dt.Frame()
	if len(a.detail.blocks) != 2 || a.detail.blocks[1].Text != "- 第一项\n  - 第二项完" {
		t.Fatalf("删掉图片后应接着写：%+v", a.detail.blocks)
	}
	dt.Command("undo")
	dt.Command("undo")
	dt.Frame()
	if got := a.detail.blocks[1].Text; got != "- 第一项\n- 第二项" {
		t.Fatalf("删掉图片后撤销还在：%q", got)
	}
	a.detail.blkSet = [3]int{2, 2, 5}
	dt.Frame()
	dt.SetClipboard("https://example.com/a")
	dt.Command("paste")
	dt.Frame()
	if got := a.detail.blocks[1].Text; got != "- [第一项](https://example.com/a)\n- 第二项" {
		t.Fatalf("粘贴网址变链接：%q", got)
	}
}

// 图文卡里查找：几段一起数，跳到哪一段就露出哪一段的记号；关掉后选中当前这一处。
func TestMixedFind(t *testing.T) {
	a, dt, _ := mixedTester(t, 1, 0, "超时一", "看 **超时** 二\n超时三")
	dt.Key(ui.Cmd, ui.KeyF)
	dt.Frame()
	dt.Type("超时")
	dt.Frame()
	dt.Frame()
	if !dt.HasText("2 / 3") || !strings.Contains(looks(a.detail.eds[1]), "**超时**") {
		t.Fatalf("应从光标所在那一段开始：%v %q", dt.Texts(), looks(a.detail.eds[1]))
	}
	dt.Key(0, ui.KeyEnter)
	dt.Key(0, ui.KeyEnter)
	dt.Frame()
	if !dt.HasText("1 / 3") || strings.Contains(looks(a.detail.eds[1]), "**超时**") {
		t.Fatalf("应转回第一段：%v", dt.Texts())
	}
	a.detail.replace = "等待"
	mustClick(t, dt, "替换")
	dt.Frame()
	if got := blockTexts(a); got != "等待一 / 看 **超时** 二\n超时三" || !dt.HasText("1 / 2") {
		t.Fatalf("替换一处后停在下一段：%q %v", got, dt.Texts())
	}
	dt.Key(0, ui.KeyEscape)
	dt.Frame()
	dt.Frame()
	if _, _, sel := a.detailSelection(""); sel != "超时" || a.detail.blkActive != 3 {
		t.Fatalf("关掉后应选中当前这一处：%q %d", sel, a.detail.blkActive)
	}
}

// 截图目检：图文卡编辑（TOSKR_SHOT_DIR）。
func TestShotMixed(t *testing.T) {
	if os.Getenv("TOSKR_SHOT_DIR") == "" {
		t.Skip("set TOSKR_SHOT_DIR")
	}
	for _, dark := range []bool{false, true} {
		for _, raw := range []bool{false, true} {
			a, dt, _ := mixedTester(t, 1, 3, "# 登录超时\n\n回调的**超时**现在是 `5s`：", "- [x] 查网关日志\n- [ ] 改成和网关一致\n  1. 先改沙箱\n\n> 上线前再看一次")
			a.detail.editRaw = raw
			f, _ := a.store.SaveImage(colorPNG(t, 360, 150, color.RGBA{90, 140, 220, 255}))
			a.detail.blocks[1].File = f
			dt.SetScale(2)
			dt.SetDark(dark)
			dt.SetSize(560, 640)
			editShot(t, dt, fmt.Sprintf("mixed-%v-%v", dark, raw))
		}
	}
}

// 图文卡里没露过面的一段，高度也是准的：滚过去再滚回来，正文总长不变；窗口变宽以后也一样。
func TestMixedHeightsUnseen(t *testing.T) {
	long := strings.TrimSpace(strings.Repeat(strings.Repeat("回调的**超时**现在是 `5 秒`，网关是 15 秒。", 9)+"\n\n| 甲 | 乙 |\n|---|---|\n| 1 | 2 |\n\n", 12))
	a, dt, _ := mixedTester(t, 0, 0, long, long, long)
	for _, w := range []int{560, 720} {
		dt.SetSize(w, 540)
		a.detail.scroll.Y = 0
		waitPlace(dt)
		m := a.detail.scroll.MaxY
		for _, f := range []float32{0.5, 1, 0} {
			a.detail.scroll.Y = m * f
			waitPlace(dt)
			if abs32(a.detail.scroll.MaxY-m) > 1 {
				t.Fatalf("宽 %d：滚到 %.0f%% 以后，总长从 %.0f 变成 %.0f", w, f*100, m, a.detail.scroll.MaxY)
			}
		}
	}
}
