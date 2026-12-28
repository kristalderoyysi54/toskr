package main

import (
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"

	"github.com/toskr/native/internal/store"
)

const termDrawn = "⏺ 登录超时的原因找到了：回调的等待时间比网关短，网关\n  还没推完，这边就报错了。\n\n  - 等待从 5 秒改到 15 秒\n  - 重复通知直接返回成功\n\n  ┌──────────┬───────────┐\n  │ 情况     │ 现在      │\n  ├──────────┼───────────┤\n  │ 回调超时 │ 重试 3 次 │\n  └──────────┴───────────┘"

const termTidied = "登录超时的原因找到了：回调的等待时间比网关短，网关还没推完，这边就报错了。\n\n- 等待从 5 秒改到 15 秒\n- 重复通知直接返回成功\n\n| 情况 | 现在 |\n| --- | --- |\n| 回调超时 | 重试 3 次 |"

func openOps(t *testing.T, dt *ui.Tester) []string {
	t.Helper()
	mustClick(t, dt, "处理")
	dt.Frame()
	dt.Advance(300 * time.Millisecond)
	dt.Frame()
	return dt.Texts()
}

// 终端里收来的回答：「处理」的第一项就是整理它，点了能撤销；别的内容没有这一项，但「清理」里一直有。
func TestTidyTerminalMenu(t *testing.T) {
	a, _ := testApp(t, termDrawn, "普通一段话")
	ns := a.store.Notes()
	note, plain := ns[0], ns[1]
	if note.Text != termDrawn {
		note, plain = plain, note
	}
	dt := detailTester(t, a, note)
	ts := openOps(t, dt)
	at, ai := slices.Index(ts, "整理终端输出"), slices.IndexFunc(ts, func(s string) bool { return strings.HasPrefix(s, "开启 AI 改写") || s == "润色" })
	if at < 0 || ai < at {
		t.Fatalf("应排在第一个 %v", ts)
	}
	shotLD(t, a, dt, "tidy-menu")
	mustClick(t, dt, "整理终端输出")
	dt.Frame()
	if got, _ := a.store.Note(note.ID); got.Text != termTidied {
		t.Fatalf("%q", got.Text)
	}
	a.undoLast()
	if got, _ := a.store.Note(note.ID); got.Text != termDrawn {
		t.Fatalf("撤销应回到原样 %q", got.Text)
	}

	dt = detailTester(t, a, plain)
	if ts := openOps(t, dt); slices.Contains(ts, "整理终端输出") {
		t.Fatalf("普通内容不该提到最前 %v", ts)
	}

	// 没有明显记号、但来自终端的，也提到最前
	long := strings.Repeat("回", 30) + "，\n  接着写。"
	if n := (store.Note{Text: long}); fromTerminal(n, long) {
		t.Fatal("看不出是终端画的，来源也不是终端，不该提")
	}
	if n := (store.Note{Text: long, SourceApp: "Ghostty"}); !fromTerminal(n, long) {
		t.Fatal("来自终端，应提到最前")
	}
}

// 编辑时：没选中就整理整篇草稿，选中一段只整理那一段。
func TestTidyTerminalWhileEditing(t *testing.T) {
	a, _ := testApp(t, "前言\n\n"+termDrawn)
	n := a.store.Notes()[0]
	dt := detailTester(t, a, n)
	a.enterDetailEdit(n)
	dt.Frame()
	dt.Frame()
	openOps(t, dt)
	mustClick(t, dt, "整理终端输出")
	dt.Frame()
	dt.Frame()
	if a.detail.text != "前言\n\n"+termTidied {
		t.Fatalf("%q", a.detail.text)
	}
}

// 带代码的回答收进来会被当成代码卡；整理完按 Markdown 显示。
func TestTidyTerminalLeavesCodeCard(t *testing.T) {
	a, _ := testApp(t, "⏺ 改成这样：\n\n  func Retry(n int) error {\n      if n > 3 {\n          return errTimeout\n      }\n      return wait(15)\n  }\n\n  const max = 3")
	n := a.store.Notes()[0]
	was := isCode(n)
	dt := detailTester(t, a, n)
	openOps(t, dt)
	mustClick(t, dt, "整理终端输出")
	got, _ := a.store.Note(n.ID)
	if want := "改成这样：\n\n```\nfunc Retry(n int) error {\n    if n > 3 {\n        return errTimeout\n    }\n    return wait(15)\n}\n```\n\nconst max = 3"; got.Text != want || isCode(got) {
		t.Fatalf("原来是代码卡=%v 现在=%v\n%s", was, isCode(got), got.Text)
	}
	if !was {
		t.Log("这段没有被当成代码卡，用例没测到想测的")
	}
}
