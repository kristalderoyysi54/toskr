package core

import (
	"regexp"
	"slices"
	"strings"
	"testing"
)

var htmlTags = regexp.MustCompile(`<[^>]*>`)

// webMD：转成的 Markdown，不值得转时是空的。纯文字只用来核对字数，去掉标签就够了。
func webMD(src string) string {
	bs := WebMarkdown(src, htmlTags.ReplaceAllString(src, " "), "https://site.example/doc/page", false)
	if len(bs) == 0 {
		return ""
	}
	return bs[0].Text
}

func katex(mathml, drawn string) string {
	return `<span class="katex"><span class="katex-mathml"><math xmlns="http://www.w3.org/1998/Math/MathML"><semantics>` + mathml + `</semantics></math></span><span class="katex-html" aria-hidden="true">` + drawn + `</span></span>`
}

// 片段照 Chrome 复制时给出的写法（只删掉用不到的样式）。
func TestWebMarkdown(t *testing.T) {
	const pre = `<p style="margin: 0px;">说明</p>`
	for _, c := range []struct{ name, src, want string }{
		{"一段回答", `<meta charset='utf-8'><h3>重试策略</h3><p>先把 <strong>超时</strong> 和 <code>retry</code> 对齐，见 <a href="https://example.com/doc">接口文档</a>。</p><ol><li><p>改回调</p></li><li><p>补用例</p><ul><li>超时</li><li>重复通知</li></ul></li></ol><pre><code class="language-go">func Retry(n int) error {
	return nil
}
</code></pre><table><thead><tr><th>状态</th><th>处理</th></tr></thead><tbody><tr><td>超时</td><td style="text-align: right;">重试 a|b</td></tr><tr><td>重复</td><td>忽略</td></tr></tbody></table><blockquote><p>注意幂等</p><p>再看一眼</p></blockquote><hr><p>完</p>`,
			"### 重试策略\n\n先把 **超时** 和 `retry` 对齐，见 [接口文档](https://example.com/doc)。\n\n1. 改回调\n2. 补用例\n   - 超时\n   - 重复通知\n\n```go\nfunc Retry(n int) error {\n\treturn nil\n}\n```\n\n| 状态 | 处理 |\n| --- | ---: |\n| 超时 | 重试 a\\|b |\n| 重复 | 忽略 |\n\n> 注意幂等\n>\n> 再看一眼\n\n---\n\n完"},
		// 代码块：语言名和按钮不算正文
		{"GitHub", pre + `<div class="highlight highlight-source-go notranslate" style="display: flex;"><pre style="font-family: ui-monospace, SFMono-Regular;"><span class="pl-k">import</span> <span class="pl-s">"fmt"</span></pre><div class="zeroclipboard-container" style="display: block;"><clipboard-copy aria-label="Copy code to clipboard"><svg></svg></clipboard-copy></div></div>`,
			"说明\n\n```go\nimport \"fmt\"\n```"},
		{"VitePress", pre + `<div class="language-md" dir="ltr"><button title="Copy code" class="copy"></button><span class="lang">md</span><pre class="shiki" style="font-family: ui-monospace, Menlo;"><code style="display: block;"><span class="line"><span># 标题</span></span>
<span class="line"><span>正文</span></span></code></pre></div>`,
			"说明\n\n```md\n# 标题\n正文\n```"},
		{"MDN", pre + `<div class="code-example"><div class="example-header" style="display: flex;"><span class="language-name">js</span><mdn-copy-button><button><span>Copy</span></button></mdn-copy-button></div><pre class="brush: js notranslate" style="white-space: pre-wrap;"><code><span class="token">map</span>(callbackFn)
</code></pre></div>`,
			"说明\n\n```js\nmap(callbackFn)\n```"},
		{"掘金", pre + `<pre style="font-family: Menlo;"><code class="hljs language-go" lang="go" style="display: block;"><span class="hljs-keyword" style="font-weight: 700;">func</span> callers() {}</code></pre>`,
			"说明\n\n```go\nfunc callers() {}\n```"},
		{"公众号", pre + `<pre style="white-space: pre-wrap;"><code data-line="88" style="display: inline;"><p><span style="font-style: italic;">// 接口</span><br><span style="font-weight: bold;">type</span> Component <span>interface</span> {<br>	Mount()<br>}</p></code></pre>`,
			"说明\n\n```\n// 接口\ntype Component interface {\n\tMount()\n}\n```"},
		{"公众号一行一个 code", pre + `<section class="code-snippet__fix"><ul class="code-snippet__line-index"><li></li><li></li></ul><pre data-lang="go"><code><span>x := 1</span></code><code><span>y := 2</span></code></pre></section>`,
			"说明\n\n```go\nx := 1\ny := 2\n```"},
		{"ChatGPT", pre + `<pre class="overflow-visible!"><div class="contain-inline-size"><div class="flex items-center">python</div><div class="sticky"><button>复制代码</button></div><div class="overflow-y-auto"><code class="whitespace-pre! language-python"><span>print</span>(1)
</code></div></div></pre>`,
			"说明\n\n```python\nprint(1)\n```"},
		{"DeepSeek", pre + `<div class="md-code-block"><div class="md-code-block-banner"><span>go</span><div role="button">复制</div><div><span>下载</span></div></div><pre style="font: 13px Menlo, monospace;"><span>a</span> := 1
b := 2</pre></div>`,
			"说明\n\n```go\na := 1\nb := 2\n```"},
		{"行号单独一列", pre + `<table class="highlighttable"><tbody><tr><td class="linenos"><pre>1
2</pre></td><td class="code"><pre>a = 1
b = 2</pre></td></tr></tbody></table>`,
			"说明\n\n```\na = 1\nb = 2\n```"},
		{"代码旁边的话要留着", `<div>安装：<pre><code>npm i</code></pre>然后重启</div>`, "安装：\n\n```\nnpm i\n```\n\n然后重启"},
		{"代码里有围栏", pre + "<pre><code>```go\nx\n```</code></pre>", "说明\n\n````\n```go\nx\n```\n````"},
		// 公式：浏览器复制时不带源码，按 MathML 写回去，不把画出来的那份再写一遍
		{"KaTeX", `<p>复杂度 ` + katex(`<mrow><mi>O</mi><mo stretchy="false">(</mo><msup><mi>n</mi><mn>2</mn></msup><mi>log</mi><mo>⁡</mo><mi>n</mi><mo stretchy="false">)</mo></mrow>`, "O(n2logn)") + `。</p><span class="katex-display" style="display: block;">` + katex(`<mrow><mi>x</mi><mo>=</mo><mfrac><mrow><mo>−</mo><mi>b</mi></mrow><mrow><mn>2</mn><mi>a</mi></mrow></mfrac></mrow>`, "x=2a−b") + `</span>`,
			"复杂度 $O(n^2\\log n)$。\n\n$$x=\\frac{−b}{2a}$$"},
		{"Gemini 公式", `<p>率 <span class="math-inline" data-math="EY">` + katex(`<mi>E</mi>`, "EY") + `</span>。</p><div class="math-block" data-math="\frac{a}{b}">` + katex(`<mi>x</mi>`, "x") + `</div>`,
			"率 $EY$。\n\n$$\\frac{a}{b}$$"},
		{"维基公式", `<p>要<math class="mwe-math-element" xmlns="http://www.w3.org/1998/Math/MathML"><mrow><mstyle><munderover><mo>∑</mo><mrow><mi>i</mi><mo>=</mo><mn>1</mn></mrow><mi>n</mi></munderover><msub><mi>a</mi><mi>i</mi></msub></mstyle></mrow></math>次。</p>`,
			"要$∑_{i=1}^na_i$次。"},
		// 列表
		{"飞书标题编号和待办", `<ol><li><h3>一、背景</h3></li><li><div>第一步</div></li></ol><ul><li data-list="done"><div>写完了</div></li><li data-list="undone"><div>没写</div></li></ul>`,
			"### 一、背景\n\n2. 第一步\n\n- [x] 写完了\n- [ ] 没写"},
		{"一项一个列表", `<ol start="1"><li>甲</li></ol><ol start="2"><li>乙</li></ol><ol start="3"><li>丙</li></ol>`, "1. 甲\n2. 乙\n3. 丙"},
		{"GitHub 待办", `<ul><li class="task-list-item"><input type="checkbox" disabled checked> 做完的</li><li class="task-list-item"><input type="checkbox" disabled> 没做的<ul><li>细节</li></ul></li></ul>`,
			"- [x] 做完的\n- [ ] 没做的\n  - 细节"},
		{"列表套在列表里", `<ul><li><p><span>甲</span></p></li><ul><li><p>乙</p></li></ul><li><p>丙</p></li></ul>`, "- 甲\n  - 乙\n- 丙"},
		{"项里有代码和几段", `<ol><li>先装<pre><code>npm i</code></pre>装完重启</li><li><p>再跑</p><p>看日志</p></li></ol>`,
			"1. 先装\n\n```\nnpm i\n```\n\n装完重启\n\n2. 再跑\n   看日志"},
		// 行内
		{"Google Docs", `<b style="font-weight:normal;" id="docs-internal-guid-1"><p dir="ltr"><span style="font-weight:700">先</span><span style="font-weight:400"> 后</span></p></b>`, "**先** 后"},
		{"记号贴着字", `<p>这是<b> 重点 </b>内容，<s>旧的</s><i>斜</i></p>`, "这是 **重点** 内容，~~旧的~~*斜*"},
		{"粗体里有链接", `<p><b>先看<a href="/a">文档</a>再改</b>，<a href="https://x.y/">x.y</a></p>`, "**先看[文档](https://site.example/a)再改**，x.y"},
		{"链接里有粗体", `<p>见<a href="https://x.y/a(1)" style="font-weight: 600;">说明<b>书</b>页</a></p>`, "见[说明**书**页](<https://x.y/a(1)>)"},
		{"换行不跨记号", `<p><b>一<br>二</b>三</p>`, "**一**\n**二**三"},
		{"平方和脚注", `<p>10<sup>-3</sup> m<sup>2</sup>，见正文<sup>1</sup> word<sup>2</sup> 1<sup>st</sup> <b>x</b></p>`, "10^-3 m^2，见正文1 word2 1st **x**"},
		{"页内链接和锚点", `<h2><a href="#install">安装</a><a class="header-anchor" href="#install">​#</a></h2><p>见<a href="https://site.example/doc/page#a">上文</a><a href="javascript:void(0)">按钮</a></p>`, "## 安装\n\n见上文按钮"},
		{"Notion 行内代码", `<div>类 <div style="display: inline;"><span style="font-family: SFMono-Regular, Menlo, monospace;">Throwable</span></div> 要继承</div>`, "类 `Throwable` 要继承"},
		{"看不见的字", `<h2>标题<span class="sr-only">跳转</span></h2><p>正文<span style="display: none;">隐藏</span><button>复制</button></p>`, "## 标题\n\n正文"},
		// 表格
		{"合并的格子", `<table><tr><th colspan="2">表头</th></tr><tr><td rowspan="2">甲</td><td>一</td></tr><tr><td>二<br>三</td></tr></table>`, "| 表头 |  |\n| --- | --- |\n| 甲 | 一 |\n|  | 二 三 |"},
		{"表头单独一张表", `<div><table><thead><tr><th>甲</th><th>乙</th></tr></thead></table></div><div><table><tbody><tr><td>1</td><td>2</td></tr></tbody></table></div>`, "| 甲 | 乙 |\n| --- | --- |\n| 1 | 2 |"},
		{"排版用的表格", `<table><tr><td><h2>标题</h2><p>正文</p></td></tr></table>`, "## 标题\n\n正文"},
		{"格子里有代码", `<table><tr><td>命令</td><td><pre><code>npm i</code></pre></td></tr></table>`, "| 命令 | `npm i` |\n| --- | --- |"},
		// 不用转的
		{"一句话", `<meta charset='utf-8'><span style="color: rgb(1, 1, 1); font-weight: 600;">只有一句话</span>`, ""},
		{"只有段落", `<div>第一行</div><div>第二行</div><p>第三段</p>`, ""},
		{"只有一个标题", `<h2>标题</h2>`, ""},
		{"只有一段代码", `<div class="highlight"><pre><code>x := 1</code></pre></div>`, ""},
		{"通篇粗体", `<p><strong>甲</strong></p><p><strong>乙</strong></p>`, ""},
		{"编辑器里复制的代码", `<div style="font-family: Menlo, Monaco, monospace; white-space: pre;"><div><span style="color: #af00db;">func</span> A() {</div><div>  return</div><div>}</div></div>`, ""},
	} {
		if got := webMD(c.src); got != c.want {
			t.Errorf("%s\n得到 %q\n应是 %q", c.name, got, c.want)
		}
	}
}

