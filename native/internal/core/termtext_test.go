package core

import (
	"fmt"
	"strings"
	"testing"
)

// 两种换行方式：只在空格处断、一个词比整行还长才从中间断（Claude Code）；汉字之间随处断、标点不放行首（Codex）。
func wrapWords(s string, cols int) []string {
	rows, w := []string{""}, 0
	for i, word := range strings.Split(s, " ") {
		n := termCols(word)
		if i > 0 {
			rows[len(rows)-1] += " "
			w++
		}
		if n > cols {
			for _, r := range word {
				if w+termRuneCols(r) > cols {
					rows, w = append(rows, ""), 0
				}
				rows[len(rows)-1] += string(r)
				w += termRuneCols(r)
			}
			continue
		}
		if w+n > cols && w > 0 {
			rows, w = append(rows, ""), 0
		}
		rows[len(rows)-1] += word
		w += n
	}
	return rows
}

func wrapAny(s string, cols int) []string {
	var toks []string // 汉字单独成词，标点粘在前一个字上
	for _, r := range s {
		n := len(toks)
		switch {
		case r == ' ' || n > 0 && strings.ContainsRune("，。：；、）！？”", r):
			toks[n-1] += string(r)
		case n == 0 || termWide(r) || strings.HasSuffix(toks[n-1], " ") || termWide([]rune(toks[n-1])[len([]rune(toks[n-1]))-1]):
			toks = append(toks, string(r))
		default:
			toks[n-1] += string(r)
		}
	}
	rows, w := []string{""}, 0
	for _, k := range toks {
		if n := termCols(strings.TrimRight(k, " ")); w+n > cols && w > 0 {
			rows, w = append(rows, ""), 0
		}
		rows[len(rows)-1] += k
		w += termCols(k)
	}
	return rows
}

func drawTable(rows [][]string) (out []string) {
	w := make([]int, len(rows[0]))
	for _, r := range rows {
		for i, c := range r {
			w[i] = max(w[i], termCols(c)+2)
		}
	}
	rule := func(l, m, r string) string {
		s := l
		for i, n := range w {
			s += strings.Repeat("─", n) + map[bool]string{true: r, false: m}[i == len(w)-1]
		}
		return s
	}
	out = append(out, rule("┌", "┬", "┐"))
	for i, r := range rows {
		if i > 0 {
			out = append(out, rule("├", "┼", "┤"))
		}
		s := "│"
		for k, c := range r {
			s += " " + c + strings.Repeat(" ", w[k]-termCols(c)-1) + "│"
		}
		out = append(out, s)
	}
	return append(out, rule("└", "┴", "┘"))
}

// drawAnswer：把一段 Markdown 照终端里的样子画出来：圆点、缩进两格、按宽度断行、表格画线、代码不带围栏。
func drawAnswer(md string, cols int, wrap func(string, int) []string) string {
	var out []string
	ls := strings.Split(md, "\n")
	for i := 0; i < len(ls); i++ {
		l := ls[i]
		switch {
		case strings.HasPrefix(l, "```"):
			for i++; ls[i] != "```"; i++ {
				out = append(out, ls[i])
			}
		case strings.HasPrefix(l, "|"):
			var rows [][]string
			for ; i < len(ls) && strings.HasPrefix(ls[i], "|"); i++ {
				if !strings.Contains(ls[i], "---") {
					rows = append(rows, strings.Split(strings.Trim(ls[i], "| "), " | "))
				}
			}
			i--
			out = append(out, drawTable(rows)...)
		default:
			ind := termIndent(l)
			body := l[ind:]
			hang := 0
			if m := termStart.FindString(body); m != "" {
				hang = len(m)
			}
			for k, r := range wrap(body[hang:], cols-2-ind-hang) {
				if k == 0 {
					r = body[:hang] + r
				} else {
					r = strings.Repeat(" ", hang) + r
				}
				out = append(out, strings.TrimRight(strings.Repeat(" ", ind)+r, " "))
			}
		}
	}
	for i, l := range out {
		if l != "" {
			out[i] = map[bool]string{true: "⏺ ", false: "  "}[i == 0] + l
		}
	}
	return strings.Join(out, "\n")
}

