package main

// 英文界面里漏译的字串（2026-11-12 渲染英文介绍图时发现）：相对时间、剪贴页分段与视图、多选提示、今天页。
// 只补缺：表里已有的不覆盖。
func init() {
	for k, v := range map[string]string{
		"刚刚": "Just now", "%d 分钟前": "%dm ago", "%d 小时前": "%dh ago", "%d 天前": "%dd ago",
		"1 小时内": "Past hour", "今天": "Today", "昨天": "Yesterday", "7 天内": "Past 7 days", "更早": "Earlier",
		"按时间": "By time", "按来源": "By source", "代码": "Code",
		"发送 %d 张": "Send %d", "取消勾选": "Deselect", "记下待办": "Add task",
		"添加今天的任务，回车保存（": "Add a task for today, ⏎ to save (due ", " 到期）…": ")…",
		"记下待办，回车保存…": "Add a task, ⏎ to save…", "往日未完成": "Overdue", "全部顺延": "Postpone all",
		"这个键不能用作全局快捷键，请换一个": "This key can't be a global shortcut — try another", "排序": "Sort", "手动": "Manual", "发送最多": "Most sent", "最近发送": "Recently sent", "排序：": "Sort: ",
		"清零发送次数（%d）": "Reset send count (%d)", "已清零发送次数": "Send count reset",
		"%s 已被系统「%s」占用，请换一个":      "%s is taken by the system shortcut “%s” — try another",
		"含密钥，没并入采集：单独一条，10 分钟后删除": "Has a secret — kept separate, deleted in 10 min", "含密钥，没并入采集：单独一条，用一次就删": "Has a secret — kept separate, deleted after one use", "有 %d 张图片读不出，没有发送": "%d image(s) unreadable — nothing sent", "已有发送正在进行": "A send is already in progress",
		"%s 是各应用通用的快捷键，设成全局会让它在所有应用里失效，请加上 ⇧ / ⌥ / ⌃": "%s is a standard app shortcut; making it global breaks it in every app — add ⇧ / ⌥ / ⌃",
		"截屏": "Save picture of screen", "将屏幕截图拷贝到剪贴板": "Copy picture of screen", "截取所选区域": "Save picture of selected area",
		"将所选区域拷贝到剪贴板": "Copy picture of selected area", "截屏和录制选项": "Screenshot and recording options", "聚焦搜索": "Spotlight",
		"访达搜索窗口": "Finder search window", "选择上一个输入法": "Select previous input source", "选择下一个输入法": "Select next input source",
		"调度中心": "Mission Control", "应用程序窗口": "Application windows", "向左移动一个空间": "Move left a space", "向右移动一个空间": "Move right a space",
		"显示桌面": "Show Desktop", "打开 / 关闭程序坞自动隐藏": "Turn Dock hiding on/off", "显示帮助菜单": "Show Help menu",
		"切换到下一个窗口": "Move focus to next window", "锁定屏幕": "Lock Screen", "键盘快捷键": "Keyboard Shortcuts",
		// 自定义数据目录没接上时只读；发送失败 / 预检源卡改动 / 剪贴板未还原（2026-12-06）
		"数据只读：自定义数据目录没接上": "Read-only: custom data folder not found", "接上后重试": "Retry after reconnecting", "改用默认目录": "Use default folder",
		"%s 未找到。看到的是默认目录的旧数据，修改和新复制都不保存，免得两份数据分叉。": "%s not found. You're seeing older data from the default folder; edits and new copies aren't saved, so the two copies don't diverge.",
		"%s 未找到（外置盘没接上？），本次只读打开默认目录；接上后点「重试」":      "%s not found (external drive disconnected?). Opened the default folder read-only; reconnect and click Retry",
		"已改用默认目录，可以正常保存":                           "Switched to the default folder — saving works again", "数据只读，修改未保存：自定义数据目录没接上": "Read-only, change not saved: custom data folder not found",
		"自定义数据目录没接上，本次只读（面板顶部可重试）": "Custom data folder not found — read-only this session (retry from the top of the panel)",
		"预检期间卡片被改过，未发送，请重新发送":      "A card changed during the check — nothing sent, please send again",
		"发送期间你复制了新内容，原剪贴板没有还原":     "You copied something during the send, so the previous clipboard wasn't restored",
		// 设置页重组（2026-12-01）：「高级」折叠、「捕获」页
		"高级": "Advanced", "提示与动效": "Alerts & motion", "外观细节": "Appearance details", "捕获": "Capture", "划词捕获": "Selection capture",
		"双击捕获": "Double-tap capture", "双击判定": "Double-tap timing", "收集规则": "Collection rules", "双击触发键": "Double-tap key", "%s 连按两次": "Double-tap %s",
		"划词捕获的触发方式，在「捕获 › 划词捕获」修改": "Triggers selection capture; change it in Capture › Selection capture", "截图选项在「捕获 › 截图」": "Screenshot options are in Capture › Screenshot",
		"截图快捷键在「快捷键」页。": "The screenshot shortcut is on the Shortcuts page.", "与「划词捕获」的「捕获排除」分开设置": "Set separately from Capture exclusions under Selection capture",
	} {
		if _, ok := en[k]; !ok {
			en[k] = v
		}
	}
}
