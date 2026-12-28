package main

import (
	"bytes"
	"cmp"
	"encoding/json"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
)

// 用户已有的配置：别的工具的钩子、别的键、不整齐的空白。接入 / 移除只动自己的那几组。
const agentFixture = `{
  "env": {"A": "1"},
  "hooks": {
    "Stop": [
      {"hooks": [{"type": "command", "command": "other-tool stop"}]}
    ],
    "PreToolUse": [
      { "matcher": "Bash",   "hooks": [ { "type": "command", "command": "rtk hook" } ] },
      { "matcher": "*", "hooks": [{"type": "command", "command": "echo \"x\" {[ ]}"}] }
    ]
  },
  "zeta": [1, 2,   3]
}
`

func agentTestHome(t *testing.T) string {
	t.Helper()
	home := t.TempDir()
	oldHome, oldFile := agentHome, agentEventsFile
	agentHome = func() string { return home }
	agentEventsFile = func() string { return filepath.Join(home, "App Support", "it's", agentEventsName) }
	agentStateCache.v = nil
	t.Cleanup(func() { agentHome, agentEventsFile, agentStateCache.v = oldHome, oldFile, nil })
	return home
}

func TestAgentHooksWeaveAndStrip(t *testing.T) {
	agentTestHome(t)
	for _, k := range agentKinds {
		for name, src := range map[string]string{"已有配置": agentFixture, "空对象": "{}\n", "没有文件": "", "没有 hooks": "{\n  \"a\": 1\n}\n", "空 hooks": `{"hooks": {}}`} {
			out, err := k.weave([]byte(src))
			if err != nil {
				t.Fatalf("%s/%s: %v", k.id, name, err)
			}
			var doc struct {
				Hooks map[string][]struct {
					Matcher string `json:"matcher"`
					Hooks   []struct {
						Type, Command string
						Async         bool
						Timeout       int
					} `json:"hooks"`
				} `json:"hooks"`
			}
			if err := json.Unmarshal(out, &doc); err != nil {
				t.Fatalf("%s/%s: 接入后不是合法 JSON: %v\n%s", k.id, name, err, out)
			}
			for _, ev := range k.events {
				groups := doc.Hooks[ev[0]]
				if len(groups) == 0 {
					t.Fatalf("%s/%s: 少了 %s", k.id, name, ev[0])
				}
				g := groups[len(groups)-1]
				if len(g.Hooks) != 1 || g.Hooks[0].Command != agentHookCommand(k.id, ev[1]) || g.Hooks[0].Type != "command" || g.Hooks[0].Async != k.async || g.Hooks[0].Timeout != cmp.Or(k.timeout, 5) {
					t.Fatalf("%s/%s: %s 的组不对 %+v", k.id, name, ev[0], g)
				}
			}
			if name == "已有配置" {
				// 原来的内容一个字节不少：每一行都还在，顺序不变
				rest := string(out)
				for _, line := range strings.Split(strings.TrimSpace(agentFixture), "\n") {
					i := strings.Index(rest, strings.TrimRight(line, ","))
					if i < 0 {
						t.Fatalf("%s: 原有的一行不见了或顺序变了：%q\n%s", k.id, line, out)
					}
					rest = rest[i:]
				}
				pre := 2
				if k.id == "claude" {
					pre = 3
				}
				stop := 2
				if k.id == "gemini" { // Gemini 的事件名不同，原有的 PreToolUse / Stop 两个事件它都不碰
					pre, stop = 2, 1
				}
				if len(doc.Hooks["PreToolUse"]) != pre || len(doc.Hooks["Stop"]) != stop {
					t.Fatalf("%s: 原有的组数变了 %d %d", k.id, len(doc.Hooks["PreToolUse"]), len(doc.Hooks["Stop"]))
				}
			}
			again, err := k.weave(out) // 再接一次不重复
			if err != nil || !bytes.Equal(again, out) {
				t.Fatalf("%s/%s: 重复接入结果变了（err=%v）", k.id, name, err)
			}
			back, n, err := agentStrip(out)
			if err != nil || n != len(k.events) || bytes.Contains(back, agentMark) || !json.Valid(back) {
				t.Fatalf("%s/%s: 移除 n=%d err=%v\n%s", k.id, name, n, err, back)
			}
			if name == "已有配置" && string(back) != agentFixture {
				t.Fatalf("%s: 接入再移除应与原文件逐字节相同\n%s", k.id, back)
			}
		}
	}
	// 「用工具之前」只接提问、交计划两个工具；Codex 不接这个事件
	out, _ := agentKindOf("claude").weave(nil)
	if !bytes.Contains(out, []byte(`"matcher": "AskUserQuestion|ExitPlanMode"`)) || bytes.Count(out, []byte(`"PreToolUse"`)) != 1 {
		t.Fatalf("PreToolUse 应只匹配提问、交计划：\n%s", out)
	}
	if out, _ := agentKindOf("codex").weave(nil); bytes.Contains(out, []byte("PreToolUse")) {
		t.Fatal("Codex 不接 PreToolUse")
	}
	// Gemini CLI：超时按毫秒，没有后台执行这一项（多写一个它不认识的键没有意义），不带 matcher
	out, _ = agentKindOf("gemini").weave(nil)
	if !bytes.Contains(out, []byte(`"timeout": 5000`)) || bytes.Contains(out, []byte("async")) || bytes.Contains(out, []byte("matcher")) {
		t.Fatalf("Gemini 的组应是毫秒超时、不带 async 和 matcher：\n%s", out)
	}
	for _, ev := range []string{"BeforeAgent", "AfterAgent", "AfterTool", "Notification", "SessionStart", "SessionEnd"} {
		if bytes.Count(out, []byte(`"`+ev+`"`)) != 1 {
			t.Fatalf("Gemini 应接 %s：\n%s", ev, out)
		}
	}
	if _, err := agentKinds[0].weave([]byte(`{"hooks": []}`)); err == nil {
		t.Fatal("hooks 不是对象时应拒绝")
	}
	if _, err := agentKinds[0].weave([]byte(`{"hooks": {"Stop": {}}}`)); err == nil {
		t.Fatal("事件不是数组时应拒绝")
	}
}

