//go:build darwin

package macos

import (
	"encoding/hex"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"
)

var dayTo = wordsAt.Add(12 * time.Hour)

func dayOf(t *testing.T, talks []AgentTalk, id string) AgentTalk {
	t.Helper()
	i := slices.IndexFunc(talks, func(x AgentTalk) bool { return x.ID == id })
	if i < 0 {
		t.Fatalf("没有会话 %s：%+v", id, talks)
	}
	return talks[i]
}

func TestClaudeDay(t *testing.T) {
	home := t.TempDir()
	file := func(id string) string {
		return filepath.Join(home, ".claude", "projects", "-Users-me-demo", id+".jsonl")
	}
	line := func(min int, typ, extra, content string) string {
		return fmt.Sprintf(`{"parentUuid":"x","isSidechain":false,"type":"%s","timestamp":"%s","cwd":"/Users/me/demo"%s,"message":{"role":"%s","content":%s}}`, typ, wordsStamp(min), extra, typ, content)
	}
	ask := func(min int, s string) string { return line(min, "user", `,"promptSource":"typed"`, `"`+s+`"`) }
	say := func(min int, s, stop string) string {
		return fmt.Sprintf(`{"type":"assistant","timestamp":"%s","cwd":"/Users/me/demo","message":{"role":"assistant","stop_reason":"%s","content":[{"type":"text","text":"%s"}]}}`, wordsStamp(min), stop, s)
	}
	result := func(min int) string {
		return line(min, "user", "", `[{"type":"tool_result","tool_use_id":"t","content":"输出"}]`)
	}
	writeWords(t, file("a"),
		ask(-60, "昨天的提问"), say(-50, "昨天的回答", "end_turn"),
		`{"type":"ai-title","aiTitle":"旧标题","sessionId":"a"}`,
		ask(0, "给退款接口加幂等"), say(2, "先看代码", "tool_use"), result(3), say(10, "改好了，测试全过", "end_turn"),
		line(11, "user", `,"isMeta":true`, `"系统塞的说明"`),
		line(12, "user", `,"origin":{"kind":"task-notification"}`, `"后台命令结束"`), say(13, "知道了", "end_turn"),
		ask(20, "<local-command-stdout>清空</local-command-stdout>"),
		ask(21, "<command-name>/review</command-name>"), say(30, "评审完了", "end_turn"),
		`{"type":"ai-title","aiTitle":"退款接口幂等","sessionId":"a"}`)
	got := dayOf(t, ClaudeDay(home, wordsAt, dayTo), "a")
	if got.Title != "退款接口幂等" || got.Dir != "/Users/me/demo" || got.Turns != 2 || !slices.Equal(got.Asks, []string{"给退款接口加幂等"}) || got.Said != "评审完了" || got.Open {
		t.Fatalf("%+v", got)
	}
	if got.Busy != 13*time.Minute+9*time.Minute || !got.From.Equal(wordsAt) || !got.To.Equal(wordsAt.Add(30*time.Minute)) {
		t.Fatalf("时刻不对：%+v", got)
	}
	if past := ClaudeDay(home, wordsAt.Add(-24*time.Hour), wordsAt); len(past) != 1 || past[0].Said != "昨天的回答" || past[0].Turns != 1 {
		t.Fatalf("前一天：%+v", past)
	}

	writeWords(t, file("b"), ask(0, "跑一遍测试"), say(5, "在跑", "tool_use"))                                      // 还没答完
	writeWords(t, file("c"), ask(0, "改名"), say(2, "改", "tool_use"), ask(3, "[Request interrupted by user]")) // 被打断：不算没答完
	writeWords(t, file("d"), ask(-70, "昨天开始跑的"), say(5, "半夜跑完了", "end_turn"))                                // 提问在前一天
	writeWords(t, file("e"), ask(0, "<local-command-caveat>x</local-command-caveat>"))                       // 只开了一下
	writeWords(t, file("f"), `{"type":"custom-title","customTitle":"我起的","sessionId":"f"}`, ask(0, "查日志"), say(1, "查到了", "end_turn"), `{"type":"ai-title","aiTitle":"自动的","sessionId":"f"}`)
	writeWords(t, file("g"), line(0, "user", `,"isSidechain":true`, `"子代理的提问"`), strings.Replace(say(1, "子代理的回答", "end_turn"), `"type"`, `"isSidechain":true,"type"`, 1))
	talks := ClaudeDay(home, wordsAt, dayTo)
	if x := dayOf(t, talks, "b"); !x.Open || x.Busy != 5*time.Minute {
		t.Errorf("没答完：%+v", x)
	}
	if x := dayOf(t, talks, "c"); x.Open || x.Turns != 1 {
		t.Errorf("打断：%+v", x)
	}
	if x := dayOf(t, talks, "d"); x.Turns != 1 || len(x.Asks) != 0 || x.Said != "半夜跑完了" {
		t.Errorf("跨天：%+v", x)
	}
	if x := dayOf(t, talks, "f"); x.Title != "我起的" {
		t.Errorf("用户起的标题优先：%+v", x)
	}
	if len(talks) != 5 {
		t.Errorf("只开了一下的、只有子代理的不算：%+v", talks)
	}
	old := wordsAt.Add(-time.Hour)
	if err := os.Chtimes(file("b"), old, old); err != nil {
		t.Fatal(err)
	}
	if talks = ClaudeDay(home, wordsAt, dayTo); slices.ContainsFunc(talks, func(x AgentTalk) bool { return x.ID == "b" }) {
		t.Error("这天没写过的文件不用读")
	}
	if ClaudeDay(t.TempDir(), wordsAt, dayTo) != nil {
		t.Error("没装时应为空")
	}
}

