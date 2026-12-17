package main

// 融合打磨（2026-12-16）：设置 › 窗口与外观 › 融合、快捷键 › 融合 改写后的文案。
func init() {
	for k, v := range map[string]string{
		"接入后，左栏图标显示任务状态": "Once connected, left bar icons show task status",
		"不记录对话内容":        "Conversation content isn't recorded",
		"规则":             "Rules",
		"未运行的应用会被打开":     "Apps that aren't running will be opened",
		"融合开着时占用此组合键":    "Taken by Fusion while it's open",
	} {
		en[k] = v
	}
}
