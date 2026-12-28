package main

import (
	"slices"
	"testing"
	"time"

	"github.com/toskr/native/internal/store"
)

const (
	webHTML = `<meta charset='utf-8'><h3>重试策略</h3><p>先把 <strong>超时</strong> 和 <code>retry</code> 对齐，见 <a href="https://example.com/doc">接口文档</a>。</p><ol><li>改回调</li><li>补用例<ul><li>超时</li><li>重复通知</li></ul></li></ol><div class="highlight highlight-source-go"><pre>func Retry(n int) error {
	return nil
}</pre></div><table><thead><tr><th>状态</th><th>处理</th></tr></thead><tbody><tr><td>超时</td><td>重试 3 次</td></tr><tr><td>重复</td><td>忽略</td></tr></tbody></table>`
	webPlain = "重试策略\n先把 超时 和 retry 对齐，见 接口文档。\n\n改回调\n补用例\n超时\n重复通知\nfunc Retry(n int) error {\n\treturn nil\n}\n状态\t处理\n超时\t重试 3 次\n重复\t忽略"
	webMD    = "### 重试策略\n\n先把 **超时** 和 `retry` 对齐，见 [接口文档](https://example.com/doc)。\n\n1. 改回调\n2. 补用例\n   - 超时\n   - 重复通知\n\n```go\nfunc Retry(n int) error {\n\treturn nil\n}\n```\n\n| 状态 | 处理 |\n| --- | --- |\n| 超时 | 重试 3 次 |\n| 重复 | 忽略 |"
)

// 收进来时存了网页格式的卡：「处理」第一项照它还原，能撤销；改过正文就没有了。
func TestWebFormatMenu(t *testing.T) {
	a, _ := testApp(t, "普通一段话")
	plain := a.store.Notes()[0]
	n := addNote(t, a, store.Note{Text: webPlain, HTML: webHTML})
	dt := detailTester(t, a, n)
	ts := openOps(t, dt)
	at, ai := slices.Index(ts, "还原网页格式"), slices.IndexFunc(ts, func(s string) bool { return s == "润色" || s == "清理" })
	if at < 0 || ai < at {
		t.Fatalf("应排在第一个 %v", ts)
	}
	mustClick(t, dt, "还原网页格式")
	dt.Frame()
	if got, _ := a.store.Note(n.ID); got.Text != webMD {
		t.Fatalf("%q", got.Text)
	}
	dt.Advance(time.Second)
	dt.Frame()
	if ts := openOps(t, dt); slices.Contains(ts, "还原网页格式") {
		t.Fatalf("还原过就不用再给 %v", ts)
	}
	a.undoLast()
	got, _ := a.store.Note(n.ID)
	if got.Text != webPlain || got.HTML != webHTML {
		t.Fatalf("撤销应回到原样，还能再还原 %q", got.Text)
	}
	if a.webBlocks(got) == nil {
		t.Fatal("撤销后还能再还原")
	}
	_ = a.store.Update(n.ID, webPlain+"\n改过")
	if got, _ := a.store.Note(n.ID); a.webBlocks(got) != nil {
		t.Fatal("改过正文，网页格式对不上了")
	}
	if ts := openOps(t, detailTester(t, a, plain)); slices.Contains(ts, "还原网页格式") {
		t.Fatalf("没有网页格式 %v", ts)
	}
}

// 收进来时把化名换回了真名：还原时照样换，不能把化名带回来。
func TestWebFormatRestoresAliases(t *testing.T) {
	a, _ := testApp(t, "占位")
	if msg := a.addAliasEntity("人名", "张三丰"); msg != "" {
		t.Fatal(msg)
	}
	alias := a.store.Settings().AliasEntities[0].Placeholder
	n := addNote(t, a, store.Note{Text: "负责人\n张三丰\n电话待补", HTML: "<h2>负责人</h2><p><b>" + alias + "</b></p><p>电话待补</p>"})
	if bs := a.webBlocks(n); len(bs) != 1 || bs[0].Text != "## 负责人\n\n**张三丰**\n\n电话待补" {
		t.Fatalf("%+v", bs)
	}
}

// 图文卡：图留在原来的位置，前后的文字各自还原；有图没存下来就不给这一项。
func TestWebFormatKeepsImages(t *testing.T) {
	a, _ := testApp(t, "占位")
	img := store.ContentBlock{Type: "image", File: addColorImages(t, a, 1)[0], Width: 40, Height: 30, Alt: "设置页"}
	const src = `<h2>步骤</h2><p>先看图</p><img src="https://example.com/a.png"><ul><li>点设置</li><li>选<b>通用</b></li></ul>`
	card := addNote(t, a, store.Note{Text: "步骤\n先看图\n点设置\n选通用", HTML: src, Blocks: []store.ContentBlock{
		{Type: "text", Text: "步骤\n先看图"}, img, {Type: "text", Text: "点设置\n选通用"}}})
	dt := detailTester(t, a, card)
	openOps(t, dt)
	mustClick(t, dt, "还原网页格式")
	dt.Frame()
	got, _ := a.store.Note(card.ID)
	want := []store.ContentBlock{{Type: "text", Text: "## 步骤\n\n先看图"}, img, {Type: "text", Text: "- 点设置\n- 选**通用**"}}
	if !slices.Equal(got.Blocks, want) {
		t.Fatalf("%+v", got.Blocks)
	}
	a.undoLast()
	if got, _ := a.store.Note(card.ID); !slices.Equal(got.Blocks, card.Blocks) || got.HTML != src {
		t.Fatalf("%+v", got.Blocks)
	}
	card.HTML += `<img src="https://example.com/b.png">`
	if bs := a.webBlocks(card); bs != nil {
		t.Fatalf("图对不上还给 %+v", bs)
	}
}