func TestAskText(t *testing.T) {
	for in, want := range map[string]string{
		"  修一下  ": "修一下",
		"<system-reminder>\n今天的日期\n</system-reminder>\n<system-reminder>x</system-reminder>\n修一下": "修一下",
		"<command-name>/model</command-name>": "",
		"<task-notification>":                 "✗", "[Request interrupted by user for tool use]": "✗",
		"<environment_context>": "✗", "# AGENTS.md instructions for /x": "✗",
	} {
		got, ok := askText(in)
		if !ok {
			got = "✗"
		}
		if got != want {
			t.Errorf("%q → %q，应为 %q", in, got, want)
		}
	}
}

func TestCodexDay(t *testing.T) {
	dir := t.TempDir()
	db := filepath.Join(dir, "state_5.sqlite")
	roll := func(name string) string { return filepath.Join(dir, "sessions", name+".jsonl") }
	row := func(id, source, name, title string, min int) string {
		return fmt.Sprintf("INSERT INTO threads VALUES('%s','%s',%d,'%s','%s','%s','/Users/me/pay');", id, roll(id), wordsAt.Add(time.Duration(min)*time.Minute).UnixMilli(), source, name, title)
	}
	wordsSQL(t, db, "PRAGMA journal_mode=WAL; CREATE TABLE threads(id text, rollout_path text, updated_at_ms integer, source text, name text, title text, cwd text);"+
		row("a", "vscode", "对账表", "把对账表改成分批导出", 30)+row("b", "cli", "", "查一下超时", 20)+
		row("old", "cli", "", "昨天的", -30)+row("sub", `{"subagent":1}`, "", "子代理", 30))
	ev := func(min int, typ, last string) string {
		return fmt.Sprintf(`{"timestamp":"%s","type":"event_msg","payload":{"type":"%s","last_agent_message":"%s"}}`, wordsStamp(min), typ, last)
	}
	msg := func(min int, role string, texts ...string) string {
		kind := map[string]string{"user": "input_text", "assistant": "output_text"}[role]
		var parts []string
		for _, s := range texts {
			parts = append(parts, fmt.Sprintf(`{"type":"%s","text":"%s"}`, kind, s))
		}
		return fmt.Sprintf(`{"timestamp":"%s","type":"response_item","payload":{"type":"message","role":"%s","content":[%s]}}`, wordsStamp(min), role, strings.Join(parts, ","))
	}
	writeWords(t, roll("a"),
		msg(-40, "user", "昨天"), ev(-30, "task_complete", "昨天做的"),
		msg(0, "user", "<environment_context>x</environment_context>"), ev(1, "task_started", ""),
		msg(1, "user", "<environment_context>y</environment_context>", "改成分批导出"), msg(3, "assistant", "先看"), msg(9, "assistant", "做完了"), ev(10, "task_complete", "做完了，已验证"),
		msg(20, "user", "再加个进度"), msg(21, "assistant", "好"), ev(22, "turn_aborted", ""))
	writeWords(t, roll("b"), msg(5, "user", "查一下超时"), msg(8, "assistant", "在查"))
	for _, name := range []string{"old", "sub"} {
		writeWords(t, roll(name), msg(5, "user", "x"), ev(6, "task_complete", "y"))
	}
	talks := CodexDay(dir, wordsAt, dayTo)
	if len(talks) != 2 {
		t.Fatalf("昨天的、子代理的不算：%+v", talks)
	}
	if x := dayOf(t, talks, "a"); x.Title != "对账表" || x.Dir != "/Users/me/pay" || x.Turns != 2 || !slices.Equal(x.Asks, []string{"改成分批导出", "再加个进度"}) || x.Said != "好" || x.Open || x.Busy != 11*time.Minute {
		t.Errorf("%+v", x)
	}
	if x := dayOf(t, talks, "b"); x.Title != "查一下超时" || !x.Open {
		t.Errorf("%+v", x)
	}
	if got := CodexDay(t.TempDir(), wordsAt, dayTo); len(got) != 0 {
		t.Errorf("没装时应为空：%+v", got)
	}
}

