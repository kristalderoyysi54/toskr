package main

import (
	"fmt"
	"os"
	"regexp"
	"strings"
	"testing"

	"github.com/egoist/mygo/ui"

	"github.com/toskr/native/internal/store"
)

// placeDoc：80 段，标题、长段、列表、引用、代码、表格、三行一段的混着来；每一行都有自己的编号，表格只有第一格有。
func placeDoc() string {
	var out []string
	for i := range 80 {
		p := func(j int) string { return fmt.Sprintf("第%d.%d段", i, j) }
		switch i % 8 {
		case 0:
			out = append(out, "## "+p(0)+"标题")
		case 1:
			out = append(out, p(0)+strings.Repeat("回调的**超时**现在是 `5 秒`，网关是 15 秒。", 9))
		case 2:
			out = append(out, "- "+p(0)+"\n- "+p(1)+"列表里的一项\n  - "+p(2)+"下一级，后面写长一点好折行，网关的超时是十五秒，回调的超时是五秒，两边要一致\n- [ ] "+p(3)+"待办")
		case 3:
			out = append(out, "> "+p(0)+"引用")
		case 4:
			out = append(out, "```go\n// "+p(0)+"\nfunc main() {\n\tprintln(1)\n}\n```")
		case 5:
			out = append(out, "| "+p(0)+" | 值 |\n|---|---|\n| "+strings.Repeat("格子里很长的一句话，", 5)+" | 5 |\n| 乙 | 6 |")
		default:
			out = append(out, p(0)+"\n"+p(1)+"同一段里另起一行\n"+p(2)+"再一行")
		}
	}
	return strings.Join(out, "\n\n")
}

var placeRe = regexp.MustCompile(`第[\d.]+段`)

// marks：看得见的这一边，每个编号离窗口顶多远。
func marks(a *app, dt *ui.Tester) map[string]float32 {
	out := map[string]float32{}
	for _, e := range a.draftEds() {
		for _, x := range placeRe.FindAllStringIndex(e.text, -1) {
			r, _ := e.st.Rect(x[0])
			out[e.text[x[0]:x[1]]] = e.box.Y + r.Y
		}
	}
	for _, s := range dt.Texts() { // 编辑时只剩画成表的表格
		if p := placeRe.FindString(s); p != "" {
			box, _ := dt.Find(s)
			out[p] = box.Y
		}
	}
	for _, s := range a.detail.mdSegs { // 代码卡、「原文」是一整块字，Find 给的框又截在窗口里：自己排一遍
		if s.src == "" || a.detail.edit {
			continue
		}
		lay := ui.ShapeText(s.src, ui.Font{Family: fontMono, Size: a.detailFS(), LineHeight: 1.625}, s.box.W)
		for _, x := range placeRe.FindAllStringIndex(s.src, -1) {
			out[s.src[x[0]:x[1]]] = s.box.Y + lay.Caret(runeAt(s.src, x[0])).Y
		}
	}
	return out
}

func waitPlace(dt *ui.Tester) {
	for range 6 {
		dt.Advance(100e6)
		dt.Frame()
	}
}

// scrollTo：滚到编号 p 离标题栏下沿 off 那么远（负数 = 这一段的开头已经滚上去了），返回它在窗口里的高度。
func scrollTo(a *app, dt *ui.Tester, p string, off float32) float32 {
	d := a.detail
	d.scroll.Y = max(0, min(d.scroll.Y+marks(a, dt)[p]-(d.bodyView.Y+d.bodyInset[0]+off), d.scroll.MaxY))
	waitPlace(dt)
	return marks(a, dt)[p]
}

// placeAt：滚到哪（scrollTo 的两个参数），这时它就是最上面那一段；两边相差多少以内算没动：
// 被标题栏盖住一截的，两边折行不同，只能对个大概。
type placeAt struct {
	label string
	off   float32
	near  float32
}

