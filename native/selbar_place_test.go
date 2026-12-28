package main

import (
	"fmt"
	"strings"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
)

func TestSelBarTop(t *testing.T) {
	// 视区 [60, 500)，工具条高 32，间距 6
	cases := []struct {
		name        string
		top, bot, h float32
		below       bool
		want        float32
	}{
		{"上方放得下", 200, 220, 32, false, 162},
		{"上方被标题栏挡，翻到下方", 80, 100, 32, false, 106},
		{"下方也越过操作坞，夹在坞上", 80, 480, 32, false, 468},
		{"选区滚出视区上方，夹在标题栏下", -300, -280, 32, false, 60},
		{"带链接输入行更高", 200, 220, 66, false, 128},
		{"往下划的放下方", 200, 220, 32, true, 226},
		{"往下划到坞边，换到上方", 460, 480, 32, true, 422},
	}
	for _, c := range cases {
		if got := selBarTop(c.top, c.bot, c.h, 60, 500, c.below); got != c.want {
			t.Errorf("%s: got %v want %v", c.name, got, c.want)
		}
	}
}

// 编辑态划词工具条贴着选区：首行（上方被标题栏挡）翻到下方，往下选几行工具条随之下移约同样行数，都不在底部回落位。
func TestSelBarFollowsEditSelection(t *testing.T) {
	var lines []string
	for i := range 20 {
		lines = append(lines, fmt.Sprintf("第%02d行内容", i))
	}
	a, _ := testApp(t, strings.Join(lines, "\n"))
	n := a.store.Notes()[0]
	dt := detailTester(t, a, n)
	a.enterDetailEdit(n)
	dt.Frame() // 编辑器先布局一帧（实际使用中选区总在编辑器出现之后）
	barAt := func(line int) ui.Rect {
		t.Helper()
		lo := line * 7 // 每行 6 字 + 换行
		a.detail.editSel = [2]int{lo, lo + 6}
		for range 6 {
			dt.Frame()
		}
		r, ok := dt.Find("已选 6 字")
		if !ok {
			t.Fatalf("第 %d 行选中后无工具条 %v", line, dt.Texts())
		}
		return r
	}
	fallback := float32(540 - 56 - 32)
	r1, r5 := barAt(5), barAt(9)
	if r1.Y >= fallback-20 || r5.Y >= fallback-20 {
		t.Fatalf("工具条仍在底部：%v %v", r1, r5)
	}
	if d := r5.Y - r1.Y; d < 4*21.125-6 || d > 4*21.125+6 {
		t.Fatalf("选区下移 4 行，工具条应随之下移约 %.0f，实际 %.1f（%v → %v）", 4*21.125, d, r1, r5)
	}
}

// 阅读态拖选：工具条贴着选中行；松手后鼠标移到窗底，工具条不跟着跑到底部（用户 2026-11-16 截图）。
func TestSelBarFollowsReadSelection(t *testing.T) {
	var paras []string
	for i := range 12 {
		paras = append(paras, fmt.Sprintf("第%02d段内容文字", i))
	}
	a, _ := testApp(t, strings.Join(paras, "\n\n"))
	held := false
	selDragging = func() bool { return held } // testApp 已登记还原
	n := a.store.Notes()[0]
	dt := detailTester(t, a, n)
	dt.Frame()
	line, ok := dt.Find("第05段内容文字")
	if !ok {
		t.Fatalf("找不到正文 %v", dt.Texts())
	}
	y := line.Y + line.H/2
	held = true
	dt.Press(line.X+2, y)
	dt.Frame()
	dt.Move(line.X+line.W-2, y)
	dt.Frame()
	held = false
	dt.Release(line.X+line.W-2, y)
	dt.Frame()
	dt.Move(line.X, 520) // 松手后鼠标移向窗底
	for range 6 {
		dt.Frame()
	}
	bar, ok := dt.Find("已选 8 字")
	if !ok {
		t.Fatalf("划选后无工具条 %v", dt.Texts())
	}
	if d := bar.Y - line.Y; d < -60 || d > 60 {
		t.Fatalf("工具条应贴着选中行：bar=%v line=%v", bar, line)
	}
}

func TestSelBarLeft(t *testing.T) {
	// 窗宽 [0, 560)，工具条宽 300
	for _, c := range []struct {
		name              string
		left, right, want float32
	}{
		{"居中对准选区", 200, 300, 100},
		{"贴左缘钳到 6", 0, 40, 6},
		{"贴右缘钳到 560-6-300", 500, 560, 254},
	} {
		if got := selBarLeft(c.left, c.right, 300, 0, 560); got != c.want {
			t.Errorf("%s: got %v want %v", c.name, got, c.want)
		}
	}
}

