package main

// 融合界面额外使用的图标。
func init() {
	// 自绘总览图标用错开的两扇窗口，前窗保留标题栏，与截图马赛克和复制区分。
	lucide["window-overview"] = `<path d="M2 15V5a2 2 0 0 1 2-2h12"/><rect x="6" y="7" width="16" height="14" rx="2"/><path d="M6 11h16"/>`

	// 左栏视图按钮还没选过总览 / 焦点时的通用「布局」图标（lucide layout-dashboard）。
	lucide["layout-dashboard"] = `<rect width="7" height="9" x="3" y="3" rx="1"/><rect width="7" height="5" x="14" y="3" rx="1"/><rect width="7" height="9" x="14" y="12" rx="1"/><rect width="7" height="5" x="3" y="16" rx="1"/>`

	// 外框铺到屏幕的哪一块（fusion_view_menu.go）：屏幕轮廓里实心的那块是外框。
	const screen = `<rect width="20" height="16" x="2" y="4" rx="2.5"/>`
	lucide["tile-left"] = screen + `<rect fill="currentColor" stroke="none" width="6.5" height="11" x="4.5" y="6.5" rx="1"/>`
	lucide["tile-right"] = screen + `<rect fill="currentColor" stroke="none" width="6.5" height="11" x="13" y="6.5" rx="1"/>`
	lucide["tile-center"] = screen + `<rect fill="currentColor" stroke="none" width="11" height="7" x="6.5" y="8.5" rx="1"/>`

	// 以下路径取自 lucide。
	lucide["minimize-2"] = `<path d="m14 10 7-7"/><path d="M20 10h-6V4"/><path d="m3 21 7-7"/><path d="M4 14h6v6"/>`        // 还原，与 maximize-2 成对
	lucide["log-out"] = `<path d="m16 17 5-5-5-5"/><path d="M21 12H9"/><path d="M9 21H5a2 2 0 0 1-2-2V5a2 2 0 0 1 2-2h4"/>` // 退出融合：✕ 只留给关闭 / 忽略
	lucide["chevrons-right"] = `<path d="m6 17 5-5-5-5"/><path d="m13 17 5-5-5-5"/>`                                        // 工具页收回右侧
}