// keeps：从 p 那里进出编辑三次，它都在原来的高度；光标在看得见的地方，打字不会滚走；改完退出，改的那一行不动。
func keeps(t *testing.T, a *app, dt *ui.Tester, name string, p placeAt) {
	t.Helper()
	name += " " + p.label
	y0 := scrollTo(a, dt, p.label, p.off)
	for round := range 3 {
		dt.Key(0, ui.KeyE)
		waitPlace(dt)
		if !a.detail.edit || a.detail.hold.on {
			t.Fatalf("%s：没换到编辑框", name)
		}
		if y := marks(a, dt)[p.label]; abs32(y-y0) > p.near {
			t.Errorf("%s 第 %d 次进编辑：在 %.1f，原来在 %.1f", name, round+1, y, y0)
		}
		was, e, bottom := a.detail.scroll.Y, a.caretEd(), 540-a.detail.bodyInset[1]
		r, _ := e.st.Rect(e.st.Cursor())
		if y := e.box.Y + r.Y; y < 40 || y+r.H > bottom {
			t.Errorf("%s：光标不在看得见的地方 y=%.0f", name, y)
		}
		label, near := p.label, p.near
		if round == 2 {
			dt.Type("字")
			waitPlace(dt)
			if abs32(a.detail.scroll.Y-was) > 12 { // 光标离边上不到 12 的，滚到留出 12
				t.Errorf("%s：打字后滚走了 %.0f → %.0f", name, was, a.detail.scroll.Y)
			}
			label, near = placeRe.FindString(e.st.Buffer.Line(e.st.Buffer.Pos(e.st.Cursor()).Line)), 24 // 光标可能在折下来的一行
			y0 = marks(a, dt)[label]
		}
		dt.Key(ui.Cmd, ui.KeyEnter)
		waitPlace(dt)
		if a.detail.edit || a.detail.hold.on {
			t.Fatalf("%s：没换回阅读页", name)
		}
		if y := marks(a, dt)[label]; label != "" && abs32(y-y0) > near {
			t.Errorf("%s 第 %d 次退出编辑：%s 在 %.1f，原来在 %.1f", name, round+1, label, y, y0)
		}
	}
}

// 读到哪，编辑就停在哪：最上面是标题、长段、列表、引用、代码、表格都一样，「排版」和「原文」都一样，滚到底也一样。
func TestEditKeepsPlace(t *testing.T) {
	for _, raw := range []bool{false, true} {
		a, _ := testApp(t, placeDoc())
		dt := detailTester(t, a, a.store.Notes()[0])
		a.detail.raw = raw
		dt.Frame()
		for _, p := range []placeAt{
			{"第8.0段", 6, 1.5}, {"第17.0段", 0, 1.5}, {"第17.0段", -40, 24}, {"第26.1段", 3, 1.5}, {"第35.0段", 14, 1.5}, {"第44.0段", 14, 1.5},
			{"第45.0段", 12, 1.5}, {"第54.0段", 14, 1.5}, {"第55.0段", -30, 24}, {"第74.3段", 2, 1.5},
		} {
			keeps(t, a, dt, fmt.Sprintf("原文=%v", raw), p)
		}
	}
}

// 代码卡、图文卡也一样；图文卡的「原文」、最上面是一张图时也一样。
func TestEditKeepsPlaceOtherCards(t *testing.T) {
	a, _ := testApp(t)
	var code []string
	for i := range 300 {
		code = append(code, fmt.Sprintf("x%d := call(%d) // 第%d.0段", i, i, i))
	}
	n, _, _ := a.store.Add(store.Note{Section: store.SectionInbox, Kind: "code", CodeLang: "go", Text: strings.Join(code, "\n")})
	dt := detailTester(t, a, n)
	dt.Frame()
	for _, p := range []placeAt{{"第90.0段", 4, 1.5}, {"第216.0段", -9, 1.5}} {
		keeps(t, a, dt, "代码卡", p)
	}

	for _, raw := range []bool{false, true} {
		a, _ := testApp(t)
		fs, doc := addColorImages(t, a, 1), placeDoc()
		half := strings.Index(doc, "## 第40.0段")
		bs := []store.ContentBlock{{Type: "text", Text: strings.TrimSpace(doc[:half])}, {Type: "image", File: fs[0]}, {Type: "text", Text: doc[half:]}}
		n, _, _ := a.store.Add(store.Note{Section: store.SectionInbox, Text: store.TextFromBlocks(bs), Blocks: bs})
		dt := detailTester(t, a, n)
		a.detail.raw = raw
		dt.Frame()
		for _, p := range []placeAt{{"第18.1段", 3, 1.5}, {"第40.0段", 14, 1.5}, {"第66.2段", 8, 1.5}, {"第74.3段", 2, 1.5}} {
			keeps(t, a, dt, fmt.Sprintf("图文卡 原文=%v", raw), p)
		}
	}
}

