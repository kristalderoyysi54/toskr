package main

import (
	"fmt"
	"strings"
	"testing"

	"github.com/egoist/mygo/ui"

	"github.com/toskr/native/internal/store"
)

// boxAt：正文里写着 s 的那一项前面的勾选框中心。
func boxAt(t *testing.T, dt *ui.Tester, s string) (float32, float32) {
	t.Helper()
	r, ok := dt.Find(s)
	if !ok {
		t.Fatalf("找不到 %q %v", s, dt.Texts())
	}
	return r.X + 6, r.Y + 10
}

// 阅读时点勾选框：只改那一个字，滚动不动，能撤销；连着点几项算一次，以前的版本只存一份。
func TestDetailTickTask(t *testing.T) {
	var b strings.Builder
	for i := 1; i <= 60; i++ {
		fmt.Fprintf(&b, "- [ ] 第 %d 步：核对回调的签名\n", i)
	}
	b.WriteString("\n> - [x] 引用里的 [文档](https://a.b)\n>   1. [ ] 有序的也算")
	src := b.String()
	a, _ := testApp(t, src)
	n := a.store.Notes()[0]
	dt := detailTester(t, a, n)
	a.detail.scroll.Y = 600
	dt.Frame()
	dt.Frame()
	at, name := a.detail.scroll.Y, "第 32 步：核对回调的签名"
	x, y := boxAt(t, dt, name)
	dt.ClickAt(x, y)
	dt.Frame()
	dt.Frame()
	cur, _ := a.store.Note(n.ID)
	if want := strings.Replace(src, "- [ ] "+name, "- [x] "+name, 1); cur.Text != want {
		t.Fatalf("应只勾上第 32 步，实际改成 %q", firstDiff(cur.Text, src))
	}
	if a.detail.scroll.Y != at || a.detail.edit || a.hudText != "已勾选" || a.hudUndo == nil {
		t.Fatalf("滚动 %v→%v edit=%v 气泡 %q", at, a.detail.scroll.Y, a.detail.edit, a.hudText)
	}
	gen := a.hudGen
	for _, s := range []string{"第 31 步：核对回调的签名", "第 33 步：核对回调的签名"} {
		x, y = boxAt(t, dt, s)
		dt.ClickAt(x, y)
		dt.Frame()
	}
	if a.hudText != "已改 3 个勾选框" || a.hudGen != gen {
		t.Fatalf("连着点几项应还是同一条气泡 %q 代次 %d→%d", a.hudText, gen, a.hudGen)
	}
	if vs := a.store.History(n.ID, a.now()); len(vs) != 2 || vs[1].Note.Text != src {
		t.Fatalf("连着点应只存一份以前的版本，有 %d 份", len(vs))
	}
	a.undoLast()
	if cur, _ = a.store.Note(n.ID); cur.Text != src {
		t.Fatalf("撤销应回到点之前 %q", firstDiff(cur.Text, src))
	}
}

func firstDiff(a, b string) string {
	x, y := strings.Split(a, "\n"), strings.Split(b, "\n")
	for i := range min(len(x), len(y)) {
		if x[i] != y[i] {
			return x[i]
		}
	}
	return fmt.Sprintf("%d 行 / %d 行", len(x), len(y))
}

// 引用、有序列表里的也能点；已勾的点一下去掉；快速点两下不会进编辑；图文卡改的是那一块。
func TestDetailTickTaskPlaces(t *testing.T) {
	a, _ := testApp(t, "> - [x] 引用里的\n\n1. [ ] 有序的\n   - [ ] 里层的")
	n := a.store.Notes()[0]
	dt := detailTester(t, a, n)
	text := func() string { x, _ := a.store.Note(n.ID); return x.Text }
	for _, c := range [][2]string{
		{"引用里的", "> - [ ] 引用里的\n\n1. [ ] 有序的\n   - [ ] 里层的"},
		{"有序的", "> - [ ] 引用里的\n\n1. [x] 有序的\n   - [ ] 里层的"},
		{"里层的", "> - [ ] 引用里的\n\n1. [x] 有序的\n   - [x] 里层的"},
	} {
		x, y := boxAt(t, dt, c[0])
		dt.ClickAt(x, y)
		dt.Frame()
		if text() != c[1] {
			t.Fatalf("点「%s」：%q", c[0], text())
		}
	}
	x, y := boxAt(t, dt, "引用里的")
	dt.ClickAt(x, y)
	dt.ClickAt(x, y)
	for range 4 {
		dt.Frame()
	}
	if a.detail.edit || !strings.HasPrefix(text(), "> - [ ]") {
		t.Fatalf("快速点两下应是勾上再去掉，不进编辑 edit=%v %q", a.detail.edit, text())
	}

	fs := addColorImages(t, a, 1)
	bs := []store.ContentBlock{{Type: "text", Text: "- [ ] 上面"}, {Type: "image", File: fs[0]}, {Type: "text", Text: "- [ ] 下面"}}
	m, _, _ := a.store.Add(store.Note{Section: store.SectionInbox, Text: store.TextFromBlocks(bs), Blocks: bs})
	dt = detailTester(t, a, m)
	dt.Frame()
	x, y = boxAt(t, dt, "下面")
	dt.ClickAt(x, y)
	dt.Frame()
	if cur, _ := a.store.Note(m.ID); cur.Blocks[0].Text != "- [ ] 上面" || cur.Blocks[2].Text != "- [x] 下面" {
		t.Fatalf("图文卡应只改那一块 %+v", cur.Blocks)
	}
}

// 只读的合并预览里点了没反应。
func TestDetailTickReadOnly(t *testing.T) {
	a, _ := testApp(t, "- [ ] 第一张", "- [ ] 第二张")
	dt := detailTester(t, a, a.store.Notes()[0])
	v := store.Note{ID: "delivery-source-x", Text: "- [ ] 第一张\n\n- [ ] 第二张"}
	a.detail.virt = &v
	dt.Frame()
	x, y := boxAt(t, dt, "第一张")
	dt.ClickAt(x, y)
	dt.Frame()
	for _, n := range a.store.Notes() {
		if strings.Contains(n.Text, "[x]") {
			t.Fatalf("只读预览不应改卡 %q", n.Text)
		}
	}
}
