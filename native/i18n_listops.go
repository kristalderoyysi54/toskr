package main

// 剪贴、笔记列表批量操作和整理里带数量的句子（要按单复数变，没法用 trAs）。
func init() {
	for k, v := range map[string]string{
		" · %d 张进收件箱": " · %d {card|cards} moved to Inbox", " · %d 张": " · %d {card|cards}", "完成 %d 张": "Mark %d done",
		"%d 处": "%d {match|matches}", "全部 %d 个": "All %d", "从 %d 张卡移除": "Remove from %d {card|cards}", "%d 张卡": "%d {card|cards}",
		"已替换 %d 处": "%d replaced", "还有 %d 处要处理": "%d left to handle", "%d 处要处理：": "%d to handle: ", "保留原文 %d 处": "%d kept as is",
		"补发 %d 家": "Send to %d more", "还有 %d 行": "%d more {line|lines}", "还有 %d 行，去「内容」页看": "%d more {line|lines} in the Content tab",
		"密码": "Passwords", "钥匙串访问": "Keychain Access",
	} {
		if _, ok := en[k]; !ok {
			en[k] = v
		}
	}
}