func TestAntigravityDay(t *testing.T) {
	dir := t.TempDir()
	stamp := func(at time.Time) string {
		n, v := at.Unix(), ""
		for ; n >= 0x80; n >>= 7 {
			v += string([]byte{byte(n) | 0x80})
		}
		return pbMsg(1, "\x08"+v+string([]byte{byte(n)}))
	}
	step := func(idx, typ, min int, payload string) string {
		return fmt.Sprintf("INSERT INTO steps VALUES(%d,%d,3,x'%s',x'%s');", idx, typ, hex.EncodeToString([]byte(stamp(wordsAt.Add(time.Duration(min)*time.Minute)))), hex.EncodeToString([]byte(payload)))
	}
	ask := func(s string) string { return "\x08\x0e" + pbMsg(19, pbMsg(2, s)) }
	said := func(s string) string { return "\x08\x0f" + pbMsg(20, pbMsg(3, "thinking")+pbMsg(1, s)) }
	if err := os.MkdirAll(filepath.Join(dir, "conversations"), 0o700); err != nil {
		t.Fatal(err)
	}
	write := func(name string, steps ...string) {
		wordsSQL(t, filepath.Join(dir, "conversations", name+".db"), "CREATE TABLE steps(idx integer PRIMARY KEY, step_type integer, status integer, metadata blob, step_payload blob);"+strings.Join(steps, ""))
	}
	wordsSQL(t, filepath.Join(dir, "conversation_summaries.db"), `CREATE TABLE conversation_summaries(conversation_id text, title text, workspace_uris text);
		INSERT INTO conversation_summaries VALUES('a','回调超时','["file:///Users/me/pay","file:///Users/me/x"]');`)
	write("a", step(0, 14, -30, ask("昨天的")), step(1, 15, -20, said("昨天的回答")), step(2, 14, 0, ask("查回调超时")), step(3, 15, 2, "\x08\x0f"+pbMsg(20, pbMsg(7, "tool"))), step(4, 132, 5, "工具"), step(5, 15, 8, said("定位到连接池")))
	write("b", step(0, 14, 0, ask("跑起来")), step(1, 132, 3, "工具"))
	write("sub", step(0, 15, 1, said("子代理")))
	talks := AntigravityDay(dir, wordsAt, dayTo)
	if len(talks) != 2 {
		t.Fatalf("子代理不算：%+v", talks)
	}
	if x := dayOf(t, talks, "a"); x.Title != "回调超时" || x.Dir != "/Users/me/pay" || x.Turns != 1 || !slices.Equal(x.Asks, []string{"查回调超时"}) || x.Said != "定位到连接池" || x.Open || x.Busy != 8*time.Minute {
		t.Errorf("%+v", x)
	}
	if x := dayOf(t, talks, "b"); x.Title != "" || !x.Open {
		t.Errorf("%+v", x)
	}
}
