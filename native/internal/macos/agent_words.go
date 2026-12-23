//go:build darwin

package macos

import (
	"bytes"
	"encoding/binary"
	"encoding/json"
	"io/fs"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"time"
	"unicode/utf8"
)

// AgentWords：一个会话这一轮最后说的话。给融合左栏的悬停卡片用（设置里打开后才读），不落盘、不进日志。
// 三家的会话记录都是各自的内部格式：认不出来就当没有，界面退回原来的文字提示。
// 只看最后一轮：刚提问、还没回话时不拿上一轮的回答顶替。
type AgentWords struct {
	Text  string    // 原文（Markdown）
	At    time.Time // 写下这段话的时刻
	Began time.Time // 这一轮开始的时刻；零 = 没找到
	Dir   string    // 会话所在的目录（只有 Claude 给）
}

const (
	wordsTail  = 8 << 20 // 从文件末尾最多往回找这么多
	wordsChunk = 256 << 10
)

var sessionID = regexp.MustCompile(`^[a-zA-Z0-9_-]{1,64}$`)

// linesFromEnd：从文件末尾起逐行往前交给 each，它返回 false、找满 limit 或到了文件开头为止。一行可以跨好几块。
func linesFromEnd(f *os.File, limit int64, each func(line []byte) bool) {
	st, err := f.Stat()
	if err != nil || !st.Mode().IsRegular() {
		return
	}
	pos := st.Size()
	stop := max(0, pos-limit)
	var rest []byte // 已经读到、还缺行首的那一截
	for pos > stop {
		n := min(wordsChunk, pos-stop)
		pos -= n
		buf := make([]byte, int(n)+len(rest))
		if _, err := f.ReadAt(buf[:n], pos); err != nil {
			return
		}
		copy(buf[n:], rest)
		for {
			i := bytes.LastIndexByte(buf, '\n')
			if i < 0 {
				break
			}
			if line := buf[i+1:]; len(line) > 0 && !each(line) {
				return
			}
			buf = buf[:i]
		}
		rest = buf
	}
	if pos == 0 && len(rest) > 0 {
		each(rest)
	}
}

// ClaudeWords：sids 里最近写过的那个会话，这一轮最后说的话。正在用选项提问时给它问的那句。
func ClaudeWords(home string, sids []string) (w AgentWords, ok bool) {
	root, err := os.OpenRoot(filepath.Join(home, ".claude", "projects"))
	if err != nil {
		return w, false
	}
	defer root.Close()
	dirs, _ := fs.ReadDir(root.FS(), ".")
	var name string
	var at time.Time
	for _, sid := range sids {
		if !sessionID.MatchString(sid) {
			continue
		}
		for _, d := range dirs {
			rel := filepath.Join(d.Name(), sid+".jsonl")
			if fi, err := root.Stat(rel); err == nil && fi.ModTime().After(at) {
				name, at = rel, fi.ModTime()
			}
		}
	}
	if name == "" {
		return w, false
	}
	f, err := root.Open(name)
	if err != nil {
		return w, false
	}
	defer f.Close()
	answered, local := false, false
	linesFromEnd(f, wordsTail, func(line []byte) bool {
		if !bytes.Contains(line, []byte(`"type":"assistant"`)) && !bytes.Contains(line, []byte(`"type":"user"`)) {
			return true
		}
		var r struct {
			Type, Cwd                                                string
			Timestamp                                                time.Time
			IsSidechain, IsMeta, IsCompactSummary, IsAPIErrorMessage bool
			Message                                                  struct {
				Model   string
				Content json.RawMessage
			}
		}
		if json.Unmarshal(line, &r) != nil || r.IsSidechain || r.IsMeta || r.IsCompactSummary {
			return true
		}
		switch r.Type {
		case "assistant":
			if w.Text != "" || r.Message.Model == "<synthetic>" && !r.IsAPIErrorMessage {
				return true
			}
			if said := claudeSaid(r.Message.Content, !answered); said != "" {
				w.Text, w.At, w.Dir = said, r.Timestamp, r.Cwd
			}
		case "user":
			answered = true
			prompt, result := claudePrompt(r.Message.Content)
			switch {
			case result || strings.HasPrefix(prompt, "[Request interrupted"):
				return true
			case strings.HasPrefix(prompt, "<local-command-"): // /model 这类本地命令：命令和它的输出各占一行，都不算一轮
				local = true
				return true
			case local && strings.HasPrefix(prompt, "<command-"):
				local = false
				return true
			}
			w.Began = r.Timestamp
			return false
		}
		return true
	})
	return w, w.Text != ""
}

