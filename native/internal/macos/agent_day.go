//go:build darwin

package macos

import (
	"bytes"
	"encoding/json"
	"io/fs"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"sync"
	"time"
	"unicode/utf8"
)

// AgentTalk：一段对话在某一段时间里的样子，日报用（用户点开日报时才读）。只在内存里，不落盘、不进日志。
// 三家的会话记录都是各自的内部格式，认不出来的就当没有（见 agent_words.go）。
type AgentTalk struct {
	Agent, ID string
	Title     string        // 会话自己的标题；空 = 没有
	Dir       string        // 在哪个目录里
	Asks      []string      // 用户说的话，按先后。斜杠命令、系统塞进来的提醒、只发了图片的不在里面
	Turns     int           // 几轮（一问一答算一轮）
	Said      string        // 最后的回答
	From, To  time.Time     // 第一次提问、最后一次动静
	Busy      time.Duration // 各轮从提问到最后一次动静，加起来
	Open      bool          // 最后一轮还没答完
}

const (
	talkTail  = 128 << 20 // 一个会话文件从末尾最多往回读这么多
	talkFiles = 400       // 一家最多看这么多个会话
)

// talkStep：会话记录里的一步，从新到旧收集。
type talkStep struct {
	ask   bool // 用户说了话；false = 它有动静
	text  string
	at    time.Time
	final bool // 这一轮到此答完了
}

// fold：把倒着收集的各步归成轮。没有等到任何动静的提问（本地命令、马上重新提的）不算一轮，除非是最后一次。
func (t *AgentTalk) fold(steps []talkStep) {
	slices.Reverse(steps)
	var start, end time.Time
	moved, done := false, false
	flush := func(last bool) {
		if start.IsZero() || !moved && !last {
			return
		}
		t.Turns++
		t.Busy += end.Sub(start)
		t.Open = last && !done
	}
	for _, s := range steps {
		if t.From.IsZero() {
			t.From = s.at
		}
		t.To = s.at
		if s.ask {
			flush(false)
			start, end, moved, done = s.at, s.at, false, false
			if s.text != "" {
				t.Asks = append(t.Asks, s.text)
			}
			continue
		}
		if start.IsZero() { // 提问在这段时间之前
			start = s.at
		}
		end, moved, done = s.at, true, s.final
		if s.text != "" {
			t.Said = s.text
		}
	}
	flush(true)
}

var talkNote = regexp.MustCompile(`(?s)^\s*<system-reminder>.*?</system-reminder>`)

// askText：用户自己说的那段；ok 为 false = 不是用户说的（后台通知、本地命令的输出、打断的记号）。斜杠命令算一次提问，但没有正文。
func askText(s string) (text string, ok bool) {
	for {
		next := talkNote.ReplaceAllString(s, "")
		if next == s {
			break
		}
		s = next
	}
	s = strings.TrimSpace(s)
	switch {
	case strings.HasPrefix(s, "<command-"):
		return "", true
	case strings.HasPrefix(s, "<"), strings.HasPrefix(s, "[Request interrupted"), strings.HasPrefix(s, "# AGENTS.md instructions"):
		return "", false
	}
	return s, true
}

// ClaudeDay：[from, to) 里有过动静的 Claude Code 会话。
func ClaudeDay(home string, from, to time.Time) []AgentTalk {
	root, err := os.OpenRoot(filepath.Join(home, ".claude", "projects"))
	if err != nil {
		return nil
	}
	defer root.Close()
	files, _ := fs.Glob(root.FS(), "*/*.jsonl")
	files = newest(files, from, root.Stat)
	talks := make([]AgentTalk, len(files))
	var wg sync.WaitGroup
	slot := make(chan struct{}, 4) // 一天的记录可能有上 GB：几个文件一起读
	for i, name := range files {
		wg.Go(func() {
			slot <- struct{}{}
			defer func() { <-slot }()
			if f, err := root.Open(name); err == nil {
				talks[i] = claudeTalk(f, strings.TrimSuffix(filepath.Base(name), ".jsonl"), from, to)
				f.Close()
			}
		})
	}
	wg.Wait()
	return slices.DeleteFunc(talks, func(t AgentTalk) bool { return t.Turns == 0 })
}

