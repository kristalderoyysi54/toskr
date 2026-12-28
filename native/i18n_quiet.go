package main

// 借鉴 Quiet 的一批改动（2026-12-25，tasks/todo.md「借鉴 Quiet」）的文案。
func init() {
	for k, v := range map[string]string{
		// 静1 连着收几条都能撤
		"「%s」已经不在了":    "“%s” is gone",
		"「%s」改过了，留着没删": "“%s” was edited, so it was kept",
		// 静3 批量条的清单
		"看清单、排顺序": "See the list and set the order", "拖动排顺序": "Drag to set the order", "去掉：": "Leave out: ",
		"第 %d 张": "No. %d", "还有 %d 张没列出": "%d more not listed",
		// 静4 命令行投递
		"内容超过 1 MB": "The content is over 1 MB", "只放最终结果，或者拆成几条": "send only the final result, or split it into parts",
		"内容不是 UTF-8 文字": "The content isn't UTF-8 text", "先转成 UTF-8，图片和压缩包放不进来": "convert it to UTF-8 first. Images and archives can't be added",
		"没有收到内容": "No content was received", "把文件传进来：": "pipe a file in: ", "标题": "title", "文件": "file", "你的名字": "your name",
		"命令行": "Command line", "用法：": "Usage: ", "卡片标题，可以不写": "card title, optional", "谁放的，写在卡片来源里": "who is adding it, shown as the card's source",
		"只说会放什么，不写入": "say what would be added, without writing", "参数不对：": "Wrong arguments: ", "不认识「%s」。": "Unknown argument “%s”.",
		"内容从标准输入来，只收 UTF-8 文字，一条最多 1 MB。只进收件箱，不会发送。": "Content comes from standard input, UTF-8 text only, up to 1 MB each. It only goes to the inbox and is never sent.",
		"没有放进去：": "Not added: ", "下一步：": "Next: ", "无": "none",
		"会放进收件箱：标题「%s」，来源「%s」，%d 行，%d 字。没有写入。":      "Would add to the inbox: title “%s”, source “%s”, %d {line|lines}, %d {character|characters}. Nothing was written.",
		"已放进收件箱（1 条，%d 行）":                          "Added to the inbox (1 item, %d {line|lines})",
		"已放好（1 条，%d 行），等 Toskr 来收。没开着的话，下次打开时收进收件箱": "Saved (1 item, %d {line|lines}), waiting for Toskr. If it isn't running, it goes to the inbox next time it opens",
		"Toskr 还没有用过": "Toskr hasn't been used yet", "打开一次 Toskr，再运行这条命令": "open Toskr once, then run this command again",
		"已经有 %d 条等着收": "%d {item is|items are} already waiting", "打开 Toskr，等它收完再放": "open Toskr and let it collect them first",
		"写不进投递文件夹：%v": "Can't write to the drop folder: %v", "在沙盒里运行的话，允许它写「%s」，或者到沙盒外运行": "if this runs in a sandbox, allow writing to “%s”, or run it outside the sandbox",
		"已收进": "Added", "已收进 %d 条": "Added %d {item|items}",
		"终端里的 AI": "AI in the terminal", "让 AI 把结果放进收件箱": "Let AI add results to the inbox", "把这段话发给它就会用": "Send it this text and it will know how",
		"内容先写成一个只有你能读的文件，Toskr 收进收件箱后立刻删掉。收走之前是明文，别让它放密钥。只进收件箱，不会自动发送。": "The content is first written to a file only you can read. Toskr moves it to the inbox and deletes the file right away. Until then it is plain text, so don't let the AI add keys. It only goes to the inbox and is never sent.",
		"复制这段话": "Copy text", "已复制，粘贴给 AI 就会用": "Copied. Paste it to the AI",
		"把最终结果放进我的 Toskr 收件箱，运行：\n%s --title '一句话标题' --from '你的名字' <<'TOSKR_END'\n这里放结果正文\nTOSKR_END\n已经写成文件的，改用 < 文件。只放最终结果，不放过程，也不要放密钥和密码。想先看会放什么，加 --dry-run。": "Put the final result in my Toskr inbox by running:\n%s --title 'One-line title' --from 'Your name' <<'TOSKR_END'\nThe result goes here\nTOSKR_END\nIf it is already in a file, use < file instead. Add only the final result, not the steps, and never keys or passwords. Add --dry-run to preview.",
		// 静5 存进笔记库
		"存进笔记库": "Save to vault", "选择笔记库文件夹": "Choose a vault folder", "笔记库": "Vault",
		"以后存进笔记库的都写到这里。用 Obsidian 的话，选库里的一个文件夹。": "Notes saved to the vault are written here. With Obsidian, choose a folder inside your vault.",
		"原来的「%s」不在了，重新选一个。":                      "“%s” is gone. Choose another folder.",
		"没存进笔记库": "Not saved to vault", "%d 张图": "%d {image|images}", "换个文件夹": "Change folder", "已存进「%s」": "Saved to “%s”", "打开": "Open",
		"存成没有加密的文件？": "Save as unencrypted files?",
		"写进笔记库的是普通文件，能打开这个文件夹的人和同步软件都看得到。": "Files in the vault are plain files. Anyone who can open the folder, and any sync app, can read them.",
		"文件夹": "Folder", "照样存": "Save anyway", "模糊的": "Blurred", "带密钥的": "With keys",
		"存进笔记库的文件夹": "Folder for saved notes", "还没选，第一次存的时候会问": "Not set. You'll be asked the first time",
		"右键笔记 → 转换与导出 → 存进笔记库。一张卡写成一个 .md，图片放在旁边。写出去的是没有加密的普通文件，之后在两边改都不会互相影响。": "Right-click a note → Convert & export → Save to vault. Each card becomes one .md file with its images next to it. The files are plain and unencrypted, and later edits on either side don't affect the other.",
		// 静6 点链接打开
		"这条任务已经不在了": "This task is gone", "这条笔记已经不在了": "This note is gone",
		// 静7 连收几条，逐条处理
		"全部撤销": "Undo all", "归到分组": "File", "归到分组：": "File: ", "看这一条：": "Show: ", "撤销：": "Undo: ", "放回收件箱": "Back to inbox",
		"已不在收件箱": "Not in inbox", "已不在了": "Gone", "改过了，留着": "Edited, kept", "最近 %d 条": "Last %d", "已撤销 %d 条": "Undid %d {item|items}",
		"改过的 %d 条留着没删": "Kept %d edited {item|items}", "这几条已经不在了": "These items are gone",
		// 静9 以前的版本
		"这一版已经不在了": "This version is gone",
		// 静12 回到上次读到的地方
		"从头看": "Back to top", "已回到上次读到的地方": "Back to where you left off",
	} {
		en[k] = v
	}
}
