package main

import (
	"bytes"
	"os"
	"path/filepath"
	"testing"
)

// Gemini CLI 的事件从事件文件一路走到格子状态：运行中 → 等你确认 → 运行中 → 已完成 → 会话结束。
func TestFuseGeminiEvents(t *testing.T) {
	a, _, h, _ := fuseTestApp(t)
	a.fuseEnterTarget()
	fuseAddWin(a, h, 8, 43, "Ghostty", fuseWinB)
	a.fuseEnterTarget()
	f := a.fuse
	fuseTicks(a, fuseStillTicks+2)
	a.fuseSwitch(f.slots[0]) // 看着 Cursor，Ghostty 在后面
	ghostty := f.slots[1]
	say := func(line string) fuseState {
		fh, _ := os.OpenFile(agentEventsFile(), os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0o600)
		_, _ = fh.WriteString(line + "\n")
		_ = fh.Close()
		fuseTicks(a, 1)
		a.fuseOwned(map[int32]int32{700: 43}, nil) // 钩子的父进程 700 在 Ghostty 的进程树里
		return f.stateOf(ghostty)
	}
	for _, step := range []struct {
		line string
		want fuseState
	}{
		{"gemini run 700 g1", fuseRun},
		{"gemini ask 700 g1", fuseAsk},
		{"gemini run 700 g1", fuseRun},
		{"gemini done 700 g1", fuseDone},
		{"gemini end 700 g1", fuseQuiet},
	} {
		if got := say(step.line); got != step.want {
			t.Fatalf("%q 之后应是 %s，得到 %s", step.line, fuseStateNames[step.want], fuseStateNames[got])
		}
	}
	if say("aider run 700 x") != fuseQuiet {
		t.Fatal("没接的来源不认")
	}
}

// 接进一份已经有别的工具钩子的 Gemini 配置（同一个事件下已有两组、没有 matcher，本机 0.67 的真实形状）：
// 只在各事件末尾多一组，原有内容逐字节不动；终端格的右键菜单里给「接入 Gemini CLI 状态」。
func TestFuseGeminiInstall(t *testing.T) {
	home := agentTestHome(t)
	const src = `{
  "general": { "previewFeatures": true },
  "hooks": {
    "BeforeAgent": [
      { "hooks": [ { "type": "command", "command": "other-tool before", "timeout": 5000 } ] },
      { "hooks": [ { "type": "command", "command": "another before", "timeout": 10000 } ] }
    ],
    "BeforeTool": [
      { "hooks": [ { "type": "command", "command": "other-tool tool", "timeout": 5000 } ] }
    ]
  },
  "ui": { "theme": "Default" }
}
`
	path := filepath.Join(home, ".gemini", "settings.json")
	k := agentKindOf("gemini")
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		t.Fatal(err)
	}
	if k.state() != agentAbsent {
		t.Fatal("只有 ~/.gemini 目录（别的工具也用它）不算装了 Gemini CLI")
	}
	if err := os.WriteFile(path, []byte(src), 0o644); err != nil {
		t.Fatal(err)
	}
	agentStateCache.v = nil
	if k.state() != agentOff {
		t.Fatalf("装了没接应是未接入：%d", k.state())
	}
	a, _, h, _ := fuseTestApp(t)
	fuseHookStates = agentHookStates
	fuseAddWin(a, h, 8, 43, "Ghostty", fuseWinB)
	a.fuseEnterTarget()
	if kinds, own := fuseHookOffers(a.fuse.cur); own || len(kinds) != 1 || kinds[0].id != "gemini" {
		t.Fatalf("终端格应只给装了的 Gemini CLI：%v own=%v", kinds, own)
	}
	if err := k.install(); err != nil {
		t.Fatal(err)
	}
	agentStateCache.v = nil
	got, _ := os.ReadFile(path)
	if k.state() != agentOn || bytes.Count(got, []byte("other-tool before")) != 1 || bytes.Count(got, []byte("another before")) != 1 || bytes.Contains(got, []byte(`"BeforeTool": [
      { "hooks": [ { "type": "command", "command": "other-tool tool", "timeout": 5000 } ] },`)) {
		t.Fatalf("接入后应已接入，别人的组不动、没接的事件不加：\n%s", got)
	}
	if backup, _ := os.ReadFile(path + ".toskr-backup"); string(backup) != src {
		t.Fatal("改之前应留一份备份")
	}
	if err := k.remove(); err != nil {
		t.Fatal(err)
	}
	if back, _ := os.ReadFile(path); string(back) != src {
		t.Fatalf("接入再移除应与原文件逐字节相同：\n%s", back)
	}
}