// 双击一个词进编辑：选中的就是它，还在指针底下。
func TestEditKeepsPlaceOnDoubleClick(t *testing.T) {
	a, _ := testApp(t, placeDoc())
	dt := detailTester(t, a, a.store.Notes()[0])
	dt.Frame()
	scrollTo(a, dt, "第15.0段", 6)
	var r ui.Rect
	for _, s := range dt.Texts() {
		if strings.HasPrefix(s, "第17.0段") {
			r, _ = dt.Find(s)
		}
	}
	x, y := r.X+100, r.Y+10
	dt.ClickAt(x, y)
	dt.ClickAt(x, y)
	waitPlace(dt)
	_, _, sel := a.detailSelection("")
	if !a.detail.edit || sel == "" || !strings.Contains("回调的超时", sel) {
		t.Fatalf("双击应进编辑并选中那个词：%v %q", a.detail.edit, sel)
	}
	e := a.detail.ed
	c, _ := e.st.Rect(e.st.Cursor())
	if at := e.box.Y + c.Y; y < at-2 || y > at+c.H+2 {
		t.Fatalf("选中的词不在指针底下：指针 %.0f，词在 %.0f", y, at)
	}
}

// 光标是进编辑时自动放在中间的：没动过就从面板点卡片加进来，仍接在末尾；自己点过、打过字，才放到光标处。
func TestInsertAfterKeepingPlace(t *testing.T) {
	for _, moved := range []bool{false, true} {
		doc := placeDoc()
		a, _ := testApp(t, doc)
		n := a.store.Notes()[0]
		dt := detailTester(t, a, n)
		dt.Frame()
		a.detail.scroll.Y = 1500
		waitPlace(dt)
		dt.Key(0, ui.KeyE)
		waitPlace(dt)
		if at := a.detail.editRange[1]; at == len([]rune(doc)) {
			t.Fatal("光标应在最上面那一段，不在末尾")
		}
		want := doc + "\n\n新加的"
		if moved {
			dt.Type("字")
			dt.Frame()
			r := []rune(a.detail.text)
			at := a.detail.editRange[1]
			want = string(r[:at]) + "新加的" + string(r[at:])
		}
		a.insertWithUndo(n.ID, "新加的", nil, false)
		waitPlace(dt)
		if a.detail.text != want {
			t.Fatalf("动过光标=%v：加进来的位置不对：…%q", moved, a.detail.text[max(0, len(a.detail.text)-60):])
		}
	}
}

// 在顶上进编辑：不滚，标题框看得见。一屏放不下的，光标在第一行，打字不会跳到最后；放得下的，光标在末尾，接着写。
func TestEditFromTop(t *testing.T) {
	for _, x := range []struct {
		doc string
		at  int
	}{{placeDoc(), len([]rune("## 第0.0段标题"))}, {strings.Repeat("一行日志\n", 200), 4}, {"短的一段\n\n第二段", 9}} {
		a, _ := testApp(t, x.doc)
		dt := detailTester(t, a, a.store.Notes()[0])
		waitPlace(dt)
		dt.Key(0, ui.KeyE)
		waitPlace(dt)
		if a.detail.scroll.Y != 0 || !dt.HasText("笔记标题") || a.detail.editRange[1] != x.at {
			t.Errorf("%.12q：scroll=%v 光标=%v，应为 %d", x.doc, a.detail.scroll.Y, a.detail.editRange, x.at)
		}
		dt.Type("字")
		waitPlace(dt)
		if a.detail.scroll.Y != 0 {
			t.Errorf("%.12q：打字后滚到了 %v", x.doc, a.detail.scroll.Y)
		}
	}
}

// 出图：读到中间，进编辑前后各一张，最上面那一段应在同一高度。
func TestShotKeepsPlace(t *testing.T) {
	if os.Getenv("TOSKR_SHOT_DIR") == "" {
		t.Skip("未设 TOSKR_SHOT_DIR")
	}
	for _, x := range []struct {
		name string
		at   placeAt
	}{{"list", placeAt{label: "第34.0段", off: 14}}, {"table", placeAt{label: "第45.0段", off: 16}}} {
		a, _ := testApp(t, placeDoc())
		dt := detailTester(t, a, a.store.Notes()[0])
		dt.Frame()
		scrollTo(a, dt, x.at.label, x.at.off)
		editShot(t, dt, "place-"+x.name+"-1read")
		dt.Key(0, ui.KeyE)
		waitPlace(dt)
		editShot(t, dt, "place-"+x.name+"-2edit")
	}
}