const termAnswer = `登录超时的原因找到了：回调的等待时间比网关短，网关还没推完，这边就先报错了。日志里能看到 callback.go 第 42 行在 5 秒后返回了 context deadline exceeded，而网关的推送平均要 8 到 12 秒，高峰期会更久一些。

改了两处：

- internal/auth/callback.go：等待从 5 秒改到 15 秒，和网关的设置保持一致，超过以后照旧返回错误，不会一直挂着
- 同一个订单号重复通知时直接返回成功，不再重复入账；判断用的是 internal/order/idempotent.go 里现成的幂等键
   - 没有幂等键的旧订单按金额和时间比对
   - 比对不上的写进 order_conflict 表，等人工处理，不自动退款也不自动补单，免得两边都改了账

接下来要做的：

1. 在测试环境把网关的延迟调到 10 秒，跑一遍 TestCallbackTimeout 和 TestCallbackRetry，确认不再出现超时
2. 看一眼 https://example.com/docs/payment/gateway/callback-timeout-and-retry-policy 里写的重试次数
3. 发版

| 情况 | 现在 | 之前 |
| --- | --- | --- |
| 回调超时 | 重试 3 次 | 报错 |
| 重复通知 | 忽略 | 重复入账 |

` + "```" + `
func Retry(n int) error {
    if n > 3 {
        return errTimeout
    }

    return wait(15)
}
` + "```" + `

The gateway keeps a callback open for at most fifteen seconds, so anything slower than that has to be retried by the caller instead of the server.`

// 画成终端里的样子再整理回来，一个字都不差；换几种窗口宽度，两种换行方式。
func TestTidyTerminalRoundTrip(t *testing.T) {
	for name, wrap := range map[string]func(string, int) []string{"按词断": wrapWords, "随处断": wrapAny} {
		for cols := 60; cols <= 200; cols += 7 {
			drawn := drawAnswer(termAnswer, cols, wrap)
			got, sure := TidyTerminal(drawn)
			if got != termAnswer || !sure {
				t.Errorf("%s，宽 %d，sure=%v\n%s\n--- 画出来的\n%s", name, cols, sure, firstDiffLine(termAnswer, got), drawn)
				break
			}
			if again, _ := TidyTerminal(got); again != got {
				t.Errorf("%s，宽 %d：再整理一次又变了\n%s", name, cols, firstDiffLine(got, again))
			}
		}
	}
}

func firstDiffLine(want, got string) string {
	w, g := strings.Split(want, "\n"), strings.Split(got, "\n")
	for i := range min(len(w), len(g)) {
		if w[i] != g[i] {
			return fmt.Sprintf("第 %d 行\n要 %q\n得 %q", i+1, w[i], g[i])
		}
	}
	return fmt.Sprintf("行数 要 %d 得 %d", len(w), len(g))
}

// 只选了回答中间一段：没有开头的圆点，第一行顶格、后面缩进两格，也认得出来。
func TestTidyTerminalPartial(t *testing.T) {
	drawn := strings.TrimPrefix(drawAnswer(termAnswer, 80, wrapWords), "⏺ ")
	if got, sure := TidyTerminal(drawn); got != termAnswer || !sure { // sure 是因为里面有画出来的表格
		t.Fatalf("sure=%v\n%s", sure, firstDiffLine(termAnswer, got))
	}
	// 从第二行选起，每行都缩进
	_, rest, _ := strings.Cut(drawn, "\n")
	_, want, _ := strings.Cut(termAnswer, "日志里能看到 ")
	got, _ := TidyTerminal(rest)
	if !strings.HasSuffix(got, want[strings.Index(want, "\n"):]) {
		t.Fatalf("从中间选起\n%s", got)
	}
}

