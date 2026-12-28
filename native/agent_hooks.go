package main

import (
	"bytes"
	"cmp"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strconv"
	"strings"
)

// 把「往事件文件里记一行」的钩子接进 Claude Code / Codex 的配置（fusion_agent.go 读这个文件）。
//
// 只在用户在设置里点「接入 / 移除」时动他们的配置文件，而且：
//   - 按字节插入 / 删除自己的那几组，文件里别的内容、键的顺序、缩进一个字节不动（整个重新序列化会把 80KB 的配置重排一遍）
//   - 改之前留一份 <文件>.toskr-backup；改完的内容先验是合法 JSON 才落盘；写临时文件再改名
//   - 自己的组靠命令里的事件文件名认（agentEventsName），移除时只删这些
//
// 钩子命令做的事：从输入里只取会话号，往事件文件追加 `<来源> <事件> <父进程号> <会话号>`，不往标准输出写任何东西
// （Claude Code 会把某些钩子的标准输出放进对话），总是成功退出，后台跑（async）不拖慢对方。

type agentKind struct {
	id, name string
	file     func() string     // 配置文件
	events   [][2]string       // 钩子事件 → 记成什么
	matcher  map[string]string // 这些事件要带的 matcher
	async    bool
	timeout  int    // 钩子超时写进配置的值；0 = 5（Claude Code / Codex 按秒计），Gemini CLI 按毫秒计
	needFile bool   // 配置文件本身在才算装了（默认看它所在的目录）
	note     string // 接入后还要用户做的事
}

var agentHome = func() string { h, _ := os.UserHomeDir(); return h } // 测试替换

var agentKinds = []agentKind{
	{id: "claude", name: "Claude Code",
		file: func() string { return filepath.Join(agentHome(), ".claude", "settings.json") },
		events: [][2]string{
			// 「用工具之前」只接提问、交计划这两个工具（那一刻就是在等用户）。别的工具不接：它和紧跟着的「请求批准」
			// 都在后台跑、先后不保证，「运行中」落在「等确认」后面的话轨道上就错了；在跑这件事「提交提示词」「工具用完」已经报了
			{"SessionStart", "idle"}, {"UserPromptSubmit", "run"}, {"PreToolUse", "ask"}, {"PostToolUse", "run"}, {"PostToolUseFailure", "run"},
			{"PermissionRequest", "ask"}, {"Elicitation", "ask"}, {"ElicitationResult", "run"},
			{"Stop", "done"}, {"StopFailure", "fail"}, {"Interrupt", "idle"}, {"SessionEnd", "end"},
		},
		matcher: map[string]string{"PreToolUse": "AskUserQuestion|ExitPlanMode", "PostToolUse": "*", "PostToolUseFailure": "*", "PermissionRequest": "*", "Elicitation": "*", "ElicitationResult": "*"},
		async:   true},
	{id: "codex", name: "Codex",
		file: func() string { return filepath.Join(agentHome(), ".codex", "hooks.json") },
		events: [][2]string{
			{"SessionStart", "idle"}, {"UserPromptSubmit", "run"}, {"PostToolUse", "run"},
			{"PermissionRequest", "ask"}, {"Stop", "done"}, {"Interrupt", "idle"}, {"SessionEnd", "end"},
		},
		async: true,
		note:  "在 Codex 里运行 /hooks 审核，再发一句话"},
	// Gemini CLI（~/.gemini/settings.json）的钩子和上面两个是同一个形状：hooks.<事件> 下一组组，组里 type / command / timeout。
	// 不同的三处：超时按毫秒；没有后台执行这一项（钩子是同步跑的，所以命令必须快、不能有输出——有输出会被当成消息显示给用户）；
	// 等用户只有「通知」一个事件（工具要批准、提问、交计划都走它），答完没有事件，靠随后的「工具用完」回到运行中。
	// 钩子的父进程是它真正干活的那个 node 进程，比终端里启动的那个低一层；归属按进程树往上找，不受影响。
	{id: "gemini", name: "Gemini CLI",
		file: func() string { return filepath.Join(agentHome(), ".gemini", "settings.json") },
		events: [][2]string{
			{"SessionStart", "idle"}, {"BeforeAgent", "run"}, {"AfterTool", "run"},
			{"Notification", "ask"}, {"AfterAgent", "done"}, {"SessionEnd", "end"},
		},
		timeout: 5000,
		// ~/.gemini 这个目录 Antigravity 等别的工具也用：只有目录不算装了 Gemini CLI
		needFile: true},
}

