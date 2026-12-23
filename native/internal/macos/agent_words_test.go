//go:build darwin

package macos

import (
	"encoding/hex"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

var wordsAt = time.Date(2026, 12, 22, 8, 0, 0, 0, time.UTC)

func wordsStamp(min int) string {
	return wordsAt.Add(time.Duration(min) * time.Minute).Format("2006-01-02T15:04:05.000Z")
}

func writeWords(t *testing.T, path string, lines ...string) {
	t.Helper()
	if err := os.MkdirAll(filepath.Dir(path), 0o700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, []byte(strings.Join(lines, "\n")+"\n"), 0o600); err != nil {
		t.Fatal(err)
	}
}

func wordsSQL(t *testing.T, db, query string) {
	t.Helper()
	cmd := exec.Command("/usr/bin/sqlite3", "-batch", "-init", "/dev/null", db)
	cmd.Stdin = strings.NewReader(query)
	if b, err := cmd.CombinedOutput(); err != nil {
		t.Fatalf("%v %s", err, b)
	}
}

func TestClaudeWords(t *testing.T) {
	home := t.TempDir()
	file := filepath.Join(home, ".claude", "projects", "-Users-me-demo", "s1.jsonl")
	line := func(min int, typ, extra, content string) string {
		return fmt.Sprintf(`{"parentUuid":"x","type":"%s","timestamp":"%s","cwd":"/Users/me/demo"%s,"message":{"role":"%s","content":%s}}`, typ, wordsStamp(min), extra, typ, content)
	}
	ask := func(min int, s string) string { return line(min, "user", "", `"`+s+`"`) }
	say := func(min int, s string) string {
		return line(min, "assistant", "", `[{"type":"text","text":"`+s+`"}]`)
	}
	tool := func(min int) string {
		return line(min, "assistant", "", `[{"type":"tool_use","id":"t","name":"Bash","input":{"command":"go test","questions":"别的工具也可能有这个名字"}}]`)
	}
	result := func(min, size int) string {
		return line(min, "user", "", `[{"type":"tool_result","tool_use_id":"t","content":"`+strings.Repeat("x", size)+`"}]`)
	}
	question := line(9, "assistant", "", `[{"type":"tool_use","id":"q","name":"AskUserQuestion","input":{"questions":[{"question":"用哪种方案？","options":[]}]}}]`)
	other := `{"type":"file-history-snapshot","snapshot":{}}`
	for _, c := range []struct {
		name  string
		lines []string
		want  string
		at    int
		began int // -1 = 没找到
	}{
		{"做完", []string{ask(0, "修一下"), say(1, "先看代码"), tool(2), result(3, 10), say(8, "修好了"), other}, "修好了", 8, 0},
		{"最后在用工具", []string{ask(0, "修一下"), say(1, "先看代码"), tool(2), result(3, 10)}, "先看代码", 1, 0},
		{"跨好几块的长行", []string{ask(0, "修一下"), say(1, "先看代码"), result(3, 3*wordsChunk+7), other}, "先看代码", 1, 0},
		{"刚提问还没回话", []string{ask(0, "修一下"), say(1, "上一轮的回答"), ask(5, "再改")}, "", 0, 0},
		{"被打断", []string{ask(0, "修一下"), say(1, "先看代码"), line(2, "user", "", `[{"type":"text","text":"[Request interrupted by user]"}]`)}, "先看代码", 1, 0},
		{"子代理不算", []string{ask(0, "修一下"), say(1, "主会话"), line(2, "user", `,"isSidechain":true`, `"查资料"`), line(3, "assistant", `,"isSidechain":true`, `[{"type":"text","text":"子代理"}]`)}, "主会话", 1, 0},
		{"压缩和说明不算新一轮", []string{ask(0, "修一下"), line(1, "user", `,"isCompactSummary":true`, `"摘要"`), line(1, "user", `,"isMeta":true`, `"说明"`), say(4, "接着做完了")}, "接着做完了", 4, 0},
		{"本地命令不算一轮", []string{ask(0, "修一下"), say(1, "修好了"), ask(2, "<command-name>/model</command-name>"), ask(2, "<local-command-stdout>好</local-command-stdout>")}, "修好了", 1, 0},
		{"正在提问", []string{ask(0, "修一下"), say(8, "有两种做法"), question}, "用哪种方案？", 9, 0},
		{"问题已经答过", []string{ask(0, "修一下"), say(8, "有两种做法"), question, result(10, 5)}, "有两种做法", 8, 0},
		{"末行写到一半", []string{ask(0, "修一下"), say(1, "修好了"), `{"type":"assistant","message":{"con`}, "修好了", 1, 0},
		{"找不到开头", []string{say(1, "修好了")}, "修好了", 1, -1},
	} {
		writeWords(t, file, c.lines...)
		w, ok := ClaudeWords(home, []string{"s1"})
		if ok != (c.want != "") || w.Text != c.want {
			t.Errorf("%s：%q（%v），预期 %q", c.name, w.Text, ok, c.want)
			continue
		}
		if !ok {
			continue
		}
		began := time.Time{}
		if c.began >= 0 {
			began = wordsAt.Add(time.Duration(c.began) * time.Minute)
		}
		if !w.At.Equal(wordsAt.Add(time.Duration(c.at)*time.Minute)) || !w.Began.Equal(began) || w.Dir != "/Users/me/demo" {
			t.Errorf("%s：时刻或目录不对 %+v", c.name, w)
		}
	}

	// 几个会话里取最近写过的；会话号不合规、文件不存在都不读
	writeWords(t, filepath.Join(home, ".claude", "projects", "-b", "s2.jsonl"), ask(0, "a"), say(1, "另一个会话"))
	_ = os.Chtimes(file, wordsAt, wordsAt)
	if w, _ := ClaudeWords(home, []string{"s1", "s2"}); w.Text != "另一个会话" {
		t.Errorf("应取最近写过的会话：%q", w.Text)
	}
	writeWords(t, filepath.Join(home, ".claude", "secret.jsonl"), ask(0, "a"), say(1, "目录外"))
	for _, sid := range []string{"../../secret", "", "没有", "nope"} {
		if w, ok := ClaudeWords(home, []string{sid}); ok {
			t.Errorf("会话号 %q 不该读到：%q", sid, w.Text)
		}
	}
	if _, ok := ClaudeWords(t.TempDir(), []string{"s1"}); ok {
		t.Error("没装 Claude Code 时应读不到")
	}
}

func TestLinesFromEndLimit(t *testing.T) {
	path := filepath.Join(t.TempDir(), "a")
	writeWords(t, path, strings.Repeat("a", 100), "b", "c")
	f, err := os.Open(path)
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	for limit, want := range map[int64]string{1000: "c,b," + strings.Repeat("a", 100), 10: "c,b"} {
		var got []string
		linesFromEnd(f, limit, func(l []byte) bool { got = append(got, string(l)); return true })
		if s := strings.Join(got, ","); s != want {
			t.Errorf("上限 %d：%q", limit, s) // 超出上限的那一行是半截，不交出去
		}
	}
}

func TestCodexWords(t *testing.T) {
	dir := t.TempDir()
	db := filepath.Join(dir, "state_5.sqlite")
	roll := func(name string) string { return filepath.Join(dir, "sessions", name+".jsonl") }
	row := func(id, path, origin, source string, at, archived int) string {
		return fmt.Sprintf("INSERT INTO threads VALUES('%s','%s',%d,'%s','%s',%d);", id, path, at, origin, source, archived)
	}
	wordsSQL(t, db, "PRAGMA journal_mode=WAL; CREATE TABLE threads(id text, rollout_path text, updated_at_ms integer, originator text, source text, archived integer);"+
		row("desk", roll("desk"), "Codex Desktop", "vscode", 10, 0)+
		row("sub", roll("sub"), "Codex Desktop", "{\"subagent\":1}", 30, 0)+
		row("gone", roll("gone"), "Codex Desktop", "vscode", 40, 1)+
		row("cli", roll("cli"), "codex_cli_rs", "cli", 50, 0)+
		row("out", "/etc/hosts", "codex_cli_rs", "cli", 60, 0))
	ev := func(min int, typ string) string {
		return fmt.Sprintf(`{"timestamp":"%s","type":"event_msg","payload":{"type":"%s","message":"x","content":"不是数组"}}`, wordsStamp(min), typ)
	}
	msg := func(min int, role, s string) string {
		return fmt.Sprintf(`{"timestamp":"%s","type":"response_item","payload":{"type":"message","role":"%s","content":[{"type":"output_text","text":"%s"}]}}`, wordsStamp(min), role, s)
	}
	writeWords(t, roll("desk"), ev(0, "task_started"), msg(0, "user", "修"), msg(1, "assistant", "先看"), msg(7, "assistant", "桌面做完了"), ev(7, "task_complete"))
	for _, name := range []string{"sub", "gone", "cli"} {
		writeWords(t, roll(name), ev(0, "task_started"), msg(1, "assistant", name))
	}
	w, ok := CodexWords(dir, nil)
	if !ok || w.Text != "桌面做完了" || !w.At.Equal(wordsAt.Add(7*time.Minute)) || !w.Began.Equal(wordsAt) {
		t.Fatalf("桌面端应取最近一个未归档的主会话：%+v %v", w, ok)
	}
	if w, _ = CodexWords(dir, []string{"cli"}); w.Text != "cli" {
		t.Fatalf("有会话号时按会话号取：%+v", w)
	}
	for _, sid := range []string{"out", "nope", "x') OR 1=1 --"} { // 目录外的文件、没有的会话、不合规的会话号
		if w, ok := CodexWords(dir, []string{sid}); ok {
			t.Errorf("%q 不该读到：%q", sid, w.Text)
		}
	}
	writeWords(t, roll("desk"), ev(0, "task_started"), msg(1, "assistant", "上一轮"), ev(9, "task_started"), msg(9, "user", "再改"))
	if w, ok := CodexWords(dir, nil); ok {
		t.Fatalf("刚提问还没回话：不拿上一轮顶替 %q", w.Text)
	}
	if _, ok := CodexWords(t.TempDir(), nil); ok {
		t.Fatal("没有库时应读不到")
	}
}

// pbMsg：一个带长度的 protobuf 字段。
func pbMsg(field int, body string) string {
	varint := func(n int) (s string) {
		for ; n >= 0x80; n >>= 7 {
			s += string([]byte{byte(n) | 0x80})
		}
		return s + string([]byte{byte(n)})
	}
	return varint(field<<3|2) + varint(len(body)) + body
}

func TestAntigravityWords(t *testing.T) {
	dir := t.TempDir()
	stamp := func(sec byte) string { return pbMsg(1, "\x08"+string([]byte{sec})+"\x10\x05") } // Timestamp{秒, 纳秒}
	reply := func(fields string) string { return "\x08\x0f" + pbMsg(5, "别的") + pbMsg(20, fields) }
	said := func(s string) string { return reply(pbMsg(3, "thinking") + pbMsg(1, s) + pbMsg(8, s)) }
	step := func(idx, typ int, sec byte, payload string) string {
		return fmt.Sprintf("INSERT INTO steps VALUES(%d,%d,3,x'%s',x'%s');", idx, typ, hex.EncodeToString([]byte(stamp(sec))), hex.EncodeToString([]byte(payload)))
	}
	write := func(name string, steps ...string) {
		t.Helper()
		path := filepath.Join(dir, name)
		_ = os.Remove(path)
		wordsSQL(t, path, "PRAGMA journal_mode=WAL; CREATE TABLE steps(idx integer PRIMARY KEY, step_type integer, status integer, metadata blob, step_payload blob);"+strings.Join(steps, ""))
		_ = os.Remove(path + "-wal")
		_ = os.Remove(path + "-shm")
	}
	if _, ok := AntigravityWords(dir); ok {
		t.Fatal("没有会话时应读不到")
	}
	long := strings.Repeat("改好了，测试全过。", 40) // 长度超过一个字节的变长整数
	write("a.db", step(0, 14, 10, "用户的话"), step(1, 15, 20, said("先看代码")), step(2, 132, 30, "工具"), step(3, 15, 70, said(long)))
	w, ok := AntigravityWords(dir)
	if !ok || w.Text != long || w.At.Unix() != 70 || w.Began.Unix() != 10 {
		t.Fatalf("应取最后一条正文：%+v %v", w, ok)
	}
	// 答完之后被后台命令叫醒又说了一段：不给开始时刻，免得把等的时间算成用时
	write("a.db", step(0, 14, 10, ""), step(1, 15, 20, said("在后台跑着")), step(2, 101, 90, ""), step(3, 15, 100, said("跑完了")))
	if w, _ = AntigravityWords(dir); w.Text != "跑完了" || !w.Began.IsZero() {
		t.Fatalf("中间等过后台命令：%+v", w)
	}
	// 最后一步只有思考和工具调用：取这一轮里前一条正文
	write("a.db", step(0, 14, 10, ""), step(1, 15, 20, said("先看代码")), step(2, 15, 30, reply(pbMsg(3, "thinking")+pbMsg(7, "tool"))))
	if w, _ = AntigravityWords(dir); w.Text != "先看代码" {
		t.Fatalf("不应取思考过程：%+v", w)
	}
	// 会话按最后一步的时刻挑：文件更新、但早就停下的会话，以及没有用户消息的子代理都不取
	write("b.db", step(0, 14, 5, ""), step(1, 15, 6, said("旧会话")))
	write("c.db", step(0, 15, 90, said("子代理")))
	if w, _ = AntigravityWords(dir); w.Text != "先看代码" {
		t.Fatalf("应取最近有进展的主会话：%+v", w)
	}
	for name, steps := range map[string][]string{
		"刚提问还没回话": {step(0, 14, 10, ""), step(1, 15, 20, said("上一轮")), step(2, 14, 100, "")},
		"格式变了":    {step(0, 14, 10, ""), step(1, 15, 20, "\xa2\x01\xff\xff\xff\xff\x0f不够长")},
		"不是文字":    {step(0, 14, 10, ""), step(1, 15, 20, said("\xff\xfe\xfd"))},
	} {
		for _, f := range []string{"b.db", "c.db"} {
			_ = os.Remove(filepath.Join(dir, f))
		}
		write("a.db", steps...)
		if w, ok := AntigravityWords(dir); ok {
			t.Errorf("%s：不该读到 %q", name, w.Text)
		}
	}
}
