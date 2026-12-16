package main

// 台前调度编组的气泡与中间提示框文案（2026-12-15）。
func init() {
	for k, v := range map[string]string{
		"%d 个窗口":         "%d {window|windows}",
		"已把 %d 个窗口编进当前组": "Added %d {window|windows} to this set",
		// 笔记停进融合（fusion_own.go）：右键菜单
		"在独立窗口打开": "Open in Separate Window",
	} {
		en[k] = v
	}
}