func agentKindOf(id string) *agentKind {
	for i := range agentKinds {
		if agentKinds[i].id == id {
			return &agentKinds[i]
		}
	}
	return nil
}

// agentHookCommand：记一行事件的命令。会话号取输入里第一个 "session_id"（最外层的那个排在最前；
// 工具参数里碰巧也有同名字段的话排在后面，字符串里的引号是转义过的、不会匹配）。
func agentHookCommand(agent, event string) string {
	file := "'" + strings.ReplaceAll(agentEventsFile(), "'", `'\''`) + "'"
	return fmt.Sprintf(`f=%s; [ -d "${f%%/*}" ] || exit 0; s=$(grep -o '"session_id" *: *"[A-Za-z0-9_-]\{1,64\}"' | head -1 | sed 's/.*"\([^"]*\)"$/\1/'); printf '%%s %%s %%s %%s\n' %s %s "$PPID" "$s" >> "$f"; exit 0`, file, agent, event)
}

// group：这个事件要插进配置的那一组，缩进到数组元素的位置（6 个空格）。
func (k *agentKind) group(hookEvent, event string) string {
	cmd, _ := json.Marshal(agentHookCommand(k.id, event))
	var b strings.Builder
	b.WriteString("{\n")
	if m := k.matcher[hookEvent]; m != "" {
		b.WriteString("        \"matcher\": \"" + m + "\",\n")
	}
	b.WriteString("        \"hooks\": [\n          {\n            \"type\": \"command\",\n            \"command\": ")
	b.Write(cmd)
	if k.async {
		b.WriteString(",\n            \"async\": true")
	}
	b.WriteString(",\n            \"timeout\": " + strconv.Itoa(cmp.Or(k.timeout, 5)) + "\n          }\n        ]\n      }")
	return b.String()
}

// —— 按字节改 JSON ——

type jsonSpan struct{ key, s, e int } // 值在 [s,e)；key 是这一项开头（对象里是键的引号，数组里等于 s）

var errAgentShape = errors.New("配置文件的结构不是预期的样子")

// jsonItems：raw 是一个对象或数组，返回各项的名字（数组为空串）与位置。
func jsonItems(raw []byte, open byte) (names []string, spans []jsonSpan, err error) {
	dec := json.NewDecoder(bytes.NewReader(raw))
	if t, err := dec.Token(); err != nil || t != json.Delim(open) {
		return nil, nil, errAgentShape
	}
	for dec.More() {
		prev := int(dec.InputOffset())
		name := ""
		if open == '{' {
			t, err := dec.Token()
			if err != nil {
				return nil, nil, err
			}
			name, _ = t.(string)
		}
		var v json.RawMessage
		if err := dec.Decode(&v); err != nil {
			return nil, nil, err
		}
		e := int(dec.InputOffset())
		s := e - len(v)
		if s < prev || !bytes.Equal(raw[s:e], v) {
			return nil, nil, errAgentShape
		}
		key := s
		if open == '{' {
			q := bytes.IndexByte(raw[prev:s], '"')
			if q < 0 {
				return nil, nil, errAgentShape
			}
			key = prev + q
		}
		names, spans = append(names, name), append(spans, jsonSpan{key, s, e})
	}
	return names, spans, nil
}

func jsonSplice(data []byte, s, e int, with string) []byte {
	out := make([]byte, 0, len(data)-(e-s)+len(with))
	out = append(out, data[:s]...)
	out = append(out, with...)
	return append(out, data[e:]...)
}