func TestAgentHooksInstallRemove(t *testing.T) {
	home := agentTestHome(t)
	k := agentKindOf("claude")
	if k.state() != agentAbsent {
		t.Fatal("没有 .claude 目录应算没装")
	}
	_ = os.MkdirAll(filepath.Join(home, ".claude"), 0o755)
	if k.state() != agentOff {
		t.Fatal("有目录没接入")
	}
	path := k.file()
	_ = os.WriteFile(path, []byte(agentFixture), 0o640)
	if err := k.install(); err != nil {
		t.Fatal(err)
	}
	if k.state() != agentOn {
		t.Fatal("接入后应为已接入")
	}
	if b, _ := os.ReadFile(path + ".toskr-backup"); string(b) != agentFixture {
		t.Fatal("备份应是改之前的内容")
	}
	if fi, _ := os.Stat(path); fi.Mode().Perm() != 0o640 {
		t.Fatalf("权限变了 %v", fi.Mode().Perm())
	}
	// 事件文件的位置变了（换了身份）：算过期，重新接入后只有新的
	agentEventsFile = func() string { return filepath.Join(home, "other", agentEventsName) }
	if k.state() != agentStale {
		t.Fatal("位置变了应算过期")
	}
	if err := k.install(); err != nil || k.state() != agentOn {
		t.Fatalf("重新接入 err=%v", err)
	}
	if b, _ := os.ReadFile(path); bytes.Count(b, agentMark) != len(k.events) {
		t.Fatalf("重新接入后自己的组应正好 %d 个", len(k.events))
	}
	if err := k.remove(); err != nil || k.state() != agentOff {
		t.Fatalf("移除 err=%v", err)
	}
	if b, _ := os.ReadFile(path); string(b) != agentFixture {
		t.Fatalf("移除后应与原文件相同\n%s", b)
	}
	_ = os.WriteFile(path, []byte("{ not json"), 0o600)
	if err := k.install(); err == nil {
		t.Fatal("配置不是合法 JSON 时不应改")
	}
	if b, _ := os.ReadFile(path); string(b) != "{ not json" {
		t.Fatal("拒绝时文件不应被动")
	}
}

