package main

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/egoist/mygo/ui"
)

// 说明里夹着代码块的笔记照 Markdown 排版：标题不露 ##，卡片也不当成代码。
func TestDetailMixedCodeNote(t *testing.T) {
	const src = "## 怎么跑\n\n把下面这段存成 `main.go`，再运行 **go run .**：\n\n```go\npackage main\n\nimport \"fmt\"\n\nfunc main() {\n\tfmt.Println(\"hi\")\n}\n```\n\n看到 hi 就说明装好了。"
	a, _ := testApp(t, src)
	n := a.store.Notes()[0]
	if isCode(n) {
		t.Fatal("不该当成代码", n.CodeLang)
	}
	dt := detailTester(t, a, n)
	dt.Frame()
	if all := strings.Join(dt.Texts(), "\n"); strings.Contains(all, "## 怎么跑") || !strings.Contains(all, "怎么跑") || !strings.Contains(all, "fmt.Println") {
		t.Fatalf("应按 Markdown 排版：%v", dt.Texts())
	}
	dir := os.Getenv("TOSKR_SHOT_DIR")
	if dir == "" {
		return
	}
	for _, dark := range []bool{false, true} {
		dt := ui.NewTester(a.detailView, 560, 540)
		dt.SetDark(dark)
		settled(dt, dark)
		save(t, filepath.Join(dir, "mixed-"+map[bool]string{false: "light", true: "dark"}[dark]+".png"), dt.Image())
	}
}