// jsonDrop：删掉容器里第 i 项，连同它和邻居之间的那个逗号。base 是容器在 data 里的起点。
func jsonDrop(data []byte, base int, spans []jsonSpan, i int) []byte {
	switch {
	case i > 0:
		return jsonSplice(data, base+spans[i-1].e, base+spans[i].e, "")
	case len(spans) > 1:
		return jsonSplice(data, base+spans[0].key, base+spans[1].key, "")
	}
	return jsonSplice(data, base+spans[0].key, base+spans[0].e, "")
}

// jsonAdd：往容器末尾加一项（item 已经是「"键": 值」或一个值）。容器是 data[s:e]，ind 是项的缩进。
func jsonAdd(data []byte, s, e int, spans []jsonSpan, item, ind string) []byte {
	if len(spans) == 0 {
		closeInd := ind[:max(0, len(ind)-2)]
		return jsonSplice(data, s+1, e-1, "\n"+ind+item+"\n"+closeInd)
	}
	at := s + spans[len(spans)-1].e
	return jsonSplice(data, at, at, ",\n"+ind+item)
}

func jsonKey(names []string, key string) int {
	for i, n := range names {
		if n == key {
			return i
		}
	}
	return -1
}

// agentHooksAt：配置里 hooks 对象的位置和各事件；没有 hooks 时 ok=false。
func agentHooksAt(data []byte) (hs jsonSpan, events []string, spans []jsonSpan, ok bool, err error) {
	top := bytes.IndexByte(data, '{')
	if top < 0 {
		return hs, nil, nil, false, errAgentShape
	}
	names, tops, err := jsonItems(data, '{')
	if err != nil {
		return hs, nil, nil, false, err
	}
	i := jsonKey(names, "hooks")
	if i < 0 {
		return hs, nil, nil, false, nil
	}
	hs = tops[i]
	events, spans, err = jsonItems(data[hs.s:hs.e], '{')
	return hs, events, spans, err == nil, err
}

var agentMark = []byte(agentEventsName)

// agentStrip：删掉配置里所有自己的组；某个事件因此空了就连事件一起删。
func agentStrip(data []byte) ([]byte, int, error) {
	n := 0
	for {
		hs, events, spans, ok, err := agentHooksAt(data)
		if err != nil {
			return nil, 0, err
		}
		hit := false
		for i := 0; ok && i < len(events) && !hit; i++ {
			as, ae := hs.s+spans[i].s, hs.s+spans[i].e
			_, groups, err := jsonItems(data[as:ae], '[')
			if err != nil {
				return nil, 0, err
			}
			for j, g := range groups {
				if !bytes.Contains(data[as+g.s:as+g.e], agentMark) {
					continue
				}
				if len(groups) == 1 {
					data = jsonDrop(data, hs.s, spans, i)
				} else {
					data = jsonDrop(data, as, groups, j)
				}
				hit, n = true, n+1
				break
			}
		}
		if !hit {
			return data, n, nil
		}
	}
}

// agentWeave：把这个工具的各组钩子插进配置（先删掉旧的自己的组）。data 为空 = 文件不存在，从空对象起。
func (k *agentKind) weave(data []byte) ([]byte, error) {
	if len(bytes.TrimSpace(data)) == 0 {
		data = []byte("{}\n")
	}
	data, _, err := agentStrip(data)
	if err != nil {
		return nil, err
	}
	for _, ev := range k.events {
		hs, events, spans, ok, err := agentHooksAt(data)
		if err != nil {
			return nil, err
		}
		if !ok {
			top := bytes.IndexByte(data, '{')
			_, tops, _ := jsonItems(data, '{')
			data = jsonAdd(data, top, bytes.LastIndexByte(data, '}')+1, tops, `"hooks": {}`, "  ")
			if hs, events, spans, ok, err = agentHooksAt(data); err != nil || !ok {
				return nil, errAgentShape
			}
		}
		i := jsonKey(events, ev[0])
		if i < 0 {
			data = jsonAdd(data, hs.s, hs.e, spans, `"`+ev[0]+`": []`, "    ")
			if hs, events, spans, _, err = agentHooksAt(data); err != nil {
				return nil, err
			}
			if i = jsonKey(events, ev[0]); i < 0 {
				return nil, errAgentShape
			}
		}
		as, ae := hs.s+spans[i].s, hs.s+spans[i].e
		_, groups, err := jsonItems(data[as:ae], '[')
		if err != nil {
			return nil, err
		}
		data = jsonAdd(data, as, ae, groups, k.group(ev[0], ev[1]), "      ")
	}
	if !json.Valid(data) {
		return nil, errAgentShape
	}
	return data, nil
}