// 别的工具重写配置（Swift JSONSerialization：斜杠转义成 \/、<>& 不转义），钩子还是那几条：仍算已接入。
// 12-17 实机：~/.codex/hooks.json 被这样重写后 Codex 被判过期，桌面任务核对跟着停了，轨道一直显示空闲。
func TestAgentHooksStateAfterRewrite(t *testing.T) {
	home := agentTestHome(t)
	k := agentKindOf("codex")
	_ = os.MkdirAll(filepath.Join(home, ".codex"), 0o755)
	if err := k.install(); err != nil {
		t.Fatal(err)
	}
	var v any
	b, _ := os.ReadFile(k.file())
	if err := json.Unmarshal(b, &v); err != nil {
		t.Fatal(err)
	}
	var out bytes.Buffer
	enc := json.NewEncoder(&out)
	enc.SetEscapeHTML(false)
	enc.SetIndent("", "  ")
	_ = enc.Encode(v)
	_ = os.WriteFile(k.file(), bytes.ReplaceAll(out.Bytes(), []byte("/"), []byte(`\/`)), 0o600)
	if st := k.state(); st != agentOn {
		t.Fatalf("内容等价的重写应仍算已接入：%d", st)
	}
	agentEventsFile = func() string { return filepath.Join(home, "other", agentEventsName) }
	if k.state() != agentStale {
		t.Fatal("事件文件位置变了仍应算过期")
	}
}

// 钩子命令真的跑一遍：只往事件文件追加一行（来源、事件、父进程号、会话号），不往标准输出写，输入里别的内容不落盘。
func TestAgentHookCommandRuns(t *testing.T) {
	home := agentTestHome(t)
	_ = os.MkdirAll(filepath.Dir(agentEventsFile()), 0o755)
	run := func(agent, hookEvent, event, stdin string) string {
		cmd := exec.Command("sh", "-c", agentHookCommand(agent, event))
		cmd.Stdin = strings.NewReader(stdin)
		out, err := cmd.CombinedOutput()
		if err != nil || len(out) != 0 {
			t.Fatalf("%s %s: err=%v 输出=%q", agent, hookEvent, err, out)
		}
		b, _ := os.ReadFile(agentEventsFile())
		lines := strings.Split(strings.TrimSpace(string(b)), "\n")
		return lines[len(lines)-1]
	}
	me := os.Getpid()
	in := `{"session_id":"78ae0d7e-1111-2222","cwd":"/secret/dir","prompt":"机密 \"session_id\":\"fake\"","tool_name":"Bash","tool_input":{"session_id":"inner"}}`
	for _, c := range []struct{ agent, hook, ev, stdin, want string }{
		{"claude", "UserPromptSubmit", "run", in, "claude run %d 78ae0d7e-1111-2222"},
		{"claude", "PostToolUse", "run", `{"prompt":"\"session_id\":\"fake\"","session_id" : "abc","tool_input":{"session_id":"inner"}}`, "claude run %d abc"},
		{"claude", "PreToolUse", "ask", `{"session_id": "abc","tool_name":"AskUserQuestion"}`, "claude ask %d abc"},
		{"codex", "Stop", "done", "{\n  \"session_id\": \"019a-bc\",\n  \"cwd\": \"/x\"\n}", "codex done %d 019a-bc"},
		{"codex", "SessionEnd", "end", `{}`, "codex end %d"},
		// Gemini CLI 的输入：公共字段在前，工具的输出在后（里面碰巧有同名字段也不取）
		{"gemini", "Notification", "ask", `{"session_id":"g-1","transcript_path":"/secret/dir/t.json","cwd":"/secret/dir","hook_event_name":"Notification","timestamp":"2026-12-13T21:00:00Z","notification_type":"ToolPermission","details":{"type":"ask_user"}}`, "gemini ask %d g-1"},
		{"gemini", "AfterTool", "run", `{"session_id":"g-1","hook_event_name":"AfterTool","tool_name":"run_shell_command","tool_response":{"llmContent":"\"session_id\":\"fake\""}}`, "gemini run %d g-1"},
	} {
		got := run(c.agent, c.hook, c.ev, c.stdin)
		want := strings.TrimSpace(strings.Replace(c.want, "%d", itoa(me), 1))
		if strings.TrimSpace(got) != want {
			t.Fatalf("%s %s: 记了 %q，应为 %q", c.agent, c.hook, got, want)
		}
	}
	if b, _ := os.ReadFile(agentEventsFile()); bytes.Contains(b, []byte("secret")) || bytes.Contains(b, []byte("机密")) {
		t.Fatal("事件文件里不应有输入的其他内容")
	}
	// 数据目录不在（应用卸了）：什么都不做，不报错、不建文件
	agentEventsFile = func() string { return filepath.Join(home, "gone", agentEventsName) }
	cmd := exec.Command("sh", "-c", agentHookCommand("claude", "done"))
	cmd.Stdin = strings.NewReader(in)
	if out, err := cmd.CombinedOutput(); err != nil || len(out) != 0 {
		t.Fatalf("目录不在时 err=%v 输出=%q", err, out)
	}
	if _, err := os.Stat(filepath.Join(home, "gone")); err == nil {
		t.Fatal("不应建目录")
	}
}