// 和纯文字对不上就不转：宁可没有这一项，也不能丢字。
func TestWebMarkdownChecksPlain(t *testing.T) {
	const src, plain = `<h2>标题</h2><p>这里有一段话</p>`, "标题\n这里有一段话"
	if bs := WebMarkdown(src, plain, "", false); len(bs) != 1 || bs[0].Text != "## 标题\n\n这里有一段话" {
		t.Fatalf("%+v", bs)
	}
	if bs := WebMarkdown(src, plain+"\n后面还有网页格式里没有的一段", "", false); bs != nil {
		t.Fatalf("少了字还给 %+v", bs)
	}
	if bs := WebMarkdown(src+strings.Repeat("<p>纯文字里没有的字</p>", 12), plain, "", false); bs != nil {
		t.Fatalf("多了字还给 %+v", bs)
	}
}

// 图文：图片各占一块，位置照原来的；地址不能用的图不算，和收进来时一样。
func TestWebMarkdownImages(t *testing.T) {
	src := `<h2>标题</h2><p>前<img src="https://x.y/a.png" alt=" 图 一 ">后</p><ul><li>甲<img src="data:image/png;base64,AAAA"></li><li>乙</li></ul><img src="blob:1">`
	got := WebMarkdown(src, "标题 前后 甲 乙", "", true)
	want := []RichBlock{{Text: "## 标题\n\n前"}, {Image: true, Alt: "图 一"}, {Text: "后\n\n- 甲"}, {Image: true}, {Text: "- 乙"}}
	if !slices.Equal(got, want) {
		t.Fatalf("%+v", got)
	}
}
