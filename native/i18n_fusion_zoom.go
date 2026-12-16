package main

// 融合外框最大化 / 还原的快捷键文案（2026-12-15）。设置行标题用 trAs，不改 platinum.go 里「最大化 / 还原」= Zoom 的窗口控件提示。
func init() {
	for k, v := range map[string]string{
		"融合：最大化 / 还原": "Fusion: maximize / restore",
		"只在融合开着时生效；铺满外框所在的屏幕，再按回到原来的大小": "Active only while a fusion is open; fills the screen it is on, press again to restore",
	} {
		en[k] = v
	}
}