// 设置 › 窗口与外观 › 融合：每个工具一行，接入情况在行右侧——没装是「未安装」胶囊、没接是「接入」按钮，
// 点「接入」改它的配置、行右变成「已接入」+「移除」；行上不写配置路径。
func TestAgentHookSettings(t *testing.T) {
	for _, dark := range []bool{false, true} {
		home := agentTestHome(t)
		_ = os.MkdirAll(filepath.Join(home, ".claude"), 0o755)
		_ = os.WriteFile(agentKindOf("claude").file(), []byte(agentFixture), 0o600)
		a, _ := testApp(t)
		a.openSettingsState()
		a.setJump = "融合"
		set := ui.NewTester(a.settingsView, 1040, 760)
		set.SetDark(dark)
		frame := func() { set.Frame(); set.Advance(time.Second); set.Frame() }
		shot := func(name string) {
			if dir := os.Getenv("TOSKR_SHOT_DIR"); dir != "" {
				save(t, filepath.Join(dir, name+"-"+map[bool]string{false: "light", true: "dark"}[dark]+".png"), set.Image())
			}
		}
		frame()
		for _, want := range []string{"应用状态", "Claude Code", "Codex", "未安装", "接入"} {
			if _, ok := set.Find(want); !ok {
				t.Fatalf("设置页应有 %q", want)
			}
		}
		if _, ok := set.Find("移除"); ok {
			t.Fatal("都没接入时不应有「移除」")
		}
		if set.HasText("~/.") || set.HasText("未接入") {
			t.Fatalf("状态只用行右侧的胶囊 / 按钮表达，不写路径：%v", set.Texts())
		}
		name, _ := set.Find("Claude Code")
		if b, _ := set.Find("接入"); b.X < name.X+200 || b.Y > name.Y+name.H || b.Y+b.H < name.Y {
			t.Fatalf("「接入」应在 Claude Code 行右侧：%v %v", name, b)
		}
		shot("set-agent-off")
		if err := set.Click("接入"); err != nil {
			t.Fatal(err)
		}
		frame()
		if agentKindOf("claude").state() != agentOn || !strings.Contains(a.hudText, "Claude Code") {
			t.Fatalf("点接入后应已接入，气泡 %q", a.hudText)
		}
		if _, ok := set.Find("等第一次上报"); !ok || set.HasText("已接入") {
			t.Fatal("还没收到过事件，不该写已接入", set.Texts())
		}
		shot("set-agent-wait")
		if err := os.MkdirAll(filepath.Dir(agentEventsFile()), 0o755); err != nil {
			t.Fatal(err)
		}
		_ = os.WriteFile(agentEventsFile(), []byte("claude run 700 s1\n"), 0o600)
		agentStateCache.v = nil
		frame()
		if _, ok := set.Find("已接入"); !ok || set.HasText("等第一次上报") {
			t.Fatal("收到第一条事件后应写已接入", set.Texts())
		}
		shot("set-agent-on")
		if err := set.Click("移除"); err != nil {
			t.Fatal(err)
		}
		frame()
		if b, _ := os.ReadFile(agentKindOf("claude").file()); string(b) != agentFixture {
			t.Fatal("点移除后配置应与原来相同")
		}
		_ = os.WriteFile(agentKindOf("claude").file(), []byte("{ bad"), 0o600) // 配置坏了：不改，气泡报出来
		if err := set.Click("接入"); err != nil {
			t.Fatal(err)
		}
		if a.hudKind != "warn" {
			t.Fatalf("配置不是合法 JSON 时应报警告，实际 %q %q", a.hudKind, a.hudText)
		}
	}
}

// 真的进程树：会话进程是停靠应用的子孙就归它（钩子的父进程 → 终端 / 桌面应用）。
func TestFuseOwnersRealTree(t *testing.T) {
	cmd := exec.Command("sh", "-c", "sleep 20 & wait")
	if err := cmd.Start(); err != nil {
		t.Skip(err)
	}
	defer func() { _ = cmd.Process.Kill() }()
	time.Sleep(200 * time.Millisecond)
	child := int32(cmd.Process.Pid)
	owner, dead := fuseOwners([]int32{child, 1 << 30}, []int32{int32(os.Getpid())}, nil)
	if owner[child] != int32(os.Getpid()) || len(dead) != 1 {
		t.Fatalf("子进程应归到本进程，不存在的进程应报不在：%v %v", owner, dead)
	}
}

