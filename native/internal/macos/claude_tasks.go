//go:build darwin

package macos

import (
	"bytes"
	"encoding/json"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"time"
	"unsafe"
)

// ClaudeTask 只在当前融合期间保留名称和起始时间，不保留命令行、输出和会话内容。
type ClaudeTask struct {
	Name    string
	Started time.Time
	Service bool
}

// 只按任务用途识别服务。耗时很长的回归、打包或等待命令仍属于执行任务。
var (
	claudeResident = regexp.MustCompile(`(?i)(?:[（(]\s*(?:后台|後台|背景)?(?:常驻|常駐|長駐|persistent|long[- ]running service)\s*[)）]|^(?:常驻服务|常駐服務|長駐服務|后台常驻|背景常駐|persistent service\b))`)
	claudeServer   = regexp.MustCompile(`(?i)^(?:(?:在后台|在背景|后台|背景)?(?:启动|啟動|重启|重啟|重新启动|重新啟動|运行|運行|开启|開啟).{0,32}(?:开发服务器|開發伺服器|开发服务|本地服务|本地伺服器|预览服务|代理服务|监听服务|dev server|vite|next dev)|(?:start|run|restart|launch|serve)\b.{0,40}\b(?:dev(?:elopment)?|preview|local|web|http|vite) server\b|(?:npm run|pnpm(?: run)?|yarn|bun run) (?:dev|serve)(?:\s|$)|(?:vite|next dev|python3? -m http\.server)(?:\s|$))`)
	claudeFinite   = regexp.MustCompile(`(?i)(?:回归|测试|測試|驗證|验证|檢查|检查|构建|打包|等待|排查|部署|\b(?:tests?|check|verify|build|regression|deploy|validate|benchmark|wait)\b)`)
)

func isClaudeService(title string) bool {
	return !claudeFinite.MatchString(title) && (claudeResident.MatchString(title) || claudeServer.MatchString(title))
}

type claudeLookup struct {
	task   ClaudeTask
	offset int64
}

// ClaudeTaskReader 只由本轮融合的后台轮询使用。文件存在本身不是任务仍在执行的证据。
type ClaudeTaskReader struct {
	active map[string]claudeLookup
	rows   map[string]int // 侧边栏里在跑的行（名称）→ 连着几拍不写「运行中」了
}

var claudeOutput = regexp.MustCompile(`^([^/]+)/([a-zA-Z0-9_-]{1,64})/tasks/([a-zA-Z0-9_-]{1,64})\.output$`)

// 只查标准输出/错误指向的文件路径，不打开输出文件。macOS sys/proc_info.h
// PROC_PIDFDVNODEPATHINFO，vnode_fdinfowithpath.pvip.vip_path 位于偏移 176。
func claudeTaskFile(pid int32, prefix string) string {
	var buf [1200]byte
	for _, fd := range []int32{1, 2} {
		if procPidfdinfo(pid, fd, 2, unsafe.Pointer(&buf[0]), int32(len(buf))) != int32(len(buf)) {
			continue
		}
		path, _, _ := bytes.Cut(buf[176:], []byte{0})
		if name, ok := strings.CutPrefix(string(path), prefix); ok && claudeOutput.MatchString(name) {
			return name
		}
	}
	return ""
}

