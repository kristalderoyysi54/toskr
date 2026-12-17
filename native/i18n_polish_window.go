package main

// 融合界面文案打磨（左栏、总览、焦点侧栏、右栏笔记、命令名）：改写后的 tr 文案。
func init() {
	for k, v := range map[string]string{
		"右键显示任务状态":   "Right-click to show task status",
		"已绑定「%s」":    "Bound to “%s”",
		"已关闭最早暂存的笔记": "Closed the oldest held note",
		"拖动换位置":      "Drag to move",
		"融合：焦点模式":    "Fusion: focus mode",
		"融合：刷新外框颜色":  "Fusion: refresh frame color",
	} {
		en[k] = v
	}
}
