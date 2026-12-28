package main

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/egoist/mygo/ui"
)

func TestParseInline(t *testing.T) {
	for _, c := range [][2]string{
		{"推荐用**方案 B**，见[官方文档](https://example.com/docs)。", "推荐用<b>方案 B</>，见<a https://example.com/docs>官方文档</>。"},
		{"*斜* ***都有*** ~~删~~ `a*b*c`", "<i>斜</> <bi>都有</> <s>删</> <c>a*b*c</>"},
		{"snake_case_name 和 2*3*4 与 *.go *.ts", "snake_case_name 和 2*3*4 与 *.go *.ts"},
		{"**没有结尾 和 `也没有", "**没有结尾 和 `也没有"},
		{`\*不是斜体\*`, "*不是斜体*"},
		{"**外 *里* 外**", "<b>外 </><bi>里</><b> 外</>"},
		{"看 https://go.dev/doc。再说", "看 <a https://go.dev/doc>https://go.dev/doc</>。再说"},
		{"[待办] 与 a[0](x", "[待办] 与 a[0](x"},
		{"![示意图](a.png)", "<a a.png>示意图</>"},
	} {
		in := parseInline(mdJoin(mdLines(c[0], 0)))
		var b strings.Builder
		for i := range in.r {
			if i == 0 || in.style[i] != in.style[i-1] {
				if i > 0 && in.style[i-1] != (mdStyle{}) {
					b.WriteString("</>")
				}
				if s := in.style[i]; s != (mdStyle{}) {
					tag := ""
					for _, f := range []struct {
						on bool
						n  string
					}{{s.bold, "b"}, {s.italic, "i"}, {s.strike, "s"}, {s.code, "c"}, {s.link != "", "a " + s.link}} {
						if f.on {
							tag += f.n
						}
					}
					b.WriteString("<" + tag + ">")
				}
			}
			b.WriteRune(in.r[i])
			if src := []rune(c[0]); src[in.at[i]] != in.r[i] {
				t.Fatalf("%q 第 %d 个字对不上原文", c[0], i)
			}
		}
		if n := len(in.r); n > 0 && in.style[n-1] != (mdStyle{}) {
			b.WriteString("</>")
		}
		if b.String() != c[1] {
			t.Errorf("%q\n 得 %s\n 应 %s", c[0], b.String(), c[1])
		}
	}
}

const mdDoc = `## 方案对比

推荐用**方案 B**，见[官方文档](https://example.com/docs)，命令是 ` + "`go test`" + `。

> 注意：先备份
> 再升级

- 第一项
  - 里层一
  - 里层**二**
- 第二项
- [ ] 写测试
- [x] 写代码

1. 甲
2. 乙

---

| 名称 | 价格 | 说明 |
| :--- | ---: | :---: |
| 会员 | ¥68 | 每月 |
| 云盘 | ¥21 | 见 [官网](https://pan.example.com) |

` + "```\nGET /v1\n```\n"

func TestDetailMarkdown(t *testing.T) {
	a, _ := testApp(t, mdDoc)
	n := a.store.Notes()[0]
	dt := detailTester(t, a, n)
	dt.Frame()
	for _, s := range []string{"**", "](", "> ", "| ", "---", "[ ]", "[x]"} {
		for _, x := range dt.Texts() {
			if strings.Contains(x, s) {
				t.Errorf("还看得到符号 %q：%q", s, x)
			}
		}
	}
	if dir := os.Getenv("TOSKR_SHOT_DIR"); dir != "" {
		for _, dark := range []bool{false, true} {
			dt.SetDark(dark)
			dt.Frame()
			save(t, filepath.Join(dir, fmt.Sprintf("detail-md-%v.png", dark)), dt.Image())
		}
		dt.SetDark(false)
	}
	var opened string
	old := openLink
	openLink = func(u string) { opened = u }
	t.Cleanup(func() { openLink = old })
	if err := dt.Click("官方文档"); err != nil {
		t.Fatal(err)
	}
	dt.Frame()
	if opened != "https://example.com/docs" {
		t.Fatalf("链接没打开 %q", opened)
	}
	if len(a.detail.heads) > 1 || a.detail.id != n.ID {
		t.Fatal("点链接不该影响窗口")
	}

	// ⌘A 全选阅读区：换回原文是从头到尾
	a.detail.readSel = nil
	r, ok := dt.Find("里层一")
	if !ok {
		t.Fatal(dt.Texts())
	}
	dt.Press(r.X+1, r.Y+r.H/2)
	b, _ := dt.Find("里层二")
	dt.Move(b.X+b.W-1, b.Y+b.H/2)
	dt.Frame()
	dt.Release(b.X+b.W-1, b.Y+b.H/2)
	dt.Frame()
	dt.Frame()
	if _, _, s := a.detailSelection(n.Text); s != "里层一\n  - 里层**二**" {
		t.Fatalf("选区换回原文 %q（%+v）", s, a.detail.readSel)
	}
}

// 粗体里只选两个字：原文就是那两个字；跨过一头的带上成对的符号。
func TestMapMDSelection(t *testing.T) {
	src := "推荐用**方案 B**，见[文档](https://a.b)。"
	in := parseInline(mdJoin(mdLines(src, 0)))
	seg := map[uint64]mdSeg{1: {at: in.at, wraps: in.wraps}}
	shown := string(in.r) // 推荐用方案 B，见文档。
	for _, c := range []struct {
		from, to int
		want     string
	}{
		{3, 5, "方案"}, {3, 7, "方案 B"}, {1, 7, "荐用**方案 B**"}, {3, 8, "**方案 B**，"}, {0, len([]rune(shown)), src}, {8, 11, "见[文档](https://a.b)"}, {9, 11, "文档"},
	} {
		got := mapMDSelection(src, []ui.SelectedText{{ID: 1, Text: shown, Start: c.from, End: c.to}}, seg)
		if s := string([]rune(src)[got[0]:got[1]]); s != c.want {
			t.Errorf("%d–%d → %q，应是 %q", c.from, c.to, s, c.want)
		}
	}
}

// 代码卡和「原文」跟随字号。
func TestDetailCodeFollowsFontSize(t *testing.T) {
	a, _ := testApp(t, "func main() {\n\tfmt.Println(1)\n}\n")
	n := a.store.Notes()[0]
	if !isCode(n) {
		t.Skip("没识别成代码")
	}
	h := func(size int) float32 {
		st := a.store.Settings()
		st.DetailFontSize = size
		_ = a.store.SetSettings(st)
		dt := detailTester(t, a, n)
		dt.Frame()
		dt.Frame()
		return a.detail.readH
	}
	if x, y := h(12), h(18); y < x*1.3 {
		t.Fatalf("字号 12 → 18，代码高度 %v → %v", x, y)
	}
}
