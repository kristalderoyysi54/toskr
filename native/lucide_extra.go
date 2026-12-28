package main

// lucide_gen.go 之外补的 lucide 图标（lucide-react v1.28.0，ISC；路径逐字搬运）：设置 → 权限 用。
func init() {
	lucide["accessibility"] = `<circle cx="16" cy="4" r="1"/><path d="m18 19 1-7-6 1"/><path d="m5 8 3-3 5.5 3-2.36 3.5"/><path d="M4.24 14.5a5 5 0 0 0 6.88 6"/><path d="M13.76 17.5a5 5 0 0 0-6.88-6"/>`
	lucide["text-cursor-input"] = `<path d="M12 20h-1a2 2 0 0 1-2-2 2 2 0 0 1-2 2H6"/><path d="M13 8h7a2 2 0 0 1 2 2v4a2 2 0 0 1-2 2h-7"/><path d="M5 16H4a2 2 0 0 1-2-2v-4a2 2 0 0 1 2-2h1"/><path d="M6 4h1a2 2 0 0 1 2 2 2 2 0 0 1 2-2h1"/><path d="M9 6v12"/>`
	lucide["monitor"] = `<rect width="20" height="14" x="2" y="3" rx="2"/><line x1="8" x2="16" y1="21" y2="21"/><line x1="12" x2="12" y1="17" y2="21"/>`
	lucide["play"] = `<polygon points="6 3 20 12 6 21 6 3"/>`                                                                               // 今天页时间块「开始专注」；lucide 经典三角（早期版本的写法，未核对 v1.28.0 的路径）
	lucide["circle-pause"] = `<circle cx="12" cy="12" r="10"/><line x1="10" x2="10" y1="15" y2="9"/><line x1="14" x2="14" y1="15" y2="9"/>` // 剪贴页「暂停记录中」细条（lucide 经典写法）
	lucide["columns-3"] = `<rect width="18" height="18" x="3" y="3" rx="2"/><path d="M9 3v18"/><path d="M15 3v18"/>`                        // 融合总览「横排」（lucide 经典写法）
	lucide["arrow-right-to-line"] = `<path d="M17 12H3"/><path d="m11 18 6-6-6-6"/><path d="M21 5v14"/>`                                    // 停靠笔记「收纳到右侧」（lucide 经典写法）
	// 设置 › 融合 ›「私密窗口」：鼠标移开、共享屏幕（lucide 经典写法）
	lucide["mouse-pointer-2"] = `<path d="m4 4 7.07 17 2.51-7.39L21 11.07z"/>`
	lucide["screen-share"] = `<path d="M13 3H4a2 2 0 0 0-2 2v10a2 2 0 0 0 2 2h16a2 2 0 0 0 2-2v-3"/><path d="M8 21h8"/><path d="M12 17v4"/><path d="m17 8 5-5"/><path d="M17 3h5v5"/>`
	lucide["picture-in-picture-2"] = `<path d="M21 9V6a2 2 0 0 0-2-2H4a2 2 0 0 0-2 2v10c0 1.1.9 2 2 2h4"/><rect width="10" height="7" x="12" y="13" rx="2"/>` // 面板菜单「收成小窗」（lucide 经典写法）
	// 设置 › 融合 ›「下班」：上班、中午下班（lucide-react v0.438.0，路径逐字搬运）、晚上下班（lucide 经典写法）
	lucide["briefcase"] = `<rect width="20" height="14" x="2" y="7" rx="2" ry="2"/><path d="M16 21V5a2 2 0 0 0-2-2h-4a2 2 0 0 0-2 2v16"/>`
	lucide["utensils"] = `<path d="M3 2v7c0 1.1.9 2 2 2h4a2 2 0 0 0 2-2V2"/><path d="M7 2v20"/><path d="M21 15V2a5 5 0 0 0-5 5v6c0 1.1.9 2 2 2h3Zm0 0v7"/>`
	lucide["home"] = `<path d="m3 9 9-7 9 7v11a2 2 0 0 1-2 2H5a2 2 0 0 1-2-2z"/><polyline points="9 22 9 12 15 12 15 22"/>`
	// 设置 › 融合「AI 在跑时电脑不睡眠」（lucide 经典写法）
	lucide["coffee"] = `<path d="M10 2v2"/><path d="M14 2v2"/><path d="M16 8a1 1 0 0 1 1 1v8a4 4 0 0 1-4 4H7a4 4 0 0 1-4-4V9a1 1 0 0 1 1-1h14a4 4 0 1 1 0 8h-1"/><path d="M6 2v2"/>`
	lucide["history"] = `<path d="M3 12a9 9 0 1 0 9-9 9.75 9.75 0 0 0-6.74 2.74L3 8"/><path d="M3 3v5h5"/><path d="M12 7v5l4 2"/>` // 详情窗「以前的版本」（lucide 经典写法）
	// 自绘（不是 lucide）：截图「马赛克」工具与遮法里的马赛克选项，4×4 黑白棋盘格（用户 2026-12-11 从 7 个候选里选定）。
	lucide["mosaic"] = `<rect width="18" height="18" x="3" y="3" rx="2"/><path fill="currentColor" stroke="none" d="M3 7.5V5a2 2 0 0 1 2-2h2.5v4.5zM12 3h4.5v4.5H12zM7.5 7.5H12V12H7.5zM16.5 7.5H21V12h-4.5zM3 12h4.5v4.5H3zM12 12h4.5v4.5H12zM7.5 16.5H12V21H7.5zM16.5 16.5H21V19a2 2 0 0 1-2 2h-2.5z"/>`
}