func TestTidyTerminalCases(t *testing.T) {
	long := strings.Repeat("回", 30) // 60 列，撑出窗口宽度
	for _, c := range []struct {
		name, in, want string
		sure           bool
	}{
		{"颜色码只去码", "\x1b[1;32mok\x1b[0m\tdone\r\n  next", "ok\tdone\n  next", true},
		{"标题和链接的控制码", "\x1b]0;标题\x07$ \x1b]8;;https://a.b\x1b\\文档\x1b]8;;\x1b\\", "$ 文档", true},
		{"只有一行的回答", "⏺ 改好了。", "改好了。", true},
		{"另一种圆点，要有缩进的下文", "● " + long + "，\n  接着写。\n\n  - a", long + "，接着写。\n\n- a", true},
		{"几条回答，夹着工具记录和提问", "❯ 帮我看看\n\n⏺ " + long + "，\n  先跑一遍测试。\n\n⏺ Bash(go test ./...)\n  ⎿  ok  a  3.2s\n     ok  b  1.1s\n\n⏺ 都过了。\n\n✻ Worked for 12s",
			"❯ 帮我看看\n\n" + long + "，先跑一遍测试。\n\n⏺ Bash(go test ./...)\n  ⎿  ok  a  3.2s\n     ok  b  1.1s\n\n都过了。\n\n✻ Worked for 12s", true},
		{"命令太长折了行的工具记录", "⏺ Bash(cd native && go build . && \n      go vet .)\n  ⎿  (No output)", "⏺ Bash(cd native && go build . && \n      go vet .)\n  ⎿  (No output)", false},
		{"Codex 的工具记录", "• Ran go test ./...\n  └ ok  a  3.2s", "• Ran go test ./...\n  └ ok  a  3.2s", false},
		{"目录树不接", "⏺ 目录：\n  ├── a\n  │   └── b.go\n  └── c.go", "目录：\n├── a\n│   └── b.go\n└── c.go", true},
		{"没写满的行不接", "⏺ " + long + "，\n  改了两处：\n  internal/a.go\n  internal/b.go", long + "，改了两处：\ninternal/a.go\ninternal/b.go", true},
		{"参考下面单独一行网址", "⏺ " + long + "\n\n  参考：\n  https://example.com/docs/payment/gateway/callback-timeout", long + "\n\n参考：\nhttps://example.com/docs/payment/gateway/callback-timeout", true},
		{"长网址从中间断开，接回去不加空格", "⏺ " + long + "\n\n  https://example.com/docs/payment/gateway/callback-timeout-and-\n  retry-policy/how-long-should-the-caller-wait-before-it-gives-u\n  p.html",
			long + "\n\nhttps://example.com/docs/payment/gateway/callback-timeout-and-retry-policy/how-long-should-the-caller-wait-before-it-gives-up.html", true},
		{"Codex：按横线分列，折行的格子接回去", "• Done. The service now awaits its calls and reports the\n  failures.\n\n   Area      Before\n  ━━━━━━━━  ━━━━━━━━━\n   Errors    Callback\n             forwarding\n   Logs      None",
			"Done. The service now awaits its calls and reports the failures.\n\n| Area | Before |\n| --- | --- |\n| Errors | Callback forwarding |\n| Logs | None |", true},
		{"别的命令画的表格：上面的说明留着，中间没横线的按行分", "Results:\n┌────┬────┐\n│ id │ n  │\n├────┼────┤\n│ 1  │ a|b│\n│ 2  │    │\n└────┴────┘\n2 rows",
			"Results:\n\n| id | n |\n| --- | --- |\n| 1 | a\\|b |\n| 2 |  |\n\n2 rows", true},
		{"选区末尾的换行留着", "⏺ 改好了。\n\n  - a\n", "改好了。\n\n- a\n", true},
		{"嵌套的圆点", "⏺ 这些：\n\n  • a\n    ◦ b", "这些：\n\n- a\n  - b", true},
	} {
		if got, sure := TidyTerminal(c.in); got != c.want || sure != c.sure {
			t.Errorf("%s\n要 %q %v\n得 %q %v", c.name, c.want, c.sure, got, sure)
		}
	}
}

// 不是终端画出来的，一个字都不动。
func TestTidyTerminalLeavesOthers(t *testing.T) {
	w := strings.Repeat("a long log line that fills the window ", 3)
	for _, s := range []string{
		"", "\n", "   ",
		"普通一段话\n第二行",
		"- 列表\n- 列表二\n  - 里层",
		"  name: x\n  deps:\n    - a",
		"func A() {\n  return\n}",
		"def f():\n  return 1\n\n  # 注释",
		"• 只有一行",
		"• a\n• b\n• c",
		"● 时间：周五\n● 地点：三楼",
		"```\n  ⏺ 围栏里\n```",
		"目录：\n├─ a.go\n└─ b.go",
		"2026-12-25 12:00:01 " + w + "\n2026-12-25 12:00:02 " + w + "\n2026-12-25 12:00:03 " + w,
		"Error: something failed badly inside of the payment module\n    at foo (/srv/app/a.js:1:2)\n    at bar (/srv/app/b.js:3:4)",
		"panic: runtime error: index out of range\n\ngoroutine 1 [running]:\nmain.main()\n\t/tmp/a.go:5 +0x1d",
		"Usage: git [-v | --version] [-h | --help] [-C <path>] [-c <name>=<value>]\n  -v, --version   print the version\n  -h, --help      show this help",
		"CREATE TABLE a (\n  id int,\n  name text\n);",
		"第一行写得很长很长很长很长很长很长很长很长很长很长很长\n第二行写得很长很长很长很长很长很长很长很长很长很长很长",
		"+----+\n| id |\n+----+",
		"────────────",
	} {
		if got, sure := TidyTerminal(s); got != s || sure {
			t.Errorf("不该动 %q\n得 %q %v", s, got, sure)
		}
	}
}
