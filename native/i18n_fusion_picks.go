package main

// 融合建议这一轮新增文案的英文（2026-12-13）：快捷键、入口菜单、失败提示。单独成文件，不动别的会话也在改的 i18n_fill.go。
func init() {
	for k, v := range map[string]string{
		// 快捷键（hotkeys.go / settings.go）
		"融合：进入 / 退出": "Fusion: enter / exit",
		"融合：加入前台窗口":  "Fusion: add front window",
		"融合：移除当前窗口":  "Fusion: remove current window",
		"进入 / 退出":    "Enter / exit",
		"加入前台窗口":     "Add front window",
		"移除当前窗口":     "Remove current window",
		// 融合里接入状态钩子（fusion_hookup.go）
		"接入 %s 状态":   "Connect %s status",
		"更新 %s 状态接入": "Update %s status hooks",
		// 退出 / 分离后的撤销（fusion_undo.go）
		"已退出融合":        "Exited Fusion",
		"已从融合移除 %s":    "Removed %s from Fusion",
		"请先退出全屏，再加入融合": "Exit full screen first, then add the window to Fusion",
		// 设置 › 窗口与外观 › 融合（fusion_launch.go）
		"启动时恢复上次融合": "Restore last Fusion at launch",
		// 成员应用开了新窗口（fusion_newwin.go）
		"%s 开了新窗口": "%s opened a new window",
		"加入融合":     "Add to Fusion",
		// 卡片右键「发到 ▸ 各格」（fusion_sendto.go）
		"这一格现在切不过去，稍后再试": "Can't switch to that window right now. Try again in a moment",
		// 融合介绍（fusion_tour.go）
		"左栏切换窗口":       "Switch windows",
		"拖动：横排或移除":     "Split or remove",
		"右栏：Toskr 与监听": "Toskr and monitors",
		"退出：窗口回原位":     "Exit restores windows",
		"点图标":          "Click",
		"直达":           "Jump to",
		"总览":           "Overview",
		"拖图标":          "Drag",
		"加窗口":          "Add",
		"放上横排":         "Split",
		"拖出移除":         "Remove",
		"退出":           "Exit",
		"回原位":          "Put back",
		"可撤销":          "Undo",
		"下一步":          "Next",
		"开始用":          "Start",
		"融合介绍":         "Fusion tour",
		"左栏、拖动、右栏、退出，四步图示": "Four steps: left bar, drag, right bar, exit",
		"重看":        "Replay",
		"下次进入融合时显示": "Shows next time you enter Fusion",
		// 绑定笔记分组（fusion_bind.go）
		"绑定笔记分组":     "Bind a note group",
		"不绑定":        "None",
		"已取消绑定笔记分组":  "Note group unbound",
		"已过了可以撤销的时间": "Too late to undo",
		// 状态（fusion_status.go）
		"久无动静": "No recent activity",
		"出错停下": "Stopped on error",
		// 没贴成的原因（send_hold.go）
		"AI 在等确认": "The AI was waiting for you",
		"%s 没注册上，可能被别的应用占用": "%s couldn't be registered; another app may be using it",
	} {
		if _, ok := en[k]; !ok {
			en[k] = v
		}
	}
}