// 开发用：按真实的事件文件位置生成一份只有 Toskr 钩子的配置，给 `claude --settings` 实机核对（TOSKR_HOOK_DUMP=<目录>）。
func TestAgentHookDump(t *testing.T) {
	dir := os.Getenv("TOSKR_HOOK_DUMP")
	if dir == "" {
		t.Skip("set TOSKR_HOOK_DUMP")
	}
	if f := os.Getenv("TOSKR_HOOK_EVENTS"); f != "" { // 测试身份的数据目录不是迭代版的：实机核对时指到真的那个
		old := agentEventsFile
		agentEventsFile = func() string { return f }
		defer func() { agentEventsFile = old }()
	}
	for i := range agentKinds {
		out, err := agentKinds[i].weave(nil)
		if err != nil {
			t.Fatal(err)
		}
		_ = os.WriteFile(filepath.Join(dir, agentKinds[i].id+"-hooks.json"), out, 0o600)
	}
	t.Log(agentEventsFile())
}

// 开发用：真的进程链上核对归属——TOSKR_OWN_CHECK="<会话进程号>,<应用进程号>"。
func TestFuseOwnersLive(t *testing.T) {
	var sess, app int32
	if n, _ := fmt.Sscanf(os.Getenv("TOSKR_OWN_CHECK"), "%d,%d", &sess, &app); n != 2 {
		t.Skip("set TOSKR_OWN_CHECK")
	}
	owner, dead := fuseOwners([]int32{sess}, []int32{app}, nil)
	t.Logf("应用进程树 %d 个进程（上限 %d）；会话 %d 归到 %d，不在的 %v", len(fuseTrees()(app)), fuseOwnTreeMax, sess, owner[sess], dead)
	if owner[sess] != app {
		t.Fatal("没归到")
	}
}

// 「收到过」单独记：事件文件清空后还在；移除后从头算，旧的事件行不算；别的工具的事件不算它的。
func TestAgentHeard(t *testing.T) {
	home := agentTestHome(t)
	_ = os.MkdirAll(filepath.Join(home, ".codex"), 0o755)
	_ = os.MkdirAll(filepath.Join(home, ".claude"), 0o755)
	_ = os.MkdirAll(filepath.Dir(agentEventsFile()), 0o755)
	for _, id := range []string{"claude", "codex"} {
		if err := agentKindOf(id).install(); err != nil {
			t.Fatal(err)
		}
	}
	write := func(s string) { _ = os.WriteFile(agentEventsFile(), []byte(s), 0o600) }
	yes := func(id string) bool { return agentHeard()[id] == agentHeardYes }

	write("claude run 1 codex\nclaude done 1 s\n")
	if !yes("claude") || yes("codex") {
		t.Fatal("只有 Claude 上报过", agentHeard())
	}
	write("claude run 1 s\ncodex idle 2 s\n" + strings.Repeat("claude run 1 s\n", agentKeep/15+1))
	agentTrimEvents()
	if fi, _ := os.Stat(agentEventsFile()); fi.Size() != 0 || !yes("codex") {
		t.Fatal("启动时清空事件文件前应先记下 Codex 上报过")
	}

	write("codex run 2 s\n")
	a, _ := testApp(t)
	a.agentHookToggle(agentKindOf("codex"), true)
	if !strings.Contains(a.hudText, "/hooks") {
		t.Fatal(a.hudText)
	}
	if tip := agentKindOf("codex").wrote(); !strings.Contains(tip, "hooks.json") || strings.Contains(tip, "备份") {
		t.Fatal("原来没有配置文件就没有备份", tip)
	}
	a.agentHookToggle(agentKindOf("codex"), false)
	a.agentHookToggle(agentKindOf("codex"), true)
	if yes("codex") || !yes("claude") {
		t.Fatal("移除后 Codex 应从头算，别的不变", agentHeard())
	}
	write("codex run 2 s\ncodex done 2 s\n")
	if !yes("codex") {
		t.Fatal("重新收到事件应算数")
	}
	a.agentHookToggle(agentKindOf("codex"), false)
	a.agentHookToggle(agentKindOf("codex"), true)
	write("codex run 3 s\n") // 文件清空过，比记下的位置短
	if !yes("codex") {
		t.Fatal("事件文件变短后应从头翻")
	}
}
