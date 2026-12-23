package main

// 收下 / 收件箱归类 / 常用栏 / 逐条整理的英文（2026-11-17）。只补缺：表里已有的不覆盖。
func init() {
	for k, v := range map[string]string{
		"你的规则：%s 的%s": "Your rule: %s %s", "%s 的%s大多归在这里": "Most %[2]s from %[1]s goes here", "这个应用": "this app",
		"链接": "Links", "代码": "Code",
		"已经收下过了": "Already kept", "已收进收件箱": "Kept in Inbox", "已收到「%s」": "Kept in “%s”",
		"%s 提醒": "Reminder at %s", " · 已收进收件箱": " · kept in Inbox",
		"已归到「%s」": "Filed to “%s”", "已按建议归好 %d 条": "Filed %d as suggested",
		" · 以后 %s 的%s建议归到这里": " · %s %s will be suggested here from now on",
		"还没有规则":              "No rules yet", "在收件箱里归类几次后会自动出现": "Rules appear after you file similar items a few times",
		"（分组已删除）": "(group deleted)", "%s 的%s → %s": "%s %s → %s", "已删除归类规则": "Rule deleted",
		"收到哪里": "Keep to", "分组": "Group", "收进收件箱": "Keep in Inbox", "稍后再归类": "file later",
		"还没有分组：在内容页点 + 新建": "No groups yet — add one with + on the Notes page",
		"上次": "Last", "第一个": "First match", "搜索 %d 个分组…": "Search %d {group|groups}…", "没有名字含「%s」的分组": "No group named “%s”",
		"收件箱 · 稍后再归类": "Inbox · file later",
		"识别敏感文字并打码":   "Find & redact sensitive text", "已打码 %d 处敏感文字 · ⌘Z 撤销": "Redacted %d sensitive {spot|spots} · ⌘Z to undo",
		"黑色": "Black", "白色": "White", "取色（框外平均色）": "Pick (average around the box)", "编辑图片…": "Edit image…",
		"识别失败：%v": "Recognition failed: %v", "识别到的敏感文字都已遮挡": "All sensitive text found is already covered",
		"打码校验未通过：%d 处打码里仍能认出文字（已标红），请扩大范围或改用实色": "Redaction check failed: text is still readable in %d {spot|spots} (marked red). Enlarge {it|them} or use a solid fill",
		"没有发现敏感文字，可以用马赛克手动框选":                   "No sensitive text found — use Mosaic to redact by hand",
		"编辑图片：标注、裁剪、打码，完成后替换卡片里的原图（可撤销）":        "Edit image: annotate, crop, redact — replaces the card image when done (undoable)",
		"收到 ": "Keep to ", "建议：": "Suggested: ", "建议": "Suggested", "已收下：": "Kept: ", "在内容页查看": "Show in Notes",
		"收下": "Keep", "收进收件箱，剪贴页里这条会保留": "Keep in Inbox; it stays in Clipboard too",
		"选分组收下（⏎ 收件箱 · 数字键分组）": "Pick a group (⏎ Inbox · number keys for groups)",
		"设提醒（同时收进收件箱）":         "Remind me (also keeps it in Inbox)", "提醒我": "Remind me",
		"收下（长按选择分类）": "Keep (hold to pick a group)",
		"常用":         "Favorites", "发送：": "Send: ", "点一下发送；右键更多": "Click to send; right-click for more",
		"在列表中查看": "Show in list", "%d 次": "%d×", "按建议归好 %d 条": "File %d as suggested",
		"把有建议分组的都归过去（可撤销）": "File everything that has a suggestion (undoable)",
		"逐条整理": "Triage", "一条一条看，按数字键归类": "Go one by one; file with number keys", "归到 ": "File to ",
		"收件箱整理完了": "Inbox is clear", "第 %d / %d 条": "%d of %d", "归类": "File", "按建议": "Suggested",
		"跳过": "Skip", "空格": "Space", "结束整理": "End triage", "显示正文": "Show content", "%d 条没显示": "%d not shown", "点一下全部显示": "Click to show all", "已放回「%s」": "Moved back to “%s”", "上次发送 %s": "Last sent %s", "只改前 %d 字，后面 %d 字保持原样": "Only the first %d characters are edited; the last %d stay as they are", "%d 笔逾期": "%d overdue", "逾期未还": "Overdue", "%s 已逾期 %d 天": "%s is %d {day|days} overdue", "%d 张信用卡逾期未还": "%d credit cards overdue", "去处理": "Review", "已恢复，有 %d 张图片找不到了": "Restored; %d {image is|images are} missing", "图片没有保存": "Image not saved", "随图发送的备注": "Note sent with the image", "结束": "Done", "选一条": "Pick one", "已撤销：": "Undone: ", "再按 ⌘Z 撤销上一步": "Press ⌘Z again for the step before", "%d 个任务到期": "%d {task|tasks} due", "笔记：打开上一组 / 下一组": "Notes: open the previous / next group",
		"收件箱归类规则":        "Inbox filing rules",
		"归类满 3 次后自动记成规则": "After 3 matching moves it becomes a rule",
		"置顶和已收下的不清理":     "Pinned and kept items are never cleared",
	} {
		if _, ok := en[k]; !ok {
			en[k] = v
		}
	}
}
