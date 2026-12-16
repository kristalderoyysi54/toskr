package main

// 台前调度编组的气泡与中间提示框文案（2026-12-15）。
func init() {
	for k, v := range map[string]string{
		"%d 个窗口":         "%d {window|windows}",
		"已把 %d 个窗口编进当前组": "Added %d {window|windows} to this set",
		// 笔记停进融合（fusion_own.go）：右键菜单
		"在独立窗口打开": "Open in Separate Window",
		// 笔记窗的把手与暂存（fusion_stash.go）
		"暂存最多 5 条，已关掉最早的一条": "Up to 5 notes can be held. Closed the oldest one",
		"融合正在调整，稍后再放回来":     "Fusion is rearranging. Try again in a moment",
		"拖动换位置，拖到右侧侧脊暂存":    "Drag to move. Drop on the right sidebar to hold",
		"在融合里打开（Space）":     "Open in Fusion (Space)",
		"在融合里打开":            "Open in Fusion",
		"收纳到右侧":             "Hold in the right sidebar",
		"关闭（⌘W）":            "Close (⌘W)",
	} {
		en[k] = v
	}
}
