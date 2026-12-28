package main

import (
	"slices"
	"strings"
)

var fuseGroups = []string{"AI", "开发", "终端", "浏览", "通讯", "影音", "其他"}

// 用应用标识和名称分类，窗口标题可能含私人内容，不作为关键字来源。
var fuseAppGroups = func() map[string]string {
	names := map[string]string{}
	for group, apps := range map[string]string{
		"AI": "claude claudefordesktop codex chatgpt alma gemini deepseek doubao 豆包",
		"开发": "cursor antigravity xcode code vscode windsurf intellijidea goland pycharm webstorm androidstudio zed",
		"终端": "terminal iterm iterm2 ghostty warp warp-stable herdr kitty alacritty wezterm 终端",
		"浏览": "chrome chromium safari arc firefox brave brave-browser microsoftedge themacbrowser 浏览器",
		"通讯": "wechat weixin wechatwork qq telegram slack discord lark feishu messages 微信 飞书 信息",
		"影音": "bilibili iina quicktimeplayer music spotify vlc 哔哩哔哩 音乐",
	} {
		for _, name := range strings.Fields(apps) {
			names[name] = group
		}
	}
	return names
}()

func (s *fuseSlot) fuseGroup() string {
	if s.group != "" && slices.Contains(fuseGroups, s.group) {
		return s.group
	}
	return appGroup(s.Bundle, s.App)
}

func appGroup(bundle, app string) string {
	suffix := bundle[strings.LastIndexByte(bundle, '.')+1:]
	for _, name := range []string{suffix, app} {
		if group := fuseAppGroups[strings.ToLower(name)]; group != "" {
			return group
		}
	}
	return "其他"
}

// 按各分类第一次出现的顺序聚拢，保留组内勾选或拖动顺序。
func (f *fusion) fuseGroupSlots() {
	order := make(map[string]int)
	for _, s := range f.slots {
		g := s.fuseGroup()
		if _, seen := order[g]; !seen {
			order[g] = len(order)
		}
	}
	slices.SortStableFunc(f.slots, func(a, b *fuseSlot) int { return order[a.fuseGroup()] - order[b.fuseGroup()] })
}