func (r *ClaudeTaskReader) activeTasks(home string, pid int32) []ClaudeTask {
	loadProc()
	if procPidfdinfo == nil {
		return nil
	}
	prefix := "/private/tmp/claude-" + strconv.Itoa(os.Getuid()) + "/"
	next := make(map[string]claudeLookup)
	var out []ClaudeTask
	for _, p := range ProcTable().Tree(pid, 512)[1:] {
		name := claudeTaskFile(p, prefix)
		if name == "" {
			continue
		}
		if _, seen := next[name]; seen {
			continue
		}
		x := r.active[name]
		if x.task.Name == "" {
			parts := claudeOutput.FindStringSubmatch(name)
			if parts[1] == "." || parts[1] == ".." {
				continue
			}
			file, err := os.OpenInRoot(filepath.Join(home, ".claude", "projects"), filepath.Join(parts[1], parts[2]+".jsonl"))
			if err != nil {
				continue
			}
			x.task.Name, x.offset = claudeTaskName(file, parts[2], parts[3], x.offset)
			file.Close()
			if x.task.Name != "" {
				ms := ProcessStartMs(p)
				if ms <= 0 || claudeTaskFile(p, prefix) != name {
					continue
				}
				x.task.Started = time.UnixMilli(ms)
				x.task.Service = isClaudeService(x.task.Name)
			}
		}
		next[name] = x
		if x.task.Name != "" {
			out = append(out, x.task)
		}
	}
	r.active = next
	slices.SortFunc(out, func(a, b ClaudeTask) int { return a.Started.Compare(b.Started) })
	return out
}

// 前台命令也会临时持有 .output。必须有同一会话的后台任务回执，并按工具调用关联到描述。
// 只在首次发现时向前查找，尚未转入后台的任务以后只检查新追加的记录。
func claudeTaskName(f *os.File, session, id string, off int64) (string, int64) {
	st, err := f.Stat()
	if err != nil || !st.Mode().IsRegular() {
		return "", off
	}
	end := st.Size()
	if end == off {
		return "", off
	}
	if off > end {
		off = 0
	}
	marker := []byte(`"backgroundTaskId":"` + id + `"`)
	const chunk = 256 << 10
	buf := make([]byte, chunk+len(marker))
	start := max(0, off-chunk/2, end-(32<<20))
	for pos := end; pos > start; {
		pos = max(start, pos-chunk)
		n, _ := f.ReadAt(buf, pos)
		i := bytes.LastIndex(buf[:n], marker)
		if i < 0 {
			continue
		}
		n, _ = f.ReadAt(buf, max(0, pos+int64(i)-chunk/2))
		return claudeTaskDescription(buf[:n], session, id), end
	}
	return "", end
}

func claudeTaskDescription(data []byte, session, id string) string {
	assistantID, toolID := "", ""
	for line := range bytes.SplitSeq(data, []byte{'\n'}) {
		if !bytes.Contains(line, []byte(id)) || !bytes.Contains(line, []byte(`"backgroundTaskId"`)) {
			continue
		}
		var link struct {
			Type, SessionID, SourceToolAssistantUUID string
			ToolUseResult                            struct{ BackgroundTaskID string }
			Message                                  struct {
				Content []struct {
					Type   string
					ToolID string `json:"tool_use_id"`
				}
			}
		}
		if json.Unmarshal(line, &link) != nil || link.Type != "user" || link.SessionID != session || link.ToolUseResult.BackgroundTaskID != id {
			continue
		}
		for _, part := range link.Message.Content {
			if part.Type == "tool_result" {
				// 一条记录有多个结果时，不猜是哪一个。
				if toolID != "" {
					return ""
				}
				assistantID, toolID = link.SourceToolAssistantUUID, part.ToolID
			}
		}
		break
	}
	if assistantID == "" || toolID == "" {
		return ""
	}
	for line := range bytes.SplitSeq(data, []byte{'\n'}) {
		if !bytes.Contains(line, []byte(assistantID)) {
			continue
		}
		var call struct {
			UUID, SessionID, Type string
			Message               struct {
				Content []struct {
					Type, Name, ID string
					Input          struct{ Description string }
				}
			}
		}
		if json.Unmarshal(line, &call) != nil || call.Type != "assistant" || call.UUID != assistantID || call.SessionID != session {
			continue
		}
		for _, tool := range call.Message.Content {
			if tool.ID == toolID && tool.Type == "tool_use" && tool.Name == "Bash" {
				return strings.Join(strings.Fields(tool.Input.Description), " ")
			}
		}
	}
	return ""
}
