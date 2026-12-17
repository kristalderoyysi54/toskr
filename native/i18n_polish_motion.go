package main

// 融合打磨（2026-12-16）：外框、横排里改过的提示。
func init() {
	for k, v := range map[string]string{
		"没有可加入的窗口":     "No window to add",
		"这个应用没有可加入的窗口": "This app has no window to add",
		"没能刷新颜色":       "Couldn't refresh the color",
	} {
		if _, ok := en[k]; !ok {
			en[k] = v
		}
	}
}
