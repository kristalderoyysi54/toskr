package main

import (
	"fmt"

	"github.com/egoist/mygo/ui"
)

// 没接入状态钩子时，Claude Code / Codex 的格分不清「等你确认」，只有桌面端核对到的「运行中」和 Dock 角标。
// 入口原来只在 设置 › 窗口与外观 › 融合 › 应用状态；这里在左栏格子的右键菜单里也给一个，悬停提示里说一声。

// fuseHookStates：各工具的接入情况。融合的测试替换成空的（不读这台机器上真的配置）。
var fuseHookStates = agentHookStates

// fuseHookOffers：这一格可以接入哪些工具——装了但没接、或接的是旧版的。own 说明这一格就是那个工具自己的桌面端。
// 终端和开发类应用里这几个命令行工具都可能在跑，都给；别的应用不给。
func fuseHookOffers(s *fuseSlot) (kinds []*agentKind, own bool) {
	var ids []string
	switch s.Bundle {
	case "com.anthropic.claudefordesktop":
		ids, own = []string{"claude"}, true
	case "com.openai.codex":
		ids, own = []string{"codex"}, true
	default:
		if g := s.fuseGroup(); g == "终端" || g == "开发" {
			ids = []string{"claude", "codex", "gemini"}
		}
	}
	states := fuseHookStates()
	for _, id := range ids {
		if st, ok := states[id]; ok && (st == agentOff || st == agentStale) {
			kinds = append(kinds, agentKindOf(id))
		}
	}
	return kinds, own && len(kinds) > 0
}

// fuseHookMenu：左栏格子右键菜单里的「接入 … 状态」。点了就改对方的配置（留备份）并出气泡，同设置页那个按钮。
func (a *app) fuseHookMenu(m *ui.Menu, slots ...*fuseSlot) {
	seen := map[string]bool{}
	for _, s := range slots {
		kinds, _ := fuseHookOffers(s)
		for _, k := range kinds {
			if seen[k.id] { // 横排的几扇里跑着同一种
				continue
			}
			seen[k.id] = true
			label := fmt.Sprintf(tr("接入 %s 状态"), k.name)
			if fuseHookStates()[k.id] == agentStale {
				label = fmt.Sprintf(tr("更新 %s 状态接入"), k.name)
			}
			if m.Item(label).Chosen() {
				a.agentHookToggle(k, true)
			}
		}
	}
}