func claudeTalk(f *os.File, id string, from, to time.Time) AgentTalk {
	t := AgentTalk{Agent: "claude", ID: id}
	var steps []talkStep
	named := false
	linesFromEnd(f, talkTail, func(line []byte) bool {
		switch {
		case t.Title == "" && bytes.Contains(line, []byte(`"type":"ai-title"`)), !named && bytes.Contains(line, []byte(`"type":"custom-title"`)):
			var r struct{ Type, AiTitle, CustomTitle string }
			if json.Unmarshal(line, &r) == nil && r.Type == "custom-title" && r.CustomTitle != "" {
				t.Title, named = r.CustomTitle, true // 用户自己起的名字优先
			} else if r.Type == "ai-title" && t.Title == "" {
				t.Title = r.AiTitle
			}
			return true
		case !bytes.Contains(line, []byte(`"type":"assistant"`)) && !bytes.Contains(line, []byte(`"type":"user"`)):
			return true
		}
		var r struct {
			Type, Cwd, PromptSource                                  string
			Timestamp                                                time.Time
			IsSidechain, IsMeta, IsCompactSummary, IsAPIErrorMessage bool
			Origin                                                   struct{ Kind string }
			Message                                                  struct {
				Model      string
				StopReason string `json:"stop_reason"`
				Content    json.RawMessage
			}
		}
		if json.Unmarshal(line, &r) != nil || r.IsSidechain || r.IsMeta || r.IsCompactSummary || r.Timestamp.IsZero() || !r.Timestamp.Before(to) {
			return true
		}
		if r.Timestamp.Before(from) {
			return false
		}
		if t.Dir == "" {
			t.Dir = r.Cwd
		}
		switch r.Type {
		case "assistant":
			if r.Message.Model == "<synthetic>" && !r.IsAPIErrorMessage {
				return true
			}
			steps = append(steps, talkStep{text: claudeSaid(r.Message.Content, false), at: r.Timestamp, final: r.Message.StopReason == "end_turn" || r.IsAPIErrorMessage})
		case "user":
			prompt, result := claudePrompt(r.Message.Content)
			if result {
				return true
			}
			if text, ok := askText(prompt); ok && r.Origin.Kind != "task-notification" && r.PromptSource != "system" {
				steps = append(steps, talkStep{ask: true, text: text, at: r.Timestamp})
			} else if strings.HasPrefix(prompt, "[Request interrupted") {
				steps = append(steps, talkStep{at: r.Timestamp, final: true})
			}
		}
		return true
	})
	t.fold(steps)
	return t
}

// newest：files 里 from 之后写过的，新的在前，最多 talkFiles 个。
func newest(files []string, from time.Time, stat func(string) (fs.FileInfo, error)) []string {
	at := map[string]time.Time{}
	files = slices.DeleteFunc(files, func(name string) bool {
		fi, err := stat(name)
		if err != nil || !fi.Mode().IsRegular() || fi.ModTime().Before(from) {
			return true
		}
		at[name] = fi.ModTime()
		return false
	})
	slices.SortFunc(files, func(a, b string) int { return at[b].Compare(at[a]) })
	return files[:min(len(files), talkFiles)]
}

// CodexDay：[from, to) 里有过动静的 Codex 会话（命令行和桌面端；它自己派的子代理不算）。dir 是 ~/.codex。
func CodexDay(dir string, from, to time.Time) (out []AgentTalk) {
	paths := []string{}
	sqliteRows(filepath.Join(dir, "state_5.sqlite"), "mode=ro",
		"SELECT id, rollout_path, coalesce(name,''), coalesce(title,''), cwd FROM threads WHERE source IN ('cli','vscode') AND updated_at_ms >= "+strconv.FormatInt(from.UnixMilli(), 10)+" ORDER BY updated_at_ms DESC LIMIT "+strconv.Itoa(talkFiles),
		func(stmt uintptr) bool {
			t := AgentTalk{Agent: "codex", ID: string(sqliteBlob(stmt, 0)), Title: string(sqliteBlob(stmt, 2)), Dir: string(sqliteBlob(stmt, 4))}
			if t.Title == "" {
				t.Title = string(sqliteBlob(stmt, 3)) // 没起名字时它就是第一句提问
			}
			out, paths = append(out, t), append(paths, string(sqliteBlob(stmt, 1)))
			return true
		})
	for i := range out {
		rel, err := filepath.Rel(dir, paths[i])
		if err != nil {
			continue
		}
		f, err := os.OpenInRoot(dir, rel)
		if err != nil {
			continue
		}
		out[i].fold(codexSteps(f, from, to))
		f.Close()
	}
	return slices.DeleteFunc(out, func(t AgentTalk) bool { return t.Turns == 0 })
}