// 同 Tauri：选词态工具条贴着选中键帽（不在底部回落位），且只占自身宽度、不挡同行其他键帽。
func TestSelBarFollowsPickChips(t *testing.T) {
	a, _ := testApp(t, "复现测试 一段文字 demo.user@example.com我·w")
	n := a.store.Notes()[0]
	dt := detailTester(t, a, n)
	mustClick(t, dt, "选词")
	mustClick(t, dt, "文字")
	for range 6 {
		dt.Frame()
	}
	bar, ok := dt.Find("已选 2 字")
	chip, _ := dt.Find("文字")
	if !ok {
		t.Fatalf("无工具条 %v", dt.Texts())
	}
	if bar.Y > chip.Y+80 {
		t.Fatalf("工具条应贴着键帽：bar=%v chip=%v", bar, chip)
	}
	mustClick(t, dt, "demo.user")
	if got := a.pickedText(n.Text); got != "文字 demo.user" {
		t.Fatalf("工具条挡住了同行键帽：%q", got)
	}
}

// 拖着划好几行：往下划的，工具条在松手那一行下面；往上划的，在那一行上面；水平对着松手的位置。阅读态、编辑态一样。
func TestSelBarWhereReleased(t *testing.T) {
	var lines []string
	for i := range 12 {
		lines = append(lines, fmt.Sprintf("第%02d段内容文字，后面再写长一点", i))
	}
	for _, edit := range []bool{false, true} {
		sep := "\n\n"
		if edit {
			sep = "\n"
		}
		a, _ := testApp(t, strings.Join(lines, sep))
		held := false
		selDragging = func() bool { return held }
		n := a.store.Notes()[0]
		dt := detailTester(t, a, n)
		if edit {
			a.enterDetailEdit(n)
		}
		dt.Frame()
		dt.Frame()
		editTop := float32(0)
		if edit { // 编辑框里的字不在 Texts 里：选中第一行，量它的顶边
			a.detail.editSel = [2]int{0, 3}
			dt.Frame()
			dt.Frame()
			if editTop = a.detail.sel.top; !a.detail.sel.ok {
				t.Fatal("量不到编辑框第一行")
			}
			a.detail.editSel = [2]int{0, 0} // 别让这一次的工具条挡住后面要划的行
			dt.Frame()
			dt.Advance(300 * time.Millisecond)
			dt.Frame()
		}
		rowAt := func(i int) (x, y float32) { // 第 i 行正中，离左边 60
			if !edit {
				r, ok := dt.Find(lines[i])
				if !ok {
					t.Fatalf("找不到正文 %v", dt.Texts())
				}
				return r.X + 60, r.Y + r.H/2
			}
			return 80, editTop + 21.125*(float32(i)+0.5)
		}
		drag := func(from, to int) (bar ui.Rect, x, y float32) {
			t.Helper()
			x0, y0 := rowAt(from)
			x, y = rowAt(to)
			held = true
			dt.Press(x0, y0)
			dt.Frame()
			for i := 1; i <= 4; i++ {
				dt.Move(x0, y0+(y-y0)*float32(i)/4)
				dt.Frame()
			}
			held = false
			dt.Release(x, y)
			for range 6 {
				dt.Frame()
			}
			dt.Move(5, 300) // 松手后指针移开，工具条不跟着跑
			for range 3 {
				dt.Advance(200 * time.Millisecond) // 上一次的工具条淡出完
				dt.Frame()
			}
			bar, ok := dt.Find("复制选中片段")
			if !ok {
				t.Fatalf("编辑 %v：划选后没有工具条 %v", edit, dt.Texts())
			}
			return bar, x, y
		}
		if bar, _, y := drag(2, 5); bar.Y < y+8 || bar.Y > y+30 {
			t.Errorf("编辑 %v：往下划，应在松手那一行下面：工具条 %v 松手 %v", edit, bar, y)
		}
		dt.Press(400, 480)
		dt.Release(400, 480)
		dt.Frame()
		if bar, _, y := drag(8, 5); bar.Y+bar.H > y-8 || bar.Y+bar.H < y-30 {
			t.Errorf("编辑 %v：往上划，应在松手那一行上面：工具条 %v 松手 %v", edit, bar, y)
		}
	}
}

// 划着词按 Esc：先收起工具条，窗口还在；再按才轮到关窗。
func TestSelBarEscFirst(t *testing.T) {
	a, _ := testApp(t, "第一段内容文字\n\n第二段内容文字")
	held := false
	selDragging = func() bool { return held }
	n := a.store.Notes()[0]
	dt := detailTester(t, a, n)
	dt.Frame()
	r, _ := dt.Find("第一段内容文字")
	held = true
	dt.Press(r.X+2, r.Y+r.H/2)
	dt.Move(r.X+60, r.Y+r.H/2)
	dt.Frame()
	held = false
	dt.Release(r.X+60, r.Y+r.H/2)
	dt.Frame()
	dt.Frame()
	if !dt.HasText("复制选中片段") {
		t.Fatalf("划选后应有工具条 %v", dt.Texts())
	}
	dt.Key(0, ui.KeyEscape)
	dt.Frame()
	dt.Advance(300 * time.Millisecond)
	dt.Frame()
	if len(a.detail.readSel) != 0 || dt.HasText("复制选中片段") || a.detail.id != n.ID {
		t.Fatalf("第一次 Esc 只收起工具条：选区 %v", a.detail.readSel)
	}
}
