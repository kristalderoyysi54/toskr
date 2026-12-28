package main

// 剪贴、笔记列表批量操作和整理里带数量的句子（要按单复数变，没法用 trAs）。
func init() {
	for k, v := range map[string]string{
		" · %d 张进收件箱": " · %d {card|cards} moved to Inbox", " · %d 张": " · %d {card|cards}", "完成 %d 张": "Mark %d done",
		"%d 处": "%d {match|matches}", "全部 %d 个": "All %d", "从 %d 张卡移除": "Remove from %d {card|cards}", "%d 张卡": "%d {card|cards}",
		"已替换 %d 处": "%d replaced", "还有 %d 处要处理": "%d left to handle", "%d 处要处理：": "%d to handle: ", "保留原文 %d 处": "%d kept as is",
		"补发 %d 家": "Send to %d more", "还有 %d 行": "%d more {line|lines}", "还有 %d 行，去「内容」页看": "%d more {line|lines} in the Content tab",
		"已清空 %d 个标注 · ⌘Z 恢复": "Cleared %d {annotation|annotations} · ⌘Z to restore", "已打码 %d 处 · ⌘Z 撤销": "Redacted %d · ⌘Z to undo",
		"识别失败，再点一次": "Recognition failed. Try again", "没有读到文字，无法检查": "No text found, so nothing was checked", "没有发现敏感文字": "No sensitive text found",
		"收起全部钉图（%d）": "Hide all pins (%d)", "显示全部钉图（%d）": "Show all pins (%d)", "已关闭 %d 张钉图": "Closed %d {pin|pins}",
		"复制并存入「剪贴」 ⏎ · 长按选分组": "Copy and save to Clips ⏎ · Hold for group", "截图快捷键": "Screenshot shortcut",
		"已恢复，%d 扇窗已关闭": "Restored. %d {window was|windows were} closed.", "已接着原来的融合，%d 扇窗没找到": "Fusion is back. %d {window|windows} not found.",
		"%d 扇窗还没响应，响应后自动放回": "%d {window|windows} will return when ready",
		"%d 扇窗等屏幕接上或切到那个桌面再放回": "%d {window goes|windows go} back once the display or desktop is available",
		"%d 扇窗等屏幕接上再放回":        "%d {window goes|windows go} back once the display is connected",
		"%d 扇窗等切到那个桌面再放回":      "%d {window goes|windows go} back once you switch to that desktop",
		" · %d 条待发没发出":         " · %d queued {message|messages} not sent",
		"密码":                   "Passwords", "钥匙串访问": "Keychain Access",
	} {
		if _, ok := en[k]; !ok {
			en[k] = v
		}
	}
}