func codexSteps(f *os.File, from, to time.Time) (steps []talkStep) {
	linesFromEnd(f, talkTail, func(line []byte) bool {
		if !bytes.Contains(line, []byte(`"type":"message"`)) && !bytes.Contains(line, []byte(`"task_complete"`)) && !bytes.Contains(line, []byte(`"turn_aborted"`)) {
			return true
		}
		var r struct {
			Timestamp time.Time
			Type      string
			Payload   struct {
				Type, Role string
				Last       string `json:"last_agent_message"`
				Content    []struct{ Type, Text string }
			}
		}
		if json.Unmarshal(line, &r) != nil || r.Timestamp.IsZero() || !r.Timestamp.Before(to) {
			return true
		}
		if r.Timestamp.Before(from) {
			return false
		}
		p := r.Payload
		switch {
		case r.Type == "event_msg" && (p.Type == "task_complete" || p.Type == "turn_aborted"):
			steps = append(steps, talkStep{text: p.Last, at: r.Timestamp, final: true})
		case r.Type == "response_item" && p.Type == "message" && p.Role == "assistant":
			s := talkStep{at: r.Timestamp}
			for _, c := range p.Content {
				if c.Type == "output_text" && strings.TrimSpace(c.Text) != "" {
					s.text = c.Text
				}
			}
			steps = append(steps, s)
		case r.Type == "response_item" && p.Type == "message" && p.Role == "user":
			var said []string
			mine := false
			for _, c := range p.Content { // 环境说明、规则文件也记成用户消息，和真正的提问在不同的段里
				if text, ok := askText(c.Text); ok {
					mine = true
					if text != "" {
						said = append(said, text)
					}
				}
			}
			if mine {
				steps = append(steps, talkStep{ask: true, text: strings.Join(said, "\n"), at: r.Timestamp})
			}
		}
		return true
	})
	return steps
}

// AntigravityDay：[from, to) 里有过动静的 Antigravity 会话。dir 是 ~/.gemini/antigravity。
// 库的结构见 AntigravityWords；用户说的话在类型 14 的 step_payload 里，字段 19 之下的 2（2026-12-22 实测）。
func AntigravityDay(dir string, from, to time.Time) (out []AgentTalk) {
	type about struct{ title, dir string }
	known := map[string]about{}
	agRows(filepath.Join(dir, "conversation_summaries.db"), "SELECT conversation_id, coalesce(title,''), coalesce(workspace_uris,'') FROM conversation_summaries", func(stmt uintptr) bool {
		known[string(sqliteBlob(stmt, 0))] = about{string(sqliteBlob(stmt, 1)), agWorkspace(string(sqliteBlob(stmt, 2)))}
		return true
	})
	files, _ := filepath.Glob(filepath.Join(dir, "conversations", "*.db"))
	for _, path := range newest(files, from, os.Stat) {
		id := strings.TrimSuffix(filepath.Base(path), ".db")
		t := AgentTalk{Agent: "antigravity", ID: id, Title: known[id].title, Dir: known[id].dir}
		var steps []talkStep
		asked := false
		agRows(path, `SELECT step_type, metadata, CASE WHEN step_type IN (14,15) THEN step_payload END, EXISTS(SELECT 1 FROM steps WHERE step_type=14)
			FROM steps ORDER BY idx DESC`, func(stmt uintptr) bool {
			if asked = sqliteLib.columnInt(stmt, 3) != 0; !asked { // 没有用户消息：它自己派的子代理
				return false
			}
			at := agTime(sqliteBlob(stmt, 1))
			switch {
			case at.IsZero() || !at.Before(to):
				return true
			case at.Before(from):
				return false
			}
			switch sqliteLib.columnInt(stmt, 0) {
			case agStepAsk:
				msg, _ := pbField(sqliteBlob(stmt, 2), 19)
				said, _ := pbField(msg, 2)
				text, ok := askText(string(said))
				if utf8.Valid(said) && ok {
					steps = append(steps, talkStep{ask: true, text: text, at: at})
				}
			case agStepReply:
				reply, _ := pbField(sqliteBlob(stmt, 2), 20)
				said, _ := pbField(reply, 1)
				s := talkStep{at: at}
				if utf8.Valid(said) && len(bytes.TrimSpace(said)) > 0 { // 有正文的回复才是一轮的结尾，其余只是在调用工具
					s.text, s.final = string(said), true
				}
				steps = append(steps, s)
			default:
				steps = append(steps, talkStep{at: at})
			}
			return true
		})
		if t.fold(steps); asked && t.Turns > 0 {
			out = append(out, t)
		}
	}
	return out
}

// agWorkspace：workspace_uris 里的第一个目录（写法是 file:// 开头的一串）。
func agWorkspace(s string) string {
	i := strings.Index(s, "file://")
	if i < 0 {
		return ""
	}
	s = s[i+len("file://"):]
	if i = strings.IndexAny(s, "\"',]"); i >= 0 {
		s = s[:i]
	}
	return s
}
