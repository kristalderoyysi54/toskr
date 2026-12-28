package main

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"

	"github.com/toskr/native/internal/codehl"
)

const codeDoc = "先停掉写入，再跑降级脚本：\n\n```bash\nexport TEAM=toskr\ngit revert --no-edit HEAD\n./migrate.sh down --to 0231 && ./deploy.sh --env prod --wait 120 --notify ops --after rollback-needle\n```\n\n十分钟内没有报错再恢复写入。\n\n```\n随便记两行\n第二行\n```\n"

func codeDetail(t *testing.T, src string) (*app, *ui.Tester, *recSys) {
	t.Helper()
	a, _ := testApp(t, src)
	sys := &recSys{}
	a.sys = sys
	dt := detailTester(t, a, a.store.Notes()[0])
	settled(dt, false)
	return a, dt, sys
}

// 代码块：写出语言名，长行不折，「复制」只拿走这段代码；按钮自己变勾，不弹气泡，两秒后变回来。
func TestDetailCodeBlockCopy(t *testing.T) {
	a, dt, sys := codeDetail(t, codeDoc)
	if !dt.HasText("bash") || !dt.HasText("代码") {
		t.Fatalf("左上写语言名，没写的写「代码」：%v", dt.Texts())
	}
	var code ui.Rect
	for _, s := range dt.Texts() {
		if strings.Contains(s, "export TEAM") {
			code, _ = dt.Find(s)
		}
	}
	if lh := float32(a.detailFS()) * 12 / 13 * 1.5; code.H < 3*lh-1 || code.H > 3*lh+1 {
		t.Fatalf("三行代码就占三行高，长行不折：%v（行高 %v）", code, lh)
	}
	dt.Move(code.X+30, code.Y+8)
	settled(dt, false)
	a.hudText = ""
	r, ok := dt.Find("复制代码")
	if !ok {
		t.Fatal("指针停在代码块上应有「复制代码」")
	}
	dt.Move(r.X+4, r.Y+4)
	dt.Press(r.X+4, r.Y+4)
	dt.Release(r.X+4, r.Y+4)
	dt.Frame()
	want := "export TEAM=toskr\ngit revert --no-edit HEAD\n./migrate.sh down --to 0231 && ./deploy.sh --env prod --wait 120 --notify ops --after rollback-needle"
	if w := sys.sent(); len(w) != 1 || w[0] != want {
		t.Fatalf("只复制这段代码：%q", w)
	}
	if !dt.HasText("已复制") || a.hudText != "" {
		t.Fatalf("按钮变成「已复制」、不弹气泡：%v 气泡 %q", dt.Texts(), a.hudText)
	}
	if dir := os.Getenv("TOSKR_SHOT_DIR"); dir != "" {
		dt.Advance(200 * time.Millisecond)
		save(t, filepath.Join(dir, "code-copied-mid.png"), dt.Image())
		dt.Advance(300 * time.Millisecond)
		save(t, filepath.Join(dir, "code-copied.png"), dt.Image())
	}
	dt.Advance(copiedFor)
	dt.Frame()
	if dt.HasText("已复制") {
		t.Fatal("两秒后变回来")
	}
	if dir := os.Getenv("TOSKR_SHOT_DIR"); dir != "" {
		for _, dark := range []bool{false, true} {
			settled(dt, dark)
			save(t, filepath.Join(dir, map[bool]string{false: "code-light.png", true: "code-dark.png"}[dark]), dt.Image())
		}
	}
}

// 着色和横滚不动「划词 → 原文」：从正文一路划到代码里，取出来的是原文；语言名不掺进来。
func TestDetailCodeBlockSelection(t *testing.T) {
	a, dt, _ := codeDetail(t, codeDoc)
	n := a.store.Notes()[0]
	from, _ := dt.Find("先停掉写入，再跑降级脚本：")
	var code ui.Rect
	for _, s := range dt.Texts() {
		if strings.Contains(s, "export TEAM") {
			code, _ = dt.Find(s)
		}
	}
	dt.Press(from.X+1, from.Y+from.H/2)
	dt.Move(code.X+400, code.Y+8) // 第一行代码的行尾
	dt.Frame()
	dt.Release(code.X+400, code.Y+8)
	dt.Frame()
	dt.Frame()
	if _, _, s := a.detailSelection(n.Text); s != "先停掉写入，再跑降级脚本：\n\n```bash\nexport TEAM=toskr" {
		t.Fatalf("选区换回原文 %q（%+v）", s, a.detail.readSel)
	}
}

// ⌘F 跳到长行右边的命中：代码块横着滚过去，竖着落在它那一行。
func TestDetailCodeBlockFind(t *testing.T) {
	a, dt, _ := codeDetail(t, codeDoc)
	a.openDetailFind()
	a.detail.findQuery = "rollback-needle"
	settled(dt, false)
	var st ui.ScrollState
	for _, s := range a.detail.codeX {
		if s.X > st.X {
			st = *s
		}
	}
	if a.detail.findTotal != 1 || st.X < 100 || st.X > st.MaxX {
		t.Fatalf("应横着滚到命中处：命中 %d 滚动 %v / %v", a.detail.findTotal, st.X, st.MaxX)
	}
}

func TestFenceLang(t *testing.T) {
	for s, want := range map[string]string{"```": "", "```go": "go", "  ``` TypeScript title=\"a.ts\"": "TypeScript", "```js{1,3}": "js", "````md": "md"} {
		if got := fenceLang(s); got != want {
			t.Errorf("%q 得 %q，应为 %q", s, got, want)
		}
	}
	for name, want := range map[string]string{"sh": "bash", "TypeScript": "typescript", "C++": "c", "html": "xml", "xml": "xml", "text": "", "diff": "", "": ""} {
		if got := codehl.Named(name); got != want {
			t.Errorf("语言 %q 得 %q，应为 %q", name, got, want)
		}
	}
}
