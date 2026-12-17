package main

// 台前调度编组的气泡与中间提示框文案（2026-12-15）。
func init() {
	for k, v := range map[string]string{
		"%d 个窗口": "%d {window|windows}",
		// 笔记停进融合（fusion_own.go）：右键菜单
		"在独立窗口打开": "Open in Separate Window",
		// 笔记窗的把手与暂存（fusion_stash.go）
		"在融合里打开（Space）": "Open in Fusion (Space)",
		"在融合里打开":        "Open in Fusion",
		"关闭（⌘W）":        "Close (⌘W)",
	} {
		en[k] = v
	}
}