// —— 状态、接入、移除 ——

const (
	agentAbsent = iota // 没装这个工具
	agentOff           // 没接入
	agentStale         // 接过，但和现在要接的不一样（少了事件、文件位置变了）
	agentOn            // 配置已写好；收到过上报没有另看 agentHeard
)

// probe：凭什么认它装了——配置所在的目录，needFile 时是配置文件本身。
func (k *agentKind) probe() string {
	if k.needFile {
		return k.file()
	}
	return filepath.Dir(k.file())
}

// state：这个工具现在的接入情况。
func (k *agentKind) state() int {
	path := k.file()
	if _, err := os.Stat(k.probe()); err != nil {
		return agentAbsent
	}
	data, err := os.ReadFile(path)
	if err != nil || !bytes.Contains(data, agentMark) {
		return agentOff
	}
	have := agentStrings(data)
	for _, ev := range k.events {
		if !have[agentHookCommand(k.id, ev[1])] {
			return agentStale
		}
	}
	return agentOn
}

// hooked：接入着，旧版也算（少几种事件，别的照常报）。
func (k *agentKind) hooked() bool { return k.state() >= agentStale }

// agentStrings：配置里所有字符串值，按 JSON 解码后比——别的工具重写配置时换了转义（如 Swift 把 / 写成 \/）也认得出。
func agentStrings(data []byte) map[string]bool {
	var v any
	_ = json.Unmarshal(data, &v)
	have := map[string]bool{}
	var walk func(any)
	walk = func(v any) {
		switch v := v.(type) {
		case string:
			have[v] = true
		case map[string]any:
			for _, x := range v {
				walk(x)
			}
		case []any:
			for _, x := range v {
				walk(x)
			}
		}
	}
	walk(v)
	return have
}

// agentRewrite：读配置、改、留备份、落盘。配置是符号链接时改它指向的文件。
func agentRewrite(path string, change func([]byte) ([]byte, error)) error {
	if real, err := filepath.EvalSymlinks(path); err == nil {
		path = real
	}
	old, err := os.ReadFile(path)
	if err != nil && !os.IsNotExist(err) {
		return err
	}
	mode := os.FileMode(0o600)
	if fi, err := os.Stat(path); err == nil {
		mode = fi.Mode().Perm()
	}
	if len(bytes.TrimSpace(old)) > 0 && !json.Valid(old) {
		return errors.New("配置文件不是合法的 JSON，没有改动")
	}
	next, err := change(old)
	if err != nil {
		return err
	}
	if bytes.Equal(next, old) {
		return nil
	}
	if len(old) > 0 {
		if err := os.WriteFile(path+".toskr-backup", old, mode); err != nil {
			return err
		}
	}
	tmp := path + ".toskr-tmp"
	if err := os.WriteFile(tmp, next, mode); err != nil {
		return err
	}
	return os.Rename(tmp, path)
}

// wrote：接入改了哪个文件、备份在哪，给胶囊的悬停说明。
func (k *agentKind) wrote() string {
	path := k.file()
	if real, err := filepath.EvalSymlinks(path); err == nil {
		path = real
	}
	tip := trAs("已写入 ", "Written to ") + shortHome(path)
	if _, err := os.Stat(path + ".toskr-backup"); err == nil {
		tip += trAs("，原文件备份在旁边的 ", ". The original is next to it as ") + filepath.Base(path) + ".toskr-backup"
	}
	return tip
}

func (k *agentKind) install() error { return agentRewrite(k.file(), k.weave) }

func (k *agentKind) remove() error {
	return agentRewrite(k.file(), func(data []byte) ([]byte, error) {
		if len(bytes.TrimSpace(data)) == 0 {
			return data, nil
		}
		out, _, err := agentStrip(data)
		return out, err
	})
}