// claudeSaid：一条回复里的正文。asking = 后面还没有用户的回应，这时选项提问取它问的那句。
func claudeSaid(content json.RawMessage, asking bool) string {
	var parts []struct {
		Type, Text, Name string
		Input            json.RawMessage
	}
	if json.Unmarshal(content, &parts) != nil {
		return ""
	}
	for i := len(parts) - 1; i >= 0; i-- {
		switch p := parts[i]; {
		case p.Type == "text" && strings.TrimSpace(p.Text) != "":
			return p.Text
		case p.Type == "tool_use" && p.Name == "AskUserQuestion" && asking:
			var in struct{ Questions []struct{ Question string } }
			if json.Unmarshal(p.Input, &in) == nil && len(in.Questions) > 0 && in.Questions[0].Question != "" {
				return in.Questions[0].Question
			}
		}
	}
	return ""
}

// claudePrompt：用户那一条的文字；工具的执行结果也记成用户消息，用 result 分开。
func claudePrompt(content json.RawMessage) (prompt string, result bool) {
	if json.Unmarshal(content, &prompt) == nil {
		return prompt, false
	}
	var parts []struct{ Type, Text string }
	_ = json.Unmarshal(content, &parts)
	for _, p := range parts {
		if p.Type == "tool_result" {
			return "", true
		}
		if prompt == "" {
			prompt = p.Text
		}
	}
	return prompt, false
}

// CodexWords：sids 里（空 = 桌面端）最近的那个会话，这一轮最后说的话。dir 是 ~/.codex。
func CodexWords(dir string, sids []string) (w AgentWords, ok bool) {
	where := "originator='Codex Desktop' AND source='vscode' AND NOT archived"
	if len(sids) > 0 {
		for _, sid := range sids {
			if !sessionID.MatchString(sid) {
				return w, false
			}
		}
		where = "id IN ('" + strings.Join(sids, "','") + "')"
	}
	var path string
	sqliteRows(filepath.Join(dir, "state_5.sqlite"), "mode=ro", "SELECT rollout_path FROM threads WHERE "+where+" ORDER BY updated_at_ms DESC LIMIT 1", func(stmt uintptr) bool {
		path = string(sqliteBlob(stmt, 0))
		return false
	})
	rel, err := filepath.Rel(dir, path)
	if path == "" || err != nil {
		return w, false
	}
	f, err := os.OpenInRoot(dir, rel)
	if err != nil {
		return w, false
	}
	defer f.Close()
	linesFromEnd(f, wordsTail, func(line []byte) bool {
		if !bytes.Contains(line, []byte(`"role":"assistant"`)) && !bytes.Contains(line, []byte(`"task_started"`)) {
			return true
		}
		var r struct {
			Timestamp time.Time
			Type      string
			Payload   struct {
				Type, Role string
				Content    json.RawMessage
			}
		}
		if json.Unmarshal(line, &r) != nil {
			return true
		}
		switch {
		case r.Type == "event_msg" && r.Payload.Type == "task_started":
			w.Began = r.Timestamp
			return false
		case r.Type == "response_item" && r.Payload.Type == "message" && r.Payload.Role == "assistant" && w.Text == "":
			var parts []struct{ Type, Text string }
			_ = json.Unmarshal(r.Payload.Content, &parts)
			for _, p := range parts {
				if p.Type == "output_text" && strings.TrimSpace(p.Text) != "" {
					w.Text, w.At = p.Text, r.Timestamp
				}
			}
		}
		return true
	})
	return w, w.Text != ""
}

