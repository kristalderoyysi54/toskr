package main

func init() { // 详情页编辑（编1–编15）新增文案的英文（已有的键不覆盖）
	for k, v := range map[string]string{
		"已改 %d 个勾选框": "Changed %d {checkbox|checkboxes}",
		"整理终端输出":     "Tidy terminal output",
		"还原网页格式":     "Restore web formatting",
		"笔记内容":       "Note text",
		"删除线（⇧⌘X）":   "Strikethrough (⇧⌘X)",
		"替换为":        "Replace with",
		"替换":         "Replace",
		"全部替换":       "All",
		"已替换 %d 处":   "Replaced %d {match|matches}",
		"行内代码（⌃⌘C）":  "Inline code (⌃⌘C)",
		"详情窗编辑时：列表往里 / 往外一级":       "In the detail editor: move list items in / out one level",
		"详情窗编辑时：查找和替换":             "In the detail editor: find and replace",
		"详情窗编辑正文；双击正文下方的空白，在末尾接着写": "Edit in the detail window; double-click the space below the text to continue at the end",
	} {
		if _, ok := en[k]; !ok {
			en[k] = v
		}
	}
}
