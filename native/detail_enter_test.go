package main

import (
	"strings"
	"testing"

	"github.com/egoist/mygo/ui"

	"github.com/toskr/native/internal/store"
)

// 按 E 进编辑，不把字母打进正文；查找栏打着字、只读预览里不抢。
func TestDetailEKeyEdits(t *testing.T) {
	a, _ := testApp(t, "一段文字")
	n := a.store.Notes()[0]
	dt := detailTester(t, a, n)
	dt.Key(ui.Cmd, ui.KeyF)
	dt.Frame()
	dt.TypeKey(0, ui.KeyE, "e")
	dt.Frame()
	if a.detail.edit || a.detail.findQuery != "e" {
		t.Fatalf("查找栏里打 e 不该进编辑 edit=%v 查找=%q", a.detail.edit, a.detail.findQuery)
	}
	dt.Key(0, ui.KeyEscape)
	dt.Frame()
	r, _ := dt.Find("一段文字")
	dt.ClickAt(r.X+5, r.Y+8) // 焦点在正文上也一样
	dt.Key(0, ui.KeyE)       // 真机按下时没有输入框在接字，不会再补一个「e」（mygo surface.go keyDown:），所以不用 TypeKey
	dt.Frame()
	dt.Frame()
	if !a.detail.edit || a.detail.text != "一段文字" {
		t.Fatalf("按 E 应进编辑 edit=%v 正文=%q", a.detail.edit, a.detail.text)
	}
	dt.TypeKey(0, ui.KeyE, "e")
	dt.Frame()
	if a.detail.text != "一段文字e" {
		t.Fatalf("进了编辑，e 就是打字 %q", a.detail.text)
	}

	v := store.Note{ID: "delivery-source-x", Text: "只读"}
	dt = detailTester(t, a, n)
	a.detail.virt = &v
	dt.Frame()
	dt.Key(0, ui.KeyE)
	dt.Frame()
	if a.detail.edit {
		t.Fatal("只读预览按 E 不该进编辑")
	}
}

// 双击正文下方的空白：进编辑，光标在末尾；双击正文照旧选中那个词，双击下方的能力卡不算。
func TestDetailDoubleClickBlankEdits(t *testing.T) {
	a, _ := testApp(t, "第一行\n第二行")
	n := a.store.Notes()[0]
	dt := detailTester(t, a, n)
	dt.Frame()
	double := func(x, y float32) {
		dt.ClickAt(x, y)
		dt.ClickAt(x, y)
		for range 4 {
			dt.Frame()
		}
	}
	r, ok := dt.Find("划词即改")
	if !ok {
		t.Fatal("缺能力卡", dt.Texts())
	}
	double(r.X+10, r.Y+10)
	if a.detail.edit {
		t.Fatal("双击能力卡不该进编辑")
	}
	double(300, r.Y+r.H+60)
	if !a.detail.edit || a.detail.editRange != [2]int{7, 7} {
		t.Fatalf("双击空白应进编辑、光标在末尾 edit=%v %v", a.detail.edit, a.detail.editRange)
	}

	// 先划了词再双击空白：不停在划过的地方
	dt = detailTester(t, a, n)
	r, _ = dt.Find("第一行\n第二行")
	dt.Press(r.X+2, r.Y+10)
	dt.Move(r.X+30, r.Y+10)
	dt.Release(r.X+30, r.Y+10)
	dt.Frame()
	if len(a.detail.readSel) == 0 || a.detail.edit {
		t.Fatalf("应划中几个字，还在阅读 %v edit=%v", a.detail.readSel, a.detail.edit)
	}
	double(300, 420)
	if !a.detail.edit || a.detail.editRange != [2]int{7, 7} {
		t.Fatalf("光标应在末尾 edit=%v %v", a.detail.edit, a.detail.editRange)
	}
}

// 「编辑」按钮的悬停说明写着 E。
func TestDetailEditTipShowsKey(t *testing.T) {
	a, _ := testApp(t, "一段文字")
	dt := detailTester(t, a, a.store.Notes()[0])
	r, ok := dt.Find("编辑")
	if !ok {
		t.Fatal(dt.Texts())
	}
	dt.Move(r.X+r.W/2, r.Y+r.H/2)
	for range 30 {
		dt.Advance(50_000_000)
		dt.Frame()
	}
	if s := strings.Join(dt.Texts(), "|"); !strings.Contains(s, "编辑（E）") {
		t.Fatalf("悬停说明应写上 E：%s", s)
	}
}
