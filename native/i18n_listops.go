package main

// 剪贴、笔记列表批量操作和整理里带数量的句子（要按单复数变，没法用 trAs）。
func init() {
	for k, v := range map[string]string{
		" · %d 张进收件箱": " · %d {card|cards} moved to Inbox", " · %d 张": " · %d {card|cards}", "完成 %d 张": "Mark %d done",
		"%d 处": "%d {match|matches}", "全部 %d 个": "All %d", "从 %d 张卡移除": "Remove from %d {card|cards}", "%d 张卡": "%d {card|cards}",
		"密码": "Passwords", "钥匙串访问": "Keychain Access",
	} {
		if _, ok := en[k]; !ok {
			en[k] = v
		}
	}
}