// AntigravityWords：最近有进展的那个会话，这一轮最后说的话。dir 是存会话的目录（库的结构见 antigravity_status.go）。
// 2026-12-22 实测：「模型回复」这一步的 step_payload 是 protobuf，字段 20 是回复，其中 1 是正文、3 是思考过程（不取）；
// 只调用工具的那些步没有正文。metadata 的字段 1 是写入时刻。用户说的话（类型 14）只用来认一轮从哪开始，不取内容。
// 重启应用会把所有会话库都碰一遍，文件时间分不出先后，按最后一步的写入时刻挑；没有用户消息的是它自己派的子代理，不算。
func AntigravityWords(dir string) (w AgentWords, ok bool) {
	entries, _ := os.ReadDir(dir)
	var path string
	var at time.Time
	for _, e := range entries {
		if !strings.HasSuffix(e.Name(), ".db") {
			continue
		}
		p := filepath.Join(dir, e.Name())
		agRows(p, `SELECT metadata FROM steps WHERE EXISTS(SELECT 1 FROM steps WHERE step_type=14) ORDER BY idx DESC LIMIT 1`, func(stmt uintptr) bool {
			if t := agTime(sqliteBlob(stmt, 0)); t.After(at) {
				path, at = p, t
			}
			return false
		})
	}
	if path == "" {
		return w, false
	}
	woke := false
	agRows(path, `SELECT step_type, metadata, CASE WHEN step_type=15 THEN step_payload END
		FROM steps WHERE step_type IN (14,15,101) ORDER BY idx DESC`, func(stmt uintptr) bool {
		when := agTime(sqliteBlob(stmt, 1))
		switch sqliteLib.columnInt(stmt, 0) {
		case agStepWake:
			woke = true
			return true
		case agStepReply:
		default:
			w.Began = when
			return false
		}
		reply, _ := pbField(sqliteBlob(stmt, 2), 20)
		if said, _ := pbField(reply, 1); utf8.Valid(said) && len(bytes.TrimSpace(said)) > 0 {
			if w.Text != "" && woke { // 之前已经答过一次，后台命令结束才接着说：从提问算起会把等的时间也算进去，不给开始时刻
				return false
			}
			if w.Text == "" {
				w.Text, w.At = string(said), when
			}
		}
		woke = false
		return true
	})
	return w, w.Text != "" && !w.At.IsZero()
}

// agRows：查一个会话库。没有 WAL 时只读模式查不了，按不可变文件再查一次（见 agLastStep）。
func agRows(path, sql string, row func(stmt uintptr) bool) {
	if !sqliteRows(path, "mode=ro", sql, row) && modTime(path+"-wal").IsZero() {
		sqliteRows(path, "mode=ro&immutable=1", sql, row)
	}
}

func agTime(metadata []byte) time.Time {
	stamp, _ := pbField(metadata, 1)
	if _, sec := pbField(stamp, 1); sec > 0 {
		return time.Unix(int64(sec), 0)
	}
	return time.Time{}
}

// pbField：protobuf 消息里第一个编号为 want 的字段——带长度的给 data，整数给 num。没有或格式不对时都是零值。
func pbField(b []byte, want uint64) (data []byte, num uint64) {
	for len(b) > 0 {
		tag, n := binary.Uvarint(b)
		if n <= 0 {
			return nil, 0
		}
		b = b[n:]
		size := 0
		switch tag & 7 {
		case 0, 2:
			v, n := binary.Uvarint(b)
			if n <= 0 {
				return nil, 0
			}
			b = b[n:]
			if tag&7 == 0 {
				if tag>>3 == want {
					return nil, v
				}
				continue
			}
			if v > uint64(len(b)) {
				return nil, 0
			}
			if size = int(v); tag>>3 == want {
				return b[:size], 0
			}
		case 1:
			size = 8
		case 5:
			size = 4
		default:
			return nil, 0
		}
		if size > len(b) {
			return nil, 0
		}
		b = b[size:]
	}
	return nil, 0
}
