package main

// 融合界面额外使用的图标。
func init() {
	// 自绘总览图标用错开的两扇窗口，前窗保留标题栏，与截图马赛克和复制区分。
	lucide["window-overview"] = `<path d="M2 15V5a2 2 0 0 1 2-2h12"/><rect x="6" y="7" width="16" height="14" rx="2"/><path d="M6 11h16"/>`

	// 左栏视图按钮还没选过总览 / 焦点时的通用「布局」图标（lucide layout-dashboard）。
	lucide["layout-dashboard"] = `<rect width="7" height="9" x="3" y="3" rx="1"/><rect width="7" height="5" x="14" y="3" rx="1"/><rect width="7" height="9" x="14" y="12" rx="1"/><rect width="7" height="5" x="3" y="16" rx="1"/>`

	// 以下路径取自 lucide。
	lucide["log-out"] = `<path d="m16 17 5-5-5-5"/><path d="M21 12H9"/><path d="M9 21H5a2 2 0 0 1-2-2V5a2 2 0 0 1 2-2h4"/>` // 退出融合：✕ 只留给关闭 / 忽略
	lucide["chevrons-right"] = `<path d="m6 17 5-5-5-5"/><path d="m13 17 5-5-5-5"/>`                                        // 工具页收回右侧
}
